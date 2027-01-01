---
id: paying/what-staff-may-pay
title: What staff may pay
area: paying
also_called: [payment limit, spending limit, limit for cashier, let my staff pay, staff payment, owner's OK, waiting for an OK, approve a payment, refuse a payment, daily limit for staff, what others may pay, where we pay them, link staff account, staff bank account, unlink account]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: [a Taskiem wallet that is open, or another payments account you connected, a role of your own that may pay people]
on: [web, phone]
sources: [engine/alerts/payments.go, api/payments.go, api/payments_pin.go, api/staff_pay.go, api/staff_profile.go, api/roles.go, api/auth.go, api/keys.go, api/server.go, engine/access/access.go, engine/billing/plans.go, engine/lang/messages/en.json, web/src/stepup.tsx, web/src/pages/Payments.tsx, web/src/pages/PaySheet.tsx, web/src/pages/Members.tsx, web/src/pages/Staff.tsx, web/src/pages/StaffPerson.tsx, web/src/pages/Approvals.tsx, web/src/pages/ChatApprovalCard.tsx, web/src/lib/payments.ts, web/src/lib/team.ts, mobile/lib/chat/payments_page.dart, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/team_pages.dart, mobile/lib/chat/approve.dart, mobile/lib/chat/approval_card.dart]
verified: bdc756d52
---

# What staff may pay

## What it is

At first, only an owner can pay people from the business's wallet. You can let a staff member pay too, up to a limit you choose. A payment over the limit waits until you, an owner, approve it.

This page also shows how to link a staff member to their own bank account, so that paying them takes fewer steps.

## When to use it

- You want your manager to pay riders without calling you each time.
- You want to stop big payments from going out before you see them.
- A payment says **Waiting for the owner's OK**, and you want to approve it or say no.
- You are staff, and your payment did not go at once.
- You want to pay a worker back for something, straight to their own account.

## Words you will see

- **What staff may pay** (web) or **What others may pay** (phone): the list of roles, with the limit of each one.
- **One payment, at most**: the biggest single payment that goes without your OK.
- **A day's total, at most**: how much one person may pay in a day without your OK.
- **The owner's OK**: an owner approves the payment with their passkey.
- **Approvals**: the page where things wait for a yes or a no.
- **Where we pay them**: the bank account linked to a staff member.
- **Role**: what a person is in the business, such as Cashier. You can make your own roles.

## Where to find it

- **Web, the limits:** in the menu, under Money, choose **Pay people** and find **What staff may pay**. It is beside the list while no payment is open, or at the bottom of the page on a smaller screen.
- **Phone, the limits:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**. Go down to **What others may pay**.
- **Web, a staff member's account:** in the menu, under Team, choose **Staff**, and press the person's name. Look for **Where we pay them**.
- **Phone, a staff member's account:** tap the **Today** tab, then **Your team**, then **Staff**, and tap the person. Look for **Where we pay them**.
- **Chat:** limits and linked accounts cannot be changed by typing. Type `approvals` to see payments that wait for you.

## Who can use it

**An owner** sets the limits, approves or refuses waiting payments, and links staff accounts. An owner has no limit, and an owner's payment never waits for another owner.

**An admin** can open a staff member's page and see the linked account, but not change it. An admin cannot pay people and cannot set limits.

**A staff member** can pay only with a role you made that may pay people. The ready-made roles, such as Admin, Shift manager and Cashier, cannot pay. A staff member who may pay does not see the list of limits, and cannot change them.

Making your own roles may need a plan that has it. The Taskiem wallet may not be on yet for every business.

## How to

### Let a staff member pay people

Do this once. The role can only be made on the web. Anybody who has it can send your business's money, up to the limit you set.

**On the web**

1. In the menu, under Team, choose **Members & keys**.
2. Beside **Roles**, press **New role**.
3. Under **Name**, type a short name in small letters, such as `payer`.
4. Under **Permissions**, tick "Pay people from the business's payments account" (**money.pay**). Press **Save**.
5. Press **Invite someone**. Under **Email**, type the email that shows under their name on this page.
6. Under **Roles**, tick your new role. Untick **viewer** if they do not need it. Press **Send the invitation**. No email goes, because they are in already. They keep the roles they had.
7. Set the role's limit. Until you do, every payment waits for you.

**On the phone**

You cannot make a role or give it to somebody who is already on your team. Use the web. When you add a new staff member, you can choose a role you made.

**In chat**

You cannot do this by typing.

**What happens next:** the person now sees **Pay people** in their menu and can use **Send** on the phone. They can pay the business's saved accounts, or a rider from the rider's page if they can open it. They cannot pay a new account number. They need a passkey of their own, or a PIN for smaller payments. Taskiem never needs them to tell anybody a PIN, password or code.

**To undo it:** on **Members & keys**, press the **×** on that role beside their name.

### Set or change a role's limit

**On the web**

1. In the menu, under Money, choose **Pay people**. Find **What staff may pay** beside the list, or at the bottom of the page on a smaller screen. If a payment is open beside the list, close it first.
2. Press **Change** beside the role.
3. Type **One payment, at most**, such as 30,000 or 30k.
4. Type **A day's total, at most**, such as 50,000. It cannot be less than one payment.
5. Press **Save the limit**.

**On the phone**

1. Open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**.
2. Under **What others may pay**, tap the role.
3. Type both amounts and tap **Save**.

The phone lists only the roles that may pay people. A limit does not let a role pay. Only the role's permission does.

**In chat**

You cannot do this by typing.

**What happens next:** the list shows the new limit, such as "Up to ₦30,000 a payment, ₦50,000 a day". It counts from the next payment somebody confirms. Payments already waiting still wait for you. Staff are not told.

**To undo it:** change it again. With ₦0 in both, every payment waits for you.

### Approve or refuse a staff member's payment

When you approve, the money goes, and it cannot be called back in Taskiem. Check the name, the account and the amount first.

**On the web**

1. In the menu, choose **Approvals**. The payment says **Confirm the payment**, and who asked.
2. Read **The bank says**, the amount, **What for** and **Why it needs an OK**: it is over their limit, your business never paid that account before, or the saved account changed since it was last paid.
3. Press **Approve** or **Reject**.
4. Write a comment if you like, then press **Confirm with your passkey**.

You can also press **Approve** or **Decline** on the card in your chat with Taskiem.

**On the phone**

1. Tap the **Today** tab and look under **Needs you**, or open the **Chats** tab, then **Taskiem**.
2. Tap **Approve** or **Decline** on the payment.
3. Read it, write a comment if you like, and confirm with your passkey.

**In chat**

Type `approvals`. It lists what waits, with buttons. This one needs your passkey, so on WhatsApp, Telegram or Slack you finish it in the app or on the web.

**What happens next:** if you approve, the money goes to the bank. If you refuse, the payment says **Refused** and nothing is paid. The staff member is told in the bell, and sees it on the payment and on its line in their own chat with Taskiem. If you wrote a comment when you refused, they see it, so say why there.

If no owner answers in 48 hours, the payment is refused by itself.

**To undo it:** you cannot undo an approval. After a refusal, the staff member can pay again from the start.

### Link a staff member to their bank account

This is for payments outside payroll, such as an advance or expenses paid back. It is not the account their salary is paid to. Save their account in Saved things first. You need a passkey, or on the web an authenticator app.

**On the web**

1. In the menu, under Team, choose **Staff** and press the person's name.
2. Under **Where we pay them**, press **Link an account**.
3. Choose their account and press **Link this account**.
4. Press **Confirm with your passkey**, or type the code from your authenticator app and press **Confirm**.

**On the phone**

1. Tap the **Today** tab, then **Your team**, then **Staff**, and tap the person.
2. Under **Where we pay them**, tap **Link**.
3. Choose their account, tap **Link it**, and confirm with your passkey.

**In chat**

You cannot do this by typing.

**What happens next:** the account shows on their page, with only its last 4 digits. **Pay** now shows at the top of their page. The staff member is not told that you linked it.

**To undo it:** unlink it.

### Change or unlink a staff member's account

**On the web**

1. In the menu, under Team, choose **Staff** and press the person's name.
2. Under **Where we pay them**, press **Change** and choose another account, or press **Unlink** and say yes.
3. Confirm with your passkey, or a code from your authenticator app.

**On the phone**

1. Tap the **Today** tab, then **Your team**, then **Staff**, and tap the person.
2. Under **Where we pay them**, tap **Change** and choose another account, then **Change it**. Or tap **Unlink**, then **Unlink** again.
3. Confirm with your passkey.

**In chat**

You cannot do this by typing.

**What happens next:** after a change, the next payment from their page goes to the new account. After you unlink, there is no **Pay** on their page. The saved account itself stays saved.

**To undo it:** link the first account again.

### If you are staff: see why your payment waits

**On the web**

1. In the menu, under Money, choose **Pay people**.
2. Under **Show**, choose **Waiting for an OK**, and open your payment.
3. Read the sentence under the amount. It says why it waits.

**On the phone**

1. Open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**.
2. Tap **Waiting for an OK**, then your payment.
3. Read **Why it waits**.

**In chat**

Look for the payment's line in your own chat with Taskiem. It says **Waiting for the owner's OK**.

**Check and pay** says before you confirm that it will wait for an owner's OK, and why.

**What happens next:** an owner approves or refuses it. Do not pay the person again while it waits. Your bell tells you how it ended, with the owner's reason if they wrote one.

**To undo it:** you cannot cancel a payment that is waiting. Ask an owner to refuse it.

## Every setting

### One payment, at most

- **What it does:** the biggest single payment a person with this role may make without an owner's OK.
- **Choices:** any amount from ₦0. ₦0 means every payment waits.
- **Starts as:** ₦0, for every role.
- **When you change it:** it counts from the next payment somebody confirms. A payment of exactly this amount goes.
- **Who can change it:** an owner.
- **Where:** web, **Pay people**, **What staff may pay**, **Change**. Phone, **Payments**, **What others may pay**.

### A day's total, at most

- **What it does:** how much a person with this role may pay in one day, all together, without an owner's OK. Each person has their own total: two people with the role can each pay up to it. The day ends at midnight, Lagos time.
- **Choices:** any amount that is not less than **One payment, at most**.
- **Starts as:** ₦0, for every role.
- **When you change it:** it counts from the next payment somebody confirms. What they paid earlier today still counts, and so does a payment that waits for you. A failed or refused one does not.
- **Who can change it:** an owner.
- **Where:** web, **Pay people**, **What staff may pay**, **Change**. Phone, **Payments**, **What others may pay**.

A person with two roles gets the larger limit of the two.

### Where we pay them

- **What it does:** says which saved bank account **Pay** on a staff member's page pays.
- **Choices:** one of the business's saved bank accounts, or none.
- **Starts as:** none.
- **When you change it:** the next payment from their page goes to the new account.
- **Who can change it:** an owner, with a passkey. On the web, a code from an authenticator app also works.
- **Where:** the staff member's page, on the web and on the phone.

## Messages it sends

- **To the owners, when a payment waits:** a notice such as "Approval waiting: pay Bayo Rice Mills ₦45,000", which says who asked, and a card in their chat with Taskiem.
- **To the staff member who paid:** a notice in the bell when the payment ends, such as "Refused, not paid: Bayo Rice Mills ₦45,000", with who refused it and why. The line in their own chat with Taskiem changes to **Received** or **Refused: nothing was paid**. If they started the payment by typing on WhatsApp, Telegram or Slack, a message there says how it ended.
- **To the person being paid:** nothing while it waits, and nothing if it is refused.
- **When you change a limit, or link, change or unlink an account:** nobody gets a message.

Messages on WhatsApp, Telegram and Slack, and phone notifications, may not be on yet for every business.

## If something goes wrong

### My staff member can't see Pay people

- Their role may not pay people. Make a role with **money.pay** ticked and give it to them, on the web.
- Look at their name on **Members & keys**. The role you made must show beside it.

### I can't see What staff may pay

Only an owner sees it. On the web, if a payment is open beside the list, close it: **What staff may pay** then stands in its place. If you are an owner and the web says "Only owners may pay. To let a role pay, open Members, press New role, or Edit beside one of your own, and tick "Pay people".", no role may pay yet.

### Every payment by my staff waits for me

- The role's limit is still ₦0, or the day's total is used up.
- It is the first time your business pays that account. A staff member's first payment to an account always waits. After it is paid once, their next one goes within the limit.
- The saved account changed since it was last paid. That always waits too.

### It was refused

| What it says | What to do |
| --- | --- |
| "Staff pay the business's saved accounts: ask an owner to save this one first." | You are staff. An owner must save the account, then you pay it by its name. |
| "Staff pay the business's saved accounts: an owner confirms this one." | It is for a new account number. An owner must confirm it. |
| "This one needs the owner's OK: confirm it with your passkey." | A PIN or a fingerprint cannot send a payment that needs an OK. Use your passkey. |
| "It waits for the owner's OK in Approvals: it is over the payer's limit." | Wait for an owner. |
| "The owner refused it. Nothing was paid." | The owner's reason shows with it, if they wrote one. If not, ask them. |
| "Only a payment not sent yet is cancelled; one waiting for the owner's OK is refused in Approvals." | Ask an owner to refuse it. |
| "Type both amounts; ₦0 means every payment needs the owner's OK." | Fill both boxes. |
| "Type amounts in naira, like 50,000 or 50k." or "Type an amount, like 50,000 or 50k." | Type a number only. |
| "One payment can't be more than a day's total." or "Give a day's total too." | Raise the day's total. |
| "Only an owner sets what others may pay." | Ask an owner. |
| "you cannot make a role that can do what you may not:" and paying people | Only an owner can make a role that pays. |
| "Only an owner says where a staff member is paid." | Ask an owner to link the account. |
| "No bank accounts saved yet." or "The business has no saved bank accounts yet: save theirs under Saved first." | Save the person's account in Saved things, then link it. |
| "There is no such saved account in the business." | Somebody removed it. Choose another. |
| "That saved thing is not a bank account." | Choose a bank account. |
| "add a passkey or an authenticator app under Account first" | Add one, then link the account. |
| "No account is linked to this staff member" | An owner links one on their page. |
| "They are not staff of this business any more." | They were removed. Pay the saved account itself if you still owe them. |

### The payment I approved is for the wrong person

If it is approved, Taskiem cannot call it back. Ask the person to return the money. If it still waits, press **Reject**.

## What it does not do

- It does not let staff pay a new account number, whatever the limit.
- It does not put a limit on owners.
- It does not set a limit for one person. The limit is for the role. To give one person a different limit, make a role only for them.
- It does not have a weekly or monthly limit.
- It does not set where salaries are paid. That is in Payroll.
- You cannot make a role on the phone, or change a limit by typing in chat.

## Questions people ask

**Can my cashier pay people?** Not with the Cashier role alone. Make a role that may pay people, and add it to the cashier.

**My manager's limit is ₦30,000 a payment. What if she sends ₦35,000?** It waits. You approve it or refuse it, and nothing is paid before that.

**Two of my staff have the same role, with ₦50,000 a day. Is that ₦50,000 for both together?** No. Each of them can pay up to ₦50,000 a day.

**How long does a payment wait for me?** 48 hours. Then it is refused by itself.

**There are two owners. Must both approve?** No. One owner is enough.

**Can I approve with my PIN?** No. Approving a payment needs your passkey.

**Can the staff member see the linked account?** Not on their own page, unless they are an owner or an admin. Someone who may pay sees the name and the last 4 digits when they pay staff.

**What if the person removes or changes their bank?** Save the new account, then press **Change** under **Where we pay them**.

## Related

- Pay someone (`paying/pay-someone`): making a payment and confirming it.
- Pay several people (`paying/pay-several-people`): how the limit works on a list.
- Members and their roles (`team/members-and-roles`): making roles and giving them.
- What each role may do (`team/what-each-role-may-do`): the ready-made roles.
- A staff member's page (`team/a-staff-members-page`): what else is on it.
- Approvals (`building/approvals`): everything that waits for a yes or a no.
- Saved things (`paying/saved-things`): saving an account before you link it.
- Passkeys and codes (`settings/passkeys-and-codes`): adding a passkey.
