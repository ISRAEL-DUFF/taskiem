---
id: invoices/match-money-to-invoices
title: Match money to invoices
area: invoices
also_called: [to match, match a payment, payment not matched, unmatched payment, reconcile, reconciliation, which invoice is this money for, split a payment, customer's credit, account number for a customer, money not matched yet, undo a match]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [api/money_sale.go, mobile/lib/chat/transactions_page.dart, web/src/pages/Invoices.tsx, web/src/lib/invoices.ts, web/src/pages/MoneyIn.tsx, web/src/lib/moneyIn.ts, web/src/lib/moneyRecognise.ts, web/src/lib/moneyincard.ts, web/src/lib/schoolPayments.ts, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatMoneyInCard.tsx, web/src/pages/ChatMoney.tsx, web/src/pages/ChatTools.tsx, web/src/pages/Transactions.tsx, web/src/pages/Money.tsx, mobile/lib/chat/invoice_match.dart, mobile/lib/chat/invoices_page.dart, mobile/lib/chat/money_in_card.dart, mobile/lib/chat/money_in.dart, mobile/lib/chat/money_sheets.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/alerts.dart, mobile/lib/chat/composer.dart, api/matching.go, api/matching_customers.go, api/money_unmatched.go, api/whatsapp_matching.go, api/chat_money_in.go, api/chat_money_in_card.go, api/chat_alerts.go, api/invoices.go, api/areas.go, engine/matching/matching.go, engine/matching/confirm.go, engine/matching/approval.go, engine/matching/unmatched.go, engine/matching/payers.go, engine/matching/customers.go, engine/matching/explain.go, engine/matching/recognise.go, engine/invoicing/invoicing.go, engine/invoicing/customers.go, engine/invoicing/issue.go, engine/stock/sales.go, engine/stock/sales_explained.go, engine/stock/undo.go, engine/whatsapp/templates.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 8ed460f64
---

# Match money to invoices

## What it is

When money comes in, Taskiem tries to work out which invoice it pays. If it is sure, it counts the money by itself. If it is not sure, the money waits under **To match** and Taskiem asks you.

**To match** shows each payment, the invoice or order it may be for, and why Taskiem thinks so. You say yes, choose another one, split the payment, or say it was not for an invoice.

## When to use it

- A customer paid by transfer and their invoice still says it is not paid.
- Taskiem asks you "Is this for INV-0002?"
- A payment shows as "not matched yet".
- One transfer pays for two or more invoices.
- A customer sent more than they owe.
- Money came in that is not from a customer, or was sent to you by mistake.
- A payment was matched to the wrong invoice.

## Words you will see

- **To match**: money that came in and is not yet counted for anything.
- **Match**: say which invoice or order a payment is for.
- **May be for**: the invoice or order Taskiem thinks the payment is for. It shows at most three.
- **Strong**, **Likely**, **Possible**: how sure Taskiem is. **Strong** is the surest and **Possible** the least sure.
- **Could be owed**: the money may be for an invoice or order, but Taskiem is not sure enough to suggest a match. A line says why.
- **Not explained yet**: the money fits no invoice or order Taskiem knows of.
- **To send back**: money you marked as not yours.
- **Split**: share one payment between two or more invoices.
- **Credit**: money a customer paid that no invoice has used yet. It pays their next invoice.
- **Payers remembered**: people whose money you matched to this customer before.
- **Held for you**: Taskiem saw something that did not agree, so it counted nothing and left the payment for a person.

## Where to find it

- **Web:** in the menu, under Money, choose **Invoices**, then **To match** at the top. The number beside **To match** counts only the payments that have a suggestion. The page can hold more.
- **Phone:** tap the **Today** tab, then the **Money in today** amount, then **To match**. Or, on the **Money** page, tap **Invoices** under **Go to**. When payments with a suggestion are waiting, a line such as "2 payments to match" shows there with **Match**.
- **Chat:** open your chat with Taskiem. Cards ask you about money that came in. There is nothing to type for this: tap the buttons on the cards.

The amount a customer owes, their credit, their own account number and the payers remembered are on the invoice's page, under **The customer's money**.

## Who can use it

An owner, an admin, a shift manager and an operator can match money, turn a suggestion down, split a payment, say what money was, and undo a match. So can anyone given a role of your own making that includes managing invoices.

Only an owner, an admin and a shift manager can use **This is it**, which matches money to a sale.

A cashier, an auditor and a viewer can only look. They see the payments and the suggestions but no buttons, and the line "You can see these. Someone who manages invoices can match them." In their chat with Taskiem, a payment not matched yet shows only **Later**.

Customers' names are hidden on this page. Amina shows as "A•••".

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

Taskiem must know that the money came in. That happens when a payment company you connected reports it, when you upload a bank statement, or when someone records it by hand. Payments through a payment company, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### See money waiting to be matched

**On the web**

1. In the menu, under Money, choose **Invoices**, then **To match**.
2. Payments with a suggestion come first. Each shows the amount, what kind of money it is, **Received**, **Where**, **Reference**, and **May be for**.
3. Under **May be for**, read the invoice number, how sure Taskiem is, and the reasons, such as "same amount as what is due on INV-0009 (₦20,000)". Press the number to open that invoice.
4. Go down for **Could be owed**, **Not explained yet** and **To send back**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **To match**.
2. Each payment shows its amount, where it came in, its reference and when.
3. Read **May be for**, with the reasons and "strong", "likely" or "possible" under it. Tap the invoice to open it.
4. Scroll down for **Could be owed**, **Not explained yet** and **To send back**.

**In chat**

A card shows when money comes in, and another when a payment is not matched yet. If many payments come in together, such as from an uploaded statement, you get five cards and then one that says how many more came in, such as "3 more payments came in". On the web press **See them in To match**. On the phone tap **See them**.

**What happens next:** looking changes nothing. New money shows here soon after Taskiem hears of it.

**To undo it:** there is nothing to undo.

### Match a payment to the invoice Taskiem suggests

Check the invoice, the amount and the reasons first. Matching makes a receipt for the customer, and Taskiem sends it if it can reach them.

**On the web**

1. Open **To match** and find the payment.
2. Under **May be for**, press **Match** beside the right invoice or order.

**On the phone**

1. Open **To match** and find the payment.
2. Under **May be for**, tap **Match**.

**In chat**

1. Find the card in your chat with Taskiem. It says, for example, "₦20,000 came in" and "Is this for INV-0009, ₦20,000 due from C•••?" On the phone it says "Is it for this?"
2. Tap **Yes, INV-0009**.

In WhatsApp or Telegram, if yours is linked to Taskiem, tap **Yes, match** under the message.

**What happens next:** the money counts on the invoice at once. The invoice becomes **Paid**, or **Part-paid** if it still owes some. The page says, for example, "₦20,000 matched to INV-0009. If that is wrong, undo it on the invoice." The chat says "Matched to INV-0009. It is now paid." The payment leaves **To match**.

If the payment is more than the invoice needs, the invoice takes only what is due. The rest stays in **To match**, with a line such as "₦17,350 of it is left to match". The chat says it too: "₦17,350 of this payment is left to match."

**To undo it:** in chat, tap **Undo** beside "Matched to". On the web or the phone, open the invoice and use **Undo** under **Payments**. The customer is told that the receipt was voided if they were sent it.

### Say that a suggestion is wrong

**On the web**

1. Open **To match** and find the payment.
2. Press **Not this one** beside the invoice that is wrong.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Not this one**.

**In chat**

Tap **No** on the card that asks about the payment. In WhatsApp or Telegram, tap **No** under the message.

**What happens next:** the page says, for example, "INV-0013 will not be suggested for this payment again." The chat card says "Not for INV-0016. It waits in To match." The money stays in **To match**. The customer is not told. In WhatsApp or Telegram, Taskiem asks about the next possible invoice if there is one.

**To undo it:** the suggestion does not come back. If it was right after all, choose that invoice yourself with **Match to another invoice or order…** (on the phone, **Another invoice or order**).

### Match a payment to another invoice or order

Use this when Taskiem suggests nothing, or suggests the wrong one. A receipt goes to the customer if Taskiem can reach them.

**On the web**

1. Open **To match** and find the payment.
2. Press **Match to another invoice or order…**. If no order is waiting for payment, it says **Match to another invoice…**.
3. Under **Invoice or order**, choose the one the money is for.
4. Press **Match to this one**, or **Match to this invoice**.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Another invoice or order**, or **Another invoice**.
3. Choose the one the money is for.
4. Tap **Match to this one**, or **Match to this invoice**.

**In chat**

1. On the card, press **Which is it for?**, **Another invoice** or **Match it**. Which one you see depends on the card.
2. A list opens that asks "What does it pay?" Search by number, amount or name. Because names are hidden, the number or the amount works best. One that owes exactly this amount is marked **Same amount** (on the phone, "The same amount").
3. Tap the invoice or order.

Some cards show one or two invoices under **May be for**. On the web, press **Match** beside the right one. On the phone, tap the invoice itself.

**What happens next:** the money counts on what you chose. If it is less than what is owed, the invoice becomes **Part-paid**. If it is more, the rest stays in **To match**.

**To undo it:** open the invoice and use **Undo** under **Payments**. For an order, open the order and use **Undo the match**. If you matched it from a chat card, you can also tap **Undo** in the chat.

### Match a payment to a debt you wrote in your debt book

A debt you only wrote down may not be in the list on **To match**, and it is not in the list on the chat cards. Use the money list in your chat tools. It shows invoices and notebook debts together.

**On the web**

1. Open your chat with Taskiem and press **Open tools**, beside the message box.
2. Choose **Money**, then **To match**, and press the payment.
3. Press **Match to an invoice**.
4. Under **The invoice it pays**, choose the debt or invoice. Press **Match it**.

**On the phone**

1. Open your chat with Taskiem and tap **Open tools**.
2. Tap **Money**, find the payment and tap it.
3. Tap **Match to an invoice**.
4. Choose the debt or invoice, then tap **Match it**.

**In chat**

The steps above are in your chat with Taskiem. You cannot do it by typing.

**What happens next:** the money counts on that debt at once. You see "Saved". The rest of the payment, if any, stays to be matched. The customer may be sent a receipt.

**To undo it:** open the debt from **Debtors** and use **Undo** under **Payments**.

### Split a payment across one customer's invoices

Use this when one customer sent one transfer for two or more invoices, or sent more than one invoice needs. You see it only when Taskiem suggests an invoice for the payment, and the customer has another open invoice or paid more than is due.

**On the web**

1. Open **To match** and find the payment.
2. Press **Split across the customer's invoices…**.
3. Type how much goes to each invoice. Leave one empty to give it nothing.
4. If some is left over, choose whether to keep the tick on **Keep the rest as the customer's credit, for their next invoice**. Without the tick, the rest waits in **To match**.
5. Press **Match in parts**.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Split it**.
3. Type how much goes to each invoice.
4. If some is left over, keep or remove the tick on **Keep the rest as the customer's credit, for their next invoice**.
5. Tap **Match in parts**.

**In chat**

You cannot choose the parts in the Taskiem chat. In WhatsApp or Telegram, when a customer sent more than the invoice needs, the message shows how the money would be shared, oldest invoice first. **Yes, match** does all of it.

**What happens next:** Taskiem says, for example, "Matched in parts: INV-0009 ₦12,000, INV-0010 ₦5,000. ₦3,000 is the customer's credit, counted towards their next invoice." Each invoice gets its own receipt.

**To undo it:** open each invoice and use **Undo** under **Payments**. Each part is undone by itself. If you kept a rest as credit, the money you take out is added to that customer's credit. It does not go back to **To match**.

### Split a payment by hand across any invoices and orders

Use this when one payment is for different customers, or for an invoice and an order. You can use at most 20 parts.

**On the web**

1. Open **To match** and find the payment.
2. Press **Match to another invoice or order…**, then **Split by hand across several…**.
3. Tick each invoice or order the money is for.
4. For each one, type its amount in the box that opens, such as "Part for INV-0010".
5. Read the line below. It says how much is left to match afterwards.
6. If the rest was not for an invoice, tick **The rest is not for an invoice** and choose what it was.
7. Press **Match these parts**.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Another invoice or order**, then **Split by hand across several…**.
3. Tick each invoice or order and type its amount.
4. If the rest was not for an invoice, tick **The rest is not for an invoice** and choose what it was.
5. Tap **Match these parts**.

**In chat**

You cannot split a payment by hand in chat. Use **To match** on the web or the phone.

**What happens next:** each invoice or order takes its part. An invoice never takes more than it is owed, even if you type more. What is left stays in **To match**, unless you said what it was.

**To undo it:** open each invoice and use **Undo** under **Payments**, or open the order and use **Undo the match**. What you said about the rest is undone on the payment's own page, under **Money**, **Transactions**, **What it was**, **Undo**.

### Match a payment to a sale

If you record sales in your stock, a payment may show **May be this sale** (on the phone, **May be for** and the sale). Taskiem shows a sale of the same day and the same amount that is still waiting for its money.

Taskiem may also match a transfer or a card payment to a sale by itself, when the amount is the same and it came near the time of the sale. It never does that with money whose words name an invoice or an order.

**On the web**

1. Open **To match** and find the payment.
2. Read the sale: what was sold and the time.
3. Press **This is it**.

**On the phone**

1. Open **To match** and find the payment.
2. Read the sale, then tap **This is it**.

**In chat**

You cannot do this in chat. Use **To match** on the web or the phone.

**What happens next:** Taskiem says, for example, "₦13,000 matched to sale S-ZW3P8E. It has left To match." An invoice for the same money still shows as not paid.

**To undo it:** under Money, open **Transactions** (on the phone, tap the **Today** tab, then **Transactions**) and open the payment. Under **What it paid for**, choose **Undo** beside the sale. Confirm with **Undo** on the web, or **Undo the match** on the phone. The money goes back to **To match**, where you can match it to an invoice. The sale waits for its money again, and Taskiem does not put the same two together again by itself.

### Say that money was not for an invoice

Use this for your own money, a loan, money moved from another of your accounts, or a sale you made no invoice for.

**On the web**

1. Open **To match** and find the payment.
2. Press **Not for an invoice…**.
3. Under **What was this money?**, choose what it was. The choices are **Owner's money**, **A loan**, **From our own account**, **A sale with no invoice**, **Not ours: to send back** and **Other…**. You may also see **A payout of our sales**.
4. Add a note if you want. To mark only a part of the money, make **Amount (₦)** smaller.
5. An owner may also see **Always treat money from this payer as this**. Leave it unticked unless every payment from this person is the same kind. The page Money not for an invoice (`money/money-not-for-an-invoice`) explains it.
6. Press **Save**.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Not for an invoice**, choose what it was, and save it.

**In chat**

Tap **Not for an invoice** under the message about the payment, then choose what it was. This works in WhatsApp and Telegram. In the Taskiem chat on the web and the phone, the button shows only where your Taskiem works with WhatsApp or Telegram, which may not be on yet for every business.

**What happens next:** the money leaves **To match**. Taskiem says, for example, "₦100,000 marked as Owner's money. It has left To match. Undo it on the transaction's page." The customer is not told.

**To undo it:** open **Money**, then **Transactions**, open the payment, and press **Undo** under **What it was**. The money goes back to **To match**.

### Answer when Taskiem recognises the money

Sometimes the top of a payment says "Looks like your own money", "Looks like a loan" or "Looks like a payout of your sales", and why.

**On the web**

1. Open **To match** and find the payment.
2. Press **Yes** if that is what the money was. Press **No** if it was not.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Yes** or **No**.

**In chat**

You cannot answer this in chat.

**What happens next:** with **Yes**, the money is marked and leaves **To match**. With **No**, nothing is saved. The question goes away for now, the money stays, and the question may show again when you come back.

**To undo it:** after **Yes**, open the payment in **Money**, **Transactions**, and press **Undo** under **What it was**.

### Send back money that was not yours

Taskiem does not send the money. You send it from your bank, then tell Taskiem.

**On the web**

1. Open **To match** and find the payment. Press **Not for an invoice…**, choose **Not ours: to send back**, and press **Save**. The money moves down to **To send back**.
2. Send the money back from your bank.
3. Under **To send back**, press **Sent back…**.
4. Choose the money you sent out, if Taskiem found it. If not, choose **Sent from my bank** and add a note if you want.
5. Check it, then press **Save**. After this you cannot undo it.

**On the phone**

1. Open **To match** and find the payment. Tap **Not for an invoice** and choose **Not ours: to send back**.
2. Send the money back from your bank.
3. Under **To send back**, tap **Sent back**, say how, and save it. After this you cannot undo it.

**In chat**

You cannot do this in the Taskiem chat. In WhatsApp or Telegram you can mark the money as not yours with **Not for an invoice**. Say that you sent it back on the web or the phone.

**What happens next:** the money stays under **To send back** until you say it was sent. Then Taskiem says, for example, "₦3,333 marked as sent back."

**To undo it:** before you say it was sent back, use **Undo** under **To send back**. The money goes back to **To match**. After that it cannot be undone.

### Put a payment off for later

**On the web**

There is nothing to press on the **To match** page. A payment waits there until someone deals with it.

**On the phone**

There is nothing to tap on the **To match** page. A payment waits there until someone deals with it.

**In chat**

Tap **Later** on the card.

**What happens next:** the card says "Left for later. It waits in To match." The reminder that the payment is not matched goes away for 4 hours, for you only. Other people still see theirs.

**To undo it:** open **To match** and deal with the payment at any time.

### Undo a match

If the customer was sent a receipt, they are told it was voided. No money is sent back to anyone.

**On the web**

1. Open the invoice and go down to **Payments**.
2. Press **Undo** beside the payment.
3. Read the question, then press **Undo payment**. To stop, press **Keep it**.

**On the phone**

1. Open the invoice and scroll to **Payments**.
2. Tap **Undo** beside the payment.
3. Tap **Undo payment**. To stop, tap **Keep it**.

**In chat**

If the match was made from a card in your chat, find "Matched to" and the number, and tap **Undo**. It is undone at once, with no question. You can do this however long ago it was.

**What happens next:** the invoice asks for the money again. The payment stays on the invoice, marked as undone, with who undid it. The chat says "Match undone. The ₦90,000 is to match again." The money goes back to **To match**. If any of that payment was kept as the customer's credit, what you took out is added to their credit and does not go to **To match**. The same is true of money paid into the customer's own account number.

**To undo it:** match the money again.

### Use credit that is on the wrong customer

If you undo a split and the money stayed as a customer's credit, it is not in **To match**. You can still move it to another invoice.

**On the web**

1. Open your chat with Taskiem, press **Open tools**, and choose **Money**.
2. Find the payment and press it. It shows **Left to match**.
3. Press **Match to an invoice**, choose the right invoice, and press **Match it**.

**On the phone**

1. Open your chat with Taskiem, tap **Open tools**, and tap **Money**.
2. Find the payment and tap it.
3. Tap **Match to an invoice**, choose the right invoice, and tap **Match it**.

**In chat**

The steps above are in your chat with Taskiem. You cannot do it by typing.

**What happens next:** the money counts on the invoice you chose, and the first customer's credit goes down.

**To undo it:** open that invoice and use **Undo** under **Payments**.

### See a customer's money

**On the web**

1. Open any invoice of that customer that has been sent.
2. Go down to **The customer's money**.
3. Read **What they owe** (it shows only when they owe something), **Credit**, **Account numbers** and **Payers remembered**.

**On the phone**

1. Open an invoice of that customer that has been sent.
2. Scroll to **The customer's money**.

**In chat**

This part is not in chat. For what a customer owes, type `balance` and their name in your chat with Taskiem.

**What happens next:** looking changes nothing.

**To undo it:** there is nothing to undo.

### Give a customer an account number of their own

Money paid into this number is matched by itself. It pays that customer's oldest open invoice first, and what is over is kept as their credit.

Taskiem cannot remove or change the number afterwards, so check it well.

**On the web**

1. Open an invoice of that customer that has been sent, and go down to **The customer's money**.
2. Press **Give this customer an account number**.
3. If **Where from** shows, choose the payment company that will make the number, or **Enter one by hand**.
4. If a payment company makes it, type what it asks for. That may be the customer's BVN or NIN (11 digits), or the wallet the number pays into. Then press **Issue the account number**.
5. To enter one you already have from your payment company, fill in **Connection**, such as `paystack/main`, then **Account number** and **Reference**. **Bank** may be left empty. Press **Register this account**.

**On the phone**

1. Open an invoice of that customer that has been sent, and scroll to **The customer's money**.
2. Tap **Give this customer an account number**.
3. Choose **Where from** if it shows, and fill in the boxes.
4. Tap **Issue the account number** or **Register this account**.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Account number registered". The number shows under **Account numbers**. Taskiem does not send it to the customer. Give it to them yourself.

**To undo it:** you cannot. **Cancel** works only before you save.

### Forget a payer

When you match someone's payment to a customer, Taskiem remembers who paid, if it was told their name or account. The next time they pay, that customer comes first. Forget the payer if you matched it wrongly, or if they no longer pay for that customer.

Taskiem does not ask you first.

**On the web**

1. Open an invoice of that customer and go down to **The customer's money**.
2. Under **Payers remembered**, press **Forget this payer** beside the name.

**On the phone**

1. Open an invoice of that customer and scroll to **The customer's money**.
2. Under **Payers remembered**, tap **Forget this payer**.

**In chat**

You cannot do this in chat.

**What happens next:** the payer leaves the list. Payments already matched stay as they are. If a payment still waiting shows a wrong suggestion, press **Not this one** on it. The payer is not told.

**To undo it:** there is no button. If you match their money to that customer again, Taskiem remembers them again.

## Every setting

These are choices you make while matching. Whether Taskiem matches strong suggestions by itself is a setting on the **Invoice settings** page (`invoices/invoice-settings`).

### Keep the rest as the customer's credit, for their next invoice

- **What it does:** says what happens to money left over when you split a payment across one customer's invoices.
- **Choices:** ticked (the rest is the customer's credit) or not ticked (the rest waits in **To match**).
- **Starts as:** ticked.
- **When you change it:** it applies only to the payment you are splitting.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **To match**, **Split across the customer's invoices…** (on the phone, **Split it**). It shows only when some of the payment is left.

### The rest is not for an invoice

- **What it does:** lets you say what the left over money was when you split a payment by hand.
- **Choices:** not ticked, or ticked with one of the choices under "What was the rest?", such as **Owner's money** or **A sale with no invoice**.
- **Starts as:** not ticked. The rest waits in **To match**.
- **When you change it:** it applies only to the payment you are splitting.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **To match**, **Match to another invoice or order…**, **Split by hand across several…**. On the phone, start from **Another invoice or order**.

### Where from

- **What it does:** says who gives the customer's own account number.
- **Choices:** a payment company you have connected that can make account numbers, or **Enter one by hand**.
- **Starts as:** a payment company, if you have one that can make them. If not, there is no choice to make, and you enter the number by hand.
- **When you change it:** the boxes below it change. It affects only the number you are adding now.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** the invoice, **The customer's money**, **Give this customer an account number**.

## Messages it sends

**To people in your business who can match money**

- In their chat with Taskiem, when money comes in: "₦20,000 came in", with **No** and **Yes** and the invoice's number, or with **Later** and **Which is it for?** when it fits no invoice.
- When larger money is matched by itself: "Matched by itself to INV-0011." It starts at ₦50,000, and an owner can change the amount in the money settings.
- In their chat, while a payment waits: "A payment of ₦75,000 is not matched yet".
- In WhatsApp or Telegram, if linked: the amount, when it came in, and "Is this for" with the invoice number, with **Yes, match**, **No** and **Not for an invoice**.

**To a person who can only look at invoices**

- In their chat with Taskiem: "A payment of ₦75,000 is not matched yet", with **Later** only.

**To the customer**

- A receipt when their money is matched, if Taskiem can reach them.
- A message that the receipt was voided when a match is undone, if they were sent the receipt.
- Nothing when you turn a suggestion down, say what money was, give them an account number or forget a payer.

## If something goes wrong

### I can't see To match, or the buttons

- **You see payments but no buttons:** your role can only look. Ask an owner, an admin, a shift manager or an operator.
- **You see "Money and invoices is not turned on for your business.":** ask an owner to turn it on, on the web, in **Settings**, **What your business uses**.
- **There is no "This is it":** your role cannot change sales. An operator can match money to invoices but not to a sale.
- **There is no "Split across the customer's invoices…":** the customer has no other open invoice and did not pay too much, or Taskiem suggested no invoice. Use **Split by hand across several…**.

### The money is not in To match

- "Nothing to match" means every payment Taskiem knows of is dealt with.
- Taskiem may not know of the money yet. Upload your bank statement, or check that your payment company is connected.
- It may be matched already. Open **Money**, then **Transactions**, and open the payment. **What it paid for** shows the invoice, order or sale.
- It may have been counted for a sale. If you record sales in your stock, a transfer of the same amount as a sale that is waiting for its money, within 12 hours of that sale, is counted for the sale by itself. This can happen even when the transfer mentions an invoice. It cannot be moved to an invoice.
- It may be a customer's credit. Look under **The customer's money** on their invoice.

### Taskiem did not suggest the right invoice

- The amount is different from what is due, and the invoice number is not in the payment's **Reference**. Taskiem does not look for the number in the bank's description of the transfer.
- The money is dated before you sent the invoice. A line of a bank statement usually has a day but no time, so Taskiem reads it as the start of that day. If you sent the invoice and were paid on the same day, the line looks older than the invoice. Taskiem does not suggest a match, even when the amount and the invoice number are right. Match it yourself.
- The line "It could be for INV-0015 (it takes part payments)." is only a guess. It may name another customer's invoice. Check your bank for who paid before you match.
- You pressed **Not this one** before.
- The invoice is a draft, is void, or is already paid.

In all of these you can still choose an open invoice yourself, with **Match to another invoice or order…**.

### The invoice is not in the list

- It is a draft, void or paid. Only invoices sent and not fully paid are listed.
- It is a debt you only wrote down. In your chat with Taskiem, open the tools, then **Money**, the payment, and **Match to an invoice**.
- It is old. On the web, the list on **To match** looks only at your newest 50 invoices. Use the phone, or the card in your chat with Taskiem.
- "No other invoice or order is waiting for payment.": nothing else is open.
- "Nothing open to match" or "Nothing open like that": the search in chat found nothing. Try the invoice number, and remember that customers' names are hidden.

### The match was refused

- "Nothing is due on invoice INV-0012; it takes no more.": it was paid in the meantime. Press **Not this one** and choose another.
- "this payment is already counted towards invoice INV-0009", then "undo that first": the money is already used. Open that invoice and undo it there if it was wrong.
- "this suggestion was confirmed", "this suggestion was closed" or "this suggestion was rejected": someone, or Taskiem, dealt with the payment already. A card in chat can go on asking after that. Look at the payment in **Money**, **Transactions**.
- "this payment was answered already": the card is old. Open **To match**.
- "only money received and settled, with its amount, can be matched to an invoice or order": the money has not arrived yet, or it failed.
- "this money was paid in", another country's money, and "not naira": Taskiem matches naira only.
- "That sale was already paid or matched to other money, so it cannot be matched to this.": choose what the money was in another way.
- "Choose the invoice or order this payment is for.": you chose nothing in the list.

### WhatsApp or Telegram refused the answer

- "Already matched to INV-0009.", "Already turned down." or "This was already decided in the web app.": someone answered before you.
- "This button was sent to someone else.": each person has to use their own message.
- "You cannot match payments in" and the name of your business: your role cannot match money. Ask an owner, an admin, a shift manager or an operator.
- "Not matched:" and a reason: read the reason, then match the payment on the web or the phone.
- "Turned down. The payment is left for you to match in the web app": Taskiem has no other suggestion. Open **To match**.

### The split was refused

- "Type each amount as naira, like 20,000.": an amount has letters or other signs in it.
- "Give at least one invoice an amount.": every box is empty.
- "Tick the invoices or orders this payment is for.": nothing is ticked.
- "Give INV-0010 its part as naira, like 20,000.": you ticked it but typed no amount.
- "The parts add up to ₦30,000, more than the ₦20,000 received." Or "more than the ₦20,000 left of this payment.": make the parts smaller.
- "Choose what the money was.": you ticked **The rest is not for an invoice** but did not say what it was.
- "Nothing is left after these parts, so there is no rest to explain.": remove that tick.
- "the rest can be left as credit only when every part is for one customer's invoices": remove the tick on credit, or split only between one customer's invoices.
- "a payment is matched in 1 to 20 parts": use fewer invoices.

### "Held for you"

Something did not agree, so Taskiem counted nothing. For example, "paid into a customer's account number, but with another account's reference". Check with the customer or your payment company, then match it yourself.

### The account number was refused

- "Name the connection the account is on, like paystack/main.": type the connection the way the **Money** pages name it, in small letters.
- "The account number has 4 to 40 letters and digits.": check the number.
- "The account's reference is required": ask your payment company for the reference of that account number.
- "That account is already another customer's.": the number belongs to someone else in your records.
- "That account is registered with another account number or reference.": the number or the reference was saved before with something different. Check both.
- "None of your connections can issue account numbers": you can only enter one you already have.
- "needs the customer's BVN or NIN (11 digits)": type one of the two. The form says it is sent to the payment company and never kept.

### Money could not be marked, sent back or undone

- "This money is a customer's credit, kept for their next invoice, so it cannot be marked as not for an invoice."
- "Nothing is left of this payment to explain": all of it already counts for something.
- "That is more than is left of this payment. Make the amount smaller and try again."
- "This was already marked as sent back.": someone did it before you.
- "This money was already sent back, so it cannot be undone."

### In a school

- **In a school**, "Not matched yet: this money was entered by hand" and "at or above the school's cash threshold": a large payment that a person typed in or uploaded waits for a second person to approve it, under **Schools**, **Approvals**. Earlier money entered by hand for the same student counts towards that limit. Nothing is counted until then. In chat the card says "Sent for a second person to approve."
- **In a school**, "a match of this payment already waits for a second person's approval": ask the second person to decide.

## What it does not do

- It does not move money. Matching only says what the money was for.
- It does not match money Taskiem has not heard of.
- You cannot match money by typing to Taskiem. Use the buttons.
- It does not match money that is not in naira.
- It does not remember payers from an uploaded bank statement, because the statement does not tell Taskiem who paid. It remembers payers from a payment company that gives the payer's name or account.
- It does not send a customer their account number.
- An account number you gave a customer cannot be removed or changed here.
- A match to a sale cannot be undone.

**In a school**

- When brothers and sisters share credit, one payment can be split across their invoices too. A sibling's invoice is marked "a sibling's".
- **Families say they paid** shows on this page as well. It has its own help page.

## Questions people ask

**The money came in, so why is the invoice not paid?** Taskiem was not sure which invoice it was for. Open **To match** and match it.

**Will Taskiem match money by itself?** Yes, when the payment carries the reference or account number Taskiem gave for that invoice or customer. It can also match strong suggestions by itself, if that is turned on in the invoice settings.

**Can one transfer pay two customers' invoices?** Yes. Use **Split by hand across several…**.

**The customer paid a bit less. Can I still match it?** Yes. The invoice becomes part-paid and still asks for the rest.

**The customer paid too much. Where is the rest?** If you matched it with one press, the rest is in **To match**. If you split it and kept the tick, it is the customer's credit.

**Can I give the customer's credit back?** Taskiem does not send it back. If you return the money, do it from your bank.

**Does the customer know when I match their payment?** They may be sent a receipt, if Taskiem can reach them.

**Can my cashier match payments?** No. A cashier can only look.

**What if two of us answer the same payment in chat?** The first answer counts. The other person's card changes to say what happened.

**Is money under Not explained yet lost or stolen?** No. Taskiem only does not know what it was for.

**Can I match money to an invoice I have not sent?** No. Send it first.

## Related

- Debtors (who owes you) (`invoices/who-owes-you`): recording a payment by hand, and what each customer owes.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): the invoice's page and its payments.
- When they say they paid (`invoices/they-say-they-paid`): when a customer tells you they sent a transfer.
- How customers pay an invoice (`invoices/how-customers-pay`): the account number and reference a customer gets.
- Invoice settings (`invoices/invoice-settings`): let Taskiem match strong suggestions by itself.
- Money not for an invoice (`money/money-not-for-an-invoice`): your own money, loans and money counted twice, in full.
- Add a bank statement (`money/add-a-bank-statement`): how to upload one.
- Match money to orders (`money/match-money-to-orders`): when the money is for an order.
- One order (`orders/one-order`): undo a match on an order.
- Families say they paid (`schools/families-say-they-paid`): for schools.
