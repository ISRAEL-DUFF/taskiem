---
id: settings/api-keys
title: API keys
area: settings
also_called: [API key, key for another system, access token, developer key, connect my website, connect my software, token, revoke a key, New API key, tsk_key]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/Members.tsx, web/src/App.tsx, api/auth.go, api/server.go, api/onboarding.go, api/approvals.go, api/notifications.go, engine/access/access.go, engine/alerts/alerts.go]
verified: 5f690ee3e
---

# API keys

## What it is

An API key lets another computer system work with your business in Taskiem. It is like a password made for a machine.

**You need one only if** you have your own software, or a developer who is connecting something to Taskiem. **If you do not know what this is, you do not need it.** Selling, invoices, orders and WhatsApp all work without one.

A key belongs to the business, but it works through the person who made it. It can never do more than that person may do.

## When to use it

- Your developer asks you for an API key.
- Your own stock or accounts software must read something from Taskiem.
- A key was seen by somebody who should not have it, and you want to stop it.
- A system that was connected to Taskiem stopped working.

## Words you will see

- **API key**: a long secret that starts with `tsk_key_`.
- **Permissions**: what the key may do. They are written as short codes, such as `invoice.read`.
- **Environment**: where the key works. **prod** is your real business. **dev** is a place for testing.
- **Expires**: the day the key stops by itself.
- **Last used**: when a system last used the key.
- **Revoke**: stop the key for good.
- **Run**: one time that an automatic job did its work.

## Where to find it

- **Web:** in the menu, under **Team**, choose **Members & keys**. Go down to **API keys**.
- **Phone:** API keys are not in the phone app. Use the web.
- **Chat:** API keys are not in chat. Use the web.

## Who can use it

An owner and an admin. So can somebody with a role of your own making that may manage members.

Other staff do not have **Members & keys** in the menu. If they open the page, it says "You do not have access to this. An owner can give it to you, under Team."

If you made your account with an email, confirm that email first.

## How to

### Make an API key

**Ask your developer first** which permissions the system needs. Give only those. Whoever holds the key can do everything it may do.

**On the web**

1. Under **Team**, choose **Members & keys**.
2. Beside **API keys**, press **New API key**.
3. In **Name**, write what it is for, such as "Shop website stock".
4. In **Environment**, choose **prod only** for your real business.
5. Under **Permissions**, tick only what the system needs. Each one says what it lets the key do. `run.read` and `run.start` start ticked. Untick them if it does not need them.
6. Press **Create**.
7. **Copy the key now.** It says "Copy it now; it is not shown again." Then press **Done**.

**What happens next:** The key is in the list, with its name, its first letters, who made it, the environment it is for, the day it expires, when it was last used and what it may do. It works at once. **It stops by itself after 90 days.** Write the day down.

**To undo it:** revoke the key.

Give the key only to the person who puts it in the system. Never put it in a WhatsApp group, in an email to many people, or on a web page. Taskiem never asks you for it.

### Replace a key that is about to stop

You cannot make a key last longer. Make a new one.

**On the web**

1. Make a new key with the same permissions.
2. Ask your developer to put the new key in the system.
3. When **last used** shows on the new key, press **Revoke** on the old one.

**What happens next:** the system goes on without a break.

**To undo it:** you cannot bring back a revoked key. Make another.

### Stop an API key

**This cannot be undone, and the system that uses the key stops working at once.**

**On the web**

1. Under **Team**, choose **Members & keys**, then go to **API keys**.
2. Beside the key, press **Revoke**.
3. It asks "Revoke" and the key's name. Press **OK**.

**What happens next:** The key does nothing from that moment. It stays in the list, marked **revoked**.

**To undo it:** you cannot. Make a new key.

If a key was lost or seen by a stranger, revoke it at once. Then look at what was done with it in **Audit log**, under **Settings** in the menu.

## Every setting

You choose these when you make the key. You cannot change them after: make a new key.

### Name

- **What it does:** helps you know which system uses the key.
- **Choices:** any words. It cannot be empty.
- **Starts as:** empty.
- **When you change it:** you cannot change it after the key is made.
- **Who can change it:** an owner, an admin, or a role that may manage members.
- **Where:** web only. **Members & keys**, **New API key**.

### Environment

- **What it does:** keeps the key to your real business or to testing.
- **Choices:** **All**, **prod only**, **dev only**.
- **Starts as:** **All**.
- **When you change it:** you cannot change it after the key is made.
- **Who can change it:** an owner, an admin, or a role that may manage members.
- **Where:** web only. **Members & keys**, **New API key**.

### Permissions

- **What it does:** says what the key may do. For example `invoice.read` reads invoices, `invoice.manage` makes and changes them, and `table.read` reads your tables.
- **Choices:** any that you have yourself. At least one.
- **Starts as:** `run.read` and `run.start` ticked.
- **When you change it:** you cannot change it after the key is made. If you lose a permission yourself, the key loses it too.
- **Who can change it:** an owner, an admin, or a role that may manage members.
- **Where:** web only. **Members & keys**, **New API key**.

## Messages it sends

Nothing is sent when a key is made, used or revoked. Owners are told in the bell 7 days before a key ends, and when a key stops because the person who made it left. They also get it on WhatsApp, Telegram or by email, as they chose under **Notifications**, **Things to put right**. A key that nobody used for 90 days is left out. Making and revoking a key are written in **Audit log**.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| You closed the page before you copied the key | It cannot be shown again. Revoke it and make a new one. |
| The system says "authentication required" | The key was revoked, its 90 days ended, it was copied wrongly, or the person who made it left the business. The list says when the maker has left. Make a new key. |
| The system says "requires" and a code, such as "requires member.manage" | The key does not have that permission, or the person who made it lost it. Make a new key with it. |
| The system says "approvals are decided by people, not API keys" | A key cannot say yes to anything. A person must do it. |
| "confirm your email address first: open the link we sent you, or ask for a new one from Get started" | Confirm your email, then make the key. |
| A permission is not in the list | You do not have it yourself. Ask an owner to make the key. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role may not manage members. Ask an owner. |

## What it does not do

- A key cannot approve anything.
- A key does not sign a person in, and you cannot open Taskiem with it.
- A key has no notifications of its own.
- You cannot see the whole key again, change it, or make it last longer than its day.
- It cannot change what a key may do, or how long it lasts. Make a new key.

## Questions people ask

**Do I need an API key to use WhatsApp or take orders?**
No.

**Somebody says they are from Taskiem and wants my API key. Should I send it?**
No. Never give it to anybody except the person connecting your own system.

**The person who made our key is leaving. What happens?**
The key stops when they leave the business. Before that day, somebody who stays should make a new one.

**Is it one key for the whole business?**
You can make many. Make one for each system, so that you can stop one without stopping the others.

**Can I make a key on my phone?**
Not in the app. Open Taskiem on the web.

**How do I write the program that uses the key?**
This page does not teach that. Ask your developer.

## Related

- Your company's own sign-in (`settings/single-sign-on`): staff sign in with your company's system.
- Encryption keys (`settings/encryption-keys`): a different thing, how your secrets are locked.
- Your account (`settings/your-account`): confirm your email.
- Add staff (`team/add-staff`): give a person, not a machine, a way in.
