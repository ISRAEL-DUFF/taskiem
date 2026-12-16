# How the Phones and gadgets footage differs from the real app

The footage is the phone app's own screens, drawn by its test runner, with Techline Gadgets'
data. All 17 films were **re-rendered on the current app (frozen main 5436991b)**. It is **not**
a recording of a live server. This file says, film by film, what is stand-in or left out, so
nothing is claimed that the app does not do. Read it before publishing; if a caption in the
footage says more than the app shows, trim it.

## For every film
- The server is a stand-in: its answers are made up in the story's names, amounts and dates. No
  real money moves and no real customer data is shown. All names, phone numbers, account numbers,
  references and addresses are invented.
- Text that comes from the server (an answer, an alert's line, an invoice's send message) is
  illustrative of the app's answers, not copied from a live run. Numbers are the story's.
- Products are invented (Nova X5, Pulse tablet, Volt power bank, a charger); no real brand is shown
  or said. **Never claimed, because the app does not do it:** IMEI or serial numbers per device,
  warranty, repairs, trade-ins, instalment sales for customers.
- Light theme only. Phone clocks (`films.json`): 13:00 for open-your-shop, be-found, put-goods-in,
  add-staff and find-a-supplier; 14:00 for sell-at-counter, customer-order, send-invoice,
  match-payment, tasks-and-handover, a-deal and app-lock; deliver 13:40; approve-a-payment 14:30;
  reorder, price-list and know-your-numbers 11:00 (a morning). No film is trimmed.
- The phone, status bar, keyboards, the fingerprint prompt and the tap ring are drawn by the
  compositor, not the app. Android's real fingerprint dialog differs.
- A "cut" (Kehinde's phone, Maryam's phone, Ikenna's phone) is a separate set-up, not one live run.
- **Payments work fully in the app.** A customer pays a business inside the app by transfer or from
  the wallet, and the business matches what arrives. Nothing here says or implies otherwise. Paying
  other people (the Pay sheet to a person, Send, Withdraw, payroll) is not filmed or narrated.
- Positioning: Taskiem runs the shop's work beside the chats it already has. The films and lines
  never say it replaces WhatsApp.
- **Call to action and trial.** `series.json` and Episode 10's closing line say **Start your free
  trial**. The app's new sign-up screen has **no "free for 14 days" line or any trial wording**, so
  the series quotes **no trial length** and none is to be invented. The words "free trial" are an
  open question for the owner of the series (see `README.md`, section 6).
- Every step is a real button a viewer can repeat; the films begin on a screen the person has
  already opened where noted below.

## Where the series differs from the first outline, because the app differs
- **Sizes and colours really take two axes** (Storage 64, 128, 256 GB by Colour Black, Blue, Gold:
  nine cells, a count in each). That is the **"Sizes and colours: Set up" editor on a product's own
  form**; the Products list's "Make one product with sizes and colours" button only groups existing
  products and has no counts, so it is not filmed.
- **The morning briefing's tile shows what is low, not which variant.** It cannot name Nova X5,
  128 GB, Blue, so the outline's hero feature for Episode 9, **"low stock told per variant", is not
  shown and not said**. The low-stock card in **gadgets-reorder** (Episode 7) does name the variant
  ("Nova X5, 128 GB, Blue"), and that is where the variant is told.
- **Maryam is added as a Shift manager**, not a cashier (Handover is a Shift manager tool). She is
  described as the sales attendant in the story. The rendered first caption of the approvals film
  said "his cashier", so it is overridden (see below).
- **The WhatsApp order card is a stand-in** (see gadgets-customer-order). The reader runs on the
  server and matches a said size only when it equals the stored value, so the narration says only
  that **Taskiem reads the message into an order card** and never promises that it always matches
  a variant.
- **No IMEI/serial, no warranty, no repairs, no trade-ins, no instalments** are filmed, said or implied.

## Episode 1
**gadgets-open-your-shop** (36.1 s, 13:00): follows the app's real first screen, **Welcome**: phone
number and Continue, the WhatsApp code, name, "18 or over", the terms, Create. Then Chats > Start
something > A business > the business name > I sell things > Start the business. There is **no
sign-up conversation, no "Phones and gadgets" tile, no pay-methods step and no trial line** any
more; the category is chosen later, by Be found. The code and the name are typed on the
compositor's keyboard.
**gadgets-be-found** (29.7 s, 13:00): Chats > the menu (More about the chats) > Your business in
Explore > Be found in Explore, area Computer Village, Ikeja, What you sell **Phones and gadgets**
(a real category), Save. Two phones, a cut between them: Kehinde, a reseller (a business), taps the
green plus on Chats > **Find a business**, not the Discover tab. The other cards in the list and
the letters on cards are the stand-in's; Kehinde's account is invented.

## Episode 2
**gadgets-put-goods-in** (54.7 s, 13:00): Open tools > Products > Add product, with a photo, the
category Phones and the price ₦185,000; then **Set up sizes and colours** on the product: Storage
(64, 128, 256 GB) by Colour (Black, Blue, Gold), a box for every pair filled with 5, then 128 GB,
Blue changed to 12 (the story's best seller), Save changes. The camera is a stand-in that returns a
drawn phone picture (the phone's camera screen is not shown). Tools-panel counts may be the
fixture's.

## Episode 3
**gadgets-sell-at-counter** (35.5 s, 14:00): the real Sell sheet: Choose, 128 GB and Blue, a charger
(One more), the bar at ₦191,500, Next, Transfer, Record the sale. After "Record the sale" **the sheet
steps back to the item list, so the person taps Close**: that is the app's real behaviour. The Nova
X5's sizes, colours and counts and the charger (₦6,500) are the story's stand-ins. **Stock does not
visibly go down.** The rendered caption "It is saved, and stock goes down" is the app's own line and
is not overridden; the narration says only "She taps Record the sale." and "The sale is in." Trim that
caption if it matters. No Sale card is shown.
**gadgets-customer-order** (21.4 s, 14:00): the order card is a recorded-style **draft** that matches
Chiamaka's message ("128 GB, Blue", ₦185,000), not Taskiem reading it live. The delivery fee (2,000)
is typed, then Save, then Confirm; the confirmed order **TG-1, ₦187,000** is the app's confirmed
state with the story's amounts (the stand-in server recomputes totals). The reference and her
number are invented. No WhatsApp-sent confirmation is shown.

## Episodes 4 and 5
**gadgets-send-invoice** (28.9 s, 14:00): Open tools > Invoices > New invoice, Okoro & Sons Ltd
with their phone number, ten Pulse tablets at ₦1,200,000, Send it, and back in Invoices **INV-0014
Sent**. The line that Taskiem texts them the invoice and link is the story's, from the send answer.
Names are shown in full; the real list may mask them.
**gadgets-match-payment** (18.0 s, 14:00): uses the **chat's money-in card** ("A payment of
₦1,200,000 is not matched yet"): Match to INV-0014, then "Matched to INV-0014. It is now paid." with
Undo, then the chat's tools > Invoices shows INV-0014 **Paid**. **Money > To match is not filmed.**
"TRF FROM OKORO AND SONS" is the fixture's style of description; the amount is the story's.
**gadgets-deliver** (27.6 s, 13:40): Chats > the Taskiem row > Assign rider > Emeka > Back to Chats >
the Orders tab > the order **TG-2031**: offered, accepted, picked up, delivered and paid in cash
(₦187,000). The rider's moves are made on the stand-in server between frames (cuts, not live
waits), and **the rider's WhatsApp side is stood in**: the offer is not shown arriving on Emeka's
phone. The chat-to-Orders switch is a cut. The reference TG-2031 is the fixture's; the confirmed
order in Episode 3 is TG-1.

## Episode 6
**gadgets-add-staff** (29.6 s, 13:00): Today > Your team > Staff > Add staff > What they do > **Shift
manager** > Send the invitation, then Waiting to join. Joining by WhatsApp is not an app screen: a
cut shows Maryam on the Team page, in today.
**gadgets-tasks-and-handover** (47.6 s, 14:00): the phone app has **no "tag @Maryam in the chat" way**
to give a task and **no due-date field**: a task is given from Open tools > Tasks > Give a task, with
"Count the chargers by 2pm" typed into the words ("by 2pm" is only in the words). A cut shows
Maryam's phone (a shift manager), where she taps Done; then Handover: the shift's total (₦428,500 in
11 sales, the story's stand-in), the cash counted and **₦500 short**, Hand over.

## Episode 7
**gadgets-find-a-supplier** (23.8 s, 13:00): starts from the Chats **plus** button, "Find a
business to link with". Gwarzo Distributors (Kano) and the other businesses listed are the
stand-in's; the film ends on Requested, so Alhaji Gwarzo's acceptance is not filmed.
**gadgets-reorder** (20.8 s, 11:00): the low-stock card ("Nova X5, 128 GB, Blue, is low: 2 left",
the one place in the series that names the variant), **Reorder 20**, Gwarzo's price list with 20
phones, Review order, Place order, ₦2,800,000. The price list (₦140,000 a phone) is invented; the
sent state is the card going, not a confirmation page.

## Episode 8
**gadgets-price-list** (38.3 s, 11:00): Open tools > Price lists > the list shared with Kehinde
Alabi > **Lower price for more** (from 10 phones at ₦178,000), Save, the list opened again; then
Products > the Nova X5 > **Lowest price ₦172,500**, Save changes. The film now **ends after Save
changes**. Typed amounts may show without commas. Saves go to a stand-in server. The ₦185,000 list
price is in the data, not read out.
**gadgets-a-deal** (30.6 s, 14:00): all on the Gadgets side of the app; Kehinde's own screens are not
filmed. Maryam taps **Counter**, types ₦3,600,000 (3% off is shown), **Send counter**; Kehinde's
counter of ₦3,450,000 is under Ikenna's lowest price (₦3,500,000), so **Accept waits for the
owner's OK**; Ikenna sees it and taps **Agree ₦3,450,000**; the card goes. The thread is cut between
set-ups. The card's title is the app's real string; the rest of its line and all amounts are the
story's. **The credit limit and the days to pay are not shown**, so they are not said.

## Episode 9
**gadgets-know-your-numbers** (34.0 s, 11:00): the morning briefing card (yesterday's sales with the
week's bars, what is owed, tiles for what is low and today's deliveries), then the **Wallet tab**,
the **Money** button, today against a usual Thursday, a scroll to the hours, fees and latest
payments, and **This week** (₦4,792,000 in, ₦2,580,000 out). The figures are the story's; the
briefing's own figures are not read out. The earlier film's "how did we do" answer is not in this
film.

## Episode 10
**gadgets-approve-a-payment** (21.1 s, 14:30): the Needs your OK card in Taskiem's own conversation,
the Approve sheet with the **first-payment notice**, a comment, Approve. There is **no fingerprint,
PIN or passkey step**, because the story's approval has no step-up; do not say there is. The account
number is made up.
**gadgets-app-lock** (28.1 s, 14:00): Chats > More about the chats > Settings > the **App lock switch**
(the phone asks for a fingerprint) > the "Every time it opens" row > Back to Settings. Ikenna then
leaves and comes back: the **Unlock** prompt and a fingerprint. Leaving for a few minutes is a clock
jump, not drawn. The fingerprint prompt is drawn by the compositor.

## Overrides and trims, in one place
- `captions/gadgets-approve-a-payment.json`: the first caption, which rendered as "Maryam, his
  cashier, asks to pay...", becomes "Maryam, his shift manager, asks to pay Gwarzo Distributors for
  new stock." (the other five captions and every time are unchanged). This is a correction of fact,
  not a merge.
- No caption slot is under 2 s (the two 2.0 s slots, in gadgets-send-invoice and gadgets-deliver,
  carry the shortest lines), so no captions were merged for length. The earlier overrides for
  gadgets-sell-at-counter are removed (see Episode 3).
- `films.json` has **no `end` trims**.

## Episode 0
The reel is ten beats, one from each of Episodes 1 to 10, in order (105.9 s in all, each beat
10.0 to 12.0 s): open-your-shop 22.0 to 32.0, put-goods-in 43.4 to 53.4, customer-order 0.0 to
10.0, match-payment 0.0 to 11.0, deliver 16.8 to 27.6, tasks-and-handover 36.0 to 46.5, reorder 0.0
to 10.8, a-deal 18.4 to 28.4, know-your-numbers 0.0 to 10.8, approve-a-payment 8.4 to 20.4. Each has
its own caption, chapter tag and narration line (`episodes/00-one-week-at-techline/episode.json`,
`reel`). Taps and keyboards in each beat are kept, and each beat inherits the differences listed
for its film. It never shows or says more than the chapters do.
