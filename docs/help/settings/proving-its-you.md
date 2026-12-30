---
id: settings/proving-its-you
title: Proving it's you
area: settings
also_called: [prove it's you, your businesses are locked, new device, new phone, businesses not opening, second proof, add a way to sign in on a new phone, confirm it is you, the link has not been opened yet, one more way in, two step check]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone]
sources: [web/src/pages/Switch.tsx, web/src/pages/SignInWay.tsx, web/src/pages/You.tsx, web/src/pages/Account.tsx, web/src/pages/ChangeNumber.tsx, web/src/lib/phone.ts, mobile/lib/screens/second_proof.dart, mobile/lib/screens/sign_in_way.dart, mobile/lib/screens/switcher.dart, mobile/lib/screens/settings_more.dart, mobile/lib/screens/you.dart, api/second_proof.go, api/personal.go, api/passkeys.go, api/phone_signin.go, api/chat_signin.go]
verified: aa743961c
---

# Proving it's you

## What it is

When you sign in with a code on a phone or computer that is new to your account, Taskiem asks for one more proof before your businesses open. It takes your passkey, a link sent to your email, or your password.

It is there because a phone number can move to somebody else. A lost SIM, or a number the network gives away, should not open your business.

You do it once on each phone or browser.

## When to use it

- You signed in on a new phone and your businesses say "New device".
- You see "your businesses are locked until you prove it's you".
- Taskiem asks you to add a way to sign in on a new phone.
- Taskiem asks for your password before it adds a passkey or links a chat.

## Words you will see

- **New device**: a phone or browser where you have not proved it is you. The same computer is new again in another browser.
- **Prove it's you**: the page that asks for one more proof.
- **Locked**: the business is safe and nothing is lost. It opens after the proof.
- **A way to sign in on a new phone**: an email, a password or a passkey on your account.
- **You**: your own side of Taskiem. Your own chats and orders open there without the extra proof.

## Where to find it

- **Web:** it shows by itself on **You** after you sign in. Press **Prove it's you**, or press the name of the business. Later, press the name at the top of the menu and choose the business.
- **Phone:** it shows by itself on **You**, under **Chats**. Tap **Prove it's you**. Or tap the three dots, **Switch to You or a business**, then the business.
- **Chat:** it is not in chat. A chat already linked to your account keeps working.

To add a way before you need one:

- **Web:** at the foot of the menu, press your name. Add your email, a password or a passkey there.
- **Phone:** tap **Add a way** on the reminder "Add a way to sign in on a new phone", in **Settings**. The reminder goes when you have one. For passkeys, use **Settings**, **Passkeys**.

## Who can use it

Everybody who is in a business, whatever their role. Somebody with no business is not asked when they sign in.

You prove yourself with your own email, password or passkey. An owner cannot do it for a staff member.

You are not asked when you sign in with your email and password, or with a passkey. Those are proof already.

Codes by WhatsApp or SMS, and emails, may not be on yet for every business.

## How to

### Open your businesses on a new phone or computer

**On the web**

1. Sign in with your phone number and the code.
2. On **You**, press **Prove it's you**, or press the business under **Your businesses**.
3. Choose one:
   - **Use your passkey**, and follow what your device asks.
   - **Email me a link**. Open the email **in this same browser**, press the link, then come back and press **I've opened the link**.
   - Type **Your password** and press **Confirm with my password**.

**On the phone**

1. Sign in with your phone number and the code.
2. On **You**, tap **Prove it's you**, or choose the business after **Switch to You or a business**.
3. Choose one:
   - **Use your passkey**.
   - **Email me a link**. Open the email on this phone, tap the link, then come back and tap **I've opened the link**.
   - Type **Your password** and tap **Confirm with my password**.

You see only the ways your account has. **Not now** closes the page, and your businesses stay locked.

**What happens next:** The business opens. This phone or browser is not asked again, unless you do not use it for 90 days or you change your number from another device.

**To undo it:** sign out of that phone or browser.

### Add a way to sign in on a new phone

If a code to your number is your only way in, losing the number can lock you out for good. Add another way today. **A password or a passkey is best**, because it also lets you in without the number. An email alone does not: it only proves a new device after a code to your number.

If your account is new, Taskiem asks for this before your business opens, and you cannot skip it.

**On the web**

1. At the foot of the menu, press your name.
2. Choose one:
   - Under **Add your email**, type your email, press **Send the link** and open the link in the email.
   - Under **Set a password**, type a password of at least 12 characters twice and press **Set password**.
   - Under **Passkeys**, type a name and press **Add a passkey**.

**On the phone**

1. On the reminder, tap **Add a way**. The page is called **Sign in on a new phone**.
2. Tap **Add an email**, **Set a password** or **Add a passkey**, and follow the steps.

If you do not see the reminder, you have a way already. To add a password later, use the web.

**What happens next:** On the phone you see "Done. You can sign in on a new phone with it." The phone or browser you are on counts as proved.

**To undo it:** you can remove a passkey and change a password on the web. An email you have confirmed cannot be changed.

### Get in when this device cannot use your passkey

This is for somebody whose only other way is a passkey, on a phone or browser that cannot use it. The page says "Your passkey can't be used in this browser", "You have no other way to prove it's you on this device" or "No other way on this phone".

**On the web**

1. Go to a phone or computer that can use your passkey, and sign in there.
2. On the web there, press your name at the foot of the menu and set a password. Use your passkey when it asks.
3. Confirm your email too, if you have not. A password counts only with a confirmed email.
4. Come back to the new device, press **Prove it's you** and type the password.

**On the phone**

1. Set a password on the web first, on a device that can use your passkey.
2. Come back to the new phone, tap **Prove it's you** and type the password.

**What happens next:** Your businesses open on the new device.

**To undo it:** there is nothing to undo.

If no device of yours can use the passkey any more, no page can let you in to your businesses. You can still use the chats and orders on **You**.

### Confirm it's you before a change

Taskiem asks for proof again when you add or remove a passkey, set up an authenticator app, or link a chat.

**On the web**

1. Give what the box asks: your passkey, an **Authenticator code**, or **Your password**.
2. If you have none, Taskiem lets you do it only within 10 minutes of signing in.

**On the phone**

1. On the same kind of page, type your password or the code from your authenticator app, or use your passkey.

**What happens next:** the change is made. It is asked again next time.

**To undo it:** undo the change itself, on the same page.

## Every setting

There is nothing to set. You cannot turn the extra proof off, and an owner cannot turn it off for the staff.

## Messages it sends

| When | Who gets it | How |
| --- | --- | --- |
| You press **Email me a link** | Your own email | "Confirm it is you signing in to Taskiem". It names the browser or phone that asked. |

If you get that email and it was not you, do not press the link. Without it, they cannot open your businesses. Someone may have your number, so change it, and change your password if somebody else may know it.

Your employer and your staff are not told that you signed in on a new device. You cannot turn the email off.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "You signed in on a new device, so your businesses are locked until you prove it's you." | Press **Prove it's you**. Nothing is lost. |
| "The link has not been opened yet. Open it from the email, then try again." | Open the email and press the link, then press **I've opened the link**. |
| "Open this link in the browser where you asked for it." | You opened it in another browser or on another phone. Copy the link into the browser where you are signing in. |
| "This link has been used, has expired, or was asked for on another device. Open it on the device you are signing in on, or ask for a new one." | It works once, for 15 minutes, on the device that asked. Press **Email me a link** again. |
| "We have sent you several links. Wait an hour, then ask again." | Three links an hour. Wait, or use your password. |
| The email does not come | Look in spam. The page shows the start and end of the address it went to. If that address is wrong or closed, use your password or passkey. |
| "That password is not right." | Type it again. To choose a new one, sign out and use **Forgot password?** on the email sign-in page. |
| "Your passkey can't be used in this browser." | Use another browser, or the device your passkey is on. |
| "You have no other way to prove it's you on this device" or "No other way on this phone" | Your only way is a passkey this device cannot use. Set a password on the web, on a device that can use it. |
| "this is a new device: prove it is you another way first (a passkey, a link to your email or your password)" | You tried to change how you sign in, move your own money, or delete your account, before the proof. Prove it first. |
| "Opens with your passkey" under a business | That business, or your own setting, allows only a passkey. An email link or password does not open it. |
| "confirm your email first, with the link we sent you (or ask for a new one), then try again" | Your password counts only after your email is confirmed. Press **Send me a new link**. |
| "It has been more than 10 minutes since you signed in." | You have no other proof yet. Press **Sign in again**. In the app, sign out and sign in. Then add it at once. |
| "too many attempts" or "too many login attempts" | Wait some minutes, then try again. |

## What it does not do

- It does not take your PIN. A PIN pays and approves; it never signs you in.
- It does not take a second code to your phone.
- It does not lock your own chats and orders on **You**. But sending or withdrawing money from your own wallet, changing its daily limit or bank account, and setting a PIN wait for the proof.
- It cannot be done in chat, or by somebody else for you.

## Questions people ask

**Is my business gone?**
No. It is locked on this phone only. It opens when you prove it's you.

**Why does it ask when I typed the right code?**
The code shows that you hold the number today. It does not show that you are the same person who had it before.

**I lost my phone and have a new one with the same number. What will I need?**
The code, and then your email, password or passkey. If you added none of them, Taskiem asks you to add one.

**Will it ask every time?**
No. Once for each phone or browser. It asks again on one you have not used for 90 days.

**Do my cashiers have to do this too?**
Yes, each with their own email, password or passkey, when they use a new phone.

**The person who has my old number signed in. Can they see my business?**
Not without your email, your password or your passkey. Change your number at once.

## Related

- Your account (`settings/your-account`): change your number, add an email or password, and what to do when you lost your number.
- Passkeys and codes (`settings/passkeys-and-codes`): add a passkey.
- Signing in and out (`settings/signing-in`): every way to sign in.
- Forgotten or new password (`settings/forgotten-password`): get a new password.
- App lock and phones (`settings/app-lock-and-phones`): sign out a lost phone.
- Switching between businesses (`settings/switching`): move between You and your businesses.
