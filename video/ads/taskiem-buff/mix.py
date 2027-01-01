#!/usr/bin/env python3
"""The sound of "Zero Buffering", from timeline.json: python3 mix.py <out.wav>  (and <out>.voice.wav)"""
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


J = lambda p, n: p + n * 2.5 - .08                                      # its bars, two and a half seconds each, just before the beat
def quiet(y, a, b):
    """What an outage does to the music: it goes under, as behind a wall, and comes back with the line."""
    i, j = int(a * SR), int(b * SR); g = np.zeros(len(y)); g[i:j] = 1; g = smooth(g, .25); z = np.stack([band(y[i - SR:j + SR, c], 30, 300) for c in (0, 1)], 1) * .75; h = g[i - SR:j + SR, None]
    y[i - SR:j + SR] = y[i - SR:j + SR] * np.sqrt(1 - h) + z * np.sqrt(h)
music = np.zeros((N, 2)); C, NI, CA, CR = SC["circle"], SC["night"], SC["cable"], SC["crew"]
m = load("out"); stop = C["v"]["a0"][0] - 1.0; z = m[int(112.5 * SR):int((112.5 + stop) * SR)].copy(); z[-240:] *= np.linspace(1, 0, 240)[:, None]; z[:2400] *= np.linspace(0, 1, 2400)[:, None]; add(music, z, 0, .8)   # the film's own sound, which stops with it
out = ride(again(m, (J(.562, 59), J(.562, 43))), .16, .6); add(music, out, 4.4)
inn = ride(again(load("in"), (J(.46, 14), J(.46, 16)), (J(.46, 56), J(.46, 64))), .16, .7); add(music, inn, CR["at"] - .25)
quiet(music, NI["at"] + NI["v"]["b7"][0] - .1, NI["at"] + NI["v"]["b13"][1] - .6); quiet(music, CA["at"] + CA["v"]["b19"][0] + 3.5, CA["at"] + CA["v"]["b25"][0] + 1.35)
talk = (np.sqrt(smooth(v * v, .05)) > .012).astype(float); talk = np.minimum(1, smooth((np.roll(smooth(talk, .5), -int(.25 * SR)) > 1e-6).astype(float), .35)); talk = np.roll(talk, -int(.175 * SR))   # down a little before a word, and up a little after it
z = SC["zero"]; last = np.zeros(N); last[int((z["at"] + z["v"]["c40"][0] - .1) * SR):int((z["at"] + z["v"]["c40"][1] + .1) * SR)] = 1; last = smooth(last, .2)
music *= ((.62 - .36 * talk) * (1 - .35 * last))[:, None]   # and lower still for the last words; k = int(.7 * SR); music[-k:] *= np.linspace(1, 0, k)[:, None] ** 2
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
node = st(sum(g * np.sin(2 * np.pi * f * q) * np.exp(-q * k) for f, g, k in ((659.3, 1, 9), (1318.5, .4, 14), (1977.5, .15, 20))) * np.clip(q / .004, 0, 1))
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

q = tm(1.5)
def closing(lo, hi):   # a ring shuts: a breath in, and two soft notes as its ends meet
    w = np.maximum(q - .09, 0); return st(sum(g * np.sin(2 * np.pi * f * q) * np.exp(-q * k) for f, g, k in ((lo, .8, 6), (lo * 2, .2, 11))) + (q > .09) * sum(g * np.sin(2 * np.pi * f * w) * np.exp(-w * k) for f, g, k in ((hi, 1, 4.2), (hi * 2, .22, 8), (hi * 3, .07, 13))))
q2 = tm(.5); inhale = st(band(noise(.5), 400, 3200) * np.clip(q2 / .46, 0, 1) ** 3 * np.clip((.5 - q2) / .03, 0, 1))
q = tm(1.5); S["shutA"], S["shutB"] = (x / np.abs(x).max() for x in (closing(493.9, 659.3), closing(523.3, 698.5))); S["inhale"] = inhale / np.abs(inhale).max(); level.update(shutA=.17, shutB=.17, inhale=.06)
q = tm(.16); S["turn"] = st(np.sin(2 * np.pi * 740 * q) * np.exp(-q * 45) + .4 * band(noise(.16), 2500, 9000) * np.exp(-q * 190)); S["turn"] /= np.abs(S["turn"]).max(); level["turn"] = .05
INSIDE = ("crew", "first", "payday", "runs", "zero")
def shut(scene, t, g=1.0): at(scene, t - .5, "inhale", g); at(scene, t - .03, "shutB" if scene in INSIDE else "shutA", g)
# ---- what is heard, and when: the phones from figures/sounds.json, the rest by the words
HEARD = json.loads((H / "figures/sounds.json").read_text()); gone = {}
for s, L in HEARD.items():
    for t, n in L:
        if t < .05 or t > SC[s]["dur"] - .3: continue
        if n == "shut": continue
        if n in ("recv", "paid") and t - gone.get((s, "r"), -9) < .6: continue
        if n in ("recv", "paid"): gone[s, "r"] = t
        at(s, t, {"paid": "chime"}.get(n, n), {"tap": .8, "key": .8 * rng.uniform(.7, 1), "recv": .7, "paid": .8}[n])
def waits(scene, a, b, g=1.0, step=.9):   # a ring that is waiting ticks as it goes round
    while a < b: at(scene, a, "turn", g); a += step
v = V["circle"]; at("circle", stop, "switch", .5); waits("circle", stop + .6, v["a3"][0] + 2.0, .8); shut("circle", v["a3"][0] + 3.0, 1.1); at("circle", v["a4"][0] - .2, "whoosh", .9)
for i, k in enumerate(("a5", "a6", "a7")): at("circle", v[k][0] + .1, "pop", .6)
at("circle", v["a8"][0], "pop", .4); at("circle", v["a8"][0] + .6, "pop", .4); waits("circle", v["a4"][0] + 1, v["a9"][0], .7, .7); at("circle", v["a9"][0] + .7, "whoosh", .9); at("circle", v["a9"][0] + 1.2, "land", .7)
v = V["make"]; types("make", v["a11"][0], v["a14"][1] - .1, 62, .7); at("make", v["a15"][0] - .9, "tap"); at("make", v["a15"][0] + .2, "recv", .8); at("make", v["a16"][0] - .3, "whoosh", .7)
for i in range(5): at("make", v["a16"][0] + .6 + i * .26, "pop", .45)
at("make", v["a18"][0] - .5, "whoosh", .6); shut("make", v["a18"][0] + 1.5)
v = V["find"]
for i, t in enumerate((.25, .41, .57, .73, .89, 1.05, 1.21, 1.37)): at("find", t, "low", .55); at("find", t, "paper", .25)
waits("find", v["a24"][0], v["a25"][1] - .5, .8); at("find", v["a27"][0] + .15, "whoosh", .4); at("find", v["a32"][0] + .3, "node", .7); at("find", v["a34"][0] + .9, "whoosh", .4)
v = V["order"]; at("order", v["a38"][0] + 1.0, "whoosh", .4); at("order", v["a44"][0] + .3, "whoosh", .4)
for k in ("a48", "a49", "a50"): at("order", v[k][0] + .05, "pop", .5); at("order", v[k][0] + .1, "node", .6)
waits("order", v["a50"][1] + .4, v["a52"][0] - .4, .8, .7); shut("order", v["a52"][0] + .45, 1.2); at("order", v["a52"][0] + 1.5, "whoosh", .7)
v = V["share"]; at("share", v["a55"][0] + .2, "recv", .8); at("share", v["a56"][0] + .2, "tap", .8)
for t in (v["a56"][0] + .4, v["a57"][0], v["a58"][0], v["a58"][0] + .3): at("share", t, "pop", .6)
for i, d in enumerate((.4, 1.0, 1.6, 2.1)): shut("share", v["a59"][0] + d, .6 + .1 * i)
v = V["night"]; at("night", v["b1"][0], "recv", .9); at("night", v["b2"][0] - .2, "whoosh", .4); at("night", v["b4"][0] - .6, "whoosh", .7); types("night", v["b4"][0], v["b6"][1] + .3, 15, .6); at("night", v["b7"][0], "switch", 1.1); at("night", v["b7"][0] + .05, "low", .9); waits("night", v["b7"][0] + .8, v["b10"][0] - .6, 1.0); at("night", v["b10"][0] - .5, "whoosh", .6)
shut("night", next(t for t, n in HEARD["night"] if n == "shut" and t > v["b11"][0]), 1.2); at("night", v["b14"][0] + .2, "click", .5); shut("night", v["b17"][0] - .5, .9)
v = V["cable"]; c = v["b19"][0] + 3.5; at("cable", c, "switch", 1.3); at("cable", c, "land", 1.1); at("cable", c + .05, "low", 1.2); waits("cable", c + 1, v["b21"][0], .9, .5); at("cable", v["b21"][0] - .6, "whoosh", .7)
for i, d in enumerate((.35, 1.0, 1.2, 1.9, 2.6, 3.3)): at("cable", v["b21"][0] + d, "node", .6); at("cable", v["b21"][0] + d, "click", .2)
at("cable", v["b22"][0] + .4, "whoosh", .5); at("cable", v["b23"][0] - .2, "recv", .9); at("cable", v["b25"][0] + .1, "recv", .9); shut("cable", v["b25"][0] + 1.4, 1.2)
for i in range(7): at("cable", v["b25"][0] + 1.6 + i * .13, "node", .32 - .03 * i)
v = V["crew"]; at("crew", .3, "whoosh", .9); at("crew", v["b36"][0] - .4, "whoosh", .5)
for i in range(3): t = v["b38"][0] + i * .28; types("crew", t - .6, t - .15, 2); at("crew", t, "tap", .7); at("crew", t + .4, "recv", .4); shut("crew", t + .45, .5)
at("crew", v["b39"][0] + .9, "whoosh", .4); [at("crew", v["b43"][0] + d, "pop", .4) for d in (0, .62, 1.3, 1.95)]; shut("crew", v["b50"][0] + 1.2, 1.1); at("crew", v["b53"][0] - .5, "whoosh", .5); shut("crew", v["b57"][0] + .5); at("crew", v["b58"][0] + .5, "whoosh", .4)
v = V["first"]; waits("first", .8, v["c3"][0] - .3, .8, .6); [at("first", v[k][0] + d, "pop", .5) for k, d in (("c1", 0), ("c1", .9), ("c2", 0), ("c2", 1.1))]; at("first", v["c3"][0] - .1, "whoosh", .7); shut("first", v["c3"][0] + .35, .8)
for i, d in enumerate((1.5, 2.0, 2.15, 2.7, 3.25, 3.8)): at("first", v["c3"][0] + d, "node", .6); at("first", v["c3"][0] + d, "click", .2)
for i in range(18): at("first", v["c4"][0] + 1.15 + i * .2, "paper", .42)
for i in range(16): at("first", v["c5"][0] + .5 + 3.2 * (i / 16) ** .55, "node", .3)
shut("first", v["c5"][0] + 1.0, .7); shut("first", v["c5"][1] + .2, .8); at("first", v["c8"][0] - .5, "low", .8); waits("first", v["c8"][0] + .4, v["c9"][0] - .6, .9)
v = V["payday"]
for i in range(14): at("payday", .15 + i * .09, "pop", .2)
for k in ("c17", "c18", "c19", "c20"): at("payday", v[k][0], "pop", .6)
paid = v["c22"][1] + .9; at("payday", paid, "chime", .9)
for i in range(14): at("payday", paid + .12 + i * .13, "shutB", .16 + .012 * i)
at("payday", v["c23"][0] + .1, "ring", .6); at("payday", v["c23"][0] + .15, "recv", 1.0)
v = V["zero"]
for i, k in enumerate(("c33", "c34", "c35", "c36")): shut("zero", v[k][0] + .2, .6 + .1 * i)
at("zero", v["c38"][0] - .9, "whoosh", .9); shut("zero", v["c38"][0] + 1.1, 1.0); waits("zero", v["c39"][0] + .5, v["c40"][0] - 1.0, .9, .7); at("zero", v["c40"][0] - .9, "whoosh", .9); shut("zero", v["c40"][0] + .45, .6); at("zero", v["c40"][1] + .25, "chime", .8)
# a feature's name: a soft note as its plate comes, the same each time; and one for each as they come together
for s, *ks in (("make", "a19"), ("find", "a29", "a35"), ("order", "a40", "a45", "a53"), ("share", "a60"), ("night", "b3", "b17"), ("cable", "b26"), ("crew", "b40", "b51", "b59"), ("first", "c6", "c13"), ("payday", "c24")):
    for k in ks: at(s, V[s][k][0] - .3, "whoosh", .45); at(s, V[s][k][0] - .1, "node", 1.1); at(s, V[s][k][0] - .1, "pop", .4)
for s, ks in (("grow", ("b28", "b29", "b30", "b31", "b32", "b33")), ("runs", ("c26", "c27", "c28", "c29", "c30"))):
    at(s, .2, "whoosh", .8)
    for i, k in enumerate(ks): at(s, V[s][k][0] - .1, "node", .8 + .08 * i); at(s, V[s][k][0] + .2, "pop", .4)
fx *= (1 - .6 * talk)[:, None]                                         # the clicks and rustles stay under the words
v = voice_bus
mix = music + np.stack([v, v], 1) + fx; top = np.abs(mix).max(); mix *= .89 / max(top, .89)
def save(p, y):
    with wave.open(p, "wb") as f: f.setnchannels(y.shape[1]); f.setsampwidth(2); f.setframerate(SR); f.writeframes((np.clip(y, -1, 1) * 32767).astype(np.int16).tobytes())
save(sys.argv[1], mix); save(sys.argv[1] + ".voice.wav", v[:, None]); print("dur", T["dur"], "peak", round(float(top), 2), "music ends", round(4.4 + len(out) / SR, 1), round(CR["at"] + len(inn) / SR, 1))
for s in T["scenes"]:
    a, b = int(s["at"] * SR), int((s["at"] + s["dur"]) * SR); z = v[a:b]; print(f"{s['id']:8} music {20*np.log10(np.sqrt((music[a:b]**2).mean())+1e-6):6.1f}  voice {20*np.log10(np.sqrt((z[np.abs(z)>.01]**2).mean())):6.1f}")
