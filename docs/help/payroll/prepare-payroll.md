---
id: payroll/prepare-payroll
title: Prepare a payroll
area: payroll
also_called: [make payroll, run payroll, do salaries, work out salaries, calculate salary, "Prepare December payroll", Recalculate, "Cancel this payroll", "See the breakdown", payslip breakdown, "Since last month", "There is already a payroll", "Not worked out yet", "Payrolla couldn't work out this payroll", check payroll, salary list, one payroll]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Prepare payroll" or "Approve and pay the payroll"]
who_can_change: [owner, a role of your own with "Prepare payroll"]
needs: [Payrolla connected by signing in (not with a key)]
on: [web, phone, chat]
sources: [web/src/pages/Payroll.tsx, web/src/pages/PayrollRun.tsx, web/src/lib/payrollrun.ts, web/src/lib/payroll.ts, mobile/lib/chat/payroll_page.dart, mobile/lib/chat/payroll_run.dart, api/payroll_runs.go, api/payroll_runs_chat.go, api/payroll_chat_words.go, api/payroll_cards_live.go, api/payroll.go, connectors/payrolla/runs.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 5feccd753
---

# Prepare a payroll

## What it is

Preparing a payroll makes this month's salaries ready to be checked. Payrolla, a separate company, works out each person's pay, tax and pension. Taskiem asks Payrolla to do it and shows you the result.

Preparing pays nobody. Somebody must approve the payroll with a code from Payrolla, then lock it. Only then does Payrolla pay.

## When to use it

- It is near the end of the month and salaries must be ready.
- You want to see what each person will take home before anybody approves it.
- Somebody's pay or tax setup was corrected, and the payroll must be worked out again.
- You prepared the wrong month, and want to cancel it.

## Words you will see

- **Prepare December payroll**: the button that makes the payroll. It has your month's name.
- **Draft**: not worked out yet, or sent back to be corrected.
- **Waiting for approval**: worked out, and ready for somebody to check and approve.
- **Net pay**: what a person takes home. The big amount is everybody's together.
- **Gross** (web) or **Gross pay** (phone): the pay before tax, pension and other amounts are taken off.
- **The business also pays**: what your business pays on top for that person, such as its share of the pension. It is not taken from their pay.
- **Since** and a month: what changed from the payroll before.
- **Recalculate**: Payrolla works everybody's pay out again, as things are now.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**. The button is under **This month**. Press a payroll to open it.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. The button is in the green panel. Tap a payroll to open it.
- **Chat:** type `prepare payroll` to Taskiem.

## Who can use it

An owner can prepare, recalculate and cancel a payroll. So can somebody with a role of the business's own that has "Prepare payroll". No ready-made role can, not even an admin. Roles of your own come only with some plans. See Members and roles (`team/members-and-roles`).

Somebody who may only see or approve payroll can open it and read every person's pay. They see no **Prepare**, **Recalculate** or **Cancel this payroll**. In chat they read "You can't do that to the payroll here. Ask the owner."

On the phone, if you have only "Prepare payroll", open the app's **Settings** and tap **Payroll**, under **Your account**.

Payrolla must be connected by signing in. With a key, Taskiem only shows payroll. Connecting to Payrolla may not be on yet for every business.

## How to

### Prepare this month's payroll

The people who may approve payroll are told at once that it waits for them. Nobody is paid, and staff are told nothing.

**On the web**

1. In the menu, under Money, choose **Payroll**.
2. Under **This month**, press **Prepare December payroll**. It has your month's name.
3. The payroll opens, with **Waiting for approval** and each person's pay.
4. Check it before anybody approves it. See Check each person's pay, on this page.

**On the phone**

1. Open **Payroll**: the **Chats** tab, **Taskiem**, type `menu`, **Pay**, **Payroll**.
2. In the green panel, tap **Prepare December payroll**.
3. The payroll opens. Check it.

**In chat**

1. Type `prepare payroll`.
2. Read the answer, such as "December 2026 payroll is ready to check: 3 people, ₦325,650."
3. Choose **Open** on the card under it to see each person. On WhatsApp, open the link.

It is prepared as soon as you send the words. The chat does not ask first.

**What happens next:** the payroll says **Waiting for approval**. Everybody who may approve gets a card in their chat with Taskiem, with the number of people, the total and the pay day. If your Payrolla wallet has too little money, the payroll says how much is missing.

**To undo it:** cancel the payroll, before it is approved.

### Prepare another month's payroll

**On the web**

It cannot be done on the web page. The button is only for this month. Open **Chat**, then **Taskiem**, and type it there.

**On the phone**

It cannot be done on the Payroll page. Type it in your chat with Taskiem.

**In chat**

1. Type `prepare`, the month, the year and `payroll`: `prepare january 2027 payroll`.
2. Read the month in the answer. Check that it is the month and year you want.

Without a year, Taskiem takes the nearest month of that name: in January, `prepare december payroll` means the December that just ended. If that month is two or more months away, it prepares nothing. It tells you which month it is and the words to send, such as "That is October 2026. To prepare it, say: prepare october 2026 payroll".

**What happens next:** the payroll is made and waits for approval, and those who may approve are told.

**To undo it:** type `cancel january 2027 payroll`, and say `yes`.

### Check each person's pay

**On the web**

1. In the menu, under Money, choose **Payroll**, and open the payroll.
2. If you see **Since November 2026**, read it first. It names people who are new, people who are not paid this month, and pay that went up or down. You see it only when something changed.
3. Under **Each person**, press **See the breakdown** beside a name. You see each part of the pay, **Gross**, what is taken off, **Net pay**, and "The business also pays:".

**On the phone**

1. Open **Payroll** (**Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**) and tap the payroll.
2. Read **Since** and the month, if it shows.
3. Tap a person. You see each part of the pay, **Gross pay**, what is taken off, **Net pay**, and **The business also pays**. Tap **Done** to close it.

**In chat**

Type `payroll`. The card has the total and what changed since the payroll before. For one person's pay, choose **Open**.

**What happens next:** nothing changes. If something is wrong, correct it before the payroll is approved: add a bonus or a deduction, or leave somebody out. See Bonuses and deductions (`payroll/bonuses-and-deductions`).

**To undo it:** there is nothing to undo.

### Work the payroll out again

Do this after you change somebody's pay or your setup in Payrolla, or when Taskiem says the payroll is not worked out. After a bonus, a deduction or leaving somebody out, it is worked out again by itself. It works only while the payroll is **Draft** or **Waiting for approval**.

**On the web**

1. In the menu, under Money, choose **Payroll**, and open the payroll.
2. Press **Recalculate** at the bottom.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. Tap **Recalculate** at the bottom.

**In chat**

1. Type `recalculate payroll`.
2. Say `yes`.

**What happens next:** you read "Worked out again" on the screen, or "Done." with the new total in chat. Look at the total again.

**To undo it:** it cannot be put back to the old figures. Change what you changed, and recalculate.

### Cancel a payroll

You can do this while it is **Draft** or **Waiting for approval**. An approved payroll can be cancelled only in Payrolla, by a person there.

**On the web**

1. In the menu, under Money, choose **Payroll**, and open the payroll.
2. At the bottom, press **Cancel this payroll**.
3. Read "No one is paid from it. You can prepare it again." Press **Cancel this payroll**, or **Keep it**.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. At the bottom, tap **Cancel this payroll**, then **Cancel this payroll** again. **Keep it** leaves it.

**In chat**

1. Type `cancel december payroll`.
2. Read the question. It names the month, the people and the total. Say `yes`.

**What happens next:** the payroll says **Cancelled** and stays in the list. Its bonuses and deductions are not carried over. Taskiem sends nobody a new message about it, so tell whoever was going to approve it.

**To undo it:** a cancelled payroll cannot be opened again. Prepare the month again, and add its bonuses and deductions again.

## Every setting

There are no settings here. Pay days, tax and pension come from Payrolla: see How your payroll is set up (`payroll/payroll-setup`). Each person's pay is on Payroll team (`payroll/payroll-team`).

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| A card such as "December 2026 payroll", with the people, the total, the pay day and "Waiting for approval" | Everybody who may approve payroll, owners too, in the Taskiem chat and in one chat app they linked: WhatsApp, or else Telegram, or else Slack | When the payroll is worked out for the first time, and again after it was sent back and corrected |

It comes again when an approver sent the payroll back and you worked it out again. If you change a payroll that nobody sent back, no new card goes out, so tell the approver yourself. Your staff are told nothing when a payroll is prepared or cancelled.

WhatsApp, Telegram and Slack may not be on yet for every business. This message has no switch of its own.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| No **Prepare** button, and "No payroll for December 2026 yet." | You may not prepare payroll | Ask the owner to prepare it, or to give you the right |
| No **Prepare** button, but a payroll under **This month** | It is prepared already | Open it |
| "There is already a payroll for December 2026." | Somebody prepared it | Open that one. To start again, cancel it first |
| "Payrolla couldn't work out this payroll: …" with a reason | Something is missing in your Payrolla setup | Correct it in Payrolla, then press **Recalculate** |
| "Payrolla couldn't work out this payroll yet. Fix it in Payrolla's settings, then Recalculate." or "Not worked out yet" | The payroll is a draft, because something is missing in Payrolla | Correct it in Payrolla, then press **Recalculate** |
| "Sam Okafor sent this payroll back: Zainab was on leave. Put it right, then Recalculate, and it goes to be approved again." | An approver sent it back | Correct what the note says, then press **Recalculate** |
| "No account to be paid into: Chinedu Okoro." and what to do | Somebody has no bank account in Payrolla | Add their account on **Team**, or leave them out this month, before it is approved |
| "This payroll has moved on: it's now approved." | Somebody approved it while you were changing it | It can't be changed here any more. See Approve a payroll (`payroll/approve-payroll`) |
| "An approved payroll can only be cancelled in Payrolla, by a person." | You tried to cancel it in chat after it was approved | Cancel it in Payrolla |
| "There's no payroll open for changes. Say: prepare december payroll." | No payroll is **Draft** or **Waiting for approval** | Prepare one, if the month has none |
| "I don't know which month…" | The month in your message is misspelt | Type it again: `cancel november payroll` |
| "You can't do that to the payroll here. Ask the owner." | Your role may not do it | Ask the owner |
| "Payrolla hasn't allowed Taskiem to do this. Reconnect Payrolla and allow Prepare payroll and Approve and pay." or "Ask the owner to allow this in Payrolla." | When Payrolla was connected, this was not allowed, or it was joined with a key | An owner connects Payrolla again and allows it. See Connect Payrolla (`payroll/connect-payrolla`) |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and try again. Look at **Payroll** first, in case it was prepared |
| "Your Payrolla wallet has … short by …" | There is too little money in Payrolla for this payroll | You can still prepare and approve it. Add money in Payrolla before pay day |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not pay anybody, and it does not approve the payroll.
- It does not prepare a payroll by itself each month. Somebody does it.
- The page prepares only this month. Another month is prepared in chat.
- It does not set the pay day, the tax or the pension. Payrolla does.
- It does not cancel an approved or locked payroll.
- It does not make a file of the payroll to print.

## Questions people ask

**Will anybody be paid when I press Prepare?** No. It must be approved, then locked.

**Can staff see it?** No, unless their role lets them see payroll. A person's payslip is ready only after the payroll is locked. See Payslips (`payroll/payslips`).

**I pressed Prepare by mistake. What now?** Cancel the payroll. Nobody is paid from it.

**I changed somebody's salary. Why is the payroll the same?** Press **Recalculate**.

**Why is the net pay less than the salary?** Tax, pension and other deductions are taken off. **See the breakdown** shows each one.

**Can I prepare in advance?** Yes, in chat: `prepare january 2027 payroll`.

**Can the person who prepares also approve?** They need the right to approve. Payrolla can also be set so that somebody else must approve what you prepared.

**How do I see who was added since last month?** Open the payroll and read **Since** and the month.

## Related

- Bonuses and deductions (`payroll/bonuses-and-deductions`): change one person's pay for this month, or leave them out.
- Approve a payroll (`payroll/approve-payroll`): the next step.
- Payroll (`payroll/payroll-page`): all your payrolls, and what each word means.
- Payroll team (`payroll/payroll-team`): who is on the payroll and what they earn.
- How your payroll is set up (`payroll/payroll-setup`): pay day, tax and pension.
