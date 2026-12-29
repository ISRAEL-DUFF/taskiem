---
id: money/your-accountant
title: Your accountant
area: money
also_called: [accountant, bookkeeper, auditor's files, send to my accountant, email my accountant, accountant email, weekly money to accountant, statement PDF, accounting journal, money log CSV, files for my accountant, tax files]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone]
sources: [api/money_accountant.go, api/chat_money_week.go, engine/moneydigest/weekly.go, engine/moneyreport/moneyreport.go, engine/access/access.go, web/src/pages/MoneyAccountant.tsx, web/src/pages/ChatMoneyWeekCard.tsx, web/src/lib/moneyweek.ts, web/src/pages/MoneyInSettings.tsx, mobile/lib/chat/money_week_card.dart, mobile/lib/chat/money_page.dart]
verified: 128473e87
---

# Your accountant

## What it is

You can save your accountant's name and email in Taskiem once. Then, each Monday, you can email them last week's money with one button.

Taskiem never sends the files by itself. Somebody in your business must press the button each time.

## When to use it

- Your accountant asks you every week for your money records.
- You have a new accountant, or their email changed.
- You want to choose which files they get.

## Words you will see

- **Monday's card**: a card in your chat with Taskiem that shows last week's money.
- **Statement (PDF)**: a list of money in and out that is easy to read and print.
- **Money log (CSV)**: the same payments as a list that opens in Excel.
- **Invoices (CSV)**: the invoices you sent that week, with the amount, what was paid and what is left.
- **Accounting journal (CSV)**: the week's money written the way accounting programs need it.
- **CSV**: a plain list that opens in Excel or Google Sheets.

## Where to find it

- **To save the accountant on the web:** in the menu, under Money, choose **Money**, then **Settings**. **Your accountant** is at the bottom of the page.
- **To save the accountant on the phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Your accountant**.
- **To send the files:** open your chat with Taskiem, on the web or the phone, and find Monday's card. It starts with **Money** and the days of the week.
- **WhatsApp and Telegram:** you cannot do this there.

## Who can use it

**To save or change the accountant:** an owner, an admin, a shift manager and an operator.

**To send the files:** anyone who can see money and has Monday's card. That can also be a cashier, an auditor or a viewer, once an accountant is saved. They cannot change the name, the email or the files.

**Who gets Monday's card:** owners get it. Anyone else who can see money must first turn on **Daily money summary** on the web, in **Settings**, **Notifications**.

The **Money and invoices** part of Taskiem must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Save your accountant

Check the email letter by letter. The files show your business's money, and an email that was sent cannot be called back.

**On the web**

1. In the menu, under Money, choose **Money**, then **Settings**.
2. Under **Your accountant**, fill in **Name** and **Email**.
3. Under **Files**, tick the files they should get.
4. Press **Save**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Your accountant**.
2. Fill in **Name** and **Email**.
3. Under **Files**, tap the files they should get.
4. Tap **Save**.

**What happens next:** on the web you see "Your accountant is saved." Nothing is sent to the accountant yet, and they are not told.

**To undo it:** write another name and email and save again, or remove the accountant.

### Remove your accountant

**On the web**

1. In the menu, under Money, choose **Money**, then **Settings**.
2. Under **Your accountant**, press **Remove**.
3. Read the question and press **Remove** again.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Your accountant**.
2. Tap **Remove your accountant**, then **Remove**.

**What happens next:** nothing more can be sent to them from Taskiem. The files they got already stay with them. They are not told.

**To undo it:** save them again.

### Email last week's money

**This sends an email to a person outside your business. It cannot be called back.**

**On the web**

1. Open your chat with Taskiem and find Monday's card.
2. Press **Send to my accountant**.
3. Check the **Name**, the **Email** and the **Files**. If you change them here, the change is saved too.
4. Press **Email the files**.

**On the phone**

1. Open your chat with Taskiem and find Monday's card.
2. Tap **Send to accountant**.
3. Check the **Name**, the **Email** and the **Files**. If you change them here, the change is saved too.
4. Tap **Email the files**.

**What happens next:** the accountant gets one email with the files. In your chat you see, for example, "Sent the week's money to Bola Adeyemi".

**To undo it:** you cannot. If it went to the wrong person, tell them to delete it, and correct the email in Taskiem.

### Get the statement for yourself

**On the web**

1. Open your chat with Taskiem and find Monday's card.
2. Press **Get the statement (PDF)**.

**On the phone**

1. Open your chat with Taskiem and find Monday's card.
2. Tap **Statement (PDF)**. You can then save it or share it.

**What happens next:** you get last week's statement as a file. Nothing is sent to the accountant.

**To undo it:** there is nothing to undo.

## Every setting

### Name

- **What it does:** says who the email is for. The email starts with "Hello" and this name.
- **Choices:** up to 100 characters. It cannot be empty.
- **Starts as:** empty.
- **When you change it:** the next email uses the new name.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Your accountant**, and in the sheet that opens from Monday's card.

### Email

- **What it does:** says where the files go.
- **Choices:** one email address.
- **Starts as:** empty.
- **When you change it:** the next email goes to the new address. Emails already sent stay with the old one.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Your accountant**, and in the sheet that opens from Monday's card.

### Files

- **What it does:** chooses what is attached to the email.
- **Choices:** **Statement (PDF)**, **Money log (CSV)**, **Invoices (CSV)** and **Accounting journal (CSV)**. Choose at least one.
- **Starts as:** the first three are ticked. **Accounting journal (CSV)** is not.
- **When you change it:** the next email has the new files.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** in **Your accountant**, and in the sheet that opens from Monday's card.

## Messages it sends

**To your accountant, by email, only when someone presses Email the files.** It comes from your business's name "via Taskiem". The subject is like "Ada's Kitchen: money for 21 to 27 December 2026". It says who sent it, lists the files, and carries them. If the accountant replies, the reply goes to the email of the person who pressed the button.

The email says "Customers' names are left out of the invoices. The bank's own words on a payment may still name who paid." Such words are, for example, "NIP TRF FROM BOLA ADE" on a line from your bank statement. They are in the statement and the money log.

**To you:** a line in your own chat that it was sent.

**To your customers:** nothing.

## If something goes wrong

### I don't see Monday's card

- It comes on Monday from 8:00 in the morning. A week with no money in or out has no card.
- If you are not an owner, turn on **Daily money summary** first. The next card comes the Monday after.

### I can't change the accountant

On the web you see "Only someone who manages money can change your accountant." On the phone you see "Someone who manages money can change these." Ask an owner, an admin, a shift manager or an operator.

### The files were not sent

| What it says | What to do |
| --- | --- |
| "Write your accountant's name" | Fill in **Name**. |
| "Write your accountant's email, like bola@example.com" | Correct **Email**. Use one address only. |
| "Choose at least one file" | Tick a file. |
| "Someone who manages money adds your accountant in Money's settings." | No accountant is saved, and your role cannot add one. Ask an owner. |
| "Wait a moment before sending again." | Wait a minute, then try again. |
| "Your business emailed its accountant 10 times today. Try again tomorrow." | The most is 10 emails in a day for the whole business. |
| "The email could not be sent. Try again in a moment." | Try again later. |
| "Taskiem cannot send email yet" | Email is not on yet for your Taskiem. Download the files and send them yourself. |

### My accountant did not get it

Check the email address in **Your accountant**. Ask them to look in spam. Then open Monday's card and send again.

## What it does not do

- It does not send the files by itself each week.
- It does not send another week or a whole month. Only the week on the card is sent. For other days, download the files on the web, in **Money**, **Overview**, **Exports**, and send them yourself.
- It does not keep more than one accountant.
- It does not let the accountant sign in. To let them look for themselves, an owner can add them as a member with a role that only looks.
- It does not work out or pay your tax.

## Questions people ask

**Will Taskiem email my accountant every Monday?** No. You must press **Email the files** each time.

**Can I send last month's money?** Not with this button. Download the month on the web, in **Money**, **Overview**, **Exports**, and send it yourself.

**Can my cashier send it?** Yes, if an accountant is saved and the cashier gets Monday's card. The cashier cannot change where it goes.

**Which files should I choose?** Ask your accountant. The statement is for reading. The others open in Excel.

**Will my accountant see my customers' names?** Not in the invoices file. A name can be in the words of a bank payment.

**Can I add two accountants?** No. Save one, and that person can pass the files on.

## Related

- Money settings (`money/money-settings`): the page where the accountant is saved on the web.
- Transactions (`money/transactions`): seeing and downloading the payments of other days.
- Money (`money/money`): the figures on Monday's card, and turning the card on.
- Add a bank statement (`money/add-a-bank-statement`): giving Taskiem your bank's lines.
