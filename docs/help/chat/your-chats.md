---
id: chat/your-chats
title: Your chats
area: chat
also_called: [chat list, chats tab, inbox, unread, unread messages, starred messages, archived chats, find an old chat, draft, message I did not send, order sound, turn off the sound, green number, things need you, asks to link]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone]
sources: [web/src/pages/Links.tsx, web/src/pages/ChatRow.tsx, web/src/pages/ChatHead.tsx, web/src/pages/ChatAlerts.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/Conversation.tsx, web/src/pages/Explore.tsx, web/src/lib/drafts.ts, web/src/lib/chatKeys.ts, web/src/lib/moments.ts, web/src/App.tsx, mobile/lib/chat/chats.dart, mobile/lib/main.dart, mobile/lib/app/sound.dart, api/link_chat.go, api/customer_chat.go, api/chat_tools.go, engine/links/messages.go, engine/links/reactions.go, engine/access/access.go]
verified: 32c4c5d3b
---

# Your chats

## What it is

The list of your business's chats, in one place: your own chat with Taskiem at the top, customers who write to you, and the businesses you are linked with. You open a chat from it, see which ones have something new, and find what you starred or put away.

On the phone it is the **Chats** tab, the first one. On the web it is **Chat** in the menu.

## When to use it

- Somebody wrote to you and you want to answer.
- You want to see only the chats with something new.
- You starred a message and want it back.
- A chat is missing, and you think somebody archived it.
- You started to write a message, left it, and want to finish it.
- The sound for new orders disturbs you, or you do not hear it.

## Words you will see

- **Taskiem**: your own chat with Taskiem. Only you see it.
- "6 things need you": how many cards wait for you in your chat with Taskiem, such as a payment to match.
- **Customers**: people who wrote to your business in the Taskiem app or on your WhatsApp number. "2 waiting" means two of them have messages nobody has opened.
- **Asks to link**: a business that wants to link with yours.
- **Waiting for an answer**: a business you asked, that has not answered.
- **Unread**: chats with something new. The number beside a chat is how many new messages it has.
- **Starred**: messages you marked to find again.
- **Archived**: chats put away, out of the list. Nothing in them is deleted.
- **Draft:** words you wrote in a chat and did not send.
- **Pinned**: a chat kept at the top of the linked businesses.
- **typing…**: the other business is writing now.

## Where to find it

- **Web:** in the menu, choose **Chat**. The list is on the left, and the chat you open is beside it. On a small screen, press **Chat** at the bottom.
- **Phone:** tap the **Chats** tab.
- **Chat:** the list is not in chat.

## Who can use it

Everyone on the team opens the list, except a person with only the **Gate** or **Sales person** role. What is in it depends on your role:

| Part of the list | Who sees it |
| --- | --- |
| **Taskiem** | Everyone. Each person has their own. |
| **Customers** | Owner, admin, shift manager and cashier. **Orders** must be on. |
| Linked businesses, **Asks to link**, **Waiting for an answer** | Everyone. **Linked businesses** must be on. Only an owner or an admin can answer a business that asks to link. |

An owner turns **Orders** and **Linked businesses** on in **Settings**, **What your business uses**. With both off, the list has only **Taskiem**.

Being read is shared. When one person opens a customer's or a business's chat, it is no longer new for anybody on the team. Your stars, your drafts and the sound are yours alone.

A business's own WhatsApp number may not be on yet for every business.

## How to

### Open a chat

**On the web**

1. In the menu, choose **Chat**.
2. Press the chat in the list. It opens beside it.

**On the phone**

1. Tap the **Chats** tab.
2. Tap the chat. It opens over the list. Go back to return to the list.

**What happens next:** the number on the chat goes away, for everyone in your business. In the list, two ticks mean your last message was sent, and coloured ticks mean it was read.

**To undo it:** you cannot make a chat unread again.

### Show only unread, starred or archived chats

**On the web**

1. In the menu, choose **Chat**.
2. Above the list, press **Unread**, **Starred** or **Archived**.
3. Press **All** to see every chat again.

**On the phone**

1. Tap the **Chats** tab.
2. Under the search box, tap **Unread**, **Starred** or **Archived**.
3. Tap **All** to see every chat again.

**What happens next:** the list changes. Taskiem, **Asks to link** and **Waiting for an answer** can still show with **Unread**. **Unread** lists customers who wait too, but the number on it counts linked businesses only. The number of customers waiting is beside **Customers**.

**To undo it:** choose **All**.

### Find the messages you starred

**On the web**

1. In the menu, choose **Chat**, then **Starred** above the list.
2. Press a message. Its chat opens at that message.

**On the phone**

1. Tap the **Chats** tab, then **Starred**.
2. Tap a message. Its chat opens at that message.

**What happens next:** you see up to 100 messages you starred in chats with linked businesses, the last starred first. To star one, open the message's menu in its chat and choose **Star**.

**To undo it:** open the message's menu and choose **Unstar**.

### Find a chat that is missing, and bring it back

**On the web**

1. In the menu, choose **Chat**, then **Archived** above the list. The number says how many there are.
2. Open the chat. Press the three dots at the top of it and choose **Unarchive**.

**On the phone**

1. Tap the **Chats** tab, then **Archived**.
2. Open the chat. Tap the three dots at the top of it and choose **Unarchive**.

**What happens next:** the chat is in the list again, for your whole business. A customer's archived chat comes back by itself when they write. A linked business's chat stays in **Archived** until you bring it back. An owner, an admin, a shift manager or an operator can do that.

**To undo it:** open the same menu and choose **Archive**.

### Finish a message you did not send

**On the web**

1. In the menu, choose **Chat** and look for **Draft:** under a chat's name.
2. Open the chat. Your words are in the box. Finish them and send, or clear the box.

**On the phone**

1. Tap the **Chats** tab and look for **Draft:** under a chat's name.
2. Open the chat, finish the words and send, or clear the box.

**What happens next:** the other side has seen nothing. On the web, a draft is kept until you close the browser's tab or sign out. On the phone, it is kept while the app is open. It is not carried from the phone to the web.

**To undo it:** clear the box, and the draft is gone.

### Turn the sound for new orders and payments on or off

This choice shows only when your business has **Chat tools** on.

**On the web**

1. In the menu, choose **Chat**.
2. Press the three dots at the top of the list.
3. Press **Sound for new orders and payments: on** to turn it off, or **off** to turn it on.

**On the phone**

1. Tap the **Chats** tab.
2. Tap the three dots at the top.
3. Tap **Sound for new orders and payments: on** to turn it off, or **off** to turn it on.

**What happens next:** it changes for you, on that phone or that browser only.

**To undo it:** choose it again.

### Open your links, your listing or settings from the list

**On the web**

1. In the menu, choose **Chat** and press the three dots at the top of the list.
2. Choose **Linked businesses** to see your links and requests, **Your business in Explore** for what other businesses see of you, or **Keyboard** for the keys you can press.

To find a business to link with, press the **+** at the top of the list.

**On the phone**

1. Tap the **Chats** tab and tap the three dots at the top.
2. Choose **Linked businesses**, **Your business in Explore**, **Switch to You or a business**, or **Settings**.

To find a business to link with, tap the **+** at the top.

**What happens next:** the page opens.

**To undo it:** go back.

## Every setting

### Which chats show

- **What it does:** narrows the list.
- **Choices:** **All**, **Unread**, **Starred** or **Archived**.
- **Starts as:** **All**, each time you open the web page or the app.
- **When you change it:** the list changes at once. Nothing is deleted or moved.
- **Who can change it:** each person, for themselves.
- **Where:** web and phone, above the list. It shows when there is at least one chat besides Taskiem.

### Sound for new orders and payments

- **What it does:** plays two soft notes when something new comes while Taskiem is open: a new order, a payment to match, a request to approve, or a price a business offers. It also plays when an order or a payment comes into a chat you have open. On the phone it plays for any notification that comes while the app is open.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** from then on, on this phone or this browser only.
- **Who can change it:** each person, for themselves.
- **Where:** web and phone, in the three dots at the top of the list, when **Chat tools** is on.

## Messages it sends

The list sends nothing. Opening a chat with a linked business tells them their message was read. Starring, archiving and drafts are never told to the other side. What reaches you when the app is closed is in Notifications.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| A chat is not in the list | It may be archived. Choose **Archived**. If a customer's chat is not there either, your role may not see customers, or **Orders** is off. |
| "Nothing unread." | No linked business has a new message. Look at **Customers** too. |
| "Nothing starred yet. Open a message’s menu and choose Star to keep it here." | You have starred nothing. Stars other people put are not shown to you. |
| "No archived chats." | No chat with a linked business is archived. |
| "An owner or admin answers this." | A business asks to link, and your role cannot answer. Tell an owner or an admin. |
| "You’re offline. These are your chats as they were; new ones come when you’re back." | The phone has no network. You can read what it kept. |
| "Some chats didn’t load" on the phone | Tap **Try again**. |
| "Linked businesses is not turned on for this business. An owner turns it on in Settings." | You pressed **Find a business** with **Linked businesses** off. Ask an owner to turn it on. |
| No sound for a new order | Check **Sound for new orders and payments** in the three dots, and the volume. It plays only while Taskiem is open in front of you. On the web, press anywhere on the page once first: a browser allows sound only after that. |
| There is no line for the sound | **Chat tools** is off for your business. An owner or an admin turns it on: on the web in **Settings**, **Secrets & settings**, under **Chat tools**; on the phone in Settings, **For everyone here**, **Chat tools**. |

## What it does not do

- It does not mark a chat unread again.
- It does not show chats with customers under **Starred**. Only messages in chats with linked businesses can be starred.
- You cannot arrange the list, except by pinning up to 3 linked businesses.
- You cannot delete a chat. You archive it.
- You cannot pin, mute or archive from the list itself. Open the chat first.
- It does not have your own chats with friends or groups. Those are on your You side.

## Questions people ask

**I read the message but my boss says it still shows on hers. Why?** For customers and linked businesses, one person opening the chat clears it for everybody. Your boss's own chat with Taskiem is separate, so its number is hers.

**Where did the chat with my supplier go?** Look in **Archived**. It was put away by someone in your business, and it stays there even when the supplier writes.

**I no fit see customers for my list. Wetin happen?** Only an owner, an admin, a shift manager and a cashier see customers, and **Orders** must be on.

**Will my draft be there tomorrow?** On the web, only if you do not close the tab. On the phone, only if the app stays open. Send it, or write it somewhere safe.

**Can my staff see what I starred?** No.

**Why do two chats with new messages not make Unread say 2?** The number counts linked businesses. Customers waiting are counted beside **Customers**.

**How do I move between chats with the keyboard?** On the web, press **j** for the next chat and **k** for the one before, when you are not typing in a box. Press **?** to see all the keys.

## Related

- Chatting with a linked business (`linked/chatting-with-a-business`): writing, starring, pinning, muting and archiving.
- Chatting with customers (`orders/chatting-with-customers`): answering and archiving customers.
- Search (`chat/search`): finding a chat or a message by its words.
- Talking to Taskiem (`chat/talking-to-taskiem`): your own chat at the top.
- Cards that need you (`chat/cards-that-need-you`): the things that need you.
- Tools (`chat/tools`): what Chat tools is, and turning it on.
- Linking with a business (`linked/linking-with-a-business`): answering a business that asks to link.
- Finding businesses (`linked/finding-businesses`): the **+** at the top of the list.
- Notifications (`settings/notifications`): what reaches you when Taskiem is closed.
- Switching (`settings/switching`): another business, or your You side.
