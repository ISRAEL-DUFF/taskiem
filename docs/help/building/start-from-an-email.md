---
id: building/start-from-an-email
title: Start from an email
area: building
also_called: [An email comes in, workflow email address, forward bank alerts, forward mail to Taskiem, Gmail forwarding code, Outlook rule, supplier invoice by email, "Waiting for your first email", Get a new address, Only take mail from, Keep attachments]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/canvas/EmailTrigger.tsx, web/src/lib/email.ts, web/src/pages/Editor.tsx, web/src/builder/sources.ts, api/email.go, api/server.go, engine/inmail/service.go, engine/inmail/body.go, engine/inmail/parse.go, engine/ingest/triggers.go, engine/access/access.go, templates/templates.go]
verified: bdc756d52
---

# Start from an email

## What it is

A **workflow** is a job Taskiem does by itself. It can have its own email address. Each email that comes to that address starts the job. One time it does the job is called a **run**.

For example, Mama Chidinma's bank emails her an alert for each transfer. She told Gmail to forward those alerts to her workflow's address. Now each alert is written in a table, and she hears about it on WhatsApp. She does nothing.

The easiest way is a template: **Record your bank's email alerts in a table**, or **Approve supplier invoices that arrive by email**.

## When to use it

- Your bank, a supplier or a website already sends you emails, and somebody must act on each one.
- You want invoices that come by email to be kept, and to wait for your approval.
- You want to be told on your phone when one kind of email arrives.

It is not a mailbox. You cannot read or answer all your mail there.

## Words you will see

- **An email comes in**: the card, or the choice, that makes a workflow start on email.
- **Its email address**: the address Taskiem made for this workflow. It is a mix of letters and numbers.
- **Forward**: your own mailbox sends a copy of a message on to another address.
- **Attachment**: a file that comes with an email, such as a PDF.
- **Domain**: the part of an email address after the @, such as `mysupplier.com`.
- **What arrived**: the last 10 emails that came, and what Taskiem did with each.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Workflows**, press the workflow, then the **Settings** tab. It is under **When it runs** and **Its email address**. For a new one, press **New workflow** and then **An email comes in**.
- **Phone:** it is not in the app. Use your phone's browser.
- **Chat:** you cannot set it there. When Gmail or Outlook asks to confirm forwarding, Taskiem tells the owners in chat.

### What the steps can use from the email

Press **Test workflow**, then open a step to see these under **What came in**.

| Name in the step | What it is |
| --- | --- |
| **From** | Who sent it: the address and the name, together or each alone |
| **To**, **Cc**, **Reply to** | The other addresses on it |
| **Subject** | The subject line |
| **Date** | When it was sent |
| **Text** | All the words of the email |
| **Latest** | Only the newest words, without the older messages quoted below |
| **Html** | The email with its colours and layout, as code |
| **Attachments** | The files that were kept |
| **Skipped** | The files that were not kept, and why |
| **Message id** | The email's own number |

## Who can use it

- **See the address and what arrived:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer.
- **Set who it takes mail from, and try a sample:** an owner, an admin and a builder.
- **Publish it, and get a new address:** an owner and an admin.

A cashier and a shift manager do not see workflows. They read "You do not have access to this. An owner can give it to you, under Team."

Starting from an email may not be on yet for every business. Then you read "This Taskiem cannot receive email yet. Ask whoever runs it to set up incoming mail." The workflow cannot be published with this start.

## How to

### Give a workflow an email address

**On the web**

1. Use one of the two templates. Or press **New workflow** and then **An email comes in**, and add the steps.
2. Open the **Settings** tab. In **Only take mail from**, type who may start it, such as `mysupplier.com`. If you leave it empty, anybody who knows the address can start it.
3. Tick **Keep attachments** if the steps need the files.
4. An owner or an admin presses **Publish**. Until then there is no address.
5. Open the **Settings** tab again. Under **Its email address**, press **Copy**.

**What happens next:** the page says "Waiting for your first email…". When one comes, it shows under **What arrived**.

**To undo it:** choose another start under **It runs** and publish. Mail to the address is then refused. If you choose **An email comes in** again later, the same address comes back.

### Try it with a sample email

**On the web**

1. Under **Its email address**, press **Try it with a sample email**.
2. The run opens. Read what each step did.

This is a real run with a made-up email, and the page says so above the button. If a step sends a message or asks for a payment, it does it. The sample has no file with it, so a workflow that needs a PDF may fail.

**What happens next:** the sample shows under **What arrived** as "Started a run", from taskiem.app.

**To undo it:** what the run sent cannot be taken back.

### Forward the right emails from Gmail

You do this in your own mailbox, on a computer. The page shows the steps under **Forward mail here from your inbox**, **Gmail**:

**On the web**

1. Open Gmail, click the gear and then See all settings.
2. Open Forwarding and POP/IMAP, click Add a forwarding address, and enter the workflow's address.
3. Gmail sends a code to that address. It shows on the workflow's page and in the owners' chat within a minute. Enter it in Gmail and click Verify.
4. Leave forwarding off there. Instead, search your mail for the emails you want, such as those from your bank. Click Show search options, then Create filter.
5. Tick Forward it to, choose the address, and click Create filter.

**What happens next:** only the mail that fits the filter comes to the workflow. It stays in your Gmail too.

**To undo it:** delete the filter in Gmail.

### Forward the right emails from Outlook

The page shows the steps under **Forward mail here from your inbox**, **Outlook**:

**On the web**

1. In Outlook on the web, open Settings, then Mail, then Rules, and click Add new rule.
2. Name it, and add a condition, such as From with your bank's address.
3. Add the action Forward to, enter the workflow's address, then Save.

A work account may not be allowed to forward outside the company. Ask whoever manages your email if the rule does nothing.

**What happens next:** if Outlook asks to confirm, the code or the link shows on the workflow's page.

**To undo it:** delete the rule in Outlook.

### Change the address

Do this if strangers have the address.

**On the web**

1. An owner or an admin opens the **Settings** tab and presses **Get a new address**.
2. Taskiem asks "Give this workflow a new address? Mail sent to the old one will be refused, so update your forwarding." Press OK.

**What happens next:** "New address made". The old address stops at once.

**To undo it:** you cannot get the old address back. Put the new one in your Gmail filter or Outlook rule, and give it to your suppliers.

## Every setting

### Only take mail from

- **What it does:** keeps the workflow to emails from people you name. The rest are listed under **What arrived**, but start nothing.
- **Choices:** email addresses, such as `alerts@mybank.ng`, or domains, such as `mybank.ng`, which means anybody there. Put commas between them. Empty means anybody.
- **Starts as:** empty.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the workflow's **Settings** tab, under **When it runs**.

If your own mailbox forwards the bank's alerts with a Gmail filter, name the bank, not yourself.

### Keep attachments

- **What it does:** keeps the pictures and PDFs that come with an email, so a step can use them.
- **Choices:** ticked or not. It keeps JPEG and PNG pictures and PDFs, up to 10 for each email. An email with its files can be 25 MB at most.
- **Starts as:** not ticked. The files are then left out, and the run says so.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the workflow's **Settings** tab, under **When it runs**.

## Messages it sends

Taskiem does not answer the person who sent the email, unless a step does.

When Gmail or Outlook asks to confirm forwarding, the owners get a message: "Gmail wants to confirm that mail can be forwarded to … address", with the code.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Publish the workflow to get its email address." | It is still a draft. | An owner or an admin presses **Publish**. |
| "Waiting for your first email…" for a long time | No email has reached it. | Check the address in your filter. Send one email to it yourself, if the workflow takes mail from you. |
| "Not an email address or a domain: …" | A name in **Only take mail from** is wrong. | Type a full address, or a domain such as `mysupplier.com`. |
| "Not started: the sender is not one this workflow takes mail from." | The sender is not in your list. | Add them, and publish. Or leave it, if you do not know them. |
| "… (the sender could not be proven, so the list does not trust it)." | The name is in your list, but Taskiem could not be sure the email is really from them. | Ask the sender. Do not act on that email until you have checked. |
| "Not started: an automatic reply" | It was an "out of office" answer. | Nothing. This is right. |
| "Not started: mail sent by a Taskiem workflow." | A workflow wrote to a workflow. This is stopped so they do not go round and round. | Nothing. |
| Gmail's code does not show | It can take a minute. | Open the page again. Check that you entered the address correctly in Gmail. |
| A file is missing in the run | It is not a picture or a PDF, or **Keep attachments** is off. | Tick it and publish, or ask for a PDF. Look at **Skipped** for the reason. |
| "this Taskiem cannot keep attachments yet …" when you publish | Files cannot be kept on this Taskiem yet. | Take the tick off **Keep attachments**. |
| "publish the workflow first: its address takes mail once it is live" | It was stopped. | Change something small and press **Publish**. |

## What it does not do

- It does not read your mailbox. It sees only what is sent or forwarded to its address.
- It does not keep Word, Excel or zip files.
- It does not understand a bank alert by itself. A step takes the words as they are.
- You cannot choose the address.
- The same email that comes twice starts the job once.

Do not use an emailed bank alert as proof that a customer paid. Check your bank or your Taskiem **Money** page.

## Questions people ask

**Must I give Taskiem my email password?**
No. Never. Forwarding needs only the workflow's address.

**Will my customers see this address?**
Only if you give it to them.

**Does the address change when I change the workflow?**
No. It stays the same, unless you press **Get a new address**.

**Can two workflows share one address?**
No. Each has its own. Your filter can forward to one of them, and another filter to the other.

**Will it start for old emails in my inbox?**
Only for emails that reach the address after it is published.

## Related

- What starts a workflow (`building/what-starts-a-workflow`): the other ways to start.
- Templates (`building/templates`): the two ready ones that start on email.
- Start a run (`building/start-a-run`): the test, and starting by hand.
- One run (`building/one-run`): reading what came in and what each step did.
- Tables (`building/tables`): keeping each email as a row.
- An approval in a workflow (`building/approval-steps`): waiting for a yes before a supplier is paid.
- Add a bank statement (`money/add-a-bank-statement`): getting your bank's payments into Money.
