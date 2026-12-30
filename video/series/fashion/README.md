# Series 1: Fashion

"How Zuri Atelier runs on Taskiem, from the first day to a full week." Part of
[the series plan](../README.md). Draft for approval, 17 November 2026; **all 18 films
re-rendered on the current app (frozen main 5436991b)**, so the episodes below are as filmed
(see section 3a and [`FIDELITY.md`](FIDELITY.md)).

Cut in two shapes, 9:16 (Instagram, TikTok, WhatsApp) and 16:9 (YouTube), each
with an English and a Nigerian Pidgin narration. **Pidgin lines below are
drafts and must be checked by a native speaker before recording.** The
English lines are the source.

## 1. The business and the people

**Zuri Atelier**, Surulere, Lagos. Made-to-measure clothing: Ankara, aso-oke
and lace, cut to measure; staff uniforms for kitchens and hotels; outfits for
every owambe. (This is the business already in the demo world, `seed.ts`: it
sells kitchen clogs, chef jackets and an Ankara kaftan in sizes and colours,
and Ada's Kitchen orders uniforms from it.)

| Person | Role | Status |
| --- | --- | --- |
| **Zainab Yusuf** | Owner and designer. Quick eye, strict about deadlines, proud of her cutting | In the demo world; **needs a bible entry** |
| **Dami** (Damilola Ojo), 22 | Apprentice and shop attendant; learns the till and the chat | **Proposed, new** |
| **Alhaja Sade** | Sells fabric at Balogun; Zainab's supplier | **Proposed, new** |
| **Nneka Eze** | A customer: an owambe outfit in a hurry | **Proposed, new** |
| **Ada Obi** | Orders staff uniforms for her kitchen (a link to the Food series) | Existing |
| **Emeka Nwosu** | The rider | Existing |

All fictional. None has a face or voice yet: each gets a full entry in
`characters/bible.md` and Flow reference images before any clip is made.

## 2. The story that runs through the series

One week at Zuri Atelier. Nneka needs an outfit by Saturday. Zainab puts her
goods in, takes the order, fits, delivers and gets paid; the week also brings
a big uniform order from Ada's Kitchen, a fabric run to Alhaja Sade, and the
shop's numbers on Friday. Every episode picks up where the last stopped.

## 3. Episodes

Lengths: vertical cut / YouTube cut. "Needs" lists what the demo world must
have. **Check** marks something to verify in the app before filming.

### Episode 0: Zuri Atelier in one week
- **Goal:** see the whole journey; know what each later episode teaches.
- **Length:** 45 to 60 s vertical / 2 to 2:30 YouTube.
- **Beats:** ten stretches of 9.6 s (96 s in all), one per chapter, each with its own caption,
  chapter tag and narration line (`episode.json`, `reel`).
- **Opening:** Zainab with a tape measure, phone buzzing: "Six orders, one phone."
- **Closing:** the map of the ten episodes; **Start your free trial**.
- **Bridge:** "It starts with opening her shop." (to Episode 1)
- Made last, from the other episodes' footage.

### Episode 1: Open your shop
- **Goal:** a business signed up, findable, with the right categories.
- **Shows:** the app's Welcome screen (phone, code, name, 18 or over, terms, Create), then
  Chats > Start something > A business > the business name > I sell things > Start the
  business; then Be found in Explore (area Surulere, What you sell: Fashion, Save) and a
  buyer finding it with the green plus > Find a business.
- **Hero feature:** being found: a customer or buyer searches Explore and sees
  Zuri Atelier.
- **Length:** two films, 35.1 s and 29.1 s.
- **Recap:** (none, first episode, opens on the title.)
- **Bridge:** "Her shop is open and empty. What does she put on the shelves?"
  (Pidgin draft: "Shop don open, but shelf dey empty. Wetin she go put?")
- **Next card:** Episode 2: Put your goods in.

### Episode 2: Put your goods in
- **Goal:** one product with sizes and colours, with photos, not thirty rows.
- **Shows:** Products tool, Add product, category (Dresses), photos (take a
  photo, from the phone, paste a link), "Sizes and colours: Set up" on the product (a size by colour grid with a count in each cell).
- **Hero feature:** sizes and colours with their own stock.
- **Length:** 60 s / 1:30. **Needs:** an Ankara dress with sizes (10, 12, 14, 16)
  and colours.
- **Recap:** "Zuri Atelier is open. Time to stock it." (Pidgin draft: "Shop don
  open. Make we stock am.")
- **Bridge:** "Nneka messages: she wants a dress for Saturday. How does Zainab
  take her order?" (Pidgin draft: "Nneka message: she want dress for Saturday.
  How Zainab go take her order?")
- **Next card:** Episode 3: Take orders.

### Episode 3: Take orders
- **Goal:** sell at the counter; turn a customer's WhatsApp message into an order;
  book a fitting.
- **Shows:** Sell in the chat's tools picking the exact size and colour; a
  customer's WhatsApp order read into an order card, Confirm; Services and
  Book for a fitting (a service with its time and price).
- **Hero feature:** an order from WhatsApp, and a booked fitting.
- **Length:** 75 s / 2:00. **Check:** how well the order reader matches a size
  and colour said in words ("size 14, green"); if it does not match them, film
  the counter sale and the booking and leave the WhatsApp order for the
  generic how-to.
- **Recap:** "Nneka wants her dress by Saturday."
- **Bridge:** "The order is in. But a customer who has not paid is not a sale.
  How does Zainab get paid?"
- **Next card:** Episode 4: Get paid.

### Episode 4: Get paid
- **Goal:** an invoice sent, a transfer matched.
- **Shows:** Invoices tool, New invoice (INV-0008, sent by SMS with a link to pay); then
  the chat's money-in card ("A payment of ₦85,000 is not matched yet"), Match on
  INV-0008, "Matched to INV-0008. It is now paid." (with Undo), and Invoices showing Paid.
  Money > To match is not filmed.
- **Hero feature:** a payment that names no invoice, matched in one tap from the chat.
- **Length:** 60 s / 1:30. **Check:** a deposit or part-payment for custom
  orders: show only if the app does it today.
- **Recap:** "Nneka's order is in. Time to be paid."
- **Bridge:** "Paid, and the dress is ready. Now it has to reach Nneka before
  Saturday."
- **Next card:** Episode 5: Deliver.

### Episode 5: Deliver
- **Goal:** send an order with a rider and follow it.
- **Shows:** Chats > the Taskiem row, the order asks for a rider, Assign rider, Emeka, then
  the Orders tab: the order shows the offer, Emeka's acceptance, picked up, delivered.
- **Hero feature:** Emeka delivers an outfit; Nneka gets a message when it
  leaves and when it arrives.
- **Length:** 60 s / 1:30.
- **Recap:** "The dress is ready and paid."
- **Bridge:** "A uniform order of fifty is coming from Ada's Kitchen. Zainab
  cannot do it alone."
- **Next card:** Episode 6: Your team.

### Episode 6: Your team
- **Goal:** add Dami, give tasks, clock in, hand over a shift.
- **Shows:** Today > Your team > Staff > Add staff, Dami as a **shift manager** (What they do),
  Send the invitation, Waiting to join, then on the Team page; Open tools > Tasks > Give a
  task, a cut to Dami's phone for Done, and Handover (cash counted, ₦500 short, Hand over).
  Clock in is not filmed.
- **Hero feature:** a task given from Tasks, done on Dami's phone.
- **Length:** two films, 29.3 s and 47.5 s.
- **Recap:** "A big order is coming. Zainab needs help."
- **Bridge:** "To make fifty uniforms she needs cloth. Where does she buy it?"
- **Next card:** Episode 7: Your suppliers.

### Episode 7: Your suppliers
- **Goal:** link with a fabric seller, order from her price list, haggle.
- **Shows:** Chats > plus > Find a business to link with, search fabric, Connect (the card
  says Requested); then the low-stock card, Reorder 20, her price list with 20 yards,
  Review order, Place order. Alhaja Sade's acceptance and haggling are not filmed here.
- **Hero feature:** reorder from a low-stock card in a few taps.
- **Length:** two films, 23.8 s and 20.8 s. **Needs:** a fabric supplier business with a price list.
- **Recap:** "Zainab needs cloth for fifty uniforms."
- **Bridge:** "Now the other side: Ada's Kitchen wants to order from Zainab."
- **Next card:** Episode 8: Sell to businesses.

### Episode 8: Sell to businesses
- **Goal:** share a price list with a trade buyer and take their offer.
- **Shows:** Open tools > Price lists > the list shared with Ada's Kitchen > Lower price for
  more (from 50 at ₦16,000), then Products > Staff uniform > Lowest price ₦15,000; Ada's
  offer, Dami's Counter and Send counter, Ada's counter under the lowest price, Accept waits
  for the owner's OK, Zainab taps Agree.
- **Hero feature:** a quantity price and a lowest price staff cannot go below
  without her OK.
- **Length:** two films, 37.9 s and 30.4 s. (The demo world already has this: Ada's Kitchen orders
  clogs, 36 pairs in 7 sizes at the 50-pair price.)
- **Recap:** "Ada's Kitchen wants fifty uniforms."
- **Bridge:** "Orders, money, deliveries, a team. How does Zainab keep track of
  it all?"
- **Next card:** Episode 9: Know your numbers.

### Episode 9: Know your numbers
- **Goal:** read the morning briefing and ask "how did we do".
- **Shows:** the morning briefing card (yesterday's sales with the week's bars, what is
  owed, what is low, deliveries); then the Wallet tab, the Money button (today against a
  usual Thursday, hours, fees, latest payments) and This week (money in, out and net).
- **Hero feature:** the whole business's numbers in one briefing and one Money page.
- **Length:** 34.0 s, clock 11:00.
- **Recap:** "Friday. Zainab opens the briefing."
- **Bridge:** "Money is going out too. How does she keep it safe?"
- **Next card:** Episode 10: Keep it safe.

### Episode 10: Keep it safe
- **Goal:** approvals for money going out, and the app lock.
- **Shows:** Dami asks to pay Alhaja Sade; the Needs your OK card; the Approve sheet with the
  first payment to this account warning; a comment; Approve (no fingerprint, PIN or passkey
  step, because this approval has none). Then the app lock: Chats > More about the chats >
  Settings > the App lock switch (fingerprint prompt) > the "Every time it opens" row > Back
  to Settings; she leaves and comes back to the Unlock prompt and a fingerprint.
- **Hero feature:** nothing leaves without her OK.
- **Length:** two films, 20.6 s and 28.1 s.
- **Closing, not a bridge:** "That is Zuri Atelier. **Start your free trial.**"
- **End card:** the series map and the trial call to action.

## 3a. As filmed (re-rendered on the current app, main 5436991b)

Eighteen films, no film trimmed. Each caption has one narration line, English and a Pidgin
draft, at most 2.6 words a second (`episodes/NN-slug/episode.json`). Where a new caption was
under 2 s it is merged with its neighbour in `captions/<film>.json` (match-payment,
approve-a-payment); every other film uses its own captions. Phone clocks are in `films.json`.

| Ep | Film (length, clock) | What it shows |
| --- | --- | --- |
| 1 | `open-your-shop` (35.1 s, 13:00) | Welcome (phone, code, name, 18 or over, terms, Create), then Start something > A business > name > I sell things > Start the business |
| 1 | `be-found` (29.1 s, 13:00) | Chats menu > Your business in Explore > Be found, area Surulere, What you sell Fashion, Save; a buyer's green plus > Find a business |
| 2 | `put-goods-in` (40.4 s, 13:00) | Products, Add product with a photo, Dresses, price; Sizes and colours grid, Fill, Save changes |
| 3 | `sell-at-counter` (24.8 s, 13:00) | Sell, Choose, size 12 Gold, Next, Transfer, Record the sale, Close |
| 3 | `customer-order` (21.7 s, 13:00) | WhatsApp order card, One more, delivery fee, Confirm, ZA-1 for ₦58,000 |
| 3 | `book-a-fitting` (24.8 s, 13:00) | Nneka books Fitting, Saturday 28 Nov 11:00; Zainab sees it under Services |
| 4 | `send-invoice` (27.1 s, 13:00) | New invoice for Nneka, ₦85,000, Send it; INV-0008 Sent |
| 4 | `match-payment` (17.4 s, 13:00) | The chat's money-in card, Match on INV-0008, Matched (Undo), Invoices shows Paid |
| 5 | `deliver` (27.6 s, 13:30) | Taskiem row > Assign rider > Emeka > Orders tab: offered, accepted, picked up, delivered |
| 6 | `add-staff` (29.3 s, 13:00) | Today > Your team > Staff > Add staff, Dami as a shift manager, Send the invitation |
| 6 | `tasks-and-handover` (47.5 s, 14:00) | Give a task to Dami; Dami's phone: Done; Handover, cash counted, ₦500 short |
| 7 | `find-a-supplier` (23.8 s, 13:00) | Chats plus > Find a business to link with, search fabric, Connect, Requested |
| 7 | `reorder` (20.8 s, 13:00) | Low-stock card > Reorder 20, price list, Review order, Place order |
| 8 | `price-list` (37.9 s, 13:00) | Price lists > Lower price for more (50 at ₦16,000); Products > Staff uniform > Lowest price ₦15,000 |
| 8 | `a-deal` (30.4 s, 14:00) | Counter, Send counter, Accept waits for the owner's OK, Zainab taps Agree |
| 9 | `know-your-numbers` (34.0 s, 11:00) | Briefing card; Wallet tab, Money button, This week |
| 10 | `approve-a-payment` (20.6 s, 13:30) | Needs your OK card, Approve sheet with first-payment warning, comment, Approve |
| 10 | `app-lock` (28.1 s, 13:30) | Settings > App lock switch (fingerprint prompt), Every time it opens, then Unlock prompt |

**Payments work fully in the app.** A customer pays a business by transfer or from the wallet,
and the business matches what arrives (the chat's money-in card, Money). Nothing in the series
says otherwise; paying other people (Pay, Send, Withdraw, payroll) is not filmed.

Episode 0 is a reel of ten beats of 9.6 s (96 s), one from each episode's film.

## 4. What the Fashion series needs

1. **Demo world** (`video/series/fashion/seed-fashion.ts`, built on `seed.ts`):
   Zuri Atelier with an Ankara dress (sizes by colour), aso-oke and lace
   categories, photos, a "Fitting" service, Dami as staff, Alhaja Sade's
   supplier business and price list, Nneka as a customer, Ada's Kitchen as a
   trade buyer, one rider.
2. **Characters:** bible entries and Flow reference images for Zainab, Dami,
   Alhaja Sade and Nneka.
3. **Scripts:** English narration for episodes 0 to 10 (draft, then checked
   against the recordings), then Pidgin, then native-speaker review.
4. **Recording scripts** per episode in this folder, based on the how-tos 1 to 17.
5. **Flow clips:** 3 to 5 per episode (the first and last beat, reactions).
6. **Kit:** the Next card, chapter tags, a Fashion accent.

## 5. How it is delivered

One zip for the whole series (`../PACKAGE.md`): the footage, captions, cards,
music, scripts and Flow prompts for every episode, to be finished in the
owner's own editor. No second pass.

Order of work: the app data and footage for Episodes 1 to 10, then Episode 0
last from their footage; scripts and prompts as each episode lands; cards and
music; the zip.
