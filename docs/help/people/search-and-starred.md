---
id: people/search-and-starred
title: Search and starred messages in chats with people
area: people
also_called: [search messages, find a message, find an old message, search my chats, search in a group, look for what someone said, star a message, starred, favourite message, save a message, bookmark, important messages, unstar, "No messages found", "Type a word of two letters or more"]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/PeopleSearch.tsx, web/src/pages/PersonChats.tsx, web/src/pages/PeopleChat.tsx, web/src/pages/GroupChat.tsx, web/src/pages/People.tsx, mobile/lib/chat/people_search.dart, mobile/lib/chat/people_chat.dart, mobile/lib/chat/group_chat.dart, mobile/lib/chat/menu.dart, mobile/lib/screens/you.dart, api/people_search.go, api/people_group_messages.go]
verified: 7906bc8cd
---

# Search and starred messages in chats with people

## What it is

You can find an old message in your chats with people and in your groups by typing a word from it. You can also put a star on a message, so that you find it again without searching.

Only your own chats and groups are searched. Nobody is told what you searched or starred.

This is on **You**, your own side of Taskiem. To search your business's chats, invoices and orders, see Search (`chat/search`).

## When to use it

- Your brother sent you an address last month, and you cannot find it.
- You remember that somebody wrote "gateman", but not who.
- You want to keep an account number or a date that you will need again.
- You want to see all the messages you marked as important.

## Words you will see

- **Search messages**: the search in all your chats with people and groups.
- **Starred**: messages you put a star on.
- **Star** and **Unstar**: put the star on, and take it off.
- **Words to find**: the box you type in, on the web.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. On **Chats**, press **Search messages** or **Starred**. **Starred messages** is also in **Settings**, under **Chats with people**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. On **Chats**, tap the magnifying glass at the top. **Starred messages** is there too, while the box is empty.
- **Chat:** no. You cannot search these chats from WhatsApp or Telegram.

On the phone, the box **Search chats** on **Chats** is another thing. It only makes the list of chats shorter, by name and by last message.

## Who can use it

Anybody with a Taskiem account, for their own chats. In a group you find only the messages you can see, so nothing from before you joined.

## How to

### Search all your chats with people and groups

**On the web**

1. On **You**, press **Chats**, then **Search messages**.
2. Type a word or two, such as `hall`.
3. Press the message you want.

**On the phone**

1. On **You**, tap **Chats**, then the magnifying glass at the top.
2. Type a word or two, such as `hall`.
3. Tap the message you want.

**What happens next:** the messages come as you type. Each shows the chat, the words and the time. The chat opens at that message.

**To undo it:** nothing to undo. Searching changes nothing, and Taskiem does not keep what you typed.

### Search in one chat or group

**On the web**

1. Open the chat or the group and press the three dots at the top.
2. Press **Search in this chat** or **Search in this group**, and type your words.

**On the phone**

1. Open the chat or the group and tap the magnifying glass at the top.
2. Type your words, and tap the message you want.

**What happens next:** only that chat is searched. The chat goes to the message you pick.

**To undo it:** nothing to undo.

### Star a message

**On the web**

1. Hold the mouse over the message and press the small arrow on it.
2. Press **Star**.

**On the phone**

1. Hold the message.
2. Tap the star at the top.

**What happens next:** a small star shows on the message, only for you. The person who wrote it is not told. The message is in **Starred messages** from now on.

**To undo it:** do the same and choose **Unstar**.

### See your starred messages

**On the web**

1. On **You**, press **Chats**, then **Starred**.
2. Press a message to open its chat there.

**On the phone**

1. On **You**, tap **Chats**, then the magnifying glass at the top.
2. Tap **Starred messages**.
3. Tap a message to open its chat there.

**What happens next:** you see all of them together, from people and groups.

**To undo it:** to take one off the list, press it so that its chat opens there. On the web, press the small arrow on the message, then **Unstar**. On the phone, hold the message and tap the star at the top.

## Every setting

There is nothing to set for search or for stars.

## Messages it sends

None. Nobody is told that you searched, or that you starred what they wrote.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Type a word of two letters or more." | You typed one letter. | Type more. |
| "No messages found." and "Nothing in your chats with people or your groups has these words." On the phone: "Nothing found" and "No message has those words. Try the start of a word." | No message has them, or you typed the middle of a word. | Type the start of the word: "jol" finds "jollof", but "ollof" does not. Try one word only. |
| A message you remember is not found | It was deleted, you cleared the chat, or it was in a group before you joined. | Ask the other person to send it again. |
| "Searching very fast. Wait a moment and try again." | You searched many times in a short time. | Wait a minute. |
| A chat with a shop is not found | This search is for people and groups only. | Open the chat with the shop and look there. |
| "No starred messages yet. Star one from its menu in a chat to find it here." | You have no stars. | Star a message first. |

## What it does not do

- It does not search chats with businesses, or anything in your business.
- It does not find a person by name, only by words in messages. To open a chat, look in the list on **Chats**.
- It does not find words inside a photo, a voice note or a PDF. It finds a file by its name.
- It does not find a message by its date.
- It does not find messages that were deleted.

## Questions people ask

**Can other people see what I starred?** No. Only you see your stars.

**If they delete the message, does my star keep it?** No. A message deleted for everyone is gone from your chat too. Copy what you must not lose.

**Can I find a file?** Yes, by its name, such as `invoice`. In a group, look also under **Media and files** in **Group info**.

**I typed two words. Must they stand together?** No. The message must have both, in any order.

**Does it find what I wrote myself?** Yes. Your own messages start with "You:".

**Does Taskiem keep what I search for?** No.

**I need help from a person.** On **You**, open **Settings** and go to **Help**, then **Ask a person at Taskiem**.

## Related

- Chat with a person (`people/chat-with-a-person`): the chat and its menu.
- Chat in a group (`people/chat-in-a-group`): the group's chat and its menu.
- Search (`chat/search`): find things in your business.
- Run a group (`people/run-a-group`): a group's photos and files together.
