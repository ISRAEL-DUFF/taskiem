---
id: money/leaks
title: Leaks
area: money
also_called: [money leaks, losing money, missing money, money lost, recovered, written off, not a leak, close a leak, assign a leak, leak card, overcharged fee, recorded twice, paid twice, overdue leak, stock missing, reopen a leak]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/Money.tsx, web/src/pages/ChatLeakCard.tsx, web/src/pages/StockCounts.tsx, web/src/pages/Dispatch.tsx, web/src/lib/money.ts, web/src/lib/chatleak.ts, mobile/lib/chat/money_page.dart, mobile/lib/chat/leak_card.dart, mobile/lib/chat/stock_page.dart, mobile/lib/chat/storefront_orders_page.dart, api/money.go, api/chat_leaks.go, api/invoices.go, engine/leaks/leaks.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Leaks

## What it is

A leak is money your business may be losing. **Leaks** is the list of them. Taskiem looks for leaks by itself every 15 minutes and writes down what it finds, how much it may cost you, and why.

Taskiem only points. It does not get the money back, and it does not write to anyone about it. You look into each leak, then close it and say how it ended.

## When to use it

- A card in your chat with Taskiem says it found a leak.
- An invoice is past its day and still not paid.
- A payment company took more than the fee you agreed.
- A stock count found fewer things than you should have.
- You want one person to follow up something that went missing.
- You got money back and want to write down how much.

## Words you will see

- **Open**: nobody has closed this leak, and its cause is still there.
- **Recovered**: the money came back.
- **Written off**: the money is lost and you have stopped chasing it.
- **Not a leak**: nothing was lost. Taskiem was wrong about this one.
- **Resolved by itself**: the cause went away, so Taskiem closed the leak. For example, the invoice was paid.
- **Assigned to**: the person who is following it up.
- **Recovered so far**: all the money you wrote down as got back, on every leak.

### What each kind of leak means

| On the leak | What it means |
| --- | --- |
| **Money with no invoice** | Money came in more than a day ago, it may be for an invoice or an order, and nobody has matched it. Cash and POS sales are never shown here. |
| **Overdue invoice** | An invoice is past the day it was due and is not fully paid. |
| **Recorded twice** | The same reference and amount is in your records two times on one account. |
| **Invoice paid too much** | A customer paid more than the invoice asked. |
| **Paid for a void invoice** | Someone paid an invoice you had cancelled. |
| **Fee above the agreed rate** | A payment company took more than the fee you wrote down in **Fees**. With no fee written down, Taskiem cannot tell. |
| **Cash a rider owes** | A rider is holding more of your cash than the limit. |
| **Sold more than the stock** | You sold more of an item than your stock had. |
| **Stock below zero** | The stock of an item has gone under zero. |
| **Missing at a count** | A stock count found fewer than recorded, and the loss is above the limit. |
| **Payout not on time** | A payment company has not paid you on the day it should. |
| **Payout you did not get** | You said a payout did not reach your bank. |
| **Sale left out of your payouts** | A sale is in no payout, though later sales were paid. |
| **Sale you did not get** | You said the money of a sale did not reach you. |

The leaks about fees, payouts and riders need those parts of Taskiem. Payments through a payment company may not be on yet for every business.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Leaks** at the top.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Under **Needs a look**, tap **Leaks**.
- **Chat:** a new leak comes as a card in your chat with Taskiem. There is nothing to type for this, and you cannot ask for the list in chat.

## Who can use it

An owner, an admin, a shift manager and an operator can see leaks, give them to someone and close them.

A cashier, an auditor and a viewer can only look. They see no buttons, and the page says "You can see these. Someone who manages invoices can assign and close them."

A builder does not see leaks.

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### See the leaks

**On the web**

1. In the menu, under Money, choose **Money**, then **Leaks**.
2. At the top, read **Open leaks**, **Open, in naira** and **Recovered so far**.
3. Read each leak: the amount, what kind it is, a line that says why, and the day it was opened.
4. Under **Show**, choose **Open**, **Closed** or **All**. Press **Refresh** to bring the list up to date.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Leaks**.
2. At the top is how much the open leaks come to, how many there are, and how much you recovered so far.
3. Under **Show**, tap **Open**, **Closed** or **All**.

**In chat**

Find the leak's card in your chat with Taskiem. If more than three were found at once, only the three biggest have a card. One more card says, for example, "1 more leak found". Press **See the leaks** on it.

**What happens next:** looking changes nothing. The newest are first, up to 200.

**To undo it:** there is nothing to undo.

### See the invoice a leak is about

**On the web**

1. Open **Money**, then **Leaks**, and find the leak.
2. Beside **Invoice**, press **See the invoice**.

**On the phone**

1. Open **Money**, then **Leaks**, and find the leak.
2. Tap **See the invoice**.

**In chat**

The card has no button for the invoice. Its number is in the words when the leak is about one.

**What happens next:** the invoice opens. There you can remind the customer or read what they paid.

**To undo it:** there is nothing to undo.

### Give a leak to someone to follow up

**On the web**

1. Open **Money**, then **Leaks**, and find the leak.
2. Under **Assign to**, choose the person.
3. Press **Assign**.

**On the phone**

1. Open **Money**, then **Leaks**, and find the leak.
2. Tap **Assign**, or the name of the person who has it now.
3. Choose the person.

**In chat**

1. On the leak's card, tap **Assign to**.
2. Choose the person.

An owner and an admin can choose anyone in the business. A shift manager and an operator can choose only themselves or **No one**.

**What happens next:** the page says, for example, "Fee above the agreed rate assigned to Tunde." The person is told on their bell, and on WhatsApp or Telegram if they linked it: "A leak for you to follow up", with what it is. If you take it yourself, you are not told. The name shows on the leak for everyone. The leak stays open. Someone who can only look, such as a cashier, still cannot close it, even when it is given to them.

**To undo it:** do the same again and choose **No one** or another person.

### Close a leak when the money came back

Write down only what really came back to you. This is a note about the leak. It does not add money to your **Money in**. If the money came to an account Taskiem knows, it shows in **Transactions** by itself. If it came in cash, write it down once in **Cash and expenses**.

**On the web**

1. Open **Money**, then **Leaks**, and find the leak.
2. Press **Close…**.
3. Under **How it was closed**, choose **Recovered**.
4. Type the **Amount recovered (₦)**. It can be less than the leak, but not more.
5. Add a **Note (optional)** if you want.
6. Press **Close leak**.

**On the phone**

1. Open **Money**, then **Leaks**, and find the leak.
2. Tap **Close**.
3. Choose **Recovered** and type the **Amount recovered**.
4. Add a note if you want, then tap **Close leak**.

**In chat**

1. On the leak's card, tap **Recovered**.
2. Under **How much came back?**, the whole amount is filled in already. Change it if less came back.
3. Add a note if you want, then press **Close the leak**.

**What happens next:** Taskiem says, for example, "Fee above the agreed rate closed: recovered ₦100." The leak moves to **Closed** and the amount joins **Recovered so far**. The customer, the company or the rider is not told.

**To undo it:** open it again within 24 hours. See "Open a closed leak again" on this page.

### Close a leak you have stopped chasing

**On the web**

1. Open **Money**, then **Leaks**, and find the leak.
2. Press **Close…**, then choose **Written off**.
3. Add a note if you want, then press **Close leak**.

**On the phone**

1. Open **Money**, then **Leaks**, and find the leak.
2. Tap **Close**, then choose **Written off**.
3. Add a note if you want, then tap **Close leak**.

**In chat**

Tap **Written off** on the leak's card. It closes at once, with no question.

**What happens next:** Taskiem says, for example, "Missing at a count closed as written off." Nothing else changes. An invoice you write off here is still owed, and the customer can still be reminded and can still pay. To stop asking for it, void the invoice.

**To undo it:** open it again within 24 hours. See "Open a closed leak again" on this page.

### Close a leak that was not a leak

**On the web**

1. Open **Money**, then **Leaks**, and find the leak.
2. Press **Close…**, then choose **Not a leak**.
3. If it is **Money with no invoice**, Taskiem asks what the money was. Choose the reason, such as **Owner's money** or **A loan**. If you are not sure, choose **I don't know yet**.
4. Press **Close leak**.

**On the phone**

1. Open **Money**, then **Leaks**, and find the leak.
2. Tap **Close**, then choose **Not a leak**.
3. If it is **Money with no invoice**, choose what the money was. It starts at **I don't know yet**.
4. Tap **Close leak**.

**In chat**

1. Tap **Not a leak** on the leak's card. It closes at once, except for **Money with no invoice**.
2. For **Money with no invoice**, choose what the money was, or **I don't know yet**, and press **Close the leak**.

**What happens next:** the leak moves to **Closed**. If you said what the money was, it also leaves **To match**. With **I don't know yet**, the money stays in **To match**. Taskiem does not open a leak again for the same thing.

**To undo it:** open it again within 24 hours. See "Open a closed leak again" on this page. What you said the money was is separate: undo that on the payment's own page, under **Money**, **Transactions**.

### Open a closed leak again

You can do this for 24 hours after a person closed it.

**On the web**

1. Open **Money**, then **Leaks**. Under **Show**, choose **Closed**.
2. Find the leak and press **Undo: open it again**.

**On the phone**

1. Open **Money**, then **Leaks**. Under **Show**, tap **Closed**.
2. Find the leak and tap **Undo: open it again**.

**In chat**

If the leak has its own card in your chat with Taskiem, press **Undo** on it. You cannot do this by typing.

**What happens next:** Taskiem says the leak is open again. On the card it says "Leak reopened". The leak is open again, without the amount and the note you gave. On the web it says who opened it again, and when.

**To undo it:** close the leak again.

### Make a leak close by itself

You often do not need to close a leak. Fix the cause and Taskiem closes it.

**On the web**

1. For **Money with no invoice**, open **Invoices**, then **To match**, and match the money or say what it was.
2. For **Overdue invoice**, match the customer's payment to the invoice.

**On the phone**

1. For **Money with no invoice**, open **Money**, then **To match**, and match the money or say what it was.
2. For **Overdue invoice**, match the customer's payment to the invoice.

**In chat**

Match the payment from its card in your chat with Taskiem.

**What happens next:** within 15 minutes the leak moves to **Closed** as **Resolved by itself**. If a customer pays part of an overdue invoice, the leak stays open and its amount goes down.

**To undo it:** there is nothing to undo. A leak that closed by itself cannot be opened again by hand.

## Every setting

The **Leaks** page has no settings. These three, on other pages, decide when a leak is opened.

### The fee you agreed

- **What it does:** lets Taskiem see when a payment company takes too much.
- **Choices:** a percent, a flat amount and a cap for each company.
- **Starts as:** not set. No fee leak is opened until you set it.
- **When you change it:** old payments are compared too.
- **Who can change it:** owner, admin, shift manager and operator.
- **Where:** **Money**, then **Fees**, on the web and the phone. The steps are on Fees (`money/fees`).

### A count missing more than this is a leak

- **What it does:** keeps small losses at a stock count out of your leaks.
- **Choices:** an amount in naira, counted at what the items cost you. Items with no cost price are always shown.
- **Starts as:** ₦5,000.
- **When you change it:** Taskiem uses the new amount from its next look.
- **Who can change it:** owner and admin.
- **Where:** on the **Stock** page, under **Counts and losses**. On the web, type the amount and press **Save the limit**. On the phone, tap **Change** beside "A leak is more than ₦5,000 missing".

### Cash a rider may owe

- **What it does:** sets how much of your cash a rider may hold before it is a leak.
- **Choices:** an amount in naira.
- **Starts as:** ₦20,000.
- **When you change it:** Taskiem uses the new amount from its next look.
- **Who can change it:** owner and admin.
- **Where:** on the **Deliveries** page, under **How orders are offered**. On the web, choose **Storefront** in the menu, then **Deliveries**.

## Messages it sends

- **To your staff:** a new leak comes as a card in the Taskiem chat of everyone who can see leaks, cashiers too, on the web and the phone. At most three cards come from one look, the biggest amounts first, and one more card for the rest. No card comes if your business turned off chat tools.
- When one person closes, assigns or opens a leak again, everyone's card changes. No new message comes.
- The daily money message and the monthly email say how many leaks were found. See Money (`money/money`).
- **To the person a leak is given to:** a notice on their bell, and on WhatsApp or Telegram if they linked it.
- **To customers, companies and riders:** nothing, ever.

## If something goes wrong

### Closing or assigning was refused

| Taskiem says | What to do |
| --- | --- |
| "Choose how it was closed." | Choose **Recovered**, **Written off** or **Not a leak**. |
| "Say how much was recovered." | Type the amount that came back. |
| "That is more than the ₦20,520 this leak was." or "no more than that came back." | Type only what came back of this leak. |
| "The amount recovered is a number of naira, such as 25000 or 25000.50." | Type only numbers. |
| "Say what the money was, or choose I don't know yet." | Choose a reason, or **I don't know yet**. |
| "The note is at most 500 characters." | Make the note shorter. |
| "the leak is closed", with how it ended | Someone else closed it, or it closed by itself. Look under **Closed**. |

### Undo was refused, or is not there

| Taskiem says | What to do |
| --- | --- |
| "a close can be undone for 24 hours, and this leak was closed more than 24 hours ago" | It is too late. The leak stays closed. |
| "this leak closed by itself when its cause went away, so there is no close to undo" | Nothing to do. The cause is gone. |
| "this leak is open, so there is no close to undo" | Someone opened it again already. |

If there is no **Undo**, the leak closed by itself, was closed more than 24 hours ago, or your role can only look.

### I do not see Close or Assign

- Your role can only look. Ask an owner, an admin, a shift manager or an operator.
- The leak is closed already.

### I matched the money but the leak is still open

Wait 15 minutes. Taskiem closes it at its next look. Then press **Refresh**, or open the page again.

### I expected a leak and there is none

- Money with no invoice must wait more than a day, and must look like it is for an invoice or an order. Other money waits in **To match** and is not a leak.
- A fee is compared only when you wrote down the agreed fee.
- Someone closed the same leak before. It does not come back.

### Taskiem does not explain what you see

Ask a person at Taskiem: open **Help** in the web menu or in the app's Settings, or type `talk to a person` in your chat with Taskiem. Say which leak it is and what you see.

## What it does not do

- It does not get your money back or send anyone a message for you.
- It does not add recovered money to your **Money in**.
- You cannot add a leak yourself or delete one.
- You cannot ask Taskiem for the list in chat, or close a leak by typing.
- It cannot see money that Taskiem was never told about.

## Questions people ask

**Does a leak mean someone stole from me?** No. It means something does not add up. Many are only a late invoice or a payment nobody matched.

**An unpaid invoice is on the list. Why?** It is past its due day. The leak closes by itself after the customer pays in full.

**Will the customer know?** No. Nobody outside your business is told about a leak.

**Can my cashier see the leaks?** Yes, and the cards in chat too. A cashier cannot close or assign them.

**I pressed Not a leak by mistake.** Within 24 hours, open **Leaks**, choose **Closed**, and press **Undo: open it again**.

**I gave the leak to Tunde. Will Tunde know?** Yes. Tunde sees it on the bell, and on WhatsApp or Telegram if Tunde linked it.

## Related

- Money (`money/money`): what came in, what went out, and what needs a look.
- Fees (`money/fees`): write down the fee you agreed with a payment company.
- Match money to invoices (`invoices/match-money-to-invoices`): match a payment nobody has claimed.
- Match money to orders (`money/match-money-to-orders`): match a payment to an order.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): say what other money was.
- Paid to your bank (`money/paid-to-your-bank`): payouts and sales that did not arrive.
