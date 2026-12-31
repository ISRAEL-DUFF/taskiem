---
id: schools/report-cards
title: Report cards
area: schools
also_called: [report card, report sheet, result sheet, print results, terminal report, school report, signature on report card, principal's signature, head teacher's name, school address on report, next term begins, resumption date, zip of report cards, code on report card, QR code, "this student has no report card yet", preview a card]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam officer, head teacher, class teacher for their own class, bursar, auditor, viewer]
who_can_change: [owner, admin, operator, exam officer, head teacher]
needs: [schools, results set up, a published class]
on: [web, phone]
sources: [web/src/pages/SchoolResultsCards.tsx, web/src/pages/SchoolResultsStudent.tsx, web/src/pages/SchoolResults.tsx, web/src/pages/SchoolResultsCheck.tsx, web/src/pages/SchoolResultsSetup.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_setup.dart, mobile/lib/school/results_pages.dart, api/schools_cards.go, api/schools_results.go, engine/schools/cards.go, engine/schools/cardpdf.go, engine/schools/approval.go, engine/publicweb/reportcard.go, engine/access/access.go]
verified: b3899a269
---

# Report cards

## What it is

When a class's results are published, Taskiem makes a report card for each student who has a score. It is one page, ready to print. It carries the school's name, colour and logo.

This is there once **Schools** is turned on (`schools/turning-schools-on`).

## When to use it

- You want the principal's name and signature on every report card.
- You want to see how a card looks before parents get it.
- You want to print the cards of a whole class.
- A parent lost a card and asks for another copy.

## Words you will see

- **Report cards** (web) or **Every card** (phone): all the cards of one class.
- **Preview a card**: a trial copy, with PREVIEW written across it. It is not a real card.
- **Current**: the card that counts now.
- **Replaced**: an older card. A correction made a new one in its place.
- **The code**: eight letters and numbers at the foot of the card, such as 7KQ4 29XM, beside a square to scan.
- **Next term begins**: the first day of the next term.

## Where to find it

- **Web, what every card says:** in the menu, choose **Schools**, then **Results**, then **Set-up**. Go down to **Report cards**.
- **Web, a class's cards:** **Schools**, then **Results**, then the class. Look for **Report cards**.
- **Phone, what every card says:** tap **School**, then **Results**. Tap the three dots at the top, then **Results set-up**, and go down to **Report cards**.
- **Phone, a class's cards:** tap **School**, then **Results**, then the class. A teacher starts from the **Results** tab.
- **Chat:** not in chat.

## Who can use it

**To change what every card says:** Owner, Admin, Operator, Exam officer and Head teacher. A bursar, auditor or viewer can look at it but has no **Save** button.

**To download cards of a published class:** the same people, the class's own class teacher, and a bursar, auditor or viewer. They can open a card even when the result is held from the family.

**A teacher of one subject only** cannot open the cards.

A card has the child's full name on it. Share it only with the child's family. A parent gets it on their family page: see Results sent to families (`schools/results-to-families`).

## How to

### Put the school's address and the head's name on the cards

**On the web**

1. In the menu, choose **Schools**, then **Results**, then **Set-up**.
2. Go down to **Report cards**.
3. Fill in **Address and phone, under the name**, such as `12 Allen Avenue, Ikeja · 0800 000 0000`.
4. Fill in **Head teacher's name** and **Their title**, such as Principal.
5. Press **Save** in that part.

**On the phone**

1. Tap **School**, then **Results**. Tap the three dots, then **Results set-up**.
2. Under **Report cards**, tap **Change** beside **Head teacher**. Fill in **Name** and **Title**, then tap **Save**.
3. Tap **Change** beside **Address and phone**, type it, then tap **Save**.

**What happens next:** the web says "Report cards saved", and the phone says "Report card saved". Cards made from now on have it. Cards already made do not change.

**To undo it:** change it again.

### Add the head's signature

Sign on white paper and take a clear photo. Crop it close to the signature.

**On the web**

1. In **Schools**, **Results**, **Set-up**, go down to **Report cards**.
2. Press **Add a signature** and choose the picture.

**On the phone**

1. In **Results set-up**, under **Report cards**, tap **Add** beside **Signature**.
2. Choose the picture.

**What happens next:** you see "Signature saved". It goes on every card made from now on.

**To undo it:** on the web press **Remove**. On the phone tap **Change**, then **Remove it**. Cards already made keep the signature.

### See a card before you publish

**On the web**

1. To see your school's look with made-up scores, open **Set-up**, go to **Report cards** and press **Preview a card**.
2. To see a card with a class's real scores, open the class after it is approved and press **Preview a card**.

**On the phone**

1. In **Results set-up**, under **Report cards**, tap **See** beside **A sample card**.
2. For a class's real scores, open the class after it is approved and tap **Preview a card**.

**What happens next:** a PDF opens with PREVIEW across it and no code. The class's preview shows one student. It goes to nobody.

**To undo it:** there is nothing to undo.

### Print or download a whole class's cards

**On the web**

1. Open the class from **Results**, after it is published.
2. Under **Report cards**, press **Download all, one PDF** to print them, one on each page.
3. Or press **Download as a zip** to get one file for each student, named with the student's name.

**On the phone**

1. Open the class, and under **Report cards** tap **Download** beside **Every card**.
2. Choose **One PDF, every card** or **A zip, a PDF each**.

**What happens next:** you get the file. Families are not told by this. They were told when the class was published.

**To undo it:** delete the file.

### Get one student's card

**On the web**

1. Open the class, then the student.
2. Press **Download report card** at the top.
3. For an older card, go down to **Report card** and press **Open** beside the one marked **Replaced**.

**On the phone**

1. Open the class, then the student.
2. Go down to **Report card** and tap **Share** beside the card.

**What happens next:** the card opens or your phone asks where to send it. Give families the one marked **Current**.

**To undo it:** a card you have sent to somebody cannot be called back.

### Check that a card is genuine

Anyone who holds a card can do this. They need no account.

**On the web**

1. Open the link printed at the foot of the card.
2. If it asks, type the eight letters and numbers of the code.

**On the phone**

1. Point the phone's camera at the square on the card, and open the link.

**What happens next:** the page says **A genuine report card**, or **This card was replaced** if a correction made a new one. It shows the student, class, term and average. Compare them with the paper. It does not show the scores.

**To undo it:** there is nothing to undo.

## Every setting

All of these are in **Results set-up**, under **Report cards**.

### Address and phone, under the name

- **What it does:** prints a line under the school's name.
- **Choices:** any words, up to 200 characters.
- **Starts as:** empty.
- **When you change it:** new cards show it. Old cards stay as they were.
- **Who can change it:** Owner, Admin, Operator, Exam officer and Head teacher.
- **Where:** web and phone.

### Head teacher's name and title

- **What it does:** prints who signs the card. The web says **Head teacher's name** and **Their title**. The phone says **Name** and **Title**.
- **Choices:** a name up to 80 characters, and a title up to 60.
- **Starts as:** empty.
- **When you change it:** new cards show it. Old cards stay as they were.
- **Who can change it:** Owner, Admin, Operator, Exam officer and Head teacher.
- **Where:** web and phone.

### Signature

- **What it does:** prints a picture of the head's signature.
- **Choices:** a PNG or JPEG picture, up to 300 KB, between 20 and 3000 pixels wide.
- **Starts as:** none.
- **When you change it:** new cards show it. Old cards stay as they were.
- **Who can change it:** Owner, Admin, Operator, Exam officer and Head teacher.
- **Where:** web and phone.

**Next term begins** is not typed here. It comes from the first day of the next term under **Classes and terms**. If that term has no dates, the card says nothing about it. The name, logo and colour come from your business's look.

**What else a card shows:** the student's name, admission number and class. Each test score, the total, grade, remark and place. The class's average, highest and lowest in each subject. The student's average, place in class and subjects passed. Attendance, ratings and comments, if you gave them. In the last term it adds the session.

## Messages it sends

Making or downloading a card sends nothing by itself. Publishing the class sends families a message with a link. The words are in Results sent to families (`schools/results-to-families`).

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "… has no report cards yet: they are made when its results are published" | The class is not published. | Approve it, then publish it (`schools/approve-and-publish`). |
| "this student has no report card yet: cards are made when the class's results are published" | The class is not published, or the student has no score at all. | Publish the class. If it is published already, ask for a correction to add the scores. |
| "a card can be previewed once …'s results are approved, before they are published" | You tried to preview too early or too late. | Use **Preview a card** in the set-up, or open a real card. |
| "Choose a PNG or JPEG picture of the signature." or "the signature must be a PNG or JPEG picture" | The file is another kind. | Take a photo or a screenshot of it, and use that. |
| "The picture can be up to 300 KB: crop it to the signature." | The picture is too big. | Crop it close to the signature and try again. |
| "the signature's picture should be between 20 and 3000 pixels wide" | The picture is too small or too wide. | Crop it, or take a new photo. |
| The card has no signature or address | They were added after the card was made. | Old cards do not change, and there is no button to make a card again. A card made later has them, such as next term's, or the new card after a correction to a score. |
| "No report card has this code. Check each letter: a forged card has no code that works." | A letter was typed wrongly, or the card did not come from Taskiem. | Check each letter and try again. Then open the student's results in Taskiem and compare. |

**I can't see Report cards on the class page:** the class is not published, or you teach only a subject in it.

## What it does not do

- It does not let you move things about on the card, or add your own sections.
- It does not print the cards for you. You print the PDF.
- It does not change a card that was already made.
- Nothing here can be done in chat.

## Questions people ask

**Can I put our logo on the card?** Yes. Add the logo to your look (`shop/look`), and new cards carry it. Without one, the card shows the school's first letters.

**We changed principals. Do last term's cards change?** No. They keep the old name.

**Can a student with no scores get a card?** No.

**Which card should I give a parent after a correction?** The one marked **Current**.

**Can the bursar print cards for a child who still owes?** Staff can open every card. Follow your school's own rule before you give one out.

## Related

- Approve and publish results (`schools/approve-and-publish`): this makes the cards.
- Corrections (`schools/corrections`): change a result, and make a new card.
- Results sent to families (`schools/results-to-families`): how parents get the card.
- Set results up (`schools/results-set-up`): marks, grades and comments.
- Comments and attendance (`schools/comments-and-attendance`): what the class teacher writes on the card.
- Look (`shop/look`): the school's logo and colour.
- Classes and terms (`schools/classes-and-terms`): the day next term begins.
