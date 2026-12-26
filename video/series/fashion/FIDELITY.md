# How the footage differs from the real app

The footage is the phone app's own screens, drawn by its test runner, with the story's data
(Zuri Atelier). All 18 films were **re-rendered on the current app (frozen main 5436991b)**.
It is **not** a recording of a live server. This file says, film by film, what is stand-in or
left out, so nothing is claimed that the app does not do. Read it before publishing; if a
caption in the footage says more than the app shows, trim it.

## For every film
- The server is a stand-in: its answers are made up in the story's names, amounts and
  dates. No real money moves and no real customer data is shown. All names, numbers,
  references and addresses are invented.
- Text that comes from the server (an answer, an alert's line, an invoice's send message) is
  illustrative of the app's answers, not copied from a live run. Numbers are the story's.
- Light theme only. Phone clocks (`films.json`): 13:00 except `tasks-and-handover` and `a-deal`
  14:00, `deliver`, `approve-a-payment` and `app-lock` 13:30, and `know-your-numbers` 11:00
  (a morning). No film is trimmed.
- The phone, its status bar, keyboards, the fingerprint prompt and the tap ring are drawn by
  the compositor, not the app. Android's real fingerprint dialog differs.
- A "cut" between two scenes (or to a second person's phone) is two separate set-ups, not one
  live run.
- **Payments work fully in the app.** A customer pays a business inside the app by transfer
  or from the wallet, and the business matches what arrives. Nothing here says or implies
  otherwise. Paying other people (the Pay sheet to a person, Send, Withdraw, payroll) is held
  until the security review and is not filmed or narrated.
- Every step is a real button a viewer can repeat; the films begin on a screen the person has
  already opened where noted below.

## Episode 1
**open-your-shop** (35.1 s): follows the app's real first screen, **Welcome**: phone number
and Continue, the WhatsApp code, name, "18 or over", the terms, Create. Then Chats > Start
something > A business > the business name > I sell things > Start the business. There is
**no sign-up conversation and no "Fashion is number 3" step any more**; the category is
chosen later by Be found. The code and name are typed on the compositor's keyboard.
**be-found** (29.1 s): Chats > the menu (More about the chats) > Your business in Explore >
Be found in Explore, area Surulere, What you sell: Fashion, Save. Two phones, a cut between
them: the buyer is a business, and taps the green plus on Chats > **Find a business**
(Explore), not the Discover tab. The other cards in the list and their photos are the
stand-in's.

## Episode 2
**put-goods-in** (40.4 s): unchanged route. The grid with a count in each cell is the
**"Sizes and colours: Set up" editor on a product's own form**. The Products list's "Make one
product with sizes and colours" button only groups existing plain products and has no counts,
so it is not filmed. The camera is a stand-in that hands back a drawn dress picture (the
phone's camera screen is not shown). Tools-panel counts may be the fixture's.

## Episode 3
**sell-at-counter** (24.8 s): the real Sell sheet (Choose, size 12 and Gold, Next, Transfer,
Record the sale). After "Record the sale" **the sheet steps back to the item list, so the
person taps Close**: that is the app's real behaviour. **No Sale card is shown** in this
film's stand-in. "Dami" is the story's name; the signed-in person keeps the owner's permissions
in the fixture. Stock does not visibly go down (the caption repeats the app's own line).
**customer-order** (21.7 s): the order card, One more, Confirm and the confirmed state
(ZA-1, ₦58,000) are the app's; the stand-in server recomputes totals. No WhatsApp-sent
confirmation is shown; the delivery fee is typed. Only the caption wording changed.
**book-a-fitting** (24.8 s): Nneka's part opens the customer Book sheet (her real chat screen
is not built); a cut shows Zainab's phone and Services. The services and the booking
(Saturday 28 November, 11:00) are the story's. Only the caption wording changed.

## Episodes 4 and 5
**send-invoice** (27.1 s): same route, ending on **INV-0008 Sent**. The app shows a "Saved"
style confirmation after sending; the line "Taskiem texts Nneka the invoice with a pay link"
is the story's, from the send answer. Names are shown in full; the real list may mask them.
**match-payment** (17.4 s): uses the **chat's money-in card** ("A payment of ₦85,000 is not
matched yet"): Match on INV-0008, then "Matched to INV-0008. It is now paid." with Undo, then
the tools > Invoices shows INV-0008 **Paid**. **Money > To match is not filmed** (the earlier
film used it). The transfer's description and the amounts are the story's. Two of the new
captions were under 2 s, so they are merged in `captions/match-payment.json`.
**deliver** (27.6 s): Chats > the Taskiem row > Assign rider > Emeka > the Orders tab. The
rider's moves (offered, accepts, picks up, delivered) are made on the stand-in server between
frames, with the page's poll picking them up: these are cuts, not live waits. The
chat-to-Orders switch is a cut.

## Episode 6
**add-staff** (29.3 s): Today > Your team > Staff > Add staff > What they do > **Shift
manager** > Send the invitation. Dami is a shift manager so the next film's handover is a
shift manager's tool. Joining is a stand-in: WhatsApp joining is not an app screen, so the film
flips its data and shows the Team page after she has joined.
**tasks-and-handover** (47.5 s): the phone app has **no "tag @Dami in the chat" way to give a
task**; a task is given from Open tools > Tasks > Give a task, with the words typed into "What
is to be done". There is **no due date** field, so "Friday" is only in the words. A cut shows
Dami's phone (a shift manager), where she taps Done; then Handover (the shift's total, the
cash counted, **₦500 short**, Hand over). Clock 14:00. The shift total (₦86,500 in 7 sales)
is the story's.

## Episode 7
**find-a-supplier** (23.8 s): starts from the Chats **plus** button, "Find a business to link
with". Alhaja Sade's business and the other businesses listed are the stand-in's; the film
ends on Requested, so her acceptance is not filmed.
**reorder** (20.8 s): the low-stock card's **Reorder 20**, Alhaja Sade's price list with 20
yards, Review order, Place order. The card and the order come from the app's own set-ups; the
price list (Ankara ₦3,500 a yard, and so on) is the story's.

## Episode 8
**price-list** (37.9 s): Open tools > Price lists > the list shared with Ada's Kitchen >
**Lower price for more** (from 50 at ₦16,000), Save, the list opened again; then Products >
Staff uniform > **Lowest price ₦15,000**, Save changes. Typed amounts may show without commas.
Saves go to a stand-in server.
**a-deal** (30.4 s, clock 14:00): all on Zuri Atelier's side; Ada's own screens are not
filmed. Dami taps **Counter**, types ₦912,000 (5% off is shown), **Send counter**; Ada's
counter of ₦876,000 is under the lowest price, so **Accept waits for the owner's OK**; Zainab
sees it under Needs you and taps **Agree**. The thread is cut between set-ups. The card's
title is the app's real string; the rest of its line and all amounts are the story's.

## Episode 9
**know-your-numbers** (34.0 s, clock 11:00): the morning briefing card (yesterday's sales
with the week's bars, what is owed, tiles for what is low and today's deliveries), then the
**Wallet tab**, the **Money** button, today against a usual Thursday, a scroll to the hours,
fees and latest payments, and **This week**. The figures are the story's. The earlier film's
"how did we do" answer is not in this film.

## Episode 10
**approve-a-payment** (20.6 s, clock 13:30): the Needs your OK card in Taskiem's own
conversation, the Approve sheet with the **first-payment warning**, a comment, Approve. There
is **no fingerprint, PIN or passkey step**, because the story's approval has no step-up; do
not say there is. Two captions were merged (`captions/approve-a-payment.json`) because one was
under 2 s.
**app-lock** (28.1 s, clock 13:30): Chats > More about the chats > Settings > the **App lock
switch** (the phone asks for a fingerprint) > the "Every time it opens" row > the App lock
page > Back to Settings. She then leaves and comes back: the **Unlock** prompt and a
fingerprint. Leaving for a few minutes is a clock jump, not drawn. The fingerprint prompt is
drawn by the compositor.

## Episode 0
The reel is ten stretches of 9.6 s (96 s in all): one from each of Episodes 1 to 10, in order
(open-your-shop 21.4 s, put-goods-in 28.0 s, customer-order 0.0 s, match-payment 1.0 s,
deliver 5.4 s, tasks-and-handover 20.3 s, reorder 3.0 s, a-deal 18.0 s, know-your-numbers 0.0 s,
approve-a-payment 7.6 s). Each has its own caption, chapter tag and narration line. It never
shows or says more than the chapters do.
