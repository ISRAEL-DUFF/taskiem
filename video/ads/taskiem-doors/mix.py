#!/usr/bin/env python3
"""The sound of "Two doors", from timeline.json: the voice in its places, two pieces of music (Gorro's, then the
salon's from the turn of the light), and the sounds of the picture. The times are those of film.js.

    python3 mix.py <out.wav>      also writes the voice alone, <out>.voice.wav, to check
"""
import json, subprocess, sys, wave
from pathlib import Path
import numpy as np
H = Path(__file__).parent; T = json.loads((H / "timeline.json").read_text()); SC = {s["id"]: s for s in T["scenes"]}
SR = 48000; N = int(round(T["dur"] * SR))
def load(n, ch=2):
    r = subprocess.run(["ffmpeg", "-v", "error", "-i", str(H / "audio" / f"{n}.mp3"), "-f", "f32le", "-ac", str(ch), "-ar", str(SR), "-"], capture_output=True, check=True).stdout
    return np.frombuffer(r, np.float32).reshape(-1, ch).astype(float)
def add(bus, x, t, g=1.0):
    i = int(round(t * SR)); n = min(len(x), len(bus) - i); bus[i:i + n] += x[:n] * g
def smooth(x, sec):
    k = int(sec * SR); c = np.cumsum(np.concatenate([np.zeros(k), x])); return (c[k:] - c[:-k]) / k
def band(x, lo, hi):
    F, f = np.fft.rfft(x), np.fft.rfftfreq(len(x), 1 / SR); return np.fft.irfft(F / (1 + (lo / np.maximum(f, 1)) ** 4) / (1 + (f / hi) ** 4), len(x))
heard = lambda x: 20 * np.log10(np.sqrt((x[np.abs(x) > .012] ** 2).mean()))
# the voice: cut only in its silences, each phrase set in its place
takes = {n: load(n, 1)[:, 0] for n in ("narration", "night")}; order = [(k, p) for k, p in T["voice"].items()]; cuts = {}
for name, x in takes.items():
    said = sorted((p["in"], p["out"], k) for k, p in order if p["take"] == name)
    ends = [a for a, _, _ in said] + ([156.36, 165.0] if name == "narration" else [11.64])
    begins = [b for _, b, _ in said] + ([155.75, 164.18] if name == "narration" else [])
    for a, b, k in said:
        q = [e for e in begins if e <= a + .001]; r = [e for e in ends if e >= b - .001]
        before = a - max(q) if q else a; after = min(r) - b if r else len(x) / SR - b
        cuts[k] = (a - min(.10, before / 2), b + min(.18, after / 2))
level = {k: heard(takes[p["take"]][int(cuts[k][0] * SR):int(cuts[k][1] * SR)]) for k, p in order}
usual = np.median(list(level.values())); v = np.zeros(N); last = 0
for s in T["scenes"]:
    for k, (a, _) in s["v"].items():
        p = T["voice"][k]; i, j = (int(t * SR) for t in cuts[k])
        x = takes[p["take"]][i:j] * 10 ** (np.clip((usual - level[k]) * .7, -4, 5) / 20); f = int(.012 * SR)
        x[:f] *= np.linspace(0, 1, f); x[-f:] *= np.linspace(1, 0, f)
        at = int((s["at"] + a - p["in"]) * SR) + i; assert at >= last, k
        last = at + len(x); v[at:last] += x
v = band(v, 70, 15500); v += .16 * band(v, 2600, 7500)
want = np.minimum(1, (.07 / (np.sqrt(smooth(v * v, .06)) + 1e-6)) ** .3); v *= np.roll(smooth(want, .16), -int(.1 * SR)); v *= .15 / np.sqrt((v[np.abs(v) > .01] ** 2).mean())
# the music: Gorro's piece ends as the light moves; the salon's is joined on its bar lines
g, m = load("gorro"), load("salon"); g[-SR:] *= np.linspace(1, 0, SR)[:, None]
bar = 4 * 60 / 91.92; B = lambda n: .312 + n * bar; X = .09
def piece(a, b):          # with a little either side to cross over in
    i, j = int(max(0, a - X) * SR), int(min(len(m) / SR, b + X) * SR); y = m[i:j].copy(); k = int(2 * X * SR); c = np.sin(np.linspace(0, np.pi / 2, k))[:, None]
    if a > X: y[:k] *= c
    if b < len(m) / SR: y[-k:] *= c[::-1]
    return y, (min(a, X) if a > X else a)
def ride(y, target, much):  # brought slowly nearer one level, so that a quiet passage is still heard
    e = np.sqrt(smooth((y ** 2).mean(1), 4.0)) + 1e-3; e = np.roll(e, -2 * SR); e[-2 * SR:] = e[-2 * SR - 1]
    return y * np.clip((target / e) ** much, .3, 2.2)[:, None]
music = np.zeros((N, 2)); add(music, ride(g, .16, .5), 1.6)
sal = np.zeros((N, 2)); t = 150.4; joins = []
for a, b in ((0, 4), (8, 22), (2, 11), (37, None)):
    s0 = 0 if a == 0 else B(a); s1 = len(m) / SR if b is None else B(b); y, lead = piece(s0, s1)
    add(sal, y, t - (lead if s0 else 0)); joins.append(round(t, 2)); t += s1 - s0
e = ride(sal, .16, .5); quiet = int((T["dur"] - 6) * SR); e[quiet:] = sal[quiet:] * (np.sqrt((e[quiet - SR:quiet] ** 2).mean()) / np.sqrt((sal[quiet - SR:quiet] ** 2).mean() + 1e-12)); music += e
talk = np.clip(np.roll(smooth((np.sqrt(smooth(v * v, .05)) > .012).astype(float), .5), -int(.2 * SR)) * 1.3, 0, 1)
music *= (.62 - .36 * talk)[:, None]; k = int(.7 * SR); music[-k:] *= np.linspace(1, 0, k)[:, None] ** 2
rng = np.random.default_rng(3)
st = lambda x: np.stack([x, x], 1)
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
S = {"key": key, "tap": tap, "pop": pop, "recv": recv, "whoosh": whoosh, "paper": paper, "pen": pen, "node": node, "slide": slide, "click": click, "low": low, "chime": load("../../smarto-card/audio/chime")}
S = {n: s / np.abs(s).max() for n, s in S.items()}
level = {"key": .09, "tap": .22, "pop": .18, "recv": .18, "whoosh": .09, "paper": .13, "pen": .05, "node": .13, "slide": .20, "click": .22, "low": .22, "chime": .22}
fx, V = np.zeros((N, 2)), {k: s["v"] for k, s in SC.items()}


def at(scene, t, name, g=1.0):
    add(fx, S[name], SC[scene]["at"] + t, g * level[name])


q = tm(1.1)
ring = st(np.sin(2 * np.pi * 88 * q) * (.6 + .4 * np.sign(np.sin(2 * np.pi * 27 * q))) * np.clip(q / .03, 0, 1) * np.clip((1.05 - q) / .05, 0, 1) + .35 * band(noise(1.1), 120, 700) * (np.sin(2 * np.pi * 27 * q) > 0) * np.clip((1.05 - q) / .05, 0, 1))   # a phone shaking on a bench
q = tm(.9)
land = st(np.sin(2 * np.pi * (78 * q + 60 * (1 - np.exp(-q * 30)) / 30)) * np.exp(-q * 7) + .5 * np.sin(2 * np.pi * 1174.7 * q) * np.exp(-q * 9) + .3 * np.sin(2 * np.pi * 1760 * q) * np.exp(-q * 12) + .4 * band(noise(.9), 800, 5000) * np.exp(-q * 60))
q = tm(1.3)
creak = st(np.sin(2 * np.pi * (46 * q + 9 * q * q)) * np.sin(np.pi * np.clip(q / 1.3, 0, 1)) ** 2 + .5 * band(noise(1.3), 200, 1400) * np.sin(np.pi * q / 1.3) ** 2)   # a heavy door, and the air it moves
q = tm(.5)
coin = st(sum(g * np.sin(2 * np.pi * f * q) * np.exp(-q * k) for f, g, k in ((3520, 1, 26), (5230, .6, 34), (7900, .35, 48))))
q = tm(.5)
switch = st(band(noise(.5), 1200, 9000) * np.exp(-q * 170) + .5 * np.sin(2 * np.pi * 120 * q) * np.exp(-q * 9))
q = tm(.4)
lock = st(band(noise(.4), 1500, 9000) * (np.exp(-q * 150) + .8 * np.exp(-np.maximum(q - .09, 0) * 130) * (q > .09)) + .7 * np.sin(2 * np.pi * 1900 * q) * np.exp(-q * 45))
for n, x, l in (("ring", ring, .15), ("land", land, .24), ("creak", creak, .20), ("coin", coin, .07), ("switch", switch, .22), ("lock", lock, .22)):
    S[n], level[n] = x / np.abs(x).max(), l


def types(scene, a, b, n, g=1.0):
    for i in range(n):
        at(scene, a + (b - a) * (i + .5) / n, "key", g * rng.uniform(.6, .95))



v0 = V["doors"]
at("doors", v0["one"][0] - .3, "switch"); at("doors", v0["one"][0] - .1, "creak")
at("doors", v0["other"][0] - .3, "switch"); at("doors", v0["other"][0] - .1, "creak")
for t in (v0["other"][0] + 2.45, v0["other"][0] + 3.7, v0["both"][0] + .1):
    at("doors", t, "ring", .8)
at("doors", v0["where"][0] - .5, "whoosh", 1.2)

v0 = V["gorro"]
at("gorro", .15, "whoosh", .8)
for i in range(6):
    at("gorro", v0["save"][0] + .55 + i * .22, "coin", rng.uniform(.7, 1))
at("gorro", v0["alone"][0] + .5, "whoosh", .9)
for i in range(12):
    at("gorro", v0["alone"][0] + 1.45 + i * .1, "coin", rng.uniform(.4, .8))
for h in ("app", "acc", "eng"):
    at("gorro", v0[h][0] - .5, "whoosh", .5); at("gorro", v0[h][0] + .58, "pop")
at("gorro", v0["now"][0] - .4, "slide", .9); at("gorro", v0["opens"][0] - .05, "creak", 1.1); at("gorro", v0["opens"][0] + 1.22, "land", 1.2)

v0 = V["plug"]
at("plug", v0["give"][0] - .5, "whoosh", .8); at("plug", v0["give"][0] + 1.0, "pop", .8); at("plug", v0["give"][0] + 1.8, "pop", .9)
at("plug", v0["asks"][0] - .9, "slide", .7); at("plug", v0["asks"][0] + .05, "node", .9); at("plug", v0["asks"][0] + 1.15, "node", 1.1)
at("plug", v0["answers"][0] + .05, "node", 1.0); at("plug", v0["answers"][0] + 1.15, "node", 1.2); at("plug", v0["answers"][0] + 1.4, "chime", .7)

v0 = V["tolu"]
types("tolu", v0["types"][0], v0["types"][1], 6); at("tolu", v0["sees"][0] - .45, "tap", .8); at("tolu", v0["sees"][0] + .15, "whoosh", .5); at("tolu", v0["sees"][0] + 1.15, "whoosh", .5)
at("tolu", v0["brings"][0] - .45, "tap", .9); types("tolu", v0["brings"][0] + .9, v0["brings"][1] + .2, 6); at("tolu", v0["brings"][1] + .4, "tap"); at("tolu", v0["brings"][1] + 1.0, "recv", .8)
types("tolu", v0["says"][0], v0["shows"][0] - 1.25, 24, .9); at("tolu", v0["shows"][0] - 1.05, "tap"); at("tolu", v0["shows"][0] - .4, "recv", .7)
at("tolu", v0["yes"][0], "tap", 1.1); at("tolu", v0["pays"][0] - .5, "tap", .9); at("tolu", v0["pays"][0] + .15, "tap", .8); types("tolu", v0["pays"][0] + .6, v0["pays"][0] + 1.15, 4, 1.2)
at("tolu", v0["gsays"][0] - .15, "recv"); at("tolu", v0["saved"][0] - .15, "chime", 1.0)

v0 = V["ajo"]
for i in range(8):
    at("ajo", .5 + i * .1, "pop", .35); at("ajo", v0["ten"][0] + .35 + i * .2, "paper", .7); at("ajo", v0["join"][0] + .2 + i * .27, "node", .45 + .07 * i); at("ajo", v0["who"][0] + .05 + i * .1, "key", 1.1)
at("ajo", v0["shares"][0] - .5, "whoosh", .9); at("ajo", v0["join"][0], "tap", 1.0); at("ajo", v0["whose"][0] + .1, "land", .7); at("ajo", v0["whose"][0] + .75, "paper", 1.1)
at("ajo", v0["all"][0] - .7, "whoosh", .8); at("ajo", v0["any"][0], "pop", .7)

v0 = V["circle"]
for i in range(5):
    at("circle", .4 + i * .14, "pop", .5)
at("circle", v0["trip"][0] - .45, "whoosh", .9)
for n in range(9):
    for j in range(5):
        at("circle", v0["puts"][0] + .5 + j * .13 + n * .42, "coin", rng.uniform(.3, .75))
for i in range(4):
    at("circle", v0["close"][0] - .7 + i * .55, "whoosh", .5); at("circle", v0["close"][0] - .1 + i * .55, "node", .7 + .14 * i)

v0 = V["cluster"]
for i in range(3):
    at("cluster", v0["guard"][0] - .3 + i * .28, "whoosh", .6)
for y in ("y1", "y2", "y3"):
    a = v0[y][0]
    at("cluster", a - .02, "tap", 1.0); types("cluster", a + .45, a + .85, 4, 1.2); at("cluster", a + .97, "pop", .8); at("cluster", a + 1.3, "lock", 1.0)
at("cluster", v0["moves"][0] - .1, "creak", .8); at("cluster", v0["moves"][0] - .05, "low", .9)
for i in range(7):
    at("cluster", v0["moves"][0] + .5 + i * .14, "paper", .8)
at("cluster", v0["moves"][0] + 1.75, "chime", .6)
for i in range(4):
    at("cluster", v0["locked"][0] - .3 + i * .72, "key", 1.0)
at("cluster", v0["locked"][0] + .05, "lock", .8)

v0 = V["turn"]
at("turn", v0["door"][0] + .82, "land", 1.2); at("turn", v0["phone"][0] - .4, "switch", .7); at("turn", v0["phone"][0] - .3, "creak", .8); at("turn", v0["phone"][0] + .75, "ring", .7)

v0 = V["chair"]
at("chair", v0["hair"][0] + 1.5, "ring", .8); at("chair", v0["free"][0] - .75, "ring", .9); at("chair", v0["free"][0] - .25, "recv", .7); at("chair", v0["eleven"][0] - .45, "ring", .9); at("chair", v0["eleven"][0] - .15, "recv", .7); at("chair", v0["book"][0] - .5, "whoosh", .6)

v0 = V["sentence"]; w = v0["writes"][0] + .95
types("sentence", w, w + 4.3, 46, .9); at("sentence", v0["draft"][0] - .25, "click", .9)
for i in range(7):
    at("sentence", v0["draft"][0] + .3 + i * .36, "node", .35 + .05 * i)
for h in ("ask", "table", "work"):
    at("sentence", v0[h][0] - .35, "whoosh", .8); at("sentence", v0[h][0] + .1, "land", .7)
for i in range(5):
    at("sentence", v0["work"][0] + .35 + i * .33, "node", .7 + .1 * i)
at("sentence", v0["changes"][0] - .4, "whoosh", .7); at("sentence", v0["tries"][0] - .4, "whoosh", .7); types("sentence", v0["tries"][0] - .1, v0["tries"][0] + .9, 9, .8)
for i in range(3):
    at("sentence", v0["checks"][0] + .1 + i * .28, "pop", .8 + .1 * i)
at("sentence", v0["ready"][0] + .42, "land", 1.3); at("sentence", v0["ready"][0] + .6, "chime", .8)

v0 = V["mirror"]
at("mirror", v0["puts2"][0] + .4, "whoosh", .7); at("mirror", v0["puts2"][0] + 1.35, "low", .5); at("mirror", v0["puts2"][0] + 1.5, "pop", .7)

v0 = V["night"]
at("night", .5, "creak", .8); at("night", v0["late"][0] + .75, "switch"); at("night", v0["closed"][0] - .05, "tap", .7)
types("night", v0["bisi"][0] + .2, v0["bisi"][0] + 1.1, 11, .8); at("night", v0["bisi"][0] + 1.15, "tap", .8); at("night", v0["bisi"][0] + 1.75, "tap", .8)
for t in (v0["sat"][0] - .35, v0["sat"][0] + .15, v0["sat"][0] + .55, v0["oclock"][0] - .25, v0["oclock"][0] + .35, v0["oclock"][0] + .95, v0["taken"][0] - .35):
    at("night", t, "tap", .7)
at("night", v0["taken"][0] + .15, "low", .7); at("night", v0["taken"][0] + .5, "whoosh", .5); at("night", v0["twelve"][0] + .45, "tap", .8); at("night", v0["booked"][0] - .5, "tap", .9); at("night", v0["booked"][0], "chime", 1.0)

v0 = V["morning"]
at("morning", v0["filled"][0] - .3, "whoosh", .6); at("morning", v0["filled"][0] + 1.0, "pop", .8); at("morning", v0["towel"][0] - .5, "paper", 1.0); at("morning", v0["leaves"][0] + .7, "low", .45); at("morning", v0["leaves"][0] + .1, "paper", .8)

v0 = V["end"]
at("end", v0["look"][0] - .4, "whoosh", 1.0)
for i in range(2):
    at("end", v0["name"][0] + .33 + i * .35, "land", .9)
at("end", v0["biz"][0] + .1, "whoosh", .5); at("end", v0["biz"][0] + .3, "recv", .8); at("end", v0["yours"][0] - .6, "whoosh", .8); at("end", v0["yours"][0] + .24, "land", 1.1)
at("end", v0["start"][0] - .95, "whoosh", 1.0); at("end", v0["start"][0] + .75, "chime", .9)
fx *= (1 - .6 * talk)[:, None]                                         # the clicks and rustles stay under the words
mix = music + fx + np.stack([v, v], 1); top = np.abs(mix).max(); mix *= .89 / max(top, .89)
def save(p, y):
    with wave.open(p, "wb") as f: f.setnchannels(y.shape[1]); f.setsampwidth(2); f.setframerate(SR); f.writeframes((np.clip(y, -1, 1) * 32767).astype(np.int16).tobytes())
save(sys.argv[1], mix); save(sys.argv[1] + ".voice.wav", v[:, None])
db = lambda x: round(float(20 * np.log10(np.sqrt((x ** 2).mean()) + 1e-9)), 1)
print("dur", T["dur"], "peak", round(float(top), 2), "joins at", joins, "last chord", round(joins[-1] + 125.25 - B(37), 2), "Start said", round(SC["end"]["at"] + SC["end"]["v"]["start"][0], 2), "morning", round(joins[-1] + 2 * bar, 2), round(SC["morning"]["at"] + .8, 2))
for s in T["scenes"]:
    a, b = int(s["at"] * SR), int((s["at"] + s["dur"]) * SR); o = talk[a:b] > .8; q = talk[a:b] < .05
    print(f"{s['id']:9} voice {db(v[a:b][o])} music under {db(music[a:b][o])} alone {db(music[a:b][q]) if q.any() else ''} sounds {db(fx[a:b])}")
