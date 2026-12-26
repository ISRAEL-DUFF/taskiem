# Filming the Money and stock series (Ada's Kitchen)

Read `video/series/FILM-GUIDE.md` (the Film API, the loop, the rules, **the founder's rule: every
step is one a viewer can repeat in the real app**), `video/series/REFILM-GUIDE.md` (the frozen app,
this container's environment, where frames go), `video/series/money/COVERAGE-CHECK.md` (what was
verified at main 5436991b on 16 December 2026, and what could not be) and `mobile/CLAUDE.md`.
The story is Food's ([`../food/README.md`](../food/README.md)) turned to money and stock.

**Status:** **filmed** on 16 December 2026 on the frozen app (main 5436991b): all 16 films, 627.8 s in all.
Frames are in `/tmp/claude-0/s/815337669000/scratchpad/films/money/money-<name>/` (with `cues.json`).
The plan below is kept as it was written; "As filmed" at the end says what each film turned out to be.

## Rules
- Films are named `money-<name>`; tests `mobile/test/film_money_<name>_test.dart`; shared helper
  files have **unique names** (`film_money_ep1_world.dart`, with the episode number). **Copy** an
  existing film test, never edit it; do not edit `mobile/lib`.
- **Payments work fully in the app, live.** Never say or imply they do not, never say "test mode",
  "practice" or "demo". A customer pays a business in the app by bank transfer or from the wallet
  (already filmed in the Customer series: **do not film the customer's side**); the business side
  matches what arrives.
- **The pay films are in scope.** The app confirms a payment in this order (`pay_confirm.dart`):
  **fingerprint** (this phone has the person's pay key; up to ₦500,000), then the **PIN** pad (up to
  ₦100,000 a payment; not for a changed account, the owner's OK, or a list of people), then the
  **passkey** (a list of people always; over the limits). The films use the **PIN pad** (tapped on
  the app's own keypad, as `film_you_order_pay_wallet_test.dart` does). **Every PIN film pays at
  most ₦100,000** (the old plan's ₦650,000 to Bayo is over both limits). The fingerprint and the
  passkey are system screens: drawn by `Film.system('biometric', seconds, title:, line:)` in the
  compose step (one drawn prompt; for the passkey give it the title "Confirm with your passkey").
  Say in the caption that the phone asks; do not claim it is Android's own dialog.
- **Film the real routes** (below, labels as in code). Never open a sheet from test code, never a
  stand-in-only option. A step that no longer exists: film what is real and report it.
- Captions 8 to 12 words, present tense, none under 2 s, the first with `who:` ("Ada · Ada's
  Kitchen"); no word about tests or stand-ins; the phone clock set by `--time` (default 13:00,
  light); `flutter analyze` clean; one real render at a time, `flutter test --timeout 40m`, in the
  background; compose 9:16 and **look at stills** of the opening, each tap and the result.
- Positioning: Taskiem runs the kitchen's money and stock beside its chats; never say it replaces
  WhatsApp; no end-to-end encryption claim; no trial length; the CTA is "Start with Taskiem".
- **Never shown, said or implied:** payroll or Payrolla (HELD, below); the Payments page (it shows a
  **Payroll** row, "Salaries, paid through Payrolla": route through Wallet > Send instead); the
  daily summary or monthly email (no app setting found); a bank statement upload (the file picker
  is not filmable); the camera and photo reading; printed shelf labels; POS; a customer paying
  "outside Taskiem" (claims) as a normal path.

## The story and its numbers
**Ada's Kitchen**, Yaba, Lagos. Owner **Ada Obi** (does everything on screen). Cashier **Tunde**
(a shift manager in the app; appears in flow clips and in the story, not on screen: no film needs a
handover). Supplier **Bayo Adeyemi**, **Bayo Rice Mills**, a business on Taskiem (saved as `@bayo`).
Rider **Emeka Nwosu** (`@emeka`) and a second rider, **Kunle**. Customer **Chidi Okonkwo**.
Rice is **₦32,500 a 25 kg bag** (Food's price).

| Film | Numbers |
| --- | --- |
| send-to-bayo | 2 bags of rice, **₦65,000**, "stock bought", PIN |
| pay-in-the-chat | "send 8k to @emeka for a delivery", **₦8,000**, PIN |
| pay-from-a-message | gas refill, message "Gas refill ₦45,000. 0123456789 Access, Musa Gas", **₦45,000**, fingerprint (drawn) |
| pay-the-riders | Emeka **₦18,000**, Kunle **₦12,000**, 2 people, **₦30,000**, passkey (drawn) |
| pay-a-supplier-bill | Bayo Rice Mills bill **BR-0031, 3 bags, ₦97,500** (under the PIN's ₦100,000), PIN |
| airtime-and-power | airtime **₦2,000** for Tunde's number; electricity for the kitchen's meter, **₦10,000**, a token |
| match-in-chat | Chidi's **₦37,500** for **INV-0014** (Food Ep 4); a second, **₦12,000**, "Which is it for?" |
| take-money-out | **₦50,000** to Ada's own saved account (Ada Obi, GTBank ••6789) |
| pay-it-back | Chidi's cancelled party tray, **₦37,500** back, "a refund" |
| week-and-a-leak | Monday: **₦2,486,000 in, ₦1,284,000 out**; leak **₦1,500** over the agreed fee (the figures of `film_ad_where_money_went_test.dart`) |
| spend-and-check | "spent 12,000 on diesel at Bright Fuel" |
| find-a-payment | INV-0014's ₦37,500 among the Transactions |
| see-what-is-low | rice low (4 left), cooking oil low; Bayo Rice Mills supplies rice, **Surulere Oil Depot** (invented) the oil |
| goods-came-in | 20 bags at ₦32,500 = **₦650,000** ordered from Bayo (PO-0013); 18 came (Not all came); **₦585,000** recorded as paid by transfer |
| count-your-stock | flour added (not sold); the shelf counted, "rats", ₦ missing |
| products-and-prices | party pack, jollof rice; a price change |

Held payments of the week (not films, not said): the ₦650,000 purchase is **paid by transfer and
recorded** in goods-came-in (Record a payment), never "paid with the PIN". As filmed, what is
recorded is **₦585,000**, the 18 bags that came.

## The films, in five helper bundles (one per episode)

"Base" is the test to copy (set-up, answers, widget); "film base" is an existing film to copy for
the Film calls. Labels are the app's own at 5436991b.

### Bundle 1 (Episode 1, Pay the people you owe)
| Film | Base | Real route and labels | Must show | Quirk |
| --- | --- | --- | --- | --- |
| `money-send-to-bayo` | film base `film_pay_test.dart` (**stale**: Today > Money, "Next"; copy it, keep its keyboard and hold timing) plus the PIN taps of `film_you_order_pay_wallet_test.dart`; set-up `pay_test.dart` 209, 387; `wallet_page_test.dart` 117; `attach_send_arcs_test.dart` 381 | Bottom bar **Wallet** > round **Send** > the sheet **Send money** > **Saved person** ("Someone you saved or paid before") > Pay page: chip **@bayo**, **How much?** 65000, **What is it for?** **stock bought**, **Continue** > the Confirm page: the bank's name large, "First payment to this account…" > **Pay ₦65,000** > "Enter your PIN" ("₦65,000 to …", "Your PIN pays up to ₦100,000 now.") > **Transfer successful**, **Done** (then **Share receipt** / **Put it in the chat** if time) | Wallet to paid; the bank's name; the PIN pad typed by taps; the receipt | The Pay page is a page with **Continue**, not a sheet with Next. Needs a fixture with no pay key on the phone, so the PIN pad is shown. First-payment warning only if the fixture says so |
| `money-pay-in-the-chat` | `pay_smart_test.dart` 176, `connect_test.dart` 290, `pay_test.dart` 605; film base: `film_ad_where_money_went_test.dart` (placing messages in the Taskiem chat) | Chats > the **Taskiem** row > type "send 8k to @emeka for a delivery" > Taskiem's reply is a **card** with **Check and pay** > Confirm page > **Pay ₦8,000** > PIN pad > the card now says "Paid" | Typing a payment in words; the card; the PIN | The reply card is the server's answer, stood in (`pay_ready`); say only that Taskiem prepares it. Keyboard typing as `film_signup_test.dart` |
| `money-pay-from-a-message` | `conversation_test.dart` 300, `pay_collect_test.dart` 345, 407, `account_card_test.dart` 148, 206; fingerprint set-up `pay_fingerprint_test.dart` 190 | Chats > a chat with a message holding a 10-digit account ("Gas refill ₦45,000. 0123456789 Access, Musa Gas") > the chip under it, **Pay this account** (or **Pay @name** for a saved one) > **Pay an account number** filled: number, bank, amount, the bank's name checked ("The bank says …") > **Continue** > **Pay ₦45,000** > fingerprint (drawn) > Transfer successful. Optionally on the chip: **Save as…** | A payment started from words in a chat; the account read, the name checked; the fingerprint | A staff phone cannot pay an unsaved account (film as the owner). The fingerprint needs a fixture with the pay key (as `pay_fingerprint_test`). **Add to the list** and **Pay these** are not filmed (the "N to pay" foot adds length) |

### Bundle 2 (Episode 2, Pay many, pay bills)
| Film | Base | Real route and labels | Must show | Quirk |
| --- | --- | --- | --- | --- |
| `money-pay-the-riders` | `pay_many_test.dart` 168, 629, 464; `pay_finished_test.dart` 327 | Wallet > **Send** > **Several people** ("One payment to a list of people") > **Pay several people**: **Riders** (what each is due), set the amounts, **What is it for? (for all)** > **Check** ("Check before you pay", "Each person") > the line "Paying several people at once needs your passkey." > **Pay 2 people** > passkey (drawn) > the batch sent | Paying a list in one go; the check; why the passkey | **Use Riders, not Staff** (Staff reads as wages). Do not open the Payments page (Payroll row). A phone with no passkey is told to pay from the web: the fixture must have one. Passkey is a drawn prompt |
| `money-pay-a-supplier-bill` | `pay_in_chat_test.dart` 107, 161 to 200 (`_linked`, `billCard()`); film base `film_you_order_pay_wallet_test.dart` (PIN taps) | Chats > **Bayo Rice Mills** (a linked business) > the bill card BR-0031 "To pay": **Pay by transfer** over **Pay from wallet** > **Pay from wallet** > the sheet **Pay ₦97,500 to Bayo Rice Mills** ("For bill BR-0031 · From your Taskiem wallet", the wallet now) > PIN > toast "Paying Bayo Rice Mills. The bill turns Paid when it lands." > the card says Paying, then Paid, then Bayo's receipt follows. Also real: Money > **Go to** > **Bills** > the bill > **Pay ₦97,500** | Paying a supplier's bill from the chat | The first payment turns **Pay bills from Taskiem** on (toast with "Change it in Money › Bills"); the fixture decides. The Paid state is a cut (the bank's wait is not live) |
| `money-airtime-and-power` | `bills_test.dart` 318, 341, 377, 427, 570; `wallet_page_test.dart` 283 | Wallet > **Bills** ("Airtime, data and bills") > **Airtime**: the number (**My number** or Saved), its network from the number, a quick amount, **Continue** > confirm > then **Electricity**: the company, the type, the meter checked (the name on it large), amount > the token in groups of four with **Copy** | Two quick buys; the meter's name; the token | Never call Money's **Bills** (supplier bills) airtime. A kind with no biller is said in words (`billsNotAvailable`): fixture needs billers |

### Bundle 3 (Episode 3, Money in, money out)
| Film | Base | Real route and labels | Must show | Quirk |
| --- | --- | --- | --- | --- |
| `money-match-in-chat` | `money_in_card_test.dart` 194, 230, 272, 300; `pay_in_chat_test.dart` 380; film base `film_ad_paid_matched_test.dart` + `film_ad_paid_matched_world.dart` (copy to `film_money_ep3_world.dart`) | Chats > **Taskiem**: the card "₦37,500 came in" ("From C••• · into … · time"), "Is this for INV-0014, ₦37,500 due from C•••?" > **Yes, INV-0014** > "Matched to INV-0014." with **Undo** > a second card ₦12,000: **Which is it for?** (pick), or **Later** ("It waits in To match") with **See them in To match** > Chats > Chidi's chat: the **receipt card** ("Taskiem sent this for you", **View receipt**, **Download PDF**) | The business side of an in-app payment: the card, one tap, the receipt | Not Food's/Gadgets' `match-payment` steps again: this one adds Which is it for?, Later and the receipt. The customer paying is not shown (Customer series). A card "Matched by itself" is real too. Download PDF opens a viewer: stop before it |
| `money-take-money-out` | `wallet_page_test.dart` 191 | Wallet > **Withdraw** (needs `run.start`, and a **Withdrawal account** set) > Withdraw page: Ada Obi, "GTBank · ••6789", "Available ₦…", amount 50000 > **Continue** > "You are withdrawing" > **Withdraw ₦50,000** > "Withdraw ₦50,000 to Ada Obi" PIN sheet > "Waiting for an owner's OK" > **Done** | Money to Ada's own bank, with the PIN | The result waits for an owner's OK in the fixture (the app's own state); say "waits for the OK", do not say it arrived. **All of it** not re-read: type the amount |
| `money-pay-it-back` | `storefront_orders_page_test.dart` 176, 368, 589; `pay_finished_test.dart` 355; film base `film_gadgets_deliver_test.dart` (Orders tab) | Bottom bar **Orders** > the red order "₦37,500 due back to the customer" (**Refund due**) > the order's page ("the customer is owed it back") > **Pay it back** > the page **Pay back <ref>**, filled: amount, "a refund", **Their account number**, bank > **Continue** > **Pay ₦37,500** > PIN > Transfer successful; then **Mark refunded** | Paying a customer back from the order | Only an owner sees **Pay it back**, only when the customer did not pay by card. **Could not confirm** the real flow that creates a Refund due order for a transfer-paid order: if the fixture is the only source, say "when an order has to be refunded" and show no earlier step |

### Bundle 4 (Episode 4, Where the money went)
| Film | Base | Real route and labels | Must show | Quirk |
| --- | --- | --- | --- | --- |
| `money-week-and-a-leak` | film `film_ad_where_money_went_test.dart` (copy; set-up `leak_card_test.dart` 128, 183; `money_week_card_test.dart` 125, 199) | Chats > **Taskiem**, Monday: the weekly money card (in, out, leaks found) > **Get the statement (PDF)** shown (stop before the share sheet) > **Send to my accountant** (**Your accountant** saved once in Money > Settings) > the leak card > **Recovered** ("How much came back?" holds ₦1,500) > **Close the leak** > "who and when", **Undo** for 24 hours. Other buttons seen: **Written off**, **Not a leak**, **Assign to** | Where the money went; one leak closed | Clock for Monday, `--time` after the card's printed time. PDF and email hand off to the phone's share sheet: cut |
| `money-spend-and-check` | `expense_card_test.dart` 138, 223; `film_signup_test.dart` (typing) | Chats > **Taskiem** > type "spent 12,000 on diesel at Bright Fuel" > the expense card (**Label**, **Paid from**, **When**) > **Change** ("Change the expense") > **Save** > then type "what did I spend this month?" > the bars, **See it on Money** > Money, the Spending card | One sentence becomes an expense; a month's spending by label | The reply cards are the server's, stood in. Needs `invoice.manage` |
| `money-find-a-payment` | `transactions_page_test.dart` 200, 232, 276, 313, 352; `money_page_test.dart` 239 | Wallet > Recent transactions > **See all transactions** > **Filters** (date, in or out, **Matched**) > a row: "Transaction": amount and status, **Copy reference**, **Share receipt**, **What it paid for**, **What happened**, **Not matched yet** > **Export** (PDF or CSV, **Format**, **Period**; stop at the share sheet) | Finding one payment among many | Export ends in the phone's share sheet: cut. Money's own "Money log" CSV is on Money's Download: not filmed |

### Bundle 5 (Episode 5, Count your stock)
| Film | Base | Real route and labels | Must show | Quirk |
| --- | --- | --- | --- | --- |
| `money-see-what-is-low` | `stock_page_test.dart` 174; `purchases_page_test.dart` 342; film base `film_gadgets_reorder_test.dart` | Chats > **Taskiem** > **Open tools** > **Stock** > **Needs a look**, **Running low** ("Low: order 2") > **Order them** (or the callout **Order** on Supplies: "2 items are low", "Each becomes an order to its supplier") > the draft orders under **Orders to suppliers** > open one: **Approve and send** | The low items, one tap to orders to their suppliers | The chat's low-stock **Reorder** card is already in Food/Gadgets: this is the Stock route. Items with no supplier Taskiem knows are said in words. Spoken label is "Order what is low" |
| `money-goods-came-in` | `purchases_page_test.dart` 342, 324; `purchase_view_test.dart` 138 | Stock > **Orders to suppliers** > the order (PO) > **Goods came in** > **All came** (or **Not all came** > **Record what came**, "18") > **Record** > **Record a payment** > how paid (Transfer) > **Record the payment** | Receiving stock and recording what was paid | **Record a payment** records a payment made; it does not pay. Say "records", never "sends". ₦650,000 is not paid with the PIN here |
| `money-count-your-stock` | `stock_page_test.dart` 491, 267 | Stock > **Add something to count** (name Flour, 20, kg) > **Add it** > **Do you sell it?** > **No, I don't** > "Flour added" > **Counts and losses** > **Count the shelf** > a count in the box ("4 → 1 bag (3 fewer)"), **Why** "rats" > **Record the count** > the month's lost figure; the limit "A count missing more than this is a leak (₦)" > **Save the limit** | Adding something, counting, what is missing | Needs `table.edit` (Ada, not Tunde: unconfirmed). **Scan to count** needs the camera: not filmed |
| `money-products-and-prices` | `products_page_test.dart` 101, 128, 148; film base `film_gadgets_put_goods_in_test.dart` | Chats > **Taskiem** > **Open tools** > **Products** > search "party" > the switch on a row (off, then **Undo**) > **Change a price** (pick, "Now ₦…", **New price**) > **Correct a count** (How many of an item) | Keeping products and prices up to date | Needs `table.edit`. The newer Products page, not the older product form of `food-put-goods-in` |

## Held and not planned
- **HELD: payroll** (old film 19, "Payroll this month"). Payrolla has not registered Taskiem
  (`docs/spec/chat-pay-people.md` 313, 24 November; 605, 7 December: runs use Payrolla's test
  company). The phone's payroll screens exist and are tested against a fake Payrolla; connecting
  happens on the web and approval is a code from another device. **No film, no caption, no line,
  no Flow clip.** If the founder lifts the hold, plan it as a new film `money-payroll-this-month`
  (Today > More > Pay > Payroll; base `payroll_run_test.dart` 256).
- Not planned: claims ("I paid another way"), Sales | Purchases, statement upload, order for a
  customer, the weekly Money page tour (Food and Gadgets film Wallet > Money > This week).

## As filmed (16 December 2026)
Phone clocks (`films.json`): 14:00 for Episodes 1 and 2, 12:30 for Episode 3, 19:00 for week-and-a-leak
and spend-and-check, 13:00 for find-a-payment and Episode 5. No `end` trims. Captions were not changed
except the four in `captions/` (send-to-bayo, pay-from-a-message, airtime-and-power, week-and-a-leak).
Pay films confirm in this order in the app: fingerprint, then PIN, then passkey; the films use the PIN
pad, except pay-from-a-message (fingerprint, drawn) and pay-the-riders (passkey, drawn, always asked for
a list of people).

| Film | Length | Real route as filmed (labels) | Differs from the plan |
| --- | --- | --- | --- |
| `money-send-to-bayo` | 33.7 s | Wallet > Send > Saved person > @bayo, ₦65,000, "stock bought" > Continue > Pay ₦65,000 > PIN > Transfer successful > Done > Wallet | The caption "Check the name and amount, then tap Pay ₦65,000" was 1.6 s: merged with the PIN caption. Ends on the Wallet's Recent transactions |
| `money-pay-in-the-chat` | 31.8 s | Chats > Taskiem > "send 8k to @emeka for a delivery" > Check and pay > Pay > PIN > Done > card says Paid | As planned |
| `money-pay-from-a-message` | 28.9 s | Chats > Musa Gas > Pay this account > Continue > Pay ₦45,000 > fingerprint (drawn) > Transfer successful ("Saved as @musa" toast) > Done > chat | Last caption reworded: the toast is gone in the chat, and the chip still reads Pay this account |
| `money-pay-the-riders` | 44.4 s | Wallet > Send > Several people > Riders (Emeka ₦18,000, Kunle ₦12,000) > Check > Pay 2 people > passkey (drawn) > Paid | As planned |
| `money-pay-a-supplier-bill` | 30.6 s | Chats > Bayo Rice Mills > BR-0031 > Pay from wallet > PIN > Paying > Paid, receipt | Paid is the stand-in's state |
| `money-airtime-and-power` | 64.9 s | Wallet > Bills > Airtime (Tunde, MTN, ₦2,000) > Pay > PIN > Bought; Bills > Electricity (Ikeja Electric, meter, ₦10,000) > PIN > token | "Tunde's phone tops up" reworded to what the receipt shows. The longest film |
| `money-match-in-chat` | 35.8 s | Taskiem chat > Yes, INV-0014 > Matched, Undo > ₦12,000 > Later > Chats > Chidi's receipt card > View receipt | Which is it for? shown, not tapped |
| `money-take-money-out` | 33.8 s | Wallet > Withdraw > 50000 > Continue > Withdraw ₦50,000 > PIN > "Waiting for an owner's OK" > Done | Never says the money arrived |
| `money-pay-it-back` | 55.0 s | Orders > the red order > Chidi's order > Pay it back > account, bank > Continue > Pay ₦37,500 > PIN > Done > Mark refunded | Refund due order is the fixture's |
| `money-week-and-a-leak` | 27.3 s | Taskiem chat, Monday's card > Send to my accountant > Email the files > the leak card > Recovered > Close the leak > Undo | Get the statement (PDF) shown, not tapped (caption changed) |
| `money-spend-and-check` | 37.9 s | Taskiem chat > "spent 12,000 on diesel at Bright Fuel" > Change > Fuel > Done > Save > "what did I spend this month?" > See it on Money | The typed sentence names the invented Bright Fuel |
| `money-find-a-payment` | 40.1 s | Wallet > See all transactions > Filters (Money in, Matched) > Apply > Export (shown) > the payment > Copy reference | Export and Share receipt not tapped |
| `money-see-what-is-low` | 28.6 s | Taskiem chat > Open tools > Stock > Open stock > Needs a look > Supplies > Approve and send | Two drafts: Bayo Rice Mills and the invented Surulere Oil Depot |
| `money-goods-came-in` | 41.9 s | Stock > Orders to suppliers > PO-0013 > Goods came in > Not all came > 18 > Record what came > Record a payment > Record the payment | ₦585,000 recorded (what came), not ₦650,000 |
| `money-count-your-stock` | 48.1 s | Stock > plus > Add something to count (Flour, 20, kg) > No, I don't > Count the shelf > rats > Record the count > limit 10000 > Save the limit | Scan to count not tapped |
| `money-products-and-prices` | 45.6 s | Taskiem chat > Open tools > Products > More > Hide or show products > party pack off, Undo > Change a price > 52000 | Correct a count not filmed (no tap route) |

## Report back (per film)
Test file, frames folder, running time, the compose `--time`, captions with times (`cues.json`),
the real route as filmed (exact labels), and anything that differs from the plan. Do not commit.
After filming: fill `FIDELITY.md`, write `captions/` overrides if a caption must change, set
`films.json` times, and rebuild Episode 0's reel (`episodes/00-a-week-of-money-and-stock/`).
**All four are done** (16 December 2026).
