---
id: people/privacy-with-people
title: Privacy with people
area: people
also_called: [privacy, hide my number, show my number, hide last seen, last seen, online, hide my photo, blue ticks, read ticks, read receipts, who can message me, stop strangers from messaging me, who can add me to groups, who can find me, find me by number, are my chats private, end-to-end encrypted, can Taskiem read my chats]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/People.tsx, web/src/pages/Groups.tsx, web/src/lib/people.ts, web/src/lib/groups.ts, mobile/lib/chat/people_settings.dart, mobile/lib/chat/people_contacts.dart, mobile/lib/chat/people_standing.dart, mobile/lib/screens/you.dart, api/people.go, api/people_chats.go, api/people_groups.go, engine/people/people.go, engine/people/policy.go, engine/people/find.go]
verified: 8e46a3225
---

# Privacy with people

## What it is

**Privacy with people** is where you choose what other people on Taskiem can do and see: who finds you, who writes to you, who adds you to groups, and who sees your number, your photo and when you were last here.

It is for your own chats with people and groups, on **You**. It changes nothing in a business, and nobody in your business can see or change it. Nobody is told when you change something here.

People always see your name.

## When to use it

- Strangers write to you, and you want it to stop.
- Somebody keeps adding you to groups.
- You do not want people to see when you were online, or that you read their message.
- Your friends cannot find you by your number.
- You want to know who can read your chats.

## Words you will see

- **My contacts**: the people you added on Taskiem. It is not everybody in your phone's contacts, and not everybody who has your number.
- **Everyone**: anybody with a Taskiem account. Only for adding you to groups it is narrower: anybody who has you in their contacts.
- **Nobody**: not even the people you added.
- **As a request**: the message waits in **Message requests** until you accept it.
- **Last seen**: when you last had Taskiem open. **Online** means now.
- **Read ticks**: the marks that show somebody that you read their message.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. Then press **Settings**. Under **Chats with people**, beside **Privacy with people**, press **Open**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. On **Chats**, tap the three dots, **Settings**, then **Privacy with people**.
- **Chat:** no. You cannot change these by writing to Taskiem.

## Who can use it

Anybody with a Taskiem account, for themselves only. You do not need a business, and your role in one does not matter.

## How to

### Change who can do or see something

**On the web**

1. On **You**, open **Settings**, then **Privacy with people**.
2. Go to the question, such as **Who can message me**.
3. Press your choice. "Saved" shows. There is no other button to press.

**On the phone**

1. On **You**, open **Settings**, then **Privacy with people**.
2. Tap the line, such as **New chats**.
3. Tap your choice. For a switch, tap the switch.

**What happens next:** it counts at once, on every phone and browser you use. Nobody is told.

**To undo it:** choose the old answer again.

### Stop messages from people you do not know

**On the web**

1. In **Privacy with people**, go to **Who can message me**.
2. Choose **My contacts**, or **Nobody**.

**On the phone**

1. In **Privacy with people**, tap **New chats**.
2. Choose **My contacts**, or **Nobody**.

**What happens next:** somebody you have not added reads "This person is not taking messages from people they don't know." Chats you already have go on. To stop one person only, block them.

**To undo it:** choose **Everyone, as a request**.

### Let friends find you by your phone number

Every account starts so that only people *you* added can find you by number. That is why a friend may read "Nobody you can find by that number".

**On the web**

1. In **Privacy with people**, go to **Who can find me by my number**.
2. Choose **Everyone**.

**On the phone**

1. In **Privacy with people**, tap **By my number**.
2. Choose **Everyone**.

**What happens next:** anybody who types your number in **New chat** sees your name and can write to you. If **From their contacts** is on, people who have your number in their phone can find you too. The number must be on your Taskiem account.

**To undo it:** choose **My contacts** or **Nobody**. If you do not want this, give people your link instead.

### Hide when you were last here

**On the web**

1. In **Privacy with people**, go to **Who sees when I was last here**.
2. Choose **Nobody**.

**On the phone**

1. In **Privacy with people**, tap **Last seen and online**.
2. Choose **Nobody**.

**What happens next:** nobody sees when you were last here, or that you are online. You do not see it for other people either.

**To undo it:** choose **My contacts** or **Everyone**.

## Every setting

### Who can find me by my number

- **What it does:** it decides who finds you when they type your number in **New chat**.
- **Choices:** **Everyone**, **My contacts** or **Nobody**.
- **Starts as:** **My contacts**.
- **When you change it:** it counts for the next search. People who cannot find you read "Nobody you can find by that number". That answer does not tell them whether you are on Taskiem.
- **Who can change it:** you.
- **Where:** web, **Who can find me by my number**. Phone, **Who can find you**, **By my number**.

### Find me from contacts

- **What it does:** people who have your number in their phone's contacts can find you in the Taskiem app.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** it counts for the next check. It lets in only the people that **Who can find me by my number** lets in. If that says **Nobody**, this switch does nothing.
- **Who can change it:** you.
- **Where:** web, **Find me from contacts**. Phone, **Who can find you**, **From their contacts**.

### Check my contacts daily

- **What it does:** once a day, when you open Taskiem, the phone checks which of your phone's contacts are on Taskiem.
- **Choices:** you can only turn it off here. It comes on by itself when you check **From your contacts** in **New chat**.
- **Starts as:** off. It comes on when you agree under **New chat**, **From your contacts**.
- **When you change it:** the daily check stops. To start it again, check **From your contacts** once more.
- **Who can change it:** you, on each phone.
- **Where:** phone only.

### Who can message me

- **What it does:** it decides who may start a chat with you.
- **Choices:** **Everyone, as a request**, **My contacts** or **Nobody**.
- **Starts as:** **Everyone, as a request**. Somebody new waits in your requests until you accept.
- **When you change it:** it counts for new chats. The chats you have go on.
- **Who can change it:** you.
- **Where:** web, **Who can message me**. Phone, **Who can message you**, **New chats**.

### Who can add me to groups

- **What it does:** it decides who can put you in a group at once. Anybody else must send you an invite, which you can decline.
- **Choices:** **My contacts**, **Everyone** or **Nobody**. **Everyone** means anybody who has you in their contacts.
- **Starts as:** **My contacts**.
- **When you change it:** it counts for the next group. The groups you are in stay.
- **Who can change it:** you.
- **Where:** web and phone, **Who can add me to groups**.

### Who sees when I was last here

- **What it does:** it decides who sees when you last had Taskiem open, and that you are online.
- **Choices:** **Everyone**, **My contacts** or **Nobody**.
- **Starts as:** **My contacts**.
- **When you change it:** it counts at once, both ways. You see somebody's last seen only if your own choice lets them see yours.
- **Who can change it:** you.
- **Where:** web, **Who sees when I was last here**. Phone, **What people see**, **Last seen and online**.

### Who sees my photo

- **What it does:** it decides who sees your photo in chats and groups.
- **Choices:** **Everyone**, **My contacts** or **Nobody**.
- **Starts as:** **My contacts**. The others see the first letters of your name.
- **When you change it:** it counts at once. You still see other people's photos as they allow.
- **Who can change it:** you.
- **Where:** web, **Who sees my photo**. Phone, **What people see**, **Profile photo**.

### Read ticks

- **What it does:** it shows people that you read their messages, in chats and in groups.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** with it off, people do not see when you read, and you do not see when they read yours.
- **Who can change it:** you.
- **Where:** web, **Read ticks**. Phone, **What people see**, **Read ticks**.

### Show my number

- **What it does:** it shows your phone number to people you chat with and people you added. Every member of your groups sees it too, also members you do not know.
- **Choices:** on or off.
- **Starts as:** off. People see only your name.
- **When you change it:** it counts at once. If you turn it off, the number goes, but somebody may have written it down.
- **Who can change it:** you.
- **Where:** web, **Show my number**. Phone, **What people see**, **Show my number**.

## Messages it sends

None. Nobody is told that you changed something here.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| Your friend sees "Nobody you can find by that number" when they type your number | You have not added them, and **Who can find me by my number** says **My contacts**. Or your account has no phone number. | Choose **Everyone**, or send them your link. |
| "This person is not taking messages from people they don't know." | The other person chose **My contacts** or **Nobody**. | Ask them in another way to add you or to write to you first. |
| You cannot see when a friend was last here | You hide yours, they hide theirs, or one of you has not added the other. | Look at **Who sees when I was last here** first. |
| Your messages never show as read | **Read ticks** is off for you or for them. | Turn yours on. If it stays so, theirs is off. |
| People in a group see your number | **Show my number** is on. | Turn it off. |
| You are still invited to groups after you chose **Nobody** | **Nobody** stops people from adding you at once. They can still invite you. | Decline the invite, or block the person. |
| **Check my contacts daily** will not turn on | It comes on only when you check your contacts. | On the phone, go to **New chat**, **From your contacts**. |

## What it does not do

- It does not hide your name.
- It does not stop one person only. For that, block them. See Block and report (`people/block-and-report`).
- It does not change what businesses see of you. When you order or chat with a shop, other rules count. See Privacy (`you/privacy`).
- It does not take back what people saw already.
- You cannot choose person by person.

### How your chats are kept

Your chats with people are kept by Taskiem, sealed on its servers. That is why they show on every phone you sign in on. They are not end-to-end encrypted: Taskiem's servers can open them.

A moderator can read messages when a chat is reported, or a message that Taskiem's safety checks stopped. They can also be read when the law requires it. Automated checks look for scams in messages from people you do not know. Your chats are never used for ads or to train AI.

Taskiem publishes how many requests from the authorities it received, every half-year. On the web, press **How many requests from the authorities Taskiem received**. On the phone, tap **How many Taskiem received**.

## Questions people ask

**Who can see my phone number?** Nobody in your chats, until you turn on **Show my number**. Then the people you chat with, the people you added and every member of your groups see it.

**Can they see that I read their message?** Yes, while **Read ticks** is on for both of you.

**Will they know that I hid my last seen?** They are not told. They only see no time.

**Can I hide my last seen and still see theirs?** No. It works both ways.

**Can people I have not added see my photo?** Not as your account starts.

**Can my employer see my chats on You?** No. They are yours, not the business's.

**Can Taskiem read my chats?** The servers can open them. A moderator can read messages when a chat is reported, or a message that Taskiem's safety checks stopped. They can also be read when the law requires it.

**I need help from a person.** On **You**, open **Settings** and go to **Help**, then **Ask a person at Taskiem**.

## Related

- Block and report (`people/block-and-report`): stop one person.
- Message requests (`people/message-requests`): where messages from new people wait.
- Your contacts (`people/your-contacts`): the people that **My contacts** means.
- Start a chat with someone (`people/start-a-chat`): what people see when they look for you.
- Your link and QR code (`people/your-link`): let people write to you without your number.
- Make or join a group (`people/make-or-join-a-group`): being added and being invited.
