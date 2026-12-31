---
id: schools/promises
title: Promises to pay
area: schools
also_called: [promise to pay, parent promised to pay, will pay on Friday, pay later, promised date, missed promise, broken promise, record a promise, withdraw a promise, parent begged for time, follow up fees]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, a student who owes]
on: [web, phone]
sources: [web/src/pages/SchoolDebtors.tsx, web/src/pages/Schools.tsx, web/src/lib/schoolChasing.ts, mobile/lib/school/school_chasing.dart, mobile/lib/school/students_page.dart, api/schools_chasing.go, engine/schools/promises.go, engine/schools/chasing.go, engine/schools/plans.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Promises to pay

## What it is

When a parent says "I will pay on Friday", you record it. Taskiem then sends that family no reminder about the child until the day has passed. After that, it marks the promise **Kept**, **Part paid** or **Missed**.

It is there once **Schools** is turned on.

A promise is your school's own note. The family is not told of it.

## When to use it

- A parent called or came to the school and named a day.
- You do not want to send a reminder to somebody who already agreed a day.
- You want to know who promised and did not pay.

If the parent wants to pay in parts on several days, use a payment plan.

## Words you will see

- **Open**: the day has not passed yet.
- **Kept**: the day passed, and the family paid at least what was owed when you recorded the promise.
- **Part paid**: the day passed, and the family paid some of it, but not all.
- **Missed**: the day passed, and nothing was paid.
- **Withdrawn**: you took the promise back.
- **Chasing**: the part of a student's page with what is owed, promises, plans and reminders.
- **Check promises and plans now**: a button that looks at every promise at once.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Debtors**. **Record a promise** is in the student's row. It is also on the student's page, under **Chasing**. On a small screen, press **Menu** at the bottom first.
- **Phone:** tap the **School** tab, go down to **Go to**, tap **Debtors and reminders**, and tap the student. Then tap **A promise**. It is there only while money is owed.
- **Chat:** a promise cannot be recorded by typing.

## Who can use it

**An owner, an admin, an operator and a bursar** can record and withdraw promises.

**An auditor, a viewer, an exam officer and a head teacher** can see them, but have no buttons.

**A teacher and the person at the gate** do not see them.

Families do not see promises on their fees page.

## How to

### Record a promise

**On the web**

1. In the menu, choose **Schools**, then **Debtors**.
2. In the student's row, press **Record a promise**.
3. Choose the day under **Promised to pay by**.
4. Write a **Note** if you like, such as "Mother called, salary comes on the 28th".
5. Press **Save the promise**.

**On the phone**

1. Tap the **School** tab, then **Debtors and reminders**, then the student.
2. Tap **A promise**.
3. Tap one of the next school days, or **Another day**.
4. Write a note if you like, and tap **Record the promise**.

**What happens next:** the web says "Promise recorded". The day shows beside the student on **Debtors**. No reminder goes out for this child until the day has passed. The fees are still due as before, and nothing is counted. The family is not told.

**To undo it:** withdraw the promise.

### Withdraw a promise

Use this when the day was wrong, or the parent names a new day. One press withdraws it, and Taskiem does not ask first.

**On the web**

1. Open the student's page and go to **Chasing**.
2. Under **Promises to pay**, press **Withdraw**.

**On the phone**

1. Open the student's page and go down to **Chasing**.
2. Tap **Withdraw** beside the promise.

**What happens next:** it changes to **Withdrawn** and stays in the list. You can send reminders again, and record a new promise. The family is not told.

**To undo it:** record the promise again.

### See who missed a promise

Taskiem looks by itself every hour after the day has passed.

**On the web**

1. In the menu, choose **Schools**, then **Debtors**.
2. Under **Show**, choose **Promise missed or part paid**.
3. To make Taskiem look now, press **Check promises and plans now**.

**On the phone**

1. Tap the **School** tab, then **Debtors and reminders**.
2. Tap **Missed or part paid**.
3. To make Taskiem look now, tap the lightning mark at the top of the page, **Check promises and plans now**.

**What happens next:** the check says what it found, such as "1 promise missed, 0 kept". For each promise that was missed or only part paid, the bell on the web tells the people who look after fees. The family is not told. Call them, or send a reminder.

**To undo it:** there is nothing to undo.

## Every setting

### Promised to pay by

- **What it does:** the day the family promised. No reminder goes before it has passed.
- **Choices:** any day from today to one year ahead. The phone shows the next five days from Monday to Friday, and **Another day**.
- **Starts as:** empty on the web. The next school day on the phone.
- **When you change it:** a saved promise cannot be changed. Withdraw it and record a new one.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web, **Debtors** or the student's page. Phone, the student's page.

### Note

- **What it does:** keeps what was said, for the people of your school.
- **Choices:** at most 300 characters. You may leave it empty.
- **Starts as:** empty.
- **When you change it:** a saved note cannot be changed.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web, **Debtors** or the student's page. Phone, the student's page.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| Owners, admins, operators and bursars | The bell on the web | The day passed and not all of it was paid | "A promise to pay was missed", or "A promise to pay was part paid" when some of it came in, with the student's admission number and what is still due |

The family gets no message: not when you record a promise, not on the day, and not when it is missed.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "SUN/006 has a promise open already: withdraw it first" | Withdraw the old promise, then record the new one. |
| "SUN/004 has nothing due" | The student has no sent invoice with money still to pay. No promise is needed. |
| "The date is today or later." | Choose a day that has not passed. |
| "The date is within a year." | Choose a nearer day. |
| "a note has up to 300 characters" | Write less. |

### It says Part paid

The family paid some of what was owed when you recorded the promise, but not all. Look at **Balance**. Record a new promise, or send a reminder.

### The day passed, but the promise still says Open

Taskiem looks once an hour. Press **Check promises and plans now**.

## What it does not do

- It does not record a smaller amount. A promise is for all that is owed on that day. If the family promises a part, write the amount in the note, or use a payment plan.
- It does not remind the parent on the day.
- It does not take money, or change the day the fees are due.
- It does not clear a child for exams. A payment plan can.
- It does not keep two open promises for one student.
- A promise cannot be recorded in chat, or by speaking to Taskiem.

## Questions people ask

**What is the difference from a payment plan?** A promise is one day, recorded by you, and the family sees nothing. A payment plan has parts and days, is approved by the school, and the family is told.

**The parent has two children here. Is one promise enough?** No. Record it for each child. If you do it for one only, a reminder can still go for the other.

**The parent promised Friday and paid on Thursday. What now?** Nothing to do. The promise stays open until Friday has passed, then it says **Kept**. If everything is paid, the child is no longer on **Debtors**.

**Can I remind a parent who promised?** Not until the day has passed. To remind them before that, withdraw the promise first.

**Can the parent record a promise?** No. On the fees page, a parent can ask for a payment plan.

## Related

- Debtors and reminders (`schools/debtors-and-reminders`): see who owes, and remind them.
- Payment plans (`schools/payment-plans`): pay in parts.
- Record a payment at the desk (`schools/payments`): when the parent comes to pay.
