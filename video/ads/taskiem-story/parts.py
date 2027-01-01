#!/usr/bin/env python3
"""The upright film in three parts for WhatsApp Status, which plays 90 seconds at a time: python3 parts.py <film.mp4> <out folder>

Each part starts where the story turns: one sale; what is underneath, and other businesses; the owner's day.
FILM=../taskiem-money: another film made of the same parts, cut where its own timeline says ("parts").
"""
import json
import os
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

FILM, OUT = sys.argv[1], Path(sys.argv[2])
HERE = Path(os.environ.get("FILM") or Path(__file__).parent).resolve()
T = json.loads((HERE / "timeline.json").read_text())
at = {s["id"]: s["at"] for s in T["scenes"]}
cuts = [0, *(at[s] for s in T.get("parts", ["under", "kitchen"])), T["dur"]]


def part(n):
    a, d = cuts[n], cuts[n + 1] - cuts[n]
    assert d < 89
    ends = f"fade=in:d=0.35:color=0x040d0a,fade=out:st={d - .45:.3f}:d=0.42:color=0x040d0a,scale=720:1280:flags=lanczos"
    x = ["ffmpeg", "-v", "error", "-y", "-ss", f"{a:.4f}", "-t", f"{d:.4f}", "-i", FILM, "-vf", ends, "-c:v", "libx264", "-preset", "medium", "-crf", "23", "-maxrate", "1700k", "-bufsize", "5M", "-aq-mode", "3", "-pix_fmt", "yuv420p"]
    out = OUT / f"{HERE.name}-status-{n + 1}.mp4"
    subprocess.run([*x, "-af", f"afade=in:d=0.2,afade=out:st={d - .6:.3f}:d=0.58", "-c:a", "aac", "-b:a", "112k", "-movflags", "+faststart", str(out)], check=True)
    return f"{out} {d:.1f} s {out.stat().st_size / 1e6:.1f} MB"


with ThreadPoolExecutor(3) as pool:
    print(*pool.map(part, range(len(cuts) - 1)), sep="\n")
