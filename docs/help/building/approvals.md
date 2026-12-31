---
id: building/approvals
title: Approvals
area: building
also_called: [approve, reject, decline, say yes or no, waiting for my approval, needs your OK, needs you, pending approval, approval request, boss approval, sign off, authorise, authorize a payment, confirm your decision, who must approve, approve on WhatsApp]
for: [owner, staff]
who_can_see: [owner, admin, approver]
who_can_change: [owner, approver]
needs: [something that waits for a yes or a no]
on: [web, phone, chat]
sources: [web/src/pages/Approvals.tsx, web/src/pages/Handoff.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatApprovalCard.tsx, web/src/App.tsx, mobile/lib/chat/today_tab.dart, mobile/lib/chat/approve.dart, mobile/lib/chat/approval_card.dart, mobile/lib/chat/alerts.dart, api/approvals.go, api/whatsapp_approvals.go, api/whatsapp_flows.go, api/whatsapp_pin.go, api/payments_pin.go, api/chat_actions.go, api/telegram.go, api/slack.go, api/governance.go, api/passkeys.go, api/server.go, engine/runtime/approvals.go, engine/decide/decide.go, engine/access/access.go, engine/push/push.go, engine/whatsapp/flows.go, engine/whatsapp/templates.go, engine/lang/messages/en.json]
verified: 98fa5d1ab
---

# Approvals

## What it is

Some things in your business must wait for a person to say yes: a big payment, a refund, an order to a supplier. Taskiem stops and asks. **Approvals** is the list of what waits for you. You press **Approve** or **Reject**, and Taskiem carries on.

For example, your manager asks to pay Bayo Rice Mills ₦450,000. Nothing leaves your wallet until you say yes. You do not need to know how anything is built to answer.

## When to use it

- Your phone, WhatsApp or bell says that something waits for your approval.
- Somebody tells you "I am waiting for you to approve it".
- You want to see everything that waits for your yes or no.
- WhatsApp sent you a link to confirm your decision.
- You pressed **Approve** and it was refused.

## Words you will see

- **Approval**: a request that waits for a yes or a no.
- **Workflow**: a job that Taskiem does by itself, step by step. Its name is at the top of each request. A **run** is one time it did the job.
- **Approve** and **Reject**: yes and no. On some cards, no is called **Decline**. It is the same.
- **Needs you**: on the phone, the list of things that wait for you.
- **Needs your OK**: the words on an approval's card in your chat with Taskiem.
- **Anyone who is an approver can answer**: which people were asked. A role is what somebody is in the business, such as Owner or Approver.
- **Level 1 of 2**: two people or groups must say yes, one after the other. This is the first.
- **1 of 2 approvals**: two people must say yes at this level, and one has.
- **Passkey**: your fingerprint, face or phone lock, used to prove it is you.
- **prod**: real work, not a test.

## Where to find it

- **Web:** in the menu, choose **Approvals**. It is near the top, with the number that waits. On a small screen, press **Menu** at the bottom first.
- **Phone:** tap the **Today** tab and look under **Needs you**. Or open the **Chats** tab, then **Taskiem**: each approval is a card near the end of the chat.
- **Chat:** type `approvals` to Taskiem on WhatsApp, Telegram or Slack, or in the Taskiem chat on the web and the phone. You can also type `menu`, then choose **Staff and tasks**, then **Waiting for your approval**.

## Who can use it

| Who | What they can do |
| --- | --- |
| **Owner** | Sees every approval, and may answer all but the ones they asked for or made |
| **Approver** | Answers what is asked of approvers |
| A business role, such as `finance` | Answers only what is asked of that role. **Approvals** is in their menu too |
| **Admin** | Has **Approvals** in the menu on the web, for customers' orders and for new versions to publish. Not for payments, and not in chat |
| Everybody else | Has no **Approvals** in the menu. In chat, `approvals` answers "You can't open Approvals in Ada's Kitchen. Ask the owner." |

**You cannot answer your own request.** If you asked for it, or you wrote or published the workflow it came from, somebody else must say yes or no. If nobody else in the business could answer, you may, and Taskiem records that you approved your own.

An owner gives these roles on **Members & keys**, on the web. WhatsApp, Telegram, Slack and phone notifications may not be on yet for every business. Without them, use the web or the app.

## How to

### See what waits for you

**On the web**

1. In the menu, choose **Approvals**.
2. Read each request: what it is, who asked, the amount, who gets it, and what else its maker chose to show. The oldest is first. On a wide screen, choose one from the list to open it beside.

**On the phone**

1. Tap the **Today** tab.
2. Look under **Needs you**. It shows up to 5 approvals. Tap one, or **See all approvals**, to open the full page on the web.

**In chat**

1. Type `approvals`. Taskiem sends up to 3, the oldest first, each with **Approve** and **Reject**.
2. Answer them, then type `approvals` again for the next ones.

**What happens next:** nothing changes until you answer. A request leaves the list when it is answered, when its time runs out, or when its run is stopped.

**To undo it:** there is nothing to undo. Looking changes nothing.

### Approve a request

When you approve, Taskiem goes on at once: it may pay, or send a message to a customer. It cannot be called back here. Read the name and the amount first.

**On the web**

1. In the menu, choose **Approvals** and find the request.
2. If it says **First payment to this account**, call the person on a number you know and check the account.
3. Press **Approve**.
4. Write a **Comment (optional)** if you like.
5. Press **Confirm**. If it asks for proof, press **Confirm with your passkey**, or type a code from your authenticator app and press **Confirm**.

**On the phone**

1. Tap the **Today** tab, find the request under **Needs you**, and tap **Approve**. Or tap **Approve** on its card in **Chats**, **Taskiem**.
2. Read **Approve it?**. Write a comment if you like.
3. Tap **Approve**, and use your passkey if it asks. **Not now** closes it with nothing done.

If the request came from a chat app, the Taskiem chat also shows a card that asks **Approve this?**, with **Reject** and **Approve**. That one answers as soon as you tap. It has no comment and does not ask again.

**In chat**

1. Read the message. If it says **First payment to this account**, check the account with the person before you go on.
2. Tap **Approve**. It answers as soon as you tap.
3. If the request needs proof that it is you, a form or a link comes. Finish there.

**What happens next:** the web says "Decision recorded". The chat says "Recorded: you approved ..." and whether the run continues or waits for more approvals. If more people must say yes, the next ones are asked now. Your name, the time and what you were shown are kept.

**To undo it:** you cannot. If money went to the wrong person, ask them to return it.

### Reject a request

**On the web**

1. In the menu, choose **Approvals** and find the request.
2. Press **Reject**. Write why under **Comment (optional)**.
3. Press **Confirm**, and give proof that it is you if it asks.

**On the phone**

1. Open the **Chats** tab, then **Taskiem**.
2. On the request's card, tap **Decline**. The **Today** tab has only **Approve**.
3. Write why if you like, and tap **Decline**.

**In chat**

Tap **Reject** on the message. It answers as soon as you tap.

**What happens next:** one no is enough. It ends the request, even if others already said yes. A payment is not paid. Any other job then does what its maker set for a no, and it may still go on with its other steps. If you are not sure what happens after a no, ask the person who made the workflow, or open the run afterwards and look.

**To undo it:** you cannot. The person must ask again.

### Prove it is you

Some requests need more than a tap. The card says what: "Needs your passkey", or "Needs your passkey or a code from your authenticator app". Your business chooses this in its approval policy.

**On the web**

1. Press **Approve** or **Reject** on the request.
2. Press **Confirm with your passkey** and use your fingerprint, face or phone lock. Or type the 6 digits under **Or an authenticator code** and press **Confirm**.

**On the phone**

1. Tap **Approve** or **Decline**, then confirm with your passkey.
2. To use a code, tap **Use a code from your authenticator instead** and type it. This is not offered where only a passkey will do.

**In chat**

- If your policy takes a WhatsApp PIN and you have set one, WhatsApp shows **Enter PIN**. Tap it, type your 4 digits in the form and press **Confirm**. Never send your PIN as a message.
- If not, Taskiem sends a link. Follow "Confirm a decision from the link in chat" on this page.

**What happens next:** your decision is recorded, with how you proved it was you.

**To undo it:** you cannot undo a recorded decision. To stop before that, press **Cancel** or **Not now**.

### Confirm a decision from the link in chat

You tapped **Approve** or **Reject** in chat, and Taskiem answered with a link. The decision is not recorded until you finish. The link works for 10 minutes, once, and only for you.

**On the web**

1. Open the link and sign in as yourself. The page says **Confirm your decision**.
2. Read what you chose, on which workflow, and the amount.
3. Press **Confirm with your passkey**. Or type a code from your authenticator app and press **Confirm**.

**On the phone**

Tap the link in WhatsApp, Telegram or Slack. It opens in your phone's browser, not in the Taskiem app. Follow the same page there. Or answer the request in the app instead.

**In chat**

The link comes there, but the proof is given on the page. Never send a code or a PIN as a message.

**What happens next:** the page says "Recorded. The request is now approved." or "rejected", with **Open the run**. The chat tells you too.

**To undo it:** you cannot. If you do not finish, nothing is recorded, and the request still waits. Type `approvals` for new buttons.

### Look closer before you decide

**On the web**

1. In the menu, choose **Approvals**.
2. Under the request, press **Open run**. You see every step of the job so far, who or what started it, and the values it used.

A person with only a business role may read "You do not have access to this. An owner can give it to you, under Team." Ask the person who made the request, or an owner.

**On the phone**

Open **Today**, tap the request under **Needs you**, and press **Open run** on the web page that opens.

**In chat**

You cannot open a run there. The message says who asked.

**What happens next:** nothing changes. The request still waits.

**To undo it:** there is nothing to undo.

## Every setting

### Comment (optional)

- **What it does:** keeps your reason with your decision, in the audit log. When you refuse a payment, the person who asked for it sees it.
- **Choices:** up to 500 characters, typed or spoken, or nothing.
- **Starts as:** empty.
- **When you change it:** it counts only for this one decision, and cannot be changed after.
- **Who can change it:** the person who is answering.
- **Where:** on the web and on the phone, before you confirm. Not on WhatsApp, Telegram or Slack.

## Messages it sends

| Who | What they get | Where |
| --- | --- | --- |
| Everyone who can answer | "Approval waiting: Pay a supplier", once for each level | The bell on the web |
| Everyone who can answer, with notifications on | The same, as a notification. Turn it off under **Notifications**, **Approvals** | The phone, or the browser |
| Everyone who can answer and has linked a chat app | "Approval needed", with what is asked, who asked, a warning if the account was never paid before, and **Approve** and **Reject** | WhatsApp, Telegram or Slack |
| The person who tapped, when proof is needed | A link to confirm it, or the PIN form on WhatsApp | The same chat |
| The others who were asked, once it is answered | Which request it was, and "Approved by ..." or "Rejected by ...", with the time | The same chat. On Telegram and Slack the first message changes |
| The person who asked | If it was refused: that it was refused, by whom and why. If nobody answered: that it was not approved in time. If not, "Your run of ... finished" when the whole job ends. For a payment, how it ended | The bell |

The person who will be paid, and customers, get nothing about the approval itself.

On WhatsApp, the buttons in a message work for 24 hours at most: "These buttons work until ...". The request may wait longer. Type `approvals` for new buttons. If the message says "This request expires", the request itself ends then.

**If nobody answers:** a request with a time limit shows "Waits until ..." on the web. When it passes, the request is refused, the job fails, or somebody else is asked once, as its maker chose. With no time limit, it waits until somebody answers.

## If something goes wrong

### I can't see Approvals

You are not somebody who can be asked. An owner gives the Approver role, or a business role, on **Members & keys**.

### I can see it, but there are no buttons

Under the request, or on its card in the chat or the app, there is a sentence that says why, such as "You asked for this, or made the steps it runs, so someone else must decide it". Ask another person with the role named under the request. On the phone, **Today** says "somebody else decides it".

### It was refused

| What it says | Why, and what to do |
| --- | --- |
| "you asked for this, or made the steps it runs, so someone else must decide it" | You started it, or you wrote or published the workflow. Another person must answer |
| "you asked for this, so another owner approves it" | Ask the other owner |
| "an approver of another level cannot approve this one too" | You already answered at another level. A different person must answer this one |
| "already decided" or "You have already decided this request." | Your answer is in. It may wait for others |
| "approval is closed", or "That request is already closed." | Somebody else answered, its time ran out, or the job was stopped |
| "That request has moved to its next level. Send *approvals* for what is waiting for you." | The level you were asked for is done |
| "That button is not valid any more. Send *approvals* for what is waiting for you." | The message is too old. Type `approvals` |
| "That request was already answered from this chat." | You used a button of that message before. Type `approvals` if it still waits |
| "That request was sent to someone else; it cannot be decided from this number." | Use your own number, linked to your own account |
| "that authenticator code is not right, or was already used" | Wait for the next code and type that one |
| "too many wrong authenticator codes; try again in 15 minutes" | Wait, or use your passkey |
| "This needs your passkey, and this phone cannot use one. Decide it on the web, on a device with your passkey." | Use the device that has your passkey |
| "This phone cannot use a passkey. Type a code from your authenticator app." | Type the 6 digits |
| "This needs your passkey or a code. Decide it in Approvals." | The card in the chat cannot take your proof. Open **Approvals** on the web |
| "this workflow version came from Git and Taskiem cannot tell who made it, so two different people must approve; you are the only person who can" | An owner must give another person the role |
| "You can't open Approvals in Ada's Kitchen. Ask the owner." or "You do not decide approvals in Ada's Kitchen." | You have no role that is asked. Ask an owner. An admin opens **Approvals** on the web |

### The link on WhatsApp does not work

| What it says | What to do |
| --- | --- |
| "this link is not valid any more; tap the button in WhatsApp again" | It is older than 10 minutes. Type `approvals` and tap again |
| "this link was already used" | Your decision is recorded |
| "this link was sent to someone else" | You are signed in as another person. Sign in as yourself |
| "this link is for another organisation: sign in to it (switch organisation) and open the link again" | Switch to the right business first |
| "You do not have access to this. An owner can give it to you, under Team." | The account you are signed in with cannot approve |
| "This page opens from a link Taskiem sends you on WhatsApp." | Part of the link is missing. Tap it in the message |

### My WhatsApp PIN is refused

- "That PIN is not right. 3 tries left." Type it again.
- After 5 wrong PINs in 15 minutes it says "Too many wrong PINs: your PIN is locked for 15 minutes. Decide in Taskiem instead." Answer on the web or in the app.
- "You have no WhatsApp PIN set. Decide in Taskiem instead." Set one under your account on the web, or answer there.

## What it does not do

- It does not take back a decision, and it does not change the amount. To pay another amount, reject it and ask for a new one.
- The app has no Approvals page of its own. It shows cards, and opens the web for the full list.
- A comment cannot be written on WhatsApp, Telegram or Slack. Answer on the web or in the app to say why.
- API keys cannot answer. Only people can.

## Questions people ask

**Will the money go if I do nothing?** No. A payment that waits is never paid without a yes.

**Two of us are approvers. Must both say yes?** Only if the request says so, such as "1 of 2 approvals" or "Level 1 of 2". If not, the first answer decides.

**I am the only person in my business. Can I approve my own?** Yes, unless your approval policy forbids it. The card says "You are the only person who can approve this". It is recorded that you approved your own.

**I am travelling. Can somebody approve for me?** Yes, if you have the **Approver** role. Hand over your approvals for some days on the web: see "Hand over your approvals" (`building/hand-over-approvals`). An owner can also give somebody the role that is asked.

**Can I approve with my PIN?** Only on WhatsApp, and only where your business's policy allows a WhatsApp PIN. A payment from Payments needs your passkey.

**Where are customers' orders?** An order that waits is on this page too, but it is easier to answer on **Orders**.

**What are the other parts of the page?** **Publishing to review** is for changes to workflows. **School postings and discounts** shows only in a school. **Delegations** is where you hand over your approvals.

## Related

- Hand over your approvals (`building/hand-over-approvals`): let a colleague answer while you are away.
- Approval policies (`building/approval-policies`): amounts, levels and proof.
- Two-person rules (`building/two-person-rules`): **Publishing to review**.
- Ask for a yes in a workflow (`building/approval-steps`): making one wait for a person.
- What staff may pay (`paying/what-staff-may-pay`): when a payment waits for you.
- Accepting and declining orders (`orders/accepting-and-declining`): customers' orders.
- When a second person must approve (`schools/second-person`): the school's part of the page.
- Passkeys and codes (`settings/passkeys-and-codes`): setting up your passkey, authenticator app or PIN.
- Notifications (`settings/notifications`): where you are told.
