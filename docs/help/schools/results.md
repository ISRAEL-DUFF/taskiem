---
id: schools/results
title: See results
area: schools
also_called: [school results, class results, exam results, student result, position in class, class average, broadsheet, term average, session average, cumulative result, third term result, who came first, download results, result spreadsheet, "how did JSS 1 do", "No classes yet", "You are not named for a subject"]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam officer, head teacher, teacher for their own classes and subjects, bursar once published, auditor once published, viewer once published]
who_can_change: [owner, admin, operator, exam officer, head teacher, teacher for their own classes and subjects]
needs: [schools, results set up, a term, students in classes]
on: [web, phone, chat]
sources: [web/src/pages/SchoolResults.tsx, web/src/pages/SchoolResultsStudent.tsx, web/src/pages/SchoolResultsRecords.tsx, web/src/lib/schoolresults.ts, web/src/lib/schools.ts, web/src/App.tsx, mobile/lib/school/results_pages.dart, mobile/lib/school/results_words.dart, mobile/lib/school/school_tab.dart, mobile/lib/main.dart, api/schools_results.go, api/chat_school_words.go, engine/schools/results.go, engine/schools/results_view.go, engine/schools/compute.go, engine/access/access.go, engine/lang/messages/en.json]
verified: b3899a269
---

# See results

## What it is

Results shows how each class and each student did in a term. When the scores come in, Taskiem works out the totals, grades, averages and positions by itself.

This is there once **Schools** is turned on (`schools/turning-schools-on`).

## When to use it

- You want to know which classes still wait for scores.
- You want to see who came first, and who needs help.
- A parent asks how their child did.
- It is the last term, and you want the average for the whole session.
- You want a class's results in a spreadsheet.

## Words you will see

- **Total**: a student's marks in one subject, added up. It is out of 100.
- **Average**: the student's totals, added and divided by the number of subjects counted.
- **Class average**: the average of the students' averages.
- **Position**: the student's place in the class, by average. **1st** is the highest.
- **Pass mark**: the lowest total that passes. It starts as 40.
- **ABS** or **Absent**: the student missed the exam.
- **Not started**, **Collecting**: no scores, or only some subjects, are in.
- **Ready to check**: every subject is in.
- **Approved**: the head has agreed the results. Families do not have them yet. The phone's list says **To publish**.
- **Published**: the results are final, and report cards are made.
- **The session**: all the terms of the school year together.

## Where to find it

- **Web:** in the menu, choose **Schools**, then the **Results** tab. On a small screen, press **Menu** at the bottom first. A teacher sees **Results** in the menu itself.
- **Phone:** tap the **School** tab, then **Results**. A teacher has a **Results** tab in place of **School**.
- **Chat:** type `how did JSS 1 do?`, with your class's name.

## Who can use it

**Owner, Admin, Operator, Exam officer and Head teacher** see every class, at any time.

**A class teacher** sees all the results of their own class. **A subject teacher** sees only the scores of the subjects they teach.

**Bursar, Auditor and Viewer** see a class only after it is published. They cannot change anything.

Everyone who can open a class here reads the students' full names. There is no **Show names** box on these pages. The person at the gate sees only the gate. A parent has no account here: see "For a parent" in Results sent to families (`schools/results-to-families`).

## How to

### See which classes are ready

**On the web**

1. In the menu, choose **Schools**, then **Results**.
2. For another term, choose it in the box beside **Classes**.
3. Choose **All**, **To check**, **Collecting** or **Done**. **To check** also holds classes to publish and corrections to decide. **Done** is the published ones. Only those who set results up or approve them have **To check**.

**On the phone**

1. Tap **School**, then **Results**.
2. For another term, tap the three dots at the top, then **Another term**.
3. With more than three classes you can choose **All**, **To check**, **Collecting** or **Done**. They hold the same classes as on the web.

**In chat**

There is no command for the whole list.

**What happens next:** each class shows its stage, how many students it has, and which subjects are still waiting. Nothing changes and nobody is told.

**To undo it:** there is nothing to undo.

### See how one class did

**On the web**

1. Open the class from **Results**.
2. Read the class average at the top.
3. **Students** lists them from first to last. If there are more than 8, press the button that shows them all, or type a name in **Find a student**.
4. **Subjects** gives each subject's average, highest, lowest and how many passed.

**On the phone**

1. Open the class from **Results**.
2. The class average is at the top, with the lowest and highest student.
3. Go down for **Students** and **Subjects**. A class with more than 8 students has a search box.

**In chat**

Type `how did JSS 1 do?`. Taskiem answers, for example: "JSS 1: average 54.7. Most failed: Mathematics (4 of 7)." It answers for this term only, once every subject is in and if you may see the class.

**What happens next:** you only look. Nobody is told.

**To undo it:** there is nothing to undo.

### See one student's results

**On the web**

1. Open the class, then the student.
2. Read the average, the position, each score, the total and the grade.
3. Go down for attendance, comments, the report card, and what the family was told.
4. Press **Previous** or **Next** for another student in the class.

**On the phone**

1. Open the class, then tap the student.
2. Go down for **From the school** (days present and comments) and **Report card**.
3. For another student, tap the three dots at the top, then **Next** or **Before**.

**In chat**

You cannot ask about one student in chat.

**What happens next:** you only look. The family is not told that you opened it.

**To undo it:** there is nothing to undo.

### See the whole session

This shows only in the last term of the session, when the class has results for two terms or more. An earlier term counts only when that class's results are approved. If one is not, the class says which term is waiting, and its scores are left out until then.

**On the web**

1. In **Results**, choose the last term, and open the class.
2. Under **Students**, choose **The session**.

**On the phone**

1. In **Results**, open the class in the last term.
2. Choose **The session**.

**In chat**

Not in chat.

**What happens next:** students are listed by session average, with each term's average beside it. This does not move anybody to the next class. That is done under **Classes and terms** (`schools/promotion`).

**To undo it:** there is nothing to undo.

### Download a class's results

**On the web**

1. Open the class.
2. Press **Download results**.

**On the phone**

1. Open the class.
2. Tap the three dots at the top, then **Download results**.

**In chat**

Not in chat.

**What happens next:** you get a file that opens in Excel. It has each student's admission number, name, totals, grades, average and position. In the last term it has the session too. The file holds children's names, so be careful who you send it to.

**To undo it:** delete the file.

## Every setting

There is nothing to set here. The marks for each test, the grades, the pass mark, and whether positions show are chosen in Results set-up (`schools/results-set-up`).

**How Taskiem works out a result.** Here is one student, with the marks a school starts with: three tests of 10 and an exam of 70.

| Subject | CA1 | CA2 | CA3 | Exam | Total | Grade |
| --- | --- | --- | --- | --- | --- | --- |
| English Language | 5 | 4 | 5 | 30 | 44 | E |
| Mathematics | 3 | 4 | 2 | 21 | 30 | F |
| Basic Science | 4 | 4 | 3 | 25 | 36 | F |

- The totals add up to 110. 110 divided by 3 subjects is **36.7**. That is the average.
- With a pass mark of 40, the student passed 1 of 3 subjects.
- A blank test counts as 0. A half mark in a total is rounded up for the grade.
- **A missed exam:** at first, that subject is left out of the average. The school can choose to count it as 0, in **Set-up**, under **A missed exam**.
- **Two students with the same average** share a place. At first the next place is skipped: 1st, 2nd, 2nd, 4th. The school can change this in **Set-up**, under **When two students tie**.
- **The session average:** for each subject, Taskiem finds the average over the terms the student took it. Then it finds the average of those. A student with 75.0, 65.3 and 85.0 in the three terms, and every exam taken, has 75.1 for the session.

## Messages it sends

Looking at results sends nothing. The notices about checking are in Approve and publish results (`schools/approve-and-publish`). The messages to parents are in Results sent to families (`schools/results-to-families`).

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No classes yet. Add them under Classes and terms." | The school has no classes. | Add the classes. |
| "No class's results are published for this term yet." | You are a bursar, auditor or viewer, and no class is published. | Wait until results are published. |
| "only those who set up results, or the class's own teachers, may do this" | The class is not published, and you do not teach it. | If you are a bursar, an auditor or a viewer, wait until it is published. If you should be teaching the class, ask the exam officer to name you for it. |
| "You are not named for any class or subject this session yet." | You are a teacher, and nobody has given you a class or a subject. | Ask the exam officer to name you (`schools/subjects-and-teachers`). |
| "You are not named for a subject in … this session." | You do not teach a subject there. | Ask the exam officer to name you (`schools/subjects-and-teachers`). |
| "add a session and its terms first, under Classes and terms" | The school has no term. | Add one (`schools/classes-and-terms`). |
| "No results for JSS 1 yet." in chat | Some subjects are not in for this term, or you may not see them yet. | Open the class to see what is waiting. |
| "You can't see the results of JSS 1." in chat | You are not one of those who may see it. | Ask the head teacher. |
| No positions show | The school has turned positions off. | Turn them on in Results set-up. |
| A student has no place in one subject | They missed that exam, and it is left out. | Open the student to see it. |

**I can't see Results at all:** Schools may be turned off, or your role may not see it. Ask an owner to look at **Settings**, then **Schools**, and at your role in **Members & keys**.

## What it does not do

- It does not compare one class with another, or give one position across two classes.
- It does not move students to the next class.
- It does not answer about one student in chat.
- It does not show a score you typed on paper. The scores must be brought in first (`schools/score-sheets`).

## Questions people ask

**Why is a student with no exam still in the list?** They have test marks. The subject with the missed exam shows **ABS** or **Absent**.

**Can I hide positions from parents?** Yes. Turn positions off in Results set-up. Report cards already made do not change.

**Two students have the same average. Who is first?** Both. They share the place.

**Why can't our bursar see JSS 2?** It is not published yet.

**Does a teacher see fees here?** No. A teacher sees only results.

## Related

- Set results up (`schools/results-set-up`): marks, grades, pass mark and positions.
- Subjects and teachers (`schools/subjects-and-teachers`): who sees and uploads what.
- Score sheets (`schools/score-sheets`): bring the scores in.
- Approve and publish results (`schools/approve-and-publish`): the head's work.
- Report cards (`schools/report-cards`): the paper each student gets.
- Move students to the next class (`schools/promotion`): after the last term.
