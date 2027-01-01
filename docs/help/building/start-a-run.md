---
id: building/start-a-run
title: Start a run
area: building
also_called: [run a workflow, run now, run it now, Start run, Test workflow, try a workflow, test with sample data, dry run, start by hand, trigger manually, run in chat, "input does not match the workflow's inputs schema"]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder, operator]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Editor.tsx, web/src/forms/SchemaForm.tsx, web/src/builder/StepWindow.tsx, web/src/lib/plaincanvas.ts, mobile/lib/chat/scan_start.dart, mobile/lib/app/shortcuts.dart, mobile/lib/chat/made_tools.dart, api/runs.go, api/start_roles.go, api/scan_offers.go, api/chat_actions.go, api/server.go, engine/access/access.go, engine/runtime/limits.go, engine/runtime/unpaid.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Start a run

## What it is

A **workflow** is a job Taskiem does by itself. A **run** is one time it did the job. Most workflows start by themselves, at a time or when something happens. This page is about starting one yourself, now, and about testing one first.

There are two buttons, and they are very different:

- **Test workflow** pretends. It uses made-up data. Nothing is sent, nothing is paid, nothing is kept.
- **Start run** is real. Messages go out and payments are asked for.

For example, Ngozi has a workflow called "Fuel note". Her driver buys diesel, and she wants it written down each time. She presses **Start run**, types "Generator" and "20" litres, and presses **Start**. The workflow records it and tells her partner.

## When to use it

- The job has no fixed time. You do it when it is needed.
- A workflow runs every Friday, but this week you want it today.
- You have just built or changed a workflow, and you want to see what it does before anybody gets a message.
- A run failed and you want to do the job again from the start.

## Words you will see

- **Test workflow**: try the draft with sample data. Nothing leaves Taskiem.
- **Start run**, or **Start a run**: do the real job once, now.
- **Sample data**: made-up answers, such as a customer called "A customer".
- **Published**: switched on. Only a published workflow can be started. A draft can only be tested.
- **Input**, or **inputs**: what the workflow asks you before it starts.
- **prod** and **dev**: the real place and the practice place. You see them in chat, and on the web only with the technical parts on. **prod** is the real one.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Workflows**, and press the workflow. **Test workflow** and **Start run** are at the top. The **Runs** tab has **Start a run** too.
- **Phone:** in the app, tap **Chats**, then **Taskiem**, and type `run` and the name. You can also hold the Taskiem icon on your phone's home screen and tap **Scan a code**.
- **Chat:** type `run` and the workflow's name, or `run` with part of the name.

## Who can use it

- **Start run:** an owner, an admin, a builder and an operator.
- **Test workflow:** an owner, an admin and a builder.
- **See the runs:** also an approver, an auditor and a viewer.

A workflow can be kept to some roles only, under **Who can start it** on its **Settings** tab. Then even an operator may be refused: "Only owners can start “Pay riders”."

A person who may not start runs does not see **Start run**. In chat they read "You cannot start runs in Ada's Kitchen. An owner can give it to you, under Team."

A cashier or a shift manager cannot start a workflow this way. If the workflow was made into a tool, they can start it from the tool's button in the chat, when the tool is open to their role.

Chat on WhatsApp and Telegram may not be on yet for every business. The chat in the app and on the web works the same.

## How to

### Test a workflow without sending anything

**On the web**

1. Open the workflow. It can be a draft, and you need not save it first.
2. Press **Test workflow**.
3. Read the green or red line. "Tested with sample data" means every step it reached worked. "The test stopped" means a step has a problem.
4. Press a step to see what came in and what came out, with the sample values.
5. Press **Clear** to take the results off the steps.

**On the phone**

There is no test in the app. Open Taskiem in your phone's browser.

**In chat**

There is no test in chat.

**What happens next:** nothing. A test makes no run, so you will not find it under **Activity**. Approvals in a test count as approved. Services such as Paystack are not called: the step gets a sample answer. So a good test does not prove that a phone number, a password or an account is right.

**To undo it:** there is nothing to undo.

### Start a run now

This is the real thing. If the steps text customers, they are texted now.

**On the web**

1. Open the workflow and press **Start run**. If the button is not there, the workflow is not published, orders start it by themselves, or your role cannot start it. If it is grey, the workflow is stopped.
2. Fill in what it asks. The ones with a star must be filled. If it asks nothing, you see "… needs nothing from you to start."
3. Read the line that says this is a real run, not a test. Then press **Start**.

**On the phone**

1. Tap **Chats**, then **Taskiem**.
2. Type `run` and the name, such as `run fuel note`. Answer the questions and tap **Yes, run it**.

**In chat**

1. Type `run` and the name, such as `run fuel note`. Part of the name is enough. If more than one fits, Taskiem asks "Which one?"
2. Taskiem asks for each thing that must be filled, one at a time. It does not ask for the ones you may leave out. It names them at the end, with a link to fill them in on the web instead.
3. Read what it shows. It repeats your answers and asks you to say yes.
4. Press **Yes, run it**, or reply `yes`. Reply `cancel` to stop.

**What happens next:** on the web, the run opens so you can watch each step. In chat you read "Started Fuel note. I will tell you when it finishes."

**To undo it:** you cannot take back what it has sent or paid. If it is still going, or waiting for an approval, open the run on the web and press **Cancel run**.

### Start one by scanning a code

For a workflow that takes a barcode or a QR code, such as "Record this item as damaged".

**On the web**

You cannot scan to start on the web. Press **Start run** and type the code.

**On the phone**

1. Hold your finger on the Taskiem icon on your phone's home screen. Tap **Scan a code**.
2. Point the camera at the code. **What this code starts** opens.
3. Under **Workflows**, tap the one you want. It must say "Starts with the code; nothing more to fill in".
4. Taskiem asks "Start …?" and "It runs as you." Tap **Start**.

If it says "Asks more than the code: start it on the web", it cannot be started here. One under **Your tools** opens with the code filled in.

**In chat**

You cannot scan in chat. Type `run` and the name.

**What happens next:** you see "… started." Tap **Scan another** for the next one.

**To undo it:** a run that has ended cannot be taken back.

## Every setting

### Fill in what it asks for

- **What it does:** gives the workflow what it needs this one time, such as an amount or a name.
- **Choices:** whatever the person who built it chose: words, a number, a date, a yes or no, one from a list.
- **Starts as:** empty.
- **When you change it:** it counts for this run only.
- **Who can change it:** the person who starts it.
- **Where:** web, in the **Start a run** window; in chat, as questions.

### Environment

- **What it does:** says where to run it: the real place, **prod**, or a practice place, such as **dev**. Each place has its own connections and settings, and its own version of the workflow. **dev** is not a test: a run there does what its steps say.
- **Choices:** the environments your business has.
- **Starts as:** **prod**.
- **When you change it:** it counts for this run only.
- **Who can change it:** the person who starts it.
- **Where:** web, in the **Start a run** window, only with the technical parts on.

### Advanced: enter JSON

- **What it does:** lets a technical person type all the answers as code, in the box **Input (JSON)**. If you do not know what this is, you do not need it.
- **Choices:** ticked or not.
- **Starts as:** not ticked. If the workflow asks nothing, the box shows by itself.
- **When you change it:** it counts for this run only.
- **Who can change it:** the person who starts it.
- **Where:** web, in the **Start a run** window, only with the technical parts on. An owner or an admin turns them on in **Settings**, **Secrets & settings**, **Show the technical parts**.

### How many runs your plan allows

- **What it does:** keeps too much from starting at once. A run that finds no place waits its turn and starts by itself. **Activity** shows it as "queued".
- **Choices:** 5 at once on Starter Trader, 25 on Growing Business, no limit on Enterprise and Regulated. Behind them 1,000, 5,000 or 100,000 may wait. No plan limits the runs in a day or a month, unless one was set for your business.
- **Starts as:** what your plan gives.
- **When you change it:** a bigger plan lets more go at once.
- **Who can change it:** an owner, by changing the plan.
- **Where:** web, under **Settings**, **Billing**. Only runs that are doing something count. One that waits for an approval does not.

## Messages it sends

**Test workflow** sends nothing to anybody.

**Start run** sends what the steps say, to the real people. If you started it in chat, Taskiem also tells you there when it ends.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Add a step first: then test it with sample data." | The workflow is empty. | Press **Add a step**. |
| "Add a step to … first: a path can't be empty. Or delete what you don't need." | A choice in the workflow has a way with no step in it. | Add a step there, or remove that way. |
| "The test stopped · a step stopped. Open it to see why. Nothing was sent." | One step could not work with the sample. | Press the step with the red mark and read the reason. |
| "… then it waits. Nothing was sent." | The workflow waits for something, such as a form, in the middle. | This is not a fault. |
| "Fill in Amount and Name first.", with the names on your form | Something with a star is empty. | Fill it in and press **Start** again. |
| "Only owners can start …", or other roles | The workflow is kept to that role. | Ask somebody who has it, or ask an owner. |
| **Start run** is grey, or "This workflow is stopped: it starts nothing until it is published again." | It was stopped in chat. | An owner or an admin presses **Publish**. |
| "No workflow deployed in prod matches …" in chat | It is a draft, it was stopped, or the name is wrong. | Check the name on **Workflows**, and that it is **Running**. |
| "That does not fit: that is not a number." in chat | It wants a number. | Type digits only, such as 20. |
| "… needs inputs that cannot be entered here yet. Start it in Taskiem." in chat | It asks for something the chat cannot take. | Start it on the web. |
| "You have started several runs just now. Wait a minute, then try again." in chat | Too many starts in a short time. | Wait a minute. |
| "today's run quota (…) is used up; new runs start again tomorrow (UTC) or when the plan's quota is raised" | A daily limit was set for your business. The day ends at 01:00, Lagos time. | Wait, or ask an owner. |
| A number, then "runs are already queued, the most this plan allows; retry once they have started" | Too many are waiting. | Wait until some have started. |
| "Your Taskiem plan is unpaid, so your reports and automations are paused." | The plan's invoice is not paid. | An owner pays it under **Settings**, **Billing**. |
| "Nothing takes this code yet" on the phone | No workflow or tool of yours starts with that kind of code. | Press **Start run** on the web, or ask who builds your workflows. |

## What it does not do

- A draft cannot be started, only tested.
- A test does not check that a password, an account or a phone number is right.
- The app has no list of workflows with a start button. Use the chat, or scan.
- Starting a run by hand does not change the next time a schedule starts it.
- Taskiem says that it is real before you press **Start**, but it does not ask "are you sure?" after.

## Questions people ask

**Will my customers get a message if I press Test workflow?**
No. Nothing is sent.

**I pressed Start and nobody asked me to confirm. Is it sent?**
Yes, the run started. Open it to see which steps are done.

**Can I run a Friday workflow on Wednesday?**
Yes. Press **Start run**. It will still run on Friday.

**Can my cashier start it?**
Not with **Start run**. Make it a tool for the chat that cashiers may use, or give the person the Operator role.

**Can I start the same one twice?**
Yes. Each start is a new run, and does everything again.

**What is an order workflow doing with a Start run button?**
It has none: real orders start it by themselves. The button shows only when the technical parts are on. Do not use it there, because it makes an order that does not exist.

## Related

- Workflows (`building/workflows`): what this whole part of Taskiem is for.
- One run (`building/one-run`): reading what a run did, and stopping it.
- Activity (`building/activity`): all runs in one list.
- What starts a workflow (`building/what-starts-a-workflow`): the starts that need nobody.
- Publish a workflow (`building/publish-a-workflow`): a workflow must be published before it can be started.
- Workflow settings (`building/workflow-settings`): **Who can start it** and **Use it from chat**.
- Environments (`building/environments`): **prod**, **dev** and why some businesses have both.
- Your own tools (`chat/your-own-tools`): workflows your staff start from a button in the chat.
- Scan a code (`chat/scan-a-code`): the camera, and codes it can read.
- Plans and limits (`settings/plans-and-limits`): the numbers for each plan.
