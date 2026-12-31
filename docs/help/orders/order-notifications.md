---
id: orders/order-notifications
title: Order notifications
area: orders
also_called: [order alerts, new order notification, too many notifications, order messages, order sound, order summary, daily order report, end of day report, stop order messages, quiet order notifications]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/NotificationSettings.tsx, web/src/pages/ChatOrderDay.tsx, web/src/pages/ChatPush.tsx, web/src/lib/orderDay.ts, web/src/lib/push.ts, mobile/lib/chat/order_notices.dart, mobile/lib/chat/order_day_card.dart, mobile/lib/screens/signed_in.dart, api/order_days.go, api/order_finish.go, api/order_refund_due.go, api/order_drafts.go, api/whatsapp_approvals.go, api/approvals.go, api/auth.go, api/bills.go, api/link_orders.go, api/chat_page_order.go, api/areas.go, engine/push/push.go, engine/alerts/alerts.go, engine/dispatch/dispatch.go, engine/access/access.go, engine/db/migrations/00446_push_everywhere.sql, engine/lang/messages/en.json]
verified: 498722b4b
---

# Order notifications

## What it is

Order notifications is a choice each person makes for themselves: how often Taskiem tells you about orders. You can hear about every order, get one summary when many come at once, or be left alone except for what only you can deal with.

It changes messages about orders that need accepting and orders that need finishing. It does not change what your customers are told.

This page also explains the card and the bar in your chat with Taskiem that count the day's orders, and the message at the end of the day.

## When to use it

- Your phone does not stop ringing on a busy day.
- You want to hear about each order as it comes.
- Someone else looks after the orders and you do not want to be told.
- You are not being told about orders and want to know why.

## Words you will see

- **Order notifications**: the setting on this page.
- **Just for you**: your choice changes only what you get. Others in the business choose their own.
- **Every order**: one message for each order.
- **Summaries when busy**: one message for each order on a quiet day, and one message for many when it is busy.
- **Only what needs me**: no message for each new order that someone else is told of, no summaries, and no message at the end of the day.
- **The bell**: the list of notifications in Taskiem on the web, at the top of the page. It has a number when something is new.
- **Need you**: orders waiting to be accepted.
- **Today's orders**: a card in your chat with Taskiem that counts the day's orders.
- **Accepted by themselves**: orders that auto-accept took. Nobody pressed Accept.
- **Approvals**: where Taskiem keeps things waiting for a yes or no. A new customer's order is one of them.

## Where to find it

- **Web:** in the menu, choose **Settings**, then **Notifications**, then go to **Order notifications**.
- **Phone:** open **Settings** and go to **Just for you**. Tap **Order notifications**.
- **Chat:** the setting is not in chat. The day's card and the bar are in your chat with Taskiem.

## Who can use it

An owner, an admin, a shift manager and a cashier can see and change it. So can anyone given a role of your own making that includes looking after orders. Each person changes only their own.

If your role does not include orders, or the **Orders** part of Taskiem is off for your business, you do not see it.

**Who is told about a new customer's order.** Everyone who can accept it: an owner, an admin, a shift manager, a cashier, and anyone whose own role includes looking after orders. If your business chose someone else to accept orders, they are told too. When one person answers, the others see that it is done.

An order from a linked business is different. Everyone who looks after orders is told.

Notifications on your phone, WhatsApp, Telegram, Slack and email may not be on yet for every business.

## How to

### Choose how often you are told about orders

**On the web**

1. In the menu, choose **Settings**, then **Notifications**.
2. Go to **Order notifications**.
3. Choose **Every order**, **Summaries when busy** or **Only what needs me**.

It is saved at once. You see, for example, "Order notifications: Every order".

**On the phone**

1. Open **Settings**.
2. Under **Just for you**, tap **Order notifications**.
3. Tap **Every order**, **Summaries when busy** or **Only what needs me**. It is saved at once.

**In chat**

You cannot change this in chat. Use the web or the phone.

**What happens next:** the next messages follow your choice. It is the same choice on the web, on your phone and in the chat apps you use.

**To undo it:** choose another one.

### Stop so many order messages on a busy day

**On the web**

1. In the menu, choose **Settings**, then **Notifications**.
2. Under **Order notifications**, choose **Summaries when busy** for one message about many orders. Choose **Only what needs me** for no message about new orders.

**On the phone**

1. Open **Settings**.
2. Under **Just for you**, tap **Order notifications**.
3. Tap **Summaries when busy** or **Only what needs me**.

**In chat**

You cannot change this in chat. Use the web or the phone.

**What happens next:** with **Summaries when busy**, you get one message, such as "12 new orders · ₦184,000", at most every 5 minutes while it is busy. With **Only what needs me**, you are not told about new orders while someone else at that place is. If everyone there chose it, the owner is told all the same, or nobody would know. A customer's order that nobody answers in 24 hours is declined.

**To undo it:** choose **Every order**.

### See today's orders at a glance

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Read the bar at the top, such as "9 orders today · 3 need you". Press it to open the Orders page.
3. Look for the card called **Today's orders**. It shows how many orders, what they come to, how many need you, how many are at each step, and how many are done or cancelled. Press **Open orders** to work on them.

**On the phone**

1. Open your chat with Taskiem.
2. Read the bar at the top. Tap it to open your orders.
3. Look for the card called **Today's orders**. Tap **Open orders** to work on them.

**In chat**

The card and the bar are only in the Taskiem app. In WhatsApp, Telegram or Slack, type `orders today`. You get how many orders, how many are still open, and what they come to.

**What happens next:** the card comes by itself with the first order of the day, and its numbers change as orders move. The bar hides when no order is open. The money is what the orders come to, not what you have been paid.

**To undo it:** nothing changes when you look. You cannot turn off the card.

### See how a day went

**On the web**

1. Press the bell at the top of the page.
2. Find the message with the day's name, such as "Monday: 188 orders". Under it is, for example, "₦1,021,500 · 182 done · 4 cancelled".

**On the phone**

1. Open the notification with the day's name when it comes. Or open your chat with Taskiem and find that day's card, called, for example, **Monday's orders**.

**In chat**

If your WhatsApp, Telegram or Slack is linked to Taskiem, the message comes there by itself. You can also type `orders yesterday`.

**What happens next:** the message comes once, after your business's day ends. That is 10pm unless it was changed in Orders settings. It does not come if there were no orders that day.

**To undo it:** to stop getting it, choose **Only what needs me** in **Order notifications**.

## Every setting

### Order notifications

- **What it does:** decides how often Taskiem tells you about orders to accept and orders to finish.
- **Choices:** **Every order**, **Summaries when busy** or **Only what needs me**.
- **Starts as:** **Summaries when busy**.
- **When you change it:** it changes your own messages from then on. Nobody else's messages change.
- **Who can change it:** anyone who looks after orders, each for themselves.
- **Where:** on the web, **Settings**, **Notifications**, **Order notifications**. On the phone, **Settings**, **Just for you**, **Order notifications**. Not in chat.

**Every order**

- **What it does:** you get one message for each order, however many come. You also get the message at the end of the day.
- **Choose it if:** you have few orders, or you want to answer each one yourself.

**Summaries when busy**

- **What it does:** you get one message for each order until it is busy. Busy means more than 5 orders came to the business in the last 5 minutes. Then you get one summary instead, at most every 5 minutes. When it calms down you get one last summary, then one message for each order again. You also get the message at the end of the day.
- **Choose it if:** you have rush hours.
- You cannot change the 5 orders or the 5 minutes.

**Only what needs me**

- **What it does:** you get no message for each new customer's order, no message when an accepted order needs finishing, no summary, and no message at the end of the day. The app describes it as "No message for new orders. Money to send back and low stock still come".
- These still come, whichever you choose: orders from linked businesses, a customer who said yes to an order you sent that has since changed or can no longer be placed, and money to send back to a customer (owners and admins).
- **Choose it if:** someone else looks after the orders. If everyone at a place chooses it, the owner is still asked to accept each new order there, so that none is missed.

## Messages it sends

These come to you and your staff. None goes to a customer.

| Message | Who gets it | Does Order notifications change it |
| --- | --- | --- |
| "New order AD-3HZ8YY · ₦9,500", with "Open it to accept or decline." | Everyone who can accept orders | Yes. The owner is still told when nobody else would be |
| "AD-3HZ8YY is accepted and needs a rider" | The same people | Yes |
| "AD-3HZ8YY is accepted and is for delivery": say when you take it out | The same people | Yes |
| "AD-3HZ8YY is accepted and is to be collected": say when it is ready | The same people | Yes |
| A summary, such as "12 new orders · ₦184,000" and "9 accepted by themselves · 3 waiting" | The same people | Yes. Only with **Summaries when busy** |
| "Rivers Foods Ltd sent order P-7KM2QX": an order from a linked business | Everyone who looks after orders | No |
| "A customer said yes to an order changed since you sent it", or to one that cannot be placed now | Everyone who looks after orders | No |
| "Send back ₦5,000 for AD-3HZ8YY": a customer paid, but not in full in time, or paid after the order closed | Owners and admins | No |
| The end of the day, such as "Monday: 188 orders" | Everyone who looks after orders | Yes. Not with **Only what needs me** |

If the customer has already paid, the message says "is paid" in place of "is accepted".

**Where they come:** in the bell on the web, as a notification on a phone or browser you turned on, and in WhatsApp, Telegram or Slack if you linked it. The one about a customer's yes comes only in the bell and as a notification.

Someone who works only at certain places is not told about a customer's order at another place. Their end-of-day message counts only their places.

## If something goes wrong

**I am not told about new orders.** Check these, one by one:

1. Does your role include orders? If you do not see **Orders** in the menu, it does not. Ask an owner.
2. Is **Order notifications** on **Only what needs me**? Choose another.
   An owner who chose it is told only when nobody else at that place would be.
3. Is it busy? With **Summaries when busy**, the orders come together, up to 5 minutes later.
4. Is auto-accept on? Then nothing asks you to accept. You hear only that an accepted order needs finishing.
5. Did the order come to a place you do not work at?
6. On this phone or browser, are **Approvals** and **Orders and money** on? A new customer's order comes as an **Approvals** notification. Summaries and the end of the day come as **Orders and money**.

**I do not see Order notifications in Settings.** Your role does not include orders, or the Orders part of Taskiem is off for your business. On the phone, it is also missing when the phone could not reach Taskiem: check your internet and open **Settings** again.

**I still get a message for each order.** It is not busy. Summaries start only when more than 5 orders come in 5 minutes. Orders from linked businesses always come one by one.

**The summary says fewer orders than came.** You were already told about the ones that came before it got busy, so they are not counted again.

**My choice went back to the old one.** It was not saved, and you see why. Check your internet and choose again.

**I got no message at the end of the day.** There were no orders at your places, or your choice is **Only what needs me**.

**I do not see the Today's orders card.** It comes with the first order of the day. If your business turned off chat tools, it does not come.

## What it does not do

- It does not change what customers are told.
- One person cannot set it for another, and an owner cannot set it for all staff.
- It has no quiet hours. You cannot choose a time of day for it.
- It cannot be different for each place, each kind of order, or each device.
- It cannot be changed in chat.
- It cannot send you only big orders.
- It does not stop messages from customers or messages from linked businesses.
- It does not turn on notifications on your phone. That is a separate switch.

## Questions people ask

**Which one should I choose?** If you accept orders yourself, keep **Summaries when busy**. If someone else does it, choose **Only what needs me**.

**What counts as busy?** More than 5 orders to your business in 5 minutes.

**If I choose Only what needs me, will my staff stop getting messages too?** No. It is just for you.

**Will I miss an order if I choose Only what needs me?** Someone else at that place is told, and the order waits in **To accept**. If nobody else would be told, the owner is. An order nobody answers in 24 hours is declined.

**I am the owner and work alone. I chose Only what needs me and still hear of each order. Why?** Nobody else would be told, and only you can answer. Choose **Summaries when busy** to hear less when many come at once.

**Do my cashier and admin get a message when a customer orders?** Yes, unless they chose **Only what needs me**. If you limited them to some places, they hear only about those places' orders.

**When does the end-of-day message come?** After your business's day ends, which is 10pm unless you changed it in Orders settings.

**Does the end-of-day money mean I was paid that much?** No. It is what the orders come to, including any not yet paid. Cancelled orders are left out.

**Can I get the message by email?** This page covers the bell, phone notifications and the chat apps. Look at the rest of the **Notifications** page for email.

**Do customers know which one I chose?** No.

## Related

- Accepting and declining orders (`orders/accepting-and-declining`): what to do when an order comes.
- The Orders page (`orders/orders-page`): every order, by step.
- Moving an order on (`orders/moving-an-order-on`): what to do after an order is accepted.
- Orders settings (`orders/orders-settings`): auto-accept, and when the day ends.
- What customers are told (`orders/what-customers-are-told`): the messages your customers get.
