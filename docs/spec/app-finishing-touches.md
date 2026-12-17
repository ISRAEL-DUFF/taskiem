# The phone app: finishing touches

The founder's list of things in the phone app that work but don't feel finished:
missing feedback, rough edges and looks. Items are added as they are raised and
agreed before anything is built. Each says where it happens in the code, what
is wrong, the fix agreed, and where it stands.

Status: **Raised** (on the list, not yet looked into), **Proposed** (a fix
suggested, waiting for a yes), **Agreed** (a yes, not built), **Built** (in a
PR), **Done** (merged).

| # | Area | What's wrong | Fix | Status |
| --- | --- | --- | --- | --- |
| 1 | The cart: adding an item | When an item is added to the cart there is no feedback. The item goes in, but the user has to scroll back up to see that the cart changed. | Ideas, to choose from: the Add button turns into a − 1 + stepper or shows "Added"; a toast "Added Jollof rice · View cart"; a cart bar fixed at the bottom ("2 items · ₦7,500 · View cart") that bumps when it changes; a light vibration. | Raised |
| 2 | Who owes you (the "What would you like to do" menu: Someone owes you, Someone paid, Send a customer their balance, Who owes you) | Not usable as it stands. The same customer becomes two (Xenos and Xenos cloud technologies); no suggestions or picking when recording who owes or who paid; the answer is plain text with nothing to tap. Problems 2a to 2n below. | Agreed 17 December 2026, as drawn (screens 1 to 6 below): a customer picker; "Did you mean…?" before someone new; Someone paid showing what they owe and what's left; the Who owes you card; a customer's sheet with Record payment, Send a reminder, Merge. | Agreed |
| 3 | Recording a payment against an open invoice (tester's report, 16 December 2026, staging) | The tester could not mark ispend's open ₦16,800 invoice as paid (₦17,000 by transfer). Taskiem kept asking who paid, then "Someone paid" answered "No one called ispend owes you" and told them to record a new debt. Problems 3a to 3g below. | Folded into item 2 (17 December 2026): Someone paid finds every customer with an open invoice, phone or not, and pays their open invoices oldest first, extra kept as credit; never a new debt when one is open. Drawn as screens 7 to 10. 3d to 3f (remembering answers, everyday words, answering in the chat) are the chat's understanding: their own piece of work. | Proposed |
| 4 | The chat's understanding of everyday words | Simple requests are misread. "I want to issue an invoice of 1500 naira to @iSpend" got "You are not linked with iSpend. Send link with iSpend to ask them, then order from them." With 3d to 3f (questions asked twice, "show me the people owing me" read as a catalogue search, /invoices answered with a web link). Problems 4a to 4e below. | To propose: "@" isn't only a supplier to order from; invoices, debts and payments asked for in everyday words; "Do you mean…?" with the answer filled in when unsure; what was said kept between messages; tests built from testers' real messages. | Raised |

## Notes

1. Likely the shop (`mobile/lib/chat/shop.dart`: a business's items opened from a chat, and the bag, `ShopBagScreen`); building an order for a customer (`mobile/lib/chat/new_order.dart`) adds items too. To confirm which screen was seen.

2. Who owes you, as found in the code (17 December 2026):
   - **Finding the customer**
     - 2a. The forms ask "who" as plain text (`api/chat_actions.go`, `owe.add`, `owe.paid`, `owe.send`: kind `text`), though the app has picker kinds for riders, items and saved people. No suggestions, no list to pick from.
     - 2b. A form's answers are typed into the chat as a sentence ("Xenos owes 55,000") and the name read back from it, so the form is only a longer way of typing.
     - 2c. Matching is exact, then starts-with, then contains, of the words typed (`engine/invoicing/book.go`, `FindBookCustomers`). "Xenos cloud technologies" doesn't match a customer called "Xenos" (the stored name is the shorter one), nor do typos, other word orders or short forms ("Xenos Cloud Tech").
     - 2d. With no match it goes straight to a new customer ("Xenos cloud technologies is new. Send their phone number…"), with no "Did you mean Xenos?". A phone number that is already a customer's does not appear to bring them together (to check).
     - 2e. No way to merge two customers already made; their debts stay split.
     - 2f. Names kept as typed: "ismarty" in small letters.
   - **The forms (sheets)**
     - 2g. The main button repeats the title ("Someone owes you", "Someone paid"); "Send a customer their balance" wraps onto two lines. It should say what it does: Save, Record payment, Send.
     - 2h. A round black floating button (bottom left) covers Cancel on two of the sheets.
     - 2i. Someone paid doesn't show what that person owes, which debt the money is for, or the balance after. "cash" and "transfer" in small letters, nothing chosen.
     - 2j. Send a customer their balance doesn't list who owes, show the message before it goes, or say how it goes (SMS, WhatsApp); no "everyone who owes".
     - 2k. "How much?" shows no ₦. The sheets fill the screen for one to three fields.
   - **The answer in the chat (Who owes you)**
     - 2l. Plain numbered text, not a card: "customer(s)", "line(s)" ("line" is the notebook's word, not the owner's).
     - 2m. Nothing to tap: a customer's debts, Record payment, Send reminder. It tells the owner to type "balance" and a name instead.
     - 2n. Overdue not shown: "due 9 Nov 2026" was already 38 days late. Not sorted or flagged by lateness.
   - **Agreed (17 December 2026)**, from the drawings:
     1. **Someone owes you**: typing searches the customers, each row with what they owe and the letters typed marked; **+ New customer "…"** last; ₦ on the amount; the button **Save debt**.
     2. **Did you mean…?**: no customer called exactly that, so "No customer is called that. Did you mean" lists the close ones (shorter or longer names, typos, word order) before **No, a new customer "…"**.
     3. **Someone paid**: the customer picked as a card with what they owe and how late (**Change** to pick again); Cash chosen at first; **Still owing after this ₦…**; the button **Record ₦…**.
     4. **The Who owes you card** in the chat: the total, "N customers · N late", a row per customer (initials, how many debts, the amount). **Late first** (red, "38 days late"), then the rest biggest first; due soon in amber ("due Fri"). **Remind all** (asks "Send to N customers?" first) and **Record payment**.
     5. **Merge suggested by itself**: on the card, "X and Y may be the same customer. Merge" when two customers look alike; and on a customer's sheet.
     6. **A row tapped**: that customer's sheet: what they owe, each debt (what for, when, due), **Record payment**, **Send a reminder**, **Merge with another customer**.
   - Also fixes 2f (names as typed), 2g (button words), 2h (the round button over Cancel), 2j (who owes and the message before Send) and 2k as part of it. Server, app and web together: its own PR.

3. Recording a payment against an open invoice (report by Chuks Ifeanyichukwu, 16 December 2026, staging, 18:13 to 18:17; verdict Fail, severity High):
   - 3a. **Someone paid can't find the invoice's customer.** It looks for the name among the book's customers and, beyond those, only the customers of *sent* invoices known by a *phone number* (`engine/invoicing/book.go`, `sentCustomers`: `sent_at IS NOT NULL AND customer_id LIKE 'phone:%'`). An invoice whose customer has no phone (an email, or a name only), or one not sent, is never found, though Who owes you counts it (it reads every open invoice). Likely why "ispend" wasn't found; to confirm on staging's data.
   - 3b. **It then says to record a new debt** ("No one called ispend owes you. Record a debt with *ispend owes*"), which would double what they owe.
   - 3c. **No "this invoice is paid"** in the chat: the first answer said an existing order couldn't be marked paid and offered to record a sale instead.
   - 3d. **Questions asked again**: who paid and how much were asked three times after being answered ("ispend", "They paid 17,000", "Their name is ispend"); what was said isn't kept between messages.
   - 3e. **Everyday words not understood**: "Show me the people owing me" was read as a catalogue search ("Nothing in your catalogue is called me the people owing me"); "I have a due invoice" needed a guess ("I think you mean: /invoices. Shall I do it?").
   - 3f. **Sent away to the web**: /invoices answered with a staging web link instead of the invoices in the chat.
   - 3g. **Overpayment** (₦17,000 against ₦16,800): not reached in the test. The book has credits (`RecordCredit`), so the ₦200 could be kept as credit; to check and to show ("₦200 kept as credit for ispend").
   - **Drawn (17 December 2026)**, with item 2:
     7. **Someone paid, one open invoice**: the customer (ispend: "Owes ₦16,800 · 1 invoice · 7 days late"), ₦17,000, Transfer; "It pays INV-0012 · Ear cleaner · Paid in full"; a note "₦200 more than they owe. It's kept as credit for ispend, taken off their next invoice"; **Record ₦17,000**.
     8. **Two open invoices**: "It pays, oldest first" (**Choose** to change): INV-0007 paid in full, ₦5,000 of INV-0009; **Still owing after this ₦4,700**.
     9 and 10. **Done, in the chat** (light, dark): "Payment recorded ₦17,000 · From ispend · Transfer"; INV-0012 Paid ✓; ₦200 kept as credit; "ispend owes nothing now"; **Undo** and **Send receipt**.

4. The chat's understanding (screenshot, 17 December 2026, 23:04):
   - 4a. **Any message with "@" is read as an order from a linked supplier.** The purchase words run first and, when a message holds "@", hand it to the order-by-mention reader (`api/whatsapp_purchases.go`, `waPurchaseCommand`, then `api/mentions.go`, `waMentionOrder`). A name that is neither a linked business nor a saved thing gets "You are not linked with *{name}*…" (`wa.mention.unlinked`), whatever the message asked. "@iSpend" here is a customer to invoice; customers aren't looked at.
   - 4b. **Invoices only from one fixed form**: "invoice <name> <amount> [for <what>]" or "bill …", the first word "invoice" or "bill" (`api/whatsapp_invoices.go`, `parseInvoiceCommand`). "I want to issue an invoice of 1500 naira to iSpend", "send iSpend an invoice for 1,500", "raise an invoice…" aren't read, nor "naira" after the amount.
   - 4c. **When unsure, it guesses a command** ("I think you mean: /invoices. Shall I do it?") rather than the thing asked, filled in ("Invoice iSpend ₦1,500?").
   - 4d. Also 3d (questions asked again: what was said isn't kept), 3e ("show me the people owing me" read as a catalogue search) and 3f (/invoices answered with a web link).
   - 4e. Messages are matched by fixed forms, one handler after another, the first to claim one winning; a form that fits by accident (an "@", a word) takes a message meant for another. A set of real messages from testers, each with what it should do, would catch these before they ship.

## Held for later

- **Input field colour** (17 December 2026): option A chosen, the brand's mist `#F1F4EF` for the app's shared light grey (`soft`) and the web's `--field`, `#1F2622` in dark, no edges. Kept for later; about half a day, mostly screenshot tests.
