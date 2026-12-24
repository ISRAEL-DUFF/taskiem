"""Makes a photograph live (video/README.md, "Photographs that live").

From one still, its depth map and the face landmarks in it (prep.py), this
draws a moving shot with geometry alone, no generated frames:

  - the camera moves through the picture: near things pass faster than far
    ones, by the depth map;
  - people breathe, shift their heads (turning, not sliding: the middle of
    the face travels further than its edges), blink, smile, talk;
  - hands and things named in the shot move (a pen writes, a finger taps);
  - the air moves: dust in the light, steam, a bulb's flicker.

It cannot make someone walk or pick something up: what the still does not
hold is not invented. Every shot is a line in the film's shots.json.
"""
import json
import math
import sys
from pathlib import Path

import cv2
import numpy as np

FPS = 30
SIZES = {"16x9": (1920, 1080), "9x16": (1080, 1920), "1x1": (1080, 1080)}

R_UP = [33, 246, 161, 160, 159, 158, 157, 173, 133]
R_LO = [33, 7, 163, 144, 145, 153, 154, 155, 133]
L_UP = [362, 398, 384, 385, 386, 387, 388, 466, 263]
L_LO = [362, 382, 381, 380, 374, 373, 390, 249, 263]
R_BROW = [46, 53, 52, 65, 55]
L_BROW = [285, 295, 282, 283, 276]


def smooth(x):
    x = np.clip(x, 0, 1)
    return x * x * (3 - 2 * x)


def ease(t):
    return 0.5 - 0.5 * math.cos(math.pi * min(1, max(0, t)))


def wander(t, seed, rate=0.35):
    """A slow, never-repeating sway in about -1..1."""
    r = np.random.default_rng(seed)
    p = r.uniform(0, 2 * math.pi, 4)
    return sum(a * math.sin(2 * math.pi * rate * f * t + q) for a, f, q in zip((0.5, 0.3, 0.2, 0.12), (0.6, 1.0, 1.7, 2.9), p))


class Shot:
    def __init__(self, spec, folder, size):
        self.s = spec
        self.size = size
        self.W, self.H = SIZES[size]
        name = spec["still"]
        folder = Path(folder)
        # A still of another film's is named with its path from films/.
        at = folder / f"{name}.jpg" if "/" not in name else folder.parent.parent / f"{name}.jpg"
        name = at.stem
        self.img = cv2.imread(str(at))
        self.h, self.w = self.img.shape[:2]
        d = cv2.imread(str(folder / "depth" / f"{name}.png"), cv2.IMREAD_UNCHANGED).astype(np.float32) / 65535
        d = cv2.resize(d, (self.w // 4, self.h // 4), interpolation=cv2.INTER_CUBIC)
        # Even surfaces and crisp edges: shelves stay straight, and a near
        # thing moves whole. It is grown a little, so what must stretch at
        # its edge is the background beside it, never the thing itself.
        d = cv2.medianBlur(d, 5)
        for _ in range(3):
            d = cv2.bilateralFilter(d, 15, 0.10, 9)
        d = cv2.dilate(d, cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (9, 9)))
        self.depth = cv2.GaussianBlur(d, (0, 0), 0.8)
        faces = json.loads((folder / "faces.json").read_text()).get(name, [])
        self.faces = [Face(np.array(f, np.float32), spec, i, self) for i, f in enumerate(faces)]
        gx, gy = np.meshgrid(np.arange(self.W // 2, dtype=np.float32), np.arange(self.H // 2, dtype=np.float32))
        self.gu, self.gv = gx * 2 + 0.5, gy * 2 + 0.5
        r = np.random.default_rng(spec.get("seed", 1))
        self.motes = r.uniform(0, 1, (spec.get("dust", 0), 6))
        self.grain = r.normal(0, 1, (self.H // 2 + 64, self.W // 2 + 64)).astype(np.float32)
        self.light = cv2.GaussianBlur(cv2.resize(self.img, (self.w // 8, self.h // 8), interpolation=cv2.INTER_AREA).max(2).astype(np.float32) / 255, (0, 0), 6)

    # The camera: where each point of the frame falls in the still.
    def camera(self, t):
        s = self.s
        k = ease(t / s["dur"]) if s.get("ease", True) else t / s["dur"]
        c = s.get("cam", {})
        a, b = c.get("from", [1.05, 0, 0]), c.get("to", [1.12, 0, 0])
        zoom, tx, ty = (a[i] + (b[i] - a[i]) * k for i in range(3))
        hand = c.get("hand", 1.0)
        tx += 5.0 * hand * wander(t, 11, 0.22)
        ty += 3.5 * hand * wander(t, 12, 0.25)
        fx, fy = s.get("focus", {}).get(self.size, s.get("focus", {}).get("all", [0.5, 0.5]))
        if isinstance(fx, list):  # [[x, y], [x, y]]: the frame pans between them
            (fx, fy), (gx, gy) = fx, fy
            m = ease((t - s.get("pan", [0, 0])[0]) / s["pan"][1]) if "pan" in s else k
            fx, fy = fx + (gx - fx) * m, fy + (gy - fy) * m
        cover = max(self.W / self.w, self.H / self.h) * zoom
        vw, vh = self.W / cover, self.H / cover
        pad = 26
        cx = min(max(fx * self.w, vw / 2 + pad), self.w - vw / 2 - pad) if vw + 2 * pad < self.w else self.w / 2
        cy = min(max(fy * self.h, vh / 2 + pad), self.h - vh / 2 - pad) if vh + 2 * pad < self.h else self.h / 2
        ux, uy = (self.gu - self.W / 2) / cover, (self.gv - self.H / 2) / cover
        near = c.get("near", 0.55)  # the depth the camera holds still on
        push = c.get("push", 0.05) * (k - 0.5) * 2 * (1 if b[0] >= a[0] else -1)
        # Each ray looks from near to far for the first surface it meets, so
        # what is in front covers what is behind.
        zs = np.linspace(self.depth.max(), self.depth.min(), 15, dtype=np.float32)
        near, push, tx, ty, cx, cy = (np.float32(v) for v in (near, push, tx, ty, cx, cy))
        ux, uy = ux.astype(np.float32), uy.astype(np.float32)

        def at(z):
            q = z - near
            return cx + ux / (1 + push * q) - tx * q * 2, cy + uy / (1 + push * q) - ty * q * 2

        hit = np.full(ux.shape, zs[-1], np.float32)
        open_ = np.ones(ux.shape, bool)
        before = None
        for i, z in enumerate(zs):
            x, y = at(z)
            gap = cv2.remap(self.depth, x / 4, y / 4, cv2.INTER_LINEAR, borderMode=cv2.BORDER_REPLICATE) - z
            new = open_ & (gap >= 0)
            if before is None:
                hit[new] = z
            else:  # between the last look and this one
                k = gap[new] / np.maximum(gap[new] - before[new], 1e-6)
                hit[new] = z + (zs[i - 1] - z) * np.clip(k, 0, 1)
            open_ &= ~new
            before = gap
        px, py = at(hit)
        return px, py

    def frame(self, i):
        t = i / FPS
        img = self.img
        for f in self.faces:
            img = f.blink(img, t)
        px, py = self.camera(t)
        dx, dy = np.zeros_like(px), np.zeros_like(py)
        for f in self.faces:
            f.move(px, py, dx, dy, t)
        for g in self.s.get("moves", []):
            move(g, px, py, dx, dy, t)
        # Whatever moves near the still's edge comes to rest at it.
        edge = smooth(np.minimum(np.minimum(px, self.w - px), np.minimum(py, self.h - py)) / 60 + 0.4)
        qx = cv2.resize(px - dx * edge, (self.W, self.H), interpolation=cv2.INTER_LINEAR)
        qy = cv2.resize(py - dy * edge, (self.W, self.H), interpolation=cv2.INTER_LINEAR)
        out = cv2.remap(img, qx, qy, cv2.INTER_CUBIC, borderMode=cv2.BORDER_REFLECT_101)
        return self.air(out, t, i, qx, qy)

    # Dust, steam, a bulb, a breath of grain.
    def air(self, out, t, i, qx, qy):
        s = self.s
        f = out.astype(np.float32)
        if s.get("flicker"):
            b = s["flicker"]
            r = np.exp(-(((qx - b["x"]) ** 2 + (qy - b["y"]) ** 2) / (2 * b.get("r", 700) ** 2)))
            f *= 1 + (b.get("a", 0.06) * wander(t, 31, 2.2) * r)[..., None]
        if s.get("glow"):  # daylight that slowly grows, from one side
            g = s["glow"]
            r = np.exp(-(((qx - g["x"]) ** 2 + (qy - g["y"]) ** 2) / (2 * g.get("r", 900) ** 2)))
            k = g.get("from", 0.0) + (g.get("to", 0.2) - g.get("from", 0.0)) * ease(t / s["dur"])
            f = 255 - (255 - f) * (1 - (k * r)[..., None] * np.array([0.55, 0.8, 1.0], np.float32))
        for q in s.get("steam", []):
            f = steam(f, q, qx, qy, t)
        if len(self.motes):
            lay = np.zeros((self.H // 2, self.W // 2), np.float32)
            for m in self.motes:
                x = (m[0] + 0.012 * t * (m[2] - 0.3) + 0.012 * math.sin(t * (0.4 + m[3]) + 6 * m[4])) % 1
                y = (m[1] - 0.010 * t * (0.4 + m[3]) + 0.008 * math.cos(t * 0.6 + 6 * m[5])) % 1
                xx, yy = x * lay.shape[1], y * lay.shape[0]
                tw = 0.5 + 0.5 * math.sin(t * (0.8 + 1.5 * m[4]) + 6 * m[2])
                L = self.light[min(self.light.shape[0] - 1, int(qy[min(self.H - 1, int(yy * 2)), 0] / 8)), min(self.light.shape[1] - 1, max(0, int(qx[0, min(self.W - 1, int(xx * 2))] / 8)))]
                cv2.circle(lay, (int(xx * 16), int(yy * 16)), int((0.7 + 1.9 * m[5] ** 3) * 16), float(tw * (0.15 + 0.85 * L) * (0.4 + 0.6 * m[3])), -1, cv2.LINE_AA, 4)
            lay = cv2.resize(cv2.GaussianBlur(lay, (0, 0), 0.9), (self.W, self.H))
            f += lay[..., None] * np.array([120, 175, 205], np.float32)
        ox, oy = (i * 37) % 64, (i * 53) % 64
        g = cv2.resize(self.grain[oy:oy + self.H // 2, ox:ox + self.W // 2], (self.W, self.H), interpolation=cv2.INTER_LINEAR)
        f += g[..., None] * 1.6
        return np.clip(f, 0, 255).astype(np.uint8)


def steam(f, q, qx, qy, t):
    """Wisps rising from (x, y), as wide as r, for h pixels."""
    u = (qx - q["x"]) / q.get("r", 120)
    v = (q["y"] - qy) / q.get("h", 420)
    m = smooth(v * 5) * smooth(1.15 - v) * np.exp(-((u + 0.25 * np.sin(v * 5 - t * 1.1)) ** 2) / (0.35 + 0.9 * np.clip(v, 0, 1)))
    n = np.zeros_like(u)
    for a, fr, sp in ((1.0, 2.2, 0.55), (0.6, 4.7, 0.9), (0.35, 9.0, 1.3)):
        n += a * np.sin(fr * u + 1.7 * np.sin(fr * 1.3 * v - sp * 4 * t) + fr) * np.sin(fr * 1.6 * v - sp * 5 * t + 1.3 * u)
    k = np.clip(m * (0.35 + 0.5 * n), 0, 1) * q.get("a", 0.35)
    return f + (235 - f) * cv2.GaussianBlur(k, (0, 0), 5)[..., None] * (f < 235)


def move(g, px, py, dx, dy, t):
    """A hand or a thing: a soft patch at (x, y) of radius r that writes,
    taps, sways or lifts by ax, ay pixels."""
    w = np.exp(-(((px - g["x"]) / g["r"]) ** 2 + ((py - g["y"]) / g.get("ry", g["r"])) ** 2))
    kind, f = g.get("kind", "sway"), g.get("f", 1.0)
    t0 = t - g.get("at", 0)
    if kind == "write":
        a = math.sin(2 * math.pi * 2.6 * f * t0) * 0.6 + math.sin(2 * math.pi * 4.1 * f * t0 + 1) * 0.4
        b = math.sin(2 * math.pi * 3.3 * f * t0 + 2)
        rest = 0.25 + 0.75 * smooth(np.float32(0.5 + 1.2 * wander(t, 41, 0.6)))
        x, y = a * rest, b * rest
    elif kind == "tap":
        p = (t0 * f) % 1
        hit = math.exp(-((p - 0.2) / 0.09) ** 2) + 0.8 * math.exp(-((p - 0.55) / 0.08) ** 2)
        x, y = 0.25 * math.sin(2 * math.pi * 0.5 * f * t0), hit
    elif kind == "buzz":  # a phone shaking, in the spells given
        on = any(a <= t <= b for a, b in g["spells"])
        x = math.sin(2 * math.pi * 13 * t) if on else 0
        y = 0.6 * math.sin(2 * math.pi * 11 * t + 1) if on else 0
    elif kind == "to":  # once, from rest to (ax, ay) between at and at + for
        x = y = ease(t0 / g.get("for", 1.0))
    else:
        x, y = wander(t, g.get("seed", 7), 0.45 * f), wander(t, g.get("seed", 7) + 1, 0.5 * f)
    dx += w * g.get("ax", 0) * x
    dy += w * g.get("ay", 0) * y


class Face:
    def __init__(self, p, spec, n, shot):
        self.p = p
        o = dict(spec.get("face", {}))
        o.update(spec.get("faces", {}).get(str(n), {}))
        self.o = o
        self.n = n
        self.c = p[[33, 263, 1, 152, 10]].mean(0)
        self.fh = float(np.ptp(p[:, 1]))
        self.fw = float(np.ptp(p[:, 0]))
        eyes = p[263] - p[33]
        self.tilt = math.atan2(eyes[1], eyes[0])
        self.chin, self.brow = p[152], p[10]
        seed = spec.get("seed", 1) * 10 + n
        r = np.random.default_rng(seed)
        self.seed = seed
        # Blinks: when asked for, else every two to four seconds.
        if "blinks" in o:
            self.blinks = o["blinks"]
        else:
            self.blinks, at = [], r.uniform(0.7, 1.6)
            while at < spec["dur"] + 1:
                self.blinks.append(float(at))
                if r.uniform() < 0.15:
                    self.blinks.append(float(at + 0.34))
                at += r.uniform(2.0, 3.9)
        self.eyes = [self.eye(R_UP, R_LO, R_BROW), self.eye(L_UP, L_LO, L_BROW)]

    def eye(self, up, lo, brow):
        p = self.p
        a, b = p[up], p[lo]
        w = float(np.hypot(*(a[-1] - a[0])))
        x0, x1 = a[:, 0].min() - 0.18 * w, a[:, 0].max() + 0.18 * w
        ytop, ybot = p[brow][:, 1].mean(), b[:, 1].max()
        gap = a[:, 1].mean() - ytop
        x0, x1, y0, y1 = int(x0), int(x1) + 1, int(a[:, 1].min() - 0.75 * gap), int(ybot + 0.35 * w)
        xs = np.arange(x0, x1, dtype=np.float32)

        def line(q):
            q = q[np.argsort(q[:, 0])]
            c = np.polyfit(q[:, 0] - q[:, 0].mean(), q[:, 1], 3)
            y = np.polyval(c, np.clip(xs, q[0, 0], q[-1, 0]) - q[:, 0].mean())
            return cv2.GaussianBlur(y.astype(np.float32)[None], (0, 0), max(1, w * 0.03))[0]

        u, l = line(a), line(b)
        # The lashes hang a little below the lid's line.
        return dict(box=(x0, y0, x1, y1), up=u + 0.045 * w, lo=np.maximum(l, u) + 0.0 * w, crease=u - 0.62 * gap, w=w,
                    side=smooth((xs - x0) / (0.16 * w)) * smooth((x1 - xs) / (0.16 * w)))

    def closed(self, t):
        c = 0.0
        for at in self.blinks:
            d = t - at
            if -0.02 < d < 0.36:
                c = max(c, ease(d / 0.09) if d < 0.09 else 1.0 if d < 0.14 else 1 - ease((d - 0.14) / 0.20))
        for a, b in self.o.get("shut", []):  # eyes rest closed from a to b
            c = max(c, ease((t - a) / 0.35) * (1 - ease((t - b) / 0.45)))
        return min(1.0, max(c, self.o.get("lids", 0.0)))

    def blink(self, img, t):
        c = self.closed(t)
        if c < 0.01 or self.o.get("noblink"):
            return img
        img = img.copy()
        for e in self.eyes:
            x0, y0, x1, y1 = e["box"]
            roi = img[y0:y1, x0:x1].copy()
            ys = np.arange(y0, y1, dtype=np.float32)[:, None]
            up, cr = e["up"][None], e["crease"][None]
            # The lid slides down over the eye, the skin above stretching
            # with it; the eye stays where it is and is covered.
            lid = up + (e["lo"][None] + 0.02 * e["w"] - up) * c * e["side"][None]
            k = (up - cr) / np.maximum(lid - cr, 1)
            sy = np.where(ys < cr, ys, cr + (ys - cr) * k)
            sx = np.repeat(np.arange(x1 - x0, dtype=np.float32)[None], y1 - y0, 0)
            skin = cv2.remap(roi, sx, (sy - y0).astype(np.float32), cv2.INTER_CUBIC, borderMode=cv2.BORDER_REPLICATE)
            m = smooth((lid - ys) / 2.4 + 0.5) * smooth((ys - cr) / 4)
            m = np.where(lid - up < 0.6, 0, m)[..., None]
            # A closed lid is lit a touch less than the brow above it.
            shade = 1 - 0.10 * c * smooth((ys - up) / np.maximum(lid - up, 1))[..., None]
            img[y0:y1, x0:x1] = np.clip(roi * (1 - m) + skin * shade * m, 0, 255).astype(np.uint8)
        return img

    def move(self, px, py, dx, dy, t):
        o, H = self.o, self.fh
        life = o.get("life", 1.0)
        # Breathing: the chest and shoulders rise, and carry the head.
        depth = o.get("breath", 1.0)
        rate = o.get("rate", 0.27)
        br = 0.5 - 0.5 * math.cos(2 * math.pi * rate * t + o.get("phase", 0.0))
        for a, b, big in o.get("sighs", []):  # a deep breath, in from a, out by b
            k = (t - a) / (b - a)
            if 0 < k < 1:
                br += big * (ease(k / 0.45) if k < 0.45 else 1 - ease((k - 0.45) / 0.55))
        lift = 0.016 * H * depth * br
        sx, sy = self.chin[0], self.chin[1] + 0.55 * H
        body = np.exp(-(((px - sx) / (1.75 * H)) ** 2) ** 2) * smooth((py - (self.chin[1] - 0.2 * H)) / (0.6 * H)) * smooth((sy + 2.0 * H - py) / (1.7 * H))
        dy -= lift * body
        dx += 0.35 * lift * body * np.clip((px - sx) / H, -1.2, 1.2)
        # The head: an ellipse around face and hair that lets go gently.
        cx, cy = self.c[0], self.c[1] - 0.16 * H
        ca, sa = math.cos(self.tilt), math.sin(self.tilt)
        ex, ey = px - cx, py - cy
        rx, ry = (ex * ca + ey * sa) / (0.80 * H), (-ex * sa + ey * ca) / (0.92 * H)
        rr = np.sqrt(rx * rx + ry * ry)
        w = smooth((1.62 - rr) / 0.72)
        yaw = o.get("yaw", 0) + life * 0.030 * H * wander(t, self.seed + 1, 0.30)
        pitch = life * 0.018 * H * wander(t, self.seed + 2, 0.33)
        roll = life * 1.1 * wander(t, self.seed + 3, 0.24)
        for g in o.get("turns", []):  # [at, for, yaw, pitch, roll]
            k = ease((t - g[0]) / g[1])
            yaw, pitch, roll = yaw + g[2] * H * k, pitch + g[3] * H * k, roll + g[4] * k
        for g in o.get("nods", []):  # [at, size]
            k = t - g[0]
            if 0 < k < 0.8:
                pitch += g[1] * H * math.sin(math.pi * k / 0.8) ** 2
        a = math.radians(roll)
        qx, qy = px - self.chin[0], py - (self.chin[1] + 0.25 * H)
        dx += w * ((math.cos(a) - 1) * qx - math.sin(a) * qy)
        dy += w * (math.sin(a) * qx + (math.cos(a) - 1) * qy - lift)
        # Turning: the nose travels most, the edge of the head hardly.
        fx, fy = px - self.c[0], py - self.c[1]
        ball = np.sqrt(np.clip(1 - (fx / (0.62 * H)) ** 2 - ((fy + 0.1 * H) / (0.85 * H)) ** 2, 0, 1))
        dx += yaw * (0.35 * w + 0.65 * ball)
        dy += pitch * (0.35 * w + 0.65 * ball)
        # The mouth: a smile grows at its corners and lifts the cheeks.
        smile = 0.0
        for g in o.get("smiles", []):  # [at, for, size]
            smile += g[2] * ease((t - g[0]) / g[1])
        if smile:
            for i, sgn in ((61, -1), (291, 1)):
                q = self.p[i]
                m = np.exp(-(((px - q[0]) / (0.11 * H)) ** 2 + ((py - q[1]) / (0.10 * H)) ** 2))
                dx += sgn * 0.020 * H * smile * m
                dy -= 0.026 * H * smile * m
                ck = self.p[50 if i == 61 else 280]
                m = np.exp(-(((px - ck[0]) / (0.13 * H)) ** 2 + ((py - ck[1]) / (0.11 * H)) ** 2))
                dy -= 0.012 * H * smile * m
        # Talking: the jaw drops with each syllable.
        for a, b, big in o.get("talks", []):
            if a <= t <= b:
                k = min(1, (t - a) / 0.15, (b - t) / 0.2)
                syl = max(0, 0.55 * math.sin(2 * math.pi * 4.3 * t + self.seed) + 0.45 * math.sin(2 * math.pi * 2.7 * t + 1) + 0.25)
                lip = self.p[17]
                m = np.exp(-(((px - lip[0]) / (0.20 * H)) ** 2)) * smooth((py - self.p[13][1]) / (0.07 * H)) * smooth((self.chin[1] + 0.12 * H - py) / (0.2 * H))
                dy += 0.040 * H * big * k * syl * m
        for g in o.get("brows", []):  # [at, for, size]
            k = g[2] * ease((t - g[0]) / g[1])
            for idx in (R_BROW, L_BROW):
                q = self.p[idx].mean(0)
                dy -= 0.030 * H * k * np.exp(-(((px - q[0]) / (0.17 * H)) ** 2 + ((py - q[1]) / (0.075 * H)) ** 2))


def draw(job):
    spec, folder, size, out, frames = job
    cv2.setNumThreads(1)
    shot = Shot(spec, folder, size)
    for i in frames:
        cv2.imwrite(str(Path(out) / f"{i:04d}.jpg"), shot.frame(i), [cv2.IMWRITE_JPEG_QUALITY, 93, cv2.IMWRITE_JPEG_SAMPLING_FACTOR, cv2.IMWRITE_JPEG_SAMPLING_FACTOR_444])
    return len(frames)


if __name__ == "__main__":
    # living.py <film folder> <out folder> <size> [shot,shot…] [--jobs 4]
    from concurrent.futures import ProcessPoolExecutor

    film, out, size = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
    want = sys.argv[4].split(",") if len(sys.argv) > 4 and not sys.argv[4].startswith("--") else None
    jobs = int(sys.argv[sys.argv.index("--jobs") + 1]) if "--jobs" in sys.argv else 4
    shots = json.loads((film / "shots.json").read_text())
    todo = []
    for name, spec in shots.items():
        if want and name not in want:
            continue
        # A shot shown in a panel is drawn once, square, for every size.
        shape = spec.get("only", size)
        o = out / f"{name}-{shape}"
        if shape != size and (o / "0000.jpg").exists():
            continue
        o.mkdir(parents=True, exist_ok=True)
        for old in o.glob("*.jpg"):
            old.unlink()
        n = math.ceil(spec["dur"] * FPS) + 1
        for a in range(0, n, 45):
            todo.append((spec, film / "pictures", shape, o, list(range(a, min(n, a + 45)))))
    with ProcessPoolExecutor(jobs) as p:
        print(sum(p.map(draw, todo)), "frames")
