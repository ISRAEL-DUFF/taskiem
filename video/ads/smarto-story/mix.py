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

# ---- the music: as long as the cut (its middle again, crossed over slowly), lower under the voice
m, x = load("music"), int(4 * SR)
END = 170 * SR                                                     # before its own ending
music = m[:END].copy()
while len(music) < N:
    u = np.linspace(0, np.pi / 2, x)[:, None]
    more = m[24 * SR:END]
    music = np.concatenate([music[:-x], music[-x:] * np.cos(u) + more[:x] * np.sin(u), more[x:]])
music = music[:N]
talk = smooth((np.sqrt(smooth(v * v, .05)) > .012).astype(float), .5)
talk = np.roll(talk, -int(.2 * SR))
music *= (.50 - .30 * np.clip(talk * 1.3, 0, 1))[:, None]
i, j = int(.6 * SR), int(2.2 * SR)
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
S = {"key": key, "tap": tap, "pop": pop, "recv": recv, "chime": load("chime"), "card": load("card")}
S = {n: s / np.abs(s).max() for n, s in S.items()}
late, level = {"card": .35}, {"key": .12, "tap": .24, "pop": .24, "recv": .18, "chime": .26, "card": .26}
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
