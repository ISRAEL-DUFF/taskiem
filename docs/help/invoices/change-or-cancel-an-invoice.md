---
id: invoices/change-or-cancel-an-invoice
title: Changing or cancelling an invoice
area: invoices
also_called: [edit an invoice, correct an invoice, amend an invoice, void an invoice, cancel an invoice, delete an invoice, give a discount, reduce a bill, add to an invoice, undo a payment, wrong invoice, remind a customer, credit note, record a payment]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [api/invoice_changes.go, web/src/pages/Invoices.tsx, web/src/lib/invoices.ts, web/src/pages/ChatMoney.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatOwing.tsx, web/src/App.tsx, mobile/lib/chat/invoices_page.dart, mobile/lib/chat/money_sheets.dart, mobile/lib/chat/alerts.dart, mobile/lib/chat/owing.dart, api/invoices.go, api/invoice_words.go, api/schools_fees.go, api/receipts.go, api/bills.go, engine/invoicing/invoicing.go, engine/invoicing/amendments.go, engine/publicweb/invoice.go, engine/access/access.go, engine/lang/messages/en.json, docs/invoices.md, docs/schools.md]
verified: 498722b4b
---

# Changing or cancelling an invoice

## What it is

This page is about an invoice you have already made. While it is a draft, you can change anything on it. Once it is sent, you cannot edit it. You **amend** it: you add a line, give a discount or take a line out, with a reason. Or you **void** it, which means you cancel it for good.

Each invoice has its own page. It shows what is due, what it is for, every change and every payment. There you can also send the invoice again as a reminder, or take out a payment that was counted by mistake.

## When to use it

- You left something out, or charged too much.
- You want to give a discount after you sent the invoice.
- You made the invoice by mistake, or the job was called off.
- A payment was counted on the wrong invoice.
- A customer is late and you want to remind them.
- A linked business says the invoice is wrong.

## Words you will see

- **Amend**: change a sent invoice by adding a line, a discount or a line taken out. The old lines stay.
- **Void**: cancelled for good. It takes no new payment.
- **Draft**: made, but not sent.
- **Recorded**: a debt you wrote down in chat, such as "Ada owes 5,000". It was not sent to the customer.
- **Sent**: the customer has it. Nothing is paid yet.
- **Part-paid**: some of the money has been counted.
- **Paid**: all of the money has been counted.
- **Overdue**: the due date has passed and it is not fully paid. An overdue invoice may be part-paid.
- **Undo**: take a payment out of the invoice it was counted on.
- **To match**: the list of money that came in and is not yet counted on any invoice.
- **Receipt**: what the customer gets when you count their payment. It has a number, such as RCT-2026-0001.
- **Queried**: a linked business says the invoice is wrong.
- **Its page**: the web page the customer opens to see the invoice and pay.

## Where to find it

- **Web:** in the menu, under Money, choose **Invoices**, then press the invoice. It opens beside the list, or on its own page on a smaller screen.
- **Phone:** tap the **Today** tab, then the **Money in today** amount, then **Invoices**. Tap the invoice.
- **Chat:** in your chat with Taskiem, press the button with four squares beside the message box, then **Invoices**. Tap the invoice.

## Who can use it

An owner, an admin, a shift manager and an operator can change, amend and void invoices, send them again, and undo a payment. So can anyone given a role of your own making that includes managing invoices.

A cashier, an auditor and a viewer can open an invoice and its PDF from the **Invoices** page, but have no buttons to change it. They do not have **Invoices** among the tools in their chat with Taskiem.

Most staff see the customer's name and number hidden, such as B••• and •••2222. An owner can show them in full.

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on on the web, in **Settings**, **What your business uses**.

Text messages, email, WhatsApp and Telegram may not be on yet for every business.

## How to

### See everything about one invoice

**On the web**

1. In the menu, choose **Invoices**, then press the invoice.
2. At the top, read what is still due and how much is paid.
3. Read the parts of the page: **What it is for**, **Amendments**, **Details**, **Customer**, **The customer's money** and **Payments**. **Details** shows the status and when it was made, sent, paid or voided.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Invoices**. Tap the invoice.
2. At the top, read what is still due and how much is paid.
3. Scroll down to see the customer, the items, the payments, the amendments and the details.

**In chat**

1. In your chat with Taskiem, press the button with four squares beside the message box, then **Invoices**.
2. Choose **All**, **Owed**, **Overdue** or **Drafts**, then tap the invoice. You see a short view: what is due, the items and a few buttons. On the phone, tap **Open the invoice** for the full page.

**What happens next:** nothing changes. You are only looking.

**To undo it:** there is nothing to undo.

### Change a draft

Only a draft can be edited. If you choose **Save and send**, it goes to the customer at once and cannot be edited again.

**On the web**

1. Open the draft, then press **Edit**.
2. Change what you want: the customer, the items, the due date, the note or the payment options.
3. If you see "The customer's details are hidden from you. Enter them again to save your changes.", type the name and the phone number or email again.
4. Press **Save draft**. You see "Draft saved". Or press **Save and send**.

**On the phone**

1. Open the draft. Tap the three dots at the top, then **Edit**.
2. Change what you want, then tap **Save draft** or **Save and send**.

**In chat**

You cannot edit a draft from chat.

**What happens next:** the draft is saved with your changes. The customer sees nothing until you send it.

**To undo it:** press **Edit** again and change it back.

### Add a line to a sent invoice

Use this when you left something out. The customer is sent a message with the new total, so check it first.

**On the web**

1. Open the invoice. Under **Amendments**, press **Amend…**.
2. Under **Change**, keep **Add a line**.
3. Fill in **What it is for** and **Amount (₦)**.
4. If the money is for someone else, fill in **Collected on behalf of (optional)**.
5. Write the **Reason**. The customer can read it on the invoice's page.
6. Press **Amend the invoice**. You see "Invoice amended."

**On the phone**

1. Open the invoice. Under **Amendments**, tap **Amend this invoice**.
2. Keep **Add a line**.
3. Fill in **What it is for**, **How much?** and the **Reason**.
4. Tap **Amend the invoice**.

**In chat**

You cannot amend an invoice from chat.

**What happens next:** the total goes up and the new line shows at the end of the invoice. Money already paid stays counted. If the invoice was **Paid**, it is **Part-paid** again, with only the new amount to pay.

**To undo it:** an amendment cannot be deleted. Amend again and take the line out, or give a discount of the same amount.

### Give a discount on a sent invoice

The customer is sent a message with the new total, so check it first.

**On the web**

1. Open the invoice. Under **Amendments**, press **Amend…**.
2. Under **Change**, choose **Give a discount**.
3. Type the **Amount (₦)**. A description is optional.
4. Write the **Reason**. The customer can read it on the invoice's page.
5. Press **Amend the invoice**. You see "Invoice amended."

**On the phone**

1. Open the invoice. Under **Amendments**, tap **Amend this invoice**, then **Give a discount**.
2. Fill in **How much?** and the **Reason**.
3. Tap **Amend the invoice**.

**In chat**

You cannot give a discount on an invoice from chat.

**What happens next:** the total goes down, and the discount shows as its own line. Money already paid stays counted. If nothing is left to pay, the invoice becomes **Paid**. The total can never go below what was already paid.

In a school, a big discount waits for a second person to approve it. The invoice does not change until they do.

**To undo it:** an amendment cannot be deleted. Amend again and add a line for the same amount.

### Take a line out of a sent invoice

The customer is sent a message with the new total, so check it first.

**On the web**

1. Open the invoice. Under **Amendments**, press **Amend…**.
2. Under **Change**, choose **Take a line out**.
3. Choose the **Line to take out**.
4. Write the **Reason**. The customer can read it on the invoice's page.
5. Press **Amend the invoice**. You see "Invoice amended."

**On the phone**

1. Open the invoice. Under **Amendments**, tap **Amend this invoice**, then **Take a line out**.
2. Tap the line, and write the **Reason**.
3. Tap **Amend the invoice**.

**In chat**

You cannot take a line out from chat.

**What happens next:** the old line stays. A new line, "Taken out" and the name of the item, takes its amount off. The total goes down. If nothing is left to pay, the invoice becomes **Paid**.

In a school, taking out a big line waits for a second person to approve it.

**To undo it:** you cannot put the same line back. Amend again and add a line with the same words and amount.

### Cancel an invoice

Taskiem calls this voiding. **It cannot be undone.** If the invoice was sent, the customer gets a message that it was cancelled. The message does not say why. If they have paid part of it, read "What happens next" before you start.

**On the web**

1. Open the invoice and press **Void**.
2. Write the **Reason**. It is kept on the invoice for you and your staff.
3. Press **Void invoice**. You see "Invoice voided". If you changed your mind, press **Keep it** instead.

**On the phone**

1. Open the invoice. Tap the three dots at the top, then **Void**.
2. Write the **Reason**.
3. Tap **Void invoice**, or **Keep it** to stop.

**In chat**

1. In your chat with Taskiem, type `void INV-0042` or `cancel INV-0042`. If the customer has only one open invoice, `void the last invoice for Bisi` works too.
2. Taskiem repeats the number, the name and the amount. Tap **Yes, run it**, or reply `yes`. You see "INV-0042 is void." To stop, reply `no`. Typing the number works only when your numbers start with INV-.

You can also press the button with four squares, then **Invoices**, and tap the invoice. Press **Cancel invoice** (web) or **Cancel the invoice** (phone), write why, and press the red button.

**What happens next:**

- The invoice stays in your list as **Void**. Nothing more is asked for on it, and it takes no new payment.
- If you had sent it, the customer gets a message that it was cancelled and need not be paid. If they paid part, the message tells them to ask you about that money. Its page says "This invoice was cancelled."
- A linked business gets a notice and a card in your chat with it, and sees the bill as **Cancelled**.
- Money already paid on it is not given back and does not move by itself. It stays on the void invoice. To use it for another invoice, press **Undo** on the payment. The money then goes to **To match**, where you can count it on another invoice. To give it back, send it yourself.

**To undo it:** a void invoice cannot be opened again. Make a new invoice.

### Record a payment the customer gave you

Use this when a customer paid you in cash, or by a transfer Taskiem does not see. The customer may get a receipt by message. If the invoice shows **They say they paid** for the same money, use **Confirm received** there instead.

**On the web**

1. In your chat with Taskiem, press the button with four squares beside the message box, then **Invoices**.
2. Tap the invoice, then **Record a payment**.
3. Type **What they paid (₦)**. Under **How**, choose **In cash** or **By transfer**.
4. Press the button that shows the amount, such as **Record ₦15,000**.

The invoice's own page has no button for this.

**On the phone**

1. In your chat with Taskiem, tap the button with four squares, then **Invoices**.
2. Tap the invoice, then **Record a payment**.
3. Type what they paid and choose **In cash** or **By transfer**.
4. Tap the button that shows the amount.

**In chat**

1. In your chat with Taskiem, type `Femi Ade paid 2000 cash`.
2. Taskiem asks "Record ₦2,000 from Femi Ade in cash? It pays their oldest debt first." Reply `yes`, or `cancel` to stop.

**What happens next:** the money goes into your money records and counts on the invoice, which becomes **Part-paid** or **Paid**. Taskiem makes a receipt for the customer. If they gave more than was due, only what was due is counted. The rest waits in **To match**.

**To undo it:** open the invoice, find it under **Payments** and press **Undo**.

### Take out a payment counted on the wrong invoice

If the customer was sent a receipt, they are told it was voided. This does not send any money back.

**On the web**

1. Open the invoice and go down to **Payments**.
2. Press **Undo** beside the payment.
3. Read the question, then press **Undo payment**. You see "Payment undone". To stop, press **Keep it**.

**On the phone**

1. Open the invoice and scroll to **Payments**.
2. Tap **Undo** under the payment, then **Undo payment**. To stop, tap **Keep it**.

**In chat**

There are two kinds of card with an **Undo** button. For a payment you recorded in your chat with Taskiem, in cash or by transfer, it is on the **Payment recorded** card, and it asks first. For a payment you matched from a card, it is beside "Matched to" and the invoice's number, and it is undone at once. For any other payment, use the invoice's page.

**What happens next:**

- The payment stays in the list, crossed out, with who undid it and when.
- The invoice asks for that money again. A **Paid** invoice goes back to what it was, such as **Sent** or **Part-paid**. A void invoice stays void.
- The money is still in your records. It normally goes to **To match**, so you can count it on the right invoice. It stays as the customer's credit instead if they paid into their own account number, or if part of the same payment was kept as credit.
- The receipt is voided. If the customer was sent it, they are told "Receipt RCT-2026-0003 was voided: the payment was undone."

**To undo it:** open **To match**, find the money and match it to the invoice again. That makes a new receipt.

### Send it again as a reminder

The customer gets another message each time. A text message counts towards your plan. The invoice's page does not ask "are you sure?".

**On the web**

1. Open the invoice.
2. Press **Send again**. You see what was sent, such as "Sent by SMS and email."

**On the phone**

1. Open the invoice.
2. Tap **Send again** at the top.

**In chat**

- When an invoice is late, Taskiem shows a card, such as "Invoice INV-0002 is overdue". Tap **Send reminder**, and **Send reminder** again when it asks. You see "Reminder sent for INV-0002".
- Or press the button with four squares, then **Invoices**, tap the invoice, and tap **Send a reminder**.
- To send everything a customer owes in one message, type `remind Femi Ade about the invoice`. Taskiem shows the total and asks first.

**What happens next:** the customer gets the invoice's message and its link again. After **Send reminder**, the card goes away for a day.

**To undo it:** a message cannot be taken back.

### Share the page the customer sees

**On the web**

1. Open the invoice and press **Send again**. This sends the customer a message.
2. Copy the link beside **Its page**. The web shows it only just after you send.

**On the phone**

1. Open the invoice and tap **Send again**. This sends the customer a message.
2. Tap the share button at the top, **Share its page**, to send the link in another app. Or tap **Open its page** to see it yourself.

**In chat**

You cannot get the link from chat.

**What happens next:** anyone with the link can open the page.

**To undo it:** a link you have shared cannot be taken back.

### Open the PDF

**On the web**

1. Open the invoice.
2. Under **Customer**, press **Open the PDF**. It opens in a new tab, where you can print or save it.

**On the phone**

1. Open the invoice.
2. Tap **Open the PDF**.

**In chat**

You cannot open the PDF from chat.

**What happens next:** you have a copy to print or attach. The customer's details are hidden on it, unless an owner showed them on the invoice first.

**To undo it:** there is nothing to undo.

### See the customer's full details, call them or write a note

**On the web**

1. Open the invoice. Under **Customer**, press **Show customer details**. Taskiem records that you looked.
2. Press the phone number to call, or the email to write.
3. If you see **Notes about** the customer, press it to read or add notes.

**On the phone**

1. Open the invoice. Tap **Show details**.
2. Tap the phone or email button to call or write.
3. If you see **Notes**, tap it to read or add notes.

**In chat**

You cannot do this from the short view in chat. On the phone, tap **Open the invoice** there.

**What happens next:** the details stay on the screen until you leave the page. The notes link shows only for some customers, such as a linked business.

**To undo it:** leave the page to hide the details. The record that you looked stays.

### Settle a query from a linked business

A linked business can say your invoice is wrong. You then see **Queried by the customer** on the invoice. Until you settle it, money that does not name the invoice is not counted on it. Your answer is sent to them.

**On the web**

1. Open the invoice. Read their reason under **Messages about it**. You can answer them there first.
2. Under **How do you settle it?**, choose **The invoice stands as it is** or **Take an amount off**.
3. If you take an amount off, fill in **Amount off (₦)** and **Why**. If it stands, you can write to them under **What you tell them**.
4. Press **Settle the query**. You see "Query settled".

**On the phone**

1. Open the invoice. Read the messages about it.
2. Choose **The invoice stands as it is** or **Take an amount off**, and fill in the boxes.
3. Tap **Settle the query**.

**In chat**

You cannot settle a query by typing to Taskiem.

**What happens next:** they are told, for example "Took ₦7,200 off: 2 plates short". The amount off shows on the invoice as its own line, "Settled query". Money counts on the invoice as before.

**To undo it:** you cannot open the query again. If you took off too much, amend the invoice and add a line.

### If you are a customer: an invoice changed or was cancelled

**On the web**

1. Open the link the business sent you.
2. If the amount changed, read the lines at the end. Each change has its own line, with the reason.
3. If it says "This invoice was cancelled.", do not pay it. If you paid part of it already, ask the business what they will do with that money.

If your business is linked with theirs on Taskiem, open the invoice in **Bills** instead. To say it is wrong, press **Query this bill**.

**On the phone**

Open the same link on your phone and read it the same way.

**In chat**

If you were told that a receipt was voided, the business took that payment off the invoice, perhaps to put it on another one. Ask them. It does not mean money was sent back to you.

**What happens next:** the business's message tells you when an invoice was changed or cancelled. A message can fail to arrive, so open the link again before you pay.

**To undo it:** you cannot change the invoice yourself. Ask the business.

## Every setting

### Collected on behalf of (optional)

- **What it does:** names who the money is really for, when you only pass it on, such as an exam body. It shows on the invoice.
- **Choices:** a name of up to 60 characters, or empty.
- **Starts as:** empty.
- **When you change it:** it counts for that one added line. A discount cannot be more than your own items, because money for someone else is not discounted.
- **Who can change it:** anyone who can manage invoices, while adding the line. It cannot be changed afterwards.
- **Where:** on the invoice, **Amend…** (web) or **Amend this invoice** (phone), then **Add a line**.

## Messages it sends

- **When you amend an invoice you sent:** the customer is told, such as "Invoice INV-0042 was changed. It is now ₦45,000, with ₦30,000 still to pay.", with the link.
- **When you void an invoice you sent:** the customer is told, such as "Invoice INV-0042 for ₦45,000 was cancelled. You do not need to pay it." They are not told your reason.
- **Where these two go:** the Taskiem app, if the invoice is a card in their chat with you there. If not, text message and email, and WhatsApp or Telegram if they asked for your updates there. A linked business gets a notice and a card in your chat with it. For a draft, or a debt you only recorded, nothing is sent.
- **When you press Send again or Send reminder:** the customer gets the invoice's text message and email again, and WhatsApp or Telegram if they asked for your updates there.
- **When a payment is counted:** the customer gets a receipt. It says how much you received, what is still to pay and the receipt's number.
- **When you undo a payment:** the customer is told "Receipt RCT-2026-0003 was voided: the payment was undone." It goes where the receipt goes: the Taskiem app, WhatsApp or Telegram, or else text message and email.
- **When you settle a query:** the linked business gets a notification and a message in your chat with them.

You cannot turn these off or change the words here.

## If something goes wrong

### I can't see the invoice, or the buttons

- No **Edit**: only a draft can be edited. For a sent invoice, use **Amend…**.
- No **Amend…**: the invoice is a draft or void, or your role can look only. It is also missing on a connected business's invoice that says **Waiting for payment**: its order is not paid yet. Cancel the order and agree a new one.
- No **Void**: it is paid or already void, or it says **Waiting for payment**. That one goes when its order is cancelled.
- No buttons at all: your role can look only. Ask an owner to change your role.
- "You can see invoices, but not change them.": the same.
- No **Show customer details**: your role cannot see customers' details. An owner can.
- "Money and invoices is not turned on for your business.": an owner turns it on on the web, in **Settings**, **What your business uses**.

### The invoice's page says "not found"

This happens when the invoice's number has a / in it, such as AK/26-0100. In your chat with Taskiem, press the button with four squares beside the message box, then **Invoices**, and tap the invoice. There you can record a payment, send it or cancel it. For new invoices, take the / out of **Number prefix** in Invoice settings.

### The invoice will not amend

| What it says | What to do |
| --- | --- |
| "Say why the invoice is amended. The customer's page shows the reason." | Write a reason. |
| "The reason is at most 300 characters." | Shorten it. |
| "Give the amount, at least ₦1." | Type the amount in figures. |
| "Say what the added line is for." | Fill in **What it is for**, in up to 200 characters. |
| "Choose the item to take out." | Pick the line first. |
| "The total cannot go below what was paid" and an amount | Give a smaller discount. If the money was counted on the wrong invoice, undo the payment first. |
| "The total must stay at least ₦1; void the invoice instead" | You are taking everything off. Void it. |
| "A discount cannot be more than the business's own items" | Part of the invoice is money for someone else. Give a smaller discount. |
| "only an item can be taken out; a discount is taken back by adding a line" | Add a line for the same amount. |
| "that line was taken out already" | Nothing to do. |
| "an invoice has at most 100 lines with its amendments" | Make a new invoice for the rest. |
| "the total would be more than ₦1,000,000,000" | Use a second invoice. |
| "is a draft: change it instead of amending it" | Press **Edit**. |
| "is void" | Make a new invoice. |

In a school, you may see that the change "waits for a second person to approve it". It is recorded, but the invoice has not changed yet. Ask an owner to approve it under **Approvals**.

### The invoice will not void

| What it says | What to do |
| --- | --- |
| "Say why it is void. The reason is for you and your staff." | Write a reason. The customer does not see it. |
| "say why the invoice is void (up to 300 characters)" | Your reason is too long. Shorten it. |
| "is paid; refund the customer instead" | A paid invoice cannot be voided. If the payment was counted by mistake, undo it first. Then you can void. |

### I voided an invoice the customer had paid part of

The money stays on the void invoice, and the invoice still shows it under **Payments**. Open it and press **Undo** on the payment. The customer is told the receipt was voided. The money then goes to **To match**, where you can count it on their new invoice. If you want to give it back, send it to them yourself.

### Taskiem refuses in chat

- "can't be voided here: something was paid on it. Change it on its page.": open the invoice and void it there.
- "is already void.": nothing to do.
- "There is no invoice" and the number: check the number.
- "has no open invoice to void.": they have nothing unpaid.
- "has more than one open invoice": type the number of the one you mean, such as `void INV-0042`.
- Taskiem answers with what the customer owes: it did not take your words as a request to void. Type `void` and the number.
- "Sorry, I did not understand that.": your invoice numbers may start with something other than INV-. Void it from the invoice itself.
- "You cannot make invoices in" and your business's name: your role does not include it.

### I sent it again and it says nothing was sent

- "Nothing was sent: the customer has no phone number or email we can use.": the number or email may be wrong, or this person was sent too many messages in the last hour. Share the link beside **Its page** yourself, or try again in an hour. A sent invoice's number cannot be corrected: void it and make a new one. If the invoice is for a linked business, it is already in their bills and you can ignore this.
- "SMS not sent: plan allowance used.": you have used this month's text messages. Copy the link beside **Its page** and send it yourself.
- "is void" or "is paid": there is nothing to ask for, so it cannot be sent.

### The customer did not get their receipt

Open the invoice. The receipt's number shows under **Payments**. On the web, press **PDF** beside it to open the receipt and send it yourself. If the message did not reach them, tell them the amount and the number yourself.

### The query will not settle

- "taking an amount off needs the amount and the reason": fill in both.
- "the invoice is not queried": someone settled it before you. Open the invoice again.

## What it does not do

- It cannot edit a sent invoice. You amend it, or void it and make a new one.
- It cannot delete an invoice, not even a draft. You can void a draft.
- It cannot open a void invoice again.
- It cannot delete an amendment. You add another one that goes the other way.
- It does not tell the customer why you voided an invoice. Tell them yourself.
- It does not send money back. You send a refund yourself.
- It cannot change the due date, the customer or the note after the invoice is sent.
- In chat, you cannot amend, give a discount or change a draft.

## Questions people ask

**Can I change the price after I sent the invoice?** Yes. Use **Amend…** to add a line, give a discount or take a line out.

**Can I change the due date after sending?** No. Void it and make a new one with the right date.

**Will the customer know I changed it?** Yes. They get a message with the new total. They see each change and its reason when they open the link.

**Will the customer know why I cancelled?** No. They are told only that it was cancelled. Tell them why yourself.

**I voided the wrong invoice. Can I bring it back?** No. Make a new one.

**What happens to money they already paid if I void it?** It stays on the void invoice until you press **Undo** on the payment. Then you can count it on another invoice.

**Does undoing a payment refund the customer?** No. It only takes the payment off this invoice.

**Can I void a paid invoice?** No. If the payment is wrong, undo it first, then void.

**Can my cashier void an invoice?** No. A cashier can only look.

**How do I give a credit note?** Taskiem has no credit note on this page. Use **Amend…**, then **Give a discount**. The total cannot go below what was paid.

## Related

- Sending an invoice (`invoices/send-an-invoice`): making a new one, and drafts.
- Match money to invoices (`invoices/match-money-to-invoices`): counting money that waits in To match.
- How customers pay an invoice (`invoices/how-customers-pay`): what the customer sees on the invoice's page.
- When they say they paid (`invoices/they-say-they-paid`): answering a customer who says the money is sent.
- Debtors (who owes you) (`invoices/who-owes-you`): everything a customer owes, in one place.
- Invoice settings (`invoices/invoice-settings`): numbers, fees and part payments for new invoices.
- One order (`orders/one-order`): payments and refunds on a shop order.
