---
id: building/workflow-settings
title: Workflow settings
area: building
also_called: [Settings tab of a workflow, Allowed hosts, allow-list, allowed websites, host is not on the allow-list, egress denied, let a workflow call another system, allow a web address, API address, where workflows may send requests, block an address, remove a host]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: [the technical parts turned on for Allowed hosts]
on: [web]
sources: [web/src/pages/Settings.tsx, web/src/pages/Editor.tsx, web/src/forms/RolePicker.tsx, web/src/environments.tsx, web/src/auth.tsx, api/admin.go, api/server.go, engine/runtime/config.go, engine/egress/egress.go, engine/runtime/httpstep.go, engine/runtime/codestep.go, engine/access/access.go]
verified: bdc756d52
---

# Workflow settings

## What it is

A **workflow** is a job Taskiem does by itself. Its settings are in two places. Each workflow has a **Settings** tab of its own. And one setting, **Allowed hosts**, is for all your workflows together. This page says what is on the tab and where each part is explained, and then tells all about **Allowed hosts**.

If nobody in your business writes code or connects a system by its web address, you do not need **Allowed hosts**.

Two technical steps can talk to any other computer system: **Call a web address** and **Run code**. So that they cannot send your data just anywhere, they may reach only the addresses on your list of **Allowed hosts**. The list is empty until you add one.

For example, Ada's rice supplier has a stock system at `stock.rice-supplier.example`. Her technical person builds a workflow that asks it for prices. An owner or an admin first adds that name to **Allowed hosts**.

Services with their own step, such as Paystack, Slack or Google Sheets, do not need to be on the list.

## When to use it

- You look for a setting of a workflow, and do not know which page tells about it.
- You are adding a **Call a web address** or a **Run code** step.
- A run failed with "host is not on the allow-list".
- You want to see which outside systems your workflows may reach.

## Words you will see

- **Host**: the name in a web address, without the rest. In `https://api.example.com/orders`, the host is `api.example.com`.
- **Environment**: a place where workflows run. **prod** is real work, and **dev** is for trying things. Each has its own list.
- **HTTP step**: the words on this screen for the step **Call a web address**.
- **The technical parts**: extra settings hidden until an owner or an admin turns them on.
- **Run**: one time a workflow does its job.

## Where to find it

- **Web, one workflow:** open **Build**, **Workflows**, press the workflow, and choose its **Settings** tab.
- **Web, Allowed hosts:** in the menu, choose **Settings**, then **Secrets & settings**, and go down to **Allowed hosts**. If it is not there, find **Advanced** on the same page and turn on **Show the technical parts**. That changes what everybody in the business sees.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser.
- **Chat:** no.

### What is on a workflow's Settings tab

| Part | What it is for | Explained in |
| --- | --- | --- |
| **Name**, **Description** | What the workflow is called, and your own notes | Workflows, and Publish a workflow |
| **Who can start it** | Which roles may start it by hand | Publish a workflow |
| **Use it from chat** | Lets your people call it by a word in the chat | Your own tools |
| **When it runs** | What starts it: a time, a payment, an order, a form, a person | What starts a workflow |
| The first line, with **dev** and **prod** | Which version works in each environment | Publish a workflow |
| **Where it starts** | The web address another system calls | Start from another app |

With the technical parts on there is more: **Validate** (Code and JSON), **Inputs schema**, **What it gives back** and **Run settings** (Run settings).

What you change on the tab is a draft, as when you change a step. It counts after **Publish**.

## Who can use it

An **Owner**, an **Admin** and a **Builder** can change a workflow's **Settings** tab, and an owner or an admin publishes it. An **Operator**, an **Approver**, an **Auditor** and a **Viewer** can look. A **Cashier** or a **Shift manager** cannot open workflows.

**Allowed hosts** is different. An **Owner** and an **Admin** can see the list, add to it and remove from it. A **Builder** can open **Secrets & settings**, but **Allowed hosts** is not shown to them. They must ask an owner or an admin. Nobody else sees it.

## How to

### Let your workflows reach a system

Only add a system you know and trust. Every workflow of the business can then send to it.

**On the web**

1. Open **Secrets & settings**.
2. At the top, choose the environment. For real work, choose **prod**.
3. Under **Allowed hosts**, type only the name, in small letters, such as `api.example.com`. Leave out `https://` and all that comes after the name.
4. Press **Allow host**.

If the system wants a key, keep the key under **Secrets** on the same page. Never put it in the address or in a step.

**On the phone**

The phone app does not have this. It works in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Host allowed", and the name joins the list. Workflows can reach it at once, without being published again.

**To undo it:** press **Remove** beside the name. See the next task.

### Take a system off the list

**On the web**

1. Open **Secrets & settings**, and choose the environment at the top.
2. Under **Allowed hosts**, press **Remove** beside the name.
3. Taskiem asks first, and names the live workflows that call it. Read them, then agree.

**On the phone**

The phone app does not have this. It works in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Host removed". From then on, each step that calls the name fails. Taskiem cannot name a workflow that calls it from code, or that makes the address with a formula. So check those yourself.

**To undo it:** type the name again and press **Allow host**.

## Every setting

### Allowed hosts

- **What it does:** says which outside systems **Call a web address** and **Run code** may reach.
- **Choices:** one name, such as `api.example.com`, or `*.example.com` for every name that ends with `.example.com`. The second does not cover `example.com` itself: add that too if you need it.
- **Starts as:** "None yet."
- **When you change it:** it counts at once, for every workflow in that environment.
- **Who can change it:** an owner and an admin.
- **Where:** web, **Settings**, **Secrets & settings**, **Allowed hosts**, with the technical parts on.

Turning the technical parts off hides the list. It still counts.

## Messages it sends

None. Adding or removing a host is written in the **Audit log**.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "host must be a lower-case DNS name, optionally starting with "*."" | You typed the whole address, a capital letter or a space. | Type only the name, in small letters. |
| "your workflows may not reach … yet. An owner or an admin adds it under Allowed hosts in Settings." in a run | The step called a name that is not on the list of that environment. | Add it, then start the run again. |
| It is on the list, but it is still refused | It is on the list of **dev** and the run is in **prod**, or the name is not the same. | Choose **prod** at the top and compare each letter. |
| It says a redirect "is not on the allow-list" | The system sent the call on to another name. | Add that name too, if you trust it. |
| **Allowed hosts** is not on the page | The technical parts are off, or you are not an owner or an admin. | Ask an owner or an admin. |

The page also says "Private and metadata addresses are always refused." A system that only works inside your office cannot be reached, and **Allow host** says so for an address such as `192.168.1.10`. Ask your technical person to give it a public address.

## What it does not do

- It does not check if a system is safe or honest.
- It does not decide who may send things **to** Taskiem.
- It cannot warn you about every name. When you publish, Taskiem says if a **Call a web address** step names a system that is not on the list. It cannot see a name that is in code or made by a formula.
- It does not change what connected services, such as Paystack, can reach.

## Questions people ask

**Do I add Paystack or WhatsApp here?**
No. Connect them under **Connections**.

**Can I allow everything?**
No. You add each name. Add only what a workflow needs.

**Can I allow one host for one workflow only?**
No. The list is for all workflows in that environment.

**I added the wrong one. Is that dangerous?**
Nothing is sent to it unless a step calls it. Press **Remove** beside it.

## Related

- Every kind of step (`building/steps`): Call a web address and Run code.
- Connections (`building/connections`): services that need no place on this list.
- Secrets and variables (`building/secrets-and-variables`): where a key is kept.
- Environments (`building/environments`): dev and prod.
- Run settings (`building/run-settings`): how long and how many at a time.
- Publish a workflow (`building/publish-a-workflow`): who can start it, and making a change count.
- Your own tools (`chat/your-own-tools`): the part called Use it from chat.
- What starts a workflow (`building/what-starts-a-workflow`): the part called When it runs.
- Make your own connector (`building/make-your-own-connector`): another way to reach a system.
