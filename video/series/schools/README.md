# Series: Schools

"How a school collects its fees and knows who may come in, from the first term
to the next." Part of [the series plan](../README.md). Draft for approval,
17 November 2026; episodes reshaped 24 November 2026 to match the phone app; **all films
re-rendered on the current app (frozen main 5436991b) on 16 December 2026, and two films added**
(`school-parent-pays`, `school-match-payment`). Based on `docs/schools.md` (what the app does today).

Same pattern as the other series (Episode 0, then one episode per chapter,
recap and bridge lines, Next cards, 9:16 and 16:9, English and Pidgin). Unlike
most series this one is **phone-first**: the School tab is in the phone app. The
**spine is different**: a school is not a shop. It sells nothing at a counter;
it enrols students, sets fees, invoices a term, collects money from families,
chases the rest, and decides at the gate who is cleared. The ten chapters
below replace the shop spine.

**Pidgin lines are drafts for a native speaker to check.** English is the source.

## 1. The school and the people (all invented, for approval)

**Bright Hill Academy**, Ikorodu, Lagos: nursery, primary and junior secondary,
about 400 students. Terms, a bursar's office, a gate on resumption day.

| Person | Role | In the story |
| --- | --- | --- |
| **Mrs Tolulope Fashola** | Proprietor and principal | Wants to know where the money is; approves what the rules say she must |
| **Mr Chukwudi Ibe** | Bursar | Runs the fees office; the main teacher of the series |
| **Mallam Audu** | Gateman | Holds one phone at the gate on resumption morning |
| **Mrs Bimpe Lawal** | A parent | Pays into her child's account number; later asks for a payment plan |
| **Mr Segun Danjuma** | A parent | Brings cash to the bursar |

Cast prompts for Flow are in [`characters.md`](characters.md) (draft; reference sheets still to approve).

## 2. What is different about filming this series

**Update, 18 November 2026:** main now has **Schools in the phone app**. This series is
**phone-first, vertical**, and the web admin pages are the second surface.

- **On the phone:** the bottom bar is **Chats, Today, Wallet, School**. The **School** tab
  has the term's fees collected of expected, who owes by how late, the tiles (owed,
  cleared, the day's close); Students (search, import with the upload icon, add, one
  student's money and account number); Record cash at the desk (a large amount waits for a
  second person); Payments and cash, and Receipts; Debtors and reminders, promises and
  payment plans; Clearance and **the gate screen**; and Classes, terms and fees (classes,
  a session, a term, fees, invoicing a term, promotion).
- **Schools can only be switched on by an owner, once, and the phone app cannot turn it
  on** (`docs/schools.md`). So `school-open` starts on the School tab with Schools already
  on, and the narration says Schools is on, never that the phone turns it on. School
  settings holds the Schools switch and the second-person thresholds (₦20,000 cash,
  ₦10,000 discount).
- **In the chat:** the morning briefing shows the school's figures; a cash posting waiting
  for a second person arrives as a **Needs your OK** card (Approve); a payment that names
  no invoice arrives as a **money-in card** ("A payment of ₦92,000 is not matched yet")
  with Match; and a parent sees the school's **invoice card** in their own chat with it,
  with **Pay by transfer** that follows the payment to Paid.
- **Payments work fully in the app.** A parent pays by transfer, or from the wallet, and
  the school matches what arrives. Nothing in the series says otherwise. (The Wallet tab's
  Money button and To match exist on the phone; they are not filmed.)
- **No longer a gap:** the parents' side of paying. The invoice card in the parent's chat
  is filmed (`school-parent-pays`). The family page that parents open from an SMS link is
  still web-only and not filmed.
- **Filming:** the School tab and its pages are the phone app's own design, drawn by the
  app's test runner (see [`FILMING-NOTES.md`](FILMING-NOTES.md) and
  [`FIDELITY.md`](FIDELITY.md)).
- **The demo world has no school.** It needs `seed-school.ts`: classes, a current
  term, students and families, fees, invoices, payments, debtors, a gate user.
  A student's own account number is issued by **iswallet**
  (permanent virtual accounts). The browser tests run a fake iswallet
  (`web/e2e/serve.sh`, `accounts.spec.ts`), so the demo world can issue numbers
  against it, or against iswallet Test mode. The school's wallet setup itself
  is web-only.
- **Personal data is sealed**: names, phones and dates of birth are masked unless
  someone with permission shows them. Demo names are fictional; the safety
  episode shows the masking on purpose.
- **WhatsApp and SMS carry parts of the story**: fee reminders, the family page
  link, the owner's second-person approvals.

## 3. Episodes (as filmed; re-rendered 16 December 2026)

Twelve films are rendered from the phone app. Where the app lacks a step the episode
is **reshaped** (what each one leaves out is in [`FIDELITY.md`](FIDELITY.md)). Each has a
recap, a bridge (English and a Pidgin draft), a Next card, Flow character clips and one
narration line per caption (`episodes/NN-slug/episode.json`).

| # | Episode | Film | Hero feature | Reshaped from the first draft |
| --- | --- | --- | --- | --- |
| 0 | One term at Bright Hill | a reel of eleven stretches of 9.5 s (104.5 s): one per episode, plus one for the parent paying | The whole term | Opening: Mr Ibe's desk |
| 1 | Set up your school's people | `school-open` | A gate role that sees only the gate screen | Was "Open your school". The phone app cannot turn Schools on (an owner does, once); the film starts on the School tab with it on and says so. Then School settings (the Schools switch, ₦20,000 cash and ₦10,000 discount for a second person), then Today > Your team > Staff > Add staff for the Bursar and the Gate role, then the gate-only phone |
| 2 | Classes, sessions and terms | `school-classes-terms` | One current term; starting enrols every student | School > Classes, terms and fees > plus > A class / A session / A term (three date pickers), then Start: "First term has started: 418 enrolled" |
| 3 | Students and families | `school-students` | A spreadsheet becomes the school | Upload icon > Import students > CSV > Save 399 students; plus > Add a student, guardian phone picked from Saved |
| 4 | Set the fees | `school-fees` | Copy last term's fees | Fees for First term > Copy from Third term > Transport Optional > Tuition ₦85,000 > Save: every student pays ₦102,000. **No WAEC pass-through, no family discounts** |
| 5 | Invoice the term | `school-invoice-term` | The plan first; nobody invoiced twice | The plan (396 of 400, ₦42,800,000, 2 with no guardian, 1 waiting discount), then Invoice and send 396: "396 invoiced, 391 sent" |
| 6 | Get paid | `school-get-paid`, `school-parent-pays`, `school-match-payment` | Cash over the limit waits for a second person; a parent pays from her chat; a payment that names no invoice is matched in one tap | **New films.** The desk film shows the student's account number (9012 345 678, Wema Bank) with Copy and Send to the family, ₦60,000 cash waiting for the proprietor's Needs your OK card, then Payments and cash (Posted) and Receipts. Then the parent's invoice card and Pay by transfer, followed to Paid; then the chat's money-in card, Match on INV-0310, Undo, Invoices shows Paid. **No QR receipt** |
| 7 | Chase what is owed | `school-debtors` | Reminders by lateness; a promise; a plan | The 7 to 14 days bar, a firmer reminder, A promise, a payment plan approved in 2 parts of ₦51,000. **No "skip a family on track"**; Mrs Lawal's plan request is a stand-in (the parents' web family page is not filmed) |
| 8 | Resumption day at the gate | `school-gate` | The gate screen on Mallam Audu's phone | The Cleared tile, the Clearance page, class chips, Clear by override with a reason, then the gate-only phone: CLEARED, SEE THE BURSAR, no amount. **No teacher class list** |
| 9 | Know your school | `school-overview` | A close that says what does not reconcile | The day's close is a tile near the top of School ("2 problems"); Fix it opens Payments and cash on Waiting; then the Taskiem chat briefing and the cash Approve card. Not trimmed |
| 10 | Keep it safe, and start next term | `school-safe-next-term` | The same steps again, in minutes | A clerk sees names hidden and a masked phone, the bursar sees names; Promotion at the end of 2026/2027 with Dami set to Repeat, Promote, then Copy from Third term and Start First term. **No audit log, no reveal button** (the phone has neither) |

Episode 6 is the longest (about 2 min, three films). Episode 10 ends on **Start your free trial**, not a bridge.

## 4. What this series needs now

1. The cast's approved reference sheets from [`characters.md`](characters.md) (five people), then the Flow clips.
2. English narration recorded; the Pidgin drafts checked by a native speaker.
3. Names are in `video/characters/pronunciation.md` (Fashola, Ibe, Audu, Lawal, Danjuma, Ikorodu, Okafor, Amaka, Bolu, and more).
4. A decision on the reshaped episodes (above) before publishing.

Call to action: **Start your free trial.** Taskiem runs the school's work beside its
chats; never say it replaces WhatsApp.

## 5. Where it goes in the order

**Fourth, after Phones and gadgets** (confirmed 18 November 2026).
