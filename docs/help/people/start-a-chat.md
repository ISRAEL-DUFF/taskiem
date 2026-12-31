---
id: people/start-a-chat
title: Start a chat with someone
area: people
also_called: [new chat, find a person, find a friend, search by phone number, chat with my friend, message someone, add a friend, scan QR code, open a link, invite a friend, find friends from my contacts, "Nobody you can find by that number", "not on Taskiem", "You have started many new chats today", "N of your contacts are on Taskiem"]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/People.tsx, web/src/pages/PeopleChat.tsx, web/src/pages/PersonChats.tsx, web/src/pages/Forms.tsx, web/src/lib/people.ts, web/src/App.tsx, mobile/lib/chat/people_find.dart, mobile/lib/chat/people_contacts.dart, mobile/lib/chat/people_scan.dart, mobile/lib/chat/people_settings.dart, mobile/lib/chat/people_chat.dart, mobile/lib/screens/you.dart, api/people.go, api/people_chats.go, api/people_messages.go, api/people_join.go, engine/people/people.go, engine/people/find.go, engine/people/links.go]
verified: 7906bc8cd
---

# Start a chat with someone

## What it is

You can chat with another person on Taskiem: a friend, a sister, a neighbour, somebody from work. You find them by their phone number, by their Taskiem link, by their QR code, or from your phone's contacts.

These chats are on **You**, your own side of Taskiem. They are not part of any business, and nobody in your business sees them.

The surest way is their link. A number finds only people who allow it, and at first an account can be found by number only by its own contacts on Taskiem.

## When to use it

- You want to write to a person, not to a business.
- A friend sent you their Taskiem link, or shows you their QR code.
- You want to know which of your friends are on Taskiem.
- You want to invite someone who is not on Taskiem.

To write to a shop, press **Discover** on **You** and find it there.

## Words you will see

- **You**: your own side of Taskiem, away from any business.
- **New chat**: the button that opens all the ways to find a person.
- **Their Taskiem link**: a web address of their own. It has `/p/` and ten letters and numbers in it.
- **QR code**: a square picture that a phone's camera can read. It holds the same link.
- **Message request**: your first message to someone who does not know you. It waits until they accept it.
- **Your contacts**: the people you added on Taskiem. It is not the contacts list on your phone.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. Then press **Chats**, then **New chat**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. On **Chats**, tap the **+** button, **New chat**.

You cannot chat with people through Taskiem on WhatsApp or Telegram.

## Who can use it

Anybody with a Taskiem account: customers, owners and staff. You do not need a business, and your role in a business does not matter. The person you write to needs a Taskiem account too.

Someone whose only role is **Sales person** or gate keeper gets one work screen when they sign in with their email. To reach **You**, sign in with your phone number instead.

## How to

### Find someone by their phone number

This works only if they allow it. On each account, **Who can find me by my number** (**By my number** on the phone) starts as **My contacts**. That means the people *they* added, not the people who have their number.

**On the web**

1. On **You**, press **Chats**, then **New chat**.
2. Under **By phone number**, type **Their phone number**, such as 0803 123 4567. Put the country code first if it is not Nigerian.
3. Press **Find**.
4. Their name shows. Check it is the right person, then press **Message**.

**On the phone**

1. On **You**, tap **Chats**, then the **+** button.
2. Type the number under **Their phone number** and tap **Find**.
3. Check the name, then tap **Chat**.

**What happens next:** the chat opens. The person is told nothing until you send a first message. They are not told that you looked for them.

**To undo it:** there is nothing to undo. If you send nothing, no chat is kept in your list.

### Open someone's link

This works whatever they chose about being found by number.

**On the web**

1. Press the link they sent you. Sign in if it asks, and press **Chat on Taskiem**.
2. Or, on **You**, press **Chats**, then **New chat**. Paste it in **Their Taskiem link** and press **Open**.
3. Check the name, then press **Message**.

**On the phone**

1. Tap the link they sent you. Or tap the **+** button on **Chats**, then **Open their link**.
2. Tap **Paste**, or type it, then tap **Open the link**.
3. Check the name, then tap **Chat**.

A group's link opens here on the phone too. On the web, press the group's link itself.

**What happens next:** the chat opens. They are told nothing until you write.

**To undo it:** there is nothing to undo.

### Scan someone's QR code

**On the web**

You cannot scan on the web. Ask for the link instead, or scan with your phone.

**On the phone**

1. Ask them to open **Your link and QR code** on their Taskiem.
2. On yours, tap the **+** button on **Chats**, then **Scan their QR code**. Your phone's own camera can read it too.
3. Hold your phone over their code. Allow the camera if your phone asks.
4. Check the name, then tap **Chat**.

**What happens next:** the chat opens, ready for your first message.

**To undo it:** there is nothing to undo.

### Find friends from your phone's contacts

Taskiem can check which people in your phone's contacts are on Taskiem. It happens only if you agree. It finds only people who let you find them by number, so it may find nobody even when friends are on Taskiem.

**On the web**

You cannot do this on the web. Use the Taskiem app on your phone.

**On the phone**

1. Tap the **+** button on **Chats**, then **From your contacts**.
2. Read the page. It says how your contacts are checked, and what Taskiem keeps.
3. Tap **Agree and check my contacts**, and allow contacts when your phone asks. To say no, tap **Not now**.
4. Under **On Taskiem**, tap **Chat** beside a person. Tap **Add** to put them in your contacts on Taskiem.

**What happens next:** Taskiem checks again by itself, at most once a day, when you open **You**. If it finds someone new, a line on **Chats** says so, such as "2 of your contacts are on Taskiem". The people it finds are not told.

**To undo it:** open **Settings** on **You**, then **Privacy with people**, and turn off **Check my contacts daily**.

### Send your first message

If the person has not added you, your first message is a message request. They can read it, accept it, delete it or block you. So say who you are: "Good morning, it is Sade from the church choir."

**On the web**

1. Open the chat with **Message**.
2. Type in the box and press **Send**.

**On the phone**

1. Open the chat with **Chat**.
2. Type in the box and tap the send button.

**What happens next:** if it is a request, the web says "Your message waits for Bayo to accept it." The phone says "Your messages wait in Bayo's requests until they accept." You are not told if they read it, or if they delete it. When they accept or answer, it becomes a usual chat. If they had added you, your message goes straight to their chats.

**To undo it:** within 24 hours you can delete the message for everyone. See Chat with a person (`people/chat-with-a-person`).

### Invite someone who is not on Taskiem

Taskiem does not write to them. The message goes from your own WhatsApp or SMS, so your network may charge you for a text.

**On the web**

1. On **You**, press **Chats**, then **New chat**. Type their number and press **Find**.
2. Under "Nobody you can find by that number", press **Invite on WhatsApp** or **Invite by text**. Or press **Copy** and paste the words anywhere.
3. Send the message yourself.

**On the phone**

1. Tap the **+** button on **Chats**. Type their number and tap **Find**.
2. Under "Nobody you can find by that number", tap **Invite**.
3. Choose the app to send it with, and send it.

**What happens next:** they get your words with your own Taskiem link in them. When they open it and make an account, they can write to you.

**To undo it:** you cannot take back an invitation you sent. If your link reached the wrong person, replace it. See Your link and QR code (`people/your-link`).

## Every setting

There are no settings on **New chat**. Who can find you, and who can write to you, are in **Privacy with people**. See `people/privacy-with-people`.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| Your first message, as a notification that starts with "Message request:" | The person you wrote to, on their phone or browser if notifications are on there | You send a first message and they have not added you | Yes, by them: **Message requests** under **Notifications** in **Settings** |
| "2 of your contacts are on Taskiem" | You, as a line on **Chats** on the phone | The daily check finds someone new | Yes: turn off **Check my contacts daily** |

Looking for a person, opening their link, adding them and inviting them send nothing from Taskiem to them.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Nobody you can find by that number" | They have no Taskiem account with that number, or they do not let you find them by number. Taskiem does not say which. | Ask them for their link, or to scan your QR code. Or invite them. |
| "That is not a full phone number. Check their number…" | The number you typed for them is short or wrong. | Type their full number. |
| "That's you." | You typed your own number or link. | Type theirs. |
| "That is not a person's link…" on the web, or "That doesn't look like a person's Taskiem link." on the phone | It is another kind of link, or part of it is missing. | Copy the whole link again. |
| "There is no link copied. Copy their link, then tap Paste." | The phone has nothing copied. | Copy the link in the other app first. |
| "This link does not open a chat with anyone." | A letter is wrong, or the person replaced this link long ago. | Check it, or ask them for it again. |
| "This link no longer works. Ask them for their new link." | They replaced their link. | Ask for the new one. |
| "Taskiem isn't allowed to use the camera…" | The phone blocks the camera. | Allow it for Taskiem in your phone's settings, or tap **Type or paste their link instead**. |
| "That QR code isn't a Taskiem link to a person or a group." | You scanned something else, such as a payment code. | Ask them to open **Your link and QR code**. |
| "Contacts not allowed" | The phone did not let Taskiem read your contacts. | Allow it in your phone's settings, or use a number or a link. |
| "Nobody you can find yet" | Your contacts are not on Taskiem, or do not let you find them by number. | Ask them for their link, or share your own. |
| "This person is not taking messages from people they don't know." | They take messages only from their contacts, or from nobody. | Ask them in another way to add you, or to write to you first. |
| "You have looked up many people today. Try again tomorrow." or "Too many lookups. Wait a while, then try again." | You looked up many numbers. Wrong ones count too. | Wait, or try again tomorrow. |
| "You have checked many numbers today. Try again tomorrow." or "Checked 1,000 of your 1,200 numbers" | Your phone has more numbers than can be checked in a day. | Try again tomorrow for the rest. |
| "You have started many new chats today. Try again later." | You started many chats with new people. | Wait some hours. You can still write in chats you have. |
| "You have many messages waiting for people to accept them. Try again once some are answered." | You wrote to several people who have not answered. | Wait for one of them to accept or answer. |
| "This message was not sent: it looks like a scam…" or "This message was not sent: it looks like spam." | A check stopped the message. | Write it in your own words, and never ask for a code or a PIN. |
| "Taskiem's moderators have stopped your account from messaging people for now…" | Your account was reported and a moderator decided. | Open **Your standing** in **Settings** to see why, and to appeal. |

### How long and how many

| Limit | How many |
| --- | --- |
| Numbers you can look up in a day | There is a limit. An ordinary person does not meet it. |
| New chats you can start in an hour and in a day | There is a limit. It is lower in your first week. |
| First messages that can wait for an answer at once | A few. It is lowest in your first week, and grows as people accept you. |

## What it does not do

- It does not search for people by name or email. You need a number, a link, a QR code or your phone's contacts.
- It does not tell you if a person hid from you, blocked you or is not on Taskiem. The answer is the same.
- It does not tell the person that you looked for them.
- The web does not scan QR codes or read your phone's contacts.
- Taskiem does not send invitations for you.
- You cannot call a person on Taskiem from **New chat**.

## Questions people ask

**My friend is on Taskiem. Why can't I find them by their number?** Most likely their account does not let you find them by number, because that is how every account starts. Ask for their link.

**Can people find me by my number?** At first, only people you added. To change it, see Privacy with people (`people/privacy-with-people`).

**Will they see my phone number?** Not unless you turned on showing it. They see your name.

**Can my boss see these chats?** No. They are on **You**, not in the business.

**How do I know it is really them?** The name is what they typed themselves. Before you send money, call the number you already have for them.

**How do I start a group?** On the web, press **New group** on **Chats**. On the phone, tap the **+** button, then **New group**. See Make or join a group.

**I need help from a person.** On **You**, open **Settings** and go to **Help**, then **Ask a person at Taskiem**.

## Related

- Your link and QR code (`people/your-link`): the link you give to others.
- Chat with a person (`people/chat-with-a-person`): everything you can do once the chat is open.
- Message requests (`people/message-requests`): what the other person sees, and requests sent to you.
- Your contacts (`people/your-contacts`): the people you added.
- Privacy with people (`people/privacy-with-people`): who can find you and write to you.
- Make or join a group (`people/make-or-join-a-group`): chat with several people at once.
- Your standing (`people/your-standing`): when moderators stopped your account.
- Switch between You and your businesses (`settings/switching`): how to get to **You**.
