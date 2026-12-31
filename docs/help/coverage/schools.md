# Schools: everything in it

The Schools part of Taskiem: students and their families, classes and terms, fees, payments and receipts, chasing what is owed, exam clearance and the gate, and results and report cards.

## Turning Schools on, and who does what

Turning the Schools part on or off, the pages it adds, and the roles for the people who work in it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Schools (the whole part: its pages, menu and tab) | Screen | Schools in the menu, with the tabs Overview, Students, Families, Classes and terms, Account numbers, Payments, Receipts, Debtors, Clearance, Results, Settings | School tab | Type "school" | `schools/turning-schools-on.md` | To do | `area:schools` `route:/schools` `phone:school/school_tab#SchoolTab` |
| Turn on Schools ("Schools" on the phone) | Setting | Settings › Schools | School › School settings (only once Schools is on) | No | `schools/turning-schools-on.md` | To do | `route:/settings/schools` `web:pages/Schools#SchoolsSwitch` `phone:school/school_setup#SchoolSettingsPage` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| Also add a Bursar role (students, families, classes and invoices), to give whoever runs the fees office | Setting | Settings › Schools, when turning it on | No | No | `schools/turning-schools-on.md` | To do | `web:pages/Schools#SchoolsSwitch` `api:PUT /v1/settings/schools` |
| Only an owner changes the Schools settings | Limit | Settings › Schools | School › School settings | No | `schools/turning-schools-on.md` | To do | `web:pages/Schools#SchoolsSwitch` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| The Bursar role: students, families, classes and terms, fees and invoices | Setting | Members | No | No | `schools/turning-schools-on.md` | To do | `api/schools.go` |
| The Gate role: the gate screen and nothing else | Setting | Members | The whole app is the gate screen for them | No | `schools/turning-schools-on.md` | To do | `role:gate` `phone:school/school_clearance#GateScreen` |
| The Exam officer role: sets results up and brings in every class's score sheets | Setting | Members, once the results set-up is first saved | No | No | `schools/turning-schools-on.md` | To do | `api/schools_results.go` |
| The Head teacher role: checks, approves and publishes results, and writes the head's comments | Setting | Members, once the results set-up is first saved | No | No | `schools/turning-schools-on.md` | To do | `api/schools_results.go` |
| The Teacher role: uploads for the subjects and classes they teach, and sees no fees or money | Setting | Members, once the results set-up is first saved | Results is their tab | No | `schools/turning-schools-on.md` | To do | `api/schools_results.go` `phone:school/results_pages#ResultsPage` |

## The school at a glance

What the term has brought in, what is still owed, and what needs someone today.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| School overview: Collected this term, Still owed, Due by today | Screen | Schools › Overview | School tab, the green at the top | No | `schools/overview.md` | To do | `route:/schools/overview` `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` |
| Look at another term's figures (Term) | Setting | Schools › Overview | No | No | `schools/overview.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` |
| Show names on the overview | Setting | Schools › Overview | No: names show if you may see them | No | `schools/overview.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` |
| This week, Outstanding, Matched by itself, Collected for others, Cleared, Last close | Screen | Schools › Overview, the tiles | School tab › This week, Collected for others, This term | No | `schools/overview.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` |
| How parents paid | Screen | Schools › Overview | School tab › How parents paid | No | `schools/overview.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` |
| Owing by how late, and who owes the most | Screen | Schools › Overview › Aging, Top debtors | School tab › Owing, by how late, Owing the most | Type "who owes" | `schools/overview.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/school_tab#SchoolTab` `chat:school.debtors` |
| Needs you: cash waiting for a second person, and reminders said by voice and not sent | Screen | No | School tab › Needs you | No | `schools/overview.md` | To do | `phone:school/school_tab#SchoolTab` `phone:voice/voice_school#VoiceRemindersPage` |
| See today's collections, by how they were paid | Action | No | No | Type "today's collections", or School › Today's collections | `schools/overview.md` | To do | `chat:school.today` |

## The daily close

The check Taskiem makes of each day's school money, after midnight, and how to fix what does not add up.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The day's close: what came in, how it was matched and whether it reconciles | Screen | Schools › Overview › The daily close, Open | School tab › This term › The day's close | No | `schools/daily-close.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/close_page#CloseDayPage` `phone:school/close_page#_CloseDayPageOpen` |
| Look back at the closes of earlier days | Action | Schools › Overview › The daily close, the list | No: the last close only | No | `schools/daily-close.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` |
| Close yesterday now | Action | Schools › Overview › The daily close | The day's close, at the foot (Close yesterday now, or Close Tuesday again) | No | `schools/daily-close.md` | To do | `api:POST /v1/schools/close` `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/close_page#CloseDayPage` |
| Fix it: go to the payment, claim or invoice that does not add up | Action | Schools › Overview › The daily close, Fix it | The day's close › To fix | No | `schools/daily-close.md` | To do | `web:pages/SchoolOverview#SchoolOverviewPage` `phone:school/close_page#_CloseDayPageOpen` |
| A close is taken once a day, after midnight, and looks back at most a year | Limit | Schools › Overview › The daily close | The day's close | No | `schools/daily-close.md` | To do | `engine/schools/close.go` `api:POST /v1/schools/close` |

## Students

Adding students, finding them, and changing their class or status.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The list of students, by class | Screen | Schools › Students | School › Students | Type "show me students in JSS 1", or School › Students | `schools/students.md` | To do | `route:/schools` `web:pages/Schools#StudentList` `phone:school/students_page#StudentsPage` `phone:school/students_page#_StudentsPageOpen` `chat:school.students` |
| How many students are in a class | Action | Schools › Classes and terms | School › Classes, terms and fees | Type "how many students are in JSS 2" | `schools/students.md` | To do | `api/chat_school_said.go` `route:/schools/classes` `phone:school/school_setup#TermsPage` |
| Find a student: search by name or admission number | Action | Schools › Students, Search | Students, the search box | No | `schools/students.md` | To do | `web:pages/Schools#StudentList` `phone:school/students_page#_StudentsPageOpen` |
| Show one class only (Class) | Setting | Schools › Students | Students, the class filter | No | `schools/students.md` | To do | `web:pages/Schools#StudentList` `phone:school/students_page#_StudentsPageOpen` |
| Show Active, Everyone, Withdrawn or Graduated students (Status) | Setting | Schools › Students | Students, the chips | No | `schools/students.md` | To do | `web:pages/Schools#StudentList` `phone:school/students_page#_StudentsPageOpen` |
| Show names | Setting | Schools › Students | No: names show if you may see them | No | `schools/students.md` | To do | `web:pages/Schools#StudentList` |
| Add a student: name, admission number, class, date of birth | Action | Schools › Students › Add a student | Students › Add a student | No | `schools/students.md` | To do | `route:/schools/students/new` `web:pages/Schools#SchoolStudentNew` `phone:school/students_page#AddStudentSheet` `api:POST /v1/schools/students` |
| Their family: a guardian's name, phone, email and relationship, as the student is added | Action | Add a student › Their family | Add a student › Guardian | No | `schools/students.md` | To do | `web:pages/Schools#GuardianFields` `phone:school/students_page#AddStudentSheet` `api:POST /v1/schools/students` |
| Pick a guardian from the phones saved on your phone | Action | No | Add a student › Pick a saved phone | No | `schools/students.md` | To do | `phone:school/students_page#AddStudentSheet` |
| A guardian's phone belongs to one family: adding a second child with the same phone is refused, so bring brothers and sisters in with a file | Limit | Add a student | Add a student | No | `schools/students.md` | To do | `engine/schools/families.go` `api:POST /v1/schools/students` `api:POST /v1/schools/students/import` |
| An admission number is used once, and has at most 40 letters, digits and / _ . - | Limit | Add a student | Add a student | No | `schools/students.md` | To do | `engine/schools/students.go` `api:POST /v1/schools/students` |
| A student's page: their class, family, fees, receipts, reminders, clearance and class history | Screen | Schools › Students, a student | Students, a student | No | `schools/students.md` | To do | `route:/schools/students/:id` `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#StudentPage` `phone:school/students_page#_StudentPageOpen` |
| Show personal details on a student's page | Setting | A student's page | No: they show if you may see them | No | `schools/students.md` | To do | `web:pages/Schools#SchoolStudentPage` |
| Move a student to another class | Action | A student's page › Move to | A student's page › More › Move to another class | No | `schools/students.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api:PATCH /v1/schools/students/{id}` |
| Change a student's status: Active, Withdrawn or Graduated | Action | A student's page › Status | A student's page › More › Change the status | No | `schools/students.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api:PATCH /v1/schools/students/{id}` |
| Class history: the class a student was in, term by term | Screen | A student's page › Class history | A student's page › Class history | No | `schools/students.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| See a student's balance and last payment | Action | A student's page › Fees | A student's page, at the top | Type "balance Ada Obi", or School › A student's balance | `schools/students.md` | To do | `chat:school.balance` `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_StudentPageOpen` |
| Correct a student's name, admission number or date of birth, or put them in another family | Action | No | No | No | `schools/students.md` | To do | `api:PATCH /v1/schools/students/{id}` |

## Bringing students in from a file

Adding or updating many students and their guardians at once from a CSV file.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Import students from a CSV file | Action | Schools › Students › Import students | Students › Import students | No | `schools/import-students.md` | To do | `route:/schools/import` `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` `api:POST /v1/schools/students/import` |
| Check the file: who is added, who is updated and how the families are grouped | Action | Import students › Check before saving | Import students › To add, To update, Families | No | `schools/import-students.md` | To do | `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` |
| Save the students in the file | Action | Import students › Save 40 students | Import students › Save 40 students | No | `schools/import-students.md` | To do | `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` `api:POST /v1/schools/students/import` |
| Lines to put right in the file: nothing is saved until every line is good | Limit | Import students, the list of lines | Import students › What to fix | No | `schools/import-students.md` | To do | `web:pages/Schools#SchoolImport` `phone:school/school_setup#ImportStudentsPage` `engine/schools/importcsv.go` |
| At most 5,000 lines, or 5 MB, in one file | Limit | Import students | Import students | No | `schools/import-students.md` | To do | `engine/schools/importcsv.go` `api:POST /v1/schools/students/import` |

## Families and guardians

Who pays for which children, and sending a family the link to its own page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The list of families: guardians and their children | Screen | Schools › Families | No: each student's page has their family | No | `schools/families.md` | To do | `route:/schools/families` `web:pages/Schools#SchoolFamilies` |
| Show names and phones | Setting | Schools › Families | No | No | `schools/families.md` | To do | `web:pages/Schools#SchoolFamilies` |
| A student's family: guardians, brothers and sisters | Screen | A student's page › Family | A student's page › Family | No | `schools/families.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| Send a family the link to its page | Action | Schools › Families, or a student's page › Send a link | A student's page › Send the family page link | No | `schools/families.md` | To do | `web:pages/Schools#SchoolFamilies` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/families/{id}/link` |
| Family page links: Days a link works ("Their page link lasts" on the phone, 1 to 30 days) | Setting | Settings › Schools › Family page links | School settings › Families › Their page link lasts | No | `schools/families.md` | To do | `web:pages/SchoolFamily#FamilyLinkDays` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| A new link to the family page | Message | Sent to the guardians on WhatsApp or Telegram, or by SMS | Sent to the guardians on WhatsApp or Telegram, or by SMS | Sent to the guardians on WhatsApp or Telegram | `schools/families.md` | To do | `whatsapp:taskiem_family_link` `api:POST /v1/schools/families/{id}/link` |
| A family has at most 6 guardians | Limit | Import students | Import students | No | `schools/families.md` | To do | `engine/schools/families.go` |
| Add a family by itself, or add, change or remove a guardian | Action | No | No | No | `schools/families.md` | To do | `api:POST /v1/schools/families` `api:POST /v1/schools/families/{id}/guardians` `api:PUT /v1/schools/families/{id}/guardians/{guardian}` `api:DELETE /v1/schools/families/{id}/guardians/{guardian}` |

## The family's own page

What a parent sees when they open the link from the school, and what they can do there.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The family page: each child's balance, invoices, account number, receipts and results | Screen | The link the school sends | The link the school sends | The link the school sends | `schools/family-page.md` | To do | `public:family` |
| Pay a child's fees by transfer to their account number, or open the invoice to pay it by transfer or card | Action | The family page › Account number, Pay this invoice by transfer or card | The same page | No | `schools/family-page.md` | To do | `public:family` |
| Tell the school I have paid some other way | Action | The family page › I have paid some other way | The same page | No | `schools/family-page.md` | To do | `public:family` |
| Ask for a payment plan: up to six instalments with dates, and a message | Action | The family page › Ask for a payment plan | The same page | No | `schools/family-page.md` | To do | `public:family` |
| See a child's result and open the report card | Action | The family page › Results | The same page | No | `schools/family-page.md` | To do | `public:family` |
| A held result: ready, but see the bursar until the fees are cleared | Message | The family page › Results | The same page | No | `schools/family-page.md` | To do | `public:family` |
| This link has expired: Send me a new link | Action | The page an old link opens | The same page | The new link comes on WhatsApp or Telegram | `schools/family-page.md` | To do | `public:familyexpired` `whatsapp:taskiem_family_link` |
| A payment told to the school is dated within the last year, with a reference of at most 80 characters and a note of at most 500 | Limit | The family page | The same page | No | `schools/family-page.md` | To do | `engine/schools/claims.go` `public:family` |
| One payment plan request at a time for a child | Limit | The family page | The same page | No | `schools/family-page.md` | To do | `engine/schools/claims.go` `public:family` |

## Classes, sessions and terms

Setting up the school's classes, its sessions and its terms, and starting a term.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Classes and terms ("Classes, terms and fees" on the phone) | Screen | Schools › Classes and terms | School › Classes, terms and fees | No | `schools/classes-and-terms.md` | To do | `route:/schools/classes` `phone:school/school_setup#TermsPage` `phone:school/school_setup#_TermsPageOpen` |
| Add a class: Name, Arm (optional), and its Order (the order classes go up in) | Action | Classes and terms › Classes | Classes, terms and fees › Add › A class | No | `schools/classes-and-terms.md` | To do | `web:pages/Schools#AddClass` `phone:school/school_setup#_AddSheet` `api:POST /v1/schools/classes` |
| Add a session, such as 2026/2027 | Action | Classes and terms › Session | Classes, terms and fees › Add › A session | No | `schools/classes-and-terms.md` | To do | `web:pages/Schools#AddSession` `phone:school/school_setup#_AddSheet` `api:POST /v1/schools/sessions` |
| Add a term: its name, when it Starts and Ends, and Fees due | Action | Classes and terms, under the session | Classes, terms and fees › Add › A term | No | `schools/classes-and-terms.md` | To do | `web:pages/Schools#AddTerm` `phone:school/school_setup#_AddSheet` `api:POST /v1/schools/sessions/{id}/terms` |
| Start a term: every active student is enrolled in their class | Action | Classes and terms › Start… › Start now | Classes, terms and fees › Start term | No | `schools/classes-and-terms.md` | To do | `route:/schools/classes` `phone:school/school_setup#_TermsPageOpen` `api:POST /v1/schools/terms/{id}/start` |
| Change a term's name, dates or the day fees are due | Action | No | Classes, terms and fees, a term › Change | No | `schools/classes-and-terms.md` | To do | `phone:school/school_setup#_TermPage` `phone:school/school_setup#_AddSheet` `api:PUT /v1/schools/terms/{id}` |
| Ends the session: this term is the session's last | Setting | Classes and terms, the button on the term | Classes, terms and fees, a term › Ends the session | No | `schools/classes-and-terms.md` | To do | `route:/schools/classes` `phone:school/school_setup#_EndsSession` `api:PUT /v1/schools/terms/{id}` |
| A term's own page | Screen | No: its links are on Classes and terms | Classes, terms and fees, a term | No | `schools/classes-and-terms.md` | To do | `phone:school/school_setup#_TermPage` |
| A past term can be read but not changed | Limit | Classes and terms | Classes, terms and fees | No | `schools/classes-and-terms.md` | To do | `engine/schools/terms.go` `api:PUT /v1/schools/terms/{id}` |
| Fees are due by the end of the term | Limit | Classes and terms › Add a term | Classes, terms and fees › A term | No | `schools/classes-and-terms.md` | To do | `engine/schools/terms.go` `api:POST /v1/schools/sessions/{id}/terms` |
| A class's name has at most 60 characters and its arm at most 20 (40 and 10 on the phone) | Limit | Classes and terms › Add a class | Classes, terms and fees › A class | No | `schools/classes-and-terms.md` | To do | `engine/schools/classes.go` `phone:school/school_setup#_AddSheet` |
| Rename or remove a class, or remove a term that has not started | Action | No | No | No | `schools/classes-and-terms.md` | To do | `api:PUT /v1/schools/classes/{id}` `api:DELETE /v1/schools/classes/{id}` `api:DELETE /v1/schools/terms/{id}` |

## Moving students up at the end of the session

Promoting every class once the session ends, and the students who do otherwise.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Promotion at the end of a session | Screen | Classes and terms › Promotion at the end of the session | Classes, terms and fees › Promotion | No | `schools/promotion.md` | To do | `route:/schools/sessions/:id/promotion` `web:pages/Schools#SchoolPromotionPage` `phone:school/school_setup#PromotionPage` `phone:school/school_setup#_PromotionPageOpen` |
| What happens to each student: Move up, Repeat the class, Leaving the school or Graduate | Setting | Promotion › At the end of the session | Promotion › Exceptions (Move up, Repeat, Leave, Graduate) | No | `schools/promotion.md` | To do | `web:pages/Schools#SchoolPromotionPage` `phone:school/school_setup#_PromotionPageOpen` |
| Promote the session's students | Action | Promotion › Promote… | Promotion, at the foot | No | `schools/promotion.md` | To do | `api:POST /v1/schools/sessions/{id}/promotion` `web:pages/Schools#SchoolPromotionPage` `phone:school/school_setup#_PromotionPageOpen` |
| A session is promoted once, before the next session's first term starts, and it can't be undone | Limit | Promotion | Promotion | No | `schools/promotion.md` | To do | `engine/schools/promotion.go` `api:POST /v1/schools/sessions/{id}/promotion` |

## Setting the term's fees

What each class pays in a term, item by item.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A term's fees, class by class | Screen | Classes and terms › Fees | Classes, terms and fees › Fees | No | `schools/term-fees.md` | To do | `route:/schools/terms/:id/fees` `web:pages/SchoolFees#SchoolTermFees` `phone:school/school_setup#ClassFeesPage` `phone:school/school_setup#_ClassFeesPageOpen` |
| Add, change or remove a fee item: Item and Amount | Action | Fees › Add an item, Remove | Fees › Add an item, or tap one; Remove this item | No | `schools/term-fees.md` | To do | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ItemSheet` |
| Kind: Required or Optional ("Who pays it: Every student or Optional" on the phone) | Setting | Fees, the item's row | Fees, the item | No | `schools/term-fees.md` | To do | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ItemSheet` |
| Collected for: money the school passes on, such as WAEC | Setting | Fees, the item's row | Fees, the item | No | `schools/term-fees.md` | To do | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ItemSheet` |
| Save a class's fees (invoices still in draft change with them) | Action | Fees › Save | Fees, at the foot | No | `schools/term-fees.md` | To do | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ClassFeesPageOpen` `api:PUT /v1/schools/terms/{id}/fees/{class}` |
| Copy the fees of last term, or of another class | Action | Fees › Copy from | Fees › Start from other fees | No | `schools/term-fees.md` | To do | `web:pages/SchoolFees#FeesEditor` `phone:school/school_setup#_ClassFeesPageOpen` `api:POST /v1/schools/terms/{id}/fees/{class}/copy` |
| At most 40 fee items for a class, each name at most 80 characters and who it is collected for at most 60 | Limit | Fees | Fees | No | `schools/term-fees.md` | To do | `engine/schools/fees.go` `web:pages/SchoolFees#FeesEditor` |

## Invoicing the term

Making every student's invoice for the term, checking them and sending them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A term's invoices | Screen | Classes and terms › Invoices | Classes, terms and fees › Invoices | No | `schools/invoice-the-term.md` | To do | `route:/schools/terms/:id/invoices` `web:pages/SchoolFees#SchoolTermInvoices` `phone:school/school_setup#TermInvoicesPage` |
| Show one status only: Draft, Sent, Part-paid, Overdue, Paid (and Void on the web) | Setting | Invoices › Status | Invoices, the chips | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#SchoolTermInvoices` `phone:school/school_setup#TermInvoicesPage` |
| Show one class's invoices | Setting | Invoices › Class | No | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#SchoolTermInvoices` |
| Check what invoicing the term will do: how many, how much, and who is left out and why | Action | Invoices › Check what invoicing the term will do | Invoice the term › Not in this | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` |
| Keep the invoices as drafts, or send them now by SMS and email | Setting | Invoices, the plan (drafts unless changed) | Invoice the term › Then: Send now or Keep as drafts (Send now unless changed) | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` |
| Invoice the term | Action | Invoices › Invoice the students | Classes, terms and fees, a term › Invoice the term | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` `api:POST /v1/schools/terms/{id}/invoice` |
| Send the drafts of a term's invoices | Action | Invoices › Send the drafts | No: each draft is sent from its own page | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#InvoiceTheTerm` `api:POST /v1/schools/terms/{id}/invoice` |
| The term's invoice to the family | Message | By SMS and email, as it is sent | By SMS and email, as it is sent | No | `schools/invoice-the-term.md` | To do | `api:POST /v1/schools/terms/{id}/invoice` `engine/schools/invoiceterm.go` |
| Only the current term is invoiced, and each student once | Limit | Invoices | Invoice the term | No | `schools/invoice-the-term.md` | To do | `engine/schools/invoiceterm.go` `api:POST /v1/schools/terms/{id}/invoice` |
| A student with no guardian to send to, or no fees, or a discount waiting, is left out | Limit | Invoices, the plan | Invoice the term › Not in this | No | `schools/invoice-the-term.md` | To do | `web:pages/SchoolFees#InvoiceTheTerm` `phone:school/school_setup#InvoiceTermSheet` |

## Optional items and discounts

What one student pays differently: extra items they take, and discounts that stand every term.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A student's fees this term: each line, the total and the invoice | Screen | A student's page › Fees | A student's page, the fees | No | `schools/discounts-and-options.md` | To do | `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_StudentPageOpen` |
| Optional items this term: which ones the student takes | Setting | A student's page › Fees › Optional items this term | A student's page › Optional items | No | `schools/discounts-and-options.md` | To do | `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_OptionsSheet` `api:PUT /v1/schools/students/{id}/options` |
| Give a discount: Sibling, Staff child, Scholarship, Hardship or Other | Action | A student's page › Fees › Standing discounts | A student's page › Discounts › Give a discount | No | `schools/discounts-and-options.md` | To do | `web:pages/SchoolFees#AddDiscount` `phone:school/students_page#_DiscountsSheet` `api:POST /v1/schools/students/{id}/discounts` |
| A discount as a percent of the school's own fees, or an amount in naira | Setting | Give the discount › As | Give a discount | No | `schools/discounts-and-options.md` | To do | `web:pages/SchoolFees#AddDiscount` `phone:school/students_page#_DiscountsSheet` |
| The reason for a discount, at most 200 characters | Limit | Give the discount › Reason | Give a discount › Reason | No | `schools/discounts-and-options.md` | To do | `web:pages/SchoolFees#AddDiscount` `phone:school/students_page#_DiscountsSheet` `engine/schools/fees.go` |
| End a discount | Action | A student's page › Fees › End | A student's page › Discounts › End | No | `schools/discounts-and-options.md` | To do | `web:pages/SchoolFees#StudentFeesPanel` `phone:school/students_page#_DiscountsSheet` `api:DELETE /v1/schools/students/{id}/discounts/{discount}` |

## When a second person must approve

Cash and discounts over the school's amount wait for someone else to approve them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cash threshold: a second person at or above an amount, or none needed ("Cash at or above" on the phone; 0 means every posting waits) | Setting | Settings › Schools › Cash threshold | School settings › A second person › Cash at or above | No | `schools/second-person.md` | To do | `web:pages/Schools#CashThreshold` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| Discount threshold: the amount from which a discount waits ("Discounts at or above" on the phone; 0 or empty means none waits) | Setting | Settings › Schools › Discount threshold | School settings › A second person › Discounts at or above | No | `schools/second-person.md` | To do | `web:pages/Schools#DiscountThreshold` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| Cash and discounts waiting for a second person | Screen | Approvals › School postings and discounts; and the Taskiem chat, as a card | School › Payments and cash › Waiting; and the Taskiem chat, as a card | Type "approvals" on WhatsApp or Telegram | `schools/second-person.md` | To do | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#PaymentsPage` `api/whatsapp_school_approvals.go` |
| Approve a waiting payment or discount | Action | Approvals › Approve | Payments and cash, the row › Approve | Tap Approve on the request, on WhatsApp or Telegram | `schools/second-person.md` | To do | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#SchoolApproveSheet` `api:POST /v1/schools/approvals/{id}` |
| Decline a waiting payment or discount, saying why | Action | Approvals › Decline | Payments and cash, the row › Decline | Tap Decline on the request, on WhatsApp or Telegram | `schools/second-person.md` | To do | `web:pages/Approvals#SchoolRequests` `phone:school/school_money#SchoolApproveSheet` `api:POST /v1/schools/approvals/{id}` |
| A payment or discount is waiting for you | Message | The Taskiem chat, as a card | The Taskiem chat, as a card | WhatsApp or Telegram, with Approve and Decline | `schools/second-person.md` | To do | `api/whatsapp_school_approvals.go` |
| Your payment or discount was approved, or declined and why | Message | The bell | No | No | `schools/second-person.md` | To do | `bell:engine/schools/cash#tellRequester` |
| The person who asked can't decide their own request, and it is decided once | Limit | Approvals | Payments and cash | WhatsApp or Telegram | `schools/second-person.md` | To do | `engine/schools/cash.go` `api:POST /v1/schools/approvals/{id}` |

## Students' account numbers

Giving every student their own account number, so transfers are matched by themselves.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Issuing connection: the service that gives students their account numbers | Setting | Settings › Schools › Students' account numbers | No: School settings › Issued by only shows it | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#IssuingSettings` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| Wallet the numbers pay into | Setting | Settings › Schools › Students' account numbers | No | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#IssuingSettings` `api:PUT /v1/settings/schools` |
| Create the school's wallet: what it holds, the business email and the director's BVN | Action | Settings › Schools › Create the school's wallet | No: done on the web | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#CreateWallet` `api:POST /v1/settings/schools/wallet` |
| When a student's account takes more than their own fees, count the rest towards their brothers' and sisters' fees, oldest first ("Siblings share credit" on the phone) | Setting | Settings › Schools › Students' account numbers | School settings › Families › Siblings share credit | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#IssuingSettings` `phone:school/school_setup#_SchoolSettingsPageOpen` `api:PUT /v1/settings/schools` |
| What each service can do, needs and charges | Screen | Settings › Schools › What each can do | No | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#IssuingSettings` |
| Issue account numbers to every student who has none | Action | Schools › Account numbers › Check who gets one, then Issue | School settings › Issued by › Issue account numbers | No | `schools/account-numbers.md` | To do | `route:/schools/accounts` `phone:school/school_setup#AccountNumbersPage` `phone:school/school_setup#_AccountNumbersPageOpen` `api:POST /v1/schools/accounts/issue` |
| Who cannot have one yet and why, who is waiting on the bank, and who failed | Screen | Schools › Account numbers | Account numbers › To issue now, Waiting on the bank, Cannot yet | No | `schools/account-numbers.md` | To do | `route:/schools/accounts` `phone:school/school_setup#_AccountNumbersPageOpen` |
| Issue one student's account number, or try again | Action | A student's page › Account number › Issue the account number | A student's page › Issue | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/students/{id}/account` |
| A parent's BVN or NIN, which Flutterwave needs for an account number | Setting | A student's page › Account number | No | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#StudentAccountPanel` `api:POST /v1/schools/students/{id}/account` |
| Copy a student's account number | Action | A student's page › Copy | A student's page, the account number | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` |
| Show the account's name | Setting | A student's page › Account number | No: the name shows if you may see it | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#StudentAccountPanel` |
| Send the account number to the family | Action | A student's page › Send the account number to the family | A student's page › Send to the family | No | `schools/account-numbers.md` | To do | `web:pages/SchoolAccountParts#StudentAccountPanel` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/students/{id}/account/send` |
| A child's account number, bank and the name on it | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/account-numbers.md` | To do | `whatsapp:taskiem_account_number` `api:POST /v1/schools/students/{id}/account/send` |
| At most 500 account numbers in one batch, one batch at a time | Limit | Schools › Account numbers | Account numbers | No | `schools/account-numbers.md` | To do | `engine/schools/accounts.go` `api:POST /v1/schools/accounts/issue` |
| Paystack gives one account per email, so each child needs a guardian's email no brother or sister uses | Limit | Account numbers, who cannot have one yet | Account numbers › Cannot yet | No | `schools/account-numbers.md` | To do | `engine/schools/accounts.go` |

## Payments at the desk

Recording cash, transfers and POS taken at the school, and seeing what was posted.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payments posted at the desk ("Payments and cash" on the phone) | Screen | Schools › Payments | School › Payments and cash | School › Record a payment | `schools/payments.md` | To do | `route:/schools/payments` `web:pages/SchoolPayments#SchoolPaymentsPage` `phone:school/school_money#PaymentsPage` `chat:school.pay` |
| Record a payment for a student: Student, Amount, How it was paid | Action | Schools › Payments › Post a payment | A student's page › Record cash | Type "Ada Obi paid 120k cash for school fees" | `schools/payments.md` | To do | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` `api:POST /v1/schools/payments` `chat:school.pay` |
| How it was paid: Cash, Transfer, POS or Other | Setting | Post a payment | Record a payment | It is in the words, or it asks | `schools/payments.md` | To do | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` |
| Date paid (any day up to today on the web; Today or Yesterday on the phone) | Setting | Post a payment › Date paid | Record a payment › Paid | No | `schools/payments.md` | To do | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` |
| A note on a payment, at most 200 characters | Limit | Post a payment › Note | Record a payment › Note | No | `schools/payments.md` | To do | `web:pages/SchoolPayments#PostPayment` `phone:school/school_money#CashSheet` `engine/schools/cash.go` |
| Show All, Waiting, Posted or Declined payments | Setting | Schools › Payments › Show | Payments and cash, the chips | No | `schools/payments.md` | To do | `web:pages/SchoolPayments#SchoolPaymentsPage` `phone:school/school_money#PaymentsPage` |
| One payment as it stands: posted, declined, or who it waits for | Screen | Schools › Payments, its row | School › Payments and cash, the payment | No | `schools/payments.md` | To do | `phone:school/school_money#SchoolPaymentSheet` |

## Receipts

The numbered receipt made for every payment, and checking that one is genuine.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Find a receipt by its number, or see the latest | Screen | Schools › Receipts | School › Receipts | No | `schools/receipts.md` | To do | `route:/schools/receipts` `phone:school/school_money#ReceiptsPage` |
| Open or share a receipt as a PDF | Action | Receipts › Open PDF | Receipts, the PDF | No | `schools/receipts.md` | To do | `route:/schools/receipts` `phone:school/school_money#ReceiptsPage` |
| A student's receipts | Screen | A student's page › Receipts | A student's page › Receipts | No | `schools/receipts.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| A receipt that was voided, and why | Screen | Receipts | Receipts | No | `schools/receipts.md` | To do | `route:/schools/receipts` `phone:school/school_money#ReceiptsPage` |
| A receipt to the family for each payment | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/receipts.md` | To do | `engine/schools/receipts.go` `whatsapp:taskiem_receipt` |

## Who owes, and reminding them

The families who still owe, by how late they are, and sending them a reminder.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who owes, by how late ("Debtors" on the web, "Debtors and reminders" on the phone) | Screen | Schools › Debtors | School › Debtors and reminders | Type "who owes in JSS 2", or School › Who owes, by how late | `schools/debtors-and-reminders.md` | To do | `route:/schools/debtors` `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#DebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` `chat:school.debtors` |
| Show one age only: not yet due, 0 to 7, 7 to 14, 14 to 30 or over 30 days | Setting | Debtors, the figures at the top | Debtors, the columns | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Show one class's debtors | Setting | Debtors › Class | Debtors, the class filter | Type "who owes in JSS 2" | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Show everyone, or those with a promise, a missed promise, a plan, a plan behind, or neither | Setting | Debtors › Show | Debtors, the chips | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Show names of debtors | Setting | Debtors › Show names | No: names show if you may see them | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` |
| Download the debtors as a spreadsheet | Action | Debtors › Download CSV | Debtors › Share as a spreadsheet | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| Choose who to remind | Action | Debtors, tick them, or Select the first | Debtors, tick them | Name them: a family, a student or a class | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#DebtorRow` `phone:school/school_chasing#_DebtorsPageOpen` |
| Send a fee reminder: 1 gentle, 2 firmer or 3 final | Action | Debtors › Send reminder | Debtors › Send, or a student's page › Remind | Type "remind the Okafors" or "remind JSS 2A", then yes; or School › Remind about fees | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#RemindSheet` `api:POST /v1/schools/reminders` `chat:school.remind` |
| Remind families by voice, and send later what was not sent | Action | No | School tab › Needs you › Reminders not sent | Say "remind parents that owe fees" | `schools/debtors-and-reminders.md` | To do | `phone:voice/voice_school#VoiceRemindersPage` `api/chat_school_said.go` |
| A fee reminder: the balance, when it was due and the account number | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/debtors-and-reminders.md` | To do | `whatsapp:taskiem_fee_reminder` `api:POST /v1/schools/reminders` |
| At most 50 students in one send | Limit | Debtors | Debtors | Yes, when a whole class is reminded | `schools/debtors-and-reminders.md` | To do | `engine/schools/chasing.go` `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` |
| A family gets the same reminder once a day, and none while a promise or a plan is being kept | Limit | Debtors, what came of the send | Debtors, what came of the send | Said as it is read back | `schools/debtors-and-reminders.md` | To do | `engine/schools/chasing.go` `api:POST /v1/schools/reminders` |
| Reminder wording: your own words for 1 Gentle, 2 Firmer and 3 Final | Setting | Settings › Schools › Reminder wording | School settings › Reminders | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#ReminderWording` `phone:school/school_setup#_WordingSheet` `api:PUT /v1/settings/schools` |
| Words the reminder fills in: balance, child, account number, due date and link | Setting | Settings › Schools › Reminder wording | School settings › Reminders | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#ReminderWording` `phone:school/school_setup#_WordingSheet` |
| Go back to the usual words of a reminder | Action | Settings › Schools › Reminder wording | School settings › Reminders › Use the default words | No | `schools/debtors-and-reminders.md` | To do | `web:pages/SchoolDebtors#ReminderWording` `phone:school/school_setup#_WordingSheet` |
| A reminder's wording has at most 600 characters | Limit | Settings › Schools › Reminder wording | School settings › Reminders (the box says 1,000) | No | `schools/debtors-and-reminders.md` | To do | `engine/schools/chasing.go` `phone:school/school_setup#_WordingSheet` |

## Promises to pay

Writing down when a family says it will pay, and what happens on the day.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record a promise: the day they will pay by, and a note | Action | Debtors, or a student's page › Chasing › Record a promise | A student's page › A promise | No | `schools/promises.md` | To do | `web:pages/SchoolDebtors#PromiseForm` `phone:school/school_chasing#PromiseSheet` `api:POST /v1/schools/students/{id}/promise` |
| Withdraw a promise | Action | A student's page › Chasing › Withdraw | A student's page › Chasing › Withdraw | No | `schools/promises.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api:POST /v1/schools/promises/{id}/withdraw` |
| Check promises and plans now | Action | Debtors › Check promises and plans now | Debtors › Check promises and plans now | No | `schools/promises.md` | To do | `web:pages/SchoolDebtors#SchoolDebtorsPage` `phone:school/school_chasing#_DebtorsPageOpen` `api:POST /v1/schools/chasing/check` |
| Chasing: a student's balance, promises, plan and the reminders sent | Screen | A student's page › Chasing | A student's page › Chasing | No | `schools/promises.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` |
| A promise to pay was missed | Message | The bell | No | No | `schools/promises.md` | To do | `bell:engine/schools/promises#checkPromises` |
| One open promise for a student, at most a year ahead, with a note of at most 300 characters | Limit | Record a promise | A promise | No | `schools/promises.md` | To do | `engine/schools/promises.go` `web:pages/SchoolDebtors#PromiseForm` |

## Payment plans

A family's request to pay in parts: approving it, declining it, and what happens when a part is missed.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payment plans a family has asked for or is on | Screen | A student's page › Payment plans | A student's page › Chasing › Look | No | `schools/payment-plans.md` | To do | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` |
| Approve a payment plan | Action | A student's page › Payment plans › Approve… | Approve the plan | No | `schools/payment-plans.md` | To do | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` `api:POST /v1/schools/plans/{id}` |
| Change the parts before approving: any amounts and dates on the web; 2, 3 or 4 parts on the phone | Setting | Approve… › the instalments | In how many parts | No | `schools/payment-plans.md` | To do | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` |
| Decline a payment plan, saying why | Action | A student's page › Payment plans › Decline… | Decline, with a note to the family | No | `schools/payment-plans.md` | To do | `web:pages/SchoolFamily#PlanCard` `phone:school/school_chasing#PlanSheet` `api:POST /v1/schools/plans/{id}` |
| At most 6 instalments, in date order, within two years | Limit | Payment plans | The plan | No | `schools/payment-plans.md` | To do | `engine/schools/claims.go` `web:pages/SchoolFamily#PlanCard` |
| Your payment plan was approved, with its dates, or declined | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/payment-plans.md` | To do | `whatsapp:taskiem_plan_decision` `api:POST /v1/schools/plans/{id}` |
| Payment plan grace: Days of grace after an instalment's day ("Grace on a plan's instalment" on the phone, 0 to 60) | Setting | Settings › Schools › Payment plan grace | School settings › Families › Grace on a plan's instalment | No | `schools/payment-plans.md` | To do | `web:pages/SchoolDebtors#PlanGrace` `phone:school/school_setup#_NumberSheet` `api:PUT /v1/settings/schools` |
| A payment plan instalment was missed | Message | The bell | No | No | `schools/payment-plans.md` | To do | `bell:engine/schools/plans#checkPlans` |

## When a family says it paid

What to do with a payment a parent told the school about on their family page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payments the family says it made | Screen | A student's page, and Invoices › To match › Families say they paid | A student's page › The family says it paid, and To match | No | `schools/families-say-they-paid.md` | To do | `web:pages/SchoolFamily#ClaimRow` `phone:school/students_page#_StudentPageOpen` |
| Dismiss what they said, saying why | Action | The payment they told you of › Dismiss | Dismiss what they said? | No | `schools/families-say-they-paid.md` | To do | `web:pages/SchoolFamily#ClaimRow` `phone:school/claims#DismissClaimSheet` `api:POST /v1/schools/claims/{id}/resolve` |
| Money that may be theirs, marked as not for an invoice: Undo that and match it | Action | The payment they told you of › Undo | The payment they told you of › Undo | No | `schools/families-say-they-paid.md` | To do | `web:pages/SchoolFamily#ClaimRow` `mobile/lib/school/claims.dart` |
| The reason for dismissing has at most 300 characters | Limit | Dismiss | Dismiss what they said? | No | `schools/families-say-they-paid.md` | To do | `engine/schools/claims.go` `phone:school/claims#DismissClaimSheet` |

## When a customer says they paid

A customer who paid an invoice outside Taskiem: confirming it, or telling them it has not come. For every business, not only schools.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Confirm a payment a customer says they made; change how much, how and when, and say which money it is | Action | The invoice, They say they paid, Confirm received; or the card in your chat with a linked business | The invoice, They say they paid; or the card in your chat with them, Confirm received | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#ConfirmClaimSheet` `web:pages/ConfirmClaim#ConfirmClaimSheet` `web:pages/ConfirmClaim#ConfirmClaimForm` `api:POST /v1/invoices/{id}/claims/{claim}/confirm` |
| Use money already waiting in To match for it, or record it apart | Setting | No | Confirm payment › Use this payment, Record it apart | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#ConfirmClaimSheet` |
| Tell the customer you didn't get it | Action | The invoice, They say they paid; or the card in your chat with a linked business | The invoice, They say they paid; or the card in your chat with them, I didn't get it | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#DeclineClaimSheet` `api:POST /v1/invoices/{id}/claims/{claim}/decline` |
| Tell a business you paid its invoice another way: Transfer, Cash or Other (a linked business does it on its bill) | Action | Only a linked business: Bills, the bill, Paid outside Taskiem | The business's chat, the invoice's card, I paid another way; a linked business: the bill, Paid outside Taskiem | No | `invoices/they-say-they-paid.md` | Written | `phone:chat/claims#PaidAnotherWaySheet` |

## Exam clearance

Which students may sit exams because their fees are paid, and letting one through who still owes.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who is cleared for exams and who is not | Screen | Schools › Clearance | School › Clearance | Type "who is not cleared in JSS 2", or School › Clearance | `schools/clearance.md` | To do | `route:/schools/clearance` `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#ClearancePage` `phone:school/school_clearance#_ClearancePageOpen` `chat:school.clear` |
| Whether one student is cleared, and why | Screen | A student's page › Clearance | A student's page › Clearance | Type "is Ike Okafor cleared for exams" | `schools/clearance.md` | To do | `web:pages/Schools#SchoolStudentPage` `phone:school/students_page#_StudentPageOpen` `api/chat_school_said.go` |
| Look at another term's clearance (Term) | Setting | Clearance › Term | No: the current term only | No | `schools/clearance.md` | To do | `web:pages/SchoolClearance#SchoolClearancePage` |
| Show one class's clearance | Setting | Clearance › Class | Clearance, the class filter | Type "who is not cleared in JSS 2" | `schools/clearance.md` | To do | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` |
| Show Not cleared, Cleared or Everyone | Setting | No: each class lists both | Clearance, the chips | No | `schools/clearance.md` | To do | `phone:school/school_clearance#_ClearancePageOpen` |
| Show names on the clearance list | Setting | Clearance › Show names | No: names show if you may see them | No | `schools/clearance.md` | To do | `web:pages/SchoolClearance#SchoolClearancePage` |
| Download the clearance list as a spreadsheet | Action | Clearance › Download CSV | Clearance › Share as a spreadsheet | No | `schools/clearance.md` | To do | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` |
| Clear by override: let a student through who still owes, with a reason | Action | Clearance, or a student's page › Clear by override | Clearance, or a student's page › Clear | No: asked to, it says where | `schools/clearance.md` | To do | `web:pages/SchoolClearance#OverrideForm` `phone:school/school_clearance#OverrideSheet` `api:POST /v1/schools/students/{id}/clearance-override` |
| The day a clearance ends (the end of the term when empty) | Setting | Clear by override › Ends on | Clear by override › Until | No | `schools/clearance.md` | To do | `web:pages/SchoolClearance#OverrideForm` `phone:school/school_clearance#OverrideSheet` |
| Overrides given: in force, ended or withdrawn | Screen | Clearance › Overrides | Clearance, the student | No | `schools/clearance.md` | To do | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` |
| Withdraw a clearance | Action | Clearance › Overrides › Withdraw | Clearance › Withdraw the clearance | No | `schools/clearance.md` | To do | `web:pages/SchoolClearance#SchoolClearancePage` `phone:school/school_clearance#_ClearancePageOpen` `api:POST /v1/schools/clearance-overrides/{id}/withdraw` |
| An override has a reason of at most 300 characters, ends within a year, and is one at a time for a term | Limit | Clear by override | Clear by override | No | `schools/clearance.md` | To do | `engine/schools/clearance.go` `api:POST /v1/schools/students/{id}/clearance-override` |

## At the gate

The screen the person at the gate uses to let a child in: cleared, or see the bursar, and never an amount.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The gate: a child's name, then CLEARED or SEE THE BURSAR | Screen | Clearance › Open the gate screen | School › The gate | No | `schools/the-gate.md` | To do | `route:/schools/gate` `phone:school/school_clearance#GateScreen` |
| Just checked: the last children looked up | Screen | The gate | The gate | No | `schools/the-gate.md` | To do | `route:/schools/gate` `phone:school/school_clearance#GateScreen` |
| Sign out of the gate screen | Action | The gate, for someone with only the Gate role | The gate, for someone with only the Gate role | No | `schools/the-gate.md` | To do | `role:gate` `phone:school/school_clearance#GateScreen` |
| Type at least 3 letters of the name; at most 10 children are shown | Limit | The gate | The gate | No | `schools/the-gate.md` | To do | `engine/schools/clearance.go` `phone:school/school_clearance#GateScreen` |

## Setting results up

How the school scores and grades, which subjects each class takes, and who teaches them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Results set-up | Screen | Schools › Results › Set-up | Results › More › Results set-up | No | `schools/results-set-up.md` | To do | `route:/schools/results/setup` `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#ResultsSetupPage` `phone:school/results_setup#_ResultsSetupPageOpen` |
| Assessments, such as CA1 and Exam, and the most marks for each | Setting | Results set-up › Assessments | Results set-up › Assessments › Change | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Grades: each grade, its word and where it starts | Setting | Results set-up › Grades | Results set-up › Grades › Change | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Pass mark | Setting | Results set-up › Pass mark | Results set-up › Grades › Change › Pass mark | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Show positions in class | Setting | Results set-up | Results set-up › Rules | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| When two students tie: 1st, 2nd, 2nd, 4th or 1st, 2nd, 2nd, 3rd | Setting | Results set-up | Results set-up › Rules | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| A missed exam: left out of the average, or counted as zero | Setting | Results set-up | Results set-up › Rules | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| Hold back results until fees are cleared ("Hold results until fees are cleared" on the phone) | Setting | Results set-up | Results set-up › Rules | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |
| Head's comments by average, used where the head writes none | Setting | Results set-up › Head's comment templates | Results set-up › Head's comments by average › Change | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| What teachers rate, 1 to 5, such as Punctuality | Setting | Results set-up › Ratings | Results set-up › What teachers rate, 1 to 5 › Change | No | `schools/results-set-up.md` | To do | `web:pages/SchoolResultsSetup#SetupCard` `phone:school/results_setup#_RowsPage` `api:PUT /v1/schools/results/setup` |
| Assessments: at most 6, and they add up to 100 | Limit | Results set-up | Results set-up › Assessments | No | `schools/results-set-up.md` | To do | `engine/schools/results.go` `phone:school/results_setup#_RowsPage` |
| Grades: at most 12, covering 0 to 100 with no gap | Limit | Results set-up | Results set-up › Grades | No | `schools/results-set-up.md` | To do | `engine/schools/results.go` `phone:school/results_setup#_RowsPage` |
| Head's comments by average: at most 10, each at most 300 characters; things rated: at most 12 | Limit | Results set-up | Results set-up | No | `schools/results-set-up.md` | To do | `engine/schools/results.go` `phone:school/results_setup#_RowsPage` |
| After a term's first scores are in, a change to the set-up is for the terms to come | Limit | Results set-up | Results set-up | No | `schools/results-set-up.md` | To do | `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/setup` |

## Subjects and who teaches them

The school's subjects, the ones each class takes, and naming the teachers who may upload scores.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a subject: its Name and Short name | Action | Results set-up › Subjects › Add a subject | Results set-up › Subjects › Add | No | `schools/subjects-and-teachers.md` | To do | `web:pages/SchoolResultsSetup#SubjectsCard` `web:pages/SchoolResultsSetup#SubjectForm` `phone:school/results_setup#_SubjectSheet` `api:POST /v1/schools/results/subjects` |
| Rename a subject | Action | Results set-up › Subjects › Rename | Results set-up › Subjects, the subject | No | `schools/subjects-and-teachers.md` | To do | `web:pages/SchoolResultsSetup#SubjectForm` `phone:school/results_setup#_SubjectSheet` `api:PUT /v1/schools/results/subjects/{id}` |
| Remove a subject | Action | Results set-up › Subjects › Remove | Results set-up › Subjects, the subject › Remove the subject | No | `schools/subjects-and-teachers.md` | To do | `web:pages/SchoolResultsSetup#SubjectsCard` `phone:school/results_setup#_SubjectSheet` `api:DELETE /v1/schools/results/subjects/{id}` |
| Only a subject no class takes, with no scores, can be removed | Limit | Results set-up › Subjects | Remove the subject | No | `schools/subjects-and-teachers.md` | To do | `phone:school/results_setup#_SubjectSheet` `api:DELETE /v1/schools/results/subjects/{id}` |
| The subjects a class takes | Setting | Results set-up › the class | Results set-up › Classes' subjects and teachers; or a subject › Taken by | No | `schools/subjects-and-teachers.md` | To do | `web:pages/SchoolResultsSetup#ClassSubjectsSheet` `phone:school/results_setup#ClassSubjectsPage` `phone:school/results_setup#_ClassSubjectsPageOpen` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| Class teacher: who fills in the class's comments, attendance and ratings | Setting | Results set-up › the class | Results set-up › Classes' subjects and teachers, the class | No | `schools/subjects-and-teachers.md` | To do | `web:pages/SchoolResultsSetup#ClassSubjectsSheet` `phone:school/results_setup#_ClassSubjectsPageOpen` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| The teacher of each subject in a class: who may upload its scores | Setting | Results set-up › the class | Results set-up › Classes' subjects and teachers › Pick a teacher | No | `schools/subjects-and-teachers.md` | To do | `web:pages/SchoolResultsSetup#ClassSubjectsSheet` `phone:school/results_setup#_ClassSubjectsPageOpen` `api:PUT /v1/schools/results/classes/{id}/subjects` |
| A class takes at most 40 subjects; a subject's name has at most 60 characters and its short name 20 | Limit | Results set-up | Results set-up | No | `schools/subjects-and-teachers.md` | To do | `engine/schools/results.go` |

## Results, class by class

Where each class's results stand this term, and reading a class's and a student's results.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Results: every class and what it needs next | Screen | Schools › Results | School › Results, or the Results tab for a teacher | No | `schools/results.md` | To do | `route:/schools/results` `web:pages/SchoolResults#SchoolResultsList` `phone:school/results_pages#ResultsPage` `phone:school/results_pages#_ResultsPageOpen` |
| Look at another term's results | Setting | Results › Term | Results › More › Another term | No | `schools/results.md` | To do | `web:pages/SchoolResults#SchoolResultsList` `phone:school/results_pages#_ResultsPageOpen` |
| Show All, To check, Collecting or Done classes | Setting | Results, the tabs | Results, the chips | No | `schools/results.md` | To do | `web:pages/SchoolResults#SchoolResultsList` `phone:school/results_pages#_ResultsPageOpen` |
| A class's results: its subjects, its students in order, and its sheets | Screen | Results, a class | Results, a class | No | `schools/results.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#ClassResultsPage` `phone:school/results_pages#_ClassResultsPageOpen` |
| A subject teacher's page: only the scores of the subjects they teach | Screen | Results, a class | Results, a class | No | `schools/results.md` | To do | `web:pages/SchoolResults#SubjectView` `phone:school/results_pages#_ClassResultsPageOpen` |
| How a class did: its average, and the subject most failed | Action | Results, a class | Results, a class | Type "how did JSS 1 do?" | `schools/results.md` | To do | `api/chat_school_words.go` `route:/schools/results/:term/:class` |
| Find a student in a class's results | Action | Results, a class › Find a student | Results, a class, the search box | No | `schools/results.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| The session's averages and positions, at its last term | Screen | Results, a class › The session | Results, a class › The session | No | `schools/results.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Download a class's results as a spreadsheet | Action | Results, a class › Download results | Results, a class › More › Download results | No | `schools/results.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| A student's results: subjects, grades, comments, report card and what the family was told | Screen | Results, a class, a student | Results, a class, a student | No | `schools/results.md` | To do | `route:/schools/results/:term/:class/:student` `phone:school/results_pages#StudentResultPage` |

## Score sheets

Bringing scores in from Excel or CSV: the template, the upload, and what is checked first.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Download a score sheet to fill in, with the class's students already in it | Action | Results, a class › Download template | Results, a class › Download template | No | `schools/score-sheets.md` | To do | `web:pages/SchoolResults#TemplateModal` `phone:school/results_sheets#downloadTemplate` |
| Which sheet: the class sheet with every subject, or one subject's | Setting | Download template, or Upload a sheet › Which sheet | Which sheet | No | `schools/score-sheets.md` | To do | `web:pages/SchoolResults#SheetChoice` `phone:school/results_sheets#pickWhichSheet` |
| Kind of file for the template: Excel or CSV | Setting | Download template › Kind of file | Download template | No | `schools/score-sheets.md` | To do | `web:pages/SchoolResults#TemplateModal` `phone:school/results_sheets#downloadTemplate` |
| Upload a sheet of scores | Action | Results, a class › Upload a sheet | Results, a class › Upload a sheet | No | `schools/score-sheets.md` | To do | `web:pages/SchoolResults#UploadModal` `phone:school/results_sheets#takeSheet` `phone:school/results_sheets#SheetPlanPage` `phone:school/results_sheets#_SheetPlanPageOpen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/sheets` |
| Upload a sheet someone sent: shared to Taskiem from WhatsApp, or held in a chat | Action | No | Share it to Taskiem, or hold it in the chat › Upload as a results sheet | No | `schools/score-sheets.md` | To do | `phone:school/results_sheets#SharedSheetPage` `phone:school/results_sheets#_SharedSheetPageOpen` `mobile/lib/chat/save_as.dart` |
| Check what a sheet changes before saving it | Screen | Upload a sheet, the plan | What saving changes | No | `schools/score-sheets.md` | To do | `web:pages/SchoolResults#UploadModal` `phone:school/results_sheets#_SheetPlanPageOpen` |
| Things to fix in a sheet: nothing is saved until every one is right | Limit | Upload a sheet, the list | The sheet › things to fix | No | `schools/score-sheets.md` | To do | `web:pages/SchoolResults#UploadModal` `phone:school/results_sheets#_SheetPlanPageOpen` `engine/schools/sheets.go` |
| A sheet is Excel or CSV, at most 2 MB and 600 rows | Limit | Upload a sheet | Upload a sheet | No | `schools/score-sheets.md` | To do | `engine/schools/sheets.go` `phone:school/results_sheets#takeSheet` |
| Uploads: who brought in which scores, and when | Screen | Results, a class › Upload history | Results, a class › Uploads | No | `schools/score-sheets.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| A subject's teacher uploads that subject only; a class sheet is for whoever sets results up | Limit | Upload a sheet | Upload a sheet | No | `schools/score-sheets.md` | To do | `phone:school/results_sheets#_SharedSheetPageOpen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/sheets` |

## Reading scores aloud

A teacher reads down the register and Taskiem writes the scores, to check and submit.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Read the scores aloud, down the register | Action | Results, a class › Read aloud › Read the scores | Results, a class › Read the scores aloud | No | `schools/read-scores-aloud.md` | To do | `web:pages/SchoolReading#ReadAloudCard` `phone:school/score_reading#ReadingScreen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/readings` `api:POST /v1/schools/results/readings/{id}/parts` |
| Which assessment to read, such as CA1 or Exam | Setting | Read aloud › Which assessment | Which to read | No | `schools/read-scores-aloud.md` | To do | `web:pages/SchoolReading#ReadAloudCard` `phone:school/results_pages#_ClassResultsPageOpen` |
| Pause and go on reading | Action | The reading › Pause, Read on | The reading › Pause, Go on | No | `schools/read-scores-aloud.md` | To do | `route:/schools/results/readings/:id` `phone:school/score_reading#ReadingScreen` |
| Check what was heard ("Look at these"), and choose who or what was meant | Action | The reading › Look at these | Look at these | No | `schools/read-scores-aloud.md` | To do | `route:/schools/results/readings/:id` `phone:school/score_reading#ReadingCheckPage` `phone:school/score_reading#_ReadingCheckPageOpen` `api:POST /v1/schools/results/readings/{id}/doubts/{doubt}` |
| Change one score that was heard, or mark the student absent | Action | The register › Change | The register, tap a student | No | `schools/read-scores-aloud.md` | To do | `web:pages/SchoolReading#ScoreModal` `phone:school/score_reading#ReadingScoreSheet` `api:PUT /v1/schools/results/readings/{id}/rows/{student}` |
| Play a reading back | Action | The reading › Play it, or Uploads › Play | The reading › Play it, or Uploads › Play | No | `schools/read-scores-aloud.md` | To do | `route:/schools/results/readings/:id` `phone:school/score_reading#_ReadingCheckPageOpen` |
| Submit the scores read | Action | The reading › Submit | The reading › Submit | No | `schools/read-scores-aloud.md` | To do | `route:/schools/results/readings/:id` `phone:school/score_reading#_ReadingCheckPageOpen` `api:POST /v1/schools/results/readings/{id}/submit` |
| Discard a reading that is still a draft | Action | The reading › Discard | The reading › More › Discard the draft | No | `schools/read-scores-aloud.md` | To do | `route:/schools/results/readings/:id` `phone:school/score_reading#_ReadingCheckPageOpen` `api:DELETE /v1/schools/results/readings/{id}` |
| Undo scores that were read and submitted | Action | Uploads › Undo | Uploads › Undo | No | `schools/read-scores-aloud.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` `api:POST /v1/schools/results/readings/{id}/undo` |
| Nothing goes in until every doubt is settled and it is submitted | Limit | The reading › Submit | The reading, the button says how many to settle | No | `schools/read-scores-aloud.md` | To do | `phone:school/score_reading#_ReadingCheckPageOpen` `api:POST /v1/schools/results/readings/{id}/submit` |

## Comments, attendance and ratings

What the class teacher and the head write on each report card.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Comments, attendance and ratings for a class | Screen | Results, a class › Comments, attendance and ratings | Results, a class › Comments and attendance › Class teacher | No | `schools/comments-and-attendance.md` | To do | `route:/schools/results/:term/:class/records` `web:pages/SchoolResultsRecords#RecordsEditor` `phone:school/results_check#RecordsPage` `phone:school/results_check#_RecordsPageOpen` |
| Days open this term: how many days the school opened ("Days the school opened" on the phone) | Setting | Comments, attendance and ratings › Days open this term | Comments and attendance › Days the school opened | No | `schools/comments-and-attendance.md` | To do | `web:pages/SchoolResultsRecords#RecordsEditor` `phone:school/results_check#_DaysOpenSheet` `api:PUT /v1/schools/results/terms/{term}/classes/{class}/records` |
| Fill in a student's Days present, class teacher's comment and ratings | Action | Comments, attendance and ratings, or a student's results | Fill in, one by one; or a student's results › Edit | No | `schools/comments-and-attendance.md` | To do | `web:pages/SchoolResultsRecords#RecordModal` `phone:school/results_check#RecordSheet` `api:PUT /v1/schools/results/terms/{term}/students/{student}` `api:PUT /v1/schools/results/terms/{term}/classes/{class}/records` |
| Write the head's comments, one student at a time, or use the template | Action | Results, a class, when ready to check › Head's comments | Results, a class › Head's comments | No | `schools/comments-and-attendance.md` | To do | `route:/schools/results/:term/:class/head` `phone:school/results_check#HeadCommentsPage` `phone:school/results_check#_HeadCommentsPageOpen` `api:PUT /v1/schools/results/terms/{term}/classes/{class}/head-comments` |
| A comment has at most 500 characters | Limit | Comments, attendance and ratings, Head's comments | Comments and attendance, Head's comments | No | `schools/comments-and-attendance.md` | To do | `engine/schools/records.go` `web:pages/SchoolResultsRecords#RecordsEditor` `phone:school/results_check#_HeadCommentsPageOpen` |
| Days open are 1 to 366, and days present can't be more | Limit | Comments, attendance and ratings | Comments and attendance | No | `schools/comments-and-attendance.md` | To do | `engine/schools/records.go` `phone:school/results_check#RecordSheet` |

## Checking, approving and publishing results

The head's steps: check what stands out, approve, or send back, then publish the report cards.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What stands out in a class: a subject most failed, a missed exam, a student failing most subjects | Screen | Results, a class, when ready to check | Results, a class › What stands out | No | `schools/approve-and-publish.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Change a score before the class is approved | Action | A student's results › Change a score | A student's results › Change a score | No | `schools/approve-and-publish.md` | To do | `web:pages/SchoolResultsCheck#ScoreModal` `phone:school/results_check#ScoreSheet` `phone:school/results_check#ScoreFields` `api:PUT /v1/schools/results/terms/{term}/students/{student}/scores` |
| Approve a class's results | Action | Results, a class › Approve | Results, a class › Approve | No: "approve JSS 1 results" only says what is ready to check | `schools/approve-and-publish.md` | To do | `web:pages/SchoolResultsCheck#ApproveModal` `phone:school/results_check#ApproveSheet` `api:POST /v1/schools/results/terms/{term}/classes/{class}/approve` `api/chat_school_words.go` |
| Send a class's results back, saying why | Action | Results, a class › Send back | Results, a class › More › Send back | No | `schools/approve-and-publish.md` | To do | `web:pages/SchoolResultsCheck#SendBackModal` `phone:school/results_check#SendBackSheet` `api:POST /v1/schools/results/terms/{term}/classes/{class}/reopen` |
| Publish a class: the report cards are made and the families told | Action | Results, a class › Publish | Results, a class › Publish | No: "publish results" says where the button is | `schools/approve-and-publish.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` `api:POST /v1/schools/results/terms/{term}/classes/{class}/publish` `api/chat_school_words.go` |
| Publish every approved class at once | Action | Results › Publish approved classes | Results, at the foot | No | `schools/approve-and-publish.md` | To do | `web:pages/SchoolResultsCheck#PublishAllModal` `phone:school/results_pages#_ResultsPageOpen` `api:POST /v1/schools/results/terms/{term}/publish` |
| A class's results are ready to check | Message | The bell | No | No | `schools/approve-and-publish.md` | To do | `bell:engine/schools/approval#tellReady` |
| A class's results were sent back, and why | Message | The bell | No | No | `schools/approve-and-publish.md` | To do | `bell:engine/schools/approval#Reopen` |
| A class is approved only when every subject is in, and not by someone who brought in its scores while another person could | Limit | Results, a class | Results, a class › It can't be approved yet | No | `schools/approve-and-publish.md` | To do | `engine/schools/approval.go` `phone:school/results_pages#_ClassResultsPageOpen` |
| Once approved, scores and comments are locked; once published, only a correction changes them | Limit | Results, a class | Results, a class | No | `schools/approve-and-publish.md` | To do | `engine/schools/approval.go` `phone:school/results_check#ApproveSheet` |

## Correcting published results

Changing a score after the results are out: one person asks, a second decides.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Ask for a correction: Scores, or A corrected sheet, and Why | Action | Results, a class, or a student › Ask for a correction | Results, a class › More › Ask for a correction | No | `schools/corrections.md` | To do | `web:pages/SchoolResultsCheck#CorrectionModal` `phone:school/results_check#CorrectionPage` `phone:school/results_check#_CorrectionPageOpen` `api:POST /v1/schools/results/terms/{term}/corrections` |
| See what a correction changes before asking or deciding | Screen | Ask for a correction; the class › Corrections | Ask for a correction › What it changes | No | `schools/corrections.md` | To do | `web:pages/SchoolResultsCheck#CorrectionModal` `phone:school/results_check#_CorrectionPageOpen` `phone:school/results_check#DecideSheet` |
| Approve a correction | Action | Results, a class › Corrections › Approve | Results, a class › Needs a look › Decide | No | `schools/corrections.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_check#DecideSheet` `api:POST /v1/schools/results/corrections/{id}` |
| Decline a correction, saying why | Action | Results, a class › Corrections › Decline | Results, a class › Needs a look › Decide › Decline | No | `schools/corrections.md` | To do | `web:pages/SchoolResultsCheck#DeclineModal` `phone:school/results_check#DecideSheet` `api:POST /v1/schools/results/corrections/{id}` |
| A correction is waiting for you | Message | The bell | No | No | `schools/corrections.md` | To do | `bell:engine/schools/approval#AskCorrection` |
| Your correction was approved or declined | Message | The bell | No | No | `schools/corrections.md` | To do | `bell:engine/schools/approval#DecideCorrection` |
| Whoever asked can't decide it, so a second person must be able to approve results | Limit | Ask for a correction | Ask for a correction | No | `schools/corrections.md` | To do | `engine/schools/approval.go` `api:POST /v1/schools/results/corrections/{id}` |
| The reason for a correction, or for sending back, has at most 500 characters | Limit | Why | Why | No | `schools/corrections.md` | To do | `engine/schools/approval.go` `phone:school/results_check#SendBackSheet` |

## Report cards

How the school's report card looks, downloading them, and checking that one is genuine.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Head teacher's name and title, on every card | Setting | Results set-up › Report cards | Results set-up › Report cards › Head teacher | No | `schools/report-cards.md` | To do | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_CardSheet` `api:PUT /v1/schools/results/cards/setup` |
| Address and phone, under the school's name | Setting | Results set-up › Report cards | Results set-up › Report cards › Address and phone | No | `schools/report-cards.md` | To do | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_CardSheet` `api:PUT /v1/schools/results/cards/setup` |
| Signature: add, change or remove its picture | Setting | Results set-up › Report cards | Results set-up › Report cards › Signature | No | `schools/report-cards.md` | To do | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_ResultsSetupPageOpen` `api:PUT /v1/schools/results/cards/signature` `api:DELETE /v1/schools/results/cards/signature` |
| A signature is a PNG or JPEG picture of at most 300 KB | Limit | Results set-up › Report cards | Results set-up › Report cards › Signature | No | `schools/report-cards.md` | To do | `engine/schools/cards.go` `api:PUT /v1/schools/results/cards/signature` |
| An address of at most 200 characters, a name of 80 and a title of 60 | Limit | Results set-up › Report cards | Results set-up › Report cards | No | `schools/report-cards.md` | To do | `engine/schools/cards.go` `phone:school/results_setup#_CardSheet` |
| See a sample report card | Action | Results set-up › Report cards › Preview a card | Results set-up › Report cards › A sample card › See | No | `schools/report-cards.md` | To do | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_ResultsSetupPageOpen` |
| Next term begins: the day on every card, from the next term's dates | Screen | Results set-up › Report cards | Results set-up › Report cards | No | `schools/report-cards.md` | To do | `web:pages/SchoolResultsCards#CardSetupForm` `phone:school/results_setup#_ResultsSetupPageOpen` |
| Preview a card before the class is published | Action | Results, a class › Preview a card | Results, a class › Preview a card | No | `schools/report-cards.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Download every report card of a class, as one PDF or a zip | Action | Results, a class › Report cards | Results, a class › Report cards › Download | No | `schools/report-cards.md` | To do | `route:/schools/results/:term/:class` `phone:school/results_pages#_ClassResultsPageOpen` |
| Download or share one student's report card, and see the ones it replaced | Action | A student's results › Download report card | A student's results › Report card › Share | No | `schools/report-cards.md` | To do | `route:/schools/results/:term/:class/:student` `phone:school/results_pages#StudentResultPage` |
| Check a report card by the code at its foot: Genuine or Replaced | Action | The card's own check page, which anyone can open | The same page | No | `schools/report-cards.md` | To do | `public:reportcard` |

## Telling families their results

Who was told, who is held for fees, who could not be reached, and what to do about each.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Families told, held for fees, or not reached | Screen | Results, a class › Families | Results, a class › Families › See them | No | `schools/results-to-families.md` | To do | `web:pages/SchoolResultsFamilies#ClassFamiliesCard` `phone:school/results_check#FamiliesPage` |
| Clear a held student by override, so the result goes now | Action | Results, a class › Families › Clear by override | Families › Clear, or a student's results › Clear them | No | `schools/results-to-families.md` | To do | `web:pages/SchoolResultsFamilies#ClassFamiliesCard` `phone:school/results_check#FamiliesPage` `phone:school/results_pages#StudentResultPage` `api:POST /v1/schools/students/{id}/clearance-override` |
| Remind a held family about the fees | Action | Schools › Debtors | Families › Remind | Type "remind the Okafors" | `schools/results-to-families.md` | To do | `phone:school/results_check#FamiliesPage` `api:POST /v1/schools/reminders` |
| Add a phone, for a family nobody could reach (it opens the student's page) | Action | Results, a class › Families › Add a phone | Families › Add a phone | No | `schools/results-to-families.md` | To do | `web:pages/SchoolResultsFamilies#ClassFamiliesCard` `phone:school/results_check#FamiliesPage` |
| A child's result is ready, or was corrected | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/results-to-families.md` | To do | `engine/schools/resultsfamily.go` `whatsapp:taskiem_family_link` |
| A child's result is held: please see the bursar | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/results-to-families.md` | To do | `engine/schools/resultsfamily.go` `whatsapp:taskiem_family_link` |
| Fees cleared: the held result goes to the family by itself | Message | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram, or by SMS | To the guardians, on WhatsApp or Telegram | `schools/results-to-families.md` | To do | `engine/schools/resultsfamily.go` `whatsapp:taskiem_family_link` |

## The school in chat

What to type or say to Taskiem about the school, in its own chat, on WhatsApp or on Telegram.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Everything about the school that can be done from the chat | Screen | The Taskiem chat, the School topic | The Taskiem chat, the School topic | Type "school" | `schools/school-in-chat.md` | To do | `chat:school.students` `chat:school.debtors` `chat:school.balance` `chat:school.today` `chat:school.remind` `chat:school.pay` `chat:school.clear` |
| Choose between two students of the same name | Action | The Taskiem chat | The Taskiem chat | Type the number beside the name | `schools/school-in-chat.md` | To do | `api/chat_school_words.go` |
| Say yes before a reminder goes or a payment is recorded | Action | The Taskiem chat | The Taskiem chat | Type "yes", or tap the button | `schools/school-in-chat.md` | To do | `api/chat_school_words.go` |
| There is no daily register in Taskiem: days present for the term go in the class's results | Limit | The Taskiem chat | The Taskiem chat | Said when asked to mark a student absent | `schools/school-in-chat.md` | To do | `api/chat_school_said.go` |
