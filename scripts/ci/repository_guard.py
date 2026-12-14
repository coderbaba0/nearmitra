"""Limited current-source safeguards; never prints matched credential contents.

Reads tracked and nonignored public working-tree files. Ignored private files and
Git history are not opened. This is neither a complete secret scanner nor a
security clearance: findings require review, and absence of matches has limits.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import subprocess

ROOT = Path(__file__).resolve().parents[2]
MAX_SOURCE_BYTES = 16 * 1024 * 1024
FORBIDDEN_SUFFIXES = {'.exe', '.dll', '.so', '.dylib', '.o', '.a', '.syso', '.class', '.jar',
                      '.zip', '.7z', '.tar', '.apk', '.aab', '.p12', '.pfx', '.jks', '.keystore',
                      '.key', '.pem', '.sqlite', '.sqlite3', '.db', '.log'}
PRIVATE_NAMES = {'google-services.json', 'googleservice-info.plist', 'wan_config.json',
                 'firebase_options.local.dart', 'firebase_config.local.go', 'firebase.local.json',
                 'local.properties', 'flutter-local.bat', 'run-local.ps1', '.firebaserc'}
GENERATED_COMPONENTS = {'.dart_tool', '.gradle', '.kotlin', 'node_modules', '.venv', '__pycache__'}
PATTERNS = {
    'private-key-pem': re.compile(rb'-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----'),
    'github-token': re.compile(rb'\b(?:gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{40,})\b'),
    'aws-access-key-id': re.compile(rb'\b(?:AKIA|ASIA)[A-Z0-9]{16}\b'),
    'google-api-key': re.compile(rb'\bAIza[A-Za-z0-9_-]{35}\b'),
    'slack-token': re.compile(rb'\bxox[baprs]-[A-Za-z0-9-]{20,}\b'),
}

# Existing tracked build inputs, preserved across the approved mechanical moves.
# These exceptions do not apply to generated app executables or credentials.
KNOWN_BINARY_INPUTS = {
    'apps/windows/rsrc_windows_amd64.syso': 'baad14b9d4b76a112be5237e41e5a006d6bc4adfdbfd1f62b4d6a46db17c6883',
    'apps/windows/installer/rsrc_windows_amd64.syso': 'baad14b9d4b76a112be5237e41e5a006d6bc4adfdbfd1f62b4d6a46db17c6883',
    'apps/android/android/gradle/wrapper/gradle-wrapper.jar': '16caeaf66d57a0d1d2087fef6a97efa62de8da69afa5b908f40db35afc4342da',
}


def path_rules(name: str) -> list[str]:
    path = PurePosixPath(name)
    lower_parts = tuple(part.lower() for part in path.parts)
    filename = path.name.lower()
    rules = []
    if path.is_absolute() or '..' in path.parts or '\\' in name or ':' in name:
        rules.append('unsafe-repository-path')
    if lower_parts[:1] in [('.git',), ('.codex',), ('.agents',), ('.aws',)]:
        rules.append('private-development-directory')
    if filename in PRIVATE_NAMES or (filename == 'firebase.json' and lower_parts in [('firebase.json',), ('apps', 'android', 'firebase.json')]):
        rules.append('private-local-configuration')
    if filename == '.env' or (filename.startswith('.env.') and filename not in {'.env.example', '.env.sample', '.env.template'}):
        rules.append('private-environment-file')
    if any(part in GENERATED_COMPONENTS for part in lower_parts) or lower_parts[:1] in [('build',), ('release_apks',)]:
        rules.append('generated-or-local-directory')
    if path.suffix.lower() in FORBIDDEN_SUFFIXES and name not in KNOWN_BINARY_INPUTS:
        rules.append('credential-database-log-or-generated-artifact')
    return rules


def content_rules(data: bytes) -> list[str]:
    if data.startswith((b'\xff\xfe', b'\xfe\xff')):
        data = data.decode('utf-16').encode('utf-8')
    return [name for name, pattern in PATTERNS.items() if pattern.search(data)]


def boundary_controls() -> None:
    for name in ['apps/android/lib/firebase_options.local.dart', 'apps/android/android/local.properties',
                 'apps/windows/run-local.ps1', 'apps/android/android/.kotlin/errors/example.log', 'build/out.exe']:
        assert path_rules(name), 'Private/generated path control failed'
    for name in ['config/firebase-emulator/firebase.json', 'config/firebase.example.json',
                 'apps/android/lib/firebase_options.dart', 'apps/windows/rsrc_windows_amd64.syso',
                 'third_party/mcp-go-sdk/mcp/transport_test.go']:
        assert not path_rules(name), 'Public source path control failed'
    assert content_rules(b'-----BEGIN' + b' PRIVATE KEY-----') == ['private-key-pem']
    assert content_rules(('-----BEGIN' + ' PRIVATE KEY-----').encode('utf-16')) == ['private-key-pem']
    assert content_rules(b'ghp_' + b'A' * 36) == ['github-token']
    assert not content_rules(b'YOUR_API_KEY placeholder; use process-local configuration')


def inventory() -> tuple[list[str], list[str]]:
    result = subprocess.run(['git', 'ls-files', '--cached', '--others', '--exclude-standard', '-z'],
                            cwd=ROOT, check=True, capture_output=True)
    names = sorted({value.decode('utf-8') for value in result.stdout.split(b'\0') if value})
    existing = [name for name in names if (ROOT / name).is_file()]
    missing = [name for name in names if not (ROOT / name).exists()]
    return existing, missing


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--self-test', action='store_true', help='Run synthetic positive/negative boundary controls only')
    args = parser.parse_args()
    boundary_controls()
    if args.self_test:
        print(json.dumps({'status': 'PASS synthetic boundary controls', 'productionOrIgnoredFilesRead': False}))
        return 0
    names, missing = inventory()
    findings = []
    text_files = 0
    binary_files = 0
    binary_build_inputs = []
    for name in names:
        rules = path_rules(name)
        if rules:
            findings.append({'path': name, 'rules': rules, 'contentOpened': False})
            continue
        target = ROOT / name
        resolved = target.resolve()
        if target.is_symlink() or not resolved.is_relative_to(ROOT):
            findings.append({'path': name, 'rules': ['symlink-requires-explicit-review'], 'contentOpened': False})
            continue
        if path_rules(resolved.relative_to(ROOT).as_posix()):
            findings.append({'path': name, 'rules': ['resolved-private-or-generated-path'], 'contentOpened': False})
            continue
        if target.stat().st_size > MAX_SOURCE_BYTES:
            findings.append({'path': name, 'rules': ['large-source-requires-explicit-review'], 'contentOpened': False})
            continue
        data = resolved.read_bytes()
        if name in KNOWN_BINARY_INPUTS:
            if hashlib.sha256(data).hexdigest() != KNOWN_BINARY_INPUTS[name]:
                findings.append({'path': name, 'rules': ['tracked-binary-build-input-hash-changed']})
            else:
                binary_build_inputs.append(name)
            binary_files += 1
            continue
        if b'\0' in data and not data.startswith((b'\xff\xfe', b'\xfe\xff')):
            binary_files += 1
            continue
        text_files += 1
        rules = content_rules(data)
        if rules:
            digest = hashlib.sha256(data).hexdigest()
            findings.append({'path': name, 'rules': rules, 'fileSHA256': digest, 'matchedContentsPrinted': False})
    result = {'status': 'PASS limited current-source safeguards' if not findings else 'FAIL/open: review candidates',
              'publicFilesEnumerated': len(names), 'textFilesChecked': text_files, 'binaryFilesNotPatternScanned': binary_files,
              'findings': findings, 'unchangedBinaryBuildInputs': binary_build_inputs,
              'testKeySuppressions': 0,
              'missingTrackedPathCount': len(missing), 'missingTrackedPathExamples': missing[:10],
              'scope': 'Current tracked/nonignored public sources; filename and listed high-confidence patterns only. '
                       'No ignored-private reads, Git history scan, binary-key analysis or full security clearance.'}
    print(json.dumps(result, indent=2))
    return 1 if findings else 0


if __name__ == '__main__':
    raise SystemExit(main())
