---
id: people/your-contacts
title: Your contacts
area: people
also_called: [contact list, my friends, friends list, address book, phone book, add to contacts, save a contact, rename a contact, nickname, change a friend's name, remove a contact, delete a contact, unfriend, "No contacts yet", "Not in your contacts"]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/People.tsx, web/src/pages/PeopleChat.tsx, web/src/pages/You.tsx, mobile/lib/chat/people_contacts.dart, mobile/lib/chat/people_find.dart, mobile/lib/chat/people.dart, mobile/lib/chat/people_chat.dart, mobile/lib/screens/you.dart, api/people.go, api/people_chats.go, api/people_join.go, engine/people/people.go]
verified: 7906bc8cd
---

# Your contacts

## What it is

**Your contacts** is the list of people you added on Taskiem. Only you see the list. You can give each person a name of your own, such as "Aunty Ngozi tailor".

It is not the contacts list on your phone, and it is not your business's customers.

Adding somebody also tells Taskiem that you know them. A contact's first message comes straight into your chats. With the settings you start with, contacts can see more of you than strangers can.

## When to use it

- You found a friend on Taskiem and want to keep them.
- A person's own name does not tell you who they are.
- You no longer want somebody to see what you show to your contacts.

## Words you will see

- **Add to contacts**: put a person you found in the list.
- **Their name in your contacts**: the name you give them. They never see it.
- **Remove** (**Remove from contacts** on the phone): take the person off your list. It does not block them.

## Where to find it

First go to **You**. On the web, press the business's name at the top of the menu and choose **You**. On the phone, tap **Chats**, the three dots, **Switch to You or a business**, then **You**.

- **Web:** press **Settings**. Under **Chats with people**, press **Open** beside **Your contacts**.
- **Phone:** tap **Chats**, the three dots, then **Settings**. Under **People**, tap **Your contacts**.

## Who can use it

Anybody with a Taskiem account. No role is needed. Nobody in your business sees your contacts, and the people in the list are not told that they are there.

## How to

### Add somebody

You need their phone number, their Taskiem link or their QR code. On the phone you can also check your phone's contacts.

**On the web**

1. On **Your contacts**, press **Add someone**.
2. Find the person by their number or their link.
3. Press **Add to contacts**. Give them a name if you like, and save.

**On the phone**

1. On **Your contacts**, tap **+** at the top.
2. Find the person by their number, link or QR code, or from your phone's contacts.
3. Tap **Add to contacts**, or **Add** beside a person from your phone. Give them a name if you like, and save.

**What happens next:** it says "Added to your contacts". The person gets no message about it. Accepting somebody's message request also adds them, by itself.

**To undo it:** remove them from the list.

### Change the name you gave somebody

**On the web**

1. On **Your contacts**, press **Rename** beside the person.
2. Type the name. Leave it empty to use the person's own name.
3. Press **Save**.

**On the phone**

1. On **Your contacts**, tap the person, then **Rename**.
2. Type the name. Leave it empty to use the person's own name.
3. Tap **Save**.

**What happens next:** you see the new name in your list and in your chats. The person sees no change.

**To undo it:** rename them again.

### Chat with a contact

**On the web**

1. On **Your contacts**, press **Message** beside the person.

**On the phone**

1. On **Your contacts**, tap the person, then **Chat**.

**What happens next:** your chat with them opens. Nothing is sent until you write.

**To undo it:** go back.

### Remove somebody

**On the web**

1. On **Your contacts**, press **Remove** beside the person.
2. Read "They are not told. Your chat with them stays." and press **Remove**.

**On the phone**

1. On **Your contacts**, tap the person, then **Remove from contacts**.
2. Tap **Remove contact**.

**What happens next:** they leave your list, and the name you gave them goes too. What you show only to contacts is closed to them. If you already have a chat, they can still write to you in it.

**To undo it:** find them again by number or link, and add them. You have to type your own name for them again.

## Every setting

The list has no settings of its own. What your contacts can see and do is set in **Privacy with people**. These start as **My contacts**:

| On the web | On the phone | What it gives the people you added |
| --- | --- | --- |
| Who can find me by my number | By my number | They can find you with your phone number |
| Who sees when I was last here | Last seen and online | They see when you were last on Taskiem |
| Who sees my photo | Profile photo | They see your photo |
| Who can add me to groups | Who can add me to groups | They can put you in a group without asking |

See Privacy with people (`people/privacy-with-people`) to change them.

## Messages it sends

None. Nobody is told when you add, rename or remove them.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No contacts yet" | You have not added anybody. | Press **Add someone**, or **Find people** on the phone. |
| A friend from your phone is not in the list | Your phone's contacts are not copied to Taskiem. | Find the friend and add them. |
| "Find this person again (by their number, their link or your contacts) to add them." | You found them too long ago. | Find them again, then add them. |
| "That name is too long. Use at most 80 letters, on one line." | The name you gave is longer than 80 letters. | Make it shorter. |
| "Your contacts are full: you can keep 5,000…" | You have 5,000 people in the list. | Remove somebody you do not need, then add the new one. |
| "Not in your contacts" in **Contact info** on the phone | You have a chat, but you did not add them, or you removed them. | Contact info cannot add them. Find them by number or link. |
| "Deleted account" beside a person | They closed their Taskiem account. | You can remove them. |
| You cannot see when a contact was last here | They have not added you, or one of you does not show it. | Ask them to add you. If you hide your own in **Privacy with people**, you do not see theirs. |
| A person you removed still writes to you | Removing does not close the chat. | Block them. See Block and report. |

### How long and how many

| Limit | How many |
| --- | --- |
| People in your contacts | 5,000 |
| Letters in a name you give | 80 |

## What it does not do

- It does not copy your phone's contacts into Taskiem.
- It has no list of the people who added you.
- It does not keep notes, birthdays or addresses.
- It does not block anybody.
- It does not add people to your business's customers.
- You cannot add somebody by name or email.

## Questions people ask

**Can my friend see the name I gave him?** No. Only you see it.

**If I add her, am I in her contacts too?** No. She adds you herself.

**Will my chat go if I remove someone?** No. The chat stays, under the person's own name.

**A person I never added is in my list. Why?** You accepted their message request. That adds them. Remove them if you do not want them there.

**Is this the place for my customers' numbers?** No. Customers are in your business, not on **You**.

## Related

- Start a chat with someone (`people/start-a-chat`): find a person by number, link or QR code.
- Message requests (`people/message-requests`): people you have not added.
- Privacy with people (`people/privacy-with-people`): what your contacts can see.
- Block and report (`people/block-and-report`): stop somebody from writing to you.
- Your link and QR code (`people/your-link`): let friends find and add you.
