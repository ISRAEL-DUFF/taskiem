#!/usr/bin/env python3
"""Build the Berrybowl Kitchen pitch package: one captioned video (9:16 and 16:9) with chapter cards,
clean footage per chapter, narration (English + Pidgin draft) and a README.

    python3 video/berrybowl/build_pitch.py --films <films dir> --clips <web clips dir> --work <scratch dir> \
        --out <package dir> [--zip <file.zip>] [--stage plan|derive|compose|assemble|docs]

Inputs
  * app chapters: <films>/<name>/f00000.png ... + cues.json (written by mobile/test/film.dart)
  * web chapters: phone-sized web recordings (<clips>/*.mp4); the page is cropped out of the recording and
    set between the phone's status bar and gesture bar, so it sits in the same drawn phone as the app films.
Each chapter is a list of removed ranges (CUTS, in source seconds) and a caption list; the script re-times
the cues and captions, renders clean footage and captioned footage with video/phone/compose.py, and joins
the captioned chapters with the cards (video/series/cards.py).
"""
import argparse, json, math, os, shutil, subprocess, sys, zipfile
from multiprocessing import Pool
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "series"))
from cards import card, font, LIME  # noqa: E402

COMPOSE = HERE.parent / "phone" / "compose.py"
FPS = 30
SHAPES = {"9x16": dict(canvas="1080x1920", clean=1640, capt=1400), "16x9": dict(canvas="1920x1080", clean=980, capt=900)}
CARD_SECONDS = 2.0
INTRO_SECONDS = 3.0
OUTRO_SECONDS = 3.5
URL = "taskiem.ng"
WORDS_PER_SECOND = 2.6   # narration must fit this
# web recordings: where the phone's screen sits inside the 1080x1920 clip (x, y, w, h)
WEB_CROP = (192, 36, 694, 1500)
SCREEN_PX = (780, 1688)  # 390 x 844 points at 2 px per point
STATUS_PX, GESTURE_PX = 94, 48

CH1_WHO = "Chiamaka · Berrybowl Kitchen"
BISI = "Bisi · Berrybowl Kitchen"

# ---------------------------------------------------------------------------------------------------------
# Chapters. cuts: (from, to[, hold seconds]) removed from the source, in source seconds; a hold repeats the
# last picture before the cut for that long (so a tap ring finishes on the screen it was drawn on).
# captions: (source second, who or None, caption, English narration, Pidgin narration (draft))
# ---------------------------------------------------------------------------------------------------------
CHAPTERS = [
    dict(id="ch1-customer-orders-web", kind="web", src="ch1-customer-order.mp4", time="23:02", part=1,
         cuts=[(1.0, 2.0), (14.6, 16.2), (22.2, 23.3), (42.4, 44.0), (51.8, 54.05)],
         captions=[
             (0.0, CH1_WHO, "Chiamaka opens Berrybowl Kitchen's own web page on her phone.",
              "Chiamaka opens the Berrybowl Kitchen page.", "Chiamaka open Berrybowl Kitchen page for her phone."),
             (4.26, None, "She taps the Berry Layer Parfait Set to see its sizes.",
              "She taps the Berry Layer Parfait Set.", "She tap the Berry Layer Parfait Set."),
             (8.3, None, "She picks Medium, then taps Add to bag.",
              "She picks Medium and adds it to her bag.", "She pick Medium and add am to her bag."),
             (14.0, None, "In Your bag she taps One more, so she has two.",
              "In her bag, she adds one more.", "For her bag, she add one more."),
             (19.0, None, "She taps Checkout to give her order details.",
              "Then checkout.", "Then she go checkout."),
             (21.49, None, "She chooses Delivery, then her area, Lekki Phase 1.",
              "She picks delivery, to Lekki Phase 1.", "She pick delivery, for Lekki Phase 1."),
             (26.44, None, "Her area shows its ₦1,500 delivery fee. She types her address.",
              "The delivery fee shows. She types her address.", "The delivery fee show. She type her address."),
             (31.37, None, "She types her name and her phone number on the form.",
              "She adds her name and phone number.", "She put her name and phone number."),
             (36.61, None, "Under When do you pay?, she chooses Now to pay online.",
              "She chooses to pay now, online.", "She choose to pay now, online."),
             (39.44, None, "She taps the Pay button to send her order.",
              "She sends the order.", "She send the order."),
             (44.73, None, "Berrybowl has her order. She taps Pay by bank transfer.",
              "Berrybowl has her order. She picks bank transfer.", "Berrybowl don get her order. She pick bank transfer."),
             (50.03, None, "She gets a one-time account number made for this order.",
              "She gets a one-time account number for this order.", "She get one-time account number for this order."),
         ]),
    dict(id="ch2-customer-app-order-and-wallet", kind="app", src="berrybowl-ch2-customer-app", time="13:00", part=2,
         cuts=[(0.8, 2.0), (9.6, 10.8), (12.4, 13.5), (16.1, 16.9), (25.5, 26.6), (33.4, 36.4), (41.5, 42.7), (50.3, 52.2),
               (65.0, 99.0)],
         captions=[
             (0.0, CH1_WHO, "Chiamaka wants a parfait delivered. On You, she taps Discover.",
              "Chiamaka wants a parfait. She opens Discover.", "Chiamaka want parfait. She open Discover."),
             (3.9, None, "She types Berrybowl in the search box to find the shop.",
              "She searches for Berrybowl.", "She search for Berrybowl."),
             (7.63, None, "She opens Berrybowl Kitchen's page, then taps Their shop.",
              "She opens the shop, then Their shop.", "She open the shop, then Their shop."),
             (12.83, None, "She taps Berry Layer Parfait Set and picks the Medium size.",
              "She picks the parfait, size Medium.", "She pick the parfait, size Medium."),
             (16.53, None, "Plus makes two, ₦11,000. She taps Add to bag, then Back.",
              "Two parfaits, eleven thousand naira, in the bag.", "Two parfait, eleven thousand naira, for the bag."),
             (21.53, None, "She taps View bag, then Check out, ₦11,000.",
              "She views the bag and checks out.", "She view the bag and check out."),
             (26.13, None, "She chooses Deliver it to me, then Lekki Phase 1, ₦1,500.",
              "Delivery to Lekki Phase 1.", "Delivery to Lekki Phase 1."),
             (29.93, None, "She types her address. The form says she pays when she orders.",
              "She types her address. She pays when she orders.", "She type address. She go pay as she order."),
             (35.4, None, "The total is ₦12,500. She taps Place order.",
              "Total: twelve thousand five hundred.", "Total na twelve thousand five hundred."),
             (38.9, None, "She taps Orders and opens her Berrybowl order.",
              "She opens her order from Orders.", "She open her order from Orders."),
             (44.1, None, "Beside Pay ₦12,500 is Pay from my wallet. She taps it.",
              "Beside Pay is Pay from my wallet.", "Beside Pay na Pay from my wallet."),
             (47.4, None, "The sheet shows ₦12,500 from her wallet, arriving at once.",
              "Paid at once, with no fee.", "E comot sharp-sharp, no fee."),
             (52.2, None, "She taps Pay, then types her PIN on the app's own keypad.",
              "She taps Pay, then enters her PIN.", "She tap Pay, then put her PIN."),
             (57.37, None, "The receipt says Transfer successful. She taps Done.",
              "The receipt says Transfer successful.", "The receipt talk say Transfer successful."),
             (60.97, None, "The order shows ₦12,500 paid, with no Pay buttons left.",
              "The order now shows paid.", "The order now show paid."),
         ]),
    dict(id="ch2-pay-by-transfer", kind="app", src="berrybowl-ch2-pay-by-transfer", time="13:04", part=2,
         cuts=[(0.9, 1.9), (20.6, 26.6), (35.4, 99.0)],
         captions=[
             (0.0, CH1_WHO, "Chiamaka opens her Berrybowl Kitchen chat from You to pay.",
              "She opens the Berrybowl Kitchen chat to pay.", "She open the Berrybowl Kitchen chat to pay."),
             (4.4, None, "The order card shows ₦12,500 due, with two ways to pay.",
              "Twelve thousand five hundred is due.", "Twelve thousand five hundred naira due."),
             (7.0, None, "She taps Pay by transfer to get an account number.",
              "She picks Pay by transfer.", "She pick Pay by transfer."),
             (9.9, None, "The card shows the bank, number and name, each with Copy.",
              "It gives the bank, number and name.", "E give the bank, number and name."),
             (12.9, None, "It gives the exact amount and how long it lasts.",
              "The exact amount, and its time limit.", "The exact amount, and the time limit."),
             (15.7, None, "She taps Copy, and the app confirms Account number copied.",
              "She copies the number.", "She copy the number."),
             (18.2, None, "The card follows the payment by itself, waiting for her transfer.",
              "The card watches for her transfer by itself.", "The card dey watch for her transfer by itself."),
             (28.8, None, "The transfer arrives, and the card shows Paid with the time.",
              "The transfer arrives. The card shows Paid.", "The transfer enter. The card show Paid."),
             (31.8, None, "The order card then shows Paid, and its pay buttons are gone.",
              "The order card shows Paid too.", "The order card show Paid too."),
         ]),
    dict(id="ch3-money-matched", kind="web", src="ch4-money.mp4", time="23:05", part=3,
         cuts=[(8.0, 14.4)],
         captions=[
             (0.0, BISI, "Bisi opens Orders, where Chiamaka's order is waiting.",
              "Bisi opens Orders. Chiamaka's order is waiting.", "Bisi open Orders. Chiamaka order dey wait."),
             (4.05, None, "It shows ₦12,500, Waiting for payment. Bisi taps Refresh.",
              "Waiting for payment. Bisi refreshes.", "Dem dey wait for payment. Bisi refresh."),
             (15.4, None, "Taskiem matches the transfer to her order by itself.",
              "Taskiem matches the transfer to the order.", "Taskiem match the transfer by itself."),
             (18.2, None, "The order now reads New and paid. Bisi opens it.",
              "The order is New, and paid. Bisi opens it.", "The order don New, e don pay. Bisi open am."),
             (22.2, None, "Money matched: ₦12,500, paid into the account number given for this order.",
              "Money matched: twelve thousand five hundred naira.", "Money matched: twelve thousand five hundred naira."),
             (28.3, None, "Taskiem also tells Bisi in her own Taskiem chat.",
              "Taskiem also tells her in her chat.", "Taskiem also tell her for her chat."),
             (31.138, None, "The receipt RCT-2026-0001 arrives: Received ₦12,500 from Chiamaka Eze.",
              "The receipt arrives: received from Chiamaka Eze.", "The receipt enter: money from Chiamaka Eze."),
         ]),
    dict(id="ch4-order-card", kind="app", src="berrybowl-ch5-order-card", time="13:10", part=4,
         cuts=[],
         captions=[
             (0.0, BISI, "A web order from Chiamaka arrives in the Taskiem chat.",
              "Chiamaka's web order arrives in the chat.", "Chiamaka web order enter the chat."),
             (3.2, None, "The card shows the order, ₦12,500 paid, with Decline and Accept.",
              "The card shows it paid, with Decline and Accept.", "E don pay. Decline and Accept dey the card."),
             (6.8, None, "Bisi taps Accept, then confirms on the sheet with Approve.",
              "Bisi taps Accept, then Approve.", "Bisi tap Accept, then Approve."),
             (11.6, None, "The card now reads Accepted, with an Assign rider button.",
              "The card now says Accepted.", "The card now talk say Accepted."),
             (15.6, None, "Bisi taps Assign rider and picks Kunle from the riders.",
              "She assigns a rider, Kunle.", "She assign rider, Kunle."),
             (20.8, None, "Tap Give to Kunle. The order is offered to him.",
              "The order is offered to Kunle.", "Dem offer the order to Kunle."),
         ]),
    dict(id="ch4-back-office-web", kind="web", src="ch3-back-office.mp4", time="23:06", part=4,
         cuts=[(4.6, 5.6), (13.9, 15.4), (22.8, 24.3), (28.6, 29.7), (31.8, 34.2), (39.5, 42.5), (48.2, 51.0), (52.0, 53.4),
               (57.0, 61.5), (66.2, 92.2), (94.2, 97.8), (102.5, 103.7)],
         captions=[
             (0.4, BISI, "Bisi opens Menu, then Approvals. Chiamaka's paid order is waiting.",
              "Bisi opens Approvals. A paid order is waiting.", "Bisi open Approvals. Paid order dey wait."),
             (6.0, None, "The card lists the items, delivery area and Paid: Yes.",
              "The card lists the items and says Paid: Yes.", "The card list the items and talk say Paid: Yes."),
             (10.0, None, "Bisi taps Approve, then Confirm. The order is accepted.",
              "Bisi approves. The order is accepted.", "Bisi approve. The order don accept."),
             (16.4, "Sam · Berrybowl Kitchen", "Sam, the shift manager, taps Orders, then Open orders, on Home.",
              "Sam opens Orders, then Open orders.", "Sam open Orders, then Open orders."),
             (21.55, None, "Chiamaka's order is listed as accepted, ready for a rider.",
              "The order is accepted, ready for a rider.", "The order don accept, e ready for rider."),
             (26.6, BISI, "Bisi taps Orders and opens Chiamaka's order, now Accepted.",
              "Bisi opens the order, now Accepted.", "Bisi open the order, e don Accepted."),
             (33.2, None, "No rider has it yet. Bisi taps Offer to a free rider.",
              "No rider has it yet. She offers it to one.", "No rider get am yet. She offer am to one."),
             (38.3, None, "The card says Offered to Ibrahim, the rider for Lekki Phase 1.",
              "It is offered to Ibrahim, the Lekki Phase 1 rider.", "Dem offer am to Ibrahim, the Lekki Phase 1 rider."),
             (46.95, None, "The Delivery card shows Accepted, with Ibrahim's name and fee.",
              "The Delivery card now shows Accepted.", "The Delivery card now show Accepted."),
             (54.6, None, "The card adds Picked up, with the time.",
              "The card adds Picked up.", "The card add Picked up."),
             (62.7, None, "The card adds At the door, with the time.",
              "Then At the door.", "Then At the door."),
             (92.6, None, "The card adds Delivered, with the photo from the door.",
              "The card adds Delivered, with the photo.", "The card add Delivered, with the photo."),
             (100.55, None, "The order's status at the top now reads Completed.",
              "The order now reads Completed.", "The order now read Completed."),
             (104.9, "Chiamaka · Berrybowl Kitchen", "On Chiamaka's phone, her order page now says it is complete.",
              "Her order page now says it is complete.", "Her order page talk say e don complete."),
             (108.0, None, "She taps 5 to rate the delivery. Only Berrybowl Kitchen sees it.",
              "She rates the delivery five. Only the shop sees it.", "She rate the delivery five. Only the shop go see am."),
         ]),
    dict(id="ch5-counter-sale-handover", kind="app", src="berrybowl-ch5-record-sale-handover", time="14:00", part=5,
         cuts=[(0.6, 1.8), (23.95, 28.0, 0.65), (30.3, 31.8), (33.3, 34.3)],
         captions=[
             (0.0, "Tunde · Berrybowl Kitchen", "A customer pays at the counter. Tunde opens the tools.",
              "A customer pays at the counter. Tunde opens the tools.", "Customer pay for counter. Tunde open the tools."),
             (5.2, None, "Tunde is the cashier, so Sell is there. He taps it.",
              "Tunde is the cashier, so Sell is there.", "Tunde na cashier, so Sell dey there."),
             (9.0, None, "For the parfait he taps Choose, then Medium for ₦5,500.",
              "He picks the parfait, size Medium.", "He pick the parfait, size Medium."),
             (14.0, None, "He adds one Charcoal Grilled Guinea Fowl at ₦9,500.",
              "He adds one Charcoal Grilled Guinea Fowl.", "He add one Charcoal Grilled Guinea Fowl."),
             (17.6, None, "Two things, ₦15,000 in the bar. Tap Next.",
              "Fifteen thousand naira. Next.", "Fifteen thousand naira. Next."),
             (20.8, None, "Tunde picks Transfer, as the customer paid, then Record the sale.",
              "He picks Transfer, then records the sale.", "He pick Transfer, then record the sale."),
             (28.0, None, "The sale lands in the chat as a card, with Send receipt.",
              "The sale lands in the chat, Send receipt.", "The sale enter the chat, Send receipt."),
             (32.6, "Sam · Berrybowl Kitchen", "At closing, Sam the shift manager opens the tools.",
              "At closing, Sam opens the tools.", "As dem dey close, Sam open the tools."),
             (37.4, None, "Handover is a shift manager tool. Sam taps it.",
              "Handover is a shift manager tool.", "Handover na shift manager tool."),
             (41.0, None, "Taskiem adds up the shift: ₦186,500 in 14 sales.",
              "Taskiem adds up the shift for him.", "Taskiem add up the shift for am."),
             (44.0, None, "Sam counts the drawer and types the cash he finds.",
              "Sam counts the cash drawer.", "Sam count the cash for drawer."),
             (46.47, None, "It reads ₦500 short of the cash sold. Tap Hand over.",
              "It reads five hundred naira short.", "E show say five hundred naira short."),
             (50.33, None, "The sheet says Handed over, then closes back to the chat.",
              "It says Handed over.", "E talk say Handed over."),
         ]),
    dict(id="ch5-briefing-stock", kind="app", src="berrybowl-ch5-briefing-stock", time="08:00", part=5,
         cuts=[(2.2, 2.8), (5.4, 5.9), (8.6, 9.1), (11.8, 12.4), (17.6, 18.4), (24.4, 25.4)],
         captions=[
             (0.0, BISI, "At 8am, Bisi opens Taskiem and the morning briefing is there.",
              "At 8am, Bisi's briefing is ready.", "By 8am, Bisi briefing don ready."),
             (3.6, None, "Yesterday's sales with the week's bars, and what is owed.",
              "Yesterday's sales, and what is owed.", "Yesterday sales, and wetin dem dey owe."),
             (7.0, None, "Tiles show what is low and the deliveries going out today.",
              "What is low, and today's deliveries.", "Wetin low, and today delivery."),
             (10.2, None, "Below it, a card says Vanilla Greek Yoghurt is running low.",
              "A card says the yoghurt is running low.", "Card say yoghurt don almost finish."),
             (14.0, None, "Ikeja Dairy Supplies is the supplier. Tap Reorder 24.",
              "Ikeja Dairy Supplies. Tap Reorder.", "Ikeja Dairy Supplies. Tap Reorder."),
             (16.4, None, "The supplier's price list opens, with 24 cups in the order.",
              "The price list opens, with twenty-four cups.", "The price list open, with twenty-four cups."),
             (20.4, None, "The bar shows ₦21,600 for one item. Tap Review order.",
              "Review the order.", "Review the order."),
             (22.8, None, "Twenty-four cups at ₦900 comes to ₦21,600. Tap Place order.",
              "Twenty-four cups come to twenty-one thousand six hundred naira.", "Twenty-four cups na twenty-one thousand six hundred naira."),
             (27.6, None, "The order is sent, and the low-stock card clears from the chat.",
              "The order is sent. The card clears.", "Order don go. The card don clear."),
         ]),
    dict(id="ch5-money-cards", kind="app", src="berrybowl-ch5-money-cards", time="08:30", part=5,
         cuts=[], mask_iswallet=True,
         captions=[
             (0.0, BISI, "On Monday morning, Bisi's Taskiem chat holds last week's money card.",
              "Monday morning: last week's money card.", "Monday morning: last week money card."),
             (3.8, None, "The card shows money in, money out, and leaks found.",
              "Money in, money out, and leaks found.", "Money wey enter, money wey comot, and leaks."),
             (7.0, None, "Above it, Taskiem found a leak: ₦1,500 more in fees.",
              "Taskiem found a leak in the fees.", "Taskiem find leak for the fees."),
             (10.6, None, "On the leak card, Bisi taps Recovered, for ₦1,500.",
              "She taps Recovered.", "She tap Recovered."),
             (13.4, None, "The sheet already holds ₦1,500. Tap Close the leak.",
              "Close the leak.", "Close the leak."),
             (15.8, None, "Closed, with who and when. Undo stays for 24 hours.",
              "It is closed, with who and when.", "E don close, with who and when."),
         ]),
]

CARDS = {
    "intro": ("Berrybowl Kitchen", "Run a kitchen from the *first order* to the last", "A fresh-fruit parfait and grill shop in Lagos."),
    1: ("Chapter 1 of 5", "The customer *orders*", "Chiamaka orders on the shop's own web page."),
    2: ("Chapter 2 of 5", "The customer *pays*", "In the Taskiem chat app: from her wallet, or by transfer."),
    3: ("Chapter 3 of 5", "The money *arrives*", "The transfer matches her order, and the receipt reaches the owner's chat."),
    4: ("Chapter 4 of 5", "Your team takes it *from there*", "Accept, offer to a rider, follow it to Completed."),
    5: ("Chapter 5 of 5", "The rest of the *business*", "Counter sales, handover, the morning briefing, stock and money cards."),
}
CARD_NARR = {
    "intro": ("Berrybowl Kitchen, first order to last.", "Berrybowl Kitchen, first order to last."),
    1: ("The customer orders.", "The customer dey order."),
    2: ("The customer pays.", "The customer dey pay."),
    3: ("The money arrives.", "The money don enter."),
    4: ("Your team takes over.", "Your team go take over."),
    5: ("The rest of the business.", "The rest of the business."),
    "outro": ("Run your business beside your chats.", "Run your business beside your chats."),
}


def run(cmd, **kw):
    subprocess.run([str(c) for c in cmd], check=True, **kw)


def probe_dur(p):
    return float(subprocess.check_output(["ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", str(p)]))


# ------------------------------------------------------------------ re-timing --------------------------------
class Timeline:
    """Kept frame ranges (and repeated-picture holds) of a source of [n] frames, given the removed ranges."""

    def __init__(self, n, cuts):
        self.n = n
        cuts = sorted(cuts, key=lambda c: c[0])
        self.segs = []      # ("range", a, b, new0) | ("hold", frame, count, new0)
        pos, new = 0, 0
        self.cutpoints = []  # (a_f, b_f, new frame at the cut)
        for c in cuts:
            a, b = round(c[0] * FPS), min(n, round(c[1] * FPS))
            hold = round(c[2] * FPS) if len(c) > 2 else 0
            if a > pos:
                self.segs.append(("range", pos, a, new))
                new += a - pos
            self.cutpoints.append((a, b, new))
            if hold:
                self.segs.append(("hold", max(a - 1, 0), hold, new))
                new += hold
            pos = max(pos, b)
        if pos < n:
            self.segs.append(("range", pos, n, new))
            new += n - pos
        self.total = new

    def frames(self):
        out = []
        for s in self.segs:
            if s[0] == "range":
                out += list(range(s[1], s[2]))
            else:
                out += [s[1]] * s[2]
        return out

    def map(self, t):
        """New time for source time [t]; a time inside a removed range goes to the cut point (start of it)."""
        f = t * FPS
        for a, b, newf in self.cutpoints:
            if a <= f < b:
                return newf / FPS
        for s in self.segs:
            if s[0] == "range" and s[1] <= f < s[2]:
                return (s[3] + f - s[1]) / FPS
        return self.total / FPS

    def removed(self, t):
        f = t * FPS
        return any(a <= f < b for a, b, _ in self.cutpoints)

    def boundaries(self):
        """New times at which the picture jumps."""
        return [s[3] / FPS for s in self.segs[1:] if s[0] == "range"]


def build_cues(ch, tl, src_cues):
    """The film's cues re-timed to the shortened film; captions replaced by this chapter's captions."""
    out = []
    bounds = tl.boundaries()
    for c in src_cues:
        if c["kind"] == "say":
            continue
        t = c["t"]
        if c["kind"] == "keyboard":
            d = dict(c)
            d["t"] = tl.map(t)
            out.append(d)
            continue
        if tl.removed(t):
            continue
        d = dict(c)
        d["t"] = tl.map(t)
        if c["kind"] in ("tap", "drag"):
            life = 0.62 if c["kind"] == "tap" else c.get("seconds", 0.9) + 0.4
            for bnd in bounds:
                if d["t"] + 0.05 < bnd < d["t"] + life - 0.05:
                    print(f"  WARNING {ch['id']}: a {c['kind']} at {d['t']:.2f} s is cut by a jump at {bnd:.2f} s", file=sys.stderr)
        out.append(d)
    for i, (t, who, text, _en, _pcm) in enumerate(ch["captions"]):
        cue = dict(kind="say", t=round(tl.map(t), 3), text=text)
        if who:
            cue["who"] = who
        out.append(cue)
    out.sort(key=lambda c: (c["t"], 0 if c["kind"] == "keyboard" else 1))
    return out


def check(ch, cues, total):
    say = [c for c in cues if c["kind"] == "say"]
    issues = []
    for i, c in enumerate(say):
        end = say[i + 1]["t"] if i + 1 < len(say) else total
        dur = end - c["t"]
        nw = len(c["text"].split())
        en, pcm = ch["captions"][i][3], ch["captions"][i][4]
        if not 8 <= nw <= 12:
            issues.append(f"caption {i + 1}: {nw} words")
        if dur < 2.0:
            issues.append(f"caption {i + 1}: only {dur:.2f} s")
        for lbl, txt in (("English", en), ("Pidgin", pcm)):
            if len(txt.split()) > dur * WORDS_PER_SECOND:
                issues.append(f"caption {i + 1}: {lbl} narration {len(txt.split())} words in {dur:.1f} s")
    return issues


# ------------------------------------------------------------------ web frames -------------------------------
def pad_frame(job):
    """One web picture, set between the status bar and the gesture bar of a 780 x 1688 phone screen."""
    src, dst = job
    im = np.asarray(Image.open(src).convert("RGB"))
    h, w = im.shape[:2]
    left = (SCREEN_PX[0] - w) // 2
    right = SCREEN_PX[0] - w - left
    out = np.empty((SCREEN_PX[1], SCREEN_PX[0], 3), np.uint8)
    body = slice(STATUS_PX, STATUS_PX + h)
    out[body, left:left + w] = im
    out[body, :left] = im[:, :1]
    out[body, left + w:] = im[:, -1:]
    out[:STATUS_PX] = np.median(out[STATUS_PX], axis=0).astype(np.uint8)
    out[STATUS_PX + h:] = np.median(out[STATUS_PX + h - 1], axis=0).astype(np.uint8)
    Image.fromarray(out).save(dst, compress_level=1)
    os.unlink(src)


def derive_web(ch, clips, folder):
    src = Path(clips) / ch["src"]
    n = round(probe_dur(src) * FPS)
    tl = Timeline(n, ch["cuts"])
    folder.mkdir(parents=True, exist_ok=True)
    tmp = folder / "_tmp"
    tmp.mkdir(exist_ok=True)
    expr = "+".join(f"between(n\\,{s[1]}\\,{s[2] - 1})" for s in tl.segs if s[0] == "range")
    cw = SCREEN_PX[0] - 65
    ch_h = SCREEN_PX[1] - STATUS_PX - GESTURE_PX
    x, y, w, h = WEB_CROP
    run(["ffmpeg", "-loglevel", "error", "-y", "-i", src, "-vf",
         f"select='{expr}',crop={w}:{h}:{x}:{y},scale={cw}:{ch_h}:flags=lanczos", "-fps_mode", "passthrough", "-start_number", "0",
         str(tmp / "t%05d.png")])
    files = sorted(tmp.glob("t*.png"))
    assert len(files) == tl.total, (len(files), tl.total)
    with Pool(4) as pool:
        pool.map(pad_frame, [(str(f), str(folder / f"f{i:05d}.png")) for i, f in enumerate(files)], chunksize=16)
    shutil.rmtree(tmp)
    cues = build_cues(ch, tl, [])
    meta = dict(name=ch["id"], fps=FPS, frames=tl.total, width=390.0, height=844.0, statusBar=47.0, gestureBar=24.0, cues=cues)
    (folder / "cues.json").write_text(json.dumps(meta, indent=1, ensure_ascii=False))
    return tl, cues


# ------------------------------------------------------------------ app frames -------------------------------
def mask_iswallet(job):
    """Where the leak card names the payment partner, show the line with the shop's own words."""
    src, dst, ref = job
    im = Image.open(src).convert("RGB")
    a = np.asarray(im.convert("L"), np.int16)
    r = np.load(ref)              # the reference line, rows x cols (gray), taken at x 130..735
    x0, x1, step = 130, 735, 3
    rr = r[:, ::step].astype(np.int16)
    strip = a[:, x0:x1:step]
    from numpy.lib.stride_tricks import sliding_window_view
    win = sliding_window_view(strip, rr.shape, axis=(0, 1))[:, 0]
    sad = np.abs(win - rr[None]).mean((1, 2))
    dy = int(sad.argmin())
    if sad[dy] > 3.0:
        if int(Path(src).stem[1:]) < round(6.9 * FPS):   # still scrolled so only a sliver of line two shows under the header
            im.paste(im.getpixel((748, 214)), (136, 208, 275, 222))
            im.save(dst, compress_level=1)
            return 1
        os.symlink(src, dst)
        return 0
    cy = dy + r.shape[0] // 2     # centre of line one
    d = ImageDraw.Draw(im)
    bg = im.getpixel((748, cy))
    # line one: "... through iswallet/" -> "... through"
    d.rectangle((609, cy - 19, 735, cy + 19), fill=bg)
    # line two: "berrybowl, where the agreed rate makes" -> "the shop, where the agreed rate makes"
    cy2 = cy + 36
    box = (136, cy2 - 19, 275, cy2 + 19)
    ink = tuple(int(v) for v in np.asarray(im.crop((136, cy - 19, 540, cy + 19))).reshape(-1, 3).min(0))
    d.rectangle(box, fill=bg)
    f = font("Inter-latin.ttf", 28)
    d.text((138, cy2 + 8), "the shop,", font=f, fill=ink, anchor="ls")
    im.save(dst, compress_level=1)
    return 1


def derive_app(ch, films, folder, work):
    src = Path(films) / ch["src"]
    meta = json.loads((src / "cues.json").read_text())
    n = meta["frames"]
    tl = Timeline(n, ch["cuts"])
    folder.mkdir(parents=True, exist_ok=True)
    for old in folder.glob("f*.png"):
        old.unlink()
    frames = tl.frames()
    jobs = []
    if ch.get("mask_iswallet"):
        ref = work / "iswallet-line.npy"
        g = np.asarray(Image.open(src / f"f{round(10 * FPS):05d}.png").convert("L"))
        np.save(ref, g[430:466, 130:735])
        # the first line of the leak card, as it sits at 10 s (rows 430..465)
        jobs = [(str(src / f"f{fi:05d}.png"), str(folder / f"f{i:05d}.png"), str(ref)) for i, fi in enumerate(frames)]
        lo, hi = 0, round(19.2 * FPS)
        plain = [j for j in jobs if not lo <= int(Path(j[0]).stem[1:]) < hi]
        for s, d, _ in plain:
            os.symlink(s, d)
        with Pool(4) as pool:
            done = pool.map(mask_iswallet, [j for j in jobs if j not in plain], chunksize=8)
        print(f"  masked {sum(done)} pictures")
    else:
        for i, fi in enumerate(frames):
            os.symlink(str(src / f"f{fi:05d}.png"), str(folder / f"f{i:05d}.png"))
    cues = build_cues(ch, tl, meta["cues"])
    out = dict(meta)
    out.update(name=ch["id"], frames=tl.total, cues=cues)
    (folder / "cues.json").write_text(json.dumps(out, indent=1, ensure_ascii=False))
    return tl, cues


# ------------------------------------------------------------------ rendering --------------------------------
def compose(folder, out, shape, captions, time):
    s = SHAPES[shape]
    run(["python3", COMPOSE, "--frames", folder, "--out", out, "--canvas", s["canvas"],
         "--phone-height", s["capt"] if captions else s["clean"], "--theme", "light", "--time", time] + (["--captions"] if captions else []))


def make_cards(work):
    out = {}
    for shape, s in SHAPES.items():
        w, h = (int(v) for v in s["canvas"].split("x"))
        for key, (eyebrow, head, sub) in CARDS.items():
            png = work / f"card-{key}-{shape}.png"
            card(str(png), (w, h), eyebrow, head, sub, dark=(key == "intro"), footer="taskiem")
            secs = INTRO_SECONDS if key == "intro" else CARD_SECONDS
            mp4 = work / f"card-{key}-{shape}.mp4"
            fade = 0.25
            run(["ffmpeg", "-loglevel", "error", "-y", "-loop", "1", "-framerate", FPS, "-t", secs, "-i", png, "-vf",
                 f"fade=t=in:st=0:d={fade},fade=t=out:st={secs - fade}:d={fade},format=yuv420p", "-c:v", "libx264", "-crf", "17", mp4])
            out[(key, shape)] = mp4
        png = work / f"card-outro-{shape}.png"
        card(str(png), (w, h), "Taskiem", "Run your business *beside* your chats", "Orders, stock, money and staff, taken care of.", dark=True, footer="taskiem")
        img = Image.open(png)
        dr = ImageDraw.Draw(img)
        pad = int(w * (0.1 if h >= w else 0.08))
        dr.text((pad, int(h * (0.80 if h >= w else 0.86))), URL, font=font("InterTight-700.ttf", int(min(w, h) * 0.15)), fill=LIME, anchor="ls")
        img.save(png)
        mp4 = work / f"card-outro-{shape}.mp4"
        run(["ffmpeg", "-loglevel", "error", "-y", "-loop", "1", "-framerate", FPS, "-t", OUTRO_SECONDS, "-i", png, "-vf",
             f"fade=t=in:st=0:d=0.25,format=yuv420p", "-c:v", "libx264", "-crf", "17", mp4])
        out[("outro", shape)] = mp4
    return out


def join(files, out):
    cmd = ["ffmpeg", "-loglevel", "error", "-y"]
    for f in files:
        cmd += ["-i", f]
    parts = "".join(f"[{i}:v]fps={FPS},format=yuv420p,setsar=1[v{i}];" for i in range(len(files)))
    cmd += ["-filter_complex", parts + "".join(f"[v{i}]" for i in range(len(files))) + f"concat=n={len(files)}:v=1:a=0[v]",
            "-map", "[v]", "-c:v", "libx264", "-crf", "18", "-preset", "medium", "-movflags", "+faststart", out]
    run(cmd)


def fmt(t):
    return f"{int(t // 60)}:{t % 60:04.1f}"


# ------------------------------------------------------------------ main -------------------------------------
def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--films", required=True)
    ap.add_argument("--clips", required=True)
    ap.add_argument("--work", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--zip")
    ap.add_argument("--stage", default="all", help="plan | derive | compose | assemble | docs | all")
    ap.add_argument("--only", help="comma list of chapter ids")
    ap.add_argument("--keep-work", action="store_true")
    a = ap.parse_args()
    work, out = Path(a.work), Path(a.out)
    work.mkdir(parents=True, exist_ok=True)
    out.mkdir(parents=True, exist_ok=True)
    only = set(a.only.split(",")) if a.only else None
    chosen = [c for c in CHAPTERS if not only or c["id"] in only]
    stage = a.stage

    # ---- plan: caption timing without rendering
    plans = {}
    for ch in CHAPTERS:
        if ch["kind"] == "web":
            n = round(probe_dur(Path(a.clips) / ch["src"]) * FPS)
            src_cues = []
        else:
            n = json.loads((Path(a.films) / ch["src"] / "cues.json").read_text())["frames"]
            src_cues = json.loads((Path(a.films) / ch["src"] / "cues.json").read_text())["cues"]
        tl = Timeline(n, ch["cuts"])
        cues = build_cues(ch, tl, src_cues)
        plans[ch["id"]] = (tl, cues)
    total = 0.0
    chapter_start = {}
    t = INTRO_SECONDS
    last_part = 0
    for ch in CHAPTERS:
        tl, cues = plans[ch["id"]]
        if ch["part"] != last_part:
            t += CARD_SECONDS
            last_part = ch["part"]
        chapter_start[ch["id"]] = t
        t += tl.total / FPS
    t += OUTRO_SECONDS
    total = t
    if stage in ("plan", "all"):
        problems = 0
        for ch in CHAPTERS:
            tl, cues = plans[ch["id"]]
            iss = check(ch, cues, tl.total / FPS)
            say = [c for c in cues if c["kind"] == "say"]
            print(f"{ch['id']}: {tl.total / FPS:.1f} s, starts {fmt(chapter_start[ch['id']])}")
            for i, c in enumerate(say):
                end = say[i + 1]["t"] if i + 1 < len(say) else tl.total / FPS
                print(f"   {c['t']:6.2f}  {end - c['t']:4.1f} s  {len(c['text'].split()):2d}w  {c['text']}")
            for s in iss:
                print("   !!", s)
            problems += len(iss)
        print(f"TOTAL {total:.1f} s = {fmt(total)}; {problems} issue(s)")
        if stage == "plan":
            return

    films_dir = work / "derived"
    if stage in ("derive", "all"):
        for ch in chosen:
            print("derive", ch["id"])
            folder = films_dir / ch["id"]
            if ch["kind"] == "web":
                derive_web(ch, a.clips, folder)
            else:
                derive_app(ch, a.films, folder, work)

    rendered = work / "rendered"
    rendered.mkdir(exist_ok=True)
    if stage in ("compose", "all"):
        for ch in chosen:
            folder = films_dir / ch["id"]
            for shape in SHAPES:
                for captions in (False, True):
                    dst = rendered / f"{ch['id']}-{shape}-{'c' if captions else 'n'}.mp4"
                    print("compose", dst.name, flush=True)
                    compose(folder, dst, shape, captions, ch["time"])

    if stage in ("assemble", "all"):
        cards = make_cards(work)
        for shape in SHAPES:
            seq = [cards[("intro", shape)]]
            last_part = 0
            for ch in CHAPTERS:
                if ch["part"] != last_part:
                    seq.append(cards[(ch["part"], shape)])
                    last_part = ch["part"]
                seq.append(rendered / f"{ch['id']}-{shape}-c.mp4")
            seq.append(cards[("outro", shape)])
            join(seq, out / f"berrybowl-pitch-{shape}-captioned.mp4")
            for ch in CHAPTERS:
                d = out / "chapters" / ch["id"]
                d.mkdir(parents=True, exist_ok=True)
                shutil.copy(rendered / f"{ch['id']}-{shape}-n.mp4", d / f"footage-{shape}.mp4")

    if stage in ("docs", "all"):
        write_docs(out, plans, chapter_start, total)
        if a.zip:
            zp = Path(a.zip)
            zp.parent.mkdir(parents=True, exist_ok=True)
            if zp.exists():
                zp.unlink()
            with zipfile.ZipFile(zp, "w", zipfile.ZIP_STORED) as zf:
                for p in sorted(out.rglob("*")):
                    if p.is_file() and p.suffix.lower() != ".png":
                        zf.write(p, Path("berrybowl-pitch") / p.relative_to(out))
            print(zp)
    if stage == "all" and not a.keep_work:
        shutil.rmtree(films_dir, ignore_errors=True)


NAMES = {
    "ch1-customer-orders-web": "Chapter 1 · The customer orders (web page)",
    "ch2-customer-app-order-and-wallet": "Chapter 2 · The customer pays: order, then Pay from my wallet (chat app)",
    "ch2-pay-by-transfer": "Chapter 2 · The customer pays: Pay by transfer (chat app)",
    "ch3-money-matched": "Chapter 3 · The money arrives (Money matched, receipt)",
    "ch4-order-card": "Chapter 4 · Your team takes it from there: the order card (phone)",
    "ch4-back-office-web": "Chapter 4 · Your team takes it from there: the back office (web)",
    "ch5-counter-sale-handover": "Chapter 5 · The rest of the business: counter sale and handover",
    "ch5-briefing-stock": "Chapter 5 · The rest of the business: briefing and stock",
    "ch5-money-cards": "Chapter 5 · The rest of the business: money cards",
}


def write_docs(out, plans, chapter_start, total):
    L = ["# Berrybowl Kitchen pitch: narration", "",
         f"Captioned cut: about {fmt(total)} (9:16 and 16:9 are identical in timing). One narration line per caption, plus one per card.",
         "Lines are kept to 2.6 words a second or less, so each fits its caption. Times are from the start of the captioned video.", "",
         "The Nigerian Pidgin is a draft: a native speaker must check it before it is recorded.", "",
         "| Start | Part | English | Nigerian Pidgin (draft) | Words |", "| --- | --- | --- | --- | --- |"]
    L.append(f"| 0:00.0 | Intro card | {CARD_NARR['intro'][0]} | {CARD_NARR['intro'][1]} | {len(CARD_NARR['intro'][0].split())} |")
    t = INTRO_SECONDS
    last = 0
    for ch in CHAPTERS:
        tl, cues = plans[ch["id"]]
        if ch["part"] != last:
            en, pcm = CARD_NARR[ch["part"]]
            L.append(f"| {fmt(t)} | Chapter {ch['part']} card | {en} | {pcm} | {len(en.split())} |")
            t += CARD_SECONDS
            last = ch["part"]
        say = [c for c in cues if c["kind"] == "say"]
        for i, c in enumerate(say):
            en, pcm = ch["captions"][i][3], ch["captions"][i][4]
            L.append(f"| {fmt(t + c['t'])} | {NAMES[ch['id']]} | {en} | {pcm} | {len(en.split())} |")
        t += tl.total / FPS
    en, pcm = CARD_NARR["outro"]
    L.append(f"| {fmt(t)} | Closing card | {en} | {pcm} | {len(en.split())} |")
    (out / "narration.md").write_text("\n".join(L) + "\n")
    cap = ["", "## Captions on screen", "", "| Start | Chapter | Caption |", "| --- | --- | --- |"]
    t = INTRO_SECONDS
    last = 0
    for ch in CHAPTERS:
        tl, cues = plans[ch["id"]]
        if ch["part"] != last:
            t += CARD_SECONDS
            last = ch["part"]
        for c in [c for c in cues if c["kind"] == "say"]:
            cap.append(f"| {fmt(t + c['t'])} | {NAMES[ch['id']]} | {c['text']} |")
        t += tl.total / FPS
    (out / "narration.md").write_text("\n".join(L + cap) + "\n")

    rows = []
    t = INTRO_SECONDS
    last = 0
    for ch in CHAPTERS:
        tl, _ = plans[ch["id"]]
        if ch["part"] != last:
            t += CARD_SECONDS
            last = ch["part"]
        rows.append(f"| `chapters/{ch['id']}/` | {NAMES[ch['id']]} | {tl.total / FPS:.1f} s |")
        t += tl.total / FPS
    README = f"""# Berrybowl Kitchen pitch video

One video that follows a single order through Berrybowl Kitchen, a fresh-fruit parfait and grill shop in Lagos,
from the customer's first tap to the owner's money and the rest of the day's work. About {fmt(total)} in all.

## What is in the package

| File | What it is |
| --- | --- |
| `berrybowl-pitch-9x16-captioned.mp4` | The whole video, vertical (1080 x 1920), with captions and chapter cards; silent |
| `berrybowl-pitch-16x9-captioned.mp4` | The same video, widescreen (1920 x 1080) |
| `chapters/<chapter>/footage-9x16.mp4`, `footage-16x9.mp4` | Each chapter's footage in the phone, with no captions and no cards, silent, for your own editing |
| `narration.md` | One narration line per caption and card, in English and a Nigerian Pidgin draft, with start times; the captions are listed at the end |

Chapters (footage only; the cards between them are in the captioned video):

| Folder | Chapter | Length |
| --- | --- | --- |
{chr(10).join(rows)}

The story runs in this order: the customer orders on the shop's web page (1), pays in the Taskiem chat app from her wallet or
by transfer (2), the money arrives and matches her order (3), the team takes the order from the owner's chat to Completed (4),
and the rest of the business: a counter sale, the shift handover, the morning briefing with stock, and the money cards (5).

## How to use it

- Post or present the captioned cut as it is. It has no sound; the captions carry the story.
- To add a voice, record the English or Pidgin lines in `narration.md` over the captioned cut. Each line fits its caption.
- To cut your own version, take the clips in `chapters/`. They are the same footage without captions or cards.
- Add your own music if you like; the files have no sound.
- Do not add claims about hours saved or customer numbers.

## About the business

Berrybowl Kitchen is an invented business. Its people (Bisi Adeyemi the owner, Tunde the cashier, Sam the shift manager,
Kunle and Ibrahim the riders, Chiamaka Eze the customer), its dishes and its prices are made up for this video, and any
likeness to a real business is by chance.

## Notes

- The phone is a generic drawn phone. The web chapters are the shop's own web page and the Taskiem back office, shown in the same phone.
- The Pidgin is a draft; a native speaker must check it before it is recorded.
- Where a chapter has a quiet wait (a transfer arriving, a rider on the road), the footage jumps ahead over the wait.
"""
    (out / "README.md").write_text(README)


if __name__ == "__main__":
    main()
