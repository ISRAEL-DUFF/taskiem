---
id: settings/switching
title: Switching between businesses
area: settings
also_called: [switch business, change business, switch account, move to another business, two businesses, second shop, my other business, go to You, personal side, Switch to, switch organisation, open another business, business is locked, padlock]
for: [owner, staff, person]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Switch.tsx, web/src/pages/You.tsx, web/src/pages/ChatLinkPage.tsx, web/src/voice.tsx, web/src/App.tsx, mobile/lib/screens/switcher.dart, mobile/lib/screens/signed_in.dart, mobile/lib/screens/you.dart, mobile/lib/chat/chats.dart, mobile/lib/voice/voice_sign_out.dart, api/switch.go, api/personal.go, api/passkey_rule.go, api/whatsapp_chat.go, api/chat_actions.go, engine/lang/messages/en.json]
verified: 5f690ee3e
---

# Switching between businesses

## What it is

One Taskiem account can be in many businesses: your own, and others where you work. You also have **You**, your own side, for your own chats, orders and wallet. You are in one of these at a time. Switching moves you to another without signing out.

Each business is kept apart. Its orders, money, chats and staff never show in another. Your role can be different in each: owner in one, cashier in another.

Switching changes only what you are looking at. No business is changed, and nobody is told.

## When to use it

- You own two shops, or work for two people.
- You want to see your own orders and chats, away from work.
- A customer or an order you expect is not there. You may be in the wrong business.

## Words you will see

- **Switch to**: the list of everywhere you can go.
- **You**: your own side, away from any business.
- **Open now** or **Here now**: where you are.
- **Workflows**: a place for reminders, forms and approvals only, with no shop.
- **A lock**: this business asks for one more thing before it opens: proof that a new phone or browser is yours, your passkey, or your company's own sign-in. The words beside it say which.

## Where to find it

- **Web:** press the name of the business at the top of the menu. **Switch to** opens. On **You**, press the name at the top, or a business under **Your businesses**.
- **Phone:** in a business, tap the **Chats** tab, then the three dots, then **Switch to You or a business**. You can also go to **Settings**, **Your businesses**. On **You**, tap a business under **Your businesses**, or the three dots, then **Switch to a business**.
- **Chat:** in your linked chat with Taskiem, send `switch`.

## Who can use it

Everybody who is in more than one place, whatever their role. You see only the businesses you are in. If you are in one business only, you still have **You**.

A gate worker and a sales person see only their own screens in that business.

## How to

### Open another business

**On the web**

1. Press the name of the business at the top of the menu.
2. In **Switch to**, press the business.

It opens on **Home**. A place for workflows opens on **Workflows**.

**On the phone**

1. Tap the **Chats** tab, then the three dots, then **Switch to You or a business**.
2. Tap the business. The app says "Switching…" and opens it.

**In chat**

1. Send `switch`. Taskiem says where you are working and lists your businesses.
2. Send `switch` and the full name, such as `switch Ada's Kitchen`. Taskiem answers "You are now working in" and the name.

In the menu it is **Your account**, then **Switch business**. It shows when you are in more than one.

**What happens next:** everything you do now is for the business that is open. Look at its name before you sell or pay. In chat, each answer starts with the name, such as "[Ada's Kitchen]". The chat and the screens are separate: switching in chat does not switch your phone or the web.

**To undo it:** switch back the same way.

### Go to You

**On the web**

1. Press the name at the top of the menu.
2. Press **You**.

**On the phone**

1. Tap the **Chats** tab, then the three dots, then **Switch to You or a business**.
2. Tap **You**.

**In chat**

You cannot go to **You** in WhatsApp or Telegram. Those chats work for your businesses.

**What happens next:** your own chats, orders and wallet show. Your business keeps working. Orders still come in, and your staff can answer them.

**To undo it:** switch back to the business.

### Open a business that asks for its own sign-in

The list says "Opens with your organisation's sign-in". The company that owns it wants you to come in with your work account.

**On the web**

1. In **Switch to**, press the business.
2. Press **Continue with your organisation's sign-in**, and sign in there.
3. If Taskiem says "Sign out, then sign in to" the business "with your organisation's email", press **Sign out**. Then press **Sign in with email** and type your work email.

To stay where you are, press **Not now**.

**On the phone**

The app cannot open it. It says "Open Taskiem in your browser and sign in with your organisation's email."

**In chat**

There is no such step in chat.

**What happens next:** that business opens. To go back to your other businesses, you may have to sign in your usual way.

**To undo it:** sign out.

### Open a business that asks for your passkey

The list says "Opens with your passkey".

**On the web**

1. In **Switch to**, press the business.
2. Press **Use your passkey** and use your fingerprint, face or screen lock.

**On the phone**

1. Tap the business.
2. Tap **Use your passkey**.

**In chat**

There is no such step in chat.

**What happens next:** the business opens. It asks its owners and admins for a passkey, to keep it safe.

**To undo it:** nothing to undo.

### Add a passkey before the business lets you work

Some businesses ask their owners and admins to have a passkey. If you have none, the page **Add a passkey** opens in place of the business.

**On the web**

1. Type a name under **Name for this passkey**, such as "My laptop".
2. If it asks for your password, type it. Press **Add a passkey**, and use your fingerprint, face or screen lock.
3. When it says "Passkey added. Sign in with it now.", press **Sign in with your passkey**.

You cannot go to another business from this page. To leave it, press **Sign out** and sign in again.

**On the phone**

The app does not show this page. Add the passkey on the web first, in your phone's browser or on a computer.

**In chat**

You cannot add a passkey in chat.

**What happens next:** the business opens. Next time, use the passkey.

**To undo it:** a passkey can be removed on your account page. The business will ask for one again.

## Every setting

There is nothing to set up. Your businesses are in the list because you started them or were added to them.

## Messages it sends

Nothing is sent when you switch. In chat, Taskiem answers "You are now working in" and the name.

## If something goes wrong

| What you see | What it means, and what to do |
| --- | --- |
| "New device: prove it's you to open it", with a lock | This phone or browser is new. Press the business, then use one of the ways it shows. The page Proving it's you explains them. |
| A business is not in the list | You used another phone number or email, or somebody took you off. Sign in the way you did before, or ask the owner. If you started it in WhatsApp or Telegram, send `sign in` there and open the link. |
| "you are not in that business" | You were removed since the list was loaded. Ask the owner. |
| "This browser cannot use passkeys. Open Taskiem on a device with your passkey." | Use the phone or computer where you made the passkey. |
| "you signed in with your organisation's single sign-on: sign in to that business instead" | The company's sign-in opens only its own business. Sign out, and sign in with your phone number, email or passkey. |
| "this session has ended: sign in again" | Sign in again. |
| "Which organisation? Yours are:" in chat | The name you typed is not one of yours, or fits more than one. Send `switch` and the whole name. |
| "1 recording has not been sent" when you switch | A voice recording waits. In the app it stays with that business and goes when you open it again. In some browsers it is lost if you switch now. The question says which. |
| You sold or typed something in the wrong business | Undo it there, then do it in the right one. The page about that work tells you how. |

## What it does not do

- It does not show two businesses side by side, or add their money together.
- It does not move products, customers or staff from one business to another.
- It does not change which business other people see.
- You cannot change the order of the list.

## Questions people ask

**Will my staff know when I switch?** No.

**Do orders stop when I am in my other business?** No. Orders come in as before. Notifications for each business are set on each device.

**Can I open one business on my phone and the other on my computer?** Yes. Each is separate.

**How do I leave a business that is not mine?** Ask its owner to remove you. Switching only changes what you see.

**How do I add a business to the list?** In **Switch to**, press **Start something** on the web, or **Start a business or workflows** in the app. To join somebody else's, they must add you.

## Related

- Making your account (`settings/signing-up`): starting another business.
- Proving it's you (`settings/proving-its-you`): opening a business on a new phone.
- Signing in and out (`settings/signing-in`): the ways in.
- Passkeys and codes (`settings/passkeys-and-codes`): adding and removing a passkey.
- Your company's own sign-in (`settings/single-sign-on`): a company's own sign-in.
- Your side, You (`you/your-side`): what is there.
- Notifications (`settings/notifications`): hearing from each business.
