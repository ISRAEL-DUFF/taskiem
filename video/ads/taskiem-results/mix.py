#!/usr/bin/env python3
"""The sound of the film, from timeline.json: the two voices in their places, the two pieces of music under them
(a quiet one while she adds up by hand, then the main one, from where she picks up her phone), the sounds of the picture.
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


# ---- the voices: each phrase cut from its own take inside the silences round it, and set in its place.
# timeline.py's seconds are where each take is really silent, so a cut takes a little of the silence and never a word.
v, cuts, takes = np.zeros(N), {}, {n: load(f"audio/{n}.mp3", 1)[:, 0] for n in ("narration", "miss-ife")}
for name, take in takes.items():
    said = [(p["in"], p["out"], k) for k, p in T["voice"].items() if p["take"] == name]
    for i, (a, b, k) in enumerate(said):
        before, after = a - said[i - 1][1] if i else a, said[i + 1][0] - b if i + 1 < len(said) else len(take) / SR - b
        cuts[k] = (a - min(.10, before / 2), b + min(.18, after / 2))
heard = lambda x: 20 * np.log10(np.sqrt((x[np.abs(x) > .012] ** 2).mean()))
of = {k: takes[p["take"]] for k, p in T["voice"].items()}
level = {k: heard(of[k][int(a * SR):int(b * SR)]) for k, (a, b) in cuts.items()}
usual, last = np.median(list(level.values())), 0
SOFT = {"ife": [(91.2, 92.2, 7.5)], "asleep": [(93.7, 94.7, 4.5)], "read2": [(27.7, 28.4, 9)]}    # seconds of the take, dB
for s in T["scenes"]:
    for pid, (a, _) in s["v"].items():
        i, j = (int(t * SR) for t in cuts[pid])
        x, f = of[pid][i:j] * 10 ** (np.clip((usual - level[pid]) * (1 if pid.startswith("read1") or pid == "read2" else .7), -4, 5) / 20), int(.012 * SR)   # a quiet phrase is brought nearer the others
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

# ---- the music: the night piece stops short where she picks up her phone; the main one ends with the film
count, main, turn = load("audio/night.mp3"), load("audio/music.mp3"), SC["reads"]["at"] + SC["reads"]["v"]["term"][0] - .25
music, first = np.zeros((N, 2)), .15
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


v0 = V["table"]
at("table", .25, "low", .7)
for h, g in (("forty", 1.1), ("pen", 1.0), ("marked", 1.0)):
    at("table", v0[h][0] - g, "whoosh", .5)
c0 = v0["marked"][0] - .35                                              # the red circle, and the script goes onto the pile
writes("table", c0, 1.5, .15, 1.4)
at("table", c0 + 1.85, "whoosh", .7)
at("table", c0 + 2.85, "paper", 1.5)
at("table", v0["now"][0] + .2, "whoosh", .5)

v0 = V["sums"]
for h in ("t1", "t2", "t3", "t4"):
    writes("sums", v0[h][0] + .1, .35, .15, 1.3)
beeps("sums", v0["add"][0] - .15, 8, .125)
writes("sums", v0["write"][0] + .15, .4, .15, 1.3)
for h, d in (("next", 1.3), ("more", .9)):
    writes("sums", v0[h][0], d, .16)
    beeps("sums", v0[h][0] + d * .45, 5, .11)
writes("sums", v0["times"][0], 2.3, .075, .9)
beeps("sums", v0["times"][0] + .1, 20, .11)
writes("sums", v0["first"][0] + .9, .4, .13, 1.2)
writes("sums", v0["second"][0] + .3, .4, .13, 1.2)
writes("sums", v0["second"][1], 1.0, .08)
at("sums", v0["wrong"][0] - .5, "whoosh", .7)
writes("sums", v0["wrong"][0] + .75, .7, .12, 1.6)
at("sums", v0["wrong"][0] + 1.4, "low", 1.0)
writes("sums", v0["again"][0] + .05, 1.0, .09, 1.7)

v0 = V["reads"]
at("reads", v0["term"][0] + .7, "whoosh", 1.1)
at("reads", v0["read1"][0] - 1.27, "tap")
at("reads", v0["read1"][0] - 1.0, "node", .7)
for t, k in ((16.72, 3), (26.35, 3), (36.2, 2)):                          # the scores land: three, three more, the last two
    for n in range(k):
        at("reads", t + n * .09, "pop", .45)
for n in range(24):
    at("reads", v0["names"][0] + .7 + n * .125, "key", .45)
at("reads", v0["read2"][0] + 7.44, "tap", 1.1)
at("reads", v0["read2"][0] + 7.7, "whoosh", .6)

v0 = V["asks"]
at("asks", v0["asks"][0] - .1, "recv", .9)
at("asks", v0["script"][0] - .6, "paper", 1.2)
at("asks", v0["script"][0] - .7, "whoosh", .6)
back, sub = v0["fortyseven"][1] + .75, v0["until"][1] - .25            # she types 47, saves it, and then submits
at("asks", back - .6, "whoosh", .6)
for f, k in ((40.2, "key"), (40.6, "key"), (42.0, "tap")):
    at("asks", back + (f - 39.75) / 1.4, k, 1.2)
at("asks", back + (42.25 - 39.75) / 1.4, "node", .8)
at("asks", sub, "tap", 1.1)
at("asks", sub + .35, "chime", .95)

v0 = V["others"]
at("others", .15, "whoosh", .7)
for h in ("english", "science"):
    at("others", v0[h][0] - .25, "whoosh", .9)
    at("others", v0[h][0] + .3, "paper", 1.0)
for n in range(6):
    at("others", v0["each"][0] + .35 + n * .12, "paper", .6)
at("others", v0["each"][0] + 2.0, "whoosh", 1.1)
at("others", v0["each"][0] + 3.15, "node", 1.2)

v0 = V["done"]
at("done", .1, "whoosh", .7)
for h in ("totals", "grades", "averages"):
    for n in range(9):
        at("done", v0[h][0] + .05 + n * .075, "key", .5)
at("done", v0["who"][0] + .4, "slide", .5)
at("done", v0["who"][0] + 1.0, "chime", .8)
at("done", v0["nobody"][0] - .4, "whoosh", .9)

v0 = V["head"]
at("head", .1, "whoosh", .6)
at("head", v0["stands"][0] + .4, "pop")
at("head", v0["missed"][0] + .1, "pop")
at("head", v0["word"][0] + .5, "paper", 1.1)
for n in range(26):
    at("head", v0["word"][0] + 1.3 + n * .08 + rng.uniform(0, .02), "key", rng.uniform(.4, .7))
at("head", v0["word"][0] + 4.45, "tap", .8)
at("head", v0["approves"][0] - .05, "tap", .7)
at("head", v0["approves"][0] + .9, "tap")
at("head", v0["approves"][0] + 1.15, "node", 1.1)
at("head", v0["publishes"][0] - .1, "tap", .7)
at("head", v0["publishes"][0] + 1.15, "tap")
at("head", v0["publishes"][1] + .3, "whoosh", 1.7)
at("head", v0["publishes"][1] + .35, "chime")
for n in range(16):
    at("head", v0["publishes"][1] + .4 + n * .06, "paper", rng.uniform(.4, .8))

v0 = V["card"]
at("card", v0["code"][0] - .7, "whoosh", .7)
at("card", v0["code"][0] + .6, "whoosh", .6)
at("card", v0["code"][0] + 1.5, "node", 1.2)

v0 = V["home"]
at("home", v0["town"][0] + 1.5, "recv", 1.3)                            # the phone lights up
at("home", v0["town"][0] + 1.72, "recv", .9)
at("home", v0["queue"][0] - .4, "whoosh", .6)
at("home", v0["father"][0] - .9, "tap", .7)
at("home", v0["father"][0] + 1.15, "tap", .9)
at("home", v0["father"][0] + 1.4, "paper", .8)
at("home", v0["twice"][0] - .2, "whoosh", .4)
at("home", v0["calls"][0] - .7, "whoosh", .5)
at("home", v0["calls"][1] - .05, "click", .5)                           # a door; a chair
at("home", v0["calls"][1] + .4, "slide", .8)

v0 = V["end"]
at("end", v0["lamp"][0] + .55, "click", 1.2)
at("end", v0["start"][0] - .75, "whoosh", .8)
at("end", v0["start"][0] - .1, "chime")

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
