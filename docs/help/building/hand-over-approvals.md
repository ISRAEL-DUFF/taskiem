---
id: building/hand-over-approvals
title: Hand over your approvals
area: building
also_called: [delegate, delegation, delegations, someone to approve for me, stand in, cover for me, on leave, annual leave, travelling, approve while I am away, covering for, relief approver, revoke delegation, hand over approval]
for: [owner, staff]
who_can_see: [owner, admin, approver]
who_can_change: [owner, approver]
needs: [an approval role of your own, a colleague who can answer approvals]
on: [web]
sources: [web/src/pages/Approvals.tsx, web/src/App.tsx, api/governance.go, api/approvals.go, api/server.go, engine/runtime/approvals.go, engine/access/access.go, engine/alerts/people.go]
verified: 98fa5d1ab
---

# Hand over your approvals

## What it is

When you are away, a colleague can say yes or no in your place, until a day you choose. This is called a **delegation**. It covers the requests that wait for a role you hold, such as `finance`.

For example, Kemi approves equipment for the kitchen in the role `finance`. She goes on leave for a week. She hands `finance` to Ngozi until Friday, and nothing waits for her to come back.

## When to use it

- You are going on leave or travelling, and people need your approval.
- You want someone to approve for a few days, and then stop by itself.
- You see "Covering for" on a request and want to know what it means.
- You came back early and want your approvals back.

## Words you will see

- **Approval**: a request that waits for a yes or a no.
- **Delegations**: the part of the **Approvals** page where approvals are handed over.
- **Delegate**: the button that hands them over.
- **Business role**: a role name your own business uses for approvals, such as `finance` or `head_of_kitchen`. It is not one of the ready-made roles, such as Approver or Cashier.
- **Ends**: the day and time it stops.
- **Covering for kemi@...**: on a request, it means you are answering in that person's place.
- **Revoke**: stop a delegation before its end.
- **revoked**: it was stopped early.

## Where to find it

- **Web:** in the menu, choose **Approvals**, then go down to **Delegations**. On a small screen, press **Menu** at the bottom first.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser and use the web page.
- **Chat:** you cannot do this in chat.

## Who can use it

| Who | What they can do |
| --- | --- |
| Someone with a business role **and** the Approver role, or an Owner with a business role | Hands that role over |
| Someone with the Approver role | Hands that role over |
| Someone with a business role only | Has no form, and reads why. An owner must also give them the Approver role |
| An Owner with no business role | Has no form, and reads what to do instead: give somebody the role that the requests go to |
| The colleague who covers | Must be able to answer approvals: the Approver role, or an Owner. If they cannot, Taskiem refuses and says so |

You see the delegations you gave and the ones given to you. An owner and an admin see everybody's, and may revoke them.

An owner gives roles on **Members & keys**, on the web.

## How to

### Hand your approvals to a colleague

Your colleague needs the Approver role, or must be an Owner. An owner gives it.

**On the web**

1. In the menu, choose **Approvals**, and go down to **Delegations**.
2. In **Colleague's email**, type the email they sign in with.
3. If you hold more than one approval role, tick what you hand over under **Roles to hand over**.
4. In **Ends**, choose the day and time it stops.
5. In **Reason**, type why, such as "On leave".
6. Press **Delegate**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the page says "Handed over. They were told", and it starts at once. Your colleague is told, with the last day and your reason. They now get the requests for that role, also those that already wait, and hear of them as you do. You still see the requests too, and may answer them. For each request, one of you answers, not both.

**To undo it:** press **Revoke** beside it.

### Stop it early

**On the web**

1. In the menu, choose **Approvals**, and go down to **Delegations**.
2. Find the line with your colleague's email and press **Revoke**. It does not ask again. An owner or an admin can do this for you.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the page says "Delegation removed", and the line says **revoked**. Your colleague no longer sees the requests for your role. What they already approved or refused stays. Nobody is told.

**To undo it:** hand it over again.

### Answer in a colleague's place

**On the web**

1. In the menu, choose **Approvals**. A request you cover says **Covering for** and their email.
2. Press **Approve** or **Reject**, then confirm.

**On the phone**

Tap the **Today** tab and look under **Needs you**, or open the **Chats** tab, then **Taskiem**. The requests you cover are among your own. The app does not say whom you cover for.

**In chat**

Type `approvals`. The requests you cover come with your own, with **Approve** and **Reject**.

**What happens next:** your decision counts as theirs. Both names are kept with it. If the request asks for a passkey or a code, you use your own, never theirs.

**To undo it:** a decision cannot be undone.

## Every setting

### Colleague's email

- **What it does:** says who answers in your place.
- **Choices:** the email of one person who is already in your business and can answer approvals.
- **Starts as:** empty.
- **When you change it:** you cannot change a delegation. Revoke it and make a new one.
- **Who can change it:** the person who hands over.
- **Where:** web, **Approvals**, **Delegations**.

### Roles to hand over

- **What it does:** says which of your approvals your colleague gets.
- **Choices:** tick one or more of the approval roles you hold. With only one, there is nothing to tick. Owner and Admin cannot be handed over.
- **Starts as:** nothing ticked.
- **When you change it:** you cannot change a delegation. Revoke it and make a new one.
- **Who can change it:** the person who hands over.
- **Where:** web, **Approvals**, **Delegations**.

### Ends

- **What it does:** the day and time your colleague stops covering.
- **Choices:** any time from now up to 90 days ahead.
- **Starts as:** empty.
- **When you change it:** you cannot change it. Revoke the delegation and make a new one.
- **Who can change it:** the person who hands over.
- **Where:** web, **Approvals**, **Delegations**.

### Reason

- **What it does:** says why, for your records. It shows beside the delegation and is kept in the audit log.
- **Choices:** any words. It cannot be empty.
- **Starts as:** empty.
- **When you change it:** you cannot change it after.
- **Who can change it:** the person who hands over.
- **Where:** web, **Approvals**, **Delegations**.

## Messages it sends

- **When you hand over:** your colleague is told "... handed you their approvals", with the role, the last day and your reason: in the bell, and by their linked chat app or email if they chose that.
- **When you revoke:** nobody gets a message. Tell your colleague yourself.
- **When a request comes while they cover:** your colleague and you are both told, by the bell, and by phone or a linked chat app if they use those.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| No form under **Delegations** | Read the sentence there. You need the Approver role too, or you are an owner with no approval role of your own. An owner can give somebody else the role for now |
| "ngozi@example.com cannot answer approvals, so nobody would answer yours. Choose somebody who can, or ask an owner to give them the Approver role in Team first" | Choose another colleague, or ask an owner |
| "ngozi@example.com is not a member" | That email is not in your business. Check the spelling, or ask an owner to invite them |
| "delegate to someone else" | You typed your own email |
| "you can only delegate roles you hold (treasury)" | You do not hold that role any more. Load the page again |
| "delegation is for approval roles, not owner" | An owner's or admin's role cannot be handed over |
| "a delegation ends after it starts and lasts at most 90 days" | Choose a time in the future, not more than 90 days ahead |
| "roles and a reason are required" | Type a reason |
| My colleague sees nothing | The delegation ended, you no longer hold the role yourself, or their Approver role was taken away |
| My colleague is told someone else must decide it | You asked for that request, or made its workflow. Then neither of you may answer it |

## What it does not do

- It does not start on a later day. It starts when you press **Delegate**.
- It does not hand over an owner's or admin's powers.
- It does not let two people count as two. Where two people must agree, you and the colleague who covers for you count as one.
- It does not let your colleague hand it on to another person.
- It does not cover what a school's second person approves under **School postings and discounts**.
- It is not in the app or in chat.

## Questions people ask

**Can I still approve while somebody covers for me?** Yes. The first of you to answer decides.

**What happens on the last day?** It stops by itself at the time you chose. Requests nobody answered wait for you.

**My boss is away and forgot to hand over. What can I do?** An owner can give you the role on **Members & keys**, or an owner can answer the request.

**Can an owner stop a delegation I gave?** Yes. An owner and an admin have **Revoke** beside it. It also stops working if the role is taken away from you.

**Will people know my colleague approved for me?** Yes. The approvals report names both.

## Related

- Approvals (`building/approvals`): answering what waits.
- Reports (`building/reports`): who approved what, and for whom.
- Approval policies (`building/approval-policies`): where role names are used.
- Members and roles (`team/members-and-roles`): giving someone the Approver role or a business role.
- The audit log (`team/audit-log`): every delegation is written there.
