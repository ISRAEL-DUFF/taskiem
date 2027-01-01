#!/usr/bin/env python3
"""When everything is said in "Two Doors": python3 timeline.py -> timeline.json
Seconds are where the takes are really silent (silencedetect, -46 dB), so a cut never touches a word."""
import json
from pathlib import Path
H = Path(__file__).parent
s, p, st = [], 0.0, 0.0
for l in (H / "audio/narration.sil").read_text().split("\n"):
    if l.startswith("silence_start"): st = float(l.split()[1])
    elif l: 
        if st - p > .08: s.append((round(p, 2), round(st, 2)))
        p = float(l.split()[1])
s.append((round(p, 2), 185.0))
NIGHT = [(0.10, 1.50), (2.09, 4.14), (4.99, 5.76), (6.41, 7.00), (7.98, 9.07), (9.89, 10.70)]
S = [("doors", [("two", 2.2, "Two businesses."), ("one", .9, "One has engineers, and a system that already works."), ("other", .9, "The other has a chair, a mirror, and a phone that won't stop ringing."), ("both", 1.0, "Both want the same thing."), ("where", .6, "To be where their customers already are.")], 1.4),
 ("gorro", [("this", .6, "This is Gorro."), ("save", .5, "People save with it."), ("alone", .4, "Alone, or together."), ("app", .9, "The app works."), ("acc", .4, "The accounts work."), ("eng", .4, "The engineers are good."), ("now", 1.0, "And now,"), ("opens", .25, "Gorro opens one more door.")], 1.6),
 ("plug", [("stays", .5, "Everything they built stays just as it is."), ("give", .7, "They give Taskiem one address, and a key that proves who is asking."), ("asks", 1.3, "Taskiem asks the question."), ("answers", 1.2, "Gorro's own system answers it.")], 2.4),
 ("tolu", [("tolu", .5, "Tolu already saves with Gorro."), ("types", .6, "So she types its name."), ("sees", 2.0, "She sees who runs it, and what it will see."), ("brings", 1.2, "Then she brings the account she already has."), ("says", 2.2, "And now, she just says it."), ("shows", 3.2, "It shows her what will happen."), ("yes", 1.0, "She says yes."), ("pays", .9, "She pays."), ("gsays", 1.4, "And Gorro says:"), ("saved", .3, "saved.")], 2.0),
 ("ajo", [("eight", .8, "Eight market women."), ("ten", .4, "Ten thousand naira, every week."), ("shares", 1.0, "One of them shares a card in their group."), ("join", 1.0, "And one by one, they join."), ("who", 1.8, "Who has paid?"), ("whose", .5, "Whose turn is it?"), ("all", .6, "Everyone can see it,"), ("any", .35, "any time.")], 2.0),
 ("circle", [("five", .8, "Five friends."), ("trip", .3, "One trip in December."), ("puts", 1.2, "Everybody puts in what they can, when they can."), ("close", .9, "And whoever asks, sees how close they are.")], 3.2),
 ("cluster", [("class", .8, "The class of twenty twelve keeps one purse."), ("guard", .35, "And three people guard it."), ("hall", 1.2, "Money is needed for the hall."), ("y1", 1.0, "One says yes."), ("y2", .8, "Two."), ("y3", .8, "Three."), ("moves", 1.0, "All three agree, and the money moves."), ("pin", 1.2, "And that PIN?"), ("locked", .5, "It's locked on the phone, for Gorro alone.")], 2.0),
 ("turn", [("runs", .6, "Gorro runs the accounts, the groups, and the rules."), ("door", .8, "Taskiem gave it a door."), ("hands", 1.8, "But what if all you have is your hands,"), ("phone", .35, "and your phone?")], 2.2),
 ("chair", [("mor", .8, "This is Morenike."), ("hair", .6, "Her hands are in somebody's hair, and her phone is buzzing."), ("free", 1.0, "Are you free on Saturday?"), ("eleven", .5, "How about eleven?"), ("book", 1.0, "She has a notebook for that."), ("some", .7, "Somewhere.")], 1.6),
 ("sentence", [("writes", .5, "So she writes one sentence."), ("draft", 4.2, "From that one sentence, Taskiem writes the first draft."), ("ask", 1.0, "What people can ask for."), ("table", .8, "The table that remembers."), ("work", .8, "The workflows that do the work."), ("changes", 1.3, "She changes what she likes."), ("tries", .8, "She tries it."), ("checks", .9, "Taskiem checks it."), ("ready", .5, "And it's ready for her customers.")], 1.6),
 ("mirror", [("puts2", .8, "Then she puts it where every customer looks.")], 2.4),
 ("night", [("late", .8, "It's late."), ("closed", .6, "The salon is closed."), ("bisi", .5, "And Bisi wants her hair done."), ("sat", 1.6, "Saturday."), ("oclock", .5, "Eleven o'clock."), ("taken", 1.4, "Eleven is taken."), ("tells", .6, "So it tells her what is free."), ("twelve", 2.2, "Twelve, then."), ("booked", 1.2, "Booked."), ("and", 1.6, "And Morenike?"), ("asleep", .9, "Asleep.")], 2.0),
 ("morning", [("filled", .8, "In the morning, Saturday is already filled in."), ("nb", 1.0, "And the notebook?"), ("towel", .5, "It was under a towel."), ("leaves", .5, "She leaves it there.")], 1.6),
 ("end", [("brought", .8, "One brought its own system."), ("made", .5, "One made hers with a sentence."), ("look", .9, "Now look at it from the customer's side."), ("name", .6, "A name you can type."), ("biz", .5, "And a business that answers."), ("yours", 1.0, "What will yours be?"), ("start", 1.1, "Start with Taskiem.")], 4.6)]
P, scenes, total, i = {}, [], 0.0, 0
for sid, ps, tail in S:
    t, v = 0.0, {}
    for pid, gap, text in ps:
        assert pid not in P, pid
        take, (a, b) = ("night", NIGHT[i - 73]) if 73 <= i <= 78 else ("narration", s[i])
        P[pid] = {"take": take, "in": a, "out": b, "text": text}
        t += gap; v[pid] = [round(t, 3), round(t + b - a, 3)]; t += b - a; i += 1
    d = round((t + tail) * 30) / 30
    scenes.append({"id": sid, "at": round(total, 3), "dur": round(d, 3), "v": v}); total += d
assert i == len(s) == 90, (i, len(s))
json.dump({"fps": 30, "dur": round(total, 3), "parts": ["tolu", "turn", "mirror"], "scenes": scenes, "voice": P}, open(H / "timeline.json", "w"), indent=1, ensure_ascii=False)
if __name__ == "__main__":
    for x in scenes: print(f"{x['id']:9} {x['at']:7.2f} {x['dur']:6.2f}")
    print("total", round(total, 1), f"{int(total//60)}:{total%60:04.1f}")
