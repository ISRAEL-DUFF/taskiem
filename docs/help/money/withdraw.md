---
id: money/withdraw
title: Withdraw to your bank
area: money
also_called: [withdrawal, cash out, take money out of my wallet, move money to my bank, transfer to my bank, automatic transfers, auto withdraw, send money to your bank automatically, withdrawal account, settlement account, sweep, two owners approve, who approves withdrawals]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner]
needs: [a Taskiem wallet that is open]
on: [web, phone]
sources: [engine/matching/recognise.go, web/src/pages/ReceiveMoney.tsx, web/src/pages/Approvals.tsx, web/src/pages/ChatAlerts.tsx, web/src/stepup.tsx, web/src/lib/receiveMoney.ts, web/src/pages/Account.tsx, mobile/lib/chat/withdraw.dart, mobile/lib/chat/wallet_page.dart, api/receive_money.go, api/receive_money_sweep.go, api/receive_money_sweep.json, api/receive_money_test.go, api/approvals.go, api/whatsapp_approvals.go, engine/runtime/approvals.go, engine/moneyreport/moneyreport.go, engine/access/access.go, templates/library/withdraw-to-bank.json, connectors/notify/manifest.yaml]
verified: 8ed460f64
---

# Withdraw to your bank

## What it is

Withdrawing moves money from your business's Taskiem wallet to your business's own bank account. An owner saves the bank account once. After that a withdrawal takes three steps: somebody asks for an amount, that person confirms it is them, and an owner approves it. Only then does the money go.

You can also let Taskiem send the money by itself, every week or whenever the wallet holds more than an amount. Nobody approves those.

## When to use it

- You want the money customers paid into your wallet to be in your own bank.
- You want your money sent to your bank by itself.
- Your bank account has changed.
- You want two owners to agree before a big withdrawal.
- A withdrawal is waiting for your OK.

## Words you will see

- **Your bank** and **Your account number** (web) or **Withdrawal account** (phone): the bank account all withdrawals go to. There is one.
- **Two owners approve from** (web) or **Two owners approve withdrawals over** (phone): from this amount, two owners must agree.
- **Approvals**: the web page where requests wait for a yes or a no.
- **Send money to your bank automatically** (web) or **Automatic transfers** (phone): sending the money without anyone asking.
- **Keep in my wallet**: money the automatic transfer leaves behind.
- **The bank's fee**: what the bank takes for a transfer. It comes out of the wallet, on top of the amount.

## Where to find it

- **Web:** in the menu, under Settings, choose **Payments**. Or, under Money, choose **Money**, then **Wallet**, then **Withdraw**.
- **Phone:** tap the **Wallet** tab, then **Withdraw**. The settings are lower down, under **Your wallet**: **Withdrawal account** and **Automatic transfers**.
- **Chat:** you cannot withdraw in chat. An owner can approve a withdrawal there.

## Who can use it

**To choose the bank account, the amount for two owners and automatic transfers:** only an owner. Others see "An owner chooses the bank account withdrawals go to."

**To ask for a withdrawal:** an owner, an admin or an operator, and anyone in a role you made that allows it. A shift manager, a cashier, an auditor and a viewer cannot. On the web they see the bank account but no **Amount to withdraw**. On the phone **Withdraw** is grey.

**To approve:** only an owner. If the business has one owner, that owner approves their own withdrawals. If there is more than one, the person who asked cannot approve it: another owner does. There is one exception. When a withdrawal needs two owners and the business has only two, the one who asked may be one of the two.

The Taskiem wallet may not be on yet for every business. Taking money out of your own personal wallet is on the **You** side (`you/withdraw`).

## How to

### Choose the bank account withdrawals go to

Check the number with care. Every withdrawal and every automatic transfer goes there, and Taskiem cannot bring money back from a wrong account. Taskiem asks you to confirm it is you before it saves.

**On the web**

1. In the menu, under Settings, choose **Payments**. Under **Withdraw to your bank**, press **Change** if an account is saved already.
2. Choose **Your bank**, and type **Your account number**, 10 digits. Or press **Saved** to use an account you saved before.
3. Leave **Two owners approve from** empty, unless you want two owners to agree on big amounts.
4. Press **Save**.
5. Confirm it is you: use your passkey, or type the code from your authenticator app. On the web you cannot use your PIN here.
6. Read the name that now shows. It is the name your bank has for that account. If it is not yours, press **Change** and put it right.

**On the phone**

1. Tap the **Wallet** tab, then **Withdrawal account**.
2. Choose the **Bank** and type the **Account number**.
3. Leave **Two owners approve withdrawals over** empty, unless you want two owners to agree on big amounts.
4. Tap **Save**, then type your PIN or use your passkey.
5. The name the bank has for the account shows. Check it, then tap **Done**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** withdrawals asked for from now on go to this account, and automatic transfers too if they are on. Taskiem tells all the owners which account it is now. If your business has turned on the rule that a second person agrees to such changes, the old account stays in use until that person approves.

**To undo it:** save the old account again.

### Withdraw money

**On the web**

1. In the menu, under Settings, choose **Payments**.
2. Under **Withdraw to your bank**, type the **Amount to withdraw (₦)**. Leave a little in the wallet for the bank's fee.
3. Press **Withdraw**.
4. Confirm it is you. Press **Confirm with your passkey**, or type the **Code from your authenticator app** and press **Confirm**. On the web you cannot use your PIN here. If you have neither, press **Go to Account** and add one.

**On the phone**

1. Tap the **Wallet** tab, then **Withdraw**.
2. Type **How much?** You can tap **All of it**, but then nothing is left for the bank's fee and the withdrawal can fail. Take off a little.
3. Check the account under **To your bank**, and tap **Continue**.
4. Read the page, and tap **Withdraw** with the amount on it.
5. Type your PIN, or use your passkey.

**In chat**

You cannot withdraw in chat. Use the web or the phone.

**What happens next:** nothing is paid yet. The web says "Asked. Nothing is paid until it is approved: see Approvals, or follow the withdrawal." The phone says "Waiting for an owner's OK". The owners who can approve are asked. When an owner approves, the money goes, usually in minutes. It shows under **Transactions** as **Paid out**, and the owners are told how it went.

It counts in **Money out**. It is not a cost, so your profit does not change.

**To undo it:** before it is approved, an owner who may approve it presses **Reject**. Or an owner, an admin or an operator opens it on the web with **follow the withdrawal**, or in **Activity**, presses **Cancel run**, then **Cancel without reversing**. The phone has no button to cancel your own request: use the web. When two owners are needed, the second one can still press **Reject**. After the last approval, it cannot be undone.

### Approve or reject a withdrawal

Once you approve, the money leaves and you cannot call it back. Check the amount and the name of the account first.

**On the web**

1. Open **Approvals** from the menu or from the bell.
2. Find **Withdraw to my bank**. Read the amount and the name. The first time, it says "First payment to this account".
3. Press **Approve** or **Reject**. You can write a comment.
4. Press **Confirm**.

**On the phone**

1. Open **Today** or your chat with Taskiem. The request is a card that says it needs your OK.
2. Tap **Approve** and check it, then tap **Approve** again. Or tap **Decline**.

**In chat**

1. On the web, open your chat with Taskiem. The request is a card under **Needs your OK**. Press **Approve** or **Decline**.
2. If you linked WhatsApp or Telegram, type `approvals` there. Taskiem sends each request you may decide, with **Approve** and **Reject**.

**What happens next:** approved, the money goes to the saved bank account. When two owners are needed, it waits for the second one. Rejected, nothing is paid and the owners are told "was not approved; nothing was paid."

If nobody decides in 48 hours, it counts as rejected.

**To undo it:** you cannot undo either. After a rejection, ask for the withdrawal again.

### Approve when your business has two owners

Call the two owners Ada and Kemi. It does not matter who saved the bank account.

- Ada asks. Kemi approves it. If Kemi asks, Ada approves it.
- An operator asks. Ada or Kemi approves it.
- The amount needs two owners. Both Ada and Kemi approve it, also when one of them asked for it.

**On the web**

1. One owner asks for the withdrawal.
2. The other owner approves under **Approvals**.
3. If the amount needs two owners, the one who asked approves there too.

**On the phone**

Do the same: one owner taps **Withdraw**, and the other owner approves the card in **Today**. If the amount needs two, both approve it.

**In chat**

The owners can approve in chat. Asking is not done in chat.

**What happens next:** the withdrawal goes as soon as every owner it needs has approved.

**To undo it:** before the last approval, press **Reject**. After it, you cannot.

### Send money to your bank automatically

Nobody approves these transfers. The money goes only to the bank account you saved.

**On the web**

1. In the menu, under Settings, choose **Payments**. Save your bank account first.
2. Under **Send money to your bank automatically**, press **Turn on**, or **Change** if it is on.
3. Under **When**, choose **Every week** or **Whenever my wallet holds more than an amount**.
4. For every week, choose the **Day** and the **Time (Lagos)**. For an amount, type it: at least ₦1,000.
5. If you want some money to stay, type it in **Keep in my wallet (₦, optional)**.
6. Press **Save**.

**On the phone**

1. Tap the **Wallet** tab, then **Automatic transfers**.
2. Choose **Every week** or **Above an amount**.
3. Choose the **Day** and **Time**, or type **When it holds more than**.
4. Type **Keep in the wallet** if you want some money to stay.
5. Tap **Save**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** at the time you chose, or at a check made every hour, Taskiem sends what the wallet holds, less what you keep, less ₦100 for the bank's fee. It sends only when that is ₦1,000 or more. The owners are told each time money is sent, or could not be sent.

For example, the wallet holds ₦475,000. You chose more than ₦100,000 and to keep ₦400,000. Taskiem sends ₦74,900.

**To undo it:** choose **Off: I withdraw when I choose** on the web, or **Off** on the phone, and save. It stops at once. Money already sent stays in your bank.

## Every setting

### Bank account withdrawals go to

- **What it does:** where every withdrawal and automatic transfer goes.
- **Choices:** a Nigerian bank from the list, and an account number of 10 digits that the bank knows.
- **Starts as:** empty. You cannot withdraw until it is saved.
- **When you change it:** Taskiem asks for your PIN, passkey or authenticator code first. New withdrawals go to the new account, and automatic transfers too. All the owners are told.
- **Who can change it:** an owner.
- **Where:** web, **Payments**, **Withdraw to your bank**. Phone, **Wallet**, **Withdrawal account**.

### Two owners approve from an amount

- **What it does:** a withdrawal of this amount or more needs two different owners to approve.
- **Choices:** an amount in naira, or empty.
- **Starts as:** empty. One owner approves every withdrawal.
- **When you change it:** it counts for withdrawals asked for after you save. With only two owners in the business, both must approve, and the one who asked is one of the two.
- **Who can change it:** an owner. A business with one owner cannot set it.
- **Where:** web, **Two owners approve from (₦, optional)**. Phone, **Two owners approve withdrawals over**. The phone says "over", but the exact amount counts too.

### When money is sent automatically

- **What it does:** sends the wallet's money to your bank without anyone asking or approving.
- **Choices:** off, every week, or whenever the wallet holds more than an amount.
- **Starts as:** off.
- **When you change it:** turning it off works at once. Any other change counts from the next time.
- **Who can change it:** an owner.
- **Where:** web, **Payments**, **Send money to your bank automatically**. Phone, **Wallet**, **Automatic transfers**.

### Day and time

- **What it does:** when the weekly transfer goes, by Lagos time.
- **Choices:** any day of the week, and any time.
- **Starts as:** Friday at 17:00 on the web, and Friday at 18:00 on the phone. Look at the time before you save.
- **When you change it:** the next transfer goes at the new time.
- **Who can change it:** an owner.
- **Where:** web and phone, when **Every week** is chosen.

### When my wallet holds more than

- **What it does:** the amount that starts a transfer. Taskiem checks every hour.
- **Choices:** ₦1,000 or more.
- **Starts as:** empty.
- **When you change it:** the next hourly check uses the new amount.
- **Who can change it:** an owner.
- **Where:** web, **When my wallet holds more than (₦)**. Phone, **When it holds more than**.

### Keep in my wallet

- **What it does:** this much stays in the wallet after an automatic transfer. Use it for airtime, bills or paying people.
- **Choices:** an amount in naira, or empty to keep nothing.
- **Starts as:** empty.
- **When you change it:** the next transfer leaves the new amount. It does not stop you from withdrawing that money yourself.
- **Who can change it:** an owner.
- **Where:** web, **Keep in my wallet (₦, optional)**. Phone, **Keep in the wallet**.

## Messages it sends

- **The bank account was changed:** every owner is told which account withdrawals now go to, in the WhatsApp or Telegram they linked, or by email if they linked neither. If you did not expect it, turn off automatic transfers and save the right account again at once.
- **A withdrawal waits:** the owners who can approve it get it on the bell and as a card in their chat with Taskiem.
- **It is paid, failed or not approved:** the owners get a message in the WhatsApp or Telegram they linked, or an email if they linked neither. It says, for example, "Withdrawal of NGN 5000 to ADA OBI STORES: paid".
- **It is finished:** the person who asked gets "Your run of Withdraw to my bank finished" on the bell. That comes even when nothing was paid. Look under **Transactions** to see if the money went.
- **An automatic transfer:** the owners get "Sent NGN" with the amount and "from your wallet to" your account's name, with paid or failed. It goes by WhatsApp, Telegram or email too.
- **Nothing to send:** when there is too little for an automatic transfer, no message comes.

Customers are never told about a withdrawal.

## If something goes wrong

### I have a PIN, but the web does not let me type it

The PIN works on the phone only. On the web you need a passkey or a code from an authenticator app. Add one under **Account**, or withdraw on the phone.

### I approved it, but it was not paid

The message says "could not be paid; nothing left your wallet. Check the balance (the bank fee comes on top) and try again." Most often you asked for all the money, and none was left for the fee. Ask again for a little less.

### It has waited since yesterday

Nobody has approved it. An owner who may approve must do it within 48 hours. If your business has two owners, see Approve when your business has two owners on this page.

### Money did not go by itself

- The wallet held too little. After what you keep and ₦100 for the fee, ₦1,000 must be left to send.
- It is off, or the change waits for a second person. The page says so.
- The transfer failed. The owners were told, and it is tried again next time.

### What you may be told

| What it says | What to do |
| --- | --- |
| "you asked for this, so another owner approves it" | Ask the other owner to approve it. |
| "set a PIN, or add a passkey under Account, first: withdrawing needs one" | Add a passkey or an authenticator app on the web, or set a PIN for the phone. |
| "confirm with your PIN, passkey or authenticator code" when you save the bank account | Confirm it is you. An API key cannot change this account. |
| "confirm the withdrawal with your PIN, passkey or authenticator code" | On the web, you need a passkey or an authenticator app. Your PIN is for the phone. |
| "that authenticator code is not right, or was already used" | Wait for the next code. Each code works once. |
| "That PIN is not right." | Try again. It says how many tries are left. |
| "Too many wrong PINs: your PIN is locked for 15 minutes. Use your passkey instead." | Wait, or use your passkey. |
| "You have no PIN set. Set one under Settings, or confirm with your passkey." | Do one of the two. |
| "The bank did not find that account" | Check the bank and the number. |
| "the bank did not answer; try again" | Wait a little and save again. |
| "the bank gave no name for that account" | Check the number, or use another account. |
| "choose your bank" or "an account number is 10 digits" | Choose the bank and type all 10 digits. |
| "The amount is a number of naira, at least ₦1,000, such as 200000." or "Say an amount of ₦1,000 or more." | An automatic transfer needs ₦1,000 or more. |
| "Choose the time, such as 17:00." or "Say a time like 18:00." | Type the hour and minutes, from 00:00 to 23:59. |
| "save the bank account under Withdraw to your bank first" | Automatic transfers need a saved bank account. |
| "only an owner chooses where withdrawals go" or "only an owner chooses when money is sent to the bank" | Ask an owner. |
| "Your business has one owner, so two owners cannot approve" | Leave the amount empty, or add more owners. |
| "Your wallet holds" an amount ": withdraw that much or less." | Type a smaller amount. |
| "withdraw between NGN 1 and NGN 1,000,000,000" | Type an amount in that range. |
| "choose the bank account withdrawals go to first" | An owner saves the bank account. |
| "withdrawals are not ready yet: the change to them waits for approval or promotion" | A second person must agree to the bank account first. |
| "Not known yet: it may have reached Taskiem. Tap Withdraw again; it is never asked for twice." | On the phone, tap **Withdraw** again on the same page. |

## What it does not do

- It does not send to any account but the saved one. To pay another person, use **Send**.
- It does not withdraw on a day you choose, only every week or above an amount.
- It does not give cash.
- It cannot call back a withdrawal that was approved.
- It does not let an admin or a manager approve. Only owners approve.
- It does not show the bank's fee before you withdraw.
- It does not withdraw money that a payment company such as Paystack still holds. That company pays your bank itself.

## Questions people ask

**How long does a withdrawal take?** Minutes, once it is approved. A bank can take longer. Until the bank confirms, it is not marked paid.

**What does it cost?** The bank's fee is taken from the wallet, on top of the amount. This manual does not give the amount of the fee. An automatic transfer leaves ₦100 for it, but that is not always the exact fee.

**Can my cashier withdraw my money?** No. A cashier cannot ask for one. An operator or an admin can ask, but the money goes only to your saved account, and only after an owner approves.

**What is the least I can withdraw?** ₦1. An automatic transfer sends ₦1,000 or more.

**I am the only owner. Who approves mine?** You do. After you ask, open **Approvals** and approve it.

**Can somebody change the bank account without my knowing?** Only an owner can change it, with their own PIN, passkey or code. Every owner is then told.

**Can I withdraw to two bank accounts?** No. There is one saved account.

**Does a withdrawal reduce my profit?** No. It is in **Money out**, but it is not a cost.

**The withdrawal is also on the bank statement I uploaded. Is it counted twice?** Taskiem marks that line **From our own account** by itself when the amount is the same and the days are close. If it waits in **To match**, mark it **Not for an invoice**, then **From our own account**.

## Related

- Your Taskiem wallet (`money/your-wallet`): the balance and the statement.
- Open a Taskiem wallet to be paid into (`money/receive-money`): starting to receive money.
- Paid to your bank (`money/paid-to-your-bank`): what payment companies pay you themselves.
- Approvals (`building/approvals`): everything that waits for a yes or a no.
- Passkeys and codes (`settings/passkeys-and-codes`): adding what the web asks for.
- Pay someone (`paying/pay-someone`): sending money to another person.
