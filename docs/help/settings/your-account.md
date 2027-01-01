---
id: settings/your-account
title: Your account
area: settings
also_called: [my account, account page, my profile, change my number, change my phone number, new sim, lost my number, lost my phone, add my email, change my email, change my name, change my photo, change password, set a password, dark mode, light mode, close my account, delete my account]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Account.tsx, web/src/pages/ChangeNumber.tsx, web/src/pages/WayIn.tsx, web/src/pages/Password.tsx, web/src/pages/You.tsx, web/src/pages/YouAccount.tsx, web/src/lib/phone.ts, web/src/lib/youaccount.ts, web/src/App.tsx, mobile/lib/screens/you.dart, mobile/lib/screens/you_account.dart, mobile/lib/screens/signed_in.dart, mobile/lib/screens/settings_more.dart, mobile/lib/screens/sign_in_way.dart, api/phone_signin.go, api/password.go, api/chat_doors.go, api/chat_signin.go, api/person_account.go, api/personal.go, api/chat_actions.go]
verified: 5f690ee3e
---

# Your account

## What it is

Your account is you on Taskiem: your name, phone number, email, password and photo. You have one account, and you use it in every business you work in.

Changing something here changes it for you everywhere. It does not change your business's name, number or profile.

## When to use it

- You have a new phone number, or you lost your SIM.
- You signed up with your number and want to add an email or a password.
- You want to change your password.
- You want to add or change your photo.
- You want Taskiem in dark or light colours.
- You no longer want an account on Taskiem.

## Words you will see

- **Account**: the page on the web with your number, password and other ways to sign in.
- **You**: your own side of Taskiem, away from any business. Your name, email and photo are there.
- **Old number**: the number on your account now.
- **Prove it's you**: Taskiem asks for something else that only you have, because this phone or computer is new to your account.
- **Confirmed email**: an email whose link you opened. Until then it does not count as yours.

## Where to find it

**Your number and password**

- **Web:** at the foot of the menu, press your own name. The page is called **Account**. On a wide screen its parts, such as **Phone**, **WhatsApp** and **Passkeys**, are listed at the left: press one to go to it.
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. Your name, email and role are at the top. **Change number** is under **Signing in**. There is no place to change your password on the phone.
- **Chat:** type `email` to Taskiem to see or add your email. Type `password` on WhatsApp or Telegram for a link to choose a new password.

**Your name, email, photo, and deleting your account**

- **Web:** press the name of your business at the top of the menu and choose **You**. Then press **Settings**. If you have no business, you are on **You** already.
- **Phone:** in a business, tap the **Chats** tab, the three dots, then **Switch to You or a business**, then **You**. Tap the three dots, then **Settings**.
- **Chat:** none of these can be done in chat.

## Who can use it

Everybody with an account, whatever their role. You can only change your own. An owner cannot change a staff member's number, email or password.

Somebody with no business, who is only on **You**, can change their number and photo. They cannot add an email, a password or a passkey until they start or join a business.

If you sign in with your company's own sign-in page, there is no Taskiem password to change.

Codes by WhatsApp or SMS, and emails, may not be on yet for every business.

## How to

### Change your number, or add one

Do this while you can still sign in. Your chats, orders and businesses stay with you.

After it, every other phone and computer you are signed in on is signed out.

**On the web**

1. At the foot of the menu, press your name.
2. Under **Phone**, press **Change number**. If you have none, press **Add a phone**.
3. Type the **New phone number** and press **Send a code**.
4. If Taskiem asks "Do you still have your old number?", press **Yes, send it a code**, or **No, prove it's me another way**. It asks only when you signed in with a code on a phone or computer that is new to your account.
5. Type the 6-digit code sent to your new number. If a code went to your old number too, type that one as well.
6. Press **Confirm the new number** if it does not go on by itself.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **Signing in**, tap **Change number**, or **Add a phone**.
3. Type the **New phone number** and tap **Go on**.
4. If it asks whether you still have your old number, tap **Yes, send it a code**, or **No, prove it another way**.
5. Type the code, or both codes, and tap **Confirm the new number**.

**In chat**

You cannot change your number in chat. Use the web or the phone app.

**What happens next:** You see "Your number is now", with the new number. You sign in with the new one from now on. The code works for 10 minutes. Never give a code to anybody, not even someone who says they are from Taskiem.

**If you linked WhatsApp on the old number, it moves to the new one by itself.** The old number can no longer use your business's chat with Taskiem. If the new number is already another account's WhatsApp, yours is unlinked instead, and the page says so.

Taskiem tells you in your linked chat and by email, so you know at once if somebody else did it. Your staff and customers are not told. Tell them yourself.

**To undo it:** change it back the same way. You need the old SIM, because a code goes to that number.

### Get back in when you lost your phone or your number

What you can do depends on what you still have. You do not need the old phone itself, only a way in.

| What you still have | What to do |
| --- | --- |
| Your number, on a new phone | Sign in with a code. Taskiem may ask you to prove it's you another way before your businesses open. |
| A phone or computer still signed in | Change your number there now, before you sign out. |
| Your email and password | On the sign-in page, choose **Sign in with email**. Then change your number. |
| Your email, but you forgot the password you set | Use **Forgot password?** on the email sign-in page. Then sign in with email and change your number. |
| A passkey on another phone or computer | There, choose **Sign in with email**, then **Sign in with a passkey**. Then change your number. |
| WhatsApp or Telegram that you linked, still open | Send `password` to Taskiem there for a link to choose a new password. Your email must be confirmed. |
| Only an email, and you never set a password | The email does not let you in alone. You need your number back first. |
| None of these | Ask your network to put your old number on a new SIM, then sign in with a code. If they can't, ask somebody who uses Taskiem to write to a person at Taskiem for you, under **Help** in their **Settings**. |

**On the web**

1. Open Taskiem and choose **Sign in with email**.
2. Sign in with your password or passkey.
3. Press your name at the foot of the menu, then **Change number**. Only your new number gets a code.

**On the phone**

1. On the new phone, open the app and sign in with your email.
2. Tap the **Chats** tab, the three dots, then **Settings**.
3. Tap **Change number**.

**In chat**

A new WhatsApp number does not know you. Sign in on the web or the phone app first, then link it.

**What happens next:** When you change your number, every other phone and computer is signed out, the lost one too, and your WhatsApp with Taskiem moves to the new number.

**To undo it:** there is nothing to undo.

**To be safe before it happens,** set a password or add a passkey today, as well as an email.

### Add your email

You can do this when your account has no email. **A confirmed email cannot be changed later**, so use one you will keep.

**On the web**

1. At the foot of the menu, press your name.
2. Under **Add your email**, type your **Email** and press **Send the link**.
3. Open the email "Confirm your email for Taskiem" and open its link.

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**.
2. Under **Add your email**, at the top, type your **Email** and tap **Send the link**.
3. Open the link in the email. It opens on the web.

**In chat**

Type `email` and your address to Taskiem, for example `email ngozi@example.com`. Then open the link in the email.

**What happens next:** The link works once, for 24 hours. When you open it, the page says it is your account's email now. Until then nothing changes.

**To undo it:** do not open the link. After you open it, it cannot be undone.

### Change your password, or set one

**On the web**

1. At the foot of the menu, press your name.
2. Under **Password**, type your **Current password**, then the **New password**, twice. If you have no password yet, the part is called **Set a password** and does not ask for a current one.
3. Press **Change password** or **Set password**.

**On the phone**

You cannot change a password on the phone. Use the web, or send `password` on WhatsApp or Telegram. A new account that has no other way to sign in is offered **Set a password** when it starts.

**In chat**

1. On WhatsApp or Telegram, from a chat linked to your account, send `password`.
2. Open the link and choose your password. The link works once, for an hour. Do not send it to anyone.

In the Taskiem chat on the web or in the app, the link does not work. Use **Account** on the web instead.

**What happens next:** You see "Password saved. Your other sessions are signed out." Every other phone and computer must sign in again. Taskiem emails you "Your Taskiem password was changed".

**To undo it:** change it again.

### See your name, email and role

**On the web**

1. Your name and role are at the foot of the menu.
2. For your email, press the name of your business at the top of the menu, choose **You**, then **Settings**. An email that you have not confirmed says "(not confirmed yet)".

**On the phone**

1. Tap the **Chats** tab, the three dots, then **Settings**. They are at the top.

**In chat**

Type `email` to see a confirmed email. Your name and role do not show in chat.

**What happens next:** nothing changes. You cannot change your name yourself.

**To undo it:** there is nothing to undo.

### Add, change or remove your photo

Your contacts see your photo. Businesses never see it.

**On the web**

1. Press the name of your business at the top of the menu and choose **You**, then **Settings**.
2. Beside **Photo**, press **Add a photo** or **Change photo**. Choose a JPEG, PNG or WebP photo of at most 10 MB.
3. To take it off, press **Remove photo**.

**On the phone**

1. On **You**, tap the three dots, then **Settings**.
2. Under your name, tap **Add a photo**, **Change photo** or **Remove**.

**In chat**

You cannot change your photo in chat.

**What happens next:** the new photo shows to your contacts. Nobody is told.

**To undo it:** choose the old photo again. Taskiem does not keep it.

### Delete your account

**This cannot be undone.** Your chats, contacts, saved addresses, saved things, photo, PIN and passkeys go for good.

First, three things must be true:

- You own no business. Make somebody else the owner, then ask them to remove you. There is no button that closes a business.
- You work in no business. Ask the owner to remove you.
- Your own Taskiem wallet is empty. Withdraw the money to your bank and wait until it arrives.

**On the web**

1. On **You**, press **Settings**, then **Delete account** at the bottom.
2. Under **Confirm it's you**, choose a code to your phone, your passkey or your password.
3. Tick **I understand my account is deleted for good**.
4. Press **Delete my account**. To stop, press **Keep my account**.

**On the phone**

1. On **You**, tap the three dots, then **Settings**, then **Delete your account** at the bottom.
2. Under **Confirm it is you**, choose a code, **Use my passkey** or **Use my password**.
3. Tap **Delete my account**. It asks once more. Tap **Delete my account** again, or **Keep my account**.

**In chat**

You cannot delete your account in chat.

**What happens next:** You are signed out everywhere. Each business you chatted with is told only "This customer left Taskiem". Businesses keep their own records of your orders and invoices.

**To undo it:** it cannot be undone. You can start a new account at any time, with nothing in it.

## Every setting

### Appearance

- **What it does:** shows Taskiem in light or dark colours.
- **Choices:** on the web, **Light**, **Dark** or **Match this device**. On the phone, **Light**, **Dark** or **Automatic**. The last one follows your device.
- **Starts as:** **Match this device** on the web, **Automatic** on the phone.
- **When you change it:** it changes at once, only on this browser or this phone. Other people see no change.
- **Who can change it:** everybody, for themselves.
- **Where:** on the web, press your name, then **Appearance**. On the phone, the **Chats** tab, the three dots, **Settings**, then **Appearance** under **This phone**.

## Messages it sends

| When | Who gets it | How |
| --- | --- | --- |
| You change your number | Your new number, and your old one when it is needed | A 6-digit code on WhatsApp, or by SMS when you press **Send by SMS instead** |
| You add an email | That address | An email, "Confirm your email for Taskiem" |
| Your password is changed | Your email | An email, "Your Taskiem password was changed" |
| Your number is changed | You | A message in your linked chat and an email. The old number is told too |
| You delete your account | Businesses you chatted with | A line in the chat, "This customer left Taskiem" |

You cannot turn these off.

## If something goes wrong

**Your number**

| What you see | Why, and what to do |
| --- | --- |
| "That doesn't look like a phone number." | Type a Nigerian number starting with 0. For another country, start with + and its code. |
| "That is your phone number already." | The number is on your account now. Nothing needs changing. |
| "That number belongs to another account." | Someone, maybe you, has another account with it. Sign in to that account and change its number first, or use a different number. |
| "That code is not right. Check it, or ask for a new one." | Use the newest code. Each new code replaces the one before. |
| "That code has expired: ask for a new one." | More than 10 minutes passed. Ask for a new code. |
| "Too many tries. Wait an hour and try again." | Five wrong codes, or five codes asked for in an hour. Wait an hour. |
| The code does not come | Check that WhatsApp works on that number, then press **Send by SMS instead**. |
| It asks for a code to the old number, and you do not have it | Choose **No, prove it's me another way**. If you see no way there, use a phone or computer where you are signed in already. |

**Your email**

| What you see | Why, and what to do |
| --- | --- |
| "No email yet. You can add one once you start or join a business." | On **You** alone you cannot add an email. |
| "your account's email is confirmed already" | It cannot be changed. |
| "Your account's email is …", and that a confirmed email cannot be changed yet | This is the chat's answer. If the email is not confirmed yet, type `email` and the right address. |
| "a link was sent a moment ago: check your inbox, or try again in a while" | Three links were sent. After that you can ask once every 20 minutes. Look in spam too. |
| "… belongs to another Taskiem account; use another email" | The address is on another account. Use a different one. |
| You typed your email wrongly when you signed up | If it is not confirmed yet, open **Account** on the web and type the right one under **Your email is not confirmed**. On the phone, open **Settings**, tap **Confirm your email**, and type the right one. Or type `email` and the right address to Taskiem in chat. |

**Your password**

| What you see | Why, and what to do |
| --- | --- |
| "your current password is not right" | Type it again. If you forgot it, use **Forgot password?** on the email sign-in page. |
| "At least 12 characters." | Use a longer password. |
| "The two passwords differ." | Type the same one in both boxes. |
| "Your email is not confirmed yet, so this chat cannot send a password link." | Send `email` and your address, open the link in the email, then send `password` again. |
| "This page needs the link from your email." | The link came from the Taskiem chat on the web or in the app. Change your password in **Account** instead. |
| There is no **Password** part | You sign in with your company's own sign-in page. |

**Deleting your account**

| What you see | Why, and what to do |
| --- | --- |
| "You own a business on Taskiem" | Make another person its owner, ask them to remove you, then try again. |
| "You are part of a business on Taskiem" | Ask its owner to remove you. |
| "Your Taskiem wallet holds money…" | Withdraw it to your bank first. |
| "A withdrawal from your Taskiem wallet has not finished yet…" | Wait for it to finish. |
| "We could not see what your Taskiem wallet holds just now. Try again in a minute." | Try again. Nothing was deleted. |

**Your photo**

| What you see | Why, and what to do |
| --- | --- |
| "Choose a JPEG, PNG or WebP photo." | The file is another kind. |
| "That photo is too big. Choose one of at most 10 MB." | Choose a smaller photo. |

## What it does not do

- You cannot change your own name.
- You cannot change an email once it is confirmed.
- You cannot change your password on the phone, or your number in chat.
- You cannot put two numbers on one account, or one number on two accounts.
- You cannot join two accounts into one.
- An owner cannot do any of this for a staff member.

## Questions people ask

**I lost my SIM. Will I lose my shop?**
No. Your business stays. Sign in with your email and password, or a passkey, and change your number. If you have only the number, get it back from your network first.

**Will my customers see my new number?**
Changing your account's number does not change the number on your shop or invoices. Your business's number is in its profile.

**Does my old number stop working at once?**
Yes, for signing in and for your chat with Taskiem on WhatsApp.

**Can I use my number for two accounts?**
No. One number belongs to one account. One account can be in many businesses.

**If I leave a business, do I lose my account?**
No. Your account is yours. You stay on **You**.

**How do I change my business's name?**
That is the business's profile, not your account.

## Related

- Passkeys and codes (`settings/passkeys-and-codes`): add a passkey, an authenticator app or a PIN.
- Proving it's you (`settings/proving-its-you`): why a new phone asks for more than a code.
- Signing in and out (`settings/signing-in`): every way to sign in.
- Forgotten or new password (`settings/forgotten-password`): choose a new one when you are signed out.
- Link your WhatsApp (`settings/link-whatsapp`): link or unlink your WhatsApp number.
- App lock and phones (`settings/app-lock-and-phones`): sign out a lost phone.
- Business profile (`settings/business-profile`): your business's own name, number and email.
- Your account on You (`you/your-account`): the rest of your own settings.
- Delete your account (`you/delete-your-account`): what goes, step by step.
