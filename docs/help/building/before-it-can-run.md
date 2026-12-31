---
id: building/before-it-can-run
title: Before it can run
area: building
also_called: [not ready to publish, what is missing, fix these then publish again, Connect Paystack, Connect Slack, Worth doing, Make the table, Fill in, Add the private value, Nobody has the role, setup checklist, readiness]
for: [owner, staff]
who_can_see: [owner, admin, builder]
who_can_change: [owner, admin]
needs: [a workflow with at least one step]
on: [web, phone, chat]
sources: [web/src/pages/Readiness.tsx, web/src/lib/readiness.ts, web/src/pages/Editor.tsx, web/src/pages/AIBuild.tsx, web/src/pages/Start.tsx, web/src/pages/Connections.tsx, api/readiness.go, api/chat_publish.go, api/connect_links.go, api/workflows.go, mobile/lib/chat/connect.dart, engine/access/access.go, engine/lang/messages/en.json]
verified: 98fa5d1ab
---

# Before it can run

## What it is

A **workflow** is a job Taskiem does by itself. Sometimes it needs something your business does not have yet: an account that is not connected, a table that is not made, a key that is not saved. When you press **Publish**, Taskiem looks first. If something is missing, it shows a list called **Before it can run**, with a way to fix each line right there.

For example, Ada's workflow writes each new customer in a table called "customers". She presses **Publish**. The list says "Make the table customers." She presses **Make it**, presses **Publish** again, and it works.

## When to use it

- You pressed **Publish** and it says "not published yet: fix these".
- You typed `publish` in chat and got a list back.
- You used a template or Build with AI, and it asks you to connect something.

## Words you will see

- **Publish**: to make the workflow live. Before that it is a **draft**, which does nothing.
- **Connect**: to give Taskiem the use of your account at a service such as Paystack or Slack.
- **Private value**: a key or password kept locked, which only workflows can use.
- **Role**: what a person is in the business, such as Approver.
- **Worth doing**: things that are missing but do not stop you from publishing.
- **Run**: one time the workflow does its job.

## Where to find it

- **Web:** open **Build**, **Workflows**, and the workflow. Press **Publish**. The list comes at the top when something is missing. It also comes when you make a workflow from a template, and in the review of **Build with AI**.
- **Phone:** in the chat with Taskiem, under the **Chats** tab. The rest is in your phone's browser.
- **Chat:** type `publish` and the workflow's name. You also see it after you answer `yes` to a draft.

## Who can use it

| What to fix | Who can do it |
| --- | --- |
| Connect a service | Owner, Admin |
| Fill in a value, or a private value | Owner, Admin |
| Give somebody a role | Owner, Admin |
| Make a table | Owner, Admin, Builder |
| Save something on the **Saved** page | Owner, Admin |

A **Builder** has no **Publish** button, so they see the list only in Build with AI and in templates. For what they cannot fix, it says "Ask the business's owner to do this." Everybody else cannot publish and does not see it.

Build with AI, WhatsApp, Telegram, Slack and some services may not be on yet for every business.

## How to

### Fix what is missing

**On the web**

1. Press **Publish**. Your changes are saved, even when something is missing.
2. Read the first line under **Before it can run**. The step that needs it is in brackets.
3. Fix it with the button or box under it. The table below says how.
4. The line goes away. Do the next one. New lines may come up that were hidden before.
5. When the list is gone, press **Publish** again. It does not publish by itself.

| The line says | Do this |
| --- | --- |
| "Connect" and a service | Press **Connect** and fill in the window. If several services are offered, such as Paystack and Flutterwave, one is enough. |
| "Your … connection has expired; connect it again." | Press **Connect** and do it again. |
| "Your … connection is switched off; connect it again." | Press **Connect** and do it again. |
| "You have more than one … connection; choose which one to use." | Open the step in the brackets, and choose one under **Connection**. The **Connections** page can only remove one. |
| "Make the table" and a name | Press **Make it**. Taskiem shows the columns first. If there is no button, make it under **Tables**. |
| "Fill in" and a name | Type the value and press **Save**. |
| "Add the private value" and a name | Type the key in the box and press **Save**. It is hidden while you type. |
| "Save @… on the Saved page: the workflow reads it." | Press **Open Saved**, and save it with that name. |
| "Nobody has the role … yet, so owners will be asked" | Choose a person and press **Give**. They keep their other roles. |
| "Allow" and a web address's name | A step calls a system your workflows may not reach yet. An owner or an admin presses **Open Settings** and adds the name under **Allowed hosts**. |

Never put a key in a step, in a message or in a chat. Only the box under this list, or the window of **Connect**, is right for it.

**On the phone**

Type `publish` and the name in the chat with Taskiem, and follow the answer. For the other lines, open Taskiem in your phone's browser.

**In chat**

1. Type `publish` and the workflow's name.
2. Taskiem answers "… is not ready to publish yet:" and a list.
3. To connect a service, type `connect` and its name, such as `connect slack`. Taskiem sends a link or a button that works once, and only for you. Type the key on that page, never in the chat.
4. After you build with `build`, Taskiem also asks for values one at a time: "What should shop name be?" Reply with the value, or `cancel`. It makes the tables the draft needs.
5. When all is done, type `publish` and the name again, if it has not offered already.

Private values and roles cannot be given in chat. Use the web.

**What happens next:** what you fixed is saved for the whole business, not only for this workflow. A role or a connection you added stays.

**To undo it:** remove a connection under **Connections**, a value under **Secrets & settings**, and a role under **Members & keys**. The workflows that use it then stop working.

### Check what is worth doing

Some missing things do not stop you. On the web the workflow's page shows them under **Before it can run** until they are done, also before you press **Publish**. In the review of Build with AI they are under **Worth doing**. When you press **Publish** and a value or a web address is still missing, Taskiem asks first: **Not now, I will change it** or **Publish anyway**.

| The line says | What happens if you leave it |
| --- | --- |
| "Fill in" and a name | The step that needs the value fails when it runs. Fill it in. |
| "Nobody has the role … yet" | The owners are asked in place of that person. |
| "Allow" and a web address's name | The step that calls it fails every time it runs. |
| "The form asks for …, which people don't know." | People cannot fill in a chat name or number they do not know. Ask for a phone number. |
| "Paystack must turn on Pay with Transfer for this business" | Customers cannot pay by transfer into the account numbers it opens. Ask Paystack's support. |

**On the web**

Fix each one with the box or button under it.

**On the phone**

Open Taskiem in your phone's browser.

**In chat**

After `build`, Taskiem asks for the values. Before it publishes, it names the values and web addresses that are still missing, and asks "anyway?". Reply `yes` or `no`.

**What happens next:** the line goes away.

**To undo it:** take the value or the role away again, where you gave it.

## Every setting

This page has no settings of its own. The values you fill in are kept in **Settings**, **Secrets & settings**.

## Messages it sends

Nothing here sends a message to customers. When you give somebody a role, they are already in your business and get no invitation.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Ask the business's owner to do this." | Your role cannot fix it. | Ask an owner or an admin to open the workflow. |
| "Only someone who manages connections in … can connect services. Ask the owner." in chat | The same. | Ask an owner. |
| "The workflow reads saved.…, which no saved thing can be called" | The name in the step is written wrongly. | Correct it in the step. |
| The list is gone, but it is still a draft | Fixing does not publish. | Press **Publish** again. |
| "1 thing needs fixing before it can be published" | This is another list: a step is not filled in, or has a mistake. | Press it, and press each problem. |
| It was published, and then a run failed with "has a formula Taskiem cannot work out" | A value the step reads may be missing. | Fill it in on the workflow's page or under **Secrets & settings**, then start it again. |
| "That looks like a secret key, so Taskiem did not keep or use it." in chat | You sent a key in the chat. | Replace the key at the service, and use the form Taskiem opens. |

## What it does not do

- It does not check that a key or a value is right, except when you connect a service. A wrong private value shows only when the workflow runs.
- It does not check that the service has money or credit in it.
- It does not publish for you when the list is empty.

## Questions people ask

**Can I publish and fix it later?**
Not for the lines that stop it. For the others Taskiem lets you, after it says what will happen.

**It says Connect Paystack, but I use Flutterwave.**
If both are offered, connect the one you use. If only Paystack is offered, the step was made for Paystack. Choose another step.

**Is it safe to type my key there?**
Type it only in the box of the list or in the window of **Connect**. It is kept locked, and it is not shown again.

**Why does it ask for a role?**
A step in the workflow asks that role to decide. Give it to the person who should.

## Related

- Publish a workflow (`building/publish-a-workflow`): what happens when nothing is missing.
- Connections (`building/connections`): your accounts at other services.
- Connect each service (`building/connect-each-service`): what each service asks for.
- Secrets and variables (`building/secrets-and-variables`): where values and keys are kept.
- Tables (`building/tables`): making a table yourself.
- Roles for building (`building/roles-for-building`): who has which role.
- Build with AI (`building/build-with-ai`): describing a job, and its review.
