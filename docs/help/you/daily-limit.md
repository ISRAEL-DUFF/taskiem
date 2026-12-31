---
id: you/daily-limit
title: Your daily limit
area: you
also_called: [spending limit, limit my spending, limit my wallet, raise my limit, increase limit, remove limit, transfer limit, maximum a day, "Over your own limit", "Over your daily limit", "Sent today", "Left your wallet today", "Take the limit away"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [your own Taskiem wallet]
on: [web, phone]
sources: [web/src/pages/Wallet.tsx, web/src/pages/You.tsx, web/src/lib/youMoney.ts, mobile/lib/chat/you_wallet.dart, mobile/lib/screens/you.dart, api/you_wallet.go, api/you_pay.go]
verified: 081b02417
---

# Your daily limit

## What it is

A limit you set yourself: the most that may leave your own Taskiem wallet in one day. Sending money, airtime and bills, and withdrawals are added together. Over it, nothing more goes out until the next day.

It is on **You**, your own side of Taskiem, and holds for your own wallet only. It does not limit a business you own or work in.

## When to use it

- You want to stop yourself from spending too much in a day.
- You want less to be at risk if somebody gets your phone and your PIN.

## Words you will see

- **Your limit** (web) or **Your daily limit** (phone): what you set. **None of your own** or **None** means you set none.
- **Sent today** (web) or **Left your wallet today** (phone): what counts against it since midnight, Nigerian time.
- **Its limits** or **Wallet limits**: the wallet's own limits. You did not set them and cannot change them here. A new wallet moves at most ₦50,000 a payment and ₦50,000 a day.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Then press **Settings** and, under **Your wallet**, press **Open** beside **Daily limit**. You can also press **Change** beside **Daily limit** on **Wallet**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Then tap the three dots, **Settings**, **Daily limit**. It is also on **Wallet**, under **Your wallet**.
- **Chat:** no. You cannot set it by typing.

## Who can use it

Anybody with their own Taskiem wallet, for themselves. Without a wallet, saving says "Open your Taskiem wallet first."

Nobody else can see or change it, not even the owner of a business you work in.

## How to

### Set a limit, or lower it

**On the web**

1. Open **Daily limit**.
2. Type **A new limit (₦ a day)**, such as 20000. Whole naira only.
3. Press **Save**.

**On the phone**

1. Open **Daily limit**.
2. Type it under **Set a daily limit** or **A new daily limit**.
3. Tap **Save**.

**In chat**

You cannot set it in chat.

**What happens next:** it works at once, and no PIN is asked. What already left today counts. If you set less than that, nothing more goes out today.

**To undo it:** raise it or take it away. That needs your PIN or a passkey.

### Raise your limit

**On the web**

1. Open **Daily limit** and type the higher amount.
2. Press **Save**.
3. Type **Your PIN** and press **Confirm with my PIN**, or use your passkey if you have one.

**On the phone**

1. Open **Daily limit** and type the higher amount.
2. Tap **Save**, then type your PIN or tap **Use passkey**.

**In chat**

You cannot raise it in chat.

**What happens next:** it works at once. The wallet's own limits still hold: a daily limit of ₦80,000 does not let a ₦50,000 wallet send more.

**To undo it:** lower it.

### Take the limit away

**On the web**

1. Open **Daily limit** and press **Take the limit away**.
2. Confirm with **Your PIN** or your passkey.

**On the phone**

1. Open **Daily limit** and tap **Take the limit away**.
2. Confirm with your PIN or a passkey.

**In chat**

You cannot do this in chat.

**What happens next:** you have no limit of your own. The wallet's own limits still hold.

**To undo it:** set a limit again.

## Every setting

### Daily limit

- **What it does:** stops money leaving your wallet once the day's total would go over it.
- **Choices:** none, or an amount from ₦1. On the web, whole naira only.
- **Starts as:** none.
- **When you change it:** it works at once, on every phone and computer you use.
- **Who can change it:** you. Raising it or taking it away needs your PIN or a passkey.
- **Where:** web and phone, **You**, **Settings**, **Daily limit**.

## Messages it sends

None. Nobody is told that you set, changed or removed it. When a payment is over the limit, you see it on the screen.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Over your own limit of ₦15,000 a day (₦6,500 left today). Change it under Settings, Daily limit." | Nothing was sent. Send less, wait until tomorrow, or raise the limit. |
| "Your wallet moves at most ₦50,000 a day for now" | That is the wallet's own limit, not yours. Raising this one does not help. |
| "Type a limit in naira, such as 20000." or "Type a whole number of naira, such as 20000." | Leave out kobo, dots and letters. |
| "At least ₦1." or "A daily limit is at least ₦1." | Type ₦1 or more. |
| "Set a PIN first: the higher daily limit needs one." | On **You**, open **Settings**, then **Your PIN** (web) or **PIN** (phone). Type a PIN twice, then the code sent to your phone. |
| "Too many wrong PINs: your PIN is locked for 15 minutes, until" a time | Wait until then, or change your PIN with a code to your phone. |
| "That PIN is not right. 4 tries left." | Try again. After five wrong tries it locks for 15 minutes. |
| "Your daily limit changed just now: look at it again." | It was changed on another phone or computer. Open the page again. |
| "Open your Taskiem wallet first." | You have no wallet yet. Open it on **Wallet**. |

### I reached my limit but I did not send that much

Everything that left counts: airtime, bills, withdrawals, and payments to other Taskiem wallets. A payment or withdrawal that is still being checked with the bank counts too. One that failed or was sent back does not. Look at **Wallet** to see them.

## What it does not do

- It does not raise the wallet's own limits.
- It does not limit money coming in.
- It does not set a limit for a week or a month, or for one person or one shop.
- It does not warn you before you reach it.
- It does not limit what you pay from your bank app, or from a business's wallet.

## Questions people ask

**When does the day start again?** At midnight, Nigerian time.

**I set ₦5,000 and an emergency came. What do I do?** Raise it with your PIN. It works at once.

**Does it cover money my shop sends?** No. A shop's limits are for its staff, under What staff may pay (`paying/what-staff-may-pay`).

**Do I need a PIN to set one?** No, not to set the first one or to lower it.

## Related

- Your own Taskiem wallet (`you/your-wallet`): the wallet's own limits.
- Send money from your wallet (`you/send-money`): what counts against it.
- Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): the PIN's own limits.
- What staff may pay (`paying/what-staff-may-pay`): limits in a business.
