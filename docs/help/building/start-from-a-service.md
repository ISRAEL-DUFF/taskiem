---
id: building/start-from-a-service
title: Start from a service
area: building
also_called: [Something happens in a service, connector event, start when a customer pays on Paystack, Paystack webhook, start when a Slack message comes, start from WhatsApp, Only these events, Add this address in the dashboard, POS sale starts a workflow, new Zoho mail, Instagram message starts a workflow, "signature invalid", Registered with the provider by Taskiem]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/pages/Editor.tsx, web/src/builder/triggers.ts, web/src/pages/MadeWebhooks.tsx, engine/ingest/hooks.go, engine/ingest/apps.go, engine/ingest/poll.go, engine/ingest/triggers.go, engine/remote/remote.go, connectors/paystack/manifest.yaml, connectors/slack/manifest.yaml, connectors/africastalking/manifest.yaml, connectors/mailchimp/manifest.yaml, connectors/xenibase/manifest.yaml, connectors/zohocrm/manifest.yaml, connectors/meta/instagram.yaml, connectors/meta/messenger.yaml, templates/templates.go, engine/access/access.go]
verified: 593a35549
---

# Start from a service

## What it is

A **workflow** is a job Taskiem does by itself. One time it does the job is a **run**. A workflow can start when a service you use, such as Paystack, Slack or a Moniepoint POS terminal, reports that something happened.

For example, Amaka's customers pay on her Paystack page. Each time ₦12,000 or any other amount comes in, a run starts and thanks the customer by SMS.

## When to use it

- You already use the service, and it is connected to Taskiem.
- You want something done each time it reports news: a payment, a message, a new contact.

Money paid to your Taskiem wallet, or an invoice you made in Taskiem, has its own start. See "What starts a workflow". If your own website sends the news, use **Another app tells it**.

## Words you will see

- **Something happens in a service**: the choice under **It runs** that makes a service start the workflow.
- **Connector**: the service.
- **What happens**: the kind of news. With the technical parts on it is called **Trigger**.
- **Event**: one piece of news, such as `charge.success`, "a customer paid".
- **Only these events**: the box that keeps some news and leaves the rest.
- **Dashboard**: the service's own website, where you sign in to it.
- **Registered with the provider by Taskiem**: Taskiem gave the service its address by itself.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Workflows**, press the workflow, then the **Settings** tab. Under **It runs**, choose **Something happens in a service**. The address is lower, under **Where it starts**, after you publish.
- **Phone and chat:** it cannot be set there. Use the web on a computer.

### What each service can report

The first column is the name under **Connector**. The second is what you see under **What happens**. The last column has the service's own names for **Only these events**. On the page you read them as words: `transfer.failed` is **Transfer failed**.

| Service | What happens | What it is | Events |
| --- | --- | --- | --- |
| **Africa's Talking** | **A text message was delivered, or failed** | A text message was delivered, or failed | No list |
| **Africa's Talking** | **A text message came in** | A text message came in | No list |
| **Africa's Talking** | **Airtime you sent went through, or failed** | Airtime you sent went through, or failed | No list |
| **Anchor** | **Transfers you send** | Transfers you send | `nip.transfer.initiated`, `nip.transfer.successful`, `nip.transfer.failed`, `nip.transfer.reversed`, `book.transfer.initiated`, `book.transfer.successful`, `book.transfer.failed` |
| **Anchor** | **Money you receive** | Money came in | `nip.inbound.received`, `nip.inbound.completed`, `payment.received`, `payment.settled`, `payin.received` |
| **Breet** | **Trades and withdrawals** | A trade or a withdrawal changed | `trade.pending`, `trade.completed`, `trade.flagged`, `trade.deleted`, `trade.address.created`, `withdrawal.pending`, `withdrawal.processing`, `withdrawal.completed`, `withdrawal.reversed`, `withdrawal.rejected` |
| **Brevo** | **What happens to the transactional emails you send** | What happened to the single emails you send | `request`, `delivered`, `hardBounce`, `softBounce`, `blocked`, `spam`, `invalid`, `deferred`, `click`, `opened`, `uniqueOpened`, `unsubscribed` |
| **Brevo** | **Unsubscribes, bounces and list additions from your campaigns** | What happened to your campaigns and lists | `delivered`, `opened`, `click`, `hardBounce`, `softBounce`, `spam`, `unsubscribed`, `listAddition`, `contactUpdated`, `contactDeleted` |
| **Facebook Messenger** | **Messages** | Messages to your Facebook Page | `message`, `echo`, `postback`, `referral`, `read`, `delivery`, `reaction` |
| **Flutterwave** | **Payments and transfers** | Payments and transfers | `transfer.completed`, `charge.completed` |
| **Instagram** | **Messages** | Direct messages to your Instagram account | `message`, `echo`, `postback`, `referral`, `read`, `reaction` |
| **Interswitch** | **Payments, subscriptions, payment links and invoices** | Payments, subscriptions, payment links and invoices | `TRANSACTION.CREATED`, `TRANSACTION.UPDATED`, `TRANSACTION.COMPLETED`, `SUBSCRIPTION.CREATED`, `SUBSCRIPTION.TRANSACTION_SUCCESSFUL`, `SUBSCRIPTION.TRANSACTION_FAILURE`, `SUBSCRIPTION.CANCELLED`, `LINK.TRANSACTION_SUCCESSFUL`, `LINK.TRANSACTION_FAILURE`, `INVOICE.TRANSACTION_SUCCESSFUL`, `INVOICE.TRANSACTION_FAILURE` |
| **iswallet** | **Bills** | A bill was paid, or failed | `wallet.bill.completed`, `wallet.bill.failed` |
| **iswallet** | **Payouts** | A payout ended | `wallet.outflow.confirmed`, `wallet.outflow.failed`, `wallet.outflow.reversed` |
| **iswallet** | **Money into a wallet** | Money came into a wallet | `wallet.credit.posted`, `wallet.credit.reversed`, `wallet.credit.rejected` |
| **iswallet** | **Transfers between wallets** | A transfer between wallets ended | `wallet.transfer.completed`, `wallet.transfer.failed` |
| **Lenco** | **Transactions and customers' account numbers** | Transactions and virtual accounts | `transaction.successful`, `transaction.failed`, `virtual-account.transaction`, `virtual-account.transaction.settled`, `virtual-account.rejected-transaction` |
| **Mailchimp** | **Subscribes, unsubscribes and changes in your Mailchimp audience** | People joined, left or changed in your audience | `subscribe`, `unsubscribe`, `profile`, `upemail`, `cleaned`, `campaign` |
| **Moniepoint (Monnify)** | **Payments, transfers and account credits** | Payments, transfers and account credits | `SUCCESSFUL_TRANSACTION`, `REJECTED_PAYMENT`, `SUCCESSFUL_DISBURSEMENT`, `FAILED_DISBURSEMENT`, `REVERSED_DISBURSEMENT`, `SUCCESSFUL_REFUND`, `FAILED_REFUND`, `SETTLEMENT`, `MANDATE_UPDATE` |
| **Moniepoint POS terminals** | **POS sales** | Sales and other work on your POS | `V1_POS_PURCHASE_TRANSACTION`, `V1_POS_TRANSFER_TRANSACTION`, `V1_POS_CARD_TRANSFER_TRANSACTION`, `V1_POS_WITHDRAWAL_TRANSACTION`, `V1_POS_BILL_PAYMENT_TRANSACTION`, `V1_POS_COLLECTION_TRANSACTION`, `V1_POS_PAY_CODE_TRANSACTION`, `V1_POS_AIRTIME_TRANSACTION`, `V1_POS_BOOM_TRANSACTION`, `V1_TRANSFER_TRANSACTION` |
| **Mono** | **Linked bank accounts and direct debits** | Linked bank accounts, direct debits and mandates | `mono.events.account_connected`, `mono.events.account_updated`, `mono.events.account_unlinked`, `mono.events.account_income`, `mono.events.account_credit_worthiness`, `direct_debit.payment_successful`, `direct_debit.payment_failed`, `direct_debit.payment_cancelled`, `direct_debit.payment_abandoned`, `events.mandates.created`, `events.mandates.approved`, `events.mandates.rejected`, `events.mandates.ready`, `events.mandates.expired`, `events.mandate.action.pause`, `events.mandate.action.cancel`, `events.mandate.action.reinstate`, `events.mandates.debit.processing`, `events.mandates.debit.successful`, `events.mandates.debit.failed`, `events.mandates.debit_attempt.successful`, `events.mandates.debit.partial_debit_successful`, `mono.transaction.dispute_initiated`, `mono.transaction.reversal_completed` |
| **M-Pesa (Daraja)** | **A customer answered a request to pay** | A customer answered a payment prompt | `stk.completed`, `stk.failed` |
| **M-Pesa (Daraja)** | **Money you sent went through, or failed** | A payout ended | `b2c.completed`, `b2c.failed`, `b2c.duplicate` |
| **M-Pesa (Daraja)** | **A payment check was answered** | A status check was answered | `status.completed`, `status.failed` |
| **M-Pesa (Daraja)** | **A balance check was answered** | A balance check was answered | `balance.completed`, `balance.failed` |
| **M-Pesa (Daraja)** | **A payment you took back went through, or failed** | A reversal ended | `reversal.completed`, `reversal.failed` |
| **M-Pesa (Daraja)** | **A request got no answer in time** | A request got no answer in time | No list |
| **M-Pesa (Daraja)** | **A customer paid your till or paybill** | A customer paid your short code | `c2b.confirmation` |
| **M-Pesa (Daraja)** | **M-Pesa asks before it takes a payment** | M-Pesa asks about a payment before it takes it | `c2b.validation` |
| **MTN MoMo** | **A payment you asked for** | A payment you asked for ended | `requesttopay.SUCCESSFUL`, `requesttopay.FAILED` |
| **MTN MoMo** | **Transfers you send** | A transfer ended | `transfer.SUCCESSFUL`, `transfer.FAILED` |
| **OPay** | **Payments you receive** | A payment changed | `transaction-status` |
| **OPay Business (terminals)** | **Sales** | A sale on your OPay terminal | `payment` |
| **Payrolla** | **A payroll moved on** | A payroll changed | `run.computed`, `run.approved`, `run.rejected`, `run.locked`, `run.cancelled`, `run.disbursement_started`, `run.completed`, `run.partially_completed`, `ping` |
| **Payrolla** | **An employee's pay went, failed or came back** | An employee's pay went, failed or came back | `payout.succeeded`, `payout.failed`, `payout.reversed`, `ping` |
| **Payrolla** | **Employees added, changed or gone** | An employee was added, changed or left | `employee.created`, `employee.updated`, `employee.terminated`, `ping` |
| **Payrolla** | **A payslip is ready** | A payslip is ready | `payslip.issued`, `ping` |
| **Payrolla** | **Everything in Payrolla (Taskiem's own)** | All of Payrolla's news in one | `company.disconnected`, `run.computed`, `run.approved`, `run.rejected`, `run.locked`, `run.cancelled`, `run.disbursement_started`, `run.completed`, `run.partially_completed`, `run.payment_scheduled`, `run.awaiting_funds`, `approval.recorded`, `payout.succeeded`, `payout.failed`, `payout.reversed`, `employee.created`, `employee.updated`, `employee.terminated`, `employee.bank_change_requested`, `employee.bank_change_approved`, `employee.bank_change_rejected`, `payslip.issued`, `ping` |
| **Paystack** | **Transfers you send** | Transfers you send | `transfer.success`, `transfer.failed`, `transfer.reversed` |
| **Paystack** | **Payments you receive** | Payments you receive, and refunds | `charge.success`, `bank.transfer.rejected`, `refund.pending`, `refund.processing`, `refund.processed`, `refund.failed` |
| **Prembly** | **An identity check ended** | An identity check ended | `VERIFIED`, `NOT-VERIFIED`, `PENDING`, `UNSPECIFIED` |
| **QuickBooks** | **Something changed in QuickBooks** | Something changed in your books | `invoice.created`, `invoice.updated`, `invoice.deleted`, `invoice.voided`, `invoice.emailed`, `payment.created`, `payment.updated`, `payment.deleted`, `payment.voided`, `customer.created`, `customer.updated`, `customer.merged`, `customer.deleted`, `vendor.created`, `vendor.updated`, `salesreceipt.created`, `salesreceipt.updated`, `salesreceipt.voided`, `purchase.created`, `purchase.updated`, `bill.created`, `bill.updated`, `bill.deleted`, `billpayment.created`, `estimate.created`, `estimate.updated`, `creditmemo.created`, `item.created`, `item.updated` |
| **Remita** | **An invoice was paid** | An invoice was paid | `payment_notification` |
| **Resend** | **What happens to the emails you send** | What happened to the emails you send | `email.sent`, `email.delivered`, `email.delivery_delayed`, `email.bounced`, `email.complained`, `email.opened`, `email.clicked`, `email.failed`, `email.suppressed` |
| **Slack** | **Messages and other news in Slack** | A message, or other news in Slack | No list: Slack's own names, such as `message` |
| **Slack** | **Somebody pressed a button in Slack** | Someone pressed a button in Slack | No list |
| **Telegram** | **Messages and other news for your bot** | A message or other news for your bot | `message`, `edited_message`, `channel_post`, `edited_channel_post`, `business_connection`, `business_message`, `edited_business_message`, `deleted_business_messages`, `guest_message`, `message_reaction`, `message_reaction_count`, `inline_query`, `chosen_inline_result`, `callback_query`, `shipping_query`, `pre_checkout_query`, `purchased_paid_media`, `poll`, `poll_answer`, `my_chat_member`, `chat_member`, `chat_join_request`, `chat_boost`, `removed_chat_boost`, `managed_bot`, `subscription`, `stopped_message_generation` |
| **WhatsApp** | **Messages to your WhatsApp number** | A message came to your own WhatsApp number, or one you sent was delivered, read or failed | `message`, `status.sent`, `status.delivered`, `status.read`, `status.failed`, `status.played`, `error` |
| **Xenibase** | **Rows added, changed or deleted in a table** | A row was added, changed or deleted in a table | `INSERT`, `UPDATE`, `DELETE`, `TEST` |
| **Youverify** | **An identity or address check ended** | An identity or address check ended | `identity.verification.completed`, `address.verification.completed` |
| **Zoho Books** | **Invoices and payments in Zoho Books** | Invoices and payments in Zoho Books | `invoice.created`, `invoice.updated`, `invoice.paid`, `payment.created` |
| **Zoho CRM** | **Records added, changed or deleted in Zoho CRM** | Records added, changed or deleted | `insert`, `update`, `delete` |
| **Zoho Mail** | **New mail in your Zoho mailbox** | New mail in your Zoho mailbox | `message.received` |

### How the news reaches Taskiem

| Services | What you do |
| --- | --- |
| **Brevo**, **Mailchimp**, **Payrolla**, **Resend**, **Xenibase**, **Zoho CRM**, **iswallet** | Nothing. Taskiem tells the service its address by itself. |
| **Paystack**, **Zoho Mail** | Nothing. Taskiem asks every 5 minutes. For Paystack you can also paste the address, so a payment shows at once. |
| **Zoho Books** | Nothing. Taskiem asks every 15 minutes. |
| **Instagram**, **Facebook Messenger**, **QuickBooks**, and **Slack** if you signed in to it | Nothing. Connect the service by signing in. |
| **Anchor**, **Breet**, **Flutterwave**, **Interswitch**, **Lenco**, **Moniepoint (Monnify)**, **Moniepoint POS terminals**, **Mono**, **OPay**, **OPay Business (terminals)**, **WhatsApp**, **Youverify**, and **Slack** with your own keys | Paste the address in the service. |
| **Africa's Talking**, **Remita** | Paste the address in the service, with your own **Callback token** in place of `{callback_token}` at its end. Without it, the news is refused. |
| **Telegram** | Fill in **Webhook secret token** when you connect. Then give Telegram the address with Telegram's own step **Set the webhook**, in a workflow you run once. |
| **Prembly** | Paste the whole address Taskiem showed when you connected Prembly. The one under **Where it starts** has `{callback_token}` where your token goes, because Taskiem does not show the token again. |
| **M-Pesa (Daraja)**, **MTN MoMo** | Copy the address under **Where it starts** into the connection's box **Taskiem trigger base URL**, with a **Callback token** of your own. Taskiem then gives the service the whole address with each request. Ask a developer if this is new to you. |

The address with your **Callback token** in it is a secret. Paste it only in the service.

### Ready templates that start from a service

A template sets the service, the news and the events for you. They are in **Build**, **Templates**.

| Template | Service |
| --- | --- |
| **Thank-you SMS when a customer pays** | Paystack |
| **WhatsApp receipt when a customer pays** | Paystack |
| **Record every payment in a Google Sheet** | Paystack |
| **Tell the owner about big POS sales and payments that did not go through** | Moniepoint POS terminals |
| **Record every Moniepoint POS sale in a table** | Moniepoint POS terminals |
| **Record every OPay payment in the POS sales table** | OPay Business (terminals) |
| **Reply on Instagram when you are closed** | Instagram |
| **Tell me about new Instagram messages** | Instagram |
| **Reply on Messenger when you are closed** | Facebook Messenger |
| **Tell me about new Messenger messages** | Facebook Messenger |
| **Mark Brevo unsubscribes in your table** | Brevo |
| **Mark Mailchimp unsubscribes in your table** | Mailchimp |
| **Mark bounced Resend emails in your table** | Resend |
| **Put people who opted in on a Brevo list** | Xenibase |
| **Put people who opted in on a Mailchimp audience** | Xenibase |
| **Welcome new customers from your customers table** | Xenibase |
| **WhatsApp message when a row is added in Xenibase** | Xenibase |
| **Send payroll approvals on WhatsApp** | Payrolla |
| **Payroll summary from Payrolla** | Payrolla |
| **Record each Payrolla payroll in tables** | Payrolla |
| **Alert when a Payrolla salary is returned** | Payrolla |
| **Tell each employee when Payrolla pays them** | Payrolla |

## Who can use it

- **See it:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer.
- **Choose the service and the news:** an owner, an admin and a builder.
- **Publish it:** an owner and an admin.
- **Connect the service:** an owner and an admin. Only the owner connects **Payrolla**.

Signing in to some services may not be on yet for every business. When you connect such a service, the window then says so.

A cashier and a shift manager do not see workflows. They read "You do not have access to this. An owner can give it to you, under Team."

## How to

### Start a workflow when something happens in a service

**On the web**

1. Connect the service first, on **Connections**.
2. Look in **Templates** for a ready one. The table under "Ready templates that start from a service" names them. If one fits, use it: it fills in the next steps for you.
3. If not, open your workflow, then the **Settings** tab. Under **It runs**, choose **Something happens in a service**.
4. Under **Connector**, choose the service. Under **What happens**, choose the news. The first time, it shows Paystack and **Transfers you send**.
5. Mailchimp, Zoho CRM and Xenibase ask for one thing more: the **Audience ID**, the **Module**, or the **Tables**. Fill it in.
6. If you want only some of the news, tick it under **Only these events**.
7. Add the steps. An owner or an admin presses **Publish**. If the service is not connected, Taskiem says so first.
8. Look under **Where it starts**. It says whether to paste the address in the service, or that there is nothing to paste.
9. Make one small real event, such as a ₦100 payment, and look under the **Runs** tab.

**What happens next:** each piece of news starts one run. The same news sent twice starts one run only.

**To undo it:** choose another start under **It runs** and publish. If you pasted an address in the service, take it out there.

### Repair a service that Taskiem registered

**On the web**

1. Open the workflow's **Settings** tab. Under **Where it starts** there is a small label, such as **Failed**, beside "Registered with the provider by Taskiem", and the reason.
2. Read the reason. "no active … connection" means the service is not connected: connect it first.
3. Make a small change in the workflow, and publish again.

**What happens next:** Taskiem gives the service its address again.

**To undo it:** there is nothing to undo.

## Every setting

### Connector

- **What it does:** says which service starts the workflow.
- **Choices:** the services in the table above.
- **Starts as:** **Paystack**.
- **When you change it:** **What happens** changes to the first kind of that service. It counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, after you choose **Something happens in a service**.

### What happens

- **What it does:** says which kind of news starts the workflow.
- **Choices:** the kinds of that service, in the table above.
- **Starts as:** **Transfers you send** for Paystack. For another service, its first kind.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, beside **Connector**.

### Audience ID, Module, Tables

- **What it does:** says which part of the service to listen to. Only Mailchimp, Zoho CRM and Xenibase ask for it.
- **Choices:** for Mailchimp, the **Audience ID**. For Zoho CRM, the **Module**, by its API name, such as `Leads`. For Xenibase, the **Tables**, with commas between them; you may also name the columns to watch.
- **Starts as:** empty. It cannot be published until it is filled in.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, under **Connector**.

### Only these events

- **What it does:** keeps some of the news and leaves the rest.
- **Choices:** tick each one that should start it. With the technical parts on, or for a service with no list, type the names from the last column of the table, written exactly, with commas between them.
- **Starts as:** none ticked. Everything of that kind starts a run, failures too.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, under **Connector**.

A thank-you workflow must have only the good news here. For Paystack payments that is `charge.success`. If none is ticked, a refund also starts it.

## Messages it sends

The start itself sends no message. The steps of the workflow may. If a service's news is refused, only the service is told.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| It is published, but nothing starts | The service is not connected, or it does not have the address. | Look on **Connections**, then at "How the news reaches Taskiem" on this page. |
| The service says Taskiem answered "signature invalid" | The proof is missing or wrong. | On **Connections**, press the button that names the key, such as **Set webhook secret**. For Africa's Talking and Remita, check that the address ends in your **Callback token**. |
| "… is not connected, so nothing from it can start this workflow yet." before you publish | The workflow would be on, but nothing would set it off. | Press **Connect** there, or publish now and connect it later. |
| "several connections match; name one with ?connection=" | You connected the same service twice, and Taskiem cannot tell which one the news is for. | Copy the address again from **Where it starts**: it names the first connection. For the other, put its name in place. |
| "Trigger … does not send …" when you publish | A name in **Only these events** is not one of that service's. | Use the names it lists. |
| "Fill in Audience ID before you publish.", or Module, or Tables | The service needs to know which one to listen to. | Fill in the box on the **Settings** tab. |
| "Publish again to repair it." | Taskiem could not give the service its address. | See "Repair a service that Taskiem registered". |
| "no such subscription" or "this subscription was removed" at the service | An old address is still in the service. | Take it out there. |
| Paystack payments come some minutes late | Taskiem asks every 5 minutes. | Paste the address in Paystack. |

## What it does not do

- It does not hear a service that is not in the table. Google Sheets, Gmail and Termii cannot start a workflow this way.
- It does not go back to old news. For Paystack and Zoho, something from the last few minutes before you published may still start it.

## Questions people ask

**Can a WhatsApp message start a workflow?**
Yes, if your business connected its own WhatsApp number. Choose **Something happens in a service**, then **WhatsApp**, then **Messages to your WhatsApp number**, and tick **Message** under **Only these events**.

**Can two workflows start from the same news?**
Yes. Each starts its own run.

**Paystack takes only one address. Which one do I give it?**
The one for payments, **Payments you receive**. Transfers still reach Taskiem, because it asks Paystack for them.

**Can I use an invoice in QuickBooks to start a job?**
Yes. Choose **QuickBooks** and **Something changed in QuickBooks**, and tick **Invoice created** under **Only these events**.

## Related

- What starts a workflow (`building/what-starts-a-workflow`): the other ways to start.
- Start from another app (`building/start-from-another-app`): for your own website or system.
- Connections (`building/connections`): connecting a service, and its keys.
- Connect each service (`building/connect-each-service`): which key each service needs.
- Templates (`building/templates`): ready workflows.
