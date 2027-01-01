---
id: payroll/payroll-page
title: Payroll
area: payroll
also_called: [Payroll page, salaries, staff salary, wages page, runs, payroll runs, list of payrolls, "Last paid", "Latest payroll", "Waiting for approval", Locked, Draft, "Partly paid", "No payroll runs yet", "No payroll in Payrolla yet", "Payrolla's test mode", salary history, open payroll]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Prepare payroll" or "Approve and pay the payroll"]
who_can_change: [nobody changes anything on this page itself]
needs: [Payrolla connected]
on: [web, phone, chat]
sources: [web/src/pages/Payroll.tsx, web/src/lib/payroll.ts, web/src/App.tsx, mobile/lib/chat/payroll_page.dart, mobile/lib/chat/payments_page.dart, api/payroll.go, api/payroll_runs.go, api/payroll_runs_chat.go, api/payroll_chat_words.go, api/chat_actions.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Payroll

## What it is

The **Payroll** page shows every payroll of your business: the month, how much it comes to, how many people, the pay day and how far it has gone.

A payroll is the pay of all your staff for one month or other pay period. Payrolla, a separate company, works out each person's pay, tax and pension, holds the money and pays them. Taskiem shows it, lets you prepare it, has it approved with a code that Payrolla sends, and gives each person their payslip.

## When to use it

- You want to know if this month's salaries are ready, approved or paid.
- You want to see what you paid last month.
- You want to open one payroll and see each person's pay.
- You are looking for your team in Payrolla, new salary accounts, or tax and pension to pay.

## Words you will see

- **This month**: whether this month's payroll is prepared, and how far it has gone.
- **Last paid** (web): the newest payroll, when everybody in it was paid. **Latest payroll** (web): the newest one that is not cancelled, at any other step.
- **Before deductions**: the pay before tax, pension and other amounts are taken off. The big amount is what people take home, all together.
- **Pay day**: the day Payrolla pays.
- **Each payroll** (web) or **Runs** (phone): all your payrolls, newest first. A run is one payroll.
- **Test** (web) or **Payrolla's test mode** (phone): practice. Nobody is paid.

Each payroll has one of these words:

| Word | What it means |
| --- | --- |
| **Draft** | It is not worked out yet, or it was sent back to be corrected. It can still be changed |
| **Waiting for approval** | It is worked out. Somebody must check it and approve it. It can still be changed |
| **Approved** | It is approved but not locked. Nobody is paid until it is locked |
| **Locked** | It is final. Payrolla pays it on pay day |
| **Paying** | Payrolla is paying now |
| **Paid** | Everybody was paid |
| **Partly paid** | Some were paid. Open it to see who was not, and why |
| **Cancelled** | It was stopped. Nobody is paid from it |
| **Failed** | Payrolla could not pay it |

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. It is also on **Your payments**, in the same menu, at **Payroll** under **Pay together**.
- **Chat:** type `payroll` to Taskiem for the newest payroll. Type `open payroll` for a link to the page.

## Who can use it

Payroll is the owner's alone, unless the business has a role of its own with one of these:

- "See the payroll"
- "Prepare payroll"
- "Approve and pay the payroll"

Any of the three opens the page. On the phone, if you have only "Prepare payroll" or "Approve and pay the payroll", open the app's **Settings** and tap **Payroll**, under **Your account**. An admin, a shift manager or a cashier does not see payroll without such a role. Roles of your own come only with some plans. See Members and roles (`team/members-and-roles`).

Somebody without it sees **My pay** in the menu on the web, for their own pay only. If they open the **Payroll** page they read "You do not have access to this. An owner can give it to you, under Team." In chat, `open payroll` answers "You can't open Payroll" with your business's name, and `payroll` is not understood.

Payrolla must be connected first. Connecting to Payrolla may not be on yet for every business.

## How to

### See where this month's payroll is

**On the web**

1. In the menu, under Money, choose **Payroll**.
2. Read **This month**. It says the month and its step, such as "December 2026 payroll · Waiting for approval".
3. Press those words to open the payroll.

If it says "No payroll for December 2026 yet.", nobody has prepared it. Somebody who may prepare it sees **Prepare December payroll** instead.

**On the phone**

1. Open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**.
2. Read the green panel. It has the month, the amount, how many people, the pay day and the step.
3. Tap **See December's payroll** to open it. The button has your month's name.

Check the month on it. When this month's payroll is not prepared, the panel shows the one before it. If you may prepare payroll, it says "December's payroll is not prepared yet" instead.

**In chat**

1. Type `payroll`, or `show payroll`, to Taskiem.
2. Read the card: the amount, how many people, the pay day and the step.
3. Choose **Open** to see each person. On WhatsApp, open the link.

It shows your newest payroll that is not cancelled. For another month, name it: `payroll for november`.

**What happens next:** nothing changes and nobody is told. You are only looking.

**To undo it:** there is nothing to undo.

### See an older payroll

**On the web**

1. In the menu, under Money, choose **Payroll**.
2. Go to **Each payroll**. Press **Show more** at the bottom for older ones.
3. Press the one you want.

**On the phone**

1. Open **Payroll**: **Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**.
2. Go to **Runs**. Tap **Show more** for older ones.
3. Tap the one you want.

**In chat**

Type the month: `payroll for november`, or `november 2026 payroll`. If there is none, you read "There's no payroll for November 2026."

**What happens next:** the payroll opens, with each person's pay and whether they were paid.

**To undo it:** there is nothing to undo.

### Compare the last months

**On the web**

There are no bars on the web. Read the amounts under **Each payroll**, one under the other.

**On the phone**

1. Open **Payroll**: **Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**.
2. Look at the bars in the green panel. Each bar is one month's pay, for up to five months. Cancelled payrolls are left out.

The bars show when you have payrolls for two months or more.

**In chat**

It cannot be done in chat.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

### Open the other payroll pages

**On the web**

1. In the menu, under Money, choose **Payroll**. The links are beside the payrolls, or at the bottom on a small screen.
2. Press **Team**, **Account changes**, **My pay**, **Staff in Payrolla**, **Tax and pension** or **Payroll settings**. You see only those your role opens: **Team** is not there for somebody who may only approve.

**On the phone**

1. Open **Payroll**: **Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**, and go to the bottom.
2. Under **People**, tap **Team**, **Account changes** or **Staff in Payrolla**. Under **Yours**, tap **My pay**. Under **Payrolla**, tap **Tax and pension** or **Payroll settings**.

**In chat**

Type `payroll settings` for how your payroll is set up, or `tax and pension` for a link to that page. The others open from the Payroll page.

| Page | What it is for |
| --- | --- |
| **Team** | Everybody in Payrolla, their pay and their account |
| **Account changes** | New salary accounts that wait for an approver |
| **My pay** | Your own payslips and salary account |
| **Staff in Payrolla** | Who each of your staff is in Payrolla |
| **Tax and pension** | What to pay to the tax office and the pension companies |
| **Payroll settings** | How payroll is set up, connecting, and who can approve |

**What happens next:** the page opens.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings on the Payroll page. How payroll is set up is under **Payroll settings** (`payroll/payroll-setup`).

## Messages it sends

The Payroll page sends nothing. Taskiem does send messages as a payroll moves:

- Who is told that a payroll waits, is sent back or is approved: Approve a payroll (`payroll/approve-payroll`).
- Who is told that it is short of money, paid or not paid: Payroll payments (`payroll/payroll-payments`).

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| **Payroll** is not in the menu (web), or is missing on the phone | Your role has no payroll right. On the phone, somebody who may only prepare or approve finds it in **Settings**, under **Your account** | Look there, or ask the owner |
| "You do not have access to this. An owner can give it to you, under Team." | Your role has none of the payroll rights | Ask the owner. Your own pay is under **My pay** |
| "Your payroll is worked out, approved and paid in Payrolla. Connect your business's Payrolla here…" (web) or "Pay everyone from here" (phone) | Payrolla is not connected | An owner connects it. Anybody else reads "Ask the owner to connect Payrolla." See Connect Payrolla (`payroll/connect-payrolla`) |
| "Payrolla is no longer connected." | The connection ended | An owner opens **Payroll** and presses **Reconnect Payrolla** |
| "Payrolla isn't connected yet. Connect it on the Payroll page." or "Ask the owner to connect it on the Payroll page." | Payrolla was never connected | An owner opens **Payroll** and presses **Connect Payrolla** |
| "Payroll isn't connected right now. The owner has been told." | The connection ended, and you are not an owner | Tell the owner yourself too |
| "Connect again in one step so you can run payroll here." | Payrolla was joined with a key. You can look, but not prepare or approve | An owner presses **Reconnect Payrolla** |
| "No payroll in Payrolla yet. When one is worked out there, it shows here." (web) or "No payroll runs yet" (phone) | There is no payroll | Somebody who may prepare it presses **Prepare** and the month |
| "There's no payroll in Payrolla yet. Say: prepare december payroll" (chat) | There is no payroll | Type it, if you may prepare payroll |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and open the page again |
| "Payrolla didn't take that. Try again in a minute." | Payrolla had a fault | Wait a minute and try again |
| "Payrolla no longer accepts the key…" | The key was deleted in Payrolla | An owner reconnects Payrolla |
| "Your Payrolla key cannot read this…" | The key may not read payroll | An owner reconnects Payrolla |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not pay anybody. Payrolla pays, after somebody approves and locks a payroll.
- It does not show what is in your Payrolla wallet. The phone shows that on a payroll that is waiting for money.
- It does not show **Before deductions** on the phone's Payroll page. Open the payroll to see it.
- It does not find a payroll by month or by name. Look down the list.
- It does not make a file of your payrolls.

## Questions people ask

**Has salary been paid this month?** Open **Payroll** and read **This month**. **Paid** means everybody was paid. **Partly paid** means somebody was not.

**Why does it say Locked and not Paid?** Locked means it is final and waits for pay day. Payrolla pays then, if the money is in your Payrolla wallet.

**Is it approved, so will they be paid?** Not yet. After **Approved**, somebody must also press **Lock and pay**.

**My manager is an admin. Why can't they see payroll?** Payroll is the owner's alone until you give a role of your own the right to see it.

**What is a run?** One payroll. The phone uses this word for its list.

**Are these real payments?** If you see **Test** by the company's name, or "Payrolla's test mode" on the phone, it is practice.

**Who decides how much each person earns?** You do, on **Team**. Payrolla works out the tax and pension from it.

## Related

- Prepare a payroll (`payroll/prepare-payroll`): make this month's payroll and check it.
- Approve a payroll (`payroll/approve-payroll`): say yes with a code, lock it, or send it back.
- Payroll payments (`payroll/payroll-payments`): who was paid, who was not, and what to do.
- Connect Payrolla (`payroll/connect-payrolla`): when nothing shows yet.
- Members and roles (`team/members-and-roles`): let somebody else see payroll.
- My pay (`payroll/my-pay`): your own payslips.
