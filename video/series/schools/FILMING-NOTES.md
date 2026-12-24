# Filming the Schools series (Bright Hill Academy)

**Status (16 December 2026):** all films were re-rendered on the current app (frozen main
5436991b), and `school-parent-pays` and `school-match-payment` were added. The routes below
are the real ones the films now take; see [`FIDELITY.md`](FIDELITY.md) for what is a stand-in.

Read `video/series/FILM-GUIDE.md` first (environment, the Film API, the loop, the rules, and
**the founder's rule: every step must be reproducible by a viewer in the real app**), then
`video/series/schools/README.md` (the story, the episodes) and `mobile/CLAUDE.md`.

The School tab and its pages are phone-app screens: `mobile/lib/school/*.dart`. The app's own
tests for them: `mobile/test/school_test.dart` and `school_fixture.dart` (the stand-in server
`schoolServer`, `schoolClasses`, `schoolAmaka`, `schoolBriefing`, `schoolApprovalAlert`).
Copy their set-up. Other tests that show school parts: `grep -l -i school mobile/test/*.dart`.
Fashion/Food films (`mobile/test/film_*_test.dart`) show the Film patterns; copy
`film_food_*` for chat-based parts (briefing, approval card).

## Rules specific to Schools
- Films are named `school-<name>` (frames in `<out>/school-<name>/`), tests
  `mobile/test/film_school_<name>_test.dart`. Shared helper files need **unique names**
  (`film_bh_ep12_world.dart`, with your episode numbers). Do not edit existing films or
  the app's own test files; import or copy.
- **Only what the app does.** Before writing a film, read the screen's code and find the
  **real route** to it (which tab, which row, which button). Every screen must be reached
  by taps a person can make; never open a page by test code unless that is only how the film
  starts (the film may start on a screen the person opens before the video begins). If a
  step in the episode outline does not exist in the phone app (for example turning Schools
  on, roles, a family page), **do not film or fake it**: say so in your report and film the
  real parts. The README outline was written before the app was checked.
- Cuts to a second person's phone (a second approver, the gate phone) are fine.
- Captions: 8 to 12 words, present tense, no caption shorter than 2 seconds (merge two in
  `captions/<film>.json` if one is), first caption with `who:`; the phone clock set by
  `--time` when composing (it is in `films.json`; report it). No film is trimmed (`end`).
- The bottom bar is **Chats, Today, Wallet, School**. **The phone app cannot turn Schools on**
  (an owner does it once; `docs/schools.md`), so `school-open` starts on the School tab with
  it on. Never film or say that the phone turns it on.
- **Payments work fully in the app** (a parent pays by transfer or from the wallet; the school
  matches). Never write that they do not. Not filmed: the Wallet tab's Money button and To
  match; an audit log and a "reveal" button do not exist on the phone.
- `flutter analyze` clean on your files. One real render at a time (background), with
  `flutter test --timeout 40m`; then compose a 9:16 preview and **look at stills** at the
  key moments (tap rings, keyboard, result) and check that each caption matches the frame.
- Report back: the files, the output folders, running time, captions with times, what each
  film shows, the real route to each screen, and every stand-in or difference.

## The story (use these numbers where a screen shows them)
**Bright Hill Academy**, Ikorodu, Lagos; First term 2026/2027. Proprietor and principal
**Mrs Tolulope Fashola**; bursar **Mr Chukwudi Ibe** (the person who does most of the work);
gateman **Mallam Audu**; parents **Mrs Bimpe Lawal** (child **Tobi Lawal**, JSS 1A) and
**Mr Segun Danjuma** (child **Dayo Danjuma**, Primary 4), cash. Use the app fixture's own
students (Amaka Obi, JSS1A/014) and classes (JSS 1A, JSS 1B, JSS 2A, Primary 4, SS 1B) where
they are already there. About 400 students. Fees, JSS 1A: Tuition ₦85,000, PTA levy
₦5,000, Books ₦12,000 (₦102,000); optional Transport ₦20,000. Term expected
₦42,800,000; collected ₦29,960,000 (70%). Tobi's invoice ₦102,000; Mr Danjuma's cash
payment large enough to need a second person (use the app's own threshold).

## Films (one or two per episode; the helper decides what the app lets us film)
| Episode | Films |
| --- | --- |
Route and clock per film (clock is `films.json` `time`):

| Episode | Films, route |
| --- | --- |
| 1 Set up your school's people | `school-open` (13:00): starts on the School tab, Schools on > School settings (Schools switch, ₦20,000 cash and ₦10,000 discount) > Today > Your team > Staff > Add staff (Bursar; Gate: Mr Ibe, Mallam Audu) > Waiting to join > Mallam Audu's gate-only phone |
| 2 Classes, sessions, terms | `school-classes-terms` (13:00): School > Classes, terms and fees > plus > A class / A session / A term (three date pickers) > Start on First term: "First term has started: 418 enrolled" |
| 3 Students and families | `school-students` (09:30): School > Students > upload icon (Import students) > Choose the CSV file > Save 399 students; plus > Add a student, guardian phone from Saved |
| 4 Set the fees | `school-fees` (09:30): Classes, terms and fees > Fees for First term > Copy from Third term > Transport Optional > Tuition ₦85,000 > Save (every student pays ₦102,000) |
| 5 Invoice the term | `school-invoice-term` (13:30): Classes, terms and fees > First term > Invoice the term: the plan (396 of 400, ₦42,800,000, 2 no guardian, 1 waiting discount) > Invoice and send 396: "396 invoiced, 391 sent" |
| 6 Get paid | `school-get-paid` (13:30): Students > a student's account number (9012 345 678, Wema Bank) Copy, Send to the family; Record cash ₦60,000 (needs a second person) > the proprietor's Taskiem chat, Needs your OK card > Approve; Payments and cash (Posted), Receipts. `school-parent-pays` (13:30): the parent's chat with the school, invoice card > Pay by transfer (bank, number, name with Copy, exact amount, time left) > Paid. `school-match-payment` (13:30): the Taskiem chat's money-in card "A payment of ₦92,000 is not matched yet" > Match on INV-0310 > "Matched to INV-0310. It is now paid." with Undo > tools > Invoices shows Paid |
| 7 Chase what is owed | `school-debtors` (14:00): Debtors and reminders > the 7 to 14 days bar > Firmer reminder > A promise > a payment plan approved in 2 parts of ₦51,000 |
| 8 Resumption day | `school-gate` (16:00): the Cleared tile > Clearance page, class chips > Clear by override with a reason > the gate-only phone: CLEARED, SEE THE BURSAR, no amount |
| 9 Know your school | `school-overview` (07:05): the School tab, the day's close tile near the top ("2 problems") > Fix it > Payments and cash on Waiting; the Taskiem chat briefing and the cash Approve card |
| 10 Keep it safe, next term | `school-safe-next-term` (10:30): a clerk (names hidden, masked phone) and the bursar (names); Classes, terms and fees > Promotion at the end of 2026/2027 (Dami: Repeat) > Promote; the new First term > Fees > Copy from Third term > Start |
