#!/usr/bin/env python3
"""When everything happens in "Did the money enter?": python3 timeline.py → timeline.json

As the story film's (../taskiem-story/timeline.py): each phrase is cut from the one take
(audio/voice.mp3) and set in its scene with room to breathe; the pictures are timed from the phrases.
"""
import json
from pathlib import Path

FPS, PAD_IN, PAD_OUT = 30, .06, .22
P = {
    "ask": (.10, 4.63, "All day, in every shop, somebody asks… did the money enter?"), "close": (6.24, 9.79, "Now it's closing time. And Halima has a bigger question."),
    "much": (10.51, 11.79, "How much did we make today?"), "opay": (13.11, 15.06, "The OPay machine says one thing."), "monie": (15.74, 17.70, "The Moniepoint machine says another."),
    "alerts": (18.48, 20.05, "There are alerts on her phone."), "drawer": (20.73, 21.96, "There's cash in the drawer."), "book": (22.55, 23.84, "And there's the notebook."),
    "adds": (24.88, 25.71, "She adds it up."), "again": (26.46, 27.61, "She adds it up again."), "agree": (28.33, 29.35, "It doesn't agree."),
    "every": (30.43, 32.41, "The money came in from everywhere."), "nobody": (32.88, 34.53, "Nobody put it in one place."), "connects": (35.45, 37.74, "So, she connects them to Taskiem."),
    "c1": (38.31, 39.46, "Her OPay terminal."), "c2": (39.92, 41.16, "Her Moniepoint terminal."), "c3": (41.57, 42.91, "Her online payments."),
    "cash": (43.65, 44.44, "And the cash?"), "types": (44.98, 46.16, "She just types it."),
    "page": (47.06, 48.82, "Now, it's one page."), "each": (49.24, 52.41, "Every machine, every transfer, and the cash."), "total": (53.24, 55.87, "Four hundred and thirty-three thousand naira."), "from": (56.33, 57.52, "And where it came from."),
    "knows": (58.48, 60.34, "It knows what is not a sale, too."), "draws": (61.23, 63.57, "A customer withdraws cash at her counter."), "income": (64.05, 65.00, "That's not income."),
    "sends": (65.82, 68.32, "Paystack sends yesterday's sales to her bank."), "new": (68.82, 69.84, "That's not new money."), "same": (70.28, 72.23, "It's the same money… arriving."),
    "then": (73.06, 74.67, "Then, the harder question."), "for": (75.07, 76.56, "What was each payment for?"), "own": (77.45, 80.59, "This one was paid into its invoice's own account number."), "matched": (80.95, 81.52, "Matched."),
    "unsure": (82.38, 84.64, "This one, Taskiem isn't sure about."), "asks": (85.04, 85.89, "So it asks."), "is": (86.42, 87.28, "Is it for this?"), "yes": (87.83, 88.31, "Yes."), "paid": (88.69, 90.06, "And the invoice is paid."),
    "this": (90.98, 91.72, "And this one."), "ten": (92.03, 94.30, "Ten thousand naira, at ten past two."), "approved": (94.72, 96.17, "The machine said approved."), "never": (96.66, 98.20, "It never reached her account."),
    "taps": (99.03, 101.00, "She taps, I didn't get this."), "ready": (101.45, 103.39, "And the message to OPay is ready."), "term": (104.25, 104.98, "The terminal."), "time": (105.31, 106.00, "The time."), "ref": (106.28, 107.01, "The reference."), "send": (107.37, 108.42, "She just sends it."),
    "late": (109.37, 110.87, "A payout that is late."), "charge": (111.30, 113.05, "A charge higher than you agreed."), "watches": (113.49, 115.22, "Taskiem watches for those too."),
    "tonight": (116.11, 119.73, "So tonight, when somebody asks, did the money enter?"), "count": (120.43, 121.92, "Halima doesn't count again."), "looks": (122.42, 123.08, "She looks."),
    "locks": (124.03, 125.13, "Then she locks the shop…"), "goes": (125.51, 126.26, "and goes home."), "start": (127.20, 128.41, "Start with Taskiem."),
}
# scene: its phrases, each with the silence before it; then what is left after the last
S = [
    ("shop", [("ask", 1.5), ("close", 1.7), ("much", .8), ("opay", 1.5), ("monie", 1.3), ("alerts", 1.4), ("drawer", 1.2), ("book", 1.2), ("adds", 1.1), ("again", 1.3), ("agree", 1.1)], 1.8),
    ("one", [("every", .7), ("nobody", .6), ("connects", 1.3), ("c1", .8), ("c2", .7), ("c3", .7), ("cash", 1.1), ("types", .5)], 4.6),
    ("day", [("page", .6), ("each", .6), ("total", 1.1), ("from", 1.0)], 2.6),
    ("not", [("knows", .5), ("draws", 1.2), ("income", 1.1), ("sends", 1.7), ("new", 1.0), ("same", .6)], 1.7),
    ("what", [("then", .5), ("for", .4), ("own", 1.2), ("matched", .5), ("unsure", 1.5), ("asks", .5), ("is", .7), ("yes", .8), ("paid", .6)], 2.0),
    ("gone", [("this", .6), ("ten", .4), ("approved", .7), ("never", .7), ("taps", 1.3), ("ready", 1.5), ("term", 1.0), ("time", .5), ("ref", .5), ("send", .8), ("late", 1.8), ("charge", .7), ("watches", .7)], 1.7),
    ("home", [("tonight", .9), ("count", .9), ("looks", .7), ("locks", 1.7), ("goes", 1.0)], 1.9),
    ("end", [("start", 1.7)], 4.6),
]
voice = {k: {"in": round(a - PAD_IN, 3), "out": round(b + PAD_OUT, 3)} for k, (a, b, _) in P.items()}
scenes, total = [], 0.0
for sid, ps, tail in S:
    t, v = 0.0, {}
    for pid, gap in ps:
        a, b, _ = P[pid]
        t += gap
        v[pid] = [round(t, 3), round(t + b - a, 3)]
        t += b - a
    dur = round((t + tail) * FPS) / FPS
    scenes.append({"id": sid, "at": round(total, 4), "dur": round(dur, 4), "v": v})
    total += dur
used = [p for _, ps, _ in S for p, _ in ps]
assert sorted(used) == sorted(P), set(P) ^ set(used)
assert total < 179.8                                                    # Reels and Shorts stop at 180 s
Path(__file__).with_name("timeline.json").write_text(json.dumps({"fps": FPS, "dur": round(total, 4), "parts": ["day", "gone"], "voice": voice, "words": {k: v[2] for k, v in P.items()}, "scenes": scenes}, ensure_ascii=False, indent=1))
for s in scenes:
    print(f"{s['id']:8} {s['at']:6.1f} {s['dur']:5.1f}  ", " ".join(f"{k}:{a:.1f}" for k, (a, _) in s["v"].items()))
print(f"{total:.1f} s")
