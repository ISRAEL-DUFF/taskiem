---
id: payroll/payroll-payments
title: Payroll payments
area: payroll
also_called: [pay salaries, salary payment, pay day, salary not received, salary failed, "Pay now", "Pay the failed ones again", "Pay them again", "Waiting for money", Payrolla wallet, "Your Payrolla wallet is short", "Partly paid", "Paid, 1 not paid", "Returned by the bank", "In Payrolla you can't send payments", who was paid]
for: [owner, staff]
who_can_see: [owner, a role of your own with "See the payroll" or "Prepare payroll" or "Approve and pay the payroll"]
who_can_change: [owner or a role of your own with "Approve and pay the payroll", who is also an Owner in Payrolla]
needs: [Payrolla connected by signing in (not with a key), a locked payroll, money in the Payrolla wallet]
on: [web, phone, chat]
sources: [web/src/pages/PayrollRun.tsx, web/src/lib/payrollrun.ts, web/src/lib/payroll.ts, mobile/lib/chat/payroll_run.dart, mobile/lib/chat/payroll_code.dart, api/payroll_payment.go, api/payroll_payment_chat.go, api/payroll_runs.go, api/payroll_runs_chat.go, api/payroll_connect.go, connectors/payrolla/payment.go, engine/payouts/payouts.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Payroll payments

## What it is

After a payroll is locked, Payrolla pays everybody on pay day. Payrolla is a separate company. The money comes from your **Payrolla wallet**, which you fill in Payrolla before pay day.

Taskiem holds none of this money and pays nobody itself. It shows who was paid, who was not and why. It also lets you ask Payrolla to pay early, or to try failed payments again, with a code that Payrolla sends you.

Your Payrolla wallet is not your Taskiem wallet. Money in one does not count in the other.

## When to use it

- You want to know if your staff have been paid.
- Somebody says their salary did not come.
- Taskiem says your Payrolla wallet is short.
- You want to pay before pay day.
- Some payments failed, and you want to send them again.

## Words you will see

- **Payment** (web): the card that says how the payment is going.
- **Pays on** and a date: Payrolla will pay that day.
- **Waiting for money: short by** and an amount: your Payrolla wallet has too little, so nobody is paid yet.
- **Paying**: Payrolla is sending the money.
- **Paid**: everybody was paid. **Paid, 1 not paid**: one person was not.
- **Pay now**: pay everybody today instead of on pay day.
- **Pay the failed ones again**: try only the failed payments once more. In chat the button is **Pay them again**.

Each person has one of these:

| Word | What it means |
| --- | --- |
| **Waiting** | Not paid yet |
| **Paid** | The payment went |
| **Not paid** | It failed. The reason is under it, such as "Account closed" |
| **Returned** | It went, and the bank sent it back |

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, and press the payroll. Look at **Payment**, then **Each person**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Payroll**, and tap the payroll. The payment is in the green panel. Below it are **Not paid** and **Everyone else**.
- **Chat:** type `payroll` for the newest payroll's card.

## Who can use it

**To see it:** an owner, and somebody with a role of the business's own that may see, prepare or approve payroll. Roles of your own come only with some plans. See Members and roles (`team/members-and-roles`).

**To pay now, or pay failed ones again,** you need all of these:

- In Taskiem, you are an owner, or your role has "Approve and pay the payroll".
- In Payrolla, you have your own account as an Owner. An Approver there cannot send payments.
- Your Payrolla account is linked to you in Taskiem. See Link your Payrolla account (`payroll/link-payrolla-account`).

An Approver sees no button, and reads "In Payrolla you can't send payments. Ask the owner."

Staff who cannot see payroll find their own pay under **My pay** (`payroll/my-pay`).

On the phone, if you have only "Approve and pay the payroll", open the app's **Settings** and tap **Payroll**, under **Your account**. Connecting to Payrolla may not be on yet for every business. Neither may WhatsApp, Telegram or Slack.

## How to

### See who was paid and who was not

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Read **Payment**, such as "Paid 46 of 48 people, 2 not paid".
3. Under **Each person**, those not paid come first, each with the reason.

**On the phone**

1. Open **Payroll** (**Chats**, **Taskiem**, type `menu`, **Pay**, **Payroll**) and tap the payroll.
2. The green panel counts **Paid**, **Waiting**, **Not paid** and **Returned by the bank**.
3. Look under **Not paid** for the names and the reasons.

**In chat**

Type `payroll`. The card says how many were not paid. When Payrolla finishes, Taskiem also sends a message with each name and reason to those who may approve payroll.

**What happens next:** nothing changes. If somebody was not paid, see Pay the failed ones again, on this page.

**To undo it:** there is nothing to undo.

### Put enough money in your Payrolla wallet

Do this before pay day. If the money is short, nobody is paid until it is in.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. If the money is not enough, it says what the wallet has, what the payroll needs and how much is short. It says so before the payroll is locked, and after.
3. Add the money in Payrolla. Taskiem cannot do it.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. Look for **Short by** and the amount. While a locked payroll waits for money, the green panel also shows what is in the wallet.
3. Add the money in Payrolla.

**In chat**

Type `payroll`. If the wallet is short, the card says so, after the payroll is locked too. Add the money in Payrolla.

**What happens next:** if a locked payroll says **Waiting for money**, Payrolla pays as soon as the money is in. You do not press anything.

If other payrolls are approved or locked and pay on or before the same day, they are counted too. It then says what they need together.

**To undo it:** money in your Payrolla wallet is taken out in Payrolla, by its own rules.

### Pay now, before pay day

This sends real money to everybody in the payroll, and it cannot be taken back. It works only for a locked payroll that is waiting for its pay day.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Payment**, press **Pay now**.
3. Read how many people and how much. Press **Send me a code**.
4. Type the 6 digits under **The code from Payrolla**, and press **Pay now**.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. In the green panel, tap **Pay now**.
3. Tap **Send me a code**, type the 6 digits, and tap **Pay now**.

**In chat**

1. On WhatsApp or Telegram, type `pay payroll now`.
2. Send the 6 digits Payrolla sent you, and nothing else. Send `stop` if you change your mind.

On the web and in the app, `pay payroll now` shows the payroll's card. Choose **Open**, and pay from the page. On Slack you get a link to the web.

**What happens next:** you read "Paying now", with the people and the amount. If the wallet is short, you read "Your Payrolla wallet is short. Add money, and Payrolla pays as soon as it's in." When it is finished, those who may approve payroll are told who was paid.

Never give the code to anybody, Taskiem's and Payrolla's staff included.

**To undo it:** it cannot be undone. For a wrong payment, ask Payrolla.

### Pay the failed ones again

Correct the reason first. If an account is closed or wrong, give the person a new one on **Team**, and have it approved. See Account changes (`payroll/account-changes`). Payments go to the account the person has now.

**On the web**

1. In the menu, under Money, choose **Payroll**, and press the payroll.
2. Under **Payment**, press **Pay the failed ones again**.
3. Press **Send me a code**. The box shows how many payments failed and how much they come to. Only those are sent.
4. Type the 6 digits, and press **Pay the failed ones again**.

**On the phone**

1. Open **Payroll** and tap the payroll.
2. In the green panel, tap **Pay the failed ones again**. The sheet shows how many people and how much are sent again.
3. Tap **Send me a code**, type the 6 digits, and tap **Pay the failed ones again**.

**In chat**

On the web and in the app, press **Pay the failed ones again** on the payroll's card. The box for the code opens.

On WhatsApp or Telegram, press **Pay them again** under the message, or type `pay the failed salaries again`. Then send the 6 digits. On Slack you get a link to the web.

**What happens next:** you read "Sent again. Payrolla pays each of them into their current account." People who were paid already are not paid twice. Those who may approve payroll are told the result.

**To undo it:** it cannot be undone.

### When the bank returned a payment

A **Returned** payment went out, and the person's bank sent it back. **Pay the failed ones again** does not send it, and nothing in Taskiem's payroll can.

**On the web**

1. Open the payroll, and see who has **Returned** under **Each person**.
2. Ask the person to check their account. If it is wrong, change it on **Team**, so that next month's pay goes through.
3. Ask Payrolla where the money is now, and how to pay the person.

**Payment** says the same: "The bank sent 1 payment back, and Taskiem can't send it again."

**On the phone**

Open the payroll. A note says that the bank sent a payment back. Look under **Not paid** for **Returned**. Then do the same.

**In chat**

The message names the person, with "Sent back by the bank", and says what to do. There is no button for it.

**What happens next:** the payroll keeps saying **Partly paid**.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings here. The pay day is set in Payrolla. See How your payroll is set up (`payroll/payroll-setup`).

## Messages it sends

Taskiem sends these to the Taskiem chat, and to one chat app the person linked: WhatsApp, or else Telegram, or else Slack. They go to everybody who may approve payroll, and to whoever prepared that payroll.

| Message | When |
| --- | --- |
| Such as "December 2026 payroll pays on 31 Dec, in 3 days. Your Payrolla wallet has ₦100,000; it needs ₦307,050: short by ₦207,050. Add money before then." | In the morning, from 7am, 3 days before pay day, if the money is short |
| The same, with "pays tomorrow" and "Add money today." | The morning before pay day, if the money is still short |
| Such as "December 2026 payroll is waiting for money: short by ₦207,050." | Payrolla tried to pay and the money was not there. Once for a payroll |
| Such as "December 2026 payroll pays on 31 Dec, but it is still waiting for approval. Nobody is paid until it is approved and locked." | In the morning, 3 days before pay day and again 1 day before, if nobody approved it |
| Such as "December 2026 payroll pays on 31 Dec. It is approved, but not locked. Nobody is paid until it is locked." | On the same two mornings, if it is approved but not locked |
| "December 2026 payroll is paid: all 3 people." | Everybody was paid |
| Such as "December 2026 payroll: paid 2 of 3 people. 1 not paid: Musa Ali (account closed)." | Payrolla finished, and somebody was not paid. If nobody at all was paid, it comes on pay day or a morning after it |

The morning messages come only when Payrolla is connected by signing in. Those about money are for a payroll that is approved or locked, and count every such payroll that pays on or before that day, together.

The person who was not paid is not told by these messages. Tell them yourself. These messages have no switch of their own.

## If something goes wrong

| You see | Why | What to do |
| --- | --- | --- |
| "Waiting for money: short by ₦207,050" | Your Payrolla wallet has too little | Add at least that much in Payrolla. It pays by itself then |
| "Paid, 1 not paid" | One payment failed or was returned | Look at the reason under the person's name |
| **Not paid**, "Account closed" | The bank refused the account | Give the person a new account, have it approved, then **Pay the failed ones again** |
| **Returned** | The bank sent the money back | Ask Payrolla. It cannot be sent again from Taskiem |
| A person says no money came, but it says **Paid** | Payrolla says the payment went | Ask them to check with their bank, and the account on **Team**. Then ask Payrolla |
| It is pay day and nobody is paid | The payroll may not be locked, or the money is short. Taskiem warned of both 3 days and 1 day before | Read its step. **Approved** must still be locked. See Approve a payroll (`payroll/approve-payroll`) |
| "In Payrolla you can't send payments. Ask the owner." | You are not an Owner in Payrolla | Ask somebody who is |
| No **Pay now** button | The payroll is not locked, or is being paid already, or you may not send payments | Read the step at the top |
| "There is no locked payroll waiting for its pay day." (chat) | No payroll can be paid early now | Type `payroll` to see where it is |
| "Payrolla is already paying this payroll." | Somebody pressed it, or pay day came | Wait and look again |
| "There are no failed payments to send again." | Everybody was paid, or the rest were returned by the bank | Open the payroll and read each name |
| "Payrolla has sent you too many codes. Try again in 10 minutes." | You asked for many codes | Wait 10 minutes |
| "That code isn't right. Check it and type it again." or "That code has expired. Send a new code." | The code is wrong or old | Type the newest code, or press **Send a new code** |
| "Link your Payrolla account first. It takes one code." | Taskiem does not know who you are in Payrolla | See Link your Payrolla account (`payroll/link-payrolla-account`) |
| "Taskiem has paused payments out for everyone for now. Nothing was sent. Try again once they are back on." | Payments are paused | Try again later |
| "Taskiem has paused payments out of this account. Nothing was sent. Write to Taskiem's support to know why." | Payments are paused for your business | Talk to a person at Taskiem |
| "Payrolla did not answer just now; try again in a minute." | Payrolla is not answering | Open the payroll and read **Payment** before you try again |

If none of these help, press **Help** in Settings or on You, or type `talk to a person` in the Taskiem chat. Never give them a code.

## What it does not do

- It does not put money in your Payrolla wallet, or move it from your Taskiem wallet.
- It does not pay one person early. **Pay now** pays everybody in the payroll.
- It does not stop a locked payroll. Ask Payrolla.
- It does not send a returned payment again.
- It does not change the pay day.
- It does not pay your tax and pension. See Tax and pension (`payroll/tax-and-pension`).

## Questions people ask

**When will my staff get their salary?** On the pay day, if the payroll is locked and the money is in your Payrolla wallet. How fast it reaches them depends on Payrolla and the banks.

**I have money in my Taskiem wallet. Why does it say short?** Salaries are paid from your Payrolla wallet. Add the money there.

**Will people be paid twice if I press Pay the failed ones again?** No. Only the failed payments go.

**Must I press something after I add the money?** No. If the payroll is locked and waiting for money, Payrolla pays by itself.

**Musa's account was closed. What do I do?** Add his new account on **Team**, have it approved, then press **Pay the failed ones again**.

**Can I stop it after I pressed Pay now?** No.

**I am staff and my salary did not come. What can I do?** Check your account under **My pay**, and ask your employer.

## Related

- Approve a payroll (`payroll/approve-payroll`): approve and lock, so that it can be paid.
- Account changes (`payroll/account-changes`): approve a new salary account.
- Payroll team (`payroll/payroll-team`): give somebody a new account.
- Payslips (`payroll/payslips`): each person's proof of pay.
- My pay (`payroll/my-pay`): what the person paid can see.
- Pay someone (`paying/pay-someone`): pay a person from your Taskiem wallet, outside the payroll.
