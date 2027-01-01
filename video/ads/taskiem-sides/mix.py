#!/usr/bin/env python3
"""The sound of "Both Sides of Gorro", from timeline.json: python3 mix.py <out.wav>  (and <out>.voice.wav)"""
import json, subprocess, sys, wave
from pathlib import Path
import numpy as np
H = Path(__file__).parent; T = json.loads((H / "timeline.json").read_text()); SC = {s["id"]: s for s in T["scenes"]}
SEG = {t: json.loads((H / f"{t}.segs").read_text()) for t in "abc"}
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
heard = lambda x: 20 * np.log10(np.sqrt((x[np.abs(x) > .006] ** 2).mean()))
# the voice: cut only in its silences, each phrase set in its place
takes = {n: load(n, 1)[:, 0] for n in "abc"}; cuts = {}
for k, p in T["voice"].items():
    L = SEG[p["take"]]; i = int(k[1:]); before = p["in"] - (L[i - 1][1] if i else 0); after = (L[i + 1][0] if i + 1 < len(L) else len(takes[p["take"]]) / SR) - p["out"]
    cuts[k] = (p["in"] - min(.10, before / 2), p["out"] + min(.18, after / 2))
level = {k: heard(takes[p["take"]][int(cuts[k][0] * SR):int(cuts[k][1] * SR)]) for k, p in T["voice"].items()}
usual = np.median(list(level.values())); v = np.zeros(N); last = 0
for s in T["scenes"]:
    for k, (a, _) in s["v"].items():
        p = T["voice"][k]; i, j = (int(t * SR) for t in cuts[k])
        x = takes[p["take"]][i:j] * 10 ** (np.clip((usual - level[k]) * .7, -4, 7) / 20); f = int(.012 * SR)
        x[:f] *= np.linspace(0, 1, f); x[-f:] *= np.linspace(1, 0, f)
        at = int((s["at"] + a - p["in"]) * SR) + i; assert at >= last, k
        last = at + len(x); v[at:last] += x
v = band(v, 70, 15500); v += .16 * band(v, 2600, 7500)
want = np.minimum(1, (.07 / (np.sqrt(smooth(v * v, .06)) + 1e-6)) ** .3); v *= np.roll(smooth(want, .16), -int(.1 * SR)); v *= .15 / np.sqrt((v[np.abs(v) > .01] ** 2).mean())
# the music: the side you see; the side you don't, which stops as Kemi's laptop closes; the night's kalimba, whose bass comes with the morning
def ride(y, target, much):
    e = np.sqrt(smooth((y ** 2).mean(1), 4.0)) + 1e-3; e = np.roll(e, -2 * SR); e[-2 * SR:] = e[-2 * SR - 1]
    return y * np.clip((target / e) ** much, .25, 2.2)[:, None]
def again(y, *jumps, x=.06):
    """A piece made longer: at each (from, to), in seconds of it, it goes back to bars that sound the same."""
    out, i, c = [], 0, np.sin(np.linspace(0, np.pi / 2, int(2 * x * SR)))[:, None]
    for a, b in [*jumps, (len(y) / SR - x, None)]:
        z = y[i:int((a + x) * SR)].copy()
        if out: z[:len(c)] *= c; z[:len(c)] += out[-1][-len(c):] * c[::-1]; out[-1] = out[-1][:-len(c)]
        out.append(z); i = int((b - x) * SR) if b is not None else 0
    return np.concatenate(out)


SB = lambda n: .44 + n * .6524                                          # its beats
music = np.zeros((N, 2)); add(music, ride(again(load("see"), (SB(189), SB(157)), (SB(236), SB(188))), .16, .5), 0)
w = ride(load("work"), .16, .8); home = SC["draw"]["at"] + SC["draw"]["v"]["b47"][1] + .5; start = SC["work"]["at"] + 3.4
w = w[:int((home - start) * SR)]; w[:SR // 4] *= np.linspace(0, 1, SR // 4)[:, None]; k = int(1.6 * SR); w[-k:] *= np.cos(np.linspace(0, np.pi / 2, k))[:, None]; add(music, w, start, .92)
q = load("quiet"); bar = 4 * 60 / 91.92; B = lambda n: .305 + n * bar; X = .09; morning = SC["morning"]["at"] - .3; n0 = morning - B(12)
def piece(a, b):
    i, j = int(max(0, a - X) * SR), int((b + X) * SR); y = q[i:j].copy(); c = np.sin(np.linspace(0, np.pi / 2, int(2 * X * SR)))[:, None]
    if a > X: y[:len(c)] *= c
    return y
night = piece(0, B(24.25)); c = np.sin(np.linspace(0, np.pi / 2, int(2 * X * SR)))[:, None]; night[-len(c):] *= c[::-1]; rest = piece(B(16.25), 102.0); k = 2 * SR; rest[-k:] *= np.linspace(1, 0, k)[:, None]
j = int(8 * SR); qn = np.zeros((N, 2)); add(qn, night, n0); add(qn, rest, n0 + B(24.25) - X); g = np.ones(N); m = int(morning * SR); g[:m] = 1.45; f = int(.4 * SR); g[m - f:m] = np.linspace(1.45, 1.15, f); g[m:] = 1.15
music += qn * g[:, None]
talk = np.clip(np.roll(smooth((np.sqrt(smooth(v * v, .05)) > .012).astype(float), .5), -int(.2 * SR)) * 1.3, 0, 1)
music *= (.62 - .36 * talk)[:, None]; k = int(.7 * SR); music[-k:] *= np.linspace(1, 0, k)[:, None] ** 2
voice_bus = v; rng = np.random.default_rng(3); st = lambda x: np.stack([x, x], 1)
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

# ---- what is heard, and when
def taps(scene, *ts):
    for t in ts: at(scene, t, "tap", .8)
v = V["gorro"]; at("gorro", .35, "low", .8); at("gorro", .5, "land", .5)
at("gorro", v["a2"][0] + 1.2, "coin", .9)
for i in range(1, 15, 2): at("gorro", v["a3"][0] + 1.05 + i * .07, "coin", .5)
at("gorro", v["a5"][0] - .7, "whoosh", .9); at("gorro", v["a7"][0] - 1.1, "whoosh", .7); at("gorro", v["a8"][0] - .2, "node", .8); at("gorro", v["a9"][0] - .4, "slide", .8); at("gorro", v["a9"][0] + .9, "node", .6); at("gorro", v["a9"][1] + .2, "whoosh", 1.0); at("gorro", v["a9"][1] + 1.5, "whoosh", 1.1)
v = V["musa"]; at("musa", .2, "pop", .6)
for i in range(4): at("musa", v["a14"][0] - .5 + i * .14, "click", .35)
at("musa", v["a14"][0] - 1.2, "whoosh", .7); taps("musa", v["a14"][0] + 2.25, v["a14"][0] + 3.9); types("musa", v["a15"][0] - 1.9, v["a15"][0] - .5, 7); at("musa", v["a15"][0] + .1, "pop", .8)
taps("musa", v["a17"][0] - 1.2, v["a18"][0] + .2, v["a20"][0] + .05); at("musa", v["a16"][1] - .3, "node", .7)
for k in (v["a17"][0] + 1.8, v["a19"][0] + .1, v["a19"][0] + 1.3): at("musa", k, "whoosh", .5)
at("musa", v["a20"][0] + 1.1, "recv", .8); types("musa", v["a21"][0] + .25, v["a21"][0] + 2.5, 19); at("musa", v["a21"][0] + 2.7, "tap"); at("musa", v["a21"][0] + 3.4, "recv", .7); taps("musa", v["a22"][0] - .7, v["a22"][0] + .2, v["a22"][0] + 1.4)
for i in range(4): at("musa", v["a22"][0] + 2.3 + i * .22, "key", 1.2)
at("musa", v["a22"][0] + 3.5, "chime", .8); at("musa", v["a22"][0] + 4.25, "tap", .7); at("musa", v["a22"][1] + .45, "whoosh", .5); at("musa", v["a24"][0] + .1, "land", .9)
v = V["tolu"]; at("tolu", v["a26"][0] + .4, "whoosh", .5); at("tolu", v["a27"][0] - .5, "tap"); at("tolu", v["a27"][0] + .5, "recv", .8); types("tolu", v["a28"][0], v["a28"][1] + .4, 6, 1.1); at("tolu", v["a28"][1] + .9, "tap"); at("tolu", v["a29"][0] + .2, "recv", .6); at("tolu", v["a29"][0] + .5, "whoosh", .5)
v = V["church"]; at("church", v["a31"][0] + .2, "low", .5); at("church", v["a32"][0] - .4, "whoosh", .7); at("church", v["a34"][0] - .5, "whoosh", .7)
for i in range(3): at("church", v["a34"][0] + .35 + i * .75, "tap", .8); at("church", v["a34"][0] + 1.55 + i * .75, "node", .55 + .12 * i)
at("church", v["a35"][0] - .45, "whoosh", .7)
for i, k in enumerate(("a36", "a37", "a38")):
    for j in range(4): at("church", v[k][0] - .85 + j * .17, "key", .8)
    at("church", v[k][0] + .3, "node", .8 + .15 * i)
at("church", v["a39"][0] - .2, "paper", .9); at("church", v["a39"][0] + 1.0, "land", 1.1); at("church", v["a39"][0] + 1.3, "chime", .5)
v = V["ajo"]; at("ajo", .3, "pop", .5)
for i in range(7): at("ajo", v["a42"][0] + .3 + i * .09, "pop", .35)
t = v["a43"][0] + .85; at("ajo", v["a43"][0] - .5, "whoosh", .7); taps("ajo", t, t + .65, t + 1.4)
for i in range(8): at("ajo", v["a44"][0] + .45 + i * .16, "paper", .55); at("ajo", v["a45"][0] + .05 + i * .08, "pop", .3)
at("ajo", v["a46"][0] + .2, "whoosh", .6); at("ajo", v["a46"][0] + .9, "paper", .9); types("ajo", v["a47"][0] - .3, v["a47"][0] + .5, 9); at("ajo", v["a47"][0] + .55, "tap"); at("ajo", v["a47"][0] + 1.0, "recv", .8)
v = V["circle"]; at("circle", .45, "pop", .6)
for i in range(5): at("circle", v["a49"][0] + .4 + i * .16, "low", .35)
at("circle", v["a50"][0] - .4, "whoosh", .7)
for i in range(14): at("circle", v["a51"][0] + .45 + i * .11, "coin", .8 - .03 * i)
for i in range(4): at("circle", v["a52"][0] - .45 + i * .22, "whoosh", .4); at("circle", v["a52"][0] + .35 + i * .22, "node", .45 + .1 * i)
at("circle", v["a53"][0] + 1.1, "ring", .8); at("circle", v["a53"][0] + 1.15, "recv", 1.1)
v = V["grow"]; at("grow", v["a57"][0], "land", .7); at("grow", v["a58"][0] - .8, "whoosh", .8); at("grow", v["a58"][0] + .2, "land", .8); at("grow", v["a59"][0] - .8, "whoosh", .8); at("grow", v["a59"][0] + .2, "land", .9); at("grow", v["a60"][0] - .2, "whoosh", .7)
for i in range(8): at("grow", v["a61"][0] + .9 + i * .32, "node", .3 + .03 * i)
v = V["work"]; at("work", v["b4"][0] - .2, "slide", .9); at("work", v["b4"][0] + 1.3, "node", .7); at("work", v["b4"][1] + .6, "whoosh", 1.1)
v = V["team"]
for i in range(5): at("team", .25 + i * .5, "click", .22 if i % 2 else .3)
for i in range(3): at("team", v["b6"][0] - .2 + i * .12, "whoosh", .35); at("team", v["b7"][0] - .55 + i * .3, "tap", .6); at("team", v["b7"][0] + .1 + i * .3, "recv", .5)
at("team", v["b8"][0] + .25, "recv", .9); types("team", v["b10"][0] + 1.2, v["b11"][0] + .4, 32, .8); at("team", v["b11"][0] + .5, "tap"); at("team", v["b11"][0] + 1.3, "recv", .6); at("team", v["b11"][1] - .2, "tap"); at("team", v["b11"][1] + .9, "recv", .8)
at("team", v["b13"][0] - .1, "tap"); at("team", v["b13"][0] + .5, "recv", .8); at("team", v["b14"][0] - .5, "slide", .7); at("team", v["b14"][0] + .8, "pop", .7)
v = V["pay"]; at("pay", 1.9, "whoosh", .9); at("pay", v["b18"][0], "click", .5); at("pay", v["b19"][0], "click", .5); at("pay", v["b20"][0] + .1, "recv", .8); at("pay", v["b20"][0] + 1.5, "slide", .5)
for i in range(13): at("pay", v["b21"][0] + 1.1 + i / 7, "click", .35)
at("pay", v["b21"][0] + .9, "low", 1.0)
for i in range(4): at("pay", v["b22"][0] - 1.1 + i * .22, "paper", .9)
at("pay", v["b22"][0] - .1, "pop", .8); at("pay", v["b22"][0] + 2.3, "tap", .8); at("pay", v["b22"][0] + 3.0, "pop", .6)
for k in ("b24", "b25", "b26"): at("pay", v[k][0], "pop", .6)
taps("pay", v["b27"][0] + .3, v["b27"][0] + 1.35, v["b28"][0] + .25, v["b28"][0] + .9); at("pay", v["b27"][0] + 1.5, "node", .7); types("pay", v["b29"][0] + .1, v["b29"][1] - .1, 6, 1.1); at("pay", v["b29"][1] + .15, "tap"); at("pay", v["b29"][1] + .9, "lock", .8)
for i in range(16): at("pay", v["b30"][0] + .8 + i * .07, "node", .22)
at("pay", v["b30"][0] + 1.9, "chime", .8)
v = V["kemi"]; at("kemi", v["b34"][0] - .3, "slide", .7); at("kemi", v["b35"][0] - .3, "slide", .7)
t = v["b36"][0]
while t < SC["kemi"]["dur"] - .8: at("kemi", t, "click", .28); t += .31 if t < v["b37"][0] else .15
v = V["draw"]; at("draw", 3.6, "whoosh", .8)
for k, d in (("b40", .15), ("b41", 0), ("b41", .4), ("b42", .05), ("b43", .75), ("b44", .1), ("b45", .1), ("b46", .1), ("b46", .55)): at("draw", v[k][0] + d, "whoosh", .4); at("draw", v[k][0] + d + .5, "land", .55)
at("draw", v["b47"][0] + .95, "slide", .9); at("draw", v["b47"][0] + 1.15, "switch", 1.0)
v = V["night"]
for i in range(5): at("night", .5 + i * 1.0, "click", .28 if i % 2 else .36)
at("night", .8, "low", .7); t = v["b50"][0] + .05
for d, g in ((0, 1.0), (1.0, .8), (1.1, .8), (2.15, 1.0)): at("night", t + d, "node", g)
at("night", v["b50"][1] + .7, "whoosh", .8)
for i, t in enumerate((v["b51"][0] + .25, v["b52"][0] + .15, v["b53"][0] + .1, v["b53"][1] + .15, v["b53"][1] + .45, v["b54"][1] + .1, v["b54"][1] + .35, v["b54"][1] + .6)): at("night", t, "slide", .35); at("night", t + .12, "node", .9 if i < 3 else .5)
at("night", v["b54"][0] + .1, "slide", .5); at("night", v["b54"][0] + .6, "low", 1.1); at("night", v["b55"][0] - .5, "whoosh", .6); at("night", v["b57"][0] - .3, "slide", .6); at("night", v["b57"][0] + .3, "land", .8); at("night", v["b59"][0] - .1, "node", 1.1); at("night", v["b59"][0] + .2, "whoosh", .5)
v = V["morning"]; types("morning", v["b61"][0] - .5, v["b61"][0] + 1.1, 12, .8); at("morning", v["b62"][0] - 1.75, "tap"); at("morning", v["b62"][0] - 1.2, "recv", .7); taps("morning", v["b62"][0] + .75, v["b63"][0] + .2); at("morning", v["b63"][0] + .7, "node", 1.0)
at("morning", v["b64"][0] + .45, "node", .9); at("morning", v["b65"][0] + .5, "node", 1.0); at("morning", v["b66"][0], "recv", .9)
v = V["both"]; types("both", v["b69"][0] + .9, v["b69"][1] - .4, 19, .8); at("both", v["b69"][1] - .3, "tap"); at("both", v["b69"][1] + .5, "recv", .7); at("both", v["b69"][1] + 1.1, "tap"); at("both", v["b70"][0] - .3, "recv", .8); at("both", v["b70"][0] + .1, "whoosh", .5)
at("both", v["b73"][0] - .8, "whoosh", 1.0); at("both", v["b74"][0] - .6, "slide", .7); at("both", v["b76"][0] - .4, "switch", .6); at("both", v["b77"][0] - .4, "whoosh", .7); at("both", v["b78"][0], "land", .9); at("both", v["b79"][0] - .4, "low", .6); at("both", v["b80"][0] - .95, "whoosh", 1.0); at("both", v["b80"][0] + .75, "chime", .9)
# a feature's name: a soft note as its plate comes, the same each time; and one for each as they come together
for s, *ks in (("musa", "c0", "c2", "c4", "c6"), ("tolu", "c7"), ("church", "c9", "c11"), ("team", "c16", "c17"), ("pay", "c19"), ("draw", "c21"), ("morning", "c23", "c24")):
    for k in ks: at(s, V[s][k][0] - .3, "whoosh", .45); at(s, V[s][k][0] - .1, "node", 1.1); at(s, V[s][k][0] - .1, "pop", .4)
for s, ks in (("grow", ("c12", "c13", "c14", "c15")), ("runs", ("c25", "c26", "c27", "c28"))):
    at(s, V[s][ks[0]][0] - .95, "whoosh", .8)
    for i, k in enumerate(ks): at(s, V[s][k][0] - .1, "node", .9 + .1 * i); at(s, V[s][k][0] + .2, "pop", .4)
v = V["draw"]
for i, d in enumerate((0, 1, 2, 2.9, 3.8, 4.7, 5.6)): at("draw", v["c21"][0] + d, "node", .3)
at("morning", V["morning"]["c24"][0] + .15, "pop", .6)
fx *= (1 - .6 * talk)[:, None]                                         # the clicks and rustles stay under the words
v = voice_bus
mix = music + np.stack([v, v], 1) + fx; top = np.abs(mix).max(); mix *= .89 / max(top, .89)
def save(p, y):
    with wave.open(p, "wb") as f: f.setnchannels(y.shape[1]); f.setsampwidth(2); f.setframerate(SR); f.writeframes((np.clip(y, -1, 1) * 32767).astype(np.int16).tobytes())
save(sys.argv[1], mix); save(sys.argv[1] + ".voice.wav", v[:, None]); print("bass returns", round(morning, 2), "last chord", round(n0 + B(24.25) + (94.28 - B(16.25)), 2), "kalimba from", round(n0, 2), "music stops", round(home, 2), "dur", T["dur"])
for s in T["scenes"]:
    a, b = int(s["at"] * SR), int((s["at"] + s["dur"]) * SR); z = v[a:b]; print(f"{s['id']:8} music {20*np.log10(np.sqrt((music[a:b]**2).mean())+1e-6):6.1f}  voice {20*np.log10(np.sqrt((z[np.abs(z)>.01]**2).mean())):6.1f}")
