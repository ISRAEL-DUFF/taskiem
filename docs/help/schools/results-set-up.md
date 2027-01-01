---
id: schools/results-set-up
title: Results set-up
area: schools
also_called: [result settings, grading, grading system, grade scale, set up results, CA and exam marks, assessments, pass mark, positions, position in class, tie, missed exam, hold results for fees, withhold results, head's comment templates, principal's comment, ratings, affective domain, psychomotor]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, exam_officer, head_teacher]
needs: [Schools turned on]
on: [web, phone]
sources: [engine/schools/results.go, engine/schools/compute.go, engine/schools/sheets.go, engine/schools/records.go, engine/schools/approval.go, engine/schools/resultsfamily.go, engine/access/access.go, api/schools_results.go, web/src/pages/SchoolResultsSetup.tsx, web/src/pages/SchoolResults.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_setup.dart, mobile/lib/school/results_words.dart, mobile/lib/school/results_pages.dart]
verified: 9e61d4cf4
---

# Results set-up

## What it is

Results set-up is where you tell Taskiem how your school scores and grades its students. You choose the tests and their marks, the grades, the pass mark, and how positions work. It is there once **Schools** is turned on.

Taskiem starts with the usual Nigerian school settings, so many schools change only a few things.

The school's subjects and who teaches them are on the same page. They are explained in "Subjects and teachers". The school's address, head teacher and signature for report cards are there too, and are explained in "Report cards".

## When to use it

- Before the first score sheet of the term comes in. After that, most changes wait for the next term, unless you choose them for this term too.
- Your school's tests are not 10, 10, 10 and an exam of 70.
- Your grades or pass mark are different.
- You do not want to show positions.
- You want to choose whether a family that has not cleared its fees can see the result.

## Words you will see

- **Assessment**: one test or exam that gives marks, such as CA1 or Exam.
- **CA**: continuous assessment, the tests before the exam.
- **Most marks**: the highest score a student can get in one assessment.
- **Grade**: the letter for a total, such as A for 70 to 100.
- **Pass mark**: the lowest total that is a pass.
- **Position**: a student's place in the class, such as 1st or 2nd.
- **Average**: the student's totals added together and shared by the number of subjects counted.
- **Head's comment templates** (web) or **Head's comments by average** (phone): ready comments Taskiem uses where the head writes none.
- **Ratings** (web) or **What teachers rate, 1 to 5** (phone): things such as Punctuality that a class teacher marks from 1 to 5.
- **Cleared**: the fees for the term are paid, are on a payment plan that is up to date, or the school has cleared the student by hand.

## Where to find it

- **Web:** in the menu, choose **Schools**, then the **Results** tab, then press **Set-up**.
- **Phone:** tap the **School** tab, then under **Go to**, **Results**. Tap the three dots at the top, then **Results set-up**.
- **Chat:** you cannot see or change the set-up in chat.

## Who can use it

**Owner, Admin, Operator, Exam officer and Head teacher** can see it and change it.

**Bursar, Auditor and Viewer** can open it and read it. They have no button to save. On the web their boxes cannot be typed in.

**Teacher** has no access. On the web the page says "You do not have access to this. An owner can give it to you, under Team." On the phone, **Results set-up** is not in a teacher's menu.

**Gate** sees the gate page only.

If Schools is off, the web page says "The Schools area is off for this business. An owner turns it on in Settings > Schools."

## How to

### Set up results for the first time

Do this before anybody uploads a score sheet.

**On the web**

1. In the menu, choose **Schools**, then **Results**, then **Set-up**.
2. Read **Scores**, **Grades**, **Positions and missed exams**, **Head's comment templates** and **Ratings**. Change what your school does differently.
3. Press **Save set-up** at the bottom of these cards. Press it even if you changed nothing.
4. Go down to **Subjects** and **Classes, subjects and teachers** to add your subjects.

**On the phone**

1. Tap **School**, then **Results**, then the three dots, then **Results set-up**.
2. At the top it says **The usual Nigerian school settings** until something is saved.
3. Tap **Change** beside the part you want, change it, and save. The first thing you save also saves all the rest.

**In chat**

This cannot be done in chat.

**What happens next:** the web says "Set-up saved". The first time, Taskiem also adds three roles, **Exam officer**, **Head teacher** and **Teacher**, for you to give to people. No family and no teacher gets a message.

**To undo it:** change it back and save again. The three roles stay.

### Change the assessments and their marks

The marks must add up to 100. The last assessment in the list is the one Taskiem treats as the exam, so keep the exam last.

**On the web**

1. Open **Set-up** and find **Scores**.
2. Type the name and the most marks of each assessment, such as CA1 and 20.
3. To add one, press **Add an assessment**. The new line goes before the last one, so the exam stays last.
4. To take one away, press **Remove** beside it. To put it earlier in the list, press **Move up**.
5. Read the line under the list. It says which one is the exam, such as "The last one, Exam, is the exam", and what a blank score means.
6. Check that it says "Adds up to 100". Press **Save set-up**.

**On the phone**

1. In **Results set-up**, tap **Change** beside **Assessments**.
2. Type the **Name** and **Most marks** of each one. Tap **Add an assessment** to add one before the last, or the × to take one away. The line under them says which one is the exam.
3. Tap **Save the assessments**. It can be tapped only when they add up to 100.

**In chat**

This cannot be done in chat.

**What happens next:** new score sheets have the new columns. If scores are already in for this term, in any class, this term keeps the old assessments and the change is for the terms to come.

**To undo it:** type the old names and marks, and save again.

### Change the grades and the pass mark

**On the web**

1. Open **Set-up** and find **Grades**.
2. For each grade, type the letter, where it starts, where it ends, and its word, such as A, 75, 100, Excellent. Start from the highest.
3. Make each grade start one mark above the next. For example, if A starts at 75, B must end at 74.
4. Type the **Pass mark**.
5. Press **Save set-up**.

**On the phone**

1. In **Results set-up**, tap **Change** beside **Grades**.
2. Type the **Grade**, its **Word** and where it starts, under **From**. Taskiem works out where each one ends.
3. Type the **Pass mark**.
4. When it says **0 to 100 is covered**, tap **Save the grades**.

**In chat**

This cannot be done in chat.

**What happens next:** the new grades and pass mark count from the next term if scores are already in for this one. To use them now, see "Use a change for this term too".

**To undo it:** type the old numbers and save again.

### Choose how positions, ties and missed exams work

**On the web**

1. Open **Set-up** and find **Positions and missed exams**.
2. Tick or untick **Show positions in class**.
3. Choose **When two students tie** and **A missed exam**.
4. Press **Save set-up**.

**On the phone**

1. In **Results set-up**, find **Rules**.
2. Turn **Show positions in class** on or off. It is saved as you tap it.
3. Tap **When two students tie** or **A missed exam**, and choose.

**In chat**

This cannot be done in chat.

**What happens next:** Taskiem works out totals and positions by the new choice. If scores are already in for this term, the change is for the terms to come, unless you choose it for this term too.

**To undo it:** choose the old answer again.

### Use a change for this term too

Once scores are in, the term keeps the set-up it had. If you change the set-up after that, a part called **What First term uses** (with your term's name) shows what the term still uses, and what counts from the next term. While no class is approved or published this term, you can use the new set-up now.

**On the web**

1. Open **Set-up**, make the change, and press **Save set-up**.
2. At the top, find **What First term uses** and read each line.
3. Press **Use the new set-up this term**.
4. Read what changes, and press **Use it this term**.

**On the phone**

1. In **Results set-up**, make the change and save it.
2. At the top, beside **What First term uses**, tap **Use the new one**.
3. Read what changes, and tap **Use it this term**.

**In chat**

This cannot be done in chat.

**What happens next:** Taskiem works out every class's totals, grades and positions for the term again. The assessments stay as they are, because scores are in for them. No family is told.

**To undo it:** change the set-up back, save, and use it for this term again.

### Stop holding back results for fees, or start again

Be careful. When you turn this off, every result now held for fees is released at once, in every term, and Taskiem tells those families. Taskiem says how many first, and asks. Turning it on again does not take back a result already released.

**On the web**

1. Open **Set-up** and find **Positions and missed exams**.
2. Tick or untick **Hold back results until fees are cleared**.
3. Press **Save set-up**.
4. If results are held now, read how many families are sent them. Press **Save and send them**, or **Cancel**.

**On the phone**

1. In **Results set-up**, find **Rules**.
2. Turn **Hold results until fees are cleared** on or off.
3. If results are held now, read how many families are sent them. Tap **Send them**, or **Keep holding**. If none are held, it is saved at once.

**In chat**

This cannot be done in chat.

**What happens next:** this change works at once, for this term too. While it is on, a family that has not cleared its fees is told that the result is ready and to see the bursar. They see no score, grade or average. When the fees are cleared, the result goes to them by itself.

**To undo it:** turn it back on. It holds back results published from then on.

### Change the head's ready comments

**On the web**

1. Open **Set-up** and find **Head's comment templates**.
2. Type the averages each comment is for, such as 70 to 100, and the comment.
3. Press **Add a band** for another comment, or **Remove** to take one away.
4. Press **Save set-up**.

**On the phone**

1. In **Results set-up**, tap **Change** beside **Head's comments by average**.
2. Type **From**, **To** and **Comment**. Tap **Add a comment** for another.
3. Tap **Save the comments**.

**In chat**

This cannot be done in chat.

**What happens next:** when a class is approved, each student whose head's comment is blank gets the comment for their average. This change works at once, for every class not yet approved.

**To undo it:** type the old comments and save again. A class already approved keeps the comments it has.

### Choose what teachers rate

**On the web**

1. Open **Set-up** and find **Ratings**.
2. Under **What teachers rate, 1 to 5**, type one thing on each line, such as Punctuality, then Neatness.
3. Press **Save set-up**.

**On the phone**

1. In **Results set-up**, tap **Change** beside **What teachers rate, 1 to 5**.
2. Tap **Add a trait** and type it.
3. Tap **Save what teachers rate**.

**In chat**

This cannot be done in chat.

**What happens next:** class teachers see a rating from 1 to 5 for each thing: 1 Poor, 2 Fair, 3 Good, 4 Very good, 5 Excellent. If scores are already in for this term, the change is for the terms to come, unless you choose it for this term too.

**To undo it:** take it off the list and save again.

## Every setting

Once the first score sheet or scores read aloud are in for a term, in any class, the whole term keeps the set-up it had on that day. So most changes below count from the next term. While no class is approved, you can choose to use them for this term too, but not a change to the assessments. Two settings are different and work at once: holding back results for fees, and the head's ready comments.

### Assessments ("Scores" on the web)
- **What it does:** says which tests and exams make up a subject's total, and the most marks for each. The last one is the exam.
- **Choices:** 1 to 6 assessments. A name has up to 20 characters, and no two have the same name. Marks are whole numbers from 1 to 100. Together they must make 100.
- **Starts as:** CA1 10, CA2 10, CA3 10, Exam 70.
- **When you change it:** sheets and scores use it from the next term that has no scores yet.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### Grades
- **What it does:** gives each total a letter and a word. The total is first made a whole number: 69.5 becomes 70, and 69.4 becomes 69.
- **Choices:** 1 to 12 grades, covering 0 to 100 with no gap and no overlap. A letter has up to 3 characters, such as A or B2. A word has up to 20 characters.
- **Starts as:** A 70 to 100 Excellent; B 60 to 69 Very good; C 50 to 59 Good; D 45 to 49 Fair; E 40 to 44 Pass; F 0 to 39 Fail.
- **When you change it:** it counts from the next term that has no scores yet.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### Pass mark
- **What it does:** a subject total at or above it is a pass. Below it is a fail. The total is made a whole number first.
- **Choices:** a whole number from 0 to 100.
- **Starts as:** 40.
- **When you change it:** it counts from the next term that has no scores yet. It changes how many subjects a student passed. It does not change grades, averages or positions.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone. On the phone it is under **Grades**.

### Show positions in class
- **What it does:** shows each student's place in the class, and in each subject.
- **Choices:** on or off. When it is off, no positions show, and students are listed by name.
- **Starts as:** on.
- **When you change it:** it counts from the next term that has no scores yet.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### When two students tie
- **What it does:** decides the next position after two students with the same average.
- **Choices:** "1st, 2nd, 2nd, 4th" skips a place after a tie. "1st, 2nd, 2nd, 3rd" does not.
- **Starts as:** 1st, 2nd, 2nd, 4th.
- **When you change it:** it counts from the next term that has no scores yet.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### A missed exam
- **What it does:** decides what happens to a subject when the student's exam score is blank.
- **Choices:** **Marked absent, left out of the average** (web) or **Left out of the average** (phone): that subject does not count in the student's average. **Counted as zero**: the exam counts as 0, and the subject counts in the average.
- **Starts as:** left out of the average.
- **When you change it:** it counts from the next term that has no scores yet.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

This is about the exam only. A blank CA always counts as 0 in the total. When a subject is left out, a student who missed a hard paper can come above students who wrote it.

### Hold back results until fees are cleared ("Hold results until fees are cleared" on the phone)
- **What it does:** when results are published, a family whose child is not cleared for the term is told to see the bursar, and sees no scores.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** it works at once. Turning it off releases every held result in every term and tells those families. Taskiem says how many and asks first.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### Head's comment templates ("Head's comments by average" on the phone)
- **What it does:** fills in a blank head's comment when a class is approved, by the student's average.
- **Choices:** up to 10 comments, each for a range of averages from 0 to 100, and up to 300 characters. Two ranges cannot cover the same average. A gap is allowed: a student in a gap gets no comment.
- **Starts as:** 70 to 100 "An excellent result. Keep it up."; 60 to 69 "A very good result. Well done."; 50 to 59 "A good result. Aim higher next term."; 40 to 49 "A fair result. More effort is needed."; 0 to 39 "A weak result. Work harder; we will help."
- **When you change it:** it works at once, for classes not yet approved.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### What teachers rate, 1 to 5 ("Ratings" on the web)
- **What it does:** lists the things a class teacher marks from 1 to 5 for each student.
- **Choices:** none, or up to 12. Each has up to 30 characters, and none is listed twice.
- **Starts as:** none.
- **When you change it:** it counts from the next term that has no scores yet.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

## Messages it sends

Saving the set-up tells nobody, with one exception. If you turn off holding back results for fees, each family whose result was held is told of it now, by the same message a family gets when results are published. Messages to families may not be on for every school yet. "Results to families" explains the message.

## If something goes wrong

Nothing is saved until the problem is put right. Two problems can show one after the other.

| What you see | Why | What to do |
| --- | --- | --- |
| "The assessments add up to 110: they must add up to 100." | The marks do not make 100. | Change the marks until they do. |
| "Two assessments are called CA1." | Two have the same name. | Give one another name. |
| "Give CA1 its most marks, a whole number such as 10." | The marks are blank, or not a whole number. | Type a whole number from 1. |
| "Give assessment 2 a name, such as CA1 or Exam." | A name is blank. | Type the name, or remove the line. |
| "A school may have up to 6 assessments." or "Add at least one assessment, such as Exam." | There are too many, or none. | Keep 1 to 6. |
| "Continuous Assessment One is too long: an assessment's name can be up to 20 letters." | The name is too long. | Use a shorter name. |
| "Grade B overlaps the grade above it." | Two grades cover the same total. | Make B end one mark below where A starts. |
| "Totals 69 to 69 have no grade." | There is a gap between two grades. | Make each grade start one mark above the next. |
| "Two bands are graded A." or "Give every band a grade, such as A." | A letter is used twice, or is blank. | Give each its own letter. |
| "Grade C needs marks from a lower to a higher number, 0 to 100." | The numbers are the wrong way round, blank, or over 100. | Type the lower number first. |
| "Each grade has a letter of up to 3 characters, such as A or B2." | The letter is too long. | Use up to 3 characters. Put the word in the word box. |
| "A scale may have up to 12 grades." | There are too many grades. | Remove some. |
| "The pass mark is a whole number from 0 to 100." | The pass mark is blank or over 100. | Type a number from 0 to 100. |
| "Template 3 overlaps another: an average can take one comment only." | Two ready comments cover the same average. | Change the numbers so they do not meet. |
| "Give template 2 its comment." or "Template 2 is over 300 characters." | The comment is blank or too long. | Type it, or make it shorter. |
| "A rating is listed twice.", "A school may rate up to 12 things." or "Each rating has a name of up to 30 characters, such as Punctuality." | The list of ratings has a problem. | Shorten it, or take one off. |
| You changed the pass mark, but this term's results did not change. | A sheet was already in for the term, so the term keeps its old set-up. | If no class is approved yet, choose the new set-up for this term too. If one is, the change counts from the next term. |
| "Results are approved or published already this term (JSS 1), so the change counts from the next term." | A class's results are settled with the old set-up. | Leave it for the next term. |
| You cannot find **Set-up**, or you have no **Save set-up**. | Your role may not change it. | Ask an owner to change it, or to give you the Exam officer role. |

## What it does not do

- It cannot change a term's assessments once scores have come in for that term. Nor can it change the rest for a term with a class approved or published.
- This page does not show the set-up an old term used. To see an old term's grades and pass mark, open a student's results for that term.
- It cannot give one class or one subject its own marks, grades or pass mark. The set-up is for the whole school.
- It does not take half marks for an assessment's most marks. A student's own score can have up to two decimal places.
- On the phone you cannot move an assessment up or down the list. Use **Move up** on the web, or type the names again.

## Questions people ask

**How does Taskiem work out a total and an average?**
It adds the student's scores in a subject. Say Amaka has 8, 9 and 10 in her CAs and 45 in the Mathematics exam. Her total is 72, which is an A. If her other totals are 60 and 65, her average is 72 + 60 + 65 = 197, shared by 3 subjects, which is 65.7. Positions go by the average.

**A student missed an exam. What is their average?**
With the starting setting, that subject is left out. If Musa has 75 in Science, 70 in English and missed the Mathematics exam, his average is 72.5, from two subjects. With **Counted as zero**, his 24 marks from the Mathematics CAs count too, and his average is 56.3.

**Does a missed CA count as absent?**
No. A blank CA counts as 0 in the total. Only a blank exam is treated as absent.

**Our CA is 40 and our exam is 60. Can we do that?**
Yes. For example, type CA1 20, CA2 20 and Exam 60. They make 100.

**Can I set a different pass mark for SS 3?**
No. One set-up is for the whole school.

**I changed the grades and nothing happened. Why?**
Scores were already in for this term, so the change counts from the next term. If no class is approved yet, you can choose to use the new set-up this term too.

**Will parents see the result if they owe?**
Not while results are held back for fees. They are told that the result is ready and to see the bursar.

**Where are the Exam officer and Head teacher roles?**
Save the results set-up once. Taskiem adds them then, and an owner can give them to people.

## Related

- Subjects and teachers (`schools/subjects-and-teachers`): add subjects and name who teaches them.
- Score sheets (`schools/score-sheets`): bring the scores in.
- Comments and attendance (`schools/comments-and-attendance`): where the ratings and head's comments are filled in.
- Results (`schools/results`): see each class's totals, averages and positions.
- Report cards (`schools/report-cards`): the address, head teacher and signature on the card.
- Results to families (`schools/results-to-families`): what a family is told, and held results.
- Clearance (`schools/clearance`): what makes a student cleared.
- What each role may do (`team/what-each-role-may-do`): the roles people can have.
