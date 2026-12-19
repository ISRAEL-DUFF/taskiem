"""How-to: Ordering Together. usage: howto.py v|h out.mp4 [t0 t1]  or  howto.py v|h frame.png t"""
import sys, subprocess, functools
import numpy as np
from PIL import Image, ImageDraw, ImageFilter
sys.path.insert(0, '/tmp/claude-0/s/831663079174/scratchpad/work')
sys.path.insert(0, '/tmp/claude-0/s/831663079174/scratchpad/pitch')
from brand import font, PINE, LIME, WHITE, wordmark
from phone import mask as phone_mask

D = '/tmp/claude-0/s/831663079174/scratchpad/howto/'
O = sys.argv[1]
V = O == 'v'
W, H = (1080, 1920) if V else (1920, 1080)
FPS, T = 30, 70.0
PW, PH = 792, 1640
MIST = (241, 244, 239)
MINT = (222, 236, 228)
DOT_OFF = (52, 98, 82)
MASK = phone_mask()


def ease(x):
    x = min(1.0, max(0.0, x))
    return x * x * (3 - 2 * x)


def lerp(a, b, k):
    return a + (b - a) * k


# ---------------- source mapping ----------------
# piecewise-linear (out time -> source time); a None entry is a hard cut
MAP = [
    (0.0, 4.0), (8.4, 7.2),                                    # intro: the group chat
    (12.0, 4.6), (15.2, 7.53), (17.2, 10.6), (18.4, 11.47), (20.0, 13.0),     # step 1
    (21.9, 15.67), (26.4, 20.1),                                               # step 2
    (26.7, 20.3), (28.0, 22.3), (29.0, 24.33), (30.4, 26.47), (31.2, 27.47), (32.9, 31.0), (34.5, 33.2),  # 3
    (36.6, 36.9), (38.4, 40.5), (40.2, 43.07), (42.6, 46.6),                  # step 4
    (44.4, 47.27), (45.2, 48.4), (49.0, 53.8), (49.6, 54.8), (50.3, 57.5),    # step 5
]
CUTS = [  # step 6 is a few separate moments joined by quick dissolves
    (50.3, 52.0, 64.6, 69.53),
    (52.0, 52.9, 71.8, 74.27),
    (52.9, 53.9, 76.8, 79.5),
    (53.9, 56.6, 80.6, 83.07),
    (56.6, 60.4, 84.3, 86.2),
]


def src_time(t):
    for a, b, sa, sb in CUTS:
        if a <= t < b:
            return sa + (t - a) / (b - a) * (sb - sa)
    if t < 8.4:
        return 4.0 + t / 8.4 * 3.2
    if t < 12.0:
        return 4.6
    pts = MAP[2:]
    for (t0, s0), (t1, s1) in zip(pts, pts[1:]):
        if t0 <= t <= t1:
            return s0 + (t - t0) / (t1 - t0) * (s1 - s0)
    return pts[-1][1]


@functools.lru_cache(maxsize=12)
def src_frame(i):
    i = int(min(2628, max(1, i)))
    return Image.open(f'{D}src/{i:04d}.jpg').convert('RGB')


def screen_at(t):
    s = src_time(t)
    im = src_frame(round(s * 30) + 1)
    for a, b, sa, sb in CUTS[1:]:  # short dissolve across each hard cut
        if a <= t < a + 0.15:
            prev = src_frame(round(src_time(a - 0.01) * 30) + 1)
            return Image.blend(prev, im, ease((t - a) / 0.15))
    return im


# ---------------- camera: zoom onto each tap ----------------
TAPS = [(15.2, 95, 1496), (18.4, 271, 1331), (21.9, 260, 463), (26.7, 440, 987), (29.0, 420, 1144),
        (30.8, 684, 630), (32.9, 395, 1528), (40.2, 566, 752), (44.4, 569, 753), (49.6, 395, 1529),
        (52.0, 294, 397), (52.9, 395, 1399), (56.6, 570, 1497)]
ZMAX = 1.3


def camera(t):
    """zoom and focus point (in screen px) at time t."""
    best, fx, fy = 0.0, PW / 2, PH / 2
    for tt, x, y in TAPS:
        pre, hold, post = 0.65, 0.35, 0.55
        if tt == 30.8:
            pre, hold = 1.1, 1.2
        k = ease((t - (tt - pre)) / 0.5) * (1 - ease((t - (tt + hold)) / post))
        if k > best:
            best, fx, fy = k, x, y
    return 1 + (ZMAX - 1) * best, fx, fy, best


# ---------------- phone ----------------
@functools.lru_cache(maxsize=8)
def phone_layers(h):
    w = round(PW * h / PH)
    m = MASK.resize((w, h), Image.LANCZOS)
    pad = 60
    sh = Image.new('L', (w + 2 * pad, h + 2 * pad), 0)
    sh.paste(m, (pad, pad))
    sh = sh.filter(ImageFilter.GaussianBlur(28)).point(lambda v: int(v * 0.28))
    return m, sh, pad


def draw_phone(c, scr, t, cx, cy, h0, clip=None):
    z, fx, fy, k = camera(t)
    h = round(h0 * z)
    w = round(PW * h / PH)
    # keep the focus point where it sits at zoom 1, pulled a little toward the centre
    s0 = h0 / PH
    ax = cx - PW * s0 / 2 + fx * s0
    ay = cy - PH * s0 / 2 + fy * s0
    ax = lerp(ax, cx, 0.45 * k)
    ay = lerp(ay, cy, 0.45 * k)
    x0 = round(ax - fx * h / PH)
    y0 = round(ay - fy * h / PH)
    m, sh, pad = phone_layers(h)
    lay = Image.new('RGB', (W, H))
    lay.paste(c)
    lay.paste(Image.new('RGB', sh.size, (40, 60, 50)), (x0 - pad + 10, y0 - pad + 24), sh)
    lay.paste(scr.resize((w, h), Image.LANCZOS), (x0, y0), m)
    if clip:
        cm = Image.new('L', (W, H), 0)
        ImageDraw.Draw(cm).rectangle(clip, fill=255)
        c.paste(lay, (0, 0), cm)
    else:
        c.paste(lay)


# ---------------- layout ----------------
if V:
    PANEL = (48, 60, 1032, 420)
    PHONE = (540, 1175, 1380)
else:
    PANEL = (56, 56, 840, 1024)
    PHONE = (1385, 545, 960)
FULL = (0, 0, W, H)
OFF = (0, H + 40, W, H + 40 + (PANEL[3] - PANEL[1]))


def panel_rect(t):
    """the pine panel: rises at the title, becomes the step header, fills again at the recap."""
    if t < 8.1:
        return None, 0
    if t < 8.5:
        k = ease((t - 8.1) / 0.4)
        return tuple(lerp(a, b, k) for a, b in zip((0, H, W, H * 2), FULL)), 0
    if t < 11.8:
        return FULL, 0
    if t < 12.3:
        k = ease((t - 11.8) / 0.5)
        return tuple(lerp(a, b, k) for a, b in zip(FULL, PANEL)), 48 * k
    if t < 60.0:
        return PANEL, 48
    if t < 60.45:
        k = ease((t - 60.0) / 0.45)
        return tuple(lerp(a, b, k) for a, b in zip(PANEL, FULL)), 48 * (1 - k)
    return FULL, 0


def background():
    c = Image.new('RGB', (W, H), MIST)
    d = ImageDraw.Draw(c)
    if V:
        d.ellipse((-260, 1180, 520, 1960), fill=MINT)
        d.ellipse((700, 520, 1400, 1220), fill=MINT)
    else:
        d.ellipse((1500, -300, 2300, 500), fill=MINT)
        d.ellipse((860, 640, 1500, 1280), fill=MINT)
    return c.filter(ImageFilter.GaussianBlur(40))


BG = background()


def text(d, xy, s, fnt, fill, track=0, anchor=None):
    if not track:
        d.text(xy, s, font=fnt, fill=fill, anchor=anchor)
        return
    x, y = xy
    for ch in s:
        d.text((x, y), ch, font=fnt, fill=fill)
        x += d.textlength(ch, font=fnt) + track


def wrap(d, s, fnt, maxw):
    out, cur = [], ''
    for w_ in s.split():
        tt = (cur + ' ' + w_).strip()
        if d.textlength(tt, font=fnt) <= maxw:
            cur = tt
        else:
            out.append(cur)
            cur = w_
    out.append(cur)
    return out


def alpha_text(c, draw_fn, k, dy=0):
    """draw white/lime text through a mask so it can fade."""
    if k <= 0:
        return
    lay = Image.new('RGBA', (W, H), (0, 0, 0, 0))
    draw_fn(ImageDraw.Draw(lay), dy)
    if k < 1:
        a = lay.getchannel('A').point(lambda v: int(v * k))
        lay.putalpha(a)
    c.paste(lay, (0, 0), lay)


STEPS = [
    (12.0, 20.0, 'Start it in your group chat'),
    (20.0, 26.4, 'Pick the business'),
    (26.4, 34.5, 'Everyone adds their own items'),
    (34.5, 42.6, 'Check who wants what, then close'),
    (42.6, 50.3, 'Place it and choose who pays'),
    (50.3, 60.0, 'Pay from your wallet'),
]


def step_header(c, t):
    for i, (a, b, title) in enumerate(STEPS):
        if a <= t < b + 0.01:
            break
    else:
        return
    ka = ease((t - max(a, 12.25)) / 0.35) if i == 0 else ease((t - a) / 0.35)
    kb = 1 - ease((t - (b - 0.25)) / 0.25) if i < 5 else 1 - ease((t - 59.7) / 0.3)
    k = ka * kb
    dy = round(24 * (1 - ka))

    def body(d, dy):
        if V:
            x = 104
            text(d, (x, 112 + dy), f'STEP {i + 1} OF 6', font('monob', 32), LIME + (255,), 4)
            lines = wrap(d, title, font('xb', 64), 860)
            for j, ln in enumerate(lines[:2]):
                d.text((x, 166 + dy + j * 74), ln, font=font('xb', 64), fill=WHITE + (255,))
        else:
            x = 120
            d.text((x - 8, 120 + dy), str(i + 1), font=font('xb', 300), fill=LIME + (255,))
            text(d, (x, 470 + dy), f'STEP {i + 1} OF 6', font('monob', 32), LIME + (255,), 4)
            lines = wrap(d, title, font('xb', 76), 640)
            for j, ln in enumerate(lines[:3]):
                d.text((x, 524 + dy + j * 88), ln, font=font('xb', 76), fill=WHITE + (255,))
    alpha_text(c, body, k, dy)
    # progress bar: always shown while a step is on
    d = ImageDraw.Draw(c)
    if V:
        x, y, w_, g = 104, 360, 128, 16
    else:
        x, y, w_, g = 120, 930, 92, 14
    kk = ease((t - 12.25) / 0.4) * (1 - ease((t - 59.7) / 0.3))
    if kk > 0:
        for j in range(6):
            col = LIME if j <= i else DOT_OFF
            col = tuple(round(lerp(p, q, kk)) for p, q in zip(PINE, col))
            d.rounded_rectangle((x + j * (w_ + g), y, x + j * (w_ + g) + w_, y + 10), 5, fill=col)


def intro_text(c, t):
    def a(d, dy):
        if V:
            d.text((80, 150 + dy), 'Office lunch.', font=font('xb', 96), fill=PINE + (255,))
            d.text((84, 270 + dy), 'Everyone wants something', font=font('m', 50), fill=PINE + (255,))
            d.text((84, 330 + dy), 'different.', font=font('m', 50), fill=PINE + (255,))
        else:
            d.text((120, 330 + dy), 'Office lunch.', font=font('xb', 112), fill=PINE + (255,))
            d.text((124, 470 + dy), 'Everyone wants', font=font('m', 58), fill=PINE + (255,))
            d.text((124, 540 + dy), 'something different.', font=font('m', 58), fill=PINE + (255,))

    def b(d, dy):
        if V:
            d.text((80, 150 + dy), 'One person', font=font('xb', 96), fill=PINE + (255,))
            d.text((84, 270 + dy), 'collects every order…', font=font('m', 50), fill=PINE + (255,))
        else:
            d.text((120, 330 + dy), 'One person', font=font('xb', 112), fill=PINE + (255,))
            d.text((124, 470 + dy), 'collects every order…', font=font('m', 58), fill=PINE + (255,))

    def b2(d, dy):
        if V:
            d.text((84, 330 + dy), '…and chases the money.', font=font('m', 50), fill=PINE + (255,))
        else:
            d.text((124, 540 + dy), '…and chases the money.', font=font('m', 58), fill=PINE + (255,))
    ka = ease((t - 0.3) / 0.4) * (1 - ease((t - 3.9) / 0.25))
    alpha_text(c, a, ka, round(20 * (1 - ease((t - 0.3) / 0.4))))
    kb = ease((t - 4.2) / 0.35)
    alpha_text(c, b, kb, round(20 * (1 - kb)))
    kc = ease((t - 6.9) / 0.35)
    alpha_text(c, b2, kc, round(20 * (1 - kc)))


WM = wordmark(300 if V else 320, True)
WM_BIG = wordmark(620 if V else 640, True)


def title_card(c, t):
    k = ease((t - 8.5) / 0.4) * (1 - ease((t - 11.6) / 0.25))

    def body(d, dy):
        if V:
            text(d, (110, 640 + dy), 'HOW TO', font('monob', 44), LIME + (255,), 8)
            d.text((104, 710 + dy), 'Order', font=font('xb', 190), fill=WHITE + (255,))
            d.text((104, 900 + dy), 'together', font=font('xb', 190), fill=WHITE + (255,))
            d.text((110, 1140 + dy), 'on Taskiem, in 6 steps', font=font('m', 50), fill=WHITE + (255,))
        else:
            text(d, (150, 330 + dy), 'HOW TO', font('monob', 44), LIME + (255,), 8)
            d.text((142, 395 + dy), 'Order together', font=font('xb', 170), fill=WHITE + (255,))
            d.text((150, 610 + dy), 'on Taskiem, in 6 steps', font=font('m', 52), fill=WHITE + (255,))
    alpha_text(c, body, k, round(24 * (1 - ease((t - 8.5) / 0.4))))
    if k > 0:
        wm = WM
        a = wm.getchannel('A').point(lambda v: int(v * k))
        pos = (110, 1660) if V else (150, 890)
        c.paste(wm, pos, a)


def recap(c, t):
    rows = [(60.71, 'One basket.'), (61.83, "Everyone's order."), (63.27, 'One payment to the business.')]
    kout = 1 - ease((t - 64.85) / 0.3)

    def row(i, s):
        def f(d, dy):
            if V:
                x, y, fs = 110, 620 + i * 190, 72
            else:
                x, y, fs = 220, 300 + i * 170, 84
            r = 34 if V else 38
            d.ellipse((x, y + 8 + dy, x + 2 * r, y + 8 + 2 * r + dy), fill=LIME + (255,))
            cx, cy = x + r, y + 8 + r + dy
            d.line([(cx - r * .45, cy), (cx - r * .1, cy + r * .35), (cx + r * .5, cy - r * .35)], fill=PINE + (255,), width=8, joint='curve')
            lines = wrap(d, s, font('xb', fs), (760 if V else 1400))
            for j, ln in enumerate(lines):
                d.text((x + 2 * r + 34, y + dy + j * (fs + 8)), ln, font=font('xb', fs), fill=WHITE + (255,))
        return f
    for i, (tt, s) in enumerate(rows):
        k = ease((t - tt + 0.1) / 0.35)
        alpha_text(c, row(i, s), k * kout, round(22 * (1 - k)))


MARK = Image.open(D + 'mark_rev.png').convert('RGBA')


@functools.lru_cache(maxsize=2)
def lockup():
    """the relay mark beside the reversed wordmark: gap = half the mark's width."""
    ww = 540 if V else 600
    wm = wordmark(ww, True)
    mh = round(wm.height * 1.18)
    mk = MARK.resize((mh, mh), Image.LANCZOS)
    gap = mh // 2
    im = Image.new('RGBA', (mh + gap + ww, max(mh, wm.height)), (0, 0, 0, 0))
    im.paste(mk, (0, (im.height - mh) // 2), mk)
    im.paste(wm, (mh + gap, (im.height - wm.height) // 2 + round(wm.height * 0.06)), wm)
    return im


def end_card(c, t):
    k = ease((t - 65.1) / 0.5)
    if k <= 0:
        return
    lk = lockup()
    a = lk.getchannel('A').point(lambda v: int(v * k))
    x = (W - lk.width) // 2
    y = (760 if V else 320) - round(16 * (1 - k))
    c.paste(lk, (x, y), a)
    k2 = ease((t - 66.0) / 0.5)

    def f(d, dy):
        y2 = y + lk.height + (100 if V else 90)
        d.text((W / 2, y2 + dy), 'Order together, the easy way.', font=font('xb', 58 if V else 60), fill=WHITE + (255,), anchor='mt')
        d.text((W / 2, y2 + (110 if V else 100) + dy), 'taskiem.ng', font=font('monob', 46), fill=LIME + (255,), anchor='mt')
    alpha_text(c, f, k2, round(16 * (1 - k2)))


# ---------------- frame ----------------
def frame(t):
    c = BG.copy()
    cx, cy, ph = PHONE
    rect, r = panel_rect(t)
    if t < 12.0 or 50.3 <= t < 60.45 or 12.0 <= t < 50.3:
        if t < 60.45:
            # phone: always under the panel
            clip = (0, PANEL[3] - 10, W, H) if (V and t >= 12.3) else None
            draw_phone(c, screen_at(t), t, cx, cy, ph, clip)
    if t < 8.5:
        intro_text(c, t)
    if rect:
        d = ImageDraw.Draw(c)
        x0, y0, x1, y1 = rect
        if r > 0.5:
            sh = Image.new('L', (W, H), 0)
            ImageDraw.Draw(sh).rounded_rectangle((x0, y0 + 14, x1, y1 + 14), r, fill=70)
            c.paste(Image.new('RGB', (W, H), (20, 40, 32)), (0, 0), sh.filter(ImageFilter.GaussianBlur(18)))
            d = ImageDraw.Draw(c)
        d.rounded_rectangle((x0, y0, x1, y1), max(0, round(r)), fill=PINE)
    if 8.4 <= t < 12.0:
        title_card(c, t)
    if 12.0 <= t < 60.1:
        step_header(c, t)
    if 60.3 <= t < 65.3:
        recap(c, t)
    if t >= 64.9:
        end_card(c, t)
    return c


if __name__ == '__main__':
    out = sys.argv[2]
    if out.endswith('.png'):
        frame(float(sys.argv[3])).save(out)
        sys.exit()
    t0, t1 = (float(sys.argv[3]), float(sys.argv[4])) if len(sys.argv) > 4 else (0, T)
    p = subprocess.Popen(['ffmpeg', '-v', 'error', '-y', '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-s', f'{W}x{H}',
                          '-r', str(FPS), '-i', '-', '-c:v', 'libx264', '-preset', 'medium', '-crf', '17',
                          '-pix_fmt', 'yuv420p', out], stdin=subprocess.PIPE)
    for n in range(round(t0 * FPS), round(t1 * FPS)):
        p.stdin.write(frame(n / FPS).tobytes())
    p.stdin.close()
    p.wait()
