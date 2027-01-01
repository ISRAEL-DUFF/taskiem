---
id: building/dashboard
title: Dashboard
area: building
also_called: [success rate, workflow figures, how my workflows are doing, runs per day, p95, failing steps, failing connectors, jobs this week, workflow report, analytics]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager]
who_can_change: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager]
needs: [a published workflow that has run]
on: [web, phone]
sources: [web/src/pages/Dashboard.tsx, web/src/environments.tsx, api/dashboard.go, api/chat_office_find.go, engine/access/access.go, mobile/lib/chat/today_tab.dart]
verified: 593a35549
---

# Dashboard

## What it is

A **workflow** is a job Taskiem does for you by itself. A **run** is one time it did the job. The **Dashboard** counts the runs: how many there were, how many finished well, how long they took, and what keeps failing.

For example, a pharmacy in Ibadan has six workflows. The owner opens the Dashboard on Monday. **Success rate** says 94%. Under **Failing steps** she sees that the text message step failed eight times. She opens the workflow and puts it right.

It is about workflows only. For your sales and money, see "Money" (`money/money`). If you have one or two workflows, **Activity** is enough for you.

## When to use it

- Once a week, to see if your workflows are well.
- When people complain, to see if many runs fail or only one.
- To find the slow workflow, or the one that fails most.

## Words you will see

- **Success rate**: of the runs that ended by themselves, how many finished well. Runs that somebody cancelled, and runs still going, are not counted.
- **Usually done in**: out of 100 finished runs, 95 took this long or less. It is close to your slowest run. Under it, "half in" says how long half of them took.
- **Needs checking**: runs where a step may or may not have happened, and a person must check.
- **Failing services**: the other services, such as Paystack, that gave errors.
- **s**, **m** and **h**: seconds, minutes and hours.

## Where to find it

- **Web:** Build, Dashboard.
- **Phone:** there is no Dashboard. The **Today** screen has **Jobs this week**: how many runs in the last 7 days, and how many need a look.
- **Chat:** no. `open dashboard` opens Home. Type `status` for the last 24 hours.

### What is on the page

| Part | What it shows | Press it to |
| --- | --- | --- |
| **Success rate** | The share that finished well, with how many completed and failed. A dash means that nothing has ended yet | Nothing opens |
| **Runs** | All runs that started in the period, with how many are in progress | Nothing opens |
| **Usually done in** | How long nearly every finished run took, and under it how long half of them took | Nothing opens |
| **Needs checking** | How many wait for a person to check. It is for now, not for the period | See them in Activity |
| **Approvals waiting** | How many requests wait for a yes, and the oldest. It is for now, not for the period | Open Approvals |
| **Runs per day** | A bar for each day: completed, failed, and the rest | Nothing opens |
| **Failing steps** | The ten steps that failed most. It counts failed tries, not runs: one run can have five, even if the last try worked | Nothing opens |
| **Failing services** | The ten services that failed most, with what went wrong, such as "it was not answering" | Nothing opens |
| **Workflows** | Up to 50 workflows with the most runs: **Succeeded**, **Failed**, **Usually done in** and **Runs** | Open the workflow |

## Who can use it

An owner, an admin, a builder, an operator, an approver, an auditor, a viewer and a shift manager can see it. A cashier cannot. Nobody can change the figures.

## How to

### See how your workflows are doing

**On the web**

1. Go to **Build**, **Dashboard**.
2. Choose the time at the top: **24 hours**, **7 days**, **30 days** or **90 days**.
3. Read **Success rate** and **Runs**.
4. If **Needs checking** is more than 0, press it. Those runs wait for you.

**On the phone**

Open **Today** and read **Jobs this week**. It says "All went well", or how many need a look. Press it to open the list of runs on the web.

**In chat**

There are no such figures in the chat. Type `status` for what ran in the last 24 hours.

**What happens next:** nothing changes. The page refreshes by itself.

**To undo it:** there is nothing to undo.

### Find what keeps failing

**On the web**

1. Choose **7 days** or **30 days**.
2. Look at **Failing steps**. Each line has the workflow, the step, the service and how many times it failed.
3. Look at **Failing services**. If one service is there for many steps, the trouble may be the service or your connection to it.
4. Under **Workflows**, press the workflow with failures. Then press its **Runs** and open one that failed.

**On the phone**

You cannot do this in the app. Press **Jobs this week** on **Today** to see the runs on the web.

**In chat**

Type `what failed` for the last 24 hours.

**What happens next:** nothing changes until you put the workflow or the connection right.

**To undo it:** there is nothing to undo.

## Every setting

Both only choose what you see. The page starts again as it was the next time you open it.

### Environment

- **What it does:** counts only the runs of one environment.
- **Choices:** **prod**, which is the real one, and any other you have.
- **Starts as:** **prod**.
- **When you change it:** all the figures change at once.
- **Who can change it:** everybody who can see the Dashboard.
- **Where:** web, Dashboard, at the top. It shows only with the technical parts on (**Advanced** in **Settings**) and more than one environment.

### Period

- **What it does:** says how far back to count.
- **Choices:** **24 hours**, **7 days**, **30 days**, **90 days**.
- **Starts as:** **7 days**.
- **When you change it:** the figures change at once, apart from **Needs checking** and **Approvals waiting**, which are always for now.
- **Who can change it:** everybody who can see the Dashboard.
- **Where:** web, Dashboard, at the top. On the phone, **Jobs this week** is always 7 days.

## Messages it sends

None. To be told when something fails, see "Alerts" (`building/alerts`).

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No runs in this period." | Nothing ran in that time. | Choose a longer time, or check that the workflow is published. |
| "None in this period." under a failing list | Nothing failed. | Nothing. |
| A dash in place of a figure | No run has ended yet. | Look again later. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot see runs. | Ask an owner. |
| 90 days shows fewer runs than you expect | Your plan keeps finished runs for some days only. | See "Plans and limits" (`settings/plans-and-limits`). |
| More failures than failed runs | Each failed try counts. A step that worked at the second try is there too. | Look at **Success rate** for the runs. |

## What it does not do

- It does not show sales, money or customers.
- It does not say why a step failed. Open the run for that.
- It does not download as a file.
- It does not compare one month with another.

## Questions people ask

**What is a good success rate?**
Look at how it changes. If it falls, open **Failing steps**.

**Why is a run I stopped not in the success rate?**
A cancelled run did not fail and did not finish. It counts under **Runs** only.

**"Usually done in" says two days. Is something wrong?**
Not if the workflow waits for people, such as an approval. The waiting counts.

**Can I put it on my phone?**
Only **Jobs this week** on **Today**. The full page is on the web.

## Related

- Activity (`building/activity`): the runs themselves.
- One run (`building/one-run`): what each step did.
- Alerts (`building/alerts`): be told when something fails.
- Reports (`building/reports`): lists for an auditor or a bank.
- Money (`money/money`): your sales and money.
