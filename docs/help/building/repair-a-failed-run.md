---
id: building/repair-a-failed-run
title: Repair a failed run
area: building
also_called: [proposed fix, AI repair, self repair, fix my workflow, my workflow failed, run failed, retry from the failed step, resume a run, try again, accept a fix, reconnect and retry, withheld, superseded]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager]
who_can_change: [owner, admin, operator]
needs: [a run that failed]
on: [web]
sources: [web/src/pages/RepairPanel.tsx, web/src/pages/Run.tsx, web/src/lib/repairchanges.ts, web/src/pages/Alerts.tsx, api/repair.go, engine/ai/repair/repair.go, engine/ai/repair/classify.go, engine/runtime/fork.go, engine/access/access.go, docs/ai.md]
verified: 593a35549
---

# Repair a failed run

## What it is

A **workflow** is a job Taskiem does for you by itself. A **run** is one time it did the job. When a run fails, Taskiem looks at why. On the run's page it shows a box called **Proposed fix**, with the reason and what you can do.

For example, a dispatch business in Port Harcourt has a workflow that writes a delivery line for each request. One request comes with no area, and the run fails. A few seconds later the run's page says: "Some requests have no area. The step now writes 'the shop' when the area is empty." The owner presses **Accept: publish and resume**. The workflow is mended, and the same request goes on from the step that failed.

There are three kinds of answer:

1. **Try again.** The other company was down, or a connection was refused. Nothing is wrong with the workflow.
2. **Change the workflow.** The AI wrote a change and tested it. You say yes or no.
3. **Check it yourself.** Nobody knows if a payment or a message went. Only a person can say.

The AI never changes a live workflow by itself. A person must accept.

## When to use it

- A run says **Failed** and you want it to finish.
- You do not know why a step failed.
- A connection was refused, you connected it again, and the work still has to be done.

## Words you will see

- **Proposed fix**: the box with the reason and the answer.
- **Resume**: go on from the step that failed, in a new run. The steps that finished are not done again.
- **How it was checked**: the tests that the change passed. One is a practice of the changed workflow with the same details. It sends nothing and pays nobody.
- **Dismiss**: close the box. Nothing else changes.

The reason beside **Proposed fix**:

| Word | What it means | What it offers |
| --- | --- | --- |
| The service was not answering | The other company was down or too slow | **Retry from the failed step** |
| Key or sign-in problem | The other company refused your connection, or it is missing | A link to **Connections**, then **Retry from the failed step** |
| Unexpected data | Something was missing or written in another way | A change to the workflow |
| The service answers differently now | The other company now answers in another way | A change to the workflow |
| How the workflow is built | The workflow was built wrong for this case | A change to the workflow |
| Not known if it happened | A payment or a message may or may not have gone | You check, then press **Say what happened** |

How the fix stands:

| Word | What it means |
| --- | --- |
| Looking into it | Taskiem is still looking |
| Fix ready | A change is ready for your yes |
| Needs you | You have something to do. The workflow is not changed |
| No fix found | The AI's change did not pass its tests, so it is not offered |
| Waiting for approval | A second person must approve the new version |
| Not running yet | The new version is published but does not run yet in that environment. After somebody promotes it, press **Resume now** |
| Could not look | Taskiem could not finish looking. Mend the workflow by hand |
| Went on | A new run went on from the failed step |
| No longer fits | Somebody changed the workflow since, so the fix no longer fits |

## Where to find it

- **Web:** Build, Activity, then press the failed run. **Proposed fix** is above **Steps**.
- **Phone:** the **Activity** tile on **Today** opens the latest failed run on the web, and the box is there.
- **Chat:** no. `what failed` only says what failed.

## Who can use it

- **See the box:** everybody who can see runs: an owner, an admin, a builder, an operator, an approver, an auditor, a viewer and a shift manager.
- **Accept a change to the workflow:** an owner and an admin.
- **Retry, and Dismiss:** an owner, an admin and an operator.
- **Not at all:** a cashier.

AI repair may not be on yet for every business. It needs a plan with AI. Changes written by the AI use your month's AI. "Try again" answers do not.

## How to

### Accept a change to the workflow

Warning: accepting makes the new version live for every run from now on, and the failed job goes on. Its next steps really send and pay.

**On the web**

1. Open the failed run and read the words under **Proposed fix**.
2. Under **Change to the workflow**, read each step that changes: what each setting was, and what it will be. **Technical details** has the same in code, for the person who built it.
3. Under **How it was checked**, look for **Passed**.
4. Read the line "Going on from the failed step". If it says "not possible", accepting only mends the workflow and this job does not go on.
5. If somebody published a newer version since, a notice says that the fix will be put together with it. What goes live is the two together.
6. Press **Accept: publish and resume**, then say yes to the question.

**On the phone**

You cannot do this in the app. The **Activity** tile on **Today** opens the run on the web, and you can do it there.

**In chat**

You cannot do this in the chat.

**What happens next:** the change is published as a new version. The box says **Went on**, with a link to **a new run**. The old run stays **Failed**. If your business wants a second person for publishing, the box says that the version waits, and the run goes on after they approve. If you use more than one environment, promote the version, then press **Resume now**. Other runs that failed before do not go on by themselves. If the job had an approval, it is asked again.

**To undo it:** open the workflow, choose the older version at the top and press **Publish**. What the new run already sent or paid stays.

### Try again from the failed step

Use this when nothing is wrong with the workflow.

**On the web**

1. Open the failed run.
2. If the box says **Key or sign-in problem**, press **Connections** and connect the service again. An owner or an admin does this.
3. Come back and press **Retry from the failed step**. It starts at once, with no question.

**On the phone**

You cannot do this in the app. The **Activity** tile on **Today** opens the run on the web.

**In chat**

You cannot do this in the chat. `connect` and the service's name connects a service again.

**What happens next:** a new run starts from that step. The steps that finished are not done again, so nobody is paid or messaged twice. The box says "Resumed as a new run". If the trouble is still there, the new run fails too.

**To undo it:** open the new run and press **Cancel run** while it is going.

### Say no to a fix

**On the web**

1. Open the failed run.
2. Press **Dismiss**.

**On the phone**

You cannot do this in the app. Open the run on the web.

**In chat**

You cannot do this in the chat.

**What happens next:** the box goes away for everybody. The run stays failed and the workflow is not changed.

**To undo it:** you cannot bring the box back. You can still change the workflow by hand, or with **Change it with AI**, and start it again.

## Every setting

### AI repair of failed runs

- **What it does:** says if Taskiem looks for a fix when a run fails.
- **Choices:** on or off.
- **Starts as:** on, where AI is on.
- **When you change it:** new failures are not looked at. Boxes that are there stay.
- **Who can change it:** an owner or an admin.
- **Where:** no screen has it, on the web, the phone or the chat. Somebody technical can turn it off through the API. If you do not know what this is, you do not need it.

## Messages it sends

Taskiem sends nothing by itself when a fix is ready. If you want a message, add an alert for "A fix is proposed for a failed run (AI repair)". See "Alerts" (`building/alerts`).

The tests of a fix send nothing and pay nobody. After you accept or retry, the new run sends and pays what its next steps say.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "An earlier run of this workflow failed in the same way." | Taskiem looks at the same trouble once. The answer is on that run. | Press **Open that run**. Accepting there goes on with that run only. Start this one again after. |
| No **Proposed fix** on a failed run | AI is not on, or this month's AI is used up. | Mend the workflow by hand. |
| "The AI found no fix that passed its checks, so it offers none. Change the workflow yourself." | Its change did not pass the tests. | Open the workflow and change the step yourself, or try **Change it with AI**. |
| "The workflow has changed since, in the same place, so this fix no longer fits. Change the workflow yourself." | Somebody changed the same step since. | Check if their change already mends it. Start the workflow again. |
| There is **Dismiss** but no **Accept: publish and resume** | You are an operator, or there is no change to accept. The box says "An owner or an admin accepts it." | Ask one of them. |
| "not possible, because something already sent would change" | The change touches a step that already sent or paid. | Accept to mend the workflow. Finish this one job by hand. |
| The new run failed too | The trouble is still there. | Read the new run's box. |
| The box says **Not known if it happened** | Nobody knows if it happened. | Check with the other company, then press **Say what happened**. See "One run" (`building/one-run`). |

## What it does not do

- It does not mend anything without a person's yes.
- It does not decide if a payment went. A person checks.
- It does not go on with all the old failed runs. It goes on with the one you accept on.
- It does not take a person's place in an approval. A payment that needed a yes still needs it.
- It cannot mend trouble at the other company.

## Questions people ask

**Will my customer get the same message two times if I retry?**
No. A step that finished is not done again. If nobody is sure that it finished, Taskiem does not offer a retry. It asks you to check.

**Can the AI see my customers' phone numbers?**
No. Private details are hidden before the failed run goes to the AI.

**Who will the change say made it?**
The version says that Taskiem's AI wrote it. The audit log has the name of the person who accepted.

**Do I have to pay for it?**
It uses the AI that your plan gives you for the month. See "Plans and limits" (`settings/plans-and-limits`).

**Can I use it on a workflow that never ran?**
No. It needs a run that failed. To change a workflow, use **Change it with AI**.

## Related

- One run (`building/one-run`): see each step, stop a run, settle a step.
- Activity (`building/activity`): find what failed.
- Build with AI (`building/build-with-ai`): change a workflow by saying what you want.
- Alerts (`building/alerts`): be told when a run fails.
- Connections (`building/connections`): connect a service again.
