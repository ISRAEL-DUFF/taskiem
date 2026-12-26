#!/usr/bin/env python3
"""The app's frames as whole phone screens (status bar, keyboard, camera), for
the ad's 3D phone: 1170 x 2532 JPEGs, no phone body and no tap rings (the ad
draws both).

    python3 video/ads/smarto/screens.py <films folder> <out folder> [name prefix, films…]

A film may name its clock: "money@13:40" (12:50 when it does not).
"""
import json
import multiprocessing as mp
import sys
from pathlib import Path

import numpy as np
from PIL import Image

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "phone"))
import compose as C  # noqa: E402

SRC, OUT = Path(sys.argv[1]), Path(sys.argv[2])
S = 3
G = {}


def one(i):
    ph, cues = G["ph"], G["cues"]
    out = G["out"] / f"{i:05d}.jpg"
    if out.exists():
        return
    img = Image.open(G["src"] / f"f{i:05d}.png").convert("RGB")
    t = i / 30
    # A frame shows the keyboard after its step, so it is read one frame on.
    t += 1 / 30
    p, h, key, kind = C.keyboard_state(cues, t)
    if p > 0.001:
        k = (round(p, 4), key, kind)
        cache = G.setdefault("kb", {})
        if k not in cache:
            top = int((C.SCREEN_H - h * p) * S)
            cache[k] = (top, C.keyboard_layer(ph, cues, t, "light").crop((0, top, ph.sw, ph.sh)))
        top, layer = cache[k]
        img.paste(layer, (0, top), layer)
    a = np.asarray(img.convert("L"), np.float32)
    for name, dark in (("status", a[:120].mean() > 128), ("gesture", a[-60:].mean() > 128), ("static", True)):
        layer = G["layers"][(name, dark)]
        img.paste(layer, (0, 0), layer)
    img.save(out, quality=93, subsampling=0)


if __name__ == "__main__":
    for film in sys.argv[4:] or ("save", "pay", "one"):
        film, _, clock = film.partition("@")
        ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", clock or "12:50")
        box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
        G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()})
        src = SRC / f"{sys.argv[3] if len(sys.argv) > 3 else "ad-smarto-"}{film}"
        meta = json.loads((src / "cues.json").read_text())
        out = OUT / film
        out.mkdir(parents=True, exist_ok=True)
        G.update(src=src, out=out, cues=meta["cues"], kb={})
        with mp.get_context("fork").Pool(4) as pool:
            pool.map(one, range(60, meta["frames"]), chunksize=20)
        print(film, meta["frames"], flush=True)
