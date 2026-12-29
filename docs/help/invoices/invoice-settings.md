---
id: invoices/invoice-settings
title: Invoice settings
area: invoices
also_called: [invoice number, invoice prefix, change invoice number, numbering, transfer fee, part payment, instalments, bank account on invoices, account number for payment, credit terms, payment terms, days to pay, auto match, automatic matching]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/Invoices.tsx, web/src/lib/invoices.ts, web/src/lib/invoicebank.ts, web/src/App.tsx, mobile/lib/chat/invoices_page.dart, mobile/lib/chat/invoice_bank.dart, api/invoices.go, api/invoice_bank.go, api/chat_debtors.go, engine/invoicing/invoicing.go, engine/invoicing/book.go, engine/matching/matching.go, engine/access/access.go, engine/lang/messages/en.json, docs/invoices.md, docs/matching.md, docs/spec/invoice-bank-account.md]
verified: 56015c99e
---

# Invoice settings

## What it is

Invoice settings hold your usual choices for invoices, so you do not set them each time. They cover the numbers on your invoices, who pays the transfer fee, whether customers may pay part, and the bank account customers can pay into. They also say how long customers have to pay a debt you write down in chat.

These choices are for new invoices. An invoice you already made keeps what it had.

## When to use it

- You want your invoices to start with your own letters, such as AK-0101.
- You already used invoice numbers elsewhere and want to go on from there.
- You want customers to be able to pay in parts.
- You have no payment company connected, and want your bank account number on your invoices.
- You want debts you write down in chat to have a due date.

## Words you will see

- **Number prefix**: the letters in front of an invoice's number. In INV-0042, it is INV-.
- **Payments connection**: the payment company account that takes your customers' money, such as Paystack.
- **Transfer fee**: what the payment company charges when a customer pays.
- **Match**: count money that came in on the invoice it was for.
- **Strong suggestion**: a payment that clearly fits one invoice, for example the same amount and the customer's name.
- **Credit terms**: how long customers have to pay a debt.
- **Notebook debt**: a debt you wrote down in chat, such as "Ada owes 5,000". Taskiem did not send it to the customer.
- **Passkey**: signing in with your fingerprint, face or phone lock instead of a password.
- **Authenticator code**: a 6-digit code from an app on your phone.

## Where to find it

- **Web:** in the menu, under Money, choose **Invoices**, then **Settings** at the top.
- **Phone:** tap the **Today** tab, then the **Money in today** amount, then **Invoices**. Tap the gear at the top.
- **Chat:** only credit terms. In your chat with Taskiem, type `credit terms 14 days`.

## Who can use it

An owner, an admin, a shift manager and an operator can change these settings. So can anyone given a role of your own making that includes managing invoices.

Only an owner can set, change or take off **Your bank account**. They confirm with a passkey or an authenticator code.

A cashier, an auditor and a viewer can look at the settings but not change them.

The **Money and invoices** part of Taskiem must be on for your business. An owner turns it on on the web, in **Settings**, **What your business uses**.

Taking card and transfer payments through a payment company, and the Taskiem wallet, may not be on yet for every business.

## How to

### Change how your invoices are numbered

The next number can only go up. **You cannot bring it back down**, so check it before you save.

**On the web**

1. In the menu, choose **Invoices**, then **Settings**.
2. Type the **Number prefix**, such as `AK-`. Use letters, digits and -. Do not use /, because an invoice with / in its number does not open on its own page.
3. Type the **Next number**. Under it you see "The next invoice is" and the number it will have.
4. Press **Save settings**. You see "Settings saved".

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Invoices**, then the gear.
2. Change **Number prefix** and **Next number**. The big number at the top, **Your next invoice**, shows how it will look.
3. Tap **Save settings**.

**In chat**

You cannot change numbers from chat.

**What happens next:** the next invoice gets the new number. Debts you write down in chat take numbers from the same list. Invoices you already made keep their numbers. If your numbers no longer start with INV-, you cannot void an invoice in chat by typing its number.

**To undo it:** you can change the prefix back. The number cannot go back down.

### Let customers pay part of an invoice

**On the web**

1. In the menu, choose **Invoices**, then **Settings**.
2. Tick **Customers may pay part of an invoice**.
3. Press **Save settings**.

**On the phone**

1. Open **Invoices**, then tap the gear.
2. Turn on **Customers may pay part of an invoice**.
3. Tap **Save settings**.

**In chat**

You cannot change this from chat.

**What happens next:** on new invoices, the customer can choose how much to pay on the invoice's page. You can still turn it off for one invoice while you make it. Invoices you already made do not change.

**To undo it:** turn it off and save. Invoices made while it was on still allow part payment.

### Choose who pays the transfer fee

**On the web**

1. In the menu, choose **Invoices**, then **Settings**.
2. Under **Who pays the transfer fee**, choose **The business** or **The customer**.
3. Press **Save settings**.

**On the phone**

1. Open **Invoices**, then tap the gear.
2. Under **Who pays the transfer fee**, tap **The business** or **The customer**.
3. Tap **Save settings**.

**In chat**

You cannot change this from chat.

**What happens next:** new invoices follow your choice. You can choose differently for one invoice while you make it.

**To undo it:** choose the other one and save.

### Put your bank account on your invoices

Only an owner can do this. Customers' money will go to this account, so check every digit. Every owner is told.

**On the web**

1. In the menu, choose **Invoices**, then **Settings**.
2. Under **Getting paid**, beside **Your bank account**, press **Set it**. If one is there already, press **Change**.
3. Choose the **Bank**. Type the **Account number** and the **Account name** as your bank shows it.
4. Press **Save with passkey** and confirm it is you.

**On the phone**

1. Open **Invoices**, then tap the gear.
2. Under **Getting paid**, tap **Your bank account**.
3. Choose the **Bank** and type the **Account number**. Type the **Account name** if it is asked for.
4. Tap **Save with passkey** and confirm it is you. You see "Bank account saved".

**In chat**

You cannot set your bank account from chat.

**What happens next:** the row says **In use** if customers see the account on your invoices now. It says **Not in use** if a payments connection or your Taskiem wallet takes the money instead. Then customers do not see the account. Taskiem may not see money sent straight to your bank. When it comes, check that it is counted on the invoice, and record it yourself if it is not.

**To undo it:** take the account off, or change it to another.

### Take your bank account off your invoices

Only an owner can do this. Every owner is told.

**On the web**

1. In the menu, choose **Invoices**, then **Settings**.
2. Under **Getting paid**, press **Take it off**.
3. Read the question and press **Take it off** again, then confirm it is you. To stop, press **Keep it**.

**On the phone**

1. Open **Invoices**, then tap the gear.
2. Tap **Your bank account**, then **Take it off**.
3. Tap **Take it off** again and confirm it is you.

**In chat**

You cannot do this from chat.

**What happens next:** customers no longer see the account on your invoices. Money already sent to it is not affected. A customer may still have a PDF or a note with the old number, so tell them if you closed the account.

**To undo it:** set the account again.

### Set how long customers have to pay a debt

This is for debts you write down in chat. The due date of an invoice you send is set on the invoice.

**On the web**

1. In the menu, choose **Invoices**, then **Settings**. Go down to **Credit terms**.
2. Under **Customers have**, choose **Same day**, **7 days**, **14 days**, **30 days**, **No fixed time** or **Other**. For **Other**, type the days.
3. Under **Due by**, choose **End of the day** or **A time**.
4. To move debts you already wrote down, tick **Change open debts too**.
5. Press **Save credit terms**. This is a different button from **Save settings**.

**On the phone**

1. Open **Invoices**, then tap the gear. Scroll to **Credit terms**.
2. Choose under **Customers have** and **Due by**.
3. To move debts you already wrote down, turn on **Also date the open debts by these terms**.
4. Tap **Save credit terms**.

**In chat**

1. In your chat with Taskiem, type `credit terms 14 days`. You can add a time: `credit terms 1 day by 5pm`. Or type `credit terms same day` or `credit terms none`.
2. Taskiem says "Customers now have 14 days to pay what they owe". The new terms are already saved.
3. If there are open debts, it asks whether to apply the terms to them too. Reply `yes` or `no`. After `no`, Taskiem says nothing more.

The first time you write down a debt, Taskiem also asks how long you give customers to pay.

**What happens next:** each new debt is due that many days after you write it down. Debts already open keep their dates, unless you chose to change them.

**To undo it:** set the old terms again. If you changed open debts too, choose that again to move them back.

### Let Taskiem match clear payments by itself

**On the web**

1. In the menu, choose **Invoices**, then **Settings**.
2. Tick **Match strong suggestions automatically**.
3. Press **Save settings**.

**On the phone**

1. Open **Invoices**, then tap the gear.
2. Turn on **Match strong suggestions automatically**.
3. Tap **Save settings**.

**In chat**

You cannot change this from chat.

**What happens next:** when a payment clearly fits one invoice or shop order, Taskiem counts it without asking you. The invoice says **Matched automatically** and gives the reasons. If two fit about equally well, it leaves the payment for you.

**To undo it:** turn it off and save. To take out one wrong match, open the invoice and press **Undo** beside the payment.

## Every setting

### Number prefix

- **What it does:** sets what comes in front of each new invoice's number.
- **Choices:** up to 12 characters: letters, digits, -, _ or /. Leave out /, because an invoice with / in its number does not open on its own page.
- **Starts as:** INV-
- **When you change it:** only new invoices and new debts use it.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, on the web and the phone.

### Next number

- **What it does:** sets the number the next invoice or debt will have. INV- and 42 make INV-0042.
- **Choices:** a whole number, the same as now or higher.
- **Starts as:** 1. It goes up by itself with each invoice or debt.
- **When you change it:** it cannot go back down, so no number is given twice. The numbers you skip stay unused.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, on the web and the phone.

### Payments connection

- **What it does:** names the payment company account that takes the money for your invoices.
- **Choices:** the name of one of your connections. Leave it empty for `main`.
- **Starts as:** `main`.
- **When you change it:** only new invoices use it. Invoices already made keep the one they had.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, on the web and the phone.

### Who pays the transfer fee

- **What it does:** decides who bears the payment company's fee when a customer pays online.
- **Choices:** **The business**: the customer pays the invoice's amount, and the fee comes out of what you receive. **The customer**: the fee is added to what the customer pays, where the payment company allows it.
- **Starts as:** **The business**.
- **When you change it:** only new invoices follow it.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, on the web and the phone.

### Customers may pay part of an invoice

- **What it does:** lets customers choose how much to pay on the invoice's page, instead of all of it.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** only new invoices follow it.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, on the web and the phone.

### Match strong suggestions automatically

- **What it does:** counts a payment without asking you, when it clearly fits one invoice or shop order.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** Taskiem starts or stops matching by itself. Matches already made stay.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, on the web and the phone.

### Your bank account

- **What it does:** shows your bank account to customers on the invoice's page, its PDF and their chat, so they can pay into it.
- **Choices:** a bank, a 10-digit account number and the account name.
- **Starts as:** none.
- **When you change it:** customers see the new account at once, if it is **In use**. It is in use only while no payments connection or Taskiem wallet takes your invoices' money. Every owner is told.
- **Who can change it:** an owner only, with a passkey or an authenticator code.
- **Where:** Invoice settings, under **Getting paid**, on the web and the phone.

### Customers have

- **What it does:** says how long customers have to pay a debt you write down in chat.
- **Choices:** **Same day**, **7 days**, **14 days**, **30 days**, **No fixed time**, or **Other** with 1 to 365 days.
- **Starts as:** not chosen. Until you choose, these debts have no due date. The form shows 14 days ready to save.
- **When you change it:** new debts follow it. With **No fixed time**, debts are never overdue and no reminders go.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, under **Credit terms**. In chat, type `credit terms` and the days.

### Due by

- **What it does:** says at what time on the last day a debt becomes late.
- **Choices:** **End of the day** or **A time**. Times are Lagos time.
- **Starts as:** **End of the day**.
- **When you change it:** new debts follow it. With **Same day** and a time, a debt you write down after that time is due the next day.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, under **Credit terms**. In chat, add the time, such as `by 5pm`.

### Change open debts too

- **What it does:** gives the debts you already wrote down new due dates from these terms. On the phone it is called **Also date the open debts by these terms**.
- **Choices:** on or off, each time you save.
- **Starts as:** off.
- **When you change it:** each open debt is counted from the day you wrote it down, so some may be late at once. Debts you already sent to the customer do not change.
- **Who can change it:** anyone who can manage invoices.
- **Where:** Invoice settings, under **Credit terms**. In chat, Taskiem asks after you set the terms.

## Messages it sends

- **When your bank account is set or changed:** every owner is told "Your bank account for payments changed", with the bank and the last four digits. It adds: "If none of your owners did this, change it back and check who can sign in."
- **When it is taken off:** every owner is told "Your bank account for payments was taken off".

Owners see these in Taskiem's notifications, and on WhatsApp or Telegram if they linked it. You cannot turn them off here. Customers are not told when you change any setting.

## If something goes wrong

### I can't see the settings, or can't change them

- "You can see these settings. Someone who manages invoices can change them.": your role can look only. Ask an owner to change it.
- "Only an owner can set or change it.": the bank account is for owners only.
- "Money and invoices is not turned on for your business.": an owner turns it on on the web, in **Settings**, **What your business uses**.

### The settings will not save

| What it says | What to do |
| --- | --- |
| "The prefix is at most 12 characters." | Make it shorter. |
| "The prefix uses letters, digits, -, _ or / only." | Take out spaces and other signs. |
| "The next number is a whole number, 1 or more." | Type figures only. |
| "The next number can only move forward, so no number is given twice." | Type the number it shows, or a higher one. |
| "The next number cannot go back below" and a number | Someone made an invoice while you had the page open. Open the page again, then make your change. |

### The credit terms will not save

- "Type a number of days from 1 to 365.": type a number in that range.
- "Give the time, or choose End of the day.": type the time.
- In chat, "Credit terms are same day or 1 to 365 days": type it again, such as `credit terms 14 days`.
- In chat, "You cannot record debts or payments in" and your business's name: your role does not include it.

### The bank account will not save

| What it says | What to do |
| --- | --- |
| "Choose the bank." | Pick your bank from the list. |
| "An account number has 10 digits." | Check the number. |
| "Type the name on the account, as your bank shows it" | Fill in **Account name**. |
| "The name on the account is up to 200 characters." | Shorten it. |
| "The bank has no account with that number. Check the number and the bank." (phone) | Check both. |
| "add a passkey or an authenticator app under Account first" | Set one up under **Account**, then come back. |
| "that authenticator code is not right, or was already used" | Wait for the next code and type it. |
| "that passkey response is not valid for this; try again" | Try again. |

### We got a message that our bank account changed and none of us did it

Open Invoice settings at once and put the right account back, or take it off. Then check who can sign in to your business.

### Customers do not see my bank account

Look at the row **Your bank account**. If it says **Not in use**, a payments connection or your Taskiem wallet takes the money for your invoices, so customers pay there instead.

### I changed a setting and my old invoice did not change

That is normal. Settings are for new invoices. A draft can still be changed with **Edit**, under **More payment options**.

## What it does not do

- It does not change invoices you already made.
- It cannot move the next number back.
- It has no setting for VAT or tax, for your logo or for your own standard words.
- It does not set a usual due date for invoices you send. Credit terms are only for debts you write down in chat.
- It keeps only one bank account.
- Putting your bank account here does not connect Taskiem to your bank.
- In chat, you can change only credit terms.

## Questions people ask

**Can I start my invoices from 500?** Yes. Type 500 in **Next number** and save. You cannot go back below it afterwards.

**Can I use my business's initials?** Yes. Type them in **Number prefix**, such as `AK-`.

**Why did my number jump?** Debts you write down in chat use the same numbers as invoices. Drafts and void invoices use one too.

**Can my manager change the bank account?** Not unless they are an owner.

**Can I put two bank accounts on my invoices?** No, only one.

**Do credit terms change invoices I already sent?** No. They are for debts you write down in chat.

**Is automatic matching safe?** It counts only a payment that clearly fits one invoice, and you can undo it on the invoice. If you want to check each one yourself, leave it off.

**Do I press one button to save everything?** No. **Save settings**, **Save credit terms** and the bank account are saved separately.

## Related

- Sending an invoice (`invoices/send-an-invoice`): choosing the fee, part payment and due date for one invoice.
- How customers pay an invoice (`invoices/how-customers-pay`): what the customer sees, and paying into your bank account.
- Match money to invoices (`invoices/match-money-to-invoices`): how suggestions work and how to answer them.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): undoing a wrong match.
- Debtors (who owes you) (`invoices/who-owes-you`): debts you write down in chat.
