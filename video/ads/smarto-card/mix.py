#!/usr/bin/env python3
"""The sound of one cut (the full film, a part or a clip), from timeline.json:
the voice in its places, soft music under it, the sounds of the picture.

    python3 mix.py <cut> <out.wav>
"""
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

HERE = Path(__file__).parent
T = json.loads((HERE / "timeline.json").read_text())
SCENES, CUT = {s["id"]: s for s in T["scenes"]}, T["cuts"][sys.argv[1]]
SR = 48000
rng = np.random.default_rng(3)


def load(name, ch=2, extra=()):
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", str(HERE / f"audio/{name}.mp3"), *extra, "-f", "f32le", "-ac", str(ch), "-ar", str(SR), "-"], capture_output=True, check=True).stdout
    return np.frombuffer(raw, np.float32).reshape(-1, ch).astype(np.float64)


def add(bus, x, t, g=1.0):
    i, j = int(round(t * SR)), 0
    if i < 0:
        j, i = -i, 0
    n = min(len(x) - j, len(bus) - i)
    if n > 0:
        bus[i:i + n] += x[j:j + n] * g


def smooth(x, sec):
    k = max(1, int(sec * SR))
    c = np.cumsum(np.concatenate([np.zeros(k), x]))
    return (c[k:] - c[:-k]) / k


def st(x):
    return np.stack([x, x], 1)


def band(x, lo, hi):
    F, f = np.fft.rfft(x), np.fft.rfftfreq(len(x), 1 / SR)
    return np.fft.irfft(F / (1 + (lo / np.maximum(f, 1)) ** 4) / (1 + (f / hi) ** 4), len(x))


# ---- where each scene starts in this cut
starts, t = [], 0.0
for sid in CUT:
    starts.append(t)
    t += SCENES[sid]["dur"]
DUR, N = t, int(round(t * SR))

# ---- the voice: a phrase cut from its take, set in its place, evened out
slow = [] if T["speed"] == 1 else ["-af", f"atempo={T['speed']}"]
takes = {k: load(k, 1, slow)[:, 0] for k in ("one", "two")}
v = np.zeros(N)
for sid, a in zip(CUT, starts):
    for pid, at in SCENES[sid]["voice"]:
        p = T["voice"][pid]
        x = takes[p["take"]][int(p["in"] / T["speed"] * SR):int(p["out"] / T["speed"] * SR)].copy()
        i, j = int(.02 * SR), int(.07 * SR)
        x[:i] *= np.linspace(0, 1, i)
        x[-j:] *= np.linspace(1, 0, j)
        add(v, x, a + at)
v = band(v, 80, 15000)
v += .22 * band(v, 2600, 7500)                                   # a little presence
env = np.sqrt(smooth(v * v, .012)) + 1e-6
v *= smooth(np.where(env > .06, (.06 / env) ** .4, 1.0), .006)     # gentle, over the threshold
v *= .15 / np.sqrt((v[np.abs(v) > .01] ** 2).mean())

# ---- the music: 100 beats a minute. It ends with the cut, on its own ending; whole bars are gone
# back over (or left out) in its middle, on the beat, so nothing is heard of it
m, BAR, BEAT = load("music"), 2.4, 19.5
END, need = len(m) / SR, N / SR
jump = need - (END - 10)                  # how much more is needed than it has
bars = int(np.ceil(jump / BAR))
s0 = END - need + bars * BAR                                       # where it starts, so that the bars are whole
hops = max(1, int(np.ceil(bars / 46)))
music, at, x = np.zeros((0, 2)), s0, int(.05 * SR)
for i in range(hops):
    n = bars // hops + (i < bars % hops)
    if n == 0:
        continue
    out = BEAT + 52 * BAR - .03 if n > 0 else BEAT + BAR * np.ceil(max(s0 + 2 - BEAT, need / 2 - 12) / BAR) - .03
    seg, nxt = m[int(at * SR):int(out * SR) + x].copy(), out - n * BAR
    if len(music):
        seg[:x] *= np.linspace(0, 1, x)[:, None]
        music[-x:] += seg[:x]
        seg = seg[x:]
    seg[-x:] *= np.linspace(1, 0, x)[:, None]
    music, at = np.concatenate([music, seg]), nxt
seg = m[int(at * SR):].copy()
if len(music):
    seg[:x] *= np.linspace(0, 1, x)[:, None]
    music[-x:] += seg[:x]
    seg = seg[x:]
music = np.concatenate([music, seg, np.zeros((N, 2))])[:N]
if need < 60:                                                      # a short clip: its beat from the start, and a fade
    music = m[int((BEAT - .03) * SR):][:N].copy()
    music[-int(3 * SR):] *= np.linspace(1, 0, int(3 * SR))[:, None]
talk = smooth((np.sqrt(smooth(v * v, .05)) > .012).astype(float), .5)
talk = np.roll(talk, -int(.2 * SR))
music *= (.50 - .30 * np.clip(talk * 1.3, 0, 1))[:, None]
i, j = int(.6 * SR), int(.5 * SR)
music[:i] *= np.linspace(0, 1, i)[:, None]
music[-j:] *= np.linspace(1, 0, j)[:, None] ** 2

# ---- the sounds
tm = lambda sec: np.arange(int(sec * SR)) / SR
noise = lambda sec: rng.standard_normal(int(sec * SR))
q = tm(.05)
key = st(band(noise(.05), 1500, 8000) * np.exp(-q * 190) + .5 * np.sin(2 * np.pi * 320 * q) * np.exp(-q * 130))
q = tm(.12)
tap = st(np.sin(2 * np.pi * (190 * q + 240 * (1 - np.exp(-q * 60)) / 60)) * np.exp(-q * 42) + .25 * band(noise(.12), 2000, 9000) * np.exp(-q * 220))
q = tm(.22)
pop = st(np.sin(2 * np.pi * (420 * q + 900 * q * q * 2)) * np.exp(-q * 24) * (1 - np.exp(-q * 700)))
q = tm(.34)
w = np.maximum(q - .07, 0)
recv = st(.6 * np.sin(2 * np.pi * 880 * q) * np.exp(-q * 22) + .6 * np.sin(2 * np.pi * 1318.5 * w) * np.exp(-w * 17) * (q > .07))
q = tm(.62)
whoosh = st(band(noise(.62), 300, 2600) * np.sin(np.pi * np.minimum(q / .62, 1)) ** 3)
S = {"whoosh": whoosh, "key": key, "tap": tap, "pop": pop, "recv": recv, "chime": load("chime"), "card": load("card")}
S = {n: s / np.abs(s).max() for n, s in S.items()}
late, level = {"card": .35}, {"whoosh": .10, "key": .10, "tap": .24, "pop": .24, "recv": .18, "chime": .26, "card": .26}
fx = np.zeros((N, 2))
for sid, a in zip(CUT, starts):
    for at, n, g in SCENES[sid]["sfx"]:
        add(fx, S[n], a + at - late.get(n, 0), g * level[n])

mix = music + st(v) + fx
mix = np.tanh(mix * 1.05) / 1.05
mix *= .89 / max(np.abs(mix).max(), .89)
with wave.open(sys.argv[2], "wb") as f:
    f.setnchannels(2), f.setsampwidth(2), f.setframerate(SR)
    f.writeframes((mix * 32767).astype(np.int16).tobytes())
db = lambda x: round(20 * np.log10(np.sqrt((x ** 2).mean()) + 1e-9), 1)
on = np.abs(talk) > .8
print(sys.argv[1], f"{DUR:.1f} s", "voice", db(v[on]), "music under it", db(music[on]), "music alone", db(music[talk < .05]))
