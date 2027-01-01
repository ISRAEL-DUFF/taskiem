---
id: payroll/bonuses-and-deductions
title: Bonuses and deductions
area: payroll
also_called: [bonus, 13th month, extra pay, overtime pay, deduct salary, salary advance, IOU, loan repayment, remove from salary, cut salary, surcharge, unpaid leave, "Leave out this month", skip somebody's salary, "Put back", "Left out this month", "Add a bonus or deduction", "Say how much, and why."]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Prepare payroll" or "Approve and pay the payroll"]
who_can_change: [owner, a role of your own with "Prepare payroll"]
needs: [Payrolla connected by signing in (not with a key), a payroll that is not approved yet]
on: [web, phone, chat]
sources: [web/src/pages/PayrollRun.tsx, web/src/pages/Payslip.tsx, web/src/lib/payrollrun.ts, mobile/lib/chat/payroll_run.dart, api/payroll_runs.go, api/payroll_runs_chat.go, api/payroll_chat_words.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Bonuses and deductions

## What it is

You can change one person's pay for one month: add a bonus, take something off, or leave the person out of that month's payroll. Their salary for the next months stays the same.

Payrolla, a separate company, works out the pay again with your change. Taskiem shows you the new amount. Nobody is paid until the payroll is approved and locked.

## When to use it

- Somebody met a target, or worked extra days, and you want to pay more this month.
- Somebody took a salary advance and is paying it back.
- Somebody is on unpaid leave and must not be paid this month.
- You added a bonus to the wrong person and want to remove it.

To change somebody's salary for good, use **Team** instead. See Payroll team (`payroll/payroll-team`).

## Words you will see

- **A bonus**: money added to one person's pay for this payroll.
- **A deduction**: money taken off one person's pay for this payroll. An advance being paid back is one.
- **Before tax**: the amount is added or taken off before tax is worked out. So what the person takes home changes by a different amount from the one you typed.
- **Why**: the reason. It shows on the payroll, and beside the amount on the person's payslip.
- **Leave out this month**: the person is not paid in this payroll.
- **Left out this month**: the list of those people, with the reason.
- **Put back**: the person is paid in this payroll again.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, and press the payroll. **Leave out this month** is beside each person. **Add a bonus or deduction** is under **Bonuses and deductions**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**, and tap the payroll. Tap a person for **Leave out this month**. **Add a bonus or deduction** is under **Bonuses and deductions**.
- **Chat:** type it to Taskiem, such as `bonus 100k to Zainab for Q4 target`.

## Who can use it

An owner can do all of this. So can somebody with a role of the business's own that has "Prepare payroll". Roles of your own come only with some plans. See Members and roles (`team/members-and-roles`).

Somebody who may only see or approve payroll sees the bonuses, the deductions and who is left out, but no buttons to change them. In chat they read "You can't do that to the payroll here. Ask the owner."

It works only while the payroll says **Draft** or **Waiting for approval**. Once it is approved, nobody can change it in Taskiem.

Connecting to Payrolla may not be on yet for every business.

## How to

### Add a bonus or a deduction

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Bonuses and deductions**, press **Add a bonus or deduction**.
3. Under **Who**, choose the person.
4. Under **Which**, choose **A bonus** or **A deduction (an advance repaid is one)**.
5. Type **How much**, such as `100,000` or `100k`.
6. Type **Why**, such as "Q4 target". The person can read it on their payslip.
7. Press **Add the bonus** or **Add the deduction**. It is added at once, with no second question.

**On the phone**

1. Open **Payroll** (**Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**) and tap the payroll.
2. Under **Bonuses and deductions**, tap **Add a bonus or deduction**.
3. Tap **Who** and choose the person.
4. Tap **A bonus** or **A deduction**.
5. Type **How much?** in figures, such as 100,000.
6. Type **Why**. The person can read it on their payslip.
7. Tap **Add the bonus** or **Add the deduction**.

**In chat**

1. Type the amount, the person and the reason:
   - `bonus 100k to Zainab for Q4 target`
   - `deduct 20k from Musa, advance repaid`
2. If you left out the reason, Taskiem asks "What is it for?" Answer in a few words.
3. Read the question. It has the name, the amount, the month and what the person takes home now.
4. Say `yes`. `no` changes nothing.

**What happens next:** you read "Bonus added" or "Deduction added", and the payroll is worked out again. In chat you read what the person takes home now, and what it was. Look at their **Net pay**: a ₦100,000 bonus adds less than ₦100,000 to it, because tax is taken off. A deduction can also lower it by less than you typed: the form says "Taken off before tax, so their pay falls by a little less than this." If somebody owes you ₦20,000 exactly, check that the net pay went down by what you agreed.

The person is not told. They see it on their payslip, after the payroll is locked.

**To undo it:** remove it, before the payroll is approved.

### Remove a bonus or a deduction

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Bonuses and deductions**, press **Remove** beside it. It goes at once.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. Under **Bonuses and deductions**, tap **Remove** beside it.

**In chat**

1. Type `remove Zainab's bonus`, or `remove the deduction for Musa`.
2. If the person has more than one, Taskiem lists them. Say its number, or its amount, such as `the 50k one`.
3. Say `yes`.

**What happens next:** you read "Removed", and the payroll is worked out again without it.

**To undo it:** add it again.

A bonus or a deduction cannot be edited. Remove it and add the right one.

### Leave somebody out this month

They are paid nothing in this payroll. Next month they are in it again.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Each person**, press **Leave out this month** beside the name.
3. Type **Why**, such as "unpaid leave".
4. Press **Leave out**.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. Tap the person, then **Leave out this month**.
3. Type why under **Why leave them out**.
4. Tap **Leave out**. **Keep them in** changes nothing.

**In chat**

1. Type `leave out Ada this month, unpaid leave`.
2. Read the question. It says what they would have been paid. Say `yes`.

**What happens next:** the person moves to **Left out this month**, with your reason. The total goes down. They are not told, so tell them yourself.

**To undo it:** put them back, before the payroll is approved.

### Put somebody back

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Left out this month**, press **Put back** beside the name.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. Under **Left out this month**, tap **Put back** beside the name.

**In chat**

1. Type `put Ada back`.
2. Say `yes`.

**What happens next:** the person is paid in this payroll again, and the total goes up.

**To undo it:** leave them out again.

## Every setting

There are no settings. These are the limits:

| Thing | Limit |
| --- | --- |
| One bonus or deduction, on the web or the phone | From ₦1 to ₦1,000,000,000 |
| One bonus or deduction, typed in chat | From ₦1 to ₦100,000,000 |
| The reason | It must be there, and at most 200 characters |
| When | Only while the payroll is **Draft** or **Waiting for approval** |

## Messages it sends

Nothing is sent when you add, remove, leave out or put back. The person is not told, and neither is whoever approves. If an approver has looked at the payroll already, tell them it changed. If they press **Approve** on an old card in WhatsApp, Taskiem shows them the new figures first.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| No **Add a bonus or deduction** | The payroll is approved already, or your role may not prepare payroll | Before locking, an approved payroll can be cancelled in Payrolla. Or add it next month. If it is your role, ask the owner |
| The button to add or leave out stays grey (web) | Something is missing: the person, bonus or deduction, the amount or the reason | Fill them all |
| "Say who it is for." or "Say if it is a bonus or a deduction." (phone) | You did not choose one | Choose it, then save |
| "Say how much, and why." (phone) | The amount or the reason is missing | Fill both. Type the amount in figures |
| "That amount doesn't look right. Say it like: 100k, or ₦100,000." (chat) | The amount is 0, over ₦100,000,000 or not clear | Type it again |
| "There's no one called Bisi in December 2026 payroll." | The name is spelt another way in Payrolla, or they are left out | Look at the names on the payroll |
| "Which one: …? Say it again with their full name." | Two people have that name | Type the full name |
| "Say why in a few words (200 characters at most)." | The reason is too long | Make it shorter |
| "There's no payroll open for changes. Say: prepare december payroll." | There is no payroll that can still be changed | Prepare one, if the month has none |
| "This payroll has moved on: it's now approved." | Somebody approved it while you were changing it | It can't be changed here any more |
| "You can't do that to the payroll here. Ask the owner." | Your role may not prepare payroll | Ask the owner |
| "That is more than Musa Bello is paid this month: ₦81,600. Take less." | The deduction is more than the person takes home this month | Type a smaller amount. Take the rest next month |
| The bonus is on the wrong person | Another name was chosen | Press **Remove**, and add it again for the right person |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Look at the payroll first, in case it was added. Then try again |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not change anybody's salary for the next months.
- It does not repeat. A bonus for three months is added three times.
- It does not keep count of an advance or a loan. Write down what is left yourself.
- It does not add one bonus to everybody at once. Add it for each person.
- It does not add a bonus after tax. Every amount here is before tax.
- It does not pay a bonus outside the payroll. To send money to somebody now, see Pay someone (`paying/pay-someone`).

## Questions people ask

**I added ₦100,000. Why does she get less?** A bonus is taxed like other pay. Press **See the breakdown** beside her name.

**Musa took an advance of ₦20,000. How do I take it back?** Add **A deduction** of ₦20,000 with "advance repaid" as the reason. Then check how much his net pay went down.

**Will the person see the reason?** Yes, on their payslip. Write it with care.

**Can I give a 13th month?** Add a bonus for each person in that month's payroll.

**The payroll is approved. Can I still add a bonus?** Not in Taskiem. Add it to next month's payroll, or have the approved payroll cancelled in Payrolla and prepare it again.

**If I leave somebody out, are they sacked?** No. They are only not paid in this payroll.

**Can I pay somebody half a month?** Add a deduction for the part they did not work, and check their net pay.

## Related

- Prepare a payroll (`payroll/prepare-payroll`): make the month's payroll first.
- Approve a payroll (`payroll/approve-payroll`): the step after your changes.
- Payroll team (`payroll/payroll-team`): change a salary for good, or end somebody's employment.
- Payslips (`payroll/payslips`): what the person sees.
- Members and roles (`team/members-and-roles`): let somebody else prepare payroll.
