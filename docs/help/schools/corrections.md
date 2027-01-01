---
id: schools/corrections
title: Correct a published result
area: schools
also_called: [correction, wrong result published, change published score, amend result, fix report card, correct a score after publishing, corrected sheet, remark, script remarked, wrong grade on report card, "ask for a correction instead", second person, approve a correction, decline a correction]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam officer, head teacher, class teacher for their own class, bursar, auditor, viewer]
who_can_change: [owner, admin, operator, exam officer, head teacher]
needs: [schools, a published class, a second person who can approve results]
on: [web, phone]
sources: [web/src/pages/SchoolResultsCheck.tsx, web/src/pages/SchoolResults.tsx, web/src/pages/SchoolResultsStudent.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_check.dart, mobile/lib/school/results_pages.dart, mobile/lib/school/results_words.dart, api/schools_results.go, engine/schools/approval.go, engine/schools/cards.go, engine/schools/results_view.go, engine/schools/resultsfamily.go, engine/notices/notices.go, engine/access/access.go]
verified: bdc756d52
---

# Correct a published result

## What it is

After a class is published, nobody can simply change a score. One person asks for a correction. A second person agrees to it. Then Taskiem makes a new report card and tells the family.

This is there once **Schools** is turned on (`schools/turning-schools-on`).

## When to use it

- A parent shows you that an exam mark was added wrongly.
- A script was marked again.
- The wrong score sheet was used for a whole subject.
- Somebody asked for a correction, and you must decide it.

If the class is not published yet, you do not need this. Change the score directly: see Approve and publish results (`schools/approve-and-publish`).

## Words you will see

- **Correction**: a change to a published result, with a reason.
- **Waiting**: nobody has decided it yet. The published result still stands.
- **Approved**: the change was made.
- **Declined**: the answer was no. Nothing changed.
- **Decide**: the phone's word for opening a waiting correction.
- **Replaced**: the old report card. The new one is **Current**.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Results**, then the class. **Ask for a correction** is at the top. Look for **Corrections** on the page to see those asked for.
- **Phone:** tap **School**, then **Results**, then the class. To ask, tap the three dots at the top, then **Ask for a correction**. To decide, look under **Needs a look**.
- **Chat:** not in chat.

## Who can use it

**To ask:** Owner, Admin, Operator, Exam officer and Head teacher.

**To decide:** an Owner or a Head teacher, but never the person who asked. So the school needs a second person who can approve results. An owner gives somebody the Head teacher role on the web, under **Members & keys**.

**A class teacher, bursar, auditor or viewer** can see corrections on a class they can open. They cannot ask or decide. A teacher who finds a mistake should tell the exam officer or the head.

## How to

### Ask to correct a score

**On the web**

1. In the menu, choose **Schools**, then **Results**, and open the class.
2. Press **Ask for a correction**.
3. Choose the **Student** and the **Subject**.
4. Type the right scores. Under each one you see what it was.
5. Under **Why**, type the reason.
6. Press **Check the correction**. Read what will change, such as "Exam 21 → 41 · total 30 → 50, grade F → C".
7. Press **Ask for this correction**.

**On the phone**

1. Tap **School**, then **Results**, then the class.
2. Tap the three dots at the top, then **Ask for a correction**.
3. Choose the **Student**, the **Subject** and **Which** test.
4. Type the right mark under **Should be**. Tap **Another score** to change one more.
5. Type **Why**. Read **What it changes**.
6. Tap **Ask for the correction**.

**What happens next:** you see "Correction asked for: a second person decides it". The others who can approve results get a notice in the bell on the web. The result and the report card stay as they were. The family is not told yet.

**To undo it:** you cannot take it back yourself. Ask somebody else who may approve results to decline it.

### Correct many scores with a new sheet

**On the web**

1. Open the class and press **Ask for a correction**.
2. Press **Or upload a corrected sheet**.
3. Under **Which sheet**, choose the whole class or one subject.
4. Under **The corrected sheet**, choose the file. It can be Excel or CSV, up to 2 MB.
5. Type **Why**, press **Check the correction**, and read the changes.
6. Press **Ask for this correction**.

**On the phone**

1. Open the class, tap the three dots, then **Ask for a correction**.
2. Choose **A corrected sheet**.
3. Choose **Which sheet**, then the file, and type **Why**.
4. Read **What it changes**, then tap **Ask for the correction**.

**What happens next:** the same as for one score. A sheet can also correct days present, the class teacher's comment and ratings. It cannot correct the head's comment.

**To undo it:** ask the person who decides to decline it.

### Approve or decline a correction

When you approve, new report cards are made and families are messaged at once. This cannot be undone. Taskiem says first how many cards are made and how many families are messaged.

**On the web**

1. Open the class and go down to **Corrections**.
2. Read what changes, the reason and who asked.
3. Press **Approve**. Read how many report cards are made and how many families are messaged, then press **Approve** again. Or press **Decline**, type **Why**, and press **Decline** again.

**On the phone**

1. Open the class. Under **Needs a look**, tap **Decide** beside the correction.
2. Read **Now** and **After**, the reason, and how many families are messaged.
3. Tap **Approve the correction**. Or tap **Decline**, type **Why not**, and tap **Decline the correction**.

**What happens next:** if you approve, the scores, totals, grades and positions change. Each student whose own card changed gets a new card, and the old one is marked **Replaced**. This can include classmates whose place in that subject moved, even if their scores are the same. A family is told only if it already had the result, and its own child's scores, grades, average or place in class changed. A family whose result is held for fees is not told.

If you decline, nothing changes, and the family is not told.

Either way, the person who asked gets a notice in the bell. If you approved, it says how many cards were made and how many families were messaged.

**To undo it:** an approved correction cannot be undone. Ask for another correction to put a score back. After you decline one, the person can ask again.

## Every setting

There is nothing to set here.

## Messages it sends

| Message | Who gets it | Where |
| --- | --- | --- |
| "A correction to JSS 1's results is waiting", with who asks, what and why | Everyone who can approve results, except the person who asked | The bell on the web |
| "Your correction was approved" or "Your correction was declined", with who decided and the reason if there is one | The person who asked | The bell on the web |
| "Tolu Bello's First term 2026/2027 result was corrected. The new report card is on your family page.", with a link | The family of each student whose own scores, grades, average or place in class changed, if they already had the result | WhatsApp or Telegram if they get the school's updates there, and by SMS if not |

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "no one else approves results here, so no one could decide this correction: give a second person the Head teacher role under Members first" | You are the only one who can approve results. | An owner gives somebody the Head teacher role in **Members & keys**, then you ask again. |
| "you asked for this correction: someone else who approves results decides it" | You cannot decide your own. | Ask another owner or the head teacher. |
| "…'s results aren't published: change them directly, no correction is needed" | The class is still open or only approved. | Change the score on the student's page. If the class is approved, send it back first. |
| "these are …'s Mathematics scores already" | The scores you typed are the same as now. | Check the student and the subject. |
| "the sheet changes no score or record: there is nothing to correct" | The file is the same as what is published. | Choose the right file. |
| "Exam is out of 70" | The score is too high. | Type a score that fits. |
| "a correction to …'s Mathematics is waiting already: it is approved or declined first" | Somebody has asked to correct the same score. | Wait until that one is decided. Then ask again if it is still wrong. |
| "Say why the correction is needed" | **Why** is empty. | Type a reason, up to 500 characters. |
| "the scores this correction changes were changed since it was asked: decline it and ask again against the results as they are now" | Another correction changed the same scores first. | Decline this one, then ask again if it is still needed. |
| "say why it is declined" | You gave no reason. | Type one. |
| "this correction is approved already" or "this correction is declined already" | Somebody decided it before you. | Nothing to do. |
| "requires school.results.approve" | Your role cannot decide corrections. | Ask an owner or the head teacher. |

**I can't see Ask for a correction:** the class is not published, or your role cannot ask.

**A list of problems shows after you choose a sheet:** nothing was asked for. Fix those lines in the file and choose it again (`schools/score-sheets`).

## What it does not do

- It does not let one person ask and also approve.
- It does not let you take back a correction you asked for.
- It does not change the head's comment. If the new average is very different, the old comment stays on the new card. Taskiem says so before you approve. Read it again beside the new average.
- It does not work on a class that is not published.
- Nothing here can be done in chat.

## Questions people ask

**Will the parent see the old card?** The link in the newest message opens the new card. An older link says the result was put right and shows no old figures. The parent can press **Send me a new link** there. A card they printed or saved stays with them.

**Where is the old card?** On the student's page, under **Report card**, marked **Replaced**.

**Why were three families told, when I changed one child?** The change moved two classmates to another place in the class. A classmate who only moved in one subject gets a new card, but no message.

**What if a family could not be reached about the correction?** The class shows it under **Families**, and Taskiem tries again by itself.

**Does a correction to first term change third term?** Yes, if third term is the last term and is published. The session average on that class's cards is worked out again. A family is told when its child's session average or place changed.

**Can a parent ask for a correction in Taskiem?** No. The parent talks to the school, and the school asks for it.

## Related

- Approve and publish results (`schools/approve-and-publish`): change a score before publishing.
- Report cards (`schools/report-cards`): current and replaced cards.
- Results sent to families (`schools/results-to-families`): what parents get.
- Score sheets (`schools/score-sheets`): prepare a corrected file.
- See results (`schools/results`): how totals and positions are worked out.
