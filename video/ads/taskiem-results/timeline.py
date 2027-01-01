#!/usr/bin/env python3
"""When everything happens in "Results night": python3 timeline.py → timeline.json

As the story film's (../taskiem-story/timeline.py): each phrase is cut from its take and set in its scene
with room to breathe; the pictures are timed from the phrases. Two voices: the storyteller's
(audio/narration.mp3) and Miss Ife's (audio/miss-ife.mp3). The seconds are where each take is really
silent (ffmpeg silencedetect, -46 dB), so a cut never touches a word.
"""
import json
from pathlib import Path

FPS = 30
N, M = "narration", "miss-ife"
P = {
    "eleven": (N, .12, 1.54, "Eleven at night."), "forty": (N, 2.09, 3.27, "Forty scripts."), "pen": (N, 3.84, 4.75, "One red pen."),
    "marked": (N, 6.09, 8.63, "Miss Ife has marked every one of them."), "now": (N, 9.09, 11.75, "And now… the part nobody sees."),
    "t1": (N, 12.71, 13.63, "First test."), "t2": (N, 14.15, 15.09, "Second test."), "t3": (N, 15.41, 16.34, "Third test."), "t4": (N, 16.69, 17.30, "Exam."),
    "add": (N, 18.05, 18.75, "Add them up."), "write": (N, 19.20, 19.99, "Write it down."), "next": (N, 20.41, 21.68, "Then the next child."), "more": (N, 22.01, 22.83, "And the next."), "times": (N, 23.05, 24.19, "Forty times."),
    "first": (N, 24.71, 26.65, "Then… who came first?"), "second": (N, 26.99, 27.81, "Who came second?"), "wrong": (N, 28.29, 29.85, "And if one number is wrong…"), "again": (N, 30.18, 31.15, "she starts again."),
    "term": (N, 31.84, 33.70, "This term, she picks up her phone."), "reads": (N, 34.03, 34.91, "And she reads."),
    "names": (N, 35.27, 37.31, "Each name she says, it finds."), "goes": (N, 37.56, 38.95, "Each score goes in."),
    "but": (N, 39.43, 41.16, "But this one is seventy-four."), "over": (N, 41.46, 43.10, "And the exam is over seventy."), "asks": (N, 43.35, 44.59, "So, it asks her."),
    "script": (N, 45.05, 46.16, "She checks the script."), "fortyseven": (N, 46.41, 47.31, "Forty-seven."), "until": (N, 47.72, 50.00, "Nothing goes in, until she says so."),
    "only": (N, 50.34, 51.58, "And she's not the only one."), "english": (N, 51.92, 53.15, "English sends a sheet."), "science": (N, 53.31, 54.65, "Science sends a sheet."), "each": (N, 54.87, 58.58, "Each teacher brings their own subject… and it all comes together."),
    "totals": (N, 58.95, 59.64, "Totals."), "grades": (N, 59.86, 60.51, "Grades."), "averages": (N, 60.73, 61.45, "Averages."), "who": (N, 61.70, 62.73, "Who came first."), "nobody": (N, 63.07, 64.73, "Nobody touched a calculator."),
    "head": (N, 65.04, 66.34, "The head still checks."), "stands": (N, 66.57, 67.53, "What stands out?"), "missed": (N, 67.76, 68.85, "Who missed the exam?"), "word": (N, 69.12, 70.79, "And a word for each child."),
    "approves": (N, 71.11, 72.33, "Then she approves."), "publishes": (N, 72.55, 73.65, "And she publishes."),
    "card": (N, 74.01, 76.85, "Every child gets a report card, in the school's name."), "code": (N, 77.07, 79.98, "With a code on it… so anybody can check that it's real."),
    "town": (N, 80.35, 82.71, "And across town… a phone lights up."), "queue": (N, 83.34, 84.59, "No queue at the school."), "here": (N, 84.87, 86.19, "Tobi's result is here."),
    "father": (N, 86.48, 87.67, "His father reads it."), "twice": (N, 87.90, 89.31, "Then he reads it again."), "calls": (N, 89.54, 90.96, "Then he calls his name."),
    "ife": (N, 91.33, 92.19, "And Miss Ife?"), "lamp": (N, 92.61, 93.54, "The lamp is off."), "asleep": (N, 93.81, 94.60, "She's asleep."), "start": (N, 95.11, 96.24, "Start with Taskiem."),
    # Miss Ife, down the register, at her own pace: the phone was filmed to these two stretches
    "read1": (M, .21, 18.47, "Aisha Bello, sixty-one. Amaka Nwosu, fifty-five. Bala Musa, forty-nine. Bisi Alade, sixty-three. Chidi Okafor, seventy-four. Daniel Etim, thirty-eight."),
    "read2": (M, 22.06, 28.40, "Tobi Adeyemi, fifty-eight. Zainab Yusuf, sixty. Done."),
}
# scene: its phrases, each with the silence before it; then what is left after the last
S = [
    ("table", [("eleven", 1.6), ("forty", .7), ("pen", .7), ("marked", 1.2), ("now", .6)], 1.0),
    ("sums", [("t1", .5), ("t2", .45), ("t3", .45), ("t4", .45), ("add", .75), ("write", .5), ("next", .6), ("more", .35), ("times", .4), ("first", 1.0), ("second", .45), ("wrong", 1.0), ("again", .8)], 1.4),
    ("reads", [("term", .6), ("reads", .5), ("read1", 2.5), ("names", 1.4), ("goes", .35), ("read2", .7)], 1.6),
    ("asks", [("but", .4), ("over", .4), ("asks", .4), ("script", .9), ("fortyseven", .9), ("until", 1.7)], 2.3),
    ("others", [("only", .4), ("english", .6), ("science", .5), ("each", .6)], 1.0),
    ("done", [("totals", .5), ("grades", .45), ("averages", .45), ("who", .55), ("nobody", 1.1)], 1.4),
    ("head", [("head", .5), ("stands", .7), ("missed", .6), ("word", .8), ("approves", 3.6), ("publishes", 1.7)], 2.4),
    ("card", [("card", .7), ("code", .9)], 2.3),
    ("home", [("town", 1.5), ("queue", 1.7), ("here", .6), ("father", 1.6), ("twice", 1.6), ("calls", 1.8)], 2.2),
    ("end", [("ife", .9), ("lamp", .6), ("asleep", .8), ("start", 1.9)], 4.4),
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
Path(__file__).with_name("timeline.json").write_text(json.dumps({"fps": FPS, "dur": round(total, 4), "parts": ["asks", "card"], "voice": {k: {"take": t, "in": a, "out": b} for k, (t, a, b, _) in P.items()},
                                                                 "words": {k: v[3] for k, v in P.items()}, "scenes": scenes}, ensure_ascii=False, indent=1))
for s in scenes:
    print(f"{s['id']:8} {s['at']:6.1f} {s['dur']:5.1f}  ", " ".join(f"{k}:{a:.1f}" for k, (a, _) in s["v"].items()))
