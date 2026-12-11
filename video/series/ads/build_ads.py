#!/usr/bin/env python3
"""Build the Taskiem social ads package: per ad, clean footage and captioned cuts in 9:16 and
16:9, each captioned cut followed by the taskiem.ng end card; narration (English + Pidgin draft).

    python3 video/series/ads/build_ads.py --films <films dir> --out <pkg dir> [--zip]
"""
import argparse, json, shutil, subprocess, sys, zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))
from cards import card  # noqa: E402

COMPOSE = HERE.parent.parent / "phone" / "compose.py"
SHAPES = {"9x16": dict(canvas="1080x1920", clean=1640, capt=1400), "16x9": dict(canvas="1920x1080", clean=980, capt=900)}
END_SECONDS = 2.5
URL = "taskiem.ng"

# time = phone clock; trim = seconds to cut from the end
ADS = [
    dict(slug="01-paid-matched", film="ad-paid-matched", title="Your customer pays. Taskiem knows.", time="13:00",
         narr=[("Your customer pays. Taskiem already knows which invoice.", "Customer pay. Taskiem don already know which invoice."),
               ("The transfer lands, and the card shows the likely invoice.", "Money enter, and the card show the invoice wey fit am."),
               ("One tap on Match, for the same amount.", "Just tap Match, because the amount be the same."),
               ("Matched. The chat says it is now paid.", "E don match. The chat talk say e don pay."),
               ("Open Invoices, and it shows Paid.", "Open Invoices, e don show Paid.")]),
    dict(slug="02-sold-in-chat", film="ad-sold-in-chat", title="Sold in the chat.", time="13:00", trim=0.8,
         narr=[("A customer's message becomes an order card.", "Customer message turn to order card."),
               ("Two jollof rice, one zobo, eighty-five hundred naira. Ready.", "Two jollof rice, one zobo, eighty-five hundred naira. E ready."),
               ("One tap, and Ada confirms the order.", "One tap, Ada don confirm the order."),
               ("Then Ada records the sale from Taskiem.", "Then Ada go record the sale for Taskiem."),
               ("She adds the items, then taps Next.", "She add the items, then she tap Next."),
               ("She picks Transfer and records the sale.", "She pick Transfer and record the sale."),
               ("The sale lands in the chat, with a receipt.", "The sale show for the chat, with receipt."),
               ("Send receipt shares it with the customer.", "Send receipt go share am with the customer.")]),
    dict(slug="03-stop-chasing", film="ad-stop-chasing", title="Stop chasing.", time="13:00",
         narr=[("Stop chasing customers for money. Send an invoice.", "No dey chase customer for money again. Send invoice."),
               ("Open tools, then Invoices, then New invoice.", "Open tools, then Invoices, then New invoice."),
               ("Add the customer, their number and the amount.", "Put the customer, their number and the amount."),
               ("Tap Send it. They get the invoice by SMS.", "Tap Send it. Dem go get the invoice by SMS."),
               ("Later, their transfer arrives, and Taskiem asks: is this it?", "Later their transfer enter, and Taskiem ask: na this one?"),
               ("One tap on Yes, and the invoice is paid.", "One tap for Yes, the invoice don pay.")]),
    dict(slug="04-where-money-went", film="ad-where-money-went", title="Where did the money go?", time="23:58",
         narr=[("Where did the money go? Ask your Taskiem chat.", "Where the money go? Ask your Taskiem chat."),
               ("Monday's card: money in, money out, leaks found.", "Monday card: money wey enter, money wey comot, leak wey dem find."),
               ("Above it, Taskiem found a leak in your fees.", "For up, Taskiem find leak for your fees."),
               ("Ada taps Recovered. The money came back.", "Ada tap Recovered. The money don come back."),
               ("The sheet holds the amount. Tap Close the leak.", "The sheet get the amount. Tap Close the leak."),
               ("Closed, with who and when. Undo stays for twenty-four hours.", "E don close, with who and when. Undo dey for twenty-four hours.")]),
    dict(slug="05-beside-whatsapp", film="ad-beside-whatsapp", title="Works alongside your chats.", time="13:00",
         narr=[("Your customers chat. Taskiem watches the shop beside them.", "Your customers dey chat. Taskiem dey watch the shop beside dem."),
               ("Chiamaka asks. Taskiem has news for Ada too.", "Chiamaka ask question. Taskiem get news for Ada too."),
               ("Rice is running low. Reorder is one tap.", "Rice don almost finish. Reorder na one tap."),
               ("The order to Bayo is ready: twenty bags of rice.", "The order for Bayo don ready: twenty bags of rice.")]),
]


def run(cmd):
    subprocess.run([str(c) for c in cmd], check=True)


def compose(frames, out, shape, captions, time):
    s = SHAPES[shape]
    run(["python3", COMPOSE, "--frames", frames, "--out", out, "--canvas", s["canvas"],
         "--phone-height", s["capt"] if captions else s["clean"], "--theme", "light", "--time", time] + (["--captions"] if captions else []))


def trim(src, dst, seconds):
    out = float(subprocess.check_output(["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", str(src)]))
    run(["ffmpeg", "-loglevel", "error", "-y", "-i", src, "-t", f"{out - seconds:.3f}", "-c:v", "libx264", "-crf", "17", "-pix_fmt", "yuv420p", dst])


def join(a, b, out):
    run(["ffmpeg", "-loglevel", "error", "-y", "-i", a, "-i", b, "-filter_complex",
         "[0:v]fps=30,format=yuv420p[a];[1:v]fps=30,format=yuv420p[b];[a][b]concat=n=2:v=1:a=0[v]", "-map", "[v]",
         "-c:v", "libx264", "-crf", "17", "-movflags", "+faststart", out])


def end_card(out_dir):
    cards = {}
    for shape, s in SHAPES.items():
        w, h = (int(v) for v in s["canvas"].split("x"))
        png = out_dir / f"end-card-{shape}.png"
        card(str(png), (w, h), "Taskiem", "Run your business *beside* your chats", "Orders, stock, money and staff, taken care of.",
             dark=True, footer="taskiem")
        from PIL import Image, ImageDraw, ImageFont
        from cards import font, LIME
        img = Image.open(png)
        dr = ImageDraw.Draw(img)
        fu = font("InterTight-700.ttf", int(min(w, h) * 0.105))
        pad = int(w * (0.1 if h >= w else 0.08))
        dr.text((pad, int(h * (0.76 if h >= w else 0.8))), URL, font=fu, fill=LIME, anchor="ls")
        img.save(png)
        mp4 = out_dir / f"end-card-{shape}.mp4"
        run(["ffmpeg", "-loglevel", "error", "-y", "-loop", "1", "-framerate", "30", "-t", END_SECONDS, "-i", png,
             "-vf", "fade=t=in:st=0:d=0.3,format=yuv420p", "-c:v", "libx264", "-crf", "17", mp4])
        cards[shape] = mp4
    return cards


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--films", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--zip", action="store_true")
    a = ap.parse_args()
    out = Path(a.out)
    out.mkdir(parents=True, exist_ok=True)
    films = Path(a.films)
    cards = end_card(out)
    for ad in ADS:
        d = out / ad["slug"]
        d.mkdir(exist_ok=True)
        frames = films / ad["film"]
        cues = json.load(open(frames / "cues.json"))
        for shape in SHAPES:
            for captions in (False, True):
                raw = d / f"_raw-{shape}-{'c' if captions else 'n'}.mp4"
                compose(frames, raw, shape, captions, ad["time"])
                cut = raw
                if ad.get("trim"):
                    cut = d / f"_cut-{shape}-{'c' if captions else 'n'}.mp4"
                    trim(raw, cut, ad["trim"])
                if captions:
                    join(cut, cards[shape], d / f"ad-{shape}-captioned-with-endcard.mp4")
                else:
                    shutil.copy(cut, d / f"footage-{shape}.mp4")
        for f in d.glob("_*.mp4"):
            f.unlink()
        say = [c for c in cues["cues"] if c.get("kind") == "say"]
        times = [round(c["t"], 1) for c in say]
        lines = [f"# {ad['title']}", "", f"Footage {cues['frames'] / cues['fps'] - ad.get('trim', 0):.1f} s, then the {END_SECONDS} s end card ({URL}).", "",
                 "One narration line per caption. A native Pidgin speaker must check the Pidgin.", "",
                 "| Start | English | Nigerian Pidgin (draft) |", "| --- | --- | --- |"]
        for i, (en, pcm) in enumerate(ad["narr"]):
            lines.append(f"| {times[i] if i < len(times) else ''} s | {en} | {pcm} |")
        (d / "narration.md").write_text("\n".join(lines) + "\n")
    (out / "README.md").write_text(README)
    if a.zip:
        z = out.parent / "ads-taskiem.zip"
        with zipfile.ZipFile(z, "w", zipfile.ZIP_STORED) as zf:
            for p in sorted(out.rglob("*")):
                if p.is_file() and p.suffix != ".png":
                    zf.write(p, Path("ads-taskiem") / p.relative_to(out))
        print(z)


README = """# Taskiem social ads (five)

Each folder is one ad, 15 to 26 seconds of the real app in a phone:

| File | What it is |
| --- | --- |
| `ad-9x16-captioned-with-endcard.mp4` | Vertical (Reels, TikTok, Status, Shorts) with captions and the taskiem.ng end card; silent |
| `ad-16x9-captioned-with-endcard.mp4` | The same, widescreen (YouTube, LinkedIn, X) |
| `footage-9x16.mp4`, `footage-16x9.mp4` | The app in a phone, no captions, no end card, no sound, for your own editing |
| `narration.md` | One line per caption, English and a Nigerian Pidgin draft; record the voice over the captioned cut |

`end-card-9x16.mp4` and `end-card-16x9.mp4` (2.5 s, taskiem.ng) are at the top level.

## Notes
- Every step shown is a real button in the current phone app. Names, amounts and invoices are stand-in data.
- Nothing shows paying someone or payroll. Do not add claims about hours saved or customer numbers.
- The Pidgin is a draft; a native speaker must check it before it is recorded.
- Add your own music and the narrator's voice; the files have no sound.
"""

if __name__ == "__main__":
    main()
