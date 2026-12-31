---
id: building/roles-for-building
title: Roles for building
area: building
also_called: [builder, operator, approver, who can make workflows, who can publish, who can start a run, who can cancel a run, who can see workflows, workflow permissions, give someone access to automation, requires workflow.publish, requires run.start]
for: [owner, staff]
who_can_see: [everyone]
who_can_change: [owner, admin]
needs: [a confirmed email to give a role]
on: [web]
sources: [engine/access/access.go, api/server.go, api/repair.go, web/src/pages/Editor.tsx, web/src/pages/Run.tsx, web/src/pages/Workflows.tsx, web/src/pages/Forms.tsx, web/src/pages/Tables.tsx, web/src/pages/Members.tsx, web/src/App.tsx]
verified: 593a35549
---

# Roles for building

## What it is

A **workflow** is a job that Taskiem does by itself, step by step, such as sending the rider when a customer pays. One time that it does the job is a **run**. This page says who may make workflows, make them live, start them, stop them and say yes when they ask.

For example, Mama Titi has a nephew who is good with computers. She gives him the **Builder** role. He makes the workflow that thanks each customer after a sale. It is only a draft until Mama Titi, the owner, presses **Publish**.

If you run the business alone, you are the **Owner** and may do all of this. You do not need this page.

## When to use it

- You want somebody to build for you, without letting them make things live.
- You want a trusted person to start and stop jobs, and not change them.
- You want somebody to answer approvals and do nothing else.
- Someone says that a button is missing.

## Words you will see

- **Role**: what a person may see and do in your business. A person can have more than one.
- **Draft**: a workflow, or a change to one, that is not live yet.
- **Publish**: to make it live.
- **Run**: one time that a workflow did its job.
- **Cancel run**: to stop a run that is going.
- **Approval**: a question that a workflow asks a person, and waits for.

## Where to find it

- **Web:** in the menu, under **Team**, choose **Members & keys**. Your own role is under your name, at the bottom of the menu.
- **Phone:** you cannot give these roles in the app. Open Taskiem in your phone's browser.
- **Chat:** you cannot give these roles in chat.

On a small screen, press **Menu** at the bottom first.

## Who can use it

An owner gives and takes every role. An admin gives and takes them too, except **Owner**, **Approver**, **Gate** and business roles.

The roles here are in every plan. Only the Enterprise plan can make a role of its own.

## How to

### Choose the right role

**On the web**

1. Read down the first column of this table, and find what the person must do.
2. Give the role that says yes and allows no more than they need.

| The person must | Owner | Admin | Builder | Operator | Approver | Auditor | Viewer | Shift manager | Cashier |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| See workflows and their versions | Yes | Yes | Yes | Yes | Yes | Yes | Yes | No | No |
| Make and change workflows and forms, as drafts | Yes | Yes | Yes | No | No | No | No | No | No |
| Make them live (**Publish**) | Yes | Yes | No | No | No | No | No | No | No |
| See the runs, and what happened in each | Yes | Yes | Yes | Yes | Yes | Yes | Yes | Yes | No |
| Start a run | Yes | Yes | Yes | Yes | No | No | No | No | No |
| Stop a run (**Cancel run**) | Yes | Yes | No | Yes | No | No | No | No | No |
| Settle a step whose result is not known | Yes | Yes | No | Yes | No | No | No | No | No |
| Decide approvals | Yes | No | No | No | Yes | No | No | No | No |
| See the lists and tables | Yes | Yes | Yes | Yes | No | Yes | Yes | Yes | Yes |
| Change the lists and tables | Yes | Yes | Yes | No | No | No | No | Yes | Yes |
| Manage connections, secrets, alerts and approval policies | Yes | Yes | No | No | No | No | No | No | No |
| Connect Git, or upload a connector of your own | Yes | Yes | No | No | No | No | No | No | No |
| Set the two-person rules | Yes | No | No | No | No | No | No | No | No |
| Read reports and the audit log | Yes | Yes | No | No | No | Yes | No | No | No |

An admin sees **Approvals**, for shop orders and for publishing. An admin does not decide other approvals.

**What happens next:** nothing changes until you give the role.

**To undo it:** there is nothing to undo.

### Give somebody a role for building

**A builder and an operator can start a live workflow for real. If it pays or sends messages, that money and those messages go.** Give these roles to people you trust with that.

**On the web**

1. In the menu, under **Team**, choose **Members & keys**, and press **Invite someone**.
2. Type their **Email**. For a person who is in already, use the email beside their name.
3. Under **Roles**, tick **builder**, **operator** or **approver**. Take the tick off **viewer**: these roles can see workflows without it.
4. Press **Send the invitation**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** a new person gets an email with a link, if email is on for your business. For a person who is in already, it says "Role given", the role works at once, and they get no email. Tell them to load the page again.

**To undo it:** on **Members & keys**, press the × on the role. If it is their only role, they leave the business.

### Let one person build and another make it live

**On the web**

1. Give the first person **builder**.
2. Tell them to build, and to tell you when the draft is ready. Nobody is told by Taskiem.
3. As an owner or an admin, open the workflow, read **What changed**, and press **Publish**.

**On the phone**

You cannot build or publish in the app.

**In chat**

A builder who makes a tool with Taskiem in chat still needs an owner or an admin to publish it.

**What happens next:** the new version is live. Runs that were going finish on the version they started with.

**To undo it:** an owner or an admin publishes the earlier version again.

## Every setting

Nothing can be changed in these roles. This part says what each one is for.

### Builder

- **What it does:** makes and changes workflows and forms as drafts, tests them, starts runs, and changes lists and tables.
- **Choices:** given or not given.
- **Starts as:** not given.
- **When you change it:** at once. If you take it away, what the person built stays.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Members & keys**. In the menu, a builder finds Workflows, Forms, Activity, Tables, Pages, Templates, Dashboard, Connector catalogue and Approval policies, under **Build**. There is no **Publish** button for them.

### Operator

- **What it does:** starts and stops runs, and settles a step whose result is not known. An operator also makes invoices, writes down money and gives tasks.
- **Choices:** given or not given.
- **Starts as:** not given.
- **When you change it:** at once. Runs that they started go on.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Members & keys**. An operator can open a workflow and press **Start run**, but cannot change it.

### Approver

- **What it does:** decides approvals that ask for **approver**, or for nobody in particular. An approver can see workflows and runs, but not tables, money or orders.
- **Choices:** given or not given.
- **Starts as:** not given.
- **When you change it:** at once. If you take it away, what waits for approvers waits for the others who have the role.
- **Who can change it:** an owner.
- **Where:** web, **Members & keys**.

### Viewer and Auditor

- **What it does:** both look at workflows, runs and tables, and change nothing. An auditor also reads the reports and the audit log.
- **Choices:** given or not given.
- **Starts as:** **viewer** is ticked when you invite somebody.
- **When you change it:** at once.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Members & keys**.

## Messages it sends

- A new person who is invited gets an email, if email is on.
- Nobody is told when a role is added to a person who is in already, or taken away.
- Nobody is told when a builder's draft is ready.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Your role does not open that page. Ask an owner |
| No **Publish** button on a workflow | You are not an owner or an admin. Ask one to publish it |
| No **Start run** button | Your role cannot start runs, or the workflow is not live yet |
| No **Cancel run** button | You are a builder, an approver, an auditor, a viewer or a shift manager. Ask an operator, an admin or an owner |
| A shift manager cannot open **Workflows** | The role shows **Activity**, but not the workflows themselves. Add **viewer** |
| "requires workflow.publish", "requires run.start" or another "requires" | Your role does not hold what is named. The table on this page shows who does |
| "publishing needs a second person: not whoever asked, nor the version's author" | A two-person rule is on. Another owner or admin must agree |

## What it does not do

- A role is for the whole business. You cannot give somebody only one workflow, or only the test place.
- There is no ready-made role that makes drafts but cannot start runs. On the Enterprise plan you can make one.
- Builder does not open connections, passwords or keys. An owner or an admin connects the services that a workflow uses.
- Admin does not decide approvals. If an admin must decide them, an owner adds **approver** too.

## Questions people ask

**Can my builder make something live without me?** No. Only an owner or an admin can publish.

**Can a builder pay out money?** A builder cannot open the payment pages. But a builder can start a live workflow, and if that workflow pays, it pays. Put an approval step before the payment.

**Can one person have two roles?** Yes. They may do what either one allows.

**I be cashier, why I no see Workflows?** The cashier role does not include it. Ask your owner.

**Who can stop a run that is going wrong?** An owner, an admin or an operator, with **Cancel run**.

## Related

- What each role may do (`team/what-each-role-may-do`): every role, for the whole of Taskiem.
- Members and roles (`team/members-and-roles`): inviting people, and taking roles away.
- Make your own role (`team/make-your-own-role`): for the Enterprise plan.
- Two-person rules (`building/two-person-rules`): a second person for each publish.
- Approvals (`building/approvals`): how an approver decides.
- Publish a workflow (`building/publish-a-workflow`): making a version live.
- Start a run (`building/start-a-run`): starting a workflow by hand.
