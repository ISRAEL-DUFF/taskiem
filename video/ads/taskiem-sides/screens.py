#!/usr/bin/env python3
"""The pictures for "Both Sides of Gorro": the app's screens as whole phone screens (status bar, keyboard, camera),
and the web builder's canvas in its parts.

    python3 screens.py <films> <out> <captures> [web | <film>…]

<films>: film_sides_test.dart's, drawn at VIDEO_RATIO=3.
"""
import fcntl
import json
import multiprocessing as mp
import sys
from pathlib import Path

from PIL import Image

FILMS, OUT, CAP = (Path(p).resolve() for p in sys.argv[1:4])
ONLY = sys.argv[4:]
CLOCK = {
    "musa1": "19:20", "musa2": "19:24", "tolu": "08:12", "church1": "13:20", "church2": "13:31", "church3": "13:46", "church4": "14:02",
    "guard1": "11:02", "guard2": "13:41", "guard3": "15:18", "ajo": "10:20", "round1": "12:04", "round2": "16:30", "trip": "18:12",
    "circle0": "18:20", "circle1": "09:40", "circle2": "13:15", "circle3": "19:22", "circle4": "16:05", "both": "10:10",
    "in1": "07:52", "in2": "07:55", "in3": "07:58", "sade": "10:04", "tunde": "14:12", "week": "17:40", "pay1": "10:15", "pay2": "11:30", "pay3": "09:02",
    "kemi": "08:05", "approve": "08:09", "balances": "08:10",
}
FIG = Path(__file__).parent / "figures"


def web():
    """The builder's canvas: each card large, and the window without them."""
    out = OUT / "web"
    out.mkdir(parents=True, exist_ok=True)
    for f in (CAP / "web").glob("n-*.png"):
        Image.open(f).convert("RGBA").save(out / f.name)
    for n in ("shell", "whole"):
        Image.open(CAP / "web" / f"{n}.png").convert("RGB").save(out / f"{n}.jpg", quality=95, subsampling=0)
    for f in ("flow.json", "shell.json"):
        (FIG / f).write_text((CAP / "web" / f).read_text())


def phones(names):
    sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
    sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
    import screens as X
    C, S = X.C, X.S
    for film in names:
        ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", CLOCK[film])
        box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
        src, out = FILMS / f"sides-{film}", OUT / film
        meta = json.loads((src / "cues.json").read_text())
        out.mkdir(parents=True, exist_ok=True)
        X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={}, src=src, out=out, cues=meta["cues"])
        with mp.get_context("fork").Pool(2) as pool:
            pool.map(X.one, range(meta["frames"]), chunksize=10)
        f = FIG / "cues.json"                                                # where each thing happens in them
        lock = open(FIG.parent / ".cues.lock", "w")
        fcntl.flock(lock, fcntl.LOCK_EX)
        marks = json.loads(f.read_text()) if f.exists() else {}
        marks[film] = {**{c["text"]: round(c["t"], 3) for c in meta["cues"] if c["kind"] == "say"}, "end": round((meta["frames"] - 1) / 30, 3)}
        f.write_text(json.dumps(marks, indent=1))
        f = FIG / "taps.json"                                                # and where it is pressed
        taps = json.loads(f.read_text()) if f.exists() else {}
        taps[film] = [[round(c["t"], 3), round(c["x"], 1), round(c["y"], 1)] for c in meta["cues"] if c["kind"] == "tap"]
        f.write_text(json.dumps(taps))
        lock.close()
        print(film, meta["frames"], flush=True)


if not ONLY or "web" in ONLY:
    web()
if ONLY != ["web"]:
    phones(ONLY or CLOCK)
