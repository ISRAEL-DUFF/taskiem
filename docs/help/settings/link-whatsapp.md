---
id: settings/link-whatsapp
title: Link your WhatsApp
area: settings
also_called: [connect WhatsApp, WhatsApp number, add my WhatsApp, use Taskiem on WhatsApp, link code, 6-digit code, WhatsApp linking code, unlink WhatsApp, change WhatsApp number, lost phone, new SIM, resting, quiet for 90 days, "This chat was quiet for 90 days", "This number is not linked to a Taskiem account", link your chat, email to link my chat, I use Taskiem]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer, sales]
who_can_change: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer, sales]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Account.tsx, web/src/pages/ChatDoors.tsx, web/src/pages/Desk.tsx, web/src/App.tsx, web/src/lib/areas.ts, mobile/lib/screens/settings_more.dart, mobile/lib/screens/signed_in.dart, api/whatsapp.go, api/whatsapp_chat.go, api/chat_doors.go, api/chat_dormant.go, api/chat_signup.go, api/chat_invites.go, api/chat_signin.go, api/passkeys.go, engine/db/migrations/00035_whatsapp_identity.sql, engine/db/migrations/00272_chat_review_fixes.sql, engine/lang/messages/en.json]
verified: 5f690ee3e
---

# Link your WhatsApp

## What it is

Link your WhatsApp number, and you can work with Taskiem from WhatsApp. You write to Taskiem's number, and it knows it is you. You can record a sale, see your orders or approve a request there.

The link is yours, not the business's. It works for every business you are in, and what you may do in each one stays the same.

This is not the number your customers write to. That is Your business's own WhatsApp number.

## When to use it

- You are on WhatsApp all day and want to record sales there.
- You want requests and new orders to reach you on WhatsApp.
- You changed your number, or lost the phone.
- Taskiem says "This chat was quiet for 90 days".

## Words you will see

- **Linked**: your number is joined to your account and works.
- **Not linked**: no number is joined to your account.
- **Resting**: the number was quiet for 90 days, so Taskiem stopped using it until you link it again.
- **The code**: 6 digits that Taskiem sends to the number, to prove it is yours.
- **Unlink**: take the number off your account.
- **PIN**: 4 digits you may set to approve on WhatsApp and to pay small amounts. It is not the code.

## Where to find it

- **Web:** press your name at the foot of the menu. On **Account**, go to **WhatsApp**. If you only work on the **Desk**, it is there, under "Get your orders in your chat".
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. Under **Chats you work from**, tap **WhatsApp**.
- **Chat:** write `hi` to Taskiem on WhatsApp and tap **I use Taskiem**.

## Who can use it

Everybody who works in a business, for their own number. No role is needed. An owner cannot link or unlink a number for somebody else.

WhatsApp may not be on yet for everybody. Until it is, **WhatsApp** does not show on **Account** or in **Settings**.

You may be linked already. If you started your business in WhatsApp, or joined a business from an invitation in WhatsApp, that number is linked.

## How to

### Link your number with a code

You need the phone that has this WhatsApp near you. Your email must be confirmed first.

**On the web**

1. Press your name at the foot of the menu, and go to **WhatsApp**.
2. Type the number in **Your WhatsApp number**, such as +2348012345678. 08012345678 works too.
3. Type your password, or the code from your authenticator app if you use one. If you have a passkey, your device asks for it.
4. Press **Send a code**. Taskiem sends 6 digits to that number on WhatsApp.
5. Type the code and press **Link**.

**On the phone**

1. Open **Settings** from the three dots in **Chats**, and tap **WhatsApp**.
2. Type **Your WhatsApp number**, then your password or authenticator code.
3. Tap **Send a code**.
4. Type the code under **The code we sent** and tap **Link**.

If a passkey is the only way you have to prove it is you, the phone says "This needs your passkey. Do it on the web, where Taskiem asks for it."

**In chat**

Start on the web or the phone, as far as **Send a code**. Then, in WhatsApp, send the 6 digits back to Taskiem, with no other words. Taskiem answers "This number is now linked to your Taskiem account." This does not work for a number that is resting: type the code on the page instead.

**What happens next:** you see "WhatsApp linked". Send `help` to Taskiem on WhatsApp to see what you can do. The code works for 10 minutes. Never give it to anybody, Taskiem included: whoever types it joins your WhatsApp to their account.

**To undo it:** press **Unlink** in the same place.

### Link from WhatsApp, with an email

Use this when you have WhatsApp in your hand and an email on your account. You finish on the web.

**On the web**

1. In WhatsApp, write `hi` to Taskiem and tap **I use Taskiem**.
2. Send the email you sign in to Taskiem with.
3. Open the email called "Link your chat to Taskiem" and press the link. If you are not signed in, sign in first.
4. **Link your chat** opens. Check that the number on it is yours.
5. Type your password if it asks, and press **Link this chat**.

**On the phone**

The phone app has no page for this. The link opens in your phone's browser, where the steps are the same.

**In chat**

You start in WhatsApp, but you cannot finish there. The email is what proves the account is yours.

**What happens next:** Taskiem writes "Done: this chat is linked to your Taskiem account" in WhatsApp. It also tells your email, and your linked Telegram if you have one. For the first 24 hours this chat cannot send you a link to sign in or to choose a password.

**To undo it:** go to **WhatsApp** on **Account** and press **Unlink**.

### Say no to a link you did not ask for

If you get the email and did not ask for it, somebody typed your email. Nothing is linked unless you press **Link this chat**. You can delete the email, or stop the link:

**On the web**

1. Open the link in the email and sign in.
2. Press **This is not mine**.

**On the phone**

Open the link in your phone's browser. The phone app has no page for it.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Nothing was linked, and the link no longer works." The chat that asked is not told.

**To undo it:** ask for a new email from the chat, if it was yours after all.

### Change to another number

You can have one WhatsApp number at a time. The new number takes the place of the old one. Your PIN is removed too, and it is the same PIN you pay small amounts with.

**On the web**

1. Press your name at the foot of the menu, and go to **WhatsApp**.
2. Type the new number and your password, authenticator code or passkey.
3. Press **Link another number instead**, then type the code sent to the new number and press **Link**.

**On the phone**

1. In **Settings**, tap **WhatsApp**, then **Link another number**.
2. Type the new number and your password or authenticator code, and tap **Send a code**.
3. Type the code and tap **Link**.

**In chat**

You cannot change the number in chat.

**What happens next:** the old number stops working for you as soon as the new one is linked. Until then the old one goes on. If you used a PIN, set a new one.

**To undo it:** link the old number again the same way.

**If you change the phone number of your account,** you need not do this. Your WhatsApp moves to the new number by itself. See Your account (`settings/your-account`).

### Wake a number that is resting

A number rests when you have not written to Taskiem from it for 90 days. Reading Taskiem's messages does not count: you must write. While it rests, Taskiem sends it nothing about your business and does nothing you type there. Taskiem does not tell you that it has started to rest.

If you started your business in WhatsApp, add an email under **Account** now, before this can happen. While the number rests, it cannot be used to sign in either. If a page says "This number is new to Taskiem", do not press **Create**: that makes a second, empty account.

**On the web**

1. Press your name at the foot of the menu, and go to **WhatsApp**.
2. Press **Link again**. Your number fills itself in.
3. Prove it is you, and press **Send a code**.
4. Type the code on this page and press **Link**, or send it back in WhatsApp.

**On the phone**

1. In **Settings**, tap **WhatsApp**, then **Link it again**.
2. Type the number and your password or authenticator code, and tap **Send a code**.
3. Type the code there and tap **Link**.

**In chat**

Write anything to Taskiem. If you have a PIN, Taskiem may send a form with **Enter PIN**. Type your PIN in the form, never in a message, and never give it to anybody. If no form comes, use the web or the phone.

**What happens next:** the chat works as before. If you do nothing for another 90 days, the number is unlinked.

**To undo it:** there is nothing to undo.

### Unlink your number

Do this at once if you lost the phone or gave up the SIM.

Look at your email under **Account** first. If you started in WhatsApp and never added an email, the number is how Taskiem knows you. Add your email before you unlink, or you may not be able to sign in.

**On the web**

1. Press your name at the foot of the menu, and go to **WhatsApp**.
2. Press **Unlink**, and say yes to "Unlink this number?". If you have a PIN, it says that the PIN goes too.

**On the phone**

1. In **Settings**, tap **WhatsApp**, then **Unlink**.
2. Tap **Unlink** again, or **Keep it** to stop.

**In chat**

You cannot unlink in chat.

**What happens next:** you see "WhatsApp unlinked". Your PIN is removed too, and it is the same PIN you pay small amounts with, so set a new one. No message is sent to the number. Your account and your businesses stay as they are.

**To undo it:** link the number again with a new code.

## Every setting

There are no settings here beyond the number itself. The PIN is explained in Passkeys and codes.

### Your WhatsApp number

- **What it does:** joins one WhatsApp number to your account.
- **Choices:** any number that is on WhatsApp and not on another Taskiem account.
- **Starts as:** empty, unless you started or joined in WhatsApp.
- **When you change it:** the old number stops working for you, in every business.
- **Who can change it:** you alone.
- **Where:** web, **Account**, **WhatsApp**. Phone, **Settings**, **WhatsApp**.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| A 6-digit code | The number you typed, on WhatsApp | You press **Send a code** | No |
| "This number is now linked to your Taskiem account." | That number, on WhatsApp | You send the code back in WhatsApp | No |
| "Link your chat to Taskiem" | The email you typed, if it has an account | You ask from WhatsApp | No |
| "Done: this chat is linked to your Taskiem account." | The chat | You press **Link this chat** | No |
| "A chat was linked to your Taskiem account" | Your email, and your linked Telegram | You press **Link this chat** | No |
| "This chat was quiet for 90 days" | That number | You write while it rests | No |

Nobody in the business is sent a message when you link or unlink. The **Audit log** keeps it. When you type the code on the web or the phone, no other message comes: the page says "WhatsApp linked".

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "enter your password to confirm it is you" | The password is empty or wrong. | Type it again, or choose a new one from the sign-in page. |
| "that authenticator code is not right, or was already used" | The code is old, or was used once. | Wait for the next code in your app. |
| "confirm your email first, with the link we sent you (or ask for a new one), then try again" | Your email is not confirmed. | Find our first email and press its link. For a new one, open **Get started** at the top of the menu, and press **Send the link again**. |
| "enter the number in international form, e.g. +2348012345678" | The number is short or has a mistake. | Type it with +234 in front. |
| "that number is linked to another Taskiem account; unlink it there first" | The number is on another account, perhaps an older one of yours. | Sign in to that account and unlink it. |
| "the code could not be sent to that number; check it is on WhatsApp and try again" | WhatsApp did not take the message. | Check the number, and that it is on WhatsApp. |
| No code comes | WhatsApp is on another number, or there is no network. | Check the number under "Code sent to". Then ask for a new code. |
| "that code is not right" | A digit is wrong, or it is an older code. | Use the newest code. |
| "too many wrong codes: ask for a new one" | Five wrong codes. | Ask for a new code. |
| "no code is waiting, or it expired: ask for a new one" | More than 10 minutes passed. | Ask for a new code. |
| "too many codes asked for; wait a few minutes" or "too many codes this hour; try again later" | You asked several times. A refused try counts too. | Wait, then ask once. |
| Taskiem greets you as a new person after you send the code | You wrote other words with the code, or it expired. | Send only the 6 digits. |
| "This number is not linked to a Taskiem account." | You wrote from a number that is not on your account. | Link it. |
| "This chat was quiet for 90 days, so Taskiem stopped using it until you prove it is still you." | The number is resting. | Link it again on the web or the phone. |
| "this link is unknown, already used, expired, or for another account; ask again from the chat" | The email's link is old, or you are signed in as somebody else. | Check whose name is at the foot of the menu. Then ask for a new email from WhatsApp. |
| "your account has another WhatsApp number linked; unlink it on your profile first, then open the link again" | You have one number already. | Unlink it on **Account**, then open the link again. |
| "This number is new to Taskiem. Tell us your name to finish." when you sign in | Your number is resting, and it is your only way in. | Do not press **Create**. Write to Taskiem in WhatsApp and use your PIN if a form comes. If none comes, ask Taskiem for help. |
| The email does not come | The email you sent has no account, or it is in spam. | Check the spelling and your spam folder. Taskiem does not say in chat if an email has an account. |

### How long and how many

| Limit | How many |
| --- | --- |
| How long the code works | 10 minutes |
| Wrong codes before you need a new one | 5 |
| Codes in an hour | 3 |
| How long the link in the email works | An hour, once |
| Linking emails in an hour | 3 |
| Numbers on one account | 1 |

## What it does not do

- It does not give you more rights. A cashier is a cashier on WhatsApp too.
- It does not let customers write to you. They have their own ways.
- It cannot hold two numbers for one person.
- It does not show the owner which staff have linked.

## Questions people ask

**Must I link WhatsApp to use Taskiem?**
No. The web and the phone app do everything without it.

**Can two staff share one number?**
No. A number belongs to one account. Each person links their own.

**I am in two businesses. Do I link twice?**
No. One link serves both. To change business in WhatsApp, send `switch` and its name.

**Somebody took my phone. What do I do first?**
Sign in on another device and press **Unlink** under **WhatsApp**. Then sign your lost phone out.

**Is this my business's number for customers?**
No. This is your own number, for you. Customers write to the business in other ways.

**Will Taskiem ask me for the code?**
No. No one from Taskiem will ask for your code, password or PIN. You type a code only on Taskiem's own page or app, or send it in your own chat with Taskiem.

## Related

- Link your Telegram (`settings/link-telegram`): the same thing on Telegram.
- Your business's own WhatsApp number (`settings/whatsapp-number`): the number your customers write to.
- Talking to Taskiem (`chat/talking-to-taskiem`): what to type once you are linked.
- Words that work (`chat/words-that-work`): the list of words you can send.
- Passkeys and codes (`settings/passkeys-and-codes`): setting the PIN for WhatsApp.
- Notifications (`settings/notifications`): what Taskiem sends you, and where.
- Your lock and your phones (`settings/app-lock-and-phones`): signing a lost phone out.
