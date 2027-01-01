#!/usr/bin/env python3
"""When everything happens in "Give it a word": python3 timeline.py → timeline.json

As the story film's (../taskiem-story/timeline.py): each phrase is cut from the take and set in its scene
with room to breathe; the pictures are timed from the phrases. One voice, the storyteller's
(audio/narration.mp3). The seconds are where the take is really silent (ffmpeg silencedetect, -46 dB),
so a cut never touches a word.
"""
import json
from pathlib import Path

FPS = 30
N = "narration"
P = {k: (N, *v) for k, v in {
    "needs": (.08, 3.10, "When Dayo needs money for the workshop, he calls Kemi."), "diesel": (3.82, 5.14, "Madam, diesel."), "gen": (5.87, 7.49, "Madam, the generator."),
    "driving": (9.32, 10.96, "Sometimes she's driving."), "yes": (11.88, 15.36, "Sometimes she says yes… and nobody writes it down."),
    "every": (16.63, 18.70, "Every business has something like this."), "small": (19.30, 21.67, "A small process, with its own rules."),
    "under": (22.47, 24.61, "Under fifty thousand, just buy it."), "over": (25.17, 27.55, "Over fifty thousand, ask me first."),
    "button": (28.51, 30.50, "No app comes with a button for that."), "builds": (30.91, 32.32, "So Kemi builds one."),
    "builder": (33.05, 35.51, "This is Taskiem's workflow builder."), "starts": (36.40, 39.32, "First, what starts it, and what it asks for."),
    "question": (39.86, 40.98, "Then, a question."), "isit": (41.47, 43.16, "Is it over fifty thousand naira?"), "ask": (43.70, 45.35, "If yes, ask the owner."),
    "save": (45.83, 47.01, "Then, save it."), "tell": (47.43, 49.03, "Then, tell the accountant."),
    "picks": (49.67, 51.91, "She picks each step, and joins them up."), "nocode": (52.35, 53.07, "No code."), "code": (53.47, 56.15, "And if you do write code, there's a step for that too."),
    "tests": (56.67, 59.18, "Before anyone uses it, she tests it."), "tick": (59.62, 61.73, "Every step that runs gets a tick."),
    "sent": (62.15, 63.15, "Nothing is sent."), "money": (63.43, 64.56, "No money moves."),
    "best": (65.07, 66.73, "Now, the best part."), "switch": (67.11, 69.41, "She switches on: use it from chat."), "word": (69.70, 70.80, "And she gives it a word."),
    "mine": (71.14, 72.12, "My expense."), "publish": (72.50, 73.15, "Publish."),
    "tool": (73.74, 75.89, "On Dayo's phone, there's a new tool."), "slash1": (76.22, 77.85, "Slash, my expense."), "small1": (78.23, 80.42, "Diesel. Four thousand, five hundred."),
    "taps": (80.83, 82.65, "He checks it, and taps yes."), "straight": (83.16, 86.11, "It's not over fifty thousand… so it goes straight through."),
    "saved": (86.47, 87.04, "Saved."), "knows": (87.37, 88.69, "And the accountant knows."),
    "week": (89.31, 91.42, "Next week, the generator breaks down."), "slash2": (91.82, 93.45, "Slash, my expense."), "big": (93.77, 96.18, "Generator repair. Eighty-five thousand."),
    "same": (96.57, 97.38, "Same word."), "road": (97.67, 98.46, "Different road."), "stops": (98.90, 100.50, "This time, it stops."), "waits": (100.95, 101.77, "And it waits."),
    "sees": (102.49, 104.80, "Kemi sees what it's for, and how much."), "approves": (105.11, 105.96, "She approves."), "carries": (106.27, 108.95, "And it carries on, from exactly where it stopped."),
    "one": (109.47, 110.87, "That was one word."), "many": (111.18, 112.50, "Your business has many."), "w1": (112.89, 113.55, "Restock."), "w2": (113.91, 114.48, "Damage."), "w3": (114.76, 115.34, "Visit."),
    "some": (115.87, 118.11, "And some workflows don't need a word at all."), "pay": (118.46, 120.24, "They start when a payment comes in."), "order": (120.60, 121.82, "When an order arrives."),
    "form": (122.10, 123.61, "When someone fills in a form."), "monday": (123.94, 125.91, "Or every Monday, at nine."),
    "know": (126.51, 128.35, "You know how your business works."), "once": (128.70, 129.52, "Build it once."), "give": (129.77, 130.58, "Give it a word."),
    "hands": (130.80, 132.98, "And put it in your whole team's hands."), "start": (133.34, 134.70, "Start with Taskiem."),
}.items()}
# scene: its phrases, each with the silence before it; then what is left after the last
S = [
    ("calls", [("needs", 1.7), ("diesel", .7), ("gen", .8), ("driving", 1.0), ("yes", 1.0)], 1.5),
    ("missing", [("every", .5), ("small", .5), ("under", .8), ("over", .7), ("button", 1.1), ("builds", .7)], 1.0),
    ("canvas", [("builder", 1.2), ("starts", 1.3), ("question", .9), ("isit", .4), ("ask", .8), ("save", .8), ("tell", .8), ("picks", 1.3), ("nocode", .5), ("code", .9)], 1.7),
    ("test", [("tests", .5), ("tick", 1.0), ("sent", .9), ("money", .4)], 1.1),
    ("word", [("best", .5), ("switch", .5), ("word", .9), ("mine", .7), ("publish", 1.0)], 3.0),
    ("small", [("tool", .6), ("slash1", .9), ("small1", .5), ("taps", 1.1), ("straight", 1.1), ("saved", .7), ("knows", .5)], 1.7),
    ("big", [("week", .5), ("slash2", .7), ("big", .5), ("same", 1.0), ("road", .4), ("stops", .9), ("waits", 1.0)], 3.0),
    ("kemi", [("sees", .7), ("approves", 1.3), ("carries", .9)], 2.6),
    ("many", [("one", .5), ("many", .5), ("w1", .5), ("w2", .5), ("w3", .5), ("some", .9), ("pay", .5), ("order", .5), ("form", .5), ("monday", .5)], 1.3),
    ("end", [("know", .6), ("once", .6), ("give", .5), ("hands", .5), ("start", 1.2)], 4.4),
]
scenes, total = [], 0.0
for sid, ps, tail in S:
    t, v = 0.0, {}
    for pid, gap in ps:
        _, a, b, _ = P[pid]
        t += gap
        v[pid] = [round(t, 3), round(t + b - a, 3)]
        t += b - a
    dur = round((t + tail) * FPS) / FPS
    scenes.append({"id": sid, "at": round(total, 4), "dur": round(dur, 4), "v": v})
    total += dur
used = [p for _, ps, _ in S for p, _ in ps]
assert sorted(used) == sorted(P), set(P) ^ set(used)
print(f"{total:.1f} s")
assert total < 179.8                                                    # Reels and Shorts stop at 180 s
Path(__file__).with_name("timeline.json").write_text(json.dumps({"fps": FPS, "dur": round(total, 4), "parts": ["test", "kemi"], "voice": {k: {"take": t, "in": a, "out": b} for k, (t, a, b, _) in P.items()},
                                                                 "words": {k: v[3] for k, v in P.items()}, "scenes": scenes}, ensure_ascii=False, indent=1))
for s in scenes:
    print(f"{s['id']:8} {s['at']:6.1f} {s['dur']:5.1f}  ", " ".join(f"{k}:{a:.1f}" for k, (a, _) in s["v"].items()))
