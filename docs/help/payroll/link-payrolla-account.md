---
id: payroll/link-payrolla-account
title: Link your Payrolla account
area: payroll
also_called: ["Link my Payrolla account", "Who can approve in Payrolla", approver, approve payroll, Payrolla code, "Link your Payrolla account first", "Looks like you (same email)", "No phone for codes yet", unlink approver, code did not come, authenticator app, "Send me a code", remove an approver]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Approve and pay the payroll"]
who_can_change: [owner, a role of your own with "Approve and pay the payroll" (their own link)]
needs: [Payrolla connected by signing in, an account of your own in Payrolla that can get codes]
on: [web, phone]
sources: [web/src/pages/PayrollSettings.tsx, web/src/lib/payroll.ts, mobile/lib/chat/payroll_settings.dart, mobile/lib/chat/payroll_code.dart, mobile/lib/chat/payroll_page.dart, api/payroll_connect.go, api/server.go, engine/access/access.go, connectors/payrolla/connect.go]
verified: f03e7c9a9
---

# Link your Payrolla account

## What it is

Payrolla is the separate company that works out and pays your payroll. When you approve a payroll in Taskiem, Payrolla must know that it is you.

So you link yourself once to your own account in Payrolla. Payrolla sends a code to that account, and you type it in Taskiem. After that you can approve payroll in Taskiem as that person. Each approval still needs a new code from Payrolla.

Payrolla decides who may approve and who may pay. Linking does not give anybody a right they do not have there.

## When to use it

- You will approve or pay payroll in Taskiem.
- Taskiem says "Link your Payrolla account first. It takes one code."
- You linked the wrong account.
- Somebody who approved payroll has left, and you are the owner.

## Words you will see

- **Who can approve in Payrolla**: the list of people Payrolla knows, with what each may do there.
- **Owner**, **Admin**, **Approver**: the person's place in Payrolla. It is not their role in Taskiem.
- **Approves and pays**, **Approves**, **Pays**: what Payrolla lets them do. If none shows, they can do neither.
- **The code from Payrolla**: 6 digits that prove the account is yours. Payrolla sends it, not Taskiem.
- **Authenticator app**: an app on your phone that makes codes.

What stands beside each person:

| You see | Meaning |
| --- | --- |
| **Looks like you (same email)** | Their email in Payrolla is the one you sign in to Taskiem with. This is most likely you |
| **Not linked** | Nobody in Taskiem is linked to them |
| **Linked to you** (on the phone, **(you)** after the name) | You are linked |
| **Linked to** a name | Somebody else in your business is linked to them |
| **Linked to Someone no longer in this business** | The person left. The owner can unlink them |
| **No phone for codes yet** | Payrolla has nowhere to send them a code |

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Payroll settings**, and find **Who can approve in Payrolla**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**. Go down and tap **Payroll settings**.
- **Chat:** it cannot be done by typing. If you try to approve a payroll in a chat before you are linked, Taskiem sends you to **Payroll settings**.

## Who can use it

To link, you need both of these:

- In Taskiem: you are the owner, or your role has "Approve and pay the payroll". Such a role is one your business makes for itself, which only some plans allow. See Members and roles (`team/members-and-roles`).
- In Payrolla: an account of your own that can get codes, and may approve or pay. **Link my Payrolla account** does not show beside an Admin, who may do neither.

People with "See the payroll" can read the list but cannot link. You can unlink yourself. Only the owner can unlink somebody else.

On the phone, if you may only approve, open the app's **Settings** and tap **Payroll**, under **Your account**.

The list shows only when Payrolla was connected by signing in and allowed Taskiem to approve. With a key it does not show. Connecting to Payrolla may not be on yet for every business.

## How to

### Link your own account

Have your phone near you. The code goes to the phone number, email or authenticator app that Payrolla has for that account. Taskiem does not choose which.

Never give the code to anybody, Taskiem's staff included.

**On the web**

1. In the menu, under Money, choose **Payroll**, then **Payroll settings**.
2. Under **Who can approve in Payrolla**, find your own name. If Taskiem knows your email there, it says "Looks like you (same email)".
3. Press **Link my Payrolla account** beside your name, not beside anybody else's.
4. Press **Send me a code**. Taskiem says where the code went, or "Open your authenticator app for the code."
5. Type it in **The code from Payrolla** and press **Link my account**.

**On the phone**

1. Open **Payroll**, go down, and tap **Payroll settings**.
2. Under **Who can approve in Payrolla**, tap **Link** beside your own name.
3. Tap **Send me a code**.
4. Type the 6 digits and tap **Link my account**.

**What happens next:** your line says **Linked to you**. You can now approve payroll in Taskiem, if Payrolla lets you approve. Nothing is approved or paid by linking, and nobody is told.

**To undo it:** press **Unlink** beside your name.

### Unlink an account

You can unlink yourself. The owner can unlink anybody.

**On the web**

1. Open **Payroll settings** and go to **Who can approve in Payrolla**.
2. Press **Unlink** beside the name.
3. Read what it stops. Press **Unlink**, or **Keep it linked**.

**On the phone**

1. Open **Payroll settings** and tap **Unlink** beside the name.
2. Tap **Unlink** again, or **Keep it**.

**What happens next:** that person cannot approve or pay payroll in Taskiem until they link again. They keep their account in Payrolla and can still use it there. If you unlinked somebody else, Taskiem tells them, with your name.

**To undo it:** the person links again with a new code. The owner cannot do it for them.

## Every setting

There are no settings here. You are linked to one Payrolla account, or to none, and you start linked to none. Who may approve is changed in Payrolla.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| A 6-digit code, from Payrolla | The person whose Payrolla account it is, by text or email. Those who use an authenticator app read it there instead | You press **Send me a code** or **Send a new code** |
| "Your Payrolla account was unlinked", with who did it | The person who was unlinked, in the bell on the web, and on a linked WhatsApp or Telegram, or else by email | The owner unlinks them |

Nobody is told when an account is linked, or when you unlink your own.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "Link your Payrolla account first. It takes one code." | You tried to approve or pay before linking | Link your own account on **Payroll settings** |
| No code came | Payrolla sent it to another number or email, or it is late | Check where Taskiem says it went, then press **Send a new code**. If the number is wrong, change it in Payrolla |
| "That code isn't right. Check it and type it again." | A digit is wrong, or it is an old code | Type the newest code |
| "That code has expired." | You waited too long | Press **Send a new code** |
| "Too many wrong tries for that code." | It was typed wrong too often | Press **Send a new code** |
| "That code was already used." | Each code works once | Press **Send a new code** |
| "Payrolla has sent you too many codes. Try again in 10 minutes." | You asked for many codes in a short time | Wait 10 minutes, then ask once |
| "Payrolla has nowhere to send you a code yet. Ask the owner to add your phone in Payrolla." | Your Payrolla account has no phone for codes | Have your phone added in Payrolla |
| No **Link my Payrolla account** beside your name | You are linked already, your name says **No phone for codes yet**, you can neither approve nor pay in Payrolla, or your role in Taskiem may not approve | Look for **Linked to you** first. Then ask the owner |
| "You're linked to another Payrolla account. Unlink it first." | You can be linked to one account at a time | Press **Unlink** beside the other one |
| Your name is not in the list | Payrolla does not have you | Ask the owner to add you in Payrolla |
| "No one in Payrolla can approve payroll yet." | Nobody has that right there | The owner sets it in Payrolla |
| "In Payrolla you can't approve payroll. Ask the owner to make you an Approver in Payrolla." | You are linked, but Payrolla does not let you approve | Have it changed in Payrolla |
| "In Payrolla you can't send payments. Ask the owner." | You may approve there, but not pay | Have it changed in Payrolla |
| "Only the owner can unlink someone else." | You are not the owner | Ask the owner |
| "Payrolla hasn't allowed Taskiem to do this. Reconnect Payrolla and allow Approve and pay." | It was not allowed when Payrolla was connected | The owner presses **Reconnect Payrolla** on **Payroll settings** on the web, and allows everything |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Wait a minute and try again |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat.

## What it does not do

- It does not make anybody an approver. That is done in Payrolla, and their role in Taskiem must allow it too.
- It does not approve or pay anything.
- It does not take away the code for each payroll. Payrolla asks for one each time.
- It does not let the owner link somebody else. The code goes to that person.
- It does not change where your codes go. Change your phone or email in Payrolla.
- It does not link staff who are only paid. That is **Staff in Payrolla**.

## Questions people ask

**Must I link before I can see payroll?** No. Only to approve and pay.

**Which name do I choose?** Your own. If you link an account that cannot approve, you will not be able to approve.

**Text message or authenticator app?** Payrolla sends the code the way that account is set there. An authenticator app is safer, and it is set up in Payrolla.

**Does Taskiem keep the code?** No. It passes it to Payrolla once.

**My approver left. What do I do?** Take them off your team in Taskiem, press **Unlink** beside their name, and remove them in Payrolla too.

**How do I change my number in Payrolla?** That is done in Payrolla. This page does not have the steps.

## Related

- Connect Payrolla (`payroll/connect-payrolla`): needed before anybody can link.
- Approve a payroll (`payroll/approve-payroll`): what you can do once you are linked.
- How your payroll is set up (`payroll/payroll-setup`): if two people are needed for each payroll.
- Staff in Payrolla (`payroll/staff-in-payrolla`): link the people who are paid.
- Members and roles (`team/members-and-roles`): let somebody approve payroll in Taskiem.
