---
id: building/run-settings
title: Run settings
area: building
also_called: [Run timeout, Retention after the run ends, how long history is kept, Concurrency key, Max concurrent runs, one at a time, too many at the same time, queued, Inputs schema, What it gives back, outputs]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: [the technical parts turned on, by an owner or an admin]
on: [web]
sources: [web/src/pages/Editor.tsx, web/src/pages/Settings.tsx, web/src/lib/flow.ts, schemas/wd-v1.schema.json, engine/wd/wd.go, engine/wdcheck/wdcheck.go, engine/runtime/store.go, engine/runtime/concurrency.go, engine/runtime/limits.go, api/governance.go, engine/access/access.go]
verified: 593a35549
---

# Run settings

## What it is

If you do not know what these settings are, you do not need them. A workflow works well with all of them empty. They are for a technical person who looks after a busy or an unusual workflow.

A **workflow** is a job Taskiem does by itself, and a **run** is one time it did the job. Run settings say how long one run may take, how long its history is kept, and how many runs may go at the same time.

For example, two orders from one customer come in the same minute. Ada's technical person wants the second to wait until the first is finished, but other customers should not wait. A **Concurrency key** does that.

## When to use it

- A run must never go on for more than a certain time.
- You must keep, or must not keep, the history of a workflow for long.
- Two runs for the same customer must not work at the same time.
- Another workflow should use this one and get an answer from it.

## Words you will see

- **The technical parts**: extra settings Taskiem hides until an owner or an admin turns on **Show the technical parts**.
- **Duration**: a length of time, written as a number and a letter: `30s`, `45m`, `12h`, `7d`. They can be joined, as in `1d12h`.
- **Retention**: how long the history of a finished run is kept.
- **Queued**: a run that waits for its turn.
- **Formula**: a short line that starts with `=` and reads a fact, such as `=trigger.body.phone`.
- **Schema**: a list, in code, of the facts something has, with their kinds.

## Where to find it

- **Web:** open **Build**, **Workflows**, and the workflow. Choose **Settings**, and go down to **Run settings**. If you do not see it, an owner or an admin must first open **Settings**, **Secrets & settings**, **Advanced**, and turn on **Show the technical parts**. That changes what everybody in the business sees.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser.
- **Chat:** no.

## Who can use it

An **Owner**, an **Admin** and a **Builder** can change them. A builder's change counts only when an owner or an admin publishes it. An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can look. A **Cashier** or a **Shift manager** cannot open workflows.

## How to

### Let runs for the same customer go one at a time

**On the web**

1. On the workflow's **Settings** tab, find **Concurrency key**.
2. Type a formula for what must not overlap, such as `=trigger.body.phone`. It can read only what started the workflow.
3. Press **Publish**.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** when a run is going for one phone number, the next run for that number shows **Queued**. It starts by itself when the first ends, the oldest first. Runs for other numbers go on at once. A run that waits for an approval or for time still holds its place.

**To undo it:** empty the box and publish.

### Stop a run that takes too long

**On the web**

1. On the **Settings** tab, type a duration in **Run timeout**, such as `3d`.
2. Press **Publish**.

Make it longer than every wait in the workflow, for approvals, forms and **Wait** steps.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** a run that goes past the time ends as **Failed**, wherever it is. What it already sent or paid stays done.

**To undo it:** empty the box and publish. Runs already going keep the version they started with.

## Every setting

### Run timeout

- **What it does:** ends a run that takes too long.
- **Choices:** a duration, or empty.
- **Starts as:** empty, which means **No limit**.
- **When you change it:** new runs of the next published version use it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab, with the technical parts on.

### Retention after the run ends

- **What it does:** says how long the history of a finished run is kept, with what came in and out of each step.
- **Choices:** a duration of one day or more, or empty.
- **Starts as:** empty: the business's own time, if an owner set one, or else 90 days. Never more than your plan gives.
- **When you change it:** runs of the next published version use it. Orders, invoices and money records are not removed with it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab, with the technical parts on.

| Plan | The longest a finished run's history is kept |
| --- | --- |
| Starter Trader | 7 days |
| Growing Business, and the trial | 30 days |
| Enterprise & Regulated | 2,555 days (7 years) |

If you type more than your plan gives, the plan's number counts, and Taskiem does not say so.

### Concurrency key

- **What it does:** makes runs with the same key go one after the other.
- **Choices:** a formula that reads what started the workflow, or empty.
- **Starts as:** empty: runs do not wait for each other.
- **When you change it:** it counts for new runs of the next published version.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab, with the technical parts on.

### Max concurrent runs

- **What it does:** limits how many runs of this workflow go at the same time, all keys together.
- **Choices:** a number from 1, or empty.
- **Starts as:** empty: no limit of its own.
- **When you change it:** with 2, the third run waits as **Queued**. A run that waits for a person or for time counts too, so a small number can hold everything up. Two runs with the same key still go one at a time.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab, with the technical parts on.

### Inputs schema

- **What it does:** says, in code, which facts the workflow is given when it starts. **Start run** asks for them as boxes, and so do other workflows that use this one.
- **Choices:** a JSON Schema, or empty. A field marked `"x-pii": true` holds personal data, and Taskiem keeps it locked.
- **Starts as:** what the chosen start needs.
- **When you change it:** the next published version asks for the new facts. Steps that read a fact you took out will fail.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab, with the technical parts on. It is not there when the workflow starts from a form or an email.

### What it gives back

- **What it does:** lets other workflows use this one as a step, and get its answers.
- **Choices:** a list of up to 50 answers. Each has a name, a type, a title, a description and a value, which is a formula over this workflow's steps.
- **Starts as:** empty.
- **When you change it:** once it is published with an **Inputs schema** too, it is offered under **Your workflows** in the step **Use a ready workflow**.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab, with the technical parts on. It is not there when the workflow starts from a form or an email.

One answer looks like this:

`[{"name": "total", "type": "integer", "title": "Total", "description": "The total in kobo", "value": "=steps.add_up.output.total"}]`

## Messages it sends

These settings send no message. A run that ends because of **Run timeout** is a failed run, and Taskiem tells people about it in the same way as any failed run.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| No **Run settings** on the tab | The technical parts are off. | Ask an owner or an admin. |
| "Run timeout under Run settings needs a number and a letter: 30m for 30 minutes, 12h for 12 hours, 3d for 3 days." | The time is written in words, such as "three days". The same is said of **Retention after the run ends**. | Write `3d`. |
| "retention "2h" is shorter than a day: runs are kept at least a day after they end" | The time is too short. | Write `1d` or more. |
| "The run took longer than the workflow's Run timeout allows, so it was stopped." | It was still going when its time was up. | Look at what it waited for. If it needs longer, change **Run timeout** and publish, then start it again. |
| Runs stay **Queued** | Another run has the same key, or the workflow has reached its number. | Finish or stop the run that is going, under **Activity**. |
| History is gone sooner than you typed | The plan keeps less. | Move to a bigger plan. Copy what you need before it goes. |

## What it does not do

- It does not limit all your workflows together. Your plan does that.
- It does not remove orders, invoices or customers when history is removed.
- It does not throw away a run that has to wait. It is kept in line.

## Questions people ask

**Must I fill these in?**
No. Leave them empty unless you have a reason.

**How long does Taskiem keep the history if I do nothing?**
90 days, or less if your plan gives less: 7 days on Starter Trader and 30 on Growing Business.

**Will a run stop by itself after 72 hours?**
No. There is no limit unless you type one.

**Can I get history back after it was removed?**
Not in Taskiem.

## Related

- Publish a workflow (`building/publish-a-workflow`): making a change count.
- A step's window (`building/step-window`): the time limit and tries of one step.
- One run (`building/one-run`): reading a run's history, and stopping it.
- Every kind of step (`building/steps`): Use a ready workflow, and waiting.
- Two-person rules (`building/two-person-rules`): the business's own time for keeping history.
- Plans and limits (`settings/plans-and-limits`): what each plan keeps, and how many runs at a time.
