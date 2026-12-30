---
id: settings/billing
title: Your plan and paying for Taskiem
area: settings
also_called: [pay for Taskiem, billing, my subscription, free trial, trial ended, renew my plan, change plan, upgrade, downgrade, cancel subscription, stop paying Taskiem, my saved card, bill from Taskiem, overdue payment, new runs are refused, subscription is unpaid]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: []
on: [web, chat]
sources: [web/src/pages/Billing.tsx, web/src/lib/billing.ts, web/src/App.tsx, api/billing.go, api/chat_doors.go, api/payments.go, api/receive_money.go, api/bills_buy.go, api/bills.go, api/riders_pay.go, api/order_batch.go, engine/billing/change.go, engine/billing/job.go, engine/billing/service.go, engine/billing/subscription.go, engine/billing/plans.go, engine/runtime/store.go, engine/storefront/orders.go, engine/access/access.go, engine/lang/messages/en.json, deploy/plans.yaml]
verified: aa743961c
---

# Your plan and paying for Taskiem

## What it is

This is where an owner sees the business's plan, pays Taskiem for it, changes it or stops it.

A new business is free for 14 days, with everything in the Growing Business plan. After that Taskiem makes a bill. If the bill is not paid within 7 days, some work stops until it is. Nothing you have is deleted.

## When to use it

- Your free days are ending and you want to go on.
- A red or yellow bar says your payment is overdue, or your subscription is unpaid.
- You want a bigger plan, a smaller one, or to pay by the year.
- You want to stop paying for Taskiem.
- You need a bill from Taskiem for your accounts.

## Words you will see

- **Subscription**: your plan and your payments for it.
- **Trial**: the free 14 days.
- **Period**: the month or year a payment covers.
- **Invoice**: here, a bill from Taskiem to you. Its number starts with TKM.
- **Run**: one time Taskiem does a job for you, such as paying a person or taking a shop order through its steps.
- **New runs paused** or **new runs are refused**: Taskiem starts no new jobs like these until you pay.
- **Credit**: money left with Taskiem that comes off your next bill.
- **Void**: a bill that no longer counts. You do not pay it.

The word beside **Status** says where you are:

| Status | What it means |
| --- | --- |
| **Trial** | The free days. Everything works. |
| **Active** | Paid. Everything works. |
| **Past due** | A bill was not paid. Everything still works, for 7 days. |
| **Unpaid: new runs paused** | More than 7 days passed. Some work has stopped. |
| **Cancelled** | The plan ended because somebody cancelled it. The same work has stopped. |
| **Granted by your operator** | Taskiem gave you the plan. You pay nothing, and cannot change it here. |

## Where to find it

- **Web:** in the menu, open **Settings**, then **Billing**.
- **Phone:** the app has no page for this, and does not show the bar about an unpaid bill. Open Taskiem in a browser. You can also use the chat with Taskiem in the app.
- **Chat:** type `plan` to see your plan, or `pay` to pay. You can also type `menu`, choose **Your account**, then **Your plan**.

## Who can use it

**An owner** can do everything here. So can somebody with a role of your own that may manage billing.

**Everybody else** can type `plan` in chat, but does not get the **Pay** button. The page tells them "You do not have access to this. An owner can give it to you, under Team."

**Everybody in the business** sees the bar at the top of the web pages when a payment is late.

Plans and paying for Taskiem may not be on yet for every business. Where they are not, **Billing** says every limit is your operator's, and nothing is owed.

## How to

### See your plan and what you have used

**On the web**

1. In the menu, open **Settings**, then **Billing**.
2. **Your plan** shows the status, the dates, any saved card, and a bill you have not paid.
3. **Usage** shows what you have used, such as WhatsApp messages this month. **Last days** shows it day by day.

**In chat**

Type `plan`. You read, for example, "You are on Growing Business, free for 9 more days. After that it is ₦45,000.00 a month." The price is by the month, before VAT, even if you pay by the year. Check the web page if you have cancelled: chat does not say that a plan is ending.

**What happens next:** nothing changes by looking.

**To undo it:** there is nothing to undo.

### Choose a plan and pay, in the free days or after stopping

**The plan starts on the day you pay. Free days you have not used are lost.** To use them all, pay near the end.

**If you want Starter Trader, choose it before the free days end.** If they end first, the bill is for Growing Business, and you must pay that bill before you can change.

**On the web**

1. In the menu, open **Settings**, then **Billing**. Go down to **Plans**.
2. To pay by the year, change **Billed** to **annually**.
3. Press **Choose** and the plan's name. The payment page opens. It shows the price with VAT.
4. Pay there by card or bank transfer.
5. You come back to **Billing**. Wait for **Status** to say **Active**. If it does not, open the page again after a few minutes. **Do not press Pay now a second time.**

There is no button for the plan you are on now by the month: its card says **Current plan**. To pay for that one, type `pay` in chat.

**In chat**

1. Type `pay`.
2. If you have no email with Taskiem, it asks for one. Type `pay` and the email, such as `pay ngozi@example.com`.
3. You read "Pay ₦48,375.00 here, by card or bank transfer:" with a link. Open it and pay.

In the free days this pays for Growing Business by the month. For another plan or a year, use the web.

**What happens next:** the plan is **Active** and the month or year starts that day. If you paid by card, the card may be saved, and later bills are taken from it by themselves. Work that had stopped can start again. Taskiem sends you no message, except after an overdue bill.

**To undo it:** a payment cannot be taken back here. You can stop the plan so that it does not renew.

If you go back from the payment page without paying, nothing is charged. A bill stays on the page with **Pay now**. You can still choose another plan, and the old bill becomes **void**.

### Pay a bill that is due

**On the web**

1. In the menu, open **Settings**, then **Billing**.
2. Under **Your plan**, read the line that says "Invoice", its number, the amount, and the day it is due.
3. Press **Pay now**. Pay by card or bank transfer.

**In chat**

Type `pay`, open the link and pay. You can also type `plan` and press **Pay**.

**What happens next:** work that was paused can start again at once. Owners get the email "Payment received: service restored". Shop orders that came in while you were paused do not start by themselves: an owner, an admin, a shift manager or a cashier accepts each one by hand on **Orders**.

The month counts from the day the bill was made, not the day you pay it. So days when work was paused are part of it. If that whole month has already passed, a new one starts on the day you pay.

**To undo it:** a payment cannot be taken back here.

### Move to a bigger plan, or to paying by the year

**If a card is saved, it is charged the moment you press the button. Taskiem does not ask first.**

**On the web**

1. In the menu, open **Settings**, then **Billing**. Go down to **Plans**.
2. For a year, change **Billed** to **annually**.
3. Press **Upgrade to** and the plan's name.
4. If no card is saved, the payment page opens. Pay there.

**In chat**

You cannot change plan in chat. Use the web.

**What happens next:** you have the bigger plan at once. A new month or year starts today. The part of the old one you did not use comes off the price. For example, a business that paid ₦16,125 for Starter Trader this morning and moves up the same day pays about ₦32,250 more.

If the card is refused, no message says so. Open the page again: your plan is the same, and a bill shows with **Pay now**. Pay it to move, or leave it. It does not stop your work, and is not charged by itself.

**To undo it:** move back to the smaller plan. That happens at the end of the time you paid for.

### Move to a smaller plan, or from a year to a month

**On the web**

1. In the menu, open **Settings**, then **Billing**. Go down to **Plans**.
2. Press **Move to** the plan's name **at period end**.
3. If you have more than the smaller plan allows, you read "This plan is smaller than what you use. First:" and a list, such as "remove 2 workflows (12 of 10 allowed)". Do what it says, then press the button again.

**In chat**

You cannot change plan in chat. Use the web.

**What happens next:** the page says, for example, "The Starter Trader plan starts at the end of this period (Jan 30, 2027)." Until then you keep what you paid for. Nothing is paid back.

**To undo it:** before that day, there is no button to stay on the plan you have. You can go back up after the change with **Upgrade to**, which starts a new period and costs money.

### Stop your plan

**On the web**

1. In the menu, open **Settings**, then **Billing**.
2. Under **Plans**, press **Cancel subscription**.
3. Your browser asks "Cancel at the end of the period?", with the date. Press **OK**.

There is no such button while a bill is overdue. If you do not want to go on then, leave the bill. Work stops after the 7 days, and no more bills are made.

**In chat**

You cannot stop a plan in chat. Use the web.

**What happens next:** Taskiem says "Subscription cancelled", but everything works until the date beside **Ends**. No card is charged for the next period. On that day the status becomes **Cancelled**, owners get an email, and the work listed under "What stops when a plan is not paid" stops. Money already paid is not paid back.

**To undo it:** before the date, press **Keep my subscription**. After it, choose a plan and pay.

### See and print your bills from Taskiem

**On the web**

1. In the menu, open **Settings**, then **Billing**. Go down to **Invoices**. The newest 24 are there.
2. Press **Open** and the bill's number. It opens in a new tab, with the price, the VAT and the total.
3. Print it or save it from your browser. A bill marked **paid** is your receipt.

**In chat**

You cannot see bills in chat.

**What happens next:** nothing changes by looking.

**To undo it:** there is nothing to undo.

## Every setting

### Billed

- **What it does:** says if you see and choose prices by the month or by the year.
- **Choices:** **monthly** or **annually**. A year costs the same as ten months.
- **Starts as:** monthly.
- **When you change it:** nothing is charged until you press a plan's button.
- **Who can change it:** an owner.
- **Where:** Settings, Billing, at the top of Plans.

### Payment method

- **What it does:** shows the card Taskiem charges when your plan renews, such as "visa ending 4081 (expires 12/2030)". If it says "none saved: you pay each invoice", you pay each bill yourself.
- **Choices:** there is no button to add, change or remove a card.
- **Starts as:** none saved.
- **When you change it:** a card is saved when you pay a bill with it. Paying a bill with another card saves that one instead.
- **Who can change it:** an owner, by paying.
- **Where:** Settings, Billing, Your plan.

### What stops when a plan is not paid

- **What it does:** says what a late payment does to your work.
- **Choices:** none. It is the same on every plan.
- **Starts as:** a bill is due within 7 days. The days count from when the free days or the paid period ended.
- **When you change it:** paying the bill brings everything back at once.
- **Who can change it:** an owner, by paying.
- **Where:** Settings, Billing.

| When | What happens |
| --- | --- |
| The free days or the period end | Taskiem makes the bill. It charges the saved card, if there is one. Paid: nothing else happens. Not paid: status **Past due**, an email, and the bar on the web. **Everything still works.** |
| 3 days later, and 5 days later | The card is tried again, and another email goes. |
| 7 days later | Status **Unpaid: new runs paused**, an email, and a red bar. Some work stops. |
| When you pay | Everything can start again at once. |

After the 7 days, or when a cancelled plan has ended:

| Stops | Goes on |
| --- | --- |
| Paying a person or an account number | Selling at the counter |
| Taking money out of the business's Taskiem wallet to your bank. The money stays yours, and comes out once the bill is paid. | Making and sending invoices, and customers paying into your account |
| Paying suppliers' bills, riders, airtime and data from Taskiem | Expenses, stock, money records and reports |
| The steps Taskiem does by itself on a new shop order, such as telling you about it | New shop orders still come in, and you can accept them by hand |
| Your own workflows and tools, and work set for a time | Work already started, and approvals already waiting |
| | Chat with customers, staff and linked businesses |

**Look at Orders yourself while you are paused.** A customer who orders reads "We have your order", but nobody in your business gets a message about it. Work that was set for a time in those days is not done later.

A person's own wallet, on the You side, is not touched by a business's bill.

## Messages it sends

Emails go to every owner. If somebody typed another email with `pay` in chat, that one gets them too.

| Subject | When | How to stop it |
| --- | --- | --- |
| "Taskiem: payment due for invoice" and its number | A bill was not paid: on the day, 3 days later and 5 days later | Pay the bill |
| "Taskiem: new runs paused for an unpaid invoice" | 7 days later, if it is still not paid | Pay the bill |
| "Payment received: service restored" | You paid a late bill | |
| "Your Taskiem subscription has ended" | The day a cancelled plan ends | |

**On the web, a bar shows at the top of every page, to everybody in the business:**

| The bar | When |
| --- | --- |
| "Your trial ends on 14 Jan 2027. Choose a plan to keep going." | Less than 3 free days are left |
| "Your payment is overdue. Pay by 21 Jan 2027 to keep starting new runs." | A bill was not paid |
| "Your subscription is unpaid: new runs are refused. …" | 7 days passed |
| "Your subscription ends on 14 Feb 2027." | Somebody pressed **Cancel subscription** |
| "Your subscription is cancelled: new runs are refused. Choose a plan to resume." | A cancelled plan has ended |

Taskiem sends nothing before the free days end, when a card is charged, or when a plan renews or changes. There is no message about bills by SMS or WhatsApp, or on the phone. Your customers, staff and linked businesses are told nothing.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "this tenant's subscription is unpaid or cancelled, so new runs are refused; …" | Taskiem is not paid for. What you tried was not done, and no money moved. | An owner opens **Settings**, then **Billing**, and presses **Pay now**, or types `pay` in chat. Then do it again. |
| "pay the open invoice before changing plans" | A bill is overdue. You must pay it as it is. | Press **Pay now**. Then change plan. |
| "This plan is smaller than what you use. First:" and a list | You have more than the smaller plan allows. | Do each thing on the list, then try again. |
| "Only someone who manages billing for" your business "can pay." | You are not an owner. | Ask an owner. |
| "You do not have access to this. An owner can give it to you, under Team." | The same, on the web. | Ask an owner. |
| "Receipts are sent by email. Send pay, then your email, like this: pay ada@example.com" | Taskiem has no email for you. | Type `pay` and your own email. |
| "You are sending messages too quickly. Wait a minute, then try again." | You typed `pay` more than 5 times in 10 minutes. | Use the last link you were given, or wait. |
| "Nothing is owed right now." | There is no bill to pay. | Nothing. |
| "Paying could not start:" and a reason with "the subscription is active" or "comped" | You have a plan that is paid or given. There is nothing to pay. | Nothing. To change plan, use the web. |
| "this plan was granted by the operator; ask them to change it" | Taskiem gave you this plan. | Ask the person at Taskiem who set it up. |
| "It is still being set up. Try again in a minute.", on a shop order that came while you were paused | Two minutes have not passed since the order came. | Wait two minutes, then press **Accept** on **Orders** again. |
| "Not started: the plan's limit billing was reached.", on an order | The order came while Taskiem was unpaid. | Pay. Then accept the order by hand on **Orders**. |

**I paid, but the page still says Trial or Pay now.** Wait a few minutes and open **Billing** again. Do not pay twice, and do not type `pay` or choose another plan while you wait. Keep the receipt from the payment page.

**My card was refused.** Press **Pay now** and use another card or a bank transfer.

**I can't see Billing.** Only an owner has it in the menu. In the phone app nobody has it: open Taskiem in a browser.

A card's PIN is typed only on the payment page. A PIN, a password or a code is never given to anybody, Taskiem included.

## What it does not do

- It does not pay money back for days you did not use.
- It does not let you remove or change a saved card.
- It does not take payment by cash, or from your Taskiem wallet.
- It does not delete your records when you stop paying.
- The phone app does not warn you about a late bill. Read your email, or look on the web.

## Questions people ask

**What happens when my 14 days end?** Taskiem makes a bill of ₦48,375, for a month of Growing Business with VAT. Everything works for 7 more days. Then paying people, withdrawing and other automatic work stop until you pay.

**Will I be charged by surprise after the free days?** Not if no card is saved. If you have paid by card before, later bills are taken from that card.

**Will my shop page close if I do not pay?** No. Customers can still open it and order. But the orders do not start by themselves, and nobody is told, so look at **Orders**.

**Can I get my money out of the wallet if my plan is unpaid?** Not until the bill is paid. The money stays yours.

**Will I lose my records if I stop?** No. They stay, and you can still read them.

**Can my cashier pay the bill?** No. A cashier can see the plan with `plan`, but only an owner can pay.

**I have two businesses. Do I pay once?** No. Each business has its own plan and its own bills.

**How do I pay by bank transfer?** Press **Pay now** or type `pay`, and choose transfer on the payment page. Then no card is saved, and you pay each bill yourself.

**In a school, do results and fees stop too?** Fee invoices and payments into your account go on. Payments out of Taskiem stop, as for any business.

## Related

- Plans and limits (`settings/plans-and-limits`): prices, and what each plan includes.
- Orders (`orders/orders-page`): accepting orders by hand.
- Withdraw (`money/withdraw`): taking money out of the business's wallet.
- Members and roles (`team/members-and-roles`): who is an owner.
- What your business uses (`settings/what-your-business-uses`): turning parts off does not change the price.
