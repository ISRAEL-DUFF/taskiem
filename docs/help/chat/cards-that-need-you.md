---
id: chat/cards-that-need-you
title: Cards that need you
area: chat
also_called: [needs you, alerts, alert cards, things need you, notifications in chat, morning briefing, daily briefing, Got it, Later, snooze, put off, reminder card, low stock card, approval card, overdue card, sales chart, "how did we do", sales this week, graph of sales]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [api/chat_alerts.go, api/chat_briefing.go, api/chat_money_in_card.go, api/chat_money_week.go, api/chat_leaks.go, api/order_days.go, api/order_drafts.go, api/customer_app.go, api/dispatch_confirm.go, api/trade_deals.go, api/pages_alerts.go, api/pickup_from.go, api/storefront_followups.go, api/link_pay_later.go, api/chat_tools.go, api/chat_history.go, api/auth.go, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatStaff.tsx, web/src/pages/ChatStockCard.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/Links.tsx, web/src/lib/alerts.ts, web/src/lib/staff.ts, mobile/lib/chat/alerts.dart, mobile/lib/chat/stock_card.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/chats.dart, engine/access/access.go]
verified: 983da2648
---

# Cards that need you

## What it is

At the end of your chat with Taskiem there are cards about things that wait for you: a late invoice, money not matched, items running low, a payment to approve. Each card has buttons, so you can deal with it there.

Two more cards show how the business is doing. The **briefing** comes from 8 in the morning. A **chart** of your sales comes when you ask how you did.

## When to use it

- You open Taskiem in the morning and want to know what to do first.
- The chat list says "4 things need you" and you want to know what they are.
- A card is in your way and you want to deal with it later.
- You want to see your sales for today, yesterday, this week or this month.
- A card you expected is not there.

## Words you will see

- **Needs you**: the cards that wait for you. On the phone these words are over the cards. "Needs your OK" is on a card you must approve.
- **Briefing**: one card with yesterday's sales and what waits today.
- **Got it**: puts the briefing away for today.
- **Later**: puts one card away for 4 hours, only for you.
- **Not now** or **✕**: the same as **Later**, on some cards on the phone.
- **Chat tools**: a switch for your whole business. The cards come only while it is on. It starts off for a new business.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem**. The cards are at the bottom, over the box.
- **Phone:** tap the **Chats** tab, then **Taskiem** at the top. The cards are at the bottom.
- **Chat:** the cards are not in WhatsApp, Telegram or Slack. There you can type `how did we do today` for your sales.

In the list of chats, **Taskiem** shows how many cards wait, such as "4 things need you".

## Who can use it

**Chat tools** must be on. An owner or an admin turns it on in **Settings**, **Secrets & settings**, under **Chat tools** (on the phone, Settings, **For everyone here**, **Chat tools**). While it is off, no cards come, and `how did we do` is answered in words only.

Each person sees only the cards their role may see. Gate staff and field sales staff do not have **Chat**.

- **The briefing** is for an owner, an admin, a shift manager and an operator. In a school, it is for those who manage the school too.
- **The sales chart** is for everyone who may see sales, orders, or invoices. An approver cannot ask for it.

WhatsApp and Telegram may not be on yet for every business.

### Every card, and who gets it

| The card says | Who gets it | Its buttons | Explained in |
| --- | --- | --- | --- |
| An item "is running low", or "4 items are running low" | Everyone who may see stock: all but an approver | **Reorder** if a linked supplier sells it, for an owner and an admin. **Record stock in** for people who may change stock. **Open stock** for the others. | Running out (`stock/running-out`) |
| "Invoice INV-0002 is overdue" | People who may see invoices | **Send reminder**, for an owner, an admin, a shift manager and an operator. Others see only **Later**. | Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`) |
| "A payment of ₦37,500 is not matched yet" | People who may see invoices | **Match** beside a likely invoice, **Another invoice** or **Match it**. For the same four roles. Others see only **Later**. | Match money to invoices (`invoices/match-money-to-invoices`) |
| "Needs your OK", such as "Tunde (cashier) asks: Pay Bayo Rice Mills ₦450,000" | The people asked to approve it | **Decline**, **Approve** | Approvals (`building/approvals`) |
| A linked business "offers ₦62,000 for" an order | Owner, admin, shift manager, cashier | **Review order** | Agreeing a price (`linked/agreeing-a-price`) |
| "Tunde would agree ₦50,000 with Rivers Foods Ltd", under your lowest price | Owner, admin | **Agree** and the amount | Agreeing a price (`linked/agreeing-a-price`) |
| "Delivery" and a number, for a delivery business asked to carry an order | Owner, admin, shift manager, cashier | **Review order** | Orders from linked businesses (`linked/orders-from-linked-businesses`) |
| "Confirm TK-A1B2C3, delivered by Musa" (the phone leaves out "Confirm") | Owner, admin | **Confirm, pay the fee**. This pays the rider's fee. | Giving orders to riders (`desk/giving-orders-to-riders`) |
| "Order from Grace Udo", read from their messages, or an order that "was not paid in time" | Owner, admin, shift manager, cashier. **Orders** must be on. | **Open the order** | Customer chats settings (`orders/customer-chats`) |
| "Grace Udo is waiting for an answer", after 30 minutes of your open hours | Owner, admin, shift manager, cashier | **Answer them** on the web. On the phone the card has only **Later**: open their chat from **Chats**. | Customer chats settings (`orders/customer-chats`) |
| "2 people left your order form today", or "Follow-ups held on" a form | Owner, admin | **See who left** | People who left without ordering (`shop/left-without-ordering`) |
| "Where do customers collect?" | Owner, admin | **Add the address**. **✕** closes it for good. | Places you sell from (`orders/places`) |
| "One switch for every order" | Owner, admin, in a business that once let one linked business's orders be accepted by themselves | **Open Orders settings** | Orders settings (`orders/orders-settings`) |
| The name of one of your own pages, and a count on it above 0 | People who may open that page | **Open the page** | Your pages (`building/your-pages`) |
| In a school: cash at the desk, a discount or another request | People who may approve for the school, never for their own request | On the web, **Open the request**. On the phone, **Decline** and **Approve**. | When a second person must approve (`schools/second-person`) |

A new order from your shop or from a linked business has no card of its own here. The bar at the top of the chat counts it, such as "1 order today · 1 needs you", and you answer it on **Orders**.

### Cards that stay in the conversation

These come into the chat like messages. They stay there after you deal with them.

| The card | Explained in |
| --- | --- |
| Money came in, such as "₦37,500 came in" | Match money to invoices (`invoices/match-money-to-invoices`) |
| **Today's orders** | Order notifications (`orders/order-notifications`) |
| Last week's money, on Monday | Money (`money/money`) |
| A leak Taskiem found | Leaks (`money/leaks`) |
| Your payslip, or a payroll to approve | My pay (`payroll/my-pay`) and Approve a payroll (`payroll/approve-payroll`) |
| An expense, a sale or an account number you wrote | Cash and expenses (`money/expenses`), Recording sales (`stock/recording-sales`) and Saved things (`paying/saved-things`) |

## How to

### Deal with a card

Some buttons act at once, with no question first. **Send reminder** asks first, as it sends the customer a message: press **Send reminder** again to send it, or **Not now**.

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Go to the bottom of the chat and read the card.
3. Press its button, such as **Record stock in** or **Another invoice**.
4. If a sheet opens, fill it in and finish there.

**On the phone**

1. Tap **Chats**, then **Taskiem**.
2. Find the card at the bottom and tap its button.
3. If a sheet opens, fill it in and finish there.

**In chat**

The cards are not in WhatsApp, Telegram or Slack. Some of the same news comes there as a message, with buttons or a link.

**What happens next:** the card goes when the thing is dealt with, for everyone who had it. If a colleague deals with it first, it goes from your chat too.

**To undo it:** it depends on the button. The page named beside the card in "Every card, and who gets it" says how.

### Put a card off for later

**On the web**

1. In **Chat**, **Taskiem**, find the card.
2. Press **Later**.

**On the phone**

1. In **Chats**, **Taskiem**, find the card.
2. Tap **Later**. On a late invoice it is **Not now**. On a payment not matched and on low stock it is the **✕**.

**In chat**

There are no cards to put off.

**What happens next:** the card goes for 4 hours, only for you. Your colleagues still have it. If the thing is still not dealt with after 4 hours, the card comes back. After **Send reminder**, that invoice's card stays away from you for 24 hours. Your colleagues still have it, so tell them you sent it.

**To undo it:** you cannot bring the card back sooner. Open the thing itself, such as the invoice in **Invoices** or the item in **Stock**. The card "Where do customers collect?" never comes back once you close it.

### Read the morning briefing

**On the web**

1. From 8 in the morning, choose **Chat** in the menu, then **Taskiem**.
2. Read the card that starts "Good morning" and your name.
3. Press a part of it to open that page. Press the sales to get a chart of them.

**On the phone**

1. From 8 in the morning, tap **Chats**, then **Taskiem**.
2. Read the card that starts "Good morning" and your name.
3. Tap a part of it to open it. Tap the sales to get a chart of them.

**In chat**

The briefing is not in WhatsApp, Telegram or Slack. Type `how did we do yesterday` for yesterday's sales.

The card can show these parts. You see only those your role may see.

| Part | What it is |
| --- | --- |
| **Sales yesterday** | Yesterday's sales, how much up or down on the same day last week, and seven bars for the last seven days |
| **Money in yesterday** | Money that came in yesterday |
| **To match** | Payments not yet put on an invoice or an order |
| **Owed to you** | What customers still owe on invoices and in your book of debts |
| **Low stock** | How many items are at or under their low number. It counts items already on an order too, so it can be more than the low stock card. |
| **Deliveries** | Today's deliveries |
| **Staff** | Who is clocked in, and who is late. Only if there is anyone. |
| **Tasks** | Tasks due today, and late ones. Only if there are any. |
| **Bookings** | Today's bookings. Only if there are any. |

In a school, the card shows the term's fees: what was collected, still owed, how many students are cleared, and what waits for you.

**What happens next:** the numbers are read again while the chat is open. In the afternoon and evening the greeting changes.

**To undo it:** there is nothing to undo.

### Put the briefing away, or bring it back

**On the web**

1. In **Chat**, **Taskiem**, press **Got it** on the briefing.
2. To bring it back, type `briefing` and press **Enter**. Or press the tools button beside the box, then **Briefing**.

**On the phone**

1. In **Chats**, **Taskiem**, tap **Got it** on the briefing.
2. To bring it back, type `briefing` and send it. Or tap the tools button in the box, then **Briefing**.

**In chat**

There is no briefing in WhatsApp, Telegram or Slack.

**What happens next:** the card goes for today, only for you. A new one comes the next morning at 8. If you ask for it before 8, it comes at once.

**To undo it:** type `briefing`. `show me the morning briefing` and `today's briefing` work too.

### See a chart of your sales

**On the web**

1. In **Chat**, **Taskiem**, type one of the questions below.
2. Press **Enter**.

**On the phone**

1. In **Chats**, **Taskiem**, type one of the questions below.
2. Tap the arrow.

**In chat**

Type the same question to Taskiem on WhatsApp, Telegram or Slack. The answer comes in words, with no chart.

| Type | You get |
| --- | --- |
| `how did we do today` | Today so far, and the seven days up to today |
| `how did we do yesterday` | Yesterday, and the seven days up to it |
| `how did we do this week` | The last 7 days, today included. It is not from Monday. |
| `how did we do last week` | The 7 days before those |
| `how did we do this month` | This month so far, day by day |

`how did we do`, `how are we doing`, `how is business` and `sales` mean the last 7 days. You can put the day or the week after any of them, such as `sales yesterday`. Capital letters do not matter.

**What happens next:** Taskiem answers in words, such as "Sales yesterday: ₦486,500, up 81% on last Tuesday". A card with the bars comes too. The number counts sales you recorded, orders you accepted, and invoices you sent. It leaves out orders that were cancelled or refunded, and it counts only what your role may see.

**To undo it:** there is nothing to undo.

## Every setting

These cards have no settings of their own. **Chat tools** turns them on or off for the whole business: see Chatting with a linked business (`linked/chatting-with-a-business`). Whether you are told that a customer is waiting is in Customer chats settings (`orders/customer-chats`).

## Messages it sends

A card is only in your chat with Taskiem. **Later**, **Not now** and **Got it** tell nobody.

A button can send a message. **Send reminder** sends the invoice to the customer again. **Agree** tells the business that offered. **Approve** and **Decline** are told as the page Approvals says.

News of the same things can also reach you by the bell, your phone, WhatsApp or Telegram. Each page named beside a card says how.

On the web, a new card about an order, money or an approval can come with a short sound. You can turn the sound off in **Settings**, **Notifications**.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| No cards at all, and no briefing | Nothing waits for you, or **Chat tools** is off. An owner or an admin turns it on in **Settings**. |
| A colleague has a card that I do not | Your role does not have that card, or you pressed **Later**. It comes back after 4 hours. |
| The card has only **Later** | You may see it but not act on it. Ask someone whose role has the button: see "Every card, and who gets it". |
| I type `briefing` and Taskiem says "Sorry, I did not understand that." | Your role has no briefing. |
| "The briefing didn't load. Try again." | Check your network and type `briefing` again. |
| "That didn't go through. Try Got it again." | Check your network and press **Got it** again. |
| "You're offline. Try again when you're back online." | Your network is off. Nothing was done. Try again when it is back. |
| The low stock card says 8 items, but lists only 5 | It lists at most 5. Open **Stock** to see all. |
| "1 order needs you", but there is no card for it | Orders are answered on **Orders**. Press the bar at the top of the chat. |
| The chart says ₦0, but we sold | The sales were not recorded in Taskiem, or your role may not see where they were counted. |
| "a passkey" or "a code" is asked for when you approve | Approve it with your own fingerprint, face or code. Never give a code, a PIN or a password to anybody, Taskiem included. |

## What it does not do

- It shows at most 20 cards at a time, and at most 5 of one kind. The rest come as you deal with these.
- You cannot choose how long **Later** lasts.
- You cannot turn off one kind of card and keep the others, except the one about customers who wait for an answer.
- You cannot change the time of the briefing.
- The chart does not show last month or any older time. It does not show one item or one member of staff.
- It does not show profit, and it does not guess the sales to come. The chart is sales already made.

## Questions people ask

**What does "4 things need you" mean?** There are 4 cards at the end of your chat with Taskiem. Open it and scroll to the bottom.

**I pressed Later. Will the others still see it?** Yes. It goes only for you.

**How long does Later last?** 4 hours. After you send a reminder, the invoice's card stays away for 24 hours.

**I pressed Got it by mistake.** Type `briefing` and it comes back.

**When does the briefing come?** From 8 in the morning, Lagos time, every day.

**Why does "this week" not start on Monday?** In this chart, "this week" is the last 7 days, with today.

**Does the briefing come on WhatsApp?** No. On WhatsApp, type `how did we do yesterday`.

**Can a cashier see the briefing?** No. A cashier can ask `how did we do today`.

## Related

- Running out (`stock/running-out`): the low stock card in full.
- Match money to invoices (`invoices/match-money-to-invoices`) and Match money to orders (`money/match-money-to-orders`): the money cards.
- Approvals (`building/approvals`): say yes or no to a payment.
- The Orders page (`orders/orders-page`): where new orders wait.
- Home and Today (`chat/home-and-today`): the same day on one page.
- Money (`money/money`): what came in, and the card on Monday.
- Words that work (`chat/words-that-work`): more questions to ask.
- Tools (`chat/tools`): the button with four small squares.
