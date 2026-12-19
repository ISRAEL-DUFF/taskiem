"""How-to: Pay the people you owe. usage: howto.py v|h out.mp4 [t0 t1]  or  howto.py v|h frame.png t"""
import sys, subprocess, functools
import numpy as np
from PIL import Image, ImageDraw, ImageFilter
sys.path.insert(0, '/tmp/claude-0/s/831663079174/scratchpad/work')
sys.path.insert(0, '/tmp/claude-0/s/831663079174/scratchpad/pitch')
from brand import font, PINE, LIME, WHITE, wordmark
from phone import mask as phone_mask

D = '/tmp/claude-0/s/831663079174/scratchpad/howto2/'
sys.path.insert(0, D)
import banks
O = sys.argv[1]
V = O == 'v'
W, H = (1080, 1920) if V else (1920, 1080)
FPS, T = 30, 76.0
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
    (0.0, 65.9), (9.9, 68.3),                                                     # intro: chats list
    (14.3, 0.8), (18.7, 3.67), (20.1, 6.67), (21.5, 8.87), (22.2, 10.53), (23.3, 13.3), (24.0, 13.53),
    (24.8, 14.53), (25.2, 15.9), (26.4, 21.33), (27.0, 22.7), (28.2, 25.3), (29.0, 29.4), (30.0, 31.0),
    (33.3, 33.7),                                                                 # way 1
    (33.31, 35.0), (36.4, 36.8), (37.4, 39.07), (39.3, 42.8), (39.9, 43.6), (42.6, 48.0), (43.2, 49.6),
    (44.1, 53.53), (45.2, 57.2), (45.9, 58.4), (46.4, 61.13), (47.0, 63.4), (48.6, 65.8),   # way 2
    (48.61, 66.0), (50.6, 68.6), (52.0, 71.5), (53.4, 72.8), (54.8, 74.8), (57.3, 77.93), (58.0, 79.2),
    (59.7, 83.93), (61.0, 86.0), (62.4, 87.4), (64.6, 89.6), (65.3, 90.27), (66.4, 91.6),   # way 3
]
CUTS = []


def src_time(t):
    if 9.9 <= t < 14.3:
        return 0.8
    pts = MAP if t < 9.9 else MAP[2:]
    for (t0, s0), (t1, s1) in zip(pts, pts[1:]):
        if t0 <= t <= t1:
            return s0 + (t - t0) / (t1 - t0) * (s1 - s0)
    return pts[-1][1]


@functools.lru_cache(maxsize=12)
def src_frame(i):
    i = int(min(2832, max(1, i)))
    return Image.open(f'{D}src/{i:04d}.jpg').convert('RGB')


def screen_at(t):
    st = src_time(t)
    im = src_frame(round(st * 30) + 1)
    # a jump between ways: short dissolve
    for j in (33.3, 48.6):
        if j <= t < j + 0.2:
            prev = banks.apply(src_frame(round(src_time(j - 0.02) * 30) + 1), src_time(j - 0.02))
            return Image.blend(prev, banks.apply(im, st), ease((t - j) / 0.2))
    return banks.apply(im, st)


# ---------------- camera: zoom onto each tap ----------------
TAPS = [(18.7, 260, 742), (20.1, 261, 1382), (21.5, 133, 414), (22.2, 409, 562), (24.0, 167, 997),
        (24.8, 392, 1485), (26.4, 394, 1486), (29.0, 570, 1497),
        (36.4, 226, 497), (37.4, 324, 1495), (39.3, 702, 1495), (42.6, 608, 765), (44.1, 395, 1395), (46.4, 570, 1494),
        (50.6, 242, 1362), (53.4, 224, 744), (57.3, 392, 1487), (59.7, 416, 1487), (65.3, 569, 1497)]
ZMAX = 1.3


def camera(t):
    """zoom and focus point (in screen px) at time t; the focus glides between close taps."""
    ws, best = [], 0.0
    for tt, x, y in TAPS:
        k = ease((t - (tt - 0.65)) / 0.5) * (1 - ease((t - (tt + 0.35)) / 0.55))
        if k > 0:
            ws.append((k, x, y))
            best = max(best, k)
    if not ws:
        return 1.0, PW / 2, PH / 2, 0.0
    sw = sum(k for k, _, _ in ws)
    fx = sum(k * x for k, x, _ in ws) / sw
    fy = sum(k * y for k, _, y in ws) / sw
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
    if t < 9.6:
        return None, 0
    if t < 10.0:
        k = ease((t - 9.6) / 0.4)
        return tuple(lerp(a, b, k) for a, b in zip((0, H, W, H * 2), FULL)), 0
    if t < 13.9:
        return FULL, 0
    if t < 14.4:
        k = ease((t - 13.9) / 0.5)
        return tuple(lerp(a, b, k) for a, b in zip(FULL, PANEL)), 48 * k
    if t < 66.0:
        return PANEL, 48
    if t < 66.45:
        k = ease((t - 66.0) / 0.45)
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
    (14.3, 33.3, "Pay someone you've paid before"),
    (33.3, 48.6, 'Just ask in your Taskiem chat'),
    (48.6, 66.0, 'Pay an account sent in a chat'),
]
N = len(STEPS)


def step_header(c, t):
    for i, (a, b, title) in enumerate(STEPS):
        if a <= t < b + 0.01:
            break
    else:
        return
    ka = ease((t - max(a, 14.45)) / 0.35) if i == 0 else ease((t - a) / 0.35)
    kb = 1 - ease((t - (b - 0.25)) / 0.25)
    k = ka * kb
    dy = round(24 * (1 - ka))

    def body(d, dy):
        if V:
            x = 104
            text(d, (x, 112 + dy), f'WAY {i + 1} OF {N}', font('monob', 32), LIME + (255,), 4)
            lines = wrap(d, title, font('xb', 64), 860)
            for j, ln in enumerate(lines[:2]):
                d.text((x, 166 + dy + j * 74), ln, font=font('xb', 64), fill=WHITE + (255,))
        else:
            x = 120
            d.text((x - 8, 120 + dy), str(i + 1), font=font('xb', 300), fill=LIME + (255,))
            text(d, (x, 470 + dy), f'WAY {i + 1} OF {N}', font('monob', 32), LIME + (255,), 4)
            lines = wrap(d, title, font('xb', 76), 640)
            for j, ln in enumerate(lines[:3]):
                d.text((x, 524 + dy + j * 88), ln, font=font('xb', 76), fill=WHITE + (255,))
    alpha_text(c, body, k, dy)
    d = ImageDraw.Draw(c)
    if V:
        x, y, w_, g = 104, 360, 270, 18
    else:
        x, y, w_, g = 120, 930, 196, 16
    kk = ease((t - 14.45) / 0.4) * (1 - ease((t - 65.7) / 0.3))
    if kk > 0:
        for j in range(N):
            col = LIME if j <= i else DOT_OFF
            col = tuple(round(lerp(p, q, kk)) for p, q in zip(PINE, col))
            d.rounded_rectangle((x + j * (w_ + g), y, x + j * (w_ + g) + w_, y + 10), 5, fill=col)


def intro_text(c, t):
    def blk(big, small, small2=None):
        def f(d, dy):
            if V:
                d.text((80, 150 + dy), big, font=font('xb', 92), fill=PINE + (255,))
                d.text((84, 268 + dy), small, font=font('m', 50), fill=PINE + (255,))
                if small2:
                    d.text((84, 328 + dy), small2, font=font('m', 50), fill=PINE + (255,))
            else:
                d.text((120, 330 + dy), big, font=font('xb', 104), fill=PINE + (255,))
                d.text((124, 470 + dy), small, font=font('m', 56), fill=PINE + (255,))
                if small2:
                    d.text((124, 538 + dy), small2, font=font('m', 56), fill=PINE + (255,))
        return f
    A = blk('Three people to pay.', 'Her rice supplier, a rider,', 'and the gas man.') if V else \
        blk('Three to pay.', 'Her rice supplier, a rider,', 'and the gas man.')
    B = blk('No copying', 'account numbers', 'between apps.')
    ka = ease((t - 0.3) / 0.4) * (1 - ease((t - 5.85) / 0.25))
    alpha_text(c, A, ka, round(20 * (1 - ease((t - 0.3) / 0.4))))
    kb = ease((t - 6.2) / 0.35) * (1 - ease((t - 9.75) / 0.2))
    alpha_text(c, B, kb, round(20 * (1 - ease((t - 6.2) / 0.35))))


WM = wordmark(300 if V else 320, True)
WM_BIG = wordmark(620 if V else 640, True)


def title_card(c, t):
    k = ease((t - 10.0) / 0.4) * (1 - ease((t - 13.7) / 0.25))

    def body(d, dy):
        if V:
            text(d, (110, 640 + dy), 'HOW TO', font('monob', 44), LIME + (255,), 8)
            for j, ln in enumerate(['Pay the', 'people', 'you owe']):
                d.text((104, 700 + dy + j * 178), ln, font=font('xb', 170), fill=WHITE + (255,))
            d.text((110, 1260 + dy), 'on Taskiem, 3 ways', font=font('m', 50), fill=WHITE + (255,))
        else:
            text(d, (150, 330 + dy), 'HOW TO', font('monob', 44), LIME + (255,), 8)
            d.text((142, 395 + dy), 'Pay the people', font=font('xb', 150), fill=WHITE + (255,))
            d.text((142, 565 + dy), 'you owe', font=font('xb', 150), fill=WHITE + (255,))
            d.text((150, 770 + dy), 'on Taskiem, 3 ways', font=font('m', 52), fill=WHITE + (255,))
    alpha_text(c, body, k, round(24 * (1 - ease((t - 8.5) / 0.4))))
    if k > 0:
        wm = WM
        a = wm.getchannel('A').point(lambda v: int(v * k))
        pos = (110, 1660) if V else (150, 890)
        c.paste(wm, pos, a)


def recap(c, t):
    rows = [(66.7, 'Saved people.'), (67.8, 'Your own words.'), (69.3, 'Any account in a chat.')]
    kout = 1 - ease((t - 70.85) / 0.3)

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
    k = ease((t - 71.1) / 0.5)
    if k <= 0:
        return
    lk = lockup()
    a = lk.getchannel('A').point(lambda v: int(v * k))
    x = (W - lk.width) // 2
    y = (760 if V else 320) - round(16 * (1 - k))
    c.paste(lk, (x, y), a)
    k2 = ease((t - 72.0) / 0.5)

    def f(d, dy):
        y2 = y + lk.height + (100 if V else 90)
        d.text((W / 2, y2 + dy), 'Pay anyone, the easy way.', font=font('xb', 58 if V else 60), fill=WHITE + (255,), anchor='mt')
        d.text((W / 2, y2 + (110 if V else 100) + dy), 'taskiem.ng', font=font('monob', 46), fill=LIME + (255,), anchor='mt')
    alpha_text(c, f, k2, round(16 * (1 - k2)))


# ---------------- frame ----------------
def frame(t):
    c = BG.copy()
    cx, cy, ph = PHONE
    rect, r = panel_rect(t)
    if t < 66.45:
        if True:
            # phone: always under the panel
            clip = (0, PANEL[3] - 10, W, H) if (V and t >= 14.4) else None
            draw_phone(c, screen_at(t), t, cx, cy, ph, clip)
    if t < 10.0:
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
    if 9.9 <= t < 14.1:
        title_card(c, t)
    if 14.3 <= t < 66.1:
        step_header(c, t)
    if 66.3 <= t < 71.3:
        recap(c, t)
    if t >= 70.9:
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
