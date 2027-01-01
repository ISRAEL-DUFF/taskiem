#!/usr/bin/env python3
"""The pictures for "Zero Buffering": the app's screens as whole phone screens (status bar, keyboard, camera),
and the web's pages in their parts.

    python3 screens.py <films> <out> <captures> [web | <film>…]

<films>: film_buff_test.dart's, drawn at VIDEO_RATIO=3.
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
    "boma1": "19:20", "boma2": "19:24", "boma3": "19:26", "step2": "10:02", "step3": "08:48", "step4": "11:10", "ngozi": "19:31", "estate": "20:10",
    "due": "10:00", "night": "23:40", "in1": "07:52", "in2": "07:55", "in3": "07:58", "clock": "08:16", "take": "09:30", "job": "11:08",
    "ibiso": "13:04", "tamuno": "15:22", "week": "17:40", "approve": "08:42", "pay1": "10:15", "pay2": "11:30", "pay3": "09:02", "slip": "10:06",
}
THEN = {"night": ("paid", "23:41")}                                          # the clock moves on, from a cue
FIG = Path(__file__).parent / "figures"


def web():
    """The web's pages: "Make your app", and the two workflows' cards, each large."""
    out = OUT / "web"
    out.mkdir(parents=True, exist_ok=True)
    for f in (CAP / "web").glob("*.png"):
        i = Image.open(f)
        if f.stem.startswith("make"):
            i.convert("RGB").save(out / f"{f.stem}.jpg", quality=95, subsampling=0)
        elif not f.stem.endswith("whole"):
            i.convert("RGBA").save(out / f.name)
    for f in ("make.json", "outage.json", "invoices.json"):
        (FIG / f).write_text((CAP / "web" / f).read_text())


def phones(names):
    sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "smarto"))
    sys.argv = [sys.argv[0], str(FILMS), str(OUT)]
    import screens as X
    C, S = X.C, X.S
    for film in names:
        src, out = FILMS / f"buff-{film}", OUT / film
        meta = json.loads((src / "cues.json").read_text())
        out.mkdir(parents=True, exist_ok=True)
        said = {c["text"]: c["t"] for c in meta["cues"] if c["kind"] == "say"}
        cue, later = THEN.get(film, (None, None))
        turn = round(said[cue] * 30) if cue else meta["frames"]
        for clock, frames in ((CLOCK[film], range(turn)), (later, range(turn, meta["frames"]))):
            if not clock:
                continue
            ph = C.Phone((C.BODY_W * S, C.BODY_H * S), C.BODY_H * S, 0, (0, 0, 0), "light", clock)
            box = (ph.sx, ph.sy, ph.sx + ph.sw, ph.sy + ph.sh)
            X.G.update(ph=ph, layers={k: v.crop(box) for k, v in ph.layers.items()}, kb={}, src=src, out=out, cues=meta["cues"])
            with mp.get_context("fork").Pool(2) as pool:
                pool.map(X.one, frames, chunksize=10)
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
