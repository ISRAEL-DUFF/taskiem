#!/usr/bin/env python3
"""The app's screens for the story film, as whole phone screens (status bar, keyboard, camera).

    python3 screens.py <films> <store> <out>

<films>: film_story_test.dart's, drawn at VIDEO_RATIO=3. <store>: the pictures
test/looks.dart writes with STORE_DIR set (the wall of phones).
"""
import multiprocessing as mp
import sys
from pathlib import Path

from PIL import Image

FILMS, STORE, OUT = (Path(p).resolve() for p in sys.argv[1:4])
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
import json  # noqa: E402

import screens as X  # noqa: E402

C, S, W = X.C, X.S, 1170
CLOCK = {"nneka": "08:12", "orders-a": "08:12", "orders-b": "08:12", "matched": "08:13", "stock-12": "08:12", "stock-11": "08:13", "settings": "07:30", "phones": "10:34",
         "phones-money": "10:34", "owing": "09:00", "kitchen": "07:00", "smarto": "13:10", "boss": "15:16", "night": "21:40", "leaks": "21:41"}
PAID = 276  # the picture where her transfer lands: a minute later
WALL = "today team payroll bookings riders school wallet invoices tasks suppliers smarto-one places transactions".split()


def phone(clock):
    ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", clock)
    box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
    X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={})


for film, clock in CLOCK.items():
    src, out = FILMS / f"story-{film}", OUT / film
    meta = json.loads((src / "cues.json").read_text())
    out.mkdir(parents=True, exist_ok=True)
    X.G.update(src=src, out=out, cues=meta["cues"])
    n = meta["frames"] if meta["frames"] > 5 else 1
    for clock, part in [("08:12", range(PAID)), ("08:13", range(PAID, n))] if film == "nneka" else [(clock, range(n))]:
        phone(clock)
        with mp.get_context("fork").Pool(4) as pool:
            pool.map(X.one, part, chunksize=10)
    print(film, meta["frames"], flush=True)

# The wall: drawn from the top of the page, so the space behind the clock is its first row, drawn on up.
phone("10:20")
(OUT / "wall").mkdir(exist_ok=True)
for name in WALL:
    a = Image.open(STORE / f"{name}-light.png").convert("RGB")
    a = a.resize((W, round(a.height * W / a.width)), Image.LANCZOS)
    top = 47 * S
    img = Image.new("RGB", (W, 844 * S), "white")
    img.paste(a.crop((0, 0, W, 1)).resize((W, top)), (0, 0))
    img.paste(a, (0, top))
    p = OUT / "wall" / "f00000.png"
    img.save(p)
    X.G.update(src=OUT / "wall", out=OUT / "wall", cues=[])
    (OUT / "wall" / "00000.jpg").unlink(missing_ok=True)
    X.one(0)
    (OUT / "wall" / "00000.jpg").rename(OUT / "wall" / f"{name}.jpg")
    p.unlink()
print("wall", len(WALL))
