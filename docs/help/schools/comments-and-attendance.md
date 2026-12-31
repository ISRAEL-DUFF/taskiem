---
id: schools/comments-and-attendance
title: Comments and attendance
area: schools
also_called: [class teacher's comment, form teacher's comment, principal's comment, head teacher's comment, remarks, report card comments, days present, days absent, days school opened, attendance, ratings, punctuality, neatness, behaviour]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam_officer, head_teacher, the class teacher]
who_can_change: [owner, admin, operator, exam_officer, head_teacher, the class teacher]
needs: [Schools turned on, students in the class this term]
on: [web, phone]
sources: [engine/schools/records.go, engine/schools/approval.go, engine/schools/sheets.go, engine/schools/results.go, engine/access/access.go, api/schools_results.go, api/schools_approval.go, web/src/pages/SchoolResultsRecords.tsx, web/src/pages/SchoolResultsCheck.tsx, web/src/pages/SchoolResultsStudent.tsx, web/src/pages/SchoolResults.tsx, mobile/lib/school/results_check.dart, mobile/lib/school/results_pages.dart]
verified: b3899a269
---

# Comments and attendance

## What it is

This is where the school fills in the rest of the report card: how many days each student came, the class teacher's comment, ratings such as Punctuality, and the head's comment. It is there once **Schools** is turned on.

The **class teacher** fills in days present, comments and ratings. The **head** writes the head's comments. Where the head writes none, Taskiem can use a ready comment for the student's average.

## When to use it

- At the end of term, before the head approves the class.
- A comment or a number of days is wrong, and the class is not approved yet.
- You are the head, and you want to write your own comment for some students.

## Words you will see

- **Comments, attendance and ratings** (web) or **Comments and attendance** (phone): the page for the whole class.
- **Days open this term** (web) or **Days the school opened** (phone): how many days the school opened in the term.
- **Days present**: how many of those days the student came.
- **Class teacher's comment**: what the class teacher writes about the student.
- **Ratings**: marks from 1 to 5: 1 Poor, 2 Fair, 3 Good, 4 Very good, 5 Excellent.
- **Head's comments**: what the head teacher writes.
- **Template**: a ready comment for a range of averages, from **Results set-up**.

## Where to find it

- **Web, for the class teacher's part:** in the menu, choose **Schools**, then the **Results** tab, then the class. A teacher chooses **Results** in the menu. Under **Students**, beside **Comments, attendance and ratings**, press **Fill in for the class**. It is there before any scores are in, too.
- **Web, for the head's part:** open the class when it says **Ready to check**. Under **Check and approve**, press **Head's comments**.
- **Phone:** tap the **School** tab, then **Results**, then the class. A teacher has a **Results** tab. Go down to **Comments and attendance**. Tap **Fill in** beside **Class teacher**, or **Write** beside **Head's comments**.
- **Chat:** you cannot write comments or attendance in chat.

## Who can use it

| Who | Days present, class teacher's comment and ratings | Head's comments |
| --- | --- | --- |
| Owner | Yes | Yes |
| Head teacher | Yes | Yes |
| Admin, Operator, Exam officer | Yes, for every class | Can read them on each student's page, not write them |
| Class teacher | Yes, for their own class | Can read them on each student's page, not write them |
| A subject's teacher | No | No |
| Bursar, Auditor, Viewer, Gate | No | No |

On the web, somebody who opens the head's page without being allowed to write reads "Only those who approve results type the head's comments."

Families see none of this until the class is published. Then it is on the report card.

## How to

### Set the days the school opened

Set this first. It is the same for every student in the class.

**On the web**

1. Open the class and press **Fill in for the class**.
2. Type the number in **Days open this term**, such as 60.
3. Press the button that says how many changes to save, such as **Save 1 change**.

**On the phone**

1. Open the class. Beside **Class teacher**, tap **Fill in**.
2. Beside **Days the school opened**, tap **Set** or **Change**.
3. Tap + or − until the number is right, and tap **Save**.

**In chat**

This cannot be done in chat.

**What happens next:** every student's card says how many days the school opened. Nobody is told.

**To undo it:** change the number and save.

### Fill in days present, comments and ratings for a class

**On the web**

1. Open the class and press **Fill in for the class**.
2. On a computer, each student is on one line. Type **Days present** and the comment, and choose the ratings.
3. Or press the microphone in the comment box and say the comment.
4. To find one student, type the name in **Find a student**.
5. Press the save button at the top, such as **Save 12 changes**. If you open another page before you save, Taskiem asks "Leave without saving? Your unsaved changes will be lost."

On a small screen you see one student at a time. Fill in the student, then press the button that says **Save, next** and the next student's name.

**On the phone**

1. Open the class. Beside **Class teacher**, tap **Fill in**.
2. Tap **Fill in, one by one**. It starts at the first student who is not done. Or tap a student in the list.
3. Set **Days present**, write the comment, and tap the ratings.
4. Tap **Save, and next**, which shows the next student's name, or **Save and close**.

**In chat**

This cannot be done in chat.

**What happens next:** the class page counts what is done, such as "comments: 12 of 40". Beside a student who missed a fifth of the days or more, the web says how many, such as "missed 20 days". Nobody is told.

**To undo it:** open the student again and change it, until the class is approved.

### Fill in one student

**On the web**

1. Open the class, then the student.
2. Beside **Attendance, comments and ratings**, press **Change**.
3. Fill it in. Press **Save**, or the button that saves and goes to the next student.

**On the phone**

1. Open the class, then the student.
2. Beside **From the school**, tap **Edit**.
3. Fill it in and save.

**In chat**

This cannot be done in chat.

**What happens next:** the student's page shows it at once.

**To undo it:** change it again, until the class is approved.

### Write the head's comments

Only an owner or a head teacher can do this.

**On the web**

1. Open the class when it says **Ready to check**, and press **Head's comments**.
2. The first student is open, with their average and the class teacher's comment. Type your comment, or press the microphone and say it.
3. Press **Next** and the name to go on. To leave a student to the ready comment, press **Use the template**.
4. Press the save button, such as **Save 5 changes**. If you leave before you save, Taskiem asks first.

**On the phone**

1. Open the class. Beside **Head's comments**, tap **Write**. On the phone you can do this before the class is ready to check, too.
2. Type or say **Your comment**. The ready comment shows in grey.
3. Tap **Next** and the name, or **Use the template**.
4. Tap the save button, such as **Save 5 changes**. If you go back before you save, Taskiem asks first.

**In chat**

This cannot be done in chat.

**What happens next:** the page counts the ones you wrote and the ones left to templates, such as "5 typed · 35 from templates". When you approve the class, each blank one takes the ready comment for the student's average. If no ready comment covers that average, it stays blank.

**To undo it:** clear your comment and save, until the class is approved. The ready comment is used again.

## Every setting

### Days open this term ("Days the school opened" on the phone)
- **What it does:** says how many days the school opened, for every student's card in the class.
- **Choices:** a whole number from 1 to 366. It cannot be less than the days present of any student.
- **Starts as:** not set. If a class sheet with this column is uploaded, it takes the sheet's number. Taskiem's own template has the number saved, or the term's weekdays if none is saved, with holidays counted too.
- **When you change it:** it changes at once for the whole class.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher, and the class teacher.
- **Where:** web and phone.

What teachers rate and the head's ready comments are settings too. They are in "Results set-up".

## Messages it sends

None. Nobody is told when comments or attendance are filled in. A class teacher gets no reminder.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Only 60 days open" | Days present is more than the days the school opened. | Correct one of the two. |
| "Amina Okonkwo: days present can't be more than the 60 days open" | The same. | Correct one of the two. |
| "Dayo Chukwu was present 55 days, more than 50 days open" | You made the days open less than a student's days present. | Correct the student first, or the days open. |
| "days open is 1 to 366" | The number is 0, or too big. | Type a number from 1 to 366. |
| "Type a whole number of days" | It is not a whole number. | Type a number such as 58. |
| "Dayo Chukwu: the comment can be up to 500 characters" | The comment is too long. | Make it shorter. |
| "Dayo Chukwu: Neatness is rated 1 to 5" | The rating is not from 1 to 5. | Choose 1 to 5. |
| "Only those who approve results type the head's comments." | Your role cannot write them. | Ask an owner or the head teacher. |
| "JSS 1 is approved, so these are locked. To change them, one who approves results sends the class back." | The head approved the class. | Ask the head teacher to send it back. |
| "JSS 1 is published, so these are locked. To change one, ask for a correction on the class's page, with a corrected class sheet." | Families have the report cards. | Ask whoever sets results up to ask for a correction. |
| "only those who set up results, or the class's own teachers, may do this" | You are not this class's teacher. | Ask the exam officer to name you as class teacher. |
| There is no **Fill in for the class** on the web. | You are not the class's teacher, the class is approved, or no student is in the class this term. | Ask the exam officer to name you as class teacher, or to start the term for the class. |
| There are no ratings to fill in. | The school did not choose any for this term. | Add them in **Results set-up**. They count from the next term if scores are already in. |
| A comment changed after scores were uploaded. | A class sheet with another comment for that student was uploaded. A blank cell changes nothing. | Type it again. |

## What it does not do

- It does not take a daily register. You type the total days for the term.
- It does not write a comment for the class teacher. Only the head's comments have templates.
- It does not stop a class from being approved when comments or days present are missing.
- It does not remind a class teacher who has not finished.
- It does not keep what you typed on the web if you choose to leave before you save.

## Questions people ask

**Must the head write a comment for every student?**
No. A blank one takes the ready comment for the student's average when the class is approved.

**Can the class teacher see the head's comments?**
Yes, on each student's page. They cannot write them.

**Can I bring in comments from Excel?**
Yes. The class sheet has columns for days present, the teacher's comment and the ratings. Whoever sets results up can upload it. A blank cell keeps what is saved.

**Can I say the comment instead of typing?**
Yes, if voice is on for your business. Press the microphone in the box.

**What do 1 to 5 mean?**
1 Poor, 2 Fair, 3 Good, 4 Very good, 5 Excellent.

**Do parents see the comments at once?**
No. They see them on the report card, after the class is published.

## Related

- Results set-up (`schools/results-set-up`): choose the ratings and the head's ready comments.
- Subjects and teachers (`schools/subjects-and-teachers`): name the class teacher.
- Score sheets (`schools/score-sheets`): bring in comments and days with a class sheet.
- Approve and publish (`schools/approve-and-publish`): the head's next step.
- Report cards (`schools/report-cards`): where the comments and days show.
- Type by voice (`voice/type-by-voice`): say a comment instead of typing it.
