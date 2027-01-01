#!/usr/bin/env python3
"""Each side of Gorro as a film of its own, from the finished one: python3 halves.py <film.mp4> <out folder> [name]

The side you see: from the start to "grow", then the last words and the card.
The side you don't: who Gorro is, then from "work" to the end."""
import json
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

FILM, OUT, NAME = sys.argv[1], Path(sys.argv[2]), sys.argv[3] if len(sys.argv) > 3 else ""
T = json.loads((Path(__file__).parent / "timeline.json").read_text())
SC = {s["id"]: s for s in T["scenes"]}
said = lambda s, k, e: SC[s]["at"] + SC[s]["v"][k][e]
DARK = "0x040d0a"
HALVES = {
    "see": [(0, SC["work"]["at"], .05, 1.2), (said("both", "b79", 0) - .7, T["dur"], .45, .05)],
    "dont": [(0, said("gorro", "a1", 1) + .55, .05, .5), (SC["work"]["at"], T["dur"], .5, .05)],
}


def half(n):
    f, ins, streams = [], [], ""
    for i, (a, b, i_, o_) in enumerate(HALVES[n]):
        a, b = round(a * 30) / 30, round(b * 30) / 30
        d = b - a
        ins += ["-ss", f"{a:.4f}", "-t", f"{d:.4f}", "-i", FILM]    # each piece opened by itself: in one pass the waiting pictures fill the memory
        f.append(f"[{i}:v]setpts=PTS-STARTPTS,fade=in:d={i_}:color={DARK},fade=out:st={d - o_:.3f}:d={o_}:color={DARK}[v{i}]")
        f.append(f"[{i}:a]asetpts=PTS-STARTPTS,afade=in:d={i_},afade=out:st={d - o_:.3f}:d={o_}[a{i}]")
        streams += f"[v{i}][a{i}]"
    out = OUT / f"the-side-you-{n}{NAME}.mp4"
    subprocess.run(["ffmpeg", "-v", "error", "-y", *ins, "-filter_complex", ";".join(f) + f";{streams}concat=n=2:v=1:a=1[v][a]", "-map", "[v]", "-map", "[a]",
                    "-c:v", "libx264", "-preset", "medium", "-crf", "18", "-aq-mode", "3", "-maxrate", "14M", "-bufsize", "28M", "-pix_fmt", "yuv420p", "-g", "60",
                    "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv", "-c:a", "aac", "-b:a", "224k", "-movflags", "+faststart", str(out)], check=True)
    return f"{out} {sum(b - a for a, b, *_ in HALVES[n]):.1f} s {out.stat().st_size / 1e6:.0f} MB"


with ThreadPoolExecutor(2) as pool:
    print(*pool.map(half, HALVES), sep="\n")
