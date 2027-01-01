---
id: settings/passkeys-and-codes
title: Passkeys and codes
area: settings
also_called: [passkey, pass key, sign in with fingerprint, sign in with face, authenticator app, google authenticator, code app, six digit code from an app, PIN, forgot my PIN, change PIN, PIN locked, pay with fingerprint, only sign in with my passkey, require passkeys for administrators, lost my passkey, two step]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Account.tsx, web/src/pages/PasskeyNudge.tsx, web/src/pages/PayFingerprint.tsx, web/src/pages/Settings.tsx, web/src/pages/Login.tsx, mobile/lib/screens/signed_in.dart, mobile/lib/screens/you_pin.dart, mobile/lib/screens/you_fingerprint.dart, api/passkeys.go, api/passkey_rule.go, api/governance.go, api/pin_me.go, api/whatsapp_pin.go, api/chat_dormant.go, api/chat_signin.go, api/fingerprint_me.go, engine/access/access.go]
verified: 5f690ee3e
---

# Passkeys and codes

## What it is

These are the things that prove it is you: a passkey, a PIN, your phone's fingerprint, and codes from an authenticator app. Each one is for something different.

| | What it is | Signs you in | Pays | Approves |
| --- | --- | --- | --- | --- |
| **Passkey** | Your phone's or computer's own fingerprint, face or screen lock, used in place of a password | Yes | Any amount | Yes |
| **PIN** | 4 digits you choose | No | Up to ₦100,000 at a time, ₦200,000 a day | On WhatsApp |
| **Fingerprint** | One phone's fingerprint or face check, for paying in the app | No | Up to ₦500,000 at a time, ₦1,000,000 a day | No |
| **Authenticator app** | An app that shows a new 6-digit code every 30 seconds | No | No | Yes, when the business's rules ask for it |

They are yours, not the business's. Your passkeys, PIN and fingerprint work in every business you are in. The authenticator app is set up apart in each business.

## When to use it

- You want to sign in without typing a password.
- You want to approve or pay without waiting for a code.
- You pay small amounts and want to use a PIN.
- You forgot your PIN, or it is locked.
- You lost a phone that had a passkey or paid by fingerprint.
- You own a business and want its administrators to use passkeys.

## Words you will see

- **Synced**: the passkey is kept by your device's maker, so it is on your other devices too.
- **Step-up**: Taskiem asks you to prove it is you again before an approval.
- **Enrolled**: your authenticator app is set up.
- **Key**: a line of letters and numbers that connects your authenticator app to Taskiem.
- **Administrator**: an owner, an admin, or anyone whose role manages people, secrets or rules.

## Where to find it

- **Web:** at the foot of the menu, press your name. **Passkeys**, **Your PIN**, **Fingerprint on your phones** and **Authenticator app** are parts of the **Account** page. On **You**, press **Settings** for your PIN and fingerprint phones.
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. Under **Signing in** are **Passkeys**, **PIN** and **Fingerprint**.
- **Chat:** type `pin` to Taskiem on WhatsApp to set your first PIN, if you have no password, passkey or authenticator app.

**Require passkeys for administrators** is on the web only: in the menu, under **Settings**, choose **Secrets & settings**, then **Security**.

## Who can use it

Everybody, for themselves, whatever their role.

Somebody with no business can set a PIN and use their fingerprint, but cannot add a passkey or an authenticator app.

Only an owner can change **Require passkeys for administrators**. An admin sees it but cannot change it. Other staff do not see it.

Your email must be confirmed before your password can add a passkey or an authenticator app.

## How to

### Add a passkey

**On the web**

1. At the foot of the menu, press your name.
2. Under **Passkeys**, type a **Name for this passkey**, for example "Work laptop".
3. If a box asks for **Your password** or an **Authenticator code**, type it. If you have a passkey already, your device asks for it instead.
4. Press **Add a passkey** and follow what your device asks.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **Signing in**, tap **Passkeys**.
3. Type your password or authenticator code if it asks.
4. Tap **Add a passkey on this phone** and use your fingerprint, face or screen lock.

**In chat**

You cannot add a passkey in chat.

**What happens next:** You see "Passkey added". Next time, choose **Sign in with email**, then **Sign in with a passkey**. You can have several. Add one on a second device, so that losing one phone does not lock you out.

**To undo it:** remove the passkey on the web.

### Remove a passkey

Do this when you lose or sell the phone or computer it is on.

**On the web**

1. At the foot of the menu, press your name.
2. Under **Passkeys**, find it by its name and press **Remove**.
3. Say yes to "Remove" and its name, then prove it is you if it asks.

**On the phone**

The phone shows your passkeys but cannot remove one. Use the web.

**In chat**

You cannot remove a passkey in chat.

**What happens next:** It no longer signs you in or approves anything. If it was your last one, **Only sign in with my passkey** turns off by itself.

**To undo it:** add a new passkey on that device.

### Set or change your PIN, or replace one you forgot

The PIN is 4 digits. It cannot be one digit repeated, or a run like 1234. **Never tell your PIN or a code to anybody, not even someone who says they are from Taskiem.** Taskiem never asks for it in a message.

You need a phone number on your account, or a passkey. You do not need the old PIN.

**On the web**

1. At the foot of the menu, press your name. Go to **Your PIN**.
2. Type the PIN twice.
3. Press **Send me a code**, type **The code we sent**, then press **Set PIN** or **Change PIN**. The code works for 10 minutes.
4. If you have a passkey, the button is **Set PIN with my passkey** or **Change PIN with my passkey**, and no code is needed. To use a code, press **Use a code to my phone instead**.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **Signing in**, tap **PIN**. If you have one already, tap **Change PIN**.
3. Type the PIN twice and tap **Send me a code**.
4. Type the code, then tap **Set your PIN** or **Save the new PIN**. If you have an authenticator app, you can tap **Use my code app** instead.

**In chat**

1. On WhatsApp, type `pin` to Taskiem. If you have no password, passkey, authenticator app or PIN yet, a form opens. Choose your PIN in it.
2. For everybody else, it tells you to use the app or the web. You cannot change a PIN in chat.

**What happens next:** You see "PIN saved. It can pay now." The old PIN stops working.

**To undo it:** set another one, or remove it.

### Remove your PIN

**On the web**

1. At the foot of the menu, press your name. Go to **Your PIN**.
2. Press **Remove** and say yes to "Remove your PIN?"

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**, then **PIN**.
2. Tap **Remove my PIN**, then **Remove PIN**. To keep it, tap **Keep it**.

**In chat**

You cannot remove a PIN in chat.

**What happens next:** The PIN no longer pays or approves on WhatsApp. Payments then need your passkey or your phone's fingerprint.

**To undo it:** set a PIN again, with a code to your phone or your passkey.

### Pay with your phone's fingerprint

You turn this on for each phone. The phone must have a fingerprint or face lock of its own.

**On the web**

You cannot turn it on or pay with it on the web. On **Account**, **Fingerprint on your phones** shows which phones have it.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **Signing in**, tap **Fingerprint**, then **Turn it on**.
3. Confirm with your PIN, a code to your phone, or your authenticator app.
4. Use your fingerprint or face when the phone asks.

**In chat**

You cannot use it in chat.

**What happens next:** You see "Paying by fingerprint is on for this phone". It pays up to ₦500,000 at a time and ₦1,000,000 a day. Bigger payments, a list of payments and an account that changed still need your passkey.

**To undo it:** on the same page, turn off **Pay with my fingerprint**, then tap **Turn off**.

### Stop a lost phone from paying by fingerprint

**On the web**

1. At the foot of the menu, press your name.
2. Under **Fingerprint on your phones**, find the phone and press **Remove**.
3. Say yes to "Stop paying by fingerprint on" and its name.

**On the phone**

1. On another phone, tap the **Chats** tab, the three dots, then **Settings**, then **Fingerprint**.
2. Under **Your phones**, tap **Remove** beside it, then **Remove phone**.

**In chat**

You cannot do this in chat.

**What happens next:** That phone can no longer pay by fingerprint. It is still signed in to Taskiem until you sign it out too.

**To undo it:** turn fingerprint on again, on that phone.

### Set up an authenticator app

You need this only when an approval asks for a code from an app. Install an authenticator app on your phone first, for example Google Authenticator.

**If you lose the phone with the app, you cannot take the authenticator off Taskiem yourself.** Keep the key somewhere safe when you set it up.

**On the web**

1. At the foot of the menu, press your name. Go to **Authenticator app**.
2. Type **Your password, to set up an authenticator** if it asks, and press **Set up an authenticator**.
3. Copy the **Key** into your authenticator app, or press **Open in authenticator app** if the app is on this phone.
4. Type the **Code from the app** and press **Confirm**.

**On the phone**

You cannot set it up in the phone app. Use the web.

**In chat**

You cannot set it up in chat.

**What happens next:** You see "Authenticator added". It works in this business only. In another business you set it up again.

**To undo it:** on the same place, type the **Current code, to remove it**, and press **Remove**.

### Sign in only with your passkey

**Read this first.** If you turn this on and lose your only passkey, your businesses do not open, and you cannot let yourself back in: an owner of your business must remove the lost passkey for you. Add passkeys on two devices first. If you signed in with a password or a code, Taskiem asks first, then signs you out, and you must sign in with the passkey.

**On the web**

1. At the foot of the menu, press your name.
2. Under **Only sign in with my passkey**, press **Turn on** and use your passkey.

**On the phone**

This is on the web only.

**In chat**

This is on the web only.

**What happens next:** Your password and your chat no longer sign you in. A code to your phone opens only **You**, not your businesses. Taskiem tells you in your chat and by email.

**To undo it:** sign in with your passkey, go to the same place, press **Turn off** and use your passkey.

## Every setting

### Only sign in with my passkey

- **What it does:** stops your password, your chat and codes from opening your businesses.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it holds from the next sign-in, in every business. If you had not used a passkey, Taskiem asks first, then signs you out.
- **Who can change it:** you, for yourself, once you have a passkey.
- **Where:** web only, **Account**.

### Sign in with WhatsApp or Telegram

- **What it does:** lets you sign in on the web with a code or a link sent to your chat, or with a code to your phone number.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, no code or link works to sign you in, not even a code to your number. You need your password or passkey. Make sure you have one first.
- **Who can change it:** you, for yourself.
- **Where:** web only, **Account**.

### Require passkeys for administrators

- **What it does:** makes every owner and administrator of the business sign in with a passkey.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** administrators without a passkey are asked to add one when they next sign in. Other staff sign in as before. If you had signed in with a password, Taskiem asks first, then signs you out.
- **Who can change it:** an owner who has a passkey of their own.
- **Where:** web only. In the menu, under **Settings**, choose **Secrets & settings**, then **Security**.

## Messages it sends

| When | Who gets it | How |
| --- | --- | --- |
| You ask for a code to set a PIN or turn on fingerprint | You | WhatsApp, or SMS |
| You turn **Only sign in with my passkey** on or off | You | Your linked chat, and your confirmed email, "Your Taskiem sign-in changed" |
| You add or remove a passkey or an authenticator, set a PIN, or turn on a fingerprint phone | You | Your linked chat, and your confirmed email. It says "Not you? Send sign out everywhere." |

On the web, an administrator with no passkey sees a bar at the top: "Add a passkey". Press **Set up a passkey**, or **Remind me later** to hide it for 30 days on that device.

## If something goes wrong

**You lost something**

| What you lost | What to do |
| --- | --- |
| The phone with your passkey | Sign in another way, then remove that passkey on the web. If your phone's maker keeps your passkeys, the same passkey may already be on your new phone. |
| Your only passkey, with **Only sign in with my passkey** on | No page lets you in to your businesses. Ask an owner of your business to open **Team**, then **Members & keys** on the web, and press **Remove passkeys** beside your name. Then sign in with your password or a code. If you are the only owner, or you are in another business too, ask Taskiem for help. |
| Your PIN | Set a new one with a code to your phone or your passkey. |
| Your phone number, and you need a new PIN | Change your number first, or use a passkey. |
| The phone with your authenticator app | If you kept the key, put it in the app on your new phone. If not, you cannot remove the old one. Use your passkey for approvals. |

**Passkeys**

| What you see | Why, and what to do |
| --- | --- |
| "This browser does not support passkeys." | Use another browser, or your phone. |
| "This phone cannot use passkeys" | It needs a screen lock, and Android 9 or later. |
| "confirm your email first, with the link we sent you (or ask for a new one), then try again" | Press **Send me a new link**, open the email, then try again. |
| "It has been more than 10 minutes since you signed in." | You have no other proof yet. Press **Sign in again**. In the app, sign out and sign in. Then add it. |
| "sign in with your passkey" | Your account or your business allows only a passkey. Press **Sign in with a passkey**. |
| "administrators sign in with a passkey: add one to continue" | The owner requires it. Add a passkey now to go on. The phone app shows the page for it by itself: add one, then sign in with it. |
| "this passkey may have been copied; sign in another way and remove it" | Sign in with your password, remove that passkey and add a new one. |
| "Add a passkey of your own first, on your Account page." | An owner needs one before requiring them of others. |

**PIN**

| What you see | Why, and what to do |
| --- | --- |
| "Choose a PIN that is not one digit repeated or a run like 1234." | Choose another. |
| "That code is not right, or it has expired. Ask for a new one." | Press **Send the code again** and use the newest code. |
| "To set a PIN, add your phone number above" or "Add your phone first" | Your account has no number. Add one, or use a passkey on the web. |
| Your PIN is locked | Five wrong PINs lock it for 15 minutes. Wait, then try again. If you forgot it, set a new PIN. |
| "PINs are now 4 digits, so your old PIN was removed. Set a new one." | An old 6-digit PIN no longer works. Set a new one. |

**Authenticator app**

| What you see | Why, and what to do |
| --- | --- |
| "that code is not right; check the time on your device" | Set your phone's time to automatic and use the newest code. |
| "that authenticator code is not right, or was already used" | Each code works once. Wait for the next one. |
| "too many wrong authenticator codes; try again in 15 minutes" | Five wrong codes in 15 minutes. Wait 15 minutes. |

## What it does not do

- A PIN never signs you in, and an authenticator code never pays.
- The phone cannot remove a passkey, set up an authenticator app, or change **Only sign in with my passkey**.
- An owner cannot see or set a staff member's PIN, passkey or authenticator.
- Taskiem has no list of backup codes to print.
- No screen lets you change the amounts a PIN or a fingerprint can pay.

## Questions people ask

**Which one should I set up first?**
A passkey, on two devices if you can. Then a PIN for small payments.

**Is a passkey the same as my password?**
No. There is nothing to remember or type. Your own device checks your fingerprint, face or screen lock.

**Is the PIN the one for my phone or my bank card?**
No. It is a PIN you choose for Taskiem only. Use a different one from your card's.

**My cashier forgot her PIN. Can I reset it?**
No, only she can. She sets a new one with a code to her own phone.

**Does app lock use my Taskiem PIN?**
No. App lock uses the phone's own fingerprint, face or PIN.

**Must every business of mine have its own passkey?**
No. One passkey works in all of them.

## Related

- Your account (`settings/your-account`): change your number, email and password.
- Proving it's you (`settings/proving-its-you`): what a new phone asks for.
- Signing in and out (`settings/signing-in`): every way in, step by step.
- App lock and phones (`settings/app-lock-and-phones`): lock the app, and sign out a lost phone.
- Paying with PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): paying from your own wallet.
- Pay someone (`paying/pay-someone`): how a payment is confirmed.
- What staff may pay (`paying/what-staff-may-pay`): when the owner's OK is needed.
