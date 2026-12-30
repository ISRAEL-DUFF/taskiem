---
id: money/money-settings
title: Money settings
area: money
also_called: [settings for money, money that is not for an invoice settings, recognise my own money, our accounts, my other bank account, money in the chat, matched by itself, too many money messages, stop always, payers we always treat the same way, your own words, hide words]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone]
sources: [api/money_recognise.go, api/chat_money_in_card.go, api/money_accountant.go, engine/matching/recognise.go, engine/access/access.go, web/src/pages/MoneyInSettings.tsx, web/src/pages/MoneyAccountant.tsx, web/src/lib/moneyRecognise.ts, mobile/lib/chat/money_in_settings.dart, mobile/lib/chat/money_week_card.dart, mobile/lib/chat/money_page.dart]
verified: 498722b4b
---

# Money settings

## What it is

This is where you tell Taskiem which money it may recognise by itself. Money from your own accounts is not a sale, so Taskiem can mark it for you and leave it out of your income.

You also choose here which payments show in the chat, stop a payer's rule, and save your accountant.

## When to use it

- You move money between the business's bank accounts, and it keeps waiting in To match.
- You want fewer, or more, payment cards in your chat with Taskiem.
- You no longer want one payer's money marked the same way every time.
- You typed a wrong word under **Other…** and do not want to see it again.
- You do not want Taskiem to mark any money by itself.

## Words you will see

- **Recognise**: Taskiem says what a payment was, without asking you.
- **Matched by itself**: Taskiem joined a payment to an invoice or order, and nobody had to press anything.
- **To match**: the list of money in that is not matched or explained yet.
- **Payer**: the person or business the money came from.
- **Stopped**: a rule about a payer that no longer works.
- **Your own words**: what somebody typed for **Other…** when they said what money was.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Settings**. The page is called **Money that is not for an invoice**.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Money that is not for an invoice**. The page is called **Money not for an invoice**.
- **Chat:** you cannot change these in chat.

## Who can use it

**Only an owner** can change **Recognise my own money**, the smallest amount that shows in the chat, and which accounts are ours. Only an owner can stop a payer's rule. Others see "Only an owner can change what Taskiem recognises on its own." On the phone it says "Only an owner changes what Taskiem recognises."

**An owner, an admin, a shift manager and an operator** can hide words, or offer them again. They can also change **Your accountant**.

**A cashier, an auditor and a viewer** can look at this page but change nothing.

The **Money and invoices** part of Taskiem must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Say which bank accounts are yours

First save the account in Taskiem. An owner or an admin can save one. Then an owner marks it as ours.

**On the web**

1. In the menu, under Money, choose **Money**, then **Settings**.
2. Under **Our accounts**, find the account. If it is not there, press **Save another bank account**, save it, and come back.
3. Turn on **This is our account**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Money that is not for an invoice**.
2. Under **Our accounts**, find the account. If it is not there, tap **Save another bank account**, save it, and come back.
3. Turn on the switch beside the account.

**What happens next:** Taskiem says, for example, "Access savings is marked as ours. Money from it from now on is recognised as from our own account." New money from that account is not counted as income. Money that came in before stays as it was.

**To undo it:** turn the switch off. Payments already marked stay marked. Undo each one on its own page in **Transactions**.

### Choose which payments show in the chat

**On the web**

1. Choose **Money**, then **Settings**. Find **Money in the chat**.
2. In **Show money that matched by itself from (₦)**, type the smallest amount you want to see.
3. Press **Save**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Money that is not for an invoice**.
2. Under **In the Taskiem chat**, tap **Matched by itself**.
3. Tap an amount, such as **Any amount** or **₦10,000**, or type your own.
4. Tap **Save**.

**What happens next:** Taskiem shows a card for a matched payment only if it is this big or bigger. Payments that need an answer always show. The cards go to an owner, an admin, a shift manager and an operator.

**To undo it:** set the old amount again. It started as ₦50,000.

### Stop a payer's rule

A rule is made when an owner ticks **Always treat money from this payer as this**.

**On the web**

1. Choose **Money**, then **Settings**. Find **Payers we always treat the same way**.
2. Names are hidden, such as "K•••". To see them, an owner ticks **Show payers' names**. Taskiem keeps a record of who looked.
3. Press **Stop** beside the payer. Read the question, and press **Stop** again, or **Keep it**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Money that is not for an invoice**. Find **Payers we always treat the same way**.
2. Tap **Stop** beside the payer. Names stay hidden here.
3. Taskiem asks "Stop treating money from this payer this way?" Tap **Stop the rule**, or **Keep it**.

**What happens next:** the payer's next money waits in **To match** for a person. What was already marked stays as it is. To see stopped payers, choose **Show stopped**.

**To undo it:** a stopped rule cannot be started again. When the payer's next money comes in, say what it was and tick **Always treat money from this payer as this**.

### Hide a word you typed

**On the web**

1. Choose **Money**, then **Settings**. Find **Your own words**.
2. Press **Hide** beside the word.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount. Go down to **Settings** and tap **Money that is not for an invoice**. Find **Your own words**.
2. Turn off the switch beside the word.

**What happens next:** the word is no longer a quick choice in **Not for an invoice**. Payments that already have it do not change.

**To undo it:** on the web press **Show**. On the phone turn the switch on.

## Every setting

### Recognise my own money

- **What it does:** lets Taskiem mark money that is certainly not for an invoice. It marks money from an owner's own Taskiem wallet, from the business's own accounts, and from a payer an owner said to always treat the same way. It also marks two kinds of bank statement lines: a withdrawal to your own account, and sales your POS or payment company sent you. When it is not sure, it only suggests, and you answer **Yes** or **No**.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off means Taskiem marks nothing and suggests nothing, and payers' rules do nothing. You say what each payment was yourself. Money already marked stays marked.
- **Who can change it:** an owner only.
- **Where:** at **Recognise my own money**, on the web and the phone.

### Show money that matched by itself from

- **What it does:** sets the smallest payment that shows a card in the chat with Taskiem when it was matched with no help.
- **Choices:** ₦0 to ₦1,000,000,000. ₦0 shows every one.
- **Starts as:** ₦50,000.
- **When you change it:** it works for new payments. Smaller ones are still matched, but you get no card.
- **Who can change it:** an owner only.
- **Where:** **Money in the chat** on the web. On the phone, **In the Taskiem chat**, **Matched by itself**.

### This is our account

- **What it does:** says a saved bank account belongs to the business, so money from it is not a sale.
- **Choices:** on or off, for each saved bank account. The account you withdraw to is always ours and has no switch.
- **Starts as:** off.
- **When you change it:** it works for new money from that account.
- **Who can change it:** an owner only.
- **Where:** **Our accounts**, on the web and the phone.

### Your own words

- **What it does:** chooses which words are offered again when you say what money was.
- **Choices:** offered or hidden, for each word.
- **Starts as:** offered, after somebody types it once.
- **When you change it:** only the quick choices change. Your figures stay the same.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Your own words**, on the web and the phone.

### Your accountant

- **What it does:** keeps the name and email of your accountant, and which files they get.
- **Choices:** one person, and one or more of four files.
- **Starts as:** no name and no email. Three files are ticked: the statement, the money log and the invoices.
- **When you change it:** the next email goes to the new address. Saving sends nothing.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** on the web, at the bottom of **Money**, **Settings**. On the phone, **Your accountant** under **Settings** in **Money**.

## Messages it sends

Changing a setting here sends no message to anyone.

## If something goes wrong

### I can't change anything

Look at your role. Most of this page is for an owner. If you are not an owner, the switches cannot be pressed. Ask an owner.

### It was refused

| What it says | What to do |
| --- | --- |
| "Only an owner can change the money settings." | Ask an owner. |
| "Only an owner can say which accounts are the business's own." | Ask an owner. |
| "Only an owner can stop treating a payer's money the same way every time." | Ask an owner. |
| "The amount to show money that matched by itself from is ₦0 to ₦1,000,000,000." | Type a smaller amount. |

If **Save** cannot be pressed on the web, the amount is not a number, or it has not changed.

### Money from my own account still waits in To match

- Check that **Recognise my own money** is on, and that **This is our account** is on for that account.
- Money that came in before you turned it on is not marked by itself. Taskiem may ask "Looks like your own money". Press **Yes**, or say what it was with **Not for an invoice**.
- If the amount could be for an invoice or an order, Taskiem leaves it for you.
- Taskiem can only recognise an account when it is told which account paid. A line from a bank statement usually does not say.

### Taskiem marked a payment wrongly

Open the payment in **Transactions** and press **Undo** under **What it was**. Taskiem does not mark that payment by itself again. If it was because of a payer's rule, stop the rule too.

### I can't see the payer's name

Names are hidden. Only an owner can show them, on the web, with **Show payers' names**.

## What it does not do

- It does not turn off cards for payments that need your answer.
- It does not turn off matching money to invoices.
- It does not change money that came in before.
- It does not connect your bank account to Taskiem.
- It does not work in chat.

## Questions people ask

**I get too many money cards in the chat. What can I do?** An owner can raise the amount in **Money in the chat**. Payments that need an answer still show.

**Is it safe to leave Recognise my own money on?** Taskiem marks only what could not be for an invoice or an order. You can undo any of it.

**I moved ₦200,000 from our savings account. Will it look like a sale?** Not if an owner marked the savings account as ours before the money came, and Taskiem is told which account paid.

**Can my manager stop a payer's rule?** No. Only an owner can.

**If I hide a word, do my old records change?** No.

## Related

- Money that is not for an invoice (`money/money-not-for-an-invoice`): saying what a payment was, and making a payer's rule.
- Your accountant (`money/your-accountant`): sending your accountant the files.
- Match money to invoices (`invoices/match-money-to-invoices`): how payments are matched.
- Transactions (`money/transactions`): finding a payment to undo what it was.
- Withdraw (`money/withdraw`): the account you withdraw to.
