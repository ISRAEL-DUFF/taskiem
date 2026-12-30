#!/usr/bin/env python3
"""The ad's sound, from timeline.json: voice, music (its intro four beats
longer, so the drop lands on "ONE name"), and the sounds of the picture.

    python3 mix.py <audio folder: a.mp3 c1.mp3 music.mp3 impact/whoosh/chime/card.mp3> <out.wav> [ad folder]

Another ad's folder (its timeline.json) may be given; its "loops" repeat
stretches of the music, its "muffle" times send it to the next room.
"""
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

A, OUT = Path(sys.argv[1]), sys.argv[2]
T = json.loads((Path(sys.argv[3]) if len(sys.argv) > 3 else Path(__file__).parent).joinpath("timeline.json").read_text())
SR, N = 48000, int(T["dur"] * 48000)
rng = np.random.default_rng(3)


def load(name, ch=2):
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", str(A / f"{name}.mp3"), "-f", "f32le", "-ac", str(ch), "-ar", str(SR), "-"], capture_output=True, check=True).stdout
    return np.frombuffer(raw, np.float32).reshape(-1, ch).astype(np.float64)


def ramp(x, a=.004, b=.012):
    x = x.copy(); i, j = int(a * SR), int(b * SR)
    x[:i] *= np.linspace(0, 1, i)[:, None]; x[-j:] *= np.linspace(1, 0, j)[:, None]
    return x


def add(bus, x, t, g=1.0):
    i = int(round(t * SR)); j = 0
    if i < 0: j, i = -i, 0
    n = min(len(x) - j, len(bus) - i)
    if n > 0: bus[i:i + n] += x[j:j + n] * g


def smooth(x, sec):
    k = max(1, int(sec * SR)); c = np.cumsum(np.concatenate([np.zeros(k), x])); return (c[k:] - c[:-k]) / k


def st(x, pan=0.0):
    return np.stack([x * np.cos((pan + 1) * np.pi / 4), x * np.sin((pan + 1) * np.pi / 4)], 1) * 1.2


def noise(sec): return rng.standard_normal(int(sec * SR))
def tm(sec): return np.arange(int(sec * SR)) / SR


def band(x, lo, hi):
    F = np.fft.rfft(x); f = np.fft.rfftfreq(len(x), 1 / SR)
    return np.fft.irfft(F / (1 + (lo / np.maximum(f, 1)) ** 4) / (1 + (f / hi) ** 4), len(x))


# ---- voice: the phrases set in their places, evened out
voice = np.zeros((N, 2)); takes = {}
for p in T["phrases"].values():
    x = takes.setdefault(p["take"], load(p["take"], 1)[:, 0])
    add(voice, np.repeat(ramp(x[int(p["in"] * SR):int(p["out"] * SR)][:, None], .006, .03), 2, 1), p["at"])
v = band(voice[:, 0], 85, 15000)
v += .25 * band(v, 2600, 7500)                                   # a little presence
env = np.sqrt(smooth(v * v, .012)) + 1e-6
gain = np.where(env > .06, (.06 / env) ** .45, 1.0)               # 1.8:1 over the threshold
v = v * smooth(gain, .006)
v *= .15 / np.sqrt((v[np.abs(v) > .01] ** 2).mean())

# ---- music: four beats more of the intro, lowered under the voice
m = load("music"); four = int(round(4 * T["beat"] * SR)); b0 = int(T["beat0"] * SR); xf = int(.012 * SR)
u = np.linspace(0, 1, xf)[:, None]; cut = b0 + four
m = np.concatenate([m[:cut - xf], m[cut - xf:cut] * (1 - u) + m[b0 - xf:b0] * u, m[b0:]])
done, rest = [], m                                                 # what is played, what is still to come
for leave, back in T.get("loops", []):
    i, j = (b0 + int(round((k + 4) * T["beat"] * SR)) for k in (leave, back))
    i -= len(m) - len(rest)
    done.append(np.concatenate([rest[:i - xf], rest[i - xf:i] * (1 - u) + m[j - xf:j] * u])); rest = m[j:]
m = np.concatenate([*done, rest])
music = np.zeros((N, 2)); add(music, m, 0)
if T.get("muffle"):
    w = np.zeros(N)
    for a, b in T["muffle"]:
        w[int(a * SR):int(b * SR)] = np.minimum(1, np.arange(int(b * SR) - int(a * SR)) / (.5 * SR))
    low = np.stack([band(music[:, c], 20, 380) for c in (0, 1)], 1)
    music += (low * 1.25 - music) * smooth(w, .01)[:, None]
talk = smooth((np.sqrt(smooth(v * v, .05)) > .012).astype(float), .22)
talk = np.roll(talk, -int(.10 * SR))                               # it makes room just before a word
music *= (1.02 - .60 * np.clip(talk, 0, 1))[:, None]
fade = int(.7 * SR); music[-fade:] *= np.linspace(1, 0, fade)[:, None] ** 2

# ---- sounds
S = {n: load(n) for n in ("impact", "whoosh", "chime", "card")}
S = {n: x / np.abs(x).max() for n, x in S.items()}
t = tm(.05); key = st(band(noise(.05), 1500, 8000) * np.exp(-t * 190) + .5 * np.sin(2 * np.pi * 320 * t) * np.exp(-t * 130))
t = tm(.12); tap = st(np.sin(2 * np.pi * (190 * t + 240 * (1 - np.exp(-t * 60)) / 60)) * np.exp(-t * 42) + .25 * band(noise(.12), 2000, 9000) * np.exp(-t * 220))
t = tm(.22); pop = st(np.sin(2 * np.pi * (420 * t + 900 * t * t * 2)) * np.exp(-t * 24) * (1 - np.exp(-t * 700)))
t = tm(.34); recv = st(.6 * np.sin(2 * np.pi * 880 * t) * np.exp(-t * 22) + .6 * np.sin(2 * np.pi * 1318.5 * np.maximum(t - .07, 0)) * np.exp(-np.maximum(t - .07, 0) * 17) * (t > .07))
r = 1.7; t = tm(r); q = noise(r); a = band(q, 300, 1400); b = band(q, 2500, 11000); w = t / r
rise = st((a * (1 - w) + b * w) * w ** 2.4 * .8 + .22 * np.sin(2 * np.pi * (140 * t + 210 * t * t / r)) * w ** 2)
gens = {"key": key, "tap": tap, "pop": pop, "recv": recv, "riser": rise}
gens = {n: x / np.abs(x).max() for n, x in gens.items()}
offset = {"whoosh": .72, "card": .35, "swish": .78}                 # where in the sound its moment is
level = {"impact": .42, "whoosh": .30, "chime": .34, "card": .34, "swish": .30, "key": .16, "tap": .34, "pop": .30, "recv": .20, "riser": .30}
fx = np.zeros((N, 2))
for i, (at, n, g) in enumerate(T["sfx"]):
    x = S["whoosh"] if n == "swish" else S.get(n, gens.get(n))
    pan = .25 * np.sin(i * 2.4) if n in ("key", "card") else 0
    add(fx, x * np.array([1 - pan, 1 + pan]), at - offset.get(n, 0), g * level[n])

mix = music * .62 + np.repeat(v[:, None], 2, 1) + fx
mix = np.tanh(mix * 1.05) / 1.05
pk = np.abs(mix).max(); mix *= .89 / max(pk, .89)
with wave.open(OUT, "wb") as w:
    w.setnchannels(2); w.setsampwidth(2); w.setframerate(SR); w.writeframes((mix * 32767).astype(np.int16).tobytes())
db = lambda x: round(20 * np.log10(np.sqrt((x ** 2).mean()) + 1e-9), 1)
on = talk > .8
print("voice", db(v[on]), "music under it", db((music * .62)[on]), "music alone", db((music * .62)[talk < .05]), "sounds", db(fx), "peak", round(pk, 2))
