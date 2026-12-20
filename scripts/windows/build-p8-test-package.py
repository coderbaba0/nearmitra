"""Build a private Windows x64 P8/LAN test bundle without copying local secrets.

Uses the existing Go host, embedded UI, approved compiler and offline dependencies.
Go overlays change only the test artifact's default page and omit owner WAN init.
Never runs normal startup, signs, installs, changes firewall or publishes anything.
"""
from __future__ import annotations

import base64
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time
import uuid
import zipfile

ROOT = Path(__file__).resolve().parents[2]
GO = ROOT / "build/p7-tools/go1.26.12/go/bin/go.exe"
GO_SHA = "a8fad7a4f4d426b19d6b2e6def4f2b244f1829aabfc68c80ea315e59f6210665"
PRIVATE_WAN = "transports/wan/firebase_config.local.go"
PARSER = "apps/windows/runtime_options.go"


def require(ok, message):
    if not ok:
        raise RuntimeError(message)


def sha(path):
    with Path(path).open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n", encoding="utf-8")


def git(*args, data=None):
    result = subprocess.run(["git", *args], cwd=ROOT, input=data,
                            capture_output=True, check=True)
    return result.stdout.decode("utf-8").strip()


def objects(raw):
    decoder, offset = json.JSONDecoder(), 0
    while raw[offset:].strip():
        offset += len(raw[offset:]) - len(raw[offset:].lstrip())
        value, offset = decoder.raw_decode(raw, offset)
        yield value


def main():
    require(os.name == "nt", "Build on Windows using the approved local compiler")
    require(GO.is_file() and sha(GO) == GO_SHA, "Approved exact compiler required")
    run_id = time.strftime("%Y%m%d-%H%M%S") + "-" + uuid.uuid4().hex[:6]
    base = ROOT / "build/windows/testing" / run_id
    base.mkdir(parents=True, exist_ok=False)
    evidence, bundle = base / "evidence", base / "NearMitra-P8-Windows-x64"
    evidence.mkdir()
    bundle.mkdir()
    write_json(base / "owner.json", {"purpose": "private-p8-physical-test-package", "id": run_id})
    before = {"head": git("rev-parse", "HEAD"), "branch": git("branch", "--show-current"),
              "index": sha(ROOT / ".git/index"), "parser": sha(ROOT / PARSER),
              "production": {str(p.relative_to(ROOT)): sha(p) for p in
                             (ROOT / "build/windows/current").glob("*.exe")},
              "preview": sha(ROOT / "build/windows/preview/NearMitra-Desktop-Preview.exe")}
    write_json(evidence / "before.json", before)
    acceptance_root = ROOT / "build/p8-home-preview-20261215"
    receipt_path = acceptance_root / "logs-column-final-result.json"
    receipt = json.loads(receipt_path.read_text(encoding="utf-8-sig"))
    require(receipt.get("status") == "PASS_SCOPED_LOGS_RIGHT_COLUMN_NATURAL_CARD_HEIGHT",
            "Current source acceptance must pass before packaging")
    publication = json.loads((acceptance_root / "github-p8-checkpoint-final.json").read_text())
    require(publication["commit"] == before["head"] and publication["branch"] == before["branch"] and
            publication["remoteHashesVerifiedViaLiveGitLsRemote"][before["branch"]] == before["head"],
            "Review a changed source checkpoint before adapting package acceptance")
    acceptance_chain = ["logs-column-before.json", receipt_path.name,
                        "github-p8-checkpoint-review-v2.json"]
    accepted = {}
    for index, name in enumerate(acceptance_chain):
        value = json.loads((acceptance_root / name).read_text(encoding="utf-8-sig"))
        hashes = value.get("allPublicInputs" if index == 0 else "sourceHashes")
        require(isinstance(hashes, dict) and hashes, "Invalid accepted source inventory")
        require(index == 0 or str(value.get("status", "")).startswith("PASS"),
                "An application acceptance gate did not pass")
        accepted.update(hashes)
    full_web = json.loads((acceptance_root / "context-navigation-final-result.json").read_text(encoding="utf-8-sig"))
    require(full_web["status"] == "PASS_SCOPED_CONTEXT_BACK_AND_EXACT_WAN_CHAT" and
            full_web["node"]["exit"] == 0 and "# tests 2451" in full_web["node"]["summary"] and
            "# fail 0" in full_web["node"]["summary"] and receipt["node"]["exit"] == 0 and
            "# tests 118" in receipt["node"]["summary"] and "# fail 0" in receipt["node"]["summary"],
            "Recorded full-web and final affected acceptance must pass")
    browser_path = acceptance_root / receipt["browser"]
    for result_path in [browser_path, acceptance_root / full_web["browser"]]:
        browser = json.loads(result_path.read_text(encoding="utf-8-sig"))
        require(browser["status"] == "PASS" and len(browser["checks"]) >= 15 and
                browser["ownedBrowserRetired"] and not browser["pageErrors"] and
                not browser["fixtureErrors"] and browser["maxActiveHomeState"] == 1 and
                browser["assetCount"] == 317, "Recorded isolated browser acceptance must pass")
    asset_hashes = json.loads((browser_path.parent / "public-asset-hashes.json").read_text())
    whitespace = json.loads((acceptance_root / "github-p8-checkpoint-whitespace-fix.json").read_text())["files"]
    css_terminal_blank_lines = {"components/library.css", "pages/connect/home/panels.css"}
    asset_normalizations = []
    require(len(asset_hashes) == 317, "Unexpected embedded asset inventory")
    for url, digest in list(asset_hashes.items()):
        relative = url.lstrip("/")
        source = ROOT / "apps/windows/internal/ui/web" / relative
        actual = sha(source)
        if actual == digest:
            continue
        require(relative in css_terminal_blank_lines, "Embedded UI differs from accepted assets")
        fix = whitespace[source.relative_to(ROOT).as_posix()]
        old = base64.b64decode(fix["beforeBase64"], validate=True)
        ending = b"\r\n" if old.endswith(b"\r\n") else b"\n"
        require(hashlib.sha256(old).hexdigest() == digest == fix["beforeSHA256"] and
                actual == fix["afterSHA256"] and source.read_bytes() == old.rstrip(b"\r\n") + ending,
                "Only reviewed terminal CSS blank-line removal may differ from browser epoch")
        asset_normalizations.append({"asset": relative, "browserSHA256": digest,
                                     "packageSHA256": actual, "change": "terminal blank lines only"})
        asset_hashes[url] = actual
    write_json(evidence / "accepted-public-assets.json", asset_hashes)
    write_json(evidence / "accepted-source-inputs.json", accepted)
    # Documentation may have moved to the next task; all application inputs must match.
    accepted_code = {p: h for p, h in accepted.items() if p in ["go.mod", "go.sum"] or p.startswith(("apps/", "runtime/", "core/", "protocols/", "transports/", "providers/", "platform/", "integrations/", "third_party/mcp-go-sdk/"))}
    require(all((ROOT / p).is_file() and sha(ROOT / p) == h for p, h in accepted_code.items()),
            "Application differs from the accepted source epoch; review before packaging")
    for rel in ["AGENTS.md", "docs/governance/NearMitra_Autonomous_Execution_Plan_v1.md",
                "docs/development/DEVELOPMENT_STATUS.md", "docs/development/DEVELOPMENT_DECISIONS.md"]:
        target = evidence / "before-documents" / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / rel, target)

    env = {key: value for key, value in os.environ.items() if not key.startswith("NEARMITRA_")}
    for key in ["GOEXPERIMENT", "GODEBUG", "GOFIPS140", "GOTMPDIR"]:
        env.pop(key, None)
    user = Path(os.environ["USERPROFILE"])
    env.update(GOPATH=os.environ.get("GOPATH", str(user / "go")),
               GOMODCACHE=os.environ.get("GOMODCACHE", str(user / "go/pkg/mod")),
               GOCACHE=str(user / "AppData/Local/go-build"),
               GOENV="off", GOTOOLCHAIN="local", GOTELEMETRY="off", GOWORK="off",
               GOPROXY="off", GOSUMDB="off", GOFLAGS="-mod=readonly", CGO_ENABLED="0",
               GOROOT=str(GO.parents[1]), GOOS="windows", GOARCH="amd64", GOAMD64="v1",
               GOMAXPROCS="4", GIT_TERMINAL_PROMPT="0")
    profile, temporary = evidence / "profile", evidence / "temp"
    for rel in ["AppData/Roaming", "AppData/Local/Microsoft/Windows/PowerShell/ScheduledJobs"]:
        (profile / rel).mkdir(parents=True, exist_ok=True)
    temporary.mkdir()
    env.update(USERPROFILE=str(profile), APPDATA=str(profile / "AppData/Roaming"),
               LOCALAPPDATA=str(profile / "AppData/Local"), TEMP=str(temporary), TMP=str(temporary),
               GOTMPDIR=str(temporary))
    write_json(evidence / "build-environment.json", {key: env[key] for key in [
        "GOROOT", "GOPATH", "GOMODCACHE", "GOCACHE", "GOENV", "GOTOOLCHAIN", "GOTELEMETRY",
        "GOWORK", "GOPROXY", "GOSUMDB", "GOFLAGS", "CGO_ENABLED", "GOOS", "GOARCH", "GOAMD64", "GOMAXPROCS"]})
    commands = []

    def run(name, argv, expected=0, timeout=240):
        started = time.monotonic()
        result = subprocess.run([str(x) for x in argv], cwd=ROOT, env=env,
                                capture_output=True, timeout=timeout)
        (evidence / (name + ".stdout")).write_bytes(result.stdout)
        (evidence / (name + ".stderr")).write_bytes(result.stderr)
        commands.append({"name": name, "argv": [str(x) for x in argv],
                         "exit": result.returncode, "expected": expected,
                         "seconds": round(time.monotonic() - started, 3)})
        write_json(evidence / "commands.json", commands)
        require(result.returncode == expected, name + " failed; inspect preserved evidence")
        print(name + ": PASS", flush=True)
        return result.stdout.decode("utf-8", errors="replace")

    run("compiler", [GO, "version"])
    stub = evidence / "wan-public-default.go"
    stub.write_text("package wan\n", encoding="utf-8")
    parser_bytes = (ROOT / PARSER).read_bytes()
    parser_text = parser_bytes.decode("utf-8").replace("\r\n", "\n")
    anchor = "\treturn options, nil\n}"
    require(parser_text.count(anchor) == 1, "Review changed parser before adapting test default")
    parser_overlay = evidence / "runtime_options.go"
    parser_overlay.write_text(parser_text.replace(anchor,
        "\t// Private test artifact only: use the existing P8 entry for desktop startup.\n"
        "\tif !options.headless && options.command == \"\" {\n\t\toptions.p8Home = true\n\t}\n" + anchor), encoding="utf-8")
    test_overlay = evidence / "p8_package_test.go"
    test_overlay.write_text('''package main
import (
    "testing"
    "nearmitra-windows-app/transports/wan"
)
func TestP8PrivatePackageEntryAndNoOwnerWANDefault(t *testing.T) {
    if wan.DefaultFirebaseRTDBUrl != "" { t.Fatal("private WAN init entered test package") }
    for _, args := range [][]string{nil, {"--tray"}, {"--p8-home"}} {
        o, err := parseRuntimeOptions(args)
        if err != nil || !o.p8Home || o.headless || o.command != "" { t.Fatalf("desktop %v", args) }
    }
    for _, args := range [][]string{{"--headless"}, {"--runtime-command=status"}} {
        o, err := parseRuntimeOptions(args)
        if err != nil || o.p8Home { t.Fatalf("non-desktop %v", args) }
    }
    for _, args := range [][]string{{"--p8-home", "--headless"}, {"--p8-home", "--p8-home"}, {"--p8-home=true"}, {"--p8-home", "--runtime-command=status"}} {
        if _, err := parseRuntimeOptions(args); err == nil { t.Fatalf("ambiguous %v", args) }
    }
}
''', encoding="utf-8")
    overlay_path = evidence / "overlay.json"
    overlay = {str(ROOT / PRIVATE_WAN): str(stub), str(ROOT / PARSER): str(parser_overlay),
               str(ROOT / "apps/windows/p8_private_package_test.go"): str(test_overlay)}
    write_json(overlay_path, {"Replace": overlay})
    overlay_flag = "-overlay=" + str(overlay_path)
    graph = list(objects(run("selected-graph", [GO, "list", overlay_flag, "-deps", "-json", "./apps/windows"])))
    selected = set()
    for package in graph:
        directory = Path(package["Dir"])
        if not directory.is_relative_to(ROOT) or directory.is_relative_to(ROOT / "build"):
            continue
        for field in ["GoFiles", "CgoFiles", "SFiles", "SysoFiles", "HFiles", "CFiles", "EmbedFiles"]:
            for filename in package.get(field, []):
                selected.add((directory / filename).relative_to(ROOT).as_posix())
    ignored = subprocess.run(["git", "check-ignore", "--stdin"], cwd=ROOT,
        input=("\n".join(sorted(selected)) + "\n").encode(), capture_output=True)
    require(ignored.returncode in [0, 1], "Could not check ignored selected inputs")
    ignored_paths = set(ignored.stdout.decode().splitlines())
    require(ignored_paths <= {PRIVATE_WAN}, "Unexpected ignored build inputs: " + str(ignored_paths - {PRIVATE_WAN}))
    require(PRIVATE_WAN in selected and PARSER in selected, "Expected overlays not selected")
    require(all(p == PRIVATE_WAN or p in accepted_code and sha(ROOT / p) == accepted_code[p]
                for p in selected), "A selected public build input is outside accepted source")
    # Never open/hash the ignored private file; only its replacement enters the build.
    selected_hashes = {p: sha(Path(overlay.get(str(ROOT / p), ROOT / p))) for p in sorted(selected)}
    write_json(evidence / "selected-public-inputs.json", selected_hashes)
    run("package-entry-tests", [GO, "test", overlay_flag, "-json", "-p", "1", "-count=1",
        "-timeout=90s", "-run", "^(TestP8PrivatePackageEntryAndNoOwnerWANDefault|TestP8HomeOptionIsWindowsPresentationOnly|TestRuntimeOptionsModesAndBoundSelection)$", "./apps/windows"])
    binary = bundle / "NearMitra-P8-Test.exe"
    run("build", [GO, "build", overlay_flag, "-trimpath", "-buildvcs=false",
        "-ldflags=-H windowsgui -s -w", "-o", binary, "./apps/windows"])
    build_info = run("build-info", [GO, "version", "-m", binary])
    require(all(x in build_info for x in ["go1.26.12", "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"]), "Unexpected build metadata")
    # A deliberately incompatible mode exits before diagnostics, stores and runtime startup.
    profile_files = sorted(str(p.relative_to(profile)) for p in profile.rglob("*") if p.is_file())
    run("loader-negative-mode-smoke", [binary, "--p8-home", "--headless"], expected=2, timeout=15)
    require(profile_files == sorted(str(p.relative_to(profile)) for p in profile.rglob("*") if p.is_file()), "Negative mode touched profile")
    require(all(sha(Path(overlay.get(str(ROOT / p), ROOT / p))) == h for p, h in selected_hashes.items()), "Selected source changed while building")
    require(sha(ROOT / PARSER) == before["parser"] and sha(ROOT / ".git/index") == before["index"] and git("rev-parse", "HEAD") == before["head"], "Source/Git preservation failed")
    require(all(sha(ROOT / p) == h for p, h in before["production"].items()) and sha(ROOT / "build/windows/preview/NearMitra-Desktop-Preview.exe") == before["preview"], "Existing binaries changed")

    # Explicit public payload allowlist; never copy a build/profile/config directory.
    public_files = ["LICENSE", "THIRD_PARTY_NOTICES.md", "third_party/fluentui-system-icons/LICENSE",
                    "third_party/fluentui-system-icons/NOTICE", "third_party/fluentui-system-icons/README.md",
                    "third_party/fluentui-system-icons/manifest.json", "third_party/mcp-go-sdk/LICENSE",
                    "third_party/mcp-go-sdk/NEARMITRA_PATCH.md"]
    public_files += [p.relative_to(ROOT).as_posix() for p in sorted((ROOT / "third_party/licenses").glob("*.txt"))]
    for rel in public_files:
        dest = bundle / rel
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(ROOT / rel, dest)
    shutil.copyfile(ROOT / "docs/guides/windows/P8_PHYSICAL_TESTING.md", bundle / "READ-ME-FIRST.md")
    (bundle / "Start-LAN-Test.cmd").write_bytes(b'@echo off\r\nsetlocal\r\nset "NEARMITRA_FIREBASE_RTDB_URL="\r\nstart "" "%~dp0NearMitra-P8-Test.exe" --p8-home\r\n')
    manifest = {"purpose": "Unsigned private manual testing; not a release or physical acceptance",
        "builtUTC": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "head": before["head"],
        "branch": before["branch"],
        "workingTree": "Compiled application inputs match accepted checkpoint; packaging helper/docs may differ",
        "workingTreeTrackedChanges": git("diff", "--name-only").splitlines(),
        "sourceEpoch": receipt_path.stem,
        "sourceAcceptanceReceipt": receipt_path.relative_to(ROOT).as_posix(),
        "sourceAcceptanceChain": acceptance_chain,
        "fullWebAcceptanceReceipt": "build/p8-home-preview-20261215/context-navigation-final-result.json",
        "browserAcceptanceReceipts": [receipt["browser"], full_web["browser"]],
        "publicationWhitespaceOnlyAssetNormalizations": asset_normalizations,
        "acceptedCodeInputsMatched": len(accepted_code),
        "acceptedPublicAssets": len(asset_hashes),
        "sourceEpochScope": "Recorded accepted application/SDK/manifest inputs match; selected current build inputs separately frozen by digest, not a new full-repository acceptance",
        "builderSHA256": sha(Path(__file__)),
        "compiler": "go1.26.12 windows/amd64 CGO_ENABLED=0", "compilerSHA256": GO_SHA,
        "exeSHA256": sha(binary), "exeBytes": binary.stat().st_size,
        "selectedInputCount": len(selected_hashes),
        "selectedInputsDigest": sha(evidence / "selected-public-inputs.json"),
        "testOnlyOverlays": {PRIVATE_WAN: "package wan (no private init)",
                             PARSER: "Existing P8 entry defaults ON only for desktop; production source unchanged"},
        "noOwnerConfigurationKeysProfilesOrAndroidAPK": True,
        "normalDesktopStartup": "Existing user settings/services/schedules still apply; no isolated profile",
        "testStatus": "Entry/default/private-default tests and negative-mode loader PASS; physical interoperability NOT RUN",
        "hostedCI": "Current artifact NOT RUN; historical accepted 8/8 unchanged",
        "modules": sorted({(p["Module"]["Path"] + "@" + p["Module"].get("Version", "(local)")) for p in graph if p.get("Module")})}
    write_json(bundle / "BUILD-MANIFEST.json", manifest)
    payload = {p.relative_to(bundle).as_posix(): sha(p) for p in sorted(bundle.rglob("*")) if p.is_file()}
    (bundle / "SHA256SUMS.txt").write_text("".join(h + "  " + p + "\n" for p, h in payload.items()), encoding="utf-8")
    archive = base / "NearMitra-P8-Windows-x64.zip"
    files = sorted(p for p in bundle.rglob("*") if p.is_file())
    with zipfile.ZipFile(archive, "x", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        for path in files:
            z.write(path, bundle.name + "/" + path.relative_to(bundle).as_posix())
    with zipfile.ZipFile(archive) as z:
        require(z.testzip() is None and len(z.infolist()) == len(files), "Archive integrity failed")
        for path in files:
            entry = bundle.name + "/" + path.relative_to(bundle).as_posix()
            require(hashlib.sha256(z.read(entry)).hexdigest() == sha(path), "Archive byte parity failed")
    result = {"status": "PASS", "bundle": str(bundle), "zip": str(archive), "zipSHA256": sha(archive),
              "zipBytes": archive.stat().st_size, "payloadFiles": len(files), "manifest": manifest,
              "sourceAndExistingBinaryPreservation": True, "evidence": str(evidence)}
    write_json(base / "result.json", result)
    print(json.dumps(result, indent=2), flush=True)


if __name__ == "__main__":
    main()
