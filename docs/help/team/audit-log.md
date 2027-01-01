---
id: team/audit-log
title: Audit log
area: team
also_called: [audit log, audit trail, activity log, history, who did what, who changed the price, who removed my staff, who logged in, log of changes, record of changes, export the log, verify chain, anchors, filter by action, tamper, "No entry has the action"]
for: [owner, staff]
who_can_see: [owner, admin, auditor]
who_can_change: [nobody]
needs: []
on: [web]
sources: [web/src/pages/Audit.tsx, web/src/lib/audit.ts, web/src/App.tsx, api/admin.go, api/server.go, api/money.go, api/roles.go, api/staff.go, api/auth.go, engine/access/access.go, engine/audit/audit.go, engine/audit/export.go, engine/audit/anchor.go]
verified: bdc756d52
---

# Audit log

## What it is

The Audit log is your business's record of who did what, and when. It keeps sign-ins, changes and decisions, one under the other. Nobody can change or delete a line, not even an owner. It is on the web only.

## When to use it

- You want to know who added or removed a member of staff.
- A role allows something it did not allow before, and you want to know who changed it.
- You want to see who signed in, and when.
- You want to see who approved something.
- Your accountant asks for a copy of the record.

## Words you will see

- **Entry**: one line of the log. Each has a number, such as #662.
- **Action**: what was done, in a code word, such as **member.grant**. This page says what the common ones mean.
- **ip**: the internet address the person used.
- **Chain**: each entry is tied to the one before it, so that a changed or missing entry shows.
- **Verify chain**: the button that checks this.
- **Export**: a copy of the whole log, as a file.
- **Anchors**: marks of the log that Taskiem signs and keeps. A technical person can check your copy against them.

## Where to find it

- **Web:** in the menu, under Settings, choose **Audit log**.
- **Phone:** it is not in the app. Open Taskiem in your browser.
- **Chat:** you cannot open it by typing.

## Who can use it

An **owner**, an **admin** and an **auditor** can read it. So can somebody with a role of your own that may read the audit log.

Anybody else has no **Audit log** in the menu. If they open its address, they read "You do not have access to this. An owner can give it to you, under Team."

## How to

### See who did what

**On the web**

1. In the menu, under Settings, choose **Audit log**. The newest entry is first.
2. Each entry has the action, who did it, what it was done to, the time and the entry's number. Under the action are details, such as the internet address or the role.
3. Some details are cut short. Hold your mouse on them to see the rest.

**What happens next:** nothing changes, and nobody is told that you looked.

**To undo it:** there is nothing to undo.

The page shows the newest 200 entries. For older ones, go to the end and press **Show older entries**. You can also find them by action, or use **Export**.

### Find one kind of action

**On the web**

1. In the menu, under Settings, choose **Audit log**.
2. In **Filter by action**, type a code word, such as `member.grant`, or a part of one. `role` finds every change to roles.
3. To see everything again, clear the box.

**What happens next:** the page shows the newest 200 entries that fit. **Show older entries** at the end brings more.

**To undo it:** clear the box.

These are common ones:

| To find | Type |
| --- | --- |
| Somebody signed in | `auth.login` |
| Somebody was invited with Add staff, or was invited by email and must accept | `member.invite` |
| Somebody was added by email, or got one more role | `member.grant` |
| Somebody joined from WhatsApp, Telegram or Slack | `member.join` |
| Somebody accepted an invitation made by email | `member.invitation.accept` |
| A role was taken away on Members | `member.revoke` |
| Somebody was removed on the Staff page | `member.remove` |
| A role of your own was made or changed | `role.put` |
| A role of your own was deleted | `role.delete` |
| A sale was recorded | `stock.sale` |
| A sale was undone | `stock.sale_undone` |
| Stock was changed | `stock.move` |
| Something you sell was changed | `storefront.item_change` |
| An approval was answered | `approval.decide` |
| An order was accepted. The entry says "system": the person is in the `approval.decide` entry just before it | `storefront.order_accepted` |
| An invoice was made, sent or cancelled | `invoice.created`, `invoice.sent`, `invoice.voided` |
| An expense or cash was written down by hand | `money.entry_added` |
| A money entry was removed | `money.entry_removed` |
| Somebody's hours were corrected | `staff.clock_correct` |
| Somebody confirmed a payment | `payment.confirm` |
| A role's payment limit was changed | `payment.limit` |
| A withdrawal was asked for | `receive_money.withdraw` |
| A part of Taskiem was turned on or off | `settings.areas` |
| Somebody showed private details that were hidden | `pii.reveal` |
| Somebody took a copy of this log | `audit.export` |

There are many more. To learn the word for something, find one such entry in the list and copy its action.

### Take a copy of the log

The file can hold amounts, internet addresses and other details of your business. Send it only to somebody you trust.

**On the web**

1. In the menu, under Settings, choose **Audit log**.
2. Press **Export**.

**What happens next:** a file downloads, with a name that starts with "audit-" and ends with ".jsonl". It has every entry from the first day, one to a line. It is made for a computer program: a spreadsheet may not open it well. The log gets a new entry, **audit.export**, with who took the copy.

**To undo it:** delete the file. The entry stays.

### Check that nothing was changed

**On the web**

1. In the menu, under Settings, choose **Audit log**.
2. Press **Verify chain**.

**What happens next:** the page says "Nothing in the log has been changed or taken out." If it says "The log was changed at entry" and a number, tell Taskiem, and keep a copy with **Export**. **For your auditor or developer** has commands for a technical person who wants to check your exported file on their own computer. You can leave it.

**To undo it:** there is nothing to undo. It only checks.

### Get the anchors

Most businesses never need this. It is for an outside auditor who wants to check your copy.

**On the web**

1. In the menu, under Settings, choose **Audit log**.
2. Press **Anchors**.

**What happens next:** a file named "taskiem-anchors.json" downloads. Give it to the auditor with the file from **Export**. In a new business it can be empty.

**To undo it:** delete the file.

## Every setting

There is nothing to set. The log is always on. You cannot turn it off, choose what it keeps, or remove an entry.

## Messages it sends

None. The log only keeps the record. For news of your staff, see the page about each thing, such as Your staff.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No entry has “food” in its action." | The log does not use that word, or it never happened | Use a word from the table above. The box does not find names of people or things |
| "You do not have access to this. An owner can give it to you, under Team." | Your role does not include the log | Ask an owner or an admin. **Auditor** includes it |
| "user 01a2c8b3…" and no name | The person has left the business, or never gave a name | Look at other entries with the same code |
| I cannot find something old | The page starts with the newest 200 | Press **Show older entries** at the end, type its action in the filter, or use **Export** |
| I cannot find an expense that somebody wrote down | Type `money` in the filter. Expenses from before this was added to the log have no entry | Look on **Transactions** |
| "The log was changed at entry" and a number | That entry does not match the ones around it | Tell Taskiem, and keep a copy with **Export** |

## What it does not do

- It is not on the phone or in chat.
- You cannot filter by person or by day.
- It does not keep each time somebody opens a page. It does keep each time somebody shows a private detail that was hidden.
- You cannot change anything from it. To put something back, go to the page where it was changed.
- You cannot write a note in it.

## Questions people ask

**Who changed my cashier's role?** Open **Audit log**, and type `member.grant` for a role that was given, or `member.revoke` for one that was taken. The entry has the name and the time.

**Can my staff see that I looked?** No message goes to anybody. Only **Export** adds an entry.

**Can somebody delete what they did from the log?** No. Nobody in the business can, an owner included.

**I wan see wetin my manager do yesterday. How?** Open **Audit log** on the web and go down the list to that day, and look for the manager's name. You cannot filter by person.

**Can my accountant read it?** Yes, with the role **Auditor**. They see it, and change nothing.

**Can I open the export in Excel?** It is not made for Excel. It is a file for a computer program. To look at entries, use the page.

**Is it on every plan?** It needs no special plan.

## Related

- What each role may do (`team/what-each-role-may-do`): who may read the log.
- Members and roles (`team/members-and-roles`): give the **Auditor** role.
- Your staff (`team/your-staff`): remove somebody, and see who is at work.
- Transactions (`money/transactions`): every payment and expense.
- API keys (`settings/api-keys`): see what was done with a key.
