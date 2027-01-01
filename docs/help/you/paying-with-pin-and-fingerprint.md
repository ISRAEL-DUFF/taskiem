---
id: you/paying-with-pin-and-fingerprint
title: Pay with your PIN or your fingerprint
area: you
also_called: [PIN, transaction PIN, transfer PIN, forgot my PIN, reset PIN, change PIN, PIN locked, wrong PIN, fingerprint, face ID, thumbprint, pay with face, biometric, "Set your PIN", "Pay by fingerprint", "Left to pay today", "PINs are now 4 digits", "Add your phone first"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [a phone number on your account; for fingerprint, the Taskiem phone app on a phone with a fingerprint or face lock]
on: [web, phone]
sources: [web/src/pages/Account.tsx, web/src/pages/PayFingerprint.tsx, web/src/pages/You.tsx, web/src/pages/Wallet.tsx, web/src/pages/PaySheet.tsx, mobile/lib/screens/you_pin.dart, mobile/lib/screens/you_fingerprint.dart, mobile/lib/screens/you.dart, mobile/lib/screens/signed_in.dart, mobile/lib/app/pay_key.dart, mobile/lib/chat/pay_confirm.dart, mobile/lib/chat/pin_pad.dart, api/pin_me.go, api/whatsapp_pin.go, api/fingerprint_me.go, api/payments_pin.go, api/payments_fingerprint.go, api/account_told.go]
verified: bdc756d52
---

# Pay with your PIN or your fingerprint

## What it is

Before money leaves your wallet, Taskiem asks you to prove that it is you. Your PIN is 4 digits that only you know. Your fingerprint, or your face, is a check your own phone makes.

You set them on **You**, your own side of Taskiem. They belong to you, not to a business. The same PIN works on **You** and in every business you are in.

What each one can pay, counting **You** and all your businesses together:

| Way | One payment | One day |
| --- | --- | --- |
| PIN | Up to ₦100,000 | Up to ₦200,000 |
| Fingerprint or face | Up to ₦500,000 | Up to ₦1,000,000 |

Nobody can change these. Your own wallet has its own limit too, and the smaller one wins. A new wallet moves at most ₦50,000 at a time and ₦50,000 a day.

**Never tell your PIN or a code to anybody, not even someone who says they are from Taskiem.** Taskiem never asks for it in a message.

## When to use it

- You want to send money, buy airtime or withdraw from your own wallet.
- You forgot your PIN, or it is locked.
- You are tired of typing a PIN on your own phone.
- You lost a phone that pays by fingerprint.

## Words you will see

- **PIN**: 4 digits, for paying. It does not sign you in.
- **The code we sent**: 6 digits sent to your phone number to check it is you. It works for 10 minutes.
- **Use my code app** (phone): use a code from an authenticator app, if you have one set up.
- **Passkey**: another way to prove it is you, for bigger payments. See Passkeys and codes (`settings/passkeys-and-codes`).
- **Left to pay today** (phone): how much your fingerprint may still pay before midnight, Lagos time.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Press **Settings**, and go down to **Your PIN** and **Fingerprint on your phones**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Tap the three dots, then **Settings**. Then tap **PIN** or **Fingerprint**.
- **In a business:** on the web, press your name at the foot of the menu. On the phone, open **Settings**, and look under **Signing in**. It is the same PIN and the same fingerprint.
- **Chat:** no. Type `pin` to Taskiem on **You** and it says where to set it. Never type the PIN itself in a chat. To sign out a lost phone, type `sign out everywhere`.

## Who can use it

Anybody with a Taskiem account can set a PIN. No one else can see it or set it for you, not even the owner of a business you work in. You need a phone number on your account, for the code.

Fingerprint is only in the phone app, on a phone that has a fingerprint or face lock of its own. On the web you pay with your PIN or passkey.

## How to

### Set your PIN

Do not choose one digit repeated, or a run like 1234. Do not use your bank card's PIN.

**On the web**

1. On **You**, press **Settings** and go to **Your PIN**.
2. Type 4 digits under **PIN**, then again under **The same PIN again**.
3. Press **Send me a code**.
4. Type **The code we sent**, then press **Set PIN**.

**On the phone**

1. When you sign up, the app shows **Set your PIN**. Do it there, or tap **Not now**.
2. For later: on **You**, open **Settings**, then **PIN**.
3. Type the PIN twice and tap **Send me a code**.
4. Type the code, then tap **Set your PIN**.

**In chat**

You cannot set it in the Taskiem chat on **You**. Never type a PIN in a chat.

**What happens next:** the web says "PIN saved. It can pay now." The phone says "Your PIN is set. It can pay now." The page then shows when it was set, never the digits.

**To undo it:** remove it, or change it.

### Change your PIN, or replace one you forgot

You do not need the old PIN. This also opens a locked PIN at once.

**On the web**

1. On **You**, press **Settings** and go to **Your PIN**.
2. Type the new PIN under **New PIN**, and again under **The same PIN again**.
3. Press **Send me a code**, type **The code we sent**, and press **Change PIN**.

**On the phone**

1. On **You**, open **Settings**, then **PIN**, then **Change PIN**. While paying, **Forgot PIN?** brings you there.
2. Type the new PIN twice and tap **Send me a code**.
3. Type the code and tap **Save the new PIN**. If you have an authenticator app, you can tap **Use my code app** instead.

**In chat**

You cannot change it in chat.

**What happens next:** the old PIN stops working, on **You** and in every business. The new one can pay at once.

**To undo it:** change it again.

### Remove your PIN

If you have no passkey, set a new PIN before you next pay on the web.

**On the web**

1. On **You**, press **Settings** and go to **Your PIN**.
2. Press **Remove**, and say yes to "Remove your PIN?"

**On the phone**

1. On **You**, open **Settings**, then **PIN**.
2. Tap **Remove my PIN**, then **Remove PIN**. **Keep it** changes nothing.

**In chat**

You cannot remove it in chat.

**What happens next:** the PIN stops working everywhere. Taskiem tells you it was removed, in case it was not you. Payments then need your fingerprint on the phone, or a passkey.

**To undo it:** set a PIN again.

### Turn on paying by fingerprint or face

Anybody whose fingerprint or face opens this phone can then pay from it. Turn it on only on your own phone.

**On the web**

You cannot turn it on from the web.

**On the phone**

1. On **You**, open **Settings**, then **Fingerprint**, then **Turn it on**.
2. Prove that it is you. Type your PIN, or tap **Send a code to my phone instead**, or **Use my code app**.
3. Tap **Turn it on**, and use your fingerprint or face when the phone asks.

You can also turn it on while paying: on **Confirm**, tap **Pay by fingerprint from now on**.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Paying by fingerprint is on for this phone". It is on for this one phone only.

**To undo it:** turn off **Pay with my fingerprint** on the same page, then tap **Turn off**.

### Pay with your fingerprint

Tapping **Pay** and passing the check sends the money. It cannot be called back.

**On the web**

You cannot. Use your PIN or passkey.

**On the phone**

1. Get the payment ready until you see **Confirm**. It says **Pays with your fingerprint**. If not, tap **Use fingerprint instead**.
2. Check the name and the amount.
3. Tap **Pay** and the amount, then touch the sensor or look at the phone. This sends the money.

To use your PIN this time, tap **Use PIN instead**.

**In chat**

You cannot. A payment you typed opens **Confirm**, and you pay from there.

**What happens next:** the money goes, as with a PIN.

**To undo it:** you cannot.

### Stop a phone from paying by fingerprint

Do this at once for a phone that is lost, sold or given away. It does not sign that phone out. To sign out every phone and computer, type `sign out everywhere` in your **Taskiem** chat on **You**.

**On the web**

1. On **You**, press **Settings** and go to **Fingerprint on your phones**.
2. Press **Remove** beside the phone, and say yes to "Stop paying by fingerprint on" and its name.
3. If the phone was lost or stolen, also type `sign out everywhere` in your **Taskiem** chat on **You**, and say yes.

**On the phone**

1. On **You**, open **Settings**, then **Fingerprint**.
2. Under **Your phones**, tap **Remove** beside it, then **Remove phone**.
3. If the phone was lost or stolen, also type `sign out everywhere` in your **Taskiem** chat on **You**, and say yes.

**In chat**

You cannot remove a phone in chat. `sign out everywhere` signs out every phone and computer.

**What happens next:** that phone cannot pay by fingerprint any more. It stays signed in to Taskiem until you sign out everywhere.

**To undo it:** turn it on again, on that phone.

## Every setting

### PIN

- **What it does:** lets you confirm payments and withdrawals. If you are in a business, it also approves on WhatsApp.
- **Choices:** any 4 digits, but not one digit repeated, and not a run like 1234.
- **Starts as:** not set.
- **When you change it:** the old one stops at once, everywhere.
- **Who can change it:** only you.
- **Where:** on **You**, **Settings**, then **Your PIN** (web) or **PIN** (phone).

### Pay with my fingerprint

- **What it does:** lets this phone confirm payments and withdrawals with its fingerprint or face check.
- **Choices:** on or off, for each phone.
- **Starts as:** off.
- **When you change it:** it works, or stops, at once. Off, the phone asks for your PIN or passkey.
- **Who can change it:** only you.
- **Where:** on **You**, **Settings**, then **Fingerprint**, on the phone. The web can only remove a phone.

## Messages it sends

| When | Who | What it says |
| --- | --- | --- |
| You asked for a code | You, on your phone number | The code |
| Your PIN was set or changed | You, by email if you confirmed one. In a business, also in your chat with Taskiem. In no business, as a notification on your phones and browsers, and in your **Taskiem** chat on **You** | "The PIN of your Taskiem account was set." |
| Fingerprint was turned on | The same | "Paying by fingerprint was turned on for your Taskiem account, on" and the phone's name |
| Your PIN, or a phone that pays by fingerprint, was removed | The same | "The PIN of your Taskiem account was removed.", or that paying by fingerprint was turned off, with the phone's name |

If you have no business and no confirmed email, turn on notifications so you see these at once. If you did not do it, type `sign out everywhere` to Taskiem on **You**.

## If something goes wrong

### I forgot my PIN

Nobody can tell you the old one. Set a new one with a code to your phone: on **You**, **Settings**, then **Your PIN** on the web, or **PIN** and **Change PIN** on the phone.

### My PIN is locked

Five wrong PINs lock it for 15 minutes. It says "Too many wrong PINs: your PIN is locked for 15 minutes, until" and the time. You can:

- wait until then, or
- press **Change your PIN** and set a new PIN with a code to your phone, which opens it at once, or
- pay with your fingerprint or passkey, if you have one.

If you did not type those wrong PINs, somebody else may have your phone or computer. Change the PIN.

### My PIN was set and it was not me

Set a new PIN at once. Then, on **You**, open **Settings**. Remove phones you do not know under **Fingerprint on your phones** (web) or **Fingerprint** (phone). In your **Taskiem** chat on **You**, type `sign out everywhere` and say yes. That signs you out on every phone and computer. If money left your wallet, ask a person at Taskiem: **Settings**, **Help**, then **Ask a person at Taskiem**.

### Setting the PIN is refused

| What it says | What to do |
| --- | --- |
| "Choose a PIN that is not one digit repeated or a run like 1234." | Choose other digits. |
| "The two PINs are not the same." | Type both again. |
| "That code is not right, or it has expired. Ask for a new one." | Press **Send the code again**, and use the newest code. |
| "Too many codes asked for. Wait an hour, then ask again." | Wait an hour, then ask again. |
| "Add your phone first", or "To set a PIN, add your phone number above" | Add your number: **Add my phone** on the phone, or **Your account** on the same web page. |
| "PINs are now 4 digits" | Your old 6-digit PIN was taken off. Set a new one. |

If the code does not come, check the last digits of the number it was sent to. If you no longer have that number, change it first: see Your account on You (`you/your-account`).

### Paying with the PIN is refused

| What it says | What to do |
| --- | --- |
| "That PIN is not right. 4 tries left." | Type it again with care, or set a new one. |
| "Set a PIN first: you confirm with it." | Press **Set a PIN** and set one. |
| "Over your PIN's limit of ₦100,000", or "of ₦200,000 a day" | Use your passkey, or your fingerprint on the phone. |
| "The account changed since it was last paid: confirm this one with your passkey." | Call the person first. Then use your passkey. A PIN or fingerprint cannot confirm this one. |
| "Too many tries just now: try again in a moment." | Wait a little. |

### The fingerprint does not work

| What it says | What to do |
| --- | --- |
| "Set up a fingerprint or face on this phone first" | Add one in your phone's own settings. Then turn this on. |
| "Set your PIN first" | Tap **Set my PIN**, then come back. |
| "Too many tries: the phone has locked its fingerprint for now. Unlock the phone, then try again." | Unlock your phone with its own code. |
| "This phone cannot keep a key behind its fingerprint. Use your passkey or PIN." | This phone cannot do it. Use your PIN. |
| "That fingerprint check was for another moment: try again." | Tap **Pay** again. |
| "Your phone's fingerprint check did not match: try again, or use your passkey or PIN." | Try again, or tap **Use PIN instead**. |
| "Paying by fingerprint is not on for this phone any more: turn it on again in Settings, or use your passkey or PIN." | Turn it on again. |
| "Over your fingerprint's limit of ₦500,000", or "of ₦1,000,000 a day" | Use your passkey. |

### It asks for a passkey and I have none

A person with no business cannot add a passkey today. Use your PIN, or your fingerprint on the phone, within what each can pay.

## What it does not do

- A PIN does not sign you in to Taskiem.
- A PIN does not open a locked app. That is App lock (`settings/app-lock-and-phones`).
- Fingerprint does not pay on the web.
- It does not show you your PIN, ever.
- It does not get back money that was sent.

## Questions people ask

**Can I have a different PIN for my business?**
No. You have one PIN for everything.

**Does the owner of the shop where I work know my PIN?**
No. Nobody sees it.

**Is my fingerprint sent to Taskiem?**
Your phone checks it. The app says the key "stays in this phone's secure chip and never leaves it."

**Can I use fingerprint on two phones?**
Yes. Turn it on on each one. They share one day's limit.

**My PIN says up to ₦100,000. Why can I send only ₦50,000?**
That is your wallet's own limit. A new wallet moves at most ₦50,000 at a time.

**Somebody from Taskiem called and asked for my PIN. What do I do?**
Do not give it. Taskiem never asks for it. If you already gave it, change it now.

## Related

- Send money and buy airtime from your own wallet (`you/send-money`): what you confirm.
- Withdraw to your bank from your own wallet (`you/withdraw`): the same proof is asked.
- Your daily limit (`you/daily-limit`): your own limit for a day.
- Passkeys and codes (`settings/passkeys-and-codes`): passkeys, authenticator apps, and these settings in a business.
- App lock and phones (`settings/app-lock-and-phones`): locking the app, and a lost phone.
- Your account on You (`you/your-account`): your phone number.
