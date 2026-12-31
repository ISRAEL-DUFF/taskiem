---
id: settings/privacy-of-customers
title: When a customer asks you to erase their details
area: settings
also_called: [erase a customer, delete a customer, customer data, privacy, data protection, NDPA, right to be forgotten, "please erase the details you keep about me", forget me, remove customer details, personal data request, "This customer's details were erased"]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, operator, cashier]
who_can_change: [owner]
needs: []
on: [web, phone, chat]
sources: [api/admin.go, api/person_account.go, engine/access/access.go, web/src/pages/YouAccount.tsx, web/src/pages/Settings.tsx, web/src/lib/customerlines.ts, web/src/pages/Saved.tsx, mobile/lib/screens/you_account.dart, docs/privacy.md]
verified: 5f690ee3e
---

# When a customer asks you to erase their details

## What it is

A customer may ask you to erase what you keep about them: their name, their phone number, what they wrote to you.

An owner can erase one person from the whole business on the web, for good. You can also remove one thing at a time.

Taskiem tells customers that, under Nigeria's Data Protection Act, a business must erase what it holds about them when they ask, unless the law makes it keep a record, such as for tax. So do not leave a request without an answer.

## When to use it

- A customer writes "Hello, please erase the details you keep about me". The phone app writes these words for them.
- Somebody who once bought from you does not want you to have their number.
- You are a customer, and want to ask a business.

## Words you will see

- **Erase**: remove for good, so nobody can bring it back.
- "This customer's details were erased.": what a chat says when this has been done. The chat is closed.

## Where to find it

- **Web:** in the menu, choose **Settings**, then **Secrets & settings**. Go down to **Erase a person's details**.
- **Phone:** it is on the web only. You can remove single things in the app.
- **Chat:** nothing here can be done by typing.

## Who can use it

Only an owner may have a person's details erased from the whole business. Staff who get the request should tell the owner.

Removing one thing yourself follows the rules of the place it is in. An owner can do everything below.

## How to

### Erase a person from the whole business

Check first that no order of theirs is unfinished and no money is still owed. **This cannot be undone.**

**On the web**

1. In the menu, choose **Settings**, then **Secrets & settings**. Go down to **Erase a person's details**.
2. Under **You know them by**, choose **Phone number** or **Email**, and type it.
3. Tick "I have checked it is the right person, and I know it cannot be undone".
4. Press **Erase for good**, and confirm with your passkey or your authenticator code.
5. If you know them by a number and an email, do it again with the other one.

If a workflow is still using their details, Taskiem says so. Wait for it to finish, or tick **Stop it and erase**.

**On the phone**

You cannot do this in the phone app. Use the web.

**In chat**

You cannot do this in chat.

**What happens next:** nobody can read their name, numbers, address, messages and files in your business any more. Your orders, invoices and money log keep their amounts and dates. Their chat in Taskiem says "This customer's details were erased." and is closed: neither of you can write in it. The customer gets no message about it. When they open the chat, they read that you erased their details. So write to them before you erase.

**To undo it:** you cannot. If they write to you on WhatsApp or buy from your shop page, they start as somebody new. The old chat in Taskiem stays closed.

### Remove one thing

Each of these is for good. Check that you do not still need it, for an order that is not finished or money that is still owed.

**On the web**

1. **Saved things:** choose **Settings**, **Secrets & settings**. Press **Saved accounts**. Find the person, press **Remove**, then **Remove** again.
2. **People you message:** choose **Settings**, **Secrets & settings**, and go down to **People you message**. Press **Remove** beside the person.
3. **Voice notes:** in **Chat**, open the customer's chat. Press the arrow on a voice note, then **Delete the recording**.

**On the phone**

1. **Saved things:** tap the **Chats** tab, the three dots at the top, then **Settings**, then **Saved things**. Tap the person, then **Remove**, and **Remove** again.
2. **Voice notes:** open the customer's chat, press and hold a voice note, then tap **Delete the recording**.
3. For **People you message**, use the web.

**In chat**

You cannot do this in chat.

**What happens next:** that thing is gone for everybody in the business. The customer is not told, so write to them. Orders, invoices, receipts, messages and form answers with their name are still there.

**To undo it:** you cannot bring it back. You can only type it again.

### If you are a customer: ask a business to erase your details

**On the web**

1. Go to your own side, **You**. Open **Settings**, then **Privacy**.
2. Under **Businesses that have your number**, find the one you want to ask.
3. Press **Ask in the chat**, or **Start a chat** if you have none with them. Write that you want them to erase what they keep about you.

**On the phone**

1. Go to **You**, tap the three dots, then **Settings**, then **Privacy**.
2. Choose the business and tap **Ask to erase**. Taskiem writes the start of the message for you. Finish it and send it.

**In chat**

On WhatsApp, sending `STOP` to the business's own number deletes what you wrote to them there. It does not erase your orders.

**What happens next:** the business reads your message. Nothing is erased by sending it. If they do not answer, use **Report** in your chat with them.

**To undo it:** write to them again.

## Every setting

There are no settings for this.

## Messages it sends

Taskiem sends no message about it. The customer hears only what you write to them.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| **Erase a person's details** is not on the page | You are not an owner, or you are in the phone app. | Ask an owner to do it on the web. |
| "Taskiem holds nothing sealed under that number." | It is spelt differently, or you know them by an email. | Check it, or try the other one. |
| Taskiem asks for a passkey or a code and you have none | An erasure is always confirmed with one. | Add a passkey in **Account**, then try again. |
| "This customer's details were erased." | Their details were erased. | Neither of you can write in that chat any more. They can still buy from your shop page, or write to you on WhatsApp, as somebody new. |
| The old messages of a customer are gone | They sent `STOP` to your WhatsApp number. | Nothing. Their confirmed orders stay. |

## What it does not do

- Archiving, muting or blocking a customer erases nothing.
- A customer who deletes their Taskiem account does not erase what your business keeps.
- It does not reach what you wrote on paper, or saved on your phone or in another app.

## Questions people ask

**Must I erase everything a customer asks for?**
Not records the law makes you keep, such as for tax. Taskiem cannot tell you which those are. Ask your accountant or lawyer.

**How long are chats kept if nobody asks?**
A message is deleted a year after it was sent.

**Can my manager do it?**
A manager can remove some single things. Erasing a person from the whole business is for the owner.

## Related

- Chatting with customers (`orders/chatting-with-customers`): recordings, STOP, blocking and archiving.
- Saved things (`paying/saved-things`): removing a person you saved.
- People you message (`chat/people-you-message`): removing somebody who gets your updates.
