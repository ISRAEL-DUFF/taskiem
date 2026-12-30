---
id: settings/taskiem-agents
title: Taskiem field agents
area: settings
also_called: [field agent, Taskiem agent, agent code, AG code, AGREE, STOP AGENT, invite an agent back, support visit, somebody from Taskiem came to my shop, agent sets up my page]
for: [owner]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, chat]
sources: [api/agents.go, api/storefront.go, api/datatables.go, api/server.go, engine/datatables/kept.go, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/AgentVisits.tsx, web/src/pages/Agent.tsx, web/src/pages/Members.tsx, web/src/lib/agent.ts, web/src/App.tsx]
verified: aa743961c
---

# Taskiem field agents

## What it is

A field agent is a person registered by Taskiem who visits small businesses and helps set up their page. The agent sits with you, writes your page with you, and takes a photo of your place.

An agent can work on your business only when you agree, and only for a time. You can end it at any moment.

## When to use it

- An agent is with you and wants to set up your business.
- You want an agent to come back and help with your page.
- You want an agent to stop now.
- You want to see which agents have worked on your business, and when.

## Words you will see

- **Field agent**: the person from Taskiem.
- **Agent's code**: the agent's own number, on their card. It looks like `AG-7KQ2M`.
- **Sign-up**: the first visit, when the agent makes your business on Taskiem.
- **Support visit**: a later visit, when you invite the agent back.
- **Active**: the agent can work on your business now.
- **Ended**: the agent can no longer work on it.
- **Pending**: the agent has asked, and you have not agreed yet.

## Where to find it

- **Web:** in the menu, open **Team**, then **Members & keys**. Go down to **Field agents**.
- **Phone:** there is no screen for it in the app. Use the web, or WhatsApp or Telegram.
- **Chat:** write to Taskiem on WhatsApp or Telegram, from your own number.

WhatsApp and Telegram may not be on yet for every business.

## Who can use it

| | Who |
| --- | --- |
| Agree to a sign-up | The owner whose number the agent wrote down |
| See visits, invite an agent back, end a visit on the web | An owner or an admin |
| End visits with `STOP AGENT` | An owner, from a WhatsApp or Telegram linked to them |

Other staff who open the page read "You do not have access to this. An owner can give it to you, under Team."

**What an agent can and cannot do while a visit is active:**

| An agent can | An agent cannot |
| --- | --- |
| Change your shop page: its look, opening hours, photos, and how it takes orders | See your customers' orders or bookings on their pages |
| Change your products, prices and services | Refund, take or send money |
| Publish your page, or close it | See your invoices or your wallet (but they can open your Money log) |
| Open **every table** your business keeps | See or change your staff and their roles |
| Change and delete rows in tables you made yourself | Change the tables Taskiem keeps, or download a table |

**Know this before you agree to a support visit.** The tables an agent can open include your **Money log**, with the amounts that came in and went out and the names of who paid. They include your stock and what it cost you. In a school they include the list of students. The agent can read these, but cannot change them. If you do not want that, do the work on your page yourself.

## How to

### Agree that an agent sets up your business

Do this only when the agent is with you and you want it.

**On the web**

You cannot agree on the web. Use WhatsApp or Telegram on your own phone.

**In chat**

On WhatsApp:

1. Give the agent your business's name, your name and your WhatsApp number.
2. The agent's screen shows a code of 6 numbers and a square picture (a QR code). Scan the picture with your own phone. WhatsApp opens with the message written, such as `AGREE 482913`.
3. Or write `AGREE` and the code yourself, to the Taskiem number on the agent's screen.
4. Send it.

On Telegram:

1. Scan the Telegram picture on the agent's screen with your own phone, and tap **Start**. Or send `AGREE` and the code to Taskiem.
2. Tap **Share my number**. It must be your own number, the one you gave the agent.

This code is the one you send to Taskiem yourself. A PIN, a password or any other code is never given to anybody, Taskiem included.

**What happens next:** you read "Thank you. Musa Bello (AG-7KQ2M), a Taskiem field agent, can now set up the page of Mama Put Spot for the next 24 hours." You are the owner of the business, not the agent. Your WhatsApp or Telegram is linked to it. When the agent publishes your page, the agent's time ends and you get a message with the address.

**To undo it:** send `STOP AGENT`. The business stays yours.

### Invite an agent back

**On the web**

1. Ask the agent for the code on their card.
2. In the menu, open **Team**, then **Members & keys**. Go down to **Field agents**.
3. Press **Invite an agent back**.
4. Write the **Agent's code**.
5. Choose the **Hours**, from 1 to 8.
6. Press **Invite**.

**In chat**

You cannot invite an agent in chat. Use the web.

**What happens next:** you read "Visit started". The agent can work **at once**, until the time you chose. Nobody is asked again, so press **Invite** only when you are ready. Publishing your page does not end this visit. Taskiem sends the agent no message, so tell them.

**To undo it:** press **End** beside the visit.

### End an agent's visit

**On the web**

1. In the menu, open **Team**, then **Members & keys**. Go down to **Field agents**.
2. Press **End** beside the agent's name.
3. The browser asks "End Musa Bello's session now?" Press OK.

**In chat**

Send `STOP AGENT` to Taskiem on WhatsApp or Telegram. It does not work in the Taskiem app's chat or on Slack.

**What happens next:** the agent can do nothing more on your business, from that moment. On the web you read "Visit ended". In chat you read "Done. Musa Bello can no longer work on your business." `STOP AGENT` ends every agent's visit, on **all** the businesses you own. What the agent already changed stays, so look at your page and your prices.

**To undo it:** invite the agent back.

### See which agents worked on your business

**On the web**

1. In the menu, open **Team**, then **Members & keys**. Go down to **Field agents**.
2. Each line shows the agent's name and code, the kind of visit, when it started and ended, and why it ended.
3. To see each change the agent made, open **Audit log** under **Settings**. The agent's name there is `agent:` and their code, such as `agent:AG-7KQ2M`.

**In chat**

You cannot see this in chat. Use the web.

**What happens next:** nothing changes. You are only looking.

**To undo it:** there is nothing to undo.

## Every setting

### Agent's code

- **What it does:** says which agent you invite.
- **Choices:** the code on the agent's card, `AG-` and 5 letters or numbers. Small letters work too.
- **Starts as:** empty.
- **When you change it:** only the visit you are making uses it.
- **Who can change it:** an owner or an admin.
- **Where:** web: Team, Members & keys, Field agents, Invite an agent back.

### Hours

- **What it does:** says how long the agent may work.
- **Choices:** 1 to 8 whole hours.
- **Starts as:** 2.
- **When you change it:** only the visit you are making uses it. To give more time, invite the agent again. The new visit takes the place of the old one.
- **Who can change it:** an owner or an admin.
- **Where:** web: Team, Members & keys, Field agents, Invite an agent back.

**Times that Taskiem sets, which you cannot change:**

| What | How long or how many |
| --- | --- |
| The agent's code for `AGREE` | Works for 30 minutes |
| Wrong codes | Five lock it, until the agent makes a new one |
| The agent's time after you agree | 24 hours, or until the page is published |

## Messages it sends

| When | Who gets it | Where | What it says |
| --- | --- | --- | --- |
| You agree | You | Where you agreed | "Thank you. Musa Bello (AG-7KQ2M), a Taskiem field agent, can now set up the page of Mama Put Spot for the next 24 hours. Send STOP AGENT here to end it at any time." |
| The agent publishes your page after a sign-up | You | WhatsApp or Telegram, where it is linked | "The page of Mama Put Spot is live:", the address, and "Send MY PAGE here at any time to change prices, add products or see orders." |
| You send `STOP AGENT` | You | The same chat | "Done. Musa Bello can no longer work on your business." |

If Taskiem checks your page first, the message that it is live does not come when the agent presses **Publish**. Your customers are told nothing about agents.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "That code is not right. Check the code on the agent's screen and send AGREE and the code again." | A number is wrong. | Look at the screen again, and send it again. |
| "Too many wrong codes. Ask the agent for a new code." | Five wrong codes were sent. | The agent presses **New code**. Send the new one. |
| "No business is waiting for your agreement. Ask the agent to start again." | The 30 minutes passed, or this is not the number you gave the agent. | Send it from the number you gave, or ask for a new code. |
| "This number is linked to another Taskiem account, so it cannot agree for this business." | The number already belongs to somebody else on Taskiem. | Give the agent another number of yours. |
| "Share your own number with the button, not someone else's. Send AGREE and the code again to start over." | On Telegram you sent another person's contact. | Send `AGREE` and the code again, then tap **Share my number**. |
| "no active agent has that code; check the agent's card" | The code is wrong, or that person is not an agent now. | Check the card. If it is still refused, do not let them work. |
| "1 to 8 hours." | The hours are too few or too many. | Write a number from 1 to 8. |
| "No agent is working on your business now." | There is no visit to end. | Nothing to do. |
| "Sorry, I did not understand that." after `STOP AGENT` | You wrote it in the Taskiem app or on Slack. | Send it on WhatsApp or Telegram, or press **End** on the web. |

**I can't see Field agents.** Only an owner or an admin sees **Members & keys**. It is not in the phone app.

**An agent changed something I did not want.** End the visit first. Then change it back in **Storefront**, and look at the **Audit log** to see what else was changed.

**I gave no agreement, but I see an agent there as pending.** The agent cannot work until you agree. Do not send the code. It stops by itself after 30 minutes.

## What it does not do

- An agent does not become a member of your business, and does not use your password.
- An agent does not need your PIN, your password or your bank details to do this work.
- It does not send an agent to you. There is no place on Taskiem to ask for one.
- It does not let you choose what an agent may see. Every visit is the same.

## Questions people ask

**How do I know the person is a Taskiem agent?** Ask for the code on their card. On a sign-up, Taskiem's answer to `AGREE` names the agent and the code: see that they match. On a later visit, a code that Taskiem does not know is refused.

**Can the agent take my money?** An agent's visit gives no way to send, withdraw or refund money.

**Can the agent see how much I sell?** On a support visit, yes, if you use Money. The **Money log** is one of the tables an agent can open.

**Can one of my staff send STOP AGENT?** No. It works only for an owner. An admin can press **End** on the web.

**Do I need an agent to use Taskiem?** No. You can set up your page yourself.

**How do I sign in to a business that an agent made for me?** Send `sign in` to Taskiem on WhatsApp or Telegram. See Signing in (`settings/signing-in`).

## Related

- Set up your shop (`shop/set-up-your-shop`): doing your page yourself.
- Checks by Taskiem (`shop/checks-by-taskiem`): what an agent's visit counts for.
- Signing in (`settings/signing-in`): your first password.
- Linking WhatsApp (`settings/link-whatsapp`): the number Taskiem knows you by.
- Audit log (`team/audit-log`): every change, and who made it.
