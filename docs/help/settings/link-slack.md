---
id: settings/link-slack
title: Link Slack
area: settings
also_called: [connect my Slack, Slack approvals, approve in Slack, Taskiem in Slack, Slack app, Link Slack, press Confirm, Send the Confirm again, unlink Slack, "Is this your Slack account?", "This Slack account is not linked to you on Taskiem"]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Account.tsx, mobile/lib/screens/settings_more.dart, mobile/lib/screens/signed_in.dart, api/slack.go, api/slack_chat.go, api/slack_install.go, api/chat_invites.go, api/passkeys.go, engine/access/access.go, engine/db/migrations/00230_slack_approvals.sql, engine/lang/messages/en.json, docs/integrations/slack.md]
verified: 5f690ee3e
---

# Link Slack

## What it is

Slack is a chat app that some companies use for their staff. If your business uses it, link your Slack account and Taskiem writes to you there. Requests that wait for you come with **Approve** and **Reject** buttons. You can also write to Taskiem there, as on WhatsApp.

If your business does not use Slack, you do not need this page.

This link is for one business only. If two of your businesses use Slack, link in each one.

## When to use it

- Your team already works in Slack all day.
- You approve payments or requests, and want to answer from Slack.
- You got the message "Is this your Slack account?" and want to know what it is.

## Words you will see

- **Workspace**: your company's own place in Slack, with your staff in it.
- **Your business's Slack app**: Taskiem inside your workspace. It is what sends you messages.
- **Confirm**: the button in Slack that proves the Slack account is yours.
- **Waiting**: Taskiem sent the message, and you have not pressed **Confirm** yet.

## Where to find it

- **Web:** press your name at the foot of the menu. On **Account**, go to **Slack**.
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. Under **Chats you work from**, tap **Slack**.
- **Chat:** in Slack, only the **Confirm** button. You begin on the web or the phone.

## Who can use it

Everybody who works in the business, for their own Slack account. No role is needed. Nobody can link for somebody else.

Two things must be ready first:

- An owner or an admin has connected the business to Slack, under **Connections**.
- Your email in Slack is the same as your email in Taskiem.

Slack may not be on yet for every business. Until it is, **Slack** does not show on **Account** or in **Settings**.

## How to

### Link your Slack account

Your email in Taskiem must be confirmed first. Be in the right business before you start.

**On the web**

1. Press your name at the foot of the menu, and go to **Slack**.
2. Type your password, or the code from your authenticator app if you use one. If you have a passkey, your device asks for it.
3. Press **Link Slack**. Taskiem sends you a message in Slack.
4. In Slack, open the message "Is this your Slack account?" and press **Confirm**.
5. Come back and press **I pressed it**.

**On the phone**

1. Open **Settings** from the three dots in **Chats**, and tap **Slack**.
2. Under **Show it is you**, type your password or authenticator code, and tap **Link Slack**.
3. In Slack, press **Confirm** in the message from your business's app.
4. Come back and tap **I pressed it**.

If a passkey is the only way you have to prove it is you, the phone says "This needs your passkey. Do it on the web, where Taskiem asks for it."

**In chat**

You press **Confirm** in Slack. The start is on the web or the phone.

**What happens next:** Slack says "Linked. Approvals waiting for you will come here." The **Confirm** button works for a day. If you got the message and did not ask for it, do not press it.

**To undo it:** press **Unlink** in the same place.

### Send the Confirm again

Use this when you cannot find the message, or a day has passed.

**On the web**

1. Press your name at the foot of the menu, and go to **Slack**.
2. Prove it is you, and press **Send the Confirm again**.

**On the phone**

1. In **Settings**, tap **Slack**.
2. Prove it is you, and tap **Send the Confirm again**.

**In chat**

You cannot ask for it in Slack.

**What happens next:** a new message comes in Slack. Only the newest **Confirm** works.

**To undo it:** there is nothing to undo. If you do not press **Confirm**, nothing is linked.

### Approve or reject in Slack

**On the web**

Answer under **Approvals** in the menu.

**On the phone**

Answer the same request in the phone app.

**In chat**

1. Open the message from your business's app in Slack.
2. Read what is asked, then press **Approve** or **Reject**.

**What happens next:** Taskiem answers in Slack, and the buttons go away. Some requests also need your passkey or authenticator code. For those, Taskiem sends you to the web to finish.

**To undo it:** you cannot take an answer back in Slack.

### Unlink Slack

**On the web**

1. Press your name at the foot of the menu, and go to **Slack**.
2. Press **Unlink**, and say yes to "Unlink Slack?".

**On the phone**

1. In **Settings**, tap **Slack**, then **Unlink**.
2. Tap **Unlink** again, or **Keep it** to stop.

**In chat**

You cannot unlink in Slack.

**What happens next:** you see "Slack unlinked". Requests stop coming to you in Slack for this business. No message is sent to Slack. Buttons in old messages no longer work for you.

**To undo it:** link again and press the new **Confirm**.

## Every setting

There are no settings here beyond the account itself.

### Your Slack account in this business

- **What it does:** joins your Slack account to you, in this business only.
- **Choices:** the Slack account that has your Taskiem email. You cannot type another one.
- **Starts as:** none.
- **When you change it:** requests come to Slack, or stop coming.
- **Who can change it:** you alone.
- **Where:** web, **Account**, **Slack**. Phone, **Settings**, **Slack**.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Is this your Slack account?", with **Confirm** | You, in Slack | You press **Link Slack** or **Send the Confirm again** | No |
| "Linked. Approvals waiting for you will come here." | You, in Slack | You press **Confirm** | No |

Nobody in the business is sent a message when you link or unlink. The **Audit log** keeps it.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "connect Slack first (one Slack connection in production)" | The business is not connected to Slack, or has more than one connection. | Ask an owner or an admin to connect one workspace under **Connections**. |
| "no one in your Slack workspace has the email ..." | Your two emails are not the same, or you are not in the workspace. | Change your email in Slack or in Taskiem, or ask the person who runs your Slack to add you. |
| A message that begins "Slack refused" | Slack did not accept what Taskiem asked. | Try later. If it stays, ask an owner or an admin to look at the connection. |
| "too many links asked for; wait a few minutes" | You asked more than 5 times. | Wait, then ask once. |
| "This link is not valid any more. Ask for a new one on your Taskiem profile." | A day passed, or a newer message was sent. | Press **Send the Confirm again**. |
| "This Slack account is not linked to you on Taskiem, so it cannot decide this." | You pressed a button after you unlinked, or in somebody else's message. | Link your own account, or answer on the web. |
| **Slack** is not on the page | Slack is not on for Taskiem yet. | Use WhatsApp, Telegram or the web. |

## What it does not do

- It does not connect the business to Slack. An owner or an admin does that under **Connections**.
- It does not give you more rights than you have in Taskiem.
- It cannot open a file you send in Slack. Send the photo or file to Taskiem on WhatsApp or Telegram, or add it on the web.
- It does not send requests to a channel that everybody reads. They come to you alone.

## Questions people ask

**I linked Slack in one business. Why does the other not write to me?**
Slack is linked for one business at a time. Switch to the other business and link there too.

**Does everybody in our workspace see my requests?**
No. Taskiem writes to you alone, in a direct message.

**My Slack email is different. What do I do?**
Make the two the same. Taskiem finds you by email, and there is no box to type another.

**Must I have Slack to approve?**
No. You can answer on the web and in the phone app, or on WhatsApp or Telegram if you linked them.

## Related

- Link your WhatsApp (`settings/link-whatsapp`): the same thing on WhatsApp.
- Link your Telegram (`settings/link-telegram`): the same thing on Telegram.
- Talking to Taskiem (`chat/talking-to-taskiem`): what to type once you are linked.
- Notifications (`settings/notifications`): what Taskiem sends you, and where.
