---
id: schools/score-sheets
title: Score sheets
area: schools
also_called: [upload scores, upload results, result sheet, broadsheet, mark sheet, scoresheet, excel scores, csv, template, download template, class sheet, subject sheet, enter scores, input scores, import results, upload history]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam_officer, head_teacher, a teacher named for the subject]
who_can_change: [owner, admin, operator, exam_officer, head_teacher, a teacher named for the subject]
needs: [Schools turned on, a term with students in the class, the class's subjects chosen]
on: [web, phone]
sources: [engine/schools/sheets.go, engine/schools/compute.go, engine/schools/results.go, engine/schools/records.go, engine/access/access.go, api/schools_results.go, web/src/pages/SchoolResults.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_sheets.dart, mobile/lib/school/results_pages.dart, mobile/lib/school/results_words.dart, mobile/lib/chat/save_as.dart]
verified: 9e61d4cf4
---

# Score sheets

## What it is

A score sheet is an Excel or CSV file with a class's students and their marks. You download one with the names already in it, type the scores, and upload it. Taskiem checks every score first, then works out the totals, grades and positions. It is there once **Schools** is turned on.

There are two kinds. A **class sheet** has every subject of the class. A **subject sheet** has one subject.

## When to use it

- The CAs or exams are marked, and the scores must go in.
- A teacher sent you their scores on WhatsApp.
- Some scores on an earlier sheet were wrong, and the class is not approved yet.
- You want to know who brought in which scores.

## Words you will see

- **Download template**: gets an empty sheet with the class's students in it.
- **Upload a sheet**: sends the filled sheet to Taskiem.
- **The class sheet**: the sheet with all the subjects.
- **CSV**: a plain kind of spreadsheet file. Google Sheets and most others can open and make one.
- **Admission no.**: the student's number in your school. Taskiem finds each student by it, not by name.
- **ABS**: absent.
- **In**: every assessment of the subject has come in, the exam too. A subject that is not all in shows what is in or missing, and is **Waiting**.
- **Ready to check**: every subject is in, and the head can check the class.
- **Uploads**: the list of sheets and readings that brought scores in.

## Where to find it

- **Web:** in the menu, choose **Schools**, then the **Results** tab, then the class. A teacher chooses **Results** in the menu, then the class. **Download template** and **Upload a sheet** are at the top, or beside **Read the scores** for a subject's teacher.
- **Phone:** tap the **School** tab, then under **Go to**, **Results**, then the class. A teacher has a **Results** tab instead. **Upload a sheet** and **Download template** are on the class's page.
- **Chat:** you cannot upload scores by typing. On the phone, a sheet that somebody sent you in a Taskiem chat can be uploaded from the chat.

## Who can use it

| Who | What they can bring in |
| --- | --- |
| Owner, Admin, Operator, Exam officer, Head teacher | The class sheet, or any subject, for every class |
| Teacher of a subject | That subject's sheet, for the class they are named for |
| Class teacher | No sheet, unless they are also named for a subject |
| Bursar, Auditor, Viewer, Gate | None |

A person who may not upload sees no **Upload a sheet**. If nobody named a teacher for a class, they do not see the class.

Families see nothing while scores come in. They see results only after the class is published.

## How to

### Download a sheet to fill in

**On the web**

1. Open the class under **Results**.
2. Press **Download template**.
3. Under **Which sheet**, choose **The class sheet: all subjects**, or one subject, such as **Mathematics only**.
4. Under **Kind of file**, choose Excel or CSV.
5. Press **Download**.

**On the phone**

1. Open the class under **Results** and tap **Download template**.
2. If it asks **Which sheet**, choose one.
3. Choose **Excel (.xlsx)** or **CSV**.
4. Save the file, or send it to the teacher.

**In chat**

This cannot be done in chat.

**What happens next:** you have a file with the students' admission numbers and names in it. The scores are always blank, even when some are in already. On a class sheet, the days present, comments, ratings and **Days open** already saved are filled in. If **Days open** was never set, the sheet carries the term's weekdays, holidays counted too, and uploading it sets that number: correct it in the file first. Nobody is told.

**To undo it:** there is nothing to undo.

### Fill in the sheet

**On the web**

1. Open the file on your computer. Type the scores only. Do not change the headings, the admission numbers or the names.
2. Type each score as a number, such as 8 or 7.5.
3. For a student who missed the exam, leave the exam blank or type ABS. If nobody has an exam score yet, leave the whole exam column blank: the exam is then not in yet. In a class where every student missed it, type ABS.
4. For a student who has no mark in a CA, know that a blank CA counts as 0 in the total.
5. On a class sheet, you can also fill in **Days present**, **Days open**, **Teacher's comment** and any ratings. A cell you leave blank keeps what is saved on Taskiem. A cell you fill in takes its place.
6. Save the file.

**On the phone**

Open the file in a spreadsheet app on your phone, and fill it in the same way. It is easier on a computer.

**In chat**

This cannot be done in chat.

**What happens next:** nothing changes in Taskiem until you upload the file and save it.

**To undo it:** change the file, or download a new one.

### Upload a sheet

The new sheet takes the place of the scores already in for the subjects on it.

**On the web**

1. Open the class under **Results**.
2. Press **Upload a sheet**. For one subject, you can press **Upload its sheet** beside the subject.
3. Under **Which sheet**, choose the kind you filled in.
4. Under **The filled-in sheet**, choose the file.
5. If it says "Ready to save: nothing to fix", read the students, the subjects, what changes, who is absent, and which blank scores count as 0. For a class sheet, **Also** says how many comments, days and ratings are added or replaced.
6. Press **Save these scores**.

**On the phone**

1. Open the class and tap **Upload a sheet**. For one subject, tap **Upload** beside it.
2. If it asks **Which sheet**, choose one.
3. Under **Take it from**, choose **Files** or **WhatsApp**.
4. Read **What saving changes**.
5. Tap the button that saves, such as **Save 40 scores**.

**In chat**

This cannot be done by typing in chat.

**What happens next:** Taskiem says "Scores saved" and works out the results. When the class's last subject comes in, the class says **Ready to check**. Those who approve results, such as the head teacher and the owners, get a notice in the bell. Families are told nothing.

**To undo it:** there is no undo for a sheet. (Only scores read aloud can be undone.) Upload a corrected sheet. You can do this until the class is approved.

### Fix a sheet Taskiem did not accept

**On the web**

1. Read the list. **Where** gives the row, **Column** gives the heading, and **What to fix** says what is wrong.
2. Open your file and put every line right. Save it.
3. Press **Upload again** and choose the file.

If a subject on the sheet is not one the class takes, press **Add it to the class** when it shows. It opens **Results set-up**, where you tick the subject for the class. A teacher cannot do this and asks the exam officer.

**On the phone**

1. Read the list under the number of things to fix.
2. Put the file right.
3. Tap **Choose the fixed file**.

**In chat**

This cannot be done in chat.

**What happens next:** nothing is saved until every line is right. Taskiem lists up to 50 problems at a time.

**To undo it:** there is nothing to undo.

### Upload a sheet somebody sent you

**On the web**

Save the file on your computer, then upload it from the class's page.

**On the phone**

From WhatsApp on Android:

1. In WhatsApp, hold the sheet, tap **Share**, and choose Taskiem.
2. Under **Where it goes**, choose the **Term**, **Class** and **Which sheet**.
3. Tap **Check the sheet**, read it, and save.

From WhatsApp on an iPhone, save the sheet to Files first. Then open the class, tap **Upload a sheet** and choose **Files**.

From a chat in Taskiem:

1. Hold the sheet in the chat.
2. Tap **Upload as a results sheet**.
3. Choose where it goes, tap **Check the sheet**, read it, and save.

**In chat**

Use the steps for a chat in Taskiem, on the phone.

**What happens next:** it is the same as any upload. The scores go in, and the person who sent the file is not told.

**To undo it:** upload a corrected sheet.

### See who brought in the scores

**On the web**

1. Open the class.
2. Press **Upload history**. Before any scores are in, the list is already there under **Uploads**.

**On the phone**

1. Open the class and go down to **Uploads**.
2. Tap the line that shows all of them if the list is long.

**In chat**

This cannot be done in chat.

**What happens next:** each line says the subject, who brought it in, when, the file's name and how much it changed. A subject's teacher sees only their own subject's uploads. The list keeps the 50 newest.

**To undo it:** there is nothing to undo.

## Every setting

### Which sheet
- **What it does:** says whether the file has the whole class's subjects or one subject.
- **Choices:** **The class sheet: all subjects**, or one of the subjects you may upload.
- **Starts as:** the class sheet, if you may upload it. A teacher starts on their own subject.
- **When you change it:** it is for this download or upload only.
- **Who can change it:** anybody who may upload. A teacher sees only the subjects they are named for.
- **Where:** web and phone.

### Kind of file
- **What it does:** says what kind of file the template is.
- **Choices:** **Excel: locked headings, and it warns when a score is too high**, or **CSV: for Google Sheets or any spreadsheet**. On the phone: **Excel (.xlsx)** or **CSV**.
- **Starts as:** Excel on the web. The phone asks each time.
- **When you change it:** it is for this download only. You can upload either kind.
- **Who can change it:** anybody who may download the sheet.
- **Where:** web and phone.

## Messages it sends

When every subject of a class is **In**, with every assessment and the exam, each person who may approve results gets a notice in the bell: "JSS 1's results are ready to check". Nobody else is told. Families get nothing until the class is published.

## If something goes wrong

If anything on the sheet is wrong, nothing from it is saved.

| What you see | Why | What to do |
| --- | --- | --- |
| "18 is over 10" | The score is more than the most marks. | Type the right score. |
| "\"eight\" is not a number" | A score is in words. | Type 8. |
| "-3 is below 0" | The score is less than 0. | Type the right score. |
| "4.555 has more than two decimal places" | The score is too exact. | Use at most two, such as 4.55. |
| "no admission number" | A row has no admission number. | Type it, or delete the row. |
| "DEMO/777 is not in JSS 1 this term" | The number is wrong, or the student is in another class. | Check it under **Students**. Correct it or delete the row. |
| "DEMO/027 is on row 6 too" | One student is there twice. | Delete one row. |
| "Uche Adebayo (DEMO/027) is not on the sheet" | A student of the class was left out. | Put the student back. For one who missed it, leave the exam blank. |
| "the sheet has no column for it" | One assessment has no column, such as CA2. | Add the column, or download a new template. |
| "Taskiem does not know this column: name it as a subject and assessment, such as Mathematics CA1" | The heading was changed, or is not a subject of your school. | Use the heading from the template. |
| "JSS 1 does not take French" | The subject is not ticked for the class. | Add it to the class, or delete the column. |
| "Taskiem cannot find the heading row: it needs a column called Admission no. Download the template and use that." | The headings were removed or changed. | Copy your scores into a new template. |
| "This sheet was made for another class or term, not JSS 3 First term 2026/2027. Download the template for JSS 3 and use that." | You chose the wrong file or the wrong class. | Open the right class, or use its own template. |
| "This is the class sheet, not the Mathematics sheet. Upload it as the class sheet, or download the Mathematics template." | A class sheet was uploaded as one subject. | Choose **The class sheet**. |
| "This is the sheet for the whole class, which those who set results up bring in. Download the Mathematics template and type your scores in it." | You are a subject's teacher, and used the class sheet. | Use your own subject's template. |
| "This sheet was made for another subject, not Mathematics. Download the Mathematics template and use that." | The template is for another subject. | Use the right template. |
| "Upload the sheet as Excel (.xlsx) or CSV." | It is another kind of file, such as a PDF or a photo. | Save it as Excel or CSV. |
| "The file is too big: up to 2 MB." | There is too much in the file. | Copy the scores into a new template. |
| "The sheet has more than 600 rows." | There are too many rows. | Upload one class at a time, and delete extra rows. |
| "JSS 1 has no subjects for 2026/2027 yet: add them under Results > Set-up" | The class has no subjects. | Add them in **Results set-up**. |
| "no student is in JSS 1 for First term 2026/2027: start the term under Classes and terms first" | The term has not started for the class. | Start the term. |
| "JSS 1's results are approved: send them back to change them" | The class is approved, so its scores are closed. | Ask the head teacher to send the class back. |
| "JSS 1's results are published: ask for a correction to change them" | Families already have the results. | Ask for a correction. |
| "the sheet is not the one checked: check it again before saving" | The file changed after Taskiem checked it. | Choose the file again. |
| "You aren't named to upload a sheet for JSS 1" (phone) | You are not the teacher of any subject in that class. | Ask the exam officer to name you. |
| A comment changed after a class sheet went in. | The sheet had another comment in that cell. | The class teacher types it again, until the class is approved. |

## What it does not do

- It does not read a photo, a PDF or a Word file.
- It does not take part of a class. Every student must be on the sheet.
- A sheet must have every assessment of a subject. To bring in CA1 alone, read the scores aloud. If you upload a sheet with the whole exam column blank, Taskiem takes the exam as not in yet: the subject stays **Waiting**, and nobody is absent.
- The template does not show the scores already in.
- Totals, grades and positions on your own sheet are not used. Taskiem works them out.
- A sheet has no undo. Only scores read aloud can be undone.

## Questions people ask

**Can I use my own Excel sheet?**
Yes, if it has a column called Admission no. and headings such as "Mathematics CA1". Headings such as Maths, 1st CA and Examination are understood too. The template is safer.

**A student was absent for a CA. What do I type?**
You can leave it blank, but it counts as 0 in the total. Only a blank exam is treated as absent, and only when some other student has an exam score or ABS. The screen before you save says how many blank scores count as 0.

**Can two teachers upload at the same time?**
Yes, for different subjects. A subject sheet changes only its own subject.

**Will uploading again double the scores?**
No. The new sheet takes the place of the old scores for the subjects on it.

**Will a class sheet wipe the comments the class teacher typed?**
No. A blank cell keeps what is saved. Only a cell with something in it takes its place.

**Does it work out positions for me?**
Yes. You type scores only.

**Can parents see scores when I upload?**
No. They see nothing until the class is published.

## Related

- Results set-up (`schools/results-set-up`): the assessments, grades and pass mark a sheet uses.
- Subjects and teachers (`schools/subjects-and-teachers`): choose a class's subjects and who may upload.
- Read scores aloud (`schools/read-scores-aloud`): put in one assessment by voice.
- Comments and attendance (`schools/comments-and-attendance`): days present, comments and ratings.
- Results (`schools/results`): see the totals, grades and positions.
- Approve and publish (`schools/approve-and-publish`): what happens after every subject is in.
- Corrections (`schools/corrections`): change a score after the class is published.
- Classes and terms (`schools/classes-and-terms`): start a term.
