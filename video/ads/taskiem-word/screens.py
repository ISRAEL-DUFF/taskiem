#!/usr/bin/env python3
"""The pictures for "Give it a word": the app's screens as whole phone screens (status bar, keyboard, camera),
and the web builder's parts, cut out of what builder/capture.cjs took of the real one.

    python3 screens.py <films> <out> <captures> [web]

<films>: film_word_test.dart's, drawn at VIDEO_RATIO=3.
"""
import json
import multiprocessing as mp
import sys
from pathlib import Path

import numpy as np
from PIL import Image

FILMS, OUT, CAP = (Path(p).resolve() for p in sys.argv[1:4])
ONLY = sys.argv[4:]


def web():
    out = OUT / "web"
    out.mkdir(parents=True, exist_ok=True)
    for f in CAP.glob("*.png"):
        if f.name[:2] == "m-" or f.name.split("-")[0] in ("restock", "damage", "visit", "pay", "order", "form", "monday", "label"):
            Image.open(f).convert("RGBA").save(out / f.name)
    for n in ("shell", "live"):
        x = np.asarray(Image.open(CAP / f"{n}.png").convert("RGB"), np.float32) / 255
        u = np.clip((x.max(2, keepdims=True) - .12) / .4, 0, 1)                # the dark ground and its dots a little lighter, what is bright as it is
        Image.fromarray((np.clip(x * (1 + .9 * (1 - u * u * (3 - 2 * u))), 0, 1) * 255).round().astype(np.uint8)).save(out / f"{n}.jpg", quality=95, subsampling=0)
    ground = (22, 22, 20)
    k = 2428 / 1816 * 2                                                     # (measured on a picture half as wide)
    for f in sorted(CAP.glob("use-*.png")):                                  # the panel: its switch, its name, its word
        im = Image.open(f).convert("RGB")
        if im.width != 2428:
            continue
        ground = im.getpixel((im.width - 5, 5))
        a = Image.new("RGB", (2428 + 260, 1330 + 200), ground)
        a.paste(im.crop((0, 0, 2428, min(im.height, 1330))), (130, 100))
        a.save(out / f.name)
    w = Image.open(CAP / "win-check.png").convert("RGB")                     # 3 pixels to a point
    s = w.width / 1300
    w.crop([round(v * s) for v in (318, 88, 964, 346)]).save(out / "rule.png")
    w.crop([round(v * s) for v in (8, 164, 292, 286)]).save(out / "asks.png")
    Image.open(CAP / "pick.png").convert("RGB").save(out / "pick.png")
    Image.open(CAP / "pick-code.png").convert("RGB").crop((20, 694, 1150, 874)).save(out / "code.png")   # the row alone
    t = Image.open(CAP / "tested.png").convert("RGB")                        # 2.4 pixels to a point
    k = t.width / 1600
    t.crop([round(v * k) for v in (76, 74, 640, 116)]).save(out / "tested.png")


def phones():
    sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
    sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
    import screens as X
    C, S, marks = X.C, X.S, {}
    for film, clock in {"small": "10:12", "big": "10:05", "kemi": "10:12"}.items():
        ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", clock)
        box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
        src, out = FILMS / f"word-{film}", OUT / film
        meta = json.loads((src / "cues.json").read_text())
        out.mkdir(parents=True, exist_ok=True)
        X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={}, src=src, out=out, cues=meta["cues"])
        with mp.get_context("fork").Pool(4) as pool:
            pool.map(X.one, range(meta["frames"]), chunksize=10)
        marks[film] = {**{c["text"]: round(c["t"], 3) for c in meta["cues"] if c["kind"] == "say"}, "end": round((meta["frames"] - 1) / 30, 3)}
        print(film, meta["frames"], flush=True)
    (Path(__file__).parent / "figures/cues.json").write_text(json.dumps(marks, indent=1))              # where each thing happens in them


web()
if "web" not in ONLY:
    phones()
