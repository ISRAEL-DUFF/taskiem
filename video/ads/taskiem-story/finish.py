#!/usr/bin/env python3
"""Joins the pictures and the sound: python3 finish.py <frames folder> <mix.wav> <out.mp4>

FILM=../taskiem-money: another film made of the same parts. TIMELINE=timeline-short.json: the cut under three minutes. With a finished film in place of the frames folder, its pictures are kept as they are and only the sound is new."""
import json
import os
import re
import subprocess
import sys
from pathlib import Path

F, WAV, OUT = Path(sys.argv[1]).resolve(), *sys.argv[2:4]
HERE = Path(os.environ.get("FILM") or Path(__file__).parent)
T = json.loads((HERE / os.environ.get("TIMELINE", "timeline.json")).read_text())
# the loudness: one gain for the whole film, and a limiter for the few peaks over it (loudnorm by itself moves the level about)
said = subprocess.run(["ffmpeg", "-i", WAV, "-af", "ebur128", "-f", "null", "-"], capture_output=True, text=True).stderr
SOUND = ["-af", f"volume={-15.3 - float(re.findall(r'I: +(-[0-9.]+) LUFS', said)[-1]):.2f}dB,alimiter=limit=0.8:attack=5:release=120:level=0:latency=1,aresample=48000",
         "-c:a", "aac", "-b:a", "224k", "-movflags", "+faststart"]
if F.is_file():
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", str(F), "-i", WAV, "-map", "0:v", "-map", "1:a", "-c:v", "copy", *SOUND, "-t", str(T["dur"]), OUT], check=True)
    sys.exit(print(OUT, "new sound"))
SCENES, files = {s["id"]: s for s in T["scenes"]}, []
for sid in SCENES:
    files += [F / sid / f"f{n:05d}.jpg" for n in range(round(SCENES[sid]["dur"] * T["fps"]))]
lost = [f for f in files if not f.exists()]
if lost:
    sys.exit(f"{len(lost)} pictures missing, from {lost[0]}")
FADE = f"fade=out:st={T['dur'] - .8:.3f}:d=0.75:color=0x040d0a," if "TIMELINE" in os.environ else ""    # the end cut short has no fade of its own
lst = Path(OUT).with_suffix(".txt")
lst.write_text("".join(f"file '{f}'\nduration {1 / T['fps']:.8f}\n" for f in files))
subprocess.run(["ffmpeg", "-v", "error", "-y", "-r", str(T["fps"]), "-f", "concat", "-safe", "0", "-i", str(lst), "-i", WAV, "-map", "0:v", "-map", "1:a",
                "-vf", FADE + "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p", "-r", str(T["fps"]),
                "-c:v", "libx264", "-preset", "medium", "-crf", "17", "-aq-mode", "3", "-maxrate", "16M", "-bufsize", "32M", "-profile:v", "high", "-g", "60",
                "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv",
                *SOUND, "-t", f"{len(files) / T['fps']:.4f}", OUT], check=True)
lst.unlink()
print(OUT, f"{len(files) / T['fps']:.1f} s")
