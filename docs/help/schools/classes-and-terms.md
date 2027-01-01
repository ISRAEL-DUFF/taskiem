---
id: schools/classes-and-terms
title: Classes, sessions and terms
area: schools
also_called: [classes, add a class, arms, class arm, JSS 1 A, session, school year, academic year, 2026/2027, term, first term, second term, third term, start a term, resume, resumption, new term, fees due date, enrol, enrolled, class order, ends the session, change term dates]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools]
on: [web, phone]
sources: [web/src/pages/Schools.tsx, web/src/lib/schools.ts, mobile/lib/school/school_setup.dart, mobile/lib/school/school_tab.dart, api/schools.go, engine/schools/classes.go, engine/schools/terms.go, engine/schools/promotion.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Classes, sessions and terms

## What it is

This page holds the classes of your school, its school years, and the terms in each year.

It is the first thing to fill in. Students go into classes, and fees are set for a class in a term. The page is there once **Schools** is turned on.

## When to use it

- You are setting up your school for the first time.
- You open a new class, or a second arm of one.
- A new school year is coming.
- A new term begins, and you want to send out its fees.
- The dates of a term change, or the day its fees are due.

## Words you will see

- **Class**: such as Nursery 1, Primary 4 or JSS 1.
- **Arm**: one of two or more groups of the same class, such as A and B in JSS 1 A and JSS 1 B.
- **Order**: a number that says which class comes after which. A child moves up from one number to the next at the end of the year.
- **Session** (**School year** in one place on the phone): a school year, such as 2026/2027.
- **Term**: a part of the session. Most schools have three.
- **Current term**: the term that is running. There is one at a time.
- **Not started** (**Planned** on the phone): a term you added and have not started.
- **Past**: a term that is over. You can read it and not change it. The one thing you can still set is whether it ends the session.
- **Fees due**: the last day to pay. Lateness counts from it.
- **Enrolled**: put in a class for the term, so that the child can have an invoice.
- **Ends the session**: this is the last term of the year. Its results also show the average for the whole year.

## Where to find it

- **Web:** in the menu, open **Schools**, then **Classes and terms**.
- **Phone:** the **School** tab, then under **Go to**, tap **Classes, terms and fees**.
- **Chat:** you cannot set these up in chat. Type `how many students are in JSS 2` to count a class.

## Who can use it

An Owner, Admin, Operator, Auditor, Viewer, Bursar, Exam officer or Head teacher sees the page.

Only an Owner, Admin, Operator or Bursar adds classes, sessions and terms, starts a term or changes one. The others see no buttons.

## How to

### Add your classes

Add them from the lowest to the highest. Classes of the same level share one order number, and that is what makes promotion work at the end of the year.

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Under **Add a class**, fill in **Name**, such as JSS 1.
3. If the class has more than one group, fill in **Arm (optional)**, such as A.
4. Look at **Order**. Taskiem puts the next number. After you add an arm, it keeps the same number for the next arm.
5. Press **Add class**.
6. Do the same for the next class.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**.
2. Tap the plus at the top, then **A class**.
3. Fill in **Name**, and **Arm (optional)** if there is one.
4. Look at **Order in the list**. Taskiem puts the next number. For a second arm of a class, type the same number as the first arm.
5. Tap the button that says **Add** and the class's name.

For example:

| Name | Arm | Order |
| --- | --- | --- |
| Primary 6 | | 1 |
| JSS 1 | A | 2 |
| JSS 1 | B | 2 |
| JSS 2 | A | 3 |

**What happens next:** the class is in the list, with "0 students" and its order. You can now add students to it.

**To undo it:** remove the class. See the next task.

### Rename or remove a class

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Beside the class, press **Change**. Correct the **Name**, **Arm** or **Order**, and press **Save**.
3. To remove a class with no students, press **Remove** beside it, and **Remove** again.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**, and go down to **Classes**.
2. Beside the class, tap **Change**. Correct it, and tap **Save**.
3. To remove a class with no students, tap **Change**, then **Remove the class**, then **Remove**.

**What happens next:** the students stay in the class, and the new name shows everywhere. A class that a student was ever in is kept, and cannot be removed.

**To undo it:** change the name back. Add a removed class again.

### Add a session

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Under **Add a session**, look at **Session**. Taskiem writes the next year for you.
3. Correct it if you need to. Write it as two years, such as 2026/2027.
4. Press **Add session**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**.
2. Tap the plus at the top, then **A session**.
3. Look at **School year**, and correct it if it is not the year you want.
4. Tap the button that says **Add** and the year.

**What happens next:** the session is on the page and has no terms yet.

**To undo it:** a session cannot be removed on any page.

### Add a term

Add the session first.

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Under the session, find **Add a term**. Taskiem writes the name of the next term.
3. Choose the day it **Starts**, the day it **Ends** and the day **Fees due**.
4. Press **Add term**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**.
2. Tap the plus at the top, then **A term**.
3. Look at **Session**, and choose another if you need to.
4. Look at the **Term**'s name.
5. Choose **Starts**, **Ends** and **Fees due**.
6. Tap **Add the term**.

**What happens next:** the term is under its session, and is not started. You can set its fees now, before it starts. The third term is marked as the end of the session.

**To undo it:** remove the term, as below, before it starts.

### Remove a term you added by mistake

You can do this only while the term is not started.

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Beside the term, press **Remove**. Read the question, and press **Remove it**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**, and tap the term.
2. Tap **Change**, then **Remove the term**, then **Remove**.

**What happens next:** the term is gone, with the fees you set for it. No student was in it, so nothing else changes.

**To undo it:** add the term again, and set its fees again.

### Start a term

**Look at the name of the term before you start it. Starting a term cannot be undone.** The term before becomes past, and nobody can change it again. If you skip a term, it can never be started. Taskiem names the term that would be skipped, and the day the new one begins, before you agree.

At the start of a new school year, promote the students first, so that each child starts in the new class.

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Beside the term, press **Start…**.
3. Read what happens. Press the button with the term's name, such as **Start Second term now**. If a term is skipped, the button is red and names it. To stop, press **Cancel**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**.
2. Beside the term, tap **Start**.
3. Read "Start Second term now?", and tap **Start it**. If a term is skipped, the question names it, and the button is **Skip and start**. To stop, tap **Not now**.

**What happens next:** the web says, for example, "Second term 2026/2027 is the current term: 40 students enrolled." The phone says "Second term has started: 40 enrolled". Every active student is enrolled in the class they are in now. No parent is told, and no invoice is sent. You invoice the term yourself.

Taskiem does not start a term by itself on its first day. You press the button.

**To undo it:** it cannot be undone.

### Change a term's dates or the day fees are due

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Beside the term, press **Change dates**. A past term does not have it.
3. Change the name, **Starts**, **Ends** or **Fees due**, and press **Save**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**.
2. Tap the term.
3. Tap **Change** at the top. A past term does not have it.
4. Change the name, **Starts**, **Ends** or **Fees due**.
5. Tap **Save**.

**What happens next:** the web says "Term changed". The phone says, for example, "Second term saved". An invoice already made keeps its own due day. Nobody gets a message.

**To undo it:** change it back the same way.

### Say which term ends the session

Do this if your school year does not end with the third term.

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Beside the term, press the button with its name, such as **Second term ends the session**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**, and tap the term.
2. Under **At its end**, turn on **Ends the session**.

**What happens next:** the web says, for example, "Second term now ends 2026/2027: its results show the session's." A session has one last term, so the term that had it before loses it. You can do this for a past term too.

**To undo it:** press the button beside the right term. On the phone, turn on the switch in the right term.

## Every setting

### Order

On the phone this is **Order in the list**.

- **What it does:** says which class comes after which. At the end of the year, children move from one number to the next.
- **Choices:** a whole number from 0 to 1000. Arms of one class have the same number.
- **Starts as:** the number after your highest class. On the web, it stays the same after you add an arm.
- **When you change it:** the next promotion follows it. Press **Change** beside the class.
- **Who can change it:** an Owner, Admin, Operator or Bursar.
- **Where:** web and phone.

### Fees due

- **What it does:** is the last day to pay the term's fees. Reminders and lateness count from it.
- **Choices:** any day up to the last day of the term.
- **Starts as:** empty. You must choose one.
- **When you change it:** it counts for invoices made from then on. Invoices already made keep their day.
- **Who can change it:** an Owner, Admin, Operator or Bursar.
- **Where:** web and phone.

### Ends the session

- **What it does:** marks the last term of the year. Its results also show the averages and positions of the whole session.
- **Choices:** one term in each session.
- **Starts as:** the third term.
- **When you change it:** it moves from the term that had it to the one you choose.
- **Who can change it:** an Owner, Admin, Operator or Bursar.
- **Where:** web and phone.

## Messages it sends

None. Adding classes and terms, and starting a term, tells nobody. Parents hear from you when you send the invoices.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "Give the class a name, such as JSS 1 or Primary 4." | The name is empty. | Fill it in. |
| "The school has a class JSS 1 A already." | You added it before. | Use that one, or give another arm. |
| "A class's name has up to 60 characters." or "An arm has up to 20 characters, such as A or Gold." | It is too long. The phone takes up to 40 and 10. | Make it shorter. |
| "Give the order as a whole number from 0 to 1000: classes go up in this order." | The order is empty or is not a whole number. | Type a number. |
| "Write the session as two years, such as 2026/2027." | It is written another way. | Write both years, with a stroke between them. |
| "The second year follows the first, such as 2026/2027." | The two years do not follow each other. | Correct the second year. |
| "The school has the session 2026/2027 already." | You added it before. | Add the terms under it. |
| "Give the term a name, such as First term." | The name is empty. | Fill it in. |
| "Give the term's start, end and the date fees are due." | A date is missing. | Choose all three. |
| "The term ends after it starts." | The end is before the start. | Correct the dates. |
| "Fees are due by the end of the term." | The due day is after the term ends. | Choose an earlier day. |
| "the session has a term named First term already" | You added that term before. | Give the new term another name. |
| "First term 2026/2027 is past: past terms are read-only" or "First term 2026/2027 is past and read-only" | The term is over. | Work in the current term. |
| "Second term 2026/2027 starts before the current term, Third term 2026/2027" | A later term is running, so this one cannot start. | It cannot be started any more. Go on with the current term. |
| **Add the term** stays grey on the phone. | A date is missing. | Choose the three dates. |
| "Add a session first, such as 2026/2027: a term is in one." (phone) | There is no session yet. | Tap the plus, then **A session**. |
| There is no **Start…** button. | The term has started already, or your role may only look. | Read what the page says beside the term. Ask the bursar or an owner. |
| "The Schools area is off for this business. An owner turns it on in Settings > Schools." | Schools is off. | Ask an owner. |

## What it does not do

- It does not remove a class that a student was ever in.
- It does not remove a session, or a term that has started.
- It does not start or end a term by itself.
- It does not send invoices when a term starts.
- It does not move children to the next class. **Promotion** does that.
- It does not keep holidays, a timetable or a school calendar.

## Questions people ask

**What do I add first?** The classes, then the session, then its terms. Then bring in the students, and start the term.

**Can I set fees for a term that has not started?** Yes. You can invoice it only once it has started.

**A child joined after the term started. Are they enrolled?** Yes, at once, when you add them.

**I started the wrong term. What now?** It cannot be undone. Go on with the term that is running, and correct its dates. The term you skipped can never be started, and its name stays taken. If nothing was invoiced yet, set the fees for the term that is running before you invoice it.

**We have only two terms. What do I do?** Add two, and mark the second as the end of the session.

**I spelt a class wrong. Can I correct it?** Yes. Press **Change** beside the class, on the web or the phone.

**When do I add next year's session?** Any time. Its first term does not run until you start it.

## Related

- A term's fees (`schools/term-fees`): what each class pays in the term.
- Invoicing a term (`schools/invoice-the-term`): sending the fees to families.
- Students (`schools/students`): putting children in the classes.
- Promotion (`schools/promotion`): moving everybody up at the end of the year.
- Results (`schools/results`): averages for the whole session.
- Turning Schools on (`schools/turning-schools-on`): if you cannot see this page.
