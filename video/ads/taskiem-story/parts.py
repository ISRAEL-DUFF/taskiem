#!/usr/bin/env python3
"""The upright film in three parts for WhatsApp Status, which plays 90 seconds at a time: python3 parts.py <film.mp4> <out folder>

Each part starts where the story turns: one sale; what is underneath, and other businesses; the owner's day.
"""
import json
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

FILM, OUT = sys.argv[1], Path(sys.argv[2])
T = json.loads((Path(__file__).parent / "timeline.json").read_text())
at = {s["id"]: s["at"] for s in T["scenes"]}
cuts = [0, at["under"], at["kitchen"], T["dur"]]


def part(n):
    a, d = cuts[n], cuts[n + 1] - cuts[n]
    assert d < 89
    ends = f"fade=in:d=.35:color=0x040d0a,fade=out:st={d - .45:.3f}:d=.42:color=0x040d0a,scale=720:1280:flags=lanczos"
    x = ["ffmpeg", "-v", "error", "-y", "-ss", f"{a:.4f}", "-t", f"{d:.4f}", "-i", FILM, "-vf", ends, "-c:v", "libx264", "-preset", "medium", "-b:v", "1450k", "-aq-mode", "3", "-pix_fmt", "yuv420p"]
    with tempfile.TemporaryDirectory() as t:
        subprocess.run([*x, "-pass", "1", "-passlogfile", t + "/p", "-an", "-f", "null", "-"], check=True)
        out = OUT / f"taskiem-story-status-{n + 1}.mp4"
        subprocess.run([*x, "-pass", "2", "-passlogfile", t + "/p", "-af", f"afade=in:d=.2,afade=out:st={d - .6:.3f}:d=.58", "-c:a", "aac", "-b:a", "112k", "-movflags", "+faststart", str(out)], check=True)
    return f"{out} {d:.1f} s {out.stat().st_size / 1e6:.1f} MB"


with ThreadPoolExecutor(3) as pool:
    print(*pool.map(part, range(3)), sep="\n")
