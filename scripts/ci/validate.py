"""Repeatable public-source checks; no installs, signing, devices or global settings.

Select tools with NEARMITRA_GO/NEARMITRA_CC/NEARMITRA_GOVULNCHECK. Local defaults
reuse the maintainer-approved tools under ignored build/p7-tools. CI provisions
tools separately. Every command/result is retained in one owned evidence root.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import time
import uuid

ROOT = Path(__file__).resolve().parents[2]
SDK = ["github.com/modelcontextprotocol/go-sdk/mcp", "github.com/modelcontextprotocol/go-sdk/internal/jsonrpc2"]
OFF = ["AUDIO_HARDWARE_TEST", "AUDIO_SESSION_TEST", "AUDIO_DEFAULT_SWITCH_TEST", "AUDIO_ACTIVITY_LIVE_TEST",
       "OLLAMA_LIVE_TEST", "EXPLORER_TEST", "TRAY_LIFECYCLE_TEST", "P7_WORKLOAD_METRICS"]
WINDOWS_GO_SHA = {"1.26.12": "a8fad7a4f4d426b19d6b2e6def4f2b244f1829aabfc68c80ea315e59f6210665",
                  "1.25.0": "5c08733f77c624dd4b34bc157626656ef2485de987a8495a4b804cbb91f01726"}
CC_SHA = "5d91a60781895139ee2b37bf19c91ae5cae13f3ec1a16d4c04df13e5dd080dac"

def sha(path):
    with Path(path).open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()

def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def diagnostic_text(value, budget, tail=False):
    """Bound escaped JSON bytes, including non-ASCII test output."""
    value = value[-budget:] if tail else value[:budget]
    low, high = 0, len(value)
    while low < high:
        size = (low + high + 1) // 2
        part = value[-size:] if tail else value[:size]
        if len(json.dumps(part, ensure_ascii=True)) - 2 <= budget:
            low = size
        else:
            high = size - 1
    return (value[-low:] if tail else value[:low]) if low else ""


def diagnostic_rows(values, count, budget):
    rows, clipped = [], False
    for value in values[:count]:
        if isinstance(value, dict):
            row = {key: diagnostic_text(item, 512) if isinstance(item, str) else item
                   for key, item in value.items()}
        else:
            row = diagnostic_text(value, 512)
        clipped |= row != value
        if len(json.dumps(rows + [row], ensure_ascii=True)) > budget:
            break
        rows.append(row)
    return rows, clipped or len(rows) != len(values)


def go_failure_diagnostics(events):
    """Keep package-only crashes/races visible without exporting full logs."""
    failures = [event for event in events if event.get("Action") in ["fail", "build-fail"]]
    packages = sorted({event["Package"] for event in failures if event.get("Package")})
    failed = set(packages)
    # A halt-on-error race or panic may exit before a named Test fail event.
    # Preserve all output in the failed package, including named-test events.
    output = [event for event in events
              if event.get("Action") == "build-output" or
              (event.get("Action") == "output" and
               (not failed or event.get("Package") in failed))]
    diagnostic = "".join(event.get("Output", "") for event in output)
    streams, latest_output = {}, {}
    for index, event in enumerate(output):
        key = (event.get("Package", ""), event.get("Test", ""))
        streams.setdefault(key, []).append(event.get("Output", ""))
        latest_output[key] = index
    # Reassemble fragmented Output events before finding failure markers. Keep
    # the marker separately so a long stack cannot push its cause out of tail.
    contexts = []
    for (package, test), chunks in streams.items():
        text = "".join(chunks)
        for marker in ["WARNING: DATA RACE", "panic:", "fatal error:", "--- FAIL:",
                       "race detected during execution", "build failed"]:
            at = text.rfind(marker)
            if at >= 0:
                contexts.append((latest_output[(package, test)], at,
                                 "Package: " + diagnostic_text(package, 512) +
                                 "\nTest: " + diagnostic_text(test, 512) + "\n" +
                                 text[max(0, at - 256):at + 1536]))
    failure_rows, failure_clipped = diagnostic_rows(
        [{key: event[key] for key in ["Action", "Package", "Test", "Elapsed", "FailedBuild"] if key in event}
         for event in failures], 128, 16384)
    package_rows, package_clipped = diagnostic_rows(packages, 64, 8192)
    # Observed recent run events, not an authoritative inventory of active tests.
    running = [{key: event[key] for key in ["Package", "Test"] if key in event}
               for event in events if event.get("Action") == "run" and event.get("Test") and
               (not failed or event.get("Package") in failed)]
    running_rows, _ = diagnostic_rows(list(reversed(running))[:32], 32, 8192)
    return {"failureEvents": failure_rows, "failureEventCount": len(failures),
            "failureEventsTruncated": failure_clipped,
            "failedPackages": package_rows, "failedPackageCount": len(packages),
            "failedPackagesTruncated": package_clipped,
            "lastRunningTests": list(reversed(running_rows)),
            "stdoutHead": diagnostic_text(diagnostic, 8192),
            "stdoutTail": diagnostic_text(diagnostic, 16384, tail=True),
            "failureContext": diagnostic_text("\n".join(text for _, _, text in sorted(contexts, reverse=True)), 8192)}


class Validation:
    def __init__(self, stage):
        self.stage = stage
        self.runner_sha256 = sha(Path(__file__))
        self.mode = os.environ.get("NEARMITRA_CI_MODE", "normal")
        self.expected = os.environ.get("NEARMITRA_EXPECTED_GO", "1.25.0" if self.mode == "minimum" else "1.26.12")
        self.go = Path(os.environ.get("NEARMITRA_GO") or ROOT / f"build/p7-tools/go{self.expected}/go/bin/go.exe")
        if not self.go.is_file():
            self.go = Path(shutil.which("go") or str(self.go))
        self.cc = Path(os.environ.get("NEARMITRA_CC") or ROOT / "build/p7-tools/compiler2.12.0/w64devkit/bin/gcc.exe")
        stamp = time.strftime("%Y%m%d-%H%M%S") + "-" + uuid.uuid4().hex[:8]
        self.out = Path(os.environ.get("NEARMITRA_VALIDATION_OUTPUT") or ROOT / f"build/repository-migration-20261214/validation/{stage}-{self.mode}-{stamp}").resolve()
        require(not self.out.exists(), "Preserve previous validation output")
        self.out.mkdir(parents=True)
        self.token = uuid.uuid4().hex
        (self.out / "owner.json").write_text(json.dumps({"purpose": "repository-migration-validation", "ownerToken": self.token}), encoding="utf-8")
        self.env = os.environ.copy()
        for key in list(self.env):
            if key.startswith("NEARMITRA_"):
                del self.env[key]
        # Resolve existing cache roots before substituting the synthetic profile.
        user = Path(os.environ.get("USERPROFILE") or Path.home())
        go_path = os.environ.get("GOPATH") or str(user / "go")
        self.env["GOPATH"] = go_path
        self.env["GOMODCACHE"] = os.environ.get("GOMODCACHE") or str(Path(go_path) / "pkg/mod")
        self.env["GOCACHE"] = os.environ.get("GOCACHE") or str(user / "AppData/Local/go-build" if os.name == "nt" else Path.home() / ".cache/go-build")
        # Windows runner TEMP may use an 8.3 alias. Production local-file guards
        # deliberately reject redirected/noncanonical input; create fixtures at
        # the resolved parent rather than weakening those guards for CI.
        temporary_parent = Path(tempfile.gettempdir())
        canonical_parent = temporary_parent.resolve(strict=True)
        self.temp = canonical_parent / ("NearMitra-Repository-Migration-" + stamp)
        self.temp.mkdir()
        (self.temp / "owner.json").write_text(json.dumps({"purpose": "repository-migration-validation", "ownerToken": self.token}), encoding="utf-8")
        print(json.dumps({"temporaryParent": str(temporary_parent),
                          "canonicalTemporaryParent": str(canonical_parent),
                          "ownedTemporaryRoot": str(self.temp)}), flush=True)
        profile = self.out / "profile"
        for rel in ["AppData/Local/Microsoft/Windows/PowerShell/ScheduledJobs", "AppData/Roaming"]:
            (profile / rel).mkdir(parents=True, exist_ok=True)
        self.env.update({"USERPROFILE": str(profile), "APPDATA": str(profile / "AppData/Roaming"),
                         "LOCALAPPDATA": str(profile / "AppData/Local"), "TEMP": str(self.temp), "TMP": str(self.temp),
                         "XDG_CONFIG_HOME": str(profile / ".config"),
                         "GOENV": "off", "GOTOOLCHAIN": "local", "GOTELEMETRY": "off", "GOWORK": "off",
                         "GOPROXY": "off", "GOSUMDB": "off", "GONOPROXY": "", "GONOSUMDB": "", "GOPRIVATE": "",
                         "GOFLAGS": "-mod=readonly", "GOMAXPROCS": "4", "CGO_ENABLED": "0", "GIT_TERMINAL_PROMPT": "0",
                         "NEARMITRA_TEST_EXTENSION_MULTICAST_IP": "", "NEARMITRA_HTTP_PROFILE_HOST_EXE": ""})
        for flag in OFF:
            self.env["NEARMITRA_" + flag] = "0"
        self.results = []

    def run(self, label, args, cwd=ROOT, timeout=900, env=None, tests=False, allow_findings=False):
        started = time.monotonic()
        with (self.out / (label + ".stdout")).open("wb") as o, (self.out / (label + ".stderr")).open("wb") as e:
            result = subprocess.run([str(a) for a in args], cwd=cwd, env=env or self.env, stdout=o, stderr=e,
                                    timeout=timeout, creationflags=subprocess.CREATE_NO_WINDOW if os.name == "nt" else 0)
        stdout = (self.out / (label + ".stdout")).read_bytes()
        stderr = (self.out / (label + ".stderr")).read_bytes()
        require(len(stdout) + len(stderr) <= 64 * 1024 * 1024, "Evidence log ceiling exceeded")
        record = {"label": label, "command": [str(a) for a in args], "cwd": str(cwd), "exitCode": result.returncode,
                  "seconds": round(time.monotonic() - started, 3), "stdout": label + ".stdout", "stderr": label + ".stderr"}
        if tests:
            events = [json.loads(line) for line in stdout.decode("utf-8-sig").splitlines() if line.strip()]
            record.update({"packages": sorted({v["Package"] for v in events if v.get("Action") == "pass" and not v.get("Test")}),
                           "topLevelPass": sum(v.get("Action") == "pass" and bool(v.get("Test")) and "/" not in v["Test"] for v in events),
                           "failureEvents": [v for v in events if v.get("Action") in ["fail", "build-fail"]],
                           "skipEvents": [v for v in events if v.get("Action") == "skip"],
                           "raceWarnings": (stdout + stderr).count(b"WARNING: DATA RACE")})
            # Retain this bounded synthetic probe matrix even when its own test
            # passes but another package test fails; hosted files are ephemeral.
            staging = [v.get("Output", "")[:1024] for v in events
                       if v.get("Action") == "output" and
                       v.get("Test") == "TestNativeConfigStagePreservesInheritedAccessBeforePayload" and
                       "native staging diagnostic:" in v.get("Output", "")]
            if staging:
                print(json.dumps({"nativeStagingDiagnostics": staging[-16:]}, ensure_ascii=True), flush=True)
            # test2json may split one long t.Log line across Output events.
            # Reassemble this exact test's bounded stream before selecting rows.
            inheritance_output = "".join(v.get("Output", "") for v in events
                                         if v.get("Action") == "output" and
                                         v.get("Test") == "TestNativeConfigReplacementInheritanceMechanisms")
            inheritance = [line[:2304] for line in inheritance_output.splitlines()
                           if any(marker in line for marker in
                                  ["native inheritance parent:", "native inheritance mechanism:"])]
            if inheritance:
                print(json.dumps({"nativeInheritanceDiagnostics": inheritance[-12:]}, ensure_ascii=True), flush=True)
        self.results.append(record)
        (self.out / (label + ".json")).write_text(json.dumps(record, indent=2) + "\n", encoding="utf-8")
        if result.returncode or (tests and (record["failureEvents"] or record["raceWarnings"])):
            # Hosted runners retire the local evidence directory. Surface bounded
            # command output before failing, without exporting profiles or env.
            diagnostic = {"stdoutTail": diagnostic_text(stdout.decode("utf-8-sig", errors="replace"), 32768, tail=True)}
            if tests:
                diagnostic = go_failure_diagnostics(events)
            print(json.dumps({"failedCommand": label, "exitCode": result.returncode,
                              **diagnostic,
                              "stderrTail": diagnostic_text(stderr.decode("utf-8-sig", errors="replace"), 16384, tail=True)},
                             ensure_ascii=True), flush=True)
        require(result.returncode == 0 or allow_findings, label + " failed; inspect " + str(self.out))
        if tests:
            require(bool(record["packages"]) and not record["failureEvents"] and record["raceWarnings"] == 0, "Failed test evidence retained")
        print(json.dumps({k: v for k, v in record.items() if k in ["label", "exitCode", "seconds", "topLevelPass"]}), flush=True)
        return stdout.decode("utf-8-sig"), stderr.decode("utf-8-sig"), record

    def tools(self):
        require(self.go.is_file(), "Existing approved Go executable required")
        require(not os.environ.get("GOEXPERIMENT") and not os.environ.get("GODEBUG"), "Remove inherited Go experiment/debug overrides for controlled validation")
        if os.name == "nt":
            require(self.expected in WINDOWS_GO_SHA and sha(self.go) == WINDOWS_GO_SHA[self.expected], "Go executable provenance mismatch")
        self.env["GOROOT"] = str(self.go.resolve().parents[1])
        self.env["PATH"] = str(self.go.parent) + os.pathsep + self.env.get("PATH", "")
        version, _, _ = self.run("go-version", [self.go, "version"], timeout=30)
        require(version.strip().startswith("go version go" + self.expected + " "), "Exact Go compiler version mismatch")
        before, _, _ = self.run("telemetry-owner", [self.go, "env", "-json", "GOTELEMETRYDIR"], timeout=30)
        telemetry = Path(json.loads(before)["GOTELEMETRYDIR"]).resolve()
        require(telemetry.is_relative_to(self.out.resolve()), "Refuse changing a telemetry configuration outside this owned profile")
        self.run("telemetry-off", [self.go, "telemetry", "off"], timeout=30)
        actual, _, _ = self.run("go-environment", [self.go, "env", "-json", "GOTELEMETRY", "GOTELEMETRYDIR", "GOENV", "GOROOT", "GOFLAGS", "GOPROXY", "GOSUMDB", "CGO_ENABLED", "CC"], timeout=30)
        require(json.loads(actual)["GOTELEMETRY"] == "off", "Owned-profile Go telemetry disable did not apply")

    def race(self):
        require(os.name == "nt", "Windows race lane requires Windows")
        require(self.cc.is_file() and sha(self.cc) == CC_SHA, "Pinned Windows compiler required")
        self.env.update({"CGO_ENABLED": "1", "CC": str(self.cc), "GORACE": "halt_on_error=1 exitcode=66"})
        self.env["PATH"] = str(self.cc.parent) + os.pathsep + self.env["PATH"]
        lib, _, _ = self.run("race-compiler", [self.cc, "--print-file-name=libsynchronization.a"], timeout=30)
        require(Path(lib.strip()).is_file(), "Windows race compiler synchronization library absent")

    def ports(self):
        if os.name == "nt":
            self.run("fixture-ports", ["powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
                     "if(@(Get-NetTCPConnection -State Listen -ErrorAction Stop|Where-Object {$_.LocalPort -in 43880,43889}).Count){exit 3}"], timeout=20)

    def prepare_installer(self):
        require(os.name == "nt", "Actual desktop embed preparation requires Windows")
        # A real current executable is required; never replace the payload with a stub.
        payload = ROOT / "apps/windows/installer/NearMitra.exe"
        release = ROOT / "build/windows-release/NearMitra.exe"
        release.parent.mkdir(parents=True, exist_ok=True)
        self.run("desktop-test-payload", [self.go, "build", "-trimpath", "-ldflags=-H windowsgui -s -w", "-o", payload, "./apps/windows"], timeout=180)
        shutil.copyfile(payload, release)
        self.payload = {"path": str(payload.relative_to(ROOT)), "sha256": sha(payload),
                        "releaseComparisonPath": str(release.relative_to(ROOT)), "purpose": "unsigned real compilation/test input; no installer signing or packaging"}

    def go_tests(self, label, packages, race=False, timeout=900, run=None):
        args = [self.go, "test", "-json", "-p", "1", "-count=1", "-timeout=10m" if race else "-timeout=120s"]
        if race:
            args += ["-race", "-parallel=1"]
        if run:
            args += ["-run=" + run]
        args += packages
        return self.run(label, args, timeout=timeout, tests=True)

    def boundaries(self):
        targets = ["./core/..."]
        if os.name == "nt":
            targets += ["./runtime/resourcehost", "./runtime/cmd/nearmitra-core", "./integrations/cli/runtimeclient", "./integrations/mcp"]
        graph = {}
        for i, target in enumerate(targets):
            output, _, _ = self.run("graph-" + str(i), [self.go, "list", "-deps", "-f", "{{.ImportPath}}", target], timeout=120)
            graph[target] = sorted(set(output.splitlines()))
        forbidden = ["/apps/windows", "/providers/ai", "/providers/calling", "/providers/streaming", "/transports/", "/platform/windows/windowsaudio"]
        for target in targets[1:4]:
            selected = graph[target]
            require(not any(any(part in p for part in forbidden) or p == "archive/zip" for p in selected), "Independent Core integration boundary violated")
        if "./integrations/mcp" in graph:
            require(not any("/apps/windows" in p or "/transports/" in p or p == "archive/zip" for p in graph["./integrations/mcp"]), "MCP imports excluded UI/transport owner")
        direct, _, _ = self.run("core-direct-imports", [self.go, "list", "-f", '{{.ImportPath}} {{join .Imports ","}}', "./core/..."], timeout=120)
        for row in direct.splitlines():
            fields = row.split(" ", 1)
            imports = fields[1].split(",") if len(fields) > 1 else []
            for p in imports:
                require(not p.startswith("nearmitra-windows-app/") or p.startswith("nearmitra-windows-app/core/"), "Core imports another project layer")
                require(p not in ["syscall", "unsafe"] and not p.startswith("golang.org/x/sys"), "Core directly imported native implementation")
        (self.out / "dependency-graph.json").write_text(json.dumps(graph, indent=2) + "\n", encoding="utf-8")
        return graph

    def check_format(self):
        roots = ["core", "runtime", "platform", "transports", "protocols", "providers", "apps/windows", "integrations", "examples", "scripts/testing/legacy"]
        files = sorted({p for name in roots for p in (ROOT / name).rglob("*.go")})
        for index in range(0, len(files), 50):
            out, _, _ = self.run("gofmt-" + str(index // 50), [self.go.parent / ("gofmt.exe" if os.name == "nt" else "gofmt"), "-l", *files[index:index+50]], timeout=60)
            require(not out.strip(), "Go formatting differences require review")

    def javascript(self):
        node = Path(os.environ.get("NEARMITRA_NODE") or shutil.which("node") or "node")
        files = sorted({str(p.resolve()) for base in ["apps/windows", "integrations", "scripts/testing/legacy"] for p in (ROOT / base).rglob("*.test.cjs")})
        require(len(files) >= 54, "JavaScript discovery lost existing test files")
        out, _, _ = self.run("javascript", [node, "--test", "--test-reporter=tap", *files], timeout=180)
        require("# fail 0" in out and "# cancelled 0" in out, "JavaScript failures/cancellation retained")
        (self.out / "javascript-files.json").write_text(json.dumps(files, indent=2) + "\n", encoding="utf-8")

    def scans(self):
        scanner = Path(os.environ.get("NEARMITRA_GOVULNCHECK") or ROOT / "build/p7-tools/bin/govulncheck.exe")
        require(scanner.is_file(), "Provision pinned govulncheck explicitly; no automatic local install")
        self.run("modules", [self.go, "mod", "verify"], timeout=120)
        self.prepare_installer()
        out, err, record = self.run("source-scan", [scanner, "-json", "./..."], timeout=300, allow_findings=True)
        events = []
        decoder = json.JSONDecoder()
        remaining = out
        while remaining.strip():
            remaining = remaining.lstrip()
            event, end = decoder.raw_decode(remaining)
            events.append(event)
            remaining = remaining[end:]
        findings = sorted({x["finding"].get("osv", "UNKNOWN") for x in events if "finding" in x})
        errors = [x for x in events if "error" in x]
        (self.out / "scan-disposition.json").write_text(json.dumps({"findingIDs": findings, "errors": errors,
                    "SDKAttribution": "Local replace attribution is limited; exact-base/patch mapped security review remains a separate gate."}, indent=2) + "\n", encoding="utf-8")
        require(record["exitCode"] == 0 and any("config" in x for x in events) and any("SBOM" in x for x in events), "Scanner did not complete analysis")
        require(not findings and not errors and not err.strip(), "Advisory finding/error must be reviewed")

    def sdk_fuzz(self):
        sdk_root = ROOT / "third_party/mcp-go-sdk"
        sdk_id = "github.com/modelcontextprotocol/go-sdk"
        production = {str(p.relative_to(ROOT)): sha(p) for p in [ROOT / "go.mod", ROOT / "go.sum", sdk_root / "go.mod", sdk_root / "go.sum"]}
        def stream(text):
            values, decoder = [], json.JSONDecoder()
            while text.strip():
                text = text.lstrip()
                value, end = decoder.raw_decode(text)
                values.append(value)
                text = text[end:]
            return values
        def context(packages):
            versions, files = {}, {}
            for p in packages:
                m = p.get("Module", {})
                if m.get("Path") not in [None, sdk_id, "nearmitra-windows-app"]:
                    versions[m["Path"]] = m["Version"]
                for filename in p.get("CompiledGoFiles", []):
                    source = Path(filename)
                    if not source.is_absolute():
                        source = Path(p["Dir"]) / source
                    source = source.resolve()
                    if source.is_file() and source.is_relative_to(sdk_root.resolve()):
                        files[source.relative_to(sdk_root.resolve()).as_posix()] = sha(source)
            return versions, files
        listing = ["list", "-deps", "-test", "-compiled", "-json"]
        text, _, _ = self.run("sdk-app-context", [self.go, *listing, SDK[0]], timeout=180)
        expected, expected_files = context(stream(text))
        require(bool(expected) and bool(expected_files) and expected.get("golang.org/x/sys", "v0.44.0") == "v0.44.0", "SDK app pins/source context unavailable")
        mod = self.out / "sdk-app-pins.mod"
        mod.write_text("module " + sdk_id + "\n\ngo 1.25.0\n\nrequire (\n" + "".join("\t" + p + " " + v + "\n" for p, v in sorted(expected.items())) + ")\n", encoding="utf-8")
        sums = sorted(set((ROOT / "go.sum").read_text().splitlines()) | set((sdk_root / "go.sum").read_text().splitlines()))
        mod.with_suffix(".sum").write_text("\n".join(sums) + "\n", encoding="utf-8")
        flag = "-modfile=" + str(mod)
        text, _, _ = self.run("sdk-alternate-context", [self.go, *listing, flag, "-mod=readonly", "./mcp"], cwd=sdk_root, timeout=180)
        actual, actual_files = context(stream(text))
        require(actual == expected and actual_files == expected_files, "Alternate fuzz context changed actual SDK source/pins")
        self.run("sdk-fuzz", [self.go, "test", "-json", flag, "-mod=readonly", "-run=^$", "-fuzz=^FuzzIOConnFrameCap$", "-fuzztime=10s", "-parallel=2", "-timeout=120s", "./mcp"], cwd=sdk_root, timeout=180, tests=True)
        require(all(sha(ROOT / p) == h for p, h in production.items()), "SDK fuzz changed production manifests")
        (self.out / "sdk-context-proof.json").write_text(json.dumps({"status": "PASS", "dependencies": expected, "SDKSourceHashes": expected_files, "productionManifests": production, "evidenceOnlyModuleContext": True}, indent=2) + "\n", encoding="utf-8")

    def legacy_client(self):
        fixture = ROOT / "tests/compatibility/mcp-sdk-v1"
        expected = {"go.mod": "75ea6fa94d61ced2620968db8be61a4bdfd05fd3344863da86183c0def73ba60",
                    "go.sum": "81c511352bc1dd954cf432005502383ac68ba480c49ebfabe2ae2e02d8c0c755",
                    "main.go": "c3b56cc6ab9d3fff229c9a6e0de6f72d0f2bbdd212fbfce86771ab3e2e71baf8"}
        require(all((fixture / p).is_file() and sha(fixture / p) == h for p, h in expected.items()), "Historical client fixture changed")
        binary = self.temp / "NearMitra-MCP-Compatibility.exe"
        require(not binary.exists(), "Compatibility output already exists")
        self.run("legacy-server-build", [self.go, "build", "-trimpath", "-o", binary, "./integrations/mcp"], timeout=180)
        binary_sha = sha(binary)
        text, _, _ = self.run("actual-sdk-v1-client", [self.go, "-C", fixture, "run", ".", binary], timeout=180)
        value = json.loads(text)
        require(value.get("client_sdk") == "v1.0.0" and value.get("protocol") == "2025-06-18" and value.get("tools") == 4 and value.get("workspace_version") == 1 and value.get("workspace_available") is False,
                "Original client closed-runtime contract changed")
        require(sha(binary) == binary_sha and all(sha(fixture / p) == h for p, h in expected.items()), "Compatibility source/output changed")
        binary.unlink()
        (self.out / "legacy-client.json").write_text(json.dumps({"status": "PASS", "actualClient": value, "fixtureHashes": expected,
                "testOnlyHistoricalDependencies": True, "productionDependenciesChanged": False, "ownedBinaryRetired": True}, indent=2) + "\n", encoding="utf-8")

    def finish(self, passed, error=None):
        marker = self.temp / "owner.json"
        retired = marker.is_file() and json.loads(marker.read_text(encoding="utf-8"))["ownerToken"] == self.token and list(self.temp.iterdir()) == [marker]
        if retired:
            marker.unlink()
            self.temp.rmdir()
        runner_unchanged = self.runner_sha256 == sha(Path(__file__))
        result = {"stage": self.stage, "mode": self.mode, "status": "PASS" if passed and retired and runner_unchanged else "FAIL/open", "error": error,
                  "commands": self.results, "temporaryRootRetired": retired, "temporaryRoot": str(self.temp),
                  "validationRunnerSHA256": self.runner_sha256, "validationRunnerUnchangedDuringExecution": runner_unchanged,
                  "installerPayload": getattr(self, "payload", None), "globalEnvironmentChanged": False,
                  "hardwareBrowserDeployed": "NOT RUN / deferred integration; no implied certification"}
        (self.out / "result.json").write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
        print(json.dumps({"status": result["status"], "evidence": str(self.out), "error": error}), flush=True)
        return passed and retired and runner_unchanged

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("stage", choices=["core", "windows", "protocol", "security", "benchmark", "js", "graph", "prepare-installer", "compile", "owners", "sdk", "fuzz", "checkptr", "legacy-client"])
    args = parser.parse_args()
    v = Validation(args.stage)
    ok = False
    error = None
    try:
        if args.stage == "js":
            v.javascript()
        else:
            v.tools()
            if args.stage == "core":
                v.check_format()
                v.go_tests("core", ["./core/..."])
                v.run("core-vet", [v.go, "vet", "./core/..."], timeout=120)
                v.boundaries()
            elif args.stage == "windows":
                v.ports()
                v.prepare_installer()
                if v.mode == "race":
                    v.race()
                v.go_tests("full", ["./..."], race=v.mode == "race", timeout=1200)
                if v.mode == "race":
                    v.env["GOFLAGS"] += " -race"
                    v.go_tests("actual-mcp-child", ["./integrations/mcp"], race=True,
                               run="^(TestMCPStdioInitializeListAndCall|TestMCPStdioBoundedAdmission)$", timeout=180)
                    v.go_tests("sdk-race", SDK, race=True, timeout=600)
                else:
                    v.run("full-vet", [v.go, "vet", "./..."], timeout=180)
                v.boundaries()
            elif args.stage == "protocol":
                v.ports()
                v.go_tests("protocol-contracts", ["./protocols/...", "./integrations/...", "./platform/windows/audioipc"], timeout=600)
                v.go_tests("sdk", SDK, timeout=600)
                v.legacy_client()
                v.javascript()
            elif args.stage == "security":
                v.boundaries()
                v.scans()
            elif args.stage == "graph":
                v.boundaries()
            elif args.stage == "prepare-installer":
                v.prepare_installer()
            elif args.stage == "compile":
                v.prepare_installer()
                v.go_tests("all-packages-compile", ["./..."], run="^$", timeout=600)
            elif args.stage == "owners":
                if v.mode == "race":
                    v.race()
                v.go_tests("owners", ["./core/...", "./runtime/resourcehost", "./runtime/runtimehost", "./runtime/runtimecontrol", "./runtime/extensionhost", "./runtime/extensions", "./runtime/localapi", "./runtime/localauthority", "./runtime/localingress", "./runtime/localserver"], race=v.mode == "race", timeout=600)
            elif args.stage == "sdk":
                if v.mode == "race":
                    v.race()
                v.go_tests("sdk", SDK, race=v.mode == "race", timeout=600)
            elif args.stage == "fuzz":
                v.sdk_fuzz()
            elif args.stage == "checkptr":
                v.run("strict-checkptr", [v.go, "test", "-json", "-gcflags=all=-d=checkptr=2", "-p", "1", "-count=1", "-timeout=120s", "./platform/windows/windowsaudio", "./platform/windows/config", "./runtime/resourcehost", "./runtime/extensionhost", "./runtime/cmd/nearmitra-core"], timeout=600, tests=True)
            elif args.stage == "legacy-client":
                v.ports()
                v.legacy_client()
            elif args.stage == "benchmark":
                probe = ROOT / "benchmarks/mcp/testdata/fragment_probe_test.go"
                require(probe.is_file(), "Versioned maximum-fragment probe required")
                v.env["NEARMITRA_FRAGMENT_EVIDENCE"] = str(v.out)
                v.env["NEARMITRA_FRAGMENT_STAGE"] = v.mode
                if v.mode == "race":
                    v.race()
                v.go_tests("maximum-fragment", [str(probe)], race=v.mode == "race", run="^TestFragmentProbe$", timeout=180)
        ok = True
    except Exception as exc:
        error = str(exc)
    return 0 if v.finish(ok, error) else 1

if __name__ == "__main__":
    raise SystemExit(main())
