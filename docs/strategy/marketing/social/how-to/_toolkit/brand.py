"""Shared brand drawing helpers for the Taskiem ad renders."""
from PIL import Image, ImageDraw, ImageFont, ImageFilter

W_DIR = "/tmp/claude-0/s/831663079174/scratchpad/work"
PINE = (13, 59, 46)
LIME = (200, 241, 105)
WHITE = (255, 255, 255)
MIST = (241, 244, 239)

_F = {}


def font(kind, size):
    key = (kind, size)
    if key not in _F:
        path = {
            "xb": f"{W_DIR}/fonts/PJS-ExtraBold.ttf",
            "b": f"{W_DIR}/fonts/PJS-Bold.ttf",
            "m": f"{W_DIR}/fonts/PJS-Medium.ttf",
            "mono": "/usr/share/fonts/truetype/jetbrains-mono/JetBrainsMono-Medium.ttf",
            "monob": "/usr/share/fonts/truetype/jetbrains-mono/JetBrainsMono-Bold.ttf",
        }[kind]
        _F[key] = ImageFont.truetype(path, size)
    return _F[key]


def wordmark(width, reversed_=True):
    im = Image.open(f"{W_DIR}/{'wm_rev' if reversed_ else 'wm'}.png").convert("RGBA")
    h = round(im.height * width / im.width)
    return im.resize((width, h), Image.LANCZOS)


def wrap(draw, text, fnt, max_w):
    words, lines, cur = text.split(), [], ""
    for w in words:
        t = (cur + " " + w).strip()
        if draw.textlength(t, font=fnt) <= max_w:
            cur = t
        else:
            lines.append(cur)
            cur = w
    if cur:
        lines.append(cur)
    return lines


def headline(draw, xy, text, fnt, fill=WHITE, max_w=900, leading=1.08, lime_dot=True):
    """Draw a wrapped headline; a final full stop becomes a round lime dot."""
    x, y = xy
    dot = lime_dot and text.endswith(".")
    body = text[:-1] if dot else text
    lines = wrap(draw, body + ("  " if dot else ""), fnt, max_w)
    lh = round(fnt.size * leading)
    for i, ln in enumerate(lines):
        ln = ln.rstrip()
        draw.text((x, y + i * lh), ln, font=fnt, fill=fill)
        if dot and i == len(lines) - 1:
            lw = draw.textlength(ln, font=fnt)
            r = round(fnt.size * 0.11)
            asc, desc = fnt.getmetrics()
            cy = y + i * lh + asc - r
            cx = x + lw + r + round(fnt.size * 0.06)
            draw.ellipse((cx - r, cy - r, cx + r, cy + r), fill=LIME)
    return y + len(lines) * lh


def shadow_layer(size, boxes, radius=28, blur=30, alpha=110):
    sh = Image.new("RGBA", size, (0, 0, 0, 0))
    d = ImageDraw.Draw(sh)
    for b in boxes:
        d.rounded_rectangle(b, radius=radius, fill=(0, 0, 0, alpha))
    return sh.filter(ImageFilter.GaussianBlur(blur))


def pine_glow_bg(w, h):
    """Pine background with a faint lime glow at the top right."""
    bg = Image.new("RGB", (w, h), PINE)
    glow = Image.new("L", (w, h), 0)
    d = ImageDraw.Draw(glow)
    r = int(w * 0.75)
    d.ellipse((w - r * 0.9, -r * 1.1, w + r * 1.1, r * 0.9), fill=34)
    glow = glow.filter(ImageFilter.GaussianBlur(w * 0.22))
    lime = Image.new("RGB", (w, h), LIME)
    return Image.composite(lime, bg, glow)


NAIRA_FONT = {"xb": "Inter-ExtraBold", "b": "Inter-Bold", "m": "Inter-Medium",
              "mono": "Inter-Medium", "monob": "Inter-Bold"}


def _naira_font(fnt):
    kind = next((k for (k, s), v in _F.items() if v is fnt), "b")
    return ImageFont.truetype(f"/usr/share/fonts/opentype/inter/{NAIRA_FONT[kind]}.otf", fnt.size)


def text_n(draw, xy, text, fnt, fill):
    """Draw text, using Inter for the naira sign (the brand fonts lack it)."""
    x, y = xy
    nf = None
    for i, part in enumerate(text.split("₦")):
        if i:
            nf = nf or _naira_font(fnt)
            draw.text((x, y), "₦", font=nf, fill=fill)
            x += draw.textlength("₦", font=nf)
        draw.text((x, y), part, font=fnt, fill=fill)
        x += draw.textlength(part, font=fnt)
    return x
