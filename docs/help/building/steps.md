---
id: building/steps
title: Every kind of step
area: building
also_called: [step types, list of steps, If, condition, yes or no, branch, Do these together, at the same time, For each, repeat, loop, Wait, delay, remind after 2 days, Ask the AI, Run another of your workflows, Use a ready workflow, Call a web address, API, HTTP, webhook, Run code, JavaScript, Python, Change the data, Answer the caller, Wait to be called back, Wait for an event]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/builder/catalog.ts, web/src/builder/Picker.tsx, web/src/builder/ContainerSettings.tsx, web/src/builder/sources.ts, web/src/canvas/StepPanel.tsx, web/src/canvas/PlainPickers.tsx, web/src/lib/graph.ts, web/src/lib/flow.ts, web/src/lib/plaincanvas.ts, web/src/pages/Editor.tsx, web/src/pages/Settings.tsx, engine/wd/subflow.go, engine/wd/model.go, engine/wd/wd.go, engine/wdcheck/wdcheck.go, engine/decide/decide.go, engine/runtime/subflows.go, engine/runtime/httpstep.go, engine/runtime/codestep.go, engine/runtime/aistep.go, engine/runtime/limits.go, engine/runtime/store.go, engine/egress/egress.go, api/subflows.go, api/aisteps.go, engine/access/access.go, schemas/wd-v1.schema.json]
verified: 98fa5d1ab
---

# Every kind of step

## What it is

A **workflow** is a job Taskiem does by itself. It is made of **steps**, and each step does one thing. This page lists the steps that are Taskiem's own: the ones that ask, wait, choose, repeat and calculate.

For example, Ada wants to thank a customer the day after an order. Her steps are **Wait** (1 day), then a message. She wants to be told only about big orders. She adds an **If**: when it is more than 10 packs, go the Yes way and tell her.

There are many more steps that send messages, take payments, and write in tables and other services. Those are in "Steps for each service" and "Payment and books steps".

## When to use it

- You are building a workflow and want to know which step does what you need.
- You want something to happen only when an answer is yes.
- You want to do the same thing for each customer on a list.
- You want Taskiem to wait before the next step.
- You want one workflow to use another one.

## Words you will see

- **Run**: one time the workflow does its job.
- **Path**: a side road in the drawing. Each path has its own steps.
- **Item**: one thing on a list, such as one invoice.
- **What it gives back**: the facts that later steps can use.
- **The technical parts**: extra settings for people who write formulas or code. An owner or an admin turns them on in **Settings**, **Secrets & settings**, **Advanced**, **Show the technical parts**.

## Where to find it

- **Web:** open **Build**, **Workflows**, and press the workflow. On the **Build** tab, press **Add a step**. Search by the step's name, or open its group.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser.
- **Chat:** no. When you describe a job with `build`, Taskiem chooses the steps for you.

### Taskiem's own steps

| Step | Group | What it does | What it gives back |
| --- | --- | --- | --- |
| **Ask for approval** | People | Waits until someone with a role says yes or no | The decision, and who made it |
| **Ask someone to fill in a form** | People | Sends a link and waits for the answers | The answers |
| **If** | Decide and repeat | Goes the Yes way or the No way | Which way it went |
| **Do these together** | Decide and repeat | Does two or more things at the same time | What each path gave |
| **For each** | Decide and repeat | Does the same steps for every item on a list | A list of what each item gave |
| **Wait** | Decide and repeat | Waits, then goes on | When the wait ended |
| **Ask the AI** | AI | Reads some words and writes an answer | The answer |
| **Run another of your workflows** | Your other workflows | Starts another workflow of yours | What that workflow gives back |
| **Use a ready workflow** | Your other workflows | Does a whole ready job inside this one | What that job gives back |
| **Call a web address** | Advanced | Sends or fetches data from another computer system | The reply |
| **Run code** | Advanced | Runs a short program | What the program returns |
| **Change the data** | Advanced | Puts facts in another shape for the next steps | The new shape |
| **Answer the caller** | Advanced | Replies to the website that started the workflow | Nothing |
| **Wait to be called back** | Advanced | Waits until another system calls an address made for this run | What that system sent |
| **Wait for an event** | Advanced | Waits until a payment service says something happened | What the service said |

Only two of these reach a person by themselves: **Ask for approval** and **Ask someone to fill in a form**. None of the first seven moves money. **Use a ready workflow** and **Run another of your workflows** do whatever is inside the workflow you choose, which can be messages and payments.

The six steps under **Advanced** are for technical people. If you do not know what a web address for computers is, you do not need them. Without the technical parts, only **Change the data** is offered. The others show in the list once an owner or an admin turns the technical parts on.

## Who can use it

An **Owner**, an **Admin** and a **Builder** can add and change steps. An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can look. A **Cashier** or a **Shift manager** cannot open the page.

**Ask the AI** may not be on yet for every business. It needs a plan with **AI building**, and it uses the plan's AI for the month. An owner can turn it off for all workflows in **Settings**, **Secrets & settings**, **AI steps**: the tick beside **Let workflows ask the AI model**. The same tick turns it on again.

## How to

### Go one way or another

**On the web**

1. Add the step **If**. It is called "Is it so?" until you give it a name.
2. Under **Go the Yes way when**, press **Add a rule**. Choose a fact, how to compare it, and what with.
3. Press **Done**.
4. In the Yes path, press **Add a step** and add what should happen.
5. Do the same in the No path, or leave the No path empty.

Steps you add after the **If**, on the main line, happen whichever way it went.

With no rule it says "Always", and every run goes the Yes way. To choose between three things, put a second **If** in the No path of the first. Or press **Add a path** and use paths with names, below under "Every setting".

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

You cannot add this step alone in chat. Say the condition when you describe the job.

**What happens next:** each run takes one path only.

**To undo it:** delete the **If**. The steps inside it go too, so press **Undo** at once if you did not mean it.

### Do things at the same time

**On the web**

1. Add the step **Do these together**. It starts with two paths.
2. Press **Add a step** in each path. Both must have a step.
3. Open the step, and under **Carry on when** say when the next step may start.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

You cannot add this step alone in chat.

**What happens next:** the paths start together. Taskiem goes on as you chose.

**To undo it:** delete the step.

### Do the same for every item on a list

**On the web**

1. Add a step that gives a list, such as one that finds rows in your table.
2. After it, add **For each**.
3. Under **For each item in**, choose the list.
4. In its path, add what to do for one item. The item is offered there as **This item**.

**This item** is the whole item, such as the whole row. When Taskiem knows what is in it, as with rows of your own table, its parts are offered too, such as the phone number. If they are not, test the workflow once and look again. A ready-made template that reminds or pays everybody on a list is often easier.

Test it first, and look at how long the list can be. If you put a message in it, one message goes to each item.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

Describe the job, such as `build every Friday text my customers who owe me`.

**What happens next:** Taskiem works through the list, a few at a time. When one item fails, the run stops, and the ones already done stay done.

**To undo it:** delete the step. Messages already sent cannot be called back.

### Wait before the next step

**On the web**

1. Add the step **Wait**. It starts at 1 hour.
2. Choose how long under **Wait for**.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

Say the wait when you describe the job, such as `build one day after an order ask the customer how it was`.

**What happens next:** the run rests, and goes on by itself when the time comes. It does not take one of your plan's places while it rests.

**To undo it:** delete the step. A run already resting keeps the wait it started with. You can stop that run under **Activity**.

### Ask the AI

**On the web**

1. Add the step **Ask the AI**.
2. In **What to ask**, say what you want in plain words, such as "Say in one sentence what this customer wants".
3. Under **What it reads**, choose the facts your question is about. A new step reads "message, if it comes". If your workflow gets no message, press **Remove** there, and choose the right fact under **Let it read something else**.
4. Leave the boxes under **Personal data** empty.
5. Press **Done**.

It answers with one thing, called "summary". Later steps can use it: choose it from the list, as any other fact.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

You cannot add this step alone in chat.

**What happens next:** each run sends the question to the AI and keeps the answer. Names, phone numbers, emails and BVNs are covered before the AI sees them, and put back in its answer. The AI can be wrong, so do not let it decide a payment alone.

**To undo it:** delete the step.

### Use another workflow inside this one

There are two steps for this.

| | **Run another of your workflows** | **Use a ready workflow** |
| --- | --- | --- |
| Which ones | Your published workflows that are started by hand, or by another workflow | Taskiem's ready jobs, and your own that give something back |
| How it runs | As its own run, with its own history | Inside this run, as part of it |
| Good for | A job you also start on its own | A common job, such as sending an invoice and hearing when it is paid |

**On the web**

1. Add one of the two steps.
2. Choose under **Workflow** or **Template**.
3. Fill in **What it starts with**, and **Settings** if there are any.
4. For the first kind, choose under **Then** if this workflow should wait for it.

**On the phone**

The phone app does not have this. The steps are the same in your phone's browser.

**In chat**

You cannot add this step alone in chat.

**What happens next:** the other job really happens, with its messages, its approvals and its payments. If a run that is waiting for another ends or is stopped, the other one is stopped too.

**To undo it:** delete the step. The other workflow stays.

### Talk to another computer system

This is for a technical person. Turn the technical parts on first.

**On the web**

1. An owner or an admin adds the system's address to **Allowed hosts** in **Secrets & settings**. Without it the call is refused. **Publish** also says so when the name is missing.
2. Add **Call a web address**, and fill in **Method**, **URL**, **Headers** and **Body**.
3. If the call changes something, choose the right **Action class**.
4. If a key is needed, an owner or an admin keeps it in **Secrets & settings**, **Secrets**. The step names it, as in `=secrets.name`. Never paste a key into the step.
5. Press **Test this step**, then **Done**.

A test does not call the address. It gives a made-up reply.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat. Never send a key in a chat.

**What happens next:** real calls are made once the workflow is published.

**To undo it:** delete the step. What the other system did already is not undone.

## Every setting

The settings of **Ask for approval** are in "An approval in a workflow". Those of **Ask someone to fill in a form** are in "Ask in the middle". **Name**, **Run only when** and the others that all steps share are in "A step's window".

### Go the Yes way when

- **What it does:** says when an **If** goes the Yes way.
- **Choices:** one or more rules: a fact, a comparison such as **more than**, and a value. Compare a money amount shown with **(₦)** in naira.
- **Starts as:** "Always."
- **When you change it:** new runs of the next published version use it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in an **If** step's window.

### Paths with names

An **If** can have more than two ways. Press **Add a path** in its window. The window then says **Path 1** and **Go this way when** instead of **Go the Yes way when**. Path 1 is the Yes path. An **If** that Taskiem's AI made with several paths looks like this too.

- **What it does:** gives each path a name and a rule.
- **Choices:** **Its name**, **Go this way when**, and **Add a path**.
- **Starts as:** one path named "yes". A new path is "Always" until you add a rule, so add one at once.
- **When you change it:** Taskiem looks at the paths in order and takes the first whose rule is true. When none is, it goes the way called Otherwise, if there is one, or straight on. A path you add must have a step in it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in that step's window.

### Carry on when

- **What it does:** says when a **Do these together** step is finished.
- **Choices:** **All of them have finished**, or **The first one finishes (the others stop)**.
- **Starts as:** **All of them have finished**.
- **When you change it:** with the second choice, the slower paths are stopped. A message they already sent stays sent.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in the step's window.

### For each item in

- **What it does:** names the list to go through.
- **Choices:** a list from an earlier step. Taskiem offers other facts too, but only a list works.
- **Starts as:** not chosen, so choose it yourself.
- **When you change it:** the next published version uses the new list. A list may have up to 10,000 items.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in a **For each** step's window.

### At most at once

- **What it does:** says how many items Taskiem works on at the same time.
- **Choices:** 1 to 50.
- **Starts as:** 5 for a new step. When the step does not say, it is 1.
- **When you change it:** a bigger number is faster. With 1, the items go in the order of the list.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in a **For each** step's window.

### Wait for

- **What it does:** says how long to wait.
- **Choices:** 15 minutes, 30 minutes, 1 hour, 2 hours, 6 hours, 12 hours, 1 day, 2 days, 3 days or 1 week.
- **Starts as:** 1 hour.
- **When you change it:** runs already waiting keep the old wait.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in a **Wait** step's window. With the technical parts on it is two boxes: **Duration**, where you type any time such as `45m` or `10d`, and **Or until**, a formula that gives a date and time.

### What to ask

- **What it does:** tells the AI what to do with what it reads.
- **Choices:** your own words.
- **Starts as:** "Summarise the message in one sentence."
- **When you change it:** the next published version asks the new question.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in an **Ask the AI** step's window.

### What it reads, and the answer's shape

- **What it does:** says which facts the AI gets, and which facts it must answer with.
- **Choices:** under **What it reads**, any fact from before the step. **Let it read something else** adds one, and **Remove** takes one away. With the technical parts on, there are two boxes of code: **What it reads (JSON)** and **The answer's shape (JSON Schema)**. The answer's shape can be changed only there.
- **Starts as:** it reads "message" and answers with "summary".
- **When you change it:** the answer is checked against its shape. One that does not fit is asked for once more, then the step fails.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in an **Ask the AI** step's window.

### Let the model see personal data

- **What it does:** lets the AI read one field as it is, with real names and numbers.
- **Choices:** a tick for each field the step reads.
- **Starts as:** off. The AI sees a stand-in such as [[name_1]].
- **When you change it:** with the tick on, your customers' real details go to the AI company. Publishing it is written in the **Audit log**.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in an **Ask the AI** step's window, under **Personal data**.

### Model

- **What it does:** chooses which AI answers.
- **Choices:** the ones Taskiem offers.
- **Starts as:** Default.
- **When you change it:** the next published version asks that one.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in an **Ask the AI** step's window, with the technical parts on.

### Workflow

- **What it does:** chooses the workflow that **Run another of your workflows** starts.
- **Choices:** your published workflows that somebody starts by hand, or that another workflow starts. One that starts by a time or a payment is not in the list.
- **Starts as:** "Choose a workflow".
- **When you change it:** the boxes under **What it starts with** are cleared.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in that step's window.

### Then

- **What it does:** says if this workflow waits for the other one.
- **Choices:** **Wait for it to finish**, or **Carry on without waiting**.
- **Starts as:** **Wait for it to finish**.
- **When you change it:** if you wait and the other one fails, this one fails too. If you do not wait, you cannot use what it gives back.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in a **Run another of your workflows** step's window.

### Version

- **What it does:** keeps to one version of the other workflow.
- **Choices:** a version number, or empty.
- **Starts as:** empty: the version that is published when the step starts.
- **When you change it:** the step stays on that version, even after a newer one is published.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in a **Run another of your workflows** step's window, with the technical parts on.

### Template

- **What it does:** chooses the job that **Use a ready workflow** does.
- **Choices:** **From the library**, Taskiem's own, or **Your workflows**, which are yours that give something back. The library has: Copy an invoice to the books, Pay a list of people after approval, Payroll summary from Payrolla, Record each Payrolla payroll in tables, and Send an invoice and hear when it is paid.
- **Starts as:** "Send an invoice and hear when it is paid".
- **When you change it:** what you filled in is cleared. Read the line below it, which says if the job moves money or changes things. Press **Its steps** to see all it does.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in that step's window.

### What it starts with

- **What it does:** gives the other workflow the facts it needs, such as the customer's name and the amount.
- **Choices:** type each one, or use a value from an earlier step. A star means it must be filled.
- **Starts as:** empty.
- **When you change it:** the next published version uses it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, in both of those steps' windows.

### The Advanced steps

These are for technical people. If you do not know what one is, you do not need it.

- **What it does:** connects a workflow to a system Taskiem has no ready step for.
- **Choices:** the table below.
- **Starts as:** the last column.
- **When you change it:** the next published version uses it.
- **Who can change it:** an owner, an admin and a builder, while the technical parts are on.
- **Where:** web, in each step's window.

| Step | Setting | What you give | Starts as |
| --- | --- | --- | --- |
| **Call a web address** | **Method** | GET, HEAD, POST, PUT, PATCH or DELETE | GET |
| | **URL** | The address. Its name must be in **Allowed hosts**. | `https://example.com` |
| | **Headers (JSON)**, **Body (JSON)** | What to send | Empty |
| | **Action class** | **read (GET/HEAD only)**; **idempotent write**: the other system does nothing twice, so a try can be made again; **unsafe write**: a second try could do it twice, so when Taskiem is not sure, the run stops for a person to check | read |
| | **Idempotency header** | The header the other system uses to know a repeated call | Empty |
| **Run code** | **Language** | TypeScript, JavaScript or Python. Moving between Python and the other two clears your code. | TypeScript |
| | **Source** | The program | A few lines that return `ok` |
| | **Input (JSON)** | What the program reads | Empty |
| **Change the data** | **Output (JSON; values may be expressions)** | The new shape. Money and dates can be worked out here. | All that came in |
| **Answer the caller** | **Configuration (JSON)** | The status, headers and body to reply with. The workflow must start by **Another app tells it**, with `respond: true` written in its JSON tab. | Status 200 and `ok` |
| **Wait to be called back** | **Configuration (JSON)** | How long to wait, and what to do then | 24 hours |
| **Wait for an event** | **Event** | The service and what happened | A Paystack transfer |
| | **Correlation** | A formula that says which one, such as the payment's reference | The reference that came in |
| | **Timeout** | How long to wait | 24 hours |
| | **A page's button can send this (whoever may start this workflow can press it)** | A tick. A button on a page you made can then send the event to a run that waits here. | Off |

**Run code** may run for 10 seconds unless its code says otherwise, and never more than 60. It can fetch from **Allowed hosts**, but it cannot send, pay or write.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| A request to approve | The people with the role you chose | A run reaches **Ask for approval** | By taking the step out |
| A link to a form | The person you chose | A run reaches **Ask someone to fill in a form** | By taking the step out |

The other steps on this page send nothing by themselves.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Add a step to For each of “For each” first: a path can't be empty. Or delete what you don't need." | The path has no step. | Add one, or delete the **For each**. |
| "This part was set up by hand. Turn on Advanced in Settings to change it." | It is a technical step. | Delete it if you do not need it, or ask an owner to turn on the technical parts. |
| "Your business has turned AI steps off (Secrets & settings, AI steps)." | An owner turned them off. | Ask the owner, or take the step out. |
| "Your plan does not include AI." | The plan has no AI. | Take the step out, or change plan. |
| "a workflow may not run itself as a subflow" | You chose this same workflow. | Choose another. |
| "workflows run by workflows may nest 5 deep, and this one would be deeper" | A workflow started a workflow, which started another, and so on. | Make the chain shorter. |
| "foreach items must be a list" and more words | What you chose is one thing, not a list. | Choose a list under **For each item in**. |
| "your workflows may not reach … yet. An owner or an admin adds it under Allowed hosts in Settings." | The address is not in **Allowed hosts**. | An owner or an admin adds it. |
| "http 404", or another number from 400 to 499 | The other system refused the call. | Check the address and what you send. |

### How many

| Limit | How many |
| --- | --- |
| Workflows started one inside another | 5 deep |
| Items in one **For each** | 10,000 |
| Items at the same time | 50 |
| Steps in one run, on Starter Trader | 10,000 |
| Steps in one run, on Growing Business | 50,000 |
| Steps in one run, on Enterprise & Regulated | 100,000 |

Each item of a **For each**, and each new try, counts as steps. A run that goes past its plan's number fails: "the run scheduled 10001 steps, more than its plan allows one run". Nearly nobody meets this.

## What it does not do

- It does not make a workflow go back to an earlier step. Lines never go in a circle.
- **Wait** does not know your opening hours. Three days is 72 hours, whatever the day.
- **Ask the AI** does not search the internet or look into your tables by itself.
- **Run code** has no outside packages.
- **Wait for an event** does not hear a page's button unless you tick the box for it. The one who presses must be allowed to start this workflow.

## Questions people ask

**How do I send a message only if the order is big?**
Add an **If**, make a rule on the number of items, and put the message in the Yes path.

**How do I remind a customer after two days?**
Add **Wait**, choose **2 days**, and put the message after it.

**Will a long Wait use up my plan?**
No. A run that only waits does not count as working.

**Can I say "wait until Friday"?**
Not from the list. A technical person can use **Or until**. It is often easier to start the workflow every Friday.

**What is the difference between Run only when and If?**
**Run only when** skips the step and all that follow it. An **If** skips only what is inside its path.

**Do I need the Advanced steps?**
No, unless you connect a system Taskiem does not know.

## Related

- Build a workflow (`building/build-a-workflow`): adding and joining steps.
- A step's window (`building/step-window`): rules, tests and facts from earlier steps.
- An approval in a workflow (`building/approval-steps`): the first step in the table, in full.
- Ask in the middle (`building/ask-in-the-middle`): the form step, in full.
- Steps for each service (`building/service-steps`): messages, tables, Google, Slack and more.
- Payment and books steps (`building/payment-and-books-steps`): paying, collecting and the books.
- Workflow settings (`building/workflow-settings`): Allowed hosts, where a workflow may send things.
- Code and JSON (`building/code-and-json`): writing a step as code.
