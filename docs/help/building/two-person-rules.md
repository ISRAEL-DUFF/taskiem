---
id: building/two-person-rules
title: Two-person rules
area: building
also_called: [four-eyes, four eyes, second person, maker checker, second publisher, publishing to review, review before publish, waiting for a second person to publish, two people must agree, AI steps, turn off AI in workflows, retention, how long is run history kept]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner]
needs: [at least two owners or admins, for the second-person rules]
on: [web]
sources: [web/src/pages/Settings.tsx, web/src/pages/Approvals.tsx, web/src/pages/Editor.tsx, web/src/pages/Policies.tsx, api/governance.go, api/workflows.go, api/environments.go, api/chat_publish.go, api/server.go, engine/access/access.go, engine/runtime/aistep.go, engine/runtime/limits.go, engine/wd/model.go, engine/lang/messages/en.json, docs/governance.md]
verified: 593a35549
---

# Two-person rules

## What it is

A **workflow** is a job that Taskiem does by itself, step by step, such as paying riders every Friday. Whoever changes a workflow changes what happens to your money and your customers. With a two-person rule, one person makes the change and another must agree before it is live. On the screen this is called **Four-eyes**.

For example, your manager changes the weekly riders' pay. Until you read the change and press **Publish**, Taskiem keeps paying the old way.

This page also covers two other rules in the same place: whether workflows may use AI, and how long the history of finished jobs is kept.

## When to use it

- More than one person can change workflows, and you want nothing to go live unseen.
- Your bank, auditor or partner asks for "maker and checker".
- It says "waiting for a second person to publish it", and you want to know what to do.
- You do not want any workflow to use AI.
- You want finished jobs' history to be removed sooner.

If you work alone, leave the second-person rules off. With nobody else to agree, no change could go live.

## Words you will see

- **Four-eyes**: two people look before something is live.
- **Publish**: to make a new version of a workflow live. Before that it is only a draft.
- **Second publisher**: another person who may publish: an owner or an admin.
- **Publishing to review**: the list of versions that wait, on the **Approvals** page.
- **Approval policy**: a rule about who must say yes to what.
- **AI steps**: steps of a workflow that ask an AI, for example to sort a message.
- **Run**: one time that a workflow did its job.
- **Retention**: how long the history of finished runs is kept.
- **Environment**: a place where workflows run. `prod` is your real work.

## Where to find it

- **Web, the rules:** in the menu, under **Settings**, choose **Secrets & settings**, then go down to **Four-eyes**, **AI steps** and **Retention**.
- **Web, what waits:** in the menu, choose **Approvals**, then find **Publishing to review**. It shows only when something waits.
- **Phone:** they are not in the app. Open Taskiem in your phone's browser.
- **Chat:** you cannot change these rules or answer them in chat.

On a small screen, press **Menu** at the bottom first.

## Who can use it

- **An owner** changes the rules. For others the ticks are grey.
- **An owner and an admin** see **Publishing to review**, and may agree to each other's changes.
- **A builder** may write a new version but cannot publish it, with or without this rule.
- Others who can open **Secrets & settings** see the rules only.

They are in every plan. You do not need to turn on **Show the technical parts**.

## How to

### Ask for a second person before a workflow goes live

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **Four-eyes**.
2. Tick **Publishing a workflow needs a second publisher, in every environment**.
3. Or leave that off, and tick only `prod` under **Or only in these environments:**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Saved" and holds from the next time somebody publishes. Workflows that are live stay live. The change is written in the audit log. Nobody is told.

**To undo it:** take the tick off. One owner can do that alone.

### Send a change for the second person

**On the web**

1. Open the workflow and make your change.
2. Press **Publish**.

**On the phone**

You cannot change or publish a workflow in the app.

**In chat**

If you made a tool with Taskiem in chat and publish it there, the rule holds too. Taskiem answers that it "waits for a second person to publish it: they decide under Approvals in Taskiem."

**What happens next:** the page says "Version 3 is waiting for a second person to publish it (Approvals → Publishing to review)." The old version keeps working. The others who may publish are told that it waits. You are told when they publish it or reject it. The person who wrote the version and the person who pressed **Publish** cannot agree to it.

**To undo it:** in **Approvals**, under **Publishing to review**, press **Take back** beside your request.

### Agree to a colleague's change, or refuse it

**On the web**

1. In the menu, choose **Approvals** and find **Publishing to review**. If the version pays with nobody asked first, or still lacks something, Taskiem says so when you press **Publish**, and the button becomes **Publish anyway**.
2. Read what changed, under the workflow's name. Press the name to open that version and read it whole.
3. Press **Publish** to make it live. It does not ask again. Or press **Reject**, write why, and press **Reject** again.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat. It is not in the list you get with `approvals`.

**What happens next:** it says "Published" or "Rejected". After **Publish**, new runs use the new version, and a run already going finishes on the version it started with. After **Reject**, the old version stays. The one who asked is told, with your reason.

**To undo it:** to go back after **Publish**, publish the earlier version again, which also needs two people. After **Reject**, the person can press **Publish** on it again.

### Ask for a second person when an approval policy changes

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **Four-eyes**.
2. Tick **A new approval policy version needs a second person**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** a policy that somebody saves waits as **Pending** on the **Approval policies** page until another owner or admin presses **Approve** there. They are told that it waits. It is not under **Publishing to review**.

**To undo it:** take the tick off. A version that waits still needs the second person.

### Stop workflows from using AI

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **AI steps**.
2. Take the tick off **Let workflows ask the AI model**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Saved". From then on, a step that asks the AI fails, with "the business has turned AI steps off (Secrets & settings, AI steps)". Look for workflows that use one before you turn it off, because their job may stop there. It does not turn off Taskiem's chat.

**To undo it:** tick it again. Runs that failed do not start again by themselves.

### Change how long finished jobs are kept

With a shorter time, the history of finished jobs is removed sooner, for good.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **Retention**.
2. Type a time in days, such as `30d`. Empty means 90 days.
3. Press **Save retention**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Saved". It counts for runs that finish from now on. Runs that finished before keep the time they had. Orders, invoices, money records and the audit log stay.

**To undo it:** type the old time and save. It again counts for runs that finish after that.

## Every setting

### Publishing a workflow needs a second publisher, in every environment

- **What it does:** a new version of any workflow waits until another owner or admin agrees.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it holds from the next publish. If you turn it off while a version waits, press **Publish** on the version again to make it live. The old request is then closed.
- **Who can change it:** an owner.
- **Where:** web, **Secrets & settings**, **Four-eyes**.

### Or only in these environments

- **What it does:** asks for the second person only when a version would go live in a ticked environment.
- **Choices:** each of your environments. Without **Show the technical parts**, only `prod` is shown.
- **Starts as:** none ticked.
- **When you change it:** it holds from the next publish, or the next time a version is promoted into that environment. The ticks are hidden while the rule for every environment is on.
- **Who can change it:** an owner.
- **Where:** web, **Secrets & settings**, **Four-eyes**.

### A new approval policy version needs a second person

- **What it does:** a saved approval policy waits until another owner or admin approves it.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it holds from the next policy that somebody saves.
- **Who can change it:** an owner.
- **Where:** web, **Secrets & settings**, **Four-eyes**.

### Let workflows ask the AI model

- **What it does:** lets steps of workflows use AI while they run, to sort a message, pull details out of text, or draft a reply. Personal details are hidden from the AI unless a step lets one through.
- **Choices:** on or off. Under it, the page names the AI that is used.
- **Starts as:** on.
- **When you change it:** it holds at once, also for runs that are going.
- **Who can change it:** an owner.
- **Where:** web, **Secrets & settings**, **AI steps**. AI may not be on yet for every business, or in your plan.

### Retention

- **What it does:** how long the history of a finished run is kept, when the workflow itself does not say.
- **Choices:** days, at least one, such as `7d`, `30d` or `365d`.
- **Starts as:** empty, which means 90 days.
- **When you change it:** it counts for runs that finish after that. Your plan has a limit of its own, which wins when it is shorter: 7 days on Starter Trader, 30 days on Growing Business. The page says your plan's limit.
- **Who can change it:** an owner.
- **Where:** web, **Secrets & settings**, **Retention**, then **Save retention**.

## Messages it sends

| What happened | Who is told |
| --- | --- |
| A version waits | The others who may publish: "Rent reminder waits for you to publish it" |
| It was published or rejected | The person who asked, with the reason |
| An approval policy waits | The other owners and admins |
| It was approved or rejected | The person who saved it, with the reason |

It is in the bell, and on a linked chat app or by email if they chose that. Nobody is told when a rule on this page changes.

Each of these is written in the audit log, with the name of who did it.

## If something goes wrong

| What it says | Why, and what to do |
| --- | --- |
| "Version 3 is waiting for a second person to publish it (Approvals → Publishing to review)." | The rule is on. Ask another owner or admin |
| "publishing needs a second person: not whoever asked, nor the version's author" | You wrote it or asked for it. Somebody else must agree |
| "the request is approved", or "the request is rejected" | Somebody answered already. Load the page again |
| "requires workflow.publish" | Your role cannot publish. An owner or an admin publishes |
| "only an owner changes governance settings" | Ask an owner |
| "default_retention is a duration of at least 1d, such as 30d" | Type days, such as `30d`, not `5h` |
| "publishing is approved by people, not API keys" | A person must agree |
| "with four-eyes publishing, a person asks to publish and another approves" | A program tried to publish. A person must |
| "promotion needs a second person: not the version's author, nor whoever deployed it to staging" | Another owner or admin promotes it |

### I turned it on and now I cannot publish anything

You are the only owner or admin. Take the tick off, or give another person the Admin role on **Members & keys**.

### I can't see Publishing to review

Nothing waits, or you are not an owner or an admin.

## What it does not do

- It does not ask for a second person before a payment, a refund or an order. That is an approval step, or the limit in **Pay people**.
- It does not hold up a new draft. Anyone who may write workflows still can.
- It does not change the school's own second-person rules.
- One owner can turn a rule off alone. The audit log keeps who did it.

## Questions people ask

**What does Four-eyes mean?** Two people look before a change goes live.

**Can my builder be the second person?** No. A builder cannot publish. Give the Admin role, or ask an owner.

**I am the owner. Can I publish without the second person?** No, the rule holds for owners too.

**Does it stop workflows that already run?** No. They keep the version that is live.

**Will I lose my sales records if I choose 30d?** No. Only the step-by-step history of finished runs is removed.

## Related

- Publish a workflow (`building/publish-a-workflow`): drafts, versions and going live.
- Approvals (`building/approvals`): the rest of that page.
- Approval policies (`building/approval-policies`): who must approve what.
- Environments (`building/environments`): test places and promoting.
- When a second person must approve (`schools/second-person`): the school's rules.
- Audit log (`team/audit-log`): who changed a rule.
- Plans and limits (`settings/plans-and-limits`): how long history is kept in each plan.
