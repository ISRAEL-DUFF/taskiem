#!/usr/bin/env python3
"""The film's one timeline: writes timeline.json, which the picture (film.js,
render.mjs) and the sound (mix.py) read.

    python3 timeline.py <films folder>      # the app's footage: its cues.json

Each scene has a time of its own, so the full film and its parts share the
same pictures (CUTS below). In a scene the app plays at its own speed, never
faster: only a still moment is held longer, for the voice or to read."""
import json
import re
import sys
from pathlib import Path

HERE, FILMS = Path(__file__).parent, Path(sys.argv[1])
FPS, SPEED = 30, 1.0                      # the voice as it was read (below 1: slower)
KINDS = ["account", "phone", "email", "address"]

# ---- the voice: (id, take, words). A phrase is cut out of its take at the quiet around it.
SAID = """
a1 one It's Saturday afternoon. Ade runs a small guest house in Ikeja. But today, he is stuck on the road… and his guests arrive at six.
b1 one So, he calls Bisi, who cleans the house for him. He needs four things. Money, for groceries. Airtime. Rice, for the guests. And her invoice, so he can pay her.
c1 one Bisi can help. But his account number is in one chat. His address is in another. And his email… who knows?
c2 one What if everything about Ade… lived under one name?
c3 one On Taskiem, that is called a Smarto.
s0 one Making one starts with one word. In her Taskiem chat, Bisi types slash… Smarto.
s1 one She taps New Smarto… and gives it his name.
s2 one Then, what she knows about him. His account.
s3 one His phone number.
s4 one His email.
s5 one And his address.
s6 one She taps Save Smarto… and here is Ade. Everything about him, on one card.
m0 one Now, look under the card. Pay. Airtime. Deliver. Invoice.
m1 one Ade needs money for groceries. So, Bisi taps Pay… and types only the amount.
m2 one Smarto brings the account.
m3 one She checks the name, enters her PIN… and it's sent.
r1 one His airtime has finished. She taps Airtime, and says how much.
r2 one Smarto picks his phone line.
d0 one And when she's in a hurry, she doesn't even need the card. She just says it.
d1 one Deliver two bags of rice… to Ade.
d2 one Smarto fills in the address.
d3 one She taps Send order… and it goes to her supplier.
i1 one And now, the house is clean. So the last thing… is her invoice.
i2 one Smarto finds his email.
i3 one Bisi says yes… and it's sent.
e1 one Six o'clock. The guests are in. And Bisi never went looking for anything.
e3 one Make it once, with slash Smarto. After that… just use the name.
z0 one So, who will be your first Smarto?
z1 one Start with Taskiem.
f1 two This is Ade's Smarto. One account. One phone. One email. One address. So when Bisi says Ade… Taskiem always knows what to use.
f2 two But business is good. Ade opens a second guest house, in Oshodi. It has its own account. Its own phone line. Its own email. And of course, its own address.
f3 two He is still the same Ade. So Bisi adds them to the same Smarto.
g1 two She types slash Smarto… add… Ade.
g2 two She picks Account… and puts in the new one.
g3 two Or, she types it all in one line. The new phone number.
g4 two The new email.
g5 two And the new address.
g6 two Now, look at his card. Two of everything… and still, one name.
f4 two So when she says, send it to Ade… which one?
q1 two Smarto does not guess. It asks her.
q2 two And she answers, with one word.
q3 two Airtime? It asks which line.
q4 two A delivery? It asks which address.
q5 two An invoice? It asks which email.
w1 two But sometimes, Bisi already knows which one. So she says it, right after the name.
w2 two This time, there is no question. Smarto just gets it ready.
w3 two It's the same with airtime.
w4 two With a delivery.
w5 two And with an invoice.
w6 two And remember… nothing goes out until Bisi says yes.
g7 two So. When it's clear, Smarto acts. When it's not clear… Smarto asks.
z2 two Now, type slash Smarto… and make your first one.
z3 two Start with Taskiem.
""".strip().split("\n")
heard = json.loads((HERE / "audio/words.json").read_text())
V, pos = {}, {"one": 0, "two": 0}
for line in SAID:
    pid, take, *ws = line.split()
    h, q = heard[take]["words"], heard[take]["quiet"]
    i = pos[take]
    got = h[i:i + len(ws)]
    assert [x[0] for x in got] == ws, (pid, ws, [x[0] for x in got])
    pos[take] += len(ws)
    before = [b for a, b in q if abs(b - got[0][1]) < .45]
    after = [a for a, b in q if abs(a - got[-1][2]) < .45]
    a = min(before, key=lambda b: abs(b - got[0][1])) - .06 if before else max(0, got[0][1] - .04)
    b = min(after, key=lambda x: abs(x - got[-1][2])) + .14 if after else got[-1][2] + .06
    V[pid] = {"take": take, "in": round(max(a, 0), 3), "out": round(b, 3), "dur": round((b - a) / SPEED, 3),
              "words": [[re.sub(r"\W", "", w).lower(), round(max(0, s - a) / SPEED, 3)] for w, s, _ in got]}


class Scene:
    """A stretch of the film with a time of its own (self.t)."""
    all = []

    def __init__(self, sid, kind, **k):
        self.d = dict(id=sid, kind=kind, heads=[], voice=[], sfx=[], at=[], cam=[], focus=[], marks=[], taps=[], phoneIn=.1, **k)
        self.t = 0.0
        Scene.all.append(self)

    # ---- the voice
    def say(self, pid, at=None):
        at = self.t if at is None else at
        self.d["voice"].append([pid, round(at, 3)])
        return self

    def when(self, pid, word=None, n=0):
        """When a word of a phrase said in this scene is heard (its end, with no word)."""
        at = next(a for p, a in self.d["voice"] if p == pid)
        if word is None:
            return at + V[pid]["dur"]
        return at + [s for w, s in V[pid]["words"] if w == word][n]

    def until(self, t):
        self.hold(t - self.t)
        return self

    def head(self, *lines, **k):
        if self.d["heads"]:
            self.d["heads"][-1].setdefault("b", round(self.t, 3))
        self.d["heads"].append(dict(a=round(self.t, 3), lines=list(lines), **k))
        return self

    def sound(self, name, level=1.0, at=None):
        self.d["sfx"].append([round(self.t if at is None else at, 3), name, level])
        return self

    def hold(self, s):
        self.t += max(0, s)
        return self

    def end(self, tail=0.0):
        self.t += tail
        self.d["dur"] = round(round(self.t * FPS) / FPS, 4)
        for h in self.d["heads"]:
            h.setdefault("b", round(self.d["dur"] - .35, 3))
        return self


class Phone(Scene):
    """The app, played from its footage. Cues are the film test's own."""
    # pixels to a point, the point (x, y) that stands at cy, and the turn (degrees): "low" for typing, "high" for reading
    CAM = dict(far=(1.62, 195, 452, 1235, 7, -24), whole=(1.62, 195, 452, 1235, 4, -9), low=(2.2, 195, 530, 1212, 3, 4), high=(2.2, 195, 290, 1060, 3, -4), mid=(2.2, 195, 440, 1140, 3, -4))

    def __init__(self, sid, clip, step=None, have=None, **k):
        super().__init__(sid, "phone", step=step, have=have or {}, foot=[], fly=[], press=[], **k)
        m = json.loads((FILMS / f"card-{clip}" / "cues.json").read_text())
        self.clip, self.cues, self.last, self.n = clip, m["cues"], m["frames"] - 1, {}
        self.f = None

    def cue(self, name, n=0):
        return [c["t"] for c in self.cues if c["kind"] == "say" and c["text"] == name][n]

    def cut(self, f):
        """Goes to a time of the footage; what was marked there ends."""
        self.f = f
        for m in self.d["marks"]:
            m["b"] = round(min(m["b"], self.t), 3)
        late = [f for f in self.d["focus"] if f[0] >= self.t - .4]
        if late:
            self.d["focus"] = [f for f in self.d["focus"] if f[0] < self.t - .4] + [[round(self.t - .02, 3), *late[-1][1:3], 0]]
        return self

    def play(self, to):
        """Plays the footage to a time of it, at its own speed."""
        d = to - self.f
        assert d >= -1e-6, (self.clip, self.f, to)
        if d <= 0:
            return self
        self.d["foot"].append(dict(a=round(self.t, 4), b=round(self.t + d, 4), clip=self.clip, f0=round(self.f * FPS), last=self.last, hold=0))
        for c in self.cues:
            if self.f - 1e-6 <= c["t"] < to:
                at = self.t + c["t"] - self.f
                if c["kind"] == "tap":
                    self.d["taps"].append(dict(t=round(at + .1, 3), x=c["x"], y=c["y"]))
                    self.sound("tap", .7, at + .1)
                elif c["kind"] == "key":
                    self.sound("key", .5, at)
        self.t += d
        self.f = to
        return self

    def hold(self, s):
        if s > 0:
            self.d["foot"].append(dict(a=round(self.t, 4), b=round(self.t + s, 4), clip=self.clip, f0=round(self.f * FPS) - 1, last=self.last, hold=1))
            self.t += s
        return self

    def cam(self, name, dy=0, dur=1.5, at=None, **k):
        """One slow move, then rest: the picture only drifts a little nearer."""
        at = self.t if at is None else at
        z, x, y, cy, rx, ry = self.CAM[name]
        y = k.get("y", y) + dy
        c = self.d["cam"]
        if not c:
            c.append([round(at, 3), z, x, y, cy, rx, ry])
            return self
        t0, p = c[-1][0], c[-1][1:]
        at = max(at, t0 + .05)
        rest = [p[0] * (1 + min(.03, .005 * (at - t0))), *p[1:]]
        c += [[round(at, 3), *[round(v, 3) for v in rest]], [round(at + dur, 3), z, x, y, cy, rx, ry]]
        return self

    def spot(self, name, n=0):
        ts = sorted({c["t"] for c in self.cues if c["kind"] == "spot" and c["name"] == name})
        return [c for c in self.cues if c["kind"] == "spot" and c["name"] == name and c["t"] == ts[n]]

    def loop(self, x, y, w, h, secs, at=None, style="loop"):
        """The pen round words of the screen (points)."""
        a = self.t if at is None else at
        self.d["marks"].append(dict(a=round(a, 3), b=round(a + secs, 3), x=round(x, 1), y=round(y, 1), w=round(w, 1), h=round(h, 1), style=style))
        return self

    def mark(self, name, n=0, secs=3.0, delay=.35, focus=True, left=0, right=0, style="loop"):
        """The pen round what the film test marked, the rest of the screen softer."""
        r = self.spot(name, n)
        a = self.t + delay
        for i, c in enumerate(r):
            self.loop(c["x"] - left, c["y"], c["w"] + left + right, c["h"], secs - .3 * i, a + .3 * i, style)
        if focus:
            y0, y1 = min(c["y"] for c in r) - 60, max(c["y"] + c["h"] for c in r) + (120 if name == "which" else 40)
            self.d["focus"] += [[round(a - .1, 3), y0, y1, 0], [round(a + .5, 3), y0, y1, .8], [round(a + secs - .5, 3), y0, y1, .8], [round(a + secs, 3), y0, y1, 0]]
        return self

    def fly(self, kind, two=0, name="got", n=0, dur=1.05, left=0):
        """The part Smarto uses: its tile leaves the card and lands in the words."""
        c = self.spot(name, n)[0]
        self.d["fly"].append(dict(k=kind, two=two, t=round(self.t, 3), dur=dur, x=round(c["x"] - left / 2 + c["w"] / 2, 1), y=round(c["y"] + c["h"] / 2, 1)))
        self.sound("whoosh", .5).sound("pop", .7, self.t + dur)
        return self

    def known(self, kind, x, y, two=0, dur=1.0):
        """Something she put in: a tile rises out of the screen and joins the card."""
        self.d["fly"].append(dict(k=kind, two=two, t=round(self.t, 3), dur=dur, x=x, y=y, up=1))
        self.d["have2" if two else "have"][kind] = round(self.t + dur, 3)
        self.sound("whoosh", .45).sound("pop", .7, self.t + dur)
        return self

    def end(self, tail=0.0):
        self.hold(tail)
        c = self.d["cam"][-1]
        self.d["cam"].append([round(max(self.t, c[0] + .1), 3), round(c[1] * (1 + min(.03, .005 * (self.t - c[0]))), 3), *c[2:]])
        return super().end()


NONE, ALL = dict.fromkeys(KINDS, 1e6), dict.fromkeys(KINDS, -9)

# ==== PART ONE: One name ====
s = Scene("road", "road").hold(.7).say("a1")
s.d["at"] = [s.when("a1", "ade"), s.when("a1", "today"), s.when("a1", "guests")]
s.t = .3
s.head("Saturday *afternoon*").until(s.when("a1", "ade") - .1).head("Ade runs a small", "*guest house*").until(s.when("a1", "today") - .2).head("Today, he is", "*stuck on the road*").until(s.when("a1", "guests") - .5).head("And his guests arrive", "at *six*").until(s.when("a1") + .5).end(.4)

s = Scene("needs", "needs").hold(.4).say("b1")
s.head("So, he calls *Bisi*").until(s.when("b1", "he", 1) - .1).head("He needs", "*four things*")
s.d["at"] = [round(s.when("b1", w) - .15, 3) for w in ("money", "airtime", "rice", "invoice")]
for a in s.d["at"]:
    s.sound("pop", .8, a + .12)
s.until(s.when("b1") + .5).end(.4)

s = Scene("scatter", "scatter").hold(.3).say("c1")
s.d["at"] = [round(s.when("c1", w) - .25, 3) for w in ("account", "address", "email")]
for a in s.d["at"]:
    s.sound("card", .45, a + .1)
s.head("Everything about him is", "in *different chats*").until(s.when("c1") + .35).say("c2")
s.d["lose"] = round(s.when("c2", "everything") - .1, 3)
s.sound("whoosh", .7, s.d["lose"] + .5).head("What if it all lived", "under *one name?*").until(s.when("c2") + .5).end(.3)

s = Scene("reveal", "reveal").hold(.3).say("c3")
s.d["at"] = [round(s.when("c3", "smarto") - .1, 3)]
s.head("On Taskiem,", "that is called a").sound("chime", .8, s.d["at"][0])
for i in range(4):
    s.sound("pop", .5, s.d["at"][0] + 1.1 + i * .16)
s.until(s.when("c3") + 2.6).end(.4)

# ---- 1 make it
s = Phone("make", "make", [1, "Make it"], dict(NONE))
s.cut(s.cue("open") - .3).cam("far", dur=0).cam("whole", dur=1.6).head("Making one starts", "with *one word*").hold(.5).say("s0")
s.until(s.when("s0", "in") - .1).cam("low", dur=1.7).play(s.cue("type") - .1).head("/smarto", k="Type")
s.until(s.when("s0", "slash") - .3).play(s.cue("new") - .5).until(s.when("s0") + .35)
s.say("s1", s.t + .1).head("New Smarto", k="Tap").mark("new", 0, 1.5, .2, focus=False, right=8).play(s.cue("new") - .3).until(s.when("s1", "new") + .1).play(s.cue("sheet"))
s.cam("mid", y=470).head("Give it", "*his name*").play(s.cue("account") - .5).until(s.when("s1") + .4)
s.say("s2", s.t).head("What she knows", "*about him*").until(s.when("s2", "his") - .3).head("His *account*").play(s.cue("account") + .9).cam("mid", y=520).cut(s.cue("bank") - .6).play(s.cue("bank") + .8).cut(s.cue("account-done") - 1.5).play(s.cue("account-in") + .1).known("account", 106, 467).cam("mid", y=470).play(s.cue("phone") - .2)
for pid, k, x, y, skip in (("s3", "phone", 284, 459, 0), ("s4", "email", 106, 567, 0), ("s5", "address", 284, 567, 0)):
    s.say(pid, s.t + .15).head({"phone": "His *phone number*", "email": "His *email*", "address": "And his *address*"}[k]).play(s.cue(k) + .7).cam("low", y=560, dur=1.0).cut(s.cue(k + "-done") - 1.6).play(s.cue(k + "-in") + .1).known(k, x, y).cam("mid", y=470, dur=1.2)
    s.play(s.cue({"phone": "email", "email": "address", "address": "save"}[k]) - .4)
s.say("s6", s.t + .1).head("Save Smarto", k="Tap").cam("low", y=590, dur=1.0).until(s.when("s6", "save") - .1).play(s.cue("card")).sound("chime", .8)
s.cam("mid", y=370, dur=1.4).head("Everything about him,", "on *one card*").play(s.cue("card") + 1.4).until(s.when("s6") + .4)
s.say("m0", s.t).head("Now, look", "*under the card*").until(s.when("m0", "pay") - .1)
p, q = s.spot("buttons")[0], s.spot("buttons2")[0]
x0, x3 = p["x"] + p["w"] / 2, q["x"] + q["w"] / 2
for i, (w, wide) in enumerate((("pay", 58), ("airtime", 68), ("deliver", 68), ("invoice", 68))):
    s.loop(x0 + (x3 - x0) * i / 3 - wide / 2, p["y"] - 26, wide, 46, 1.0 if i < 3 else 1.3, s.when("m0", w) - .1).sound("pop", .5, s.when("m0", w))
s.head("Pay. Airtime.", "Deliver. *Invoice.*").until(s.when("m0") + .8).end(.4)

# ---- 2 use it
USE = [2, "Use it"]


def lit(s, k, two=0):
    s.d["lit"] = dict(k=k, two=two, a=round(s.t, 3))


s = Phone("money", "money", USE, ALL)
s.cut(s.cue("press") - .6).cam("whole", dur=0).cam("mid", y=430, dur=1.6).head("Money for *groceries?*").hold(.4).say("m1").until(s.when("m1", "so") - .1).head("Pay", k="Tap")
s.until(s.when("m1", "pay") - .3).play(s.cue("started") + .1).cam("low", dur=1.0).head("Only *the amount*", k="Type").until(s.when("m1", "types") - .3).play(s.cue("answer")).until(s.when("m1") + .1)
lit(s, "account")
s.cam("mid", y=520, dur=1.2).head("Smarto brings", "*the account*").say("m2", s.t + .3).hold(.35).fly("account").hold(.9).mark("got", 0, 2.2, .15, left=24).play(s.cue("check") - .1).until(s.when("m2") + .9)
s.play(s.cue("page")).cam("high", y=330, dur=1.0).head("Check the name,", "then *your PIN*").say("m3", s.t + .2).play(s.cue("pay")).until(s.when("m3", "enters") - .5)
s.cam("mid", y=500, dur=1.1).play(s.cue("receipt")).cam("high", y=300, dur=1.2).head("And it’s *sent*").sound("chime").until(s.when("m3")).play(s.last / FPS - .6)
s.end(.4)

s = Phone("airtime", "airtime", USE, ALL)
s.cut(s.cue("press") - .5).cam("whole", dur=0).cam("mid", y=430, dur=1.5).head("Airtime *finished?*").hold(.3).say("r1").until(s.when("r1", "she") - .1).head("Airtime", k="Tap").until(s.when("r1", "airtime", 1) - .3).play(s.cue("started") + .1).cam("low", dur=1.0).head("*How much*", k="Type").play(s.cue("answer")).until(s.when("r1") + .1)
lit(s, "phone")
s.cam("mid", y=530, dur=1.2).head("Smarto picks", "*his phone line*").say("r2", s.t + .3).hold(.35).fly("phone").hold(.9).mark("got", 0, 2.0, .15).play(s.cue("check") - .2).until(s.when("r2") + .7)
s.play(s.cue("check") + .3).cam("mid", y=500, dur=1.0).cut(s.cue("pin") - .3).head("Check, then *your PIN*").play(s.cue("receipt")).cam("high", y=300).head("Airtime, *done*").sound("chime").play(s.cue("receipt") + 1.9)
s.end(.4)

s = Phone("rice", "rice", USE, ALL)
s.cut(s.cue("open") - .3).cam("whole", dur=0).cam("low", dur=1.6).head("In a hurry?", "*Just say it*").hold(.2).say("d0").until(s.when("d0") - .9).play(s.cue("type")).head("deliver 2 bags of", "rice to *@ade*", k="Type").until(s.when("d0") + .1).say("d1", s.t + .2).play(s.cue("answer"))
lit(s, "address")
s.cam("high", dur=1.3).head("Smarto fills in", "*the address*").say("d2", max(s.t + .3, s.when("d1") + .2)).hold(.5).fly("address").hold(.9).mark("got", 0, 2.2, .15, left=17).play(s.cue("yes") - .1).until(s.when("d2") + .7)
s.head("Send order", k="Tap").say("d3").until(s.when("d3", "send") + .1).play(s.cue("yes-done")).head("And it goes to", "*her supplier*").sound("chime", .8).mark("sent", 0, 2.4, focus=False, right=68).play(s.cue("yes-done") + 1.5).until(s.when("d3") + .7)
s.end(.4)

s = Phone("invoice", "invoice", USE, ALL)
s.cut(s.cue("open") - .3).cam("whole", dur=0).cam("low", dur=1.6).head("And *her invoice*").hold(.3).say("i1").until(s.when("i1", "so") - .2).head("Invoice *@ade* 50k for", "cleaning services…", k="Type").play(s.cue("send")).until(s.when("i1") + .1).play(s.cue("answer"))
lit(s, "email")
s.cam("high", dur=1.3).head("Smarto finds", "*his email*").say("i2", s.t + .3).hold(.35).fly("email").hold(.9).mark("got", 0, 2.1, .15).play(s.cue("yes") - .1).until(s.when("i2") + .8)
s.head("Yes, run it", k="Tap").say("i3").until(s.when("i3", "yes") - .2).play(s.cue("yes-done")).head("And it’s *sent*").sound("chime", .8).mark("sent", 0, 2.0, focus=False, right=34).play(s.cue("yes-done") + 1.4).until(s.when("i3") + .7)
s.end(.4)

s = Scene("dusk", "dusk").hold(.6).say("e1")
s.head("Six o’clock.", "*The guests are in.*").until(s.when("e1", "and") - .1).head("Bisi never went", "*looking for anything*")
s.d["at"] = [round(s.t, 3)]
for i in range(4):
    s.sound("pop", .5, s.t + .3 + i * .3)
s.until(s.when("e1") + 1.6).end(.4)


def recap(sid, pid, top, cards, gap=.55, stay=2.4):
    s = Scene(sid, "recap", cards=[dict(a=a, p=p, t=round(.9 + i * gap, 3)) for i, (a, p) in enumerate(cards)])
    for c in s.d["cards"]:
        s.sound("card", .3, c["t"] + .05)
    s.hold(.2).head(*top).say(pid, .5).until(max(s.when(pid), .9 + len(cards) * gap) + stay).end(.4)
    return s


recap("recap1", "e3", ["Make it once.", "Then *use the name*"], [
    ("Make it", "<u>/smarto</u>"), ("Send money", "send 20k to <u>@ade</u> for groceries"), ("Buy airtime", "recharge <u>@ade</u> N500 airtime"),
    ("Send goods", "deliver 2 bags of rice to <u>@ade</u>"), ("Send an invoice", "invoice <u>@ade</u> 50k for cleaning")])


def ending(sid, ask, pid, lines):
    s = Scene(sid, "end", lines=lines).hold(.6)
    s.sound("chime", .7, .3).say(ask).until(s.when(ask) + .3)
    s.d["at"] = [.6, round(s.t, 3)]
    s.say(pid).until(s.when(pid) + 2.4).end(.4)


ending("end1", "z0", "z1", ["Who will be", "your first Smarto?"])

# ==== PART TWO: When there are two ====
s = Scene("remember", "remember").hold(.5).say("f1")
s.d["at"] = [round(s.when("f1", w) - .15, 3) for w in ("account", "phone", "email", "address")]
for a in s.d["at"]:
    s.sound("pop", .6, a + .1)
s.head("This is", "*Ade’s Smarto*").until(s.when("f1", "account") - .3).head("*One* of each").until(s.when("f1", "so") - .1).head("So it always knows", "*what to use*").until(s.when("f1") + .4).end(.4)

s = Scene("houses", "houses").hold(.4).say("f2")
s.d["at"] = [round(s.when("f2", "second") - .3, 3)] + [round(s.when("f2", w) - .2, 3) for w in ("account", "phone", "email", "address")]
for a in s.d["at"][1:]:
    s.sound("pop", .6, a + .1)
s.head("Business is *good*").until(s.when("f2", "ade") - .1).head("A *second* guest house,", "in Oshodi").until(s.when("f2", "it") - .1).head("With *its own*", "everything").until(s.when("f2") + .4).say("f3")
s.head("Still *the same Ade*").until(s.when("f3", "so") - .1).head("So, *the same Smarto*").until(s.when("f3") + .4).end(.4)

s = Phone("add", "add", [3, "Add another"], ALL, have2=dict(NONE))
s.cut(s.cue("open") - .3).cam("far", dur=0).cam("low", dur=1.8).head("/smarto add *ade*", k="Type").hold(.4).say("g1").play(s.cue("type")).until(s.when("g1", "slash") - .2).play(s.cue("answer")).until(s.when("g1") + .2)
s.cam("mid", y=520, dur=1.2).head("Account", k="Tap").say("g2", s.t + .1).until(s.when("g2", "account") - .1).play(s.cue("account") + .9).head("Put in", "*the new one*").cam("low", y=560, dur=1.1).cut(s.cue("account-add") - 1.9).play(s.cue("account-in") + .1).known("account", 195, 560, 1).cam("mid", y=430, dur=1.2).play(s.cue("account-in") + 1.2).until(s.when("g2") + .3)
for i, (pid, k, h) in enumerate((("g3", "phone", ["/smarto add ade", "*09051238890*"]), ("g4", "email", ["/smarto add ade", "*bookings@adelodge…*"]), ("g5", "address", ["/smarto add ade", "*3 Market Road, Oshodi*"]))):
    if i:
        s.cut(s.cue("send", i + 1) - 1.1)
    else:
        s.cut(s.cue("type", 1) - .1)
    s.cam("low", dur=1.0).head(*h, k="Or, in one line" if not i else "Type").say(pid, s.t + .2)
    if not i:
        s.play(s.cue("type", 1)).until(s.when("g3", "the") - .9)
    s.play(s.cue("answer", i + 1) + .3).cam("low", y=560, dur=1.0).cut(s.cue("save", i) - .4).until(s.when(pid)).play(s.cue("saved", i)).mark("saved", i, 1.1, .05, focus=False).known(k, 120, 660, 1, .9).play(s.cue("saved", i) + (.75 if i < 2 else 1.1))
s.cut(s.cue("send", 4) - .9).cam("low", dur=.8).head("Now, *look at his card*").say("g6", s.t + .2).play(s.cue("answer", 4)).cam("mid", y=500, dur=1.3).sound("recv", .7).until(s.when("g6", "two") - .1).head("*Two* of everything.", "Still *one name*").until(s.when("g6") + .9).end(.4)

s = Scene("which", "which").hold(.4).say("f4")
s.head("“Send it to *Ade*”").until(s.when("f4", "which") - .1).head("*Which one?*").sound("recv", .7)
s.d["at"] = [round(s.t, 3)]
s.until(s.when("f4") + .9).end(.4)

# ---- 4 it asks which
ASK = [4, "It asks which"]


def pair(s, k):
    s.d["pair"] = dict(k=k, a=round(s.t, 3))


s = Phone("ask-money", "ask-money", ASK, ALL, have2=ALL)
s.cut(s.cue("type") + .7).cam("whole", dur=0).cam("low", dur=1.5).head("send 20k to *@ade*", "for groceries", k="Type").hold(.2).play(s.cue("answer"))
pair(s, "account")
s.cam("high", dur=1.2).head("Smarto does *not guess*").say("q1", s.t + .3).sound("recv", .8).until(s.when("q1", "it") - .1).head("It *asks her*").mark("which", 0, 2.0, 0).play(s.cue("open", 1) - .1).until(s.when("q1") + .9)
s.head("One word: *opay*", k="Answer").say("q2", s.t + .1).cam("low", dur=1.1).play(s.cue("answer", 1))
lit(s, "account", 1)
s.cam("mid", y=500, dur=1.2).hold(.2).fly("account", 1).hold(.9).mark("got", 0, 2.0, .15, left=29).play(s.last / FPS).until(max(s.t + .8, s.when("q2") + .3))
s.end(.4)

for clip, kind, pid, q, w, word, left in (("airtime", "phone", "q3", "Airtime?", "Which *line?*", "glo", 0), ("rice", "address", "q4", "A delivery?", "Which *address?*", "oshodi", 17), ("invoice", "email", "q5", "An invoice?", "Which *email?*", "bookings", 0)):
    s = Phone("ask-" + clip, "ask-" + clip, ASK, ALL, have2=ALL)
    s.cut(s.cue("send") - 1.3).cam("low", dur=0).cam("low", y=520, dur=.6).head(q).say(pid, .3).play(s.cue("answer"))
    pair(s, kind)
    s.cam("high", dur=1.1).head(q, w).sound("recv", .8).mark("which", 0, 1.9, .2, focus=False).play(s.cue("open", 1) - .1).until(max(s.when(pid) + .2, s.t + .2))
    s.cam("low", dur=1.0).head(f"*{word}*", k="Answer").play(s.cue("answer", 1))
    lit(s, kind, 1)
    s.cam("mid", y=dict(airtime=500, rice=430, invoice=430)[clip], dur=1.1).hold(.2).fly(kind, 1).hold(.9).mark("got", 0, 1.5, .15, left=left).play(s.last / FPS - .4).hold(.25)
    s.end(.4)

# ---- 5 or say which one
SAY = [5, "Or say which"]
s = Phone("say-money", "say-money", SAY, ALL, have2=ALL)
s.cut(s.cue("open") - .3).cam("whole", dur=0).cam("low", dur=1.6).head("Already know", "*which one?*").hold(.3).say("w1").until(s.when("w1", "so") - .2).head("send 20k to @ade *opay*", "for groceries", k="Say it after the name").play(s.cue("send")).until(s.when("w1") + .1).play(s.cue("answer"))
lit(s, "account", 1)
s.cam("high", dur=1.3).head("No question.", "*It’s ready*").say("w2", s.t + .2).sound("recv", .7).hold(.3).fly("account", 1).mark("typed", 0, 3.0, .1, focus=False, style="line").hold(.9).mark("got", 0, 2.2, .15, left=29, focus=False).play(s.last / FPS - .8).until(s.when("w2") + .6)
s.end(.4)

for clip, kind, pid, h, left in (("airtime", "phone", "w3", ["recharge @ade *glo*", "N500 airtime"], 0), ("rice", "address", "w4", ["deliver 2 bags of rice", "to @ade *oshodi*"], 17)):
    s = Phone("say-" + clip, "say-" + clip, SAY, ALL, have2=ALL)
    s.cut(s.cue("pick") + .1).cam("low", dur=0).cam("low", y=520, dur=.6).head(*h, k="Type").say(pid, .4).play(s.cue("answer"))
    lit(s, kind, 1)
    s.cam("high", dur=1.1).sound("recv", .7).hold(.3).fly(kind, 1).mark("typed", 0, 2.9, .1, focus=False, style="line").hold(.9).mark("got", 0, 2.2, .15, left=left, focus=False).play(s.last / FPS).hold(.9)
    s.end(.4)

s = Phone("say-invoice", "say-invoice", SAY, ALL, have2=ALL)
s.cut(s.cue("pick") + .1).cam("low", dur=0).cam("low", y=520, dur=.6).head("send a 50k invoice to", "@ade *bookings* for…", k="Type").say("w5", .4).play(s.cue("answer"))
lit(s, "email", 1)
s.cam("high", dur=1.1).sound("recv", .7).hold(.3).fly("email", 1).mark("typed", 0, 2.6, .1, focus=False, style="line").hold(.9).mark("got", 0, 1.9, .15, focus=False).play(s.cue("yes") - .2).hold(.5)
s.head("Nothing goes out until", "she says *yes*").say("w6").until(s.when("w6", "yes") - .4).play(s.cue("yes-done")).sound("chime", .8).mark("sent", 0, 2.4, focus=False, right=34).play(s.last / FPS).until(s.when("w6") + 1.0)
s.end(.4)

recap("recap2", "g7", ["Clear? Smarto *acts*.", "Not clear? It *asks*."], [
    ("Add another", "/smarto <u>add ade</u>"), ("Which account", "send 20k to @ade <u>opay</u>"), ("Which line", "recharge @ade <u>glo</u> N500 airtime"),
    ("Which address", "deliver 2 bags of rice to @ade <u>oshodi</u>"), ("Which email", "invoice @ade <u>bookings</u> 50k for cleaning")])
ending("end2", "z2", "z3", ["Type <b>/smarto</b>", "Make your first one"])

# ==== the films made of them ====
ONE = "road needs scatter reveal make money airtime rice invoice dusk recap1".split()
TWO = "remember houses add which ask-money ask-airtime ask-rice ask-invoice say-money say-airtime say-rice say-invoice recap2".split()
CUTS = {"smarto-full": ONE + TWO[1:] + ["end2"], "smarto-1-one-name": ONE + ["end1"], "smarto-2-when-there-are-two": TWO + ["end2"],
        "clip-make-one": ["reveal", "make", "end1"], "clip-money": ["money", "end1"], "clip-airtime": ["airtime", "end1"], "clip-rice": ["rice", "end1"], "clip-invoice": ["invoice", "end1"], "clip-it-asks": ["which", "ask-money", "say-money", "end2"]}

if __name__ == "__main__":
    scenes = [s.d for s in Scene.all]
    for d in scenes:
        if "lit" in d:
            d["lit"]["b"] = d["dur"]
    dur = {s["id"]: s["dur"] for s in scenes}
    (HERE / "timeline.json").write_text(json.dumps(dict(fps=FPS, speed=SPEED, voice=V, scenes=scenes, cuts=CUTS), indent=1, ensure_ascii=False))
    print(" ".join(f"{k}:{v:.1f}" for k, v in dur.items()))
    for k, v in CUTS.items():
        print(f"{k:30} {sum(dur[x] for x in v):6.1f} s")
