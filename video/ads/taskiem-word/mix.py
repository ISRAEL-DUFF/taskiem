#!/usr/bin/env python3
"""The sound of the film, from timeline.json: the voice in its places, the two pieces of music under it
(a wry one for the calls, then the main one, from where the canvas opens), the sounds of the picture.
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


# ---- the voice: each phrase cut from its take inside the silences round it, and set in its place.
# timeline.py's seconds are where each take is really silent, so a cut takes a little of the silence and never a word.
v, cuts, takes = np.zeros(N), {}, {n: load(f"audio/{n}.mp3", 1)[:, 0] for n in ("narration",)}
for name, take in takes.items():
    said = [(p["in"], p["out"], k) for k, p in T["voice"].items() if p["take"] == name]
    for i, (a, b, k) in enumerate(said):
        before, after = a - said[i - 1][1] if i else a, said[i + 1][0] - b if i + 1 < len(said) else len(take) / SR - b
        cuts[k] = (a - min(.10, before / 2), b + min(.18, after / 2))
heard = lambda x: 20 * np.log10(np.sqrt((x[np.abs(x) > .012] ** 2).mean()))
of = {k: takes[p["take"]] for k, p in T["voice"].items()}
level = {k: heard(of[k][int(a * SR):int(b * SR)]) for k, (a, b) in cuts.items()}
usual, last = np.median(list(level.values())), 0
SOFT = {}    # words said under the breath: seconds of the take, dB
for s in T["scenes"]:
    for pid, (a, _) in s["v"].items():
        i, j = (int(t * SR) for t in cuts[pid])
        x, f = of[pid][i:j] * 10 ** (np.clip((usual - level[pid]) * .7, -4, 5) / 20), int(.012 * SR)   # a quiet phrase is brought nearer the others
        for a1, a2, db1 in SOFT.get(pid, ()):                              # words said under the breath: lifted by themselves, from silence to silence
            sec = np.arange(i, j) / SR
            x = x * 10 ** (db1 * np.interp(sec, [a1 - .15, a1, a2, a2 + .15], [0, 1, 1, 0]) / 20)
        x[:f] *= np.linspace(0, 1, f)
        x[-f:] *= np.linspace(1, 0, f)
        at0 = int((s["at"] + a - T["voice"][pid]["in"]) * SR) + i        # the words stay where the pictures expect them
        assert at0 >= last, (pid, "runs over the phrase before it", (last - at0) / SR)
        last = at0 + len(x)
        add(v, x, at0 / SR)
        if "-v" in sys.argv:
            print(f"{pid:10} take {i / SR:7.2f}-{j / SR:7.2f}  film {at0 / SR:7.2f}-{last / SR:7.2f}")
v = band(v, 70, 15500)
v += .16 * band(v, 2600, 7500)                                       # a little presence
want = np.minimum(1, (.07 / (np.sqrt(smooth(v * v, .06)) + 1e-6)) ** .3)  # evened out slowly, so that it never crackles
v *= np.roll(smooth(want, .16), -int(.10 * SR))
v *= .15 / np.sqrt((v[np.abs(v) > .01] ** 2).mean())
if "-v" in sys.argv:                                                  # the voice alone, to check
    with wave.open(sys.argv[1] + ".voice.wav", "wb") as f:
        f.setnchannels(1), f.setsampwidth(2), f.setframerate(SR)
        f.writeframes((np.clip(v, -1, 1) * 32767).astype(np.int16).tobytes())

# ---- the music: the calls' piece thins out where the canvas opens; the main one ends with the film, its last chord under the mark
calls, main, turn = load("audio/calls.mp3"), load("audio/music.mp3"), SC["canvas"]["at"]
music = np.zeros((N, 2))
h = calls[:int((turn + .7 - .2) * SR)].copy()
j = int(.9 * SR)
h[:int(.4 * SR)] *= np.linspace(0, 1, int(.4 * SR))[:, None]
h[-j:] *= np.linspace(1, 0, j)[:, None] ** 1.5
add(music, h, .2, 1.25)
start = SC["end"]["at"] + SC["end"]["v"]["start"][0] - .55 - 153.6            # the last chord is struck at 153.6 of it
m, i = main.copy(), int((turn + .5 - start) * SR)
j = i - int(1.1 * SR)
m[:j] = 0
m[j:i] *= np.linspace(0, 1, i - j)[:, None] ** 1.6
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
q = tm(.25)
click = st(np.sin(2 * np.pi * 2300 * q) * np.exp(-q * 70) + .7 * np.sin(2 * np.pi * 3710 * q) * np.exp(-q * 90) + .8 * band(noise(.25), 1500, 9000) * np.exp(-q * 160))
q = tm(.45)
low = st(np.sin(2 * np.pi * (150 - 90 * q) * q) * np.exp(-q * 8) * np.clip(q / .01, 0, 1))
S = {"key": key, "tap": tap, "pop": pop, "recv": recv, "whoosh": whoosh, "paper": paper, "pen": pen, "node": node, "slide": slide, "click": click, "low": low, "chime": load("../smarto-card/audio/chime.mp3")}
S = {n: s / np.abs(s).max() for n, s in S.items()}
level = {"key": .09, "tap": .22, "pop": .18, "recv": .18, "whoosh": .09, "paper": .13, "pen": .05, "node": .13, "slide": .20, "click": .22, "low": .22, "chime": .22}
fx, V = np.zeros((N, 2)), {k: s["v"] for k, s in SC.items()}


def at(scene, t, name, g=1.0):
    add(fx, S[name], SC[scene]["at"] + t, g * level[name])


# the times are those of film.js
def writes(scene, a, sec, each=.17, g=1.0):
    for n in range(int(sec / each)):
        at(scene, a + n * each + rng.uniform(0, .05), "pen", g * rng.uniform(.6, 1.1))


def beeps(scene, a, n, each):                                          # the calculator's keys
    for i in range(n):
        at(scene, a + i * each + rng.uniform(0, .02), "key", rng.uniform(.8, 1.2))


q = tm(1.1)
ring = st(np.sin(2 * np.pi * 88 * q) * (.6 + .4 * np.sign(np.sin(2 * np.pi * 27 * q))) * np.clip(q / .03, 0, 1) * np.clip((1.05 - q) / .05, 0, 1) + .35 * band(noise(1.1), 120, 700) * (np.sin(2 * np.pi * 27 * q) > 0) * np.clip((1.05 - q) / .05, 0, 1))   # a phone shaking on a bench
q = tm(.9)
land = st(np.sin(2 * np.pi * (78 * q + 60 * (1 - np.exp(-q * 30)) / 30)) * np.exp(-q * 7) + .5 * np.sin(2 * np.pi * 1174.7 * q) * np.exp(-q * 9) + .3 * np.sin(2 * np.pi * 1760 * q) * np.exp(-q * 12) + .4 * band(noise(.9), 800, 5000) * np.exp(-q * 60))
q = tm(.6)
sag = st(np.sin(2 * np.pi * (120 * q - 70 * q * q)) * np.exp(-q * 3) * (.6 + .4 * np.sin(2 * np.pi * 19 * q)) * np.clip(q / .01, 0, 1) * np.clip((.6 - q) / .1, 0, 1))
for n, x, l in (("ring", ring, .17), ("land", land, .26), ("sag", sag, .26)):
    S[n], level[n] = x / np.abs(x).max(), l


def run(scene, times):                                                 # a light goes from step to step: a note for each, going up
    for i, (a, tick) in enumerate(times):
        at(scene, a, "node", .8 + .1 * i)
        if tick:
            at(scene, tick, "pop", .8)


v0 = V["calls"]
for t in (.5, 1.75, 2.95, 4.15):
    at("calls", t, "ring")
at("calls", v0["diesel"][0] - .35, "tap", .8)
at("calls", v0["gen"][0] - .35, "tap", .8)
at("calls", v0["driving"][0] - .5, "whoosh", 1.2)
at("calls", v0["driving"][0] + .1, "ring", .8)
at("calls", v0["driving"][0] + 1.4, "ring", .8)
at("calls", v0["yes"][0] - .5, "whoosh", .9)
at("calls", v0["yes"][0] + 1.9, "click", .6)
at("calls", v0["yes"][0] + 1.7, "whoosh", .7)

v0 = V["missing"]
for h in ("under", "over"):
    at("missing", v0[h][0] - .55, "paper", 1.2)
    writes("missing", v0[h][0], 1.6, .13, 1.2)
at("missing", v0["button"][0] - .8, "whoosh", 1.0)
for n in range(8):
    at("missing", v0["button"][0] - .3 + n * .07, "key", .8)
at("missing", v0["builds"][0] + .75, "whoosh", 1.7)

v0 = V["canvas"]
for h in ("starts", "question", "ask", "save", "tell"):
    at("canvas", v0[h][0] - .55, "whoosh", .6)
    at("canvas", v0[h][0] + .02, "land", .8)
at("canvas", v0["ask"][0] + .35, "pop", .5)
at("canvas", v0["starts"][0] + 1.8, "pop", .7)
at("canvas", v0["isit"][0], "pop", .7)
at("canvas", v0["picks"][0], "slide", .5)
at("canvas", v0["nocode"][0] - .5, "whoosh", .7)
at("canvas", v0["code"][0] + .05, "pop", .8)

v0 = V["test"]
g0 = v0["tests"][0] + 1.75
run("test", [(g0, 0), (g0 + 1.15, g0 + 1.5), (g0 + 2.9, g0 + 3.1), (g0 + 3.75, g0 + 4.0)])
at("test", v0["sent"][0] - .3, "recv", .7)

v0 = V["word"]
at("word", v0["switch"][0] - .3, "whoosh", .6)
at("word", v0["switch"][0] + 1.22, "click", .9)
for n in range(10):
    at("word", v0["mine"][0] - .05 + (n + .5) * .115, "key", rng.uniform(.9, 1.2))
at("word", v0["publish"][0] - .75, "whoosh", .7)
at("word", v0["publish"][0] + .3, "click", 1.1)
at("word", v0["publish"][0] + .42, "chime", .8)
at("word", v0["publish"][0] + 2.0, "land", 1.25)


def types(scene, a, b, n):                                             # on the phone's keyboard
    for i in range(n):
        at(scene, a + (b - a) * (i + .5) / n, "key", rng.uniform(.6, .9))


v0 = V["small"]
types("small", v0["tool"][0] + .7, v0["tool"][0] + 1.25, 3)
at("small", v0["tool"][0] + 1.35, "pop", .8)
types("small", v0["slash1"][0], v0["slash1"][1] - .1, 8)
types("small", v0["small1"][0] + .1, v0["small1"][1] - .2, 12)
at("small", v0["small1"][1] - .1, "tap")
at("small", v0["taps"][0] + .1, "tap", .8)
at("small", v0["taps"][0] + 1.45, "tap", 1.1)
at("small", v0["straight"][0] - .6, "whoosh", .8)
n = v0["straight"][0]
run("small", [(n - .15, 0), (n + .75, n + 1.15), (n + 2.5, n + 2.7), (n + 3.2, n + 3.4)])
at("small", v0["saved"][0] - .15, "chime", .9)
at("small", v0["knows"][0] - .2, "recv", 1.1)

v0 = V["big"]
at("big", v0["week"][0] + 1.1, "sag", 1.1)
at("big", v0["week"][0] + 1.6, "low", 1.0)
types("big", v0["slash2"][0], v0["slash2"][1] - .1, 11)
types("big", v0["big"][0], v0["big"][1] - .2, 20)
at("big", v0["big"][1] - .15, "tap")
at("big", v0["same"][0] - .3, "tap", .8)
at("big", v0["same"][0] + .5, "tap", 1.1)
at("big", v0["road"][0] - .7, "whoosh", .8)
n = v0["road"][0]
run("big", [(n - .75, 0), (n - .1, n + .25)])
at("big", v0["stops"][0] + .1, "land", 1.0)
at("big", v0["waits"][0] - .7, "whoosh", .6)

v0 = V["kemi"]
at("kemi", .25, "recv", 1.0)
at("kemi", v0["sees"][0] + .75, "tap", .8)
at("kemi", v0["approves"][0] + .35, "tap", 1.1)
at("kemi", v0["approves"][0] + .9, "chime", .8)
at("kemi", v0["carries"][0] - .5, "whoosh", .8)
n = v0["carries"][0]
run("kemi", [(n, n), (n + .75, n + 1.1), (n + 1.85, n + 2.2)])
at("kemi", v0["carries"][1] - .4, "whoosh", .6)

v0 = V["many"]
at("many", v0["one"][0] + .15, "land", 1.0)
at("many", v0["many"][0] - .3, "whoosh", 1.4)
for h in ("w1", "w2", "w3"):
    at("many", v0[h][0] - .7, "whoosh", .6)
    at("many", v0[h][0] + .15, "land", .9)
at("many", v0["some"][0] - .3, "whoosh", 1.2)
for h in ("pay", "order", "form", "monday"):
    at("many", v0[h][0] - .7, "whoosh", .7)
    for i in range(3):
        at("many", v0[h][0] + .4 + i * .42, "node", .7 + .12 * i)

v0 = V["end"]
at("end", v0["know"][0] + 1.2, "whoosh", 1.0)
at("end", v0["give"][0] + .15, "land", 1.2)
for i in range(3):
    at("end", v0["hands"][0] + .05 + i * .2, "whoosh", .6)
at("end", v0["start"][0] - .9, "whoosh", 1.0)
at("end", v0["start"][0] + .75, "chime", 1.0)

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
