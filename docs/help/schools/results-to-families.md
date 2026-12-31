---
id: schools/results-to-families
title: Results sent to families
area: schools
also_called: [send results to parents, parent result, check my child's result, result link, result on WhatsApp, result by SMS, held result, withheld result, result withheld for fees, see the bursar, clear by override, release result, parent did not get result, not reached, no phone on file, "please see the bursar to collect it"]
for: [owner, staff, family]
who_can_see: [owner, admin, operator, exam officer, head teacher, bursar, auditor, viewer]
who_can_change: [owner]
needs: [schools, a published class, a guardian's phone number, text messages or a chat channel]
on: [web, phone]
sources: [web/src/pages/SchoolResultsFamilies.tsx, web/src/pages/SchoolResultsCheck.tsx, web/src/pages/SchoolResultsStudent.tsx, web/src/pages/SchoolResultsSetup.tsx, web/src/pages/SchoolClearance.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_check.dart, mobile/lib/school/results_pages.dart, mobile/lib/school/results_setup.dart, mobile/lib/school/school_clearance.dart, mobile/lib/school/school_chasing.dart, api/schools_results.go, api/schools_clearance.go, engine/schools/resultsfamily.go, engine/schools/clearance.go, engine/schools/family.go, engine/publicweb/family.go, engine/publicweb/templates/clean/family.html, engine/sender/sender.go, engine/access/access.go]
verified: b3899a269
---

# Results sent to families

## What it is

When you publish a class, Taskiem sends each student's family a message. The message has a link to the child's result and report card. If the school holds results for fees, a family that still owes is told to see the bursar.

This is there once **Schools** is turned on (`schools/turning-schools-on`).

## When to use it

- A parent says they did not get the result.
- You want to know which families were told to see the bursar.
- A family has a good reason, and you want to let the result go before the fees are paid.
- You are a parent, and you want to open your child's result.

## Words you will see

- **Families**: the part of a published class that says who was told.
- **Held**: the family was told to see the bursar, and was given no score, grade or average.
- **Cleared**: the fees for that term are settled, or the school let the child through.
- **Clear by override**: let one student through although the fees are not settled.
- **Sent once cleared**: the result was held at first and has now gone.
- **Not reached**, or **Can't be reached** on the phone: no guardian got the message.
- **Family page**: the page that opens from the school's link. It shows fees and results.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Results**, then a published class. Look for **Families**.
- **Phone:** tap **School**, then **Results**, then a published class. Under **Families**, tap **See them**.
- **Chat:** a parent may get the message on WhatsApp or Telegram. Staff cannot see this list in chat.
- **A parent:** open the link in the school's message.

## Who can use it

**To see who was told:** Owner, Admin, Operator, Exam officer, Head teacher, Bursar, Auditor and Viewer. A teacher does not see it.

**To clear a student by override:** an Owner. An owner can also make a role of the school's own that may do it. Others see no button.

**To send a fee reminder from the phone's list:** Owner, Admin, Operator and Bursar.

A held result is held from the family only. Staff who can open the class still see it.

**A parent** needs no account and no password. The link opens the page. A parent cannot open the school's own pages. Anyone who has the link can open it until it ends, so parents should not pass it on.

WhatsApp, Telegram, text messages and family pages may not be on yet for every school.

## How to

### For a parent: see your child's result

**On the web**

1. Find the newest message from the school.
2. Open the link in it. You do not need a password.
3. If you have more than one child there, choose the child's name at the top.
4. Go down to **Results**. You see the average, the place in class, and how many subjects your child passed.
5. Press **Open the report card**. You can save it or print it.

**On the phone**

1. Tap the link in the school's newest message, on WhatsApp, Telegram or SMS.
2. Tap your child's name if you have more than one child there.
3. Go down to **Results**, then tap **Open the report card**.

**What happens next:** the card opens. You can save it to your phone. Results of earlier terms are under **Earlier terms**.

**If it says "Please see the bursar to collect it":** the school is holding the result until that term's fees are settled. The page shows what is left to pay. When the school confirms your payment, the result comes to you by itself in a new message. If you have paid already, go to **I have paid some other way** on the page. Fill it in and press **Tell the school I have paid**.

**To undo it:** there is nothing to undo.

### See which families were told

**On the web**

1. Open the published class. **Families told** and **Held for fees** are at the top.
2. Go to **Families**. Each family that is held or not reached is listed.

**On the phone**

1. Open the published class. Go to **Families** and tap **See them**.
2. Choose **Held**, **Can't be reached** or **Sent once cleared**, when there is more than one.

**What happens next:** for each held student you see what is left to pay, and when and how the family was told. If the sentence at the top and the list do not agree, trust the list and the number **Families told**.

**To undo it:** there is nothing to undo.

### Let a held result go before the fees are settled

The result goes to the family at once and cannot be taken back. The fees stay owed.

**On the web**

1. Under **Families**, press **Clear by override** beside the student.
2. Type a **Reason**. It is kept.
3. Under **Ends on (optional)**, choose the last day it counts. If you leave it empty, it lasts to the end of the term.
4. Press **Clear the student**.

**On the phone**

1. Under **Families**, tap **See them**, then **Clear** beside the student.
2. Type the **Reason**. Choose a day under **Until (optional)** if you like.
3. Tap **Clear them**.

**What happens next:** the student counts as cleared for that term everywhere, also at the gate. The family gets a message that starts "…'s fees are cleared, thank you." They get these words even if they still owe, so tell them yourself what is left to pay.

**To undo it:** you can withdraw the override under **Clearance** (`schools/clearance`). The result that has gone stays with the family.

### Remind a held family about the fees

**On the web**

1. Do it from **Schools**, then **Debtors** (`schools/debtors-and-reminders`).

**On the phone**

1. Under **Families**, tap **See them**, then **Remind** beside the student.
2. Choose which reminder, read it, and tap **Send it**.

**What happens next:** the family gets the fee reminder. The result stays held until the fees are settled.

**To undo it:** a message that has gone cannot be called back.

### Reach a family that was not reached

**On the web**

1. Under **Families**, find the students marked **Not reached**.
2. **Add a phone** opens the student's page, but there is no place there to type one today. Bring in a file with one line for the child and the guardian's phone (`schools/import-students`).

**On the phone**

1. Under **Families**, tap **See them**, then **Can't be reached**.
2. **Add a phone** opens the student's page, with no place to type one. Bring in a file with one line for the child and the guardian's phone (`schools/import-students`).

**What happens next:** Taskiem tries again by itself, up to three times, a day apart, for a month after the results came out. If the result is not held for fees and you cannot wait, download the report card and give it to the parent (`schools/report-cards`).

**To undo it:** there is nothing to undo.

## Every setting

### Hold back results until fees are cleared

- **What it does:** when it is on, a family that still owes for the term is told to see the bursar. They see no score, grade or average.
- **Choices:** on or off. The phone calls it **Hold results until fees are cleared**.
- **Starts as:** on.
- **When you change it:** if you turn it off, every result that is held now goes to its family at once. That cannot be undone. If you turn it on, results already sent stay sent.
- **Who can change it:** Owner, Admin, Operator, Exam officer and Head teacher.
- **Where:** in **Results set-up**, on the web and the phone.

**What counts as cleared.** Only the fees of that same term count:

- the term's invoice is paid in full, or
- the family is on an approved payment plan and has kept to it, or
- an override is in force, or
- the class has nothing to pay for that term.

Part payment is not enough. For example, a term costs ₦102,500 and ₦30,000 is paid: the result stays held. If the class has fees but the student was not invoiced yet, the result is held too. Money owed from an earlier term does not hold a later result.

How long the link works is part of the family page's settings (`schools/family-page`). It starts as 3 days.

## Messages it sends

Every guardian with a phone number gets it. It goes on WhatsApp or Telegram if they get the school's updates there, and by SMS if not. Two children in one family means two messages. Each one starts with the school's name and ends with a link.

| When | What it says |
| --- | --- |
| The class is published | "Tolu Bello's First term 2026/2027 result is ready. See it and download the report card on your family page." |
| The class is published in the last term | "Tolu Bello's Third term 2026/2027 result is ready, with the session's. See it and download the report card on your family page." |
| The class is published and the result is held | "Tolu Bello's First term 2026/2027 result is ready. Please see the bursar to collect it. Your family page shows the fees." |
| A held student is cleared | "Tolu Bello's fees are cleared, thank you. The First term 2026/2027 result is on your family page now." |
| The school stops holding results | "Tolu Bello's First term 2026/2027 result is on your family page now." |
| A published result is corrected | "Tolu Bello's First term 2026/2027 result was corrected. The new report card is on your family page." |

A student with no scores gets no card, and the family gets no message.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No guardian could be reached: no phone on file" | The family has no phone number. It also shows when the family got too many messages in one hour, or the school has used up its text messages. | Check the family's phone number first. If it is there, Taskiem tries again the next day. |
| A held result did not go after the parent paid | The payment is not recorded, or it does not cover the whole term. | Look at the student's fees (`schools/payments`). When it is settled, the result goes by itself. |
| The parent opens an old link and sees an old average, or still sees "see the bursar" | An old link keeps what it showed on the day it was sent. | Tell them to open the newest message. |
| "This link has expired" | The link works for only a few days. | The parent presses **Send me a new link** on that page, or the school sends one from the student's page (`schools/family-page`). |
| There is no **Clear by override** | You are not an owner, or no family is held. | Ask an owner. |
| The parent types the code on the card and is told no card has it | At present this check does not find real cards either. | Ask the school office. Do not take it to mean the card is false. |

**A parent did not get any message:** check that the class is **Published**, then look for the child under **Families**. If the child is not listed there, the message was sent. Check the phone number with the parent.

## What it does not do

- It does not put scores in the message itself. They are on the page.
- It does not send one result again with a button. The parent can ask for a new link on an old one.
- It does not take back a result that has gone, even if a payment is cancelled later.
- It does not hold a result because of fees from another term.
- Parents cannot answer about the result, or ask for a correction, on the page.

## Questions people ask

**I am a parent. Do I need the Taskiem app?** No. The link opens on any phone with the internet.

**Can another parent see my child's result?** Only if they have your link. Do not share it.

**The father and the mother both have phones. Who gets it?** Both, if both numbers are with the school.

**We don't want to hold results. What do we do?** Turn it off in Results set-up before you publish. If results are held now, turning it off sends them all.

**A parent agreed to pay in three parts. Is the result held?** Not while the plan is approved and they pay on time.

## Related

- Approve and publish results (`schools/approve-and-publish`): this sends the messages.
- Clearance (`schools/clearance`): who is cleared, and overrides.
- Family page (`schools/family-page`): the page parents open, and how long a link works.
- Report cards (`schools/report-cards`): download a card yourself.
- Corrections (`schools/corrections`): when a published result is wrong.
- Payment plans (`schools/payment-plans`): paying in parts.
- Debtors and reminders (`schools/debtors-and-reminders`): ask families to pay.
