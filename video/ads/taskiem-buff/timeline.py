#!/usr/bin/env python3
"""When everything is said in "Zero Buffering": python3 timeline.py -> timeline.json.
Each scene: its phrases by number in a take (a.segs, b.segs, c.segs: where the take is really silent), the room before each, and the room after the last."""
import json
from pathlib import Path
H = Path(__file__).parent; SEG = {t: json.loads((H / f"{t}.segs").read_text()) for t in "abc"}
S = [("circle", "a", 0, 9, {0: 3.0, 1: .9, 2: 1.0, 3: 1.2, 4: 2.4, 5: 1.0, 6: .7, 7: .7, 8: 1.0, 9: 1.2}, 2.8),
 ("make", "a", 10, 21, {10: 1.0, 11: .9, 12: .7, 13: .4, 14: .35, 15: 1.5, 16: .9, 17: 1.1, 18: .9, 19: 1.5, 20: .7, 21: .3}, 2.4),
 ("find", "a", 22, 36, {22: .9, 23: .7, 24: .35, 25: .4, 26: 1.4, 27: 2.0, 28: .6, 29: 1.2, 30: 1.4, 31: .8, 32: 1.9, 33: 1.3, 34: 1.0, 35: 1.4, 36: .3}, 2.4),
 ("order", "a", 37, 53, {37: .8, 38: .9, 39: 1.0, 40: 1.2, 41: .6, 42: 1.5, 43: 1.0, 44: 2.4, 45: 1.4, 46: .7, 47: 1.8, 48: 1.2, 49: 1.0, 50: 1.0, 51: 1.2, 52: .6, 53: 5.4}, 2.4),
 ("share", "a", 54, 61, {54: .8, 55: 1.0, 56: 1.2, 57: .8, 58: .8, 59: 1.0, 60: 1.3, 61: .6}, 2.4),
 ("night", "b", 0, 18, {0: 1.0, 1: .7, 2: .7, 3: 1.1, 4: 1.8, 5: .6, 6: .5, 7: .7, 8: 1.2, 9: .5, 10: 1.1, 11: 1.3, 12: 2.2, 13: .8, 14: 1.2, 15: 1.4, 16: .3, 17: 1.3, 18: .6}, 2.6),
 ("cable", "b", 19, 27, {19: 1.0, 20: .9, 21: 1.3, 22: .9, 23: .6, 24: .5, 25: 1.1, 26: 1.5, 27: .6}, 2.8),
 ("grow", "b", 28, 33, {28: 1.4, 29: .8, 30: .8, 31: .8, 32: .8, 33: .8}, 3.2),
 ("crew", "b", 34, 59, {34: 1.6, 35: .7, 36: 1.2, 37: .6, 38: .5, 39: 3.6, 40: 1.3, 41: .6, 42: 1.9, 43: .7, 44: .9, 45: 1.1, 46: 1.8, 47: .7, 48: .9, 49: .9, 50: 1.5, 51: 1.4, 52: .5, 53: 1.9, 54: .6, 55: .9, 56: 2.0, 57: .7, 58: .9, 59: 1.2}, 2.6),
 ("first", "c", 0, 15, {0: 1.0, 1: .7, 2: .4, 3: 1.0, 4: .9, 5: 1.1, 6: 1.4, 7: .7, 8: 2.2, 9: .9, 10: .9, 11: 1.6, 12: .9, 13: 1.5, 14: .7, 15: .5}, 2.6),
 ("payday", "c", 16, 25, {16: 1.0, 17: .7, 18: .5, 19: .5, 20: .5, 21: 1.0, 22: 1.9, 23: 5.6, 24: 2.6, 25: .6}, 2.6),
 ("runs", "c", 26, 30, {26: 1.4, 27: .8, 28: .8, 29: .8, 30: .8}, 3.2),
 ("zero", "c", 31, 40, {31: 1.2, 32: .6, 33: 1.0, 34: .7, 35: .7, 36: .7, 37: 1.2, 38: 2.4, 39: 1.0, 40: 1.9}, 5.2)]
PACE = .74                                                                   # the rooms, all a little shorter: about eight minutes
scenes, voice, at = [], {}, 0.0
for sid, t, i, j, room, tail in S:
    c, v = 0.0, {}
    for n in range(i, j + 1):
        a, b = SEG[t][n]; r = room.get(n, .6); c += r if r < .5 else max(.45, r * PACE); k = f"{t}{n}"; voice[k] = {"take": t, "in": a, "out": b}; v[k] = [round(c, 3), round(c + b - a, 3)]; c += b - a
    d = round(round((c + tail * .9) * 30) / 30, 4); scenes.append({"id": sid, "at": round(at, 4), "dur": d, "v": v}); at += d
(H / "timeline.json").write_text(json.dumps({"fps": 30, "dur": round(at, 4), "scenes": scenes, "voice": voice}, indent=1))
for s in scenes: print(f"{s['id']:8} {s['at']:7.2f} {s['dur']:6.2f}")
print(round(at, 2))
