---
id: schools/students
title: Students
area: schools
also_called: [students, pupils, children, add a student, new student, new pupil, admission, admission number, register a child, find a student, search a student, move class, change class, withdrawn, left the school, graduated, student page, pupil record, how many students]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, at least one class]
on: [web, phone, chat]
sources: [web/src/pages/Schools.tsx, web/src/pages/SchoolGuardians.tsx, web/src/lib/schools.ts, web/src/pages/SchoolFees.tsx, mobile/lib/school/students_page.dart, mobile/lib/school/family_edit.dart, mobile/lib/school/school_words.dart, mobile/lib/school/school_tab.dart, api/schools.go, api/chat_school_words.go, api/chat_school_said.go, api/chat_actions.go, engine/schools/students.go, engine/schools/families.go, engine/schools/classes.go, engine/schools/importcsv.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Students

## What it is

**Students** is the list of every child in your school, with their class. Each child has a page of their own. It holds their family, fees, receipts, clearance and the classes they have been in.

You add a child here one at a time. To add many at once, use a file. The page is there once **Schools** is turned on.

## When to use it

- A new child joins the school.
- You want to find a child's page.
- A child changes class in the middle of the year.
- A child leaves the school, or comes back.
- You want to know how many children are in a class.
- You want to see all that Taskiem has about one child.

## Words you will see

- **Admission number**: the school's own number for the child, such as GCA/2026/014. No two children have the same one.
- **Class**: the class the child is in now.
- **Status**: **Active** is in the school. **Withdrawn** has left. **Graduated** has finished.
- **Guardian**: a parent, or whoever looks after the child.
- **Relationship**: what the guardian is to the child, such as Mother.
- **Enrolled**: in a class for the term that is running, so that the child can have an invoice for it.
- **Class history**: the class the child was in, term by term.

## Where to find it

- **Web:** in the menu, open **Schools**. It opens on **Students**.
- **Phone:** the **School** tab, then under **Go to**, tap **Students**.
- **Chat:** type `school`, then choose **Students**. Or type `how many students are in JSS 2`.

## Who can use it

An Owner, Admin, Operator, Auditor, Viewer, Bursar, Exam officer or Head teacher sees the list.

Only an Owner, Admin, Operator or Bursar adds a student, changes their class or changes their status. The others do not see the buttons. If they open the page to add one, they read "You can see students, but not add them. Someone who manages the school can."

Children's names are hidden. You see the admission number, and the first letter of the name. Only an owner can show names and dates of birth, and search by name. Showing them is written in the Audit log.

A Teacher does not see this page. The person at the gate has a page of their own.

## How to

### Add a student

Add the school's classes first. Every student is in one.

If a brother or sister is in the school already, put the child in the same family. Their parent's phone number is taken, so Taskiem refuses it for a new family.

**On the web**

1. In the menu, open **Schools**, then press **Add a student**.
2. Fill in **Name** and **Admission number**.
3. Choose the **Class**.
4. If you have it, fill in **Date of birth (optional)**.
5. Under **Their family**, leave **A new family** and fill in the **Guardian's name** and **Guardian's phone**, such as 08031234567. You can add their email and relationship.
6. For a brother or sister, choose **The family of a brother or sister already here** in place of it. Type the brother's or sister's admission number and press **Find the family**. Look at the guardians it shows.
7. Press **Add student**.

**On the phone**

1. Open the **School** tab, then **Students**.
2. Tap the plus at the top.
3. Fill in **Name** and **Admission number**.
4. Look at **Class**. The first class is chosen already, so change it if it is not the right one.
5. If you have it, choose the **Date of birth**.
6. Under **Guardian**, fill in **Name** and **Phone**. Tap **Saved** to pick a number you saved in Taskiem.
7. For a brother or sister, tap **A brother or sister is here already** in place of it. Type the brother's or sister's admission number, tap **Find the family**, then **Join this family**.
8. Tap **Add the student**.

**In chat**

You cannot add a student in chat. Use the web or the phone.

**What happens next:** the web says "Student added" and opens the child's page. The phone says the child's name "is added". If a term is running, the child is enrolled in it at once. No invoice is made by this, and no message goes to the parent.

**To undo it:** a student cannot be deleted. Change their status to **Withdrawn**.

### Find a student

**On the web**

1. In the menu, open **Schools**.
2. Choose a **Class** or a **Status** if you want a shorter list.
3. Type the admission number in **Search**, and press **Search**.
4. An owner can tick **Show names** first, then search by name.
5. Press the student to open their page.

**On the phone**

1. Open the **School** tab, then **Students**.
2. Type in the box at the top. The list gets shorter as you type. An owner types an **Admission number or name**. Others type an **Admission number**.
3. Tap a class or a status above the list to see only those.
4. Tap the student.

**In chat**

Open the student on the web or the phone.

**What happens next:** the list shows who matches. If nobody does, you read "No students match." The list starts with **Active** students. Choose **Everyone** to find a child who has left.

**To undo it:** clear the search, and choose **Every class** and **Active** again.

### See how many students there are

**On the web**

1. In the menu, open **Schools**, then **Classes and terms**.
2. Read the number beside each class, such as "7 students".

**On the phone**

1. Open the **School** tab. The number beside **Students** is for the whole school.
2. Tap **Classes, terms and fees** to see it for each class.

**In chat**

1. Type `how many students do we have`, or `how many students are in JSS 2`.

**What happens next:** Taskiem answers in chat, for example "JSS 2 has 7 students." Only active students are counted.

**To undo it:** there is nothing to undo.

### Move a student to another class

**An invoice you already sent does not change.** It keeps the fees of the class the child was in.

**On the web**

1. In the menu, open **Schools**, and open the student.
2. In **Move to**, choose the class.
3. Read the question, and press the button with the class's name, such as **Move to JSS 2**.

**On the phone**

1. Open the **School** tab, then **Students**, and open the student.
2. Tap the three dots at the top.
3. Tap **Move to another class**, and choose the class.
4. Read the question, and tap **Move**.

**In chat**

This is not in chat. Use the web or the phone.

**What happens next:** the web says, for example, "Moved to JSS 2." The phone says "Moved". The child is in the new class for the term that is running, too. The parent is not told.

**To undo it:** move them back the same way.

### Say that a student has left, finished or come back

**On the web**

1. In the menu, open **Schools**, and open the student.
2. In **Status**, choose **Withdrawn**, **Graduated** or **Active**.
3. Read what it does, and press the button, such as **Mark as withdrawn**.

**On the phone**

1. Open the **School** tab, then **Students**, and open the student.
2. Tap the three dots at the top.
3. Tap **Change the status**, and choose **Active**, **Withdrawn** or **Graduated**.
4. Read what it does, and tap the button, such as **Mark as withdrawn**.

**In chat**

This is not in chat. Use the web or the phone.

**What happens next:** the web says, for example, "Now withdrawn." The phone says "Status changed". The child leaves the list of active students. Their page, invoices, receipts and what they owe all stay. The parent is not told.

**To undo it:** choose **Active**. If a term is running, the child is enrolled in it again.

### Show a student's name and details

Only an owner can do this. It is written in the Audit log.

**On the web**

1. In the menu, open **Schools**. Tick **Show names** to see the names in the list.
2. For one child, open the student and press **Show personal details**.

**On the phone**

There is nothing to press. An owner sees the names.

**In chat**

1. An owner can type `show me students in JSS 1`. Taskiem says up to eight of them.

**What happens next:** the names show, with the date of birth and the guardians' phones on the child's own page.

**To undo it:** leave the page. The names are hidden when you open it again.

### Put a child in another family, or in a first one

**On the web**

1. In the menu, open **Schools**, and open the student.
2. Go to **Family**, and press **Change family**. If the child has no family, press **Join a brother's or sister's family**, or **Add a guardian** for a new one.
3. For a family that is here, type a brother's or sister's admission number and press **Find the family**.
4. Read who the guardians are and what changes, and press **Move to this family** or **Join this family**.

**On the phone**

1. Open the **School** tab, then **Students**, and open the student.
2. Tap the three dots at the top, then **Change family**. If the child has no family, go down to **Family** and tap **Join a brother's or sister's family**, or **Add a guardian**.
3. Type a brother's or sister's admission number, and tap **Find the family**.
4. Look at the guardians, and tap **Move to this family** or **Join this family**.

**In chat**

This is not in chat. Use the web or the phone.

**What happens next:** the new family's guardians see the child's fees and results, and get the messages. The old family gets nothing more about the child. Nothing is sent when you save.

**To undo it:** move the child back the same way.

### Correct a name, an admission number or a date of birth

**On the web**

1. In the menu, open **Schools**, and open the student.
2. Under **Details**, press **Correct the details**.
3. Change what is wrong, and press **Save**. Only what you change is saved.

**On the phone**

1. Open the **School** tab, then **Students**, and open the student.
2. Tap the three dots at the top, then **Correct the details**.
3. Change what is wrong, and tap **Save**.

If the name is hidden from you, its box is empty. Leave it empty to keep the name as it is, or type the right one.

**In chat**

This cannot be done in chat.

**What happens next:** the right details show on every page. Nobody is told. A report card the family already has, and the name a bank shows on an account number, keep the old name.

**To undo it:** correct it again. For many children at once, bring in a file with the same admission numbers (`schools/import-students`).

## Every setting

### Show names

- **What it does:** shows children's names in the list, and lets you search by name.
- **Choices:** ticked or not.
- **Starts as:** not ticked, each time you open the page.
- **When you change it:** it works at once, for you only. It is written in the Audit log.
- **Who can change it:** an owner. Others do not see it.
- **Where:** web only. On the phone an owner sees names without it.

### Class

- **What it does:** shows the students of one class only.
- **Choices:** **Every class** (**All classes** on the phone), or one of your classes.
- **Starts as:** every class.
- **When you change it:** the list changes, for you only.
- **Who can change it:** everybody who sees the list.
- **Where:** web and phone.

### Status

- **What it does:** shows students by whether they are still in the school.
- **Choices:** **Active**, **Everyone**, **Withdrawn** or **Graduated**.
- **Starts as:** **Active**.
- **When you change it:** the list changes, for you only.
- **Who can change it:** everybody who sees the list.
- **Where:** web and phone.

### Admission number

- **What it does:** tells one child from another, everywhere in Schools.
- **Choices:** up to 40 letters and digits, with / _ . or - between them. It starts with a letter or a digit, and has no spaces.
- **Starts as:** empty. You must give one.
- **When you change it:** the child has the new number everywhere at once. Staff and files must use the new one.
- **Who can change it:** an Owner, Admin, Operator or Bursar.
- **Where:** web and phone, in **Add a student** and **Correct the details**, and in a file for a new child.

## Messages it sends

None. Adding a child, moving them or changing their status sends nothing to anybody. Messages about fees are sent from other pages.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "Add the school's classes first: every student is in one." | The school has no class yet. | Open **Classes and terms** and add the classes. |
| "Give the student's name.", "Give the student's admission number." or "Choose the student's class." | That box is empty. | Fill it in. |
| "An admission number has letters, digits and / _ . or -, such as GCA/2026/014." | It has a space or another sign in it. | Write it with a stroke or a dash in place of the space. |
| "a student has the admission number GCA/2026/014 already" | Another child has it. | Look for that child under **Everyone**. Give the new child another number. |
| "the guardian with the phone •••1234 is in another family already: a guardian belongs to one family" | A brother or sister is in the school already. Or the phone is wrong. | Check the phone. If it is right, choose the family of the brother or sister in place of a new one. |
| "No other student has the admission number SUN/009." | The brother's or sister's number is wrong. | Look for them on **Students** and copy the number. |
| "SUN/009 is in no family yet." | The brother or sister has no guardian. | Open their page and add a guardian first. |
| "Give the guardian's name." or "Give the guardian's phone number." | You gave one without the other. | Give both, or leave both empty. |
| "Write the phone as 08031234567 or +2348031234567." | The phone number is not right. | Check the digits. |
| "That email address does not look right." | The email has a mistake. | Correct it, or leave it empty. |
| "a date of birth is a past date, YYYY-MM-DD" | The day has not come yet. | Choose the right day. |
| "You can see students, but not add them. Someone who manages the school can." | Your role may only look. | Ask the bursar or an owner. |
| "No admission number matches. Names are hidden from you, so a name finds nobody…" | You typed a name. Only an owner can search by name. | Ask an owner for the child's admission number, and type that. |
| "No admission number matches. Tick Show names to search by name too." | You are an owner, and the names are hidden now. | Tick **Show names** and search again. |
| "No students match." when you know the child is there | The child has left, or is in another class. | Choose **Everyone** and **Every class**. |
| "Names and dates of birth are hidden. Someone who may see personal data can show them." | You are not an owner. | Use the admission number, or ask an owner. |
| "Greenfield Academy has no class called JSS 9." (in chat) | You named a class the school does not have. | Write the class as it is on **Classes and terms**. |
| I cannot see **Schools**. | It is off, or your role does not show it. | Ask an owner. |

## What it does not do

- It does not delete a student.
- It does not keep a daily register of who came to school.
- It does not hold a child's photo, address or health notes.
- It lists up to 1,000 students at a time. Choose a class to see the rest.
- It does not download the list as a file.

## Questions people ask

**I added a child without a parent. How do I add the parent now?** Open the child, go to **Family**, and press **Add a guardian**. It is on the web and the phone.

**Must I give a guardian?** No, in **Add a student**. But no message about fees can reach a family with no phone number.

**Why can't I see children's names? I am the bursar.** Names are hidden from everybody but an owner. Use the admission number.

**If I move a child to another class, will the fees change?** The invoice you sent stays as it is. If it must change, that is done on the invoice.

**A child left and owes money. Will the debt go?** No. The invoice stays until it is paid or cancelled.

**A withdrawn child came back. Do I add them again?** No. Find them under **Withdrawn** and change the status to **Active**.

**How do I put everybody in the next class at the end of the year?** Use **Promotion**. Do not move them one by one.

**Can a parent see this page?** No. A family has its own page, opened from a link.

## Related

- Bringing in students from a file (`schools/import-students`): many at once, and corrections.
- Families (`schools/families`): guardians, and sending them their page.
- Classes, sessions and terms (`schools/classes-and-terms`): add these first.
- Promotion (`schools/promotion`): the whole school moves up together.
- Discounts and optional items (`schools/discounts-and-options`): what one child pays.
- Clearance (`schools/clearance`): whether a child is cleared this term.
- School in chat (`schools/school-in-chat`): all that you can ask in chat.
