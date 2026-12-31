---
id: settings/plans-and-limits
title: Plans and limits
area: settings
also_called: [price of Taskiem, how much is Taskiem, Taskiem prices, subscription plans, Starter Trader, Growing Business, Enterprise and Regulated, plan limit reached, this plan allows at most, quota, what my plan includes, upgrade, no more text messages, runs at once]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: []
on: [web, chat]
sources: [deploy/plans.yaml, engine/billing/plans.go, engine/billing/service.go, engine/billing/change.go, engine/runtime/limits.go, engine/runtime/store.go, engine/runtime/containerstep.go, engine/whatsapp/usage.go, engine/sender/sender.go, engine/forms/followup.go, engine/embedsites/embedsites.go, engine/links/messages.go, engine/datatables/datatables.go, engine/access/access.go, api/limits.go, api/billing.go, api/trust.go, api/moderation.go, api/saved.go, api/pages_starters.go, api/datatables.go, api/order_batch.go, api/voice_allowance.go, api/whatsapp_voice.go, api/ai.go, api/chat_doors.go, web/src/pages/Billing.tsx, web/src/pages/Settings.tsx, web/src/lib/billing.ts, web/src/App.tsx]
verified: 983da2648
---

# Plans and limits

## What it is

A plan is what your business pays Taskiem for. There are three. Each has a price, and says how much of some things you can use.

This page has the prices, what each plan includes, every limit, and what happens when you reach one. How to pay, change or stop a plan is in "Your plan and paying for Taskiem" (`settings/billing`).

## When to use it

- You want to know what Taskiem costs before your free days end.
- Taskiem says "this plan allows at most", or that something is used up.
- A shop order will not accept, and you think your plan may be full.
- You want to know what a bigger plan would add.

## Words you will see

- **Plan**: what you pay Taskiem for, by the month or by the year.
- **Limit**: the most you can use of one thing on your plan.
- **Trial**: the first 14 days, free. You have everything in Growing Business.
- **Workflow**: a job Taskiem does by itself, step by step. Taking a shop order and paying a person are workflows too.
- **Run**: one time a workflow works. One shop order is one run. One payment is one run.
- **History**: the step by step record of a finished run.
- **WhatsApp template**: a message Taskiem sends somebody on WhatsApp who has not written in the last 24 hours. WhatsApp charges for these.
- **AI token**: how AI reading and writing is measured. A long request uses more tokens than a short one.
- **VAT**: the tax added to every price, 7.5%.

## Where to find it

- **Web, the plans and prices:** in the menu, open **Settings**, then **Billing**. **Plans** has a card for each plan. **Usage** shows what you have used.
- **Web, every limit of your business:** in the menu, open **Settings**, then **Secrets & settings**. Go down to **Plan limits**.
- **Phone:** the app has no page for this. Use a browser, or type `plan` in your chat with Taskiem in the app.
- **Chat:** type `plan` to see the name and price of your plan. Chat does not list limits.

## Who can use it

**An owner** sees **Billing**, with the prices. So does somebody with a role of your own that may manage billing.

**An owner, an admin, a builder, an operator, an approver, an auditor and a viewer** see **Secrets & settings**, with **Plan limits**. Nobody in the business can change a limit there. A cashier and a shift manager do not have it in their menu.

**Everybody in the business** can type `plan` in chat.

Plans and paying for Taskiem may not be on yet for every business. Where they are not, there is nothing to pay, and `plan` answers "There is nothing to pay on this Taskiem."

## How to

### See the plans and their prices

**On the web**

1. In the menu, open **Settings**, then **Billing**.
2. Go down to **Plans**. Each card has the price and a few of the limits.
3. For yearly prices, change **Billed** to **annually**.

**In chat**

Type `plan`. You see your own plan and its price by the month, not the others.

**What happens next:** nothing changes by looking. In the trial, pressing **Choose** and a plan's name makes a bill and opens the payment page.

**To undo it:** there is nothing to undo.

| | Starter Trader | Growing Business | Enterprise & Regulated |
| --- | --- | --- | --- |
| A month | ₦15,000 | ₦45,000 | ₦180,000 |
| A month, with VAT | ₦16,125 | ₦48,375 | ₦193,500 |
| A year | ₦150,000 | ₦450,000 | ₦1,800,000 |
| A year, with VAT | ₦161,250 | ₦483,750 | ₦1,935,000 |

A year costs the same as ten months.

### See your limits and what you have used

**On the web**

1. In the menu, open **Settings**, then **Billing**. **Usage** shows what is used of the main limits, such as "3 of 5,000".
2. For every limit, open **Settings**, then **Secrets & settings**, and go down to **Plan limits**.
3. **Value** is your limit. **In use** is what you have used, for the limits Taskiem counts there. 0 means no limit, except for **Minutes of your own programs a month**, where 0 means off.
4. **Reached lately** shows the limits you reached in the last days, with the day and how many times. It is there only if you reached one.

The tables under "Every setting" on this page give the number for each plan, with the name used in **Plan limits** in bold.

**In chat**

You cannot see limits in chat. Use the web.

**What happens next:** nothing changes by looking.

**To undo it:** there is nothing to undo.

### Get more than your plan allows

**On the web**

1. Look in **Reached lately** to see which limit it was.
2. For things you keep, such as saved things or pages, remove some you no longer use. There is room at once.
3. For things counted by the day or the month, wait for the next one, or move to a bigger plan.
4. To move, an owner opens **Settings**, then **Billing**, and presses **Upgrade to** and the plan's name. If a card is saved, Taskiem shows the price and asks before it charges it.

**In chat**

You cannot move to a bigger plan in chat. An owner does it on the web.

**What happens next:** the new limits work within about half a minute. What was refused before is not done by itself: do it again.

**To undo it:** an owner can go back to a smaller plan at the end of the time already paid for, if you use no more than it allows.

## Every setting

You do not change these one by one. Your plan sets them, and Taskiem can set another number for your business. **Plan limits** shows the real number for you.

### What each plan includes

- **What it does:** lets you use a part of Taskiem that not every plan has.
- **Choices:** the table below.
- **Starts as:** Growing Business, in the free trial.
- **When you change it:** a bigger plan opens its parts at once. To go to a smaller plan, first remove what it does not include.
- **Who can change it:** an owner, by changing the plan.
- **Where:** Settings, Billing, Plans.

| What | On the card | Starter Trader | Growing Business | Enterprise & Regulated |
| --- | --- | --- | --- | --- |
| Building workflows and pages with AI, and AI reading photos | **AI building** | Yes | Yes | Yes |
| Customers pay when they order on your shop page | **Payment when a customer orders** | Yes | Yes | Yes |
| Receiving money through Taskiem | **Receiving money with Taskiem** | Yes | Yes | Yes |
| Keeping your workflows in Git, a store for program files | **Git integration** | No | Yes | Yes |
| Staff sign in with your company's own sign-in service | **Single sign-on** | No | No | Yes |
| People are added and removed from your company's staff list | **SCIM provisioning** | No | No | Yes |
| Making roles of your own | **Custom roles** | No | No | Yes |
| Using your own encryption key | **Bring your own key** | No | No | Yes |
| Putting Taskiem inside your own product | **Embedding and partner API** | No | No | Yes |
| Your own web address for Taskiem inside your product | **White-label domains** | No | No | Yes |

Selling, invoices, stock, money, staff, linked businesses and schools are on every plan.

### Limits on work happening at the same time

- **What it does:** says how many runs can work at the same moment, and how many can wait behind them.
- **Choices:** the table below.
- **Starts as:** 25 at once and 5,000 waiting, in the trial.
- **When you change it:** with a bigger plan, what was waiting starts by itself.
- **Who can change it:** an owner, by changing the plan.
- **Where:** Settings, Billing, Usage: **Runs running now** and **Runs queued**.

| Limit | Name in Plan limits | Starter Trader | Growing Business | Enterprise & Regulated |
| --- | --- | --- | --- | --- |
| Working at once | **Automatic jobs at work at once** | 5 | 25 | No limit |
| Waiting behind them | **Automatic jobs waiting** | 1,000 | 5,000 | 100,000 |
| Started in a day or a month | **Automatic jobs a day**, **Automatic jobs a month** | No limit | No limit | No limit |

**What counts:** only a run doing something right now. A shop order waiting for you, or a payment waiting for an OK, does not take a place. You can have as many open shop orders as you like on every plan.

**What happens when it is full:** nothing is lost, but new work waits its turn.

- A new shop order still comes in, and the customer reads "We have your order". It shows under **To accept**, but you get no message about it yet, and **Accept** answers "It is still being set up. Try again in a minute."
- A payment to a person is not made. You read "Nothing was paid yet: your OK did not reach the payment. Confirm it again in a moment."
- As soon as one job finishes, the next starts by itself. Then you can accept the order, or confirm the payment again. This mostly takes a few seconds.

When the waiting line is full too, new work is refused.

### Limits by the month or the day

- **What it does:** says how many messages, minutes and AI you can use in a month, or in a day for linked businesses.
- **Choices:** the table below.
- **Starts as:** what Growing Business has, in the trial.
- **When you change it:** a bigger plan gives you its number at once. What you used this month still counts.
- **Who can change it:** an owner, by changing the plan.
- **Where:** Settings, Billing, Usage, and Settings, Secrets & settings, Plan limits.

| Limit | Starter Trader | Growing Business | Enterprise & Regulated | What happens past it |
| --- | --- | --- | --- | --- |
| Text messages to customers in a month (**SMS to customers a month**) | 1,000 | 1,000 | No limit | No more texts go, except codes. Email and WhatsApp still go. |
| WhatsApp templates in a month (**WhatsApp messages Taskiem starts, a month**) | 500 | 2,000 | 100,000 | Marketing messages are held back. The rest still go, and each costs ₦11, before VAT, on the next bill that renews your plan. |
| AI in a month (**Taskiem's AI help a month**) | 500,000 tokens | 2,000,000 | 50,000,000 | AI stops until next month. You can still do everything by hand. On Enterprise it goes on, and each extra million tokens is billed at ₦15,000, before VAT. |
| Voice minutes in a month (**Minutes of voice a month**) | 600 | 1,500 | No limit | What staff say with the microphone, or to Taskiem on WhatsApp or Telegram, is kept but not read: play it and fill it in by hand. In the **Taskiem** chat in the app, type instead. Typing by voice stops too. |
| Messages to forms left half-filled in a month (**Reminders of orders left unfinished, a month**) | 1,000 | 1,000 | No limit | No more of them are sent. |
| Messages to linked businesses in a day (**Messages to linked businesses a day**) | 1,000 | 2,000 | No limit | The next message is refused until tomorrow. |
| Shop orders, and bookings, in a month (**Shop orders a month**, **Bookings a month**) | No limit | No limit | No limit | Where Taskiem set a number for you, your forms stop taking orders until next month, and every owner is told. |
| Minutes of your own programs in a month (**Minutes of your own programs a month**) | Not included | Not included | 3,000 | That step of the workflow fails. |

Voice months start at midnight in Nigeria. The other months and the day start at 1am in Nigeria.

A business that Taskiem has not verified has its own daily limit of orders. It is in "Checks by Taskiem" (`shop/checks-by-taskiem`).

### Limits on what you keep

- **What it does:** says how many of a thing you can have in Taskiem at one time.
- **Choices:** the table below.
- **Starts as:** what Growing Business has, in the trial.
- **When you change it:** a bigger plan makes room at once. You cannot move to a smaller plan while you have more than it allows. Pages are different: you keep the ones you have, and cannot add more.
- **Who can change it:** an owner, by changing the plan.
- **Where:** Settings, Secrets & settings, Plan limits.

| Limit | Starter Trader | Growing Business | Enterprise & Regulated | What happens past it |
| --- | --- | --- | --- | --- |
| Workflows (**Workflows**), with those Taskiem made for you, such as Orders | 10 | No limit | No limit | You cannot add another. |
| Products and services on your shop page (**Products and services in your shop**) | 2,000 | 2,000 | No limit | You cannot publish the page. Products added later are left off it. |
| Saved things: accounts, people, places, files (**Saved things**) | 5,000 | 10,000 | 100,000 | You cannot save another. |
| Data tables you make (**Tables**) | 10 | 50 | 20 | You cannot add another. |
| Columns in one table (**Columns in one table**) | 50 | 50 | 50 | You cannot add another. |
| Pages you make, drafts counted (**Pages**) | 10 | 50 | No limit | You cannot add another. |
| Websites that show your shop or forms (**Websites that show your shop or forms**) | 10 | 10 | 10 | You cannot add another. |
| Days a finished run's history is kept (**Days a finished job's history is kept**) | 7 | 30 | 2,555 (7 years) | Older history is removed. The orders, invoices and money records themselves are not removed by this. |
| Secrets and connections (**Secrets**, **Connections**) | No limit | No limit | No limit | |

Tables that Taskiem keeps itself, such as Money log and Stock items, do not count.

### Limits for technical people

Most businesses never meet these. They matter if another computer system sends work into Taskiem, or if you build long workflows.

- **What it does:** protects your business from too much arriving at once.
- **Choices:** the table below.
- **Starts as:** what Growing Business has, in the trial.
- **When you change it:** the new numbers work within about half a minute.
- **Who can change it:** an owner, by changing the plan.
- **Where:** Settings, Secrets & settings, Plan limits.

| Limit | Starter Trader | Growing Business | Enterprise & Regulated | What happens past it |
| --- | --- | --- | --- | --- |
| Messages from other systems each second (**Incoming messages a second**) | 5 | 25 | 250 | They are kept, and wait their turn. |
| Arriving together in a rush (**Incoming messages in one rush**) | 25 | 125 | 1,250 | The same. |
| The most each second (**Most incoming messages a second**) | 20 | 75 | 500 | They are refused. The other system must send them again. |
| The most in a rush (**Most incoming messages in one rush**) | 100 | 300 | 2,000 | The same. |
| Largest message from another system (**Largest incoming message, in bytes**) | 1 MB | 1 MB | 1 MB | It is refused. |
| Steps in one run (**Steps in one automatic job**) | 10,000 | 50,000 | 100,000 | The run fails. |
| Your own programs at the same time (**Your own programs at work at once**) | 2 | 2 | 2 | The next one waits. |

## Messages it sends

- **When your shop has taken all the orders or bookings of the month**, where a number is set: every owner is told "Orders on your page are paused". The message says why, and that you can change plan.
- **When any other limit is reached:** Taskiem sends no message. The person who tried reads why on their screen. **Reached lately** keeps some of them.
- **Your customers** are not told that you reached a limit. When texts are used up, a customer with no email or WhatsApp hears nothing, so tell them yourself.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "this plan allows at most" a number, then a name such as "workflows" or "tables" | You have as many as your plan allows. | Remove one you do not use, or an owner moves to a bigger plan. |
| "this plan allows at most" a number, "and this would make" a number "more" | The ready-made page you chose needs more room than you have. | Remove some, or move to a bigger plan. |
| "this plan allows at most" a number "columns per table" | The table is full. | Delete a column you do not use. |
| "You can keep up to" a number "saved things. Remove one you no longer use first." | Saved things are full. | Remove some old ones. |
| "your plan shows up to" a number "products and services, and the page has" a number | The page has too many to publish. | Hide some. |
| "too many sites: your plan allows" a number | Your shop is on as many websites as it may be. | Remove one. |
| "this plan allows at most" a number "messages to linked businesses a day" | The day's messages are used up. | Write again tomorrow. |
| "It is still being set up. Try again in a minute.", again and again | Many jobs are working at this moment, as many as your plan allows. Or Taskiem has not been paid. | Wait a few minutes and press **Accept** again. Look at the bar at the top of the web pages too. |
| "Nothing was paid yet: your OK did not reach the payment. Confirm it again in a moment." | The payment may be waiting its turn for the same reason. Nothing was paid. | Wait a few minutes, then confirm it again. |
| "SMS not sent: plan allowance used." | This month's text messages are used up. | Send the link yourself, or use email. |
| "This month's AI budget is used up: type the details in.", or the same with "build the workflow on the canvas instead" | This month's AI is used up. | Do it by hand, or wait for next month. |
| "This month's AI allowance is used up, so I can't read that question." | The same, in chat. | The other words in chat still work. |
| "This business has used its voice minutes for the month. Please type your message." | This month's voice is used up. | Type it. |
| "Over this month's voice: play it and fill it in" | The recording was kept but not read. | Play it, and type what was said. |
| "the Starter Trader plan does not include" a thing "; upgrade on the Billing page" | Your plan does not have that part. | Use another way, or move to a plan that has it. |
| "the business's plan does not include AI, which AI steps need; change plan under Billing" | A workflow needs AI, and your plan has none. | Move to a plan that has it. |
| a number "runs are already queued, the most this plan allows; retry once they have started" | Too much is waiting. | Finish open work, then try again. |
| "container steps are not part of this plan (container_minutes_monthly is 0)" | Running your own programs is not in your plan. | Only Enterprise & Regulated has it. |
| "Your Taskiem plan is unpaid, so your reports and automations are paused. …" | It is not a limit. Taskiem is not paid for. Nothing was done, and no money moved. | An owner opens **Settings**, then **Billing**, and pays. |

**I can't see Billing in the menu.** Only an owner has it. Ask an owner, or type `plan` in chat.

**I can't see Plan limits.** Open **Settings**, then **Secrets & settings**, and go to the bottom of the page. A cashier and a shift manager do not have it in their menu.

## What it does not do

- It does not warn you when you are close to a limit. Look at **Usage**.
- It does not sell one more of a single thing, such as extra text messages. You move to a bigger plan.
- It does not delete what you have when you reach a limit.
- Chat does not show limits, and the phone app has no page for them.

## Questions people ask

**How much is Taskiem?** ₦15,000 a month for Starter Trader, ₦45,000 for Growing Business and ₦180,000 for Enterprise & Regulated. VAT of 7.5% is added to each.

**Is there a free plan?** No. The first 14 days are free, with everything in Growing Business.

**Does the price go up when I add staff?** No plan has a price for each person or a limit on staff.

**Does Taskiem take a part of each sale on top of this?** That is not part of the plan. Fees on payments are in "Fees" (`money/fees`).

**Do counter sales and invoices count as runs?** Recording a counter sale or making an invoice does not. A shop order and a payment to somebody do, but only while Taskiem is working on them, not while they wait for you.

**Which plan has more text messages?** Starter Trader and Growing Business have the same, 1,000 a month. Enterprise & Regulated has no limit.

**Why does Enterprise & Regulated have fewer tables than Growing Business?** Its number is 20 today, and Growing Business has 50. Count your tables before you move.

**In a school, do we need a special plan?** No. Schools are on every plan. Text messages to families count in the month's texts.

**We are on a plan with another name. Where is it?** These three are the ones offered today. **Settings**, **Billing** shows the plan you are on.

## Related

- Your plan and paying for Taskiem (`settings/billing`): choosing, paying, changing and stopping.
- What your business uses (`settings/what-your-business-uses`): turning parts on and off, which does not change the price.
- Checks by Taskiem (`shop/checks-by-taskiem`): the daily limit before your business is verified.
- Fees (`money/fees`): what payments cost.
- Orders (`orders/orders-page`): finishing and accepting orders.
