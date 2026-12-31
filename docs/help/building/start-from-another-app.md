---
id: building/start-from-another-app
title: Start from another app
area: building
also_called: [webhook, web address of a workflow, Another app tells it, connect my website, call a workflow from my website, incoming webhook, signing secret, X-Taskiem-Signature, API to start a workflow, "signature or token invalid", Listen for a test call, CORS, JWT]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/canvas/WebhookTrigger.tsx, web/src/lib/webhook.ts, web/src/pages/Editor.tsx, web/src/builder/triggers.ts, web/src/builder/catalog.ts, api/signingsecret.go, api/server.go, engine/ingest/hooks.go, engine/ingest/webhook.go, engine/ingest/listen.go, engine/ingest/triggers.go, engine/runtime/store.go, engine/runtime/limits.go, engine/access/access.go, templates/templates.go]
verified: 98fa5d1ab
---

# Start from another app

## What it is

This page is for a business that has its own website, shop system or program, and a person who looks after it. If you do not know what a webhook is, you do not need this page.

A **workflow** is a job Taskiem does by itself. One time it does the job is a **run**. A workflow can have a web address. When another system sends something to that address, a run starts at once with what was sent. Technical people call this a **webhook**.

For example, Bola sells shoes on his own website. When a customer orders there, the website sends the order number, the name and the total to his workflow's address. Taskiem then tells Bola on WhatsApp: "New order A-19, Kemi, ₦45,000".

The easiest way is a template marked **needs a developer**, such as **Tell the owner about each new order**.

## When to use it

- Your website or shop system can send data to a web address when something happens.
- You want Taskiem to act on it at once.

If the other system is a service that Taskiem knows, such as Paystack or Slack, use **Something happens in a service** instead. If your website only shows your Taskiem page or a Taskiem form, you do not need this.

## Words you will see

- **Another app tells it**: the card, or the choice, that gives a workflow a web address.
- **Webhook**: a message one computer system sends to another when something happens.
- **Signing secret**: a long key that only your system and Taskiem know. It proves that a message is really from your system.
- **Where it starts**: the table with the web address.
- **Trigger**: with the technical parts on, the name of the part where you set what starts the workflow.
- **trigger.body**: in the workflow's code, what the other system sent.
- **prod** and **dev**: the real place, and a practice place.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Workflows**, press the workflow, then the **Settings** tab. The address is under **Where it starts**.
- **More choices:** an owner or an admin turns on **Show the technical parts** in **Settings**, **Secrets & settings**, under **Advanced**. The choices then show under **Trigger**.
- **Phone and chat:** it cannot be set there. Use the web on a computer.

### What your system sends, and what it gets back

Send JSON in the body with `POST`, unless you chose other methods. A normal web form post also works: its fields become the values. The steps can use the body, the headers and the query. The headers `Authorization`, `Cookie` and `X-Taskiem-Signature` are never kept.

| Answer | What it means | What your system should do |
| --- | --- | --- |
| `202` with `run_id` and `"duplicate": false` | A run started. With `"queued": true`, it waits its turn. | Nothing |
| `202` with `"duplicate": true` | The same message came before, in the last 30 days. No new run. | Nothing |
| Your own answer | The workflow has the step **Answer the caller**. Taskiem waits up to 30 seconds for it, then gives `202`. | Read it |
| `400` "dedup expression failed on this body" | What **Deduplicate on** looks for is not in the message. | Send it, or change the setting |
| `401` "signature or token invalid" | The key or the signature is wrong, or no secret was made yet. | Check the key |
| `403` | A web page called it, and that page is not allowed. | See **Web pages that may call it** |
| `404` "no webhook at this path" | The address is wrong, or the workflow is stopped or not published. | Copy the address again |
| `405` "this webhook takes POST" | Wrong method. | Use the one it names |
| `413` "body too large" | The message is over 1 MB. | Send less |
| `422` "body does not match the workflow's inputs schema" | Something needed is missing or has the wrong kind. The answer lists it. | Correct the message |
| `423` "the organisation is suspended" | The business is suspended on Taskiem. | An owner contacts Taskiem |
| `429` | Too many at once, or the plan is unpaid or used up. | Wait, then send again. `Retry-After` says how many seconds, when it helps. |

## Who can use it

- **See the address:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer.
- **Set it up, and listen for a test call:** an owner, an admin and a builder.
- **Publish it:** an owner and an admin.
- **Make the signing secret:** an owner and an admin. A builder does not see the button.

A cashier and a shift manager do not see workflows. They read "You do not have access to this. An owner can give it to you, under Team."

## How to

### Give a workflow a web address

**On the web**

1. In **Build**, **Workflows**, press **New workflow**, then **Another app tells it**. Or use a template marked **needs a developer**.
2. Add the steps. An owner or an admin presses **Publish**.
3. Open the **Settings** tab. Under **Where it starts**, copy the address.
4. An owner or an admin presses **New signing secret** beside it. Taskiem asks if you are sure, because it replaces one that is in use.
5. Press **Copy** and put the secret in your other system's own settings, where it keeps its keys. It is shown only once. Then press **Done**.
6. Give your developer the address, and the rule for signing in the next task.

Never send the secret in a chat, an email or a form, and never put it in a step of a workflow.

**What happens next:** each message that is signed the right way starts a run. Look under the **Runs** tab.

**To undo it:** choose another start under **It runs** and publish. The address then answers "no webhook at this path".

### Sign what your system sends

For the developer. A new workflow uses **HMAC-SHA256 signature**.

**On the web**

1. Take the exact bytes of the body you will send.
2. Work out the HMAC-SHA256 of the body, with the signing secret as the key. Write it in hex.
3. Send it in the header `X-Taskiem-Signature: sha256=` followed by the hex.
4. Do this on your server. Never in a web page or a phone app, where visitors can read the secret.

**What happens next:** a right signature gives `202`. A wrong one gives `401`, and nothing starts.

**To undo it:** there is nothing to undo.

### See what your system sends before you publish

**On the web**

1. Turn on the technical parts. Open the workflow's **Settings** tab.
2. Press **Listen for a test call**. You get a test address that works for two minutes.
3. Press **Copy address**, and send one message to it from your system.
4. Read what came. **Checks** says for the method, the web page and the authentication if it "would be taken", or why not.
5. If the body is right, press **Use as the inputs schema**. The workflow then knows the names and kinds of what comes, and you can choose them in the steps.

**What happens next:** nothing runs. The address takes one call only. Press **Listen again** for another.

**To undo it:** nothing was changed, unless you pressed **Use as the inputs schema**. Then empty **Inputs schema**, or do not save.

### Change the signing secret

Do this if somebody saw it, or if a person who knew it has left.

**On the web**

1. Tell your developer first. From the moment you press, messages with the old secret are refused.
2. Under **Where it starts**, press **New signing secret**, and say yes.
3. Copy the new one and put it in the other system at once.

**What happens next:** the old secret stops at once.

**To undo it:** you cannot get the old one back.

## Every setting

All of these are on the web, on the workflow's **Settings** tab under **Trigger**, and only with the technical parts on. Without them you read "Another system starts it at its web address (under Where it starts). Turn on Advanced in Settings to change how."

### Path

- **What it does:** the last part of the web address.
- **Choices:** starts with `/`, then letters, numbers, `/`, `_`, `.` and `-`. Not one that begins with `/connectors`.
- **Starts as:** a name made of letters and numbers.
- **When you change it:** the old address stops when you publish. Change it in your other system too.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, **Trigger**.

### Authentication

- **What it does:** says how the other system proves who it is. The key is the secret named under the box, such as `webhook_wf_shop`.
- **Choices:** the five in the table below.
- **Starts as:** **HMAC-SHA256 signature**. Keep it if your system can do it.
- **When you change it:** it counts from the next time you publish. Give the other system its new key.
- **Who can change it:** an owner, an admin and a builder. Only an owner or an admin makes the secret.
- **Where:** web, **Settings** tab, **Trigger**.

| Choice | What the other system sends | What the secret holds |
| --- | --- | --- |
| **HMAC-SHA256 signature** | `X-Taskiem-Signature: sha256=` and the HMAC of the body in hex | The signing key |
| **Bearer token** | `Authorization: Bearer` and the token | The token |
| **User name and password (basic)** | `Authorization: Basic` and the two together | The user name, a colon, and the password. One that Taskiem makes has the user name `taskiem`. |
| **Signed token (JWT)** | `Authorization: Bearer` and a token that has an end time (`exp`) | The shared key (HS256, HS384, HS512), or a public key in PEM form (RS256, RS384, RS512, ES256, ES384). Never a private key. |
| **None** | Nothing | Nothing. "Anyone with the address can start it." Do not use this for a workflow that pays, or messages customers. |

If your key comes from the other system, an owner or an admin saves it in **Settings**, **Secrets & settings**, under the secret's name.

### Issuer (iss) and Audience (aud)

- **What it does:** for **Signed token (JWT)** only. The token must say it comes from this issuer, and is meant for this audience.
- **Choices:** any text, or empty.
- **Starts as:** empty, so neither is checked.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, **Trigger**, when **Signed token (JWT)** is chosen.

### Methods

- **What it does:** says which kinds of web call it takes.
- **Choices:** `GET`, `POST`, `PUT`, `PATCH`, `DELETE`. A `GET` or `DELETE` has no body, so what comes after the `?` is used.
- **Starts as:** `POST` only.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, **Trigger**.

### Web pages that may call it (CORS)

- **What it does:** lets a web page call the address straight from a visitor's browser.
- **Choices:** addresses such as `https://shop.example.com`, with commas between them, or `*` for any. It works only with **Signed token (JWT)** or **None**, because a web page cannot hide a secret.
- **Starts as:** empty: only servers call it.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, **Trigger**.

### Deduplicate on

- **What it does:** stops the same message from starting the job twice. Two messages with the same value here, in 30 days, start one run.
- **Choices:** an expression, such as `=trigger.body.id`.
- **Starts as:** empty. Then two messages with exactly the same body count as one.
- **When you change it:** it counts from the next time you publish.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, **Settings** tab, **Trigger**.

If your system may send the same words twice on purpose, put a number or a time in the body that is new each time.

### How much other systems may send

- **What it does:** keeps too much from arriving at once.
- **Choices:** one message can be 1 MB at most on every plan. On Starter Trader 5 a second start at once, 25 on Growing Business, 250 on Enterprise and Regulated. More than that wait their turn. Above 20, 75 or 500 a second they are refused with `429`.
- **Starts as:** what your plan gives.
- **When you change it:** a bigger plan takes more.
- **Who can change it:** an owner, by changing the plan.
- **Where:** web, under **Settings**, **Billing**.

## Messages it sends

Taskiem does not message anybody when the other system calls, unless a step does. If your system is refused, only your system is told. Nobody in Taskiem gets a message.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "signature or token invalid" | The secret was never made, or it is not the same on both sides, or the body was changed after signing. | Press **New signing secret**, put it in the other system, and sign the exact body you send. |
| The first message worked, the second did nothing | Both had the same body. | Put something new in each message, or set **Deduplicate on**. |
| "webhook paths under /connectors are reserved for connector events" when you publish | **Path** begins with `/connectors`. | Choose another. |
| "a web page cannot keep a webhook's signing key secret from its visitors …" when you publish | You allowed web pages with a kind of key they cannot hide. | Choose **Signed token (JWT)**, or empty **Web pages that may call it**. |
| "No call came in time." | Nothing came in two minutes. | Press **Listen again**. |
| "this test address already has its call: listen again for another" | It takes one call. | Press **Listen again**. |
| You do not see **New signing secret** | You are not an owner or an admin, or **Authentication** is **None**. | Ask one of them. |
| You lost the secret | It is shown once. | Make a new one. |

## What it does not do

- It does not fetch anything from your system. Your system must send.
- It does not send a refused message again. Your system must do that.
- Taskiem does not write the code on your website.
- A test with **Test workflow** does not call the address.

## Questions people ask

**I am not a developer. Can I still use it?**
You need somebody who can change your website or shop system. Give them this page.

**Can two workflows have the same address?**
No. Each needs its own **Path**.

**Is it the same as an API key?**
No. An API key lets a program do many things in Taskiem. This address does one thing: it starts one workflow.

**Can I try with the practice place first?**
Yes. Press **Show the other environments** under **Where it starts**. The address for **dev** is its own, with its own secret.

## Related

- What starts a workflow (`building/what-starts-a-workflow`): the other ways to start.
- Start from a service (`building/start-from-a-service`): Paystack, Slack and others that Taskiem knows.
- Secrets and variables (`building/secrets-and-variables`): where keys are kept.
- Environments (`building/environments`): **prod** and **dev**.
- Every kind of step (`building/steps`): **Answer the caller** and the rest.
- API keys (`settings/api-keys`): letting a program use Taskiem.
- Your page on your website (`shop/your-page-on-your-website`): showing your shop or a form on your own site.
- Plans and limits (`settings/plans-and-limits`): the numbers for each plan.
