---
id: people/make-or-join-a-group
title: Make or join a group
area: people
also_called: [new group, create a group, group chat, start a group, open group, family group, join a group, group link, group invite, invited me to a group, accept a group invite, enter group, "Your request to join waits for an admin", "This link no longer works", "Invited: they'll see it in their Requests"]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/Groups.tsx, web/src/pages/PersonChats.tsx, web/src/pages/People.tsx, web/src/pages/You.tsx, web/src/lib/groups.ts, web/src/lib/youaccount.ts, mobile/lib/chat/group_new.dart, mobile/lib/chat/groups.dart, mobile/lib/chat/people_find.dart, mobile/lib/chat/people_scan.dart, mobile/lib/screens/you.dart, mobile/lib/screens/you_account.dart, api/people_groups.go, api/people_group_safety.go, engine/peoplesafety/groups.go]
verified: 8e46a3225
---

# Make or join a group

## What it is

A group is one chat for many people: a family, a wedding committee, a church choir, a class. Everybody in it reads the same messages.

You can make a group yourself, or join one that somebody else made. Joining happens in three ways: somebody adds you, you accept an invite, or you open the group's link.

Groups are on **You**, your own side of Taskiem. They do not belong to any business, and nobody in your business sees them.

## When to use it

- You are planning a wedding, and five people must hear the same thing.
- Somebody sent you a link that says "Join my group on Taskiem".
- **Invites to groups** shows on your chats, and you want to say yes or no.
- You want to know what happens when you add someone who does not know you.

## Words you will see

- **You**: your own side of Taskiem, away from any business.
- **Admin**: a member who runs the group. Whoever makes a group is its first admin.
- **Added**: the person is in the group now.
- **Invited: they'll see it in their Requests**: the person must say yes first. They find it on their chats, under **Invites to groups** or **Message requests**.
- **Invite link**: a web address that brings people to the group. It has `/g/` in it.
- **Your contacts**: the people you added on Taskiem. It is not the contacts list on your phone.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. Then press **Chats**, then **New group**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. On **Chats**, tap the **+** button (**New chat**), then **New group**.
- **Chat:** no. You cannot make or join a Taskiem group by writing to Taskiem on WhatsApp or Telegram.

An invite waits on **Chats**, in the line **Invites to groups**. If you have message requests too, the line is called **Message requests**.

## Who can use it

Anybody with a Taskiem account: customers, owners and staff. You do not need a business, and your role in a business does not matter. The people you add need a Taskiem account too.

Someone whose only role is **Sales person** or gate keeper gets one work screen when they sign in with their email. To reach **You**, sign in with your phone number instead.

## How to

### Make a group

Everybody you add at once can see the names of the others. Think of who is in it before you add them.

**On the web**

1. On **You**, press **Chats**, then **New group**.
2. Type the **Group name**, such as "Aunty Bisi wedding".
3. If you want, type a **Description** and choose a **Photo**. Both can wait.
4. Under **People**, tick the people. They come from your contacts, and from people you chat with. Beside the others it says "not in your contacts: they'll get an invite".
5. Press **Make the group**.
6. You see "Your group is made." and what happened for each person. Press **Open the group**.

**On the phone**

1. On **You**, tap **Chats**, then the **+** button, then **New group**.
2. Type the **Name**. If you want, tap **Add a photo** and type a **Description**.
3. Tap **Add people**, tap each person, then tap **Choose 2 people** at the bottom. The number is how many you picked.
4. Tap **Make the group**.
5. A list says who was added and who was invited. Tap **Done**. The group opens.

**What happens next:** you are its admin. For each person you see one of these:

| What you see | What it means |
| --- | --- |
| Added | They are in the group now. It shows in their chats. |
| Invited: they'll see it in their Requests | They must accept first. |
| Already in the group | Nothing changed for them. |
| The group is full | There was no more room. |
| Not on Taskiem | They have no account now. |

Somebody is added at once only if they are in your contacts on Taskiem and their own settings let you add them. As every account starts, that means they have you in their contacts too. Everybody else gets an invite.

A person who is added at once gets a notification, if theirs are on: "Ada Obi added you to the group". A person who is invited gets one too: "Ada Obi invited you to the group".

**To undo it:** you cannot unmake a group at once for everybody. Take people out one by one, or leave it. See Run a group (`people/run-a-group`).

### Accept or decline an invite

**On the web**

1. On **You**, press **Chats**, then the line **Invites to groups** or **Message requests**.
2. Under **Invites to groups**, read the group's name and who invited you.
3. Press **Accept** or **Decline**.

**On the phone**

1. On **You**, tap **Chats**, then the line **Invites to groups** or **Message requests**.
2. Tap **Accept**, or tap **Decline** and then **Decline invite**.

**What happens next:** after **Accept** the group opens, and the others see "Tunde joined". You see messages from that moment on, not the old ones. After **Decline**, the person who invited you is not told. Your name only goes off the group's list of invited people.

**To undo it:** if you accepted, leave the group. If you declined, ask an admin to invite you again.

### Join a group by its link

Before you join, the page shows only the group's name, its photo and how many people are in it. If you do not know the group or who sent the link, do not join. Members will see your name.

**On the web**

1. Press the link.
2. If you are not signed in, or you are in a business, press **Join on Taskiem**. Taskiem moves you to **You**, after you sign in.
3. Press **Join the group**.

**On the phone**

1. Tap the link. Or tap the **+** button on **Chats**, then **Open their link**, and paste it. Or tap **Scan their QR code**, if somebody shows you the group's code.
2. **Join a group** opens. Tap **Join the group**.

**What happens next:** the group opens, and the others see that you joined. In some groups an admin must let you in first. Then the web says "Your request to join Aunty Bisi wedding waits for an admin to let you in." The phone says "Waiting for an admin to let you in".

The group's admins get a notification that somebody is waiting. When one of them lets you in, you get a notification too, if yours are on, and the group is in your chats. Nobody tells you if they turn you away.

**To undo it:** leave the group, or take back your request.

### Take back your request to join

You can do this while no admin has let you in yet.

**On the web**

1. Open the group's link again. It says that you are waiting.
2. Press **Take back my request**.

**On the phone**

1. Open the group's link again. It says that you are waiting.
2. Tap **Take back my request**.

**What happens next:** your name goes off the admins' waiting list. No message is sent about it.

**To undo it:** press **Join the group** again.

## Every setting

A new group has a name, a description and a photo. An admin can change all of them later. The group's other settings are in Run a group (`people/run-a-group`).

### Group name

- **What it does:** it is what everybody sees in their chats, and what the group's link shows.
- **Choices:** up to 80 letters. It cannot be empty.
- **Starts as:** empty.
- **When you change it:** everybody in the group sees the new name, and a line in the chat says that you changed the group's info.
- **Who can change it:** whoever makes the group. Later, its admins, or everybody if the admins allow it.
- **Where:** web, **New group**, **Group name**. Phone, **New group**, **Name**.

### Description

- **What it does:** it says what the group is for. Members see it in the group's info.
- **Choices:** up to 500 letters, or nothing.
- **Starts as:** empty.
- **When you change it:** everybody in the group sees it.
- **Who can change it:** whoever makes the group. Later, its admins, or everybody if the admins allow it.
- **Where:** web and phone, **New group**, **Description**.

### Photo

- **What it does:** it is the group's picture in everybody's chats. Anybody who opens the group's link sees it too.
- **Choices:** a picture from your phone or computer, at most 10 MB, or none.
- **Starts as:** none. The group shows letters from its name.
- **When you change it:** everybody in the group sees the new one.
- **Who can change it:** whoever makes the group. Later, its admins, or everybody if the admins allow it.
- **Where:** web, **New group**, **Photo**. Phone, **New group**, **Add a photo**.

Who can put you in a group at once is not set in the group. It is **Who can add me to groups**, in **Settings** on **You**, **Privacy with people**. It starts as **My contacts**. See Privacy with people (`people/privacy-with-people`).

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Ada Obi invited you to the group" | The person invited, as a notification on their phone or browser, if theirs are on | They could not be added at once | Yes, by them: **Settings** on **You**, **Notifications**, **Message requests** |
| "Ada Obi added you to the group" | The person added at once, as a notification | An admin adds them | Yes, by them: **Settings** on **You**, **Notifications**, **Groups** |
| "Someone is waiting to join. Open Group info to let them in." | The group's admins, as a notification, once while anybody is waiting | Somebody opens the link and must wait | Yes, by each admin: mute the group, or turn off **Groups** in **Notifications** |
| "You are in the group now. An admin let you in." | The person who waited, as a notification | An admin lets them in | Yes, by them: **Groups** in **Notifications** |
| "You added Kola Adebayo", "Tunde joined" | Everybody in the group, as a small line in the chat | Somebody is added or joins | No |

Notifications may not be on yet for everybody. Taskiem sends no SMS, email or WhatsApp message about a group's invite.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| **Make the group** cannot be pressed, or "Give the group a name." | The name is empty. | Type a name. |
| "name is required, up to 80 characters" | The name is empty or too long. | Make it 80 letters or less. |
| "description is up to 500 characters" | The description is too long. | Make it shorter. |
| "Add people to your contacts, or chat with them, to add them to a group." On the phone: "No one to add yet" | You have no contacts or chats with people yet. | Make the group now and share its link. Or start a chat with them first. |
| "The photo was not saved. You can add it again in the group's info." On the phone: "The group is made, but its photo didn't go" | The photo was too big, or the network failed. The group is made. | Open the group's info and add the photo. |
| "You have made several groups in the last hour. Try again later." | You made several groups close together. | Wait an hour. |
| "You have made many groups today. Try again tomorrow." | You made many groups in one day. | Wait until tomorrow. |
| "You have invited many people you haven't added to your contacts today. Add them to your contacts first, or try again tomorrow." | Too many of those you chose are not in your contacts. | Share the group's link with them instead. |
| "This group is full: a group has at most 256 people." or "This group is full" | It has 256 people. | Ask an admin. Somebody must leave first. |
| "This link no longer works" On the phone: "This link was replaced or turned off. Ask someone in the group for the new one." | An admin replaced the link or turned it off. | Ask a member for the new link. |
| "Link not found" On the phone: "That isn't a group's Taskiem link." | Part of the link is missing or wrong. | Copy the whole link again. |
| "You have joined many groups by a link in the last hour. Try again later." or "You have joined many groups. Try again later." | You joined many groups close together. | Wait some hours. |
| "Many people are joining this group right now. Try again later." | Many people used the link in the last hour. | Try again later. |
| "Too many links opened. Wait a moment." or "Too many tries. Wait a moment and try again." | You pressed many times. | Wait a minute. |
| "Taskiem's moderators closed this group, so no one can send messages in it or join it." | It broke the rules. | You cannot join it. |
| "This group can't be joined right now. Try again later." | Something is wrong on Taskiem's side. | Try later. |
| "Taskiem's moderators have stopped your account from messaging people for now. See Your standing in Settings to find out why and to appeal." | Moderators suspended your account. You cannot make or join groups. | See Your standing (`people/your-standing`). |
| You joined by the link, and the group is not in your chats | An admin has not let you in yet, or turned you away. | Ask an admin. |
| The person says they see no group | They were invited, not added. | Ask them to look under **Invites to groups** on **Chats**. |

### How long and how many

| Limit | How many |
| --- | --- |
| People in one group | 256 |
| Letters in the name | 80 |
| Letters in the description | 500 |
| Groups you can make in an hour and in a day | A few. It is fewer in your first week, and grows as your account gets older. |
| People who can join one group by its link in an hour | 60 |

## What it does not do

- It does not add somebody who has no Taskiem account. Share the group's link with them, and they can make an account and join.
- It does not show new members what was said before they came.
- It does not bring in a group from WhatsApp.
- It does not add people by typing their phone number in **New group**. Start a chat with them or add them to your contacts first.
- It does not tell you when somebody declines your invite.

## Questions people ask

**I added my sister. Why does it say Invited?** She must accept first, because she is not in your contacts, she does not have you in hers, or she does not let people add her. She finds it in **Invites to groups** on her chats.

**Will people in the group see my phone number?** Only if you turned on **Show my number** in **Privacy with people**. It starts off. They always see your name.

**Can I make a group for my customers?** Yes, but it is your own group on **You**, not your business's. To write to customers as a business, see Chatting with customers (`orders/chatting-with-customers`).

**Can I make a group with nobody in it?** Yes. Make it, then add people or share its link.

**Who will know that I declined?** Nobody is told.

**I clicked the link and it says I am waiting. How long?** Until an admin lets you in. They get a notification, but only one while anybody is waiting, so ask an admin if it takes long. Open the link again to see if you still wait.

**Is a group private?** Only members read it. The messages are sealed on Taskiem's servers, but they are not end-to-end encrypted. Taskiem's servers can open them. A moderator can read messages when somebody reports the group or a member, or a message that Taskiem's safety checks stopped. They can also be read when the law requires it.

**I need help from a person.** On **You**, open **Settings** and go to **Help**, then **Ask a person at Taskiem**.

## Related

- Chat in a group (`people/chat-in-a-group`): writing, mentions, who read it, leaving.
- Run a group (`people/run-a-group`): admins, adding and removing people, the invite link.
- Start a chat with someone (`people/start-a-chat`): find people first.
- Your contacts (`people/your-contacts`): the people you can add at once.
- Message requests (`people/message-requests`): the page where invites wait too.
- Privacy with people (`people/privacy-with-people`): who can add you to groups.
- Your standing (`people/your-standing`): when moderators stopped your account.
- Switching between businesses (`settings/switching`): how to get to **You**.
