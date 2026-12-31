---
id: building/secrets-and-variables
title: Secrets and variables
area: building
also_called: [secrets, variables, settings your workflows read, API key, password for a workflow, where do I put my API key, set secret, set variable, owner's phone number, encrypted key, webhook key, never used]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: [nothing]
on: [web, chat]
sources: [web/src/pages/Settings.tsx, web/src/lib/values.ts, web/src/environments.tsx, api/admin.go, api/chat_publish.go, api/readiness.go, api/limits.go, api/server.go, engine/runtime/limits.go, engine/runtime/worker.go, engine/lang/messages/en.json, engine/access/access.go]
verified: 98fa5d1ab
---

# Secrets and variables

## What it is

A **workflow** is a job that Taskiem does by itself, step by step, such as telling the owner about each big order. Some jobs need a fact from you, such as your phone number. You save it once, and every workflow reads it from there.

There are two kinds:

- A **variable** is an ordinary fact, such as `shop_phone`. On the screen this is **Settings your workflows read**.
- A **secret** is a password or a key that another service gave you, such as a courier's API key. After you save it, nobody can read it again, not even you.

For example, Bimbo's fashion shop has a workflow that messages the owner. It reads `owner_phone`. When Bimbo changes her number, she changes it here once.

**Most shops never need a secret.** If nobody gave you a key and told you to put it in Taskiem, you do not need one.

## When to use it

- A workflow or a template says that a setting is missing.
- Your phone number, or another fact that workflows use, has changed.
- Somebody who builds for you needs a key kept safely.
- A key was seen by somebody, and you must put a new one in its place.

To connect Gmail, Paystack, a bank or another service, use **Connections**. You do not need a secret for that.

## Words you will see

- **Variable**: a fact with a name, that workflows read.
- **Secret**: a password or key with a name, that nobody can read back.
- **API key**: a long password that one program uses to enter another.
- **Run**: one time that a workflow did its job.
- **Environment**: the place where a workflow runs. `prod` is your real work.
- **Webhook**: a message that another program sends to Taskiem.
- **JSON**: a way to write lists for programs. Most people never need it.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**. Go down to **Secrets** or **Settings your workflows read**. On a small screen, press **Menu** at the bottom first.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** when Taskiem makes a workflow with you in chat, it asks for the settings it needs.

If your business has more than one environment to see, choose the right one at the top of the page. For real work, choose `prod`.

## Who can use it

An owner and an admin add and change both. Others who can see workflows can read the variables, but do not see **Secrets**. So never put a password in a variable.

Both are in every plan, and no plan limits how many secrets you keep now.

## How to

### Save a fact that your workflows read

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **Settings your workflows read**.
2. In **Name**, type the name that the workflow uses, in small letters with `_` for a space, such as `owner_phone`.
3. In **Value**, type the fact. Under the box it says how it will be kept: `50,000` says "Kept as the number 50000.", and a name says "Kept as text."
4. Press **Set variable**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot start this in chat. While Taskiem makes a workflow with you, it asks "What should owner phone be? Reply with it, or cancel." Send the fact as your reply.

**What happens next:** it says "Saved", and shows the name and the value in the list. A phone number becomes `+234…`. The next runs use it. A run already going keeps the value it started with. Nobody is told.

**To undo it:** save the same name with the old value. **You cannot delete a variable.**

### Save a password or key

**On the web**

1. Copy the key from the service that gave it to you.
2. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **Secrets**.
3. In the first box, type the name that the workflow uses, such as `courier_key`.
4. In the second box, paste the key.
5. Press **Set secret**.

**Never paste a key into a workflow, a form, a variable or a chat, not even a chat with Taskiem.** This is the only place for it.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat, and you should never send a key there.

**What happens next:** it says "Secret saved". The list shows its name, when it was set and when it was last used, never the key. The next step that needs it uses it.

**To undo it:** press **Delete** beside it. To go back to an old key, you must have it yourself: Taskiem cannot show it.

### Change a key that somebody saw

**On the web**

1. Ask the service for a new key.
2. Open **Secrets**. Type **the same name**, paste the new key, and press **Set secret**.
3. Start one workflow that uses it, and check that it works.
4. Then stop the old key at the service.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the new key takes the place of the old one. The old one is gone from Taskiem at once, but it still works at the service until you stop it there.

**To undo it:** save the old key again under the same name, if you still have it.

### Delete a secret

**A workflow that uses it fails at that step from then on.** Look at when it was last used before you delete it.

**On the web**

1. Open **Secrets**.
2. Look at the line of the secret: **Read by** names the live workflows that use it.
3. Press **Delete** beside the name. It names those workflows again. Agree only if they no longer need it.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Secret deleted".

**To undo it:** you cannot bring it back. Save the key again under the same name.

## Every setting

### Secrets

- **What it does:** keeps a password or key that steps use.
- **Choices:** a name of letters, digits and `_`, and the key.
- **Starts as:** empty.
- **When you change it:** the next step that needs it uses the new one.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **Secrets**.

A step reads one as `secrets.` and its name. A key that checks messages from another program is kept under `webhook_` and the workflow's id.

### Settings your workflows read

- **What it does:** keeps a fact that workflows read.
- **Choices:** a name of small letters, digits and `_`, and a text, a number, `true` or `false`. A phone number can be typed in any form.
- **Starts as:** empty.
- **When you change it:** new runs read the new value.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **Settings your workflows read**.

### Advanced: enter JSON

- **What it does:** lets you save a list or a group of facts under one name.
- **Choices:** on or off, then the value as JSON.
- **Starts as:** off. You see it only with the technical parts on: **Secrets & settings**, **Advanced**, **Show the technical parts**.
- **When you change it:** the **Value** box becomes **Value (JSON)**.
- **Who can change it:** an owner or an admin.
- **Where:** web, under the **Value** box.

## Messages it sends

None. Each change is written in the audit log with the name, never with the key.

## If something goes wrong

| What it says | Why, and what to do |
| --- | --- |
| "secret names are letters, digits and _" | Take out spaces, `-` and other signs |
| "variable names are lower-case letters, digits and _" | Type small letters only, such as `owner_phone` |
| **Settings your workflows read** is not on the page | Your role cannot read these. Ask an owner |
| "requires secret.manage" | Only an owner or an admin can change them |
| "this plan allows at most" … "secrets" | You reached your plan's limit. Delete one that is not used |
| A secret says "never used" | No step has used it yet. Check the name in the workflow, and that you saved it for the right environment |

### A workflow still uses the old phone number

The run started before you changed it. Look at the next one. If that is also wrong, the number may be typed in the workflow itself.

### Amounts are not compared well

Look at the value in the list. If you see a comma, it was saved as words some time ago. Save it again under the same name, and check that it says "Kept as the number".

## What it does not do

- It does not show a secret again, to anybody.
- It does not copy one environment's secrets and variables to another.
- It does not tell you which workflows read a variable. For a secret it does.
- It does not delete or rename a variable.
- It does not change your business's name or number for customers. That is in your business's own settings.

## Questions people ask

**Where do I put the API key they gave me?** In **Secrets**, on **Secrets & settings**. If the service is in **Connections**, connect it there.

**Can my staff see my keys?** No. Only an owner and an admin see the names, and nobody sees the keys.

**I forgot the key I saved. Can you show me?** No. Get a new one from the service, and save it under the same name.

**Can I type the phone number as 0803…?** Yes. Taskiem keeps it as `+234803…`.

**I fit send the password for WhatsApp make you save am?** No. Never send a password in chat. Save it on the web, in **Secrets**.

## Related

- Connections (`building/connections`): services such as Gmail and Paystack.
- Environments (`building/environments`): each has its own secrets and variables.
- Before it can run (`building/before-it-can-run`): what a workflow still needs.
- Start from another app (`building/start-from-another-app`): the key that checks messages.
- Reports (`building/reports`): how often each secret was used.
- Settings for the whole business (`settings/business-settings`): the rest of that page.
