#!/usr/bin/env python3
"""The sound of the film, from timeline.json: the voice in its places, the two pieces of music under it
(a restless one while she counts, then the main one, from where she connects her machines), the sounds of the picture.
Made as the story film's (../taskiem-story/mix.py).

    python3 mix.py <out.wav> [-v]      -v lists the cuts and writes the voice alone beside it
"""
import json
import subprocess
import sys
import wave
from pathlib import Path

import numpy as np

HERE = Path(__file__).parent
T = json.loads((HERE / "timeline.json").read_text())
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

# ---- the music: the counting piece stops short where she connects her machines; the main one ends with the film
count, main, turn = load("audio/music-count.mp3"), load("audio/music-main.mp3"), SC["one"]["at"] + SC["one"]["v"]["connects"][0] - .35
music, first = np.zeros((N, 2)), SC["shop"]["v"]["close"][0] - 1.6            # it starts as the day ends
j = int(2.2 * SR)
h = np.concatenate([count[:-j], count[-j:] * np.linspace(1, 0, j)[:, None] + count[:j] * np.linspace(0, 1, j)[:, None], count[j:]])   # round once more, if it must
h = h[:int((turn - first) * SR)].copy()
j = int(1.0 * SR)
h[:j] *= np.linspace(0, 1, j)[:, None]
h[-j:] *= np.linspace(1, 0, j)[:, None] ** 1.5
add(music, h, first, .85)
start = T["dur"] - len(main) / SR + .4
m, i = main.copy(), int(max(.6, turn - start) * SR)
j = max(0, i - int(.9 * SR))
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
q = tm(.5)
node = st(sum(g * np.sin(2 * np.pi * f * q) * np.exp(-q * k) for f, g, k in ((587.3, 1, 9), (1174.7, .4, 14), (1761.6, .15, 20))) * np.clip(q / .004, 0, 1))
q = tm(.62)
slide = st(band(noise(.62), 140, 1500) * np.sin(np.pi * np.minimum(q / .5, 1)) ** 2 + 1.6 * np.sin(2 * np.pi * 92 * q) * np.exp(-((q - .5) / .03) ** 2))
q = tm(1.95)
roll = band(noise(1.95), 220, 3800) * (.35 + .65 * np.abs(np.sin(2 * np.pi * 9.5 * q * (1 + .12 * q))) ** 3) * np.clip(q / .2, 0, 1) * np.clip((1.85 - q) / .05, 0, 1)
shutter = st(roll + 5 * np.sin(2 * np.pi * 70 * q) * np.exp(-np.maximum(q - 1.76, 0) * 26) * (q > 1.76) + 1.5 * band(noise(1.95), 400, 3000) * np.exp(-np.maximum(q - 1.76, 0) * 30) * (q > 1.76))
q = tm(.25)
click = st(np.sin(2 * np.pi * 2300 * q) * np.exp(-q * 70) + .7 * np.sin(2 * np.pi * 3710 * q) * np.exp(-q * 90) + .8 * band(noise(.25), 1500, 9000) * np.exp(-q * 160))
q = tm(.45)
low = st(np.sin(2 * np.pi * (150 - 90 * q) * q) * np.exp(-q * 8) * np.clip(q / .01, 0, 1))
S = {"key": key, "tap": tap, "pop": pop, "recv": recv, "whoosh": whoosh, "paper": paper, "pen": pen, "node": node, "slide": slide, "shutter": shutter, "click": click, "low": low, "chime": load("../smarto-card/audio/chime.mp3")}
S = {n: s / np.abs(s).max() for n, s in S.items()}
level = {"key": .09, "tap": .22, "pop": .18, "recv": .18, "whoosh": .09, "paper": .13, "pen": .05, "node": .13, "slide": .20, "shutter": .20, "click": .22, "low": .22, "chime": .22}
fx, V = np.zeros((N, 2)), {k: s["v"] for k, s in SC.items()}


def at(scene, t, name, g=1.0):
    add(fx, S[name], SC[scene]["at"] + t, g * level[name])


# the times are those of film.js
v0 = V["shop"]
for t in (.35, 1.25, 2.15, 2.95, v0["ask"][1] - 1.05):                 # they ask
    at("shop", t + .1, "recv", .75)
at("shop", v0["close"][0] - 1.2, "low", .8)
for h in ("opay", "monie", "alerts", "drawer", "book"):                # along the counter
    at("shop", v0[h][0] - .95, "whoosh", .7)
for n in range(3):
    at("shop", v0["alerts"][0] + .2 + n * .42, "recv", .8)
at("shop", v0["drawer"][0] - .3, "slide")


def writes(a, sec, each=.17):
    for n in range(int(sec / each)):
        at("shop", a + n * each + rng.uniform(0, .05), "pen", rng.uniform(.6, 1.1))


writes(v0["book"][0] - .3, 2.4)
writes(v0["adds"][0] - .05, 1.4)
writes(v0["again"][0] - .1, 1.6)
writes(v0["agree"][0] - .1, 1.2, .12)
at("shop", v0["agree"][0] + 1.3, "low", .7)

v0 = V["one"]
for n in range(5):
    at("one", v0["every"][0] + .1 + n * .2, "pop", .6)
at("one", v0["connects"][0] - .45, "whoosh", 1.3)
for h, a in (("c1", .15), ("c2", .15), ("c3", .25)):                   # each light leaves, and lands
    at("one", v0[h][0] + a, "whoosh", .6)
    at("one", v0[h][0] + a + .85, "node", 1.1)
at("one", v0["cash"][0] - .7, "whoosh", .8)
f0 = v0["types"][0] - 1.05 - 126 / 30                                  # the film of the chat: taps box, types, sends, says yes, recorded
at("one", f0 + 126 / 30 + .2, "tap", .7)
for n in range(14):
    at("one", f0 + 4.6 + n * .145 + rng.uniform(0, .03), "key", rng.uniform(.6, 1))
for a, k in ((6.95, "tap"), (7.43, "recv"), (8.55, "tap"), (9.05, "chime")):
    at("one", f0 + a, k, .8)

v0 = V["day"]
for t in (.05, .5, 1.35, 2.25):
    at("day", v0["each"][0] + t + .1, "pop", .8)
at("day", v0["total"][0] - .8, "whoosh")
for n in range(12):
    at("day", v0["total"][0] + n * .12, "key", .55)
at("day", v0["total"][0] + 1.55, "chime", .9)
at("day", v0["from"][0], "whoosh", .5)

v0 = V["not"]
at("not", v0["knows"][0] + .4, "whoosh", .5)
at("not", v0["draws"][0] + 1.2, "paper", 1.2)
at("not", v0["draws"][0] + 1.4, "paper")
at("not", v0["sends"][0] - .7, "whoosh", .8)
at("not", v0["sends"][0] + .75, "whoosh", .7)
at("not", v0["sends"][0] + 2.55, "node")

v0 = V["what"]
at("what", v0["own"][0] - .4, "whoosh", .7)
at("what", v0["matched"][0] + .05, "node", 1.2)
at("what", v0["unsure"][0] - .3, "whoosh", .7)
at("what", v0["unsure"][0] + .8, "pop")
at("what", v0["yes"][0] + .3, "tap")
at("what", v0["yes"][0] + .7, "chime")

v0 = V["gone"]
at("gone", .15, "whoosh")
at("gone", v0["approved"][0] + 1.0, "whoosh", .8)
at("gone", v0["never"][0] + .6, "low", 1.1)
at("gone", v0["taps"][0] - .75, "whoosh")
at("gone", v0["taps"][0] + .95, "tap")
at("gone", v0["ready"][0] - .75, "tap")
for h in ("term", "time", "ref"):
    at("gone", v0[h][0], "pop", .8)
at("gone", v0["send"][0] - .1, "tap")
at("gone", v0["send"][0] + .3, "whoosh", 1.2)
at("gone", v0["late"][0] - .85, "whoosh", .6)

v0 = V["home"]
at("home", v0["tonight"][1] - 1.25, "recv", .8)
at("home", v0["count"][0] - .4, "whoosh", .7)
cut = v0["locks"][0] - 1.0
at("home", cut + .2, "shutter")
at("home", v0["locks"][1] - .02, "click")
at("home", v0["locks"][1] + .12, "click", .5)

at("end", .1, "whoosh")
for n in range(4):
    at("end", 1.0 + n * .12, "node", .5)
at("end", V["end"]["start"][0] - .75, "whoosh", .8)
at("end", V["end"]["start"][0] - .1, "chime")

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
