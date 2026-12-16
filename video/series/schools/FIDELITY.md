# How the Schools footage differs from the real app

The footage is the phone app's own screens, drawn by its test runner, with Bright Hill
Academy's data (`mobile/test/school_fixture.dart` and the films' own set-ups). All 12 films
were **re-rendered on the current app (frozen main 5436991b)**, and two were added
(`school-parent-pays`, `school-match-payment`). It is **not** a recording of a live server.
Read this before publishing; if a caption or a line says more than the app shows, trim it.

## For every film
- The server is a stand-in: its answers are made up in the story's names, amounts and
  dates. No real money moves, no real student, parent or phone data is shown. All names
  are invented. Account numbers, references and phone numbers are invented.
- Light theme only. Phone clocks (`films.json`): 13:00 for `school-open` and
  `school-classes-terms`; 09:30 for `school-students` and `school-fees`; 13:30 for
  `school-invoice-term`, `school-get-paid`, `school-parent-pays` and `school-match-payment`;
  14:00 for `school-debtors`; 16:00 for `school-gate` (resumption afternoon); 07:05 for
  `school-overview` (a morning); 10:30 for `school-safe-next-term`. **No film is trimmed.**
- The phone, status bar, keyboards and the tap ring are drawn by the compositor, not
  the app.
- A "cut" (Mrs Fashola's phone, Mallam Audu's phone, Mr Ibe's phone) is a separate
  set-up, not one live run.
- The bottom bar is **Chats, Today, Wallet, School**.
- **Payments work fully in the app.** A parent pays by transfer or from the wallet, and the
  school matches what arrives. Nothing here says or implies otherwise.
- Positioning: Taskiem runs the school's work beside the chats the school already has.
  The films and lines never say it replaces WhatsApp.

## Where the series is reshaped, because the phone app lacks a step
- **Episode 1 is "Set up your school's people"**, not "Open your school". **The phone app
  cannot turn Schools on** (`docs/schools.md`: Schools can only be switched on by an owner,
  once). The film starts on the School tab with Schools already on, and the narration says
  Schools is on, never that the phone turns it on. It then shows School settings (the
  Schools switch, and the second-person thresholds: ₦20,000 for cash, ₦10,000 for a
  discount) and Today > Your team > Staff > Add staff for the Bursar and the Gate role (Mr
  Ibe, Mallam Audu). The Bursar is a custom role that Taskiem adds when an owner turns
  Schools on (on a plan with custom roles); **Gate** is built in.
- **Episode 4: no WAEC pass-through and no family discounts** are filmed (the phone app has
  neither). Only class fees, required against optional, and Copy from the term before.
- **Episode 6 now has three films.** The earlier note "no transfer arriving is filmed" no
  longer applies: `school-parent-pays` shows a transfer paying a parent's invoice, and
  `school-match-payment` shows a transfer that names no invoice being matched. Still
  **no QR receipt**.
- **Episode 7: no claim that reminders skip a family that is on track** (not filmed, not
  said). Mrs Lawal's request for a payment plan is a stand-in already waiting under
  Chasing; the parents' web family page it would come from is not filmed.
- **Episode 8: no teacher class list is filmed** (the phone app has none).
- **Episode 10: no audit log and no "reveal" button** are filmed (the phone has neither).
  Names show for people whose role holds the permission, and are hidden for those who do
  not: shown with two phones (Funmi's, then Mr Ibe's). **Copying fees is per class** (the
  film copies one class's fees to the new term's First term).
- **Not filmed**, though the phone has them: the Wallet tab's Money button and To match.

## Per film
**school-open** (Ep 1, 54.9 s): see the reshaping above. Joining by WhatsApp is not an app
screen: "Waiting to join" and Mallam Audu's phone opening on the gate screen only are shown
as the app draws them; the invitation messages are not shown. The Bursar and Gate roles are
chosen from "What they do".
**school-classes-terms** (Ep 2, 64.6 s): School > Classes, terms and fees > plus > A class
(JSS 3, arm A) / A session (2026/2027) / A term (First term, with **three date pickers**:
starts 7 September, ends 18 December, fees due 21 September), then Start. "First term has
started: 418 enrolled" is the stand-in's figure.
**school-students** (Ep 3, 40.8 s): the upload icon (Import students) > Choose the CSV file,
a stand-in picker that returns a list of 399 students; the report and "Save 399 students" are
made up. Then plus > Add a student; the guardian's phone is picked from the app's Saved list.
**school-fees** (Ep 4, 31.2 s): Fees for First term > Copy from Third term (last term) for
**JSS 1A only** > Transport is Optional > Tuition ₦85,000 > Save: every student pays
₦102,000. The totals are the story's.
**school-invoice-term** (Ep 5, 27.3 s): the plan (396 of 400 students, ₦42,800,000, two with
no guardian, one waiting for a discount) is the stand-in's; "396 invoiced, 391 sent" is its
answer. Invoices are not shown arriving on a family's phone. Two captions are merged in
`captions/school-invoice-term.json` (the first was a 1.8 s slot).
**school-get-paid** (Ep 6, 63.3 s): the student's account number (9012 345 678, Wema Bank) is
invented (the real one is issued by the payment provider); Copy and Send to the family are
filmed, no message arrives on screen. The ₦60,000 cash is over the stand-in's owner amount
(₦20,000 in School settings); the second person is Mrs Fashola on a cut to her phone: the
Taskiem chat's Needs your OK card, then Approve. "A receipt goes out" is narrated, not shown.
Then Mr Ibe's Payments and cash (Posted, approved by Mrs Fashola) and Receipts (Dayo's, with
₦32,000 left to pay). The last caption (a transfer into Bolu's own account number, matched
and receipted) is the stand-in's list row, not a transfer arriving on screen.
**school-parent-pays** (Ep 6, 36.8 s, new): Mr Danjuma's phone: the school's chat from You,
the invoice card (₦92,000 for Dayo, two ways to pay), Pay by transfer (bank, account number,
name each with Copy, the exact amount, the time left), Copy, then the card follows the payment
to Paid with the time. The waiting stretch (about 10 s) is the stand-in's poll; the transfer
itself is made by the stand-in server, not from a bank app. Paying from the wallet, the other
way to pay, is not filmed.
**school-match-payment** (Ep 6, 18.2 s, new): the Taskiem chat's money-in card "A payment of
₦92,000 is not matched yet", Match on INV-0310 (Segun Danjuma, the same amount), "Matched to
INV-0310. It is now paid." with Undo, then the chat's tools > Invoices shows Paid. It is a
separate set-up from `school-parent-pays`: the invoice is shown unpaid again, and the story
does not say the same family paid twice. The Wallet tab's To match is not filmed.
**school-debtors** (Ep 7, 66.1 s): Debtors and reminders, the 7 to 14 days bar, two families
ticked, the Firmer reminder, A promise (Mr Okafor), then Tobi Lawal's payment plan approved in
2 parts of ₦51,000 (3 of ₦34,000 asked). The figures are the stand-in's. Mr Okafor's reply
with a day is the story: the reply itself is not shown. The reminder wording is the app's own
rungs; no SMS arrives on screen.
**school-gate** (Ep 8, 64.7 s, clock 16:00): the Cleared tile, the Clearance page, the class
chips, Clear by override with a reason (no day, so it lasts to the end of term), then a cut to
Mallam Audu's gate-only phone: CLEARED and SEE THE BURSAR. The names, class and results are the
stand-in's. No amount is ever shown on the gate screen, which is the app's own rule.
**school-overview** (Ep 9, 41.8 s, clock 07:05): the day's close is a **tile near the top of
School** ("2 problems"), not a bar at the bottom. Fix it opens Payments and cash on Waiting;
then the Taskiem chat's briefing and the cash Approve card. Two captions are merged in
`captions/school-overview.json` (the second was a 1.5 s slot). The close "does not
reconcile" and every figure on the School tab and in the briefing are the stand-in's. The
morning summary on WhatsApp is **not** filmed.
**school-safe-next-term** (Ep 10, 72.2 s): the two phones are two set-ups with different
roles; "Dami stays in Primary 4" and the promotion result are the stand-in's. "Third term"
is the previous term the fees are copied from. No captions are merged.

## Episode 0
The reel is eleven stretches of 9.5 s (104.5 s in all): one from each of Episodes 1 to 10 and
one for the parent paying (school-open 44.9 s, school-classes-terms 54.8 s, school-students
12.4 s, school-fees 10.7 s, school-invoice-term 8.6 s, school-get-paid 35.4 s,
school-parent-pays 7.4 s, school-debtors 10.4 s, school-gate 52.8 s, school-overview 15.4 s,
school-safe-next-term 4.5 s). Each has its own caption, chapter tag and narration line. Taps
and keyboards in each stretch are kept; each stretch inherits the differences listed for its
film. `school-match-payment` is not in the reel.
