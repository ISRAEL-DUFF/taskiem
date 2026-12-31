---
id: you/withdraw
title: Withdraw to your bank from your own wallet
area: you
also_called: [take money out, cash out, move money to my bank, transfer to my bank account, withdrawal, withdraw all, my withdrawal has not come, withdrawal failed, withdrawal pending, "On its way", "Not sent", "Not known yet", "Being checked", "Your bank account changed", "Over your wallet's limit"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [your own Taskiem wallet, your bank account saved and named by the bank, a PIN or a passkey]
on: [web, phone]
sources: [web/src/pages/Wallet.tsx, web/src/lib/youMoney.ts, web/src/api.ts, mobile/lib/chat/you_wallet.dart, mobile/lib/chat/withdraw.dart, mobile/lib/chat/pin_pad.dart, mobile/lib/app/you_money.dart, api/you_wallet.go, api/you_money_push.go, api/people_cards.go, api/stuck_payments.go, api/payments_pin.go, api/payments_fingerprint.go]
verified: 081b02417
---

# Withdraw to your bank from your own wallet

## What it is

Withdraw sends money from your own Taskiem wallet to your own bank account. It is on **You**, your own side of Taskiem. Taking money out of a business's wallet is on Withdraw to your bank (`money/withdraw`).

Money goes to one account only: the one saved as **Your bank account**, in your name.

## When to use it

- You want the money in your bank, to use your bank card or take cash.
- You added too much money to the wallet.

To send money to somebody else, use Send money (`you/send-money`).

## Words you will see

- **The bank's fee**: what the bank takes for the transfer. It comes on top of the amount, from your wallet. You are not shown how much before you confirm.
- **All of it** (phone): the whole balance, less some room for the bank's fee. It does not look at your wallet's limit: if the amount is over it, Taskiem refuses and nothing leaves. Type a smaller amount.
- **On its way**: the bank has not finished.
- **Sent** (web) or **Sent to your bank** (phone): it went.
- **Not sent**: it did not go. Nothing left your wallet.
- **Being checked** or **Not known yet**: the bank has not said whether the money arrived. Taskiem is asking it.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Then press **Wallet**, then **Withdraw**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Then tap **Wallet**, then **Withdraw**.
- **Chat:** no. You cannot withdraw by typing.

## Who can use it

Anybody with their own Taskiem wallet, for their own money. You need:

- Your bank account, saved and named by the bank. See Your bank account (`you/your-bank-account`).
- Something to confirm with: a PIN, a passkey, or your fingerprint on the phone. Many people with no business have only a PIN.

Wallets may not be on yet for everybody. Then **Wallet** says so, and there is no **Withdraw**.

## How to

### Withdraw to your bank

Once you confirm, a withdrawal cannot be stopped or called back.

**On the web**

1. On **You**, press **Wallet**, then **Withdraw**.
2. Under **To your bank account**, check the name, the bank and the number.
3. Type **How much (₦)**, such as 5000. Leave some money in the wallet for the bank's fee.
4. Press **Withdraw ₦5,000**. No money has moved yet.
5. In **Confirm: Withdraw**, type **Your PIN** and press **Confirm with my PIN**. If you have a passkey, press **Use my passkey instead**. This sends the money.

**On the phone**

1. On **You**, tap **Wallet**, then **Withdraw**.
2. Type **How much?**, or tap **All of it**. Tap **Continue**.
3. On **Confirm**, check the amount, the name, the bank and the number. No money has moved yet.
4. Tap **Withdraw ₦5,000**. Confirm with your fingerprint, or your PIN, or **Use passkey**. This sends the money.

**In chat**

You cannot withdraw in chat.

**What happens next:** it says **On its way**. It usually reaches your bank in minutes. The page changes by itself to **Sent** or **Not sent**, and you get a notification. You may leave the page.

**To undo it:** you cannot. The money is in your own bank account, so send it back to your wallet's account number if you want it there.

### See how a withdrawal went

**On the web**

1. Stay on the page after you confirm. It changes by itself.
2. If you left, open **Wallet** and look under **Latest movements**. Press the line to open it.

**On the phone**

1. Stay on the page after you confirm.
2. If you left, open **Wallet** and look under **Recent transactions**. Tap the line to open it.

**In chat**

Chat does not say how a withdrawal went.

**What happens next:** see the table under "How a withdrawal ends" on this page.

**To undo it:** nothing to undo.

### Ask again when the network failed

Do this when you confirmed and no answer came. The money may have gone already.

**On the web**

1. The page says "We could not hear back. It may have gone: look at your wallet before you try again."
2. Press **Look at your wallet**. A withdrawal that went is under **Latest movements**, as your bank and the last four digits.
3. If it is not there, withdraw the same amount again in the same tab. Taskiem takes it as the same withdrawal.

**Try again** on the same page is safe too: the withdrawal is made once.

**On the phone**

1. The page says **Not known yet**: "It may have reached Taskiem. Taskiem is asked again; it is never sent twice."
2. Wait on the page, or tap **Ask again**.
3. If it says "It did not reach Taskiem: nothing left your wallet. Try again.", tap **Try again**.

**In chat**

You cannot do this in chat.

**What happens next:** asking again on the same page, for the same amount, is the same withdrawal. It is made once.

**To undo it:** nothing to undo.

## Every setting

There is nothing to set here. The bank account is on Your bank account (`you/your-bank-account`) and a limit of your own is on Your daily limit (`you/daily-limit`).

## Messages it sends

You get a notification called **Withdrawal**, on phones and browsers where you allowed Taskiem's notifications. You cannot turn it off. There is no SMS. Your bank may send its own alert.

### How a withdrawal ends

| What it says | Your money |
| --- | --- |
| "₦5,000 sent to GTBank ••6789." | It went. If your bank does not show it, ask your bank. |
| "₦5,000 was not sent: your wallet's limit for today is reached. Nothing left your wallet." | In your wallet. Try again tomorrow. |
| "₦5,000 was not sent: your wallet does not hold ₦5,000 and the bank's fee on top. Nothing left your wallet: add money and try again." | In your wallet. Withdraw a little less, or add money. |
| "₦5,000 was not sent: the bank could not find your bank account just now. Nothing left your wallet: try again later." | In your wallet. |
| "₦5,000 was stopped before it was sent. Nothing left your wallet." | In your wallet. |
| "₦5,000 could not be sent to GTBank ••6789. Nothing left your wallet: try again." | In your wallet. |
| "₦5,000 did not reach GTBank ••6789: the bank did not take it, and the money is back in your wallet." | Back in your wallet. |
| "We cannot yet say whether ₦5,000 reached GTBank ••6789. Taskiem is checking with the bank; it counts in today's limits until then." | Not known yet. See below. |

## If something goes wrong

### It says it is being checked, or not known yet

The bank has not said if the money arrived. It is either in your bank account or back in your wallet, and Taskiem is asking the bank which. Until it knows, the amount counts in today's limits.

1. Look at your bank account. If the money is there, you have it.
2. Do not withdraw the same money again before you know.
3. Wait for the notification. You are told when the bank answers.
4. If it does not come, write to a person at Taskiem: on **You**, **Settings**, **Help**, **Ask a person at Taskiem**.

### It says Sent, but my bank does not show it

Check that you are looking at the account on **Your bank account**. Open the withdrawal under **Wallet**, copy its reference, and give it to your bank.

### It went to an old account of mine

Taskiem cannot call it back. Ask that bank. Then change Your bank account.

### What you may be told

| What it says | What to do |
| --- | --- |
| **Withdraw** is grey on the web | The amount is empty or not right, is more than your balance, or your bank account was changed less than 24 hours ago. |
| "Withdraw at least ₦1." or "Say how much, like 45,000 or 45k." | Type an amount. |
| "Your wallet holds" an amount | Type less. The bank's fee comes on top. |
| "Your wallet moves at most ₦50,000 at a time for now." | Withdraw it in smaller parts, inside the day's limit. |
| "Your wallet moves at most ₦50,000 a day for now (₦41,500 left today)." | Withdraw what is left, and the rest tomorrow. The day ends at midnight, Nigerian time. |
| "Over your own limit of ₦15,000 a day (₦6,500 left today). Change it under Settings, Daily limit." | It is the limit you set. Withdraw less, or raise it (`you/daily-limit`). |
| "Add your bank account first" | Save Your bank account. |
| "Check your bank account: choose your bank again in Settings, Your bank account, so the bank can say whose it is." | Open Your bank account, choose the bank again and save. |
| "Your bank account was changed less than 24 hours ago: withdrawals reach it from" a time | Wait until that time. There is no way to make it shorter. Your money stays in the wallet, and you can still send it. |
| "That PIN is not right. 4 tries left." | Type it again. After five wrong tries it locks. |
| "Too many wrong PINs: your PIN is locked for 15 minutes, until" a time | Wait until then. Or change it: on **You**, **Settings**, then **Your PIN** and **Change PIN** (web), or **PIN** and **Change PIN** (phone). A code goes to your phone, and the new PIN works at once. |
| "Set a PIN first: the withdrawal needs one." | Press **Go to your PIN** on the web, or open **Settings**, then **PIN** on the phone. Set one, then withdraw again. |
| "Set a PIN in Settings to withdraw from this phone." | On the phone: **Settings**, then **PIN**. |
| "Over your PIN's limit of ₦100,000 a time: use your passkey for this one." | Withdraw less at a time, or use a passkey if you have one. |
| "Your wallet is on hold" or "Your wallet is closed" | See Your own Taskiem wallet (`you/your-wallet`). |
| "Taskiem has paused payments out for everyone for now." | Wait and try later. The page says nothing in the wallet is lost. |
| "Your wallet has no account number yet: open Wallet and press Finish." | Open **Wallet** and press **Finish**. |
| "Withdrawals are not ready yet: try again in a minute." or "That withdrawal is being asked for just now: try again in a minute." | Wait a minute. |

If Taskiem asks you to prove it's you, see Proving it's you on a new device (`settings/proving-its-you`).

## What it does not do

- It does not send to another person's account, even your husband's or wife's.
- It does not send by itself every day or week. A business's wallet can; yours cannot.
- It does not give cash.
- It cannot be called back.
- The web has no button for the whole balance.

## Questions people ask

**How much does it cost?** The bank takes a fee, on top of the amount. The page does not say how much before you confirm, and this page does not know the amount. Open the withdrawal after to see it.

**How long does it take?** Usually minutes. The bank decides.

**Can I withdraw to my brother's account?** No. Use **Send** for that.

**It failed. Is my money gone?** No. When it says **Not sent**, nothing left your wallet.

**Can I withdraw at night or on Sunday?** Taskiem does not stop you. The bank decides how fast it arrives.

**I changed my bank account today. Can I withdraw?** No, not to the new account or the old one, for 24 hours.

**Must my boss or anybody else agree?** No. It is your own money, and only you confirm it.

## Related

- Your bank account (`you/your-bank-account`): the account it goes to.
- Your own Taskiem wallet (`you/your-wallet`): the balance and movements.
- Your daily limit (`you/daily-limit`): a limit you set yourself.
- Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): what confirms it.
- Send money from your wallet (`you/send-money`): to somebody else.
