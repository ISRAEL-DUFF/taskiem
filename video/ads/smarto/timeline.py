#!/usr/bin/env python3
"""The ad's one timeline: writes timeline.json, which the picture (ad.html) and
the sound (mix.py) both read. All times are seconds of the finished ad."""
import json
from pathlib import Path

DUR, FPS = 46.0, 60
BEAT, BEAT0 = 60 / 104, 0.54            # the music's beat; its first at BEAT0
DROP = 11.54                             # the music's drop: two cards become one
HIT = 43.85                              # its last hit: the web address

# The voice, a phrase at a time: (id, take, in, out, at, words with their start in the take)
V = [
    ("p1", "a", 0.0, 2.62, 0.20, "Ade:.08 has:.56 two:.8 bank:1.04 accounts.:1.36 And:2.08 you?:2.32"),
    ("p2", "a", 2.88, 5.30, 3.02, "You:2.96 never:3.36 remember:3.76 which:4.28 one:4.48 is:4.64 which.:4.8"),
    ("p3", "a", 5.66, 6.88, 5.95, "So:5.76 save:5.92 him:6.16 once.:6.4"),
    ("p4", "a", 7.03, 9.80, 9.37, "On:7.04 Taskiem,:7.2 two:8.0 accounts:8.4 become:8.72 ONE:9.2 name.:9.44"),
    ("p5", "a", 10.17, 11.80, 12.65, "We:10.29 call:10.44 it:10.64 a:10.96 Smarto.:11.12"),
    ("p6", "a", 12.28, 13.46, 14.95, "Now,:12.52 just:12.8 say:13.04 it.:13.2"),
    ("p7", "a", 13.68, 15.82, 16.45, "Send:13.76 20k:14.0 to:14.56 @ade,:14.72 for:15.2 lunch.:15.36"),
    ("p8", "a", 16.23, 17.10, 19.45, "Two:16.37 accounts?:16.48"),
    ("p9", "a", 17.33, 19.68, 20.50, "Taskiem:17.36 doesn’t:17.84 guess.:18.36 It:18.8 asks.:19.12"),
    ("p10", "c1", 4.50, 5.98, 23.20, "You:4.76 say,:4.96 “Opay.”:5.44"),
    ("p11", "a", 21.75, 22.56, 27.20, "Check:21.95 the:22.04 name.:22.16"),
    ("p12", "a", 22.80, 23.76, 28.35, "Check:22.88 the:23.12 amount.:23.2"),
    ("p13", "a", 24.08, 24.82, 30.30, "Your:24.16 PIN.:24.4"),
    ("p14", "a", 25.13, 26.22, 31.76, "And:25.33 it’s:25.44 sent!:25.68"),
    ("p15", "a", 26.57, 29.06, 34.92, "In:26.64 a:26.8 hurry?:26.88 Say:27.6 it:27.84 all:28.0 in:28.16 one:28.48 line.:28.84"),
    ("p16", "a", 29.44, 30.95, 38.00, "No:29.6 questions:30.08 asked.:30.48"),
    ("p17", "a", 31.29, 33.26, 40.20, "One:31.44 name.:31.68 Every:32.4 account.:32.72"),
    ("p18", "a", 33.51, 34.75, 42.50, "Start:33.6 with:33.92 Taskiem.:34.24"),
]
phrases = {}
for pid, take, a, b, at, words in V:
    ws = [w.rsplit(":", 1) for w in words.split()]
    phrases[pid] = {"take": take, "in": a, "out": b, "at": at,
                    "words": [{"w": w, "t": round(at + float(s) - a, 3)} for w, s in ws]}

# Headlines: the voice as big type, lit a word at a time. (phrases, lines, accents, in, out, theme)
heads = [
    (["p1"], ["Ade has two", "bank accounts.", "And you?"], ["two"], -1, 2.78, "dark"),
    (["p2"], ["You never remember", "which one is which."], ["which", "is", "which."], 2.84, 5.55, "dark"),
    (["p3"], ["So save", "him once."], ["once."], 5.75, 9.15, "dark"),
    (["p4"], ["On Taskiem, two", "accounts become"], ["Taskiem,"], 9.2, 11.46, "dark"),
    (["p6"], ["Now,", "just say it."], ["say"], 14.8, 16.32, "dark"),
    (["p7"], ["“Send 20k to", "@ade, for lunch.”"], ["@ade,"], 16.36, 19.25, "dark"),
    (["p8", "p9"], ["Two accounts? Taskiem", "doesn’t guess. It asks."], ["It", "asks."], 19.3, 23.0, "dark"),
    (["p10"], ["You say,", "“Opay.”"], ["“Opay.”"], 23.05, 25.35, "dark"),
    ("Then,:25.42 tap:25.5 Check:26.1 and:26.2 pay.:26.3", ["Then, tap", "Check and pay."], ["Check", "and", "pay."], 25.38, 27.0, "dark"),
    (["p11"], ["Check", "the name."], ["name."], 27.05, 28.2, "dark"),
    (["p12"], ["Check", "the amount."], ["amount."], 28.24, 29.95, "dark"),
    (["p13"], ["Your PIN."], ["PIN."], 30.1, 31.62, "dark"),
    (["p14"], ["And it’s sent!"], ["sent!"], 31.66, 34.4, "auto"),
    (["p15"], ["In a hurry? Say it", "all in one line."], ["one", "line."], 34.5, 37.9, "paper"),
    (["p16"], ["No questions", "asked."], ["No"], 37.92, 39.95, "paper"),
]
said = lambda s: [{"w": w, "t": float(t)} for w, t in (x.rsplit(":", 1) for x in s.split())]   # words the voice does not say
heads = [dict(ws=said(p) if isinstance(p, str) else [w for i in p for w in phrases[i]["words"]], ph=p, lines=l, hl=h, a=a, b=b, theme=th) for p, l, h, a, b, th in heads]

# How far into the how-to: (from, step)
steps = [{"a": 5.8, "b": 11.3, "n": 1, "w": "Save him once"}, {"a": 14.8, "b": 26.5, "n": 2, "w": "Say it"},
         {"a": 26.5, "b": 34.35, "n": 3, "w": "Check, then PIN"}]

# The app's footage: (ad time from, to, film, frame from, to)
foot = [
    (5.40, 6.35, "save", 94, 97), (6.35, 7.72, "save", 98, 151), (7.72, 8.00, "save", 156, 165), (8.00, 8.22, "save", 165, 171),
    (8.22, 8.75, "save", 171, 192), (8.75, 10.02, "save", 205, 262), (10.02, 10.22, "save", 267, 273), (10.22, 11.40, "save", 273, 300),
    (14.40, 16.50, "pay", 92, 97), (16.50, 18.30, "pay", 98, 148), (18.30, 18.72, "pay", 156, 167), (18.72, 18.92, "pay", 167, 173),
    (18.92, 19.45, "pay", 173, 192), (19.45, 22.90, "pay", 192, 268), (22.90, 23.25, "pay", 279, 287), (23.25, 24.05, "pay", 287, 287),
    (24.05, 24.45, "pay", 289, 301), (24.45, 24.78, "pay", 308, 318), (24.78, 24.98, "pay", 318, 324), (24.98, 25.40, "pay", 324, 340),
    (25.40, 26.38, "pay", 345, 430), (26.38, 26.58, "pay", 450, 456), (26.58, 27.10, "pay", 456, 474), (27.10, 29.62, "pay", 480, 556),
    (29.62, 29.82, "pay", 558, 564), (29.82, 30.35, "pay", 564, 582), (30.35, 30.70, "pay", 583, 599), (30.70, 31.80, "pay", 600, 633),
    (31.80, 32.12, "pay", 633, 636), (32.12, 32.34, "pay", 636, 644), (32.34, 34.62, "pay", 645, 730),
    (34.62, 35.45, "one", 92, 97), (35.45, 37.05, "one", 98, 156), (37.05, 37.40, "one", 163, 173), (37.40, 37.60, "one", 173, 179),
    (37.60, 38.05, "one", 179, 195), (38.05, 40.60, "one", 195, 320),
]
foot = [dict(a=a, b=b, film=f, f0=x, f1=y) for a, b, f, x, y in foot]

# A finger: (ad time, x, y in the phone's points)
taps = [(8.00, 357, 785), (10.02, 166, 446), (18.72, 357, 785), (24.78, 357, 785), (26.38, 312, 440), (29.62, 195, 732),
        (30.70, 76, 387), (31.00, 195, 453), (31.30, 195, 321), (31.60, 314, 453), (37.40, 357, 785)]

# The phone's camera: t, px a point, the point looked at (x, y), where it is on the canvas (x, y), turned x, y, z
cam = [
    (5.45, 1.55, 195, 422, 540, 3000, 55, -14, -16), (6.40, 1.98, 195, 422, 540, 1405, 9, -17, 2.5),
    (7.60, 2.34, 195, 500, 540, 1440, 6, -9, 1), (7.96, 2.20, 195, 700, 540, 1400, 7, -4, .5), (8.16, 2.22, 200, 702, 540, 1400, 7, -3, .5), (8.80, 2.28, 190, 350, 540, 1190, 6, 13, -1),
    (10.05, 2.42, 185, 370, 540, 1190, 5, 8, -.5), (10.55, 2.38, 190, 380, 540, 1200, 5, 6, 0), (11.35, 1.1, 195, 422, 540, 3000, -40, 0, 10),
    (14.45, 1.5, 195, 422, 2300, 1350, 4, -75, 12), (15.25, 1.98, 195, 422, 540, 1405, 8, 16, -2),
    (16.50, 2.10, 195, 440, 540, 1400, 7, 12, -1), (18.22, 2.45, 195, 505, 540, 1400, 5, 5, 0), (18.66, 2.22, 200, 700, 540, 1400, 7, -3, 0), (18.90, 2.24, 200, 702, 540, 1400, 7, -4, 0),
    (19.50, 2.34, 180, 290, 540, 1100, 7, -14, 1.5), (22.85, 2.52, 176, 280, 540, 1090, 5, -6, .5), (23.45, 2.30, 195, 500, 540, 1400, 6, 9, -1),
    (24.40, 2.38, 195, 505, 540, 1390, 5, 4, 0), (24.74, 2.22, 200, 700, 540, 1400, 7, -2, 0), (24.92, 2.24, 200, 702, 540, 1400, 7, -3, 0), (25.45, 2.42, 195, 460, 540, 1120, 6, -11, 1), (26.40, 2.55, 205, 455, 540, 1120, 4, -4, 0),
    (27.10, 2.45, 195, 205, 540, 1010, 7, 11, -1), (28.25, 2.60, 195, 200, 540, 1010, 5, 5, 0), (28.60, 2.65, 195, 160, 540, 960, 6, -9, 1),
    (29.15, 2.68, 195, 162, 540, 960, 5, -6, .5), (29.60, 2.15, 195, 690, 540, 1440, 5, 5, 0), (30.35, 2.18, 195, 330, 540, 1130, 7, -8, 1),
    (31.90, 2.34, 195, 345, 540, 1130, 4, 2, 0), (32.45, 2.30, 195, 230, 540, 1010, 4, 0, 0), (34.25, 2.18, 195, 250, 540, 1010, 5, 10, -1),
    (34.62, 2.0, 195, 260, -1300, 1050, 5, 60, -8),
    (34.621, 1.6, 195, 422, 2300, 1380, 4, -70, 10), (35.35, 2.05, 195, 440, 540, 1405, 7, -14, 1.5), (36.98, 2.46, 195, 505, 540, 1390, 5, -5, 0),
    (37.35, 2.22, 200, 700, 540, 1400, 7, 2, 0), (37.56, 2.24, 200, 702, 540, 1400, 7, 3, 0), (38.10, 2.42, 195, 275, 540, 1060, 6, 11, -1), (39.75, 2.52, 195, 270, 540, 1060, 5, 5, 0),
    (40.35, 1.4, 195, 422, 540, 3000, -35, 0, 8),
]

# Pieces of the real screen that rise off the glass: from, to, x, y, w, h,
# corner, how high (and, for the message box, the frame its words take a second line)
lifts = [
    (6.50, 7.66, 5, 490, 380, 57, 28, 95, 144), (16.60, 18.24, 5, 490, 380, 57, 28, 110, 148), (19.55, 22.80, 9, 201, 313, 141, 14, 105),
    (25.45, 26.25, 8, 391, 374, 146, 14, 95), (27.20, 28.18, 86, 177, 222, 51, 18, 120), (28.42, 29.18, 118, 129, 154, 42, 14, 130),
    (35.55, 36.98, 5, 490, 380, 57, 28, 110, 156), (38.05, 39.80, 8, 202, 374, 146, 14, 105),
]
lifts = [dict(zip("a b x y w h r z wrap".split(), l)) for l in lifts]
# A highlighter over words of the screen: from, to, x, y, w, h
marks = [dict(zip("a b x y w h".split(), m)) for m in [(8.95, 9.95, 20, 231, 214, 21)]]

# The background: each theme opens as a circle from (x, y)
wipes = [(-1, "dark", 540, 960), (DROP, "lime", 540, 960), (14.42, "dark", 1080, 1300), (32.22, "lime", 540, 842), (34.36, "paper", 1080, 1000), (40.0, "dark", 540, 1700)]

# Sounds: (time, name, level)
sfx = [(0.0, "whoosh", .35), (2.22, "card", .8), (5.62, "whoosh", .55), (10.62, "whoosh", .5), (DROP, "impact", .95), (DROP - 1.7, "riser", .5),
       (13.57, "pop", .8), (14.6, "whoosh", .55), (26.62, "swish", .3), (32.27, "chime", .95), (32.24, "impact", .35), (34.5, "whoosh", .55),
       (38.0, "pop", .5), (40.05, "whoosh", .45), (42.52, "pop", .7), (HIT, "impact", .5), (HIT, "chime", .3)]
swaps = [BEAT0 + BEAT * k for k in (4, 5, 6, 7, 8)]          # the cards change places on the beat
sfx += [(t + .16, "card", .75) for t in swaps]
sfx += [(t, "tap", .7) for t, *_ in taps]
sfx += [(l["a"] + .05, "pop", .28) for l in lifts if "wrap" not in l]
sfx += [(t + .18, "recv", .5) for t in (8.05, 18.77, 24.83, 37.45)]
for a, b, n in ((6.35, 7.72, 26), (16.5, 18.2, 25), (24.05, 24.4, 4), (35.45, 37.0, 29)):
    sfx += [(a + (b - a) * i / n, "key", .30 + .1 * (i * 7 % 3)) for i in range(n)]

# Fast moments are drawn four times a frame and averaged (motion blur)
blur = [(5.5, 6.2), (10.5, 11.75), (14.42, 15.05), (7.65, 7.95), (8.2, 8.75), (18.25, 18.65), (18.92, 19.4), (22.9, 23.35), (24.42, 24.72), (24.95, 25.4), (26.6, 26.95), (29.2, 29.55), (29.75, 30.15),
        (32.0, 32.5), (34.3, 35.1), (37.0, 37.32), (37.58, 38.05), (39.95, 40.45)] + [(t, t + .42) for t in swaps] + [(2.2, 2.75), (0, .5)]

out = dict(dur=DUR, fps=FPS, beat=BEAT, beat0=BEAT0, drop=DROP, hit=HIT, phrases=phrases, heads=heads, steps=steps, foot=foot,
           taps=[dict(t=t, x=x, y=y) for t, x, y in taps], cam=cam, lifts=lifts, marks=marks,
           wipes=[dict(t=t, th=th, x=x, y=y) for t, th, x, y in wipes], sfx=sorted(sfx), swaps=swaps, blur=sorted(blur))
Path(__file__).with_name("timeline.json").write_text(json.dumps(out, indent=1, ensure_ascii=False))
print("timeline.json:", DUR, "s")
