---
id: money/fees
title: Fees
area: money
also_called: [charges, transaction charges, payment company charges, Paystack fee, agreed rate, bank charges, POS charges, overcharged, they charged me too much, fee cap, commission taken]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone]
sources: [web/src/pages/Money.tsx, web/src/lib/money.ts, mobile/lib/chat/money_page.dart, api/money.go, api/invoices.go, api/chat_leaks.go, engine/leaks/leaks.go, engine/access/access.go]
verified: 128473e87
---

# Fees

## What it is

A payment company takes a fee from each payment, such as 1.5% and ₦100. Here you write down the fee you agreed with each company. Taskiem then compares it with the fee that was really taken. When more was taken, it shows the difference under Leaks, so you can ask for it back.

Writing a fee here does not change what anyone charges you.

## When to use it

- You agreed a rate with a payment company and want to know that it keeps to it.
- Your charges look higher than before.
- Your agreement changed and the new rate must be written down.

## Words you will see

- **Connection**: the account money comes in through. Taskiem writes it as the company and a name, such as `paystack/main`. Your Taskiem wallet is `iswallet/taskiem`.
- **Percent of the amount**: the part of each payment the company takes, such as 1.5.
- **Flat fee**: the same amount on every payment, such as ₦100, on top of the percent.
- **Cap**: the most one payment's fee can be, such as ₦2,000.
- **Leak**: money your business is losing or has not got. Here, a fee above the one you agreed.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Fees** at the top.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Go down to **Go to** and tap **Fees**.
- **Chat:** you cannot see or change fees in chat.

## Who can use it

**To see the fees:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer.

**To add or change a fee:** an owner, an admin, a shift manager and an operator. Others read "Someone who manages invoices can add and change fees." They see no form on the web and no plus sign on the phone.

## How to

### Add the fee you agreed

Have your agreement with the company beside you. Fees are often written as "1.5% plus ₦100, capped at ₦2,000".

**On the web**

1. In the menu, under Money, choose **Money**, then **Fees**.
2. Under **Add a fee**, click **Connection** and choose the account from the list that opens, such as `paystack/main`. Use the name exactly as the list has it.
3. Type the **Percent of the amount**, the **Flat fee (₦)**, or both.
4. If there is a most, type it in **Cap (₦, optional)**.
5. Press **Save fee**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Fees**.
2. Tap the plus sign.
3. Type the **Connection**, or tap one under **Used before**. The name must be exactly the same as in your money.
4. Type the **Percent of the amount**, the **Flat fee**, or both, and the **Cap (optional)** if there is one.
5. Tap **Save fee**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** Taskiem says, for example, "Fee for paystack/main saved: 1.5% + ₦100, at most ₦2,000." About every 15 minutes it compares the fees that were taken, also on payments from before you saved. Each fee that is too high goes under **Leaks**, with the difference.

For example, a customer paid ₦60,000 and ₦900 was taken. You agreed 1%, which is ₦600. The leak is ₦300.

Nobody outside your business is told.

**To undo it:** remove the fee, as in "Remove a fee" on this page.

### Change a fee

**On the web**

1. On **Fees**, press **Change** beside the connection.
2. Correct the percent, the flat fee or the cap. The connection itself cannot be changed.
3. Press **Save fee**. **Cancel** leaves it as it was.

**On the phone**

1. On **Fees**, tap the fee.
2. Correct it, and tap **Save fee**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the new rate is used for every payment, old ones too. Taskiem does not keep the old rate for old payments. If the rate went up, older fees are compared with the higher rate. If it went down, older payments can show as leaks though they were right then. Close those under Leaks.

**To undo it:** change it back.

### Remove a fee

**On the web**

1. On **Fees**, press **Remove** beside the connection.
2. Read the question and press **Remove**.

**On the phone**

1. On **Fees**, tap the fee.
2. Tap **Remove this fee**, then **Remove**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** the page says "Fee for paystack/main removed." Fees on that connection are no longer checked. Its open leaks about fees close by themselves within about 15 minutes.

**To undo it:** add the fee again.

### Ask for the difference back

**On the web**

1. In the menu, under Money, choose **Money**, then **Leaks**.
2. Find the fee. It says what was taken, on which payment, and what the agreed rate makes.
3. Write to the payment company yourself, with the payment's reference.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Leaks**, and open the fee.
2. Write to the payment company yourself, with the payment's reference.

**In chat**

A new leak comes as a card in your chat with Taskiem. Writing to the company is for you to do.

**What happens next:** the leak stays until you close it. How to do that is on Leaks (`money/leaks`).

**To undo it:** a leak you closed can be opened again for 24 hours. See Leaks.

## Every setting

### Connection

- **What it does:** says which account the fee is for.
- **Choices:** the name of an account money comes in through, at most 200 letters.
- **Starts as:** empty.
- **When you change it:** you cannot change it on a fee you saved. Add another fee. If you add one for a connection that has a fee, the new one takes its place.
- **Who can change it:** an owner, an admin, a shift manager or an operator.
- **Where:** **Add a fee**, on the web and the phone.

### Percent of the amount

- **What it does:** the part of the payment the company may take.
- **Choices:** a number from 0 to 100, such as 1.5.
- **Starts as:** empty, which counts as 0.
- **When you change it:** all payments through that connection are compared with the new percent.
- **Who can change it:** an owner, an admin, a shift manager or an operator.
- **Where:** **Add a fee** or **Change** on the web. The plus sign, or tap the fee, on the phone.

### Flat fee

- **What it does:** an amount added to the percent, on every payment.
- **Choices:** naira, zero or more.
- **Starts as:** empty, which counts as ₦0.
- **When you change it:** all payments through that connection are compared with the new amount.
- **Who can change it:** an owner, an admin, a shift manager or an operator.
- **Where:** **Add a fee** or **Change** on the web. The plus sign, or tap the fee, on the phone.

### Cap

- **What it does:** the most one payment's fee can be, however big the payment is.
- **Choices:** naira, zero or more, or empty.
- **Starts as:** empty, which means no most.
- **When you change it:** all payments through that connection are compared with the new cap.
- **Who can change it:** an owner, an admin, a shift manager or an operator.
- **Where:** **Add a fee** or **Change** on the web. The plus sign, or tap the fee, on the phone.

## Messages it sends

- **To your staff:** a new leak comes as a card in the Taskiem chat of everyone who can see the business's money, cashiers too. At most three cards come at once, and one more for the rest.
- **To the payment company and to customers:** nothing.

## If something goes wrong

### It was not saved

| What it says | What to do |
| --- | --- |
| "Name the connection, such as paystack/main." | Choose the account from the list. |
| "Give the percent, the flat fee, or both." | Type at least one of them. |
| "The percent is a number from 0 to 100, such as 1.5." | Type only the number. |
| "The flat fee is a number of naira, such as 100." | Type only the amount. |
| "The cap is a number of naira, such as 2000." | Type the amount, or leave it empty. |

### I saved a fee but no leak shows

- Wait 15 minutes.
- Maybe nothing was charged above the rate. That is good.
- The connection's name is not exactly the same as in your money. When you type a name no money has come through, the form says "Check the spelling: a fee for a name Taskiem does not know checks nothing.", but you can still save it. Look at the names in the list when you click **Connection**.
- The company does not tell Taskiem its fee. Then there is nothing to compare. Open a payment under **Transactions**: its **Fee** shows if one is known.

### Every payment became a leak

The rate you wrote is lower than what you agreed. Check for a missing flat fee, or 1.5 typed as 0.15. Correct it with **Change**.

## What it does not do

- It does not change what a payment company charges.
- It does not know your agreement, and does not fill in a rate for you.
- It does not get the money back.
- It does not keep an old rate for old payments.
- It is not about delivery fees, school fees, or what Taskiem charges you.

## Questions people ask

**How much does Paystack charge?** Taskiem does not say. Look at your agreement or the company's website, then write it here.

**Where do I see how much I paid in fees this month?** On **Money**, in the overview. It shows the fees taken in the period.

**What is the fee on my Taskiem wallet?** Open a payment into it under **Transactions**. Its **Fee** shows what was kept.

**Will the customer see this?** No.

**I have two Paystack accounts with two rates. What do I do?** Each is its own connection. Add a fee for each one.

**Can I do this for POS terminals?** Yes, when the terminal's company tells Taskiem its fee. OPay does. Moniepoint terminals do not.

## Related

- Leaks (`money/leaks`): what to do with a fee that was too high.
- Paid to your bank (`money/paid-to-your-bank`): the charges taken from each payout.
- Money (`money/money`): the fees taken in a period.
- Transactions (`money/transactions`): the fee on one payment.
- Plans and limits (`settings/plans-and-limits`): what Taskiem itself costs.
