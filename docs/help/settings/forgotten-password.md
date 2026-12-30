---
id: settings/forgotten-password
title: Forgotten or new password
area: settings
also_called: [forgot password, forgotten password, reset password, reset your password, change password, new password, set a password, choose a password, password link, lost password, password not working, reset link]
for: [person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Password.tsx, web/src/pages/Account.tsx, web/src/pages/SignInWay.tsx, web/src/pages/ChatDoors.tsx, mobile/lib/screens/forgot_password.dart, mobile/lib/screens/sign_in_way.dart, mobile/lib/screens/you.dart, api/password.go, api/chat_signin.go, api/chat_doors.go, api/passkeys.go, api/personal.go, engine/lang/messages/en.json]
verified: aa743961c
---

# Forgotten or new password

## What it is

Your password is one way to sign in, together with your email. This page is for when you forgot it, want to change it, or have an account with no password and want one.

The password is yours, not your business's. It opens every business you are in. Changing it changes nothing in the business.

You may not need a password. If you still have your phone number, sign in with a code: on **Welcome to Taskiem**, type **Your phone number** and press **Continue**.

## When to use it

- You forgot your password.
- You think somebody else knows it.
- You made your account with your phone number or in a chat, and want to sign in with a password too.

## Words you will see

- **Reset**: choosing a new password without the old one.
- **Link**: Taskiem sends a link to your email or your chat. The page to choose the password opens from it.
- **Current password**: the one you use now.
- **Passkey**: your fingerprint, face or screen lock, used in place of a password.

## Where to find it

- **Web, when you cannot sign in:** on **Welcome to Taskiem**, press **Sign in with email**, then **Forgot password?**.
- **Web, when you are signed in:** in your business, press your name at the bottom of the menu. **Account** opens. Go down to **Password**, or **Set a password**.
- **Phone:** on **Welcome to Taskiem**, tap **Sign in with email**, then **Forgot password?**. The app has no place to change a password when you are signed in.
- **Chat:** in your linked chat with Taskiem on WhatsApp or Telegram, send `password`.

## Who can use it

Everybody, for their own password only. An owner or an admin cannot see or change a staff member's password.

- **If your account has no password**, **Forgot password?** sends nothing. Use your phone number, or the chat.
- **If your company signs in its own way** (single sign-on), you have no Taskiem password.
- **If you are in no business**, you cannot set a password. Sign in with your phone number.

Email, WhatsApp and Telegram may not be on yet for everybody.

## How to

### Choose a new password when you forgot it

**On the web**

1. On **Welcome to Taskiem**, press **Sign in with email**, then **Forgot password?**.
2. On **Reset your password**, type your **Email** and press **Email me a link**.
3. Taskiem says "If that email belongs to an account that signs in with a password, a link to reset it is on its way." It says this for every email, so it does not prove that one was sent.
4. Open the email "Reset your Taskiem password" and press the link. It works once, for 30 minutes.
5. On **Choose a new password**, type it in **New password** and in **New password again**. Use at least 12 characters. A short sentence is easy to remember.
6. Press **Set password**, then **Sign in**, and sign in with it.

**On the phone**

1. On **Welcome to Taskiem**, tap **Sign in with email**, then **Forgot password?**.
2. Type your **Email** and tap **Email me a link**.
3. **Check your email** opens. Tap **Open your email app** and tap the link, on this same phone. It opens the app.
4. On **Choose a new password**, type it twice and tap **Save the new password**.
5. **Password saved** opens. Sign in with the new password.

If the email did not come, tap **Send it again**. Only the newest link works.

**In chat**

See "Get a password link in your chat" on this page.

**What happens next:** you are signed out on every phone and computer. Nobody who was in with the old password stays in. Taskiem sends "Your Taskiem password was changed" to your email.

**To undo it:** the old password does not come back. You can choose another one at any time.

### Get a password link in your chat

Use this when you have WhatsApp or Telegram linked to your account. It also works to set a first password.

**On the web**

Ask for the link in the chat, then open it. **Choose a new password** opens in your browser.

**On the phone**

Do this in WhatsApp or Telegram, then sign in to the app with the new password.

**In chat**

1. In your linked chat with Taskiem, on WhatsApp or Telegram, send `password`. The Taskiem chat on the web or in the app gives no link.
2. Taskiem answers with a link. It works once, for an hour. Do not send it to anybody.
3. Open it, type the new password twice and press **Set password**.
4. Sign in with your email and that password. Taskiem shows the last part of your email in the chat, to remind you which one.

If you have no email on your account, Taskiem asks you to send `email` and your address first, such as `email halima@example.com`. Open the link in that email, then send `password` again.

**What happens next:** you are signed out everywhere on the web and in the app. Your chat goes on as before.

**To undo it:** the old password does not come back.

### Change your password when you know it

**On the web**

1. In your business, press your name at the bottom of the menu. **Account** opens.
2. Go down to **Password**. Type your **Current password**.
3. Type the new one in **New password** and **New password again**. The button works only when the two are the same and long enough.
4. Press **Change password**.

**On the phone**

The app cannot change it. Do it on the web. Or sign out, and use **Forgot password?**.

**In chat**

Send `password` in your linked chat, and open the link.

**What happens next:** you see "Password saved. Your other sessions are signed out." You stay signed in here. All other phones and computers must sign in again. Taskiem tells you by email.

**To undo it:** change it again.

### Set a first password

Use this when your account was made with your phone number or in a chat.

**On the web**

1. Sign in with your phone number and open your business.
2. If **Add a way to sign in on a new phone** opens, go to **Set a password** there. If not, press your name at the bottom of the menu and go to **Set a password** in **Account**.
3. Type the password twice and press **Set password**.
4. If you have a passkey or an authenticator app, Taskiem asks you to confirm with it.

Do this within 10 minutes of signing in. After that Taskiem asks you to sign in once more. Press **Sign in again**, sign in, then come back and set it at once.

**On the phone**

1. Sign in with your phone number and open your business.
2. On **Add a way to sign in on a new phone**, choose the password, type it twice and save it.

If that screen does not show, set the password on the web.

**In chat**

Send `password` in your linked chat. Your account needs a confirmed email first.

**What happens next:** the password can prove it is you when you use a new phone. To sign in with an email and a password, you also need an email on your account.

**To undo it:** a password cannot be taken off again. You can change it.

## Every setting

### Your password

- **What it does:** signs you in with your email. It is also asked before some changes to your account, such as adding a passkey.
- **Choices:** 12 to 1024 characters. It cannot be your email.
- **Starts as:** the one you chose when you signed up with an email. An account made with a phone number or in chat has none.
- **When you change it:** every other phone and computer is signed out.
- **Who can change it:** only you.
- **Where:** **Account** on the web, the link in your email, or the link in your chat.

## Messages it sends

| Message | Goes to | When |
| --- | --- | --- |
| "Reset your Taskiem password", with a link for 30 minutes | Your email | You press **Email me a link** and the account has a password |
| "Signing in to Taskiem" | Your confirmed email | You press **Email me a link**, but your account has no password to reset. It says how you sign in instead |
| "Open this link to choose your password. It works once, for an hour; keep it to yourself" | Your linked chat | You send `password` |
| "Your Taskiem password was changed" | Your email | Each time the password is set or changed |

Your business is not told.

## If something goes wrong

| What you see | What it means, and what to do |
| --- | --- |
| No reset email comes | Look in the spam folder. Check that you typed the email of your account. If you never confirmed that email, nothing is sent: press **Use your phone number instead** on the sign-in page. After 5 tries, wait: more emails come slowly. |
| "this reset link is not valid: it may have expired or been used. Ask for a new one." | It is older than 30 minutes, was used, or a newer one was sent. Ask for a new one and open the newest email. |
| "This page needs the link from your email. Ask for a new one if it does not work." | You opened the page without the link. Press the link in the email itself. If it was cut, press **Ask for a new link**. |
| "At least 12 characters." | Make the password longer. |
| "The two passwords differ." on the web, or "The two are not the same." in the app | Type both again. |
| "a password needs 12 to 1024 characters and must not be your email" | Choose another one. |
| "your current password is not right" | Type the old one again. If you do not know it, sign out and use **Forgot password?**. |
| "It has been more than 10 minutes since you signed in." | Press **Sign in again**. In the app, sign out and sign in. Then set it at once. |
| "you sign in with single sign-on: there is no Taskiem password to set" | Use your company's own sign-in. Its password is changed at your company. |
| "this is your own side: switch to a business for this" | You are on **You**. Open a business first, then go to **Account**. |
| "Signing in with WhatsApp or Telegram is off for you, so this chat sends no password link." | Use **Forgot password?** with your email. |
| "Your email is not confirmed yet, so this chat cannot send a password link." | Send `email` and your address, open the link in the email, and send `password` again. |
| "To sign in with a password you need an email first" | Send `email` and your address. Or send `sign in` for a link that signs you in now. |
| "This chat was linked to your account less than 24 hours ago, so it cannot send a sign-in or password link yet." | Use your email, your phone number, or wait until tomorrow. |
| "You are sending messages too quickly." after `password` | You asked for more than 3 links. Wait 10 minutes. |
| The new password does not work | Check the email you type with it. On an account with no email, a password does not sign you in: use your phone number. |
| "Enter the email you sign in with." | Type your email first, in the app. |

If you forgot the password and also lost that email, use your phone number, a passkey, or `sign in` in your linked chat. A confirmed email cannot be changed, so from then on sign in with your number or a passkey, not the email.

## What it does not do

- It does not show you your old password. Nobody can see it, Taskiem too.
- It does not sign you in by itself. After you choose the password, sign in with it.
- An owner cannot reset a staff member's password. The staff member does it.
- It does not change your PIN.
- The app cannot change a password while you are signed in.

## Questions people ask

**Somebody from Taskiem asked for my password. Is that right?** No. Never give your password, a code or a link to anybody, Taskiem included.

**I got a reset email but I did not ask for it.** Do nothing. Your password stays as it is.

**Do my staff have to sign in again when I change my password?** No. Only you are signed out on your other devices.

**Can I use my phone number with my password?** No. The password goes with your email. The phone number goes with a code.

**My cashier forgot his password. Can I change it for him?** No. He can press **Forgot password?**, or sign in with his phone number.

**Does resetting the password remove my passkey?** Not for an email you have confirmed. If the email was never confirmed, the first reset takes off passkeys, authenticator codes and API keys that were made before it. Add them again.

## Related

- Signing in and out (`settings/signing-in`): the other ways in.
- Your account (`settings/your-account`): your email and your phone number.
- Passkeys and codes (`settings/passkeys-and-codes`): signing in without a password.
- Proving it's you (`settings/proving-its-you`): what a password does on a new phone.
- Making your account (`settings/signing-up`): the first password.
- Link your WhatsApp (`settings/link-whatsapp`): so that the chat can help you.
- Your company's own sign-in (`settings/single-sign-on`): when your company signs you in.
