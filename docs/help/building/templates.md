---
id: building/templates
title: Templates
area: building
also_called: [ready-made workflows, ready workflows, workflow templates, starter workflow, ready made automation, automatic reminder, remind customers who owe me, chase overdue invoices, low stock alert, daily sales message, tell me when somebody pays, Set it up step by step, Create draft, "This was made from a template a newer one replaces"]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Templates.tsx, web/src/pages/NewWorkflow.tsx, web/src/pages/Start.tsx, web/src/pages/Editor.tsx, web/src/pages/Workflows.tsx, web/src/lib/templates.ts, web/src/lib/onboarding.ts, web/src/forms/ConnectionPicker.tsx, web/src/forms/RolePicker.tsx, web/src/forms/SheetChooser.tsx, web/src/forms/Pickers.tsx, web/src/App.tsx, mobile/lib/chat/recipes.dart, api/templates.go, api/workflows.go, api/areas.go, api/limits.go, api/ops_workflow_templates.go, api/whatsapp_build.go, engine/areas/areas.go, engine/runtime/limits.go, engine/access/access.go, templates/templates.go, templates/match.go]
verified: 593a35549
---

# Templates

## What it is

A **workflow** is a job Taskiem does for you by itself. A **template** is a workflow Taskiem has already written. You choose one, answer a few questions, and it is yours.

For example, Halima sells provisions. She chooses **Low stock alert from your stock** and leaves the time at 07:30. Each morning Taskiem tells her what is running low and how many to order. She built nothing.

This is the easiest way to get your first workflow. There are over 100 templates, and you see the ones that fit your business.

## When to use it

- You want a job done by itself, and you do not want to build it step by step.
- You want customers who owe you to be reminded.
- You want to be told when money comes in, or when stock is low.
- You want to pay people only after somebody approves.
- You run a school and want bills, reminders or receipts to go to families.

## Words you will see

- **Template**: a workflow that is already written. You fill in your own details.
- **Draft**: a workflow that is saved but does nothing yet.
- **Create draft**: save the template as your own draft. Nothing is sent, paid or started.
- **Publish**: turn a draft on. This is done after, on the workflow's own page.
- **Steps**: what the workflow does, in order, in plain words.
- **Details**: the questions the template asks you.
- **Set it up step by step**: a guide that connects, publishes and runs the template with you.
- **needs a developer**: it starts when another computer system calls it, such as your website. Somebody technical has to set that up.
- **Notify**, or **Tell me** in the steps: Taskiem's own messages. There is nothing to connect.
- **Xenibase**: on most templates this means your own tables in Taskiem. There is nothing to connect.

## Where to find it

- **Web:** in the menu, open **Build** and choose **Templates**. You can also press **Start from a template** on **Workflows**, or **New workflow** and then **From a template**.
- **Phone:** the app has only the templates that make a tool for the chat. Tap the **Chats** tab, then **Taskiem**, then the four small squares, then **Add a tool**. For the others, open Taskiem in your phone's browser.
- **Chat:** there is no list to look through. Say what you want in your chat with Taskiem, such as `build every Friday text my customers who owe me`, and Taskiem uses a template when one fits.

### Every template

A template about a part of Taskiem that your business has turned off is not shown. "Online shop on" in the last column means that part must be on in **Settings**, **What your business uses**. Those that need Google Sheets are shown only when Google Sheets is connected. Without it you see others that do the same job from Taskiem's own records.

"A payments account" is an account you connected that can do what the template needs, such as Paystack, Moniepoint or a Taskiem wallet. The times are where each one starts. You can change most of them.

**Alerts**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Alert when a transfer fails or is reversed** | When a payment you sent fails or comes back, tell the owner and email the accountant at once. | A payment fails or comes back | Gmail; A payments account |
| **Low balance alert** | Check your payments account's balance regularly and tell the owner when it drops below a level you set. | Every 3 hours | A payments account |
| **Post failed and returned payments in Slack** | When a payment you sent fails or comes back, or one you received is returned, say so in a Slack channel at once. | A payment fails or comes back | Slack; A payments account |
| **Post money received in Slack** | When money comes in by link, transfer or a customer's account number, post who paid and how much in a Slack channel. | Money comes in | Slack; A payments account |
| **Tell the owner about big POS sales and payments that did not go through** | The moment a Moniepoint terminal takes a sale above the amount you choose, or a payment is declined or reversed, tell the owner. | A POS payment | Moniepoint POS terminals |

**Approvals**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Approve supplier invoices that arrive by email** | When a supplier emails an invoice, keep the PDF and ask you to approve it. | An email arrives | Email to Taskiem on |
| **Leave requests from your staff, approved and answered on their phone** | Staff ask for leave with a form; a manager approves; they hear the answer on WhatsApp, Telegram or by text. | Somebody fills in its form | Nothing |

**Bookkeeping**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Copy an invoice to the books** | Record one of your invoices in your books (QuickBooks or Zoho Books), with its customer, once however often it runs. | You start it | QuickBooks or Zoho Books |
| **Record invoice payments in the books** | Each time money is counted towards one of your invoices, record the invoice and the payment in your books (QuickBooks or Zoho Books). | Money is counted towards an invoice | QuickBooks or Zoho Books; Money and invoices on |
| **Record the school's daily takings in the books** | Every evening, record the day's fees received, into account numbers and at the desk, as one sale in your books (QuickBooks or Zoho Books). | Every day, 20:00 | Schools on; QuickBooks or Zoho Books |

**Collections**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Bill the term's fees when the term starts** | On the day you set (the start of term), invoice every enrolled student their term's fees exactly once and send each family its invoice with a link to its fees page, then tell the bursar what went out and who was left out. | On the date you set | Schools on |
| **Chase overdue invoices every day** | Every morning, remind each customer who owes you money that is past its due date (invoices and debts written down in chat alike), every few days, in one message per customer, and tell you when one is still unpaid after the last reminder. | Every day, 09:00 | Money and invoices on |
| **Give each new student their own account number** | Every 15 minutes, find the students who have no account number yet, issue each one their own number on the school's issuing connection, and send the family the number, the bank and a link to their fees page. Run it by hand for everyone when you first turn it on. | Every 15 minutes | Schools on |
| **Record your bank's email alerts in a table** | When your bank emails you an alert, keep it in a data table and tell you on WhatsApp. | An email arrives | Email to Taskiem on |
| **Remind families of school fees every week** | On two chosen days each week, remind the families of students whose fees are past due, gently at first and more firmly as the weeks pass, skipping families who promised to pay or keep to a payment plan, and tell the bursar what went out. | Every Monday and Thursday, 09:00 | Schools on |
| **Send the clearance lists the day before resumption** | The day before the date you set, send the head teacher or exam officer each class's clearance list: who is cleared and who should see the bursar, with no figures, one message per class; then tell the bursar. | On the date you set | Schools on |
| **Send the family a receipt for every school fees payment** | The moment a payment is counted towards a student's school fees, however it came, send the family the receipt's number, the amount and the link that proves it, with a link to their fees page. | Money is counted towards an invoice | Schools on; Money and invoices on |
| **Send the proprietor the daily close every morning** | Every morning, close yesterday's books for the school and send the proprietor the close: money in on students, what matched by itself and what a person matched, what waits for a second person, what families say they paid, and anything that does not reconcile, each with where to fix it. | Every day, 06:30 | Schools on |
| **Tell families when their payment plan is decided** | Every 15 minutes, find payment plan requests the school decided but the family was not told of, send each family the decision with the instalments and a fresh link to its fees page, once, and tell the bursar about any family that could not be reached. | Every 15 minutes | Schools on |
| **Tell the owner about each payment received** | When a customer pays, by a payment page or a transfer to their account number, tell the owner who paid and how much, with no spreadsheet. Two templates have this name: this is the one to choose if you do not use Google Sheets. | Money comes in | A payments account |
| **Tell the owner about each payment received** | When a customer pays, by a payment page or a transfer to their account number, tell the owner and log it in a sheet. | Money comes in | Google Sheets; A payments account |
| **Weekly SMS reminders to customers who owe you** | Every week, text each customer on your debtors sheet how much they still owe. | Every Friday, 10:00 | Google Sheets |
| **Weekly WhatsApp reminders to customers who owe you** | Every week, send each customer on your debtors sheet an approved WhatsApp reminder. | Every Friday, 10:00 | Google Sheets; Your business's own WhatsApp number |

**Compliance**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Check a new customer's BVN before onboarding** | When a customer applies, look up their BVN with Dojah; welcome them if the name matches, otherwise flag it to you. | Another system calls it | Dojah; Gmail; A developer |

**Customers**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Mark Brevo unsubscribes in your table** | When someone unsubscribes from your Brevo emails, their address bounces or they mark one as spam, update their row and stop marketing to them. | Brevo reports it | Brevo |
| **Mark Mailchimp unsubscribes in your table** | When someone unsubscribes from your Mailchimp audience or their address is cleaned, update their row and stop marketing to them. | Mailchimp reports it | Mailchimp |
| **Mark bounced Resend emails in your table** | When an email sent through Resend bounces or is marked as spam, note it on the customer's row and stop marketing to them. | Resend reports it | Resend |
| **Put people who opted in on a Brevo list** | When a customer in your customers table agrees to marketing, add them to your Brevo newsletter list, once. | A row is added or changed | Brevo |
| **Put people who opted in on a Mailchimp audience** | When a customer in your customers table agrees to marketing, add them to your Mailchimp audience, once. | A row is added or changed | Mailchimp |
| **Reply on Instagram when you are closed** | When someone writes to your Instagram account outside your opening hours, reply once that day with a message you choose. | An Instagram message | Instagram |
| **Reply on Messenger when you are closed** | When someone writes to your Facebook Page outside your opening hours, reply once that day with a message you choose. | A Messenger message | Facebook Messenger |
| **Tell me about new Instagram messages** | When someone writes to your Instagram account, tell the owner or a team on WhatsApp, Telegram or email, once a day for each person. | An Instagram message | Instagram |
| **Tell me about new Messenger messages** | When someone writes to your Facebook Page, tell the owner or a team on WhatsApp, Telegram or email, once a day for each person. | A Messenger message | Facebook Messenger |
| **Thank-you SMS when a customer pays** | When Paystack confirms a payment, text the customer a thank-you with the amount. | A Paystack payment | Paystack |
| **Welcome new customers by SMS** | When a customer signs up, text them a welcome message and add them to your customer list. | Another system calls it | Google Sheets; A developer |
| **Welcome new customers from your customers table** | When a customer is added to your customers table, text them a welcome message, with no spreadsheet. | A row is added | Nothing |
| **WhatsApp message when a row is added in Xenibase** | When a new row is added to a table in your Xenibase database (an order, a booking, a sign-up), send the phone number in it your approved WhatsApp template. | A row is added | Xenibase; Your business's own WhatsApp number |
| **WhatsApp receipt when a customer pays** | When Paystack confirms a payment, send the customer your approved WhatsApp receipt template. | A Paystack payment | Paystack; Your business's own WhatsApp number |

**Invoices**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Email a receipt from your Zoho mailbox** | When an invoice is paid in full, email the customer a thank-you receipt from your own Zoho Mail address. | An invoice is paid in full | Zoho Mail; Money and invoices on |
| **Email a receipt through Resend** | When an invoice is paid in full, email the customer a receipt from your own domain through Resend, once. | An invoice is paid in full | Resend; Money and invoices on |
| **Post paid invoices in Slack** | When an invoice is paid in full, post its number and amount in a Slack channel. | An invoice is paid in full | Slack; Money and invoices on |

**Operations**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Accept and dispatch linked customers' orders** | An order from a customer linked to you on Taskiem is accepted and marked dispatched without a tap, up to an amount you set; the invoice follows your terms. | A linked customer sends an order | Linked businesses on |
| **Low stock alert from your inventory sheet** | Every morning, find items at or below their reorder level in your inventory sheet and tell the owner the list. | Every day, 07:30 | Google Sheets |
| **Low stock alert from your stock** | Every morning, tell the owner which items are at or below their reorder level, with how many to order. | Every day, 07:30 | Stock on |
| **Order from your suppliers when stock is low** | Every morning, draft an order to each supplier for their low items, and send it once you approve. | Every day, 08:00 | Stock on |
| **Remind me every day** | At the time you choose, Taskiem reminds you on WhatsApp or Telegram of what you asked it to. | Every day, 08:00 | Nothing |
| **Reorder from your suppliers on Taskiem** | Every morning, what is low is ordered from your suppliers on Taskiem at the prices on their lists, after one approval. | Every day, 08:00 | Linked businesses on |
| **Tell me when a linked customer orders** | When a business linked to you on Taskiem sends you an order, you hear at once, with what they ordered and the total. | A linked customer sends an order | Linked businesses on |
| **Weekly reminder to count your shelf** | Once a week, remind the owner to count what is on the shelf, so missing stock is found early. | Every Saturday, 18:00 | Stock on |

**Payments**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Buy airtime, data, electricity or TV, safely** | Buys airtime, data, electricity or a TV subscription from your wallet once someone who may pay confirms it; the phone, meter or smartcard is checked with the biller first. | You start it | A payments account |
| **Collect a payment with a link** | Make a payment link for an order, send it to the customer, remind them once, and record the order as paid when the money arrives. | You start it | A payments account |
| **Give each customer their own account number** | Open a bank account number for a customer to pay into, record it, and send it to them, so every transfer is known to be theirs. | You start it | A payments account |
| **Pay a list of people after approval** | Pay everyone on a list (suppliers, refunds, prizes, commissions) once, after one approval, from whichever payments account you connected, and keep a record. | You start it | A payments account |
| **Pay one person, safely** | Pays one person from your payments account once someone who may pay confirms it with a passkey; the name is checked with the bank first. | You start it | A payments account |
| **Pay your riders every week** | Once a week, pay each of your riders their fees for the deliveries they made, less any cash they still owe you, after one approval. | Every Friday, 17:00 | Online shop on; A payments account |
| **Refund a customer after approval** | Look a customer's payment up, get the refund approved, refund it once, and tell the owner how it went. | You start it | A payments account |
| **Send a receipt when an invoice is paid** | When an invoice of yours is paid in full, send the customer a thank-you receipt by SMS and email with the link to their paid invoice, and tell you. | An invoice is paid in full | Money and invoices on |
| **Send an invoice and hear when it is paid** | Make an invoice for a customer, send it by SMS and email with its page, and tell you when it is paid, or if it is still unpaid when you choose. | You start it | Money and invoices on |
| **Withdraw to my bank** | Move money from your Taskiem wallet to your own bank account, after an approval, and tell the owner when the bank confirms. | You start it | A payments account |

**Payroll**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Alert when a Payrolla salary is returned** | When the bank returns a salary Payrolla paid, tell the owner and the payroll admin who it was, how much, and why. | Payrolla reports it | Payrolla |
| **Check the money is there before payday** | Every morning, compare the payrolls Payrolla will pay soon with the balance of the account that funds them, and warn the owner if it is short. | Every day, 08:00 | Payrolla; A payments account |
| **Payroll summary from Payrolla** | When Payrolla finishes paying a payroll, tell the owner how many were paid, the total, and who was not paid and why. | Payrolla reports it | Payrolla |
| **Record each Payrolla payroll in tables** | When Payrolla finishes paying a payroll, add it and each person's payment to tables your accountant can read. | Payrolla reports it | Payrolla |
| **Remind the payroll admin to lock the payroll** | Every morning, remind the payroll admin about any approved payroll in Payrolla that is not locked yet as payday gets close. | Every day, 09:00 | Payrolla |
| **Send payroll approvals on WhatsApp** | When a payroll in Payrolla is ready for approval, send the approvers its total and the link to approve it, and remind them the day before payday. | Payrolla reports it | Payrolla |
| **Tell each employee when Payrolla pays them** | When Payrolla pays an employee, message them the amount on their own chat, WhatsApp or SMS, and send their payslip link. | Payrolla reports it | Payrolla |

**Reporting**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Daily sales summary to the owner** | Every evening, add up today's sales from your sales sheet and send the total to the owner. | Every day, 20:00 | Google Sheets |
| **End-of-day POS cash-up** | Check a terminal's day against the sales book: enter what the book says and hear the difference, with a record kept. | You start it | Nothing |
| **Evening OPay settlement check** | Every evening, add up what OPay took today, the fees and what was settled to you, and tell the owner with the account balance. | Every day, 21:00 | OPay Business |
| **Evening POS summary to the owner** | Every evening, add up today's Moniepoint POS sales from the POS sales table, per terminal, and tell the owner. | Every day, 20:30 | Nothing |
| **Record every payment in a Google Sheet** | When Paystack confirms a payment, add a row to your sales ledger sheet. | A Paystack payment | Paystack; Google Sheets |
| **Today's sales total from the sales you record** | Every evening, add up the sales you recorded by chat or on the Stock page and send the owner the total. | Every day, 21:00 | Stock on |
| **Weekly balances email to the owner** | Every week, email the owner the balance of the payments account you connected. | Every Monday, 08:00 | Gmail; A payments account |

**Sales**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Bring in past OPay terminal payments** | Ask OPay for a terminal's successful payments between two days (up to a week) and add them to the POS sales table. | You start it | OPay Business |
| **Every night, check OPay for terminal payments the notifications missed** | Late every night, ask OPay for each terminal's successful payments of the day and add any that are not in the POS sales table yet. | Every day, 23:45 | OPay Business |
| **Record every Moniepoint POS sale in a table** | Every time one of your Moniepoint terminals takes a payment, keep it in a data table: terminal, amount, kind, whether it was approved. | A POS payment | Moniepoint POS terminals |
| **Record every OPay payment in the POS sales table** | Every payment on your OPay business account, your POS terminals included, kept in your POS sales table with the fee and what was settled. | An OPay payment | OPay Business |
| **Record paid invoices in Zoho CRM** | When an invoice is paid in full, keep the customer as a Zoho CRM contact and the invoice as a won deal. | An invoice is paid in full | Zoho CRM; Money and invoices on |
| **Tell the owner about each new order** | When your online shop sends a new order, tell the owner the order number, customer and total. | Another system calls it | A developer |

**Schools**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Post the school's daily close in Slack** | Every evening, post the day's fees collected, what is unmatched and whether the day reconciles in a Slack channel. | Every day, 19:00 | Slack; Schools on |

**Storefront**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Classes: enrol, take instalments, remind, keep a waiting list** | Each enrolment from a Classes front is confirmed once its first payment is made, with later instalments asked for on their dates and a reminder the day before the class; a full class keeps a waiting list you offer places from. | A customer sends the form on your page | Online shop on |
| **Hire: accept, take the deposit, remind, mark returned** | Each hire from a Hire front comes to you to accept or decline; the customer pays the deposit, is reminded on the day it is due back, and when you mark it returned any late fee and the balance are asked for. | A customer sends the form on your page | Online shop on |
| **One product page: orders paid at the door** | Each order from your One product page comes to you in WhatsApp or Telegram to accept or decline; the customer is texted, the order is delivered and paid at the door, or online where your page takes payments, and you mark it delivered. | A customer sends the form on your page | Online shop on |
| **Orders confirmed by your sales people, delivered by your agents** | Each order from an order form goes to one of your sales people, who checks it with the customer; an order they say yes to is offered to your riders, and the rider's taps tell the customer and complete it. | A customer sends the form on your page | Online shop on; E-commerce on |
| **Quotes: price requests, take a deposit on acceptance, ask for the balance when ready** | Each quote request from a Quotes front comes to you to price in chat; the customer accepts it on their page and pays a deposit, and when the work is ready they are asked for the balance. | A customer sends the form on your page | Online shop on |
| **Spaces: accept, take the deposit, ask for the balance, remind** | Each booking of a hall or room from a Spaces front comes to you to accept or decline; the customer pays the deposit, is sent the balance, and is reminded the day before. | A customer sends the form on your page | Online shop on |
| **Storefront bookings: confirm in chat, remind, mark attended** | Each booking from your storefront comes to you in WhatsApp or Telegram to accept or decline (or is confirmed at once); the customer is texted, reminded a day and two hours before, and you mark whether they came. | A customer sends the form on your page | Online shop on |
| **Storefront call-backs: acknowledge and follow up** | A call-back request from your storefront is acknowledged to the customer by text, and comes to you in chat to mark called back. | A customer sends the form on your page | Online shop on |
| **Storefront orders delivered by your riders** | Each order from your storefront comes to you in WhatsApp or Telegram to accept or decline; once it is confirmed it is offered to your riders, and the rider's taps tell the customer and complete it. | A customer sends the form on your page | Online shop on |
| **Storefront orders: accept in chat, take payment, confirm** | Each order from your storefront comes to you in WhatsApp or Telegram to accept or decline; the customer is texted, sent a payment link when they pay after you accept, and told when it is confirmed. | A customer sends the form on your page | Online shop on |
| **Storefront questions: acknowledge and follow up** | A question from your storefront is acknowledged to the customer by text, and comes to you in chat to mark answered once you have replied. | A customer sends the form on your page | Online shop on |
| **Tickets: send a code per seat, remind, check in at the door** | Each paid ticket order from a Tickets front gets a code per seat by SMS, a reminder the day before the event, and is completed when the event starts; codes are checked in at the door from chat. | A customer sends the form on your page | Online shop on |

**Subscriptions**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Invoice every subscriber each month** | On the day you choose, make and send each active subscriber their monthly invoice, with the price from your subscribers table. | On the 1st of every month, 08:00 | Money and invoices on |
| **Remind subscribers before they renew** | Every morning, text each active subscriber whose plan renews in the next few days, with the date and how to pay. | Every day, 09:00 | Nothing |
| **Switch a subscriber back on when they pay** | When an invoice that covers a month is paid in full, find the subscriber by phone, switch them back on if they were off, move their renewal date on, and thank them. | An invoice is paid in full | Money and invoices on |
| **Switch off subscribers who have not renewed** | Every day, list the active subscribers whose renewal date passed by your grace days, ask you to approve, then switch them off on your system and tell them. | Every day, 08:30 | Nothing |
| **Tell your subscribers about an outage** | When your network tool reports a problem, text every active subscriber (or just one area) what is wrong. | Another system calls it | A developer |

**Suppliers**

| Template | What it does | Starts | Needs |
| --- | --- | --- | --- |
| **Linked trade: settle with approval** | Settle a bill from a linked business on Taskiem from your own account, after one sign-off; their invoice is counted settled by itself. | You start it | Money and invoices on; A payments account |
| **Pay a supplier after approval** | Enter a supplier invoice, get it approved, then pay it to the supplier's bank account and tell the owner the result. | You start it | A payments account |
| **Pay bills from linked suppliers after one approval** | Every week on the day you choose, each bill from your suppliers on Taskiem is sent to be paid after one approval, up to an amount; bigger ones are held for you. | Every Friday, 09:00 | Linked businesses on |
**Tools** are eight templates that make a tool your team uses from the chat, such as `/find-customer`. They are explained one by one in "Ready-made tools for the chat" (`building/ready-made-tools`).

Some of these are set up for you, so you need not add them here: the **Storefront** ones when you press **Set up** on a form of your page, and **Pay one person, safely** and **Buy airtime, data, electricity or TV, safely** when you use **Pay people**.

## Who can use it

- **See the templates and what each one does:** everybody in the business who has the menu.
- **Create a draft:** an owner, an admin and a builder. A role of your own can too, if it may create and edit workflow drafts.
- **Publish it:** an owner and an admin. A builder makes the draft and asks one of them.
- **Set it up step by step:** an owner, an admin and a builder. For a builder the last button is **Create the draft**, and an owner or an admin publishes it.

A cashier, a shift manager, an operator, an approver, an auditor and a viewer can read a template. Where the questions would be, they see "You may look at templates, but not use one. An owner can let you: under Team, they give you the role Builder or Admin."

Some of what templates use may not be on yet for every business: WhatsApp, Telegram, Slack, text messages, email, starting from an email, and the Taskiem wallet.

## How to

### Find a template that does what you want

**On the web**

1. In the menu, open **Build** and choose **Templates**.
2. In the box, type what it should do in your own words, such as `text customers who owe me`. Press **Search**.
3. Press a card to read its steps and what it needs. **All templates** takes you back.

With nothing typed, the templates are in groups, such as **Alerts**, **Collections** and **Payments**. **Tools for the chat** shows only the ones that make a tool. **Show all** clears your search.

**On the phone**

The app lists only the tools for the chat. For the rest, use your phone's browser.

**In chat**

Type `build` and what it should do. Taskiem answers with the steps of the template it chose, or with a draft of its own.

**What happens next:** nothing is made by looking.

**To undo it:** there is nothing to undo.

### Make a workflow from a template

**On the web**

1. Open the template. Read the text at the top and **Steps**. They say if it messages customers, pays, or changes your records.
2. Under **Details**, answer the questions. The ones marked **(optional)** can stay as they are.
3. If a question asks for an account and says "Not connected yet", press **Connect** beside it. If there is no **Connect** button, connect the account under **Connections** first.
4. Type a **Workflow name**, or leave it empty.
5. Press **Create draft**. The workflow opens with its steps. It is only a draft: it does nothing yet.
6. Look it over. When you are ready, an owner or an admin presses **Publish**. If a step sends money and no approval comes before it, the page says so first. From then on it is live.

**On the phone**

Only for a tool for the chat: choose it under **Add a tool** and tap **Add it as a draft**. For any other template, use your phone's browser.

**In chat**

1. Type `build` and what it should do.
2. Answer what Taskiem asks, one at a time.
3. Reply `yes` to save it as a draft. Taskiem then offers to publish it.

This needs building with AI, which may not be on yet for every business.

**What happens next:** the draft is under **Workflows**. If you left the name empty, it may have a shorter name than the template: **Remind me every day** becomes "Daily reminder". If the template keeps records in a table you do not have, Taskiem makes the table. A table you have already is left as it is.

**To undo it:** a draft does nothing, so you can leave it. To stop a workflow you published, type `stop` and its name in your chat with Taskiem, such as `stop daily reminder`. What it already sent or paid does not come back.

### Set up a template with a guide

The guide does everything on one page: details, connecting, publishing and a first run.

**On the web**

1. Open the template and press **Set it up step by step**.
2. Under **Fill in the details**, answer the questions.
3. Under **Connect**, connect what it asks for. If it says "Nothing to connect.", go on.
4. Press **Create and publish**. This makes it live at once. If a step sends money with nobody asked first, it is only saved, and the guide tells you. Press **Publish anyway**, or open it in the editor and add **Ask for approval**. A builder sees **Create the draft** here, and stops at this step.
5. Under **Run it once**, press **Run it now** if you want to see it work. This is a real run: its messages are really sent, and a payment it makes is real.

**On the phone**

The guide is only on the web.

**In chat**

There is no guide in chat. `build` asks the same questions one by one.

**What happens next:** you see "Published". After a run that ends well, you see "It worked. Your workflow is live: it runs on its own from now on."

**To undo it:** type `stop` and the workflow's name in your chat with Taskiem.

### Change to a newer template

Sometimes Taskiem writes a better template that takes the place of an old one. A workflow you already have never changes by itself.

**On the web**

1. Open **Build**, **Workflows**, then the workflow, then its **Settings** tab.
2. If you see "This was made from a template a newer one replaces", press **Set it up**. The guide opens for the new template.
3. Fill it in and press **Create and publish**.
4. Turn the old one off: type `stop` and its name in your chat with Taskiem. The two do the same job, so do not leave both on.

If a workflow uses a template as one of its steps, the same tab says that the template "has an update". Press **What changed** to read it. To take the update, save the workflow again and publish it.

**On the phone**

You cannot do this on the phone.

**In chat**

You can only turn the old one off there.

**What happens next:** the new workflow works beside the old one until you stop the old one.

**To undo it:** publish the old workflow again and stop the new one.

## Every setting

### The template's own questions

- **What it does:** puts your own details into the workflow, such as the time, the words of a message or who approves.
- **Choices:** they differ for each template. The table below shows the kinds.
- **Starts as:** many questions are filled in already, such as 09:00 or **Owner**. The rest are empty.
- **When you change it:** it counts for the draft you are about to make. To change it later, open the workflow and change its steps, then publish again.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **Details**. On the phone, a tool for the chat asks only for its word, who can use it, and what it cannot do without.

| Kind of question | How you answer |
| --- | --- |
| Words | Type one line, up to 200 letters, or a longer message, up to 900 letters, unless it says less. |
| A number or an amount | Type the number only. Amounts are in naira. |
| A time | Choose it. Times are Lagos time. |
| A day of the week | Choose the day. |
| Yes or no | Tick the box or leave it empty. |
| Who approves, or who is told | Choose a role. It shows how many people have it. "nobody yet" means no one would be asked. |
| An account, such as **Pay from** or **Payments account** | Choose one of your connected accounts. If you have only one that can do it, leave it. "test key: no real money" means it is for practice. |
| A Google sheet | Paste the sheet's link from your browser and press **Check it**. You see the sheet's name. Then choose the tab. |
| A table, then a column | Choose from your tables. "not made yet" means Taskiem will make it. |
| A WhatsApp template | Choose one of your approved WhatsApp messages by what it says. Its language fills itself in. |
| A Slack channel, or a Mailchimp audience | Connect the service first, then choose from the list. |
| Its word | For a tool only: what people type after `/`. |

### Workflow name

- **What it does:** names the workflow in **Workflows**, **Activity** and in chat.
- **Choices:** one line of up to 200 characters.
- **Starts as:** empty. The workflow then gets the name the template gives it, which can differ from the title you see.
- **When you change it:** you can change the name later in the workflow's **Settings** tab.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the template, under **Details**.

## Messages it sends

Looking at a template or making a draft sends nothing.

A published workflow sends what its steps say. "Tell the owner" goes to the owner's linked WhatsApp or Telegram, or to their email. "Text the customer" goes to the customer's phone and counts in your plan's texts for the month. To stop the messages, stop the workflow.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Please fill this in." under a question | You left it empty. | Fill it in and press **Create draft** again. |
| "must be at least" or "must be at most" a number | The number is too small or too big for this template. | Type one inside the limit. |
| "must be a number", "must be a whole number", "must be one line", or "must be at most" so many "characters" | The answer has the wrong shape. | Correct it. |
| "a value cannot start with '='" | Your answer begins with =. | Take the = away. |
| "this plan allows at most 10 (max_workflows)" | Your plan has no room for another workflow. The ones Taskiem made for you, such as Orders, count too. | An owner moves to a bigger plan. |
| "The draft was created (find it under Workflows), but the table … could not be made" | Your plan has no room for another table, or you may not make tables. | The draft is safe. Read the reason, then make the table under **Tables**, or ask an owner. |
| "No template matches. Try other words, or build it with AI from the Workflows page." | Your words fit no template. | Use fewer, simpler words, or press **Show all**. |
| "This template uses a connector that is not available in this organisation yet." | It needs a service your business cannot use here. | Choose another template. |
| "Taskiem has taken “…” down for now, to put it right. Workflows made from it go on. Try again later." | Taskiem is mending that template. | Yours goes on working. Come back later for a new one. |
| "Connect it first: the workflow cannot run without its connection and settings." in the guide | A service is not connected. | Connect it. If you may not, ask the owner. |
| "Before it runs, set these variables" | The workflow needs something about you, such as your accountant's email. | An owner or an admin saves it under **Settings**, **Secrets & settings**, or in the guide. |
| You cannot find a template another business has | The part it belongs to is turned off for you, or it needs Google Sheets. | An owner turns the part on in **Settings**, **What your business uses**. |
| You cannot find your new workflow by the template's name | It got a shorter name. | Look for the newest one marked **Draft** in **Workflows**. |

## What it does not do

- It does not publish anything. **Create draft** only saves.
- It does not change workflows you already made when a template changes.
- The phone app does not list the templates, except the tools for the chat.
- It has no button to turn a workflow of your own into a template.

## Questions people ask

**Which template is good for a first try?**
**Remind me every day.** It needs nothing connected and only messages the owner.

**Does a template count in my plan?**
The workflow you make counts as one workflow, and its texts and WhatsApp messages count in the month's limits.

**Will it pay somebody without asking me?**
Every template that pays or refunds asks for an approval first.

**Can I change a template after I use it?**
Yes. The draft is your own workflow. Add, change or remove steps, then publish.

**Can I use the same template twice?**
Yes. Each time makes another workflow. Give each its own name.

**Must I know how to code?**
No, unless the template says **needs a developer**.

## Related

- Workflows (`building/workflows`): what this whole part of Taskiem is for.
- Ready-made tools for the chat (`building/ready-made-tools`): the eight templates that make a tool.
- Build with AI (`building/build-with-ai`): say what you want when no template fits.
- Publish a workflow (`building/publish-a-workflow`): turning a draft on, and what publishing asks for.
- What a workflow needs before it can run (`building/before-it-can-run`): the list of what is missing.
- Connections (`building/connections`): connecting Paystack, Slack and other services.
- Tables (`building/tables`): the records some templates keep.
- Get started (`settings/get-started`): the guide, as part of your first steps.
- What your business uses (`settings/what-your-business-uses`): turning parts on, so their templates show.
