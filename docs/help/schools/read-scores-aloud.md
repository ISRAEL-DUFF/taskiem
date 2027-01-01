---
id: schools/read-scores-aloud
title: Read scores aloud
area: schools
also_called: [voice scores, say the scores, dictate scores, call out marks, read the register, speak results, record scores by voice, read CA1 aloud, look at these, scores in doubt, undo reading]
for: [owner, staff]
who_can_see: [owner, admin, operator, exam_officer, head_teacher, a teacher named for the subject]
who_can_change: [owner, admin, operator, exam_officer, head_teacher, a teacher named for the subject]
needs: [Schools turned on, voice turned on for the business, a microphone]
on: [web, phone]
sources: [engine/schools/readings.go, engine/schools/readings_words.go, engine/schools/sheets.go, engine/schools/compute.go, api/schools_readings.go, api/voice_allowance.go, web/src/pages/SchoolReading.tsx, web/src/pages/SchoolResults.tsx, web/src/lib/readings.ts, mobile/lib/school/score_reading.dart, mobile/lib/school/results_pages.dart]
verified: bdc756d52
---

# Read scores aloud

## What it is

Read a class's scores aloud, a name then a score, and Taskiem writes them down. You check them, then submit them. No typing and no file is needed. It is there once **Schools** is turned on and your business may use voice.

You read one assessment at a time, such as CA1 for JSS 2 Mathematics. Nothing goes into the results until you press **Submit**.

## When to use it

- You have a marked list on paper, and no computer.
- You want to put in only one assessment, such as CA1.
- Typing a sheet is slow for you.

## Words you will see

- **The register**: the list of the class's students, in order.
- **Look at these**: scores or names Taskiem is not sure of.
- **12?**: a score with a question mark is in doubt.
- **ABS**: absent.
- **Draft**: scores you have read but not submitted. Only you work on your draft.
- **Submit**: puts the scores into the results.
- **Read on**: go on reading, into the same draft.
- **Play it**: hear what you said.
- **Discard**: throw a draft away.

## Where to find it

- **Web:** in the menu, choose **Schools**, then the **Results** tab, then the class. Press **Read the scores** beside the subject. A teacher chooses **Results** in the menu, then the class, and finds a card such as **Read CA1 aloud**.
- **Phone:** tap the **School** tab, then under **Go to**, **Results**, then the class, then the subject. A teacher has a **Results** tab instead. The button says, for example, **Read CA1 aloud**, or **Read the scores aloud** when every assessment is in.
- **Chat:** you cannot send scores as a voice note in chat.

## Who can use it

**A teacher named for the subject** can read the scores of that subject, for that class.

**Owner, Admin, Operator, Exam officer and Head teacher** can read any subject's scores, for any class.

**A class teacher** cannot, unless they are also named for the subject. **Bursar, Auditor, Viewer and Gate** cannot.

Voice may not be on for your business yet. Then the page says "Reading scores aloud needs voice on for the school, in Settings › Voice." An owner or admin turns it on there. Until then, upload a sheet.

The people who may hear a reading are the one who read it, those who may set up results, and those who approve results. Families never hear it.

## How to

### Read a class's scores

Have your marked list ready, and sit where it is quiet.

**On the web**

1. Open the class under **Results**. A teacher finds the next assessment on a card, such as **Read CA1 aloud**. If you see all the class's subjects instead, press **Read the scores** beside the one you want.
2. Under **Which assessment**, check or choose the one you will read, such as **CA1**.
3. Press **Read the scores**. If the browser asks, let it use the microphone.
4. Say a name, then the score. For example: "Aisha Balogun, eight. Fatima Danjuma, seven and a half. Halima, absent."
5. Watch the register fill in. You do not have to stop between students.
6. Press **Pause** to rest, and **Read on** to go on.
7. Press **Done**.

**On the phone**

1. Open the class under **Results**, then the subject.
2. To read an assessment other than the one on the button, tap it under **Scores in** first.
3. Tap the button, such as **Read CA1 aloud**. If the phone asks, allow the microphone.
4. Say a name, then the score, down the register.
5. Tap **Pause** to rest, and **Go on** to go on.
6. Tap **Done**.

**In chat**

This cannot be done in chat.

**What happens next:** you see the check page, with what Taskiem heard beside each name. It is your draft. Nothing is in the results yet, and nobody is told.

**To undo it:** discard the draft.

### Say a score so that Taskiem understands

**On the web** and **On the phone**, say it any of these ways:

| To put in | Say |
| --- | --- |
| 8 | "eight" |
| 7.5 | "seven and a half", or "seven point five" |
| 10 out of 10 | "ten", or "ten over ten" |
| Absent | "absent", "ABS", or "not there" |
| A correction at once | "eight, no, nine" keeps nine |
| Take a score out | "clear Tunde" |

You can say a first name alone if only one student in the class has it. If you say a student twice, the later score is kept.

**In chat**

This cannot be done in chat.

**What happens next:** each score shows in the register, with the words heard.

**To undo it:** say the student and the right score again.

### Settle what is in doubt

You cannot submit until every doubt is settled.

**On the web**

1. Find **Look at these**.
2. For a score that is too high, such as "Fatima Danjuma: 12?", choose the right number, or press **Type it**, type the score, and press **Save**.
3. For a name Taskiem could not place, choose the student. Choose **Not in this class** to leave that score out.

**On the phone**

1. Find **Look at these**.
2. Tap the right number, the student, **Type it**, or **Not in this class**.

**In chat**

This cannot be done in chat.

**What happens next:** the doubt leaves the list. The register shows the score you chose.

**To undo it:** change the score in the register.

### Change one score before you submit

**On the web**

1. In **The register**, press **Change** beside the student.
2. Type the score and press **Save**. Or press **Absent**, or **Clear it** to take the score out.

**On the phone**

1. In **The register**, tap the student.
2. Type the score and tap **Save**, or tap **Mark absent**.

**In chat**

This cannot be done in chat.

**What happens next:** the draft has the new score.

**To undo it:** change it again.

### Submit the scores

**On the web** and **On the phone**

1. Look down the register once more. Students with no score are left as they were.
2. Press the button that says how many, such as **Submit 38 scores**.

**In chat**

This cannot be done in chat.

**What happens next:** you go back to the subject, and it says, for example, "CA1 in: 38 scores, read aloud". The scores take the place of any that were in for that assessment, for those students only. The other assessments do not change.

The subject says **In** only when every assessment is in, the exam too. Until then, the page says the exam is not in yet, and no student is shown as having missed it. When the class's last subject is in, the class says **Ready to check** and those who approve get a notice in the bell.

**To undo it:** use **Undo**.

### Undo scores you submitted

You can do this while the class is not approved, and while nobody has changed those scores since.

**On the web**

1. Open the class's subject.
2. Under **Uploads**, press **Undo** beside the reading. Just after you submit, there is an **Undo** at the top too.
3. When it asks, for example, "Undo CA1 read aloud?", press **Undo**.

**On the phone**

1. Just after you submit, tap **Undo** in the line at the foot.
2. Later, open the subject, go down to **Uploads**, tap **Undo**, then **Undo scores**.

**In chat**

This cannot be done in chat.

**What happens next:** the scores go back to what they were before you submitted. The subject goes back to waiting if a score is now missing. **Uploads** keeps a line that says it was read aloud and undone.

**To undo it:** read the scores again and submit them.

### Come back to a draft, play it, or throw it away

**On the web**

1. Open the subject. It says, for example, "Your reading of CA1 is a draft." Press **Open it**.
2. Press **Read on** to go on reading, or **Play it** to hear it.
3. To throw it away, press **Discard**, then **Discard** again.

**On the phone**

1. Open the subject and tap the same button to read. It opens your draft.
2. Tap **Read on** or **Play it**.
3. To throw it away, tap the three dots, then **Discard the draft**, then **Discard draft**.

**In chat**

This cannot be done in chat.

**What happens next:** a discarded draft is deleted with its recording. No score changes.

**To undo it:** a discarded draft cannot be brought back.

## Every setting

### Which assessment ("Which to read" on the phone)
- **What it does:** says which scores you are about to read.
- **Choices:** the school's assessments, such as CA1, CA2, CA3 and Exam.
- **Starts as:** the first one with no scores in.
- **When you change it:** it is for this reading only.
- **Who can change it:** anybody who may read the scores.
- **Where:** web and phone.

Two settings for the whole business count here too. An owner or admin turns voice on or off, and chooses how long recordings are kept: 30 days, 90 days or a year. It starts at 90 days. Both are in "Voice settings".

## Messages it sends

When a reading brings in the last scores the class was waiting for, each person who may approve results gets a notice in the bell: "JSS 2's results are ready to check". Nobody else is told. If you undo a reading and the class is not ready any more, they are told that too. Families get nothing.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Reading scores aloud needs voice on for the school, in Settings › Voice." | Voice is off for your business. | Ask an owner or admin, or upload a sheet. |
| "voice is off for this business (Settings, Voice): upload a sheet instead" | Voice was turned off while you were reading. | Ask an owner or admin, or upload a sheet. |
| "This browser cannot record. Upload a sheet instead." | The browser has no recording. | Use another browser or the phone app. |
| "Taskiem may not use the microphone. Allow it in the phone's settings." | The phone did not allow the microphone. | Allow it in the phone's settings. |
| "The microphone is busy: another app or a call has it." | Something else is using it. | End the call, then tap **Go on**. |
| "Submit waits until both are settled." or a button such as **Settle 2 to submit** | Some scores or names are in doubt. | Settle each one under **Look at these**. |
| "Nothing read yet: Read on, or type a score." | Taskiem heard no name with a score. | Press **Read on** and speak clearly, or type the scores. |
| "This one is out of 10: type 10 or less." | The score you typed is too high. | Type the right score. |
| "Type the score as a number, such as 7 or 7.5." | It is not a number. | Type a number. |
| "Waiting to send (2)" (phone) | The phone has no network, so parts of the reading have not gone yet. | Find network and keep the app open. They go by themselves. Then submit. |
| "the speech service did not answer: the part is kept and sent again" | The words could not be read just now. | Wait. It is tried again. |
| "No more voice can be read today: the part is kept, and sent tomorrow" | You used all your voice time for the day. | Wait for tomorrow, or type the rest. |
| "No more voice can be read this month: the part is kept, and sent when the month's voice allows" | Your business used its voice minutes for the month. | Type the rest, or upload a sheet. |
| "JSS 1's sheets are closed: its results are approved or published" | The class is approved. | Ask the head teacher to send it back, or ask for a correction if it is published. |
| "Mathematics CA1 was changed since it was read aloud: change it there" | Somebody changed those scores after you submitted, so they cannot be undone together. | Put each score right, or upload a corrected sheet. |
| "this reading was submitted already: open a new one to read again" | It is no longer a draft. | Start a new reading. |
| You cannot see **Read the scores**. | You are not named for the subject, or the class is approved. | Ask the exam officer to name you. |

## What it does not do

- It reads one assessment of one subject at a time.
- It does not write comments, attendance or ratings in this way.
- It does not put anything in the results until you submit.
- It does not mark a student absent because you skipped them. A skipped student stays as they were.
- "Absent" for a CA counts as 0 in the total. Only an absent exam is treated as missed.

## Questions people ask

**Do I have to read in the order of the register?**
No. Say the name before each score.

**Two students are called Seun. What do I say?**
Say the first name and the surname. If Taskiem is not sure, it asks you under **Look at these**.

**I stopped in the middle. Is it lost?**
No. It is kept as a draft as you speak. Open the subject and go on.

**Can my head teacher hear me?**
Yes. Those who set up or approve results can play a reading.

**Does it use our voice minutes?**
Yes. The time you read counts in your own voice time for the day and your business's minutes for the month.

**I read 12 for a test out of 10. What happens?**
Taskiem shows it as 12? and asks. It does not guess for you.

## Related

- Score sheets (`schools/score-sheets`): bring in many scores from a file.
- Subjects and teachers (`schools/subjects-and-teachers`): who may read a subject's scores.
- Results set-up (`schools/results-set-up`): the assessments and their marks.
- Approve and publish (`schools/approve-and-publish`): what happens when every subject is in.
- Voice settings (`voice/voice-settings`): turn voice on, and how long recordings are kept.
- Talk to Taskiem (`voice/talk-to-taskiem`): voice minutes and the daily limit.
