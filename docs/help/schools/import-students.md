---
id: schools/import-students
title: Bringing in students from a file
area: schools
also_called: [import students, upload students, bulk upload, students list from Excel, spreadsheet of students, CSV, add many students, add all students at once, siblings, add a brother or sister, second guardian, line cannot be imported, nothing was saved]
for: [owner, staff]
who_can_see: [owner, admin, operator, bursar]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, the classes named in the file]
on: [web, phone]
sources: [web/src/pages/Schools.tsx, web/src/lib/schools.ts, mobile/lib/school/school_setup.dart, mobile/lib/school/students_page.dart, api/schools.go, engine/schools/importcsv.go, engine/schools/families.go, engine/schools/students.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Bringing in students from a file

## What it is

**Import students** takes a list of students from a spreadsheet and puts them all in Taskiem at once, with their parents.

Taskiem checks every line first and shows you what will happen. Nothing is saved until you say so. The page is there once **Schools** is turned on.

## When to use it

- You are starting with Taskiem and have your students in Excel or Google Sheets.
- A new session starts and many new children join.
- You want to add a second parent to a child.
- You want to correct names, classes or dates of birth for many children.

## Words you will see

- **CSV**: a plain kind of spreadsheet file. Excel and Google Sheets can both save one.
- **Line**: one row of the file. Line 1 has the names of the columns, so the first child is on line 2.
- **Admission number**: the school's own number for the child. Taskiem knows a child by it.
- **Guardian**: a parent, or whoever looks after the child.
- **Family**: the children who share a guardian's phone number.
- **Added**: the child is new. **Updated**: the child is here already, and their details change.

## Where to find it

- **Web:** in the menu, open **Schools**, then press **Import students**.
- **Phone:** the **School** tab, then **Students**, then the arrow at the top beside the plus.
- **Chat:** you cannot send a students file in chat.

## Who can use it

An Owner, Admin, Operator or Bursar. Others who open the page read "You can see students, but not import them. Someone who manages the school can."

The check shows the names and phones that are in the file, to whoever chose it.

## How to

### Make the file

Do this on a computer, in Excel or Google Sheets. It is the same file for the web and the phone.

**On the web**

1. On the first line, write the names of the columns: `name`, `admission number`, `class`, `guardian name`, `phone`.
2. If you have them, add `email`, `relationship` and `date of birth`.
3. Put one child on each line under it.
4. Write each class as it is on **Classes and terms**, such as JSS 1 A.
5. For a child with two guardians, use two lines. Repeat the child's name, admission number and class, and change the guardian.
6. Write a date of birth as day, month, year, such as 3/4/2015 for the 3rd of April.
7. For brothers and sisters, write the same guardian's phone on each child's line. That puts them in one family.
8. Save the file as **CSV**. An Excel file (.xlsx) is not taken.

For example:

| name | admission number | class | guardian name | phone | relationship |
| --- | --- | --- | --- | --- | --- |
| Tola Bello | GCA/2026/014 | JSS 1 A | Mrs Bello | 08030000101 | Mother |
| Femi Bello | GCA/2026/015 | JSS 3 | Mrs Bello | 08030000101 | Mother |
| Zainab Musa | GCA/2026/016 | JSS 1 B | Mr Musa | 08030000102 | Father |
| Zainab Musa | GCA/2026/016 | JSS 1 B | Mrs Musa | 08030000103 | Mother |

**On the phone**

Make the file on a computer, then send it to your phone, or save it where your phone can open it.

**What happens next:** the file is ready to bring in. Excel sometimes drops the first 0 of a phone number. Look at the phones before you save.

**To undo it:** nothing is in Taskiem yet, so change the file as you like.

### Bring the file in

**Check the phones first.** A new child with a wrong phone can come into another family, and that family then gets the child's fee messages. A child who is here already is never moved to another family by a file.

**On the web**

1. In the menu, open **Schools**, then press **Import students**.
2. Under **Students file (CSV)**, choose the file.
3. Press **Check the file**.
4. Under **Check before saving**, read how many will be added and updated. Read **Families, by guardians' phones**, then the list of students.
5. Press the button that says how many, such as **Save 40 students**. To stop, press **Not now**.

**On the phone**

1. Open the **School** tab, then **Students**, then tap the arrow at the top.
2. Tap **Choose the CSV file** and choose it. Taskiem checks it at once.
3. Read **To add**, **To update** and **Families**, and the families under them.
4. Tap the button that says how many, such as **Save 40 students**. To stop, tap **Not now**.

**What happens next:** the web says, for example, "Saved: 40 students added, 0 updated." If a term is running, new children are enrolled in it at once. No message goes to any parent, and no invoice is made.

**To undo it:** it cannot be undone in one go. A child added by mistake can be marked **Withdrawn**, one at a time. Details that changed can be put back with another file.

### Put right the lines that are refused

One bad line stops the whole file. Nothing is saved.

**On the web**

1. Read the list, such as "Line 3: the school has no class "JSS 9": add it under Classes first".
2. Put each line right in your spreadsheet, and save it as CSV again.
3. Choose the file again and press **Check the file**.

**On the phone**

1. Read **What to fix**. It shows the first 30 lines.
2. Put each line right in your spreadsheet, and save it as CSV again.
3. Tap **Change** and choose the file again.

**What happens next:** the file is checked from the start. All the mistakes are listed at once, so one round is usually enough.

**To undo it:** nothing was saved, so there is nothing to undo.

### Add a brother or sister, or a second guardian

**On the web**

1. For a **brother or sister**, make a file with one line for the new child. Use the phone number that the family has now.
2. For a **second guardian**, make a file with one line. Use the child's own admission number, name and class, and the new guardian's name and phone.
3. Bring the file in with **Import students**.
4. In the check, look for "A family already here".

**On the phone**

1. Make the same file, then bring it in from **Students**, with the arrow at the top.
2. In the check, look for **Already here**.

**What happens next:** the child or the guardian joins the family. From then on every guardian in the family gets its fee messages. A family has up to 6 guardians.

You can do the same with no file. See **Families** and **Students**.

**To undo it:** remove the guardian on **Families**, or change the child's family on the child's page.

### Correct many students at once

**On the web**

1. Make a file with the children to correct, each with the same admission number as now.
2. Put in the right name, class or date of birth.
3. Write the guardian's name and phone as they are now. Only an owner can see them in full, so ask an owner if you do not have them.
4. Bring the file in. The children should be **Updated**, not **Added**.

**On the phone**

1. Make the same file, then bring it in from **Students**, with the arrow at the top.
2. Look at **To update** before you save.

**What happens next:** the name and class become what the file says. A guardian with the same phone number gets the name in the file. A new phone number is added as one more guardian, and the old one stays. An email, a relationship or a date of birth you leave out stays as it was. A child whose class changes is in the new class for the running term too. An invoice already sent does not change.

**To undo it:** bring in a file with the old details.

## Every setting

There is nothing to set up. These are the columns the file may have.

### The columns

- **What it does:** each column holds one thing about the child or the guardian.
- **Choices:** the names in the table. Capital letters do not matter. Other columns, such as S/N, are left out.
- **Starts as:** nothing. The first line of your file says what each column is.
- **When you change it:** it counts for that file only.
- **Who can change it:** whoever makes the file.
- **Where:** in your spreadsheet.

| Column | Other names it takes | Needed? |
| --- | --- | --- |
| `name` | student name, student, full name | Yes. Up to 120 letters |
| `admission number` | admission no, admission, adm no | Yes. Up to 40 letters, digits and / _ . -, with no spaces |
| `class` | class name | Yes. Capitals, spaces and dashes do not matter: "jss1a" is JSS 1 A |
| `guardian name` | guardian, parent name, parent | Yes |
| `phone` | guardian phone, parent phone, phone number | Yes. 08031234567 or +2348031234567 |
| `email` | guardian email, parent email | No |
| `relationship` | relation | No |
| `date of birth` | dob, birthday | No. 21/3/2015 (day, month, year) or 2015-03-21 |

## Messages it sends

None. No parent and no member of staff is told when students are brought in.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "This is not a CSV file. If it is an Excel file, open it in Excel, choose File, Save As, then CSV (Comma delimited)..." | You chose an Excel file, or another kind. | Do what it says, and choose the file that saves. |
| "The columns are separated by semicolons, and a CSV needs commas..." | Excel saved the file with another sign between the columns. | Save it again as it says. Google Sheets always uses commas. |
| "The file has no column "phone"; its first line names the columns: ..." | The first line lacks a name that Taskiem knows. | Write the column names as this page gives them. |
| "GCA/003 is in the family with the phone •••2222, and this file would move them to the family with the phone •••4567. A file never moves a child to another family..." (the admission numbers of each family are there too) | The phone in the file is of another family, or it is wrong. | Correct the phone. If the child really changes family, open the child's page and press **Change family**. |
| "the family of GCA/001 would have 7 guardians: a family has up to 6" | The file adds too many. | Take some out, or remove a guardian first on **Families**. |
| "The file is empty or not a CSV" | Taskiem cannot read it. | Save it again as CSV. |
| "The file has no students under its first line" | It has only the names of the columns. | Add the children and save again. |
| "The file is larger than 5 MB; import it in parts" or "the file has more than 5000 lines; import it in parts" | It is too big. | Cut it into two files or more. |
| "2 lines cannot be imported; nothing was saved." (the phone says "Nothing was saved: 2 lines to fix.") | Those lines have mistakes. | Put them right, and check the file again. |
| "the school has no class "Primary 9": add it under Classes first" | The class is not in Taskiem, or it has one arm or more and the arm is not written. | Add the class, or write it with its arm, such as Primary 1 A. |
| "the class "X" could be A or B: write it as the Classes page does" | Two of your classes fit what is written. | Write the class in full. |
| "the student's name is missing or longer than 120 characters" | The name is empty or too long. | Fill it in. |
| "the admission number is missing", or it "has characters other than letters, digits, '/', '_', '.' and '-'" | It is empty, or has a space or another sign. | Write it with a stroke or a dash. |
| "the date of birth "X" is not a past date (write the day, the month, then the year, such as 21/3/2015, or 2015-03-21)" | The date is wrong, or written another way, such as the month first. | Write the day, the month and the year in four figures. |
| "the guardian's name is missing" | Each line needs a guardian. | Fill it in. |
| ""0803" is not a phone number (write 08031234567 or +2348031234567)" | The number is too short, or Excel dropped its first 0. | Correct it. |
| "the admission number X is on line N with another name" (or "in another class", or "with another date of birth") | Two lines say different things about one child. | Make them the same, or give the second child their own number. |
| "line N gives the same student and guardian" | The same line is there twice. | Take one out. |
| "the phone •••1234 is the guardian "X"'s on line N: one phone is one guardian" | Two names have one phone. | Use one name for that phone. |
| "the guardians of X are in different families already: a guardian belongs to one family" | The two guardians are already in Taskiem, in two families. | Use only one of them. |
| "the students ... share a guardian here but are in different families already" | The file would join two families. | Give each child the guardian of their own family. |
| "the file is not the one shown: check it again before saving" | The file changed after the check. | Press **Check the file** again. |
| "You can see students, but not import them. Someone who manages the school can." | Your role may only look. | Ask the bursar or an owner. |

## What it does not do

- It does not take an Excel file as it is. Save it as CSV.
- It does not make classes. Add them first.
- It does not save the good lines and leave the bad ones. It is the whole file or nothing.
- It does not remove a child who is not in the file.
- It does not move a child from one family to another.
- It does not remove a guardian who is not in the file.
- It does not bring in what children already owe, or old payments.
- It does not give you an empty file to fill in. Use the example on this page.

## Questions people ask

**If I bring the same file in twice, will I have two of each child?** No. Taskiem knows a child by the admission number, and updates them.

**Must I put every student in one file?** No. You can bring in one class at a time.

**Can I bring in results or fees with this file?** No. It takes the students, their classes and their guardians only.

**Can I bring in a child with no guardian?** No, a file needs one. In **Add a student** you can leave the guardian empty.

**Will parents get a message when I upload?** No.

**A parent has a new phone number. Can I change it with a file?** No. A file adds the new number and leaves the old one. Change it on **Families**, or on the child's page.

**How do I save as CSV in Excel?** Open the file, choose **Save As**, and choose CSV as the type. In Google Sheets, choose **Download**, then CSV.

## Related

- Students (`schools/students`): adding one child, and each child's page.
- Classes, sessions and terms (`schools/classes-and-terms`): add the classes first.
- Families (`schools/families`): how children and guardians are grouped.
- A term's fees (`schools/term-fees`): the next thing to do after the students are in.
