"""Replace real bank names in the screen recording with a made-up "Mulbos Bank", in the app's own font (Inter)."""
import functools
import numpy as np
from PIL import Image, ImageDraw, ImageFont

INTER = '/usr/share/fonts/opentype/inter/Inter-Regular.otf'
ST = '/tmp/claude-0/s/831663079174/scratchpad/howto2/st/'


@functools.lru_cache(maxsize=None)
def F(size):
    return ImageFont.truetype(INTER, size)


# Each line: source time range, the still to measure on, the measuring box (x0,y0,x1,y1) holding only that
# line's ink, the original text, the new text, alignment ('left' or 'center').
LINES = [
    ((0.0, 9.0), '1.0', (110, 512, 445, 552), 'Wema Bank · Ada’s Kitchen', 'Mulbos Bank · Ada’s Kitchen', 'left'),
    ((30.0, 36.5), '33.0', (110, 512, 445, 552), 'Wema Bank · Ada’s Kitchen', 'Mulbos Bank · Ada’s Kitchen', 'left'),
    ((15.5, 25.6), '17.0', (160, 421, 750, 456), 'Bayo Rice Mills · Guaranty Trust Bank · ••6789', 'Bayo Rice Mills · Mulbos Bank · ••6789', 'left'),
    ((25.4, 31.0), '27.5', (60, 570, 732, 608), 'to BAYO RICE MILLS LTD · Guaranty Trust Bank', 'to BAYO RICE MILLS LTD · Mulbos Bank', 'center'),
    ((42.5, 50.2), '47.0', (148, 772, 500, 803), 'NWOSU), Guaranty Trust', 'NWOSU), Mulbos Bank', 'left'),
    ((42.5, 50.2), '47.0', (148, 803, 500, 833), 'Bank ••4412, for a delivery.', '••4412, for a delivery.', 'left'),
    ((49.5, 58.2), '51.0', (262, 414, 700, 452), 'Guaranty Trust Bank · ••4412', 'Mulbos Bank · ••4412', 'left'),
    ((58.0, 63.3), '60.0', (60, 570, 732, 608), 'to EMEKA NWOSU · Guaranty Trust Bank', 'to EMEKA NWOSU · Mulbos Bank', 'center'),
    ((63.0, 66.2), '64.5', (148, 742, 720, 772), 'NWOSU), Guaranty Trust Bank ••4412, for a', 'NWOSU), Mulbos Bank ••4412, for a', 'left'),
    ((65.8, 68.9), '67.3', (160, 1396, 720, 1428), 'Gas refill ₦45,000. 0123456789 Access...', 'Gas refill ₦45,000. 0123456789 Mulbos...', 'left'),
    ((68.4, 74.8), '70.0', (66, 608, 620, 642), 'Gas refill ₦45,000. 0123456789 Access,', 'Gas refill ₦45,000. 0123456789', 'left'),
    ((68.4, 74.8), '70.0', (66, 648, 400, 682), 'Musa Gas', 'Mulbos Bank, Musa Gas', 'left'),
    ((90.5, 94.5), '93.5', (66, 608, 620, 642), 'Gas refill ₦45,000. 0123456789 Access,', 'Gas refill ₦45,000. 0123456789', 'left'),
    ((90.5, 94.5), '93.5', (66, 648, 400, 682), 'Musa Gas', 'Mulbos Bank, Musa Gas', 'left'),
    ((74.3, 79.2), '76.0', (80, 462, 400, 498), 'Access Bank', 'Mulbos Bank', 'left'),
    ((79.0, 86.5), '80.0', (300, 414, 700, 452), 'Access Bank · ••6789', 'Mulbos Bank · ••6789', 'left'),
    ((86.0, 91.2), '89.0', (60, 570, 732, 608), 'to MUSA GAS LTD · Access Bank', 'to MUSA GAS LTD · Mulbos Bank', 'center'),
]


def ink_box(a, box):
    x0, y0, x1, y1 = box
    reg = a[y0:y1, x0:x1].astype(float)
    bg = np.median(np.concatenate([reg[0], reg[-1]]))
    m = np.abs(reg - bg) > 40
    ys, xs = np.nonzero(m)
    return x0 + xs.min(), y0 + ys.min(), x0 + xs.max() + 1, y0 + ys.max() + 1


@functools.lru_cache(maxsize=None)
def fit(i):
    """measure the original line once: font size and placement."""
    _, still, box, old, new, align = LINES[i]
    a = np.asarray(Image.open(ST + still + '.png').convert('L'))
    ix0, iy0, ix1, iy1 = ink_box(a, box)
    best = None
    for s10 in range(140, 420):
        s = s10 / 10
        l, t, r, b = F(round(s)).getbbox(old)
        w = r - l
        if best is None or abs(w - (ix1 - ix0)) < best[0]:
            best = (abs(w - (ix1 - ix0)), round(s))
    size = best[1]
    l, t, r, b = F(size).getbbox(old)
    # pen position so the old text's ink would start at (ix0, iy0)
    px, py = ix0 - l, iy0 - t
    return size, px, py, (ix0, iy0, ix1, iy1), (ix0 + ix1) / 2


def apply(im, src_t):
    """im: the 792x1640 screen at source time src_t. Returns a patched copy (or im untouched)."""
    todo = [i for i, L in enumerate(LINES) if L[0][0] <= src_t < L[0][1]]
    if not todo:
        return im
    a = np.asarray(im).astype(float).copy()
    g = a.mean(2)
    draws = []
    for i in todo:
        size, px, py, (ix0, iy0, ix1, iy1), cx = fit(i)
        x0, y0, x1, y1 = ix0 - 3, iy0 - 3, ix1 + 3, iy1 + 3
        # skip a frame where this screen isn't showing (the line's ink isn't where it should be)
        reg = g[y0:y1, x0:x1]
        edge = np.concatenate([g[y0 - 2, x0:x1], g[y1 + 2, x0:x1]])
        bgv = np.median(edge)
        if np.abs(reg - bgv).max() < 30 or np.std(edge) > 12:
            continue
        # text colour: the strongest ink in the old line
        diff = np.abs(reg - bgv)
        yy, xx = np.unravel_index(np.argmax(diff), diff.shape)
        col = tuple(int(v) for v in a[y0 + yy, x0 + xx])
        top, bot = a[y0 - 2, x0:x1], a[y1 + 2, x0:x1]
        for k in range(y1 - y0):
            f = k / max(1, y1 - y0 - 1)
            a[y0 + k, x0:x1] = top * (1 - f) + bot * f
        draws.append((i, size, px, py, cx, col))
    out = Image.fromarray(a.astype(np.uint8))
    d = ImageDraw.Draw(out)
    for i, size, px, py, cx, col in draws:
        new, align = LINES[i][4], LINES[i][5]
        f = F(size)
        if align == 'center':
            l, t, r, b = f.getbbox(new)
            x = cx - (r - l) / 2 - l
        else:
            x = px
        d.text((x, py), new, font=f, fill=col)
    return out
