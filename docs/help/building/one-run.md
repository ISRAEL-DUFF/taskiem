---
id: building/one-run
title: One run
area: building
also_called: [run details, run page, what happened in my workflow, see a run, stop a run, cancel run, reverse a run, resolve a step, needs reconciliation, parked step, reveal personal data, timeline, run history, did it pay]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager]
who_can_change: [owner, admin, operator]
needs: [a workflow that has run]
on: [web]
sources: [web/src/pages/Run.tsx, web/src/lib/parked.ts, web/src/lib/timeline.ts, api/run_parked.go, web/src/pages/Runs.tsx, web/src/lib/lists.ts, web/src/lib/home.ts, web/src/canvas/RunCanvas.tsx, web/src/pages/RepairPanel.tsx, web/src/ui.tsx, api/runs.go, engine/runtime/operator.go, engine/runtime/store.go, engine/access/access.go, mobile/lib/chat/today_tab.dart]
verified: 98fa5d1ab
---

# One run

## What it is

A **workflow** is a job Taskiem does for you by itself. A **run** is one time it did the job. The page of a run shows that one time: who started it, what each step did, and where it stopped.

For example, a workflow pays the shop rent in Surulere every month. In March the landlord says he got nothing. You open the March run. The step **Work out the rent** says completed. The step **Pay the landlord** says **Needs Checking**: the bank did not say if the money went. You check your bank, then press **Say what happened**.

Here you can also stop a run that is still going.

## When to use it

- Somebody says a message, a payment or a record did not come.
- A run failed and you want to know at which step.
- A run says **Needs Checking** and waits for you.
- You started something by mistake and want to stop it.

## Words you will see

- **Run**: one time the workflow worked. **Run** beside a long code is its number.
- **Step**: one part of the job.
- **Canvas**: the steps drawn as boxes, each with how it ended.
- **Timeline**: the steps one under another, with what went in and what came out.
- **Needs Checking**: the step stopped because nobody is sure if it happened.
- **Resolve**: say what really happened, so that the run can go on.
- **Reverse**: undo what the steps did, where a step can be undone, such as a refund.
- **The service**: the other company the step used, such as your payment company.
- **What it was given** and **What it gave back**: what went into a step, and what came out.

How a run stands:

| Word | What it means |
| --- | --- |
| Running | It is working now |
| Queued | It waits for its turn |
| Waiting | It waits for something: a time, a person, an answer or a payment |
| Needs Checking | One step may or may not have happened. A person must check |
| Completed | It finished |
| Failed | It stopped at a step that went wrong |
| Cancelled | Somebody stopped it |

## Where to find it

- **Web:** Build, Activity, then press a run. You can also open it from the workflow's **Runs** tab, or from a form's answer with **Open the run**.
- **Phone:** the **Today** screen, the **Activity** tile. It opens the latest run on the web, or the latest failed one if any failed.
- **Chat:** no page for one run. Type `status` to hear what ran and what failed.

### What is on the page

| Part | What it tells you | Who sees it |
| --- | --- | --- |
| The name, with how it stands | A small **live** beside it means that the page updates by itself | Everybody who can see runs |
| **Started … by …** | When, by whom or by what, and how long it took | Everybody. A person's name shows only to those who manage members. Others see "someone in your business" |
| **Steps** | How many are done, running, waiting, stuck or stopped | Everybody |
| **Form answers** | If a form started it: the reference, when it was sent and who sent it | Everybody. Private details stay hidden |
| **Ended** | When it ended, or **Not yet** | Everybody |
| **Version** | Which version of the workflow ran | Everybody |
| **Run** | The run's code. Give it to whoever helps you | Everybody |
| **Saved things it read** | Your saved things it used, such as an address, and in which steps | Everybody |
| **Started by** and **Started runs** | The run that started this one, and the runs this one started | Everybody |
| **Resumed from** and **Resumed as** | The failed run it goes on from, and the new run that went on from it | Everybody |
| **Proposed fix** | Why it failed and what to do. See "Repair a failed run" (`building/repair-a-failed-run`) | Everybody |
| **Canvas** and **Timeline** | The steps | Everybody |
| **Keys and connections it used**, on a step in **Timeline** | Which connections and secrets the step opened, and when. Never the secret itself | An owner, an admin and an auditor |
| **Why it failed** | The step it stopped at and why. **Technical details** has the last error in technical words | Everybody |
| **Technical record: all … events** | Every small thing that happened, in order. For somebody technical | Everybody |

## Who can use it

- **Look at a run:** an owner, an admin, a builder, an operator, an approver, an auditor, a viewer and a shift manager.
- **Cancel a run, and resolve a step:** an owner, an admin and an operator.
- **Reveal personal data:** an owner. Another person can only if a role you made gives **pii.reveal**.
- **Nothing at all:** a cashier sees "You do not have access to this. An owner can give it to you, under Team."

## How to

### See what each step did

**On the web**

1. Go to **Build**, **Activity** and press the run. On a wide screen it opens beside the list. Press **See it on the canvas** for the full page.
2. Under **Canvas**, look for the box that says **Failed**, **Needs Checking** or **Waiting**.
3. Press that box, or press **Timeline**. Each step shows how it ended and how long it took.
4. Press **What it was given** or **What it gave back** to see what went in and what came out.
5. If a step failed, read the red words. **Details** has the technical words.

**On the phone**

Open **Today** and press the **Activity** tile. The run opens on the web, in the browser.

**In chat**

You cannot see the steps there. Type `status` for a short answer about what ran.

**What happens next:** nothing changes. While the run is going, the page updates by itself.

**To undo it:** there is nothing to undo.

### Stop a run

Warning: **Cancel and reverse** can give a customer's money back, if a step of the run collected it. Read the two choices before you press.

**On the web**

1. Open the run and press **Cancel run**. It shows only while the run is going.
2. Read "Cancel this run?".
3. Press **Cancel and reverse** to stop it and undo the finished steps that can be undone, the newest first.
4. Or press **Cancel without reversing** to stop it and leave what it did as it is.
5. Press **Keep it running** if you change your mind.

**On the phone**

You cannot do this in the app. The **Activity** tile opens the run on the web, and you can do it there.

**In chat**

You cannot stop one run there. `stop` with the workflow's name stops the workflow from starting again.

**What happens next:** nothing new starts. A step that was already sent to another company finishes first. The run then says **Cancelled**, and who did it is recorded. The workflow is still on: the next run starts at its usual time.

**To undo it:** you cannot. Start the workflow again if you need it. It begins from the first step.

### Settle a step nobody is sure about

A step says **Needs Checking** when Taskiem asked another company to do something, such as pay, and got no clear answer. Taskiem will not do it again by itself, because it may happen twice.

Warning: check with the other company first. If you choose to send again and it did happen, it happens twice.

**On the web**

1. Look in your payment company, your bank or the other service. Did it happen?
2. Open the run. At the top it names the step. Press **Say what happened**. On **Timeline**, **Resolve** on the step opens the same window.
3. Under **What the service shows**, choose one:
   - **It happened: record it and go on**
   - **It did not happen: send it again**
   - **It did not happen: mark the step as failed**
4. If it happened, fill in the boxes that show, such as the payment's code. They are what the next steps need. Copy them from the other company. Type money in naira.
5. If you choose to send again, tick "I checked with the service that this did not happen."
6. Under **Note (required, audited)**, write what you saw, such as "Bank app shows ₦250,000 paid at 10:42".
7. Press **Resolve**.

**On the phone**

You cannot do this in the app. The **Activity** tile opens the run on the web, and you can do it there.

**In chat**

You cannot do this in the chat.

**What happens next:** "It happened" lets the run go on to the next step. "Send it again" does the step once more. "Mark the step as failed" counts it as failed, and most runs then end as **Failed**. Your name and your note are kept in the audit log.

**To undo it:** you cannot change the answer after you press **Resolve**.

### Reveal personal data

Phone numbers and other private details show as a lock with a word, such as "🔒 phone".

**On the web**

1. Open the run and tick **Reveal personal data**.
2. If the run is still going, the page stops updating while the details show. Press **Refresh** to read it again.
3. Take the tick off when you finish.

**On the phone**

You cannot do this in the app. The **Activity** tile opens the run on the web.

**In chat**

You cannot do this in the chat.

**What happens next:** the details show for you only, until you take the tick off or leave the page. That you looked is written in the audit log. If you look at the same run again within 10 minutes, it is written once.

**To undo it:** take the tick off. The record that you looked stays.

## Every setting

### What the service shows

- **What it does:** tells the run what really happened to the step.
- **Choices:** **It happened: record it and go on**; **It did not happen: send it again**; **It did not happen: mark the step as failed**.
- **Starts as:** **It happened: record it and go on**. Change it if that is not true.
- **When you change it:** nothing happens until you press **Resolve**.
- **Who can change it:** an owner, an admin and an operator.
- **Where:** web, the run, **Say what happened**.

### The boxes the next steps need

- **What it does:** gives the next steps what this step would have given back, such as the payment's code.
- **Choices:** one box for each thing a later step reads. Money is typed in naira. **Advanced** has **Output to record (JSON)**, for somebody technical.
- **Starts as:** empty. If a later step cannot do without one, the window names that step.
- **When you change it:** it is recorded when you press **Resolve**.
- **Who can change it:** an owner, an admin and an operator.
- **Where:** web, **Say what happened**, only with "It happened". No box shows if no later step needs anything.

### Note (required, audited)

- **What it does:** keeps what you saw when you checked.
- **Choices:** any words. You can say it with your voice where voice is on.
- **Starts as:** empty. **Resolve** cannot be pressed until you write something.
- **When you change it:** it is kept in the audit log for good.
- **Who can change it:** an owner, an admin and an operator.
- **Where:** web, **Resolve**.

## Messages it sends

Opening a run sends nothing. Three buttons here can cause messages or move money:

- **Cancel and reverse** can start a refund, and your payment company may tell the customer.
- "Send it again" repeats the step: a payment is paid, a message is sent.
- After **Resolve**, the run goes on, and its next steps send what they always send.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot see runs. | Ask an owner. |
| "Taskiem does not know whether … happened, so it has not tried it again." | The other company gave no clear answer. | Check with them. Then press **Say what happened**. |
| There is no **Say what happened** button | Your role cannot answer. The page says "An owner, an admin or an operator can do this." | Ask one of them. |
| There is no **Cancel run** button | The run has ended, or your role cannot cancel. | If it has ended, there is nothing to stop. |
| "Cancelling is waiting for you to say what happened to the step below." | You asked to reverse, and one step needs checking. | Press **Say what happened**. The reversal then goes on. |
| "Not updating while personal data is shown." | You ticked **Reveal personal data** on a run that is going. | Press **Refresh**, or take the tick off. |
| The run is not in the list any more | Your plan keeps finished runs for some days only. | See "Plans and limits" (`settings/plans-and-limits`). |

## What it does not do

- It does not change the workflow. Open the workflow for that.
- It does not run a finished run again. To go on from a failed step, see "Repair a failed run" (`building/repair-a-failed-run`).
- It does not check your bank for you. Where the other company can be asked, its answer shows under **What the service says**, but a person decides.
- **Cancel run** does not turn the workflow off.
- It cannot take back a message that was sent.

## Questions people ask

**Did the customer get the message?**
The step says whether the service took it. Whether the customer read it is not on this page.

**It says Waiting since yesterday. Is it broken?**
Mostly not. Open **Timeline**: beside the step it says what it waits for, such as an approval or a time.

**Will stopping one run stop the others?**
No. Only that one stops.

**If I mark the step as failed, will the money come back?**
No. "Mark the step as failed" is for when the money never left.

**Why does it say "tried 2 times"?**
The step did not work the first time, and Taskiem tried again by itself.

**Can I delete a run?**
No. It goes by itself when its time is over.

## Related

- Activity (`building/activity`): the list of all runs.
- Repair a failed run (`building/repair-a-failed-run`): the fix Taskiem suggests.
- Approvals (`building/approvals`): when a run waits for a yes.
- Audit log (`team/audit-log`): who cancelled, resolved or looked.
- Payment and books steps (`building/payment-and-books-steps`): what each payment step does.
