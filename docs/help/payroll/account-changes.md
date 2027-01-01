---
id: payroll/account-changes
title: Account changes
area: payroll
also_called: [new salary account, change salary account, change bank details, change of bank, approve account, approve new account, reject account change, account waiting, held account, worker changed bank]
for: [owner, staff]
who_can_see: [owner, a role you made that may see, prepare or approve the payroll]
who_can_change: [an owner or a role you made that may prepare asks; an approver linked to Payrolla approves or rejects]
needs: [Payrolla connected, an approver who linked their own Payrolla account in Taskiem]
on: [web, phone, chat]
sources: [web/src/App.tsx, web/src/pages/PayrollTeam.tsx, web/src/pages/Payroll.tsx, web/src/lib/payrollteam.ts, mobile/lib/chat/payroll_team.dart, mobile/lib/chat/payroll_page.dart, api/payroll_team.go, api/payroll_connect.go, api/payroll_team_heard.go, api/payroll_bank_cards_live.go, api/payroll_chat_words.go, engine/alerts/tellpeople.go, engine/access/access.go, engine/lang/messages/en.json]
verified: f03e7c9a9
---

# Account changes

## What it is

When somebody on the payroll gets a new salary account, the new account waits on this page. It is used only after an approver approves it, with a code that Payrolla sends.

Until then Payrolla pays the person into the old account.

The first account of a new person does not wait here. It is used at once.

## When to use it

- Somebody who works for you changed their bank.
- A bank returned a salary, because the account is closed or wrong.
- You got a message that an account change is waiting.
- You are an approver, and you check this page before you approve a payroll.

## Words you will see

- **New account** (web) or **New salary account** (phone): the form that asks for the change.
- **Approver**: a person who may approve payroll, in Payrolla and in Taskiem.
- **Held**: waiting, and not used yet.
- **Asked by**: who wants the change. It can be somebody in Taskiem, the employee, or somebody in Payrolla.
- **Decide** (phone): opens the change so that you approve or reject it.
- **The code from Payrolla**: 6 digits that Payrolla sends to the approver, or that their authenticator app shows.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Account changes**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**, then **Payroll**. Under **People**, tap **Account changes**.
- **Chat:** type `account changes`.

To ask for a change, start from **Team** in Payroll, not from this page.

## Who can use it

| Who | Sees the list | Asks for a change | Approves or rejects |
| --- | --- | --- | --- |
| **An owner** | Yes | Yes | Yes, with their own Payrolla account linked |
| A role you made with **payroll.read** | Yes | No | No |
| A role you made with **payroll.prepare** | Yes | Yes | No |
| A role you made with **payroll.approve** | Yes | No | Yes, with their own Payrolla account linked |
| **The person paid** | Only their own, on **My pay** | For themselves, on **My pay** | No |

The ready-made roles, such as Admin and Shift manager, do not open this page. On the phone, somebody with only **payroll.prepare** or **payroll.approve** opens **Payroll** from the app's **Settings**, under **Your account**. Making your own roles may need a plan that has it.

**You cannot approve a change you asked for yourself**, unless you are the only approver your business has in Payrolla.

## How to

### Ask for a new salary account for somebody

Get the new account from the person themselves, and be sure it is really them. They can also ask for it on their own **My pay** page.

**On the web**

1. Choose **Payroll**, then **Team**.
2. Find the person and press **New account**. On a wide screen, press their name first.
3. Choose the **Bank** and type the 10-digit **Account number**.
4. Press **Check the account** and read the name.
5. Press **Ask for the change**.

**On the phone**

1. Open **Payroll**, then **Team**, and tap the person.
2. Tap **New salary account**.
3. Choose the bank and type the account number. Tap **Check the account** and read the name.
4. Tap **Ask for the change**.

**In chat**

Type `change Zainab's salary account`. You get a link to **Team**. An account number is never typed in a chat message.

**What happens next:** you see "Held until another approver approves it. They're paid into ••6789 until then." The approvers who linked their Payrolla account are told. If none has, everybody who may approve is told to link theirs first. If you are the only approver, it says that you approve it in Account changes.

**To undo it:** if you may approve payroll, open **Account changes** and reject it. If not, ask an approver to reject it. Asking again with another account takes the place of the first one.

### Approve a new salary account

After you approve, this person's pay goes to the new account. Look at the name first. It should be the person's own name. If you did not expect the change, call the person before you approve.

**On the web**

1. Open **Payroll**, then **Account changes**.
2. Read the name, the bank, the last 4 digits and who asked. Press **Approve**.
3. Press **Send me a code**. If you use an authenticator app, open it.
4. Type **The code from Payrolla** and press **Approve**.

**On the phone**

1. Open **Payroll**, then **Account changes**.
2. Tap the change that says **Decide** and read it.
3. Tap **Send me a code**, type the code and tap **Approve**.

**In chat**

1. On WhatsApp or Telegram, type `account changes` and press **Approve** with the person's name. You can also type `approve Zainab's account change`.
2. Payrolla sends you a code. Type it in that same chat. It works once, for 5 minutes. To stop, type `stop`.

In the Taskiem chat in the app or on the web, and on Slack, you get a link to the page. Type the code there.

**What happens next:** you see "Approved. Payrolla pays them into the new account from now on." Whoever asked is told, and so is the person if they are linked in Taskiem.

**To undo it:** you cannot take back an approval. Ask for the old account again on **Team**. That waits for an approver too.

### Reject a new salary account

You do not need a code to reject.

**On the web**

1. On **Account changes**, press **Reject** beside it.
2. Type **Why, in a few words (they are told this)**, up to 300 characters. Press **Reject**.

**On the phone**

1. On **Account changes**, tap the change, then **Reject**. If you asked for it yourself, this opens at once.
2. Type why and tap **Reject**.

**In chat**

Type the reason in the same message: `reject Zainab's account change, wrong bank`.

**What happens next:** you see "Rejected. They're still paid into their current account." The person is told that it was not approved, with the reason you typed. Whoever asked for it is told too.

**To undo it:** ask for the account again on **Team**.

## Every setting

This page has no settings. Who can approve is set in two places, and a person needs both.

### Who can approve account changes

- **What it does:** lets a person approve or reject new salary accounts, and approve the payroll too.
- **Choices:** in Taskiem, a role with **payroll.approve**. In Payrolla, an Owner or an Approver.
- **Starts as:** the owner, once their Payrolla account is linked.
- **When you change it:** the person must also link their own Payrolla account once, under **Payroll settings**.
- **Who can change it:** an owner in Taskiem. In Payrolla, somebody who may change who uses it there.
- **Where:** the role, web only: **Members & keys**, **Roles**. The rest is in Payrolla.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| "Account change waiting", with the person's name, the new account's name, the bank, the last 4 digits and who asked | Approvers who linked their Payrolla account, but not the one who asked and not the person paid | Somebody asks for a change |
| "Account change waiting", and that nobody here has linked their Payrolla account | Everybody who may approve payroll, but not the person paid | Somebody asks for a change, and no approver has linked their account |
| "Account change approved" or "Account change rejected", with why it was rejected | Whoever asked in Taskiem | An approver decides |
| "Your new salary account was approved. You're paid into it from now on." | The person, if they are linked in Taskiem | It is approved |
| "Your salary account change was not approved. You're still paid into your current account." and the reason. "Ask your employer why." if it was rejected in Payrolla | The person, if they are linked in Taskiem | It is rejected |
| A code of 6 digits | The approver, from Payrolla | They press **Send me a code** |

Taskiem's messages come in the bell on the web, and on a linked WhatsApp or Telegram, or else by email. Each person can turn off the chat and the email under **Things to put right**, on the web in **Settings**, **Notifications**.

If you are the only approver and you ask for the change yourself, nobody is told. Open **Account changes** and approve it.

Never tell anybody the code, not even somebody who says they are from Payrolla or Taskiem. Type it only on this page, or in your own chat with Taskiem when it has just asked you for it.

WhatsApp, Telegram, Slack and email messages may not be on yet for every business.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "You asked for this account change, so someone else must approve it." | Ask another approver |
| "Link your Payrolla account first. It takes one code: Payroll settings, Link my Payrolla account." | Link your own Payrolla account, then come back |
| "In Payrolla you can't approve payroll. Ask the owner to make you an Approver in Payrolla." | The owner changes your role in Payrolla |
| "Payrolla has nowhere to send you a code yet. Ask the owner to add your phone in Payrolla." | The owner adds your phone in Payrolla |
| "That code isn't right. Check it and type it again." | Use the newest code. An older one does not work |
| "That code has expired.", "Too many wrong tries for that code." or "That code was already used." | Press **Send a new code** |
| "Payrolla has sent you too many codes. Try again in 10 minutes." | Wait 10 minutes. On the web, close the form first, then start again |
| "This account change was already decided." or "This account change was decided elsewhere." | Another approver did it. Open the page again |
| "The bank has no such account. Check the number and the bank." | Ask the person for the number and the bank again |
| "You're already paid into that account." | It is the account they have now. Nothing to change |
| "This person has left, so their account can't be changed." | Their employment ended in Payrolla |
| "Say in a few words why (300 characters at most)." | Type a reason, or a shorter one |
| "Something went wrong on our side. Try again in a minute." | Wait a minute and press the button again |
| "Payrolla did not answer just now; try again in a minute." | Wait a minute and try again |

### There is no Approve button

Your role may only see or prepare the payroll. An owner can give you a role with **payroll.approve**.

### No code comes

Payrolla sends it to the phone or email it has for you, and the page says which. If you have an authenticator app for Payrolla, the code is in the app and nothing is sent. If you press **Send a new code** many times, wait 10 minutes.

### The change is not on the list

It was decided already, or a newer request for the same person took its place.

## What it does not do

- It does not move pay that was already sent.
- It does not show the full account number.
- It does not approve several changes at once.
- It does not approve the month's payroll. That has a code of its own.
- It does not change accounts under **Where we pay them** or in **Saved things**.

## Questions people ask

**Pay day is tomorrow and the change is still waiting. Which account is paid?** The old one. Approve the change before the pay goes out if you want the new one.

**I am the only owner and the only approver. Can I approve my own request?** Yes, if nobody else can approve in Payrolla. You still need the code.

**The name of the new account is not my worker's name. Should I approve?** Ask the worker first. If they cannot explain it, reject it.

**My worker asked for a change on My pay. Do I still approve it?** Yes. It says **Asked by the employee**. The code they typed is not your approval.

**Can I approve in Payrolla and not in Taskiem?** Yes. The change then leaves this page.

**Dem fit change my worker account make I no know?** Every change waits here until an approver approves it. Open this page to see what waits.

## Related

- Payroll team (`payroll/payroll-team`): where you ask for a new account.
- My pay (`payroll/my-pay`): how a person asks for their own new account.
- Link your Payrolla account (`payroll/link-payrolla-account`): needed before you can approve.
- Approve a payroll (`payroll/approve-payroll`): the month's payroll.
- Payroll payments (`payroll/payroll-payments`): a salary the bank returned.
- What staff may pay (`paying/what-staff-may-pay`): linked accounts for payments outside payroll.
- Members and their roles (`team/members-and-roles`): giving a role that may approve.
