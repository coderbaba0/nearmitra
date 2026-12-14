"""Standard-library CSV adapter. All validation/decision rules stay in NearMitra."""
import argparse
import csv
import json
from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[2]
CLI = ROOT / "integrations" / "cli" / "experiment" / "main.cjs"


def run_cli(node, *arguments):
    result = subprocess.run(
        [node, str(CLI), *map(str, arguments)],
        capture_output=True, encoding="utf-8", timeout=15, check=False,
    )
    if result.returncode:
        raise RuntimeError(f"NearMitra CLI exited {result.returncode}: {result.stderr.strip()}")
    return json.loads(result.stdout)


def table_rows(filename, max_bytes, max_rows):
    if filename.stat().st_size > max_bytes:
        raise ValueError(f"CSV exceeds {max_bytes} bytes: {filename}")
    with filename.open(encoding="utf-8-sig", newline="") as stream:
        for index, row in enumerate(csv.DictReader(stream)):
            if index >= max_rows:
                raise ValueError(f"CSV exceeds {max_rows} rows: {filename}")
            yield row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--node", default="node", help="Local Node executable; no packages installed")
    parser.add_argument("--camera-events", type=Path, default=Path(__file__).with_name("camera-events.csv"))
    parser.add_argument("--scale-readings", type=Path, default=Path(__file__).with_name("scale-readings.csv"))
    parser.add_argument("--output-dir", type=Path, default=ROOT / "nearmitra-windows-app" / "build" / "experiment-sdk" / "python")
    parser.add_argument("--batch-id", default="college-lab-001")
    parser.add_argument("--item-weight-kg", type=float, default=4.25)
    parser.add_argument("--tolerance-kg", type=float, default=0.1)
    parser.add_argument("--clock-ms", type=int, default=6000)
    parser.add_argument("--camera-complete-ms", type=int, default=4500)
    parser.add_argument("--max-age-ms", type=int, default=60000)
    parser.add_argument("--camera-verified", action=argparse.BooleanOptionalAction, default=True,
                        help="Input-author declaration only; never independent verification")
    args = parser.parse_args()
    # Obtain bounds from NearMitra itself, instead of introducing Python limits.
    limits = run_cli(args.node, "--help")["limits"]
    crossings = []
    for row in table_rows(args.camera_events, limits["max_bytes"], limits["max_events"]):
        if row["eligible"] not in ("true", "false"):
            raise ValueError("camera CSV eligible column must be literal true or false")
        crossings.append({"id": row["id"], "batch_id": row["batch_id"],
                          "at_ms": int(row["at_ms"]), "direction": row["direction"],
                          "eligible": row["eligible"] == "true"})
    readings = {"baseline": None, "final": None}
    for row in table_rows(args.scale_readings, limits["max_bytes"], 2):
        name = row["observation"]
        if name not in readings or readings[name] is not None:
            raise ValueError("scale CSV requires at most one baseline and one final row")
        readings[name] = {"batch_id": row["batch_id"], "at_ms": int(row["at_ms"]),
                          "weight_kg": float(row["weight_kg"])}
    experiment = {
        "kind": "nearmitra.replay.experiment", "schema_version": 1, "mode": "replay",
        "units": {"weight": "kg", "time": "ms"},
        "source": {"label": "College lab synthetic CSV replay",
                   "verification_note": "CSV camera labels and scale values are declarations by the experiment author, not independent NearMitra verification."},
        "batch": {"batch_id": args.batch_id, "item_weight_kg": args.item_weight_kg,
                  "tolerance_kg": args.tolerance_kg, "direction": "right",
                  "max_age_ms": args.max_age_ms, "clock_ms": args.clock_ms,
                  "baseline": readings["baseline"], "final": readings["final"],
                  "camera": {"batch_id": args.batch_id, "at_ms": args.camera_complete_ms,
                             "complete": True, "verified": args.camera_verified, "crossings": crossings}},
    }
    encoded = json.dumps(experiment, ensure_ascii=False, allow_nan=False, separators=(",", ":")).encode("utf-8")
    if len(encoded) > limits["max_bytes"]:
        raise ValueError("Generated experiment exceeds NearMitra's file-size limit; reduce CSV rows/metadata")
    args.output_dir.mkdir(parents=True, exist_ok=True)
    input_file = args.output_dir / "experiment.json"
    validation_file = args.output_dir / "validation.json"
    decision_file = args.output_dir / "decision.json"
    input_file.write_bytes(encoded)
    run_cli(args.node, "validate", input_file, "--output", validation_file)
    run_cli(args.node, "evaluate", input_file, "--output", decision_file)
    # Read NearMitra's report. No count, weight-difference or outcome calculation
    # is performed in Python; even inconclusive is a normal returned outcome.
    report = json.loads(decision_file.read_text(encoding="utf-8"))
    print(json.dumps({"mode": "replay", "batch_id": report["batch_id"],
                      "status": report["status"], "camera_count": report["camera_count"],
                      "expected_weight_kg": report["expected_weight_kg"],
                      "measured_change_kg": report["measured_change_kg"],
                      "tolerance_kg": report["tolerance_kg"],
                      "independently_verified_by_nearmitra": report["verification"]["independently_verified_by_nearmitra"],
                      "files": {"inputs": str(input_file), "validation": str(validation_file), "decision": str(decision_file)}}, indent=2))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"CSV example failed: {error}", file=sys.stderr)
        sys.exit(1)
