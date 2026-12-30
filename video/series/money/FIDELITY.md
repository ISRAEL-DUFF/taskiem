# How the Money and stock footage differs from the real app

The footage is the phone app's own screens, drawn by its test runner with Ada's Kitchen's data, on
the current app (frozen main 5436991b). All 16 films were filmed and are 627.8 s in all. It is
**not** a recording of a live server. This file says, film by film, what is stand-in or left out, so
nothing is claimed that the app does not do. Read it before publishing; if a caption in the footage
says more than the app shows, trim it.

## For every film
- The server is a stand-in: its answers (the Taskiem chat's cards, the bank's "who owns this account",
  a bill turning Paid, a withdrawal waiting for an owner) are made up in the story's names, amounts and
  dates. **No real money moves** in the footage and no real customer data is shown. All names, phone
  numbers, account numbers, references, meter and token numbers and dates are invented. Dates on
  receipts and transactions (12 Nov, 16 Dec 2026) are the stand-in's.
- **Payments work fully in the app.** Nothing here says or implies otherwise: no "test mode", no
  "practice", no "demo".
- **The confirm order in the app is fingerprint, then PIN, then passkey** (`pay_confirm.dart`). The
  fingerprint is used when the phone holds the person's pay key (up to ₦500,000); the PIN pad pays up
  to ₦100,000 a payment (not for a changed account, the owner's OK or a list of people); the passkey is
  asked for a list of people always, and over the limits. **The films use the PIN pad**, typed on the
  app's own keypad, so every PIN film pays at most ₦100,000 (the earlier ₦650,000 plan was over both
  limits). The two exceptions are drawn on purpose: **pay-from-a-message** (fingerprint) and
  **pay-the-riders** (passkey).
- **The fingerprint and passkey prompts are drawn by the film's compose step** (`Film.system`), not by
  the app, and not Android's own dialog, which looks different. The captions say "the phone asks".
- The phone, status bar, keyboards, tap ring and those two prompts are drawn by the compositor.
- Light theme only. Phone clocks (`films.json`): 14:00 for the three films of Episode 1 and the three of
  Episode 2; 12:30 for the three of Episode 3; 19:00 for week-and-a-leak and spend-and-check; 13:00 for
  find-a-payment and the four stock films of Episode 5. No film is trimmed (no dead air).
- Cuts between set-ups are separate runs, not one live take; where a state changes between frames (a
  bill going from Paying to Paid, a rider's batch becoming Sent) the stand-in server made the change.
- Positioning: Taskiem runs the kitchen's money and stock beside the chats Ada already has. The films and
  lines never say it replaces WhatsApp. No trial length, no end-to-end encryption claim. The call to
  action is "Start with Taskiem".
- Pidgin lines are drafts for a native speaker to check; English is the source.
- Every step is a real button a viewer can repeat in the real app, from the screen named.

## Not filmed, not said, not implied
- **Payroll** (and Payrolla): **held**, because Payrolla has not registered Taskiem. No film, caption,
  line or Flow clip.
- **The Payments page**: it shows a **Payroll** row ("Salaries, paid through Payrolla"), so every route
  goes through Wallet > Send instead.
- **A statement upload** (the phone's file picker), **Scan to count** (the camera), **Get the statement
  (PDF)** (opens the share sheet) and **Share receipt** (the share sheet): the buttons can be seen, none
  is tapped.
- **Correcting a count by typing**: the Products page's **Correct a count** has no tap route the film
  could take; it is not filmed.
- The customer paying (the Customer series), the daily summary and monthly email (no app setting found),
  printed shelf labels, POS.

## Episode 1
**money-send-to-bayo** (33.7 s, 14:00): Wallet tab > the round **Send** > **Saved person** > **@bayo**,
**₦65,000**, "stock bought", **Continue** > the Confirm page > **Pay ₦65,000** > the PIN pad, typed by
taps ("It pays up to ₦100,000") > **Transfer successful** > **Done** > the Wallet, with the payment under
Recent transactions. The Confirm page shows the bank's name and a first-payment warning: those are the
stand-in bank's. Bayo Rice Mills, the account and the amount are the story's. Two captions are merged in
`captions/money-send-to-bayo.json` (the one that said "Check the name and amount, then tap Pay ₦65,000"
ran 1.6 s). The receipt's **Share receipt** is shown, not tapped.
**money-pay-in-the-chat** (31.8 s, 14:00): Chats > the **Taskiem** chat > "send 8k to @emeka for a
delivery" typed on the keyboard > **Check and pay** > the Confirm page > the PIN pad > Transfer
successful > Done > the card now says **Paid**. **The reply card ("Ready to pay ... Check and pay") is the
stand-in server's answer**, shown as the app draws it; the narration says only that Taskiem prepares it.
Emeka's account (Guaranty Trust Bank ••4412), "The fee shows after paying" and the label Delivery are
stand-ins.
**money-pay-from-a-message** (28.9 s, 14:00): Chats > Musa Gas > the message "Gas refill ₦45,000.
0123456789 Access, Musa Gas" > **Pay this account** > the number, bank and amount filled in >
**Continue** > the bank names the owner > **Pay ₦45,000** > **the fingerprint prompt (drawn, 1.9 s)** >
Transfer successful, with a "Saved as @musa" toast > Done > back in the chat. Filmed as the owner (a
staff phone cannot pay an unsaved account). **The last caption was rewritten** (it said the account is
saved as @musa, but the toast has gone by then) to "Back in the chat, Musa Gas is now a saved person."
The chip under the message still reads **Pay this account** in the last frames; the saved name is shown
only by the toast on the receipt. **Add to the list** and **Pay these** are not filmed. Musa Gas and the
account are invented.

## Episode 2
**money-pay-the-riders** (44.4 s, 14:00): Wallet > **Send** > **Several people** > **Riders** (Emeka
₦18,000, Kunle ₦12,000, ₦30,000) > "a delivery" for all > **Check** > "Check before you pay" > the line
"Paying several people at once needs your passkey." > **Pay 2 people** > **the passkey prompt (drawn,
2.2 s, "Confirm with your passkey")** > both rows turn Paid. **Paying several people always asks for the
passkey**, never the PIN. "Riders" is used, not Staff, so nothing sounds like wages. The batch's Sent
state is the stand-in's. The Payments page is not opened.
**money-pay-a-supplier-bill** (30.6 s, 14:00): Chats > Bayo Rice Mills (a linked business) > the bill
card BR-0031 (₦97,500, three bags) > **Pay from wallet** (below **Pay by transfer**) > the sheet "Pay
₦97,500 to Bayo Rice Mills" > the PIN pad > the toast "Paying Bayo Rice Mills. The bill turns Paid when
it lands." > the card says Paying, then Paid, and Bayo's receipt follows. **The move from Paying to Paid
is the stand-in's** (the bank's wait is not live). Ada's wallet balances on the sheet (₦412,000 now, ₦314,500
after paying) are the story's.
**money-airtime-and-power** (64.9 s, 14:00): Wallet > **Bills** > **Airtime** > Tunde Bakare from the
saved numbers > MTN picked from the number > ₦2,000 > **Continue** > Confirm > **Pay ₦2,000** > PIN >
**Bought**, MTN airtime, Status Successful (fee ₦100). Then Bills > **Electricity** > Ikeja Electric >
the meter number checked, **ADA'S KITCHEN** shown large > ₦10,000 > **Continue** > **Pay ₦10,000** > PIN >
the token in groups of four with **Copy**. **The caption "Tunde's phone tops up" was rewritten** (no
frame shows a phone topping up) to "The airtime is bought. The receipt shows Successful." The meter,
its name and address and the token (1234 5678 9012 3456 7890, 44.4 kWh) are invented. This is Wallet >
Bills; Money's own Bills page is the supplier bills of the film before. At 64.9 s it is the longest.

## Episode 3
**money-match-in-chat** (35.8 s, 12:30): Chats > Taskiem > the card "₦37,500 came in ... Is this for
INV-0014?" > **Yes, INV-0014** > "Matched to INV-0014. It is now paid." with **Undo** > a second card,
₦12,000 (it fits no invoice), **Later** ("Left for later. It waits in To match.") > Chats > Chidi's chat
with Taskiem's **receipt card** > **View receipt** (the receipt page, RCT-2026-0014, "Paid in full").
**Which is it for?** is on the screen but not tapped; **Download PDF** is not tapped. The money-in
cards, the "C•••" mask and the receipt are the stand-in's; the customer paying is not shown (Customer
series).
**money-take-money-out** (33.8 s, 12:30): Wallet > **Withdraw** (to Ada's saved account, Ada Obi, GTBank
••6789; ₦382,500 available) > ₦50,000 typed > **Continue** > "You are withdrawing" > **Withdraw ₦50,000**
> the PIN sheet > **"Waiting for an owner's OK"** > **Done**. **The film ends on the wait and never
says the money arrived**: the app says the withdrawal waits for an owner's OK, and that is all the
captions and lines say. The wait is the stand-in's state. "All of it" is not tapped; the amount is typed.
**money-pay-it-back** (55.0 s, 12:30): Orders tab > the red order (money due back) > Chidi's order
> **Pay it back** > ₦37,500 and "a refund" filled > Chidi's account number typed > **Choose the bank**
and his bank picked > the bank says CHIDI OKONKWO > **Continue** > **Pay ₦37,500** > PIN > Transfer
successful > **Done** > **Mark refunded**. **The order in Refund due is the fixture's**; we could not
confirm that the real server puts a transfer-paid order there, so no caption says how it got there
(it says only that Ada owes Chidi). Only an owner sees **Pay it back**. Chidi's account number is
invented.

## Episode 4
**money-week-and-a-leak** (27.3 s, 19:00): Chats > Taskiem > Monday's money card ("30 November to 6
December": In ₦2,486,000, Out ₦1,284,000, 14 invoices paid, fees ₦18,400, 2 not explained ₦45,000, 1
leak ₦1,500) > **Send to my accountant** > the sheet (Bola Adeyemi, the files ticked) > **Email the
files** > the toast "Emailed to Bola Adeyemi" > the leak card ("₦1,500 more in fees than agreed", a fee of
₦4,500 where the agreed rate makes ₦3,000) > **Recovered** > **Close the leak** > "closed by you", **Undo
for 24 hours**. **Get the statement (PDF) is on the card but not tapped** (it opens the share sheet), so
the caption was changed to say only that the card has it. The figures, the accountant's name and email
(bola@example.com) are the stand-in's.
**money-spend-and-check** (37.9 s, 19:00): Chats > Taskiem > "spent 12,000 on diesel at Bright Fuel" typed >
the expense card (Not saved) > **Change** > **Fuel** > **Done** > **Save** (Saved) > "what did I spend
this month?" typed > "Spent this month ₦1,285,500" with bars by label > **See it on Money** > Spending
by label. **The reply cards are the stand-in server's.** The sentence names **Bright Fuel**, an invented
fuel seller, as typed on screen and in the caption; the narration leaves it out. The month's figures are the
story's.
**money-find-a-payment** (40.1 s, 13:00): Wallet > Recent transactions > **See all transactions** >
**Filters** > **Money in**, **Matched** > **Apply** > **Export** (the sheet with Period, Format PDF
or CSV, **Share the statement**: shown, **not tapped**) > Chidi's ₦37,500 > the Transaction page (matched
to INV-0014, Pending 10:40, Successful 10:41) > scroll > **Copy reference** ("Reference copied");
**Share receipt** is beside it, not tapped. The list's other rows and the times are the stand-in's.

## Episode 5
**money-see-what-is-low** (28.6 s, 13:00): Chats > Taskiem > **Open tools** > **Stock** (rice and cooking
oil marked low) > **Open stock** > **Needs a look**, "Low: order 2" > Supplies "2 items are low" > two drafts, PO-0014 to Bayo Rice Mills (₦650,000) and PO-0015 to
**Surulere Oil Depot** (₦150,000, 12 jerrycans) > **Approve and send** on Bayo's > it goes ("On the way",
Sent); the oil draft waits. **Surulere Oil Depot is an invented supplier**, as are the prices and PO
numbers. The stock figures (rice 4 bags at ₦32,500, oil at ₦12,500) are the story's.
**money-goods-came-in** (41.9 s, 13:00): Stock > Orders to suppliers > PO-0013 from Bayo Rice Mills, 20
bags, ₦650,000 > **Goods came in** > **Not all came** > 18 typed > **Record what came** ("Recorded, and the
supplier is told") > the order is Part received, **₦585,000** owed > **Record a payment** > the amount
(₦585,000) filled, **Transfer** > **Record the payment**. **The payment is ₦585,000, what came (18
bags), not the ₦650,000 ordered.** **Record a payment records a payment already made by transfer; it
does not send money**, so the captions say "records", never "pays" or "sends", and no PIN is used here.
The "Bayo is told" step is the stand-in's.
**money-count-your-stock** (48.1 s, 13:00): Stock > the plus > **Add something to count** > Flour, 20, kg
> **Add it** > "Do you sell it?" > **No, I don't** > "Flour added" > **Count the shelf** > rice should be
4 bags, counted 1 (3 fewer) > "rats" > **Record the count** ("Count recorded") > "3 lost (₦97,500 at
cost)" > the limit 10000 typed > **Save the limit** ("Saved"). The camera route **Scan to count** is on
the screen and not tapped. Filmed as Ada (counting needs table edit; not checked for Tunde). The shelf's
other items (beans 18 bags) are the story's.
**money-products-and-prices** (45.6 s, 13:00): Chats > Taskiem > **Open tools** > **Products** > **Open
products** > **More** > **Hide or show products** > "party" searched > the party pack's switch off
> **Undo** > Back on Products > **More** > **Change a price** > the party pack (₦48,000) > 52000 typed >
₦52,000. **Correct a count** is not filmed: the page's count correction has no tap route the film could
take. Needs table edit; the party pack is Food's.

## Where the series differs from the first outline, because the app differs
- **₦650,000 to Bayo became ₦65,000** (and the bill ₦97,500, the rider ₦8,000): the PIN pays up to
  ₦100,000 and the fingerprint up to ₦500,000, so a ₦650,000 payment could show neither. The ₦650,000
  stock purchase appears only as an order whose received part (₦585,000) is recorded.
- **Money is a button on the Wallet card**, not a tab; the weekly Money page tour is Food's and Gadgets'.
- **Stock orders come from Running low > Order them** (or the callout Order on Supplies).
- **The Send flow is a sheet "Send money" then a Pay page with Continue**, not "Next".
- **A typed payment returns a card with Check and pay**, not a link.
- **A list of people always asks for the passkey**, so Episode 2 draws the passkey, not a PIN.

## Held
- Payroll (Payrolla has not registered Taskiem).
