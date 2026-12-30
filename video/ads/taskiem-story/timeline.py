#!/usr/bin/env python3
"""When everything happens in the story film: python3 timeline.py → timeline.json

The narration was recorded in one take (audio/voice.mp3); each phrase is cut
from it and set in its scene with room to breathe. The pictures (film.js) are
timed from the phrases, so moving one moves what it speaks of.
"""
import json
from pathlib import Path

FPS, PAD_IN, PAD_OUT = 30, .06, .22
# phrase: where it is in the take (first word, last word's end), and what it says
P = {
    "sat": (.14, 3.60, "It's Saturday morning… and the first message has come in."),
    "read": (4.92, 6.11, "So, you read it."), "write": (6.80, 7.95, "You write down the order."), "type": (8.56, 9.79, "You type the invoice."),
    "wait": (10.40, 11.87, "You wait for the bank alert."), "send": (12.48, 13.63, "You send the receipt."), "cross": (14.24, 15.71, "You cross it off the stock book."),
    "call": (16.40, 17.68, "And you call the rider."), "seven": (18.72, 21.29, "One sale. Seven small jobs."), "forty": (22.00, 24.08, "Now… do it forty times today."),
    "same": (25.12, 27.30, "Here is the same sale, on Taskiem."), "wants": (28.00, 30.49, "Nneka wants a dress. Size twelve."), "accepted": (31.12, 32.56, "The order is accepted."),
    "bill": (33.12, 34.32, "The bill goes out."), "money": (34.88, 38.03, "Her money comes in… and Taskiem knows what it is for."), "receipt": (38.72, 39.92, "She gets her receipt."),
    "stock": (40.48, 41.82, "The stock goes down."), "rider": (42.24, 43.78, "And the rider is on the way."), "you": (44.60, 45.07, "And you?"),
    "busy": (45.84, 47.44, "You were busy with another customer."),
    "what": (48.71, 49.94, "So… what just happened?"), "look": (50.72, 51.69, "Look underneath."), "w1": (52.32, 54.48, "When an order comes in, send the bill."),
    "w2": (55.09, 57.23, "When the bill is paid, send the receipt."), "w3": (57.88, 60.27, "Then update the stock… and find a rider."), "flow": (60.96, 62.32, "It's called a workflow."),
    "is": (62.69, 64.59, "And it's what Taskiem really is."), "once": (65.28, 68.08, "You decide how your business works… once."), "every": (68.37, 70.33, "And Taskiem does it, every time."),
    "kinds": (70.96, 73.14, "And it works for every kind of business."),
    "phones": (73.84, 75.28, "If you sell phones…"), "sent": (75.36, 78.19, "“I have sent the money” is not the same as money."),
    "real": (78.96, 80.88, "Taskiem waits for the real payment,"), "match": (80.96, 82.48, "matches it to the invoice…"), "then": (82.52, 84.48, "and only then, sends the receipt."),
    "bulk": (85.16, 86.48, "If you sell in bulk…"), "out": (86.56, 89.52, "your money is outside, with the shops that buy on credit."), "late": (90.16, 93.60, "Every day, Taskiem checks who is late, and reminds them."),
    "dont": (93.68, 94.74, "So you don't have to."),
    "kitchen": (95.52, 96.72, "If you run a kitchen…"), "rice": (96.76, 99.39, "the rice always finishes on your busiest day."), "sees": (100.16, 101.44, "Taskiem sees it coming,"),
    "prep": (101.52, 103.60, "and prepares the order to your supplier."), "yes": (103.68, 105.03, "You only say yes."),
    "pay": (105.52, 107.04, "And when it's time to pay them…"), "name": (107.16, 108.32, "just use their name."), "smarto": (108.40, 110.07, "Smarto remembers the account."),
    "boss": (110.56, 112.19, "But you are still the boss."), "big": (112.91, 114.64, "A big payment waits for you."), "nothing": (114.72, 117.04, "Nothing moves, until you approve it."),
    "night": (117.60, 119.68, "And at night, when you ask…"), "where": (119.76, 120.80, "where did the money go?"), "there": (121.57, 122.64, "It's all there."),
    "in": (122.72, 123.44, "What came in."), "went": (123.84, 124.62, "What went out."), "add": (124.91, 126.16, "And what doesn't add up."),
    "staff": (126.72, 127.50, "Your staff."), "payday": (127.80, 128.80, "Your pay day."), "book": (128.93, 129.92, "Your bookings."), "school": (129.99, 130.88, "Your school."),
    "wallet": (130.96, 132.48, "Even your own wallet."), "one": (132.61, 134.64, "It's all in one place."),
    "chats": (134.72, 136.96, "Your customers are still in your chats."), "head": (137.09, 139.92, "But the work… is no longer on your head."), "start": (140.00, 141.44, "Start with Taskiem."),
}
# scene: its phrases, each with the silence before it; then what is left after the last
S = [
    ("hand", [("sat", 1.6), ("read", 1.2), ("write", 1.0), ("type", 1.0), ("wait", 1.0), ("send", 1.5), ("cross", 1.0), ("call", 1.0), ("seven", 1.7), ("forty", 1.1)], 2.6),
    ("sale", [("same", .5), ("wants", 1.7), ("accepted", 1.5), ("bill", 1.5), ("money", 1.6), ("receipt", 1.3), ("stock", 1.4), ("rider", 1.5), ("you", 1.6), ("busy", .5)], 1.7),
    ("under", [("what", .7), ("look", .8), ("w1", 1.3), ("w2", 1.0), ("w3", 1.0), ("flow", 1.5), ("is", .7), ("once", 1.5), ("every", .8)], 2.0),
    ("kinds", [("kinds", .4)], 1.5),
    ("phones", [("phones", .5), ("sent", .2), ("real", 1.0), ("match", .6), ("then", .5)], 1.8),
    ("bulk", [("bulk", .5), ("out", .2), ("late", 1.1), ("dont", .5)], 1.7),
    ("kitchen", [("kitchen", .5), ("rice", .2), ("sees", 1.0), ("prep", .3), ("yes", .8)], 1.8),
    ("smarto", [("pay", .4), ("name", .3), ("smarto", 1.6)], 1.7),
    ("boss", [("boss", .6), ("big", 1.0), ("nothing", .9)], 2.8),
    ("night", [("night", .7), ("where", .3), ("there", 1.0), ("in", .6), ("went", .8), ("add", .8)], 1.8),
    ("wall", [("staff", .7), ("payday", .55), ("book", .55), ("school", .55), ("wallet", .55), ("one", .9)], 1.5),
    ("end", [("chats", .7), ("head", .8), ("start", 1.5)], 5.0),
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
Path(__file__).with_name("timeline.json").write_text(json.dumps({"fps": FPS, "dur": round(total, 4), "voice": voice, "words": {k: v[2] for k, v in P.items()}, "scenes": scenes}, ensure_ascii=False, indent=1))
# The cut under three minutes, for Reels and Shorts (which stop at 180 s): without the wholesaler, and a shorter end.
short, t = [], 0.0
for s in scenes:
    if s["id"] != "bulk":
        d = round((s["dur"] - (2.8 if s["id"] == "end" else 0)) * FPS) / FPS
        short.append({**s, "at": round(t, 4), "dur": round(d, 4)})
        t += d
assert t < 179.8
Path(__file__).with_name("timeline-short.json").write_text(json.dumps({"fps": FPS, "dur": round(t, 4), "voice": voice, "scenes": short}, ensure_ascii=False, indent=1))
for s in scenes:
    print(f"{s['id']:8} {s['at']:6.1f} {s['dur']:5.1f}")
print(f"{total:.1f} s, and {t:.1f} s cut short")
