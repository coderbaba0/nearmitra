import 'dart:convert';
import 'dart:io';

import 'package:farmitra_nearby/services/streaming_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

// Block accidental listener startup even when testing an unfixed/regressed
// version. Tests must never expose the old arbitrary-path server on the LAN.
final class _NoNetwork extends IOOverrides {
  int binds = 0;
  int connects = 0;

  @override
  Future<ServerSocket> serverSocketBind(address, int port,
      {int backlog = 0, bool v6Only = false, bool shared = false}) async {
    binds++;
    throw const SocketException('Test blocks unexpected listener startup');
  }

  @override
  Future<Socket> socketConnect(host, int port,
      {sourceAddress, int sourcePort = 0, Duration? timeout}) async {
    connects++;
    throw const SocketException('Test blocks unexpected outgoing connection');
  }
}

Future<void> _initWithoutNetwork(StreamingService service) async {
  final network = _NoNetwork();
  await IOOverrides.runWithIOOverrides(service.init, network);
  expect(network.binds, 0, reason: 'Preference initialization must not listen');
  expect(network.connects, 0,
      reason: 'Preference initialization must not connect');
}

Future<String> _legacyRequest(String target, {bool range = false}) async {
  final socket = await Socket.connect(InternetAddress.loopbackIPv4, 43890,
      timeout: const Duration(seconds: 1));
  try {
    socket.write('GET $target HTTP/1.1\r\n'
        'Host: 127.0.0.1:43890\r\n'
        '${range ? 'Range: bytes=0-31\r\n' : ''}'
        'Connection: close\r\n\r\n');
    await socket.flush();
    final bytes = await socket
        .expand((chunk) => chunk)
        .take(4096)
        .toList()
        .timeout(const Duration(seconds: 1));
    return utf8.decode(bytes, allowMalformed: true);
  } finally {
    socket.destroy();
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  final service = StreamingService();

  setUp(() async {
    // Reset this test isolate's singleton via existing preference operations.
    SharedPreferences.setMockInitialValues({});
    await service.setPermission(
        allowCamera: false, allowAudio: false, allowScreen: false);
    for (final peer in service.trustedDevices) {
      await service.removeTrustedDevice(peer);
    }
    SharedPreferences.setMockInitialValues({});
  });

  tearDown(service.disposeServer);

  test('Initialization never attempts a network listener or connection',
      () async {
    await _initWithoutNetwork(service);
    await _initWithoutNetwork(service);
  });

  test('Empty streaming preferences retain deny-by-default values', () async {
    await _initWithoutNetwork(service);
    expect(service.allowCamera, isFalse);
    expect(service.allowAudio, isFalse);
    expect(service.allowScreen, isFalse);
    expect(service.trustedDevices, isEmpty);
  });

  test('Streaming permissions and trust still load, persist and notify',
      () async {
    SharedPreferences.setMockInitialValues({
      'stream_allow_camera': true,
      'stream_allow_audio': true,
      'stream_allow_screen': false,
      'stream_trusted_devices': ['paired-test-peer'],
    });
    await _initWithoutNetwork(service);
    expect(service.allowCamera, isTrue);
    expect(service.allowAudio, isTrue);
    expect(service.allowScreen, isFalse);
    expect(service.isTrusted('paired-test-peer'), isTrue);

    var notifications = 0;
    void changed() => notifications++;
    service.addListener(changed);
    try {
      await service.setPermission(
          allowCamera: false, allowAudio: false, allowScreen: true);
      await service.addTrustedDevice('another-test-peer');
      await service.removeTrustedDevice('paired-test-peer');
      expect(notifications, 3);
      final prefs = await SharedPreferences.getInstance();
      expect(prefs.getBool('stream_allow_camera'), isFalse);
      expect(prefs.getBool('stream_allow_audio'), isFalse);
      expect(prefs.getBool('stream_allow_screen'), isTrue);
      expect(
          prefs.getStringList('stream_trusted_devices'), ['another-test-peer']);
      await _initWithoutNetwork(service);
      expect(service.allowScreen, isTrue);
      expect(service.isTrusted('another-test-peer'), isTrue);
      expect(service.isTrusted('paired-test-peer'), isFalse);
    } finally {
      service.removeListener(changed);
    }
  });

  test('Legacy URL helper explicitly refuses preview without revealing a path',
      () async {
    final temp = await Directory.systemTemp.createTemp('nearmitra-r01-helper-');
    addTearDown(() => temp.delete(recursive: true));
    final fixture = File('${temp.path}/private-test-only.txt');
    await fixture.writeAsString('R01 temporary fixture, not user data');
    expect(
        () => service.getFileStreamUrl('127.0.0.1', fixture.path),
        throwsA(isA<UnsupportedError>()
            .having((e) => e.message, 'reason', contains('disabled'))
            .having((e) => e.toString(), 'no file path',
                isNot(contains(fixture.path)))));
    service.disposeServer();
    service.disposeServer(); // Existing cleanup signature stays idempotent.
  });

  for (final kind in ['absolute', 'encoded', 'traversal', 'range']) {
    test('Legacy $kind request cannot receive temporary file contents',
        () async {
      // Never probe an unrelated service if another process owns this port.
      ServerSocket reservation;
      try {
        reservation =
            await ServerSocket.bind(InternetAddress.loopbackIPv4, 43890);
      } on SocketException {
        markTestSkipped('BLOCKED: port 43890 occupied; no request sent');
        return;
      }
      await reservation.close();
      final temp = await Directory.systemTemp.createTemp('nearmitra-r01-http-');
      addTearDown(() => temp.delete(recursive: true));
      final fixture = File('${temp.path}/private-test-only.txt');
      await fixture.writeAsString('R01_TEST_CONTENT_MUST_NOT_BE_SERVED');
      await _initWithoutNetwork(service);

      final path = kind == 'traversal'
          ? '${temp.path}/unused/../private-test-only.txt'
          : fixture.path;
      final target = kind == 'absolute'
          ? '/stream?path=${path.replaceAll('\\', '/')}'
          : Uri(path: '/stream', queryParameters: {'path': path}).toString();
      // Raw sockets avoid Flutter's mocked HttpClient. Refusal, not a mocked
      // HTTP error/empty body, establishes that no legacy server accepted it.
      await expectLater(_legacyRequest(target, range: kind == 'range'),
          throwsA(isA<SocketException>()));
      final available =
          await ServerSocket.bind(InternetAddress.loopbackIPv4, 43890);
      await available.close();
      expect(
          await fixture.readAsString(), 'R01_TEST_CONTENT_MUST_NOT_BE_SERVED');
    });
  }
}
