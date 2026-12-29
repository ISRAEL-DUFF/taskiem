---
id: invoices/they-say-they-paid
title: When they say they paid
area: invoices
also_called: [customer says they paid, confirm a payment, confirm received, I didn't get it, I paid another way, paid outside Taskiem, they say they paid, fake alert, customer paid cash, transfer not seen, payment claim]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [api/payment_claims.go, api/matching.go, api/receipts.go, engine/matching/paid_claims.go, engine/matching/approval.go, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/Invoices.tsx, web/src/pages/Conversation.tsx, web/src/pages/Bills.tsx, web/src/lib/invoices.ts, mobile/lib/chat/claims.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/door.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/invoices_page.dart, mobile/lib/chat/bills_page.dart, mobile/lib/chat/money_page.dart]
verified: 1f6164f47
---

# When they say they paid

## What it is

Sometimes a customer pays you outside Taskiem: cash at the shop, or a transfer straight to your bank account. Taskiem cannot see that by itself. The customer can tell you on the invoice that they paid. You then look for the money and answer: **Confirm received**, or **I didn't get it**.

Nothing counts towards the invoice until you confirm it. The customer saying so is not proof.

## When to use it

- A customer or a business you are linked with says they paid your invoice.
- You checked your bank account and the money is there, or you have the cash.
- You checked and the money is not there.
- The money came later, after you said you did not get it.
- You are the one who paid, and you want to tell the business.

## Words you will see

- **They say they paid**: payments a customer says they made on this invoice, waiting for your answer.
- **Confirm received**: you have the money. It is counted on the invoice.
- **I didn't get it**: you do not have the money. The customer is told, and nothing is counted.
- **not received**: you already said you did not get this one.
- **It came after all: confirm**: the money came later, so count it now.
- **To match**: money that came into your bank account and is not yet counted on any invoice.
- **I paid another way**: the customer's button on the invoice's card in the Taskiem phone app.
- **Paid outside Taskiem**: the same thing for a linked business, on its bill.

## Where to find it

- **Web:** in the menu, under Money, choose **Invoices** and open the invoice. Look for **They say they paid**. For a linked business, the card is also in your chat with it.
- **Phone:** tap the **Wallet** tab, then **Money**, then **Invoices**, and open the invoice. The card is also in your chat with the customer or the linked business.
- **Chat:** you cannot confirm a payment by typing to Taskiem.

The section shows only when someone has said they paid and it is not confirmed yet.

## Who can use it

**To confirm, or say you didn't get it:** an owner, an admin, a shift manager and an operator.

**To look:** a cashier, an auditor and a viewer can open the invoice and see what the customer said. They have no buttons to answer.

**To say you paid:** a customer who has the invoice as a card in their chat with you, in the Taskiem app on their phone. A linked business does it from its own **Bills**. There it is also an owner, an admin, a shift manager or an operator.

A customer who has only the invoice's link, or only WhatsApp, Telegram, text messages or email, has no button for this. They can only tell you in words.

## How to

### Confirm a payment you received

First check that the money is really in your bank account, or in your hand. A picture of a transfer is not the money.

Before you confirm a transfer, also look in **Invoices**, then **To match**. If the money is listed there, it must be counted only once.

**On the web**

The web counts the exact amount and the way the customer said, with today's date. You cannot change them there. If the amount, the day or the way is wrong, use the phone.

1. If the money is in **To match**, press **Match** beside this invoice there, and do not press **Confirm received**.
2. If it is not, open the invoice and find **They say they paid**.
3. Read the amount and how they said they paid.
4. Press **Confirm received**. It is counted at once, with no question.

For a linked business you can also do it in your chat with it: press **Confirm** and the amount **received** on the card, then press **Count** and the amount.

**On the phone**

1. Open the invoice, or your chat with the customer, and tap **Confirm received**.
2. Check **Received**, **How** and **On**. Tap **Change** beside any that is wrong.
3. If the sheet says money came into your bank and is waiting in To match, choose **Use this payment** when it is the same money. Choose **Record it apart** only when it is different money.
4. Read the line that says how much is left after this.
5. Tap **Count** and the amount.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** the invoice becomes **Paid**, or **Part-paid** when some is left. A receipt goes to the customer. The payment is listed under **Payments** on the invoice, with who confirmed it. If the amount is more than what was left, the rest is kept as the customer's credit.

**To undo it:** open the invoice, find the payment under **Payments** and choose **Undo**, then **Undo payment**. The receipt is voided, and the customer is told. The money then waits in **To match**. The customer's line does not come back under **They say they paid**.

### Say you didn't get the money

The customer gets a message. You cannot call it back.

**On the web**

1. Open the invoice and find **They say they paid**.
2. Press **I didn't get it**. The message goes at once, with no question.

The message is "We haven't received ₦5,000 for INV-0016 yet. Please send the transfer receipt.", with your own amount and number. You cannot change the words on the web.

For a linked business you can also do it in your chat with it: press **I didn't get it** on the card, then **Tell them**.

**On the phone**

1. Open the invoice, or your chat with the customer, and tap **I didn't get it**.
2. Change the words under **What they get** if you like. They can be up to 1,000 characters.
3. Tap **Send**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** the message goes into your chat with them. Nothing is counted. The payment stays under **They say they paid**, marked **not received**.

**To undo it:** you cannot take the message back. If the money comes, press **It came after all: confirm**.

### Confirm money that came later

Use this when you already said you didn't get it, and now you have it.

**On the web**

1. Look in **Invoices**, then **To match**. If the money is listed there, press **Match** beside this invoice and stop.
2. If it is not, open the invoice and find **They say they paid**.
3. Press **It came after all: confirm**. It is counted at once, with no question.

**On the phone**

1. Open the invoice, or your chat with the customer, and tap **It came after all: confirm**.
2. Check **Received**, **How** and **On**, and change what is wrong.
3. If it shows money waiting in To match, choose **Use this payment** when it is the same money.
4. Tap **Count** and the amount.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** the invoice becomes **Paid** or **Part-paid**, and the customer gets a receipt.

**To undo it:** open the invoice, find the payment under **Payments** and choose **Undo**, then **Undo payment**. The money then waits in **To match**.

### If you are a customer: tell a business you paid another way

Use this when you paid in cash, or by a transfer to the business's own bank account. If you paid to an account number made for the invoice, or by card, you do not need it.

**On the web**

There is no button for this. Write to the business in your chat with it, or use the Taskiem app on your phone.

**On the phone**

1. Open your chat with the business and find the invoice's card.
2. Tap **I paid another way**.
3. Check **How much you paid**. It starts as what is left to pay. Change it if you paid less.
4. Under **How**, choose **Transfer**, **Cash** or **Other**.
5. Add a **Note** if it helps, such as "Paid at the shop to Musa".
6. Tap **Tell** and the business's name.

**In chat**

WhatsApp and Telegram have no button for this. Write to the business.

**What happens next:** the business gets it in your chat. Your invoice does not change until they confirm. When they do, you get a receipt. If they did not get the money, they tell you in the chat.

**To undo it:** you cannot take it back. If you made a mistake, write to the business in the chat.

### If you are a linked business: say you paid a bill

Use this when your supplier sent you an invoice through Taskiem and you paid it some other way.

**On the web**

1. In the menu, under Money, choose **Bills** and open the bill.
2. Under **Something else**, press **Paid outside Taskiem**.
3. Type the **Amount (₦)** and choose **How**: **By transfer**, **In cash** or **Another way**.
4. Press **Record it**.

**On the phone**

1. Tap the **Wallet** tab, then **Money**, then **Bills**, and open the bill.
2. Tap **Paid outside Taskiem**.
3. Type the **Amount** and choose **How you paid**.
4. Tap **Record it**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** you see "Recorded, and the supplier is told". Your bill says "You said you paid" and the amount. It is not marked paid until the supplier confirms it.

**To undo it:** you cannot take it back. Write to the supplier in your chat with them.

## Every setting

There is nothing to set up. These are the choices on the phone when you confirm a payment.

### Received

- **What it does:** how much money really came in.
- **Choices:** any amount above zero.
- **Starts as:** the amount the customer said.
- **When you change it:** that amount is counted. If it is less than what is left, the invoice is **Part-paid**. If it is more, the rest is kept as the customer's credit.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** phone only, on **Confirm payment**. The web counts the amount the customer said.

### How

- **What it does:** how the money came.
- **Choices:** transfer, cash or another way.
- **Starts as:** what the customer said.
- **When you change it:** the payment and its receipt show the way you chose.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** phone only, on **Confirm payment**.

### On

- **What it does:** the day the money came.
- **Choices:** today, or a day up to a year back. Not a day to come.
- **Starts as:** today.
- **When you change it:** the payment is recorded on that day.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** phone only, on **Confirm payment**.

### Use this payment, or Record it apart

- **What it does:** says whether this is the same money that is already waiting in To match.
- **Choices:** **Use this payment** counts the waiting money. **Record it apart** records a new payment and leaves the waiting money where it is.
- **Starts as:** **Use this payment**. It shows only when money of the same amount came in within 7 days of the day they told you and is not matched yet.
- **When you change it:** with **Record it apart**, the waiting money can still be matched later. If it is really the same money, it is then counted twice.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** phone only, on **Confirm payment**.

### What they get

- **What it does:** the message the customer gets when you say you didn't get the money.
- **Choices:** your own words, up to 1,000 characters.
- **Starts as:** "We haven't received" the amount "for" the invoice's number "yet. Please send the transfer receipt."
- **When you change it:** it changes this message only.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** phone only, after **I didn't get it**.

## Messages it sends

**To the business**

- A customer in the Taskiem app says they paid: a card in your chat with them, and the usual notice that a customer wrote.
- A linked business says it paid: a card in your chat with it, and a notice such as "Eko Events Co. says it paid INV-0011" in the bell and in the chats you linked.
- A payment is counted: a line in the chat with Taskiem, "Received" and the amount, with the receipt's number.

**To the customer or linked business**

- You confirm: a receipt.
- You say you didn't get it: your message, in the chat.
- You undo a payment: they are told the receipt was voided.

Notices in WhatsApp and Telegram, and phone notifications, may not be on yet for every business.

## If something goes wrong

### I can't see "They say they paid", or I can't see the buttons

- The section shows only when someone has told you they paid with the button. If they only wrote it in words, there is nothing to press.
- If you confirmed it already, it has moved to **Payments** on the same invoice.
- You are a cashier, an auditor or a viewer: you can look but not answer. Ask an owner, an admin, a shift manager or an operator.
- You are in a customer's chat on the web: the card there has no buttons. Open the invoice.
- "Money and invoices is not turned on for your business.": an owner turns it on in Settings, under **What your business uses**.

### The customer has no button to say they paid

- They must be in the Taskiem app on their phone, and the invoice must be in their chat with you as a card. Send it there as a card. Sending an invoice by text message or email does not put it in that chat.
- The invoice is a draft, paid or void.

### It was refused

| What it says | What to do |
| --- | --- |
| "Nothing is left to pay on this invoice." | The invoice is paid already. The customer cannot say they paid it again. |
| "Say how much you paid." or "say how much came in" | Type an amount above zero. |
| "Say how you paid: transfer, cash or other." | Choose one. |
| "The note is up to 500 characters." | Make the note shorter. |
| "the words are up to 1,000 characters" | Make your message shorter. |
| "the date is in the future" | Choose today or an earlier day. |
| "this payment was confirmed and counted already" | Someone confirmed it. Look under **Payments**. If it was wrong, use **Undo** there. |
| "that money is counted already; record this payment apart" | Someone matched the waiting money. Check it was not for this invoice before you record another. |
| "only" an amount "of that money is left to count" | Lower **Received**, or choose **Record it apart**. |
| "the invoice is voided" | A cancelled invoice takes no payment. Send a new invoice if you need one. |
| "no such claim on this invoice" | The page is old. Open the invoice again. |

### In a school: "Something went wrong on our side"

In a school, cash and transfers at or above the amount the school set wait for a second person. A payment that large on a student's invoice cannot be confirmed here. Nothing is counted when you see this message. On the web, open **Schools**, then **Payments**, then **Post a payment**. On the phone, open the student's page, tap **Record cash**, and choose how it was paid, such as **Transfer**. A second person then approves it.

### I confirmed the wrong amount, or the wrong payment

Open the invoice, find it under **Payments** and choose **Undo**, then **Undo payment**. The customer's line does not come back. The amount you undid waits in **To match**, where you can match it to the right invoice. If the amount itself was wrong, leave it there and record the right payment from your chat with Taskiem: type the customer's name, the word paid and the amount, such as `Femi Ade paid 2000 cash`.

### The same money is counted twice

This can happen in two ways. You confirmed a payment and also matched the bank money for it. Or you recorded the payment yourself in your chat with Taskiem, and then someone pressed **Confirm received** too. Recording it yourself does not clear the customer's line under **They say they paid**, so do only one of the two. Open the invoice, find the two payments under **Payments**, and choose **Undo** on one of them. The one you undo waits in **To match**. Do not match it again.

### If you are a customer: the invoice still shows money to pay

- The business has not confirmed your payment yet. Write to them in the chat and send your transfer receipt.
- They said they didn't get it. Ask your bank where the transfer is, and send the business the receipt.
- They confirmed less than you said. Ask them why in the chat.

## What it does not do

- It does not check your bank account for you. You must look for the money.
- It does not tell you whether a transfer receipt is real.
- It does not count anything until you confirm it.
- It does not let the customer take back what they said.
- You cannot change the amount, the way or the day on the web.
- You cannot do it by typing in chat, or in WhatsApp or Telegram.
- In a school, it is not the place for families who press "I have paid" on the family page. Those are answered with the school's payments.

## Questions people ask

**The customer sent me a picture of the transfer. Should I confirm?** Only when you see the money in your own bank account.

**What if I ignore it?** Nothing is counted, and the invoice still shows money to pay. The line stays until you answer.

**Is the customer told when I confirm?** Yes. They get a receipt.

**Can I confirm only part of what they said?** Yes, on the phone. Change **Received** before you count it.

**Can my cashier confirm a payment?** No. A cashier can only look.

**Can I confirm the same payment twice by mistake?** Pressing **Confirm received** again does not count it again. But if you also recorded or matched the same money another way, it is counted twice.

**They said ₦10,000 but only ₦8,000 came. Can I fix it on my computer?** Not when you confirm. Use the phone and change **Received** to 8000.

**The customer paid cash but did not press anything. Can I still record it?** Yes, but not here. In your chat with Taskiem, type the customer's name, the word paid and the amount, such as `Femi Ade paid 2000 cash`. If they did press the button, use **Confirm received** instead, or it can be counted twice.

**Does the customer pay a fee to tell me?** No. It only sends you a message.

## Related

- How customers pay an invoice (`invoices/how-customers-pay`): the ways that count by themselves.
- Match money to invoices (`invoices/match-money-to-invoices`): money waiting in To match.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): undoing a payment.
- Debtors (who owes you) (`invoices/who-owes-you`): writing down money a customer paid you.
- Sending an invoice (`invoices/send-an-invoice`): showing the invoice as a card in a customer's chat.
- Chatting with customers (`orders/chatting-with-customers`): answering the customer.
