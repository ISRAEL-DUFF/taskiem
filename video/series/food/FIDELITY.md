# How the Food footage differs from the real app

The footage is the phone app's own screens, drawn by its test runner, with Ada's Kitchen's data.
All 17 films were **re-rendered on the current app (frozen main 5436991b)**. It is **not** a
recording of a live server. This file says, film by film, what is stand-in or left out, so nothing
is claimed that the app does not do. Read it before publishing; if a caption in the footage says
more than the app shows, trim it. (The earlier Food cut is replaced; its flaws, listed at the
end, are gone.)

## For every film
- The server is a stand-in: its answers are made up in the story's names, amounts and dates. No
  real money moves and no real customer data is shown. All names, phone numbers, account numbers,
  references and addresses are invented.
- Text that comes from the server (an answer, an alert's line, an invoice's send message) is
  illustrative of the app's answers, not copied from a live run. Numbers are the story's.
- Light theme only. Phone clocks (`films.json`): 13:00 for open-your-shop, be-found, put-goods-in,
  price-list, a-deal, approve-a-payment and app-lock; 13:30 for sell-at-counter, customer-order,
  send-invoice, match-payment, deliver and add-staff; tasks-and-handover 14:00; find-a-supplier
  21:00; reorder 09:00; know-your-numbers 11:00. No film is trimmed.
- The phone, status bar, keyboards, the fingerprint prompt and the tap ring are drawn by the
  compositor, not the app. Android's real fingerprint dialog differs.
- A "cut" (Chioma's phone, Tunde's phone, Ada's phone) is a separate set-up, not one live run.
- **Payments work fully in the app.** A customer pays a business inside the app by transfer or from
  the wallet, and the business matches what arrives. Nothing here says or implies otherwise.
  Paying other people (the Pay sheet to a person, Send, Withdraw, payroll) is not filmed or
  narrated.
- Positioning: Taskiem runs the kitchen's work beside the chats it already has. The films and lines
  never say it replaces WhatsApp.
- **Call to action and trial.** `series.json` says **Start your free trial**. The app's new sign-up
  has **no "free for 14 days" line or any trial wording**, so the series quotes **no trial length**
  and none is to be invented. The words "free trial" are an open question for the owner of the
  series (see `README.md`, Notes).
- Every step is a real button a viewer can repeat; the films begin on a screen the person has
  already opened where noted below.

## Where the series differs from the first outline, because the app differs
- **Tunde is added as a Shift manager**, not a cashier (Handover is a Shift manager tool). The
  earlier film added him as a Cashier and then showed a Handover: that flaw is fixed. One
  leftover: the first caption of **food-approve-a-payment** (rendered by the app's film) still
  calls him "her cashier"; it is **not overridden**, and the narration says only "Tunde asks to
  pay Bayo". Override it to "her shift manager" if the series wants one role throughout.
- **The WhatsApp order card is a stand-in** (see food-customer-order): the narration says only that
  Taskiem reads the message into an order.
- **Sizes**: the grid is the **"Sizes and colours: Set up" editor on a product's own form**; the
  Products list's "Make one product with sizes and colours" button only groups existing products
  and has no counts, so it is not filmed.
- The earlier "Food is number 1" sign-up reply, the pay-methods question and "free for 14 days"
  **no longer exist** in the app and are neither shown nor said.

## Episode 1
**food-open-your-shop** (34.5 s, 13:00): follows the app's real first screen, **Welcome**: phone
number and Continue, the WhatsApp code, name, "18 or over", the terms, Create. Then Chats > Start
something > A business > the business name > I sell things > Start the business. There is **no
sign-up conversation, no Food tile, no pay-methods step and no trial line** any more; the category
is chosen later, by Be found. The code and the name are typed on the compositor's keyboard.
**food-be-found** (28.9 s, 13:00): Chats > the menu (More about the chats) > Your business in
Explore > Be found in Explore, area Yaba, Lagos, What you sell **Food and drinks** (a real
category), Save. Two phones, a cut between them: Chioma, a buyer, taps the green plus on Chats >
**Find a business**, not the Discover tab. The other cards in the list and the letters on cards are
the stand-in's; Chioma's account is invented.

## Episode 2
**food-put-goods-in** (42.5 s, 13:00): Open tools > Products > Add product, with a photo, the
category Party packs (typed), and the price **₦48,000**; then the party pack's own
**sizes and colours** editor: one choice, Size, with the values 5 plates, 10 plates, 20 plates,
10 in every size (Fill), then the 20 plates changed, Save changes. The camera is a stand-in that
returns a drawn party-pack picture (the phone's camera screen is not shown). Tools-panel counts
may be the fixture's.

## Episode 3
**food-sell-at-counter** (26.2 s, 13:30): the real Sell sheet: two jollof rice (₦3,500 each) and one
zobo (₦1,500) by One more, the bar at ₦8,500, Next, Transfer, Record the sale. After "Record the
sale" **the sheet steps back to the item list, so the person taps Close**: that is the app's real
behaviour. The items and prices are the story's stand-ins. **Stock does not visibly go down.** The
rendered caption "Tap Record the sale. It is saved, and stock goes down." says more than the
frames show, so it is **overridden** in `captions/food-sell-at-counter.json` (see below). No Sale
card is shown.
**food-customer-order** (21.4 s, 13:30): the order card is a recorded-style **draft** that matches
Chioma's message (two jollof rice and a zobo, ₦8,500), not Taskiem reading it live. The delivery fee
(1,500) is typed, then Save, then Confirm at ₦10,000; the confirmed order **AK-1** is the app's
confirmed state with the story's amounts (the stand-in server recomputes totals). The reference and
her number are invented. No WhatsApp-sent confirmation is shown.

## Episodes 4 and 5
**food-send-invoice** (28.9 s, 13:30): Open tools > Invoices > New invoice, Chinedu Okonkwo with his
phone number, "Office lunch", 15 packs, ₦37,500, Send it, and back in Invoices **INV-0014 Sent**.
The line that Taskiem texts him the invoice with a pay link is the story's, from the send answer.
Names are shown in full; the real list may mask them.
**food-match-payment** (18.0 s, 13:30): uses the **chat's money-in card** ("A payment of ₦37,500 is
not matched yet"): Match on INV-0014, then "Matched to INV-0014. It is now paid." with Undo, then
the chat's tools > Invoices shows INV-0014 **Paid**. **Money > To match is not filmed.** "TRF FROM
OKONKWO C" is the fixture's style of description; the amount is the story's.
**food-deliver** (27.6 s, 13:30): Chats > the Taskiem row > Assign rider > Emeka > Back to Chats >
the Orders tab > the order: offered, accepted, picked up, delivered and paid ₦10,000 in cash at the
door. The rider's moves are made on the stand-in server between frames (cuts, not live waits), and
**the rider's WhatsApp side is stood in**: the offer is not shown arriving on Emeka's phone. The
chat-to-Orders switch is a cut. The order's reference here is the fixture's, not the AK-1 of
Episode 3.

## Episode 6
**food-add-staff** (29.4 s, 13:30): Today > Your team > Staff > Add staff > What they do > **Shift
manager** > Send the invitation, then Waiting to join. Joining by WhatsApp is not an app screen: a
cut shows Tunde on the Team page, in today.
**food-tasks-and-handover** (48.1 s, 14:00): the phone app has **no "tag @Tunde in the chat" way** to
give a task and **no due-date field**: a task is given from Open tools > Tasks > Give a task, with
"Restock the drinks fridge by 2pm" typed into the words ("by 2pm" is only in the words). A cut shows
Tunde's phone (a shift manager), where he taps Done; then Handover: the shift's total (₦148,500 in
23 sales, a stand-in), the cash counted and **₦500 short**, Hand over.

## Episode 7
**food-find-a-supplier** (23.2 s, 21:00): starts from the Chats **plus** button, "Find a business to
link with". Bayo Rice Mills (Mile 12) and the other businesses listed are the stand-in's; the film
ends on Requested, so Bayo's acceptance is not filmed.
**food-reorder** (20.8 s, 09:00): the low-stock card ("Rice, 25kg bag, is low: 4 left"), **Reorder
20**, Bayo's price list with 20 bags, Review order, Place order, ₦650,000. The price list (₦32,500 a
bag) is invented; the sent state is the card going, not a confirmation page.

## Episode 8
**food-price-list** (37.9 s, 13:00): Open tools > Price lists > the list shared with Rivers Foods >
**Lower price for more** (from 10 packs at ₦43,000), Save, the list opened again; then Products > the
party pack > **Lowest price ₦41,500**, Save changes. The film now **ends after Save changes**; the
earlier 22.2 s trim is gone (the stuck "Saving…" no longer occurs). Typed amounts may show without
commas. Saves go to a stand-in server. The ₦48,000 price is in the data, not read out.
**food-a-deal** (30.4 s, 13:00): all on Ada's side of the app; Rivers Foods' own screens are not
filmed. Rivers offers ₦800,000 for 20 party packs; Tunde taps **Counter**, types ₦840,000 (2% off is
shown), **Send counter**; Rivers' counter of ₦820,000 is under Ada's lowest price (₦830,000), so
**Accept waits for the owner's OK**; Ada sees it and taps **Agree ₦820,000**; the card goes. The
thread is cut between set-ups. The card's title is the app's real string; the rest of its line and
all amounts are the story's. **The credit limit, the days to pay and "kept for 7 days" are not
shown**, so they are not said.

## Episode 9
**food-know-your-numbers** (34.0 s, 11:00): the morning briefing card (yesterday's sales with the
week's bars, what is owed, tiles for what is low and today's deliveries), then the **Wallet tab**,
the **Money** button, today against a usual day, a scroll to the hours, fees and latest payments,
and **This week**. The figures are the stand-in's and are **not read out**; the earlier story
figures (₦486,500 up 12%, ₦212,000 owed) are in the data but not claimed on screen. The earlier
film's "how did we do" answer is not in this film.

## Episode 10
**food-approve-a-payment** (21.0 s, 13:00): the Needs your OK card in Taskiem's own conversation,
Tunde asking to pay Bayo Rice Mills ₦450,000, the Approve sheet with the **first-payment notice**, a
comment, Approve. There is **no fingerprint, PIN or passkey step**, because the story's approval has
no step-up; do not say there is. The account number is made up. The first caption says "her
cashier" (see above).
**food-app-lock** (28.1 s, 13:00): Chats > More about the chats > Settings > the **App lock switch**
(the phone asks for a fingerprint) > the "Every time it opens" row > Back to Settings. Ada then
leaves and comes back: the **Unlock** prompt and a fingerprint. Leaving for a few minutes is a clock
jump, not drawn. The fingerprint prompt is drawn by the compositor.

## Overrides and trims, in one place
- `captions/food-sell-at-counter.json`: all eight captions as filmed (same times) except the
  seventh, "Tap Record the sale. It is saved, and stock goes down.", which becomes "Tap Record the
  sale. The sale is saved." (the frames do not show stock changing). A correction of fact, not a
  merge. The earlier `captions/food-price-list.json` (a merge for the old trimmed render) is removed.
- No caption slot is under 2 s (the two 2.0 s slots, in food-send-invoice and food-deliver, carry
  the shortest lines), so no captions were merged for length.
- `films.json` has **no `end` trims**.

## Episode 0
The reel is ten beats, one from each of Episodes 1 to 10, in order (109.7 s in all, each beat 10.2
to 11.8 s): open-your-shop 24.0 to 34.5, put-goods-in 27.6 to 38.0, customer-order 0.0 to 11.6,
match-payment 0.0 to 11.8, deliver 16.8 to 27.6, tasks-and-handover 37.7 to 48.1, reorder 0.0 to
10.2, a-deal 16.0 to 27.4, know-your-numbers 0.0 to 11.0, approve-a-payment 8.4 to 20.0. Each has its
own caption, chapter tag and narration line (`episodes/00-one-working-day-at-adas-kitchen/
episode.json`, `reel`). Taps and keyboards in each beat are kept, and each beat inherits the
differences listed for its film. It never shows or says more than the chapters do. Beat cut points
were chosen from the captions' times, not by looking at every frame: check the first and last
frame of each beat when composing.

## What the earlier Food cut got wrong (now fixed)
- Sign-up was a chat conversation with "Food is number 1", a pay-methods question and "free for 14
  days"; none exists now.
- Tunde was added as a **Cashier** and then shown handing over a shift (a Shift-manager tool).
- The price-list film was trimmed to 22.2 s because it ended on a stuck "Saving…" button.
- The counter sale's caption claimed stock goes down; the frames never showed it.
