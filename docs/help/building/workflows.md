---
id: building/workflows
title: Workflows
area: building
also_called: [automation, automations, automatic jobs, auto message, make Taskiem do it by itself, reminders that send themselves, robot, Build menu, New workflow, Draft it, Running for you, Working for you, turn off a workflow, stop a workflow]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Workflows.tsx, web/src/pages/NewWorkflow.tsx, web/src/pages/Editor.tsx, web/src/pages/AIBuild.tsx, web/src/pages/Home.tsx, web/src/builder/triggers.ts, web/src/lib/lists.ts, web/src/lib/home.ts, web/src/lib/navGroups.ts, web/src/App.tsx, mobile/lib/chat/today_tab.dart, api/workflows.go, api/remote.go, api/whatsapp_build.go, api/chat_publish.go, api/chat_office_do.go, api/chat_office_find.go, api/chat_actions.go, engine/access/access.go, engine/runtime/limits.go, engine/runtime/unpaid.go, templates/templates.go]
verified: 593a35549
---

# Workflows

## What it is

A **workflow** is a job you set up once, and Taskiem then does it by itself. You say when it should happen and what to do. After that, nobody has to remember it.

For example, Ada sells food in Surulere. Every evening at 18:00 Taskiem sends her a message: "Count the cash and lock the shop". She set it up one time. It needed two answers: the words, and the time.

Each time the workflow does its job is called a **run**. If the reminder went out on seven evenings, that is seven runs.

Here are five things a small business can have done for it. Each has a **template**, which is a workflow Taskiem has already written for you.

| What Taskiem does for you | The template to choose |
| --- | --- |
| Reminds you of something every day, at the time you choose | **Remind me every day** |
| Tells you each morning which items are running low, and how many to order | **Low stock alert from your stock** |
| Reminds customers who owe you, every few days, once the date to pay has passed | **Chase overdue invoices every day** |
| Sends you the day's sales total every evening | **Today's sales total from the sales you record** |
| Tells you who paid and how much, each time a customer pays | **Tell the owner about each payment received** |

You do not need to know anything about computers to use these.

## When to use it

- You do the same small job every day or every week, and sometimes forget it.
- You want to hear at once when something happens, such as a payment or an order.
- You want customers to get a message without somebody typing it.
- You want a payment or a request to wait until the right person approves it.
- You want staff to fill in a form, and the answers to go to the right place.

If you only want to do something once, such as send one invoice, you do not need a workflow.

## Words you will see

- **Workflow**: a job you set up once and Taskiem does by itself.
- **Run**: one time a workflow works.
- **Starts**: what sets the workflow off, such as a time, an order or a payment.
- **Step**: one thing the workflow does. A workflow has one step or many, in order.
- **Template**: a workflow that is already written. You fill in your own details.
- **Draft**: saved, but it does nothing yet.
- **Publish**: turn a draft on, so it works by itself.
- **Running**: in the list of workflows, it means published and working. On the workflow's own page the same thing is called **Live**.
- **Stopped**: published before, but turned off since. It starts nothing until it is published again.
- **Last 14 days**: small bars that show how many times it ran each day. Today is the last bar.
- **Build with AI**: you say what you want in your own words, and Taskiem writes the draft.

## Where to find it

- **Web:** in the menu, open **Build** and choose **Workflows**. On a small screen, press **Menu** at the bottom if you do not see it. **Home** also shows up to five that are on, under **Running for you**.
- **Phone:** tap the **Today** tab. **Running for you** is under **More**. It shows how many are on, and opens the list in your browser. If your business has no orders to count, a card called **Working for you** shows the same number.
- **Chat:** in your chat with Taskiem, type `open workflows` for a link, `status` for what ran, or `workflows` for a short menu.

### What is on the Workflows page

| On the page | What it is for |
| --- | --- |
| **Start from a template** | Opens the ready-made workflows. |
| **New workflow** | Starts an empty one. You choose what starts it, then add steps. |
| The box "Describe a job, e.g. every Friday, text customers who still owe me", with **Draft it** | Build with AI. |
| **Search by name** | Shows only the workflows with those words in the name. |
| **Published and drafts**, **Published**, **Drafts only** | Shows all, only those that are on, or only those that are not. A stopped one is among the published. Beside it you see how many match, such as "3 of 16". |
| **Workflow**, **Starts**, **Last 14 days**, **Status** | Its name, what sets it off, how often it ran, and **Running**, **Stopped** or **Draft**. Press a line to open it. |

Some are there already because Taskiem made them for you. **Orders**, for example, comes when you turn on orders on your page.

If the business has the technical parts on, each line also shows its version numbers and the day it was made. You turn them on in **Settings**, **Secrets & settings**, with **Show the technical parts** under **Advanced**.

## Who can use it

- **See the workflows:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer.
- **Make one or change one:** an owner, an admin and a builder.
- **Publish it, or stop it:** an owner and an admin.
- **Start one by hand:** an owner, an admin, a builder and an operator.

A cashier and a shift manager do not see workflows. If they open the page they read "You do not have access to this. An owner can give it to you, under Team."

An operator or a viewer sees the list, but not **New workflow**, **Start from a template** or **Draft it**.

Some parts may not be on yet for every business: Build with AI, WhatsApp, Telegram, text messages and email. Without Build with AI, the window says "AI building is not set up on this installation. Build the workflow on the canvas instead." In chat it says "Building with AI is not set up on this Taskiem. You can build workflows in the web app." Use a template then.

## How to

### Set up your first workflow

This makes a daily reminder. It needs nothing connected, and it only messages the owner.

**On the web**

1. In the menu, open **Build** and choose **Workflows**.
2. Press **Start from a template**.
3. Search for `remind me`, and press **Remind me every day**.
4. In **What to remind you of**, type the reminder in your own words.
5. In **Time**, choose when. It is Lagos time.
6. Press **Create draft**. The workflow opens. It is saved, but it does nothing yet.
7. If you want to see what it would do, press **Test workflow**. A test sends nothing.
8. Press **Publish**. Now it is on.

A builder can do all of this except **Publish**. An owner or an admin presses that.

**On the phone**

The app cannot make workflows. Open Taskiem in your phone's browser and follow the steps for the web, or use the chat.

**In chat**

1. Type `build` and what you want, such as `build every evening remind me to lock the gate`.
2. Taskiem shows the steps, and asks for anything it still needs.
3. Read the steps again, above all the time and who gets the message. Reply `yes` to save it as a draft.
4. Taskiem asks "Publish … now, so it starts working?" Reply `yes`.

**What happens next:** you see "Version 1 is published; new runs use it." At the time you chose, the owner gets the reminder on the WhatsApp or Telegram linked to Taskiem, or by email.

**To undo it:** type `stop` and the workflow's name in your chat with Taskiem.

### Start an empty workflow

Use this when no template does what you want and you would like to build it yourself.

**On the web**

1. On **Workflows**, press **New workflow**.
2. In **Its name**, type a clear name. Choose it well: the list, **Activity** and the chat go on using this first name.
3. Under **When should it run?**, press the card that fits, such as **On a schedule** or **When you start it**.
4. The workflow opens as a draft. Press **Add a step** and choose what it does.

**On the phone**

The app cannot do this. Use your phone's browser.

**In chat**

You cannot start an empty one. Type `build` and what it should do, and Taskiem writes the steps.

**What happens next:** the draft is saved as soon as you press the card, even if you add nothing. It does nothing until it has a step and is published.

**To undo it:** there is no button to delete a workflow. An unused draft does nothing, so you can leave it. It does count as one of the workflows your plan allows.

### Describe a job and let Taskiem write it

**On the web**

1. On **Workflows**, type the job in the box, such as `every Friday, text customers who still owe me`. Say what starts it, what it should do, and who approves anything that pays.
2. Press **Draft it**. A window called **Build with AI** opens with your words, and the draft is made.
3. Read the steps it wrote and answer what it asks. Then press **Save as draft**.

**On the phone**

The app has no box for this. Use the chat with Taskiem in the app.

**In chat**

1. Type `build` and the job, such as `build every Friday text my customers who owe me`.
2. Answer the questions one at a time. Type `cancel` to give up.
3. Reply `yes` to save the draft.

**What happens next:** it is only a draft. Nothing is sent or paid until somebody publishes it. If you cannot publish, Taskiem says "It is saved as a draft. Someone who can publish in your organisation can now publish it."

**To undo it:** answer `no` when it asks to save, or leave the draft unpublished.

### See if a workflow is working

**On the web**

1. On **Workflows**, find it by **Search by name**.
2. Look at **Status** and the bars under **Last 14 days**. A taller bar means more runs that day, and flat ones mean none. A draft has a dash and no bars.
3. Press the workflow and choose **Runs** to see each run and how it ended.

**On the phone**

1. Tap the **Today** tab and look at **Running for you** under **More**.
2. Tap it. The list opens in your browser.

**In chat**

Type `status`. Taskiem answers with something like "Last 24 hours: 5 runs (4 completed, 1 waiting). Nothing failed."

**What happens next:** you are only looking.

**To undo it:** there is nothing to undo.

### Stop a workflow

Only an owner or an admin can do this.

**On the web**

The workflow's page has no button to stop it. Use the chat, which is on the web too: choose **Chat** in the menu, then **Taskiem**.

**On the phone**

Use the chat with Taskiem in the app: the **Chats** tab, then **Taskiem**.

**In chat**

1. Type `stop` and the workflow's name, such as `stop closing reminder`.
2. Taskiem asks "Stop …? It will not run again until you publish it again." Press **Stop it**, or reply `yes`.

**What happens next:** no new run starts. A run that had already started goes on to its end. The Workflows page and the workflow's own page say **Stopped**.

**To undo it:** open the workflow on the web and press **Publish**, or type `publish` and its name in chat. It works again from then on. What it missed while it was stopped is not done later. If publishing needs a second person in your business, that person must agree again.

## Every setting

### Its name

- **What it does:** it is how you and your staff find the workflow in the list, in **Activity** and in chat.
- **Choices:** any words, up to 120 characters when you make it with **New workflow**.
- **Starts as:** empty. If you leave it empty, the workflow is called after the card you press, such as "On a schedule".
- **When you change it:** **Name**, on the workflow's **Settings** tab, can be changed and published. But the list, **Activity**, chat and the top of its page go on using the first name. The page says so under the box. There is no way to change the first name. If it matters, make the workflow again with the right name and stop the old one.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on **New workflow**; later, the workflow's **Settings** tab.

### How many workflows you can have

- **What it does:** your plan sets how many workflows the business can have. Drafts count, and so do the ones Taskiem made for you.
- **Choices:** 10 on the Starter Trader plan. The other plans have no limit.
- **Starts as:** what your plan gives.
- **When you change it:** a bigger plan gives more room.
- **Who can change it:** an owner, by changing the plan.
- **Where:** web, under **Settings**, **Billing**.

## Messages it sends

Making, testing or publishing a workflow sends no message to your customers. A published workflow sends what its steps say, to the people its steps name, each time it runs. Read the steps before you publish.

If you start a run by hand, it is real: its messages go out at once.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot see workflows. | Ask an owner. |
| "You can see workflows, but not make them. Ask an owner for the access." | Your role cannot make them. | Ask a builder to make it, or an owner to change your role. |
| "this plan allows at most 10 workflows" | Your plan has no room for one more. | An owner moves to a bigger plan. |
| "No workflow matches these filters." | No name has those words, or the list shows only one kind. | Press **Clear filters**. |
| "Add a step first: this workflow does nothing yet." when you publish | The workflow has no step yet. | Press **Add a step**, then publish. |
| "You cannot build workflows in …. An owner can give it to you, under Team." in chat | Your role cannot make workflows. | Ask an owner, an admin or a builder. |
| "You cannot publish workflows in …; ask the owner." in chat | Only an owner or an admin publishes. | Ask one of them to type `publish` and its name. |
| "You can't stop automations in …. Ask someone who publishes them." in chat | Only an owner or an admin stops one. | Ask one of them. |
| "This workflow is stopped: it starts nothing until it is published again." | Somebody stopped it in chat. | An owner or an admin presses **Publish**. |
| "sending your money to your bank is turned off" when you publish **Send my money to my bank** | It is turned on and off in **Payments**, not here. | An owner opens **Payments**, **Send money to your bank automatically**. |
| "Your Taskiem plan is unpaid, so your reports and automations are paused. Customer orders and withdrawals still work." | The plan's invoice is not paid. | An owner pays it under **Settings**, **Billing**. |
| It says **Running**, but nothing happens | It has not been set off yet, or a service it starts from is not connected. | Look at **Starts**. Then open **Runs** on its page. |

## What it does not do

- The phone app does not make or change workflows. It shows how many are on and opens the web.
- There is no button to delete a workflow, or to stop one on the web.
- It does not guess. A workflow does only the steps you can read on its page.
- Changing a workflow does not change runs that already ended, and does not call back a message or a payment.

## Questions people ask

**Must I pay extra to use workflows?**
No. They are part of every plan. The Starter Trader plan has room for 10. Texts and other messages count in your plan's limits.

**Must my phone or computer be on?**
No. Taskiem does the job by itself.

**Can it pay somebody without asking me?**
Only if its steps say so. Every template that pays asks for an approval first. If you build your own, add an approval step before the payment.

**What is the difference between Draft and Running?**
A draft is only saved. **Running** means it was published and is working. **Stopped** means it was published, then turned off.

**Which one should I try first?**
**Remind me every day**. It needs nothing else, and it only messages the owner.

**Where can I see what it did?**
In **Build**, **Activity**, or the **Runs** tab of the workflow. In chat, type `status`.

## Related

- Templates (`building/templates`): every ready-made workflow, and how to use one.
- Build with AI (`building/build-with-ai`): saying what you want, and what Taskiem asks back.
- What starts a workflow (`building/what-starts-a-workflow`): the times and events you can choose.
- Build a workflow (`building/build-a-workflow`): adding steps yourself.
- Publish a workflow (`building/publish-a-workflow`): turning it on, and when a second person must agree.
- Start a run (`building/start-a-run`): starting one by hand, and testing it.
- Activity (`building/activity`): every run, and how it ended.
- Plans and limits (`settings/plans-and-limits`): how many workflows and runs your plan has.
- Home and Today (`chat/home-and-today`): the other things on those pages.
