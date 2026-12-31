---
id: schools/clearance
title: Clearance
area: schools
also_called: [exam clearance, who can sit exams, who is cleared, not cleared list, allow student to write exam, let a child through, clear a student, override, waive clearance, withdraw clearance, school fees clearance list, cleared for the term]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: [owner, a role of your own that approves for the school]
needs: [schools, money and invoices]
on: [web, phone, chat]
sources: [web/src/pages/SchoolClearance.tsx, web/src/lib/schoolClearance.ts, web/src/pages/Schools.tsx, mobile/lib/school/school_clearance.dart, mobile/lib/school/students_page.dart, mobile/lib/school/school_words.dart, api/schools_clearance.go, engine/schools/clearance.go, engine/db/migrations/00221_school_clearance.sql, api/chat_school_words.go, engine/access/access.go]
verified: b3899a269
---

# Clearance

## What it is

Clearance is the list of students whose fees for the term are settled. A school uses it to decide who sits exams or comes in at the gate.

Taskiem works it out from the money each time you look. Nobody ticks it by hand. If a child must be let through although the fees are not settled, an owner can clear them with a reason. That is called an override.

This is there once **Schools** is turned on.

## When to use it

- Exams are near and you want the list of who is cleared.
- A parent says "I have paid", and you want to see if the child is cleared.
- A family has a good reason, and you want to let the child through for some days.
- You want to give each class teacher a list.

## Words you will see

- **Cleared**: the child may go in.
- **Partly paid**: some money came for the term, but not all. This is not cleared.
- **Not paid**: nothing came for the term, or the child has no invoice yet.
- **Override**: an owner cleared the child by hand, with a reason and a last day.
- **In force**: the override counts today.
- **Ended**: its last day has passed.
- **Withdrawn**: somebody took it back.

A child is **Cleared** when one of these is true:

- The term's fees are paid in full.
- The family has a payment plan the school agreed to, and has kept to it.
- An override is in force.
- There is nothing to pay for the child's class.

## Where to find it

- **Web, everybody:** in the menu, choose **Schools**, then the **Clearance** tab.
- **Web, one child:** open the student and go to **Clearance**.
- **Phone, everybody:** tap the **School** tab, then **Clearance**.
- **Phone, one child:** open the student and go to **Clearance**.
- **Chat:** ask Taskiem, such as "who is not cleared in JSS 2". Or, in your chat with Taskiem, choose **School**, then **Clearance**, to open the page.

## Who can use it

**To see it:** an owner, an admin, an operator, the bursar, an auditor, a viewer, an exam officer and a head teacher.

**To clear a child by override, or take one back:** an owner only, or somebody with a role of your own that approves for the school. The bursar and an admin have no button for it.

**Others**, such as a cashier, see "You do not have access to this. An owner can give it to you, under Team." The person at the gate sees only the gate. A class teacher does not see this list: give them the file.

Children's names show as **A•••**. An owner can press **Show names** on the web.

## How to

### See who is cleared

**On the web**

1. In the menu, choose **Schools**, then **Clearance**.
2. Read the line at the top, such as "6 students: 1 cleared, 1 partly paid, 4 not paid."
3. To see one class, choose it under **Class**. To look at another term, choose it under **Term**.
4. Each row says what is left to pay, and why the child is or is not cleared.

**On the phone**

1. Tap **School**, then **Clearance**.
2. Tap **Not cleared**, **Cleared** or **Everyone**. Tap **All classes** to choose a class.

The phone shows the current term only.

**In chat**

Write one of these to Taskiem:

- "who is cleared"
- "who is not cleared in JSS 2"
- "is Ada Obi cleared for exams"

**What happens next:** nothing changes by looking. When a payment is counted, the child's place on the list changes by itself.

**To undo it:** there is nothing to undo.

### Give teachers the list

**On the web**

1. On **Clearance**, choose the class if you want only one.
2. Press **Download CSV**. It opens in Excel or Google Sheets.

**On the phone**

1. On **Clearance**, tap **Share as a spreadsheet** at the top.
2. Choose where to send it.

**In chat**

Taskiem does not send the file. It answers with the names.

**What happens next:** the file has the class, number, name, whether the child is cleared, why, and what is left to pay. So it shows amounts. Take that column out if the teacher should not see it. If names are hidden for you, they are hidden in the file.

**To undo it:** there is nothing to undo. The list is as it was at that moment.

### Clear a child who still owes

The fees stay owed. If the school was holding the child's result for fees, the result goes to the family at once and cannot be taken back.

Choose the last day with care. After it has passed, you may not be able to clear the same child again in that term.

**On the web**

1. On **Clearance**, find the child and press **Clear by override**. It is also on the student's page.
2. Type the **Reason**. Everybody who can open Clearance can read it, so do not write private things.
3. Under **Ends on**, choose the last day it counts. If you leave it empty, it counts until the end of the term.
4. Press **Clear the student**.

**On the phone**

1. Open the student and go to **Clearance**.
2. Tap **Clear**.
3. Type the **Reason**. If you want, choose a day under **Until**.
4. Tap **Clear them**.

**In chat**

You cannot do it in chat. Taskiem answers "You clear a student on the Clearance page, with a reason and the date it ends."

**What happens next:** the child is cleared at once, also at the gate. The page shows the reason and the last day. The family gets no message, unless a held result goes out. Taskiem writes it in the Audit log.

**To undo it:** take it back, as below.

### Take back an override

**On the web**

1. On **Clearance**, find the child, or look under **Overrides**.
2. Press **Withdraw**. It happens at once, with no question.

**On the phone**

1. Open the student and go to **Clearance**.
2. Tap **Withdraw the clearance**.
3. Tap **Withdraw it**, or **Keep it** to stop.

**In chat**

You cannot do it in chat.

**What happens next:** the child goes back to where the fees say. A result that already went to the family stays with them. The family gets no message.

**To undo it:** clear the child again.

## Every setting

Nothing here is kept as a setting, except what you give with each override. The rule for who is cleared cannot be changed. How many days late a payment plan's part may be is in the school's settings. See Payment plans.

### Ends on

On the phone this is **Until**.

- **What it does:** the last day the override counts.
- **Choices:** a day from today to one year from now.
- **Starts as:** empty, which means the end of the term.
- **When you change it:** you cannot change it after. Withdraw it before it ends, and clear the child again with another day.
- **Who can change it:** an owner, or a role of your own that approves for the school.
- **Where:** the **Clear by override** form, on the web and the phone.

## Messages it sends

None. Nobody is told when a child is cleared or an override is taken back. One thing can follow: if the child's result was held for fees, the family then gets it. See Results sent to families.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "fees set for the class, but no invoice yet" | The child was not invoiced for the term. | Invoice them. See Invoice the term. |
| "a balance is left" | Something is still to pay, even a little. | Open the student to see how much. |
| A parent paid, but the child is not cleared | The payment is not counted yet, or it does not cover all. | Look at the child's fees and receipts. |
| "SUN/004 has an override for First term 2026/2027 already: withdraw it first." | There is one already for that term. It may have ended. | If it is in force, press **Withdraw** and clear the child again. If it has ended, there is no button to take it away: the fees must be settled, or the family put on a payment plan. |
| "The override cannot end in the past." or "The override ends within a year." | The day is not allowed. | Choose another day. |
| "No term is current: clearance is read for the current term." | No term has been started. | Start the term under **Classes and terms**. |
| No **Clear by override** button | You are not an owner, or the child is cleared already. | Ask an owner. |

## What it does not do

- It does not count money owed from an earlier term. A child who owes for last term can still be cleared for this one.
- It does not clear a whole class at once.
- It does not stop a child from anything by itself. People at the school decide.
- It does not send the list to teachers.
- It does not show on the page who gave an override. Look in the Audit log.

## Questions people ask

**A child paid 90%. Are they cleared?** No. They are **Partly paid**.

**The family is on a payment plan. Are they cleared?** Yes, while the plan is agreed and they pay on time.

**Does an override take away the fees?** No. The child still owes, and still shows under Debtors.

**Can the bursar clear a child?** No, only see. An owner can, or give the bursar a role that may.

**Does the parent see that their child is not cleared?** The family's page shows what is left to pay. It does not use the word.

**Is the list right for yesterday?** It is always for now. Download it if you want to keep it.

## Related

- The gate (`schools/the-gate`): the screen that says cleared or see the bursar.
- Payment plans (`schools/payment-plans`): clearing a family that pays in parts.
- Results sent to families (`schools/results-to-families`): results held until a child is cleared.
- Debtors and reminders (`schools/debtors-and-reminders`): asking for the money.
- Make your own role (`team/make-your-own-role`): letting somebody else approve for the school.
