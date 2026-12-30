---
id: settings/app-lock-and-phones
title: App lock and phones
area: settings
also_called: [lock the app, fingerprint to open the app, app is locked, Taskiem is locked, unlock, my phones, devices, signed in phones, sign out my old phone, lost phone, stolen phone, sign out everywhere, log out all devices]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [mobile/lib/app/lock.dart, mobile/lib/screens/settings_more.dart, mobile/lib/screens/signed_in.dart, mobile/lib/voice/voice_sign_out.dart, api/devices.go, api/chat_signin.go, api/password.go, api/personal.go, web/src/App.tsx, web/src/auth.tsx]
verified: aa743961c
---

# App lock and phones

## What it is

**App lock** makes the phone app ask for your fingerprint, face or phone PIN before it opens. It keeps your business private when you leave your phone on a counter.

**Your phones** lists the phones where you are signed in to the app, and lets you sign one out. If you lost a phone, you can also sign out of everything at once.

## When to use it

- Other people pick up your phone, or your children play with it.
- You lost your phone, or it was stolen.
- You sold or gave away your old phone.
- You signed in on somebody else's phone or computer and forgot to sign out.

## Words you will see

- **App lock**: Taskiem asks for the phone's own lock when it opens. It is not your Taskiem PIN.
- **Taskiem is locked**: the page you see until you unlock it.
- **Here**: the phone you are holding.
- **Last used**: when Taskiem was last open on that phone.
- **Sign out everywhere**: ends Taskiem on every phone and computer at once.

## Where to find it

- **Web:** app lock and the list of phones are not on the web. To sign out everywhere from a computer, open **Chat** in the menu, then **Taskiem**, and type it there.
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. **App lock** is under **This phone**. **Your phones** is under **Signing in**. You must be in a business, not on **You**.
- **Chat:** type `sign out everywhere` to Taskiem.

## Who can use it

Everybody, for their own phones, whatever their role. An owner cannot see or sign out a staff member's phones. To stop a staff member who left, remove them from the business.

App lock needs a fingerprint, face, pattern or PIN on the phone itself.

**Your phones** is not shown while you are on **You**. Somebody with no business does not have it.

## How to

### Turn on app lock

**On the web**

App lock is only in the phone app. On a computer, sign out when you leave it.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **This phone**, turn on **App lock**.
3. Unlock with your fingerprint, face or phone PIN.
4. To choose when it locks, tap the words **App lock**, then choose **Immediately**, **After 1 minute** or **After 30 minutes**.

**In chat**

You cannot turn on app lock in chat.

**What happens next:** Next time you open Taskiem you see "Taskiem is locked". Tap **Unlock** and use your fingerprint, face or phone PIN. Taskiem still asks for your passkey or PIN when you pay.

**To undo it:** turn off **App lock** in the same place. It asks you to unlock first.

### Sign out a phone you lost or sold

Signing it out stops anybody from using Taskiem on it. It does not lock or erase the phone.

**On the web**

**If your SIM is gone too, change your number first,** while this computer is still signed in (press your name, then **Change number**). That signs out every other phone and computer.

The web has no list of phones. If you still have your number, sign out everywhere:

1. In the menu, choose **Chat**, then **Taskiem**.
2. Type `sign out everywhere` and press **Yes**.
3. Sign in again on this computer.

**On the phone**

1. On another phone where you are signed in, tap the **Chats** tab, the three dots, then **Settings**.
2. Under **Signing in**, tap **Your phones**.
3. Find the phone and tap **Sign out**. **It signs out at the first tap, with no question.**

If the lost phone is not in the list, do not think it is signed out. A phone that was last open on **You** does not show. Sign out everywhere instead.

**In chat**

Type `sign out everywhere` to Taskiem on WhatsApp or Telegram, then tap **Yes**.

**What happens next:** The phone asks to sign in again when it is next used, and gets no more notifications. If the phone paid by fingerprint, or had a passkey, remove those too. If the SIM is gone, change your number.

**To undo it:** sign in on that phone again.

### Sign out everywhere

This signs you out of Taskiem on every computer and phone, the one you are using too. Know your password, or have your number with you, before you do it.

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Type `sign out everywhere`.
3. Press **Yes**.

**On the phone**

1. In a business, open your chat with **Taskiem**.
2. Type `sign out everywhere` and tap **Yes**.

**In chat**

1. Type `sign out everywhere` to Taskiem on WhatsApp, Telegram or Slack.
2. Tap **Yes**. To keep everything as it is, tap **No**.

**What happens next:** It answers "Signed out of the web everywhere", with the number. Phones are signed out too. Your chat on WhatsApp, Telegram or Slack goes on as before. If your phone with WhatsApp was stolen, unlink that WhatsApp in **Account** as well.

**To undo it:** sign in again on each one.

### Sign out of the phone or computer you are using

**On the web**

1. Press **Sign out** at the foot of the menu.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. At the bottom, tap **Sign out of this phone**.

**In chat**

There is no way to sign out only one phone or computer in chat.

**What happens next:** You must sign in to use Taskiem there again. If you spoke to Taskiem and a recording has not been sent yet, the phone asks "Sign out anyway?" because the recording goes when you sign out. Tap **Stay signed in** to keep it, connect to the internet, then sign out.

**To undo it:** sign in again.

## Every setting

### App lock

- **What it does:** asks for the phone's own fingerprint, face or PIN when Taskiem opens. It also hides what Taskiem shows in the phone's list of open apps, on an iPhone and on Android 13 or later.
- **Choices:** **Off**, **Immediately**, **After 1 minute**, **After 30 minutes**. The time counts from when you leave the app.
- **Starts as:** **Off**. When you turn on the switch, it is **Immediately**.
- **When you change it:** it holds at once, on this phone only. Every change asks you to unlock first.
- **Who can change it:** whoever can unlock this phone.
- **Where:** phone only. **Settings**, under **This phone**.

## Messages it sends

Nothing is sent. Nobody is told when you turn on app lock, sign out a phone, or sign out everywhere.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "This phone has no lock of its own" and "Set a screen lock on this phone first: a fingerprint, face or PIN." | Set a screen lock in your phone's own settings, then turn on app lock. |
| "Taskiem is locked" and your finger does not work | Use the phone's PIN or pattern. |
| App lock is on, but the app opens without asking | You came back before the time you chose, or somebody took the lock off the phone itself. |
| You only came back from choosing a photo or a file, and it did not ask | That is right. Taking a photo or choosing a file does not lock the app. |
| "That phone could not be signed out. Try again." | Try again, or sign out everywhere. |
| **Your phones** is not in **Settings** | You are on **You**. Choose a business first. |
| The lost phone is not in the list | It may have been last open on **You**, or it is a computer. Sign out everywhere. |
| Your phone asks you to sign in again and you did not sign out | You had not used it for 30 days, 180 days passed since you signed in, you changed your password or number, or somebody signed it out. |
| The web asks you to sign in again | A browser stays signed in for 12 hours. |
| "You were not signed in on the web anywhere." | Nothing was left to sign out. |

## What it does not do

- It does not find, lock or erase a lost phone.
- App lock does not lock Taskiem in a browser.
- App lock does not use your Taskiem PIN.
- **Your phones** does not list computers or browsers.
- An owner cannot turn on app lock for the staff.

## Questions people ask

**My phone was stolen. What do I do first?**
If the SIM is gone too, change your number first, from a phone or computer that is still signed in. That signs out every other one. If you still have your number, sign out everywhere, from a computer or from WhatsApp. Then remove the phone's passkey and fingerprint.

**Somebody has my phone and it is not locked. Can they pay?**
A payment asks for your passkey, your PIN or your fingerprint. Sign the phone out at once all the same, because they can read your chats and orders.

**Is app lock the same as my PIN for paying?**
No. App lock uses the phone's own lock. The PIN for paying is one you set in Taskiem.

**I signed in on a cyber café computer. How do I sign out from here?**
Sign out everywhere. A browser also ends by itself after 12 hours.

**My cashier left with the shop's phone. Can I sign it out?**
Not from here if she signed in with her own account. Remove her from the business, and it closes to her. If the phone uses your account, sign it out in **Your phones**.

**Will I lose anything when I sign out?**
Your orders, chats and money are safe. Only a voice recording that was not sent yet is lost, and the phone warns you.

## Related

- Your account (`settings/your-account`): change your number, and get in after you lost your phone.
- Passkeys and codes (`settings/passkeys-and-codes`): remove a lost phone's passkey and fingerprint.
- Proving it's you (`settings/proving-its-you`): what your new phone asks for.
- Link your WhatsApp (`settings/link-whatsapp`): unlink a WhatsApp number.
- Notifications (`settings/notifications`): which devices tell you things.
