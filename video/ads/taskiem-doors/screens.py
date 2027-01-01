#!/usr/bin/env python3
"""The pictures for "Two doors": the app's screens as whole phone screens (status bar, keyboard, camera),
and the web's parts, cut out of what was taken of the real pages.

    python3 screens.py <films> <out> <captures> [web | <film>…]

<films>: film_doors_test.dart's, drawn at VIDEO_RATIO=3.
"""
import json
import multiprocessing as mp
import sys
from pathlib import Path

import numpy as np
from PIL import Image

FILMS, OUT, CAP = (Path(p).resolve() for p in sys.argv[1:4])
ONLY = sys.argv[4:]
CLOCK = {"tolu": "08:12", "ajo": "10:20", "round1": "12:04", "round2": "16:30", "trip": "18:12", "circle1": "09:40", "circle2": "13:15", "circle3": "19:22", "circle4": "21:05", "guard1": "11:02", "guard2": "13:41", "guard3": "15:18", "bisi": "22:46", "both": "17:00"}
FIG = Path(__file__).parent / "figures"


def light(im, by=.9):
    """The dark ground a little lighter, what is bright as it is."""
    x = np.asarray(im.convert("RGB"), np.float32) / 255
    u = np.clip((x.max(2, keepdims=True) - .12) / .4, 0, 1)
    return Image.fromarray((np.clip(x * (1 + by * (1 - u * u * (3 - 2 * u))), 0, 1) * 255).round().astype(np.uint8))


def web():
    out = OUT / "web"
    out.mkdir(parents=True, exist_ok=True)

    def cut(src, name, x, y, x2, y2, k=3, by=.9):
        light(Image.open(CAP / src).crop([round(v * k) for v in (x, y, x2, y2)]), by).save(out / name)

    cut("conn2.png", "conn.png", 0, 0, 1400, 900)
    cut("conn2.png", "addr.png", 278, 330, 874, 442)
    cut("conn2.png", "key.png", 278, 1594, 874, 1782)
    cut("conn2.png", "asks.png", 980, 594, 1344, 975)
    cut("conn2.png", "answers.png", 980, 980, 1344, 1362)
    cut("conn2.png", "card.png", 986, 366, 1338, 584)
    for n in range(74):
        cut(f"type-{n:02}.png", f"type-{n:02}.png", 40, 0, 720, 330)
    cut("type-w.png", "type-w.png", 40, 0, 720, 330)
    cut("make2.png", "ask.png", 976, 258, 1348, 528)
    cut("make2.png", "serve.png", 976, 716, 1348, 880)
    cut("make2.png", "named.png", 976, 1054, 1348, 1268)
    cut("salon-app.png", "publish.png", 278, 60, 1372, 208)
    cut("table.png", "table.png", 0, 0, 860, 393.8)
    t = Image.open(out / "table.png")    # and as it stood before Bisi booked: without the newest row
    b = Image.new("RGB", (t.width, t.height - 150))
    b.paste(t.crop((0, 0, t.width, 123)))
    b.paste(t.crop((0, 273, t.width, t.height)), (0, 123))
    b.save(out / "table0.png")
    w = light(Image.open(CAP / "flow-shell.png"))
    w.save(out / "flow.jpg", quality=95, subsampling=0)
    for f in CAP.glob("f-*.png"):
        Image.open(f).convert("RGBA").save(out / f.name)
    Image.open(CAP / "share.png").convert("RGB").crop([v * 3 for v in (321, 364, 541, 584)]).save(out / "qr.png")
    (FIG / "flow.json").write_text((CAP / "flow.json").read_text())
    (FIG / "table.json").write_text((CAP / "table.json").read_text())


def phones(names):
    sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
    sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
    import screens as X
    C, S = X.C, X.S
    for film in names:
        ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", CLOCK[film])
        box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
        src, out = FILMS / f"doors-{film}", OUT / film
        meta = json.loads((src / "cues.json").read_text())
        out.mkdir(parents=True, exist_ok=True)
        X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={}, src=src, out=out, cues=meta["cues"])
        with mp.get_context("fork").Pool(2) as pool:
            pool.map(X.one, range(meta["frames"]), chunksize=10)
        f = FIG / "cues.json"                                                # where each thing happens in them
        marks = json.loads(f.read_text()) if f.exists() else {}
        marks[film] = {**{c["text"]: round(c["t"], 3) for c in meta["cues"] if c["kind"] == "say"}, "end": round((meta["frames"] - 1) / 30, 3)}
        f.write_text(json.dumps(marks, indent=1))
        print(film, meta["frames"], flush=True)


if not ONLY or "web" in ONLY:
    web()
if ONLY != ["web"]:
    phones(ONLY or CLOCK)
