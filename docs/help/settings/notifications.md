---
id: settings/notifications
title: Notifications
area: settings
also_called: [alerts, the bell, push notifications, stop messages, too many messages, turn off notifications, quiet hours, quiet times, mute, sound, email me, daily money summary, monthly money email, notify me on this phone, notify me on this device, not getting notifications, phone not ringing]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone]
sources: [web/src/pages/NotificationSettings.tsx, web/src/pages/ChatPush.tsx, web/src/Bell.tsx, web/src/App.tsx, web/src/lib/notifications.ts, web/src/lib/push.ts, web/src/lib/chatNotify.ts, web/src/lib/orderDay.ts, mobile/lib/app/notify.dart, mobile/lib/screens/signed_in.dart, mobile/lib/main.dart, api/notifications.go, api/push.go, api/bills.go, api/links.go, api/link_chat.go, api/customer_chat.go, api/staff_tasks.go, api/desk_work.go, api/whatsapp_approvals.go, api/chat_changes.go, engine/notices/notices.go, engine/push/push.go, engine/alerts/people.go, engine/alerts/owners.go, engine/alerts/tellpeople.go, engine/moneydigest/moneydigest.go, engine/db/migrations/00446_push_everywhere.sql]
verified: 5f690ee3e
---

# Notifications

## What it is

Taskiem tells you things in four places: the bell on the web, your phone or browser, the chat you linked (WhatsApp, Telegram or Slack), and email.

The bell shows everything that is for you. This page is where you choose what you hear beyond the bell.

Your choices are yours alone, for the business you are in. They change nothing for anybody else, and nothing your customers get.

## When to use it

- You want your phone to tell you when a customer writes.
- Your phone does not stop ringing.
- You are not hearing about orders or approvals.
- You do not want other people to read a message on your locked screen.
- You want yesterday's money on WhatsApp every morning.

## Words you will see

- **The bell**: the list of notifications at the top on the web. Its number counts what you have not read, and what waits for your yes or no.
- **Approval**: something that waits for your yes or no, such as a payment.
- **Run**: one time that an automatic job, called a workflow, did its work.
- **Things to put right**: what only the business can fix, such as a website address that stopped working.
- **Device**: a phone or a browser where you turned notifications on.
- **For You**: notifications about chats with businesses you buy from, not about your own business.

## Where to find it

- **Web:** in the menu, choose **Settings**, then **Notifications**. Or press the bell, then **How you hear beyond the app**.
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. Under **This phone**, tap **Notifications**. How you hear about orders is its own row, **Order notifications**, under **Just for you**.
- **Chat:** there is no notification setting in chat.

The phone app has no bell. **Today** shows what needs you.

## Who can use it

Everybody, each for themselves. An owner cannot change a staff member's notifications.

**Money summaries** shows only to people who can see invoices. **Order notifications** shows only to people who look after orders, when the business has orders turned on.

Phone notifications, WhatsApp, Telegram, Slack and email may not be on yet for every business.

## How to

### Get notifications on your phone or computer

**On the web**

1. Choose **Settings**, then **Notifications**.
2. Go to **Notifications when Taskiem is closed**.
3. Turn on **Notify me on this device**, and allow it when your browser asks.

On an iPhone, first add Taskiem to your Home Screen: tap Share, then **Add to Home Screen**. Then open it from there.

**On the phone**

1. Open **Settings**, then **Notifications** under **This phone**.
2. Turn on **Notify me on this phone**, and allow it when the phone asks.

The app also asks you once after you first sign in: "Get a notification when a business or customer writes?" Tap **Yes** or **Not now**.

**What happens next:** the web says "Notifications are on for this device". Taskiem now tells you there, even when it is closed. If the device is off, it gets what came in the last 12 hours when it is on again.

**To undo it:** turn the same switch off. Signing out also stops it.

### Choose what a device tells you

**On the web**

1. Choose **Settings**, then **Notifications**.
2. Under **What this device tells you**, turn each kind on or off.
3. For another phone or browser, go to **Your other devices** and press **What it tells you**.

**On the phone**

1. Open **Settings**, then **Notifications**.
2. Under **What this phone tells you**, turn each kind on or off.

**What happens next:** it holds at once, on that device only. The bell still shows everything.

**To undo it:** turn the kind on again.

### Hear less on a busy day

There are no quiet times in Taskiem: you cannot set hours when it is silent. Use your phone's own "do not disturb" for the night. To hear less:

**On the web**

1. Choose **Settings**, then **Notifications**.
2. Under **Order notifications**, choose **Summaries when busy** or **Only what needs me**.
3. Turn off the kinds you do not need.

**On the phone**

1. Open **Settings**. Under **Just for you**, tap **Order notifications** and choose.
2. Open **Notifications** and turn off the kinds you do not need.

**What happens next:** you hear less. Your orders and approvals are all still in Taskiem.

**To undo it:** choose **Every order**, and turn the kinds on again.

### Stop a phone or browser you no longer use

**On the web**

1. Choose **Settings**, then **Notifications**.
2. Under **Your other devices**, press **Remove** beside it. It goes at once, with no question.

**On the phone**

1. Open **Settings**, then **Notifications**.
2. Under **Your other devices here**, tap **Remove**. For chats with businesses you buy from, look under **Your devices for You**.

**What happens next:** the web says "Device removed". That device gets no more notifications for this business. **It is still signed in.** For a lost phone, sign it out too.

**To undo it:** turn notifications on again on that device.

### Get yesterday's money every morning

You need to be able to see invoices, and to have linked WhatsApp or Telegram.

**On the web**

1. Choose **Settings**, then **Notifications**.
2. Under **Money summaries**, tick **Daily money summary**. For last month's money by email, tick **Monthly money email**.

**On the phone**

This is not in the phone app. Set it on the web.

**What happens next:** it says "Saved". The next summary comes after 08:00, if money moved the day before or a bill is nearly due.

**To undo it:** untick it.

### Read the bell

**On the web**

1. Press the bell at the top.
2. Press a line to open what it is about. That marks it read.
3. To clear them all, press **Mark all read**.

**On the phone**

There is no bell. Open **Today** to see what needs you.

**What happens next:** the number on the bell goes down. Approvals stay in the number until somebody answers them.

**To undo it:** you cannot mark a line unread. It stays in the list.

## Every setting

The first six are only on the web. They are for this business, and for you alone.

### Automatic jobs that fail

- **What it does:** tells you when an automatic job failed, or needs a person to check it.
- **Choices:** **On WhatsApp or Telegram**, **By email**, each on or off.
- **Starts as:** both on.
- **When you change it:** it holds from the next failure. You hear at most once an hour about the same workflow. Email comes only if it did not go to your chat.
- **Who can change it:** owners. Nobody else has these boxes, because only owners are sent it. Whoever started or published the job sees it in the bell.
- **Where:** web only. **Settings**, **Notifications**.

### Things to put right

- **What it does:** tells you when something needs fixing, such as a website address, a connection or stock that is low.
- **Choices:** **On WhatsApp or Telegram**, **By email**, each on or off.
- **Starts as:** both on.
- **When you change it:** it holds from the next one. Email comes only if it did not go to your chat, and only to an email you have confirmed.
- **Who can change it:** everybody. Most of these go to owners. Some go to the one person they are for, such as somebody asked to look into missing money.
- **Where:** web only. **Settings**, **Notifications**.

### Jobs you started that finish

- **What it does:** tells you when an automatic job you started yourself has finished.
- **Choices:** **On WhatsApp or Telegram**, **By email**, each on or off.
- **Starts as:** both off. The bell still shows it.
- **When you change it:** it holds from the next one.
- **Who can change it:** everybody.
- **Where:** web only. **Settings**, **Notifications**.

### Changes you make

- **What it does:** sends you a line on your own chat when you change a price, stock, a service or an order. Changes made together come as one message.
- **Choices:** **On your chat**, on or off. There is no email.
- **Starts as:** on.
- **When you change it:** it holds from the next change. It tells you of your own changes only.
- **Who can change it:** everybody.
- **Where:** web only. **Settings**, **Notifications**.

### Daily money summary

- **What it does:** sends yesterday's money to your WhatsApp or Telegram, from 08:00. If your business has online selling (E-commerce) on, it comes from 07:00 with the morning's work.
- **Choices:** on or off.
- **Starts as:** on for owners, off for everybody else.
- **When you change it:** it holds from the next morning. On a day when no money moved and no bill is due, nothing comes.
- **Who can change it:** anyone who can see invoices.
- **Where:** web only. **Settings**, **Notifications**, **Money summaries**.

### Monthly money email

- **What it does:** emails you last month's money on the 1st, from 09:00.
- **Choices:** on or off.
- **Starts as:** on for owners, off for everybody else.
- **When you change it:** it holds from the next month. It goes to the email on your account, so check that the email is right.
- **Who can change it:** anyone who can see invoices.
- **Where:** web only. **Settings**, **Notifications**, **Money summaries**.

### Order notifications

- **What it does:** chooses how often you hear of new orders.
- **Choices:** **Every order**, **Summaries when busy**, **Only what needs me**.
- **Starts as:** **Summaries when busy**.
- **When you change it:** it holds at once, for you only.
- **Who can change it:** anyone who looks after orders.
- **Where:** web: **Settings**, **Notifications**. Phone: **Settings**, **Just for you**.

### Show a notification while this tab is in the background

- **What it does:** shows a notice when a business writes to you while Taskiem is open behind another tab.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it holds at once, in this browser only. A chat you muted shows nothing.
- **Who can change it:** everybody.
- **Where:** web only. **Settings**, **Notifications**, **Chat on this computer**.

### Play a short sound for a new message

- **What it does:** plays a sound when a new message comes while Taskiem is open.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it plays once so that you can hear it. It holds in this browser only.
- **Who can change it:** everybody.
- **Where:** web only. **Settings**, **Notifications**, **Chat on this computer**.

### Notify me on this device

- **What it does:** sends notifications to this phone or browser, even when Taskiem is closed. On the phone it is called **Notify me on this phone**.
- **Choices:** on or off.
- **Starts as:** off, until you say yes.
- **When you change it:** it holds at once, for this device and this business. You can have 10 devices for each business. A new one after that takes the place of the one used least.
- **Who can change it:** everybody.
- **Where:** web: **Settings**, **Notifications**, **Notifications when Taskiem is closed**. Phone: **Settings**, **Notifications**.

### Show what the message says

- **What it does:** shows the words in the notification.
- **Choices:** on or off. Off, it says only that something came, such as "A customer wrote" or "Something needs you".
- **Starts as:** on. **Turn it off if other people see your locked screen.**
- **When you change it:** it holds from the next notification, on this device only.
- **Who can change it:** everybody.
- **Where:** under **Notify me on this device** (web) or **Notify me on this phone** (phone), when that is on.

### What this device tells you

- **What it does:** chooses the kinds that come to this phone or browser.
- **Choices:** each on or off.
  - **Businesses you work with**: messages from linked businesses.
  - **Customers**: when a customer writes.
  - **Orders and money**: new orders, bills, payments and reminders, and a task or a delivery given to you.
  - **Approvals**: when something waits for your yes or no.
  - **Alerts**: everything else in the bell.
- **Starts as:** all on for owners and admins. For everybody else, all on except **Alerts**.
- **When you change it:** it holds at once, on that device only.
- **Who can change it:** everybody. You do not see a kind your role has nothing to do with.
- **Where:** web: **What this device tells you**. Phone: **What this phone tells you**.

### Chats with businesses

- **What it does:** tells this phone when a business you buy from answers you on **You**, also while you work in your own business.
- **Choices:** on or off.
- **Starts as:** off, until you turn it on or say yes on **You**.
- **When you change it:** it holds at once, on this phone.
- **Who can change it:** everybody.
- **Where:** phone: **Settings**, **Notifications**, under **For You**. The rest of your own notifications are set on **You**.

## Messages it sends

| What happened | Who is told | Bell | Phone or browser, if on | Your linked chat | Email |
| --- | --- | --- | --- | --- | --- |
| A customer writes | Those who look after orders. If there are none, the owner | Yes | **Customers** | No | No |
| A linked business writes | Those who can chat with linked businesses | Yes | **Businesses you work with** | Yes | No |
| Something needs an OK | Those who can give it | Yes | **Approvals** | Yes | No |
| A bill comes | Those who can manage invoices and linked businesses | Yes | **Orders and money** | Yes | No |
| A task or a delivery is given to you | You | Yes | **Orders and money** | Yes | No |
| A run failed | Owners, and whoever started or published it | Yes | **Alerts** | Owners only | Owners, if not on chat |
| A run you started finished | You | Yes | No | If you ticked it | If you ticked it |
| Your Taskiem plan is due, unpaid or paid | Owners | Yes | **Alerts** | If **Things to put right** is ticked for chat | Only when it is not paid, or was late |
| An API key ends within 7 days, or stopped because its maker left | Owners | Yes | **Alerts** | If you ticked it | If you ticked it, and it did not go to your chat |
| You have not written to Taskiem on WhatsApp or Telegram for 83 days | You | Yes | **Alerts** | Yes | If you ticked it, and it did not go to your chat |
| A setup problem | Mostly owners | Yes | **Alerts** | If you ticked it | If you ticked it, and it did not go to your chat |

Only the rows about runs and setup problems follow the boxes at the top of the page. To hear less about the others, change what your device tells you, or mute the chat. **Muting a chat holds for everybody in your business**: nobody is told of new messages there, in the bell either. Messages on your linked chat about bills, tasks and approvals cannot be turned off.

Changing a setting sends nothing to anybody.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Your browser has blocked notifications from Taskiem. Allow them in the browser's settings for this site, then come back." or "Notifications are blocked for Taskiem in this browser." | You, or somebody, pressed Block before. Open the browser's settings for this site, allow notifications, then turn the switch on. |
| "Blocked in the phone's settings" | Tap **Open the phone's settings**, allow notifications for Taskiem, then come back. |
| "This phone cannot get them" | The phone has no Google services. Link WhatsApp or Telegram, and Taskiem tells you there. |
| "This browser cannot send notifications when Taskiem is closed." | Use another browser, or the phone app. |
| "To get notifications on an iPhone, add Taskiem to your Home Screen first" | Tap Share, then **Add to Home Screen**, and open Taskiem from there. |
| "Notifications could not be turned on. Try again in a moment." | Check your internet, then try again. |
| **Notifications when Taskiem is closed**, or **Notifications** on the phone, is not there | Phone and browser notifications are not on yet for your Taskiem. Use your linked chat. |
| You are not told of tasks or deliveries on your phone | Turn on **Orders and money** under **What this phone tells you**. |
| Notifications stopped on one device | You signed out there, or it could not be reached for three days. Turn the switch on again. |
| You hear on one phone and not another | Each phone and browser is turned on by itself. |
| You work in two businesses and only one tells you | Notifications are for each business. Switch to the other and turn them on. |
| No daily summary | You have no linked WhatsApp or Telegram, no money moved, or the money part of Taskiem is off for your business. |
| You ticked **By email** and no email comes | Your email is not confirmed yet, or the message went to your linked chat. |

## What it does not do

- It has no quiet hours.
- An owner cannot turn on, turn off or see a staff member's notifications.
- It does not choose a sound for each kind.
- It does not change what your customers are sent.
- It does not send you the bell's list by email.

## Questions people ask

**How do I stop notifications at night?**
Taskiem has no quiet hours. Use your phone's own "do not disturb", or turn off **Notify me on this phone** and turn it on in the morning.

**If I turn off a kind, will I miss an order?**
No order is lost. It is in **Orders** and in the bell. You only do not hear it on that device.

**Who is told when a customer orders?**
Everybody who looks after orders, each as they chose in **Order notifications**.

**Can other people read my customers' messages on my locked phone?**
Turn off **Show what the message says**. Then it says only "A customer wrote".

**Why does my cashier not hear about the tasks I give her?**
On her phone, **Alerts** starts off. She can turn it on. If she linked WhatsApp, Telegram or Slack, the task goes there too.

**Can I get my alerts by SMS?**
No. This page has no SMS.

## Related

- Order notifications (`orders/order-notifications`): the three choices, and who is told of an order.
- Your own notifications (`you/your-notifications`): what your own side, **You**, tells you.
- Link your WhatsApp (`settings/link-whatsapp`): needed to hear on WhatsApp.
- Link your Telegram (`settings/link-telegram`): needed to hear on Telegram.
- App lock and phones (`settings/app-lock-and-phones`): sign out a lost phone.
- Your account (`settings/your-account`): the email these go to.
