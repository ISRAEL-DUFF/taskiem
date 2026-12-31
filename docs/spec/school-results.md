# Schools: results

**Status: for review (3 December 2026); its open questions answered the same day.** Decided with the founder on 3
December 2026. Built so far: **R1** (set-up, subjects, each class's subjects
and teachers, the permissions and roles) **R2** (templates, and score sheets
uploaded with checks and plans), **R3** (results worked out: the class's
students ranked and subjects summed up, one student's term, and the
session at its last term) and **R4** (comments, attendance and ratings
typed for one student or the whole class) and **R5** (checking, approving,
publishing, the head's comments, and corrections decided by a second
person) and **R6** (report cards as PDFs in the school's look, a class's
in one PDF or a zip, and the genuineness check on the public host) and **R7** (families told on publishing, the family page's Results, withholding by clearance and sending once cleared) and **R8** (the third term's session on the class's page, the report card, the results file, the family page and the card check), on
the web. One change from §12 in R2: the
uploaded file itself is not kept, only its record (name, fingerprint, the
subjects and students it carried, what it changed, who and when); the scores
it carried are. Extends [schools.md](schools.md), whose
record (classes, sessions, terms, students, families, enrollments), roles,
family page and clearance it uses as they are.

## Contents

1. [Summary](#1-summary)
2. [Decisions](#2-decisions)
3. [Words used here](#3-words-used-here)
4. [Setting up results](#4-setting-up-results)
5. [Sheets: templates and uploads](#5-sheets-templates-and-uploads)
6. [What Taskiem works out](#6-what-taskiem-works-out)
7. [Comments, attendance and ratings](#7-comments-attendance-and-ratings)
8. [Checking and publishing](#8-checking-and-publishing)
9. [Report cards](#9-report-cards)
10. [Families](#10-families)
11. [Permissions](#11-permissions)
12. [The record](#12-the-record)
13. [The API](#13-the-api)
14. [Screens](#14-screens)
15. [Build plan](#15-build-plan)
16. [Out of scope](#16-out-of-scope)
17. [Questions answered](#17-questions-answered)

## 1. Summary

Schools on Taskiem handle money today (fees, account numbers, matching,
receipts, chasing, clearance) but not results. A school sets up its
assessments, grading scale and subjects once; each term, a class's scores
come in as **sheets** (Excel or CSV): one sheet for the whole class, or one
per subject from each subject teacher. Taskiem checks every cell before
anything is saved, works out totals, grades, averages and positions, takes
the class teacher's comments, attendance and ratings, and the head checks
and publishes. Each student gets a **report card** (a PDF in the school's
name), and the family is told, unless the school withholds results from
families not yet cleared for fees.

## 2. Decisions

Made with the founder on 3 December 2026.

| # | Question | Decision |
| --- | --- | --- |
| 1 | How scores come in | **Uploaded sheets**, per class. **Both** shapes: one sheet with every subject (one person fills it in), or one sheet per subject (each subject teacher uploads theirs; Taskiem puts them together). |
| 2 | File types | **Excel (`.xlsx`) and CSV.** Templates download as `.xlsx`; either is taken back. |
| 3 | What the sheet carries | **Raw scores only.** Taskiem computes totals, grades, averages and positions from the school's own scale. A total or grade column in a sheet is ignored, and said so. |
| 4 | Comments, attendance, ratings | **Both**: optional columns on the class sheet, and editable in Taskiem one student at a time. The head's comment is typed in Taskiem. |
| 5 | Where | **Web and phone**: set-up, uploads, checking, publishing and report cards on both. |
| 6 | Withholding for fees | **The school chooses** (a setting): withhold from students not cleared (today's clearance rule and overrides), or send to everyone. Staff always see every result. |
| 7 | First version | **Full term results**, including third term's cumulative results (the session's average). **Promotion stays manual**, as now. |
| 8 | Tied positions | **The school chooses** (a setting): 1st, 2nd, 2nd, 4th (the default) or 1st, 2nd, 2nd, 3rd. |
| 9 | A missed exam (blank or `ABS`) | **The school chooses** (a setting): left out of the average and marked absent (the default), or counted as zero. The report card shows `ABS` either way. |
| 10 | A student moved class mid-term | **Their scores follow them** to the class they end the term in, for the subjects both classes take; they are ranked there. |
| 11 | Who sees results before publishing | **Results staff and their own teachers**: owners, admins, people with `school.results.manage` or `.approve`, each subject teacher their subject's scores, the class teacher their class. Others with only `school.read` (bursars) see them once published. |
| 12 | Charging | **Part of Schools**: every school with the area gets results, no add-on. |

## 3. Words used here

| Word | Meaning |
| --- | --- |
| **Assessment** | One scored part of a subject's term: CA1, CA2, CA3, Exam. Each has a maximum (its weight). |
| **Subject score** | A student's scores in one subject for a term; its **total** is their sum, out of 100. |
| **Grade** | The letter (and word) the school's scale gives a total: A (Excellent), B (Very good)… |
| **Class result** | A class's results for a term: every student's subject scores, their totals, averages and positions, comments, attendance and ratings. |
| **Sheet** | An uploaded Excel or CSV file of scores: a **class sheet** (every subject) or a **subject sheet** (one subject). |
| **Report card** | One student's result for a term, as a PDF. |
| **Publish** | Lock a class result and make its report cards; families are told (or told to see the bursar). |

## 4. Setting up results

Under **Schools > Results > Set-up** (`school.results.manage`); changed any time
before a term's first upload, after it only for terms to come. While no class
of the current term is approved or published, whoever sets results up may
choose, asked first, to use the new set-up for that term too (not its
assessments, which its scores are in); every result is worked out again and
no family is told. Set-up always says what the term uses.

- **Assessments and their maximums**, in order: by default CA1 10, CA2 10,
  CA3 10, Exam 70. They must add up to 100. A school may use fewer (CA 40,
  Exam 60) or more (four CAs). The last is the exam, said on the page, and a
  new one is added before it. The same for every subject (subject-by-subject
  weights are not in this version: §16).
- **The grading scale**: bands from 0 to 100 with no gaps or overlaps, each
  with a letter and a word. By default the common WAEC-style scale: A 70–100
  Excellent, B 60–69 Very good, C 50–59 Good, D 45–49 Fair, E 40–44 Pass,
  F 0–39 Fail. The **pass mark** (default 40).
- **Subjects per class**: picked from the school's subject list (English
  Language, Mathematics, Basic Science…), each with its subject teacher
  (optional: a staff member, who may then upload that subject's sheet for
  that class). The first class sheet uploaded may add subjects it names that
  the class does not have yet, shown for confirmation. A new session's
  classes may start, all at once, from last session's subjects, teachers and
  class teachers. A class approved in the session's current term keeps its
  subjects until it is sent back; a published one has none taken off (its
  results keep the subjects they were settled with). Each person newly named
  is told once in the bell, for one save.
- **Ratings** (optional): the school's own list of traits (Punctuality,
  Neatness, Politeness, Sports…) rated 1 to 5, with the meaning of each
  number.
- **Positions**: shown or not (some schools do not rank), and how ties are
  shown: 1st, 2nd, 2nd, 4th (the default) or 1st, 2nd, 2nd, 3rd.
- **A missed exam**: left out of the student's average and marked absent
  (the default), or counted as zero.
- **The report card**: the school's logo and name (from its theme), the
  head's name and signature (an image, optional), and what it shows (below).
- **Withholding** (§10): withhold from students not cleared, or send to
  everyone.

## 5. Sheets: templates and uploads

### 5.1 Templates

For a class and term, **Download a template** gives an `.xlsx` with:

- the class, term and session in its first rows, and a hidden sheet that
  names them, so an upload to the wrong class or term is caught;
- one row per student enrolled in the class this term: **admission number**
  and **name**, filled in and locked (cells not to be edited are protected,
  without a password);
- **a class sheet**: for each subject, one column per assessment
  (`Mathematics CA1`, `Mathematics CA2`… `Mathematics Exam`), then the
  optional columns: `Days present`, `Days open` (filled in from the term's
  dates, editable), `Teacher's comment`, and one column per rating, with
  what is already saved of these filled in;
- **a subject sheet** (chosen from a class's subject): admission number,
  name, and one column per assessment of that subject;
- data validation in each score cell (a number from 0 to its maximum), so
  Excel itself warns as teachers type.

A CSV template is the same columns, for schools without Excel.

### 5.2 Uploads

**Upload a sheet** (`school.manage`, or a subject's teacher for their
subject's sheet in their class) takes `.xlsx` or `.csv`. As the student
import does, it is read and checked in full before anything is saved, and
answers a plan to confirm:

- **Matching**: rows by **admission number**, never by name. Columns by their
  heading (`<Subject> <Assessment>`, matched without regard to case or extra
  spaces; common short forms such as `Maths`, `Eng`, `CA 1` are taken and
  shown as understood).
- **Checks**, each said with its row and column:
  - a score that is not a number, is negative, or is over its maximum
    ("Row 12, Mathematics CA2: 14 is over 10");
  - an admission number not in the class this term, or a student of the
    class missing from the sheet;
  - a subject the class does not have (offered to be added, on a class
    sheet), or an assessment the school does not use;
  - the sheet's hidden class and term not the class and term chosen;
  - a total or grade column (ignored, and said so: Taskiem works them out).
- **A blank cell**: a student with no exam score in a subject
  is marked **absent** (`ABS`) in it. By the school's setting the subject
  is then left out of their average (the default) or counted with the exam
  as zero. Any other assessment left blank counts as 0, and the plan says
  how many. A blank day, comment or rating on a class sheet leaves what is
  saved. A cell with `ABS` is the same as a blank one, but for one thing: a subject's
  exam column with nothing in it for anybody is an exam not on the sheet. Nobody
  is absent, an exam score saved before stays, and the subject waits for its exam;
  the plan says so. A sheet with any cell it cannot read saves nothing (the
  statement upload's rule), and lists every problem.
- **The plan**: how many students and subjects, the problems if any, and a
  preview of what Taskiem works out (§6): each student's average and
  position, the subjects' class averages; and, for a class sheet, how many
  days, comments and ratings it adds or replaces. **Confirm** saves it.
- **Again, before publishing**: a new sheet replaces what it covers (a class
  sheet the whole class; a subject sheet that subject), and says what
  changed ("Mathematics: 12 scores changed"). Each upload is kept with who
  sent it and when.
- **After publishing**: an upload makes a **correction request** (§8.3),
  never a change on its own.

**Putting subject sheets together**: a class result is complete when every
subject of the class has every assessment, the exam too, for every student
(a score, or absent). One assessment read aloud (docs/spec/voice.md §29)
leaves the subject waiting, and nobody is shown as having missed an exam
whose scores have not come in; undoing it puts the subject back.
The class's page shows each subject as **in** (with who uploaded it and
when) or **waiting**, so the exam officer knows whom to chase.

## 6. What Taskiem works out

From the raw scores and the school's set-up, always, never from a sheet:

- **Subject total**: the sum of its assessments (out of 100), and its
  **grade** and word from the scale; **pass** or **fail** by the pass mark.
- **Per student**: subjects taken, **total of totals**, **average** (total
  of totals ÷ subjects taken, to one decimal place), **position in class**
  by average (ties share a position; the next is skipped or not, by the
  school's setting), and the number of subjects passed.
- **A student moved class during the term**: the scores they had follow them
  to the class they end the term in, for the subjects both classes take;
  they are ranked there, and the old class's results no longer count them.
- **Per subject in the class**: class average, highest and lowest total,
  and each student's **position in the subject**.
- **Third term** (cumulative): for each subject, the first, second and third
  terms' totals and their **session average** (of the terms the student
  sat); the student's **session average** and **session position**. A
  student who joined mid-session has the terms they sat. An earlier term
  counts for a student only once the class they were in then is approved
  or published; the class says which terms are waiting.
- Numbers are worked out with exact decimals and rounded only for showing;
  the same scores always give the same results, on the web, the phone and
  the PDF.

## 7. Comments, attendance and ratings

- **Class teacher's comment**, **days present** (of days open) and
  **ratings** come from the class sheet's optional columns, or are typed in
  Taskiem for one student at a time (the class's page, a student's row).
- **The head's comment**: typed in Taskiem when checking (§8.2); a school may
  set comment templates by average ("An excellent result. Keep it up.") that
  are filled in and can be changed. One filled from a template is worked out
  again when the class is sent back and approved again; one the head typed
  is kept, and shown for checking.
- **The class teacher** is a staff member per class (set-up), who may type
  these for their class.

## 8. Checking and publishing

### 8.1 States of a class result

**Collecting** (sheets coming in) → **Ready to check** (every subject in) →
**Approved** (the head has checked it) → **Published**. A class result can
go back from Approved to Collecting by anyone with `school.results.approve`, with a reason
(sending back only reopens it for changes; it is approved again before publishing).

### 8.2 Checking

The head (or exam officer) with `school.results.approve` sees the class:
each student's average, position and subjects, the subject summaries, and
what stands out (a subject with most students failing, a student absent from
an exam). They type the head's comments (or accept the templates) and
**Approve**. The person who uploaded a class's sheets may not be its only
approver when the school has a second (the second-person rule, as for
discounts).

### 8.3 Publishing, and corrections after

**Publish** (`school.results.approve`) locks the class result, makes every
report card (§9) and tells families (§10). A class, or every approved class
at once, may be published.

After publishing, a score is changed only by a **correction**: a new sheet or
a single score edited, with a reason, which a second person with
`school.results.approve` approves. On approval the results are worked out
again, the affected report cards made again (the old kept, marked replaced),
and the families whose child's own result changed (a score, a grade, the
average or the place in class; not only a classmate's move in one subject)
are told it was corrected. Before approving, the screen says how many cards
are made and how many families messaged.
Every change is audited.

## 9. Report cards

One PDF per student per term, A4, in the school's name and theme:

- the school's logo, name, address; the student's name, admission number,
  class, term and session; the student's photo if the school has one on
  file;
- a table of subjects: each assessment's score, the total, grade, the
  subject's class average, highest and lowest, and the student's position
  in the subject (positions only when the school shows them);
- in third term, the first, second and third terms' totals and the session
  average per subject;
- the student's total, average, position in class (of how many), subjects
  passed; in third term the session average and position;
- attendance (days present of days open), the ratings, the class teacher's
  and head's comments, the head's name and signature, and the date the next
  term begins (from the next term's dates, when set);
- the grading scale as a key at the foot;
- a short code and a link to check it is genuine (the receipts' way: the
  card's QR opens `/rc/{code}` on the public host, and `/rc` takes a typed
  code; it answers the student, class, term and average, and nothing more).

Report cards can be downloaded one at a time, or a class's in one PDF (one
card a page) or a zip, for printing.

As built in R6:

- A card is made for each student when the class is published, and what
  it shows is kept: the PDF is drawn from that each time it is downloaded,
  so a card never changes after it is made. An approved correction makes
  new cards only for the students whose own result it changed (the
  class's averages beside each subject are not a reason); the card before
  keeps its code, and checking it says it was replaced and when.
- The code is eight letters and digits without 0, O, 1 or I (32^8 codes),
  kept sealed under the student, so erasing the student erases it. What
  the check shows is sealed under a key made from the code itself: the
  database alone can't tell whose card a code is. The check is limited to
  thirty tries at once from one address, then one each six seconds.
  A card made without the key (`code_keyed` false) has its look-up value
  made again from its sealed code, at the start and by the hourly schools
  check (`cards_keyed`); the check itself never takes a code without it.
- The school's name, colour and logo come from its look; the address, the
  head teacher's name and title and a signature (PNG or JPEG, up to 300
  KB) from the set-up's Report cards section. A school with no logo gets
  its initials in its colour. **Preview a card** (set-up, and an approved
  class) draws one with PREVIEW across it and no code.
- Not yet: the student's photo (students have none on file yet). The
  third term's columns came in R8.

As built in R8 (the third term):

- The session is worked out for the whole class from each earlier term's scores as the class's students are now (their scores follow them), so a student's session position is among their class at the last term. It is shown at a session's last term, of two or more: the term the school marks as its session's last (Schools, the term's row: "ends the session"; a past term can be marked too), else the session's third term. Terms are taken in order of their start, then their id.
- A correction approved for an earlier term makes again the last term's published cards whose session figures it changed (with their check), and their families are told as for a correction. Only the class the correction belongs to is worked out again. Publishing an earlier term late makes its students' last-term cards again, with no second message.
- A third term's card has the remark column dropped for the session's columns (each term's total, `*` for a term left out of the subject's session average, and the session average), an Average line under them, and a band with the session average, position and each term's average. The foot says when the next session begins. A sample card at a third term shows a made-up session.
- Whether a correction remakes a card compares the session's figures too, as it does the term's position.
- The family page's result and the results file carry the session average (and position, when positions are shown). The card's check carries the session average only: like the term's, the position is on the card itself.
- At the last term a held result's release says the session's figures come with it. Where positions are off, the class's session list says it is listed by session average with no places given.

## 10. Families

When a class is published:

- **Cleared, or the school sends to everyone**: each family gets a message
  on the channels it has (WhatsApp first, as reminders do) with a link to
  the family page, where a new **Results** part shows each child's report
  card for each published term (view and download). The family page's link
  rules hold (time-limited links, a new one on request).
- **Not cleared, and the school withholds**: the family is told "<Name>'s
  First term result is ready. Please see the bursar to collect it." No
  score, grade or average is sent or shown on the family page; the Results
  part says the same. Once the student is cleared (paid, a plan in good
  standing, or an override), the family is sent the result then, by itself.
- The decision uses today's clearance rule (schools.md §12.1) for the
  published term, computed when it is read; overrides apply.
- **Staff** with `school.read` see every result and report card, cleared or
  not.

As built in R7:

- Each family's notice is kept per student and term (`school_result_notices`): sent, held or released, the channels reached or nobody, and when a correction was told. Publishing tells only students with no notice yet, so publishing again or a second class never repeats a message.
- The family page's card is a copy of the student's card PDF made with it, sealed with a key of its own; that key is kept in the family page link's sealed view (and sealed under the student in the vault), so the public host opens a card only for a link that carries it, of a child of that link's family, that is the current card and not held. A replaced card sends the family back to the page.
- A held student is sent the result when cleared: on a payment's receipt, a plan approved, an override, the withholding turned off, or the hourly chasing check (which counts `results_released`). Each student's release runs in its own savepoint, so a failed message never undoes the payment, nor holds up the others. Results that go because withholding was turned off, or by an override or a plan, never say the fees are cleared: an override's says the school has released the result and any fees still owed are on the page. Turning withholding off is asked first, with the number of families (`held` on the set-up).
- Once a family was told, the notice decides what its page shows: a held result stays held until released, and a sent or released one is never taken back. Today's clearance decides only for a result no family was told of; a student the term's clearance does not list is not held.
- A student whose first card comes from a correction (no result when the class was published) is told as on publishing. A family nobody could reach (no guardian with a phone, or messages over the allowance) is told again by the hourly check once someone can be: up to three tries, a day apart, within a month (`results_retold`). The publish plan's "can't be reached" counts families with no guardian who has a phone, as sending does.
- The Results part's styles are in their own stylesheet, loaded only on a family page that has results, to keep each theme within its size budget.
- An older link's sealed view can't be changed, so when the result it shows was corrected since, or a held one released since, the page says so, shows no figures of it, and offers a new link.
- A correction that reached nobody is kept as not told (`correction_untold`) and tried again as a result is.
- The phone's screens: R9 (§15, "As built in R9").

## 11. Permissions

| Permission | Lets a person | Built-in roles that have it |
| --- | --- | --- |
| `school.results.manage` | Set up results; download templates and upload any sheet; type comments, attendance and ratings; ask for corrections | owner, admin, operator, and the **Exam officer** role template |
| `school.results.approve` | Check, approve, publish; approve corrections; the head's comments | owner (and roles given it: **Head teacher** template) |
| *(by assignment)* | A **subject teacher** uploads their subject's sheet for their class; a **class teacher** types their class's comments, attendance and ratings | a staff member named in set-up; no permission of their own |
| `school.read` | See every **published** result and report card | as today |

**Before publishing**, a class's results are seen only by owners and
admins, people with `school.results.manage` or `.approve`, each subject
teacher (their own subject's scores) and the class teacher (their class).

Teachers who only upload need a Taskiem account in the business (a staff
member), signed in on the web or the phone; they see only their classes and
subjects, never fees or money. **Exam officer** and **Head teacher** role
templates are offered when results are turned on.

## 12. The record

| Record | Holds | Rules |
| --- | --- | --- |
| **Results set-up** | Assessments (name, maximum, order), grading scale (bands), pass mark, ratings, positions shown and how ties are shown, how a missed exam counts, withholding, comment templates | One per school; a term keeps the set-up it was scored with |
| **Subject** | Name, short name | Unique per school |
| **Class subject** | A class's subject in a session, its teacher | Unique per class, subject and session |
| **Sheet upload** | Class, term, subject (or all), the file, who and when, what it changed | Kept; the file itself is not (R2: its record and the scores are) |
| **Score** | Student, class subject, term, assessment, value (or absent) | One per student, subject, term and assessment; changes audited |
| **Student term record** | Student, term: days present, days open, teacher's comment, head's comment, ratings | One per student and term |
| **Class result** | Class, term, state (§8.1), who approved and published, when | One per class and term |
| **Report card** | Student, term, the PDF, its code, made at, replaced by | Kept when replaced |

Totals, grades, averages and positions are **worked out when read** (as
clearance is), never stored, except inside a published report card's PDF.
Data tables get read-only copies (`results`, by student, term and subject)
for templates and the AI builder, as `students` and `term_fees` do.

## 13. The API

Under `/v1/schools/results/` (tag Schools, permissions as §11):

- `GET` / `PUT setup`; `GET` / `POST subjects`; `GET` / `PUT classes/{class}/subjects` (with teachers); `POST setup/this-term` (the set-up as it is now for the current term too); `POST subjects/from-last-session`.
- `GET terms/{term}/classes/{class}` (the class result: state, subjects in or waiting, students with their worked-out results; `?format=csv`).
- `GET terms/{term}/classes/{class}/template?subject=&format=xlsx|csv`.
- `POST terms/{term}/classes/{class}/sheets` (multipart file; `{subject}` for a subject sheet): the plan; with `confirm: <the plan's hash>` to save; 422 `sheet_unreadable` with `problems` (row, column, why).
- `PUT terms/{term}/students/{student}` (comments, attendance, ratings); `PUT terms/{term}/students/{student}/scores` (one subject's scores, before publishing).
- `POST terms/{term}/classes/{class}/approve`, `.../reopen` (`{reason}`), `.../publish`; `POST terms/{term}/publish` (every approved class).
- `POST terms/{term}/corrections` and `POST corrections/{id}` (`{decision, reason}`).
- `GET terms/{term}/classes/{class}/students/{student}/report-card` (PDF; `?card=` an earlier one; only a card made in that class), `GET terms/{term}/classes/{class}/report-cards?format=pdf|zip`, `GET terms/{term}/classes/{class}/report-cards/preview` (an approved class only); `GET` / `PUT cards/setup`, `GET` / `PUT` / `DELETE cards/signature`, `GET cards/sample`.
- `PUT /v1/schools/terms/{id}` takes `ends_session` (the term ends its session, or not).
- On the public host: `GET /rc` and `GET /rc/{code}` (the genuineness check); the family page (`/s/{token}`) shows the results it may see in its Results part, and `GET /s/{token}/card/{id}` downloads a card's family copy.
- `schools@1` gains `results_published` (event) and `class_result` (read) for workflows.

## 14. Screens

Both on the web and the phone, in each one's look (the phone's: calm, as
[mobile-app-look.md](mobile-app-look.md)); drawings for review before
building, as usual.

- **Schools > Results**: the current term's classes as rows, each with its
  state ("Mathematics, English waiting", "Ready to check", "Published 12
  Dec") and the next step; set-up under ⋮.
- **A class's results**: its subjects (in, with who and when; or waiting),
  **Download template** and **Upload a sheet**; the students as rows (name,
  average, position, the grade spread) opening one student; the subject
  summaries; Approve and Publish for the head.
- **An upload's plan**: what was read, the problems by row and column (none
  saved while there are any), the preview; Confirm.
- **One student**: subjects with each score, total and grade; comments,
  attendance, ratings (editable before publishing); the report card.
- **Set-up**: assessments, scale, subjects per class and their teachers,
  ratings, report card, withholding.
- **A teacher's own view**: only their classes and subjects, with Download
  template and Upload a sheet.
- **The family page's Results**, or "see the bursar" when withheld.

## 15. Build plan

| Step | What | Depends on |
| --- | --- | --- |
| R1 | Set-up, subjects, class subjects and teachers; permissions and role templates | — |
| R2 | Templates (`.xlsx`, CSV) and uploads with checks and plans, both sheet shapes | R1 |
| R3 | Worked-out results (§6), the class's page and one student, on the web | R2 |
| R4 | Comments, attendance, ratings (sheet columns and editing) | R3 |
| R5 | Checking, approving, publishing; corrections with a second person | R3 |
| R6 | Report cards (PDF), class downloads, the genuineness check | R5 |
| R7 | Families: messages, the family page's Results, withholding by clearance | R6 |
| R8 | Third term cumulative results on screens and cards | R6 |
| R9 | The phone: every screen above, uploads from Files, Drive or WhatsApp | R3–R8 |

Each step ships with its API tests, web and phone screens drawn and agreed
first, and the docs (`docs/schools.md`, the API reference).

### As built in R9

The phone has every results screen, drawn first and agreed (4 December
2026), in the app's calm look (`mobile/lib/school/results_*.dart`). The
screens read and send what the web's pages do; the one thing added to the
server is each class row's `yours` (the viewer's own subjects still
waiting), for a teacher's tab.

- **Where it lives.** Staff who see the school open **Results** from the
  School tab's Go to (with how many classes are to check). A teacher who
  has no school pages (no `school.read`) gets **Results** as a tab of their
  own: **Waiting for you** holds the classes where a sheet of their own is
  still to come in (`yours`), the rest are their other classes; named for
  no class this term (the server's 403), they see the empty list. A
  subject teacher's class (`view: subjects`) shows their own subject only,
  as the web's: its class average, highest and lowest, each student's
  scores, total, grade and subject position, a subject pick when they teach
  several, and Upload while sheets are open; no class figures, student
  pages or CSV. Once the class is approved or published (when the server
  lets no one upload) their scores still show.
- **The term**: how many classes are published on top, chips (All, To
  check, Collecting, Done), the classes that need a look first, and
  **Publish N approved classes** (naming them); another term and the set-up
  under ⋮ (the set-up's changes for `school.results.manage` only, as the
  server).
- **A class**: while sheets come in, how many are in as the page's figure;
  once ready, approved or published, the web's: the class average, who
  passed every subject or who published, the top, the lowest or the
  session's average, and who missed an exam. A class sent back says so in
  an orange note, with who, when and why. Download template, Upload a
  sheet, Preview a card (an approved class, for anyone who sees the whole
  class, as the server; it has no code and goes to no one); what needs a
  look (corrections to decide, why approving is blocked); what stands out as
  it is checked, as the web's (a subject most failed, each missed exam, a
  student failing most subjects, the class teacher's and the head's
  comments, those left taking the templates); corrections decided, with who
  and why; what publishing will do; the families: told (those reached, of
  all told, as the web's "Families told"), held, sent once cleared and not
  reached, each counted, with **See them** for the list (Clear for
  `school.approve`, clearing for the results' own term; Remind for
  `school.manage` without it; a student's page and Add a phone for those
  with `school.read`); report cards; the session at its last term
  (each student's terms, joined later, their place this term, each
  subject's session average); the students (each with their admission
  number, and a search by name or number past 8), subjects (with Upload;
  from the class sheet; No teacher yet), the records and every upload; one button at the foot (Approve, Publish or
  Upload a sheet); Download results, Send back (an approver, once approved)
  and Ask for a correction under ⋮.
- **A student**: the admission number, class and term, the average on top,
  each subject with Change a score before approving (when the student has
  a subject the server says this person may change), what ABS means for
  the school (left out of the average, or counted as zero), the grading
  scale and pass mark, the session with each subject's terms ("72 (ABS)"
  with an exam missed), comments, attendance and ratings (Edit, with Save
  and next), the head's comment (or the template it will take, as the web
  says it), report cards (Current or Replaced, made on publishing or after
  a correction, position and average, what checking a replaced code says)
  with Share, and what the family was told (as the web's, with when they
  were told of a correction, and Clear by override for a held result, for
  `school.approve`); **Share** on the report card's row once there is a
  current one; Before and Next under ⋮.
- **Records**: one student at a time (Fill in, one by one, or a student's
  row). The days the school opened are the class's: changed on the
  records page for everyone (`PUT …/records {days_open}`); a student's
  sheet types them only while the class has none, as the web.
- **The head's comments**: the whole class as one list of fields, each
  with the class teacher's comment under it, and a search past 8. A blank
  one shows the template for the student's average as a hint and stays
  blank, taking it when the class is approved; typing over it makes it the
  head's own.
- **Corrections**: what each changes (the scores, the total, the grade,
  and the student's move in the class), the records it changes, how many
  more; a sheet refused with no list of problems says why. Reasons take up
  to 500 characters, as the server.
- **Set-up**: assessments, grades and the pass mark, the head's comments by
  average, the rules, subjects, each class's subjects and teachers (a class
  with no teacher in orange), what teachers rate, and the report card's
  head, address, signature and a sample. Each list is checked as the web
  checks it before saving (assessments adding to 100, grades with no gap or
  overlap, at most 10 comments by average, ratings once each), and the
  set-up saves one change at a time (a change made while one saves is
  refused, and says so). A set-up never saved says these are the usual
  settings; the roles the first save adds stay said on the page. When two
  students tie shows only while positions are; the report card says when
  next term begins, or that it has no dates yet. Someone who sets results
  up without `school.read` reads the classes from the term's results. The
  term's page has **Ends the session**.
- **Uploads.** A sheet comes from **Files** (which has Google Drive and
  iCloud in it) or from **WhatsApp**: on Android, Taskiem is in WhatsApp's
  Share menu for `.xlsx` and `.csv` files and opens the sheet ready to
  check, guessing the class and subject from the file's name; on both
  phones, a sheet in a Taskiem chat (one sent to the school's WhatsApp
  number, or by a colleague) has **Upload as a results sheet** in its menu.
  The sheet is checked before anything is saved: the problems with where
  they are, or what saving changes, then **Save** with the plan's hash.
  Android reads a shared file off the main thread, refuses one over 2 MB
  whole (never cut short), names it from its type when its name has no
  extension, and does not open it again when the app is restored. Taskiem
  opens as one copy (`singleTask`), so a share while it is open goes to it,
  not to a second copy inside WhatsApp. A shared file waits until Taskiem
  knows who is signed in; on a personal account it is kept for when they
  switch to their school. The subject is guessed longest name first
  (Further Mathematics before Mathematics).
- Not yet: Taskiem in the iPhone's Share menu (a share extension); until
  then an iPhone saves the sheet to Files, or uses the chat.

## 16. Out of scope

Promotion from results (stays manual: schools.md §4.4); subject-by-subject
assessment weights; scores typed in a grid in Taskiem (sheets only, plus
single-score corrections); CBT and online exams; timetables, lesson notes
and attendance by the day; transcripts across sessions beyond the third
term's cumulative report; parents' sign-in (the family page stays
link-based).

## 17. Questions answered

The review's open questions were answered with the founder on 3 December
2026 (decisions 8 to 12 above): ties and missed exams are the school's
setting, scores follow a student who moves class, unpublished results are
for results staff and the student's own teachers, and results come with
the Schools area at no extra charge. None are open.
