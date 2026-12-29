---
id: money/receipts
title: Receipts and credit notes
area: money
also_called: [receipt, payment receipt, proof of payment, RCT number, credit note, CRN number, customer credit paper, voided receipt, cancelled receipt, fake receipt, check a receipt, verify receipt, receipt PDF, download receipt, share receipt, send receipt]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [api/receipts.go, api/orders_link.go, engine/receipts/receipts.go, engine/receipts/pdf.go, engine/publicweb/receipt.go, engine/publicweb/orderslink.go, engine/invoicing/receipts.go, engine/invoicing/invoicing.go, engine/whatsapp/templates.go, engine/lang/messages/en.json, engine/access/access.go, web/src/pages/Conversation.tsx, web/src/pages/PersonChats.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/Invoices.tsx, web/src/pages/Sales.tsx, web/src/lib/linkchat.ts, web/src/lib/sales.ts, mobile/lib/chat/receipts.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/sales.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/conversation.dart, mobile/lib/chat/invoices_page.dart]
verified: 8ed460f64
---

# Receipts and credit notes

## What it is

A receipt shows that a business counted one payment on an invoice or an order. Taskiem makes it by itself. Nobody writes it, and nobody can edit it.

Each payment has its own receipt. A customer who pays one invoice in three parts gets three receipts.

A credit note is a different paper. It shows that a business is keeping extra money as the customer's credit, for their next bill.

Anyone who has the check link of a receipt or a credit note can open it and see if it is real.

## When to use it

- A customer asks for proof that they paid.
- Somebody shows you a receipt and you want to check it.
- You need the PDF to print, keep or share.
- A receipt says **Voided** and you want to know why.
- A customer paid twice, or paid too much, and asks where the extra money is.

## Words you will see

- **RCT-2026-0001**: a receipt's number. RCT means receipt, then the year, then a number.
- **CRN-2026-0001**: a credit note's number.
- **Valid**: the receipt or credit note is real.
- **Voided**: the receipt was real, but it no longer stands. The payment was taken off, or the money went back.
- **Still to pay**: what was left on the bill just after that payment. It does not change when more is paid later.
- **Credit**: the customer's money that the business holds for their next bill.
- **Linked business**: another business you trade with on Taskiem.

## Where to find it

**If you are the business**

- **Web, a linked business:** choose **Chat**, then the business. The receipt is a card in the chat.
- **Web, a customer who chats with you:** choose **Chat**, then the customer. Press the three dots at the top, then **Sales**, and open the sale.
- **An invoice, on the web or the phone:** the receipt's number is under **Payments**. You cannot open the receipt from there, except in a school.
- **Phone:** open your chat with the customer or the linked business and tap **View receipt** on the card. Or open your chat with **Taskiem** and tap the line that says "Received" and the amount.

**If you are the customer**

- In your chat with the business, in the Taskiem app or in the browser.
- In the WhatsApp or Telegram message, text message or email you were sent.

## Who can use it

**To see a receipt or credit note:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. A customer's **Sales** page is only for an owner, an admin, a shift manager and a cashier. An operator opens a receipt on the phone, from the line in the chat with Taskiem.

**To undo a payment, which voids its receipt:** an owner, an admin, a shift manager and an operator. A cashier, an auditor and a viewer do not see **Undo**.

**To check one:** anyone with the check link. They do not need to sign in.

The **Money and invoices** part of Taskiem must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Open a receipt or credit note, and get the PDF

**On the web**

1. For a linked business, open your chat with it and find the card. Press **Download PDF** for the PDF, or **View receipt** for the check page. On a credit note it says **View credit note**.
2. For a customer who chats with you, open their chat, press the three dots, then **Sales**. Open the sale. Under **What happened**, press **View receipt** or **View credit note**. The PDF opens.
3. Print it or save it from your browser.

In a customer's chat on the web, the business's side of the receipt card has no buttons. Use **Sales**.

**On the phone**

1. Open your chat with the customer or linked business. Tap **View receipt**, or **View credit note**.
2. Read who paid, the date, how they paid, the invoice or order, and what was still to pay.
3. Tap **Download** to open the PDF.

You can also open your chat with **Taskiem** and tap the line with the receipt's number.

**In chat**

You cannot ask Taskiem for a receipt by typing. On WhatsApp and Telegram the business cannot open one.

**What happens next:** nothing changes, and the customer is not told.

**To undo it:** there is nothing to undo.

### Share a receipt

**On the web**

1. Get the PDF. For a linked business it is **Download PDF** on the card in your chat. For a customer who chats with you it is **View receipt** on the sale, in their **Sales**.
2. Save it, then send it the way you like.

**On the phone**

1. Open the receipt or credit note.
2. Tap **Share**.
3. Choose where to send it. Your phone shares the PDF. If the PDF cannot be read, it shares the check link.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the person gets the PDF, with the check link printed on it.

**To undo it:** you cannot take back what you shared. Check who you are sending it to.

### Check that a receipt or credit note is real

Do not trust a picture alone. Open the check link.

**On the web**

1. Open the link printed on the PDF, after "Check this receipt at" or "Check this credit note at". On a card, press **View receipt** or **View credit note**.
2. Read the word at the top: **Valid** or **Voided**.
3. Compare the business, the number, the amount and the date with the paper you were shown.

**On the phone**

1. Open the receipt or credit note.
2. Tap **Check this receipt** or **Check this credit note**. The check page opens in your browser.
3. Read the word at the top, and compare the details.

**In chat**

1. On WhatsApp, open the link in the message, or tap **Check receipt** if the message has that button.
2. On Telegram, tap **View receipt**.

**What happens next:** you see words such as "Receipt RCT-2026-0001 from Ada's Kitchen is valid: ₦3,000 paid for INV-0004 on 29 December 2026, 11:52. ₦6,000 was still to pay after it." The page does not show the customer's name. The business is not told that you looked.

**To undo it:** there is nothing to undo.

**Valid** on a credit note means that the business really made it. It does not say if the credit was used or paid back since. Ask the business.

### Void a receipt, by undoing the payment

You cannot void a receipt alone. You undo the payment, for example when it was put on the wrong invoice. The customer may be sent a message that you cannot call back.

**On the web**

1. Open the invoice and find the payment under **Payments**.
2. Press **Undo**. It asks if you want to take the amount out of this invoice.
3. Press **Undo payment**.

**On the phone**

1. Open the invoice and find the payment under **Payments**.
2. Tap **Undo**, then **Undo payment**.

**In chat**

For an order you marked paid in cash, type `undo cash` and the order's number to Taskiem, such as `undo cash AD-3HZ8YY`.

**What happens next:** the receipt is voided. The amount goes back to what the customer owes. A transfer you undo waits in **To match**. Cash undone in the chat is taken out of your money. No money is sent back to the customer.

**To undo it:** a voided receipt never becomes valid again. Match or record the payment again, and Taskiem makes a new receipt.

### If you are a customer: get your receipt

**On the web**

1. Sign in to Taskiem and open your chat with the business on your own side, called **You**.
2. Find the card with the receipt's number.
3. Press **Download PDF** for the PDF, or **View receipt** for the check page.

**On the phone**

1. Open your chat with the business in the Taskiem app.
2. Tap **View receipt** on the card.
3. Tap **Download** or **Share**.

**In chat**

1. On WhatsApp or Telegram, find the message about your payment and open the link or button in it.
2. If you cannot find the message, write `my orders` in the same chat. If the business has your page on, you get a link to your orders, invoices and receipts with it. Do not share that link.

**What happens next:** the link in the message opens the check page. It says if the receipt is valid.

**To undo it:** there is nothing to undo.

## Every setting

There is nothing to set up. You cannot change a receipt's number or words, and you cannot turn receipts off.

## Messages it sends

Where a receipt goes depends on the customer:

- **A linked business:** a card in your chat with it, on both sides.
- **A person who has the invoice or order in the Taskiem app:** a card in their chat with you.
- **A customer who asked for updates on WhatsApp or Telegram, or ordered in a WhatsApp chat:** a message there.
- **Anyone else with an invoice:** a text message or an email, if you have their number or email.

A customer who uses both the Taskiem app and WhatsApp or Telegram can get it in both.

A customer who only ordered on your page, with no invoice, is not sent a receipt, unless they have the order in the Taskiem app or ordered in a WhatsApp chat.

| When | What the customer is told |
| --- | --- |
| The bill is paid in full | "✓ Paid. We received ₦3,000 for invoice INV-0004 at 14:05. Thank you!" and the receipt's number |
| Part is paid | "We received ₦3,000 for invoice INV-0004 at 14:05. ₦6,000 still to pay. Thank you!" and the receipt's number |
| You undo the payment | "Receipt RCT-2026-0003 was voided: the payment was undone." |
| The bank sent the money back | "Receipt RCT-2026-0003 was voided: the money went back to the payer." |
| A transfer came after the invoice was paid | That it arrived, that it is kept as their credit, and to ask you if they want a refund |

**To the business:** a line in the chat with Taskiem, for those who can manage invoices, such as "Received ₦3,000 from Femi Ade · RCT-2026-0001" or "₦45,000 from Tolu Bello kept as their credit · CRN-2026-0001".

WhatsApp, Telegram, text messages and email may not be on yet for every business.

## If something goes wrong

### The customer says they got no receipt

- The payment may not be counted yet. Look under **Payments** on the invoice. If it is not there, look in **To match**.
- They only ordered on your page, with no invoice, so no receipt is sent.
- You have no number or email for them, or messages are not on yet for your business.

Share the PDF with them yourself. If you cannot open it, tell them the receipt's number and the amount.

### I am on the web and cannot open a customer's receipt

The invoice shows only the number. If the customer chats with you, use **Sales** in their chat. If they do not, use your phone. Open your chat with **Taskiem** and tap the line with the receipt's number. Old lines go away after some months. If they ordered from you, you can also open the order, tap **Sales to** and their name, and open the sale.

### The receipt says Voided

The payment was undone, or the bank sent the money back. On the web the card can still say "Paid in full" lower down. The word **Voided** at the top is the right one.

If you are the customer, ask the business why. A voided receipt does not mean that money was sent back to you.

### What you may see

| What it says | What to do |
| --- | --- |
| "Link not found" and "This link is not valid. Please check you have the whole link." | Copy the whole link again. If it still says so, do not accept the receipt. Ask the business. |
| "The check page didn't open. Try again." | Check your internet, then tap again. |
| "No receipt for it yet" | The payment is not counted yet, or its receipt was voided. |

### The receipt says money is still to pay, but the bill is paid

**Still to pay** is what was left just after that one payment. Look at the newest receipt, or open the invoice.

### In a school

Fees have their own receipts, with their own numbers. They are not made here, and extra money on fees gets no credit note. See School receipts.

## What it does not do

- It does not make a receipt for money that is not counted on an invoice or an order.
- It does not let you write, edit or delete a receipt.
- It does not send money back. Undoing a payment only takes it off the bill.
- It does not make a credit note when you want one. Taskiem makes it only when extra money comes into the account number it gave for an invoice, or from a Taskiem wallet. Extra money you record or confirm by hand is kept as credit too, but with no credit note.
- It does not void a credit note.
- It does not show the customer's name on the check page.

## Questions people ask

**Must I send the receipt myself?**
No. Taskiem sends it when the payment is counted, if it has a way to reach the customer.

**A customer paid cash. Do they get a receipt?**
Yes, once you record the cash on their invoice or order.

**What happens to a customer's credit?**
It counts towards the next invoice you send them. Taskiem does not send it back. If you return the money, do it from your bank.

**Can one receipt cover many payments?**
No. Each payment has its own.

**How do I know a customer's screenshot is real?**
Open the check link on it. If there is no link, look for the payment on the invoice under **Payments**.

## Related

- When they say they paid (`invoices/they-say-they-paid`): to confirm a payment, which makes the receipt.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): for more on undoing a payment.
- Match money to invoices (`invoices/match-money-to-invoices`): to put money on the right invoice.
- What a customer has bought (`orders/what-a-customer-has-bought`): for the **Sales** page and all the papers of one sale.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): for money that gets no receipt.
- School receipts (`schools/receipts`): for school fees.
