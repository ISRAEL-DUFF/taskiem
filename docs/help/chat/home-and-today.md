---
id: chat/home-and-today
title: Home and Today
area: chat
also_called: [home page, dashboard, front page, today tab, my day, morning view, bottom bar, tabs, needs you, money in today, best hour, orders today, what is waiting for me, finish setting up, running for you, no connection]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Home.tsx, web/src/pages/ChatMenu.tsx, web/src/pages/MoneyParts.tsx, web/src/pages/Approvals.tsx, web/src/pages/SignInWay.tsx, web/src/App.tsx, web/src/ui.tsx, web/src/lib/home.ts, web/src/lib/time.ts, web/src/lib/orders.ts, web/src/lib/onboarding.ts, web/src/lib/areas.ts, mobile/lib/main.dart, mobile/lib/screens/home_tabs.dart, mobile/lib/screens/sign_in_way.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/menu_card.dart, mobile/lib/chat/approve.dart, mobile/lib/chat/pages_page.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/chats.dart, api/chat_actions.go, api/onboarding.go, api/approvals.go, api/forms.go, api/areas.go, api/server.go, engine/access/access.go]
verified: 32c4c5d3b
---

# Home and Today

## What it is

One page that shows how your business is doing today: the money that came in, the orders, what is waiting for you, and what Taskiem is doing by itself. On the web it is called **Home**. On the phone it is the **Today** tab. They show the same things, with a few that are only on the phone.

This page also explains the bar of tabs along the bottom of the phone app.

## When to use it

- You open Taskiem in the morning and want to know what needs you.
- You want to see how much came in today, and if it is a good day or a slow one.
- You want to approve a payment, answer an order or match a payment without looking for the page.
- You want to do something quickly, such as record a sale, and do not know where it is.
- You wonder what the tabs at the bottom of the app are for.

## Words you will see

- **Money in today**: money that came in today, from every way you are paid. It is not the same as today's sales: a customer who pays an old invoice today is counted here.
- **Money out**: money that left today.
- **To match**: payments that came in and are not yet put on an invoice or an order.
- **waiting for you**: orders you have not accepted yet, orders whose price changed, and refunds you still have to send. It counts older orders too, not only today's.
- **Needs you**: the list of things that wait for you.
- **Workflow**: a job you set up once and Taskiem does by itself, such as reminding customers who owe.
- **Live**: a workflow that is switched on. On the money card, **Live** means the figure is kept fresh while the page is open.
- **Jobs done this week** (**Jobs this week** on the phone): how many times your workflows started in the last 7 days. "1 needs a look" means one failed.
- **Activity**: the last jobs, each with how it ended, such as "finished", "failed" or "is waiting".
- **A usual Thursday**: the average of the same day of the week over the last 4 weeks, up to the same hour.

## Where to find it

- **Web:** in the menu, choose **Home**. It is also what opens when you sign in.
- **Phone:** tap the **Today** tab at the bottom, the second one. The app itself opens on **Chats**.
- **Chat:** there is no Home in chat. In your chat with Taskiem, type `how did we do today`, `orders`, `approvals`, `status` or `my tasks` for one part of it.

## Who can use it

Everyone on the team has it, but each person sees only the parts their role may see.

| Part | Who sees it |
| --- | --- |
| The money card, and money to match | Owner, admin, shift manager, cashier, operator, auditor, viewer. **Money and invoices** must be on. |
| Orders today, and orders waiting | Owner, admin, shift manager and cashier. **Orders** must be on. Only an owner and an admin see refunds that wait. |
| Jobs this week, Activity | Everyone except a cashier |
| Workflows that run for you | Everyone except a cashier and a shift manager |
| Payments and other requests to approve | An approver, and an owner or an admin, for the requests they may decide |
| A form to fill in | The person or the role it was sent to. An owner sees every role's. |
| Staff in now (phone) | Owner and admin |
| Finish setting up | Everyone, until it is finished or hidden |

If **Money and invoices** is off, an owner or an admin still sees **Money in today**, counted from shop orders paid today only.

On the web, a shift manager and a cashier also see the heading **Running for you** with nothing under it.

Two roles never see Home. A person with only the **Gate** role sees only the gate page, and a person with only the **Sales person** role sees only their orders on the desk.

An owner turns parts of Taskiem on or off on the web, in **Settings**, **What your business uses**.

## How to

### See how today is going

**On the web**

1. In the menu, choose **Home**.
2. Read **Money in today**. Under it is how the day compares, such as "₦25,000 ahead of a usual Thursday", then the number of payments, **Money out** and **To match**.
3. Find **Today** for **Orders today** and how many are waiting for you, **Best hour** with what that hour brought in, and **Jobs done this week**.
4. Press the amount to open Money. Press **Orders today** to open Orders.

On a computer, Home also has these. You see the ones your role may:

- **Orders now**: how many open orders are at each step, such as to accept or with a rider. Press one to see them.
- **Money, last 7 days**: what came in, with a bar for each day.
- **Owed to you**: how much customers owe you, and the first four of them. **See all** opens the rest.

**On the phone**

1. Tap the **Today** tab.
2. Read **Money in today**. Under it is how the day compares, such as "₦25,000 ahead of a usual Thursday". The line shows the money through the day, and the dotted line is a usual day.
3. Go down to **Today** for **Orders**, **Best hour** with what that hour brought in, and **Jobs this week**.
4. Tap the green part to open Money. Tap **Orders** to open them.

**In chat**

1. In your chat with Taskiem, type `how did we do today`.
2. Taskiem answers with the day's sales, such as "Sales today: ₦330,500, up 5% on last Wednesday". It counts what you sold, with accepted orders and invoices you sent, so it can differ from **Money in today**.

**What happens next:** while the page is open, the money and the orders are read again every 30 seconds. On the phone you can also pull the page down.

**To undo it:** there is nothing to undo. You are only looking.

### Do what is waiting for you

**On the web**

1. In the menu, choose **Home** and find **Needs you**. The number beside it is how many things wait.
2. Press the one you want:
   - **Fill in**: a form somebody in the business sent to you or your role.
   - **Match** and an amount: a payment with no invoice yet. It opens **To match**.
   - **Open**: an order to accept or decline, or a refund to send.
   - A request to approve: see the next task.

**On the phone**

1. Tap the **Today** tab and find **Needs you**.
2. Tap the line: a form, a payment to match, or an order or a refund. Each opens here in the app.
3. If your business uses voice, "Taskiem has 2 questions" opens what you said that Taskiem could not finish. A note you left for today shows here too.

**In chat**

Type `orders` for the orders that are open. A form and a payment to match have no command of this kind.

**What happens next:** when you finish one, it leaves the list. Up to 5 approvals and 3 of each other kind show. The number counts them all.

**To undo it:** each thing is undone on its own page.

### Approve a request from Home

Approving a payment sends money. Check the name and the account first. If you see "First payment to this account", call the person and check the number with them.

**On the web**

1. In the menu, choose **Home**. Under **Needs you**, press **Approve** beside the request.
2. Read who is paid, how much and which account.
3. Write a comment if you like, then press **Confirm**. If it asks for your passkey or a code, give it there.

To reject, press **See all** instead and choose **Reject** on the Approvals page.

**On the phone**

1. Tap the **Today** tab. Under **Needs you**, tap **Approve** beside the request.
2. Read it, then tap **Approve**. Your phone may ask for your fingerprint, your face or a code. **Not now** leaves it waiting.

Tapping the line itself opens the Approvals page in your browser. To say no in the app, press **Reject** on the request in your chat with Taskiem.

**In chat**

1. Type `approvals`.
2. Press **Approve** or **Reject** on the request.

**What happens next:** the web says "Decision recorded" and the phone shows "Approved". The job goes on. If others must approve too, it waits for them.

**To undo it:** a decision cannot be taken back.

### Do something from "What would you like to do?"

**On the web**

1. In the menu, choose **Home**. Under the top part are the seven subjects you use most, such as Sales or Stock. **All topics** shows the rest.
2. Press a subject, then what you want. For example, press **Sales**, then **Today's sales** or **Record a sale**. You see only what your role may do.
3. If it needs details, fill in the form and press its button.
4. Read the answer, then press **Done**. **Taskiem chat** opens the chat, where the answer is kept.

On a computer, **New** at the top of every page but **Chat** starts an **Invoice**, a **Sale**, a **Payment** or a **Task**. You see only the ones your role may make.

**On the phone**

1. Tap the **Today** tab. Four subjects show under the money, then **More** for the rest.
2. Tap a subject, then what you want.
3. If it needs details, fill in the form and send it.
4. Read the answer and tap **Done**. It is also kept in your chat with Taskiem.

**In chat**

Type `help`. Taskiem shows the same subjects.

**What happens next:** Taskiem does it as if you had asked in chat. Some lines open a page instead of an answer.

**To undo it:** it depends on what you did. Open your chat with Taskiem and look at the answer there.

### Finish setting up your business

**On the web**

1. In the menu, choose **Home** and find **Finish setting up**. It shows how many steps are done, such as "6 of 8", and the next three.
2. Press a step to do it. **See every step** opens the whole list.

**On the phone**

1. Tap the **Today** tab and go down to **More**.
2. Tap **Finish setting up**. The next step opens in your browser.

**In chat**

The list is not in chat.

**What happens next:** a step is ticked by itself when it is done. The part goes away when all are done, or when somebody hides the list for the business.

**To undo it:** there is nothing to undo.

### See what Taskiem is doing by itself

**On the web**

1. In the menu, choose **Home**. **Running for you** lists up to five workflows that are switched on, what starts each one, and how many times it ran in 2 weeks. Press one to open it, or **All** for the list.
2. **Activity** lists the last six jobs and how each ended. Press one to see what happened, or **See all**.

**On the phone**

1. Tap the **Today** tab. **Activity** shows the last job, or how many of the last six failed. **Running for you** is under **More**.
2. Tap either. It opens in your browser.

**In chat**

Type `status`. Taskiem says how many ran in the last 24 hours, and if anything failed.

**What happens next:** you are only looking. If one failed, open it to see why.

**To undo it:** there is nothing to undo.

### See your team, your tasks and your pages for the day

**On the web**

These are not on Home. In the menu, choose **Tasks** for your tasks, or **Staff** under **Team**. Pages your business pinned are in the menu under their own heading, and all of them are in **Build**, **Pages**.

**On the phone**

1. Tap the **Today** tab and go down.
2. **Your team** has **Staff**, with how many are in and how many are late, and **Your tasks**, with how many are open.
3. **Your pages** has the pages your business pinned, and **All pages**. It shows only when your business has made pages you may open.
4. **More** has **Wallet** and **Transactions**, for those who may see the money.

**In chat**

Type `my tasks` for your tasks.

**What happens next:** each line opens its page.

**To undo it:** there is nothing to undo.

### Move between the tabs of the app

**On the web**

On a small screen, a bar along the bottom has **Home**, **Chat**, and two more you may use, chosen from **Money**, **Orders**, **Workflows** and **Activity**. **Menu** opens everything else. On a wide screen the menu is at the side.

**On the phone**

Tap a tab at the bottom:

| Tab | What it has |
| --- | --- |
| **Chats** | Your chat with Taskiem, linked businesses and customers. The number is how many chats have something new. |
| **Today** | Your day |
| **Wallet** | Your balance and the last payments |
| The fourth tab | **Orders** for most businesses. **School** in a school. **Results** for a teacher who sees only their classes. **Deliveries** for a business that delivers for others. |

If voice is on, a microphone is in the middle of the bar.

**In chat**

There are no tabs in chat.

**What happens next:** a tab keeps its place when you leave it and come back.

**To undo it:** tap the tab you were on.

## Every setting

There is nothing to set on Home or Today. You cannot choose the parts or move them. The subjects, such as Sales or Stock, put themselves in order by how often you use them. An owner decides which parts of Taskiem the business uses in **Settings**, **What your business uses**, and each person's role decides what they see.

## Messages it sends

Home and Today send nothing to anybody. When you approve or answer something from there, the people told are the same as when you do it on its own page.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Nothing needs you right now." | Nothing is waiting for your role. While Taskiem is still looking, or if something could not be read, it does not say this. |
| An error under **Needs you** | A part could not be read, such as the orders. Something may still wait for you. Open **Orders** or **Approvals**, or open Home again. |
| No money card | Your role does not see money, or **Money and invoices** is off. With it off, only an owner and an admin have the card. Ask an owner. |
| No orders | **Orders** is off, or your role does not work on orders. |
| "No connection. Showing what was kept on this phone." | Your phone has no network. You see the last figures the phone kept. They change when the network is back. |
| "Updating…" over the tabs | The app is bringing the figures up to date. Wait. |
| "You are offline. Try again when you are back." | You tapped something under **What would you like to do?** with no network. Nothing was done. |
| "The menu could not be loaded." | Press **Try again**. |
| "slow down: a moment between messages" | You pressed many things quickly. Wait a few seconds. |
| "Add a way to sign in on a new phone." | You have no email, password or passkey on your account. Press **Add a way**, or you may be locked out when you change phones. |
| "You do not have access to this. An owner can give it to you, under Team." | You pressed a link your role does not open, such as **All** beside **Running for you**, or a set-up step. |
| "You cannot see runs in" and your business's name | You typed `status` and your role does not see workflows' jobs. |
| "No orders for you here" on the **Orders** tab | Your role does not work on orders or stock. |

**The money looks too small.** Money counts here once it is recorded. Cash you have not recorded, and bank money you have not added, is not in it.

**There is no "usual" line.** No money came in on that day of the week in the last 4 weeks, so there is nothing to compare with.

## What it does not do

- It shows today only. For other days open Money, or ask Taskiem `how did we do this week`.
- It cannot be arranged, and parts cannot be hidden one by one.
- Voice, your team and your pages are on Today on the phone, and not on Home.
- On the phone, workflows, their jobs and the set-up steps open in your browser, not in the app.
- It is about one business. If you have two, switch to the other one to see its day.

## Questions people ask

**Why is Money in today different from what Taskiem says I sold?** Money in today is the money that came in today, old invoices too. `how did we do today` counts today's sales in Stock, the customer orders you accepted and the invoices you sent today, even if they are not paid yet.

**Does "Money in today" take away what I spent?** No. **Money out** is under it on the web. On the phone, tap the amount to see both.

**I be cashier. Why I no see orders for Home?** If you no see any, no new order dey wait, or **Orders** dey off for your business. Cashier and shift manager dey see new orders for Home. To see all of them, open **Orders**.

**Can my cashier see all the money that came in?** Yes, a cashier sees the whole business's money in today. An owner can give the person a role that does not see money.

**Which tab opens first?** Chats. Tap **Today** for your day.

**Why does my friend's app say School where mine says Orders?** The fourth tab follows the business. A school has **School**.

**How do I get rid of Finish setting up?** Do the steps. Or, on the web, press **See every step**, then **Hide this**. An owner, an admin or a builder can. It is hidden for the whole business.

**Can I reject a payment on Home?** On the web, press **See all** and reject it there. On the phone, open your chat with Taskiem, type `approvals` and press **Reject**.

## Related

- Menus (`chat/menus`): what is under each subject.
- Talking to Taskiem (`chat/talking-to-taskiem`): asking for these things in chat.
- Your chats (`chat/your-chats`): the Chats tab.
- Search (`chat/search`): finding anything by its name or number.
- Money (`money/money`): every figure behind Money in today.
- Match money to invoices (`invoices/match-money-to-invoices`): the payments under To match.
- Accepting and declining orders (`orders/accepting-and-declining`): the orders waiting for you.
- Approvals (`building/approvals`): approving, rejecting and proving it is you.
- To fill in (`building/to-fill-in`): forms sent to you.
- Get started (`settings/get-started`): each set-up step, and hiding the list.
- What your business uses (`settings/what-your-business-uses`): turning parts on and off.
