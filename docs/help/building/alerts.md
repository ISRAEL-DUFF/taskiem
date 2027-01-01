---
id: building/alerts
title: Alerts
area: building
also_called: [alert rules, alert channel, tell me when a workflow fails, failed run message, run failed, needs a person, send alerts to Slack, email my team when something fails, approval waiting too long, key about to expire, webhook alerts, signing key]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [a WhatsApp or Telegram linked to each member's account for those channels, a confirmed email for email channels]
on: [web]
sources: [web/src/pages/Alerts.tsx, web/src/environments.tsx, web/src/App.tsx, api/alerts.go, api/server.go, engine/alerts/alerts.go, engine/alerts/people.go, engine/alerts/owners.go, engine/alerts/tellpeople.go, engine/notices/notices.go, engine/push/push.go, engine/whatsapp/templates.go, engine/whatsapp/outbox.go]
verified: bdc756d52
---

# Alerts

## What it is

A **workflow** is a job that Taskiem does by itself, step by step, such as sending each customer a receipt. One time that it does the job is a **run**. When a run fails, you need to know.

**You are told already, with nothing to set up.** If a run fails, the owners get it in the bell on the web, and on their linked WhatsApp or Telegram, or by email.

The **Alerts** page is for more than that. There you tell other people, in other places, about more things. For example, Emeka's shop has a rule: if an approval waits more than two hours, his manager Kemi gets it on WhatsApp.

## When to use it

- Your manager, accountant or support person should hear when something fails, not only you.
- Approvals wait too long and nobody notices.
- You want these messages in your team's Slack.
- You want to know before a connection runs out.

If you only want to choose how Taskiem reaches **you**, use your own notification settings, not this page.

## Words you will see

- **Alert**: a message that something needs somebody.
- **Channel**: where alerts go, such as a list of emails.
- **Rule**: what to watch for, and which channels hear about it.
- **How long**: how much time passes before a rule speaks, such as `48h` for 48 hours.
- **Environment**: the place a workflow runs. `prod` is your real work.
- **It is not known whether a step went through**: a step asked a bank or another service to do something, and no clear answer came. A person must check there first.
- **Webhook**: a web address that another program listens on. If you do not know what this is, you do not need it.

## Where to find it

- **Web:** in the menu, under **Build**, choose **Alerts**. On a small screen, press **Menu** at the bottom first. The messages themselves are in the bell at the top.
- **Phone:** the page is not in the app. Open Taskiem in your phone's browser. Alerts can come to the phone as notifications.
- **Chat:** you cannot set up alerts in chat. Alerts do come to a linked WhatsApp or Telegram.

## Who can use it

An owner and an admin make channels and rules. Others do not have **Alerts** in the menu. Any member can be told by a channel, whatever their role.

It is in every plan. WhatsApp, Telegram, Slack and email may not be on yet for every business.

## How to

### Add a place for alerts to go

**On the web**

1. In the menu, under **Build**, choose **Alerts**.
2. Under **Channels**, choose the **Kind**.
3. Type a **Channel name**, such as `Managers`.
4. Type who or where. For **Email**, put a comma between addresses. For **WhatsApp** and **Telegram**, type the emails that your members sign in with, not phone numbers.
5. Press **Add channel**.
6. Press **Send test** beside it. This sends a real message to everyone in the channel.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Channel added", and after the test "A test message reached Managers." The channel is used by the rules you tick it in. **It also gets, with no rule, what Taskiem tells the owners by itself**, such as a payment that was reversed. So put only people in it who may read that.

**To undo it:** press **Delete** beside the channel. It names the rules that use it, and asks first. It is taken off those rules too.

### Add a rule

**On the web**

1. In the menu, under **Build**, choose **Alerts**. Add a channel first if there is none.
2. Under **Rules**, type a **Rule name**, such as `Slow approvals`.
3. Under **When**, choose what to watch for.
4. If a **How long** box shows, type a time in minutes, hours or days, such as `30m`, `48h` or `7d`.
5. Leave **Environment** on `any`, or choose `prod` for your real work only.
6. Tick the channels, and press **Add rule**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Rule added", and the rule is live. Taskiem looks about twice a minute. It tells you once about each run or approval, not again and again. If ten approvals have waited too long already, one message names them all. After that, each new one gets its own.

**To undo it:** take the tick off **On** beside the rule. Messages that went out cannot be called back.

### Stop, start or remove a rule

**On the web**

1. In the menu, under **Build**, choose **Alerts**, and find the rule under **Rules**.
2. Take the tick off **On** to stop it, or tick it to start it again.
3. Or press **Delete**. It goes at once and does not ask.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the rule stops. The bell still tells owners about failed runs.

**To undo it:** tick **On**. A rule you deleted must be made again.

### Change a rule

**On the web**

1. In the menu, under **Build**, choose **Alerts**, and find the rule under **Rules**.
2. Press **Change** beside it. The boxes under the rules now hold that rule.
3. Change its name, what it watches for, the time or the channels, and press **Save rule**. **Cancel** leaves it as it was.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Saved", and the rule works the new way at once.

**To undo it:** press **Change** again and put back what it was.

### See what was sent

**On the web**

1. In the menu, under **Build**, choose **Alerts**.
2. Look at **Recent alerts**. It has the latest 100. Beside each channel it says `sent`, `pending` or `failed`, with the reason.
3. Press **open** to go to the run or the approval.

**On the phone**

You cannot see this list in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot see this list in chat.

**What happens next:** nothing changes. If one did not go, Taskiem tries again, up to 8 times in all, with longer and longer waits.

**To undo it:** there is nothing to undo.

### Receive alerts in your own program

This is for whoever writes your programs.

**On the web**

1. In the menu, under **Build**, choose **Alerts**. As the **Kind**, choose **Webhook**.
2. Type a **Channel name**, and an address that starts with `https://`.
3. Press **Add channel**, and copy the **Signing key** at once. **It is shown only once.**
4. Give the key to the person who runs that program, to keep where programs keep secrets. Do not paste it in a chat.
5. Press **Send test**.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem sends each alert to that address, signed with the key in the `Taskiem-Signature` header. The program should refuse one whose signature does not match.

**To undo it:** press **Delete** beside the channel. If the key was lost or seen by somebody, delete the channel and add it again: it gets a new key.

## Every setting

### Channels

- **What it does:** says where alerts go.
- **Choices:** the five kinds in the table.
- **Starts as:** no channels.
- **When you change it:** a new channel is used at once. A channel cannot be changed: delete it and add another.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Alerts**, **Channels**.

| Kind | What to type | Who gets it |
| --- | --- | --- |
| **Email** | **Recipients**: 1 to 20 emails, also of people outside your business | Each address |
| **Slack** | **Incoming webhook URL**: an address that Slack gives, which starts with `https://hooks.slack.com/services/` | One Slack channel |
| **Webhook** | **HTTPS URL**: the address of your own program | That program |
| **WhatsApp (members' linked numbers)** | **Members' emails**: 1 to 20 | Each member who has linked WhatsApp |
| **Telegram (members' linked accounts)** | **Members' emails**: 1 to 20 | Each member who has linked Telegram |

### Rules

- **What it does:** says what to watch for and which channels to tell.
- **Choices:** **Rule name**, **When**, **How long** for three of them, **Environment**, and one or more channels.
- **Starts as:** no rules. **Environment** starts as `any`. A new rule is **On**.
- **When you change it:** the **On** tick saves at once.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Alerts**, **Rules**.

| When | What it means | How long, if you leave it empty |
| --- | --- | --- |
| **A run fails** | A workflow stopped with a mistake | None |
| **A run takes longer than** | A run has not finished. One that only waits for a yes or no is counted too, and the message says "has waited for an approval" | 1 hour |
| **An approval waits longer than** | Nobody has said yes or no | 24 hours |
| **It is not known whether a step went through** | A person must check with the bank or service | None |
| **A provider changes its responses** | A service you connected now answers differently, and a workflow may break | None |
| **A credential or API key expires within** | A connection or a key will soon stop working | 7 days |
| **The audit log is anchored (email the signed anchor)** | A signed record of your audit log, to keep outside Taskiem | None |
| **A plan limit is reached (run quota, backlog, ingest rate)** | You used all that your plan allows | None |
| **A fix is proposed for a failed run (AI repair)** | Taskiem has a suggestion for you to read | None |
| **Your own encryption key (BYOK) is unavailable, or works again** | Only for a business that uses its own encryption key | None |

## Messages it sends

These come with no rule.

| What happened | In the bell | Who gets it | Also outside the app |
| --- | --- | --- | --- |
| A run failed | "Send receipts failed" | The owners, whoever started it and whoever published it | The owners: WhatsApp or Telegram, else email. At most once an hour for each workflow |
| A run needs a check | "Send receipts needs a person" | The same people | The same |
| A run that you started was refused by its approver | "Send receipts: refused", with who refused and why | Whoever started it | The same as the next line |
| A run that you started finished | "Your run of Send receipts finished" | Whoever started it | Their WhatsApp or Telegram, else email, if they chose it |
| Something in your business needs you, such as a payment that was reversed | A line that says what | The owners, or those it concerns | The owners' WhatsApp or Telegram, else email, and every alert channel |

A rule adds these.

| What happened | In the bell | Where else |
| --- | --- | --- |
| An approval has waited too long | "Approval waiting over 2 hours: Pay riders" | The channels in the rule |
| Any other rule found something | A line that says what | The channels in the rule |
| A rule for **A run fails** or **It is not known whether a step went through** | Nothing extra, because the people are told already | The channels in the rule |

In the bell, a rule tells the members named in its **Email**, **WhatsApp** and **Telegram** channels. If there are none, it tells the owners. Times in the messages are Nigerian time. A phone or a browser can also show a notification, under **Alerts** in your notification settings. Alerts never go to your customers.

## If something goes wrong

| What it says | Why, and what to do |
| --- | --- |
| "none of the channel's members has bound a WhatsApp number" | Ask each person to link WhatsApp on their own **Account** page |
| "is not a member", after an email | Use the email that the person signs in with |
| "give 1 to 20 recipients", "give 1 to 20 members' emails" | Type between 1 and 20 |
| "is not an email address" | Correct the address |
| "a Slack incoming webhook URL starts https://hooks.slack.com/services/, or pick a channel of your Slack connection" | Paste the whole address that Slack gave you |
| "a webhook URL must be https, without credentials" | Start it with `https://`, with no name or password in it |
| "the test message was not delivered", with a reason | Read the reason, correct the address, and test again |
| "too many test messages: try again in a few minutes" | Wait a few minutes |
| "is not a length of time: write it like 30m, 4h or 7d" | Type a number and `m`, `h` or `d`, with no space |
| "choose at least one channel" | Tick a channel. If the rule's channel was deleted, press **Change** beside the rule, tick another one and save |
| "a channel needs a name", "a rule needs a name" | Type a name |
| "confirm your email address first: open the link we sent you, or ask for a new one from Get started" | Confirm your own email, then add the **Email** channel |
| "You do not have access to this. An owner can give it to you, under Team." | Only an owner and an admin can use this page |

### Too many messages come

Give the rule a longer **How long**, or take the tick off **On**. For your own bell and chat, change your notification settings.

### I got no message about a failed run

Open **Recent alerts** and read what it says beside the channel. Outside the app, a second failure of the same workflow in the same hour is not sent again.

## What it does not do

- It does not start a run again or correct it.
- It does not watch one workflow only: a rule is for all of them.
- It does not send SMS.
- It does not say when a workflow did **not** start.
- It does not keep deleted channels or rules.

## Questions people ask

**Must I set this up to know when something fails?** No. Owners are told already.

**Can my accountant get alerts without an account?** Yes, with an **Email** channel. Remember that it also gets what Taskiem tells the owners.

**Why did a message come the moment I added a rule?** It told you about everything that was waiting too long already, in one message. It does not repeat them.

**Somebody dey my WhatsApp channel but e no get message. Why?** That person has not linked WhatsApp to their Taskiem account. Tell them to link it.

**Does a failed run cost me money?** The alert does not say. Open the run to see which steps were done before it stopped.

## Related

- Notifications (`settings/notifications`): how Taskiem reaches you yourself.
- One run (`building/one-run`): what happened in a run, and settling a step.
- Repair a failed run (`building/repair-a-failed-run`): what to do next.
- Approvals (`building/approvals`): answering what waits.
- Link your WhatsApp (`settings/link-whatsapp`): for WhatsApp alerts.
- Reports (`building/reports`): a list of failed steps for a period.
