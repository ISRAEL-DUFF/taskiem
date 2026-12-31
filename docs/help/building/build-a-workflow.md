---
id: building/build-a-workflow
title: Build a workflow
area: building
also_called: [builder, canvas, Build tab, make automation myself, add a step, join steps, connect steps, arrow between steps, remove an arrow, Tidy up, zoom, Fit to screen, note on a workflow, Undo, Redo, Save draft, Unsaved changes, Bring them back, Resolve conflicting edits, two people editing, things need fixing]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Editor.tsx, web/src/pages/NewWorkflow.tsx, web/src/pages/MergeDialog.tsx, web/src/pages/AIBuild.tsx, web/src/builder/Canvas.tsx, web/src/builder/PhoneSteps.tsx, web/src/builder/Picker.tsx, web/src/builder/catalog.ts, web/src/builder/StepWindow.tsx, web/src/lib/graph.ts, web/src/lib/flow.ts, web/src/styles.css, mobile/lib/chat/connect.dart, api/workflows.go, api/whatsapp_build.go, api/chat_publish.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 98fa5d1ab
---

# Build a workflow

## What it is

A **workflow** is a job you set up once, and Taskiem then does it by itself. This page is about building one with your own hands, step by step.

You build on a page that looks like a drawing. The first card says what starts the job. Each card after it is one **step**, which is one thing Taskiem does. Lines with arrows show the order.

For example, Ada runs a kitchen in Surulere. She wants to know each time a customer pays. Her drawing has two cards: "Your payments account tells it about a payment", then "Tell the owner or the team". That is a whole workflow.

There are two easier ways, and most people should try them first:

- **A template.** Taskiem has already written the workflow. You answer a few questions. See Templates.
- **Say it in your own words.** Press **Describe it** or write to Taskiem in chat, and Taskiem draws it for you. See Build with AI.

Then come here to change what they made.

## When to use it

- No template does quite what you want.
- You want to add a step to a workflow you have, or take one out.
- You want to put steps in another order.
- You want to leave a note for the person who looks after the workflow with you.
- Two of you changed the same workflow, and Taskiem asks which words to keep.

## Words you will see

- **Step**: one thing the workflow does, such as send a message or wait an hour.
- **When**: the first card. It says what starts the workflow.
- **Run**: one time the workflow does its job.
- **Draft**: saved, but it does nothing by itself yet.
- **Live**: this version is published and works by itself.
- **Unsaved changes**: you changed something and have not saved it.
- **Saved**: everything you did is kept.
- **Version**: each time you save, Taskiem keeps a new copy with a number.
- **Path**: a side road in the drawing. A step such as **If** has a Yes path and a No path.
- **Tidy up**: put the cards back in neat rows.

## Where to find it

- **Web:** in the menu, open **Build** and choose **Workflows**. Press a workflow's name. The drawing is on the **Build** tab.
- **Phone:** the phone app cannot draw a workflow. Open Taskiem in your phone's browser. If Taskiem saved a draft for you in chat, tap the link after "Saved … as a draft", and it opens there.
- **Chat:** write what you want, such as `build every morning at 8 send me my low stock`. Taskiem writes the draft and asks before it saves it.

### The groups of steps

| Group | What is in it |
| --- | --- |
| **Payments** | Payment links, pay a bank account, check a payment, refunds |
| **Messages** | WhatsApp, Telegram, SMS and email |
| **Tables and sheets** | Your tables and Google Sheets: find, add or change a row |
| **People** | Ask for approval, ask someone to fill in a form |
| **Decide and repeat** | If, do these together, for each, wait |
| **AI** | Write a reply, read a receipt, sort a message |
| **Invoices and orders** | Make an invoice, an order, a school's fees |
| **Your other workflows** | Run one of your workflows, or a ready one |
| **Other services** | Every other service Taskiem connects to |
| **Advanced** | Change the data. With the technical parts on, also call a web address, run code, and more |

## Who can use it

An **Owner**, an **Admin** and a **Builder** can build and save.

An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can open a workflow and look at each step. They have no **Add a step** and no **Save draft**.

A **Cashier** or a **Shift manager** who opens the link reads "You do not have access to this. An owner can give it to you, under Team."

Only an **Owner** or an **Admin** can publish. A **Builder** saves the draft and asks one of them.

Building by describing the job may not be on yet for every business. Building by hand always is.

Work on a computer if you can. In a phone's browser the drawing becomes a plain list. There you can add, change and delete steps. You cannot drag, zoom, leave notes, undo, or open an older version.

## How to

### Build a small workflow yourself

This one tells you each time a customer pays. You need a payments account that is connected, such as Paystack or Moniepoint, before it can go live. You can build and test it without one.

**On the web**

1. Open **Build**, **Workflows**, and press **New workflow**.
2. Under **Its name**, type "Tell me when money comes in".
3. Press **A payment comes in**. Taskiem saves an empty draft and opens the drawing.
4. Press **Add the first step**. The panel **What happens next?** opens.
5. In **Search**, type "tell the owner". Press **Tell the owner or the team**.
6. The step's window opens. In **Message**, type "Money came in: ₦".
7. Type **/** straight after it, and choose the amount from the list. Each message will then carry the real amount.
8. Press **Test this step**. Taskiem shows what would happen, with made-up values. Nothing is sent.
9. Press **Done**, then **Save draft**.

**On the phone**

Do the same in your phone's browser. The phone app does not have this.

**In chat**

Write `build tell me when a customer pays`. Taskiem answers "Working on it", then shows you the steps in plain words. Reply `yes` to save the draft, or `no`.

**What happens next:** you have a draft. It does nothing until it is published. When it is, the owner gets the message each time a payment comes in: on the WhatsApp or Telegram they linked, or by email if they linked neither.

**To undo it:** leave it as a draft. A draft never runs by itself.

### Add a step

**On the web**

1. Press **Add a step** at the top right. To put it between two others, press the **+** on the line between them.
2. Choose the step in one of these ways:
   - Press one under **Suggested for this workflow**.
   - Type what you want in **Search**, such as "send a WhatsApp". It looks at the names of the steps and of the services.
   - Press a group under **Everything Taskiem can do**, then a step. **All groups** takes you back.
3. Fill in the window that opens, and press **Done**.

The groups are listed under "Where to find it" on this page. If you do not know which step you need, press **Describe it** at the foot of the panel and say it in your own words. If **Describe it** is not there, press **Save draft** first.

An **If**, a **For each** and a **Do these together** hold other steps inside them. Press **Add a step** in the empty path. Only the No path of an **If** may stay empty.

**On the phone**

The phone app does not have this. In your phone's browser, press **Add a step here** in the list.

**In chat**

You cannot add one step in chat. Describe the whole job again, or add the step on the web.

**What happens next:** the new card is in the drawing, and the top says **Unsaved changes**. The live workflow has not changed.

**To undo it:** press **Undo**, or delete the step.

### Move cards, join steps and look around

**On the web**

1. **Move a card:** drag it. This changes only the picture, not the order of the work.
2. **Put everything straight again:** press **Tidy up**, at the bottom left.
3. **See more or less:** press **Zoom out**, **Zoom in** or **Fit to screen**. The small map at the bottom right shows the whole drawing.
4. **Join two steps:** drag from the dot on the right edge of one card to the left edge of another. The second one then waits for the first.

A step with two lines coming in waits until both are done.

5. **Take a line away:** press the line, then press the **x** on it, or **Delete** on the keyboard. The second step then no longer waits for the first.

You can join only steps in the same path, and never in a circle.

**On the phone**

This needs a computer. The list in a phone's browser has no lines to drag.

**In chat**

You cannot do this in chat.

**What happens next:** where the cards stand is kept by itself when nothing else is waiting to be saved. A new line between steps is a change, so press **Save draft**.

**To undo it:** press **Undo**, or take the line away.

### Delete a step

**On the web**

1. Press the step's card.
2. Press **Delete this step** at the foot of its window.

With the window closed, **Delete** or **Backspace** on the keyboard also removes the step you pressed last. Taskiem does not ask first. While a window is open, those keys delete no step.

**On the phone**

The phone app does not have this. In your phone's browser, tap the step in the list and press **Delete this step**.

**In chat**

You cannot delete one step in chat.

**What happens next:** the steps before and after it are joined to each other. If the step held others inside it, they go too. A later step that used something from it now needs fixing.

**To undo it:** press **Undo**, or Ctrl and Z. After you save, choose the older version from the list of versions and press **Bring this version back**.

### Undo and redo

**On the web**

1. Press the **Undo** arrow at the top, or Ctrl and Z.
2. Press the **Redo** arrow to do it again, or Ctrl, Shift and Z.

Inside a box, Ctrl and Z changes only the words you are typing.

**On the phone**

There is no **Undo** in the phone's browser. Change the step back by hand, or leave without saving.

**In chat**

You cannot undo in chat. Reply `no` before it is saved.

**What happens next:** the drawing goes back one change at a time, up to 50.

**To undo it:** press **Redo**.

### Leave a note for others

**On the web**

1. Press **Add a note** at the bottom left.
2. Type in the note, such as "Ask Ngozi before changing the wait".
3. Drag it to where it belongs, and press **Save draft**.
4. To remove it, press the **x** on the note.

**On the phone**

Notes show only on a computer.

**In chat**

You cannot leave a note in chat.

**What happens next:** everybody who can open the workflow on a computer reads the note. The workflow does nothing with it, and no customer sees it.

**To undo it:** delete the note.

### Save your work

**On the web**

1. Press **Save draft**. It shows only when you changed something.

**On the phone**

Press **Save draft** in your phone's browser.

**In chat**

Reply `yes` when Taskiem asks "Save this as a draft workflow?". It answers "Saved … as a draft".

**What happens next:** Taskiem keeps a new version, and the top says **Saved**. Saving does not make it live. If the workflow is live already, the old version goes on working until somebody publishes the new one.

**To undo it:** you cannot delete one version. Open an older one and press **Bring this version back**. It becomes your newest draft.

### Bring back changes you did not save

If you leave without saving, Taskiem asks "Leave without saving? Your unsaved changes will be lost." If you left all the same, it keeps them until you close that browser tab.

**On the web**

1. Open the workflow again, in the same tab of the same browser.
2. Read the line "You have changes to this workflow that were not saved".
3. Press **Bring them back**, or **Throw them away**.

**On the phone**

It is the same in your phone's browser.

**In chat**

A draft you did not say `yes` to is not kept.

**What happens next:** **Bring them back** puts your changes in the drawing. Press **Save draft** to keep them. They are gone once you close the tab.

**To undo it:** after **Throw them away** there is no way back.

### Find what still needs fixing

**On the web**

1. Press **Save draft**.
2. If something is wrong, a red line says how many things "need fixing before it can be published". Press it to read them.
3. The steps with a problem are marked in the drawing. Open each one and put it right, then save again.

**On the phone**

It is the same in your phone's browser.

**In chat**

Send `publish` and the workflow's name. If it is not ready, Taskiem says what is missing.

**What happens next:** when nothing is left, the red line goes. You can save a draft with things still to fix, and finish it another day.

**To undo it:** there is nothing to undo.

### Put two people's changes together

You and Tunde open the same workflow. He saves first. When you save, Taskiem joins his changes and yours.

**On the web**

1. Press **Save draft** as usual. If you changed different steps, you read "merged with changes saved since you started", and you are done.
2. If you both changed the same step, **Resolve conflicting edits** opens.
3. For each part, choose **Yours** or the other version.
4. Press **Save merged version**.

The two sides are shown as code, even if you never use code. Look for your own words between the quotation marks, such as the message. If you cannot tell, press **Cancel** and speak to the other person first.

**On the phone**

It is the same in your phone's browser.

**In chat**

If the workflow changed since you began, Taskiem says so and does not save. Make the change on the web.

**What happens next:** one new version holds both people's work. The one you did not choose is still in the older version.

**To undo it:** open the older version and press **Bring this version back**.

## Every setting

Building has no settings of its own. What each step asks for is in "A step's window", and every kind of step is in "Every kind of step". The workflow's name and who can start it are on its **Settings** tab.

## Messages it sends

Building, saving and testing send nothing. A workflow sends messages only once it is published, or when somebody presses **Start run**.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Add a step to Yes of “Is it so?” first: a path can't be empty. Or delete what you don't need." | A path has no step in it. The name in the message is the step's own. | Add a step to that path. If something should happen only when the answer is no, turn the rule round, because the No path may stay empty and the Yes path may not. |
| "Those two can't be joined: join steps in the same path, without going round in a circle." | You joined a step to one before it, or to one in another path. | Join it to a step that comes later in the same path. |
| "Add a step first: then test it with sample data." | The drawing has only the first card. | Add a step. |
| "Nothing matches. Try other words, or describe it below." | No step has all the words you typed. | Use fewer words, or press a group. |
| **Test this step** seems to do nothing | Something the step needs is empty. The message is on the page behind the window. | Press **Done** and read it, then fill in what is missing. |
| **Change it with AI** cannot be pressed | You have changes that are not saved. | Press **Save draft** first. |
| "Version 5 was saved while you were editing, and changes the same parts. Choose which to keep." | Another person changed the same step. | Choose a side for each part. |
| "This workflow is managed in Git" | Your business keeps its workflows in a code store. | Ask the person who looks after it. |
| "You cannot build workflows in …" in chat | You are not an **Owner**, **Admin** or **Builder** there. | Ask an owner. |
| "I could not draft a workflow for that which passes Taskiem's checks." in chat | Taskiem did not understand what starts it, or what to do. | Say both: when it happens, and what should be done. |
| No **Save draft** | Nothing has changed, or you may only look. | If you should be able to build, ask an owner for the **Builder** role. |

## What it does not do

- It does not make the workflow live. Publishing does.
- It does not change runs that have already started.
- It does not keep unsaved changes after you close the browser tab.
- It does not show you the other person's changes as they type.
- The phone app cannot build. It opens your browser.

## Questions people ask

**Will I spoil a workflow that is working if I change it?**
No. The live version goes on until an owner or an admin publishes your new one.

**Do I need to know how to code?**
No. Nearly every step is filled in with plain boxes and lists. The group called **Advanced** is for technical people, and you can leave it alone.

**How do I put a step in the middle?**
Press the **+** on the line between the two steps.

**Can two things happen at the same time?**
Yes. Add the step **Do these together** and put one thing in each path.

**I pressed Backspace and a step went away. Can I get it back?**
Yes. Press **Undo** at the top.

**Does it cost anything to build and test?**
Building and testing by hand cost nothing extra. When you describe a job and Taskiem draws it, that uses some of your plan's AI for the month.

## Related

- Workflows (`building/workflows`): the list of them, and how to start a new one.
- Templates (`building/templates`): workflows that are already written.
- Build with AI (`building/build-with-ai`): say what you want, and Taskiem draws it.
- What starts a workflow (`building/what-starts-a-workflow`): the first card.
- A step's window (`building/step-window`): filling in and testing one step.
- Every kind of step (`building/steps`): what each step does.
- Publish a workflow (`building/publish-a-workflow`): making it live, and older versions.
- Before it can run (`building/before-it-can-run`): the things to connect or fill in.
