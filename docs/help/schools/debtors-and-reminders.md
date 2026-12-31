---
id: schools/debtors-and-reminders
title: Debtors and reminders
area: schools
also_called: [who owes school fees, unpaid fees, outstanding fees, fee defaulters, parents owing, chase parents, fee reminder, remind parents, send reminder, aging, ageing, final notice, list of debtors, debtors spreadsheet, reminder wording, change the reminder message, rung]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, a sent term invoice, a guardian with a phone number]
on: [web, phone, chat]
sources: [web/src/pages/SchoolDebtors.tsx, web/src/pages/Schools.tsx, web/src/lib/schoolChasing.ts, mobile/lib/school/school_chasing.dart, mobile/lib/school/students_page.dart, mobile/lib/school/school_setup.dart, mobile/lib/school/school_tab.dart, api/schools_chasing.go, api/chat_school_words.go, api/voice_ai_acts.go, mobile/lib/voice/voice_school.dart, engine/schools/chasing.go, engine/schools/remind_preview.go, engine/schools/promises.go, engine/schools/plans.go, engine/schools/family.go, engine/whatsapp/templates.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Debtors and reminders

## What it is

This page shows every student who still owes on an invoice you sent, and by how many days it is late. From it you send a fee reminder to the families you choose. The reminder has a link to the family's fees page.

It is there once **Schools** is turned on.

## When to use it

- You want to know who owes, and how much in all.
- You want to remind some families, or all the families of a class.
- You want the list as a spreadsheet, for a meeting.
- You want the reminder to say it in your school's own words.

## Words you will see

- **Debtor**: a student with money still to pay on a sent invoice, of this term or an earlier one.
- **Aging**: the debts sorted by how late they are: **Not yet due**, **0 to 7 days**, **7 to 14 days**, **14 to 30 days** and **Over 30 days**.
- **Rung**: which of the three reminders to send. **1** is gentle, **2** is firmer and **3** is final.
- **Skipped**: chosen, but not sent a reminder. Taskiem says why.
- **Promise**: a day the family said it will pay.
- **Plan**: an agreement to pay in parts.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Debtors**. On a small screen, press **Menu** at the bottom first.
- **Phone:** tap the **School** tab, go down to **Go to**, and tap **Debtors and reminders**. To remind one family, open the student's page and tap **Remind**. Then choose which reminder, read it, and send it.
- **Chat:** type `who owes in JSS 2`, or `remind the Okafors`. In the school menu, use **Who owes, by how late** and **Remind about fees**.
- **The wording, web:** **Schools**, then **Settings**, then **Reminder wording**.
- **The wording, phone:** the **School** tab, then **School settings**, then **Reminders**.

## Who can use it

**An owner, an admin, an operator and a bursar** can see the list and send reminders.

**An auditor, a viewer, an exam officer and a head teacher** can see the list and download it. They have no ticks and no button to send.

**A teacher and the person at the gate** do not see it.

**Children's names are hidden on the web** until **Show names** is pressed. An owner has that button, and anybody the owner gave the right to. Others see the admission number and a hidden name. On the phone, names show to people who may see them. The others see "names hidden".

**Only an owner** changes the wording.

Reminders go by SMS, or on WhatsApp or Telegram if the guardian asked your school for updates there. These may not be on yet for every school, and your plan has a number of messages. If they are off, the result says that nobody was reached.

## How to

### See who owes

**On the web**

1. In the menu, choose **Schools**, then **Debtors**.
2. Under **Aging**, press an age, such as **Over 30 days**, to see only those students. Press it again to see all.
3. Choose a **Class**, or choose under **Show**, such as **Promise missed or part paid**.
4. Press an admission number to open the student.

**On the phone**

1. Tap the **School** tab, then **Debtors and reminders**.
2. Tap a column to see one age only.
3. Tap **All classes** to choose a class. Tap **With a promise**, **Behind on a plan** or another choice.
4. Tap a student to open their page.

**In chat**

1. Type `who owes in JSS 2`, with the name of your class.
2. Taskiem says how much the class owes, how many students, how many are overdue, and who owes the most.

**What happens next:** nothing changes, and nobody is told.

**To undo it:** there is nothing to undo.

### Send a reminder

**The message goes to the families at once, and cannot be called back.** You can choose at most 50 students in one send.

**On the web**

1. In the menu, choose **Schools**, then **Debtors**.
2. Tick the students. Or press **Select the first 50**. It takes the first ones on the list you are looking at, so press an age or choose a class first. The number is smaller if fewer owe. For the next 50, send to these, then tick the ones below them.
3. If a family has two children who owe, tick both, so that one message names both.
4. Under **Rung**, choose **1: gentle**, **2: firmer** or **3: final**.
5. Press the button, such as **Send reminder 1 about 5 students…**. Nothing is sent yet.
6. Read how many families get it, who is left out and why, and the words. Then press **Send**, or **Not now** to stop.

**On the phone**

1. Tap the **School** tab, then **Debtors and reminders**.
2. Tap the round tick beside each student. Then tap **Send**.
3. Taskiem picks a reminder by how late they are. Tap **1 Gentle**, **2 Firmer** or **3 Final** to change it.
4. Read the words, and who is under **Left out** and why.
5. Tap **Send to 4 families**. The number is yours.

**In chat**

1. Type `remind the Okafors`, `remind Kemi` or `remind JSS 2 parents`.
2. Taskiem reads the message back, and says who is not reminded and why.
3. Tap **Yes**, or type `yes`. To stop, tap **Cancel**.

**What happens next:** each guardian with a phone number gets one message, with a link to the family's fees page. The web lists every student, with "sent" or "skipped" and why. The phone says how many families got it, and how many could not be reached. The day of the reminder shows beside the student.

**Taskiem skips a family when:**

- it promised to pay by a day that has not passed
- it keeps to a payment plan
- it got the same reminder about that child today already
- the student has no guardian.

**To undo it:** you cannot. If you sent it by mistake, call the family.

### Remind by speaking

Nothing goes to a family before you press **Send**.

**On the web**

1. Press **Say it** at the bottom of the menu, and say "remind the Okafors", or "remind parents that owe fees".
2. Open **Voice**, beside **Say it**, and press the message under **Questions**.
3. Read it, and press **Send**.

**On the phone**

1. Hold the round microphone at the bottom, and say the same.
2. Read the message, and tap **Send**.
3. If you leave it, it waits. Tap the **School** tab, and look under **Needs you** for **Reminders not sent**. Tap **Send**, **Don't send** or **Change it**.

**In chat**

1. Send the words as a voice note to Taskiem on WhatsApp or Telegram.
2. Read what comes back, and tap **Send**.

**What happens next:** when you press **Send**, the families get the same message as from the page.

**To undo it:** before you send, press **Don't send**. After that, you cannot.

### Download the list

The file has children's data in it. Share it only with people who may see it.

**On the web**

1. In the menu, choose **Schools**, then **Debtors**.
2. Choose the class or the age you want. Then press **Download CSV**.

**On the phone**

1. Tap the **School** tab, then **Debtors and reminders**.
2. Tap the share mark at the top, **Share as a spreadsheet**.

**In chat**

You cannot get the file in chat.

**What happens next:** you get a file that opens in Excel or Google Sheets. The families are not told.

**To undo it:** delete the file.

### Write the reminders in your own words

Only an owner can do this. You can write each of the three reminders.

**On the web**

1. In the menu, choose **Schools**, then **Settings**. Go to **Reminder wording**.
2. Write in the box of the reminder you want to change. Where you want the amount, type `{balance}`. Taskiem fills it in for each family.
3. Read the **Preview**.
4. Press **Save the wording**.

**On the phone**

1. Tap the **School** tab, then **School settings**.
2. Under **Reminders**, tap **1 Gentle**, **2 Firmer** or **3 Final**.
3. Write under **What it says**, and tap **Save**.

**In chat**

You cannot change the wording in chat.

**What happens next:** the next reminder uses your words. If you leave out the link, Taskiem adds it at the end. By SMS, long words may go as a shorter usual text. So keep it short.

**To undo it:** on the web, empty the box and save. On the phone, tap **Use the default words**. The usual words come back.

## Every setting

### Aging

- **What it does:** shows only the students who are late by so many days. On the phone these are the columns.
- **Choices:** **Not yet due**, **0 to 7 days**, **7 to 14 days**, **14 to 30 days** or **Over 30 days**.
- **Starts as:** all of them.
- **When you change it:** only the list changes.
- **Who can change it:** everybody who sees the page.
- **Where:** web and phone, **Debtors**.

### Class

- **What it does:** shows one class only.
- **Choices:** all classes, or one.
- **Starts as:** **All classes**.
- **When you change it:** the list and the totals change.
- **Who can change it:** everybody who sees the page.
- **Where:** web and phone, **Debtors**.

### Show

- **What it does:** shows students by their promise or plan.
- **Choices:** **Everyone**, **With a promise to pay**, **Promise missed or part paid**, **Plan in good standing**, **Plan in arrears** or **No promise or plan**. The phone says **With a promise**, **Missed or part paid**, **On a plan**, **Behind on a plan** and **Nothing yet**.
- **Starts as:** **Everyone**.
- **When you change it:** only the list changes.
- **Who can change it:** everybody who sees the page.
- **Where:** web and phone, **Debtors**.

### Rung

- **What it does:** says which of the three reminders goes. On the phone, choose it in **Send a reminder**.
- **Choices:** **1** gentle, **2** firmer or **3** final.
- **Starts as:** **1** on the web. On the phone and in chat, Taskiem suggests one.
- **When you change it:** it counts for this send only.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web, **Debtors**. Phone, **Send a reminder**.

### Reminder wording

- **What it does:** says what each of the three reminders tells the family.
- **Choices:** your own words, at most 600 characters for each. Taskiem can fill in `{balance}`, `{child}`, `{account_number}`, `{due_date}` and `{link}`. No other word in `{ }` works.
- **Starts as:** Taskiem's usual words. Reminder 1 is: "A friendly reminder: ₦89,400 is outstanding on Ebube Nwosu's school fees, due 28 Sep 2026. You can pay by transfer to the account number on your fees page." The link follows.
- **When you change it:** it counts from the next reminder. Reminders that were sent do not change.
- **Who can change it:** an owner.
- **Where:** web, **Schools**, **Settings**. Phone, **School settings**, **Reminders**.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| Each guardian with a phone number | WhatsApp or Telegram if they asked for updates there, if not SMS | You send a reminder | Your school's name, the balance, the child's name, the day it was due, how to pay and a link to the fees page |

No reminder goes by itself from this page. Somebody must send it. To have them go by themselves on two days a week, an owner sets up the **Remind families of school fees every week** template: on the web, **Build**, then **Templates**. No email is sent.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "At most 50 per send, so a slip cannot message the whole school." | Send to 50. Then choose the next ones. |
| "skipped: a promise to pay by 8 Jan 2027" | Wait for the day, or withdraw the promise. |
| "skipped: a payment plan in good standing" | The family keeps to its plan. Nothing to do. |
| "skipped: the family was sent reminder 1 today already" | They were reminded about this child today. Wait until tomorrow. A brother or sister you forgot can still go today. |
| "skipped: no family to send to: add a guardian on Families" | Add a guardian with a phone number. |
| "No guardian could be reached (no phone, or messages are off)" | Correct the phone number. Then send the reminder again. You need not wait for tomorrow. |
| "{name} is not a placeholder. Use {balance}, {child}, {account_number}, {due_date} or {link}." | Use only those words in `{ }`. |
| "A rung's wording has up to 600 characters." | Write less. |
| "You can't record school fees or send reminders" (chat) | Your role may not. Ask an owner. |

### A student who owes is not in the list

Look at **Class**, **Show** and **Aging**: one of them may hide the student. An invoice that is still a draft does not count either. Send it first.

### A parent paid, but still shows as owing

The payment may wait for a second person, or it may not be matched to the child yet. Look at the student's page before you send a reminder.

## What it does not do

- It does not send reminders by itself. That is what the **Remind families of school fees every week** template does, if an owner sets it up.
- It does not send to more than 50 students at once.
- It does not remind a student who is not invoiced.
- It does not add a charge for paying late, or stop a child from coming to school.
- It does not remind a family that keeps to its plan or promise, even if you tick it.

## Questions people ask

**Does each parent get one message for each child?** Each guardian gets one message with all the children you ticked. Tick the brothers and sisters together. If you forget one, you can still send the same reminder for that child today, and the family gets a second message.

**Can I send reminder 3 first?** Yes. You choose. It says "Final notice", so use it with care.

**Do parents see other families' debts?** No. Each message and fees page has only that family's children.

**Can a parent reply?** They can pay or ask for a payment plan on the fees page. For anything else they should call the school.

**What is the total at the top?** All that is still owed on sent invoices, whether the day has come or not.

## Related

- Promises to pay (`schools/promises`): record the day a family will pay.
- Payment plans (`schools/payment-plans`): agree to pay in parts.
- Families (`schools/families`): correct a guardian's phone number.
- A family's fees page (`schools/family-page`): what the link opens.
- Invoice the term (`schools/invoice-the-term`): send the invoices first.
- Messages waiting to be sent (`voice/messages-to-send`): reminders you said by voice.
- Debtors (who owes you) (`invoices/who-owes-you`): the same for customers who are not students.
