---
id: money/paid-to-your-bank
title: Paid to your bank
area: money
also_called: [payouts, settlement, settlements, Paystack payout, Flutterwave settlement, Moniepoint settlement, OPay terminal, POS terminal sales, my payout has not come, payout is late, I did not get my money, money not paid out, POS money did not enter, T+1]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [a payment company or its POS terminals connected]
on: [web, phone]
sources: [web/src/pages/MoneyPayouts.tsx, web/src/pages/MoneyTerminals.tsx, web/src/pages/Money.tsx, web/src/lib/payouts.ts, web/src/lib/terminals.ts, web/src/lib/money.ts, mobile/lib/chat/payouts_page.dart, mobile/lib/chat/terminals_page.dart, mobile/lib/chat/money_page.dart, api/money_payouts.go, api/money_terminal_days.go, api/money_settlements.go, api/chat_leaks.go, api/invoices.go, engine/settlements/settlements.go, engine/settlements/list.go, engine/settlements/terminals.go, engine/settlements/days.go, engine/leaks/leaks.go, engine/access/access.go]
verified: 498722b4b
---

# Paid to your bank

## What it is

When a customer pays through a payment company such as Paystack, the company holds the money first. Later it sends many customers' payments to your bank together, less its charges. That is a payout. This page shows each payout, the sales in it, and what the company still holds for you. If a payout did not reach your bank, you can say so, and Taskiem writes the message to send the company.

It also shows sales on your OPay and Moniepoint POS terminals, day by day. Those do not wait for a payout. Each sale goes straight into your account with the company.

What you see is what the company says. Taskiem cannot see your bank account.

## When to use it

- You want to know when Paystack money will reach your bank, or if it was sent.
- The amount in your bank is smaller than your sales, and you want to know why.
- A payout is late, or did not come.
- A sale on your POS terminal did not enter your account.

## Words you will see

- **Payout**: money a payment company sends you for many sales at once.
- **Not paid out yet**: customers paid this, but it is in no payout so far.
- **Before charges**: the company has not taken its charges off this figure yet, or did not tell Taskiem what they are.
- **Payout number**: the company's own number for the payout. Give it to them when you ask.
- **Paid in**: the company says the sale reached your account with it.

How a payout stands:

| It says | It means |
| --- | --- |
| **On its way** | It is planned for the day shown. |
| **Paid** | The company says it sent it. |
| **Late** | A whole working day has passed since the day it was due, and the company does not say it is paid. |
| **Failed** | The company says it could not send it. |
| **Sent again** | It failed, and the money is in a later payout. |
| **You didn't get it** | Somebody in your business said it did not arrive. |
| **Not known yet** | The company does not say if it is paid. |

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Paid to your bank** at the top.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Go to** and tap **Payouts**.
- **Chat:** you cannot see payouts in chat.

## Who can use it

**To see it:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer.

**To say that money did not arrive, or that it has:** an owner, an admin, a shift manager and an operator. Others see the page without **I didn't get this**.

**To connect a payment company:** an owner or an admin, on the web.

The page needs Paystack, Flutterwave, Moniepoint or OPay to be connected. Taking card and transfer payments through a payment company may not be on yet for every business. Money in your Taskiem wallet is not here. You send that to your bank yourself: Withdraw to your bank (`money/withdraw`).

## How to

### See what was paid to you

**On the web**

1. In the menu, under Money, choose **Money**, then **Paid to your bank**.
2. Under **Not paid out yet**, see what each company still holds.
3. Under **Payouts**, see each payout, its day and how it stands. **Show older** shows more.
4. Press a payout to open it. It opens beside the list, or on its own page on a smaller screen. You see what **Customers paid**, the company's charges, what else was taken off such as refunds, and the **Payout number**.
5. Under **Sales in it**, press a sale to open its transaction.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Payouts**.
2. **Not paid out yet** is at the top. The payouts are under it.
3. Tap a payout to open it, and tap a sale in it to open its transaction.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** nothing changes. Taskiem asks the companies again about every three hours, and **Last checked** says when.

For example, customers paid ₦100,000. Paystack took ₦1,500 and a refund of ₦300. The payout is ₦98,200, and that is what your bank should show.

**To undo it:** nothing to undo.

### Say a payout did not arrive

Look in your bank app first, for the exact amount of the payout, around the day it shows.

**On the web**

1. Open the payout. It must say **Paid**.
2. Press **I didn't get this**.
3. Press **It did not arrive**.
4. Under **Ask** and the company's name, press **Copy message**.
5. Send the message to the company, in its app, by email or on its website.

**On the phone**

1. Open the payout and tap **I didn't get this**.
2. Tap **It did not arrive**.
3. Tap **Copy message**, and send it to the company.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the payout says **You didn't get it**. Within about 15 minutes it is under **Leaks** as "Payout you did not get", and stays there until you say it arrived. Taskiem does not write to the company. You send the message. It asks for the bank's session ID, which your bank can use to find the transfer.

No customer is told. The customers' payments stay counted, because they did pay.

**To undo it:** open the payout and press **It has arrived**.

### Say it has arrived after all

This is only for a payout or a sale where somebody pressed **I didn't get this**. A payout that says **Late** changes to **Paid** by itself when the company says so.

**On the web**

1. Open the payout, or the sale on a terminal.
2. Press **It has arrived**.

**On the phone**

1. Open the payout, or the sale on a terminal.
2. Tap **It has arrived**, under **Copy message**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** Taskiem says "Taken back", and the leak closes by itself.

**To undo it:** press **I didn't get this** again.

### Ask about a payout that is late or failed

You do not need to say anything first. The message is ready.

**On the web**

1. Open the payout that says **Late** or **Failed**.
2. Press **Copy message**, and send it to the company.

**On the phone**

1. Open the payout that says **Late** or **Failed**.
2. Tap **Copy message**, and send it to the company.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** it is also under **Leaks** as "Payout not on time". When the company says it is paid, the payout changes to **Paid** and the leak closes by itself.

**To undo it:** nothing to undo.

A sale can also be left out: it is in no payout, though later sales are. It goes under **Leaks** as "Sale left out of your payouts". Ask the company about it, with its reference.

### Check a day of sales on your POS terminals

**On the web**

1. On **Paid to your bank**, go down to **Into your OPay account**, or the company you use.
2. Press a day. You see **Sales**, **Cash you gave out**, the company's charges, and each sale.
3. Press a sale to see its time, terminal and reference. **See it in Transactions** opens its transaction.

**On the phone**

1. On **Paid to your bank**, go down to **OPay terminals**, or the company you use.
2. Tap a day, then tap a sale. **See the transaction** opens its transaction.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** compare the total with your OPay or Moniepoint app. A sale the company has not finished says **Not finished** and is not in the total. OPay tells Taskiem its charges. Moniepoint does not, so its days say **Before charges** and a little less will have reached you.

**Cash you gave out** is money customers took in cash at your terminal. The company pays you back for it. It is in the total here, but it is not a sale.

**To undo it:** nothing to undo.

### Say a sale on a terminal did not reach you

Look in your OPay or Moniepoint app first, for the amount and the time the sale shows.

**On the web**

1. Open the day, then the sale.
2. Press **I didn't get this**, then **It did not arrive**.
3. Press **Copy message**, and send it to the company.

**On the phone**

1. Open the day, then the sale.
2. Tap **I didn't get this**, then **It did not arrive**.
3. Tap **Copy message**, and send it to the company.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the sale says **You didn't get it**, and its day says how many you didn't get. It goes under **Leaks** as "Sale you did not get". The day's total does not go down.

**To undo it:** open the sale and press **It has arrived**.

## Every setting

This page has no settings. The bank account a payment company pays into is chosen with that company, not in Taskiem. To give a terminal a name such as Counter 1, see Money (`money/money`).

## Messages it sends

- **To your staff:** when a payout or a sale goes under Leaks, everyone who can see the business's money also gets a card in their chat with Taskiem, cashiers too. At most three cards come at once, and one more that says how many others there are.
- **To the payment company:** nothing. You send the message yourself.
- **To customers:** nothing.

## If something goes wrong

### The payout is smaller than my sales

Open it. The company took its charges off, and maybe refunds. If you think the charge is too high, tell Taskiem the fee you agreed, under Fees (`money/fees`). It then finds each payment that was charged more.

### Sales are missing from a payout

| What it says | What it means |
| --- | --- |
| "1 payment in it is not in your records." | The company paid you for a sale Taskiem was never told about. |
| "has not given the sales in this payout. Taskiem keeps asking." | The amount is right, but the list has not come. |
| "This payout has more sales than Taskiem can read at once, so some are not listed here." | It is a very big payout. Look in the company's own app for the rest. |
| "Taskiem does not have every sale in one of Paystack's payouts." | A sale that may be in that payout is left out of **Not paid out yet**. |

### The page may be old

| What it says | What to do |
| --- | --- |
| "has not answered lately, so what is here may be old." | On the web, press **Check the connection** beside those words. It opens **Connections**, where an owner or an admin can check it. |
| "is not connected now, so what it still holds and any newer payouts are not shown." | An owner or an admin presses **Connect it again**, on the web. |
| "did not give Taskiem all the sales of" a terminal "lately" | A sale may be missing. Look in the company's app. |

### I cannot find I didn't get this

- Your role may only look. Ask an owner.
- The payout does not say **Paid** yet. Copy its message instead if it is **Late** or **Failed**.
- It went to your balance with the company, not your bank. It says so, such as "to your Flutterwave balance". Look for it there.

### It was refused

| What it says | What to do |
| --- | --- |
| "The payment company does not say it paid this to your bank." | It changed since you opened it. Open it again. |
| "The company does not say this sale is finished yet." | Wait, or send the company the message on the sale's page. |

### The page is empty

- "Connect Paystack, Flutterwave, Moniepoint or OPay, and what each one paid you shows here": no company is connected.
- "No payouts yet. Each one shows here when it is made.": the company has made none that Taskiem knows of. The first time, Taskiem looks back 60 days at Paystack and Flutterwave.

## What it does not do

- It does not see your bank account, so **Paid** means only that the company says it paid.
- It does not make a company pay sooner.
- It does not send your message to the company.
- It does not show money customers send straight to your own bank account.
- It does not count payouts as new money. The sales were counted when the customers paid.
- It does not change which bank account a company pays into.

## Questions people ask

**When will Paystack pay me?** The payout shows its day, with **On its way**. Paystack decides the day. Taskiem cannot make it faster.

**It says Paid, but my bank shows nothing. What now?** Banks can take some hours. If it is still not there, press **I didn't get this** and send the message to the company.

**Do I need to upload my bank statement for this?** No.

**Does a payout count as income again?** No. Taskiem counts the sale when the customer pays. If a payout also shows on a bank statement you uploaded, see Money that is not for an invoice (`money/money-not-for-an-invoice`).

**My terminal is from another bank. Will it show?** Only OPay and Moniepoint terminals show here.

**Why is my Taskiem wallet not here?** This page is for money other companies send you. See your wallet under **Wallet**.

**Is the message sent for me when I press Copy message?** No. It is only copied. Paste it where you talk to the company.

## Related

- Money (`money/money`): the day's figures, and naming a terminal.
- Fees (`money/fees`): checking that a company charges what you agreed.
- Leaks (`money/leaks`): money that did not arrive, until it is found.
- Transactions (`money/transactions`): every payment one by one.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): a payout that shows on your bank statement.
- Connect each service (`building/connect-each-service`): connecting Paystack, Flutterwave, Moniepoint or OPay.
