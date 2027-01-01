---
id: settings/signing-in
title: Signing in and out
area: settings
also_called: [log in, login, sign in, log out, logout, sign out, cannot sign in, can't log in, locked out, OTP, code, sign-in code, sign in with WhatsApp, sign in with Telegram, passkey sign in, single sign-on, SSO, web link, sign out everywhere, sign out of all devices, Install the app, invalid email or password]
for: [person, owner, staff, customer, family]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/WayIn.tsx, web/src/pages/Login.tsx, web/src/pages/SignInLink.tsx, web/src/pages/Reissued.tsx, web/src/pages/AccountRecovery.tsx, web/src/pages/You.tsx, web/src/pages/PersonChats.tsx, web/src/App.tsx, web/src/auth.tsx, web/src/install.ts, web/src/lib/signout.ts, web/src/lib/phone.ts, mobile/lib/screens/welcome.dart, mobile/lib/screens/sign_in.dart, mobile/lib/screens/signed_in.dart, mobile/lib/screens/you.dart, mobile/lib/voice/voice_sign_out.dart, mobile/lib/app/auth.dart, mobile/lib/app/passkey.dart, api/auth.go, api/phone_signin.go, api/chat_signin.go, api/chat_doors.go, api/chat_actions.go, api/devices.go, api/passkeys.go, api/passkey_rule.go, api/reissued.go, api/ops_recovery.go, api/app_signup.go, engine/whatsapp/templates.go, api/sso.go, engine/lang/messages/en.json]
verified: 5f690ee3e
---

# Signing in and out

## What it is

Signing in tells Taskiem who you are, so it can open your chats and your businesses. There are several ways in. Use any one that your account has:

| Way in | You need | Web | Phone app |
| --- | --- | --- | --- |
| A code to your phone number | The phone that has your number | Yes | Yes |
| Email and password | An email and a password on your account | Yes | Yes |
| A passkey | A passkey you made before | Yes | Yes |
| A code on WhatsApp or Telegram | A chat linked to your account | Yes | Yes |
| A link from your chat | A chat linked to your account | Yes | No |
| Your company's own sign-in | A company that set it up | Yes | No |

You have one account, and you use it for every business you are in. You do not sign in to each business.

## When to use it

- You got a new phone or a new computer.
- Taskiem asks who you are again. A web browser signs you out 12 hours after you signed in. The phone app keeps you in until you have not used it for 30 days, or for 180 days at the most.
- You used somebody else's phone or a shared computer, and want to sign out.
- You think somebody else is in your account, and want to sign out everywhere.

## Words you will see

- **Code**: six digits sent to you. It works for 10 minutes.
- **Passkey**: your phone's or computer's fingerprint, face or screen lock, used in place of a password.
- **Linked chat**: your own WhatsApp or Telegram chat with Taskiem, joined to your account.
- **Single sign-on**: signing in with the account your company gave you. Most businesses do not have this.
- **You**: your own side of Taskiem, away from any business.

## Where to find it

- **Web:** open Taskiem in your browser. **Welcome to Taskiem** opens. For the other ways, press **Sign in with email**. To sign out of a business, go to the bottom of the menu and press **Sign out**. On **You**, press **Settings** and go down to **Signing out**.
- **Phone:** open the app. **Welcome to Taskiem** opens. For the other ways, tap **Sign in with email**. To sign out, tap the **Chats** tab, then the three dots, then **Settings**. The button is at the bottom.
- **Chat:** in your linked chat with Taskiem on WhatsApp or Telegram, send `sign in` or `sign out everywhere`.

## Who can use it

Everybody with a Taskiem account, whatever their role. Owners, admins, cashiers and customers sign in the same way.

Codes on WhatsApp, SMS and Telegram, passkeys and single sign-on may not be on yet for everybody. A business can also ask its owners and admins to sign in only with a passkey.

A gate worker, a sales person and a school family see only their own screens after signing in. That is right.

## How to

### Sign in with your phone number

**On the web**

1. On **Welcome to Taskiem**, type **Your phone number** and press **Continue**.
2. A code comes to your WhatsApp, or by SMS if the number has no WhatsApp.
3. Type the **6-digit code** and press **Continue**. Never give this code to anybody, not even somebody who says they are from Taskiem.

If the code does not come, press **Send by SMS instead**, or **Send a new code** after 60 seconds.

**On the phone**

1. On **Welcome to Taskiem**, type **Your phone number** and tap **Continue**.
2. Type the 6 digits and tap **Continue**.

**In chat**

The code comes to you in WhatsApp, but you type it on the web or in the app.

**What happens next:** **You** opens. If this phone or browser is new, your businesses show a lock with "New device: prove it's you to open it". Press **Prove it's you**. The page Proving it's you explains it.

**To undo it:** sign out.

### Sign in with your email and password

**On the web**

1. On **Welcome to Taskiem**, press **Sign in with email**.
2. Type your **Email** and **Password**.
3. Press **Sign in**. If you forgot the password, press **Forgot password?**.

**On the phone**

1. On **Welcome to Taskiem**, tap **Sign in with email**.
2. Type your **Email** and **Password** and tap **Sign in**.

**In chat**

You cannot sign in with a password in chat. Never type your password in a chat.

**What happens next:** the business you use opens. If you are in no business, **You** opens.

**To undo it:** sign out.

### Sign in with a passkey

You must have added a passkey before. The page Passkeys and codes explains how.

**On the web**

1. On **Welcome to Taskiem**, press **Sign in with email**.
2. Press **Sign in with a passkey**.
3. Use your fingerprint, face or screen lock when your device asks.

**On the phone**

1. On **Welcome to Taskiem**, tap **Sign in with email**.
2. Tap the round **Passkey** button and use your fingerprint, face or screen lock.

**In chat**

You cannot use a passkey in chat.

**What happens next:** your business opens. No password is asked.

**To undo it:** sign out.

### Sign in with a code on WhatsApp or Telegram

This is for a chat you linked to your account, or an account you made in chat.

**On the web**

1. On **Welcome to Taskiem**, press **Sign in with email**, then **Sign in with WhatsApp or Telegram**.
2. Type your **Phone number** and press **Send me a code**.
3. Taskiem says "If a Taskiem account can sign in with this number, a code is on its way to it on WhatsApp or Telegram.", and when no code comes. It says this for every number, so it does not prove that a code was sent.
4. Type the **Code** from your chat and press **Sign in**.

**On the phone**

1. Tap **Sign in with email**, then the round **WhatsApp** or **Telegram** button.
2. Type your **Phone number** and tap **Send me a code**.
3. Type the code and tap **Sign in**.

**In chat**

Taskiem sends the code there. Read it and type it on the web or in the app. Do not send it to anybody.

**What happens next:** you are in. Taskiem tells you in the chat: "You signed in to Taskiem on the web with your chat", with the browser you used. If your email is confirmed, you also get "New sign-in to Taskiem" there. If it was not you, send `sign out everywhere` in the chat.

**To undo it:** sign out.

### Get a link that signs you in on the web

**On the web**

1. Ask for the link in your chat, with the steps below.
2. Open it. The page **Sign in to Taskiem** says "You asked for this link in your chat with Taskiem. It works once."
3. Press **Sign in**.

**On the phone**

The link does not sign you in to the app. It opens your phone's browser. In the app, use your phone number.

**In chat**

1. In your linked chat with Taskiem, send `sign in`. You can also send `log in` or `web link`. In the menu, it is **Your account**, then **Sign in on the web**.
2. Taskiem answers with the link. Open it yourself. Do not send it to anybody: whoever opens it first is signed in as you.

**What happens next:** the link works once, for 10 minutes. You can ask for 3 in an hour. Taskiem tells you in the chat that you signed in.

**To undo it:** a link you did not use stops by itself after 10 minutes.

### Sign in with your company's own account

Only for a business that has set up single sign-on. If you do not know what this is, you do not need it.

**On the web**

1. On **Welcome to Taskiem**, press **Sign in with email** and type your work **Email**.
2. Press **Continue with single sign-on**, when it shows.
3. Sign in on your company's page. It brings you back to Taskiem.

An owner whose company sign-in is not working can press **Owner? Use your password**.

**On the phone**

The app does not have this. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the company's business opens. Your other businesses may ask you to sign in another way.

**To undo it:** sign out.

### Sign out

**On the web**

1. In a business, go to the bottom of the menu and press **Sign out**.
2. On **You**, press **Settings**, go down to **Signing out** and press **Sign out**. In a chat with a business, it is also in the menu of the chat. There it asks "Sign out of Taskiem?".

Wait until you see **Welcome to Taskiem**. If you see **Not signed out yet**, the internet is off and the next person can still open your account. Press **Try again** when you are back online.

**On the phone**

1. Tap the **Chats** tab, then the three dots, then **Settings**.
2. Go to the bottom. In a business, tap **Sign out of this phone**. On **You**, tap **Sign out**.
3. If voice recordings have not been sent, the app asks "Sign out anyway?" They are lost if you go on. To keep them, tap **Stay signed in** and connect to the internet first.

**In chat**

A chat has no sign out. To stop a chat from acting for you, unlink it on your account page.

**What happens next:** only this browser or phone is signed out. What the app kept of your business on this phone is removed. Your chats, orders and money are safe on Taskiem.

**To undo it:** sign in again.

### Sign out everywhere

Use this when a phone is lost or you think somebody else is in your account.

**On the web**

There is no button for this. If you have no linked chat, change your password on your account page: it signs out all the others.

**On the phone**

There is no button for all at once. In **Settings**, tap **Your phones** and tap **Sign out** beside each phone you do not have.

**In chat**

1. In your linked chat with Taskiem, send `sign out everywhere`.
2. Taskiem asks "This signs you out of Taskiem on every computer and phone, and you will have to sign in again on each." Press **Yes**, or **No** to leave it.

**What happens next:** Taskiem says how many were signed out. You must sign in again on your own phone too. Your chat goes on as before.

**To undo it:** sign in again where you want to be.

### Say that a number you have not used for long is still yours

Phone networks give a number that nobody uses to a new person. So if your account was not used for a long time, Taskiem asks before it opens it on a new phone or browser: "Is this a new number for you?"

**On the web**

1. Sign in with your phone number and the code.
2. At "Is this a new number for you?", press **No, it's still mine**. Do not press **Yes, it's new to me** if the account is yours: that makes a new, empty account, and your number leaves the old one. The page says so under the button.
3. Prove it's you another way, such as a link to your email.

**On the phone**

1. Sign in with your phone number and the code.
2. At the same question, tap **No, it's still mine**.
3. Prove it's you another way.

**In chat**

You cannot answer this in chat.

**What happens next:** your account opens, with your chats and orders. If it has no other way to prove it's you, you read "We can't open it yet", and it stays shut. If you are still signed in on your old phone, your chats are there: open **Settings**, then **Help**, and ask a person at Taskiem to help you. If not, ask somebody who uses Taskiem to write there for you, with your number.

**To undo it:** if you pressed **Yes, it's new to me** by mistake, sign in to the old account with its email and password or its passkey. If its email is confirmed, Taskiem also sent a link there: the email is called "Your Taskiem account and its phone number".

### Take back an account whose number went to somebody else

When somebody new has your old number and says it is new to them, your account is kept apart. If your email is confirmed, you get an email called "Your Taskiem account and its phone number". It says until which day the account is kept. Signing in to it another way, such as with a passkey, takes it back too. **If you do nothing, the account and its chats are deleted after that day.**

**On the web**

1. Open the link in the email.
2. Press **Take my account back**.
3. You read "Your account is back". Press **Add your number** and add the number you use now.

**On the phone**

Open the link in the email. It opens in your phone's browser, and the steps are the same.

**In chat**

You cannot do this in chat.

**What happens next:** you are signed in to your old account. The new person keeps the number and has an account of their own. They never see your chats.

**To undo it:** there is nothing to undo. The link works once.

### Say yes to getting your account back, or stop it

This is for an account that a person at Taskiem is giving back with a new number, because every way in was lost. Two kinds of link are sent:

- An SMS to the new number: "you asked us to open your account with this number. Say yes here, or it does not happen".
- A message to the contacts the account already has: "Someone asked to get back into your Taskiem account".

**On the web**

1. If you asked for it, open the link in the SMS. Under "Is it you?", press **Yes, I asked for this**.
2. If you did not ask for it, open the link you got. Under "Did you lose your phone?", press **It was not me, stop it**. Do it at once.

**On the phone**

Open the link. It opens in your phone's browser, and the steps are the same.

**In chat**

If the message came to your linked chat, open the link in it. You cannot answer by typing.

**What happens next:** after yes, the page shows the day and time your account opens with the new number. Do not start a new account with that number before then. After a stop, the account does not go to the other number. It stays locked, so nobody can sign in to it.

**To undo it:** after yes, press **I did not ask for this** on the same page. After a stop, write to a person at Taskiem to open the account again.

### Put Taskiem on your screen like an app

This opens the web page of Taskiem from your home screen or your computer. It is not the app from the Play Store or App Store.

**On the web**

1. Sign in and open your business.
2. At the bottom of the menu, press **Install the app**. It only shows in browsers that can do it, such as Chrome.
3. Agree when the browser asks.

On an iPhone, open Taskiem in Safari, tap the Share button, then **Add to Home Screen**.

**On the phone**

If you have the Taskiem app, you do not need this.

**In chat**

You cannot do this in chat.

**What happens next:** the Taskiem icon opens it from now on. You still sign in the same way.

**To undo it:** remove the icon the way you remove any app.

## Every setting

There is nothing to set up here. Two choices on your account page change how you sign in: signing in with WhatsApp or Telegram, on or off, and signing in only with your passkey. The pages Your account and Passkeys and codes explain them.

## Messages it sends

| Message | Goes to | When |
| --- | --- | --- |
| Your sign-in code | Your WhatsApp, SMS or Telegram | You ask for a code. At most 5 in an hour |
| The code to sign up, on WhatsApp or by SMS | The number you typed | You make an account with your phone number |
| "Your Taskiem account and its phone number" | Your email, if it is confirmed | Somebody new has your old number and said it is new to them |
| "Someone asked to get back into your Taskiem account" | Your linked chats, your email and your old number | A person at Taskiem is giving the account a new number |
| "Taskiem: you asked us to open your account with this number" | The new number, by SMS | The same |
| "Open this link to sign in to Taskiem on the web." | Your linked chat | You send `sign in` |
| "You signed in to Taskiem on the web with your chat" and the browser. "Not you? Send sign out everywhere." | Your linked chat | You sign in with a chat code or a chat link |
| "New sign-in to Taskiem" | Your email, if it is confirmed | You sign in with a chat code or a chat link |
| "Signed out everywhere, on the web and on phones" and how many | Your linked chat | You press **Yes** after `sign out everywhere` |

When you sign in with a code to your number on a phone or computer that is new to your account, Taskiem tells you in your linked chat and by email. Nothing is sent when you sign in with a password or a passkey. Your business is not told when you sign in.

## If something goes wrong

| What you see | What it means, and what to do |
| --- | --- |
| No code comes on WhatsApp or by SMS | Check the number. Press **Send by SMS instead**. If you changed your number, sign in with your email, a passkey or a link from your chat, and change the number on your account page. |
| "If a Taskiem account can sign in with this number, a code is on its way to it on WhatsApp or Telegram.", but no code comes | The number may not be on a linked chat, the chat may have been linked less than 24 hours ago, or your account signs in another way only. Press **Use your phone number instead**, or use your email. |
| "That code is not right. Check it, or ask for a new one." or "That code is not right, or it has expired. Ask for a new one." | Use the newest code, within 10 minutes. |
| "Too many tries. Wait an hour and try again." | Five wrong codes, or more than 5 codes asked for in one hour. Wait, or press **Sign in with email** and use another way. If you only typed a wrong password many times in the app, waiting one minute is enough. |
| "invalid email or password" | One of the two is wrong, or this account has no password. Check for a space or a capital letter. If you signed up with your phone number, press **Use your phone number instead**. Or press **Forgot password?**. |
| "too many login attempts" | Wait a minute and try again. |
| "sign in with your passkey" | Your account, or your business, only lets you in with a passkey. Press **Sign in with a passkey** on a device that has it. |
| "This phone has no passkey for Taskiem. Sign in another way, then add one in Settings." | The passkey is on another device. Use another way. |
| "This phone cannot use passkeys (it needs a screen lock, and Android 9 or later). Use another way." | Set a screen lock on the phone, or use another way. |
| "The passkey did not work. Try again, or use another way." or "that passkey response is not valid here; try again" | Try once more. If it was removed from your account, use another way. |
| "We can't open it yet" after you sign in with your number | The account was not used for a long time, and it has nothing else to prove it is yours. If you are still signed in on your old phone, your chats are there. If not, ask somebody to write to a person at Taskiem for you, under **Help**. |
| "This sign-in has expired. Ask for a new code." | You waited too long at the question. Ask for a new code and answer again. |
| "This link does not work any more. Use the last one we sent you." | It is about getting an account back. A newer link was sent. Open the newest message. |
| "This link has been used or has expired." on **Take your account back** | You used it already, so your account is back, or the day passed. Sign in to your account with your email or a passkey. |
| "This link has been used or has expired." on **Sign in to Taskiem** | Send `sign in` in your chat for a new one, or press **Sign in another way**. |
| "This chat was linked to your account less than 24 hours ago, so it cannot send a sign-in or password link yet." | This keeps your account safe. Sign in with your phone number or your email today. |
| "I have sent you several sign-in links in the last hour. …" after `sign in` | You asked for 3 links in the last hour. Open the newest one, wait an hour, or use another way in. |
| "Signing in with WhatsApp or Telegram is off for you" | You turned it off. Use your phone number, or your email and password. You can turn it on again on your account page. |
| "Signing in with a code to your phone is turned off for this account. Sign in with your email instead." | Press **Sign in with email** and use your password or your passkey. |
| "this organisation signs in with single sign-on" | Your company lets you in only through its own sign-in. On the web, press **Sign in with email**, type your work email and press **Continue with single sign-on**. The app cannot do this. |
| "Your organisation signs in with its own company account" | Open the link and use your work account. |
| "You are not a member of this organisation in Taskiem. Ask your administrator." | Your company's sign-in worked, but nobody added you to the business. Ask an owner or an admin there. |
| "This sign-in is not for your email domain." | Use your work email, not your own. |
| "Single sign-on did not complete. Try again, or ask your administrator." | Start again from **Sign in with email**. If it goes on, tell the person who looks after your company's accounts. |
| "Owners cannot use this single sign-on until an owner approves it. Sign in with your password or passkey." | Use your password or passkey. |
| "This account can't sign in. Contact Taskiem." | The account has been stopped. Trying again does not help. Ask somebody in your business to write to a person at Taskiem for you, under **Help** in the web menu. |
| "You were signed out. Sign in again to carry on." | Your time ended, or you were signed out from another device. Sign in again. |
| Your business is not there after you sign in | You may be on **You**. Press the name at the top and choose the business. If it is not in the list, you may have used another number, or you were removed. Ask the owner. |
| The app says "You’re offline. Check your connection and try again." | Turn on your data or Wi-Fi. |

If you have lost every way in (no phone number, no email, no passkey, no linked chat), nobody in your business can sign in for you or give you a code. If it is a business you work for, the owner can add your new number as a new account.

A person at Taskiem can give you your old account back with a new number. This is slow on purpose, to keep thieves out. You show who you are, more than once, and never with a code, a PIN or a password. Every contact the account has is told and can stop it. It opens 3 days later, once you say yes from a link on the new number. You then set your password, PIN and linked chats again. Ask somebody in your business to write for you under **Help** in the web menu, and to say how to reach you.

## What it does not do

- It does not keep a browser signed in for more than 12 hours.
- It does not tell you when somebody signs in with your password or a passkey. It does tell you when your number is used to sign in on a new device.
- It does not show a list of the browsers you are signed in on. The app shows your phones.
- There is no button for `sign out everywhere` on the web or in the app.
- Your company's own sign-in does not work in the app.
- Your PIN does not sign you in.

## Questions people ask

**Is there a separate password for each business?** No. One account opens all your businesses.

**Can my staff use my account on the counter?** No. Give each person their own account. Then the records show who did what, and you can remove one person without changing your own password.

**I signed out by mistake. Did I lose anything?** No. Sign in again. Only voice recordings that were not sent yet are lost, and the app asks you first.

**My phone was stolen. What do I do first?** If a computer or another phone is still signed in, use it now. If the SIM went with the phone, change your number there: that signs out everything else. If you still have the number, type `sign out everywhere` in the **Taskiem** chat there. If nothing is signed in, sign in on another phone or computer with your email and password, or a passkey. If you have only your number, put it on a new SIM first.

**Can I be signed in on my phone and my computer together?** Yes. One does not sign out the other. Signing in again on the same phone replaces the one before it.

**The code came but I did not ask for it.** Do nothing, and do not give it to anybody. Without the code nobody gets in with it.

## Related

- Making your account (`settings/signing-up`): if you have none yet.
- Forgotten or new password (`settings/forgotten-password`): choosing or changing a password.
- Proving it's you (`settings/proving-its-you`): opening your businesses on a new phone.
- Passkeys and codes (`settings/passkeys-and-codes`): adding a passkey, and signing in only with it.
- Your account (`settings/your-account`): your number, your email and your linked chats.
- App lock and phones (`settings/app-lock-and-phones`): signing one phone out.
- Switching between businesses (`settings/switching`): going from one business to another.
- Your company's own sign-in (`settings/single-sign-on`): for the person who sets it up for a company.
- Link your WhatsApp (`settings/link-whatsapp`): joining your chat to your account.
- Members and roles (`team/members-and-roles`): adding or removing a person.
- Talk to a person at Taskiem (`you/talk-to-a-person`): getting an account back when every way in is lost.
