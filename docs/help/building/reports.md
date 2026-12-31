---
id: building/reports
title: Reports
area: building
also_called: [compliance reports, audit report, report for my auditor, report for the bank, who approved what, approvals report, workflow changes report, audit chain, secret use, download CSV of approvals, step-up, amount band]
for: [owner, staff]
who_can_see: [owner, admin, auditor]
who_can_change: [nobody]
needs: [nothing]
on: [web]
sources: [web/src/pages/Reports.tsx, web/src/App.tsx, api/reports.go, api/secretreads.go, api/server.go, engine/access/access.go, engine/csvsafe/csvsafe.go, docs/governance.md]
verified: 98fa5d1ab
---

# Reports

## What it is

**Reports** are six lists for somebody who checks your business, such as an auditor, a bank or your accountant. They show who approved what, and who changed the jobs that Taskiem does by itself.

Such a job is called a **workflow**: Taskiem does it step by step, such as paying a supplier when you agree. One time that it does the job is a **run**.

For example, Mama Titi's accountant asks, "Who agreed to the big payments in October?" She chooses **Approvals**, sets the dates, and downloads the list.

**This is not where you see sales or profit.** For those, use Your money. Most small shops never need this page.

## When to use it

- An auditor, a bank or a partner asks for proof of who approved payments.
- You want to know who changed a workflow, and what changed.
- You want to check that nobody has touched your audit log.
- You want to see which passwords and connections were used, and which were not.

## Words you will see

- **CSV**: a file that opens in Excel or Google Sheets.
- **Step-up**: the extra proof that a person gave when they approved, such as a code or a passkey.
- **Amount band**: how big the amount was, in groups, such as under ₦100k.
- **Effect**: something a step does outside Taskiem, such as a payment.
- **Reconciled**: Taskiem asked the bank or service, and learned what happened.
- **Audit log**: your business's record of who did what. Nobody can change it.
- **Audit chain**: how each line of the audit log is tied to the one before it, so that a change would show.
- **Secret**: a saved password or key that workflows use.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Reports**. On a small screen, press **Menu** at the bottom first.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** you cannot get these reports in chat.

## Who can use it

An owner, an admin and an auditor. Nobody else has **Reports** in the menu. To let an accountant see it, give them the **Auditor** role under **Members & keys**: they can look, and change nothing. It is in every plan.

## How to

### See a report

**On the web**

1. In the menu, under **Settings**, choose **Reports**.
2. At the top, choose the report.
3. Set the first date (**From**) and the second date (**To**). It starts with the last 90 days.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the list changes at once. Some reports have a **Summary** at the top. Taskiem writes in the audit log that you looked at the report. Nobody gets a message.

**To undo it:** there is nothing to undo. The line in the audit log stays.

### Download a report

**On the web**

1. Open the report and set the dates.
2. Press **Download CSV**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** a file comes to your computer. It has all the rows for those dates, without the **Summary**. Its name has the days you chose. Times in the file are one hour behind Nigerian time. The download is written in the audit log too. The file has names, amounts and emails, so be careful whom you send it to.

**To undo it:** delete the file from your computer.

## Every setting

### Report

- **What it does:** chooses which list you see.
- **Choices:** the six in the table.
- **Starts as:** **Approvals**.
- **When you change it:** the list changes. Nothing in your business changes.
- **Who can change it:** whoever can open the page.
- **Where:** web, at the top of **Reports**.

| Report | What it shows | When to use it |
| --- | --- | --- |
| **Approvals** | Every yes and no that a workflow asked for: who, for whom if they covered for a colleague, the step-up, where they answered, the workflow, the policy, and the amount | "Who agreed to this payment?" |
| **Failed and reconciled effects** | Steps whose result was not known: which waited for a person, which Taskiem found out, and who settled the rest | "Which payments did we have to check?" |
| **Access to personal data** | Each time somebody uncovered hidden personal details in a run, or erased a person | "Who looked at customers' details?" |
| **Workflow changes** | Every version of every workflow: who wrote it, who published it, and what changed | "Who changed how we pay?" |
| **Audit chain** | If the audit log is whole, checked at that moment, and its signed records | "Has anybody touched the log?" |
| **Secret use** | How often each saved password, key and connection was used on each day, and which were not used | "Can we remove this one?" |

People are shown by the email they sign in with. The long codes under `workflow id`, `run` and `digest` are for technical people.

### From and To

- **What it does:** chooses the days. The **To** day is counted too.
- **Choices:** any dates. **From** cannot be after **To**.
- **Starts as:** the last 90 days.
- **When you change it:** the list changes at once.
- **Who can change it:** whoever can open the page.
- **Where:** web, the two date boxes at the top of **Reports**.

### What each column means

- **What it does:** this helps you read the lists and the files.
- **Choices:** none. The columns are fixed.
- **Starts as:** in the file the names are in small letters, with `_` where the page has a space.
- **When you change it:** you cannot change them here. You can in your spreadsheet.
- **Who can change it:** nobody.
- **Where:** web, **Reports**, and the CSV file.

| Report | Columns |
| --- | --- |
| **Approvals** | `decided at`, `approver`, `on behalf of` (the colleague they covered for), `decision`, `level` (first or second approval), `step up`, `channel` (web, WhatsApp and so on), `workflow`, `run`, `step`, `policy`, `amount naira`, `band` |
| **Failed and reconciled effects** | `at`, `workflow`, `run`, `step`, `outcome`, `error kind`, `detail`, `by` |
| **Access to personal data** | `at`, `actor type`, `actor`, `action` (`pii.reveal` is looked, `pii.erase` is erased), `target`, `ip` |
| **Workflow changes** | `created at`, `workflow`, `workflow id`, `version`, `state`, `created by`, `published by`, `published at`, `git commit`, `git request`, `digest`, `changes` |
| **Audit chain** | `anchored at`, `seq`, `hash`, `key id`, `signature valid`, `matches chain` |
| **Secret use** | `day`, `kind`, `environment`, `name`, `connection id`, `connector`, `reads`, `last read at`, `purposes` |

Amounts are in five bands: no amount, under ₦100k, ₦100k – ₦1m, ₦1m – ₦10m, and ₦10m and over. An outcome is `parked` (it waited for a person), `reconciled` (Taskiem found out), or `resolved` (a person settled it).

People are shown by their email. In the **Summary** of **Audit chain**, **Intact** with `yes` means that the log is whole. In **Secret use**, **Unused** lists what was not used in those days.

## Messages it sends

None. Each look and each download is written in the audit log, with the name of who did it.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Nothing in this period." | Nothing of that kind happened on those days |
| "From is after To. Choose a From date before the To date." | The dates are the wrong way round. Change one |
| "You do not have access to this. An owner can give it to you, under Team." | Ask an owner for the **Auditor** role |
| **Failed and reconciled effects** is empty for an old month | It reads the history of runs, which is removed after a time. A line on the page says after how many days. What people settled stays. See Two-person rules, under Retention |
| **Intact** says `no` in **Audit chain** | The audit log does not match its own record. Tell Taskiem support at once, and keep a download |

## What it does not do

- It does not show sales, stock, profit or tax.
- It does not send itself to anybody each month.
- It does not show customers' names, phone numbers or messages.
- It does not list shop orders or payments that no workflow asked about.
- It cannot be changed or cleared, not even by an owner.

## Questions people ask

**Can my auditor download these alone?** Yes. Give them the **Auditor** role, and they use their own sign-in.

**How far back does it go?** Choose any dates. Approvals stay after a run's history is removed. The report about failed steps keeps only what people settled.

**My oga want see who approve payment last month. Where I go find am?** Open **Reports**, leave it on **Approvals**, and set last month's dates. Then press **Download CSV**.

## Related

- Audit log (`team/audit-log`): every action, one under the other.
- Approvals (`building/approvals`): how people decide.
- Two-person rules (`building/two-person-rules`): how long the history of runs is kept.
- What each role may do (`team/what-each-role-may-do`): the Auditor role.
- Secrets and variables (`building/secrets-and-variables`): the saved passwords and keys.
- Alerts (`building/alerts`): being told when a step fails.
