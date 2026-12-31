---
id: building/step-window
title: A step's window
area: building
also_called: [step settings, edit a step, What came in, What came out, Test this step, test with sample data, Keep this result, Run only when, Add a rule, condition, Add a field, slash, use a value from an earlier step, put the customer's name in the message, retry, Step timeout, Not connected yet, Connect another, "This step has a rule set up by hand", "Set up by hand"]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/builder/StepWindow.tsx, web/src/builder/ContainerSettings.tsx, web/src/builder/sources.ts, web/src/canvas/StepPanel.tsx, web/src/canvas/PlainPickers.tsx, web/src/forms/SchemaForm.tsx, web/src/forms/FieldText.tsx, web/src/forms/ConnectionPicker.tsx, web/src/forms/RecipientField.tsx, web/src/lib/plaincanvas.ts, web/src/lib/savedSources.ts, web/src/pages/Editor.tsx, web/src/pages/Connections.tsx, api/workflows.go, engine/ai/builder/dryrun.go, engine/decide/decide.go, engine/runtime/worker.go, engine/access/access.go, schemas/wd-v1.schema.json, connectors/notify/manifest.yaml]
verified: 593a35549
---

# A step's window

## What it is

A **workflow** is a job Taskiem does by itself, one step after another. Each step has a window where you say exactly what it should do. You open it by pressing the step.

The window has three parts:

- **What came in**, on the left: the facts this step can use, such as who paid and how much.
- The settings, in the middle: what the step should do.
- **What came out**, on the right: what the step gave when you tested it.

For example, Ada's step says "Tell the owner or the team". In the middle she typed "Money came in: ₦" and put the amount after it. She pressed **Test this step**, and the right side said "It ran". No message was sent.

## When to use it

- You want to change the words of a message a workflow sends.
- You want the customer's name or the amount inside a message.
- You want a step to happen only sometimes.
- You want to see what a step will do before it is live.
- You want a step to use another of your accounts.

## Words you will see

- **Run**: one time the workflow does its job.
- **Field**: one fact, such as **Amount (₦)** or a customer's phone number.
- **What started it**: the facts that came with the thing that set the workflow off.
- **This item**: inside a **For each** step, the one thing on the list it is working on now. Its parts, such as a phone number in a row, are offered too.
- **Saved**: facts from your business's Saved page, such as a price list.
- **Run only when**: a rule. The step happens only if the rule is true.
- **Connection**: your account with a service, such as your Paystack account.
- **Sample data**: made-up values, used for a test.
- **The technical parts**: extra boxes for people who write formulas. Most people leave them off.

## Where to find it

- **Web:** open **Build**, **Workflows**, and press the workflow. On the **Build** tab, press a step.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser and tap a step in the list. There the settings come first, then **What came in**, then **What came out**.
- **Chat:** no. In chat you can only describe the whole job.

Some settings show only when the technical parts are on. An owner or an admin turns them on in **Settings**, **Secrets & settings**, **Advanced**, **Show the technical parts**. It then changes for everybody in the business. If you do not know what a formula is, leave them off.

## Who can use it

An **Owner**, an **Admin** and a **Builder** can change a step and test it.

An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can open the window and read it. The boxes are grey, and there is no **Test this step** and no **Delete this step**.

Only an **Owner** or an **Admin** can press **Connect** to add an account.

## How to

### Change what a step does

**On the web**

1. Press the step. Its window opens.
2. Fill in the boxes in the middle. A star means the box must be filled.
3. To go to the next step without closing, press its name at the foot of the window.
4. Press **Done**.
5. Press **Save draft** at the top of the page.

Choose the **Connector** and the **Action** first. If you change either of them later, everything you typed under **Input** is cleared.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

You cannot change one step in chat.

**What happens next:** **Done** only closes the window. Your change is kept when you save the draft, and it works when the draft is published.

**To undo it:** press **Undo** at the top of the page.

### Put a fact from earlier inside your words

Use this to write "Hello Chinedu" and not "Hello customer".

**On the web**

1. Click in the box, such as **Message**, and type your words.
2. Where the fact should go, type **/**. You can also press **Add a field** under the box.
3. Choose it under **Choose a field…**. It sits in your words as a small label.
4. You can also drag a fact from **What came in** into the box.

For a box that takes only one value, such as an amount or a date, press **Use a value from an earlier step** and choose it. **Type it instead** brings the empty box back.

If the list is short or empty, press **Test this step** first. For many workflows the facts show only after a test.

**On the phone**

In your phone's browser, press **Add a field**. You cannot drag there.

**In chat**

You cannot do this in chat.

**What happens next:** each run puts the real fact in its place.

**To undo it:** delete the label as you delete a letter.

### Test a step

**On the web**

1. Open the step and press **Test this step**.
2. Read **What came out**. "It ran" means all is well. "It stopped" gives the reason.
3. Look at **What came in** too. It now shows the made-up values.

**On the phone**

It is the same in your phone's browser.

**In chat**

You cannot test in chat.

**What happens next:** Taskiem tries the whole workflow with made-up values, as far as it can, without waiting. No message is sent, no money moves, nothing is written in your tables, and every approval counts as given. The test is not in your list of runs. The values are plain, such as "sample" or 10, so a rule like "more than 5,000" may say no in a test and yes in real life.

**To undo it:** there is nothing to undo. **Clear** on the page takes the result away.

### Do a step only sometimes

**On the web**

1. Open the step. Under **Run only when**, press **Add a rule**.
2. Choose the fact, then how to compare it, then type what to compare with. For example: "What was filled in: Quantity", **more than**, 10.
3. To add a second rule, press **Add a rule** again. Then choose **All of these** or **Any one of these**.
4. Press **Done** and save.

If the rule is not true, the step is skipped. **Every step after it on the same line is skipped too.** To skip one step and still do the ones after it, put the step in the Yes path of an **If**.

A money amount shown with **(₦)**, such as **Amount (₦)** on a payment, is compared in naira. For "above ₦100,000", choose **more than** and type 100000, without a comma.

**On the phone**

It is the same in your phone's browser.

**In chat**

Say it when you describe the job, such as `build when an order comes in for more than 10 items tell me`.

**What happens next:** each run checks the rule at the moment it reaches the step.

**To undo it:** press **Remove** beside the rule. With no rule it says "Always."

### Choose or connect an account

**On the web**

1. Open the step and look at **Connection**.
2. If you have one account with that service, leave it. If you have more, choose the right one.
3. If it says "Not connected yet", press **Connect**. To add a second account, choose **Connect another…**.
4. Fill in what the window asks. A key goes only in that window. Never put it in the step, in a message or in a chat.

The steps called **Tell me**, and others that are Taskiem's own, such as **Invoices** and **Stock**, may also say "Not connected yet". They work without a connection.

**On the phone**

It is the same in your phone's browser.

**In chat**

An owner or an admin can write `connect` and the service's name, such as `connect Paystack`. Taskiem sends a link that works once.

**What happens next:** the step uses that account from the next time you publish.

**To undo it:** choose another account in the list.

## Every setting

These are the settings that most steps share. What is special to one kind of step is in "Every kind of step".

### Name

- **What it does:** names the step in the drawing, in tests and in each run.
- **Choices:** any words.
- **Starts as:** what the step does, such as "Tell the owner or the team".
- **When you change it:** only the name changes. A good name makes a stopped run easier to understand.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, at the top of the step's settings.

### Run only when

- **What it does:** lets the step happen only if a rule is true.
- **Choices:** a fact from earlier, one of the comparisons in the table, and a value you type.
- **Starts as:** "Always."
- **When you change it:** when the rule is false, this step and those after it on the same line are skipped.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's settings. **If**, **For each** and **Do these together** do not have it.

| Comparison | True when the fact |
| --- | --- |
| **is** | is just the same as what you typed |
| **is not** | is different from it |
| **more than** | is a bigger number |
| **less than** | is a smaller number |
| **at least** | is that number or bigger |
| **at most** | is that number or smaller |
| **contains** | has your words somewhere in it |

### All of these, or Any one of these

- **What it does:** says how two or more rules work together.
- **Choices:** **All of these**: every rule must be true. **Any one of these**: one is enough.
- **Starts as:** **All of these**.
- **When you change it:** the word between the rules changes from "and" to "or".
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **Run only when**, once there are two rules.

### Connector and Action

- **What it does:** says which service does the work, and what it does there.
- **Choices:** every service Taskiem knows, and the things each one can do.
- **Starts as:** what you chose in **What happens next?**
- **When you change it:** the boxes under **Input** are cleared, because each action asks for different things.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in a step that uses a service.

### Connection

- **What it does:** says which of your accounts the step uses.
- **Choices:** your connected accounts with that service. "test key: no real money" beside one means it is for practice.
- **Starts as:** your only account, if you have just one.
- **When you change it:** the next published version uses the new account. Runs already going finish as they were.
- **Who can change it:** an owner, an admin and a builder choose. Only an owner or an admin can add one.
- **Where:** web, in a step that uses a service. Payment steps call it **Pay through**.

### Input

- **What it does:** holds what the service needs, such as the phone number and the message.
- **Choices:** they differ for each action. A grey line under a box says what it is for. Some of those lines are written for technical people. Fill in the boxes with a star, and leave a box you do not understand empty.
- **Starts as:** empty.
- **When you change it:** the next published version uses it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the middle of the window.

Type an amount of money in naira, in the box marked **(₦)**. An amount you take from an earlier step says "(in kobo)" there, because the service reads kobo. That is right: leave it so.

### Who to pay

You see this only when a workflow of yours asks, as it starts, for a person to pay through Paystack. No ready-made workflow has it, so most people never do. It needs Paystack connected first.

- **What it does:** finds a bank account by its number, so that you pay the right person.
- **Choices:** the bank from a list, and a 10-digit account number. Press **Find the name**, read the name, and press **Yes, pay them** or **No**.
- **Starts as:** empty.
- **When you change it:** press **Change** to choose someone else. **Yes, pay them** only saves the person. It does not pay.
- **Who can change it:** whoever starts the run, or builds the step that starts it.
- **Where:** web, on **Start a run**, and in a **Run another of your workflows** step.

### Keep this result for testing the next steps

- **What it does:** uses what this step gave in the test again each time you test, so that later steps have the same thing to work with.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it matters only for tests, and only until you leave the page.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, under **What came out**, after a step that uses a service ran in a test.

### With the technical parts on

If you do not know what one of these is, you do not need it. Leave it as it is.

- **What it does:** gives a technical person closer control of one step.
- **Choices:** the table below.
- **Starts as:** the last column of the table.
- **When you change it:** it works from the next version you publish.
- **Who can change it:** an owner, an admin and a builder, while the technical parts are on.
- **Where:** web, in the step's window.

| Setting | What it does | Starts as |
| --- | --- | --- |
| **ID** | The short name formulas use for the step, as in `steps.tell.output`. Small letters, digits and `_`, starting with a letter. Formulas that use the old name are not changed for you. | Made from the step's name |
| **Run only when** | Becomes one box for a formula, such as `=steps.approve.output.decision == 'approved'`. | Empty: always |
| **ƒx** beside a box | Lets you write a formula in that box. **fixed** changes it back. | Off |
| **Idempotency seed** | A formula that makes a payment or a message go once for each thing it names, not once for each run. | Empty |
| **Max attempts after the first** | How many more times to try when a service does not answer. From 0 to 100. **Run code** is not tried again unless you say so. | 3 more tries |
| **First delay** | How long to wait before the first new try. Each wait is longer than the one before, up to 5 minutes. Type a number of tries first. | 2 seconds |
| **Step timeout** | The most time one try may take, such as `30s`. | Empty |
| **Edit this step as JSON** | The whole step as code. | Closed |

Trying again does not pay twice. When a service cannot say if a payment went through, the step stops and waits for a person to check.

## Messages it sends

None. A test never sends a message, not even to you. Real messages go out only when a live workflow runs.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Nothing yet: this is the first step." under **What came in** | Taskiem does not yet know what facts will come. | Press **Test this step**, then look again. |
| "Always. Rules use values from earlier steps; make this step run after one first." | There is no fact to make a rule from. | Join the step after another one, or test it first. |
| "This step has a rule set up by hand. Turn on Advanced in Settings to change it." | The rule is a formula. | Ask the person who set it up. |
| "Set up by hand. Turn on Advanced in Settings to change it." | A box holds a formula. | Leave it, or ask an owner to turn on the technical parts. |
| "This part was set up by hand. Turn on Advanced in Settings to change it." | The step is a technical one. | The same. |
| **Test this step** seems to do nothing | A box with a star is empty. The message is on the page behind the window. | Press **Done** and read it, then fill in the box. |
| "It did not need to run in this test." | A rule said no, or a step before it stopped. | Look at the steps before it. |
| "It stopped:" and a reason | The step could not do its work, even with made-up values. | Read the reason and check the boxes. |
| "Not connected yet" and no **Connect** button | You may not add accounts. | Ask an owner or an admin to connect it. |
| "connect Paystack first" | **Who to pay** needs your Paystack account. | An owner or an admin connects Paystack. |
| "Invalid id." or "That id is taken." | An **ID** has a space or a capital letter, or another step has it. | Choose another. |

### What a step cannot see

A step can use facts only from steps joined before it. What **Ask the AI** wrote and what a payment step gave back, such as the link to a payment page, are in the list too. What **Run code** returns is there after a test. If you do not see a fact, look if the two steps are joined.

## What it does not do

- It does not send a real message as a test. To do that, publish the workflow and start it.
- It does not save by itself when you press **Done**.
- It does not check that a phone number or an email is right.

## Questions people ask

**Will the test message my customers?**
No. Tests use made-up values. "no message is sent and no money moves" is written in the window.

**How do I write the customer's name in the message?**
Click where it should go, type **/** and choose the name.

**Why is the amount 10 in my test?**
It is a made-up value. A real run has the real amount.

**I pressed Done. Is it working now?**
Not yet. Press **Save draft**. Then an owner or an admin presses **Publish**.

**My step was skipped, and so was everything after it. Why?**
**Run only when** was not true. Put the step in an **If** when the rest should still happen.

## Related

- Build a workflow (`building/build-a-workflow`): adding, moving and joining steps.
- Every kind of step (`building/steps`): what each step asks for.
- An approval in a workflow (`building/approval-steps`): the settings of **Ask for approval**.
- Connections (`building/connections`): all your accounts in one place.
- Code and JSON (`building/code-and-json`): formulas and code, for technical people.
- Your business's settings (`settings/business-settings`): turning on the technical parts.
