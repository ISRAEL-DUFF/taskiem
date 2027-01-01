# Schools: everything in it

The Schools part of Taskiem: students and their families, classes and terms, fees, payments and receipts, chasing what is owed, exam clearance and the gate, and results and report cards.

## Turning Schools on, and who does what

Turning the Schools part on or off, the pages it adds, and the roles for the people who work in it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Schools (the whole part: its pages, menu and tab) | Screen | Schools in the menu, with the tabs Overview, Results, Settings (owner only), Students, Families, Classes and terms, Account numbers, Payments, Receipts, Debtors, Clearance | School tab | Type "school" | `schools/turning-schools-on.md` | Written | `area:schools` `route:/schools` `phone:school/school_tab#SchoolTab` |
| Turn on Schools ("Schools" on the phone) | Setting | Settings › Schools while it is off; Schools › Settings once it is on | School › School settings (only once Schools is on) | No | `schools/turning-schools-on.md` | Written | `route:/settings/schools` `web:pages/Schools#SchoolsSwitch` `phone:school/school_setup#SchoolSettingsPage` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| Also add a Bursar role (students, families, classes and invoices), to give whoever runs the fees office | Setting | Settings › Schools, when turning it on | No | No | `schools/turning-schools-on.md` | Written | `web:pages/Schools#SchoolsSwitch` `api:PUT /v1/settings/schools` |
| Only an owner changes the Schools settings | Limit | Settings › Schools | School › School settings | No | `schools/turning-schools-on.md` | Written | `web:pages/Schools#SchoolsSwitch` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| The Bursar role (Enterprise & Regulated plan only): students, families, classes and terms, fees and invoices | Setting | Members | No | No | `schools/turning-schools-on.md` | Written | `api/schools.go` |
| The Gate role: the gate screen and nothing else | Setting | Members | The whole app is the gate screen for them | No | `schools/turning-schools-on.md` | Written | `role:gate` `phone:school/school_clearance#GateScreen` |
| The Exam officer role: sets results up and brings in every class's score sheets | Setting | Members, once the results set-up is first saved | No | No | `schools/turning-schools-on.md` | Written | `api/schools_results.go` |
| The Head teacher role: checks, approves and publishes results, and writes the head's comments | Setting | Members, once the results set-up is first saved | No | No | `schools/turning-schools-on.md` | Written | `api/schools_results.go` |
| The Teacher role: uploads for the subjects and classes they teach, and sees no fees or money | Setting | Members, once the results set-up is first saved | Results is their tab | No | `schools/turning-schools-on.md` | Written | `api/schools_results.go` `phone:school/results_pages#ResultsPage` |
| Start a new business as a school: I run a school | Action | Sign up, what you do | Sign up, what you do | No | `schools/turning-schools-on.md` | Written | `web/src/pages/StartSomething.tsx` `mobile/lib/screens/sign_up.dart` `api/start.go` |
| Turning Schools off asks first, names what stops and the workflows that use it, and keeps everything | Limit | Schools › Settings | School › School settings | No | `schools/turning-schools-on.md` | Written | `web:pages/Schools#SchoolsSwitch` `phone:school/school_setup#_SchoolSettingsPageOpen` |

## The school at a glance

What the term has brought in, what is still owed, and what needs someone today.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| School overview: Collected this term, Still owed, Due by today | Screen | Schools › Overview | School tab, the green at the top | No | `schools/overview.md` | Written | `route:/schools/overview` `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` |
| Look at another term's figures (Term) | Setting | Schools › Overview | No | No | `schools/overview.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` |
| Show names on the overview | Setting | Schools › Overview | No: names show if you may see them | No | `schools/overview.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` |
| This week, Outstanding, Matched by itself, Collected for others, Cleared, Last close | Screen | Schools › Overview, the tiles | School tab › This week, Collected for others, This term | No | `schools/overview.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` |
| How parents paid | Screen | Schools › Overview | School tab › How parents paid | No | `schools/overview.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` |
| Owing by how late, and who owes the most | Screen | Schools › Overview › Aging, Top debtors | School tab › Owing, by how late, Owing the most | Type "who owes" | `schools/overview.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` `chat:school.debtors` |
| Needs you: cash waiting for a second person, and reminders said by voice and not sent | Screen | No | School tab › Needs you | No | `schools/overview.md` | Written | `phone:school/school_tab#SchoolTab` `phone:voice/voice_school#VoiceRemindersPage` |
| See today's collections, by how they were paid | Action | No | No | Type "today's collections", or School › Today's collections | `schools/overview.md` | Written | `chat:school.today` |
| The overview before any term has started says "no term is current" | Limit | Schools › Overview | School tab | No | `schools/overview.md` | Written | `api/schools_overview.go` `web:pages/SchoolOverview#SchoolOverviewPage` |

## The daily close

The check Taskiem makes of each day's school money, after midnight, and how to fix what does not add up.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The day's close: what came in, how it was matched and whether it reconciles | Screen | Schools › Overview › The daily close, Open | School tab › This term › The day's close | No | `schools/daily-close.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/close_page#CloseDayPage` `phone:school/close_page#_CloseDayPageOpen` |
| Look back at the closes of earlier days | Action | Schools › Overview › The daily close, the list | No: the last close only | No | `schools/daily-close.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` |
| Close yesterday now | Action | Schools › Overview › The daily close | The day's close, at the foot (until yesterday is closed) | No | `schools/daily-close.md` | Written | `api:POST /v1/schools/close` `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/close_page#CloseDayPage` |
| Fix it: go to the payment, claim or invoice that does not add up | Action | Schools › Overview › The daily close, Fix it | The day's close › To fix | No | `schools/daily-close.md` | Written | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/close_page#_CloseDayPageOpen` |
| A close is taken once a day, after midnight, and looks back at most a year | Limit | Schools › Overview › The daily close | The day's close | No | `schools/daily-close.md` | Written | `engine/schools/close.go` `api:POST /v1/schools/close` |
| Send the proprietor the daily close every morning, and its Time (06:30 to start with) | Setting | Templates › Send the proprietor the daily close every morning | No | No | `schools/daily-close.md` | Written | `templates/library/school-daily-close.json` |
| A close is taken once for a day and never changes | Limit | Schools › Overview › The daily close | The day's close | No | `schools/daily-close.md` | Written | `engine/schools/close.go` |

## Students

Adding students, finding them, and changing their class or status.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The list of students, by class | Screen | Schools › Students | School › Students | Type "how many students are in JSS 2", or School › Students; "show me students in JSS 1" names up to eight | `schools/students.md` | Written | `route:/schools` `web:pages/Schools#StudentList` `phone:school/students_page#StudentsPage` `phone:school/students_page#_StudentsPageOpen` `chat:school.students` |
| How many students are in a class | Action | Schools › Classes and terms | School › Classes, terms and fees | Type "how many students are in JSS 2" | `schools/students.md` | Written | `api/chat_school_said.go` `route:/schools/classes` `phone:school/school_setup#TermsPage` |
| Find a student: search by admission number, or by name for an owner | Action | Schools › Students, Search (by name once Show names is ticked) | Students, the search box | No | `schools/students.md` | Written | `web:pages/Schools#StudentList` `phone:school/students_page#_StudentsPageOpen` |
| Show one class only (Class) | Setting | Schools › Students | Students, the class filter | No | `schools/students.md` | Written | `web:pages/Schools#StudentList` `phone:school/students_page#_StudentsPageOpen` |
| Show Active, Everyone, Withdrawn or Graduated students (Status) | Setting | Schools › Students | Students, the chips | No | `schools/students.md` | Written | `web:pages/Schools#StudentList` `phone:school/students_page#_StudentsPageOpen` |
| Show names | Setting | Schools › Students | No: names show if you may see them | No | `schools/students.md` | Written | `web:pages/Schools#StudentList` |
| Add a student: name, admission number, class, date of birth | Action | Schools › Students › Add a student | Students › Add a student | No | `schools/students.md` | Written | `route:/schools/students/new` `web:pages/Schools#SchoolStudentNew` `phone:school/students_page#AddStudentSheet` `api:POST /v1/schools/students` |
| Their family: a guardian's name, phone, email and relationship, as the student is added | Action | Add a student › Their family | Add a student › Guardian | No | `schools/students.md` | Written | `web:pages/SchoolGuardians#GuardianFields` `phone:school/family_edit#pickRelationship` `phone:school/students_page#AddStudentSheet` `api:POST /v1/schools/students` |
| Pick a guardian from the phones saved on your phone | Action | No | Add a student › Pick a saved phone | No | `schools/students.md` | Written | `phone:school/students_page#AddStudentSheet` |
| A guardian's phone belongs to one family: adding a second child with the same phone is refused, so choose the family of the brother or sister | Limit | Add a student | Add a student | No | `schools/students.md` | Written | `engine/schools/families.go` `api:POST /v1/schools/students` `api:POST /v1/schools/students/import` |
| An admission number is used once, and has at most 40 letters, digits and / _ . - | Limit | Add a student | Add a student | No | `schools/students.md` | Written | `engine/schools/students.go` `api:POST /v1/schools/students` |
| A student's page: their class, family, fees, receipts, reminders, clearance and class history | Screen | Schools › Students, a student | Students, a student | No | `schools/students.md` | Written | `route:/schools/students/:id` `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#StudentPage` `phone:school/students_page#_StudentPageOpen` |
| Show personal details on a student's page | Setting | A student's page | No: they show if you may see them | No | `schools/students.md` | Written | `web:pages/Schools#SchoolStudentPage` |
| Move a student to another class | Action | A student's page › Move to | A student's page › More › Move to another class | No | `schools/students.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api:PATCH /v1/schools/students/{id}` |
| Change a student's status: Active, Withdrawn or Graduated | Action | A student's page › Status | A student's page › More › Change the status | No | `schools/students.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api:PATCH /v1/schools/students/{id}` |
| Class history: the class a student was in, term by term | Screen | A student's page › Class history | A student's page › Class history | No | `schools/students.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| See a student's balance and last payment | Action | A student's page › Fees | A student's page, at the top | Type "balance Ada Obi", or School › A student's balance | `schools/students.md` | Written | `chat:school.balance` `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_StudentPageOpen` |
| Correct a student's name, admission number or date of birth | Action | A student's page › Correct the details | A student's page › More › Correct the details | No | `schools/students.md` | Written | `web:pages/Schools#CorrectStudent` `phone:school/students_page#CorrectStudentSheet` `api:PATCH /v1/schools/students/{id}` |
| A student cannot be deleted | Limit | No | No | No | `schools/students.md` | Written | `api/schools.go` |
| The list shows up to 1,000 students at a time | Limit | Schools › Students | School › Students | No | `schools/students.md` | Written | `engine/schools/students.go` |
| Names and dates of birth are hidden, except from an owner who asks to see them | Limit | Schools › Students | School › Students | No | `schools/students.md` | Written | `api/schools.go` `engine/access/access.go` |
| Add a student to the family of a brother or sister, found by admission number | Action | Add a student › The family of a brother or sister already here | Add a student › A brother or sister is here already | No | `schools/students.md` | Written | `web:pages/SchoolGuardians#SiblingFamily` `phone:school/family_edit#JoinFamilySheet` `api:POST /v1/schools/students` |
| Put a student in another family, or in a first one | Action | A student's page › Family › Change family, Join a brother's or sister's family, Add a guardian | A student's page › More › Change family; Family › Join a brother's or sister's family, Add a guardian | No | `schools/students.md` | Written | `web:pages/SchoolGuardians#StudentFamily` `phone:school/family_edit#JoinFamilySheet` `phone:school/family_edit#GuardianSheet` `api:PATCH /v1/schools/students/{id}` |

## Bringing students in from a file

Adding or updating many students and their guardians at once from a CSV file.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Import students from a CSV file | Action | Schools › Students › Import students | Students › Import students | No | `schools/import-students.md` | Written | `route:/schools/import` `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` `api:POST /v1/schools/students/import` |
| Check the file: who is added, who is updated and how the families are grouped | Action | Import students › Check before saving | Import students › To add, To update, Families | No | `schools/import-students.md` | Written | `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` |
| Save the students in the file | Action | Import students › Save 40 students | Import students › Save 40 students | No | `schools/import-students.md` | Written | `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` `api:POST /v1/schools/students/import` |
| Lines to put right in the file: nothing is saved until every line is good | Limit | Import students, the list of lines | Import students › What to fix | No | `schools/import-students.md` | Written | `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` `engine/schools/importcsv.go` |
| At most 5,000 lines, or 5 MB, in one file | Limit | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` `api:POST /v1/schools/students/import` |
| The columns a students file may have, and the other names they take | Limit | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` |
| Add a brother or sister, or a second guardian, with a file | Action | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` `api:POST /v1/schools/students/import` |
| Correct many students at once, by admission number | Action | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` `api:POST /v1/schools/students/import` |
| An Excel file is not taken, only a CSV with commas | Limit | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` |
| A file never moves a child from one family to another: the line is refused and names both families | Limit | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` |
| At most 6 guardians in one family | Limit | Import students | Import students | No | `schools/import-students.md` | Written | `engine/schools/importcsv.go` |

## Families and guardians

Who pays for which children, and sending a family the link to its own page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The list of families: guardians and their children | Screen | Schools › Families | No: each student's page has their family | No | `schools/families.md` | Written | `route:/schools/families` `web:pages/Schools#SchoolFamilies` |
| Show names and phones | Setting | Schools › Families | No | No | `schools/families.md` | Written | `web:pages/Schools#SchoolFamilies` |
| A student's family: guardians, brothers and sisters | Screen | A student's page › Family | A student's page › Family | No | `schools/families.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| Send a family the link to its page | Action | Schools › Families, or a student's page › Send a link | A student's page › Send the family page link | No | `schools/families.md` | Written | `web:pages/Schools#SchoolFamilies` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/families/{id}/link` |
| Family page links: Days a link works ("Their page link lasts" on the phone, 1 to 30 days) | Setting | Settings › Schools › Family page links | School settings › Families › Their page link lasts | No | `schools/families.md` | Written | `web:pages/SchoolFamily#FamilyLinkDays` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| A new link to the family page | Message | Sent to the guardians on WhatsApp or Telegram, or by SMS | Sent to the guardians on WhatsApp or Telegram, or by SMS | Sent to the guardians on WhatsApp or Telegram | `schools/families.md` | Written | `whatsapp:taskiem_family_link` `api:POST /v1/schools/families/{id}/link` |
| A family has at most 6 guardians, by hand and by file | Limit | Schools › Families | A student's page › Family | No | `schools/families.md` | Written | `engine/schools/families.go` `engine/schools/importcsv.go` |
| Add a guardian to a family | Action | Schools › Families, or a student's page › Add a guardian | A student's page › Family › Add a guardian | No | `schools/families.md` | Written | `web:pages/SchoolGuardians#GuardianSheet` `phone:school/family_edit#GuardianSheet` `api:POST /v1/schools/families` `api:POST /v1/schools/families/{id}/guardians` |
| A link works until its own day, even after a new one is sent, unless it is stopped or a guardian's phone changes | Limit | Families › Send a link | A student's page › Send the family page link | No | `schools/families.md` | Written | `engine/schools/family.go` |
| Too many messages to one phone in an hour: nobody is reached, and the web shows the link to pass on | Limit | Families › Send a link | A student's page › Send the family page link | No | `schools/families.md` | Written | `engine/schools/family.go` `web/src/lib/schoolFamily.ts` |
| Change a guardian's phone, name, email or relationship | Action | Schools › Families, or a student's page › Change | A student's page › Family › Change | No | `schools/families.md` | Written | `web:pages/SchoolGuardians#GuardianSheet` `phone:school/family_edit#GuardianSheet` `api:PUT /v1/schools/families/{id}/guardians/{guardian}` |
| Remove a guardian | Action | Schools › Families, or a student's page › Remove | A student's page › Family › Change › Remove from the family | No | `schools/families.md` | Written | `web/src/pages/SchoolGuardians.tsx` `phone:school/family_edit#GuardianSheet` `api:DELETE /v1/schools/families/{id}/guardians/{guardian}` |
| Stop the links sent to a family | Action | Schools › Families, or a student's page › Stop the links sent | A student's page › Family › Stop the links sent | No | `schools/families.md` | Written | `web/src/pages/SchoolGuardians.tsx` `phone:school/family_edit#stopFamilyLinks` `api:POST /v1/schools/families/{id}/links/stop` |
| Remove a family with no children | Action | Schools › Families › Remove this family | No | No | `schools/families.md` | Written | `web/src/pages/SchoolGuardians.tsx` `api:DELETE /v1/schools/families/{id}` |
| Nobody could be reached: why, and the link to copy | Message | Families › Send a link | A student's page › Send the family page link | No | `schools/families.md` | Written | `phone:school/family_edit#nobodyReached` |

## The family's own page

What a parent sees when they open the link from the school, and what they can do there.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The family page: each child's balance, invoices, account number, receipts and results | Screen | The link the school sends | The link the school sends | The link comes in the school's message; the page opens in the browser | `schools/family-page.md` | Written | `public:family` |
| Pay a child's fees by transfer to their account number, or open the invoice to pay it by transfer or card | Action | The family page › Account number, Pay this invoice by transfer or card | The same page | No | `schools/family-page.md` | Written | `public:family` |
| Tell the school I have paid some other way | Action | The family page › I have paid some other way | The same page | No | `schools/family-page.md` | Written | `public:family` |
| Ask for a payment plan: up to six instalments with dates, and a message | Action | The family page › Ask for a payment plan | The same page | No | `schools/family-page.md` | Written | `public:family` |
| See a child's result and open the report card | Action | The family page › Results | The same page | No | `schools/family-page.md` | Written | `public:family` |
| A held result: ready, but see the bursar until the fees are cleared | Message | The family page › Results | The same page | No | `schools/family-page.md` | Written | `public:family` |
| This link has expired: Send me a new link | Action | The page an old link opens | The same page | The new link comes on WhatsApp, Telegram or SMS | `schools/family-page.md` | Written | `public:familyexpired` `whatsapp:taskiem_family_link` |
| A payment told to the school is dated within the last year, with a reference of at most 80 characters and a note of at most 500; at most 5 in an hour and 20 in a day for a family | Limit | The family page | The same page | No | `schools/family-page.md` | Written | `engine/schools/claims.go` `public:family` |
| One payment plan request at a time for a child, and at most 3 in an hour for a family | Limit | The family page | The same page | No | `schools/family-page.md` | Written | `engine/schools/claims.go` `public:family` |
| Ask a question about what is owed, when fees are due, or if a result is out (typed, or Ask by voice where it is on) | Action | The family page › Ask a question | The same page | No | `schools/family-page.md` | Written | `engine/publicweb/familyvoice.go` `engine/schools/familyask.go` |
| At most 20 questions a day on one link; a spoken one is one minute at most | Limit | The family page | The same page | No | `schools/family-page.md` | Written | `engine/publicweb/familyvoice.go` |
| Results and receipts to open are as they were when the link was sent: a newer link shows newer ones | Limit | The family page | The same page | No | `schools/family-page.md` | Written | `engine/schools/family.go` |
| Send me a new link: at most 3 in an hour and 10 in a day for a family, to the number on file only | Limit | The page an old link opens | The same page | No | `schools/family-page.md` | Written | `engine/db/migrations/00216_school_family_page.sql` |
| Family credit: money paid that no invoice counts yet | Screen | The family page | The same page | No | `schools/family-page.md` | Written | `engine/publicweb/family.go` |

## Classes, sessions and terms

Setting up the school's classes, its sessions and its terms, and starting a term.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Classes and terms ("Classes, terms and fees" on the phone) | Screen | Schools › Classes and terms | School › Classes, terms and fees | No | `schools/classes-and-terms.md` | Written | `route:/schools/classes` `phone:school/school_setup#TermsPage` `phone:school/school_setup#_TermsPageOpen` |
| Add a class: Name, Arm (optional), and its Order (the order classes go up in) | Action | Classes and terms › Classes | Classes, terms and fees › Add › A class | No | `schools/classes-and-terms.md` | Written | `web:pages/Schools#AddClass` `phone:school/school_setup#_AddSheet` `api:POST /v1/schools/classes` |
| Add a session, such as 2026/2027 | Action | Classes and terms › Session | Classes, terms and fees › Add › A session | No | `schools/classes-and-terms.md` | Written | `web:pages/Schools#AddSession` `phone:school/school_setup#_AddSheet` `api:POST /v1/schools/sessions` |
| Add a term: its name, when it Starts and Ends, and Fees due | Action | Classes and terms, under the session | Classes, terms and fees › Add › A term | No | `schools/classes-and-terms.md` | Written | `web/src/pages/Schools.tsx` `web:pages/Schools#TermFields` `phone:school/school_setup#_AddSheet` `api:POST /v1/schools/sessions/{id}/terms` |
| Start a term: every active student is enrolled in their class | Action | Classes and terms › Start… › Start now | Classes, terms and fees › Start term | No | `schools/classes-and-terms.md` | Written | `route:/schools/classes` `phone:school/school_setup#_TermsPageOpen` `api:POST /v1/schools/terms/{id}/start` |
| Change a term's name, dates or the day fees are due | Action | Classes and terms, the term › Change dates | Classes, terms and fees, a term › Change | No | `schools/classes-and-terms.md` | Written | `web:pages/Schools#TermSheet` `phone:school/school_setup#_TermPage` `phone:school/school_setup#_AddSheet` `api:PUT /v1/schools/terms/{id}` |
| Ends the session: this term is the session's last | Setting | Classes and terms, the button on the term | Classes, terms and fees, a term › Ends the session | No | `schools/classes-and-terms.md` | Written | `route:/schools/classes` `phone:school/school_setup#_EndsSession` `api:PUT /v1/schools/terms/{id}` |
| A term's own page | Screen | No: its links are on Classes and terms | Classes, terms and fees, a term | No | `schools/classes-and-terms.md` | Written | `phone:school/school_setup#_TermPage` |
| A past term can be read but not changed | Limit | Classes and terms | Classes, terms and fees | No | `schools/classes-and-terms.md` | Written | `engine/schools/terms.go` `api:PUT /v1/schools/terms/{id}` |
| Fees are due by the end of the term | Limit | Classes and terms › Add a term | Classes, terms and fees › A term | No | `schools/classes-and-terms.md` | Written | `engine/schools/terms.go` `api:POST /v1/schools/sessions/{id}/terms` |
| A class's name has at most 60 characters and its arm at most 20 (40 and 10 on the phone) | Limit | Classes and terms › Add a class | Classes, terms and fees › A class | No | `schools/classes-and-terms.md` | Written | `engine/schools/classes.go` `phone:school/school_setup#_AddSheet` |
| Rename a class, change its order, or remove one no student was ever in | Action | Classes and terms, the class › Change, Remove | Classes, terms and fees › Classes › Change | No | `schools/classes-and-terms.md` | Written | `web:pages/Schools#ClassRow` `phone:school/school_setup#_AddSheet` `api:PUT /v1/schools/classes/{id}` `api:DELETE /v1/schools/classes/{id}` |
| Remove a term that has not started | Action | Classes and terms › Remove | Classes, terms and fees, the term › Change › Remove the term | No | `schools/classes-and-terms.md` | Written | `api:DELETE /v1/schools/terms/{id}` |
| Starting a term cannot be undone, and an earlier term can never start after a later one; a term that would be skipped is named first | Limit | Classes and terms › Start… | Classes, terms and fees › Start | No | `schools/classes-and-terms.md` | Written | `engine/schools/terms.go` `api:POST /v1/schools/terms/{id}/start` |
| A class's order: arms of one class share a number | Setting | Classes and terms › Add a class | Classes, terms and fees › A class › Order in the list | No | `schools/classes-and-terms.md` | Written | `web:pages/Schools#AddClass` `phone:school/school_setup#_AddSheet` |

## Moving students up at the end of the session

Promoting every class once the session ends, and the students who do otherwise.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Promotion at the end of a session | Screen | Classes and terms › Promotion at the end of the session | Classes, terms and fees › Promotion at the end | No | `schools/promotion.md` | Written | `route:/schools/sessions/:id/promotion` `web:pages/Schools#SchoolPromotionPage` `phone:school/school_setup#PromotionPage` `phone:school/school_setup#_PromotionPageOpen` |
| What happens to each student: Move up, Repeat the class, Leaving the school or Graduate | Setting | Promotion › At the end of the session | Promotion › Exceptions (Move up, Repeat, Leave, Graduate) | No | `schools/promotion.md` | Written | `web:pages/Schools#SchoolPromotionPage` `phone:school/school_setup#_PromotionPageOpen` |
| Promote the session's students | Action | Promotion › Promote… | Promotion, at the foot | No | `schools/promotion.md` | Written | `api:POST /v1/schools/sessions/{id}/promotion` `web:pages/Schools#SchoolPromotionPage` `phone:school/school_setup#_PromotionPageOpen` |
| A session is promoted once, once its last term has started and before the next session's first term starts, and it can't be undone | Limit | Promotion | Promotion | No | `schools/promotion.md` | Written | `engine/schools/promotion.go` `api:POST /v1/schools/sessions/{id}/promotion` |
| Which class is next: the next order up, the same arm if there is one, else its first arm | Limit | Promotion › Classes | Promotion | No | `schools/promotion.md` | Written | `engine/schools/promotion.go` |
| Correct one child after promotion | Action | A student's page › Move to, Status | A student's page › More | No | `schools/promotion.md` | Written | `api:PATCH /v1/schools/students/{id}` |
| See who moved: each student, the class before and what happened | Screen | Classes and terms › See who moved | Classes, terms and fees › Promoted | No | `schools/promotion.md` | Written | `route:/schools/sessions/:id/promotion` `phone:school/school_setup#PromotionPage` |
| Show names on Promotion | Setting | Promotion › Show names | No: names show if you may see them | No | `schools/promotion.md` | Written | `web/src/pages/Schools.tsx` `api/schools.go` |

## Setting the term's fees

What each class pays in a term, item by item.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A term's fees, class by class | Screen | Classes and terms › Fees | Classes, terms and fees › Fees | No | `schools/term-fees.md` | Written | `route:/schools/terms/:id/fees` `web:pages/SchoolFees#SchoolTermFees` `phone:school/school_setup#ClassFeesPage` `phone:school/school_setup#_ClassFeesPageOpen` |
| Add, change or remove a fee item: Item and Amount | Action | Fees › Add an item, Remove | Fees › Add an item, or tap one; Remove this item | No | `schools/term-fees.md` | Written | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ItemSheet` |
| Kind: Required or Optional ("Who pays it: Every student or Optional" on the phone) | Setting | Fees, the item's row | Fees, the item | No | `schools/term-fees.md` | Written | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ItemSheet` |
| Collected for: money the school passes on, such as WAEC | Setting | Fees, the item's row | Fees, the item | No | `schools/term-fees.md` | Written | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ItemSheet` |
| Save a class's fees (invoices still in draft change with them, sent ones do not) | Action | Fees › Save | Fees, at the foot | No | `schools/term-fees.md` | Written | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ClassFeesPageOpen` `api:PUT /v1/schools/terms/{id}/fees/{class}` |
| Copy the fees of last term, or of another class (it replaces the list and saves at once) | Action | Fees › Copy from | Fees › Start from other fees | No | `schools/term-fees.md` | Written | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ClassFeesPageOpen` `api:POST /v1/schools/terms/{id}/fees/{class}/copy` |
| At most 40 fee items for a class, each name at most 80 characters, and who it is collected for at most 60 | Limit | Fees | Fees | No | `schools/term-fees.md` | Written | `engine/schools/fees.go` `web:pages/SchoolFees#FeesEditor` |
| What every student of the class pays, the part collected for others and the optional items, added up as you type | Screen | Fees, under the list | Fees, "Every student pays" | No | `schools/term-fees.md` | Written | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ClassFeesPageOpen` |
| Fees may be set for a term that has not started; a past term's fees cannot be changed | Limit | Fees | Fees | No | `schools/term-fees.md` | Written | `engine/schools/fees.go` `api:PUT /v1/schools/terms/{id}/fees/{class}` |
| A fee item made optional has no student ticked for it; a renamed one keeps its students | Limit | Fees | Fees | No | `schools/term-fees.md` | Written | `engine/schools/fees.go` |
| An amount from ₦1 to ₦1,000,000,000, and no name twice in a class | Limit | Fees | Fees | No | `schools/term-fees.md` | Written | `engine/schools/fees.go` `web:pages/SchoolFees#FeesEditor` |

## Invoicing the term

Making every student's invoice for the term, checking them and sending them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A term's invoices | Screen | Classes and terms › Invoices | Classes, terms and fees › Invoices | No | `schools/invoice-the-term.md` | Written | `route:/schools/terms/:id/invoices` `web:pages/SchoolFees#SchoolTermInvoices` `phone:school/school_setup#TermInvoicesPage` |
| Show one status only: Draft, Sent, Part-paid, Overdue, Paid (and Void on the web) | Setting | Invoices › Status | Invoices, the chips | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#SchoolTermInvoices` `phone:school/school_setup#TermInvoicesPage` |
| Show one class's invoices | Setting | Invoices › Class | No | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#SchoolTermInvoices` |
| Check what invoicing the term will do: how many, how much, and who is left out and why | Action | Invoices › Check what invoicing the term will do | Invoice the term › Not in this | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` |
| Keep the invoices as drafts, or send them now by SMS and email | Setting | Invoices, the plan (drafts unless changed) | Invoice the term › Then: Send now or Keep as drafts (Send now unless changed) | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` |
| Invoice the term | Action | Invoices › Invoice N as drafts, or Invoice and send N | Classes, terms and fees, a term › Invoice the term | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` `api:POST /v1/schools/terms/{id}/invoice` |
| Send the drafts of a term's invoices, all at once | Action | Invoices › Send the drafts | Invoice the term › Send the drafts, once nobody is left to invoice | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#InvoiceTheTerm` `api:POST /v1/schools/terms/{id}/invoice` |
| The term's invoice to the family | Message | To the first guardian: SMS, and email if there is one | To the first guardian: SMS, and email if there is one | To the first guardian, on WhatsApp or Telegram, if they asked for updates there | `schools/invoice-the-term.md` | Written | `api:POST /v1/schools/terms/{id}/invoice` `engine/schools/invoiceterm.go` |
| Only the current term is invoiced, and each student once | Limit | Invoices | Invoice the term | No | `schools/invoice-the-term.md` | Written | `engine/schools/invoiceterm.go` `api:POST /v1/schools/terms/{id}/invoice` |
| A student with no guardian to send to, no fees, nothing to pay, or a discount at or above the school's limit, is left out | Limit | Invoices, the plan | Invoice the term › Not in this | No | `schools/invoice-the-term.md` | Written | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` |
| An invoice whose discount is at or above the school's limit waits for a second person, who is asked when the others are invoiced | Limit | Invoices, the plan | Invoice the term › Not in this | No | `schools/invoice-the-term.md` | Written | `engine/schools/invoiceterm.go` `engine/schools/cash.go` |
| Sending now sends only the invoices just made: the term's other drafts stay drafts | Limit | Invoices | Invoice the term | No | `schools/invoice-the-term.md` | Written | `engine/schools/invoiceterm.go` |
| A student whose discount waits, or whose term invoice was voided, is left out unless ticked | Limit | Invoices, the plan | Invoice the term | No | `schools/invoice-the-term.md` | Written | `engine/schools/invoiceterm.go` |

## Optional items and discounts

What one student pays differently: extra items they take, and discounts that stand every term.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A student's fees this term: each line, the total and the invoice | Screen | A student's page › Fees | A student's page, the fees | No | `schools/discounts-and-options.md` | Written | `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_StudentPageOpen` |
| Optional items this term: which ones the student takes (chosen again each term) | Setting | A student's page › Fees › Optional items this term | A student's page › Optional items | No | `schools/discounts-and-options.md` | Written | `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_OptionsSheet` `api:PUT /v1/schools/students/{id}/options` |
| Give a discount: Sibling, Staff child, Scholarship, Hardship or Other | Action | A student's page › Fees › Standing discounts | A student's page › Discounts › Give a discount | No | `schools/discounts-and-options.md` | Written | `web:pages/SchoolFees#AddDiscount` `phone:school/students_page#_DiscountsSheet` `api:POST /v1/schools/students/{id}/discounts` |
| A discount as a percent of the school's own fees, or an amount in naira | Setting | Give the discount › As | Give a discount | No | `schools/discounts-and-options.md` | Written | `web:pages/SchoolFees#AddDiscount` `phone:school/students_page#_DiscountsSheet` |
| The reason for a discount, at most 200 characters; the family reads it | Limit | Give the discount › Reason | Give a discount › Reason | No | `schools/discounts-and-options.md` | Written | `web:pages/SchoolFees#AddDiscount` `phone:school/students_page#_DiscountsSheet` `engine/schools/fees.go` |
| End a discount (asked first, and not brought back) | Action | A student's page › Fees › End | A student's page › Discounts › End | No | `schools/discounts-and-options.md` | Written | `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_DiscountsSheet` `api:DELETE /v1/schools/students/{id}/discounts/{discount}` |
| A discount is a whole percent from 1 to 100, or at least ₦1; it comes off the school's own fees only, never off money collected for others, and never below nothing | Limit | Give the discount | Give a discount | No | `schools/discounts-and-options.md` | Written | `engine/schools/fees.go` `web:pages/SchoolFees#AddDiscount` |
| A discount or an optional item never changes an invoice that was already sent | Limit | A student's page › Fees | A student's page | No | `schools/discounts-and-options.md` | Written | `engine/schools/fees.go` `web:pages/SchoolFees#StudentFeesPanel` |

## When a second person must approve

Cash and discounts over the school's amount wait for someone else to approve them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cash threshold: a second person at or above an amount, or none needed ("Cash at or above" on the phone; 0 means every posting waits) | Setting | Schools › Settings › Cash threshold | School settings › A second person › Cash at or above | No | `schools/second-person.md` | Written | `web:pages/Schools#CashThreshold` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| Discount threshold: the amount from which a discount waits ("Discounts at or above" on the phone; 0 means none waits) | Setting | Schools › Settings › Discount threshold | School settings › A second person › Discounts at or above | No | `schools/second-person.md` | Written | `web:pages/Schools#DiscountThreshold` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| Cash and discounts waiting for a second person | Screen | Approvals › School postings and discounts; and the Taskiem chat, as a card | School › Payments and cash › Waiting; and the Taskiem chat, as a card | Type "approvals" on WhatsApp or Telegram | `schools/second-person.md` | Written | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#PaymentsPage` `api/whatsapp_school_approvals.go` |
| Approve a waiting payment or discount | Action | Approvals › Approve | Payments and cash, the row › Approve | Tap Approve on the request, on WhatsApp or Telegram | `schools/second-person.md` | Written | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#SchoolApproveSheet` `api:POST /v1/schools/approvals/{id}` |
| Decline a waiting payment or discount, saying why | Action | Approvals › Decline | Payments and cash, the row › Decline | Tap Reject on the request, on WhatsApp or Telegram (it asks no reason) | `schools/second-person.md` | Written | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#SchoolApproveSheet` `api:POST /v1/schools/approvals/{id}` |
| A payment or discount is waiting for you | Message | The Taskiem chat, as a card | The Taskiem chat, as a card | WhatsApp or Telegram, with Approve and Reject | `schools/second-person.md` | Written | `api/whatsapp_school_approvals.go` |
| Your payment or discount was approved, or declined and why | Message | The bell | No | No | `schools/second-person.md` | Written | `bell:engine/schools/cash#tellRequester` |
| The person who asked can't decide their own request, and it is decided once | Limit | Approvals | Payments and cash | WhatsApp or Telegram | `schools/second-person.md` | Written | `engine/schools/cash.go` `api:POST /v1/schools/approvals/{id}` |
| Follow what you asked for: waiting, posted or declined | Action | Schools › Payments › Postings, under Show | Payments and cash › Waiting, Posted or Declined | No | `schools/second-person.md` | Written | `web/src/pages/SchoolPayments.tsx` `phone:school/school_money#PaymentsPage` |
| Only an owner, or a role that may approve for the school, answers a request | Limit | Approvals | Payments and cash | No | `schools/second-person.md` | Written | `engine/access/access.go` `api/schools_cash.go` |

## Students' account numbers

Giving every student their own account number, so transfers are matched by themselves.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Issuing connection: the service that gives students their account numbers | Setting | Schools › Settings › Students' account numbers | No: School settings › Issued by only shows it | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#IssuingSettings` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| Wallet the numbers pay into | Setting | Schools › Settings › Students' account numbers | No | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#IssuingSettings` `api:PUT /v1/settings/schools` |
| Create the school's wallet on the school's own iswallet account: what it holds, the business email and the director's BVN | Action | Schools › Settings › Create the school's wallet | No: done on the web | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#CreateWallet` `api:POST /v1/settings/schools/wallet` |
| When a student's account takes more than their own fees, count the rest towards their brothers' and sisters' fees, oldest first ("Siblings share credit" on the phone) | Setting | Schools › Settings › Students' account numbers | School settings › Families › Siblings share credit | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#IssuingSettings` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| What each service can do, needs and charges | Screen | Schools › Settings › What each can do | No | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#IssuingSettings` |
| Issue account numbers to every student who has none | Action | Schools › Account numbers › Check who gets one, then Issue | School settings › Issued by › Issue account numbers | No | `schools/account-numbers.md` | Written | `route:/schools/accounts` `phone:school/school_setup#AccountNumbersPage` `phone:school/school_setup#_AccountNumbersPageOpen` `api:POST /v1/schools/accounts/issue` |
| Who cannot have one yet and why, who is waiting on the bank, and who failed | Screen | Schools › Account numbers › Cannot be issued yet, Waiting, Not issued | Account numbers › To issue now, Waiting on the bank, Cannot yet | No | `schools/account-numbers.md` | Written | `route:/schools/accounts` `phone:school/school_setup#_AccountNumbersPageOpen` |
| Issue one student's account number, or try again | Action | A student's page › Account number › Issue the account number, or Try again; a new one after the service changed | A student's page › Issue, or Try again; a new one after the service changed | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/students/{id}/account` |
| A parent's BVN or NIN, which Flutterwave needs for an account number | Setting | A student's page › Account number | A student's page, Issue an account number | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#ParentIDSheet` `api:POST /v1/schools/students/{id}/account` |
| Copy a student's account number | Action | A student's page › Copy | A student's page › Copy, beside Their account number | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` |
| Show the account's name | Setting | A student's page › Account number | No: the name shows if you may see it | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#StudentAccountPanel` |
| Send the account number to the family | Action | A student's page › Send the account number to the family | A student's page › Send to the family | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/students/{id}/account/send` |
| A child's account number, bank and the name on it | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/account-numbers.md` | Written | `whatsapp:taskiem_account_number` `api:POST /v1/schools/students/{id}/account/send` |
| At most 500 account numbers in one batch, one batch at a time | Limit | Schools › Account numbers | Account numbers | No | `schools/account-numbers.md` | Written | `engine/schools/accounts.go` `api:POST /v1/schools/accounts/issue` |
| Paystack gives one account per email, so each child needs a guardian's email no brother or sister uses | Limit | Account numbers › Cannot be issued yet | Account numbers › Cannot yet | No | `schools/account-numbers.md` | Written | `engine/schools/accounts.go` |
| A number whose answer from the payment service was lost: I checked: issue it again | Action | A student's page › Account number › Check with the rail | A student's page › Check with the bank | No | `schools/account-numbers.md` | Written | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` `engine/schools/accounts.go` |
| The name on an account has at most 31 characters: the school's name is shortened first | Limit | A student's page › Account number | A student's page, under the number | No | `schools/account-numbers.md` | Written | `engine/invoicing/naming.go` |
| Opening a Taskiem wallet while Schools is on chooses it to make the students' numbers | Setting | Settings › Payments | Wallet › Open a wallet | No | `schools/account-numbers.md` | Written | `api/receive_money.go` |
| Change or add a guardian's email, which some services need | Action | Schools › Families, or a student's page › Family › Change | A student's page › Family › Change | No | `schools/account-numbers.md` | Written | `engine/schools/importcsv.go` |

## Payments at the desk

Recording cash, transfers and POS taken at the school, and seeing what was posted.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payments posted at the desk ("Payments and cash" on the phone) | Screen | Schools › Payments | School › Payments and cash | School › Record a payment (opens the page) | `schools/payments.md` | Written | `route:/schools/payments` `web:pages/SchoolPayments#SchoolPaymentsPage` `phone:school/school_money#PaymentsPage` `chat:school.pay` |
| Record a payment for a student: Student, Amount, How it was paid | Action | Schools › Payments › Post a payment | A student's page › Record cash | Type "Ada Obi paid 120k cash for school fees" | `schools/payments.md` | Written | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` `api:POST /v1/schools/payments` `chat:school.pay` |
| How it was paid: Cash, Transfer, POS or Other | Setting | Post a payment | Record a payment | It is in the words, or it asks | `schools/payments.md` | Written | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` |
| Date paid (any day up to today on the web; Today or Yesterday on the phone) | Setting | Post a payment › Date paid | Record a payment › Paid | No: always today | `schools/payments.md` | Written | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` |
| A note on a payment, at most 200 characters | Limit | Post a payment › Note | Record a payment › Note | No: it says who paid when a parent is named | `schools/payments.md` | Written | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` `engine/schools/cash.go` |
| Show All, Waiting, Posted or Declined payments | Setting | Schools › Payments › Show | Payments and cash, the chips | No | `schools/payments.md` | Written | `web:pages/SchoolPayments#SchoolPaymentsPage` `phone:school/school_money#PaymentsPage` |
| One payment as it stands: posted, declined, or who it waits for | Screen | Schools › Payments › Postings, its row | School › Payments and cash, the payment | No | `schools/payments.md` | Written | `phone:school/school_money#SchoolPaymentSheet` |
| Approve or decline a payment that waits, from School | Action | Approvals › School postings and discounts | School › Payments and cash › Waiting, the payment | Type "approvals", then Approve or Reject | `schools/payments.md` | Written | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#SchoolApproveSheet` `api:POST /v1/schools/approvals/{id}` |
| Undo a payment recorded by mistake (its receipt is voided and the family told; the money goes to To match, or is taken out if it never came in) | Action | The student's invoice › Payments › Undo; then the money › Added by mistake? Take it out | The student's invoice › Payments › Undo | No | `schools/payments.md` | Written | `web/src/pages/Invoices.tsx` `engine/schools/receipts.go` `engine/moneylog/undo.go` |
| A school payment you recorded was approved or declined | Message | A notification | A notification | No | `schools/payments.md` | Written | `engine/schools/cash.go` |
| Families are not being sent receipts, with the way to turn it on | Message | Schools › Payments, at the top | Payments and cash, at the top | No | `schools/payments.md` | Written | `web:pages/SchoolPayments#SchoolPaymentsPage` `phone:school/school_money#PaymentsPage` |

## Receipts

The numbered receipt made for every payment, and checking that one is genuine.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Find a receipt by its number, its last figures or the student's admission number, or see the latest | Screen | Schools › Receipts | School › Receipts | No | `schools/receipts.md` | Written | `route:/schools/receipts` `phone:school/school_money#ReceiptsPage` |
| Open or share a receipt as a PDF | Action | Receipts › Open PDF | Receipts, tap the receipt, Open its PDF: the phone's share menu opens | No | `schools/receipts.md` | Written | `route:/schools/receipts` `phone:school/school_money#ReceiptsPage` |
| A student's receipts | Screen | A student's page › Receipts | A student's page › Receipts, at the top | No | `schools/receipts.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| A receipt that was voided, and why | Screen | Receipts | Receipts | No | `schools/receipts.md` | Written | `route:/schools/receipts` `phone:school/school_money#ReceiptsPage` |
| A receipt to the family for each payment, once an owner has published the ready-made workflow "Send the family a receipt for every school fees payment" | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/receipts.md` | Written | `engine/schools/receipts.go` `whatsapp:taskiem_receipt` |
| Turn on receipts to every family (a ready-made workflow) | Action | Templates › Send the family a receipt for every school fees payment › Create draft, then Publish | No | To turn it off, type "stop School fees receipt" | `schools/receipts.md` | Written | `templates/library/school-receipt.json` `api:POST /v1/templates/{id}/instantiate` |
| Check a school receipt by its QR code or link: Valid or Voided, the school, the amount and the day | Screen | The receipt's check page, no sign-in | The same page | No | `schools/receipts.md` | Written | `engine/publicweb/receipt.go` |
| One phone number gets at most 5 messages in an hour: a later receipt is tried again in the next hours | Limit | Said when a receipt is sent again | Said when a receipt is sent again | No | `schools/receipts.md` | Written | `engine/sender/sender.go` `engine/schools/family.go` |
| Send a receipt to the family again | Action | Receipts, or a student's page › Send the receipt again | Receipts, tap the receipt › Send the receipt again | No | `schools/receipts.md` | Written | `web:pages/SchoolReceipts#SendAgain` `phone:school/school_money#ReceiptsPage` `phone:school/school_money#_ReceiptsPageOpen` `api:POST /v1/schools/receipts/{id}/send` |
| A receipt a family was sent no longer counts: why, and what is left to pay | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/receipts.md` | Written | `engine/schools/receipts.go` |

## Who owes, and reminding them

The families who still owe, by how late they are, and sending them a reminder.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who owes, by how late ("Debtors" on the web, "Debtors and reminders" on the phone) | Screen | Schools › Debtors | School › Debtors and reminders | Type "who owes in JSS 2", or School › Who owes, by how late | `schools/debtors-and-reminders.md` | Written | `route:/schools/debtors` `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#DebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` `chat:school.debtors` |
| Show one age only: not yet due, 0 to 7, 7 to 14, 14 to 30 or over 30 days | Setting | Debtors, the figures at the top | Debtors, the columns | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Show one class's debtors | Setting | Debtors › Class | Debtors, the class filter | Type "who owes in JSS 2" | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Show everyone, or those with a promise, a promise missed or part paid, a plan, a plan behind, or neither | Setting | Debtors › Show | Debtors, the chips | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Show names of debtors | Setting | Debtors › Show names | No: names show if you may see them | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` |
| Download the debtors as a spreadsheet | Action | Debtors › Download CSV | Debtors › Share as a spreadsheet | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Choose who to remind | Action | Debtors, tick them, or Select the first | Debtors, tick them | Name them: a family, a student or a class | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#DebtorRow` `phone:school/school_chasing#_DebtorsPageOpen` |
| Send a fee reminder: 1 gentle, 2 firmer or 3 final | Action | Debtors › Send reminder | Debtors › Send, or a student's page › Remind | Type "remind the Okafors" or "remind JSS 2A", then yes; or School › Remind about fees | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#RemindSheet` `api:POST /v1/schools/reminders` `chat:school.remind` |
| Remind families by voice, and send later what was not sent | Action | Say it, then Voice › Questions | School tab › Needs you › Reminders not sent | Say "remind parents that owe fees" | `schools/debtors-and-reminders.md` | Written | `phone:voice/voice_school#VoiceRemindersPage` `api/chat_school_said.go` |
| A fee reminder: the balance, when it was due and the account number | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/debtors-and-reminders.md` | Written | `whatsapp:taskiem_fee_reminder` `api:POST /v1/schools/reminders` |
| At most 50 students in one send | Limit | Debtors | Debtors | Yes, when a whole class is reminded | `schools/debtors-and-reminders.md` | Written | `engine/schools/chasing.go` `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| A child is in the same reminder once a day, and in none while a promise is open or a plan is kept | Limit | Debtors, what came of the send | Debtors, what came of the send | Said as it is read back | `schools/debtors-and-reminders.md` | Written | `engine/schools/chasing.go` `api:POST /v1/schools/reminders` |
| Reminder wording: your own words for 1 Gentle, 2 Firmer and 3 Final | Setting | Settings › Schools › Reminder wording | School settings › Reminders | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#ReminderWording` `phone:school/school_setup#_WordingSheet` `api:PUT /v1/settings/schools` |
| Words the reminder fills in: balance, child, account number, due date and link | Setting | Settings › Schools › Reminder wording | School settings › Reminders | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#ReminderWording` `phone:school/school_setup#_WordingSheet` |
| Go back to the usual words of a reminder | Action | Schools › Settings › Reminder wording, empty the box | School settings › Reminders › Use the default words | No | `schools/debtors-and-reminders.md` | Written | `web:pages/SchoolDebtors#ReminderWording` `phone:school/school_setup#_WordingSheet` |
| A reminder's wording has at most 600 characters | Limit | Schools › Settings › Reminder wording | School settings › Reminders | No | `schools/debtors-and-reminders.md` | Written | `engine/schools/chasing.go` `phone:school/school_setup#_WordingSheet` |
| Remind one family from the student's page | Action | No: tick the student on Debtors | A student's page › Remind | Type "remind Kemi" | `schools/debtors-and-reminders.md` | Written | `phone:school/school_chasing#RemindSheet` `api/chat_school_words.go` |
| See how many families a reminder goes to, who is left out and why, and its words, before it is sent | Action | Debtors › Send reminder, the question | Debtors › Send, the sheet | Read back before yes | `schools/debtors-and-reminders.md` | Written | `api:POST /v1/schools/reminders/preview` `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#RemindSheet` |

## Promises to pay

Writing down when a family says it will pay, and what happens on the day.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record a promise: the day they will pay by, and a note | Action | Debtors, or a student's page › Chasing › Record a promise | A student's page › A promise | No | `schools/promises.md` | Written | `web:pages/SchoolDebtors#PromiseForm` `phone:school/school_chasing#PromiseSheet` `api:POST /v1/schools/students/{id}/promise` |
| Withdraw a promise (at one press) | Action | A student's page › Chasing › Withdraw | A student's page › Chasing › Withdraw | No | `schools/promises.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/promises/{id}/withdraw` |
| Check promises and plans now | Action | Debtors › Check promises and plans now | Debtors › Check promises and plans now | No | `schools/promises.md` | Written | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` `api:POST /v1/schools/chasing/check` |
| Chasing: a student's balance, promises, plan and the reminders sent | Screen | A student's page › Chasing | A student's page › Chasing | No | `schools/promises.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| A promise to pay was missed or part paid, to owners, admins, operators and bursars; the family is not told | Message | The bell | No | No | `schools/promises.md` | Written | `bell:engine/schools/promises#checkPromises` |
| One open promise for a student who owes, from today to a year ahead, with a note of at most 300 characters | Limit | Record a promise | A promise | No | `schools/promises.md` | Written | `engine/schools/promises.go` `web:pages/SchoolDebtors#PromiseForm` |
| See who promised and who missed a promise | Action | Schools › Debtors, under Show | Debtors › With a promise, or Missed or part paid | No | `schools/promises.md` | Written | `web/src/pages/SchoolDebtors.tsx` `mobile/lib/school/school_chasing.dart` |
| Kept means that at least what was owed then was paid since; less is Part paid | Limit | A student's page › Chasing | A student's page › Chasing | No | `schools/promises.md` | Written | `engine/schools/promises.go` |

## Payment plans

A family's request to pay in parts: approving it, declining it, and what happens when a part is missed.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payment plans a family has asked for or is on | Screen | A student's page › Payment plans, and Chasing for how it stands | A student's page › Chasing › Look, and On a payment plan | No | `schools/payment-plans.md` | Written | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` |
| Approve a payment plan | Action | A student's page › Payment plans › Approve… | Approve the plan | No | `schools/payment-plans.md` | Written | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` `api:POST /v1/schools/plans/{id}` |
| Change the parts before approving: any amounts and dates on the web; 2, 3 or 4 parts on the phone | Setting | Approve… › the instalments | In how many parts | No | `schools/payment-plans.md` | Written | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` |
| Decline a payment plan, saying why | Action | A student's page › Payment plans › Decline… | Decline, with a note to the family | No | `schools/payment-plans.md` | Written | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` `api:POST /v1/schools/plans/{id}` |
| At most 6 instalments, in date order, within two years | Limit | Payment plans | The plan | No | `schools/payment-plans.md` | Written | `engine/schools/claims.go` `web:pages/SchoolFamily#PlanCard` |
| Your payment plan was approved, with its dates, or declined | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/payment-plans.md` | Written | `whatsapp:taskiem_plan_decision` `api:POST /v1/schools/plans/{id}` |
| Payment plan grace: Days of grace after an instalment's day ("Grace on a plan's instalment" on the phone, 0 to 60) | Setting | Schools › Settings › Payment plan grace | School settings › Families › Grace on a plan's instalment | No | `schools/payment-plans.md` | Written | `web:pages/SchoolDebtors#PlanGrace` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| A payment plan instalment was missed, to owners, admins, operators and bursars | Message | The bell | No | No | `schools/payment-plans.md` | Written | `bell:engine/schools/plans#checkPlans` |
| A family asks to pay in parts, on its fees page (the school is told, and it stays on Debtors until answered) | Action | The family's fees page › Ask for a payment plan | The same page, in the phone's browser | No | `schools/payment-plans.md` | Written | `engine/publicweb/family.go` `engine/schools/inbox.go` |
| One request waits at a time for a student, and an approved plan cannot be changed or ended | Limit | Payment plans | The plan | No | `schools/payment-plans.md` | Written | `engine/schools/claims.go` `engine/publicweb/family.go` |
| A family asks for a payment plan, to owners, admins, operators, bursars and who may approve for the school | Message | The bell | No | No | `schools/payment-plans.md` | Written | `bell:engine/schools/claims#tellPlanAsked` |
| Families asking for a payment plan, listed until answered | Action | Debtors › Families asking for a payment plan | Debtors › Asking for a payment plan | No | `schools/payment-plans.md` | Written | `web/src/pages/SchoolDebtors.tsx` `phone:school/school_chasing#_DebtorsPageOpen` |

## When a family says it paid

What to do with a payment a parent told the school about on their family page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payments the family says it made | Screen | A student's page, and Invoices › To match › Families say they paid | A student's page › The family says it paid, and What they said they paid, answered; and To match › Families say they paid | No | `schools/families-say-they-paid.md` | Written | `web:pages/SchoolFamily#ClaimRow` `phone:school/students_page#_StudentPageOpen` |
| Dismiss what they said, saying why | Action | Families say they paid, or the student's page › Dismiss | Dismiss what they said? | No | `schools/families-say-they-paid.md` | Written | `web:pages/SchoolFamily#ClaimRow` `phone:school/claims#DismissClaimSheet` `api:POST /v1/schools/claims/{id}/resolve` |
| Money that may be theirs, marked as not for an invoice: Undo that and match it | Action | The payment they told you of › Maybe this › Undo | The payment they told you of › Maybe this › Undo | No | `schools/families-say-they-paid.md` | Written | `web:pages/SchoolFamily#ClaimRow` `mobile/lib/school/claims.dart` |
| The reason for dismissing has at most 300 characters | Limit | Dismiss | Dismiss what they said? | No | `schools/families-say-they-paid.md` | Written | `engine/schools/claims.go` `phone:school/claims#DismissClaimSheet` |
| A parent tells the school they paid some other way | Action | The family's page › I have paid some other way › Tell the school I have paid | The same page | No | `schools/families-say-they-paid.md` | Written | `engine/publicweb/family.go` `engine/schools/claims.go` |
| What the parent sees of it: The school is looking for it, Found and counted, Not found by the school, with the reason | Screen | The family's page › Payments you told the school about | The same page | No | `schools/families-say-they-paid.md` | Written | `engine/publicweb/family.go` |
| A payment counted for the child marks it Found and counted by itself, when it is of that amount; it is to find again when the payment is undone | Screen | Families say they paid | The family says it paid | No | `schools/families-say-they-paid.md` | Written | `engine/schools/claims.go` |
| A family can send 5 in an hour and 20 in a day, for a payment within the last year | Limit | The family's page | The same page | No | `schools/families-say-they-paid.md` | Written | `engine/db/migrations/00216_school_family_page.sql` `engine/schools/claims.go` |
| A family says it paid | Message | A notice to those who work with the fees | A notice to those who work with the fees | No | `schools/families-say-they-paid.md` | Written | `engine/schools/claims.go` |
| The school did not find what you said you paid, and why | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/families-say-they-paid.md` | Written | `engine/schools/claims.go` |
| "A family says it paid": the school is told of a payment a parent reports | Message | The bell | The bell | No | `schools/families-say-they-paid.md` | Written | `bell:engine/schools/claims#tellClaim` |

## When a customer says they paid

A customer who paid an invoice outside Taskiem: confirming it, or telling them it has not come. For every business, not only schools.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Confirm a payment a customer says they made; change how much, how and when, and say which money it is | Action | The invoice, They say they paid, Confirm received; or the card in your chat with a linked business | The invoice, They say they paid; or the card in your chat with them, Confirm received | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#ConfirmClaimSheet` `web:pages/ConfirmClaim#ConfirmClaimSheet` `web:pages/ConfirmClaim#ConfirmClaimForm` `api:POST /v1/invoices/{id}/claims/{claim}/confirm` |
| Use money already waiting in To match for it, or record it apart | Setting | No | Confirm payment › Use this payment, Record it apart | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#ConfirmClaimSheet` |
| Tell the customer you didn't get it | Action | The invoice, They say they paid; or the card in your chat with a linked business | The invoice, They say they paid; or the card in your chat with them, I didn't get it | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#DeclineClaimSheet` `api:POST /v1/invoices/{id}/claims/{claim}/decline` |
| Tell a business you paid its invoice another way: Transfer, Cash or Other (a linked business does it on its bill) | Action | The business's chat, the invoice's card, I paid another way; a linked business: Bills, the bill, Paid outside Taskiem | The business's chat, the invoice's card, I paid another way; a linked business: the bill, Paid outside Taskiem | No | `invoices/they-say-they-paid.md` | Written | `web:pages/ConfirmClaim#PaidAnotherWaySheet` `phone:chat/claims#PaidAnotherWaySheet` |

## Exam clearance

Which students may sit exams because their fees are paid, and letting one through who still owes.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who is cleared for exams and who is not | Screen | Schools › Clearance | School › Clearance | Type "who is cleared" or "who is not cleared in JSS 2", or School › Clearance to open the page | `schools/clearance.md` | Written | `route:/schools/clearance` `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#ClearancePage` `phone:school/school_clearance#_ClearancePageOpen` `chat:school.clear` |
| Whether one student is cleared, and why | Screen | A student's page › Clearance | A student's page › Clearance | Type "is Ike Okafor cleared for exams" | `schools/clearance.md` | Written | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api/chat_school_said.go` |
| Look at another term's clearance (Term) | Setting | Clearance › Term | No: the current term only | No | `schools/clearance.md` | Written | `web:pages/SchoolClearance#SchoolClearancePage` |
| Show one class's clearance | Setting | Clearance › Class | Clearance, the class filter | Type "who is not cleared in JSS 2" | `schools/clearance.md` | Written | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` |
| Show Not cleared, Cleared or Everyone | Setting | No: each class lists both | Clearance, the chips | No | `schools/clearance.md` | Written | `phone:school/school_clearance#_ClearancePageOpen` |
| Show names on the clearance list | Setting | Clearance › Show names | No: names show if you may see them | No | `schools/clearance.md` | Written | `web:pages/SchoolClearance#SchoolClearancePage` |
| Download the clearance list as a spreadsheet, with or without amounts | Action | Clearance › Download CSV, Download without amounts | Clearance › Share as a spreadsheet › With amounts, Without amounts | No | `schools/clearance.md` | Written | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` |
| Clear by override: let a student through who still owes, with a reason | Action | Clearance, or a student's page › Clear by override | A student's page › Clearance › Clear | No: asked to, it says where | `schools/clearance.md` | Written | `web:pages/SchoolClearance#OverrideForm` `phone:school/school_clearance#OverrideSheet` `api:POST /v1/schools/students/{id}/clearance-override` |
| The day a clearance ends (the end of the term when empty) | Setting | Clear by override › Ends on | Clear by override › Until (optional) | No | `schools/clearance.md` | Written | `web:pages/SchoolClearance#OverrideForm` `phone:school/school_clearance#OverrideSheet` |
| Overrides given: in force, ended or withdrawn | Screen | Clearance › Overrides, or a student's page › Clearance | No: only one in force shows, on the student's page | No | `schools/clearance.md` | Written | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` |
| Withdraw a clearance | Action | Clearance, the row or Overrides › Withdraw; or the student's page | A student's page › Clearance › Withdraw the clearance | No | `schools/clearance.md` | Written | `web:pages/SchoolClearance#SchoolClearancePage` `web:pages/SchoolClearance#WithdrawButton` `phone:school/school_clearance#_ClearancePageOpen` `api:POST /v1/schools/clearance-overrides/{id}/withdraw` |
| An override has a reason of at most 300 characters, ends within a year, and is one in force at a time for a term | Limit | Clear by override | Clear by override | No | `schools/clearance.md` | Written | `engine/schools/clearance.go` `api:POST /v1/schools/students/{id}/clearance-override` |
| What makes a child cleared: paid in full, a payment plan kept to, an override in force, or nothing to pay. Partly paid is not cleared | Screen | Clearance | Clearance | No | `schools/clearance.md` | Written | `engine/schools/clearance.go` |
| Money owed from an earlier term does not count | Limit | Clearance | Clearance | No | `schools/clearance.md` | Written | `engine/schools/clearance.go` |

## At the gate

The screen the person at the gate uses to let a child in: cleared, or see the bursar, and never an amount.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The gate: a child's name, then CLEARED or SEE THE BURSAR | Screen | Schools › Clearance › Open the gate screen; for the Gate role, the whole screen after signing in | School › The gate, or Clearance › The gate; for the Gate role, the whole app | No | `schools/the-gate.md` | Written | `route:/schools/gate` `phone:school/school_clearance#GateScreen` |
| Just checked: the last children looked up, 8 on the web and 20 on the phone | Screen | The gate | The gate | No | `schools/the-gate.md` | Written | `route:/schools/gate` `phone:school/school_clearance#GateScreen` |
| Sign out of the gate screen | Action | The gate, for someone with only the Gate role | The gate, for someone with only the Gate role | No | `schools/the-gate.md` | Written | `role:gate` `phone:school/school_clearance#GateScreen` |
| Type at least 3 letters of the name; at most 10 children are shown | Limit | The gate | The gate | No | `schools/the-gate.md` | Written | `engine/schools/clearance.go` `phone:school/school_clearance#GateScreen` |
| The Gate role: this screen and nothing else, given by an owner only | Setting | Add staff › What they do › Gate, or Members & keys | Add staff › Gate | No | `schools/the-gate.md` | Written | `role:gate` `engine/access/access.go` |
| Too many searches at once: wait a moment | Limit | The gate | The gate | No | `schools/the-gate.md` | Written | `api/schools_clearance.go` |
| You're offline: a child's state waits for the network | Message | No | The gate | No | `schools/the-gate.md` | Written | `phone:school/school_clearance#GateScreen` |

## Setting results up

How the school scores and grades, which subjects each class takes, and who teaches them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Results set-up | Screen | Schools › Results › Set-up | Results › More › Results set-up | No | `schools/results-set-up.md` | Written | `route:/schools/results/setup` `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#ResultsSetupPage` `phone:school/results_setup#_ResultsSetupPageOpen` |
| Assessments, such as CA1 and Exam, and the most marks for each | Setting | Results set-up › Scores | Results set-up › Assessments › Change | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Grades: each grade, its word and where it starts | Setting | Results set-up › Grades | Results set-up › Grades › Change | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Pass mark | Setting | Results set-up › Grades › Pass mark | Results set-up › Grades › Change › Pass mark | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Show positions in class | Setting | Results set-up › Positions and missed exams | Results set-up › Rules | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| When two students tie: 1st, 2nd, 2nd, 4th or 1st, 2nd, 2nd, 3rd | Setting | Results set-up › Positions and missed exams | Results set-up › Rules | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| A missed exam: left out of the average, or counted as zero | Setting | Results set-up › Positions and missed exams | Results set-up › Rules | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| Hold back results until fees are cleared ("Hold results until fees are cleared" on the phone); turning it off releases every held result at once, after saying how many families and asking | Setting | Results set-up › Positions and missed exams | Results set-up › Rules | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| Head's comments by average, used where the head writes none | Setting | Results set-up › Head's comment templates | Results set-up › Head's comments by average › Change | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| What teachers rate, 1 to 5, such as Punctuality | Setting | Results set-up › Ratings | Results set-up › What teachers rate, 1 to 5 › Change | No | `schools/results-set-up.md` | Written | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Assessments: at most 6, and they add up to 100 | Limit | Results set-up | Results set-up › Assessments | No | `schools/results-set-up.md` | Written | `engine/schools/results.go` `phone:school/results_setup#_RowsPage` |
| Grades: at most 12, covering 0 to 100 with no gap | Limit | Results set-up | Results set-up › Grades | No | `schools/results-set-up.md` | Written | `engine/schools/results.go` `phone:school/results_setup#_RowsPage` |
| Head's comments by average: at most 10, each at most 300 characters; things rated: at most 12 | Limit | Results set-up | Results set-up | No | `schools/results-set-up.md` | Written | `engine/schools/results.go` `phone:school/results_setup#_RowsPage` |
| After a term's first scores are in, in any class, a change to the set-up is for the terms to come, unless chosen for this term too (not holding results for fees, nor the head's ready comments: those work at once) | Limit | Results set-up | Results set-up | No | `schools/results-set-up.md` | Written | `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| The last assessment in the list is treated as the exam: a blank one is a missed exam, any other blank counts as 0 | Limit | Results set-up › Scores | Results set-up › Assessments | No | `schools/results-set-up.md` | Written | `engine/schools/compute.go` |
| Saving the set-up the first time adds the roles Exam officer, Head teacher and Teacher | Action | Results set-up › Save set-up | Results set-up, the first save | No | `schools/results-set-up.md` | Written | `api:PUT /v1/schools/results/setup` `api/schools_results.go` |
| Use the new set-up for this term too, while no class is approved or published (the assessments stay) | Action | Results set-up › What First term uses › Use the new set-up this term | Results set-up › What First term uses › Use the new one | No | `schools/results-set-up.md` | Written | `web/src/pages/SchoolResultsSetup.tsx` `phone:school/results_setup#_ResultsSetupPageOpen` `api:POST /v1/schools/results/setup/this-term` |

## Subjects and who teaches them

The school's subjects, the ones each class takes, and naming the teachers who may upload scores.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a subject: its Name and Short name | Action | Results set-up › Subjects › Add a subject | Results set-up › Subjects › Add | No | `schools/subjects-and-teachers.md` | Written | `web:pages/SchoolResultsSetup#SubjectsCard` `web:pages/SchoolResultsSetup#SubjectForm` `phone:school/results_setup#_SubjectSheet` `api:POST /v1/schools/results/subjects` |
| Rename a subject | Action | Results set-up › Subjects › Rename | Results set-up › Subjects, the subject | No | `schools/subjects-and-teachers.md` | Written | `web:pages/SchoolResultsSetup#SubjectForm` `phone:school/results_setup#_SubjectSheet` `api:PUT /v1/schools/results/subjects/{id}` |
| Remove a subject | Action | Results set-up › Subjects › Remove | Results set-up › Subjects, the subject › Remove the subject | No | `schools/subjects-and-teachers.md` | Written | `web:pages/SchoolResultsSetup#SubjectsCard` `phone:school/results_setup#_SubjectSheet` `api:DELETE /v1/schools/results/subjects/{id}` |
| Only a subject no class takes this session can be removed; results of past sessions keep it | Limit | Results set-up › Subjects | Remove the subject | No | `schools/subjects-and-teachers.md` | Written | `engine/schools/results.go` `phone:school/results_setup#_SubjectSheet` `api:DELETE /v1/schools/results/subjects/{id}` |
| The subjects a class takes | Setting | Results set-up › Classes, subjects and teachers › Subjects and teachers | Results set-up › Classes' subjects and teachers; or a subject › Taken by | No | `schools/subjects-and-teachers.md` | Written | `web:pages/SchoolResultsSetup#ClassSubjectsSheet` `phone:school/results_setup#ClassSubjectsPage` `phone:school/results_setup#_ClassSubjectsPageOpen` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| Class teacher: who fills in the class's comments, attendance and ratings | Setting | Results set-up › Subjects and teachers › Class teacher | Results set-up › Classes' subjects and teachers, the class | No | `schools/subjects-and-teachers.md` | Written | `web:pages/SchoolResultsSetup#ClassSubjectsSheet` `phone:school/results_setup#_ClassSubjectsPageOpen` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| The teacher of each subject in a class: who may upload its scores, by sheet or read aloud | Setting | Results set-up › Subjects and teachers | Results set-up › Classes' subjects and teachers › Pick a teacher | No | `schools/subjects-and-teachers.md` | Written | `web:pages/SchoolResultsSetup#ClassSubjectsSheet` `phone:school/results_setup#_ClassSubjectsPageOpen` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| A class takes at most 40 subjects; a subject's name has at most 60 characters and its short name 20 | Limit | Results set-up | Results set-up | No | `schools/subjects-and-teachers.md` | Written | `engine/schools/results.go` |
| Subjects and teachers are set for one session: a new session's classes start with none, until ticked or started from last session's | Limit | Results set-up › Subjects and teachers | Results set-up › Classes' subjects and teachers | No | `schools/subjects-and-teachers.md` | Written | `engine/schools/results.go` |
| Unticking a subject takes its scores out of the class's results, and ticking it brings them back; an approved class must be sent back first, and nothing can be taken off a published one | Limit | Results set-up › Subjects and teachers | Results set-up › Classes' subjects and teachers | No | `schools/subjects-and-teachers.md` | Written | `engine/schools/results.go` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| A subject teacher sees and brings in only their subject's scores; a class teacher sees the whole class | Limit | Results, a class | Results, a class | No | `schools/subjects-and-teachers.md` | Written | `engine/schools/sheets.go` `web:pages/SchoolResults#SubjectView` |
| Start a new session from last session's subjects, teachers and class teachers, for every class with nothing set | Action | Results set-up › Classes, subjects and teachers › Start from 2025/2026 | Results set-up › Same as last session? › Start from 2025/2026 | No | `schools/subjects-and-teachers.md` | Written | `web/src/pages/SchoolResultsSetup.tsx` `phone:school/results_setup#_ResultsSetupPageOpen` `api:POST /v1/schools/results/subjects/from-last-session` |
| A person newly named for a class or subject is told: one notice in the bell for one save | Message | The bell | The bell | No | `schools/subjects-and-teachers.md` | Written | `bell:engine/schools/results_again#tellNamed` |
| A person taken off a class or subject is told: one notice in the bell for one save | Message | The bell | The bell | No | `schools/subjects-and-teachers.md` | Written | `bell:engine/schools/results_again#tellTakenOff` |

## Results, class by class

Where each class's results stand this term, and reading a class's and a student's results.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Results: every class and what it needs next | Screen | Schools › Results | School › Results, or the Results tab for a teacher | No | `schools/results.md` | Written | `route:/schools/results` `web:pages/SchoolResults#SchoolResultsList` `phone:school/results_pages#ResultsPage` `phone:school/results_pages#_ResultsPageOpen` |
| Look at another term's results | Setting | Results › Term | Results › More › Another term | No | `schools/results.md` | Written | `web:pages/SchoolResults#SchoolResultsList` `phone:school/results_pages#_ResultsPageOpen` |
| Show All, To check, Collecting or Done classes | Setting | Results, the tabs (To check holds classes to publish and corrections too) | Results, the chips (the same) | No | `schools/results.md` | Written | `web:pages/SchoolResults#SchoolResultsList` `phone:school/results_pages#_ResultsPageOpen` |
| A class's results: its subjects, its students in order, and its sheets | Screen | Results, a class | Results, a class | No | `schools/results.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#ClassResultsPage` `phone:school/results_pages#_ClassResultsPageOpen` |
| A subject teacher's page: only the scores of the subjects they teach | Screen | Results, a class | Results, a class | No | `schools/results.md` | Written | `web:pages/SchoolResults#SubjectView` `phone:school/results_pages#_ClassResultsPageOpen` |
| How a class did: its average, and the subject most failed | Action | Results, a class | Results, a class | Type "how did JSS 1 do?", for this term | `schools/results.md` | Written | `api/chat_school_words.go` `route:/schools/results/:term/:class` |
| Find a student in a class's results | Action | Results, a class › Find a student | Results, a class, the search box | No | `schools/results.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| The session's averages and positions, at its last term, once two terms have results | Screen | Results, a class › The session | Results, a class › The session | No | `schools/results.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Download a class's results as a spreadsheet | Action | Results, a class › Download results | Results, a class › More › Download results | No | `schools/results.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| A student's results: subjects, grades, comments, report card and what the family was told | Screen | Results, a class, a student | Results, a class, a student | No | `schools/results.md` | Written | `route:/schools/results/:term/:class/:student` `phone:school/results_pages#StudentResultPage` |
| A bursar, an auditor and a viewer see a class only once it is published | Limit | Results | School › Results | "how did JSS 1 do?" says there are no results yet | `schools/results.md` | Written | `api/schools_results.go` `engine/schools/results_view.go` |
| An earlier term counts in the session only once that class's results are approved | Limit | Results, a class › The session | Results, a class › The session | No | `schools/results.md` | Written | `engine/schools/results_view.go` |
| How totals, averages, positions and the session average are worked out | Limit | Results, a class | Results, a class | No | `schools/results.md` | Written | `engine/schools/compute.go` |

## Score sheets

Bringing scores in from Excel or CSV: the template, the upload, and what is checked first.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Download a score sheet to fill in, with the class's students already in it | Action | Results, a class › Download template; or a subject › Template | Results, a class › Download template | No | `schools/score-sheets.md` | Written | `web:pages/SchoolResults#TemplateModal` `phone:school/results_sheets#downloadTemplate` |
| Which sheet: the class sheet with every subject, or one subject's | Setting | Download template, or Upload a sheet › Which sheet | Which sheet | No | `schools/score-sheets.md` | Written | `web:pages/SchoolResults#SheetChoice` `phone:school/results_sheets#pickWhichSheet` |
| Kind of file for the template: Excel or CSV | Setting | Download template › Kind of file | Download template | No | `schools/score-sheets.md` | Written | `web:pages/SchoolResults#TemplateModal` `phone:school/results_sheets#downloadTemplate` |
| Upload a sheet of scores | Action | Results, a class › Upload a sheet; or a subject › Upload its sheet | Results, a class › Upload a sheet; or a subject › Upload | No | `schools/score-sheets.md` | Written | `web:pages/SchoolResults#UploadModal` `phone:school/results_sheets#takeSheet` `phone:school/results_sheets#SheetPlanPage` `phone:school/results_sheets#_SheetPlanPageOpen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/sheets` |
| Upload a sheet someone sent: shared to Taskiem from WhatsApp, or held in a chat | Action | No | Share it to Taskiem, or hold it in the chat › Upload as a results sheet | On the phone, hold the sheet in a Taskiem chat | `schools/score-sheets.md` | Written | `phone:school/results_sheets#SharedSheetPage` `phone:school/results_sheets#_SharedSheetPageOpen` `mobile/lib/chat/save_as.dart` |
| Check what a sheet changes before saving it | Screen | Upload a sheet, the plan | What saving changes | No | `schools/score-sheets.md` | Written | `web:pages/SchoolResults#UploadModal` `phone:school/results_sheets#_SheetPlanPageOpen` |
| Things to fix in a sheet: up to 50 listed, and nothing is saved until every one is right | Limit | Upload a sheet, the list | The sheet › things to fix | No | `schools/score-sheets.md` | Written | `web:pages/SchoolResults#UploadModal` `phone:school/results_sheets#_SheetPlanPageOpen` `engine/schools/sheets.go` |
| A sheet is Excel or CSV, at most 2 MB and 600 rows | Limit | Upload a sheet | Upload a sheet | No | `schools/score-sheets.md` | Written | `engine/schools/sheets.go` `phone:school/results_sheets#takeSheet` |
| Uploads: who brought in which scores, and when | Screen | Results, a class › Upload history | Results, a class › Uploads | No | `schools/score-sheets.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| A subject's teacher uploads that subject only; a class sheet is for whoever sets results up; a class teacher uploads none | Limit | Upload a sheet | Upload a sheet | No | `schools/score-sheets.md` | Written | `phone:school/results_sheets#_SharedSheetPageOpen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/sheets` |
| A class sheet replaces days present, days open, the class teacher's comment and ratings only where a cell is filled in; a blank cell keeps what is saved | Limit | Upload a sheet › The class sheet | Upload a sheet › The class sheet | No | `schools/score-sheets.md` | Written | `engine/schools/sheets.go` |

## Reading scores aloud

A teacher reads down the register and Taskiem writes the scores, to check and submit.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Read the scores aloud, down the register | Action | Results, a class, the subject › Read the scores | Results, a class, the subject › Read CA1 aloud, or Read the scores aloud | No | `schools/read-scores-aloud.md` | Written | `web:pages/SchoolReading#ReadAloudCard` `phone:school/score_reading#ReadingScreen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/readings` `api:POST /v1/schools/results/readings/{id}/parts` |
| Which assessment to read, such as CA1 or Exam | Setting | Results, a class, the subject › Which assessment | Results, a class, the subject › Scores in, tap one; or Which to read | No | `schools/read-scores-aloud.md` | Written | `web:pages/SchoolReading#ReadAloudCard` `phone:school/results_pages#_ClassResultsPageOpen` |
| Pause and go on reading | Action | The reading › Pause, Read on | The reading › Pause, Go on | No | `schools/read-scores-aloud.md` | Written | `route:/schools/results/readings/:id` `phone:school/score_reading#ReadingScreen` |
| Check what was heard ("Look at these"), and choose who or what was meant | Action | The reading › Look at these | Look at these | No | `schools/read-scores-aloud.md` | Written | `route:/schools/results/readings/:id` `phone:school/score_reading#ReadingCheckPage` `phone:school/score_reading#_ReadingCheckPageOpen` `api:POST /v1/schools/results/readings/{id}/doubts/{doubt}` |
| Change one score that was heard, or mark the student absent | Action | The register › Change | The register, tap a student | No | `schools/read-scores-aloud.md` | Written | `web:pages/SchoolReading#ScoreModal` `phone:school/score_reading#ReadingScoreSheet` `api:PUT /v1/schools/results/readings/{id}/rows/{student}` |
| Play a reading back | Action | The reading › Play it, or Uploads › Play | The reading › Play it, or Uploads › Play | No | `schools/read-scores-aloud.md` | Written | `route:/schools/results/readings/:id` `phone:school/score_reading#_ReadingCheckPageOpen` |
| Submit the scores read | Action | The reading › Submit | The reading › Submit | No | `schools/read-scores-aloud.md` | Written | `route:/schools/results/readings/:id` `phone:school/score_reading#_ReadingCheckPageOpen` `api:POST /v1/schools/results/readings/{id}/submit` |
| Discard a reading that is still a draft | Action | The reading › Discard | The reading › More › Discard the draft | No | `schools/read-scores-aloud.md` | Written | `route:/schools/results/readings/:id` `phone:school/score_reading#_ReadingCheckPageOpen` `api:DELETE /v1/schools/results/readings/{id}` |
| Undo scores that were read and submitted | Action | Uploads › Undo; or the line at the top just after | Uploads › Undo › Undo scores; or the line at the foot just after | No | `schools/read-scores-aloud.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` `api:POST /v1/schools/results/readings/{id}/undo` |
| Nothing goes in until every doubt is settled and it is submitted | Limit | The reading › Submit | The reading, the button says how many to settle | No | `schools/read-scores-aloud.md` | Written | `phone:school/score_reading#_ReadingCheckPageOpen` `api:POST /v1/schools/results/readings/{id}/submit` |
| What Taskiem understands when a score is said: halves, points, "ten over ten", "absent", "no, nine", "clear Tunde" | Action | The reading | The reading | No | `schools/read-scores-aloud.md` | Written | `engine/schools/readings_words.go` |
| A reading is a draft kept as it is spoken, to open and go on with later | Action | Results, a class, the subject › Open it | Results, a class, the subject › Read CA1 aloud | No | `schools/read-scores-aloud.md` | Written | `web:pages/SchoolReading#ReadAloudCard` `phone:school/score_reading#ReadingCheckPage` |
| Readings need voice on, and their time counts in the person's day and the business's month | Limit | Results, a class, the subject | Results, a class, the subject | No | `schools/read-scores-aloud.md` | Written | `api/schools_readings.go` |

## Comments, attendance and ratings

What the class teacher and the head write on each report card.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Comments, attendance and ratings for a class | Screen | Results, a class › Comments, attendance and ratings › Fill in for the class (once some scores are in) | Results, a class › Comments and attendance › Class teacher | No | `schools/comments-and-attendance.md` | Written | `route:/schools/results/:term/:class/records` `web:pages/SchoolResultsRecords#RecordsEditor` `phone:school/results_check#RecordsPage` `phone:school/results_check#_RecordsPageOpen` |
| Days open this term: how many days the school opened ("Days the school opened" on the phone) | Setting | Comments, attendance and ratings › Days open this term | Comments and attendance › Days the school opened | No | `schools/comments-and-attendance.md` | Written | `web:pages/SchoolResultsRecords#RecordsEditor` `phone:school/results_check#_DaysOpenSheet` `api:PUT /v1/schools/results/terms/{term}/classes/{class}/records` |
| Fill in a student's Days present, class teacher's comment and ratings | Action | Comments, attendance and ratings; or a student's results › Change | Fill in, one by one; or a student's results › Edit | No | `schools/comments-and-attendance.md` | Written | `web:pages/SchoolResultsRecords#RecordModal` `phone:school/results_check#RecordSheet` `api:PUT /v1/schools/results/terms/{term}/students/{student}` `api:PUT /v1/schools/results/terms/{term}/classes/{class}/records` |
| Write the head's comments, one student at a time, or use the template | Action | Results, a class, when ready to check › Check and approve › Head's comments | Results, a class › Comments and attendance › Head's comments | No | `schools/comments-and-attendance.md` | Written | `route:/schools/results/:term/:class/head` `phone:school/results_check#HeadCommentsPage` `phone:school/results_check#_HeadCommentsPageOpen` `api:PUT /v1/schools/results/terms/{term}/classes/{class}/head-comments` |
| A comment has at most 500 characters | Limit | Comments, attendance and ratings, Head's comments | Comments and attendance, Head's comments | No | `schools/comments-and-attendance.md` | Written | `engine/schools/records.go` `web:pages/SchoolResultsRecords#RecordsEditor` `phone:school/results_check#_HeadCommentsPageOpen` |
| Days open are 1 to 366; days present can't be more, and days open can't be made less than a student's days present | Limit | Comments, attendance and ratings | Comments and attendance | No | `schools/comments-and-attendance.md` | Written | `engine/schools/records.go` `phone:school/results_check#RecordSheet` |
| Only owners and head teachers write the head's comments; the class teacher and those who set results up fill in the rest | Limit | Results, a class | Results, a class | No | `schools/comments-and-attendance.md` | Written | `engine/schools/records.go` `engine/schools/approval.go` |
| Comments, days present, ratings and head's comments are closed once a class is approved or published | Limit | Results, a class | Results, a class | No | `schools/comments-and-attendance.md` | Written | `engine/schools/records.go` |

## Checking, approving and publishing results

The head's steps: check what stands out, approve, or send back, then publish the report cards.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What stands out in a class: a subject most failed, a missed exam, a student failing most subjects, comments not written | Screen | Results, a class, when ready to check | Results, a class › What stands out | No | `schools/approve-and-publish.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Change a score before the class is approved | Action | A student's results › Change a score | A student's results › Change a score | No | `schools/approve-and-publish.md` | Written | `web:pages/SchoolResultsCheck#ScoreModal` `phone:school/results_check#ScoreSheet` `phone:school/results_check#ScoreFields` `api:PUT /v1/schools/results/terms/{term}/students/{student}/scores` |
| Approve a class's results | Action | Results, a class › Approve | Results, a class › Approve | No: "approve JSS 1 results" only says what is ready to check | `schools/approve-and-publish.md` | Written | `web:pages/SchoolResultsCheck#ApproveModal` `phone:school/results_check#ApproveSheet` `api:POST /v1/schools/results/terms/{term}/classes/{class}/approve` `api/chat_school_words.go` |
| Send a class's results back, saying why | Action | Results, a class › Send back | Results, a class › More › Send back | No | `schools/approve-and-publish.md` | Written | `web:pages/SchoolResultsCheck#SendBackModal` `phone:school/results_check#SendBackSheet` `api:POST /v1/schools/results/terms/{term}/classes/{class}/reopen` |
| Publish a class: the report cards are made and the families told | Action | Results, a class › Publish … and tell families (asks first, with how many families) | Results, a class › Publish | No: "publish results" says where the button is | `schools/approve-and-publish.md` | Written | `route:/schools/results/:term/:class` `web:pages/SchoolResultsCheck#PublishModal` `phone:school/results_pages#_ClassResultsPageOpen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/publish` `api/chat_school_words.go` |
| Publish every approved class at once | Action | Results › Publish approved classes | Results, the button at the foot | No | `schools/approve-and-publish.md` | Written | `web:pages/SchoolResultsCheck#PublishAllModal` `phone:school/results_pages#_ResultsPageOpen` `api:POST /v1/schools/results/terms/{term}/publish` |
| A class's results are ready to check (when the last subject first comes in) | Message | The bell | No | No | `schools/approve-and-publish.md` | Written | `bell:engine/schools/approval#tellReady` |
| A class's results are not ready to check any more (the scores read last were undone) | Message | The bell | No | No | `schools/read-scores-aloud.md` | Written | `bell:engine/schools/approval#tellNotReady` |
| A class was changed since it was sent back, so it can be checked again | Message | The bell | No | No | `schools/approve-and-publish.md` | Written | `bell:engine/schools/approval#tellPutRight` |
| A class's results were sent back, and why (to whoever uploaded its sheets, and the class teacher) | Message | The bell | No | No | `schools/approve-and-publish.md` | Written | `bell:engine/schools/approval#Reopen` |
| A class is approved only when every subject is in, and not by someone who brought in its scores while another person could | Limit | Results, a class | Results, a class › It can't be approved yet | No | `schools/approve-and-publish.md` | Written | `engine/schools/approval.go` `phone:school/results_pages#_ClassResultsPageOpen` |
| Once approved, scores and comments are locked; once published, only a correction changes them | Limit | Results, a class | Results, a class | No | `schools/approve-and-publish.md` | Written | `engine/schools/approval.go` `phone:school/results_check#ApproveSheet` |
| Head's comments left blank are filled from the ready words when the class is approved, and worked out again if it is sent back; typed ones are kept | Limit | Results, a class › Approve | Results, a class › Approve | No | `schools/approve-and-publish.md` | Written | `engine/schools/approval.go` |
| Publishing can't be undone | Limit | Results, a class › Publish | Results, a class › Publish | No | `schools/approve-and-publish.md` | Written | `engine/schools/approval.go` |

## Correcting published results

Changing a score after the results are out: one person asks, a second decides.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Ask for a correction: Scores, or A corrected sheet, and Why | Action | Results, a class › Ask for a correction, once it is published | Results, a class › More › Ask for a correction | No | `schools/corrections.md` | Written | `web:pages/SchoolResultsCheck#CorrectionModal` `phone:school/results_check#CorrectionPage` `phone:school/results_check#_CorrectionPageOpen` `api:POST /v1/schools/results/terms/{term}/corrections` |
| See what a correction changes before asking or deciding | Screen | Ask for a correction; the class › Corrections | Ask for a correction › What it changes | No | `schools/corrections.md` | Written | `web:pages/SchoolResultsCheck#CorrectionModal` `phone:school/results_check#_CorrectionPageOpen` `phone:school/results_check#DecideSheet` |
| Approve a correction | Action | Results, a class › Corrections › Approve | Results, a class › Needs a look › Decide | No | `schools/corrections.md` | Written | `route:/schools/results/:term/:class` `web:pages/SchoolResultsCheck#ApproveCorrectionModal` `phone:school/results_check#DecideSheet` `api:POST /v1/schools/results/corrections/{id}` |
| Decline a correction, saying why | Action | Results, a class › Corrections › Decline | Results, a class › Needs a look › Decide › Decline | No | `schools/corrections.md` | Written | `web:pages/SchoolResultsCheck#DeclineModal` `phone:school/results_check#DecideSheet` `api:POST /v1/schools/results/corrections/{id}` |
| A correction is waiting for you | Message | The bell | No | No | `schools/corrections.md` | Written | `bell:engine/schools/approval#AskCorrection` |
| Your correction was approved or declined | Message | The bell | No | No | `schools/corrections.md` | Written | `bell:engine/schools/approval#DecideCorrection` |
| Whoever asked can't decide it, so a second person must be able to approve results | Limit | Ask for a correction | Ask for a correction | No | `schools/corrections.md` | Written | `engine/schools/approval.go` `api:POST /v1/schools/results/corrections/{id}` |
| The reason for a correction, or for sending back, has at most 500 characters | Limit | Why | Why | No | `schools/corrections.md` | Written | `engine/schools/approval.go` `phone:school/results_check#SendBackSheet` |
| Whoever asked can't take a correction back | Limit | No | No | No | `schools/corrections.md` | Written | `engine/schools/approval.go` |
| Only one correction of a score waits at a time | Limit | Ask for a correction | Ask for a correction | No | `schools/corrections.md` | Written | `engine/schools/approval.go` |
| A family is told of a correction only when its own child's scores, grades, average or class place changed | Limit | Results, a class › Corrections | Results, a class › Needs a look › Decide | No | `schools/corrections.md` | Written | `engine/schools/cards.go` `engine/schools/resultsfamily.go` |
| A correction can make new cards for classmates whose place in a subject moved, and for the session's last term | Limit | Results, a class | Results, a class | No | `schools/corrections.md` | Written | `engine/schools/cards.go` `engine/schools/results_view.go` |
| A correction can't change the head's comment | Limit | Results, a class | Results, a class | No | `schools/corrections.md` | Written | `engine/schools/approval.go` |

## Report cards

How the school's report card looks, downloading them, and checking that one is genuine.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Head teacher's name and title, on every card | Setting | Results set-up › Report cards | Results set-up › Report cards › Head teacher | No | `schools/report-cards.md` | Written | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_CardSheet` `api:PUT /v1/schools/results/cards/setup` |
| Address and phone, under the school's name | Setting | Results set-up › Report cards | Results set-up › Report cards › Address and phone | No | `schools/report-cards.md` | Written | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_CardSheet` `api:PUT /v1/schools/results/cards/setup` |
| Signature: add, change or remove its picture | Setting | Results set-up › Report cards | Results set-up › Report cards › Signature | No | `schools/report-cards.md` | Written | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/cards/signature` `api:DELETE /v1/schools/results/cards/signature` |
| A signature is a PNG or JPEG picture of at most 300 KB | Limit | Results set-up › Report cards | Results set-up › Report cards › Signature | No | `schools/report-cards.md` | Written | `engine/schools/cards.go` `api:PUT /v1/schools/results/cards/signature` |
| An address of at most 200 characters, a name of 80 and a title of 60 | Limit | Results set-up › Report cards | Results set-up › Report cards | No | `schools/report-cards.md` | Written | `engine/schools/cards.go` `phone:school/results_setup#_CardSheet` |
| See a sample report card | Action | Results set-up › Report cards › Preview a card | Results set-up › Report cards › A sample card › See | No | `schools/report-cards.md` | Written | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_ResultsSetupPageOpen` |
| Next term begins: the day on every card, from the next term's dates | Screen | Results set-up › Report cards | Results set-up › Report cards | No | `schools/report-cards.md` | Written | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_ResultsSetupPageOpen` |
| Preview a card once the class is approved, before it is published | Action | Results, a class › Preview a card | Results, a class › Preview a card | No | `schools/report-cards.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Download every report card of a class, as one PDF or a zip | Action | Results, a class › Report cards | Results, a class › Report cards › Download | No | `schools/report-cards.md` | Written | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Download or share one student's report card, and see the ones it replaced | Action | A student's results › Download report card | A student's results › Report card › Share | No | `schools/report-cards.md` | Written | `route:/schools/results/:term/:class/:student` `phone:school/results_pages#StudentResultPage` |
| Check a report card by the code at its foot: Genuine or Replaced | Action | The card's own check page, which anyone can open | The same page | No | `schools/report-cards.md` | Written | `public:reportcard` |
| A card already made never changes: a new name, address or signature shows on new cards only | Limit | Results set-up › Report cards | Results set-up › Report cards | No | `schools/report-cards.md` | Written | `engine/schools/cards.go` |

## Telling families their results

Who was told, who is held for fees, who could not be reached, and what to do about each.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Families told, held for fees, or not reached | Screen | Results, a class › Families | Results, a class › Families › See them | No | `schools/results-to-families.md` | Written | `web:pages/SchoolResultsFamilies#ClassFamiliesCard` `phone:school/results_check#FamiliesPage` |
| Clear a held student by override, so the result goes now (an Owner only) | Action | Results, a class › Families › Clear by override | Families › Clear, or a student's results › Clear them | No | `schools/results-to-families.md` | Written | `web:pages/SchoolResultsFamilies#ClassFamiliesCard` `phone:school/results_check#FamiliesPage` `phone:school/results_pages#StudentResultPage` `api:POST /v1/schools/students/{id}/clearance-override` |
| Remind a held family about the fees | Action | Schools › Debtors | Families › Remind | Type "remind the Okafors" | `schools/results-to-families.md` | Written | `phone:school/results_check#FamiliesPage` `api:POST /v1/schools/reminders` |
| Add a phone, for a family nobody could reach (it opens the student's page) | Action | Results, a class › Families › Add a phone | Families › Add a phone | No | `schools/results-to-families.md` | Written | `web:pages/SchoolResultsFamilies#ClassFamiliesCard` `phone:school/results_check#FamiliesPage` |
| A child's result is ready, or was corrected | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/results-to-families.md` | Written | `engine/schools/resultsfamily.go` `whatsapp:taskiem_family_link` |
| A child's result is held: please see the bursar | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/results-to-families.md` | Written | `engine/schools/resultsfamily.go` `whatsapp:taskiem_family_link` |
| Fees cleared, or released by override: the held result goes to the family by itself | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/results-to-families.md` | Written | `engine/schools/resultsfamily.go` `whatsapp:taskiem_family_link` |
| Turning off the hold sends every held result at once, after it says to how many families and asks | Limit | Results set-up › Hold back results until fees are cleared | Results set-up › Hold results until fees are cleared | No | `schools/results-to-families.md` | Written | `engine/schools/resultsfamily.go` |
| A result nobody could be reached with is tried again: up to 3 times, a day apart, for a month | Limit | Results, a class › Families | Results, a class › Families | No | `schools/results-to-families.md` | Written | `engine/schools/resultsfamily.go` |
| An old link says when its result was put right or released since, and offers a new link | Limit | The family page | The family page | No | `schools/results-to-families.md` | Written | `public:family` |
| Only the same term's fees hold a result | Limit | Results, a class › Families | Results, a class › Families | No | `schools/results-to-families.md` | Written | `engine/schools/clearance.go` |

## The school in chat

What to type or say to Taskiem about the school, in its own chat, on WhatsApp or on Telegram.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Everything about the school that can be done from the chat | Screen | The Taskiem chat, the School topic | The Taskiem chat, the School topic | Type "school" | `schools/school-in-chat.md` | Written | `chat:school.students` `chat:school.debtors` `chat:school.balance` `chat:school.today` `chat:school.remind` `chat:school.pay` `chat:school.clear` |
| Choose between two students the name fits | Action | The Taskiem chat | The Taskiem chat | Type the number beside the name | `schools/school-in-chat.md` | Written | `api/chat_school_words.go` |
| Say yes before a reminder goes or a payment is recorded | Action | The Taskiem chat | The Taskiem chat | Type "yes", or tap the button | `schools/school-in-chat.md` | Written | `api/chat_school_words.go` |
| There is no daily register in Taskiem: days present for the term go in the class's results | Limit | The Taskiem chat | The Taskiem chat | Said when asked to mark a student absent | `schools/school-in-chat.md` | Written | `api/chat_school_said.go` |
| Who owes, for a class or the whole school | Action | The Taskiem chat | The Taskiem chat | Type "who owes school fees" or "who owes in JSS 2" | `schools/school-in-chat.md` | Written | `api/chat_school_words.go` |
| A child's balance, last payment and family | Action | The Taskiem chat | The Taskiem chat | Type "balance Ada Obi" | `schools/school-in-chat.md` | Written | `chat:school.balance` |
| Today's collections, by how they were paid | Action | The Taskiem chat | The Taskiem chat | Type "today's collections" | `schools/school-in-chat.md` | Written | `chat:school.today` |
| How many students a class has, and their names | Action | The Taskiem chat | The Taskiem chat | Type "how many students are in Primary 1" or "show me students in JSS 2" | `schools/school-in-chat.md` | Written | `api/chat_school_said.go` |
| Remind a family, a child, a class or everybody who owes; at most 50 students at once | Action | The Taskiem chat | The Taskiem chat | Type "remind the Bellos" or "remind JSS 2 parents", then yes | `schools/school-in-chat.md` | Written | `chat:school.remind` `engine/schools/chasing.go` |
| Record a payment by writing it | Action | The Taskiem chat | The Taskiem chat | Type "Musa Bello paid 2,000 cash for school fees", then yes | `schools/school-in-chat.md` | Written | `api/chat_school_words.go` |
| How a class did: the average and the subject most failed | Action | The Taskiem chat | The Taskiem chat | Type "how did JSS 2 do?" | `schools/school-in-chat.md` | Written | `api/chat_school_words.go` |
| Not done in chat, and says where: clearing a child, approving or publishing results, writing to all parents | Limit | The Taskiem chat | The Taskiem chat | Said when asked | `schools/school-in-chat.md` | Written | `api/chat_school_words.go` `api/chat_school_said.go` |
