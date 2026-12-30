#!/usr/bin/env python3
"""The app's screens for "Results night", as whole phone screens (status bar, keyboard, camera).

    python3 screens.py <films> <out> <figures>

<films>: film_results_test.dart's, drawn at VIDEO_RATIO=3. <figures>: what figures/make.sh made.
"""
import json
import multiprocessing as mp
import sys
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw

FILMS, OUT, FIG = (Path(p).resolve() for p in sys.argv[1:4])
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
import screens as X  # noqa: E402

C, S = X.C, X.S
CLOCK = {"read": "23:19", "head": "14:38"}


def phone(clock):
    ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", clock)
    box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
    X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={})


for film, clock in CLOCK.items():
    src, out = FILMS / f"results-{film}", OUT / film
    meta = json.loads((src / "cues.json").read_text())
    out.mkdir(parents=True, exist_ok=True)
    X.G.update(src=src, out=out, cues=meta["cues"])
    n = meta["frames"] if meta["frames"] > 5 else 1
    phone(clock)
    with mp.get_context("fork").Pool(4) as pool:
        pool.map(X.one, range(n), chunksize=10)
    print(film, meta["frames"], flush=True)


# ---- his father's phone that evening: the family page scrolled to the result, the card opened and then read closer; and the check page
def over(img):
    """The status bar and the camera over a page, as over the app's own."""
    a = np.asarray(img.convert("L"), np.float32)
    for name, dark in (("status", a[:120].mean() > 128), ("gesture", a[-60:].mean() > 128), ("static", True)):
        layer = X.G["layers"][(name, dark)]
        img.paste(layer, (0, 0), layer)
    return img


def soft(u):
    return u * u * (3 - 2 * u)


def family(n):
    y = round(1290 * soft(min(1, n / 40)))
    img = Image.new("RGB", (1170, 2532), "white")
    img.paste(PAGE.crop((0, y, 1170, y + 2532 - 141)), (0, 141))
    over(img).save(OUT / "family" / f"{n:05d}.jpg", quality=93, subsampling=0)


def pdf(n):
    u = soft(min(1, n / 60))
    k, x, y = .4716 + (.77 - .4716) * u, -82 * u, (2532 - 3508 * .4716) / 2 * (1 - u) + 141 * u      # the page's size, and where its corner is
    img = Image.new("RGB", (1170, 2532), "#dfe4e1")
    sheet = CARD.resize((round(2481 * k), round(3508 * k)), Image.LANCZOS)
    img.paste(sheet, (round(x), round(y)))
    ImageDraw.Draw(img).rectangle((0, 0, 1170, 141), fill="#dfe4e1")
    over(img).save(OUT / "pdf" / f"{n:05d}.jpg", quality=93, subsampling=0)


PAGE, CARD, CHECK = (Image.open(FIG / f).convert("RGB") for f in ("family-all.png", "card.png", "check-all.png"))
phone("19:43")
for d in ("family", "pdf"):
    (OUT / d).mkdir(exist_ok=True)
with mp.get_context("fork").Pool(4) as pool:
    pool.map(family, range(41))
    pool.map(pdf, range(61))
phone("19:51")
page = Image.new("RGB", (1170, 2532), "#f5f5f5")
page.paste("white", (0, 0, 1170, 141))
page.paste(CHECK, (0, 141))
over(page).save(OUT / "check.jpg", quality=95, subsampling=0)
CARD.resize((1654, 2339), Image.LANCZOS).save(OUT / "card.png")
