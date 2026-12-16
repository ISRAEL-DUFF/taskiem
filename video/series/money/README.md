# Series: Money and stock at Ada's Kitchen

"How Ada's Kitchen pays, gets paid, and keeps count of the shelf." The last series of
[the plan](../README.md), told in Food's world ([`../food/README.md`](../food/README.md)): the same
kitchen, a new week, about **money and stock**. Planned and **filmed on 16 December 2026** against the frozen
app (main 5436991b): all 16 films exist (627.8 s in all). How the films were made:
[`FILMING-NOTES.md`](FILMING-NOTES.md); what was checked in the app: [`COVERAGE-CHECK.md`](COVERAGE-CHECK.md);
the cast: [`characters.md`](characters.md); what the footage differs from the app: [`FIDELITY.md`](FIDELITY.md).

Cut in two shapes, 9:16 and 16:9, each with an English and a Nigerian Pidgin narration. **Pidgin lines
are drafts for a native speaker to check.** English is the source. Build with
`python3 video/series/build_package.py money --films <frames root> --out <dir>` (the frames are in the films folder of the session's scratchpad).

## 1. The business and the people (all existing)
**Ada's Kitchen**, Yaba, Lagos (Food's business). **Ada Obi**, owner and head cook, does everything
on screen. **Tunde**, the cashier (a shift manager in the app), appears in clips and in the story.
**Bayo Adeyemi**, Bayo Rice Mills, the supplier (`@bayo`). **Emeka Nwosu**, rider (`@emeka`), and a
second rider, **Kunle**. **Chidi Okonkwo**, a customer. No new character sheets are needed
([`characters.md`](characters.md)).

## 2. The founder's decisions this series follows
1. **Payments work fully in the app, live.** Nothing says or implies otherwise.
2. A customer pays a business in the app by transfer or from the wallet; that is the **Customer series**
   and is not filmed here. The business side (the chat's money-in card, matching, receipts) is.
3. **Paying out is in scope:** the Pay page, paying from a message, paying several people, paying a
   supplier's bill, paying back. The app confirms in this order: **fingerprint, then PIN, then passkey**.
   The films use the **PIN pad** (limits: PIN ₦100,000 a payment, fingerprint ₦500,000). **Paying several
   people always asks for the passkey** (a drawn prompt). The fingerprint prompt (pay-from-a-message)
   and the passkey prompt (pay-the-riders) are **drawn by the film step**, not by the app.
4. **Payroll is HELD** (Payrolla has not registered Taskiem). It is not a film, a caption or a line.

## 3. Episodes
Sixteen films, filmed. Lengths and clocks are the real ones.

| # | Episode | Films | Hero feature |
| --- | --- | --- | --- |
| 0 | A week of money and stock | a reel of the others (11 beats, 102.9 s) | The whole week |
| 1 | Pay the people you owe | `money-send-to-bayo` (33.7 s), `money-pay-in-the-chat` (31.8 s), `money-pay-from-a-message` (28.9 s) | Wallet > Send > Saved person, ₦65,000, PIN; "send 8k to @emeka" and Check and pay, PIN; Pay this account under a message, fingerprint (drawn) |
| 2 | Pay many, pay bills | `money-pay-the-riders` (44.4 s), `money-pay-a-supplier-bill` (30.6 s), `money-airtime-and-power` (64.9 s) | Send > Several people, Riders ₦30,000, the passkey (drawn); Bayo's bill BR-0031, Pay from wallet, ₦97,500, PIN; Wallet > Bills: airtime ₦2,000 and electricity ₦10,000, a token |
| 3 | Money in, money out | `money-match-in-chat` (35.8 s), `money-take-money-out` (33.8 s), `money-pay-it-back` (55.0 s) | The money-in card, Yes, INV-0014, Later on ₦12,000, the receipt; Withdraw ₦50,000, PIN, "waits for an owner's OK"; Pay it back ₦37,500, PIN, Mark refunded |
| 4 | Where the money went | `money-week-and-a-leak` (27.3 s), `money-spend-and-check` (37.3 s), `money-find-a-payment` (40.1 s) | Monday's card (₦2,486,000 in, ₦1,284,000 out), Send to my accountant, a ₦1,500 leak closed; "spent 12,000 on diesel" and the month by label; Transactions, Filters, Export, Copy reference |
| 5 | Count your stock | `money-see-what-is-low` (28.6 s), `money-goods-came-in` (41.9 s), `money-count-your-stock` (48.1 s), `money-products-and-prices` (45.6 s) | Stock > Low: order 2, two drafts, Approve and send; Goods came in, 18 of 20 bags, Record a payment ₦585,000; Add something to count, Count the shelf, the limit; Products, a price change |

Each episode has a recap, a bridge (English and a Pidgin draft) and a Next card in
`episodes/NN-slug/episode.json`; Episode 5 ends on "That is Ada's Kitchen. Start with Taskiem."
Phone clocks are in `films.json`: 14:00 for Episodes 1 and 2, 12:30 for Episode 3, 19:00 for
week-and-a-leak and spend-and-check, 13:00 for find-a-payment and Episode 5. No film is trimmed.

## 4. What this series shows, and does not
**Shown (as filmed):** Send money (Saved person, Several people), the Pay page and its confirm, a payment
typed in the Taskiem chat, paying from a chat message, paying a supplier's bill from the wallet, airtime
and electricity, the money-in card and receipt, Withdraw, Pay it back, the Monday money card and leak
card, the expense card, Transactions, the Stock page, Supplies orders (Goods came in, Record a payment),
counts, Products and a price change.

**Not filmed, not implied:** payroll or Payrolla (held: Payrolla has not registered Taskiem); a bank
statement upload; **Scan to count** (camera); **Get the statement (PDF)** and **Share receipt** (the
share sheet); **correcting a count by typing** (no tap route); the **Payments page** (it shows a Payroll
row); printed shelf labels; POS; the daily summary and monthly email (no app setting found); the
customer paying (Customer series). Screens the phone owns (the fingerprint and passkey prompts) are
drawn by the film step and the captions say the phone asks.

**Things the footage says exactly:** the confirm order is fingerprint, then PIN, then passkey; the films
use the PIN pad (PIN ₦100,000, fingerprint ₦500,000); paying several people always asks for the passkey;
the Withdraw film ends "waits for an owner's OK" and never says the money arrived;
`money-goods-came-in` records ₦585,000 (what came, 18 of 20 bags) and says "records", never "pays";
Surulere Oil Depot (the oil supplier in `money-see-what-is-low`) is invented.

## 5. What this series needs
1. **Done:** the sixteen films, filmed ([`FILMING-NOTES.md`](FILMING-NOTES.md)); still to compose and
   package with `build_package.py`.
2. **Done:** per-caption narration (English, and a Pidgin draft) in each `episode.json` (`narration`);
   four caption overrides in `captions/` (send-to-bayo, pay-from-a-message, airtime-and-power,
   week-and-a-leak, see [`FIDELITY.md`](FIDELITY.md)).
3. **Done:** Episode 0's reel rebuilt from the real footage (11 beats, 102.9 s).
4. Flow clips for Ada, Tunde and Bayo (their sheets are in `video/characters/`).
5. The Pidgin lines checked by a native speaker.

## 6. To approve
1. The title "Money and stock at Ada's Kitchen" and the five episodes.
2. The call to action "Start with Taskiem" (no trial claim).
3. The numbers: ₦65,000 to Bayo, ₦97,500 bill, ₦8,000 to Emeka, ₦45,000 for the gas, ₦37,500 for INV-0014
   (all under the PIN's ₦100,000, or paid by fingerprint or passkey; the earlier ₦650,000 plan is over the PIN
   and fingerprint limits, and the ₦650,000 order appears only as a received-and-recorded order).
