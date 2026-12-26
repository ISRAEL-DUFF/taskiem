#!/usr/bin/env python3
"""Joins a cut's scenes and its sound: python3 finish.py <frames folder> <cut> <mix.wav> <out.mp4>"""
import json
import subprocess
import sys
from pathlib import Path

F, CUT, WAV, OUT = Path(sys.argv[1]).resolve(), *sys.argv[2:5]
T = json.loads((Path(__file__).parent / "timeline.json").read_text())
SCENES, files = {s["id"]: s for s in T["scenes"]}, []
for sid in T["cuts"][CUT]:
    files += [F / sid / f"f{n:05d}.jpg" for n in range(round(SCENES[sid]["dur"] * T["fps"]))]
lost = [f for f in files if not f.exists()]
if lost:
    sys.exit(f"{len(lost)} pictures missing, from {lost[0]}")
lst = Path(OUT).with_suffix(".txt")
lst.write_text("".join(f"file '{f}'\nduration {1 / T['fps']:.8f}\n" for f in files))
subprocess.run(["ffmpeg", "-v", "error", "-y", "-r", str(T["fps"]), "-f", "concat", "-safe", "0", "-i", str(lst), "-i", WAV, "-map", "0:v", "-map", "1:a",
                "-vf", "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p", "-r", str(T["fps"]), "-af", "loudnorm=I=-15:TP=-1.5:LRA=11,aresample=48000",
                "-c:v", "libx264", "-preset", "medium", "-crf", "19", "-maxrate", "12M", "-bufsize", "24M", "-profile:v", "high", "-g", "60",
                "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv",
                "-c:a", "aac", "-b:a", "224k", "-movflags", "+faststart", "-t", f"{len(files) / T['fps']:.4f}", OUT], check=True)
lst.unlink()
print(OUT, f"{len(files) / T['fps']:.1f} s")
