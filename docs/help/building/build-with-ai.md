---
id: building/build-with-ai
title: Build with AI
area: building
also_called: [Build with AI, Describe a job, Describe it, Draft it, Change it with AI, Change with AI, automate something, build by typing, build by talking, let AI make my workflow, automate something new]
for: [owner, staff]
who_can_see: [owner, admin, builder]
who_can_change: [owner, admin, builder]
needs: [a plan with AI building]
on: [web, phone, chat]
sources: [web/src/pages/AIBuild.tsx, web/src/pages/Workflows.tsx, web/src/pages/NewWorkflow.tsx, web/src/pages/Editor.tsx, web/src/pages/MergeDialog.tsx, web/src/pages/Readiness.tsx, web/src/lib/aitables.ts, web/src/lib/readiness.ts, api/ai.go, api/whatsapp_build.go, api/chat_publish.go, api/chat_actions.go, api/whatsapp_chat.go, engine/ai/builder/builder.go, engine/ai/builder/prompt.go, engine/ai/builder/tables.go, engine/access/access.go, engine/switches/switches.go, engine/runtime/limits.go]
verified: 593a35549
---

# Build with AI

## What it is

You say in your own words what should happen by itself, and Taskiem drafts it for you. You read the draft, change what is wrong, and save it. Nothing runs until somebody publishes it.

For example, you type "every Friday, text my customers who owe me". Taskiem shows you the steps it would take: start every Friday at 9am, find who owes you, text each one. If it is right, you save it and publish it.

What it makes is a **workflow**: a job Taskiem does for you by itself. Each time it does the job is a **run**.

## When to use it

- You know what you want but not how to build it.
- No ready template fits.
- You have a workflow and want one thing changed, such as the time or the words.
- You want to build from your phone, by typing or speaking in the chat.

If a template already does the job, use the template. It asks a few questions and needs no AI. See "Templates" (`building/templates`).

## Words you will see

- **Describe a job**: the box where you say what you want.
- **Draft it**: the button that starts the AI.
- **Draft**: saved, but not running yet.
- **Publish**: make it run.
- **In plain steps**: the draft as a numbered list, in ordinary words.
- **What the AI assumed**: what it decided because you did not say.
- **Before it can run**: what is still missing, such as an account to connect.
- **The practice runs**: Taskiem tried the draft with pretend data. No message was sent and no money moved.
- **AI budget** or **This month's AI use**: how much AI your plan gives each month, and how much is used.

## Where to find it

- **Web, a new one:** open **Build**, choose **Workflows**, and type in the box "Describe a job". Or press **New workflow**, then **Describe it**.
- **Web, changing one:** open the workflow. On the **Build** tab, press **Change it with AI**.
- **Phone:** tap the **Chats** tab, then **Taskiem**, and type it there. There is no other screen for it on the phone.
- **Chat:** type `build` and what it should do.

### What to say

Say four things: what starts it, what it should do, who it is for, and who says yes before money moves.

| Too little | Better |
| --- | --- |
| "remind customers" | "Every Friday at 9am, text each customer who owes me more than ₦5,000, with the amount" |
| "stock alert" | "Every morning at 8, tell me the items that are below my reorder level" |
| "pay riders" | "Every Saturday, list the week's deliveries for each rider, ask me to approve, then pay each one" |
| "new customers" | "When a new customer is added to my customers table, send them a WhatsApp welcome" |

### What the draft shows on the web

| Part | What it tells you |
| --- | --- |
| The picture at the top | The steps and how they join |
| "Started from the template" | It used a ready template. If you left something out, it says what, and an example is there for now |
| **In plain steps** | Everything it will do, in order. Read this first |
| "A tool for the chat" | People will call it by a word, such as `/prices-now`, once it is published |
| **What the AI assumed** | Check each line. If one is wrong, start over and say it |
| "It would not publish yet" | Problems to fix before it can be published |
| **Warnings** | Things to look at, such as a payment with nobody to approve it |
| **The practice runs** | How the draft did with pretend data |
| **Before it can run** | What to connect or fill in. You can do it there |
| **New tables** | A table it needs that you do not have. You can change it before it is made |
| **Name** | What the workflow will be called |

## Who can use it

- **Build and change with AI:** an owner, an admin and a builder.
- **Publish what was built:** an owner and an admin. When a builder saves from the chat, Taskiem says somebody who can publish can now publish it.
- **Everybody else:** a cashier, a shift manager, an operator, an approver, an auditor and a viewer cannot. They do not see the box, and the chat refuses.

It is part of the plan as **AI building**. It may not be on yet for every business. Then the web says "AI building is not set up on this installation" and the chat says "Building with AI is not set up on this Taskiem." You can still use a template or build it step by step.

## How to

### Make a new workflow by describing it

**On the web**

1. Open **Build**, choose **Workflows**, and type in "Describe a job". Press **Draft it**.
2. A window opens with your words in it. Add anything you left out, or tap the microphone and speak. If you changed it, press **Draft it** again: the first draft is already being made.
3. Wait. It can take a minute or two.
4. Read **In plain steps**, **What the AI assumed** and any **Warnings**.
5. Under **Before it can run**, connect or fill in what is missing, or leave it for later.
6. Change the **Name** if you like, and press **Save as draft**.
7. The workflow opens. When you are happy with it, an owner or an admin presses **Publish**.

**On the phone**

Tap **Chats**, then **Taskiem**, and type or say it, starting with `build`. Then answer as in a chat, with the buttons or by typing.

**In chat**

1. Type `build every Friday text my customers who owe me`. You can also start with `automate`, or say it as a sentence that starts with "every", "when", "whenever" or "notify me" and has four words or more.
2. Taskiem says "Working on it". After a minute or two it sends the steps.
3. If something is missing, it asks you one question at a time. Answer each one.
4. It asks "Save this as a draft workflow?" Reply `yes`.
5. It may ask for a setting it needs, such as a phone number to use. Answer it. Never answer with a password, a key or a PIN.
6. It asks "Publish it now, so it starts working?" Reply `yes`, or `no` to look at it first.

**What happens next:** on the web, you have a draft and nothing runs. In the chat, your second `yes` makes it live, and from then on it sends, asks or pays as its steps say. If your business has a second person check each publish, it waits for them first.

**To undo it:** before you save, press **Start over** on the web, or reply `no` or `cancel` in the chat. A saved draft does nothing until it is published. To stop one that is live, type `stop` and its name.

### Change a workflow you already have

**On the web**

1. Open the workflow and stay on the **Build** tab. Save any change you were making first.
2. Press **Change it with AI**.
3. Under "What should change?", say it, such as "Send it at 8pm, and tell the manager too". Press **Draft it**.
4. Read the steps, then press **Save as draft**.
5. Look at the new version, then press **Publish**.

**On the phone**

You cannot do this on the phone. Open the workflow on the web.

**In chat**

You cannot change one there. `build` always makes a new one.

**What happens next:** the change is saved as a new draft version. The version that is live goes on as it was until you publish the new one. A run already going finishes on the version it started with.

**To undo it:** do not publish the new version. If you did, choose the version before from the list of versions at the top, and press **Publish** on it.

### Check the new tables it wants to make

Sometimes the draft keeps a list you do not have yet, such as visitors. The web shows it under **New tables** before it is made.

**On the web**

1. Look at each table under **New tables**. Untick **Make the table** if you do not want it.
2. Change a column's name or type, tick **Required**, press **Remove**, or press **Add a column**.
3. Type a column's name as you would say it, such as "Phone No".
4. Press **Save as draft**. The tables are made at the same time.

**On the phone**

You cannot change them there. The table is made as Taskiem proposed it.

**In chat**

You cannot change them there. After you reply `yes`, Taskiem says "I made the table it uses" and its name.

**What happens next:** the table is in **Tables**. If one could not be made, the draft is saved all the same and you are told which. If you removed a column the steps use, those steps will fail, so change the steps too.

**To undo it:** the draft can be left alone or deleted. The table stays until somebody deletes it in **Tables**.

### Choose between the AI's change and somebody else's

This happens only if a person saved the same workflow while the AI was working, in the same place.

**On the web**

1. You see "Resolve conflicting edits". For each part, choose **The AI's proposal** or the newer version.
2. Press **Save merged version**.

**On the phone**

You cannot do this on the phone.

**In chat**

You cannot do this there.

**What happens next:** one new draft version is saved with what you chose. Parts that did not clash are kept from both.

**To undo it:** press **Cancel** and nothing is saved. After saving, the older versions are still in the list of versions at the top of the workflow.

## Every setting

There is nothing to set for Build with AI itself. These are the limits it keeps, and you cannot change them here.

### This month's AI use

- **What it does:** shows how much of your plan's AI is used this month. Building, repairing, reading photos and AI in the chat all share it.
- **Choices:** none here. It follows your plan: 500,000 tokens, 2,000,000 or 50,000,000 a month.
- **Starts as:** 0% on the first day of the month.
- **When you change it:** a bigger plan gives more at once.
- **Who can change it:** an owner, by changing the plan.
- **Where:** web, in the **Build with AI** window. The full numbers are in "Plans and limits" (`settings/plans-and-limits`).

| Limit | How much |
| --- | --- |
| What you ask for | At most 4,000 letters |
| Builds at a time, the whole business | 5 at once, then one more every 20 seconds |
| Builds at a time, one chat | 3 at once, then one more every 20 seconds |
| Steps shown in the chat | The first 25. The rest are on the web |
| How long the chat waits for your answer | 30 minutes. After that, ask again |

## Messages it sends

Building sends no message to your customers. The practice runs send nothing and pay nobody. In the chat, Taskiem sends you the steps and its questions. After you publish, the workflow sends what its own steps say.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "It would not publish yet" | The draft has a problem the AI could not fix. | Read the list. Save it and fix those steps, or press **Start over** and say it another way. |
| "A practice run of the draft did not go as expected. Check the steps before you publish it." | One step failed with pretend data. | Open **The practice runs** and check that step. |
| "Warning: a step moves money without an approval before it." | It would pay with nobody asked. | Start over and add "ask me before you pay". |
| "The column name … must be lower-case letters, digits and underscores, starting with a letter." | A column has a space or a capital letter. | Write it like `phone_no`. |
| "the AI build failed; try again or build the workflow on the canvas" or, in chat, "The build failed." | The AI did not answer. | Press **Try again**, or wait a while. |
| "the model declined this request; rephrase the goal or build the workflow on the canvas" | The AI would not do it. | Say it another way. |
| "I could not draft a workflow for that which passes Taskiem's checks." | The draft was not right. | Say what starts it and what should happen. |
| "too many AI builds at once; try again shortly" or "You have asked for several builds just now." | Too many in a short time. | Wait a minute. |
| "this month's AI budget is used up; build the workflow on the canvas instead (runs are not affected)" | The plan's AI for the month is finished. | Use a template, build by hand, or wait for next month. Workflows you have go on. |
| "Taskiem has paused AI for everyone for now. Try again later." | AI is off for everybody for a while. | Try later. |
| "You cannot build workflows in …. An owner can give it to you, under Team." | Your role may not build. | Ask an owner. |
| **Change it with AI** cannot be pressed | You have changes not yet saved. | Save them first. |
| "I am still drafting your workflow" | It is not ready. | Wait, or type `cancel`. |

## What it does not do

- It never publishes, approves or pays by itself.
- It does not see your passwords and keys. The window says "Personal data is masked before it reaches the model; secrets never do." Even so, never type a password, a key or a PIN in what you ask for.
- It does not connect your bank, email or WhatsApp. It tells you what to connect.
- It does not know what you did not say. Read every step before you publish.
- `remind me every day to lock the shop` in the chat does not use it. Taskiem reads that by itself and makes a simple reminder.

## Questions people ask

**Can I say it in Pidgin or Yoruba?**
Yes. In the chat, Taskiem tells the AI which language you use with it. Check the steps with care all the same.

**Does it cost extra?**
No. It uses the AI in your plan for the month.

**Why did it pick a time I did not say?**
It had to choose one. It is under **What the AI assumed**, or it came from a template. Change it before you publish.

**Can I test it for real before customers get it?**
Yes, on the web, with **Test workflow** on the draft. See "Build a workflow" (`building/build-a-workflow`) for what a test sends.

**It uses my own tables. What do I connect?**
Nothing. If you have no table yet, it says "This works with your business's own tables, and you have none yet." Make the table on the **Tables** page.

## Related

- Templates (`building/templates`): ready workflows that need no AI.
- Build a workflow (`building/build-a-workflow`): changing the draft step by step.
- Publish a workflow (`building/publish-a-workflow`): making it live, and going back.
- Before it can run (`building/before-it-can-run`): what a draft may still need.
- Repair a failed run (`building/repair-a-failed-run`): the AI's idea for fixing a run that failed.
- Plans and limits (`settings/plans-and-limits`): how much AI each plan gives.
