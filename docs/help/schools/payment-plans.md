---
id: schools/payment-plans
title: Payment plans
area: schools
also_called: [pay in instalments, installments, instalment plan, pay small small, pay fees in parts, part payment, split the fees, parent wants more time, approve a plan, decline a plan, grace, plan in arrears, behind on a plan]
for: [owner, staff, family]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner]
needs: [schools, a sent term invoice]
on: [web, phone]
sources: [web/src/pages/SchoolFamily.tsx, web/src/pages/SchoolDebtors.tsx, web/src/pages/Schools.tsx, web/src/lib/schoolFamily.ts, web/src/lib/schoolChasing.ts, mobile/lib/school/school_chasing.dart, mobile/lib/school/students_page.dart, mobile/lib/school/school_setup.dart, api/schools_family.go, api/voice_customers.go, api/invoices.go, engine/schools/claims.go, engine/schools/plans.go, engine/schools/chasing.go, engine/schools/clearance.go, engine/schools/inbox.go, engine/schools/family.go, engine/publicweb/family.go, engine/publicweb/templates/clean/family.html, engine/whatsapp/templates.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Payment plans

## What it is

A payment plan lets a family pay a child's fees in parts, each part by a day. The family asks for it on its fees page. The school approves it, changes it or declines it. Taskiem then follows whether each part is paid in time.

It is there once **Schools** is turned on.

A plan does not change how much is owed. While the family keeps to it, Taskiem sends no reminders about that child.

## When to use it

- A parent cannot pay everything at once, and wants to agree dates with you.
- A parent asked for a plan, and you must answer.
- You want to know who is behind on a plan.
- You are a parent, and you want to pay in parts.

## Words you will see

- **Instalment**: one part of the plan, an amount and the day it must be paid by.
- **Waiting for a decision**: the family asked, and the school has not answered.
- **Plan in good standing**: every part that is due is paid.
- **Plan in arrears** (web) or **Behind** (phone): a part is late, and not fully paid.
- **Plan paid up** (web) or **Paid up** (phone): every part of the plan is paid. If more is still owed, Taskiem treats the child as any other who owes.
- **Grace**: extra days after a part's day, before it counts as late.
- **Fees page**: the family's own page, opened from a link in the school's messages. It needs no Taskiem account.

## Where to find it

- **Web, a child's plan:** in the menu, choose **Schools**, then **Students**, and press the student. Go down to **Payment plans**. On a small screen, press **Menu** at the bottom first.
- **Phone, a child's plan:** tap the **School** tab, then **Students**, then the student. Go down to **Chasing**.
- **Families who are asking:** open **Debtors**. They are at the top, under **Families asking for a payment plan**. On the phone it is **Asking for a payment plan**.
- **All children on a plan:** open **Debtors** and choose **Plan in good standing** or **Plan in arrears** under **Show**. On the phone, tap **On a plan** or **Behind on a plan**.
- **Family:** open the link in any message from the school. Go down to **Ask for a payment plan**.
- **Chat:** a plan cannot be approved by typing.

## Who can use it

**An owner** approves and declines plans. So can somebody whose role the owner made with **school.approve** in it.

**An admin, an operator, a bursar, an auditor, a viewer, an exam officer and a head teacher** can see a plan. In place of the buttons, the web says "Someone who may approve for the school decides it." The phone says **Asked**.

**A teacher and the person at the gate** do not see plans.

**A family** can ask for a plan for its own children only, from its fees page.

The answer goes to the family by SMS, or on WhatsApp or Telegram if they asked your school for updates there. These may not be on yet for every school. Then the family can still read the answer on its fees page.

**When a family asks**, the bell on the web tells the owner, admins, operators and bursars, and anybody who may approve for the school. The request stays on **Debtors** until it is answered.

## How to

### Approve a plan

The family is told at once, and an approved plan cannot be taken back. The page says how much the child owes now, and how much of it the plan leaves out. When the plan is paid, reminders start again for what was left out.

**On the web**

1. In the menu, choose **Schools**, then **Students**, and press the student.
2. Under **Payment plans**, read the parts, the total, the family's message and what the child owes now.
3. Press **Approve…**.
4. Change an amount or a date if you like. Press **Add an instalment** for one more. To take one out, empty its amount and its date.
5. Write **A note to the family** if you like. The family reads it.
6. Press **Approve the plan**.

**On the phone**

1. Tap the **School** tab, then **Students**, then the student.
2. Under **Chasing**, tap **Look** beside **A payment plan asked for**. Read what the child owes now, under the parts.
3. Under **In how many parts**, keep the family's number, or tap 2, 3 or 4. Another number splits the same total evenly. To type your own amounts and dates, use the web.
4. Write a note to the family if you like, and tap **Approve the plan**.

**What happens next:** the web says "Approved." and how the family was told. The phone says "Plan approved; the family is told". The family gets a message with a link to its fees page, where the parts are. Reminders stop for this child while the plan is kept. The child can also be cleared, such as for exams, while the plan is kept.

**To undo it:** an approved plan cannot be changed or ended. To change it, the family asks for a new plan and you approve that. The newest approved plan is the one that counts.

### Decline a plan

The family is told at once.

**On the web**

1. In the menu, choose **Schools**, then **Students**, and press the student.
2. Under **Payment plans**, press **Decline…**.
3. Fill in **Why, for the family**. The family reads it word for word.
4. Press **Decline the plan**.

**On the phone**

1. Tap the **School** tab, then **Students**, then the student.
2. Under **Chasing**, tap **Look** beside **A payment plan asked for**.
3. Write why in **Note to the family (needed to decline)**. Tap **Decline**.

**What happens next:** the family gets a message that the plan was not approved. Your reason is on its fees page. Reminders go on as before.

**To undo it:** you cannot. The family can ask for a new plan.

### See if a family keeps to its plan

**On the web**

1. In the menu, choose **Schools**, then **Debtors**.
2. Under **Show**, choose **Plan in arrears** to see who is behind. The row says which part, how much is short and for how many days.
3. Press the student for the whole plan. It is under **Payment plans**, in **Chasing**.

**On the phone**

1. Tap the **School** tab, then **Debtors and reminders**.
2. Tap **Behind on a plan**.
3. Tap the student. **On a payment plan** says what is due next, and how many parts are paid.

**What happens next:** nothing changes, and nobody is told. Every payment the family made since you approved the plan counts, by any way of paying.

**To undo it:** there is nothing to undo.

### For parents: ask to pay in parts

You do not need a Taskiem account.

**On the web**

1. Open the link in any message from the school. It opens your fees page.
2. If you have more than one child in the school, choose the child.
3. Go down to **Ask for a payment plan**.
4. Type the first amount and the day you will pay it. Do the same for each part, up to six. The days must be in order. The page says how much is owed now. If your parts come to less, the rest is still owed.
5. Write a short message if you like, such as "My salary comes at month end".
6. Press **Ask for this plan**.

**On the phone**

1. Do the same. The link opens in your phone's browser.

**What happens next:** the page says "Thank you. The school will look at your request and tell you what it decides." You get a message when the school answers. Until then, nothing has changed, and the fees are still due on their day. Call the school too, so that it knows you asked.

**To undo it:** you cannot take it back on the page. Call the school. You can ask for another plan once the school has answered this one.

## Every setting

### Payment plan grace

- **What it does:** gives families some days after a part's day before the plan counts as behind. On the phone it is called **Grace on a plan's instalment**.
- **Choices:** a whole number of days, 0 to 60.
- **Starts as:** 0. A part not paid on its day is late the next day.
- **When you change it:** it counts at once, for every plan of the school. Families are not told.
- **Who can change it:** an owner.
- **Where:** web, **Schools**, **Settings**, **Payment plan grace**. Phone, **School**, **School settings**, under **Families**.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| Each guardian of the family with a phone number | WhatsApp or Telegram if they asked for updates there, if not SMS | You approve | That the plan is approved, in how many instalments, and a link to the fees page. The child is named by admission number |
| The same people | The same | You decline | That it was not approved, and a link to the fees page |
| Owners, admins, operators and bursars, and people who may approve for the school | The bell on the web | A family asks for a plan | Which child, by admission number, and that a plan is asked for |
| Owners, admins, operators and bursars | The bell on the web | A part is not paid in time | "A payment plan instalment was missed", with the admission number, the part and how much is short |

The family gets no message when a part is late. You can send a reminder then.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Each instalment needs an amount in naira." | Fill in the amount, or empty the whole line. |
| "Each instalment needs a date." | Choose the day. |
| "Instalments are in date order." | Put the earliest day first. |
| "A plan has at most six instalments." | Use fewer, bigger parts. |
| "Instalment 1 needs a date from today on." | The family's day has passed. Change it before you approve. |
| "To decline, write the family why in the note." | Write a note, then tap **Decline** again. |
| "The plan request was approved already." or "declined already" | Somebody else answered it. |
| "Nobody could be reached (no phone on file, or too many messages this hour)." | The plan is answered, but the family was not told. Check the guardian's phone number, and call the family. |

On the family's page:

| What the parent sees | What to do |
| --- | --- |
| "Give one to six instalments, each an amount and a date from today on, in date order." | Fill in an amount and a day for each part, the earliest first. |
| "The school has not decided your last request yet." | Wait for the answer, or call the school. |
| "This link has expired. Ask the school for a new one." | Use the link in the newest message, or ask for a new link. |

### The plan is paid up, but the child still owes

The plan was for less than the fees, or a later term was billed. You can send reminders again, and the child is no longer cleared by the plan. The family can ask for a new plan for what is left.

## What it does not do

- The school cannot write a plan itself on these pages. The family must ask first. If a parent tells you the dates in a message to your school's WhatsApp number or in the Taskiem app, you may be able to record them from the chat. See Customers' voice notes.
- It does not take money by itself on the days. The family pays each part as it pays any fees.
- It does not add a charge for paying late.
- It does not change the invoice's own due day. The child stays on **Debtors** while on a plan.
- It cannot cancel an approved plan.

## Questions people ask

**A plan is ₦30,000 by 5 January and ₦54,000 by 5 February. The parent paid ₦20,000 on 3 January. What happens?** On 6 January the plan is behind, ₦10,000 short, if the grace is 0.

**What if they pay two parts at once?** Good. Taskiem adds up everything paid since the plan was approved.

**Does money paid before the plan count towards it?** No. Only what is paid after you approve.

**Can a bursar approve?** No, unless you give them a role that may approve for the school.

**Will the parent get reminders while on a plan?** Not while it is kept. When a part is late, you can remind them again.

**Two children, one plan?** No. A plan is for one child. The family asks for each.

## Related

- Debtors and reminders (`schools/debtors-and-reminders`): see who is behind, and remind them.
- Promises to pay (`schools/promises`): a simple promise for one day, without parts.
- A family's fees page (`schools/family-page`): what parents see.
- Clearance (`schools/clearance`): how a plan clears a child.
- Customers' voice notes (`voice/customers-voice-notes`): a plan from a parent's own words.
