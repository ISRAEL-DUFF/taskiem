---
id: invoices/how-customers-pay
title: How customers pay an invoice
area: invoices
also_called: [pay an invoice, pay a bill, invoice link, payment page, pay by transfer, pay by card, account number for an invoice, new account number, pay part of an invoice, pay what I owe, customer payment page]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money, a payment company or a bank account to pay into]
on: [web, phone, chat]
sources: [engine/publicweb/invoice.go, engine/publicweb/invoicepay.go, engine/publicweb/customer.go, engine/publicweb/templates/shared/base.html, engine/publicweb/templates/clean/invoice.html, engine/invoicing/accounts.go, engine/invoicing/customerlink.go, engine/invoicing/invoicing.go, engine/invoicing/chat.go, engine/invoicing/receipts.go, engine/whatsapp/templates.go, engine/access/access.go, engine/lang/messages/en.json, api/invoice_chat.go, api/invoice_bank.go, api/customer_invoice_transfer.go, api/pay_unavailable.go, api/receipts.go, web/src/pages/PayByTransfer.tsx, web/src/pages/WalletPay.tsx, web/src/pages/Invoices.tsx, web/src/lib/paybytransfer.ts, web/src/lib/invoicebank.ts, web/src/App.tsx, mobile/lib/chat/pay_transfer.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/door.dart, mobile/lib/chat/cards.dart, mobile/lib/chat/invoices_page.dart]
verified: bdc756d52
---

# How customers pay an invoice

## What it is

Every invoice you send has its own page on the internet. The customer opens it from the link in your text message or email. It shows what the invoice is for and how much is due, and gives the ways to pay. The customer does not need Taskiem or a password.

This page is for both sides. If you are a business, it tells you what your customer sees. If you are a customer, it tells you how to pay.

## When to use it

- You sent an invoice, and the customer asks how to pay it.
- You received an invoice link from a business and want to pay.
- The account number on the page has expired.
- You want to pay part now and the rest later.
- A page says online payment is not set up.
- You owe a business for several invoices and want to pay them together.

## Words you will see

- **Awaiting payment**: nothing has been paid yet.
- **Part-paid**: some has been paid. **Still due** says how much is left.
- **Overdue**: the due date has passed.
- **Paid**: it is paid in full. The page takes no more money.
- **Void**: the business cancelled the invoice. Do not pay it.
- **Account number for this invoice**: a bank account number made for one payment only. It stops working after a while.
- **Your own account number**: a number the business gave one customer to keep. Money paid into it is counted to that customer's invoices.
- **Payments connection**: the business's account with a payment company, such as Paystack, Flutterwave or OPay.
- **What you owe**: a page that puts all of one customer's unpaid invoices and debts together.

## Where to find it

- **Web:** the link in the invoice's text message or email. It opens in any browser. A customer who uses Taskiem also sees the invoice's card in their chat with the business, if the business sent it there.
- **Phone:** the same link opens in the phone's browser. In the Taskiem app, open the chat with the business and find the invoice's card.
- **Chat:** in WhatsApp or Telegram, the invoice's message has the buttons **Pay by transfer** and **Open invoice**.

## Who can use it

**Customers:** anyone who has the link can open the page and pay. The page does not show the customer's name, phone number or email. A card in the Taskiem app can be paid only by the customer the invoice is for.

**The business:** an owner, an admin, a shift manager and an operator send invoices, and are told when a customer could not pay online. A cashier, an auditor and a viewer can look at invoices.

To take transfers to an account number made for the invoice, or cards, the business needs a payment company connected under **Connections**, or a Taskiem wallet that takes its invoices. An owner or an admin connects one. Without either, the page can show the business's own bank account, which an owner adds in Invoice settings.

Paying by card or transfer through a payment company, paying from a Taskiem wallet, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### If you are a business: see what your customer sees

**On the web**

1. In the menu, under Money, choose **Invoices** and open the invoice.
2. The link beside **Its page** shows only just after you send. Press it to open the page. If you did not keep it, open the text message or email the customer got, or press **Send again**, which sends the customer another message.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Invoices**, and open the invoice.
2. Just after you send, tap **Open its page**.

**In chat**

The chat with Taskiem does not give the link.

**What happens next:** the page opens in your browser as the customer sees it. Looking does not change anything. Do not press the payment buttons unless you mean to: each one asks for a new account number or card page.

**To undo it:** there is nothing to undo.

### If you are a business: act when a customer could not pay online

You get a notification: "A customer could not pay online". It names the invoice, and whether they tried **bank transfer** or **card**. The customer was asked to pay you directly.

**On the web**

1. Tell the customer how to pay you now, for example by a transfer to your bank account.
2. Connect a payment company on the **Connections** page. Pressing the notification opens it. An owner or an admin can do this.
3. Or let customers pay into your own bank account: an owner opens **Invoices**, then **Settings**, then **Your bank account** under **Getting paid**.

**On the phone**

1. Tell the customer how to pay you now.
2. An owner can add your bank account: **Today** tab, **Money in today**, **Invoices**, then the gear at the top.
3. To connect a payment company, use the web.

**In chat**

You get the same notice in WhatsApp or Telegram if you linked yours. You cannot fix it from chat.

**What happens next:** the customer can try again on the same page. You are told once for each invoice and each way of paying, not each time they try.

**To undo it:** there is nothing to undo.

### If you are a customer: pay by bank transfer

The account number is for one payment and stops working after a while, usually an hour. Send the exact amount before then.

**On the web**

1. Open the link in the message from the business.
2. Check the business's name, the items and **Still due**.
3. Press **Pay by bank transfer**. The page says "Getting your account number…" for a few seconds.
4. Read the account number, the bank, the name, the amount, and the time after **Valid until**.
5. Open your bank app and send exactly that amount to that number.
6. Go back to the page. It updates by itself when your payment arrives.

If you use Taskiem's website, you can also open your chat with the business, press **Pay** on the invoice's card, then **Pay by transfer**.

**On the phone**

1. If the message has a link, open it and do the same as on the web.
2. In the Taskiem app, open your chat with the business and find the invoice's card.
3. Tap **Pay by transfer**. It shows how much to send, the bank, the account number and the account name, each with **Copy**.
4. Send exactly that amount from your bank app before the time shown runs out.
5. The card says **Paid** when the money lands. If you see **I need longer**, tap it for a number that lasts longer.

**In chat**

1. In WhatsApp or Telegram, tap **Pay by transfer** under the invoice's message.
2. Wait a few seconds. A message gives you the account number, the bank, the account name, the amount and the time it is valid until.
3. Send exactly that amount from your bank app.

**What happens next:** the invoice becomes **Paid**, or **Part-paid** if you paid part. You get a receipt.

**To undo it:** a bank transfer cannot be called back from the page. If you paid by mistake, talk to the business.

### If you are a customer: get a new account number

Do this when the number has expired. Do not send money to an expired number.

**On the web**

1. Open the invoice's page. It says "The last account number has expired. If you already paid into it, your payment will still show here." If you did pay before it expired, wait. Do not pay again.
2. If you have not paid, press **Get a new account number**.

**On the phone**

1. If you use the link, press **Get a new account number** on the invoice's page.
2. If you use the Taskiem app, the card says the number has expired. Tap **Get a new number**.

**In chat**

In WhatsApp or Telegram, tap **New account number** under the last message.

**What happens next:** you get a new number with a new time. If the last number is still open for the same amount, you see that same number again.

**To undo it:** there is nothing to undo. A number you do not use just expires.

### If you are a customer: pay by card

**On the web**

1. Open the invoice's link.
2. Press **Pay by card**. The page says "Getting your payment page…".
3. Press **Continue to card payment**. The payment company's own page opens.
4. Pay there. Never type your card PIN or a password on the invoice's page itself.

**On the phone**

Open the invoice's link in your phone's browser and do the same.

**In chat**

There is no card button in WhatsApp or Telegram. Tap **Open invoice** to get the link, then pay by card on the page.

**What happens next:** the invoice's page says **Paid** once the payment company confirms it.

**To undo it:** ask the business to refund you.

### If you are a customer: pay part of an invoice

You can do this only when the business allows it for that invoice. If you see no box for the amount, the invoice is paid in full.

**On the web**

1. Open the invoice's link.
2. Under **Amount to pay (₦, optional)**, type how much you want to pay now. It must be at least ₦1,000, or everything that is left when less than ₦1,000 is left. Leave it empty to pay all of it.
3. Press **Pay by bank transfer** or **Pay by card**.

**On the phone**

Open the invoice's link in your phone's browser and do the same. The card in the Taskiem app always asks for all that is left.

**In chat**

The buttons in WhatsApp and Telegram always ask for all that is left. Tap **Open invoice** to pay part.

**What happens next:** the page says **Part-paid** and shows what is **Still due**. Use the same link to pay the rest.

**To undo it:** ask the business to refund you.

### If you are a customer: pay into the business's own bank account

You see this when the business has no payment company to take the money. The page shows its bank account instead of the buttons. The business has to see your money and count it, so it does not say **Paid** at once.

**On the web**

1. Open the invoice's link. Under **Pay by bank transfer** you see the bank, the account name, the account number and the amount.
2. Send the amount from your bank app.
3. Put the invoice's number, such as INV-0016, in the transfer's description.

**On the phone**

1. Open the invoice's link in your phone's browser and do the same as on the web.
2. Or, in the Taskiem app, tap **Pay by transfer** on the invoice's card. The bank account shows under it.

**In chat**

The buttons in WhatsApp and Telegram do not show this account. Tap **Open invoice** and use the page.

**What happens next:** the business checks its bank account and counts your payment. Then the invoice says **Paid**. In the Taskiem app or on its website you can also tell them you paid, with **I paid another way**.

**To undo it:** a bank transfer cannot be called back from here. Talk to the business.

### If you are a customer: pay everything you owe a business at once

The business sends this link in a reminder or with your balance. The page is called "What you owe" and the business's name.

**On the web**

1. Open the link. You see each unpaid invoice, what is left on it, and the total.
2. To pay part, type how much under **Amount to pay (₦, optional)**: at least ₦1,000, or everything when you owe less. Leave it empty to pay all.
3. Press **Pay by bank transfer** or **Pay by card**.

**On the phone**

Open the link in your phone's browser and do the same.

**In chat**

In WhatsApp or Telegram, open the link in the business's message. In WhatsApp it may be a button, **Pay now**.

**What happens next:** the money is counted to your invoices, the oldest first.

**To undo it:** ask the business to refund you.

### If you are a customer: pay from your Taskiem wallet

This works only in the Taskiem app and on Taskiem's website, for someone whose wallet is open.

**On the web**

1. Open your chat with the business and find the invoice's card.
2. Press **Pay from my wallet**.
3. Check who you are paying and how much, then confirm with your PIN or your passkey.

**On the phone**

1. Open your chat with the business and find the invoice's card.
2. Tap **Pay from my wallet**.
3. Check who you are paying and how much, then confirm.

**In chat**

You cannot pay from your Taskiem wallet in WhatsApp or Telegram.

**What happens next:** the card says "Paying" and the amount until it lands, then **Paid**.

**To undo it:** ask the business to refund you.

### If you are a customer with your own business: link it

Linking sends that business's invoices straight to your own business's bills on Taskiem.

**On the web**

1. At the bottom of the invoice's page, find "Is your business on Taskiem too?" and press **Link with** and the business's name.
2. Sign in to your business on Taskiem.
3. Press **Request link**.

**On the phone**

Open the invoice's page in your phone's browser and do the same.

**In chat**

There is no step for this in WhatsApp or Telegram here. Use the invoice's page.

**What happens next:** the other business is asked. Nothing is shared until they accept.

**To undo it:** the link does not start until they accept.

## Every setting

There is nothing to set on the invoice's page. These choices are made somewhere else:

- **The customer may pay part of it**, **Who pays the transfer fee** and **Payments connection** are chosen when you make the invoice, under **More payment options**.
- The usual choices for new invoices, and **Your bank account**, are in Invoice settings.

## Messages it sends

**To the customer**

- In WhatsApp or Telegram, after **Pay by transfer**: the account number, bank, account name, amount and "Valid until" with the time.
- A receipt after each payment is counted. It goes to their chat with you in the Taskiem app, or to WhatsApp or Telegram if they asked for your updates there. If they use none of these, it goes by text message and email.
- A linked business gets its receipt in your chat with it.
- If you change or cancel an invoice you sent, a message says so: the new total and what is left, or that they need not pay it.

**To the business**

- "A customer could not pay online", in the bell and in the chats you linked, to people who can manage invoices.
- A line in the chat with Taskiem when a payment is counted, such as "Received ₦25,000", with the receipt's number.

## If something goes wrong

### I can't see a way to pay

- "Paid in full. Thank you.": there is nothing left to pay.
- "This invoice was cancelled.": the business voided it. Do not pay it. Ask the business if you think it is wrong.
- "Ask" the business "how to pay.": this Taskiem takes no payments on the page. Ask the business.
- The page shows a bank account and no buttons: the business takes the money into its own bank account. Pay into that account.

### The page does not open the invoice

- "This invoice was not found.": the link is wrong or cut short. Open the whole link from the message. If it still fails, ask the business to send the invoice again.
- "There is nothing to pay on this page.": you owe nothing on that page now, or the link is wrong.

### No account number or card page came

| What it says | What to do |
| --- | --- |
| "Online payment is not set up for this invoice yet. Please pay" the business "directly, or try again later." | The business has no payment company that can do this. Pay them another way. They have been told. |
| "We could not get an account number just now. Please try again in a few minutes." | The payment company did not answer. Try again in a few minutes. |
| "Card payment is not available for this invoice just now." | Pay by bank transfer, or try again later. |
| "Too many account numbers were asked for this invoice. Please try again in an hour, or contact" the business. | At most 5 new ones are given in an hour, and 20 in all for one invoice. Wait an hour. After 20, contact the business. |
| "Too many requests from this connection. Please wait a few minutes and try again." | Wait, then open the link again. |
| "They can't give an account number just now: pay on the invoice's page." (Taskiem app) | Open the invoice's page. If it cannot take payment either, ask the business how to pay. |
| "Their bank did not give a number just now. Try again, or pay on the invoice's page." (Taskiem app) | Try again, or use the page. |
| "You asked for numbers very fast. Wait a moment, or pay on the invoice's page." (Taskiem app) | Wait a moment. |
| "Too many numbers asked for this invoice. Try again in an hour, or pay on the invoice's page." (Taskiem app) | Wait an hour. |
| "Nothing is left to pay on this invoice." (Taskiem app) | It is paid. Do not pay again. |

### The amount was refused

- "Type the amount in naira, such as 5000 or 5,000.50.": use figures only.
- "That amount cannot be paid on this invoice. Go back and check it.": it is less than ₦1,000, or more than what is due. Go back and change it.

### I paid but the page still says it is due

- Wait a few minutes. A transfer can be slow. The page checks for you.
- If the number expired while your transfer was on its way, what happens depends on the payment company. Some still count it, and some send it back to you. The page says which under the account number.
- If you sent a different amount, the payment company may send it back. The page says so under the account number.
- If you paid into the business's own bank account, the business has to count it. Send them your receipt.
- If money left your account and nothing shows after a day, contact the business with your transfer receipt.

### I paid twice, or paid too much

The extra is kept by the business as your credit. It is counted towards the next invoice they send you. To have it back instead, ask the business.

### A WhatsApp or Telegram button does nothing

- "This button no longer works.": the button is old, or was sent to someone else. Use the link in your text message or email.
- "Invoice" and its number "is paid. Thank you!": there is nothing left to pay.
- "Invoice" and its number "can no longer be paid.": it was cancelled. Ask the business.
- "Your account number for invoice" and its number "is on its way.": wait a minute, then tap **New account number**.
- "No account number could be got for invoice" and its number "just now.": try again shortly, or use the page's link in the message.
- "Too many account numbers were given for invoice" and its number "in the last hour.": use the last one, or try later.

### If you are a business: the customer paid but the invoice is not paid

- They paid into your own bank account, or in cash. It does not count by itself. Match the money to the invoice, or confirm it if they told you in the app.
- They sent a different amount or sent it late. The payment company may have sent it back.

## What it does not do

- It does not show the customer's name, phone number or email.
- The invoice's page has no button to say "I have paid". Only the card in the Taskiem phone app has one.
- It does not refund money.
- It does not take part of an invoice unless the business allows it.
- It does not take less than ₦1,000 as a part payment, unless less than that is left.
- WhatsApp and Telegram buttons do not take cards or part payments.
- It does not know by itself about cash, or about money sent to the business's own bank account.
- It takes naira only.

## Questions people ask

**Must my customer join Taskiem to pay?** No. The link opens in any browser.

**How long does the account number last?** Usually an hour. The page shows the exact time in Lagos time.

**Can I use the same account number again next month?** No, not one made for one invoice. Ask for a new one on the new invoice. A number the business gave you to keep is different: that one stays yours.

**Can I send the money in two transfers?** Not to one account number. If the business allows part payments, type the first amount, pay, then come back and pay the rest.

**How will the business know I paid?** A payment to the account number made for the invoice, or by card, is counted by itself. A payment to the business's own bank account is not.

**Will I get a receipt?** Yes, after the payment is counted.

**Is it safe to type my card PIN on the invoice's page?** No. Never enter a password or card PIN there. Card payment happens on the payment company's own page.

**Can someone else pay for me?** Yes. Send them the link.

## Related

- Sending an invoice (`invoices/send-an-invoice`): making the invoice and sending the link.
- Invoice settings (`invoices/invoice-settings`): part payments, fees and your bank account.
- When they say they paid (`invoices/they-say-they-paid`): telling a business you paid another way, and answering it.
- Match money to invoices (`invoices/match-money-to-invoices`): counting money that came into your bank account.
- Debtors (who owes you) (`invoices/who-owes-you`): sending a customer their balance and reminders.
- Chatting with customers (`orders/chatting-with-customers`): sending the invoice as a card.
