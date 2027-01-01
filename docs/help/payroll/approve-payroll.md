---
id: payroll/approve-payroll
title: Approve a payroll
area: payroll
also_called: [approve salary, OK the payroll, sign off payroll, authorise salaries, "Waiting for approval", Reject, send payroll back, "Lock and pay", lock payroll, code from Payrolla, "The code from Payrolla", "Send me a code", "That code isn't right", "You prepared this payroll", "Link your Payrolla account first", "Review and approve in Payrolla", "Some people have no account to be paid into"]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Prepare payroll" or "Approve and pay the payroll"]
who_can_change: [owner, a role of your own with "Approve and pay the payroll"]
needs: [Payrolla connected by signing in (not with a key), your own Payrolla account linked, an Owner or Approver role in Payrolla]
on: [web, phone, chat]
sources: [web/src/pages/PayrollRun.tsx, web/src/lib/payrollrun.ts, mobile/lib/chat/payroll_run.dart, mobile/lib/chat/payroll_code.dart, api/payroll_runs.go, api/payroll_runs_chat.go, api/payroll_cards_live.go, api/payroll_chat_words.go, api/payroll_payment.go, api/payroll_connect.go, connectors/payrolla/runs.go, engine/payouts/payouts.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Approve a payroll

## What it is

A payroll that is prepared pays nobody until somebody agrees to it. There are two steps, and each one needs a code from Payrolla:

1. **Approve**: you agree that the figures are right.
2. **Lock and pay**: the payroll becomes final, and Payrolla pays everybody on pay day.

Payrolla is a separate company. It works the payroll out, holds the money, sends you the code and pays. Taskiem shows you the payroll and passes your code to Payrolla. If the figures are wrong, you can **Reject** the payroll, with a note, before you approve it.

## When to use it

- You got a message that a payroll is waiting for your approval.
- The payroll is approved, and you want your staff to be paid on pay day.
- Something is wrong in the payroll, and you want it corrected first.
- Taskiem asks for a code from Payrolla, and you want to know what it is.

## Words you will see

- **Waiting for approval**: nobody has agreed to it yet.
- **Approve**: say yes to the figures. Nobody is paid yet.
- **Lock and pay**: make it final. Payrolla pays everybody on pay day.
- **Reject**: send it back to whoever prepared it.
- **What needs fixing**: your note to them.
- **The code from Payrolla**: 6 digits that Payrolla sends to your own phone, email or authenticator app, for one step only.
- **Send a new code**: for when the first code did not come, or has run out.
- **Review and approve in Payrolla**: opens Payrolla. It shows when Payrolla was joined with a key, or did not allow Taskiem to approve.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, and press the payroll. The card is **Waiting for approval**, or **Approved: lock and pay next**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**, and tap the payroll. The buttons are in the green panel.
- **Chat:** press **Approve** or **Reject** on the payroll's card, or type `approve payroll`.

## Who can use it

You need all three of these:

- **In Taskiem:** you are an owner, or your role has "Approve and pay the payroll". It is a role your business makes for itself, which comes only with some plans. No ready-made role has it. See Members and roles (`team/members-and-roles`).
- **In Payrolla:** you have an account of your own there, as an Owner or an Approver. An Admin in Payrolla cannot approve.
- **Between the two:** you linked that account to yourself in Taskiem, once. See Link your Payrolla account (`payroll/link-payrolla-account`).

An Approver in Payrolla can approve, reject and lock. Only an Owner there can pay before pay day, or send failed payments again.

Somebody who may only see or prepare payroll sees no **Approve** button. While it waits they read "Waiting for approval. Those who approve payroll have been told." In chat they read "You can't do that to the payroll here. Ask the owner."

On the phone, if you have only "Approve and pay the payroll", open the app's **Settings** and tap **Payroll**, under **Your account**.

Connecting to Payrolla may not be on yet for every business. Neither may WhatsApp, Telegram or Slack.

## How to

### Approve a payroll

Check the figures first: the total, the number of people, **Since** and the month, the bonuses, and each person's pay. After you approve, nobody can change the payroll or leave somebody out in Taskiem.

If it says "No account to be paid into:" with names, have it put right first. Those people stop the payroll at the next step, when it is too late to leave them out.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Waiting for approval**, press **Approve**.
3. Read how many people and how much. Press **Send me a code**.
4. Find the code Payrolla sent you. The page says if it went to your phone or your email. If you use an authenticator app, open it.
5. Type the 6 digits under **The code from Payrolla**, and press **Approve**.

**On the phone**

1. Open **Payroll** (**Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**) and tap the payroll.
2. In the green panel, tap **Approve**.
3. Tap **Send me a code**.
4. Type the 6 digits, and tap **Approve**.

**In chat**

On the web and in the app, press **Approve** on the payroll's card in your chat with Taskiem. The same box for the code opens.

On WhatsApp or Telegram:

1. Press **Approve** on the card, or type `approve payroll`.
2. Read the answer. It has the month, the total and the number of people.
3. Send the 6 digits, and nothing else.

Send `stop` instead if you change your mind. The code is then not used.

On Slack no code is typed. Taskiem gives you a link, and you approve on the web.

**What happens next:** you read "Approved. Lock and pay?" Nobody is paid yet. Do the next step, **Lock and pay**, or your staff will not be paid on pay day.

Never give the code to anybody, Taskiem's and Payrolla's staff included. Nobody who helps you needs it.

**To undo it:** it cannot be undone in Taskiem. An approved payroll can be cancelled only in Payrolla, by a person there.

### Lock the payroll and have it paid

This commits the money. Payrolla pays everybody on pay day from your Payrolla wallet, and a locked payroll cannot be unlocked. It asks for a new code.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Approved: lock and pay next**, press **Lock and pay**.
3. Read the day everybody is paid. Press **Send me a code**.
4. Type the 6 digits, and press **Lock and pay**.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. In the green panel, tap **Lock and pay**.
3. Tap **Send me a code**, type the 6 digits, and tap **Lock and pay**.

**In chat**

On the web and in the app, press **Lock and pay** on the payroll's card.

On WhatsApp or Telegram, press **Lock and pay** under "Approved. Lock and pay?", or type `lock payroll`. Then send the 6 digits. On Slack, open the link it gives.

**What happens next:** you read "Locked. Payrolla pays 3 people ₦307,050 on 31 Dec." Everybody who may approve, and whoever prepared the payroll, is told. Make sure the money is in your Payrolla wallet before pay day. See Payroll payments (`payroll/payroll-payments`).

**To undo it:** it cannot be undone. For a mistake in a locked payroll, ask Payrolla, or correct it in next month's payroll.

### Reject a payroll

This sends it back to be corrected. It needs no code, but your Payrolla account must be linked. You can do it only before the payroll is approved.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Waiting for approval**, press **Reject**.
3. Type **What needs fixing**, such as "Zainab was on leave". It can have 300 characters.
4. Press **Send it back**.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. In the green panel, tap **Reject**.
3. Type **What needs fixing**, and tap **Send it back**.

**In chat**

1. Type `reject payroll`, or press **Reject** on the card.
2. Taskiem asks why. Type what needs fixing, such as `Musa's bonus is wrong`, or `stop` to leave it.
3. Read the question and say `yes`.

You can also write it all in one message: `reject payroll, Musa's bonus is wrong`.

**What happens next:** you read "Sent back. Whoever prepared it is told, with your note." The payroll becomes **Draft**, nobody is paid, and its page says who sent it back and why. When it is corrected and worked out again, it waits for approval once more, and everybody who may approve gets its card again.

**To undo it:** whoever may prepare payroll presses **Recalculate**. It waits for approval again.

### Get a new code

**On the web**

1. In the box where you type the code, press **Send a new code**.
2. Type the newest code. The older one no longer counts.

**On the phone**

1. Under the box for the code, tap **Send a new code**.
2. Type the newest code.

**In chat**

On WhatsApp and Telegram, press **Send a new code** when Taskiem offers it, or type `approve payroll` or `lock payroll` again.

**What happens next:** Payrolla sends another code. If you ask for too many, you must wait 10 minutes.

**To undo it:** there is nothing to undo. A code you do not use does nothing.

### Approve in Payrolla itself

**On the web**

1. Open the payroll. If Payrolla was joined with a key, or did not allow Taskiem to approve, you see **Review and approve in Payrolla**. Press it.
2. Payrolla opens in a new tab. Sign in and approve there.

**On the phone**

Open the payroll and tap **Review and approve in Payrolla**. Payrolla opens in your browser.

**In chat**

It cannot be done in chat.

**What happens next:** Taskiem shows the payroll as approved. Everybody who may approve is told who did it in Payrolla.

**To undo it:** ask Payrolla.

## Every setting

There are no settings here. Whether two different people must prepare and approve is set in Payrolla. **Payroll settings** shows how it is set. See How your payroll is set up (`payroll/payroll-setup`).

These are the limits:

| Thing | Limit |
| --- | --- |
| A code | 6 digits. It works once, for 5 minutes, for one step of one payroll |
| The note when you reject | It must be there, and at most 300 characters |

## Messages it sends

Taskiem sends these to the Taskiem chat, and to one chat app the person linked: WhatsApp, or else Telegram, or else Slack.

| Message | Who gets it | When |
| --- | --- | --- |
| The payroll's card, with "Waiting for approval" | Everybody who may approve payroll | It is worked out for the first time, and again each time it is corrected after somebody sent it back |
| Such as "Sam Okafor sent back December 2026 payroll: Zainab was on leave" | Whoever prepared it | Somebody rejects it |
| Such as "December 2026 payroll was approved by Sam Okafor. Nobody is paid until it is locked too." | Everybody else who may approve, in the Taskiem chat only | Somebody approves it in Taskiem |
| Such as "December 2026 payroll was approved by Sam Okafor in Payrolla." | Everybody who may approve. Whoever prepared it too, if it was sent back | Somebody approves it, sends it back or locks it in Payrolla itself |
| Such as "December 2026 payroll is locked. Payrolla pays 3 people ₦307,050 on 31 Dec." | Everybody who may approve, and whoever prepared it | It is locked |

The code comes from Payrolla, not from Taskiem. Your staff are told nothing at these steps. 3 days before pay day, and again 1 day before, Taskiem warns those who may approve if the payroll is still not approved or not locked. See Payroll payments (`payroll/payroll-payments`). These messages have no switch of their own.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "Link your Payrolla account first. It takes one code." | Taskiem does not know who you are in Payrolla | Press **Link my Payrolla account**. See Link your Payrolla account (`payroll/link-payrolla-account`) |
| "You prepared this payroll, so someone else must approve it. Ask Sam Okafor." | Your business set Payrolla so that two people are needed | Ask the person it names |
| "In Payrolla you can't approve payroll. Ask the owner to make you an Approver in Payrolla." | You are not an Owner or Approver there | The owner changes it in Payrolla |
| "Payrolla has nowhere to send you a code yet. Ask the owner to add your phone in Payrolla." | Payrolla has no phone, email or authenticator app for you | The owner adds it in Payrolla |
| "Some people have no account to be paid into: Chinedu Okoro. Add their account, or leave them out this month." | Somebody has no bank account in Payrolla. It shows when you lock | The payroll is approved, so nobody can be left out any more. Add the account on **Team**, have it approved, then lock. See Account changes (`payroll/account-changes`) |
| "No account to be paid into: Chinedu Okoro." and what to do | Somebody has no bank account in Payrolla | Before you approve, add their account on **Team**, or have them left out this month |
| "That code isn't right. Check it and type it again." | A digit is wrong, or it is an older code | Type the newest code |
| "That code has expired. Send a new code." | More than 5 minutes passed | Press **Send a new code** |
| "Too many wrong tries for that code. Send a new code." | It was typed wrong too many times | Press **Send a new code** |
| "That code was already used. Send a new code." | Each step needs its own code | Press **Send a new code** |
| "Payrolla has sent you too many codes. Try again in 10 minutes." | You asked for many codes | Wait 10 minutes |
| No code comes | It comes from Payrolla, to the phone or email Payrolla has for you | Read on the page where it went. Press **Send a new code**. If the number is wrong, correct it in Payrolla |
| "Sorry, I did not understand that." after you send a code in chat | No code is awaited any more, or the message had other words in it | Type `approve payroll` or `lock payroll`, and send the new code alone |
| "This payroll has moved on: it's now cancelled." | Somebody did something to it before you | Open it and read its step |
| "December 2026 payroll has changed since that message. Here it is now:" | The figures changed after the card was sent | Read the new figures, then press **Approve** on the new card |
| "December 2026 payroll isn't approved yet: approve it first." | You pressed **Lock and pay** too early | Approve it first |
| "Say why you're sending it back, in a short note." | There is no note | Type what needs fixing |
| "Your Payrolla wallet has … short by …" | There is too little money for this payroll | You can still approve and lock. Add money in Payrolla before pay day |
| "Taskiem has paused payments out for everyone for now. Nothing was sent. Try again once they are back on." | Payments are paused, so **Lock and pay** is too | Try again later. If pay day is near, ask Payrolla about locking it there |
| "Taskiem has paused payments out of this account. Nothing was sent. Write to Taskiem's support to know why." | Payments are paused for your business | Talk to a person at Taskiem |
| "Payrolla hasn't allowed Taskiem to do this. Reconnect Payrolla and allow Prepare payroll and Approve and pay." or "Ask the owner to allow this in Payrolla." | It was not allowed when Payrolla was connected | An owner connects again and allows it. See Connect Payrolla (`payroll/connect-payrolla`) |
| "You can't do that to the payroll here. Ask the owner." | Your role may not approve payroll | Ask the owner |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Open the payroll and read its step before you try again |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat. Never give them a code.

## What it does not do

- Approving alone pays nobody. The payroll must be locked too.
- It does not pay at once. Payrolla pays on pay day. An Owner in Payrolla can use **Pay now**.
- It cannot unlock a locked payroll, or take back an approval.
- It does not approve part of a payroll, or one person.
- It does not use your passkey or your PIN. It uses the code from Payrolla.
- It does not remind you every day of a payroll that waits. It does so 3 days and 1 day before pay day.

## Questions people ask

**I approved. Why does it ask for another code?** Locking is a second step with a code of its own. Without it, nobody is paid.

**Can I approve on WhatsApp?** Yes, if your number is linked. Press **Approve** on the card, then send the code alone.

**Who sends the code?** Payrolla, to the phone, email or authenticator app it has for you.

**Somebody called and asked for my code. Should I give it?** No. Never give it to anybody.

**Can my manager approve while I travel?** Yes, if their role in Taskiem may approve, they are an Approver in Payrolla, and their account is linked. Arrange it before you travel.

**Can I approve if the money is not there yet?** Yes. But Payrolla pays only when the money is in your Payrolla wallet.

**I rejected it by mistake.** Ask whoever prepares payroll to press **Recalculate**. It waits for approval again.

**Where can I see who approved it?** In the **Audit log**, which says who approved, locked or rejected a payroll. See Audit log (`team/audit-log`).

## Related

- Prepare a payroll (`payroll/prepare-payroll`): the step before.
- Link your Payrolla account (`payroll/link-payrolla-account`): do this once, before you can approve.
- Payroll payments (`payroll/payroll-payments`): pay day, and what to do when somebody is not paid.
- Bonuses and deductions (`payroll/bonuses-and-deductions`): correct the payroll before it is approved.
- Account changes (`payroll/account-changes`): when somebody has no account.
- Members and roles (`team/members-and-roles`): let somebody else approve.
