---
id: schools/promotion
title: Promotion at the end of the year
area: schools
also_called: [promotion, promote students, move up, next class, end of session, end of year, repeat the class, repeat, graduate, graduation, leaving the school, new session, change everybody's class, promoted twice, undo promotion]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, a session, active students]
on: [web, phone]
sources: [web/src/pages/Schools.tsx, web/src/lib/schools.ts, mobile/lib/school/school_setup.dart, api/schools.go, engine/schools/promotion.go, engine/schools/classes.go, engine/schools/students.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Promotion at the end of the year

## What it is

**Promotion** moves the whole school up one class in one step, at the end of a session. JSS 1 goes to JSS 2, and the last class graduates.

You first choose the children who do not move up like the others: those who repeat, leave, or graduate early. It is there once **Schools** is turned on.

## When to use it

- The last term is over, and the results are ready.
- You are about to start the first term of a new session.
- You want to see who moved at the end of a session.

Do it once, between the two. Do not do it in the middle of the year.

## Words you will see

- **Session**: a school year, such as 2026/2027.
- **Move up**: the child goes to the next class.
- **Repeat the class** (**Repeat** on the phone): the child stays in the same class.
- **Leaving the school** (**Leave** on the phone): the child becomes Withdrawn.
- **Graduate**: the child has finished, and becomes Graduated.
- **Exceptions** (on the phone): the list where you choose who does not move up.
- **Order**: the number of a class. It says which class is next.

## Where to find it

- **Web:** in the menu, open **Schools**, then **Classes and terms**. Under the session, press **Promotion at the end of 2026/2027**. The year is that of your session.
- **Phone:** the **School** tab, then **Classes, terms and fees**, then **Promotion at the end**. It says **Promotion** when no term is running.
- **Chat:** promotion is not in chat.

## Who can use it

Only an Owner, Admin, Operator or Bursar promotes the students.

An Auditor, Viewer, Exam officer or Head teacher can open the page and look. They have no button.

Names are hidden: you see the admission number and the first letter of the name. On the web an owner can press **Show names**, and that is written in the Audit log. On the phone an owner sees the names.

## How to

### Get ready for promotion

**On the web**

1. Check that the last term of the session is over, and that its fees and results are done.
2. Open **Schools**, then **Classes and terms**. Read the **Order** of each class. Arms of one class have the same number, and each higher class has a higher number.
3. Press **Promotion at the end of 2026/2027**. Under **Classes**, read where each class goes, such as "JSS 1 A → JSS 2 A (32 students)".
4. If a class goes to the wrong place, stop. Its order is wrong. Go back to **Classes and terms**, press **Change** beside the class, and correct the **Order**.
5. Make a list of the admission numbers of those who repeat, leave, or graduate early.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**, then **Promotion at the end**.
2. Read where each class goes, such as "JSS 1A → JSS 2A".
3. Make a list of the admission numbers of those who repeat, leave, or graduate early.

**What happens next:** nothing has changed yet. You are only looking.

**To undo it:** there is nothing to undo.

### Promote the students

**This happens once for a session and cannot be undone.** It can be done once the last term of the session has started, and before the first term of the next session starts. Wait until the last term is over.

**On the web**

1. Open **Schools**, then **Classes and terms**, and press **Promotion at the end of 2026/2027**.
2. Under **Students**, find each child who does not move up. In **At the end of the session**, choose **Repeat the class**, **Leaving the school** or **Graduate**.
3. Read the line above the list, such as "36 students move up, 2 repeat, 2 graduate." Check it with your own count. The question says it again before you agree.
4. Press **Promote…**.
5. Press the button with the year, such as **Promote 2026/2027 now**. To stop, press **Cancel**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**, then **Promotion at the end**.
2. Under **Exceptions**, tap each child who does not move up. Choose **Repeat**, **Leave** or **Graduate**.
3. At the foot, tap the button with the year, such as **Promote 2026/2027…**.
4. Read the question. It says how many move up, repeat, leave and graduate. Tap **Promote**. To stop, tap **Not now**.

**What happens next:** the web says, for example, "2026/2027 promoted: 36 students move up, 2 repeat, 2 graduate." The phone says "2026/2027 is promoted". Every child is in the new class now. Those who left are **Withdrawn**, and those who finished are **Graduated**. If the last term is still running, it keeps each child in the class they had in it. No parent is told, and no invoice is sent or changed.

**To undo it:** it cannot be undone. To correct one child, open the child's page.

Choices you made and did not save are lost when you leave the page. Do it all in one sitting.

### See who moved

**On the web**

1. Open **Schools**, then **Classes and terms**.
2. Under the session, beside **Promoted**, press **See who moved**.
3. Read **Who moved**: each child, the class before, and what happened. An owner can press **Show names**.

**On the phone**

1. Open the **School** tab, then **Classes, terms and fees**.
2. Under the session, tap **Promoted**.
3. Read **Who moved**. Tap a child to open their page.

**What happens next:** nothing changes. For a promotion made before this list was kept, you read that the list was not kept.

**To undo it:** there is nothing to undo.

### Correct one child after promotion

**On the web**

1. Open **Schools**, and open the child. Choose **Everyone** in **Status** if the child left or graduated.
2. In **Move to**, choose the right class, and agree.
3. In **Status**, choose **Active** if the child is still in the school, and agree.

**On the phone**

1. Open the **School** tab, then **Students**, and open the child.
2. Tap the three dots at the top.
3. Tap **Move to another class**, or **Change the status**.

**What happens next:** the child is in the right class at once. Do this before you start the new term, so that the child gets the right fees.

**To undo it:** choose the class or the status that was there before.

### Start the new session

**On the web**

1. After promotion, open **Schools**, then **Classes and terms**.
2. Add the new session and its terms, if they are not there.
3. Start its first term. Every active child is enrolled in the new class.

**On the phone**

1. After promotion, open the **School** tab, then **Classes, terms and fees**.
2. Tap the plus to add the new session and its terms, if they are not there.
3. Tap **Start** beside its first term.

**What happens next:** the new year is running, with everybody in their new class.

**To undo it:** starting a term cannot be undone.

## Every setting

### At the end of the session

On the phone this is under **Exceptions**.

- **What it does:** says what happens to one child when you promote.
- **Choices:** on the web **Move up to** the next class, **Repeat the class**, **Leaving the school** or **Graduate**. On the phone **Move up**, **Repeat**, **Leave** or **Graduate**. A child in the last class cannot move up.
- **Starts as:** move up. In the last class it is graduate.
- **When you change it:** nothing happens until you promote. Then it is done for that child, once.
- **Who can change it:** an Owner, Admin, Operator or Bursar.
- **Where:** web and phone.

How Taskiem finds the next class:

| The child is in | The child goes to |
| --- | --- |
| JSS 1 A, and there is a JSS 2 A | JSS 2 A |
| JSS 1 C, and there is no JSS 2 C | The first arm of JSS 2 |
| The class with the highest order | Nowhere. The child graduates |

## Messages it sends

None. Parents are not told that a child moved up, repeated or graduated. Results are sent to families from another page.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "2026/2027 was promoted on 24 July 2027: a session is promoted once" | It is done already. | Correct single children on their own pages. |
| "a term of a later session has started: promote 2026/2027 before the next session's first term starts" | The new year is running. | It is too late to promote. Move the children on their own pages, or bring in a file with their new classes. |
| "The last term of 2026/2027 has not started, so it is too early to promote." (the exact words name your session) | The year is not at its end. | Come back when the last term is running or over. If the year ends with another term, mark that term on **Classes and terms**. |
| "there are no active students to promote" | Nobody in the school is Active. | Look at your students under **Everyone**. |
| A class is shown going to another arm of the same class. | Those arms have different order numbers. | Do not promote. Give the arms the same **Order** on **Classes and terms**. |
| A class is shown as going to graduate, and it is not the last class. | The class after it is not there, or has a lower order. | Add the next class first, or correct its order. |
| The children moved up twice. | Two sessions were promoted. | Bring in a file with each child's admission number and right class. |
| There is no **Promote…** button. | Your role may only look, or it is done already. | Read the top of the page. Ask the bursar or an owner. |
| I cannot see names. | They are hidden from everybody but an owner. | Use the admission numbers, or ask an owner. |

## What it does not do

- It does not look at results. You choose who repeats.
- It does not work before the last term of the session has started.
- It does not keep your choices if you leave the page.
- It does not start the new session or its first term.

## Questions people ask

**When do I press it?** After the last term is over, and before you start the first term of the new year.

**Can I promote by mistake in the middle of the year?** Not before the last term has started. After that it cannot be undone. Open **See who moved**, and correct the children from that list: **Move to** for the class, and **Active** in **Status** for a child who left or graduated by mistake. For many children, a file with the right classes is quicker, but it does not change the status.

**Do children who repeat need anything else?** No. They stay in their class, and are enrolled in it when the new term starts.

**Will the last class be deleted?** No. The children become **Graduated**, and their pages stay.

**Do debts go when a child moves up or graduates?** No. What was not paid is still owed.

**Can I promote one class only?** No. It is the whole school at once.

**Does a child's old class show anywhere?** Yes. **Class history** on the child's page shows the class in each term.

## Related

- Classes, sessions and terms (`schools/classes-and-terms`): the order of classes, and starting the new year.
- Students (`schools/students`): moving one child, or changing a status.
- Bringing in students from a file (`schools/import-students`): correcting many children at once.
- Results (`schools/results`): the averages that help you choose who repeats.
