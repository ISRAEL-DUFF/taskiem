#!/usr/bin/env python3
"""The app's screens for "Did the money enter?", as whole phone screens (status bar, keyboard, camera).

    python3 screens.py <films> <out>

<films>: film_money_test.dart's, drawn at VIDEO_RATIO=3.
"""
import json
import multiprocessing as mp
import sys
from pathlib import Path

FILMS, OUT = (Path(p).resolve() for p in sys.argv[1:3])
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
import screens as X  # noqa: E402

C, S = X.C, X.S
CLOCK = {"chat": "19:06", "day": "19:08", "payout": "19:09", "match": "19:11", "sale": "19:14", "leaks": "19:15"}


def phone(clock):
    ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", clock)
    box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
    X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={})


for film, clock in CLOCK.items():
    src, out = FILMS / f"money-{film}", OUT / film
    meta = json.loads((src / "cues.json").read_text())
    out.mkdir(parents=True, exist_ok=True)
    X.G.update(src=src, out=out, cues=meta["cues"])
    n = meta["frames"] if meta["frames"] > 5 else 1
    phone(clock)
    with mp.get_context("fork").Pool(4) as pool:
        pool.map(X.one, range(n), chunksize=10)
    print(film, meta["frames"], flush=True)
