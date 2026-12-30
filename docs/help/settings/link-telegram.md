---
id: settings/link-telegram
title: Link your Telegram
area: settings
also_called: [connect Telegram, Taskiem on Telegram, Taskiem bot, Telegram bot, Link Telegram, press Start, Telegram link expired, unlink Telegram, change Telegram account, approve on Telegram, resting, "That link has expired or was already used", "This Telegram account is linked to another Taskiem account"]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer, sales]
who_can_change: [owner, admin, shift_manager, operator, cashier, builder, approver, auditor, viewer, sales]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Account.tsx, web/src/pages/ChatDoors.tsx, web/src/pages/Desk.tsx, mobile/lib/screens/settings_more.dart, mobile/lib/screens/signed_in.dart, api/telegram.go, api/chat_doors.go, api/chat_dormant.go, api/chat_signup.go, api/chat_invites.go, api/passkeys.go, engine/telegram/platform.go, engine/db/migrations/00272_chat_review_fixes.sql, engine/lang/messages/en.json]
verified: 5f690ee3e
---

# Link your Telegram

## What it is

Link your Telegram account, and you can work with Taskiem from Telegram. You write to Taskiem's bot there, and it knows it is you. A bot is a chat that a computer answers.

There is no code to type. Taskiem gives you a link that opens Telegram, and you press **Start**.

The link is yours, not the business's. It works for every business you are in, and what you may do in each one stays the same.

## When to use it

- You use Telegram more than WhatsApp.
- You want requests to approve, and new orders, to reach you on Telegram.
- You changed your Telegram account, or lost the phone.
- Your Telegram chat says "This chat was quiet for 90 days".

## Words you will see

- **Linked**: your Telegram account is joined to your Taskiem account and works.
- **Resting**: the account was quiet for 90 days, so Taskiem stopped using it until you link it again.
- **Start**: the button at the bottom of Telegram when a bot opens. Pressing it finishes the link.
- **Unlink**: take the Telegram account off your Taskiem account.

## Where to find it

- **Web:** press your name at the foot of the menu. On **Account**, go to **Telegram**. If you only work on the **Desk**, it is there, under "Get your orders in your chat".
- **Phone:** tap the **Chats** tab, the three dots, then **Settings**. Under **Chats you work from**, tap **Telegram**.
- **Chat:** open Taskiem's bot in Telegram, write `hi` and tap **I use Taskiem**. The bot's name is on the Telegram page in Taskiem.

## Who can use it

Everybody who works in a business, for their own account. No role is needed. An owner cannot link or unlink for somebody else.

Telegram may not be on yet for everybody. Until it is, **Telegram** does not show on **Account** or in **Settings**.

If you started your business in Telegram, or joined a business from an invitation there, you are linked already.

## How to

### Link Telegram

Your email must be confirmed first.

**On the web**

1. Press your name at the foot of the menu, and go to **Telegram**.
2. Type your password, or the code from your authenticator app if you use one. If you have a passkey, your device asks for it.
3. Press **Link Telegram**, then **Open Telegram**.
4. In Telegram, press **Start**.
5. Back in Taskiem, press **Done**.

**On the phone**

1. Open **Settings** from the three dots in **Chats**, and tap **Telegram**.
2. Under **Show it is you**, type your password or authenticator code, and tap **Link Telegram**.
3. Tap **Open**. In Telegram, press **Start**.
4. Come back to Taskiem and tap **Done**.

If a passkey is the only way you have to prove it is you, the phone says "This needs your passkey. Do it on the web, where Taskiem asks for it."

**In chat**

Write `hi` to Taskiem's bot, tap **I use Taskiem**, and send the email you sign in with. Open the link in the email called "Link your chat to Taskiem", check the page, and press **Link this chat**. That page opens on the web only.

**What happens next:** Telegram says "This Telegram account is now linked to your Taskiem account." Send `help` there to see what you can do. The link works once, for 10 minutes. Do not send it to anybody: the Telegram account that opens it acts as you. If you linked by email, the chat cannot send you a link to sign in or to choose a password for the first 24 hours.

**To undo it:** press **Unlink** in the same place.

### Change to another Telegram account

You can have one Telegram account at a time. The new one takes the place of the old one.

**On the web**

1. Press your name at the foot of the menu, and go to **Telegram**.
2. Prove it is you, and press **Link another account instead**.
3. Press **Open Telegram** on the device with the new account, press **Start**, then press **Done** in Taskiem.

**On the phone**

1. In **Settings**, tap **Telegram**, then **Link another account instead**.
2. Prove it is you, tap **Link another account**, then **Open**.
3. Press **Start** in Telegram, come back and tap **Done**.

**In chat**

You cannot change the account in chat.

**What happens next:** the old account stops working for you when the new one presses **Start**. Until then the old one goes on.

**To undo it:** link the old account again the same way.

### Wake an account that is resting

An account rests when you have not written to Taskiem from it for 90 days. Reading Taskiem's messages does not count: you must write. While it rests, Taskiem sends it nothing about your business and does nothing you type there.

**On the web**

1. Press your name at the foot of the menu, and go to **Telegram**.
2. Prove it is you, and press **Link again**.
3. Press **Open Telegram**, press **Start** there, then press **Done** in Taskiem.

**On the phone**

1. In **Settings**, tap **Telegram**, then **Link again**.
2. Prove it is you, tap **Link again**, then **Open**.
3. Press **Start** in Telegram, come back and tap **Done**.

**In chat**

You cannot wake it from Telegram alone. It answers "This chat was quiet for 90 days" until you link it again.

**What happens next:** the chat works as before. If you do nothing for another 90 days, the account is unlinked.

**To undo it:** there is nothing to undo.

### Unlink Telegram

Do this at once if you lost the phone that Telegram is on.

Look at your email under **Account** first. If you started in Telegram and never added an email, Telegram is how Taskiem knows you. Add your email before you unlink, or you may not be able to sign in.

**On the web**

1. Press your name at the foot of the menu, and go to **Telegram**.
2. Press **Unlink**, and say yes to "Unlink Telegram?".

**On the phone**

1. In **Settings**, tap **Telegram**, then **Unlink**.
2. Tap **Unlink** again, or **Keep it** to stop.

**In chat**

You cannot unlink in chat. Blocking the bot in Telegram does not unlink it.

**What happens next:** you see "Telegram unlinked". No message is sent to Telegram. Your account and your businesses stay as they are.

**To undo it:** link it again with a new link.

## Every setting

There are no settings here beyond the account itself. What Taskiem sends you is chosen under Notifications.

### Your Telegram account

- **What it does:** joins one Telegram account to your Taskiem account.
- **Choices:** any Telegram account that is not on another Taskiem account.
- **Starts as:** none, unless you started or joined in Telegram.
- **When you change it:** the old account stops working for you, in every business.
- **Who can change it:** you alone.
- **Where:** web, **Account**, **Telegram**. Phone, **Settings**, **Telegram**.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "This Telegram account is now linked to your Taskiem account." | You, in Telegram | You press **Start** | No |
| "Link your chat to Taskiem" | The email you sent, if it has an account | You tap **I use Taskiem** and send an email | No |
| "A chat was linked to your Taskiem account" | Your email, and your linked WhatsApp | You link from the email | No |
| "This chat was quiet for 90 days" | You, in Telegram | You write while the account rests | No |

Nobody in the business is sent a message when you link or unlink. The **Audit log** keeps it.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "enter your password to confirm it is you" | The password is empty or wrong. | Type it again, or choose a new one from the sign-in page. |
| "confirm your email first, with the link we sent you (or ask for a new one), then try again" | Your email is not confirmed. | Find our first email and press its link. For a new one, open **Get started** at the top of the menu, and press **Send the link again**. |
| "too many links asked for; wait a few minutes" or "too many links this hour; try again later" | You asked for more than 5 links. | Wait, then ask once. |
| "That link has expired or was already used." | More than 10 minutes passed, or the link was opened before. | Get a new link in Taskiem. |
| "This Telegram account is linked to another Taskiem account. Unlink it there first." | That Telegram is on another account, perhaps an older one of yours. | Unlink it on that account. Then get a new link: this one is used up. |
| You pressed **Done** and it still does not say Linked | **Start** was not pressed in Telegram. | Open the link again and press **Start**. |
| The link opened the wrong Telegram account | Telegram had another account open. | Unlink, choose the right account in Telegram, and link again. |
| "That button has expired. Send *approvals* to get your open approvals again." | The message is old. | Send `approvals`. |
| The bot does not answer in a group | It answers only in a chat of your own with it. | Write to it alone. |
| The email does not come | The email you sent has no account, or it is in spam. | Check the spelling and your spam folder. |

## What it does not do

- It does not give you more rights. A cashier is a cashier on Telegram too.
- It does not work in a Telegram group or channel.
- It cannot hold two Telegram accounts for one person.
- It has no PIN form. An approval that asks for more proof is finished in Taskiem.
- It has no list for the owner of which staff have linked. The **Audit log** keeps each linking, one by one.

## Questions people ask

**Can I have WhatsApp and Telegram both?**
Yes. One WhatsApp number and one Telegram account.

**Do I need a Telegram username?**
No. Without one, Taskiem says "your Telegram account" in place of your name there.

**I am in two businesses. Do I link twice?**
No. One link serves both. To change business in Telegram, send `switch` and its name.

**Somebody took my phone. What do I do first?**
Sign in on another device and press **Unlink** under **Telegram**. Then sign your lost phone out.

**Will the bot ask for my password?**
No. Never type a password, a PIN or a code in a Telegram chat. You type them only on Taskiem's own page or app.

## Related

- Link your WhatsApp (`settings/link-whatsapp`): the same thing on WhatsApp.
- Link Slack (`settings/link-slack`): for a business that uses Slack.
- Talking to Taskiem (`chat/talking-to-taskiem`): what to type once you are linked.
- Words that work (`chat/words-that-work`): the list of words you can send.
- Notifications (`settings/notifications`): what Taskiem sends you, and where.
- Your lock and your phones (`settings/app-lock-and-phones`): signing a lost phone out.
