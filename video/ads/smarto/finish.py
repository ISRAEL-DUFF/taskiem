#!/usr/bin/env python3
"""Averages the fast moments' pictures (motion blur), then joins pictures and
sound: python3 finish.py <frames folder> <mix.wav> <out.mp4> [ad folder]"""
import json
import multiprocessing as mp
import subprocess
import sys
from pathlib import Path

import numpy as np
from PIL import Image

F, WAV, OUT = Path(sys.argv[1]), sys.argv[2], sys.argv[3]
T = json.loads((Path(sys.argv[4]) if len(sys.argv) > 4 else Path(__file__).parent).joinpath("timeline.json").read_text())


def one(n):
    out = F / f"f{n:05d}.jpg"
    subs = sorted(F.glob(f"b{n:05d}_*.jpg"))
    if subs and not out.exists():
        # in linear light, as a camera's shutter adds it up
        a = sum((np.asarray(Image.open(s), np.float32) / 255) ** 2.2 for s in subs) / len(subs)
        Image.fromarray((a ** (1 / 2.2) * 255 + .5).astype(np.uint8)).save(out, quality=96, subsampling=0)


if __name__ == "__main__":
    n = round(T["dur"] * T["fps"])
    with mp.get_context("fork").Pool(4) as p:
        p.map(one, range(n), chunksize=8)
    lost = [i for i in range(n) if not (F / f"f{i:05d}.jpg").exists()]
    if lost:
        sys.exit(f"{len(lost)} pictures missing, from {lost[0]}")
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-framerate", str(T["fps"]), "-i", str(F / "f%05d.jpg"), "-i", WAV,
                    "-vf", "scale=out_color_matrix=bt709:out_range=tv,format=yuv420p", "-af", "volume=1.4dB,alimiter=limit=0.88:level=false",
                    "-c:v", "libx264", "-preset", "medium", "-crf", "17", "-maxrate", "20M", "-bufsize", "30M", "-profile:v", "high",
                    "-colorspace", "bt709", "-color_primaries", "bt709", "-color_trc", "bt709", "-color_range", "tv",
                    "-c:a", "aac", "-b:a", "256k", "-movflags", "+faststart", "-t", str(T["dur"]), OUT], check=True)
    print(OUT)
