#!/usr/bin/env python3
"""The film's one timeline: writes timeline.json, which the picture (ad.html,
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
c2 one What if all she had to remember… was his name?
c3 one On Taskiem, that is called a Smarto.
s1 one Let's make one. Bisi starts with his account. She types save, then the name she wants… and she taps Save.
s2 one Next, his phone number. Same name.
s3 one Then, his email.
s4 one And last, his address.
s5 one That's four details… and only one name to remember.
m0 one Now, let's use it.
m1 one Ade needs money for groceries. So, Bisi sends it… to his name.
m2 one Smarto brings the account.
m3 one She checks the name, enters her PIN…
m4 one and it's sent.
r1 one His airtime has finished. She asks for it the same way.
r2 one And Smarto picks his phone line.
d1 one The guests will be hungry. Two bags of rice, please.
d2 one Smarto fills in the address.
d3 one Bisi says yes… and the order goes to her supplier.
i1 one And now, the house is clean. So the last thing… is her invoice.
i2 one Smarto finds his email.
i3 one She says yes… and it's sent.
e1 one Six o'clock. The guests are in.
e2 one And Bisi never went looking for anything.
e3 one Save it once. After that… just use the name.
z1 one Start with Taskiem.
f1 two Bisi keeps everything about Ade under one name. His Smarto. There is one of each… so it always knows what to use.
f2 two But business is good. Ade opens a second guest house, in Oshodi. It has its own account. Its own phone line. Its own email. And of course, its own address.
f3 two Bisi saves them the same way. Under the same name.
f4 two Now, there are two of everything. So when she says, send it to Ade… which one?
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
g1 two So. When it's clear, Smarto acts. When it's not clear… Smarto asks.
z2 two Start with Taskiem.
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

    def __init__(self, sid, kind, sky, **k):
        self.d = dict(id=sid, kind=kind, sky=sky, heads=[], voice=[], sfx=[], at=[], cam=[], focus=[], marks=[], taps=[], phoneIn=.1, **k)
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
    CAM = dict(type=(2.22, 195, 500, 1395, 4, 3), type_low=(2.22, 195, 690, 1470, 4, 2), chat=(2.30, 186, 330, 1150, 4, -3), whole=(2.12, 195, 430, 1230, 4, -2),
               page=(2.26, 195, 420, 1230, 4, 3), pin=(2.16, 195, 380, 1210, 4, 0), done=(2.26, 195, 260, 1120, 4, -2))

    def __init__(self, sid, clip, sky, step, have, **k):
        super().__init__(sid, "phone", sky, step=step, have=have, foot=[], **k)
        m = json.loads((FILMS / f"story-{clip}" / "cues.json").read_text())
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

    def mark(self, name, n=0, secs=None, delay=.35, focus=True, left=0, right=0, also=None):
        """The highlighter over words of the screen (wider by left and right), the rest softer;
        first over the word she typed, when its place is given: also=(x, width)."""
        ts = sorted({c["t"] for c in self.cues if c["kind"] == "spot" and c["name"] == name})
        r = [c for c in self.cues if c["kind"] == "spot" and c["name"] == name and c["t"] == ts[n]]
        a = self.t + delay
        self.d["marks"] += [dict(a=round(a + .3 * i, 3), b=round(a + (secs or 4), 3), x=round(c["x"] - left, 1), w=round(c["w"] + left + right, 1), y=round(c["y"], 1), h=round(c["h"], 1)) for i, c in enumerate(r)]
        if also:
            self.d["marks"].insert(0, dict(a=round(a, 3), b=round(a + (secs or 4), 3), x=also[0], w=also[1], y=168.5, h=18))
            for m in self.d["marks"][1:]:
                m["a"] = round(m["a"] + 1.1, 3)
        if focus:
            y0, y1 = 135 if also else min(c["y"] for c in r) - 125, max(c["y"] + c["h"] for c in r) + (140 if name == "which" else 58)
            self.d["focus"] += [[round(a - .1, 3), y0, y1, 0], [round(a + .6, 3), y0, y1, .85], [round(a + (secs or 4) - .6, 3), y0, y1, .85], [round(a + (secs or 4), 3), y0, y1, 0]]
        return self

    def end(self, tail=0.0):
        self.hold(tail)
        c = self.d["cam"][-1]
        self.d["cam"].append([round(max(self.t, c[0] + .1), 3), round(c[1] * (1 + min(.03, .005 * (self.t - c[0]))), 3), *c[2:]])
        return super().end()


NONE, ALL = dict.fromkeys(KINDS, 1e6), dict.fromkeys(KINDS, -9)

# ==== PART ONE: Meet Smarto ====
s = Scene("road", "road", [.05, .10]).hold(.5).say("a1")
s.d["at"] = [s.when("a1"), s.when("a1", "stuck"), s.when("a1", "guests")]
s.t = s.when("a1", "ade") - .1
s.head("Ade runs a", "small *guest house*", y=262).until(s.when("a1", "today") - .3).head("Today, he is *stuck*", "on the road", y=262).until(s.when("a1") + .2)
s.end(.4)

s = Scene("needs", "needs", [.10, .12]).hold(.4).say("b1")
s.head("So he calls *Bisi*").until(s.when("b1", "he", 1) - .1).head("He needs *four things*", y=300)
s.d["at"] = [s.when("b1", w) - .15 for w in ("money", "airtime", "rice", "invoice")]
for a in s.d["at"]:
    s.sound("card", .5, a + .1)
s.until(s.when("b1") + .5).end(.4)

s = Scene("scatter", "scatter", [.12, .16]).hold(.3).say("c1")
s.d["at"] = [s.when("c1", w) - .2 for w in ("account", "address", "email")]
for a in s.d["at"]:
    s.sound("card", .45, a + .1)
s.head("But it is all", "in *different chats*", y=270).until(s.when("c1") + .3).say("c2")
s.d["lose"] = round(s.t + .1, 3)
s.d["name"] = round(s.when("c2", "name") - .1, 3)
s.head("What if she only had to", "remember *his name?*", y=760).until(s.when("c2") + .5).end(.4)

s = Scene("reveal", "reveal", [.10, .10]).hold(.4).say("c3")
s.d["at"] = [round(s.when("c3", "smarto") - .15, 3)]
s.head("On Taskiem,", "that is called a", y=330).sound("chime", .8, s.d["at"][0]).until(s.when("c3") + 2.0).end(.4)


def saving(sid, clip, sky, step, have, extra=None):
    return Phone(sid, clip, sky, step, have, **(extra or {}))


s = saving("save", "save", [.10, .18], [1, "Save it"], dict(NONE))
s.cut(s.cue("type") - .3).cam("type").head("Save what she knows", "under *one name*").hold(.5).say("s1")
s.until(s.when("s1", "types") - .5).play(s.cue("answer")).cam("chat", y=330).play(s.cue("save"))
s.until(s.when("s1", "taps") - .1).cam("type_low", y=560).play(s.cue("saved"))
s.d["have"]["account"] = round(s.t, 3)
s.sound("pop", .7).mark("saved", 0, 2.6).play(s.cue("item1")).until(s.when("s1") + .3).hold(.3)
for i, (pid, k) in enumerate((("s2", "phone"), ("s3", "email"), ("s4", "address")), 1):
    s.cut(s.cue("send", i) - 1.3).cam("type", dur=1.0)
    if i == 1:
        s.head("Next, his *phone*")
    else:
        s.head({2: "Then, his *email*", 3: "And his *address*"}[i])
    s.say(pid, s.t + .3).play(s.cue("send", i)).play(s.cue("answer", i)).cam("type_low", y=560, dur=1.2).play(s.cue("save", i)).play(s.cue("saved", i))
    s.d["have"][k] = round(s.t, 3)
    s.sound("pop", .7).mark("saved", i, 1.6, delay=.1, focus=False).play(s.cue("saved", i) + 1.0).until(s.when(pid) + .2)
s.head("Four details.", "*One name.*").say("s5", s.t + .3).until(s.when("s5") + .7).end(.4)

s = Phone("money", "money", [.18, .30], [2, "Use it"], ALL, lit=dict(k="account"))
s.cut(s.cue("type") - .2).cam("type").head("Money for groceries?", "Send it to *his name*").hold(.4).say("m0").say("m1", s.when("m0") + .25)
s.until(s.when("m1", "so") - 2.0).play(s.cue("send")).until(s.when("m1")).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).head("Smarto brings", "*the account*").say("m2", s.t + .5).mark("got", 0, 3.6, left=31).play(s.cue("check")).until(s.when("m2") + 1.7)
s.play(s.cue("page")).cam("page").head("Check the name,", "then *your PIN*").say("m3", s.t + .3).play(s.cue("pay")).until(s.when("m3", "enters") - .3)
s.cam("pin", dur=1.2).play(s.cue("receipt")).cam("done").head("And it’s *sent*").say("m4", s.t + .1).sound("chime").play(s.last / FPS).until(s.when("m4") + 1.3)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

s = Phone("airtime", "airtime", [.30, .42], [2, "Use it"], ALL, lit=dict(k="phone"))
s.cut(s.cue("type") - .2).cam("type").head("Airtime finished?", "Use *the same name*").hold(.3).say("r1").hold(.3).play(s.cue("send")).until(s.when("r1") + .1).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).head("Smarto picks", "*his phone line*").say("r2", s.t + .4).mark("got", 0, 3.4).play(s.cue("check")).until(s.when("r2") + 1.3)
s.play(s.cue("page")).cam("page", dur=1.0).head("Check, then *your PIN*").play(s.cue("page") + .8).cut(s.cue("pay") - .1).play(s.cue("pay") + .5).cam("pin", dur=1.0).cut(s.cue("pin") - .2).play(s.cue("receipt")).cam("done").head("Airtime, *done*").sound("chime").play(s.last / FPS).hold(.2)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

s = Phone("rice", "rice", [.42, .56], [2, "Use it"], ALL, lit=dict(k="address"))
s.cut(s.cue("type") - .2).cam("type").head("Rice for the guests?", "Deliver it to *his name*").hold(.3).say("d1").hold(.3).play(s.cue("send")).until(s.when("d1") + .1).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).head("Smarto fills in", "*the address*").say("d2", s.t + .4).mark("got", 0, 3.8).play(s.cue("yes")).until(s.when("d2") + 1.4)
s.head("She says yes,", "and *it’s ordered*").say("d3").until(s.when("d3", "yes") - .2).play(s.cue("yes-done")).cam("type_low", y=480).sound("chime", .8).mark("sent", 0, 3.4, focus=False, right=55).play(s.last / FPS).until(s.when("d3") + 1.0)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

s = Phone("invoice", "invoice", [.56, .74], [2, "Use it"], ALL, lit=dict(k="email"))
s.cut(s.cue("type") - .2).cam("type").head("And her invoice?", "Send it to *his name*").hold(.3).say("i1").hold(.2).play(s.cue("send")).until(s.when("i1") + .1).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).head("Smarto finds", "*his email*").say("i2", s.t + .4).mark("got", 0, 3.6).play(s.cue("yes")).until(s.when("i2") + 1.4)
s.head("She says yes,", "and *it’s sent*").say("i3").until(s.when("i3", "yes") - .2).play(s.cue("yes-done")).cam("type_low", y=430).sound("chime", .8).mark("sent", 0, 3.2, focus=False, right=31).play(s.last / FPS).until(s.when("i3") + 1.1)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

s = Scene("dusk", "dusk", [.97, 1]).hold(.6).say("e1")
s.head("Six o’clock.", "*The guests are in.*", y=225).until(s.when("e1") + .2).say("e2")
s.d["at"] = [0, round(s.t, 3)]
for i in range(4):
    s.sound("pop", .5, s.t + .5 + i * .4)
s.until(max(s.when("e2") + .7, s.t + 3.0)).end(.4)


def recap(sid, sky, pid, top, cards, voice_at=.5, gap=0.6, stay=2.2):
    s = Scene(sid, "recap", sky)
    y, out = 470, []
    for i, (a, p) in enumerate(cards):
        out.append(dict(a=a, p=p, t=round(.8 + i * gap, 3), y=y))
        s.sound("card", .3, .85 + i * gap)
        y += 202
    s.d["cards"] = out
    s.hold(.2).head(*top, y=215).say(pid, voice_at).until(max(s.when(pid), .8 + len(cards) * gap) + stay).end(.5)
    return s


recap("recap1", [.12, .2], "e3", ["Save it once.", "Then *use the name*"], [
    ("To save", "save ade: GTBank 0123455432"), ("To send money", "send 20k to <u>@ade</u> for groceries"), ("To buy airtime", "recharge <u>@ade</u> N500 airtime"),
    ("To send goods", "deliver 2 bags of rice to <u>@ade</u>"), ("To send an invoice", "send a 50k invoice to <u>@ade</u> for cleaning")])


def ending(sid, pid, line):
    s = Scene(sid, "end", [1, 1], line=line)
    s.d["at"] = [.6, 1.8]
    s.hold(1.9).sound("chime", .7, .3).say(pid).until(s.when(pid) + 2.4).end(.4)


ending("end1", "z1", "One name.<br><span style='color:#c8f169'>Everything ready.</span>")

# ==== PART TWO: When there are two ====
s = Scene("remember", "reveal", [.10, .12]).hold(.5).say("f1")
s.d["at"] = [round(s.when("f1", "bisi") - .1, 3)]
s.head("Everything about Ade,", "under *one name*", y=300).until(s.when("f1", "there") - .2).head("One of each. So it", "*always knows*", y=300).until(s.when("f1") + .3).end(.4)

s = Scene("houses", "houses", [.14, .2]).hold(.4).say("f2")
s.d["at"] = [0, round(s.when("f2", "second") - .3, 3)] + [round(s.when("f2", w) - .2, 3) for w in ("account", "phone", "email", "address")]
for a in s.d["at"][2:]:
    s.sound("card", .45, a + .1)
s.head("Then, Ade opens", "a *second* guest house", y=270).until(s.when("f2") + .4).end(.4)

s = Phone("second", "second", [.16, .22], [3, "Add another"], ALL, have2=dict(NONE))
s.cut(s.cue("send") - 1.9).cam("type").head("Save them the same way,", "under *the same name*").hold(.3).say("f3").play(s.cue("send") + .3).play(s.cue("answer")).cam("type_low", y=560, dur=1.2).play(s.cue("saved"))
s.d["have2"]["account"] = round(s.t, 3)
s.sound("pop", .7).mark("saved", 0, 1.6, delay=.1, focus=False).play(s.cue("saved") + 1.0)
for i, k in enumerate(KINDS[1:], 1):
    s.cut(s.cue("send", i) - .5).cam("type", dur=.8).play(s.cue("answer", i)).cam("type_low", y=560, dur=1.1).play(s.cue("save", i)).play(s.cue("saved", i))
    s.d["have2"][k] = round(s.t, 3)
    s.sound("pop", .7).mark("saved", i, 1.3, delay=.1, focus=False).play(s.cue("saved", i) + .85)
s.end(.4)

s = Scene("which", "which", [.2, .22]).hold(.4).say("f4")
s.head("Now there are", "*two of everything*", y=300).until(s.when("f4", "so") - .1).head("So… *which one?*", y=360, max=120).until(s.when("f4") + .5).end(.4)

ASK = [4, "It asks which"]


def ask(clip, sky, kind, pid, one, two, start=None):
    s = Phone("ask-" + clip, "ask-" + clip, sky, ASK, ALL, have2=ALL, lit=dict(k=kind))
    s.cut(s.cue("type") - .2 if start is None else s.cue("send") - start).cam("type").head(*one)
    return s


s = ask("money", [.20, .28], "account", "q1", ["Send it to Ade…"], None)
s.hold(.3).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).head("Smarto does not guess.", "*It asks*").say("q1", s.t + .4).sound("recv", .8).mark("which", 0, 3.6).play(s.cue("open", 1)).until(s.when("q1") + .9)
s.head("She answers", "with *one word*").say("q2", s.t + .2).cam("type").play(s.cue("answer", 1)).cam("type_low", y=480).mark("got", 0, 3.4, left=37).play(s.last / FPS).hold(1.6)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

for clip, sky, kind, pid, one, two in (("airtime", [.28, .38], "phone", "q3", "Airtime?", "Which *line?*"), ("rice", [.38, .48], "address", "q4", "A delivery?", "Which *address?*"),
                                       ("invoice", [.48, .58], "email", "q5", "An invoice?", "Which *email?*")):
    s = ask(clip, sky, kind, pid, [one], None, start=1.6)
    s.say(pid, .35).play(s.cue("answer"))
    s.d["lit"]["a"] = round(s.t, 3)
    s.cam("chat", y=290).head(one, two).sound("recv", .8).mark("which", 0, 2.4, focus=False).play(s.cue("open", 1)).until(max(s.when(pid) + .3, s.t + .5))
    s.cam("type", dur=1.2).play(s.cue("answer", 1)).cam("type_low", y=490, dur=1.2).mark("got", 0, 3.2).play(s.last / FPS).hold(.6)
    s.d["lit"]["b"] = round(s.t, 3)
    s.end(.5)

SAY = [5, "Or say which one"]
s = Phone("say-money", "say-money", [.40, .48], SAY, ALL, have2=ALL, lit=dict(k="account"))
s.cut(s.cue("type") - .2).cam("type").head("Already know which?", "Say it *after the name*").hold(.3).say("w1").until(s.when("w1", "so") - 2.6).play(s.cue("send")).until(s.when("w1")).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).head("No question.", "*It’s ready*").say("w2", s.t + .4).mark("got", 0, 4.4, left=37, also=(214.3, 34.7)).play(s.cue("check")).until(s.when("w2") + .6)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

for clip, sky, kind, pid, h in (("airtime", [.48, .56], "phone", "w3", ["The same", "with *airtime*"]), ("rice", [.56, .64], "address", "w4", ["With", "*a delivery*"])):
    s = Phone("say-" + clip, "say-" + clip, sky, SAY, ALL, have2=ALL, lit=dict(k=kind))
    s.cut(s.cue("send") - 2.2).cam("type").head(*h).say(pid, .4).play(s.cue("send") + .3).play(s.cue("answer"))
    s.d["lit"]["a"] = round(s.t, 3)
    s.cam("chat", y=290).sound("recv", .7).mark("got", 0, 3.6, also=dict(airtime=(199, 21), rice=(298.3, 47.4))[clip]).play(s.last / FPS).hold(2.0)
    s.d["lit"]["b"] = round(s.t, 3)
    s.end(.5)

s = Phone("say-invoice", "say-invoice", [.64, .76], SAY, ALL, have2=ALL, lit=dict(k="email"))
s.cut(s.cue("send") - 2.4).cam("type").head("And with", "*an invoice*").say("w5", .4).play(s.cue("send") + .3).play(s.cue("answer"))
s.d["lit"]["a"] = round(s.t, 3)
s.cam("chat", y=290).sound("recv", .7).mark("got", 0, 3.4, also=(281, 64.7)).play(s.cue("yes")).hold(1.4)
s.head("Nothing goes out until", "she says *yes*").say("w6").until(s.when("w6", "yes") - .3).play(s.cue("yes-done")).cam("type_low", y=430).sound("chime", .8).mark("sent", 0, 3.0, focus=False, right=31).play(s.last / FPS).until(s.when("w6") + 1.1)
s.d["lit"]["b"] = round(s.t, 3)
s.end(.5)

recap("recap2", [.12, .2], "g1", ["When it’s clear, it *acts*.", "When it’s not, it *asks*."], [
    ("Which account", "send 20k to @ade <u>opay</u> for groceries"), ("Which line", "recharge @ade <u>glo</u> N500 airtime"), ("Which address", "deliver 2 bags of rice to @ade <u>oshodi</u>"),
    ("Which email", "send a 50k invoice to @ade <u>bookings</u> …"), ("Not sure? Leave it out", "Smarto asks, and one word answers")])
ending("end2", "z2", "Clear? It acts.<br><span style='color:#c8f169'>Not clear? It asks.</span>")

# ==== the films made of them ====
ONE = "road needs scatter reveal save money airtime rice invoice dusk recap1".split()
TWO = "remember houses second which ask-money ask-airtime ask-rice ask-invoice say-money say-airtime say-rice say-invoice recap2".split()
CUTS = {"smarto-full": ONE + TWO[1:] + ["end2"], "smarto-1-meet-smarto": ONE + ["end1"], "smarto-2-when-there-are-two": TWO + ["end2"],
        "clip-money": ["money", "end1"], "clip-airtime": ["airtime", "end1"], "clip-rice": ["rice", "end1"], "clip-invoice": ["invoice", "end1"], "clip-it-asks": ["ask-money", "say-money", "end2"]}
COVERS = {"full": dict(top="One name.", low="Pay. Recharge.<br>Deliver. Invoice."), "part1": dict(top="Part 1", low="Meet Smarto"), "part2": dict(top="Part 2", low="When there<br>are two", two=1, night=1)}

if __name__ == "__main__":
    t0, scenes, was = 0.0, [], None
    for s in Scene.all:
        s.d["from"] = None if s.d["id"] == "remember" else was    # the sky it comes from, crossed over
        was = s.d["sky"][1]
        s.d["t0"] = round(t0, 3)                # so the sky's lights drift on from scene to scene
        t0 += s.d["dur"]
        if "lit" in s.d:
            s.d["lit"].setdefault("b", s.d["dur"])
        scenes.append(s.d)
    dur = {s["id"]: s["dur"] for s in scenes}
    (HERE / "timeline.json").write_text(json.dumps(dict(fps=FPS, speed=SPEED, voice=V, scenes=scenes, cuts=CUTS, covers=COVERS), indent=1, ensure_ascii=False))
    print(" ".join(f"{k}:{v:.1f}" for k, v in dur.items()))
    for k, v in CUTS.items():
        print(f"{k:30} {sum(dur[x] for x in v):6.1f} s")
