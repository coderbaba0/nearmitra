import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../models/peer.dart';

enum StreamType { camera, audio, screen }

class StreamingService extends ChangeNotifier {
  static final StreamingService _instance = StreamingService._internal();
  factory StreamingService() => _instance;
  StreamingService._internal();

  static const String _kAllowCamera = 'stream_allow_camera';
  static const String _kAllowAudio = 'stream_allow_audio';
  static const String _kAllowScreen = 'stream_allow_screen';
  static const String _kTrustedDevices = 'stream_trusted_devices';

  bool _allowCamera = false;
  bool _allowAudio = false;
  bool _allowScreen = false;
  final Set<String> _trustedDevices = {};

  bool get allowCamera => _allowCamera;
  bool get allowAudio => _allowAudio;
  bool get allowScreen => _allowScreen;
  Set<String> get trustedDevices => Set.unmodifiable(_trustedDevices);

  /// Historical port metadata only; legacy HTTP file preview is disabled.
  /// No listener is started on this port.
  int get rangeServerPort => 43890;

  Function(Peer peer, String streamType, Function(bool allow, bool alwaysTrust) response)?
      onIncomingStreamRequest;

  Future<void> init() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      _allowCamera = prefs.getBool(_kAllowCamera) ?? false;
      _allowAudio = prefs.getBool(_kAllowAudio) ?? false;
      _allowScreen = prefs.getBool(_kAllowScreen) ?? false;
      final list = prefs.getStringList(_kTrustedDevices) ?? [];
      _trustedDevices.addAll(list);
    } catch (_) {}
  }

  Future<void> setPermission({
    bool? allowCamera,
    bool? allowAudio,
    bool? allowScreen,
  }) async {
    final prefs = await SharedPreferences.getInstance();
    if (allowCamera != null) {
      _allowCamera = allowCamera;
      await prefs.setBool(_kAllowCamera, allowCamera);
    }
    if (allowAudio != null) {
      _allowAudio = allowAudio;
      await prefs.setBool(_kAllowAudio, allowAudio);
    }
    if (allowScreen != null) {
      _allowScreen = allowScreen;
      await prefs.setBool(_kAllowScreen, allowScreen);
    }
    notifyListeners();
  }

  Future<void> setAllowCamera(bool val) => setPermission(allowCamera: val);
  Future<void> setAllowAudio(bool val) => setPermission(allowAudio: val);
  Future<void> setAllowScreen(bool val) => setPermission(allowScreen: val);

  Future<void> addTrustedDevice(String peerId) async {
    _trustedDevices.add(peerId);
    final prefs = await SharedPreferences.getInstance();
    await prefs.setStringList(_kTrustedDevices, _trustedDevices.toList());
    notifyListeners();
  }

  Future<void> removeTrustedDevice(String peerId) async {
    _trustedDevices.remove(peerId);
    final prefs = await SharedPreferences.getInstance();
    await prefs.setStringList(_kTrustedDevices, _trustedDevices.toList());
    notifyListeners();
  }

  bool isTrusted(String peerId) {
    return _trustedDevices.contains(peerId);
  }

  /// Legacy arbitrary-path HTTP preview is unsupported. This helper must not
  /// return a URL that implies a file was shared or an endpoint is available.
  String getFileStreamUrl(String localIp, String absoluteFilePath) {
    throw UnsupportedError(
        'Legacy HTTP range preview is disabled. Use Nearby file transfer.');
  }

  /// Compatibility no-op: there is no legacy preview server to dispose.
  void disposeServer() {}
}
