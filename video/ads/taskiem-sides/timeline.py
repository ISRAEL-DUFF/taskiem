#!/usr/bin/env python3
"""When everything is said in "Both Sides of Gorro": python3 timeline.py -> timeline.json.
Each scene: its phrases by number in a take (a.segs, b.segs: where the take is really silent), the room before each, and the room after the last.
NAMED: the lines that name a feature (the take c), each after the phrase it follows."""
import json
from pathlib import Path
H = Path(__file__).parent; SEG = {t: json.loads((H / f"{t}.segs").read_text()) for t in "abc"}
S = [("gorro", "a", 0, 9, {0: 2.4, 2: .9, 4: .9, 5: 1.1, 6: .7, 7: 1.6, 8: .6, 9: .6}, 2.2),
 ("musa", "a", 10, 24, {10: .8, 12: 1.0, 14: .9, 15: 3.4, 16: 1.2, 17: 1.4, 18: 2.2, 19: 1.0, 20: 1.1, 21: 1.6, 22: 2.1, 23: 1.4, 24: .6}, 2.0),
 ("tolu", "a", 25, 29, {25: .8, 26: .8, 27: .6, 28: .9, 29: 1.6}, 2.0),
 ("church", "a", 30, 39, {30: .8, 32: .9, 33: 1.2, 34: .6, 35: 1.7, 36: 1.2, 37: .9, 38: .9, 39: 1.4}, 2.0),
 ("ajo", "a", 40, 47, {40: .6, 41: .8, 43: .9, 45: 2.2, 47: 1.4}, 2.0),
 ("circle", "a", 48, 56, {48: .6, 50: .9, 51: .8, 52: 1.4, 53: 1.2, 54: .9, 55: 1.6, 56: .6}, 1.8),
 ("grow", "a", 57, 61, {57: .8, 58: .7, 59: .7, 60: 1.3, 61: .7}, 3.4),
 ("work", "b", 0, 4, {0: .6, 1: .7, 2: .5, 3: .5, 4: 1.0}, 2.4),
 ("team", "b", 5, 14, {5: .8, 6: .6, 7: .4, 8: 1.8, 9: .6, 10: 1.5, 11: .6, 12: 2.8, 13: .6, 14: .7}, 2.0),
 ("pay", "b", 15, 30, {15: .8, 16: .9, 18: .9, 21: 1.0, 22: 2.2, 23: .9, 24: .9, 25: .8, 26: .8, 27: 1.4, 28: .9, 29: .8, 30: 2.0}, 2.0),
 ("kemi", "b", 31, 38, {31: .6, 32: .9, 34: .8, 36: .9, 38: .6}, 2.2),
 ("draw", "b", 39, 47, {39: .8, 40: 1.6, 41: 1.0, 42: .9, 43: 1.1, 44: .9, 45: .9, 46: 1.0, 47: 1.9}, 2.4),
 ("night", "b", 48, 59, {48: 2.4, 49: 1.0, 50: 1.2, 51: 2.6, 52: .9, 53: .9, 54: 1.2, 55: 2.2, 56: .7, 57: 1.6, 58: 2.0, 59: .6}, 3.0),
 ("morning", "b", 60, 68, {60: 1.0, 61: 1.0, 62: 2.3, 63: 1.0, 64: 1.4, 65: .3, 66: 2.0, 67: .5, 68: .5}, 1.8),
 ("runs", "c", 25, 28, {25: 1.7, 26: .7, 27: .7, 28: .7}, 2.8),
 ("both", "b", 69, 80, {69: .6, 70: 2.6, 71: 1.3, 72: .5, 73: 2.0, 75: .3, 76: .5, 77: 1.4, 78: .6, 79: 1.6, 80: 1.4}, 5.2)]
NAMED = {"a15": {0: .9, 1: .4}, "a19": {2: 1.0, 3: .5}, "a21": {4: 3.3, 5: .5}, "a22": {6: 2.0}, "a29": {7: 1.6, 8: .5}, "a34": {9: 1.3, 10: .5}, "a38": {11: 1.3}, "a61": {12: 1.9, 13: .7, 14: .7, 15: .7},
         "b9": {16: 1.3}, "b14": {17: 1.6, 18: .5}, "b30": {19: 2.2, 20: .5}, "b46": {21: 1.8, 22: .5}, "b61": {23: 1.1}, "b63": {24: 1.8}}
scenes, voice, at = [], {}, 0.0
for sid, t, i, j, room, tail in S:
    c, v = 0.0, {}
    for n in range(i, j + 1):
        for q, m, gap in [(t, n, room.get(n, .5))] + [("c", m, gap) for m, gap in NAMED.get(f"{t}{n}", {}).items()]:
            a, b = SEG[q][m]; c += gap; k = f"{q}{m}"
            voice[k] = {"take": q, "in": a, "out": b}; v[k] = [round(c, 3), round(c + b - a, 3)]; c += b - a
    d = round(round((c + tail) * 30) / 30, 4); scenes.append({"id": sid, "at": round(at, 4), "dur": d, "v": v}); at += d
(H / "timeline.json").write_text(json.dumps({"fps": 30, "dur": round(at, 4), "parts": [["gorro", "grow"], ["work", "both"]], "scenes": scenes, "voice": voice}, indent=1))
for s in scenes: print(f"{s['id']:8} {s['at']:7.2f} {s['dur']:6.2f}")
print(round(at, 2))
