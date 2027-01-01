#!/usr/bin/env python3
"""The sound of the film, from timeline.json: the voice in its places, the two pieces of music
under it (a ticking one while the work is done by hand, then the main one), the sounds of the picture.

    python3 mix.py <out.wav> [-v]      -v lists the cuts and writes the voice alone beside it
    TIMELINE=timeline-short.json python3 mix.py …      the cut under three minutes
"""
import json
import os
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

HERE = Path(__file__).parent
T = json.loads((HERE / os.environ.get("TIMELINE", "timeline.json")).read_text())
SC = {s["id"]: s for s in T["scenes"]}
SR, N = 48000, int(round(T["dur"] * 48000))
rng = np.random.default_rng(3)


def load(name, ch=2):
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", str(HERE / name), "-f", "f32le", "-ac", str(ch), "-ar", str(SR), "-"], capture_output=True, check=True).stdout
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


# ---- the voice: each phrase cut from the take inside the silences round it, and set in its place.
# The transcript's times are only a guide: a phrase can start half a second before the time given, and the
# next one can follow at once, so the cuts are made where the take is really silent.
take, v = load("audio/voice.mp3", 1)[:, 0], np.zeros(N)
H = SR // 200
loud = 20 * np.log10(np.sqrt((take[:len(take) // H * H].reshape(-1, H) ** 2).mean(1)) + 1e-7)
edge = np.flatnonzero(np.diff(np.concatenate([[0], (loud < -48).astype(int), [0]])))
quiet = [(0.0, 0.0)] + [(i * H / SR, j * H / SR) for i, j in edge.reshape(-1, 2) if j - i >= 18]    # 0.09 s and longer
said, cuts = [(p["in"] + .06, p["out"] - .22, k) for k, p in T["voice"].items()], {}       # the transcript's first and last word
joins = [quiet[0]]
for (a, b, k), (c, _, n) in zip(said, said[1:]):                       # the pause between this phrase and the next
    joins.append(max((p for p in quiet if p[1] > b - .45 and p[0] < c + .1 and p[1] > a + .4), key=lambda p: p[1] - p[0]))
joins.append((said[-1][1] - .25, len(take) / SR))
for (a, b, k), p, q in zip(said, joins, joins[1:]):
    cuts[k] = (max(p[1] - .10, (p[0] + p[1]) / 2), min(q[0] + .18, (q[0] + q[1]) / 2))
heard = lambda x: 20 * np.log10(np.sqrt((x[np.abs(x) > .012] ** 2).mean()))
level = {k: heard(take[int(a * SR):int(b * SR)]) for k, (a, b) in cuts.items()}
usual, last = np.median(list(level.values())), 0
for s in T["scenes"]:
    for pid, (a, _) in s["v"].items():
        i, j = (int(t * SR) for t in cuts[pid])
        x, f = take[i:j] * 10 ** (np.clip((usual - level[pid]) * .7, -2, 5) / 20), int(.012 * SR)   # a quiet phrase is brought nearer the others
        x[:f] *= np.linspace(0, 1, f)
        x[-f:] *= np.linspace(1, 0, f)
        at0 = int((s["at"] + a - T["voice"][pid]["in"] - .06) * SR) + i   # the words stay where the pictures expect them
        assert at0 >= last, (pid, "runs over the phrase before it", (last - at0) / SR)
        last = at0 + len(x)
        add(v, x, at0 / SR)
        if "-v" in sys.argv:
            print(f"{pid:9} take {i / SR:7.2f}-{j / SR:7.2f}  film {at0 / SR:7.2f}-{last / SR:7.2f}")
v = band(v, 70, 15500)
v += .16 * band(v, 2600, 7500)                                       # a little presence
want = np.minimum(1, (.07 / (np.sqrt(smooth(v * v, .06)) + 1e-6)) ** .3)  # evened out slowly, so that it never crackles
v *= np.roll(smooth(want, .16), -int(.10 * SR))
v *= .15 / np.sqrt((v[np.abs(v) > .01] ** 2).mean())
if "-v" in sys.argv:                                                  # the voice alone, to check
    with wave.open(sys.argv[1] + ".voice.wav", "wb") as f:
        f.setnchannels(1), f.setsampwidth(2), f.setframerate(SR)
        f.writeframes((np.clip(v, -1, 1) * 32767).astype(np.int16).tobytes())

# ---- the music: the ticking piece stops short after "forty times today"; the main one ends with the film
hand, main, turn = load("audio/music-hand.mp3"), load("audio/music-main.mp3"), SC["sale"]["at"]
music = np.zeros((N, 2))
n = int((turn - .15) * SR)
h = hand[:n].copy()
j = int(1.1 * SR)
h[-j:] *= np.linspace(1, 0, j)[:, None] ** 1.5
add(music, h, 0, .9)
start = T["dur"] - len(main) / SR + .4
m = main.copy()
i = int(max(.6, turn - start) * SR)                                  # what of it falls before the turn is brought in softly
j = max(0, i - int(1.6 * SR))
m[:j] = 0
m[j:i] *= np.linspace(0, 1, i - j)[:, None] ** 2
add(music, m, start)
talk = np.roll(smooth((np.sqrt(smooth(v * v, .05)) > .012).astype(float), .5), -int(.2 * SR))
music *= (.50 - .29 * np.clip(talk * 1.3, 0, 1))[:, None]
j = int(.7 * SR)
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
q = tm(.7)
whoosh = st(band(noise(.7), 250, 2200) * np.sin(np.pi * np.minimum(q / .7, 1)) ** 3)
q = tm(.3)
paper = st(band(noise(.3), 1800, 9000) * np.exp(-((q - .06) / .05) ** 2) + .5 * band(noise(.3), 900, 5000) * np.exp(-((q - .16) / .05) ** 2))
q = tm(.12)
pen = st(band(noise(.12), 2500, 8000) * np.sin(np.pi * q / .12) ** 2)
q = tm(1.0)
ring = st((np.sin(2 * np.pi * 425 * q) + .5 * np.sin(2 * np.pi * 475 * q)) * np.clip(q / .02, 0, 1) * np.clip((.9 - q) / .06, 0, 1))
q = tm(.5)
node = st(sum(g * np.sin(2 * np.pi * f * q) * np.exp(-q * k) for f, g, k in ((587.3, 1, 9), (1174.7, .4, 14), (1761.6, .15, 20))) * np.clip(q / .004, 0, 1))
S = {"key": key, "tap": tap, "pop": pop, "recv": recv, "whoosh": whoosh, "paper": paper, "pen": pen, "ring": ring, "node": node, "chime": load("../smarto-card/audio/chime.mp3")}
S = {n: s / np.abs(s).max() for n, s in S.items()}
level = {"key": .09, "tap": .22, "pop": .18, "recv": .18, "whoosh": .09, "paper": .13, "pen": .05, "ring": .06, "node": .13, "chime": .22}
fx, V = np.zeros((N, 2)), {k: s["v"] for k, s in SC.items()}


def at(scene, t, name, g=1.0):
    add(fx, S[name], SC[scene]["at"] + t, g * level[name])


v0 = V["hand"]
at("hand", v0["sat"][0] + 1.3, "recv")
for h in ("write", "type", "wait", "send", "cross", "call"):
    at("hand", v0[h][0] - .7, "paper")
for h, k in (("write", 7), ("send", 6), ("cross", 4)):
    for n in range(k):
        at("hand", v0[h][0] + .05 + n * .19 + rng.uniform(0, .05), "pen", rng.uniform(.6, 1))
for n in range(11):
    at("hand", v0["type"][0] + n * .125 + rng.uniform(0, .03), "key", rng.uniform(.6, 1))
at("hand", v0["wait"][1] + .55, "recv")
at("hand", v0["call"][0] + .25, "ring")
at("hand", v0["seven"][0] - .9, "whoosh")
for n in range(26):                                                   # the papers pile up behind
    at("hand", v0["forty"][0] + .2 + 3.3 * (n / 26) ** .9, "paper", .35 + .5 * rng.random())

v0 = V["sale"]
at("sale", .45, "whoosh", 1.2)
for n in range(7):
    at("sale", v0["same"][0] + .35 + n * .3, "pop", .55)
at("sale", v0["wants"][0] + .15, "recv")
for h in ("accepted", "bill", "money", "receipt", "stock", "rider"):
    at("sale", v0[h][0] - .85, "whoosh", .7)
at("sale", v0["accepted"][0] + .45, "pop")
at("sale", v0["bill"][0] + .6, "tap")
at("sale", v0["money"][0] + .25, "chime")
at("sale", v0["receipt"][0] + .3, "recv")
at("sale", v0["stock"][0] + .75, "pop")
at("sale", v0["rider"][0] + .3, "pop")

v0 = V["under"]
at("under", v0["look"][0] - .3, "whoosh", 1.3)
for n, t in enumerate((v0["w1"][0] + .1, v0["w1"][0] + 1.45, v0["w2"][0] + .1, v0["w2"][0] + 1.35, v0["w3"][0] + .35, v0["w3"][0] + 1.65)):
    at("under", t, "node")
at("under", v0["flow"][0] - 1.0, "whoosh")
at("under", v0["once"][0] + 1.65, "tap")
for n in range(4):
    at("kinds", .15 + n * .16, "pop", .7)

v0 = V["phones"]
at("phones", v0["sent"][0] + .3, "recv")
at("phones", v0["match"][0] + .55, "chime")
at("phones", v0["then"][0] + 1.0, "recv", .8)
for n in range(3 if "bulk" in V else 0):
    at("bulk", V["bulk"]["late"][0] + 2.0 + n * .42, "pop")
at("kitchen", V["kitchen"]["yes"][0] + .55, "tap")
at("kitchen", V["kitchen"]["yes"][0] + 1.3, "recv")
for n in range(16):
    at("smarto", V["smarto"]["pay"][0] + .15 + n * .15 + rng.uniform(0, .03), "key", rng.uniform(.6, 1))
at("smarto", V["smarto"]["pay"][0] + 2.85, "tap")
for n in range(3):
    at("smarto", V["smarto"]["smarto"][0] - .5 + n * .14, "pop")
at("boss", V["boss"]["big"][0] - .3, "whoosh")
at("boss", V["boss"]["big"][0] + .9, "tap")
at("boss", V["boss"]["nothing"][1] + .35, "tap")
at("boss", V["boss"]["nothing"][1] + .75, "chime")
for h in ("in", "went", "add"):
    at("night", V["night"][h][0], "pop", .7)
for h in ("staff", "payday", "book", "school", "wallet"):
    at("wall", V["wall"][h][0] - .45, "whoosh", .8)
for n in range(6):
    at("end", .3 + n * .28, "pop", .6)
at("end", V["end"]["start"][0] - .9, "whoosh")
at("end", V["end"]["start"][0] - .2, "chime")

fx *= (1 - .6 * np.clip(talk * 1.3, 0, 1))[:, None]                      # the clicks and rustles stay under the words
mix = music + st(v) + fx
mix *= .89 / max(np.abs(mix).max(), .89)
with wave.open(sys.argv[1], "wb") as f:
    f.setnchannels(2), f.setsampwidth(2), f.setframerate(SR)
    f.writeframes((mix * 32767).astype(np.int16).tobytes())
db = lambda x: round(20 * np.log10(np.sqrt((x ** 2).mean()) + 1e-9), 1)
on = np.abs(talk) > .8
print(f"{T['dur']:.1f} s", "voice", db(v[on]), "music under it", db(music[on]), "music alone", db(music[talk < .05]), "main from", round(start, 2))
for s in T["scenes"]:                                                  # the music, scene by scene
    a, b = int(s["at"] * SR), int((s["at"] + s["dur"]) * SR)
    print(f"  {s['id']:8}", "music", db(music[a:b]), "voice", db(v[a:b]), "sounds", db(fx[a:b]))
