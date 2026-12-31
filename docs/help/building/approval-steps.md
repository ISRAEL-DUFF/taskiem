---
id: building/approval-steps
title: An approval in a workflow
area: building
also_called: [Ask for approval, approval step, ask the boss first, approve before paying, who decides, two people must approve, Approvals needed, Time to decide, If nobody decides in time, Count it as rejected, escalate, What the approver sees, rejected but it still paid, If the answer is no, Stop here, Carry on to the next step, a new role for approvers]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/canvas/StepPanel.tsx, web/src/canvas/PlainPickers.tsx, web/src/forms/RolePicker.tsx, web/src/builder/catalog.ts, web/src/builder/StepWindow.tsx, web/src/lib/graph.ts, web/src/lib/plaincanvas.ts, web/src/pages/Readiness.tsx, api/readiness.go, api/approvals.go, engine/decide/decide.go, engine/runtime/approvals.go, engine/access/access.go]
verified: 98fa5d1ab
---

# An approval in a workflow

## What it is

A **workflow** is a job Taskiem does by itself. **Ask for approval** is a step that makes it stop and ask a person first. The person presses **Approve** or **Reject**, and the workflow goes on.

For example, Ada's workflow pays suppliers. Before the payment she puts **Ask for approval**, for the Approver role. Kemi gets a message with the amount and the supplier's name, and she decides.

What happens on a "no" is your choice, under **If the answer is no**. A new approval step starts at **Stop here: nothing after it runs**. **A step made before this choice existed carries on after a "no"**, unless the next step has a rule. Open your old ones and look.

## When to use it

- Before money leaves.
- Before a message goes to many customers.
- When a discount or a refund needs the boss's word.
- When two people must agree.

## Words you will see

- **Run**: one time the workflow does its job. Each run asks again.
- **Role**: what a person is in the business, such as Owner or Approver.
- **Approver**: the role for a person who says yes or no.
- **The decision (approved or rejected)**: the answer, which later steps can look at.
- **Subject**: what the approver is shown.
- **The technical parts**: extra settings for people who write formulas.

## Where to find it

- **Web:** open **Build**, **Workflows**, and press the workflow. Press **Add a step**, then **People**, then **Ask for approval**.
- **Phone:** the phone app cannot add the step. Open Taskiem in your phone's browser. Answering an approval is in the app: see Approvals.
- **Chat:** no. When you describe a job with `build`, say who must approve, and Taskiem adds the step.

## Who can use it

An **Owner**, an **Admin** and a **Builder** can add and change the step. An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can only look at it. A **Cashier** or a **Shift manager** cannot open the page.

Who answers is another matter. It is the people with the role you choose, and the owners. **A person who wrote or published the workflow, or who started the run, cannot approve it.** If nobody else in the business can, that person may, and Taskiem records it.

## How to

### Ask before a step, and stop when the answer is no

**On the web**

1. Press the **+** on the line before the step that needs a yes, such as the payment.
2. Choose **People**, then **Ask for approval**.
3. Under **Who decides**, choose the role.
4. Under **What the approver sees**, choose the facts the person needs, such as the amount and who it is for. Do not skip this. With nothing there, the approver sees only the name of the workflow and the step.
5. Look at **If the answer is no**. It must say **Stop here: nothing after it runs**.
6. Press **Done** and **Save draft**.

If the answer is no, the steps after it are skipped. Steps that do not come after the approval still run.

Before you publish, test it for real with something that costs nothing. Put a message to yourself where the payment will be, publish, start it, and press **Reject**. **Test workflow** cannot show this, because in a test every approval counts as a yes.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

Say it in the job you describe, such as `build pay a supplier from a form after the approver says yes`. Check the draft on the web before it is published.

**What happens next:** each run stops at the step and asks. The people are told on the web, by phone notification, and in the chat apps they linked. After a yes, the run goes on.

**To undo it:** delete the step. Then remove any rule that looks at its answer, because that fact is gone. Runs already waiting go on waiting for an answer.

### Do something else when the answer is no

Use this to tell the person who asked.

**On the web**

1. Open the approval step. Under **If the answer is no**, choose **Carry on to the next step**.
2. After it, add an **If**.
3. In the If, press **Add a rule**. Choose "From “Ask for approval”: the decision (approved or rejected)", then **is**, and type `approved`. Small letters, exactly so.
4. Put the payment in the Yes path and the message in the No path. Leave no payment outside the If.
5. Press **Done** and **Save draft**.

**On the phone**

The phone app does not have this. It works in your phone's browser.

**In chat**

Say both ways in the job you describe, then check the draft on the web.

**What happens next:** new runs of the next published version go the Yes way or the No way.

**To undo it:** open the approval step and choose **Stop here: nothing after it runs** again.

### Make a new role for approvers

Use this when neither Owner nor Approver fits, such as "Head of kitchen".

**On the web**

1. In the step, under **Who decides**, choose **A new role…**.
2. Type its name in plain words.
3. Press **Done** and save. Before the workflow can work well, somebody must have the role. An owner gives it, under **Before it can run** or on **Members & keys**.

**On the phone**

The phone app does not have this. It works in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** until somebody has the role, the owners are asked.

**To undo it:** press **Choose an existing role**.

## Every setting

### If the answer is no

- **What it does:** says what a "no" does to the steps after this one.
- **Choices:** **Stop here: nothing after it runs**, or **Carry on to the next step**. A step made before this choice shows **Carries on, unless a step has a rule**.
- **Starts as:** **Stop here: nothing after it runs**, in a step you add yourself. Check it when the AI or a ready-made workflow added the step.
- **When you change it:** new runs of the next published version use it. Inside a For each, a "no" stops only that one item.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

### Who decides

- **What it does:** says who is asked.
- **Choices:** **Anyone who approves**, **Owner (the business's owners)**, **Approver**, other roles your business uses, or **A new role…**. The number beside a role is how many people have it.
- **Starts as:** Approver.
- **When you change it:** new runs of the next published version ask the new role. An owner can always answer too.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

### Approvals needed

- **What it does:** says how many different people must say yes.
- **Choices:** 1 or more.
- **Starts as:** 1.
- **When you change it:** with 2, the run waits for two people. One "no" is enough to reject. Do not ask for more people than have the role, with the owners, or nobody can finish it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

### Time to decide

- **What it does:** says how long the request waits.
- **Choices:** **No limit**, 15 minutes, 30 minutes, 1 hour, 2 hours, 6 hours, 12 hours, 1 day, 2 days, 3 days or 1 week.
- **Starts as:** 1 day.
- **When you change it:** requests already waiting keep their time. With **No limit** a request waits until somebody answers.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

### If nobody decides in time

- **What it does:** says what happens when the time is up.
- **Choices:** the table below.
- **Starts as:** **Count it as rejected**.
- **When you change it:** new runs of the next published version use it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

| Choice | What happens |
| --- | --- |
| **Count it as rejected** | The same as if somebody pressed **Reject**. **If the answer is no** says what comes next. |
| **Stop the workflow** | The run ends there as failed. Nothing after it happens. |
| **Ask someone else** | Taskiem asks the role you choose under **Ask**, one time, with the same length of time. It starts as Owner. If they do not answer either, it counts as rejected. |

### What the approver sees

- **What it does:** shows the facts on the request, so that the person can decide.
- **Choices:** any fact from before the step. Choose it in the empty list to add it. **Remove** takes it away.
- **Starts as:** nothing.
- **When you change it:** new requests show the new facts. If a customer's phone number or bank account is among them, everyone who is asked sees it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

### With the technical parts on

If you do not know what a formula is, you do not need this part. **Time to decide** becomes a box called **Timeout**, where you type a time such as `90m`. **If nobody decides in time** becomes **On timeout**, where you type `reject`, `fail` or `escalate:` and a role's name. What the approver sees becomes a box of code. 

The step can also use an approval policy, which chooses the people by the amount. There is no box for it. Press **Edit this step as JSON**, take out `role`, `timeout` and `on_timeout`, and write the policy's name and what it reads:

`"config": {"policy": "big_payments", "subject": {"amount_naira": "=trigger.body.amount"}}`

After that, the window says that who is asked comes from the approval policy, and names it. **Who decides** is not shown.

- **What it does:** gives a technical person the same settings as text.
- **Choices:** the words above.
- **Starts as:** `24h` and `reject`.
- **When you change it:** the next published version uses it.
- **Who can change it:** an owner, an admin and a builder, while the technical parts are on.
- **Where:** web, in the step's window.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| A request to approve | The people who can answer | A run reaches the step | Each person can turn off phone notifications for approvals |
| The same, to the next role | The role under **Ask** | The time is up and you chose **Ask someone else** | By choosing another answer |

The customer or supplier is told nothing. If they should know, add a message as a step.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| It was rejected, and the next step still happened | The step carries on after a no, and the next step has no rule. | Open the approval step. Under **If the answer is no**, choose **Stop here: nothing after it runs**, and publish again. |
| "“…” goes ahead even if the answer to “…” is no." | You are about to publish a step that pays, sends or deletes after a "no". | Open the approval step and choose **Stop here**. Then publish. |
| It was approved, and the next step was skipped | The word in the rule is not exactly `approved`. | Open the rule and type it again in small letters. |
| "Nobody has the role … yet, so owners will be asked; give it to someone if they should decide." | The role is empty. | An owner gives it to somebody, or choose another role. |
| "you asked for this, or made the steps it runs, so someone else must decide it" | You wrote, published or started it. | Another person with the role, or another owner, answers. |
| The approver sees no amount | Nothing is chosen under **What the approver sees**. | Add the facts and publish again. |
| A run waits for days | It has **No limit**, or not enough people have the role. | Answer it under **Approvals**, or stop the run under **Activity**. |
| No list of facts to show | There is no step or start before it with facts. | Test the workflow once, then look again. |

## What it does not do

- It does not stop steps that do not come after it.
- It does not choose the person by the amount. An approval policy does.
- It does not let the approver change the amount. They can only say yes or no.
- It is not the approval on paying a person from the wallet, which Taskiem has already.

## Questions people ask

**I put an approval before my payment. Am I safe now?**
Yes, if **If the answer is no** says **Stop here: nothing after it runs** and the payment comes after the approval. An older step may still carry on. Before you publish, Taskiem names a payment that would go ahead after a "no".

**Can two people approve?**
Yes. Set **Approvals needed** to 2.

**Can I approve my own workflow?**
Not if somebody else can. If you are the only one who could, yes.

**Can I ask one named person?**
Not here. Make a role and give it to that one person. The owners can still answer.

**What if my approver travels?**
They can hand over their approvals for some days. You can also choose **Ask someone else** here.

## Related

- Approvals (`building/approvals`): how to answer a request.
- Hand over your approvals (`building/hand-over-approvals`): when the approver is away.
- Approval policies (`building/approval-policies`): different people for different amounts.
- Roles for building (`building/roles-for-building`): who has which role.
- A step's window (`building/step-window`): rules and tests.
- Every kind of step (`building/steps`): the If step and the others.
- What staff may pay (`paying/what-staff-may-pay`): approvals on payments you make by hand.
