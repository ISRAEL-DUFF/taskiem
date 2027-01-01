---
id: building/what-starts-a-workflow
title: What starts a workflow
area: building
also_called: [trigger, triggers, When should it run?, When it runs, It runs, start when somebody pays, start when an order comes in, event, "This action already runs", what makes it run, automatic start]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web, chat]
sources: [web/src/pages/NewWorkflow.tsx, web/src/pages/Editor.tsx, web/src/builder/triggers.ts, web/src/builder/sources.ts, web/src/lib/home.ts, web/src/canvas/PlainPickers.tsx, web/src/canvas/FormEditor.tsx, web/src/canvas/EmailTrigger.tsx, web/src/canvas/WebhookTrigger.tsx, engine/ingest/triggers.go, engine/ingest/capability.go, engine/invoicing/trigger.go, engine/invoicing/trigger_payment.go, engine/links/events.go, engine/ai/builder/dryrun.go, api/readiness.go, api/link_events.go, api/workflows.go, api/whatsapp_build.go, schemas/capabilities-v1.json]
verified: 593a35549
---

# What starts a workflow

## What it is

A **workflow** is a job Taskiem does by itself. This page is about the first thing you tell it: when to do the job. It can be a time, such as every Monday morning. It can be something that happens, such as an order or a payment. Or it can wait until a person starts it.

For example, Emeka sells phones in Ikeja. He wants to thank each customer who has paid an invoice in full. So his workflow starts on **An invoice is paid**. When Mrs Bello finishes paying her ₦180,000, the workflow starts by itself and sends her the thank-you.

Each time it starts is one **run**. Ten invoices paid are ten runs. A workflow has one start only. If you want the same job on a Monday and also when an order comes in, make two workflows.

## When to use it

- You are making a new workflow, and Taskiem asks **When should it run?**
- A workflow starts at the wrong time, or on the wrong thing, and you want to change it.
- You want to know what a start gives to the steps that come after, such as the amount.

If you use a template, what starts it is chosen already.

## Words you will see

- **When should it run?**: the page where you choose the start of a new workflow.
- **When it runs**: the same choice later, on the workflow's **Settings** tab. With the technical parts on, it is called **Trigger**.
- **Run**: one time a workflow works.
- **Draft**: saved, but it does nothing yet.
- **Linked business**: another business on Taskiem that you agreed to link with.
- **Service**: another company's system, such as Paystack or Slack, that you connected to Taskiem.
- **Payments account**: an account you connected that tells Taskiem when a customer paid.

## Where to find it

- **Web, a new workflow:** in the menu, open **Build**, choose **Workflows**, then press **New workflow**.
- **Web, one you have:** open it from **Workflows**, press the **Settings** tab, and go to **When it runs**.
- **Phone:** the app cannot set this. Use your phone's browser.
- **Chat:** say it when you ask for the workflow, such as `build when an invoice is paid, thank the customer`.

### Everything that can start a workflow

The first seven are cards on **When should it run?** The last three are only on the **Settings** tab, in the list called **It runs**. For those, press any card first, such as **When you start it**, and change it there.

| What it is called | When it starts | What you need |
| --- | --- | --- |
| **On a schedule** | At a time you choose: every hour, day, weekday, week or month. | Nothing |
| **A payment comes in** | When money comes in: a customer pays by card or payment link, or sends a transfer to your account number. Each payment starts it once. | A payments account that is connected: Paystack, Flutterwave, Moniepoint or the Taskiem wallet |
| **An order comes in** | When somebody orders on your page. | Your page on Taskiem. Only one workflow can start on the same order form. |
| **Someone fills in a form** | When a form you made for this workflow is sent. | Nothing. The form goes live when you publish. |
| **An email comes in** | When mail reaches the workflow's own email address. | Receiving email must be on for Taskiem |
| **When you start it** | When a person presses **Start run**, or asks in chat. | Nothing |
| **Another app tells it** | When your website or another system calls the workflow's web address. | Somebody technical |
| **An invoice is paid** | Once for each invoice of yours that is paid in full. | Money and invoices on |
| **A linked business does something** | When a business linked with you sends an order, a bill or a message, or one of the others in the next table. | At least one linked business |
| **Something happens in a service** | When a service you connected reports something, such as a failed transfer in Paystack. | The service connected |

**A linked business does something** asks for one more choice, called **When**:

| Choice under **When** | When it starts |
| --- | --- |
| **A linked customer sends an order** | A business that buys from you sends you an order on Taskiem. |
| **A linked supplier delivers your order** | Goods you ordered from a linked supplier are delivered. |
| **A linked supplier sends a bill** | A linked supplier sends you a bill. |
| **A bill from a linked supplier is paid** | One of those bills is paid. |
| **A linked business writes to you** | They send you a message in your chat with them. |
| **A business links with you** | A link between you and another business is accepted. |

### What each start tells the steps

A step can use what set the workflow off. For example, a message can carry the invoice's number and amount. Press **Test workflow** first. Then open a step: under **What came in** you see each value, grouped as "What started it" or "What was filled in", with a sample beside it.

| What starts it | What the steps can use |
| --- | --- |
| **On a schedule** | Nothing. The steps look things up themselves. |
| **A payment comes in** | The amount, who paid (where the bank tells it, else "a customer"), the reference, and when it was paid. |
| **An order comes in** | The order number, the customer (and each of their name, phone, email and address alone), what was ordered, the total in naira, and whether it is paid. |
| **Someone fills in a form** | Each answer. |
| **An email comes in** | The subject, the words, the date, who sent it (also their name or address alone), and the files kept with it. |
| **When you start it** | The answers to the questions the workflow asks, if it has any. |
| **Another app tells it** | What the other system sent. |
| **An invoice is paid** | The invoice's number, amount, currency, the day it was paid, its link, and the customer: as one piece, or their name, phone or email alone. To write to that customer, use an **Invoices** step, which knows who it is from the number. |
| **A linked business does something** | The other business's name. For an order: its reference, the items, the total and the note. For a bill: its reference, the amount, what is paid and left, and the date to pay. For a message: the words and who wrote them. |
| **Something happens in a service** | What that service sends. It is different for each. |

## Who can use it

- **See what starts a workflow:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer. It is in the list, under **Starts**.
- **Choose or change it:** an owner, an admin and a builder.
- **Make the change live, with Publish:** an owner and an admin.

A cashier and a shift manager do not see workflows. The page says "You do not have access to this. An owner can give it to you, under Team."

Some of these may not be on yet for every business: starting from an email, public pages and forms, WhatsApp, and taking payments with a Taskiem wallet. You may still see the card. What is missing is said when you publish.

## How to

### Choose what starts a new workflow

**On the web**

1. In the menu, open **Build** and choose **Workflows**. Press **New workflow**.
2. In **Its name**, type a clear name.
3. Press the card for what should start it. The workflow opens as a draft.
4. Press the **Settings** tab to fill in the rest, such as the day and the time under **When it runs**.
5. Press **Build** and add the steps. An owner or an admin then presses **Publish**.

**In chat**

Type `build`, then when and what, such as `build every Monday remind me to count stock`. Taskiem shows it as step 1, for example "Every Monday at 08:00". Read it before you say `yes`. This needs building with AI, which may not be on yet for every business.

**What happens next:** the draft does nothing until it is published. From then on, each time the thing happens, one run starts. Things that happened before you published do not count.

**To undo it:** choose another start under **Settings**, or leave the draft unpublished.

### Change what starts a workflow you have

**On the web**

1. Open **Build**, **Workflows**, and press the workflow.
2. Press the **Settings** tab. Go to **When it runs**.
3. In **It runs**, choose the new start. Fill in what it asks.
4. Look at the steps on **Build** again. A step that used something from the old start, such as a form's answer, will not find it any more.
5. Press **Publish**. **Save draft** only keeps the change. The old start goes on until you publish.

**In chat**

You cannot change it in chat.

**What happens next:** the new start works at once and the old one stops. If the old start was a form or an email address, that form or address stops taking anything. A run that is going already ends in the old way.

**To undo it:** choose the old start again and publish. An email address comes back the same.

### Let another workflow take your orders

An order form on your page starts one workflow only. If you publish a second one that starts on **An order comes in**, you see "This action already runs Orders: your storefront's order form starts one workflow." Nothing is changed yet.

**On the web**

Choose one:

- **Keep Orders**: nothing changes. The new one stays a draft.
- **Make a new action for this workflow**: Taskiem makes a second order form on your page, switched off until you turn it on. Orders keeps its own.
- **Replace it with this one**: Orders stops taking new orders and this workflow takes them. Be careful: the Orders workflow asks you to accept each order and tells the customer. If the new one does not have those steps, nobody is asked and the customer is not told.

**In chat**

Do this on the web.

**What happens next:** orders that came in before go on in the workflow they started in.

**To undo it:** open **Orders**, press **Publish**, and choose **Replace it with this one**.

## Every setting

### It runs

- **What it does:** says what sets the workflow off.
- **Choices:** the ten in the table "Everything that can start a workflow".
- **Starts as:** the card you pressed. **On a schedule** begins as every weekday (Monday to Friday) at 09:00, Lagos time.
- **When you change it:** nothing changes for a published workflow until you press **Publish**.
- **Who can change it:** an owner, an admin and a builder. An owner or an admin publishes.
- **Where:** web, the workflow's **Settings** tab, **When it runs**. With the technical parts on, it is called **Type**, under **Trigger**.

### When

- **What it does:** says what the linked business must do.
- **Choices:** a linked customer sends an order; a linked supplier delivers your order; a linked supplier sends a bill; a bill from a linked supplier is paid; a linked business writes to you; a business links with you.
- **Starts as:** **A linked customer sends an order**.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, after you choose **A linked business does something**. It counts for every linked business. You cannot name one.

### Only these events

- **What it does:** when a service starts the workflow, keeps to some of its news and leaves the rest.
- **Choices:** tick each one that should start it, such as **Transfer failed** and **Transfer reversed**. With the technical parts on, type the service's own names with commas between them, such as `transfer.failed, transfer.reversed`.
- **Starts as:** none ticked, which means all.
- **When you change it:** it counts from the next time you publish. Choosing another service or another **What happens** empties it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, after you choose **Something happens in a service**.

## Messages it sends

Choosing a start sends nothing. Once the workflow is published, its steps send what they say each time it starts. Think of how often that is: a workflow that starts on **A linked business writes to you** runs for every message.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "whatsapp triggers are not available yet" when you publish an older draft | It starts on **A WhatsApp message comes in**, which cannot be used. | Choose another start. With your own WhatsApp number connected, use **Something happens in a service** and WhatsApp. |
| "It starts on card and link payments, not on money sent to your account number." under **When it runs** | The workflow was made before **A payment comes in** covered both. | Press **Start on both**, test it, and publish. |
| "Connect a payments account that tells Taskiem when a customer paid." | No payments account is connected. | Connect one under **Build**, **Connections**, or turn on the Taskiem wallet. |
| "This action already runs Orders: your storefront's order form starts one workflow." | Another workflow has the order form. | Choose one of the three buttons. **Keep Orders** is the safe one. |
| A customer sent a transfer, but **A payment comes in** did not start | The workflow is an older one, which starts on card and link payments only. | Open its **Settings** tab and press **Start on both** under **When it runs**. Then publish. |
| A customer paid part of an invoice, and **An invoice is paid** did not start | It starts only when the invoice is paid in full. | Wait for the rest, or choose **A payment is counted towards an invoice** on the **Settings** tab, under **It runs**. |
| An invoice was paid but nothing started | The payment is not matched to the invoice yet. | Match it under **Money**. The workflow starts then. |
| You changed the start, but it still works the old way | The change is only saved. | An owner or an admin presses **Publish**. |
| "Not set up yet" under **Starts** | Nothing is chosen. | Open the workflow, **Settings**, **When it runs**. |

## What it does not do

- A workflow cannot have two starts. Make two workflows.
- It does not look back. Orders, payments and invoices from before you published do not start it.
- **A linked business does something** cannot be kept to one business.
- The phone app cannot choose or change a start.

A workflow can also start when somebody dials a USSD code, or when another workflow calls it. Those are for people who build with the technical parts on.

## Questions people ask

**Which start should I use to hear about payments?**
**A payment comes in**. It starts on card and link payments, and on transfers to your account number. The template **Tell the owner about each payment received** uses it, with the message already written.

**Can one order start two workflows?**
Not from the same order form. An invoice paid or a linked business's order can start as many as you like.

**Will it start again if I stop and publish it later?**
Only for things that happen after that.

**Does "When you start it" run by itself at all?**
No. It waits until a person starts it.

**Can I start something when a customer writes on WhatsApp?**
There is no card for it. It needs your business's own WhatsApp number connected, and **Something happens in a service**.

## Related

- Workflows (`building/workflows`): what this whole part of Taskiem is for.
- Schedules (`building/schedules`): every choice of day and time.
- Start a run (`building/start-a-run`): the start by hand, and the test.
- Start from an email (`building/start-from-an-email`): the workflow's own address.
- Start from another app (`building/start-from-another-app`): the web address for a website or system.
- Start from a service (`building/start-from-a-service`): each service, and what it can report.
- Forms (`building/forms`): the form that starts a workflow.
- USSD (`building/ussd`): starting when somebody dials a code.
- Order forms (`shop/order-forms`): the forms on your page, and their own workflow.
- Publish a workflow (`building/publish-a-workflow`): making the change live.
