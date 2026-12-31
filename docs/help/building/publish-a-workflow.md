---
id: building/publish-a-workflow
title: Publish a workflow
area: building
also_called: [make it live, go live, turn on a workflow, activate, deploy, draft, version, earlier version, go back to the old version, Bring this version back, roll back, Waits for Promote, who can start it, second person must publish, four-eyes, Publishing to review, promote, staging, prod, stop a workflow]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: [a workflow with at least one step]
on: [web, chat]
sources: [web/src/pages/Editor.tsx, web/src/pages/Approvals.tsx, web/src/pages/Readiness.tsx, web/src/pages/Workflows.tsx, web/src/forms/RolePicker.tsx, web/src/environments.tsx, web/src/lib/flow.ts, api/workflows.go, api/governance.go, api/environments.go, api/storefront_replace.go, api/start_roles.go, api/saved_offer.go, api/chat_publish.go, api/chat_office_do.go, api/remote.go, api/ops_switches.go, engine/switches/switches.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 98fa5d1ab
---

# Publish a workflow

## What it is

A **workflow** is a job Taskiem does by itself. While you build it, it is a **draft**: only saved words that do nothing. **Publish** makes it live. From then on it does its job, sends its real messages and makes its real payments.

For example, Ada has a workflow that tells her when an order comes in. She changes the message and presses **Save draft**. The old message still goes out. She presses **Publish**, and the next order uses the new one.

## When to use it

- Your new workflow is tested, and you want it to start working.
- You changed a live workflow, and the change should count.
- Somebody asked you to agree to their change.
- You want only some people to start it.

## Words you will see

- **Version**: a copy of the workflow, with a number. Each save makes a new one, and old ones are kept.
- **Draft**: a version that is only saved.
- **Live**, or **published**: the version that works now. Only one can be live.
- **Deprecated**: an old version that was live before.
- **Run**: one time the workflow does its job.
- **Environment**: a place where workflows run. **prod** is real work. **dev** is for trying things, and most businesses never look at it.
- **Promote**: to move a version from one environment to the next.
- **Publishing to review**: versions that wait for a second person's yes.

## Where to find it

- **Web:** open **Build**, **Workflows**, and press the workflow. **Publish** is at the top right. The version picker is beside it, once there are two versions.
- **Web, to agree to someone's version:** choose **Approvals** in the menu, and look for **Publishing to review**.
- **Phone:** the phone app does not have a button for this. Open Taskiem in your phone's browser, or type it in the chat with Taskiem.
- **Chat:** type `publish` and the workflow's name.

## Who can use it

| Who | What they can do |
| --- | --- |
| **Owner**, **Admin** | Publish, stop, promote, and agree to someone's version |
| **Builder** | Save drafts and change settings. They have no **Publish** button, and ask an owner or an admin |
| **Operator**, **Approver**, **Auditor**, **Viewer** | Look, and open earlier versions |
| **Cashier**, **Shift manager** | Cannot open workflows |

Publishing from WhatsApp, Telegram or Slack may not be on yet for every business.

## How to

### Make a workflow live

**On the web**

1. Open the workflow. Press **Test workflow** first: nothing is sent in a test.
2. Press **Publish**. It saves your changes too.
3. If you see **Before it can run**, something is missing. Fix each line, then press **Publish** again.
4. If Taskiem names something to know first, it has saved your version but not published it. It does this when a step pays and nobody is asked first, when a step pays, sends or deletes even after a "no", or when a value or an allowed web address is missing. Press **Not now, I will change it**, or **Publish anyway**.
5. If a red line says things "need fixing before it can be published", press it, and press each problem to go to its step.

**On the phone**

Open the **Chats** tab, then **Taskiem**, and type `publish` and the name. Or use your phone's browser.

**In chat**

Type `publish` and the name, such as `publish order teller`. If there is something to know first, Taskiem says it and asks "Publish order teller anyway? Reply yes or no." Then it answers "order teller is published: it works from now on."

**What happens next:** you see "Version 2 is published; new runs use it." The one that was live before is now deprecated. Runs that had already started go on with the version they began with. From now on its messages are real.

**To undo it:** type `stop` and the name in chat. Nothing sent can be called back. No button on the web stops a workflow.

### See what a version changes

**On the web**

1. Open the workflow, and choose the version in the version picker at the top.
2. Press **What changed in version**. It lists the changes in plain words, against the version before.

Opening an earlier version changes nothing. If you have unsaved changes, Taskiem asks "Discard unsaved changes?" first.

**On the phone**

The phone app does not have this. On a narrow screen the version picker is hidden in the browser too, so use a computer.

**In chat**

You cannot do this in chat.

**What happens next:** you can read that version. To make it work again, press **Bring this version back**. The next task tells how.

**To undo it:** choose the newest version in the picker.

### Go back to how it was before

**On the web**

1. Choose the version that worked in the version picker.
2. Press **Bring this version back**. Do not change anything first. Changes you make on an old version are joined with what was changed since, so you would not get the old one as it was.
3. Look it over. It is now a new draft.
4. Press **Publish**.

If the new version is doing harm now, stop the workflow in chat first.

**On the phone**

Type `stop` and the name in the chat with Taskiem. Bring the old version back in a browser on a computer.

**In chat**

Type `stop` and the name. You cannot go back a version in chat.

**What happens next:** after step 2 you see "Version 2 is back as version 5, a draft." Nothing running changes until you publish it.

**To undo it:** choose the version you came from, and bring that one back.

### Publish when a second person must agree

An owner can turn on a rule that every publish needs two people. See Two-person rules.

**On the web**

1. Press **Publish** as usual. You see "Version 2 is waiting for a second person to publish it (Approvals → Publishing to review)."
2. Taskiem tells the others who can publish that it waits for them.
3. They open **Approvals**. Under **Publishing to review** they press the name to look at it, and read what it changes.
4. They press **Publish** or **Reject**.

You cannot agree to a version you wrote or asked to publish, even when nobody else in the business can.

**On the phone**

You can ask by typing `publish` and the name in the chat with Taskiem. To agree, open Taskiem in your phone's browser.

**In chat**

`publish` and the name asks. Taskiem answers "order teller waits for a second person to publish it: they decide under Approvals in Taskiem." You cannot agree in chat.

**What happens next:** with **Publish**, it goes live at once. With **Reject**, it stays a draft. The one who asked is told the answer, with the reason if one was given.

**To undo it:** you cannot take the request back yourself. Ask the second person to press **Reject**.

### Choose who may start it

This is for a workflow that somebody starts by hand.

**On the web**

1. Open the workflow and choose **Settings**.
2. Under **Who can start it**, tick the roles.
3. Press **Publish**.

**On the phone**

The phone app does not have this. It works in your phone's browser.

**In chat**

You cannot change this in chat.

**What happens next:** people with another role are refused, with words such as "Only admins and owners can start “Gate test”." Owners can always start it. A workflow that starts by a time, a payment or an order still starts by itself.

**To undo it:** take the ticks off and publish again. With no tick, everyone who can start runs may start it.

### Move a version to the next environment

If you have never heard of environments, you do not need this. It shows only when the technical parts are on, or when somebody set prod to take versions from another environment.

**On the web**

1. Publish the workflow. It goes to the first environment, such as dev, but not to prod. You see "Version 2 is published, but it does not run yet", and the badge says **Waits for Promote**.
2. Try it there.
3. On its **Settings** tab, the first line shows the version in each environment. Press **Promote v2 from dev**.

**On the phone**

The phone app does not have this.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Promoted", and prod now runs that same version. Its messages and payments are real.

**To undo it:** type `stop` and the name in chat. It stops in prod.

## Every setting

### Description

- **What it does:** says in your own words what the workflow is for.
- **Choices:** any words, or empty.
- **Starts as:** empty.
- **When you change it:** it changes nothing the workflow does. Saving it makes a new version.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, on the workflow's **Settings** tab.

### Who can start it

- **What it does:** says who may start this workflow by hand.
- **Choices:** a tick for each role that can start runs: admin, builder, operator, and roles your business made. The number is how many people have it.
- **Starts as:** no tick: "Everyone who can start runs, on the web, in the app, by the API and with run in WhatsApp, Telegram and Slack."
- **When you change it:** it counts from the next publish. Owners are never left out.
- **Who can change it:** an owner, an admin and a builder. A builder's change waits until somebody publishes it.
- **Where:** web, on the workflow's **Settings** tab.

### When a form of your storefront already starts another workflow

One form on your storefront, such as the order form, starts only one workflow. If another one has it, **Publish** stops and asks.

- **What it does:** decides which workflow gets the form.
- **Choices:** the table below.
- **Starts as:** not decided. Your version is saved, but not live.
- **When you change it:** runs already started carry on.
- **Who can change it:** an owner and an admin.
- **Where:** web, on the workflow, after you press **Publish**.

| Button | What happens |
| --- | --- |
| **Replace it with this one** | The other workflow stops getting the form, and this one gets it. Be careful with **Orders**: replacing it means it no longer handles your orders. |
| **Make a new action for this workflow** | A second form like it is made for this workflow, switched off. Turn it on under **Storefront**, **Forms**. |
| **Keep** and the other's name, such as **Keep Orders** | Nothing changes. Yours stays a draft. |

When two people must agree to each publish, **Replace it with this one** is not offered. Taskiem says why.

## Messages it sends

Publishing sends no message to customers.

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| A version waits for you to publish it | The others who can publish, not the one who wrote it or asked | Somebody presses **Publish** and two people are needed | By turning off the two-person rule |
| It is published, or it was not | The one who asked | A second person decides | The same |

Once live, the workflow sends what its steps say.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| No **Publish** button | You are a builder, or only look. | Ask an owner or an admin. |
| **Publish** is grey | This version is live already. | Change something first. |
| "Version 2 is saved, but not published yet: fix these, then publish again." | Something it needs is missing. | Fix each line under **Before it can run**. |
| "1 thing needs fixing before it can be published" | A step is not filled in, or has a mistake. | Press the line, then the problem. |
| No **Publish** button on an old version | It was live before, and a newer one took its place. | Press **Bring this version back**, then publish. |
| "“…” goes ahead even if the answer to “…” is no." | The step after an approval does not wait for a yes. | See An approval in a workflow. |
| "publishing needs a second person: not whoever asked, nor the version's author" | You asked for it or wrote it. | Another owner or admin decides. |
| "promotion needs a second person: not the version's author, nor whoever deployed it to dev" | The same rule, for **Promote**. | Another owner or admin promotes it. |
| "this workflow is managed in Git: change … in … and push" | Your technical person keeps it in Git. | Ask them. |
| "Taskiem has paused publishing for everyone for now. What is live goes on, and your changes are kept. Try again later." | Taskiem paused it. | Try later. Your draft is safe. |
| "You cannot publish workflows in …; ask the owner." in chat | Your role cannot publish. | Ask an owner or an admin. |
| "This workflow is stopped: it starts nothing until it is published again." | Somebody stopped it in chat. | Press **Publish**, or type `publish` and its name in chat. |
| **Waits for Promote** | Prod takes only versions that are promoted. | Press **Promote** on the **Settings** tab. |

## What it does not do

- It cannot be set to publish at a later time.
- It does not make an old version live with one press. It comes back as a draft first.
- It does not run the job at once. The workflow waits for what starts it.
- No button on the web takes a workflow off.

## Questions people ask

**I saved. Why does nothing change?**
Saving makes a draft. Press **Publish**, or ask an owner or an admin.

**What happens to jobs that are half done when I publish?**
They finish with the version they started with.

**Can my builder publish without me?**
No. A builder only saves drafts.

**We are only one owner and nobody else. Can I use the two-person rule?**
Do not turn it on. You could not agree to your own versions, and nothing would be published.

**How do I turn it off for some days?**
Type `stop` and its name in chat. To start it again, type `publish` and its name, or press **Publish** on the web.

## Related

- Before it can run (`building/before-it-can-run`): what may be missing, and how to fix it.
- Build a workflow (`building/build-a-workflow`): saving, testing and changing.
- Workflows (`building/workflows`): the list, and stopping one.
- Start a run (`building/start-a-run`): starting it by hand.
- Two-person rules (`building/two-person-rules`): when each publish needs two people.
- Environments (`building/environments`): dev, prod and promotion.
- Run settings (`building/run-settings`): how long history is kept, and how many at a time.
