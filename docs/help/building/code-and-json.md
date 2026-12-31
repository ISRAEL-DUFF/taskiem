---
id: building/code-and-json
title: Code and JSON
area: building
also_called: [Code tab, JSON tab, write a workflow in code, TypeScript, SDK, edit as JSON, Edit this step as JSON, Apply to workflow, Discard changes, Validate, copy a workflow, paste a workflow, definition, wd/v1, taskiem codegen]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: [the technical parts turned on, by an owner or an admin]
on: [web]
sources: [web/src/pages/Editor.tsx, web/src/canvas/StepPanel.tsx, web/src/lib/flow.ts, web/src/pages/Settings.tsx, api/code.go, api/workflows.go, api/server.go, engine/flowcode/flowcode.go, engine/access/access.go, schemas/wd-v1.schema.json]
verified: 593a35549
---

# Code and JSON

## What it is

This page is for people who write code. If you do not know what JSON or TypeScript is, you do not need it. All that most businesses build can be made on the **Build** tab.

A **workflow** is a job Taskiem does by itself. You see it as a drawing, but it can also be read and changed as text. There are three ways:

| Where | What it shows | Good for |
| --- | --- | --- |
| **Code** tab | The whole workflow as TypeScript | Writing many steps fast |
| **JSON** tab | The whole workflow as JSON, which is how Taskiem keeps it | Copying a workflow, or changing a setting that has no box |
| **Edit this step as JSON**, in a step's window | One step | A small change to one step |

All three change the same draft as the drawing.

For example, Ada's technical person wants the same workflow for her second shop. He copies the text of the **JSON** tab, makes a new workflow, pastes it there, and changes the name and the messages.

## When to use it

- You write code, and typing is faster for you than pressing.
- You want to copy a workflow, or send it to a colleague to read.
- A step needs a setting that its window does not show, such as an approval policy.

## Words you will see

- **JSON**: a way to write facts as text, with names in quotes and brackets around lists.
- **TypeScript**: a programming language.
- **Definition**: the full text of a workflow. **wd/v1** is the name of its form.
- **@taskiem/sdk**: the ready words the **Code** tab uses.
- **Compile**: to turn the code into a workflow.
- **Validate**: to check that a workflow could be published.
- **The technical parts**: extra settings hidden until an owner or an admin turns them on.

## Where to find it

- **Web:** open **Build**, **Workflows**, and the workflow. **Code** and **JSON** are tabs at the top, after **Settings**. **Validate** is on the **Settings** tab. If they are not there, an owner or an admin must first open **Settings**, **Secrets & settings**, **Advanced**, and turn on **Show the technical parts**. That changes what everybody in the business sees.
- **Phone:** the phone app does not have this. Use a computer.
- **Chat:** no.

## Who can use it

An **Owner**, an **Admin** and a **Builder** can change a workflow this way. Only an owner or an admin can publish it. An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can read it. For them the text can be read and copied, not changed. A **Cashier** or a **Shift manager** cannot open workflows.

Never write a password, a key or a PIN in the text. Everybody who can open the workflow can read it, and old versions keep it. Keep keys in **Secrets & settings**, **Secrets**, and name them in the text, as in `=secrets.name`.

## How to

### Change a workflow as code

**On the web**

1. Open the **Code** tab, and wait until the code comes.
2. Change it in the box.
3. Press **Apply to workflow**. It says **Compiling…** for a moment.
4. Open the **Build** tab, and check the drawing.
5. Press **Save draft**, and test it.

Press **Apply to workflow** before you open another tab. If you forget, Taskiem asks first: "The code you typed is not applied yet, and is lost when you leave this tab. Leave it?"

Taskiem writes the code again after you apply it. Your notes and your own helper lines are gone from it, and only what they did stays. If you want to keep your own code, keep it in a file outside Taskiem.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** the drawing changes, and the top says **Unsaved changes**. Nothing is live until it is published.

**To undo it:** before you apply, press **Discard changes**. After, press **Undo** at the top.

### Change or copy a workflow as JSON

**On the web**

1. Open the **JSON** tab.
2. Change the text. It counts as you type, as soon as it is right. There is no button.
3. If a red line comes under the box, read it. The last text that was right is kept until you correct it.
4. Press **Save draft**.

To copy a workflow, select all the text and copy it. Make a new workflow, open its **JSON** tab, and write down the `id` it has. Paste over all that is there. Put its own `id` back, so that the two are not mixed up, and change the `name`. A copy in another business also needs its own connections, tables and values.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** the drawing changes with the text.

**To undo it:** press **Undo** at the top, or leave without saving.

### Change one step as JSON

**On the web**

1. On the **Build** tab, open the step.
2. At the bottom of its window, press **Edit this step as JSON**.
3. Change the text and press **Done**.

The step's `id` cannot be changed there. Change it in the box called **ID**.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** the boxes above show the new values. A setting that has no box stays, though you do not see it.

**To undo it:** press **Undo** at the top.

### Check it before you publish

**On the web**

1. Open the **Settings** tab and press **Validate**.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Valid: this version can be published.", or a red line with what needs fixing. It checks what is on the screen, also when you have not saved it. **Validate** does not look for missing connections, tables or values. **Publish** does.

**To undo it:** there is nothing to undo. It only checks.

## Every setting

### The text of the workflow

- **What it does:** holds everything about the workflow.
- **Choices:** the parts in the table below.
- **Starts as:** what you built on the other tabs.
- **When you change it:** it changes the draft. The next published version uses it.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the **JSON** tab, with the technical parts on.

| Part | What it holds |
| --- | --- |
| `schema` | Always `wd/v1` |
| `id`, `version` | The name Taskiem uses inside, and a number |
| `name`, `description` | What people read |
| `trigger` | What starts it |
| `inputs` | The facts it is given |
| `steps` | The list of steps. Each needs an `id` and a `type`. `needs` lists the steps that come before it. |
| `roles` | Who may start it by hand |
| `outputs` | What it gives back to other workflows |
| `settings` | Run settings |

Code and JSON do not get past any rule. Everything is checked as when you use the drawing.

## Messages it sends

None. Applying, saving and checking send nothing.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| No **Code** or **JSON** tab | The technical parts are off. | Ask an owner or an admin. |
| "flow code:" and two numbers and a reason | The code has a mistake. The first number is the line, the second is the place in it. | Correct it, and apply again. |
| "is not available to flow code; only @taskiem/sdk and @taskiem/connectors" | You used an outside package. | Take it out. To call another system, use a **Call a web address** step. |
| "Not valid JSON yet; the last valid value is kept." | A quote, a comma or a bracket is missing. | Correct it. |
| ""steps" must be a list of steps ([ ... ])." | The list has another name or form. | Write `"steps": [ ... ]`. |
| "step … needs a "type"" | A step does not say what it is. | Add its `type`. |
| "The id stays …: change it in the ID field." | You changed the `id` in a step's JSON. | Use the box **ID**. |
| My code is gone | You left the tab before you pressed **Apply to workflow**. | Type it again. Keep a copy next time. |

## What it does not do

- It does not keep your notes or your own way of writing the code.
- It cannot use outside packages.
- It does not copy secrets, connections or tables with the text.
- It does not make anything live. **Publish** does.

## Questions people ask

**Can I copy my workflow to my other business?**
Yes, with the **JSON** tab. Then connect the services and make the tables there.

**Must I learn code to use Taskiem?**
No. The **Build** tab, templates and Build with AI do it without code.

**Does a change in the text change the live workflow?**
No. It changes a draft, until an owner or an admin publishes it.

**Where do I write a small program that a workflow runs?**
In a **Run code** step. This page is about the workflow itself.

## Related

- Build a workflow (`building/build-a-workflow`): the same work without code.
- Every kind of step (`building/steps`): Run code, and the other technical steps.
- A step's window (`building/step-window`): the boxes of one step.
- Run settings (`building/run-settings`): the settings part.
- Publish a workflow (`building/publish-a-workflow`): making it live.
- Git (`building/git`): keeping workflows in a code store.
- Secrets and variables (`building/secrets-and-variables`): where keys are kept.
