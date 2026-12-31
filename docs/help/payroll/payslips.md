---
id: payroll/payslips
title: Payslips
area: payroll
also_called: [pay slip, salary slip, wage slip, proof of salary, proof of income, breakdown of pay, deductions, net pay, gross pay, print payslip, payslip pdf, send payslip, payslip link]
for: [staff, owner]
who_can_see: [the person paid, owner, a role you made that may see the payroll]
who_can_change: [nobody in Taskiem; Payrolla makes it]
needs: [a business that pays its people through Payrolla, a payroll that is locked]
on: [web, phone, chat]
sources: [web/src/App.tsx, web/src/pages/Payslip.tsx, web/src/pages/PayrollRun.tsx, web/src/pages/PayrollTeam.tsx, web/src/lib/payroll.ts, mobile/lib/chat/payslip.dart, mobile/lib/chat/payroll_run.dart, mobile/lib/chat/payroll_page.dart, api/payroll_payment.go, api/payroll_payment_chat.go, api/chat_confined.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 5feccd753
---

# Payslips

## What it is

A payslip shows one person's pay for one month: what they earned, what was taken off, and what reaches their bank.

Payrolla, the separate company that works out the pay, makes the figures. Taskiem shows them. If you are paid, you open your own. If you run the payroll, you can open anybody's, save it as a PDF, or send a link to someone who does not use Taskiem.

## When to use it

- You want to know why you got less than your full salary.
- A bank, a landlord or an embassy asks for proof of your pay.
- You pay people, and one of them asks for a payslip.
- Somebody you pay is not on Taskiem.

## Words you will see

- **Basic, Housing, Transport**: the parts your pay is made of.
- **Gross pay**: everything you earned, before anything is taken off.
- **Tax (PAYE)**: income tax taken from your pay for the state.
- **Pension (yours)**: what is taken from your pay for your pension.
- **NHF**: the National Housing Fund.
- **Net pay**: what is sent to your bank.
- **The business also pays**: what your employer adds on top, such as its part of your pension. It is not taken from your pay.
- **Locked**: the month's payroll is finished and can no longer change.

You may also see a bonus, a loan or another deduction, as Payrolla has it.

## Where to find it

- **Web, your own:** in the menu, under Money, choose **My pay**. Press a month under **Payslips**.
- **Phone, your own:** open **Settings**, tap **My pay**, then a month under **Payslips**.
- **Web, somebody you pay:** in the menu, under Money, choose **Payroll**. Press the month under **Each payroll**. Under **Each person**, press **Payslip** on their line.
- **Phone, somebody you pay:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**, then **Payroll**. Tap the month, tap the person, then **Open the payslip**.
- **Chat, your own only:** type `my payslip`.

## Who can use it

**The person paid** sees their own payslips, and nobody else's.

**An owner** sees everybody's.

**Other staff** see other people's only with a role you made that has **payroll.read**. Preparing or approving payroll is not enough by itself. The ready-made roles, such as Admin and Shift manager, do not have it. Making your own roles may need a plan that has it.

**Staff with only the gate role at a school** cannot open their payslip in Taskiem, because many people share the gate's phone. Give them the PDF or a link. Staff whose only role is Sales person open theirs from **My pay** on the desk.

## How to

### Open your own payslip

**On the web**

1. In the menu, under Money, choose **My pay**.
2. Under **Payslips**, press the month.

**On the phone**

1. Open **Settings** and tap **My pay**.
2. Tap **See the payslip** for the newest one, or tap a month.

**In chat**

Type `my payslip`. In the chat with Taskiem in the app or on the web you get a card. On the web, press **See the breakdown** to read it there, or **Open** for the full page. On the phone, tap **Open the payslip**. On WhatsApp, Telegram and Slack you get a link that opens after you sign in.

**What happens next:** the payslip opens with your net pay at the top, then each line.

**To undo it:** there is nothing to undo.

### Save a payslip as a PDF

A PDF shows what somebody earns. Take care who you give it to.

**On the web**

1. Open the payslip.
2. Press **Save as PDF**. The file is named after the month, such as payslip-november-2026.pdf.

**On the phone**

1. Open the payslip and tap **Save as PDF**.
2. Choose where to keep it or who to share it with.

**In chat**

You cannot get the PDF by typing. Open the payslip from its card or link first.

**What happens next:** the PDF is on your device, with your business's name on it. Taskiem does not keep a copy. It makes a new one each time you ask.

**To undo it:** delete the file from your device.

### Send a payslip to somebody who is not on Taskiem

This is for those who may see the payroll. Anybody with the link and the last four digits of the person's phone number can open it, so send it only to that person. Staff on Taskiem do not need it.

**On the web**

1. Open the person's payslip and press **Send a link**.
2. Copy the address that shows.
3. Send it to them yourself, by text or WhatsApp.

**On the phone**

1. Open the person's payslip and tap **Send a link**.
2. Tap **Copy** or **Share the link**, and send it to them.

**In chat**

You cannot make a link by typing.

**What happens next:** the person opens the link and types the last four digits of their phone. It works for 7 days. Taskiem does not send it for you.

**To undo it:** Taskiem cannot stop a link once it is made. It stops by itself after 7 days.

## Every setting

A payslip has no settings in Taskiem. One switch in Payrolla matters.

### Payslip links

- **What it does:** lets your business make links to payslips from Taskiem.
- **Choices:** on or off.
- **Starts as:** what you chose in Payrolla.
- **When you change it:** when it is off, **Send a link** says so. Opening payslips and saving PDFs still work.
- **Who can change it:** somebody who may change your business's settings in Payrolla.
- **Where:** in Payrolla, **Settings**, then **Connected apps**. It is not in Taskiem.

## Messages it sends

| Message | Who gets it | When | Where |
| --- | --- | --- | --- |
| "Your payslip for November is ready" | The person paid, if they are linked to Payrolla in Taskiem | Payrolla gives out the payslip | A card in their chat with Taskiem, with the net pay |
| "Your payslip for November is ready. Open it in Taskiem. You'll sign in first." | The same person | At the same time | One chat app they linked: WhatsApp, or else Telegram, or else Slack. The amount is not in it |

Somebody who is not linked gets nothing from Taskiem.

When you open, save or link another person's payslip, it is written in your business's record of who did what. That person is not told.

WhatsApp, Telegram and Slack messages may not be on yet for every business.

## If something goes wrong

| What it says | What it means | What to do |
| --- | --- | --- |
| "This payslip is ready once the payroll is locked." | The month is not finished | Wait until it is approved and locked |
| "You have no payslips yet. They come once a payroll is locked." | No finished month has you in it | Ask your employer if you were in this month's payroll |
| "You're not linked to payroll here yet. Ask your employer." | Taskiem does not know who you are in Payrolla | Ask the owner to link you under **Staff in Payrolla** |
| "Payslip links are off. Turn them on in Payrolla, Settings, Connected apps." | Your business has not allowed links | Turn them on in Payrolla, or save the PDF |
| "You do not have access to this. An owner can give it to you, under Team." | You opened another person's payslip without a role that may see the payroll | Open your own from **My pay**, or ask the owner |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is slow or down | Try again in a minute |

### A figure looks wrong

If you are paid, ask your employer. If you run the payroll, look at the person's pay on **Team** and at the bonuses and deductions of that month. A locked payroll cannot be changed. Put it right in the next one.

### The link does not open for them

It may be older than 7 days: make a new one. They must type the last four digits of the phone number Payrolla has for them, which may be an old number.

## What it does not do

- It does not change any figure. Payrolla works them out.
- It does not show the bank account number the pay went to. The last 4 digits are on My pay.
- It does not make a payslip for people you pay outside Payrolla.
- It does not send all payslips at once to people who are not on Taskiem. Make a link for each.
- It does not put the figures in a WhatsApp, Telegram or Slack message.
- It does not make a yearly tax paper for one person.

## Questions people ask

**Why is my net pay less than my salary?** Your salary is the gross pay. Tax, your pension and other deductions are taken from it. Each one has its own line.

**Is the employer's pension taken from me?** No. Lines under **The business also pays** are paid by your employer on top.

**Can I open it before pay day?** Yes, once the payroll is locked. It says **Not paid yet** until the money goes.

**Will my bank accept the PDF?** That is for your bank to say. It has your name, your employer's name, the month and every line.

**Can my manager see my payslip?** Only if the owner gave them a role that may see the payroll.

**My worker has no smartphone. How do I give him his payslip?** Save it as a PDF and print it.

**Can I get last year's payslips?** You can open every finished month Payrolla shows for you, under **Payslips** on My pay.

## Related

- My pay (`payroll/my-pay`): your salary account and your list of payslips.
- Payroll payments (`payroll/payroll-payments`): who was paid, and who was not.
- Bonuses and deductions (`payroll/bonuses-and-deductions`): what adds to pay or takes from it.
- Tax and pension (`payroll/tax-and-pension`): what the business pays for everybody.
- Staff in Payrolla (`payroll/staff-in-payrolla`): linking a person so that they get their payslip.
- Members and their roles (`team/members-and-roles`): letting somebody else see the payroll.
