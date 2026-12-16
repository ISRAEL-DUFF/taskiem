# Series: Money and stock at Ada's Kitchen

"How Ada's Kitchen pays, gets paid, and keeps count of the shelf." The last series of
[the plan](../README.md), told in Food's world ([`../food/README.md`](../food/README.md)): the same
kitchen, a new week, about **money and stock**. Planned on 16 December 2026 against the frozen app
(main 5436991b); **nothing is filmed yet**. How the films will be made: [`FILMING-NOTES.md`](FILMING-NOTES.md);
what was checked in the app: [`COVERAGE-CHECK.md`](COVERAGE-CHECK.md); the cast: [`characters.md`](characters.md);
what the footage differs from the app (filled in after filming): [`FIDELITY.md`](FIDELITY.md).

Cut in two shapes, 9:16 and 16:9, each with an English and a Nigerian Pidgin narration. **Pidgin lines
are drafts for a native speaker to check.** English is the source. Build with
`python3 video/series/build_package.py money --films <frames root> --out <dir>` once the frames exist.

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
   supplier's bill, paying back. The app confirms by fingerprint, then PIN, then passkey; the films
   use the PIN pad, and the compose step draws the fingerprint and the passkey.
4. **Payroll is HELD** (Payrolla has not registered Taskiem). It is not a film, a caption or a line.

## 3. Episodes
Sixteen films. Lengths are to be filled in from the rendered footage.

| # | Episode | Films | Hero feature |
| --- | --- | --- | --- |
| 0 | A week of money and stock | a reel of the others (5 beats; placeholder) | The whole week |
| 1 | Pay the people you owe | `money-send-to-bayo`, `money-pay-in-the-chat`, `money-pay-from-a-message` | Wallet > Send > Saved person, ₦65,000, PIN; "send 8k to @emeka" and Check and pay; Pay this account under a message, fingerprint |
| 2 | Pay many, pay bills | `money-pay-the-riders`, `money-pay-a-supplier-bill`, `money-airtime-and-power` | Send > Several people (the passkey); Bayo's bill, Pay from wallet, ₦97,500, PIN; Wallet > Bills: airtime and a power token |
| 3 | Money in, money out | `money-match-in-chat`, `money-take-money-out`, `money-pay-it-back` | The money-in card, Yes, INV-0014, the receipt; Withdraw ₦50,000; Pay it back ₦37,500 |
| 4 | Where the money went | `money-week-and-a-leak`, `money-spend-and-check`, `money-find-a-payment` | Monday's card and a leak closed; "spent 12,000 on diesel"; Transactions |
| 5 | Count your stock | `money-see-what-is-low`, `money-goods-came-in`, `money-count-your-stock`, `money-products-and-prices` | Stock > Order them; Goods came in, Record a payment; Add something to count, Count the shelf; Products and prices |

Each episode has a recap, a bridge (English and a Pidgin draft) and a Next card in
`episodes/NN-slug/episode.json`; Episode 5 ends on "That is Ada's Kitchen. Start with Taskiem."
Phone clocks are in `films.json` (all 13:00 until filming settles them).

## 4. What this series shows, and does not
**Shown (the app does it today):** Send money (Bank account, Saved person, Several people), the Pay
page and its confirm, paying from a chat message, paying a supplier's bill from the wallet, airtime,
data, electricity and TV, the money-in card and receipts, Withdraw, Pay it back, the Monday money card
and leak card, the expense card, Transactions, the Stock page, Supplies orders, counts, Products.

**Not shown, not implied:** payroll or Payrolla (held); a bank statement upload; printed shelf labels;
POS; the daily summary and monthly email (no app setting found); the customer paying (Customer series).
Screens the phone owns (the fingerprint and passkey prompts, the camera, the file picker, the share
sheet) are drawn or cut, and the captions say the phone asks.

## 5. What this series needs
1. The sixteen films, filmed and composed ([`FILMING-NOTES.md`](FILMING-NOTES.md)).
2. Per-caption narration in each `episode.json` (`narration`), once the captions exist.
3. Episode 0's reel rebuilt from the real footage (the placeholder's seconds are guesses).
4. Flow clips for Ada, Tunde and Bayo (their sheets are in `video/characters/`).
5. The Pidgin lines checked by a native speaker.

## 6. To approve
1. The title "Money and stock at Ada's Kitchen" and the five episodes.
2. The call to action "Start with Taskiem" (no trial claim).
3. The numbers: ₦65,000 to Bayo, ₦97,500 bill, ₦8,000 to Emeka, ₦37,500 for INV-0014 (all under the PIN's
   ₦100,000; the earlier ₦650,000 plan is over the PIN and fingerprint limits).
