---
id: schools/subjects-and-teachers
title: Subjects and teachers
area: schools
also_called: [add subject, copy last session's subjects, school subjects, subject teacher, class teacher, form teacher, form master, assign teacher, teacher cannot see results, remove subject, rename subject, subjects a class takes, who may upload scores]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, exam_officer, head_teacher]
needs: [Schools turned on, a session under Classes and terms, the teachers already members of your business]
on: [web, phone]
sources: [engine/schools/results.go, engine/schools/sheets.go, engine/schools/results_view.go, engine/access/access.go, api/schools_results.go, web/src/App.tsx, web/src/pages/SchoolResultsSetup.tsx, web/src/pages/SchoolResults.tsx, web/src/lib/schoolresults.ts, mobile/lib/school/results_setup.dart, mobile/lib/school/results_pages.dart]
verified: 9e61d4cf4
---

# Subjects and teachers

## What it is

This is where you list the subjects your school teaches, choose which ones each class takes, and name the teachers. A named teacher can bring in the scores for their own subject and class. It is there once an owner has turned on **Schools** in **Settings**; until then Schools is not in the menu.

Each class has one **class teacher**, who writes comments, attendance and ratings. Each subject in a class can have one teacher, who brings in its scores.

## When to use it

- Before the first results of a new session.
- A class starts or stops a subject.
- A teacher leaves, or takes over a class.
- A teacher says they cannot see their class under **Results**.

## Words you will see

- **Subject**: something the school teaches, such as Mathematics.
- **Short name**: a shorter form of the subject, such as Maths. A score sheet can use it as a heading.
- **Class teacher**: the teacher in charge of the whole class.
- **Subject teacher**: the teacher of one subject in one class.
- **Session**: the school year, such as 2026/2027.
- **No teacher yet**: nobody is named for that subject.
- **Taken by** (phone): the classes that take a subject.

## Where to find it

- **Web:** in the menu, choose **Schools**, then the **Results** tab, then press **Set-up**. Go down to **Subjects** and **Classes, subjects and teachers**.
- **Phone:** tap the **School** tab, then under **Go to**, **Results**. Tap the three dots at the top, then **Results set-up**. Go down to **Subjects** and **Classes' subjects and teachers**.
- **Chat:** you cannot add subjects or name teachers in chat.

## Who can use it

**Owner, Admin, Operator, Exam officer and Head teacher** can see and change subjects, classes and teachers.

**Bursar, Auditor and Viewer** can look, and change nothing.

**Teacher** cannot open this page. A teacher sees **Results** in the menu only after somebody names them here.

**What a named teacher can do:**

| Named as | What they see | What they can do |
| --- | --- | --- |
| Class teacher | The whole class's results | Comments, attendance and ratings. They bring in scores only for a subject they are named for |
| Subject teacher | Their own subject's scores in that class only | Download, upload or read aloud that subject's scores |

You can name anybody who is a member of your business, except somebody whose role is Gate. A person's role stays the same when you name them.

## How to

### Add a subject

**On the web**

1. Open **Set-up** and find **Subjects**.
2. Under **Add a subject**, type the **Name**, such as Mathematics.
3. Type a **Short name (optional)**, such as Maths. It can be up to 20 letters.
4. Press **Add subject**.

**On the phone**

1. In **Results set-up**, tap **Add** beside **Subjects**.
2. Type the **Name** and, if you like, the **Short name**.
3. Under **Taken by**, tap each class that takes it.
4. Tap **Save**.

**In chat**

This cannot be done in chat.

**What happens next:** the subject is in your school's list. On the web, no class takes it until you tick it for the class.

**To undo it:** remove the subject, while no class takes it.

### Rename a subject

**On the web**

1. Under **Subjects**, press **Rename** beside it.
2. Change the **Name** or the **Short name**, and press **Save**.

**On the phone**

1. Under **Subjects**, tap the subject.
2. Change the name and tap **Save**.

**In chat**

This cannot be done in chat.

**What happens next:** the new name shows in every class that takes the subject. Its scores stay.

**To undo it:** rename it back.

### Remove a subject

A subject can be removed only when no class takes it this session. Results of past sessions keep it.

**On the web**

1. Take the subject off every class first.
2. Under **Subjects**, press **Remove** beside it. The button shows only when it says **0 classes**.
3. Agree when it asks, for example, "Remove Fine Art?"

**On the phone**

1. Under **Subjects**, tap the subject.
2. Tap **Remove the subject**, then **Remove subject**.

**In chat**

This cannot be done in chat.

**What happens next:** it leaves the list. Nobody is told.

**To undo it:** you cannot bring it back. You can add a new subject with the same name.

### Choose a class's subjects and its teachers

Be careful once scores are in. If you untick a subject, its scores stop counting for that class at once, and averages and positions change. Ticking it again brings the scores back.

When the class is approved this term, its subjects cannot change until it is sent back. When it is published, no subject can be taken off it. You can still change its teachers.

**On the web**

1. Under **Classes, subjects and teachers**, press **Subjects and teachers** beside the class.
2. Choose the **Class teacher**.
3. Tick each subject the class takes.
4. Beside each ticked subject, choose its teacher, or leave **No teacher yet**.
5. Press the button that says **Save** and the class, such as **Save JSS 1**.

**On the phone**

1. Under **Classes' subjects and teachers**, tap the class.
2. Tap **Class teacher** and pick a person.
3. Tap each subject the class takes, so that it is ticked.
4. Beside a ticked subject, tap **Pick a teacher**, and choose.
5. If a subject is missing, tap **A new subject**.
6. Tap **Save**.

**In chat**

This cannot be done in chat.

**What happens next:** you see "Class saved". The teachers can open the class under **Results**. Each person newly named gets one notice in the bell, such as "You teach Mathematics in JSS 1". It is for the current session only. In a new session you can start from last session's.

**To undo it:** open the class again, change it, and save.

### Start a new session from last session's

In a new session, no class has subjects or teachers yet. You can bring in what the classes had last session, all at once.

**On the web**

1. Open **Set-up** and go down to **Classes, subjects and teachers**.
2. Beside **Same as last session?**, press the button that says **Start from** and the session, such as **Start from 2025/2026**.
3. Read how many classes it fills, and press **Start from last session**.

**On the phone**

1. In **Results set-up**, find **Same as last session?**
2. Tap the button that says **Start from** and the session.
3. Read how many classes it fills, and tap **Start from last session**.

**In chat**

This cannot be done in chat.

**What happens next:** every class with nothing set yet gets the subjects, teachers and class teacher it had. A class you have set already does not change. Each teacher gets a notice in the bell.

**To undo it:** open a class, change it, and save.

### Change a teacher

**On the web**

1. Press **Subjects and teachers** beside the class.
2. Choose another person beside the subject, or under **Class teacher**. To name nobody, choose **No teacher yet**, or **No one yet** for the class teacher.
3. Save the class.

**On the phone**

1. Tap the class under **Classes' subjects and teachers**.
2. Tap the teacher's name and pick another person.
3. Tap **Save**.

**In chat**

This cannot be done in chat.

**What happens next:** the new teacher can bring in the scores, and the old one can no longer see them, unless they are named for something else in the class. Scores already in stay. Both get a notice in the bell.

**To undo it:** choose the old teacher again.

## Every setting

### A subject's name
- **What it does:** names the subject on sheets, results and report cards.
- **Choices:** up to 60 characters. Two subjects cannot have the same name, even with different capital letters.
- **Starts as:** the school has no subjects at first.
- **When you change it:** it shows at once.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### Short name
- **What it does:** lets a score sheet use the shorter form as a heading, such as "Maths CA1". Report cards show the full name.
- **Choices:** up to 20 characters, or nothing.
- **Starts as:** nothing.
- **When you change it:** sheets uploaded from then on may use it.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### The subjects a class takes
- **What it does:** decides which subjects are on the class's sheet, results and report cards.
- **Choices:** up to 40 subjects for a class.
- **Starts as:** none, in every new session, until you tick them or start from last session's.
- **When you change it:** it works at once, for the current session. Scores of a subject you untick stop counting until you tick it again. It cannot change what an approved or published class counted.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone. On the phone you can also tap a subject and choose its classes under **Taken by**.

### Class teacher
- **What it does:** names who fills in the class's comments, attendance and ratings. They also see the whole class's results.
- **Choices:** one member of your business, or nobody. Not somebody whose role is Gate.
- **Starts as:** nobody, in every new session.
- **When you change it:** it works at once. The new teacher gets a notice in the bell.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

### The teacher of a subject in a class
- **What it does:** names who may bring in that subject's scores for that class, by sheet or by voice.
- **Choices:** one member of your business, or **No teacher yet**. Not somebody whose role is Gate.
- **Starts as:** **No teacher yet**.
- **When you change it:** it works at once. The new teacher gets a notice in the bell.
- **Who can change it:** Owner, Admin, Operator, Exam officer, Head teacher.
- **Where:** web and phone.

## Messages it sends

When you name somebody, they get one notice in the bell for each save, such as "You are JSS 1's class teacher, and teach Mathematics there". You get none when you name yourself. A person whose name you take off gets one too, such as "You no longer teach Mathematics in JSS 1". Families are not told.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Give the subject a name, such as Mathematics." | The name is blank. | Type a name. |
| "The school has a subject called Mathematics already." | The subject is in your list, maybe with other capital letters. | Use the one you have. |
| "A subject needs a name of up to 60 characters, such as Mathematics" | The name is too long. | Make it shorter. |
| "Mathematics is taken by 2 classes: take it off there first, under Classes, subjects and teachers" | A class takes it this session. | Untick it in each class first. |
| "JSS 1's First term results are approved: send them back first, on the class's results page, then change its subjects. Its teachers can change now" | The head has approved the class with these subjects. | Ask the head teacher to send it back, or change only the teachers. |
| "JSS 1's First term results are published with French in them, so it can't be taken off the class this term." | Families have the result with that subject. | Leave it until the next term. To change a score, ask for a correction. |
| There is no **Remove** beside a subject. | A class takes it. | Untick it in each class first. |
| "Add a session first, under Classes and terms" | The school has no session. | Add the session under **Classes and terms**. |
| "A teacher must be a member of the business: add them under Members first" | The person left your business. | Add them again, or choose another. |
| "A class takes up to 40 subjects" | Too many are ticked. | Untick some. |
| The teacher is not in the list. | They are not a member of your business yet, or their role is Gate. | Add them to your business first. |
| A teacher sees no **Results** in the menu. | They are not named for any class or subject. | Name them here, and ask them to load the page again. |
| A teacher reads "only those who set up results, or the class's own teachers, may do this". | They opened a class they are not named for, or a part that is not theirs. | Check whom you named for that class. |

## What it does not do

- It does not copy last session's subjects and teachers by itself. You press **Start from** and the session.
- It does not tell a teacher that their name was taken off.
- A subject in one class cannot have two teachers.
- It does not keep subjects per student. Every student in the class takes all the class's subjects.
- You cannot change a past session's subjects or teachers.

## Questions people ask

**How do I let a teacher upload only their own subject?**
Give them the Teacher role, then name them beside the subject in their class. They see that subject's scores only.

**My teacher cannot see fees, right?**
A person with only the Teacher role sees **Results** for their classes. They do not see fees or money.

**Can the class teacher upload scores?**
Only for a subject they are named for. As class teacher they fill in comments, attendance and ratings.

**We removed French from JSS 2 by mistake. Are the scores gone?**
No. Tick French again for JSS 2 and save. The scores count again.

**The new session has no subjects. Did we lose them?**
No. The school's list of subjects is still there. Press the button that says **Start from** and last session, and each class takes the subjects and teachers it had.

**Can one teacher take many classes?**
Yes. Name them in each class.

## Related

- Results set-up (`schools/results-set-up`): marks, grades, pass mark and ratings.
- Score sheets (`schools/score-sheets`): how a teacher brings the scores in.
- Read scores aloud (`schools/read-scores-aloud`): put scores in by voice.
- Comments and attendance (`schools/comments-and-attendance`): what the class teacher fills in.
- Classes and terms (`schools/classes-and-terms`): add the classes and the session.
- Add staff (`team/add-staff`): bring a teacher into your business.
- What each role may do (`team/what-each-role-may-do`): what Teacher, Exam officer and Head teacher can do.
