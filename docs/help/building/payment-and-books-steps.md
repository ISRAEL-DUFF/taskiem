---
id: building/payment-and-books-steps
title: Payment and books steps
area: building
also_called: [pay a bank account, payout step, payment link step, collect money step, capability, pay through, pay from, rail, refund step, virtual account, airtime step, electricity token, settlement, record in QuickBooks, record in Zoho Books, wait for payment, kobo]
for: [owner, staff]
who_can_see: [owner, admin, builder]
who_can_change: [owner, admin, builder]
needs: [a connected payment company or books account]
on: [web]
sources: [web/src/builder/catalog.ts, web/src/builder/StepWindow.tsx, web/src/canvas/StepPanel.tsx, web/src/forms/SchemaForm.tsx, web/src/forms/ConnectionPicker.tsx, web/src/lib/capabilities.ts, web/src/lib/kobo.ts, web/src/lib/capwords.ts, web/src/forms/NairaBox.tsx, web/src/pages/Editor.tsx, web/src/pages/Templates.tsx, schemas/capabilities-v1.json, api/capabilities.go, api/readiness.go, engine/capability/capability.go, engine/expansion/expansion.go, engine/expansion/resolve.go, engine/wd/capability.go, engine/ai/builder/rules.go, engine/access/access.go, connectors/paystack/manifest.yaml, connectors/flutterwave/manifest.yaml, connectors/moniepoint/manifest.yaml, connectors/iswallet/manifest.yaml, connectors/anchor/manifest.yaml, connectors/opay/manifest.yaml, connectors/opaybusiness/manifest.yaml, connectors/quickbooks/manifest.yaml, connectors/zohobooks/manifest.yaml]
verified: 98fa5d1ab
---

# Payment and books steps

## What it is

A **workflow** is a job Taskiem does for you by itself, step by step. Payment steps are the steps that pay, collect, check money, or write in your books. They work with whichever company you connected. If you leave Paystack for Moniepoint, you change one box, and the step stays the same.

For example, a rice seller in Kano pays the mill every Friday. The workflow asks the owner, "Pay Bayo Rice Mills ₦450,000?" The owner says yes. **Pay a bank account** sends the money. **Wait for the payout to settle** holds on until the bank confirms, and the owner gets a message. That one Friday is one **run**.

Most people never need this page. To pay one person today, use **Payments**: see "Pay someone" (`paying/pay-someone`). To pay suppliers often, start from a ready template. This page is for the person who builds a workflow of their own.

## When to use it

- You are building a workflow that pays, collects, buys airtime or light, or refunds.
- You want your sales, invoices or expenses to go into Zoho Books or QuickBooks by themselves.
- You want to know which company can do which thing.

The simple way is the template **Pay a supplier after approval**. It has the approval, the payment, the wait and the message in it. You only choose who approves, the largest payment and **Pay from**. See "Templates" (`building/templates`).

## Words you will see

- **Pay through**, or **Pay from** in a template: which of your connected accounts does the work. On a books step it is called **Which books**.
- **What to do**: which payment job the step does.
- **Payout**: one payment that leaves your account. **Payout id** is its code.
- **Settle**: the money reached the other account.
- **Rail**: a payment company, such as Paystack.
- **Amount**: you type it in naira, and the box reads it back, such as "₦5,000". In the tables here, a word with **kobo** in it is an amount that a step passes on in kobo. A kobo is a hundredth of a naira.
- **Note on the payment**: the words the receiver sees beside the money. The tables call it **Narration**.
- **Bank code**: the bank's number, not its name. **List the banks** gives it.
- **Msisdn**: a phone number, with the country code.
- **Truncated**: yes means there was more than could be read. Ask for a shorter time.

The **Kind** column says what a step does:

| Kind | What it means |
| --- | --- |
| Reads | It only looks |
| Writes | It makes or records something. No money leaves |
| Waits | It holds the run until something happens |
| **Pays** | Money leaves your account |
| **Takes money** | Money leaves your customer's account |

## Where to find it

- **Web:** open the workflow, stay on the **Build** tab, press **Add a step**, and open **Payments**. In a template, look for **Pay from**.
- **Phone:** not on the phone. Workflows are built on the web.
- **Chat:** you cannot add a step there. Type `build` and what you want, such as `build pay my rent every month after I say yes`.

### Pay money out

Every step here that pays takes real money from your account with the payment company. Put **Ask for approval** before it.

| Step | What it does | You must fill in | It gives back | Who can do it | Kind |
| --- | --- | --- | --- | --- | --- |
| **Check the balance** | Gives the money in your account with the company. | Nothing | Available kobo, Currency | Anchor, Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Reads |
| **List the banks** | Gives every bank with its code. The code goes in **Bank code** of the other steps. | Nothing | Banks | Anchor, Flutterwave, Moniepoint (Monnify), Paystack | Reads |
| **Find the name on a bank account** | Gives the name on an account number, so that you can check it before you pay. | Account number, Bank code | Account name | Anchor, Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Reads |
| **Pay a bank account** | Pays one bank account. | Account name, Account number, Amount kobo, Bank code, Narration | Fee kobo, Payout id, Reason, Status | Anchor, Flutterwave, iswallet, Moniepoint (Monnify), Paystack | **Pays** |
| **Pay a wallet at the same payment company** | Pays another wallet or account at the same company. The other wallet must be with them too. | Amount kobo, Narration, Wallet id | Fee kobo, Payout id, Reason, Status | Anchor, iswallet | **Pays** |
| **Pay a mobile money wallet** | Would pay a mobile money wallet. No company Taskiem connects to can do it here. For M-Pesa or MTN MoMo, use their own steps. | Amount kobo, Currency, Msisdn, Narration | Fee kobo, Payout id, Reason, Status | None yet | **Pays** |
| **Pay a list of bank accounts in one batch** | Would pay a whole list in one go. No company can do it yet. Use **For each** with **Pay a bank account**. | Items, Narration | Batch id, Items | None yet | **Pays** |
| **Quote a payout's fee** | Would say what a payment costs before it goes. No company can do it here yet. | Amount kobo | Currency, Fee kobo | None yet | Reads |
| **Look a payout up** | Says where one payment has reached: settled, pending or failed, with the fee. | Payout id | Fee kobo, Reason, Settled at, Status | Anchor, Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Reads |
| **Wait for the payout to settle** | Holds the run until the company says the money arrived or failed, or your waiting time ends. It gives back settled, failed or unconfirmed. | Payout id | Status, Settled at, Reason | Anchor, Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Waits |
| **Watch for the payout coming back** | Watches a payment you made for the time you choose, in case the money comes back. It gives back reversed or none. | Payout id | Status, Reason | Anchor, Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Waits |

### Pay bills

Airtime, data, electricity and TV. The order is: list the billers, list the products, check the customer, then pay.

| Step | What it does | You must fill in | It gives back | Who can do it | Kind |
| --- | --- | --- | --- | --- | --- |
| **List the billers of a kind of bill** | Gives the companies for airtime, data, electricity or TV. | Category | Billers | iswallet | Reads |
| **List a biller's products** | Gives one company's data plans, TV packages or meter types, with prices. | Biller id | Products | iswallet | Reads |
| **Check a bill's customer** | Gives the name on a phone, meter or smartcard, and what is owed on it, before you pay. | Biller id, Customer | Address, Current product, Customer name, Min amount kobo, Outstanding kobo, Valid | iswallet | Reads |
| **Pay a bill** | Buys the airtime or data, or pays the light or TV bill. For a prepaid meter it gives the token when the company sends it. | Amount kobo, Biller id, Customer | Fee kobo, Payout id, Reason, Status, Token, Units | iswallet | **Pays** |
| **Look a bill payment up** | Says where one bill payment has reached, with its token and units. | Payout id | Fee kobo, Reason, Settled at, Status, Token, Units | iswallet | Reads |

### Collect money from customers

These steps ask for money. None of them takes it: the customer pays when they choose to.

| Step | What it does | You must fill in | It gives back | Who can do it | Kind |
| --- | --- | --- | --- | --- | --- |
| **Make a payment page for a customer** | Makes a page where the customer pays. It gives you the link. Send it with a message step. | Amount kobo, Customer, Description | Payment id, Payment url | Moniepoint (Monnify), Paystack | Writes |
| **Give a customer a bank account number for one payment** | Gives one account number for one amount. It stops taking money at the time it gives back. | Amount kobo, Customer, Description | Account name, Account number, Amount kobo, Bank name, Expires at, Payment id | Flutterwave, iswallet, OPay, Paystack | Writes |
| **Ask a customer to approve a payment on their phone or a terminal** | Would ask the customer to say yes on their phone. No company can do it here yet. For M-Pesa or MTN MoMo, use their own steps. | Amount kobo, Description, Msisdn | Payment id, Status | None yet | **Takes money** |
| **Wait for the customer to pay** | Holds the run until the customer pays or your waiting time ends. It gives back paid, failed or unpaid. | Payment id | Status, Amount kobo, Paid at | Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Waits |
| **Look a payment up** | Says if one payment was paid, and how much. | Payment id | Amount kobo, Currency, Paid at, Status | Flutterwave, Moniepoint (Monnify), OPay, Paystack | Reads |
| **Refund a payment** | Gives a payment back to the customer. | Payment id | Amount kobo, Refund id, Status | Paystack | **Pays** |
| **Open a bank account number for a customer to pay into** | Gives one customer an account number of their own that does not end. All they pay in is theirs. | Customer | Account name, Account number, Bank name, Reference | Flutterwave, iswallet, Moniepoint (Monnify), Paystack | Writes |
| **List money paid into customers' account numbers** | Lists what was paid into customers' own numbers between two times. | Since | Credits, Truncated | Flutterwave, iswallet, Paystack | Reads |

### Check what you were paid

| Step | What it does | You must fill in | It gives back | Who can do it | Kind |
| --- | --- | --- | --- | --- | --- |
| **List what the payment company paid to the business's bank** | Lists what the company paid, or will pay, to your bank for the money it took. | Since | Settlements, Truncated | Flutterwave, Paystack | Reads |
| **List the payments in a settlement** | Lists the customers' payments inside one of those sums. | Settlement id | Payments, Truncated | Flutterwave, Moniepoint (Monnify), Paystack | Reads |
| **List a POS terminal's sales** | Lists the sales of one POS terminal between two times. Ask for seven days or less. | Since, Terminal, Until | Sales, Truncated | OPay Business (terminals) | Reads |
| **Look up a POS terminal's sale** | Reads one POS sale as it is now. | Reference | Sale | OPay Business (terminals) | Reads |

### Your books

These steps write in your books in Zoho Books or QuickBooks. No money moves.

| Step | What it does | You must fill in | It gives back | Who can do it | Kind |
| --- | --- | --- | --- | --- | --- |
| **Find or add a customer in the books** | Finds a customer by email or phone, or adds them. | Name | Created, Customer id | QuickBooks, Zoho Books | Writes |
| **Record an invoice in the books** | Records an invoice. If the number is there already, it gives that one back and does not add a second. | Customer id, Lines, Number | Invoice id, Number, Total kobo | QuickBooks, Zoho Books | Writes |
| **Record a payment against an invoice in the books** | Records that an invoice was paid. | Amount kobo, Invoice id, Reference | Payment id | QuickBooks, Zoho Books | Writes |
| **Record a day's takings in the books** | Records one day's takings, by card, cash and transfer. | Date, Reference, Takings | Sale id | QuickBooks, Zoho Books | Writes |
| **Record an expense in the books** | Records something you spent on. | Account id, Amount kobo, Reference | Expense id | QuickBooks, Zoho Books | Writes |
| **Record a supplier's bill in the books** | Records a supplier's bill you have to pay. | Lines, Number, Supplier id | Bill id, Total kobo | QuickBooks, Zoho Books | Writes |
| **List the books' accounts** | Gives the accounts in your books, such as sales, rent and bank, with their ids. | Nothing | Accounts | QuickBooks, Zoho Books | Reads |
| **List the books' items** | Gives the things you sell, as the books list them. | Nothing | Items | QuickBooks, Zoho Books | Reads |
| **List the books' taxes** | Gives the taxes in your books, such as VAT. | Nothing | Taxes | QuickBooks, Zoho Books | Reads |
### What each payment company needs

You connect the company once, under **Connections**. Then some steps need a little more.

| Company | What to know |
| --- | --- |
| Paystack | A customer needs an email. An account number for one payment works only after Paystack's support turns it on for you. A refund with this step is always the whole payment. To send back a part, use the **Refund a payment** step listed under Paystack itself. If your Paystack asks for a code for each transfer, the payment stays pending until somebody finishes it in Paystack. A customer's own account number costs a fee to Paystack for each payment |
| Flutterwave | A customer needs an email. For a customer's own account number it also needs their BVN or NIN |
| Moniepoint (Monnify) | A customer needs an email |
| iswallet | **Source** must be filled: the wallet to pay from. For a customer's own account number, fill **Account** with the wallet |
| Anchor | It pays and checks. It does not collect |
| OPay | It collects by account number for one payment. It does not pay out here |
| OPay Business (terminals) | It reads your POS sales only |

## Who can use it

- **Add and change these steps:** an owner, an admin and a builder.
- **Connect the company:** an owner and an admin.
- **Publish:** an owner and an admin.
- **Look only:** an operator, an approver, an auditor and a viewer can open the workflow and read it.
- **Not at all:** a shift manager and a cashier.

## How to

### Pay a bank account in a workflow

Warning: this step pays real money, and it does not ask first. Put an approval before it. The limits you gave your staff for payments do not stop a workflow.

**On the web**

1. Open the workflow and press **Add a step**. Add **Ask for approval** first, and choose who says yes.
2. Press **Add a step** again. Under **Payments**, press **Pay a bank account**.
3. Under **Pay through**, check the account. If you have one that can pay, it is used by itself.
4. Fill in **Account number**, **Account name**, **Bank code**, **Amount** and **Note on the payment**. Take them from an earlier step with **Add a field** or **Use a value from an earlier step**, or type them.
5. Check the amount. Type it in naira, such as 450,000. The box reads back "₦450,000". If you take it from an earlier step, the box says that it reads the value in kobo, and shows what the last test comes to in naira.
6. Press **Test this step**. It uses made-up answers: no money moves.
7. Press **Done**, then **Save draft**. An owner or an admin presses **Publish**. If no approval comes before the payment, the page says so and names the step. Add **Ask for approval**, or press on only if you are sure.

To be sure of the name, add **Find the name on a bank account** before the approval, so that the person who approves sees it.

**On the phone**

You cannot build it on the phone. To pay one person from the phone, use **Payments**.

**In chat**

You cannot add the step there. Type `build` and say what to pay and who says yes. Taskiem drafts the steps.

**What happens next:** the draft pays nobody. After it is published, each run pays once, even if Taskiem has to try again. The step answers settled, pending or failed. Pending means the bank has not confirmed yet.

**To undo it:** before it is published, press **Undo** or **Delete this step**. After a run has paid, Taskiem cannot bring the money back. Ask the person, or your payment company.

### Wait until the money arrives

Use **Wait for the payout to settle** after a payment, or **Wait for the customer to pay** after a payment page or an account number for one payment.

**On the web**

1. Press **Add a step** after the payment, and choose the wait.
2. Fill in **The payment**, or **The customer's payment**, with what the payment step gave back.
3. Leave **Pay through** as it is. It follows the payment.
4. Under **How long to wait**, choose the time. It starts at 3 days for a payment you made, and 1 day for a customer.
5. Press **Done**, then **Save draft**.
6. Add an **If** after it, so that the job does one thing when it is paid and another when it is not.

**On the phone**

You cannot do this on the phone.

**In chat**

You cannot add the step there. Drafts made with `build`, and the ready templates, have the wait and its time in them.

**What happens next:** the run waits. It goes on at once when the company says so. When the time ends, Taskiem asks the company one last time, then goes on with unconfirmed or unpaid.

**To undo it:** open the step and press **Delete this step**, then publish again. Runs already waiting go on waiting.

### Change the company that pays

**On the web**

1. Connect the new company under **Build**, **Connections**.
2. Open the workflow and press the payment step.
3. Under **Pay through**, choose the new account.
4. Do the same in every other step that has **Pay through**.
5. Press **Done**, **Save draft**, then **Publish**.

**On the phone**

You cannot do this on the phone.

**In chat**

You cannot do this in the chat.

**What happens next:** new runs use the new company. A run that is already going ends with the company it started with.

**To undo it:** choose the old account again and publish.

### Record things in your books

**On the web**

1. Connect Zoho Books or QuickBooks under **Build**, **Connections**.
2. In the workflow, press **Add a step** and type "books".
3. Start with **Find or add a customer in the books**. It gives the **Customer id** that the invoice step needs.
4. Add **Record an invoice in the books**. **Lines** is a list. Take it from an earlier step that gives a list.
5. Check **Which books**. With one set of books connected, it is used by itself. With two, choose one.
6. Press **Done**, then **Save draft**.

**On the phone**

You cannot do this on the phone.

**In chat**

You cannot add the step there. Type `build` and what to record.

**What happens next:** after it is published, each run writes in your books. The same invoice number, receipt or reference is not written twice.

**To undo it:** delete the step to stop it. What is already in the books stays. Remove it in Zoho Books or QuickBooks.

## Every setting

### What to do

- **What it does:** says which payment job the step does.
- **Choices:** every step in the tables on this page, by its title.
- **Starts as:** the one you pressed in the list.
- **When you change it:** everything under **Input** is cleared.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window.

### Pay through

- **What it does:** says which connected account does the work. In a template it is called **Pay from**, or **Collect with**. On a books step it is **Which books**.
- **Choices:** your accounts with a company that can do this job.
- **Starts as:** your only account that can, if you have one. With two or more it says **Choose a connection…**, and you must choose.
- **When you change it:** it counts after you publish. Runs already going finish where they started.
- **Who can change it:** an owner, an admin and a builder. Only an owner or an admin can connect a new account.
- **Where:** web, the step's window, or the template's settings. If you have none, **Connect one** opens **Connections**.

### How long to wait

- **What it does:** says how long a wait step waits. The three wait steps must have it.
- **Choices:** a number of minutes, hours or days.
- **Starts as:** 3 days for the waits after a payment you made, 1 day for **Wait for the customer to pay**. A wait made before may have none, and cannot be published until you choose.
- **When you change it:** it counts for runs that start after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window.

### Idempotency seed

- **What it does:** makes a payment happen once for one thing, such as one worker in one month, even if the workflow is started twice.
- **Choices:** an expression, such as `=trigger.body.payroll_id + ':' + item.employee_id`. If you do not know what this is, you do not need it.
- **Starts as:** empty. Each run then pays once by itself, but a second run pays again.
- **When you change it:** it counts after you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the step's window, with the technical parts on (**Advanced** in **Settings**). It does not show on the waits, or on **Check the balance**, **Find the name on a bank account**, **List the banks**, **Look a payout up** and **Look a payment up**.

## Messages it sends

These steps send no message from Taskiem. A payment page is only a link until another step sends it to the customer. The payment company or the bank may send its own alert to you, the receiver or the customer.

**Test this step** and **Test workflow** pay nobody and collect nothing.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "this workflow is not ready to publish yet", with "Connect a payments account that can pay a bank account." | No connected company can do the step. | Connect one from the table's **Who can do it** column. |
| The same, with "Connect a payments account that can find or add a customer in the books." | The step needs your books, not a payments account. | Connect Zoho Books or QuickBooks. |
| **None of your connections can do this yet** | You have no account that can. | Press **Connect one**. |
| "No service Taskiem connects to can do this yet, so this step would fail." | No company can do this step here. An older workflow may still have one. | Delete it. Use the steps of M-Pesa or MTN MoMo. |
| "“…” sends money, and nobody is asked first." | The payment has no approval before it. | Add **Ask for approval** before it. |
| "needs to know how long to wait. Open it and fill in “How long to wait”." | The wait has no time. | Open the step and choose **How long to wait**. |
| "It cannot be tested yet. Put this right first:" | Something in the step is missing. | Read the lines under it, in the step's window. |
| "(cannot do this)" beside an account | That company cannot do this job. | Choose another account. |
| The payment says pending for long | The bank has not confirmed, or your Paystack is waiting for a code. | Look in the payment company. Do not pay again before you check. |
| The run says **Needs Checking** | The company did not say if it paid. Taskiem will not pay twice. | Look with the company, then press **Say what happened** on the run's page. See "One run" (`building/one-run`). |
| The amount is a hundred times too small or too big | It came from an earlier step that counts in naira. The box reads kobo from a step. | Type `stop` and the workflow's name in the chat. Fix the amount and publish again. |

## What it does not do

- It does not ask before it pays. Only **Ask for approval** does.
- It does not follow the limits in "What staff may pay" (`paying/what-staff-may-pay`).
- It does not take money from a customer's card or account by itself. The customer pays.
- Recording a payment in the books does not move money.
- It does not turn a bank's name into its code for you. Use **List the banks**.
- Four steps cannot be done by any company here yet, so the list does not offer them. They say **None yet** in the tables.

## Questions people ask

**What is the difference between this and Payments in the menu?**
**Payments** is for a person who pays by hand. These steps are for a workflow that pays by itself.

**Can it pay all my staff in one go?**
Yes. Use the template **Pay a list of people after approval**, or **For each** with **Pay a bank account** inside.

**Do I need Paystack?**
No. Any company in the **Who can do it** column will do.

**Can I buy light every month by itself?**
A workflow can, with iswallet connected. For most people it is easier from **Payments**. See "Airtime, data, electricity and TV" (`paying/airtime-data-electricity-tv`).

**If the run fails and starts again, will it pay twice?**
Not inside one run. If you start a new run, that is a new payment.

**Can I refund half of a payment?**
Not with **Refund a payment** through Paystack. It gives back the whole.

## Related

- Steps for each service (`building/service-steps`): what only one company can do.
- Approval steps (`building/approval-steps`): ask a person before the money goes.
- Pay someone (`paying/pay-someone`): pay one person by hand.
- Connect each service (`building/connect-each-service`): what to bring from each company.
- One run (`building/one-run`): see what a payment did, and answer when it is not known.
