---
id: building/activity
title: Activity
area: building
also_called: [runs, run history, logs, what ran, what failed today, did my workflow run, list of runs, find a run, automation history, workflow history]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager]
who_can_change: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager]
needs: [a published workflow that has run]
on: [web, phone, chat]
sources: [web/src/pages/Runs.tsx, web/src/lib/lists.ts, web/src/lib/home.ts, web/src/pages/Editor.tsx, web/src/environments.tsx, api/runs.go, api/chat_office_find.go, engine/access/access.go, mobile/lib/chat/today_tab.dart]
verified: bdc756d52
---

# Activity

## What it is

A **workflow** is a job Taskiem does for you by itself. A **run** is one time it did the job. **Activity** is the list of all the runs, the newest first. It tells you what ran, when, how long it took and how it ended.

For example, Mama Ngozi in Enugu has a workflow that texts customers who owe her every Friday. On Friday evening nobody has called her. She opens **Activity** and sees the job at 09:00 with **Failed** beside it. She presses it to see why.

## When to use it

- You want to know if a job ran today.
- You want to see everything that failed.
- A customer names an order, and you want to see what Taskiem did with it.
- You want to stop something that is still going.

## Words you will see

- **Run**: one time a workflow did its job.
- **Took**: how long it lasted. A dash means it has not ended.
- **v2**: which version of the workflow ran.
- **prod**: the real thing. If you see another word, such as **test**, it was a trial place. See "Environments" (`building/environments`).
- **Reference**: the code of an order or a payment.

| Status | What it means |
| --- | --- |
| running | It is working now |
| waiting | It waits for a time, a person, an answer or a payment |
| queued | It waits for its turn |
| needs checking | One step may or may not have happened, and a person must check |
| completed | It finished |
| failed | It stopped at a step that went wrong |
| cancelled | Somebody stopped it |

## Where to find it

- **Web:** Build, Activity.
- **Phone:** the **Today** screen shows an **Activity** tile with the latest run, or how many of the latest runs failed. Press it and the run opens on the web. **Jobs this week** opens the whole list on the web.
- **Chat:** type `status`. For the page, type `open activity`.

## Who can use it

An owner, an admin, a builder, an operator, an approver, an auditor, a viewer and a shift manager can see it. A cashier cannot: in the chat, `status` answers "You cannot see runs in" and your business's name.

Looking changes nothing. To stop a run or settle a step, see "One run" (`building/one-run`).

## How to

### See what ran today

**On the web**

1. Go to **Build**, **Activity**.
2. Look under **Today**. Each line has the workflow, who or what started it, when, how long it took and its status.
3. Press a line to see each step.

**On the phone**

1. Open **Today**.
2. Read the **Activity** tile. It shows how many of the last six runs failed, or how many ran.
3. Press **Jobs this week** to open the whole list on the web.

**In chat**

Type `status`. Taskiem answers with the last 24 hours, such as "Last 24 hours: 17 runs (9 completed, 2 failed, 4 waiting, 2 cancelled)."

**What happens next:** nothing changes. The list on the web refreshes by itself.

**To undo it:** there is nothing to undo.

### See what failed

**On the web**

1. In **Activity**, press the box that says **All statuses** and choose **failed**.
2. Do it again with **needs checking**: those wait for a person.
3. Press a run to see why it failed.

**On the phone**

The **Activity** tile on **Today** goes red when one of the latest runs failed. Press it to open that run on the web.

**In chat**

Type `what failed`. The answer has a list, under "What failed:", with the time of each.

**What happens next:** nothing changes until you open a run and do something there.

**To undo it:** press **Clear filters** to see everything again.

### Find one run

**On the web**

1. Type a part of the workflow's name in the search box, the name of the person who started it, or paste a run's code. You can also type what started it, such as "order" or "schedule".
2. For more, press **More filters**. Choose the workflow, the environment, or the days under **Started from** and **to**.
3. If you have the reference of an order or a payment, type the whole of it in **Order, payment or tool reference** and press Enter. The 8 letters and numbers a customer reads on a tool's answer work too, for the last 90 days.
4. If the run is older, press **Load older runs** at the bottom. It brings 50 more each time.

The search box looks only in the runs that are on the page. A person's name works only for those who manage members, such as an owner and an admin. Others see "someone in your business". The filters look in all runs, apart from **Started from**, which works on what is on the page too.

**On the phone**

You cannot search runs in the app. Press **Jobs this week** on **Today** to search on the web.

**In chat**

You cannot search runs there.

**What happens next:** the list gets shorter. The filters stay when you open a run and come back.

**To undo it:** press **Clear filters**.

### See the runs of one workflow

**On the web**

1. Go to **Build**, **Workflows** and open the workflow.
2. Press **Runs**. It shows the last 50.
3. Press a run to open it.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in the chat.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

## Every setting

These only choose what you see. They change nothing for other people.

### Status

- **What it does:** shows only the runs that stand at one status.
- **Choices:** **All statuses**, **running**, **waiting**, **queued**, **needs checking**, **completed**, **failed**, **cancelled**.
- **Starts as:** **All statuses**.
- **When you change it:** the list changes at once.
- **Who can change it:** everybody who can see Activity.
- **Where:** web, Activity.

### Workflow

- **What it does:** shows only one workflow's runs.
- **Choices:** **All workflows**, or one of yours.
- **Starts as:** **All workflows**.
- **When you change it:** the list changes at once.
- **Who can change it:** everybody who can see Activity and may open workflows. A shift manager does not have this box.
- **Where:** web, Activity, **More filters**.

### Environment

- **What it does:** shows only the real runs, or only the trial ones.
- **Choices:** **All environments**, or one by name. **prod** is the real one. The others show only with the technical parts on (**Advanced** in **Settings**).
- **Starts as:** **All environments**.
- **When you change it:** the list changes at once.
- **Who can change it:** everybody who can see Activity.
- **Where:** web, Activity, **More filters**.

### Order, payment or tool reference

- **What it does:** finds the runs of one order or payment.
- **Choices:** the whole reference, exactly as it is written. A part of it finds nothing.
- **Starts as:** empty.
- **When you change it:** the list changes when you press Enter or leave the box.
- **Who can change it:** everybody who can see Activity.
- **Where:** web, Activity, **More filters**.

### Started from, and to

- **What it does:** shows only the runs that started between two days.
- **Choices:** a day for each. You can fill in only one.
- **Starts as:** empty.
- **When you change it:** the list changes at once. If you see too few, press **Load older runs**.
- **Who can change it:** everybody who can see Activity.
- **Where:** web, Activity, **More filters**.

## Messages it sends

Activity sends nothing. To get a message when a run fails, see "Alerts" (`building/alerts`).

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Each run of a published workflow shows here, with its status and timeline. Nothing has run yet." | No workflow has run. | Press **Pick a workflow to start**, or check that yours is published. |
| "No run matches these filters." | The search or a filter hides them. | Press **Clear filters**. Then try **Load older runs**. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot see runs. | Ask an owner. |
| An order's reference finds nothing | It must be whole, and not every workflow keeps the reference. | Copy it again. Or choose the workflow and the day. |
| An old run is gone | Your plan keeps finished runs for some days only. | See "Plans and limits" (`settings/plans-and-limits`). |
| The time in the chat is an hour from the time on the web | The web uses your computer's clock. | Set the computer to Lagos time. |

## What it does not do

- It does not show drafts or tests. **Test workflow** leaves no run here.
- It does not start a workflow. Open the workflow for that.
- It does not let you delete a run.
- It does not download the list as a file.

## Questions people ask

**Did my workflow run this morning?**
Look under **Today**. If it is not there, it did not start. Check its time, and that it is published.

**Why are there runs I did not start?**
Workflows start by themselves: at a time, from an order, from a form or from another app. Taskiem's own work, such as Orders, shows too.

**What is the difference between waiting and queued?**
Waiting is for something outside, such as your yes. Queued is only for its turn. You do nothing for queued.

**How far back can I see?**
As far as your plan keeps history: some days on the smallest plan and years on the biggest.

## Related

- One run (`building/one-run`): what each step did, and how to stop a run.
- Repair a failed run (`building/repair-a-failed-run`): what to do when it failed.
- Dashboard (`building/dashboard`): the same work in figures.
- Alerts (`building/alerts`): be told when something fails.
- Words that work (`chat/words-that-work`): all you can type in the chat.
