"""Exact BASE+PATCH source analysis for the supported Core/MCP closure.

This creates an owned analysis copy, vendors the cached official SDK v1.9.1 and
overlays the exact local patch there. It never changes application manifests,
module-cache source or binary identities. A mapped source result is not an
unmodified upstream release, actual binary attribution or global clearance.
Dependencies stay offline; only official vulnerability metadata may use network.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import tempfile
import time
import uuid

ROOT = Path(__file__).resolve().parents[2]
SDK_ID = 'github.com/modelcontextprotocol/go-sdk'
SDK_VERSION = 'v1.9.1'
SDK_SUM = 'h1:rNIV7/c0NLIZpknHmxmdQsl8APoJOUpH/L+vf0NChvI='
GO_VERSION = '1.26.12'
GO_WINDOWS_SHA = 'a8fad7a4f4d426b19d6b2e6def4f2b244f1829aabfc68c80ea315e59f6210665'
LOCAL_SCANNER_SHA = '050dcb680818e73783b77e119cbd88c30557ec03be10e3169df31be0b366e3e1'
FIELDS = ('GoFiles', 'CompiledGoFiles', 'CgoFiles', 'CFiles', 'CXXFiles', 'HFiles', 'SFiles', 'SysoFiles', 'EmbedFiles')
TARGETS = ['./runtime/cmd/nearmitra-core', './integrations/mcp']
CHANGED_BASE = {'internal/jsonrpc2/conn.go', 'mcp/cmd.go', 'mcp/transport.go'}
ADDED_PATCH = {'NEARMITRA_PATCH.md', 'internal/jsonrpc2/incoming_retirement_test.go',
               'mcp/incoming_limits.go', 'mcp/incoming_limits_test.go', 'mcp/incoming_transport_test.go'}
BYTE_BUDGET = 128 * 1024 * 1024
LOG_BUDGET = 64 * 1024 * 1024


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def sha(path):
    with Path(path).open('rb') as source:
        return hashlib.file_digest(source, 'sha256').hexdigest()


def inside(path, owner):
    return path.resolve().is_relative_to(owner.resolve())


def regular(path, owner):
    require(inside(path, owner), 'Input escaped its public owner: ' + str(path))
    info = path.lstat()
    require(not path.is_symlink() and not getattr(info, 'st_file_attributes', 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT,
            'Reparse/symlink input rejected: ' + str(path))


def files(owner):
    regular(owner, owner)
    for parent, directories, names in os.walk(owner, followlinks=False):
        for name in directories + names:
            regular(Path(parent) / name, owner)
        for name in names:
            path = Path(parent) / name
            require(path.is_file(), 'Nonregular source input')
            yield path


def hashes(owner):
    return {path.relative_to(owner).as_posix(): sha(path) for path in sorted(files(owner))}


def logical_bytes(owner):
    return sum(path.stat().st_size for path in files(owner)) if owner.exists() else 0


def stream_json(text):
    decoder, position, result = json.JSONDecoder(), 0, []
    while position < len(text):
        while position < len(text) and text[position].isspace():
            position += 1
        if position < len(text):
            value, position = decoder.raw_decode(text, position)
            result.append(value)
    return result


class Analysis:
    def __init__(self, args):
        self.go = Path(args.go or os.environ.get('NEARMITRA_GO') or ROOT / 'build/p7-tools/go1.26.12/go/bin/go.exe').resolve()
        self.scanner = Path(args.scanner or os.environ.get('NEARMITRA_GOVULNCHECK') or ROOT / 'build/p7-tools/bin/govulncheck.exe').resolve()
        stamp = time.strftime('%Y%m%d-%H%M%S') + '-' + uuid.uuid4().hex[:8]
        self.out = Path(args.output or os.environ.get('NEARMITRA_SDK_SECURITY_OUTPUT') or
                        ROOT / ('build/repository-migration-20261214/sdk-security/' + stamp)).resolve()
        require(not self.out.exists(), 'Preserve existing analysis; use a fresh output root')
        self.out.mkdir(parents=True)
        self.snapshot = self.out / 'snapshot'
        self.snapshot.mkdir()
        self.sdk = ROOT / 'third_party/mcp-go-sdk'
        self.vendor_sdk = self.snapshot / ('vendor/' + SDK_ID)
        self.profile = self.out / 'profile'
        self.profile.mkdir()
        self.temp = Path(tempfile.gettempdir()) / ('NearMitra-Mapped-SDK-' + stamp)
        require(not self.temp.exists(), 'Fresh owned temporary root required')
        self.temp.mkdir()
        self.token = uuid.uuid4().hex
        (self.temp / 'owner.json').write_text(json.dumps({'owner': self.token, 'purpose': 'mapped-sdk-analysis'}), encoding='utf-8')
        self.record('owner.json', {'owner': self.token, 'purpose': 'BASE+PATCH mapped source analysis only',
                                  'temporaryRoot': str(self.temp), 'applicationWritesAuthorized': False})
        original_env = os.environ.copy()
        home = Path(original_env.get('USERPROFILE') or Path.home())
        gopath = original_env.get('GOPATH') or str(home / 'go')
        self.env = {key: value for key, value in original_env.items() if not key.startswith('NEARMITRA_')}
        self.env.update({'GOROOT': str(self.go.parent.parent), 'GOENV': 'off', 'GOTOOLCHAIN': 'local', 'GOWORK': 'off',
                         'GOTELEMETRY': 'off', 'GOPROXY': 'off', 'GOSUMDB': 'off', 'GOPRIVATE': '', 'GONOPROXY': '',
                         'GONOSUMDB': '', 'GOFLAGS': '-mod=readonly', 'GOOS': 'windows', 'GOARCH': 'amd64',
                         'CGO_ENABLED': '0', 'GOMAXPROCS': '4', 'GIT_TERMINAL_PROMPT': '0',
                         'USERPROFILE': str(self.profile), 'APPDATA': str(self.profile / 'AppData/Roaming'),
                         'LOCALAPPDATA': str(self.profile / 'AppData/Local'), 'TEMP': str(self.temp), 'TMP': str(self.temp),
                         'GOPATH': gopath, 'GOMODCACHE': original_env.get('GOMODCACHE') or str(Path(gopath) / 'pkg/mod'),
                         'GOCACHE': original_env.get('GOCACHE') or str(home / 'AppData/Local/go-build' if os.name == 'nt' else home / '.cache/go-build'),
                         'GOVULNDB': 'https://vuln.go.dev', 'PATH': str(self.go.parent) + os.pathsep + original_env.get('PATH', '')})
        for suffix in ['AppData/Roaming', 'AppData/Local']:
            (self.profile / suffix).mkdir(parents=True)
        require(not original_env.get('GOEXPERIMENT') and not original_env.get('GODEBUG'), 'Inherited Go experiment/debug override')
        self.commands = []
        self.originals = {}
        self.sdk_hashes = {}
        self.cache_go_mods = {}

    def record(self, name, value):
        target = self.out / name
        require(inside(target, self.out) and not target.exists(), 'Preserve earlier analysis record')
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(json.dumps(value, indent=2, ensure_ascii=False) + '\n', encoding='utf-8')

    def command(self, label, argv, cwd=None, vendor=False, timeout=180, allow_nonzero=False):
        env = self.env.copy()
        if vendor:
            env['GOFLAGS'] = '-mod=vendor'
        stdout, stderr = self.out / (label + '.stdout'), self.out / (label + '.stderr')
        require(not stdout.exists() and not stderr.exists(), 'Keep prior command logs')
        started = time.monotonic()
        reason = None
        with stdout.open('xb') as out, stderr.open('xb') as err:
            process = subprocess.Popen([str(value) for value in argv], cwd=cwd or self.snapshot, env=env,
                                       stdout=out, stderr=err, shell=False,
                                       creationflags=subprocess.CREATE_NO_WINDOW if os.name == 'nt' else 0)
            while process.poll() is None:
                if time.monotonic() - started > timeout:
                    reason = 'owned command deadline exceeded'
                elif stdout.stat().st_size + stderr.stat().st_size > LOG_BUDGET:
                    reason = 'command log ceiling exceeded'
                if reason:
                    if os.name == 'nt':
                        subprocess.run(['taskkill', '/PID', str(process.pid), '/T', '/F'], capture_output=True,
                                       creationflags=subprocess.CREATE_NO_WINDOW, timeout=15)
                    else:
                        process.kill()
                    break
                time.sleep(0.1)
            code = process.wait(timeout=20)
        row = {'label': label, 'command': [str(value) for value in argv], 'cwd': str(cwd or self.snapshot),
               'exitCode': code, 'seconds': round(time.monotonic() - started, 3), 'watchdogReason': reason}
        self.commands.append(row)
        self.record(label + '-command.json', row)
        raw, error = stdout.read_text(encoding='utf-8-sig'), stderr.read_text(encoding='utf-8-sig')
        if reason or code != 0 or error.strip():
            # These commands only inspect the reviewed public source/tool scope.
            # JSON escaping prevents child output becoming workflow commands;
            # keep bounded diagnostics visible when hosted runner files expire.
            print(json.dumps({'commandDiagnostic': label, 'exitCode': code,
                              'watchdogReason': reason, 'stdoutTail': raw[-8192:],
                              'stderrTail': error[-8192:]}, ensure_ascii=True), flush=True)
        require(not reason and (code == 0 or allow_nonzero), label + ' failed; actual logs retained')
        require(not error.strip(), label + ' stderr retained; coverage stays open')
        return raw, row

    def preflight(self):
        require(os.name == 'nt', 'This exact current mapping targets Windows/amd64')
        require(self.go.is_file() and sha(self.go) == GO_WINDOWS_SHA, 'Approved Go 1.26.12 executable hash mismatch')
        require(self.scanner.is_file(), 'Existing pinned scanner must be provisioned explicitly')
        if not os.environ.get('GITHUB_ACTIONS'):
            require(sha(self.scanner) == LOCAL_SCANNER_SHA, 'Existing approved scanner hash mismatch')
        telemetry, _ = self.command('telemetry-directory', [self.go, 'env', 'GOTELEMETRYDIR'], cwd=self.out, timeout=30)
        require(inside(Path(telemetry.strip()), self.profile), 'Telemetry directory escaped owned profile')
        self.command('telemetry-off', [self.go, 'telemetry', 'off'], cwd=self.out, timeout=30)
        version, _ = self.command('go-version', [self.go, 'version'], cwd=self.out, timeout=30)
        require(version.strip() == 'go version go1.26.12 windows/amd64', 'Wrong analysis compiler')
        info, _ = self.command('scanner-build-info', [self.go, 'version', '-m', self.scanner], cwd=self.out, timeout=30)
        require(re.search(r'(?m)^\s*mod\s+golang.org/x/vuln\s+v1\.11\.0\s+h1:', info), 'Wrong scanner module/version')
        raw, _ = self.command('go-environment', [self.go, 'env', '-json', 'GOTELEMETRY', 'GOTELEMETRYDIR', 'GOMODCACHE',
                              'GOCACHE', 'GOROOT', 'GOPROXY', 'GOSUMDB', 'GOOS', 'GOARCH', 'CGO_ENABLED'], cwd=self.out, timeout=30)
        observed = json.loads(raw)
        require(observed['GOTELEMETRY'] == 'off' and observed['GOPROXY'] == observed['GOSUMDB'] == 'off', 'Offline/process-local environment mismatch')
        self.record('tool-provenance.json', {'goSHA256': sha(self.go), 'scannerSHA256': sha(self.scanner),
                                           'scannerVersion': 'v1.11.0', 'environment': observed, 'globalSettingsChanged': False})

    def supported_graph(self, packages):
        names = {package.get('ImportPath', '') for package in packages}
        require({self.module + target[1:] for target in TARGETS} <= names, 'Both supported entry targets required')
        forbidden = [self.module + '/apps/windows', self.module + '/transports/']
        require(not any(name == forbidden[0] or name.startswith(forbidden[0] + '/') or name.startswith(forbidden[1]) or
                        name == 'archive/zip' for name in names), 'Graph selected graphical/deferred/private integration')
        for package in packages:
            require(not package.get('Error') and not package.get('DepsErrors'), 'Package loader error is a coverage gap')

    def package_graph(self, label, cwd, vendor=False):
        raw, _ = self.command(label, [self.go, 'list', '-deps', '-compiled', '-json', *TARGETS], cwd=cwd, vendor=vendor)
        result = stream_json(raw)
        self.supported_graph(result)
        return result

    def chosen_files(self, package):
        directory = Path(package['Dir'])
        for field in FIELDS:
            for name in package.get(field, []):
                path = Path(name)
                path = path if path.is_absolute() else directory / path
                require(inside(path, directory), 'Selected generated/outside-package file requires review')
                yield field, path, path.relative_to(directory).as_posix()

    def assert_originals(self):
        for name, digest in self.originals.items():
            require(sha(ROOT / name) == digest, 'Actual selected application source drift: ' + name)
        require(hashes(self.sdk) == self.sdk_hashes, 'Actual local SDK source changed')
        for name, digest in self.cache_go_mods.items():
            require(sha(Path(name)) == digest, 'Cached module go.mod changed')

    def prepare(self):
        mod = (ROOT / 'go.mod').read_bytes()
        module = re.search(rb'(?m)^module ([^\r\n ]+)', mod)
        require(module and re.search(rb'(?m)^go 1\.25\.0\r?$', mod), 'Application module/minimum mismatch')
        self.module = module.group(1).decode('ascii')
        actual = self.package_graph('actual-selected-packages', ROOT)
        self.sdk_hashes = hashes(self.sdk)
        require(len(self.sdk_hashes) == 234, 'Exact reviewed 234-file SDK subtree required')
        self.originals = {'go.mod': sha(ROOT / 'go.mod'), 'go.sum': sha(ROOT / 'go.sum')}
        for package in actual:
            if not package['ImportPath'].startswith(self.module + '/'):
                continue
            for _, path, _ in self.chosen_files(package):
                regular(path, ROOT)
                name = path.relative_to(ROOT).as_posix()
                require(not name.endswith('.local.go') and 'firebase_config.local.go' not in name and
                        not any(part in {'.git', '.aws', '.codex', '.agents', 'build', 'transports', 'third_party'} for part in path.relative_to(ROOT).parts),
                        'Private/deferred source must never be read/copied/hashed')
                self.originals[name] = sha(path)
        require(sum((ROOT / name).stat().st_size for name in self.originals) + logical_bytes(self.sdk) < BYTE_BUDGET,
                'Selected source plus SDK exceeds analysis budget')
        for name, digest in self.originals.items():
            source, target = ROOT / name, self.snapshot / name
            require(sha(source) == digest and inside(target, self.snapshot), 'Source drift or unsafe snapshot path')
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, target)
        replacement = re.compile(rb'(?m)^replace github\.com/modelcontextprotocol/go-sdk => \./third_party/mcp-go-sdk\r?\n')
        updated, count = replacement.subn(b'', mod)
        require(count == 1 and SDK_SUM in (ROOT / 'go.sum').read_text(encoding='utf-8'), 'Exactly pinned SDK replacement/checksum required')
        (self.snapshot / 'go.mod').write_bytes(updated)
        snapshot_mods = {name: sha(self.snapshot / name) for name in ['go.mod', 'go.sum']}
        raw, _ = self.command('official-sdk-cache', [self.go, 'mod', 'download', '-json', SDK_ID + '@' + SDK_VERSION])
        base = json.loads(raw)
        require(base.get('Path') == SDK_ID and base.get('Version') == SDK_VERSION and base.get('Sum') == SDK_SUM and not base.get('Error'),
                'Verified existing official SDK base unavailable offline')
        self.command('verify-official-module-cache', [self.go, 'mod', 'verify'])
        base_dir = Path(base['Dir'])
        require(inside(base_dir, Path(self.env['GOMODCACHE'])), 'Official cached base outside module cache')
        base_hashes = hashes(base_dir)
        require(len(base_hashes) == 229 and set(base_hashes) <= set(self.sdk_hashes), 'Official 229-file base inventory mismatch')
        changed = {name for name, digest in base_hashes.items() if self.sdk_hashes[name] != digest}
        added = set(self.sdk_hashes) - set(base_hashes)
        require(changed == CHANGED_BASE and added == ADDED_PATCH, 'Unreviewed SDK base/patch paths differ')
        self.record('prepare.json', {'scope': 'Actual Windows Core+MCP selected public source/embeds only', 'patterns': TARGETS,
                                    'actualPackageCount': len(actual), 'actualPublicSourceHashes': self.originals,
                                    'localSDKHashes': self.sdk_hashes, 'officialBase': base, 'officialBaseHashes': base_hashes,
                                    'changedBasePaths': sorted(changed), 'addedPatchPaths': sorted(added),
                                    'privateSourceReadCopiedHashed': False, 'productionWrites': 0})
        raw, _ = self.command('analysis-module-graph', [self.go, 'list', '-m', '-json', 'all'])
        graph = stream_json(raw)
        require(not any(entry.get('Replace') for entry in graph), 'Unexpected replacement in analysis module graph')
        conservative = logical_bytes(self.snapshot) + logical_bytes(self.sdk)
        for entry in graph:
            if not entry.get('Main') and entry.get('Dir'):
                owner = Path(entry['Dir'])
                require(inside(owner, Path(self.env['GOMODCACHE'])), 'Dependency source outside existing module cache')
                conservative += logical_bytes(owner)
                require(conservative <= BYTE_BUDGET, 'Conservative vendor-source preflight exceeds 128 MiB')
                if (owner / 'go.mod').is_file():
                    self.cache_go_mods[str(owner / 'go.mod')] = sha(owner / 'go.mod')
        self.record('vendor-preflight.json', {'budgetBytes': BYTE_BUDGET, 'conservativeLogicalBytes': conservative,
                                            'cachedGoModHashes': self.cache_go_mods, 'dependencyDownloads': 0})
        self.command('go-mod-vendor', [self.go, 'mod', 'vendor'])
        require(all(sha(self.snapshot / name) == digest for name, digest in snapshot_mods.items()), 'Vendor changed analysis dependency selection')
        modules_text = (self.snapshot / 'vendor/modules.txt').read_text(encoding='utf-8')
        require(re.search(r'(?m)^# github\.com/modelcontextprotocol/go-sdk v1\.9\.1$', modules_text) and '=>' not in modules_text,
                'Vendor base identity not established')
        official_vendor = hashes(self.vendor_sdk)
        require(set(official_vendor) <= set(base_hashes) and all(base_hashes[name] == digest for name, digest in official_vendor.items()),
                'Official vendor source differs from checksum-verified cached base')
        require(logical_bytes(self.snapshot) + logical_bytes(self.sdk) <= BYTE_BUDGET, 'SDK overlay budget exceeded')
        for name, digest in self.sdk_hashes.items():
            source, target = self.sdk / name, self.vendor_sdk / name
            regular(source, self.sdk)
            require(inside(target, self.vendor_sdk) and sha(source) == digest, 'Unsafe overlay or local SDK drift')
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, target)
        require(hashes(self.vendor_sdk) == self.sdk_hashes, 'Analysis SDK overlay is not exact local source')
        self.assert_originals()
        self.snapshot_hashes = hashes(self.snapshot)
        self.record('vendor.json', {'officialSDKBeforeOverlayHashes': official_vendor, 'exactLocalSDKHashes': self.sdk_hashes,
                                   'snapshotHashes': self.snapshot_hashes, 'snapshotBytes': logical_bytes(self.snapshot),
                                   'identity': 'BASE v1.9.1 + exact NearMitra patch; not unmodified upstream provenance'})
        return actual

    def parity(self, actual):
        selected = self.package_graph('mapped-selected-packages', self.snapshot, vendor=True)
        fresh_actual = self.package_graph('actual-selected-packages-recheck', ROOT)
        self.assert_originals()
        require({entry['ImportPath'] for entry in actual} == {entry['ImportPath'] for entry in fresh_actual}, 'Actual package closure changed')

        def normalized(packages):
            imports, sources, versions = {}, {}, {}
            for package in packages:
                name = package['ImportPath']
                imports[name] = sorted(package.get('Imports', []))
                module = package.get('Module') or {}
                versions[name] = {'path': module.get('Path'), 'version': module.get('Version')}
                for field, path, relative in self.chosen_files(package):
                    if name.startswith(self.module + '/'):
                        owner = ROOT if packages is fresh_actual else self.snapshot
                        rel = path.relative_to(owner).as_posix()
                        require(rel in self.originals, 'Unmapped selected application file; no read permitted')
                        regular(path, owner)
                    elif name.startswith(SDK_ID + '/'):
                        owner = self.sdk if packages is fresh_actual else self.vendor_sdk
                        regular(path, owner)
                        rel = path.relative_to(owner).as_posix()
                        require(self.sdk_hashes.get(rel) == sha(path), 'Selected SDK source differs from exact overlay')
                    else:
                        regular(path, Path(package['Dir']))
                    sources[name + '|' + field + '|' + relative] = sha(path)
            return imports, sources, versions

        ai, af, av = normalized(fresh_actual)
        si, sf, sv = normalized(selected)
        gaps = {'packages': sorted(set(ai) ^ set(si)),
                'imports': [name for name in sorted(set(ai) | set(si)) if ai.get(name) != si.get(name)],
                'sources': [name for name in sorted(set(af) | set(sf)) if af.get(name) != sf.get(name)],
                'moduleVersions': [name for name in sorted(set(av) | set(sv)) if av.get(name) != sv.get(name)]}
        sdk_packages = [package for package in selected if package['ImportPath'].startswith(SDK_ID + '/')]
        require(sdk_packages and all((package.get('Module') or {}).get('Path') == SDK_ID and
                                    package['Module'].get('Version') == SDK_VERSION and not package['Module'].get('Replace') and
                                    inside(Path(package['Dir']), self.vendor_sdk) for package in sdk_packages),
                'Mapped loader did not select exact base-version SDK overlay')
        self.record('source-parity.json', {'status': 'PASS exact compiled package/source/import/module parity' if not any(gaps.values()) else 'COVERAGE GAP OPEN',
                                          'actualPackages': len(ai), 'mappedPackages': len(si), 'allSelectedSourceFieldEntries': len(af),
                                          'uniquePublicAppFiles': len(self.originals) - 2,
                                          'selectedSDKPackages': len(sdk_packages),
                                          'uniqueSelectedSDKFiles': len({key.split('|', 2)[0] + '/' + key.split('|', 2)[2] for key in af if key.startswith(SDK_ID + '/')}),
                                          'gaps': gaps, 'actualSourceHashes': af, 'mappedSourceHashes': sf,
                                          'actualImports': ai, 'mappedImports': si, 'privateContentsReadCopiedHashed': False})
        require(not any(gaps.values()), 'Mapped source/loader coverage gap; do not claim clearance')
        require(hashes(self.snapshot) == self.snapshot_hashes, 'Loader changed analysis source')

    def scan(self):
        raw, command = self.command('mapped-govulncheck', [self.scanner, '-json', *TARGETS], vendor=True, timeout=300, allow_nonzero=True)
        events = stream_json(raw)
        configurations = [event['config'] for event in events if 'config' in event]
        sboms = [event['SBOM'] for event in events if 'SBOM' in event]
        errors = [event for event in events if 'error' in event]
        findings = [event['finding'] for event in events if 'finding' in event]
        ids = sorted({finding.get('osv', finding.get('OSV', 'UNKNOWN')) for finding in findings})
        require(configurations and sboms, 'Missing scanner configuration/SBOM; actual output retained')
        config = configurations[0]
        identities = [module for sbom in sboms for module in sbom.get('modules', []) if module.get('path') == SDK_ID]
        identity = bool(identities) and all(module.get('version') == SDK_VERSION for module in identities)
        config_ok = config.get('scanner_version') == 'v1.11.0' and config.get('scanner_name') == 'govulncheck' and \
                    config.get('go_version') == 'go1.26.12' and config.get('db') == 'https://vuln.go.dev' and config.get('scan_mode') == 'source'
        self.assert_originals()
        require(hashes(self.snapshot) == self.snapshot_hashes, 'Scanner changed mapped source')
        self.record('scan-result.json', {'status': 'PASS scoped mapped source scan' if command['exitCode'] == 0 and identity and config_ok and not errors and not findings else 'FAIL/open mapped source scan',
                                         'analysisSource': 'Checksum-verified BASE SDK v1.9.1 + exact actual NearMitra patch; not unmodified official provenance',
                                         'SDKIdentityInAnalysisSBOM': identities, 'identityVerified': identity,
                                         'findingIDs': ids, 'findingRecords': len(findings), 'scannerErrors': errors,
                                         'configuration': config, 'rawOSVMetadataRecords': sum('osv' in event for event in events),
                                         'actualSDKBinaryAttribution': 'OPEN/separate: actual local replacement remains devel; this is not binary identity or exploit proof',
                                         'unknownPatchBugsNativeLegalDeployedClearance': False,
                                         'sourceParitySHA256': sha(self.out / 'source-parity.json'),
                                         'productionWrites': 0, 'dependencyDownloads': 0, 'newToolsInstalled': False,
                                         'privateSourceReadCopiedHashed': False, 'analysisSnapshotBytes': logical_bytes(self.snapshot)})
        require(command['exitCode'] == 0 and identity and config_ok and not errors and not findings, 'Actual finding/error/identity gap retained; not a clean gate')

    def finish(self, ok, error):
        marker = self.temp / 'owner.json'
        retired = marker.is_file() and json.loads(marker.read_text(encoding='utf-8')).get('owner') == self.token and list(self.temp.iterdir()) == [marker]
        if retired:
            marker.unlink()
            self.temp.rmdir()
        result = {'status': 'PASS current mapped BASE+PATCH source analysis' if ok and retired else 'FAIL/open analysis retained',
                  'error': error, 'commands': self.commands, 'temporaryRootRetired': retired,
                  'sourceTargets': TARGETS, 'productionSourceOrManifestWrites': 0, 'dependencyDownloads': 0,
                  'scope': 'Mapped public Windows Core/MCP source only; actual source/binary scans are separate. No private Firebase content, installed apps, hardware or Git mutation.'}
        self.record('result.json', result)
        print(json.dumps({'status': result['status'], 'error': error, 'evidence': str(self.out)}, indent=2), flush=True)
        return ok and retired


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--go', help='Existing approved Go executable; default NEARMITRA_GO or isolated repository tools')
    parser.add_argument('--scanner', help='Existing govulncheck1.11.0 executable; default NEARMITRA_GOVULNCHECK')
    parser.add_argument('--output', help='Fresh owned evidence root; existing roots are never overwritten')
    args = parser.parse_args()
    analysis = Analysis(args)
    ok, error = False, None
    try:
        analysis.preflight()
        actual = analysis.prepare()
        analysis.parity(actual)
        analysis.scan()
        ok = True
    except Exception as exc:
        error = str(exc)
    return 0 if analysis.finish(ok, error) else 1


if __name__ == '__main__':
    raise SystemExit(main())
