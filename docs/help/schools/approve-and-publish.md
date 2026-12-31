---
id: schools/approve-and-publish
title: Approve and publish results
area: schools
also_called: [approve results, check results, publish results, release results, release result to parents, send results back, reject results, unlock results, change a score, wrong score before publishing, results locked, ready to check, "You brought in some of these scores", head teacher approval, principal approve result, unpublish]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam officer, head teacher, class teacher for their own class]
who_can_change: [owner, head teacher]
needs: [schools, results set up, every subject's scores in]
on: [web, phone]
sources: [web/src/pages/SchoolResultsCheck.tsx, web/src/pages/SchoolResults.tsx, web/src/pages/SchoolResultsStudent.tsx, web/src/pages/SchoolResultsRecords.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_check.dart, mobile/lib/school/results_pages.dart, mobile/lib/school/results_words.dart, api/schools_results.go, api/chat_school_words.go, engine/schools/approval.go, engine/schools/cards.go, engine/schools/resultsfamily.go, engine/notices/notices.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 9e61d4cf4
---

# Approve and publish results

## What it is

Before parents get results, the head checks them and approves them. Then the head publishes them. Publishing makes the report cards and tells the families at once.

This is there once **Schools** is turned on (`schools/turning-schools-on`).

## When to use it

- All the scores of a class are in, and you want to check them.
- You see a wrong score, and the class is not approved yet.
- You approved a class too early and want it opened again.
- You are ready for parents to get the results.

## Words you will see

- **Ready to check**: every subject's scores are in.
- **What stands out**: things to look at first, such as a missed exam.
- **Approve**: you agree the results. The scores are locked. Parents are not told yet.
- **Approved**, or **To publish** on the phone: agreed, but not sent out.
- **Send back**: open an approved class again so that it can be changed.
- **Publish**: make the results final, make the report cards and tell the families.
- **Head's comments**: the head's words on each report card.
- **Held for fees**: the family is told to see the bursar, and gets no scores yet.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Results**, then the class. On a small screen, press **Menu** at the bottom first.
- **Phone:** tap the **School** tab, then **Results**, then the class.
- **Chat:** you cannot approve or publish in chat. Typing `approve JSS 1 results` only tells you if the class is ready.

## Who can use it

**Approving, sending back and publishing:** an Owner or a Head teacher. The same person can approve and publish.

**A second person checks.** If you brought in any of the class's scores, somebody else who can approve must approve it. If you are the only one in the school who can approve, you may approve your own.

**Changing a score before approval:** Owner, Admin, Operator, Exam officer and Head teacher, and a teacher in their own subject.

**Everybody else** who can open the class sees no **Approve** button. A bursar, auditor or viewer sees the class only after it is published. An owner gives somebody the Head teacher role on the web, under **Members & keys**.

## How to

### Check a class and approve it

**On the web**

1. In the menu, choose **Schools**, then **Results**. Choose **To check**.
2. Open the class. Read **What stands out**: subjects that more than half failed, missed exams, and students who failed most subjects.
3. Press **Head's comments** if you want to write your own. A blank one is filled from the school's ready words, by the student's average.
4. Press **Approve** with the class's name.
5. Read the numbers, then press **Approve** again.

**On the phone**

1. Tap **School**, then **Results**, then **To check**. Tap the class.
2. Read **What stands out**.
3. Tap **Write** beside **Head's comments** to write your own.
4. Tap **Approve** at the bottom. Read it, then tap **Approve** again.

**What happens next:** the class says **Approved**. Score sheets, scores and comments are locked. No family is told. You now see whose families will get the result, whose will be told to see the bursar, and whose cannot be reached. The numbers there count students.

**To undo it:** use **Send back**, before you publish.

### Change a wrong score before approval

**On the web**

1. Open the class, then the student.
2. Press **Change a score**.
3. Choose the **Subject**, type the right scores, and press **Save**.

**On the phone**

1. Open the class, then tap the student.
2. Tap **Change a score**.
3. Choose the **Subject** and **Which** test. Type the right mark under **Should be**. Tap **Another score** for one more.
4. Tap **Change the score**.

**What happens next:** the total, grade, average and positions are worked out again. The change stays in the class's history with your name. The family is not told. If somebody uploads that subject's sheet again, the sheet's scores take the place of yours. If you change a score, you cannot approve the class yourself while another person can.

**To undo it:** change the score back.

### Send an approved class back

Use this when you approved a class and then saw a mistake. It works only before you publish.

**On the web**

1. Open the class and press **Send back**.
2. Type **Why**, then press **Send back**.

**On the phone**

1. Open the class. Tap the three dots at the top, then **Send back**.
2. Type **Why**, then tap **Send it back**.

**What happens next:** the scores and comments can be changed again. Everyone who uploaded a sheet for the class, and the class teacher, get a notice in the bell with your reason. When something in the class is changed, you get a notice that it can be checked again. Look at it, then approve again.

Head's comments filled from the ready words are worked out again when you approve, by the new average. A comment the head typed stays as it is. The class says how many were typed before, so read those again.

**To undo it:** approve the class again.

### Publish one class

This cannot be undone. Messages go to the families at once. Taskiem says how many families it will message, and asks you first.

In the last term, the card shows the whole session. An earlier term counts only when it is approved. If the class says that a term is not approved yet, approve that one first.

**On the web**

1. Open the approved class. Read whose families get the result, are told to see the bursar, or cannot be reached.
2. Press **Publish** with the class's name **and tell families**.
3. Read how many families are messaged, then press **Publish**.

**On the phone**

1. Open the approved class and read **When it is published**.
2. Tap **Publish** at the bottom. Read how many families are messaged, then tap **Publish** again.

**What happens next:** the class says **Published**. A report card is made for each student with a score. Each family gets a message with a link, or is told to see the bursar. Bursars, auditors and viewers can now see the class.

**To undo it:** it cannot be undone. A wrong score is put right with a correction (`schools/corrections`).

### Publish every approved class at once

This cannot be undone. Every family in those classes gets a message at once.

**On the web**

1. In **Results**, press the button that says how many, such as **Publish 2 approved classes**.
2. Read the names of the classes and how many families are messaged. Then press **Publish**.

Open each class first to see whose result is held for fees or who cannot be reached.

**On the phone**

1. In **Results**, tap the button at the bottom, such as **Publish 2 approved classes**.
2. Read how many families are messaged, then tap **Publish**.

**What happens next:** the same as for one class, for all of them. Classes that are not approved stay as they are.

**To undo it:** it cannot be undone.

## Every setting

There is nothing to set here. The ready words for the head's comments, and holding results for fees, are in Results set-up (`schools/results-set-up`).

## Messages it sends

| Message | Who gets it | Where |
| --- | --- | --- |
| "JSS 1's results are ready to check" | Everyone who can approve results, when the last subject first comes in | The bell on the web |
| "JSS 1's results were sent back", with the reason | Everyone who uploaded sheets for the class and its class teacher, except the person who sent it back | The bell on the web |
| "JSS 1's results were changed since they were sent back" | Everyone who can approve results, except the person who changed it | The bell on the web |
| The result is ready, or please see the bursar | Each student's family, when you publish | WhatsApp or Telegram if they get the school's updates there, and by SMS if not |

The words families read are in Results sent to families (`schools/results-to-families`).

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "You brought in some of these scores, so … checks and approves them." | You uploaded a sheet, read scores aloud or changed a score in this class. | Ask one of the people named. |
| "JSS 2 isn't ready to approve: Mathematics and Basic Science still to come in" | Some subjects have no scores. | Bring them in (`schools/score-sheets`). |
| "no student is in … for …" | The class has no students this term. | Check **Classes and terms**. |
| "…'s results are approved: send them back to change them" | The class is locked. | Ask the head to send it back. |
| "…'s results are published: ask for a correction to change them" | The results are final. | Ask for a correction (`schools/corrections`). |
| "…'s results aren't approved yet: approve them before publishing" | You tried to publish too early. | Approve first. |
| "…'s results aren't approved: there is nothing to send back" | It is open already. | Change it now. |
| "say why it goes back" | You gave no reason. | Type one, up to 500 characters. |
| "Exam is out of 70" or "Type each score as a number up to its most marks, or leave it blank." | The score is too high, or is not a number. | Type a number that fits. |
| "requires school.results.approve" | Your role cannot approve results. | Ask an owner or the head teacher. |

**I can't see an Approve button:** the class is not ready, or your role cannot approve. **I can't see Results:** see See results (`schools/results`).

## What it does not do

- It does not approve or publish in chat.
- It does not take back a published result.
- It does not publish at a time you set. It goes when you press.
- It does not leave one student out of a class you publish.
- It does not let an Admin or an Operator approve. They can bring scores in and change them.

## Questions people ask

**Do parents know when I approve?** No. They are told only when you publish.

**I uploaded the scores and I am the only owner. Can I approve?** Yes, if nobody else in the school can approve results.

**Can I publish JSS 1 now and JSS 2 next week?** Yes. Each class is on its own.

**What if some parents have not paid?** If the school holds results for fees, those families are told only to see the bursar. They get the result when the fees are cleared.

**A subject is missing for one class. Can I publish the others?** Yes.

## Related

- See results (`schools/results`): totals, averages and positions.
- Score sheets (`schools/score-sheets`): bring the scores in.
- Comments and attendance (`schools/comments-and-attendance`): what goes on the card before you approve.
- Report cards (`schools/report-cards`): see one before you publish.
- Results sent to families (`schools/results-to-families`): what parents are told.
- Corrections (`schools/corrections`): change a published result.
