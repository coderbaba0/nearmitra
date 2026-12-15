"""Optional, offline-only experiment using already-installed OpenCV/NumPy.

Not an application dependency, model, or production detector. It intentionally
does not install anything. Labels are fixed before the experiment is executed.
"""
import hashlib
import json
import os
from pathlib import Path
from time import perf_counter

import cv2
import numpy as np

ROOT = Path(__file__).resolve().parents[3]
LABELS = json.loads((ROOT / "scripts/testing/legacy/box-geometry-labels.json").read_text())
CONFIG = {"max_edge": 320, "canny_low": 50, "canny_high": 120,
          "hough_dp": 1.2, "hough_min_distance": 32, "hough_edge": 80,
          "hough_votes": 30, "min_radius": 10, "max_radius": 90}


def proposals(frame):
    h, w = frame.shape[:2]
    scale = CONFIG["max_edge"] / max(w, h)
    small = cv2.resize(frame, (round(w * scale), round(h * scale)))
    gray = cv2.cvtColor(small, cv2.COLOR_BGR2GRAY)
    circles = cv2.HoughCircles(cv2.GaussianBlur(gray, (5, 5), 1),
                              cv2.HOUGH_GRADIENT, CONFIG["hough_dp"],
                              CONFIG["hough_min_distance"],
                              param1=CONFIG["hough_edge"], param2=CONFIG["hough_votes"],
                              minRadius=CONFIG["min_radius"], maxRadius=CONFIG["max_radius"])
    sh, sw = small.shape[:2]
    result = []
    if circles is not None:
        for x, y, r in circles[0]:
            result.append({"kind": "circle_proposal", "bbox": [float((x-r)/sw), float((y-r)/sh), float(2*r/sw), float(2*r/sh)]})
    contours, _ = cv2.findContours(cv2.Canny(gray, CONFIG["canny_low"], CONFIG["canny_high"]), cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)
    for contour in contours:
        polygon = cv2.approxPolyDP(contour, 0.02 * cv2.arcLength(contour, True), True)
        area = cv2.contourArea(contour)
        if len(polygon) != 4 or not cv2.isContourConvex(polygon) or area < 256:
            continue
        x, y, bw, bh = cv2.boundingRect(polygon)
        if 0.3 <= bw/bh <= 3 and area/(bw*bh) >= 0.65:
            result.append({"kind": "quad_proposal", "bbox": [x/sw, y/sh, bw/sw, bh/sh]})
    return result


def iou(a, b):
    x0, y0 = max(a[0], b[0]), max(a[1], b[1])
    x1, y1 = min(a[0]+a[2], b[0]+b[2]), min(a[1]+a[3], b[1]+b[3])
    intersection = max(0, x1-x0) * max(0, y1-y0)
    return intersection / max(1e-9, a[2]*a[3]+b[2]*b[3]-intersection)


def main():
    cfg = json.loads((Path(os.environ["APPDATA"]) / "NearMitra/config.json").read_text(encoding="utf-8-sig"))
    directory = Path(cfg["save_directory"]) / "CCTV_Recordings"
    cv2.setNumThreads(1)
    cv2.ocl.setUseOpenCL(False)
    samples, timings = [], []
    for clip in LABELS["clips"]:
        path = directory / clip["file"]
        if hashlib.sha256(path.read_bytes()).hexdigest() != clip["sha256"]:
            raise ValueError("Clip checksum changed")
        capture = cv2.VideoCapture(str(path))
        pending = list(clip["samples"])
        # WebM files produced by MediaRecorder may have no reliable seek index.
        # Decode sequentially and use actual decoder timestamps, not seek guesses.
        while pending:
            ok, frame = capture.read()
            if not ok:
                raise ValueError("Labeled sample missing from clip")
            timestamp = capture.get(cv2.CAP_PROP_POS_MSEC)/1000
            if timestamp + 0.001 < pending[0]["time"]:
                continue
            label = pending.pop(0)
            detections = proposals(frame)
            started = perf_counter()
            for _ in range(10):
                proposals(frame)
            timings.append((perf_counter()-started)*100)
            roi = clip["region"]
            detections = [d for d in detections if roi[0] <= d["bbox"][0]+d["bbox"][2]/2 <= roi[2] and roi[1] <= d["bbox"][1]+d["bbox"][3]/2 <= roi[3]]
            matched = max((iou(d["bbox"], label["target_bbox"]) for d in detections), default=0) if label["target_bbox"] else None
            samples.append({"file": clip["file"], "requested_time": label["time"], "decoded_time": timestamp,
                            "target_bbox": label["target_bbox"], "best_iou": matched,
                            "target_hit_at_iou_03": matched >= 0.3 if matched is not None else None,
                            "false_target_proposals_on_negative": len(detections) if label["target_bbox"] is None else None,
                            "proposals": detections})
        capture.release()
    result = {"opencv_version": cv2.__version__, "cpu_threads": 1, "opencl": False,
              "network_or_model_download": False, "config": CONFIG, "samples": samples,
              "mean_processing_ms": float(np.mean(timings)), "p95_processing_ms": float(np.percentile(timings, 95)),
              "scope": "Tiny manually labeled detection probe only, not crossing or general recognition validation. No rectangular-carton positive available.",
              "decision": "NOT INTEGRATED: geometric proposals have no semantic box/hand/shadow identity; complete positive/negative protocol unavailable."}
    output = ROOT / "nearmitra-windows-app/build/box-pilot/m92/geometry-evidence.json"
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(result, indent=2))
    print(json.dumps(result))


if __name__ == "__main__":
    main()
