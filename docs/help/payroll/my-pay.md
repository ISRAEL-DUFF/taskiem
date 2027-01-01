---
id: payroll/my-pay
title: My pay
area: payroll
also_called: [my salary, my wages, my payslip, my payslips, salary account, change my bank account, change my salary account, where my salary is paid, pay slip, my account in Payrolla, not linked to Payrolla, salary never enter]
for: [staff, owner]
who_can_see: [everyone on the team, for their own pay only]
who_can_change: [each person, for their own salary account; an approver then approves it]
needs: [a business that pays its people through Payrolla, your name in Payrolla linked to you in Taskiem, a phone number in Payrolla to change your account]
on: [web, phone, chat]
sources: [web/src/App.tsx, web/src/pages/PayrollTeam.tsx, web/src/pages/Payslip.tsx, web/src/pages/Payroll.tsx, web/src/lib/payrollteam.ts, mobile/lib/main.dart, mobile/lib/screens/you.dart, mobile/lib/chat/payroll_team.dart, mobile/lib/chat/payroll_page.dart, mobile/lib/chat/payslip.dart, api/payroll_team.go, api/payroll_team_heard.go, api/payroll_payment.go, api/payroll_payment_chat.go, api/payroll_chat_words.go, api/chat_office_find.go, api/chat_confined.go, api/desk.go, engine/lang/messages/en.json]
verified: f03e7c9a9
---

# My pay

## What it is

My pay is your own page about your salary. It shows the bank account your salary goes into, and all your payslips. You can ask for a new salary account there.

Your employer pays you through **Payrolla**, a separate company. Payrolla works out your pay and sends the money. Taskiem shows it to you.

Only your own pay is there. Your workmates cannot open it.

## When to use it

- You want to see how much you were paid this month, and what was taken off.
- You want to check which bank account your salary goes into.
- You changed your bank and want your salary there.
- You need a payslip to show a landlord or a bank.

## Words you will see

- **Salary account**: the bank account Payrolla pays you into. You see the bank and the last 4 digits only.
- **Payslip**: the paper for one month's pay. It shows what you earned, what was taken off and what you get.
- **Net pay**: what reaches your bank after tax, pension and other things are taken off.
- **Pay day**: the day the pay is sent.
- **Locked**: your employer has finished the month's payroll, and it can no longer change.
- **Waiting for your employer to approve**: you asked for a new account, and nobody has approved it yet.
- **Linked**: Taskiem knows which person in Payrolla is you.

## Where to find it

- **Web:** in the menu, under Money, choose **My pay**. If you may see the whole payroll, choose **Payroll**, then **My pay**.
- **Phone:** open the app's **Settings**. Under **Your account**, tap **My pay**. If you may see the whole payroll, it is at the bottom of the **Payroll** page, under **Yours**.
- **Chat:** type `my pay` for your payslips, or `open my pay` for a link to the page. For the newest payslip, type `my payslip`.

## Who can use it

**Everybody on the team** has My pay, for themselves. You need no special role. It is empty until your employer pays you through Payrolla and links you.

**Staff whose only role is Sales person** open it from the desk: press **My pay**, beside **Sign out**, on the web or the phone. In chat, `my payslips` works for them too.

**Staff with only the gate role at a school** cannot open it, because many people share the gate's phone. Ask your employer for your payslip as a PDF or a link.

**Your employer:** the owner, and anybody the owner lets see the payroll, can see your pay and your payslips too.

## How to

### See what you were paid

**On the web**

1. In the menu, under Money, choose **My pay**.
2. Look under **Payslips**. Each month shows the amount, whether it is paid, and the pay day.
3. Press a month to see what you earned and what was taken off.

**On the phone**

1. Open **Settings** and tap **My pay**.
2. The newest month is at the top. When you have more than one, bars show up to your last five months side by side.
3. Tap **See the payslip**, or tap a month under **Payslips**.

**In chat**

Type `my payslip` for the newest one, or `my payslips` for the last 6. In the chat with Taskiem in the app or on the web, each comes as a card: press **Open** or **Open the payslip**. On WhatsApp, Telegram and Slack you get a link, and you sign in to open it. Your pay is never written in a message there.

**What happens next:** the payslip opens. Nobody is told that you looked at your own payslip.

**To undo it:** there is nothing to undo. Looking changes nothing.

### Change your salary account

Have the phone whose number Payrolla has for you. Payrolla texts a code to it. Your new account must also be approved at work, so ask some days before pay day.

**On the web**

1. Open **My pay** and press **Change my salary account**.
2. Choose the **Bank** and type the 10-digit **Account number**. Press **Continue**.
3. Read the name under **Is this your account?** It is the name the bank has. If it is not you, press **It's not mine**.
4. Type **The code from Payrolla** and press **Yes, it's mine**.

**On the phone**

1. Open **My pay**. Beside **Salary account**, tap **Change**.
2. Choose the bank, type the account number and tap **Continue**.
3. Read the name under **Is this your account?** If it is not you, close it.
4. Type the code and tap **Yes, it's mine**.

**In chat**

Type `change my salary account`. You get a link to My pay. You cannot give the account number or the code in the chat.

**What happens next:** the page says "Held for your employer to approve." and shows the account you are still paid into. Approvers who linked their Payrolla account are told. If none has, those who may approve are told to link theirs. When they approve it, your next pay goes to the new account.

**To undo it:** before you type the code, close the form and nothing changes. After that you cannot take it back on My pay. Ask your employer to reject it, or ask for another account: the newer request takes the place of the older one.

### Check the phone number Payrolla has for you

**On the web**

Open **My pay** and look at **Your phone in Payrolla**.

**On the phone**

Open **My pay** and look at **Your phone in Payrolla**, under your salary account.

**In chat**

You cannot see it by typing.

**What happens next:** if the number is old, ask your employer to change it in Payrolla before you ask for a new salary account. Taskiem cannot change it.

**To undo it:** there is nothing to undo.

## Every setting

My pay has no switches. The one thing you can change is your salary account.

### Salary account

- **What it does:** tells Payrolla where to send your pay.
- **Choices:** an account at any bank in the list, with 10 digits. The bank must know the account.
- **Starts as:** the account your employer gave when they added you to payroll, or "No account yet".
- **When you change it:** nothing moves until it is approved. Until then you are paid into the old account. Pay already sent does not move.
- **Who can change it:** you, with a code from Payrolla. Somebody who prepares payroll in your business can ask for you. An approver must approve it.
- **Where:** web, **My pay**, **Change my salary account**. Phone, **My pay**, **Change**.

## Messages it sends

| Message | Who gets it | When | Where |
| --- | --- | --- | --- |
| "Your payslip for November is ready" | You | Payrolla gives out the payslip | A card in your chat with Taskiem. Also one chat app you linked, with a link and no amount |
| A code of 6 digits | You | You ask for a new salary account, or press **Send a new code** | A text from Payrolla to the phone it has for you |
| "Your new salary account was approved. You're paid into it from now on." | You | An approver approves it | The bell on the web, and your linked WhatsApp or Telegram, or else email |
| "Your salary account change was not approved. You're still paid into your current account." and why, if your employer gave a reason in Taskiem. If not, "Ask your employer why." | You | An approver rejects it | The bell on the web, and your linked WhatsApp or Telegram, or else email |
| Your new account is waiting | Those who approve payroll and linked their Payrolla account. If none did, everybody who may approve | You type the code | The bell on the web, and their linked WhatsApp or Telegram, or else email |

The payslip can be open on My pay before the message comes. You can turn off the chat and email messages about your account under **Things to put right**, on the web in **Settings**, **Notifications**. Messages on WhatsApp, Telegram, Slack and email may not be on yet for every business.

Never give the code to anybody, not even your employer or somebody who says they are from Taskiem or Payrolla. Taskiem never asks you to send an account number, a PIN or a code in a message.

## If something goes wrong

### My pay is empty

| What it says | What it means | What to do |
| --- | --- | --- |
| "You're not linked to Payrolla in this business yet. Ask the owner to add you to payroll." | Your employer has not added you to payroll, or has not linked you in Taskiem | Ask the owner to add you, or to link you under **Staff in Payrolla** |
| "You're not linked to payroll here yet. Ask your employer." | The same, in chat | Ask the owner |
| "No payslips yet. They come once a payroll is locked." | No month with you in it is finished yet | Wait for pay day, or ask your employer |
| "Payroll isn't connected right now. The owner has been told." | Your business is not joined to Payrolla now | Ask the owner. Your payslips come back when it is connected again |

If you work for more than one business in Taskiem, switch to the right one first.

### My salary did not come

Open the newest payslip and read the word at the top.

| Word | What to do |
| --- | --- |
| **Not paid yet** | Look at the pay day. If it has passed, ask your employer |
| **On its way** | Payrolla has sent it. Give the bank time |
| **Paid** | Payrolla says it arrived. Check that the bank and the last 4 digits under **Salary account** are yours, then ask your bank |
| **Not paid** or **Returned by the bank** | It did not reach you. Ask your employer. The account may be closed or wrong |

### I can't change my salary account

| What it says | What to do |
| --- | --- |
| "The bank has no such account. Check the number and the bank." | Check all 10 digits, and that you chose the right bank |
| "You're already paid into that account." | Nothing to do |
| "That code isn't right. Check it and type it again." | Use the newest code Payrolla sent |
| "That code has expired.", "Too many wrong tries for that code." or "That code was already used." | Press **Send a new code** |
| "Payrolla has sent you too many codes. Try again in 30 minutes." | Wait 30 minutes, then ask again |
| "Payrolla has no phone number for you, so it can't send you a code. Ask your employer to change your account." | Your employer asks for the new account from **Team** in Payroll |
| "This person has left, so their account can't be changed." | Your employment has ended in Payrolla. Ask your employer |

If you press **Send a new code** and no text comes, look at the number under **Your phone in Payrolla**. It is the one the code goes to.

If the bank's name for the account is not yours, do not type the code.

### I did not ask for a new account, but a code came

Do not give the code to anybody. Open **My pay** and see if a new account is waiting. Tell your employer at once.

## What it does not do

- It does not pay you. Payrolla sends the money when your employer has approved the payroll.
- It does not change your pay, your tax or your name. Ask your employer.
- It does not change the phone number in Payrolla. Your employer does that in Payrolla.
- It does not show your full account number.
- It does not show what other people earn.
- It does not lend you money or pay you early.
- It does not split your salary between two accounts.

## Questions people ask

**Will my salary go to my new account this month?** Only if it is approved before the pay is sent. Until then it goes to the old account.

**Is this the same as the account under Where we pay them?** No. That one is for other payments from your employer, such as expenses. Your salary goes to the account on My pay.

**My payslip says Paid but I see nothing.** Check the last 4 digits of your salary account on My pay. If they are yours, ask your bank. If not, tell your employer.

**My tax or pension looks wrong. Can Taskiem fix it?** No. Payrolla works it out from what your employer gave. Ask your employer.

**Can I still see payslips after I leave?** Not in Taskiem, once you are removed from the business's team. Save them as PDF before you go.

**Can I add myself to payroll?** No. The owner, or whoever prepares the payroll, adds you.

**Dem fit see my salary for WhatsApp?** No. The message only says your payslip is ready. You sign in to see the amount.

## Related

- Payslips (`payroll/payslips`): what each line means, and saving a PDF.
- Account changes (`payroll/account-changes`): how your employer approves a new account.
- Staff in Payrolla (`payroll/staff-in-payrolla`): how the owner links you.
- Add someone to payroll (`payroll/add-to-payroll`): how you are added.
- Link WhatsApp (`settings/link-whatsapp`): getting the payslip message on WhatsApp.
- Notifications (`settings/notifications`): what is told to you, and where.
