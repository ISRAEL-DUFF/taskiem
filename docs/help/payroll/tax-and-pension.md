---
id: payroll/tax-and-pension
title: Tax and pension
area: payroll
also_called: [PAYE to pay, pension to pay, NHF, NHIS, tax schedule, pension schedule, remittance, how much tax to pay, housing fund, health insurance, pension PIN, Show PINs, download tax schedule, "To pay", "Filed, to pay", staff tax, PFA]
for: [owner, staff]
who_can_see: [owner, a role of your own with any payroll permission]
who_can_change: [nobody; Payrolla works them out]
needs: [Payrolla connected, a locked payroll, a passkey to see pension PINs]
on: [web, phone, chat]
sources: [web/src/pages/PayrollSchedules.tsx, web/src/lib/payrollreports.ts, mobile/lib/chat/payroll_schedules.dart, mobile/lib/chat/payroll_page.dart, api/payroll_reports.go, api/payroll_reports_chat.go, api/payroll_chat_words.go, connectors/payrolla/reports.go, engine/access/access.go]
verified: f03e7c9a9
---

# Tax and pension

## What it is

When your business pays salaries, it also owes money for its staff to other bodies: income tax to the state, pension, the housing fund and health insurance.

**Tax and pension** shows how much you owe for each payroll, to whom, and by when. It also shows each person's part, and lets you download the list.

Payrolla, the separate company that works out your payroll, works these amounts out. Taskiem only shows them. Taskiem does not pay them and does not file them for you.

## When to use it

- A payroll is locked, and you want to know what tax and pension to pay.
- You want to know the date each one is due.
- Your accountant asks for the list of names and amounts.
- The pension company needs each person's pension PIN.

## Words you will see

- **Schedule**: the list for one month and one kind, such as pension for November, with each person's part.
- **Tax (PAYE)**: income tax taken from salaries. It goes to your state's Internal Revenue Service.
- **Pension**: it goes to a pension fund administrator, called a **PFA**. If your staff use more than one, there is a schedule for each.
- **Housing fund (NHF)**: it goes to the Federal Mortgage Bank of Nigeria.
- **Health insurance (NHIS)**: it goes to the National Health Insurance Authority.
- **PIN**: here, a person's pension number. It is not a PIN for paying or signing in.
- **Locked**: a payroll that is approved and set to be paid on its pay day. It can't be unlocked.

What stands beside each amount:

| You see | Meaning |
| --- | --- |
| **Being prepared** | Payrolla is not finished with it |
| **To pay** | It is ready, and Payrolla does not have it as paid |
| **Filed, to pay** | It was filed, and is not paid yet |
| **Paid** | Payrolla has it as paid |

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Tax and pension**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. Go down and tap **Tax and pension**.
- **Chat:** type the kind and the month, such as `pension schedule for november`. Type `tax and pension` for a link to the page.

## Who can use it

The owner, and anybody whose role has "See the payroll", "Prepare payroll" or "Approve and pay the payroll". Such a role is one your business makes for itself, which only some plans allow. See Members and roles (`team/members-and-roles`).

Anybody else reads "You do not have access to this. An owner can give it to you, under Team." In chat they read "You can't do that to the payroll here. Ask the owner."

On the phone, if you may only prepare or approve, open the app's **Settings** and tap **Payroll**, under **Your account**. **Tax and pension** is at the bottom of that page.

Payrolla must be connected, and connecting may not be on yet for every business.

## How to

### See what you owe

**On the web**

1. In the menu, under Money, choose **Payroll**, then **Tax and pension**.
2. At the top, **To pay** adds up all that is still to pay, by kind, with the first date due.
3. The newest month is first. Each line shows the kind, the amount, the date it is due, how many people, and if it is paid.
4. Press a line to see whom it is paid to and each person's part.

**On the phone**

1. Open **Payroll** and tap **Tax and pension**.
2. The green panel adds up all that is still **To pay**, by kind, with the first date due.
3. Tap a line below it to see each person's part.

**In chat**

Type one of these to Taskiem. Leave the month out to get the newest.

| Type | You get |
| --- | --- |
| `paye schedule for november` or `tax schedule` | Tax (PAYE) |
| `pension schedule for november` | Pension |
| `nhf schedule` or `housing fund schedule` | Housing fund |
| `nhis schedule` | Health insurance |

The answer looks like "Your pension schedule for November 2026: ₦70,200 for 3 people. To pay by 7 Dec." with a link. Names and each person's part are never in the chat. They are behind the link, after you sign in.

**What happens next:** nothing changes, and nobody is told that you looked.

**To undo it:** there is nothing to undo.

### Download a schedule

A downloaded list holds your staff's names and amounts, and for pension their PINs. Keep it safe, and send it only to who must have it.

**On the web**

1. Open **Tax and pension** and press the line you want.
2. Press **Download**. For pension, confirm with your passkey.
3. The file is saved on your computer, with a name such as `pension-november-2026.csv`. It opens in Excel or Google Sheets.

**On the phone**

1. Open **Tax and pension** and tap the line you want.
2. Tap **Download**. For pension, confirm with your passkey.
3. Choose where to keep or send the file.

**In chat**

A file cannot be asked for by typing. Open the link in the answer and download it there.

**What happens next:** you have a list with each name and amount, and the total at the end. A pension list also has each person's PFA and PIN. Taskiem keeps no copy of the file, but the business's Audit log records who downloaded it.

**To undo it:** delete the file yourself. Taskiem cannot call it back.

### See the pension PINs

You need a passkey: the fingerprint, face or screen lock you use to sign in. Set it up first if you have none. See Passkeys and codes (`settings/passkeys-and-codes`).

Never write a pension PIN to anybody in a message, Taskiem's staff included.

**On the web**

1. Open **Tax and pension** and press a **Pension** line. Each PIN shows only its last four characters.
2. Press **Show PINs** and confirm with your passkey.

**On the phone**

1. Open **Tax and pension** and tap a **Pension** line.
2. Tap **Show the PINs** and confirm with your passkey.

**In chat**

PINs are never shown in chat.

If nobody on the list has a PIN or a PFA on file, there is nothing to show, and the button does not come.

**What happens next:** each PIN and PFA shows in full until you leave the page. The Audit log records that you looked, but not the PINs.

**To undo it:** on the web, leave the page or load it again. On the phone, tap **Hide the PINs**.

## Every setting

There are no settings here. Which of these are taken, and at what rate, is set in Payrolla. How your payroll is set up (`payroll/payroll-setup`) shows them.

## Messages it sends

None. Taskiem does not remind you when a date is near, so note the dates yourself.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "No tax or pension to pay yet. It's worked out when a payroll is locked." (on the phone, "Nothing to pay yet") | No payroll is locked | Approve and lock the payroll first |
| "There's no pension schedule for" a month "yet. Schedules are ready once that month's payroll is locked." | That month is not locked, or that kind is not taken | Lock that month's payroll, or look at **Deductions in force** in **Payroll settings** |
| "Payrolla hasn't allowed Taskiem to read your tax and pension schedules. Reconnect Payrolla and allow Read statutory reports." | It was not allowed when Payrolla was connected | The owner opens **Payroll settings** on the web, presses **Reconnect Payrolla**, and allows everything Payrolla asks |
| "Ask the owner to allow Read statutory reports in Payrolla." | The same, and you are not the owner | Ask the owner |
| "You need a passkey for this, and you have none yet." (web) | Pension PINs need a passkey | Press **Add one under Account**, add a passkey, then come back and try again |
| "That passkey did not confirm this. Try again." | The passkey was stopped or did not match | Press the button again |
| "PIN not on file" or "PFA not on file" | Payrolla does not have it for that person | Add it for them in Payrolla |
| "Say which month, for example: pension schedule for december" | Taskiem did not understand the month you typed | Type the month's name, such as `pension schedule for december` |
| You paid, and it still says **To pay** | Payrolla does not have it as paid | Look in Payrolla. It cannot be marked as paid in Taskiem |
| An amount looks wrong | Payrolla worked it out from the payroll | Check that month's payroll, then ask Payrolla |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and open the page again |
| "Payroll isn't connected right now. The owner has been told." | Payrolla is not connected | Tell the owner yourself too |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not pay the tax, the pension or anything else on it.
- It does not file anything with the government.
- It does not let you mark something as paid, or change an amount or a date.
- It does not remind you of a date.
- It does not cover the business's other taxes, such as VAT or company tax.

## Questions people ask

**Does Taskiem pay the pension for me?** No. It shows how much, to whom and by when.

**Then how do I pay it?** This page does not cover that. Ask Payrolla what it does for your business, or your accountant.

**Where is December?** It comes once December's payroll is locked.

**Can my accountant see this page?** Only with a role that has a payroll permission. You can also download the list and give it to them.

**Can my staff see it?** Not without a payroll permission. Each person sees their own deductions on their payslip.

**Is the pension PIN the same as my payment PIN?** No. It is the person's number with their pension company.

## Related

- How your payroll is set up (`payroll/payroll-setup`): which deductions are taken, and at what rate.
- Approve a payroll (`payroll/approve-payroll`): what must happen before these amounts are ready.
- Payslips (`payroll/payslips`): what was taken from one person.
- Passkeys and codes (`settings/passkeys-and-codes`): set up a passkey.
- Audit log (`team/audit-log`): see who downloaded a list.
- Connect Payrolla (`payroll/connect-payrolla`): when Payrolla has not allowed Taskiem to read these.
