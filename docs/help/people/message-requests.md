---
id: people/message-requests
title: Message requests
area: people
also_called: [requests, new person wrote to me, stranger wrote to me, unknown person, accept a chat, refuse a chat, delete a request, invites to groups, group invite, accept an invite, decline an invite, "wants to chat with you", "Your message waits for them to accept it", "No requests waiting", "1 message request waiting"]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/People.tsx, web/src/pages/PeopleChat.tsx, web/src/pages/PersonChats.tsx, web/src/pages/Groups.tsx, web/src/pages/You.tsx, mobile/lib/chat/people_find.dart, mobile/lib/chat/people_chat.dart, mobile/lib/chat/people.dart, mobile/lib/chat/group_new.dart, mobile/lib/screens/you.dart, api/people_chats.go, api/people_messages.go, api/people_groups.go, api/people_safety.go, api/people_join.go, engine/people/people.go, engine/push/push.go]
verified: 7906bc8cd
---

# Message requests

## What it is

When somebody you have not added writes to you for the first time, the message does not go into your chats. It waits in **Message requests** until you decide. You can read it, accept it, delete it, or block the person.

They are not told that you read it, unless you accept. Invites to groups wait in the same place.

It is the same the other way. When you write first to a person who has not added you, your message waits for them.

## When to use it

- Your **Chats** show **Message requests** with a number.
- Somebody says they wrote to you, and you cannot find it.
- Somebody invited you to a group.
- You wrote to someone and it says that your message waits.

## Words you will see

- **Message request**: a first message from a person you have not added.
- **Invites to groups**: groups that somebody wants you to join.
- **Accept**: say yes. The chat becomes a usual chat.
- **Delete** and **Decline**: say no, without telling them.
- **Block and report**: stop the person, and tell Taskiem's moderators why.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Press **Chats**, then **Message requests**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. On **Chats**, tap **Message requests**.

The line shows only when something waits. If only group invites wait, it is called **Invites to groups**.

## Who can use it

Anybody with a Taskiem account. Only you see your requests. Nobody in your business sees them, and no role is needed.

Messages from your customers do not come here. They are in the business.

## How to

### Read and accept a request

Accepting adds the person to your contacts on Taskiem. They can then see and do what you let your contacts, such as see your photo, when you were last here and that you read their messages, or add you to groups. The screen says this above **Accept**. You choose what contacts may do in **Privacy with people**.

**On the web**

1. On **Chats**, press **Message requests**, then the person.
2. Read the message. You cannot answer yet.
3. Press **Accept**.

**On the phone**

1. On **Chats**, tap **Message requests**, then the person.
2. Read the message. You cannot answer yet.
3. Tap **Accept**.

**What happens next:** the chat moves to your chats, and you can write. If you have read ticks on, they see that you read what they sent.

**To undo it:** you cannot turn it back into a request. You can delete the chat, remove the person from your contacts (see Your contacts, `people/your-contacts`), or block them (see Block and report, `people/block-and-report`).

### Say no to a request

**On the web**

1. Open the request and press **Delete**.
2. Read "Delete this request?" and press **Delete**.

**On the phone**

1. Open the request and tap **Delete**.
2. Tap **Delete request**, or **Keep it** to stop.

**What happens next:** the message goes from your side. The person is not told, and still sees their own message. If they write again, it comes as a new request.

**To undo it:** you cannot bring the message back. You can find the person and write to them yourself.

### Block and report somebody who wrote to you

Use this for insults, cheating, or messages you do not want. Reporting sends the last 20 messages of the chat, with photos and files, to Taskiem's moderators. It asks you first.

**On the web**

1. Open the request and press **Block and report**.
2. Under **What is wrong?**, choose the reason. Write more if you like.
3. Leave **Block**, with their name, ticked. Tick the line that agrees to send the messages.
4. Press **Block and report**.

**On the phone**

1. Open the request and tap **Block and report**.
2. Under **Why**, choose the reason. Write more if you like.
3. Tick the line that agrees to send the messages, and tap **Block and report**.

**What happens next:** the request goes, and nothing they write reaches you any more. They are not told that you blocked or reported them.

**To undo it:** you can unblock them under **Blocked people** in **Settings** on **You**. You cannot take back a report. See Block and report (`people/block-and-report`).

### Answer an invite to a group

If you accept, the people in the group can see your name and write to you there. You see only what is written after you join.

**On the web**

1. On **Chats**, press **Message requests** or **Invites to groups**.
2. Under **Invites to groups**, look at the group's name and who invited you.
3. Press **Accept** or **Decline**.

**On the phone**

1. On **Chats**, tap **Message requests** or **Invites to groups**.
2. Look at the group's name and who invited you.
3. Tap **Accept**. Or tap **Decline**, then **Decline invite**.

**What happens next:** if you accept, the group opens and it says that you joined. If you decline, the invite goes, and the person who invited you is not told.

**To undo it:** you can leave a group at any time. If you declined, ask to be invited again.

### When your own message waits

**On the web**

1. Open the chat. You read "Your message waits for", with the person's name, "to accept it."
2. Wait. There is nothing to press.

**On the phone**

1. Open the chat. You read "Your messages wait in" their "requests until they accept."
2. Wait. There is nothing to tap.

**What happens next:** when they accept or answer you, the line goes and it is a usual chat. You are not told if they read it, delete it or block you. Two ticks mean only that it is in their requests.

**To undo it:** within 24 hours you can delete your message for everyone.

## Every setting

Two settings decide what comes here. Both are explained in Privacy with people (`people/privacy-with-people`).

| Setting | What it changes here |
| --- | --- |
| **Who can message me** (**New chats** on the phone) | At first, everyone may, and people you have not added come as a request. You can close it. |
| **Who can add me to groups** | At first, only your contacts can put you in a group. Everybody else has to invite you. |

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| The person's name, then "Message request:" and their words | You, on a phone or browser where notifications are on | Somebody you have not added writes to you first | Yes: **Message requests** under **Notifications** in **Settings** on **You** |
| The group's name, and who "invited you to the group" | You, in the same way | Somebody invites you to a group | Yes, with the same switch |

Accepting, deleting, declining and blocking send no notification to the other person. Notifications may not be on for everybody in the phone app yet, so look at **Chats** too.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **Message requests** on **Chats** | Nothing waits. | If somebody says they wrote, ask them to check they wrote to the right person, and look in **Archived**. |
| "No requests waiting." or "No requests" | You answered them all. | Nothing to do. |
| Somebody wrote to you but no request came | You closed messages from people you have not added, or you blocked them. | Look in **Privacy with people** and **Blocked people**. |
| You cannot type an answer | It is still a request. | Press **Accept** first. |
| "This chat is no longer here." on the phone, or a request that will not open | You answered it already on another phone or computer. | Go back to **Chats**. |
| "This group is full: a group has at most 256 people." | There is no room. | Tell the person who invited you. |
| An invite disappears when you press **Accept** | They took the invite back, or you answered it somewhere else. | Ask to be invited again. |
| **Block and report** cannot be pressed on the web, or "Agree to send the last 20 messages…" on the phone | You did not choose a reason, or did not tick the line that agrees. | Do both. To block without reporting, use the three dots at the top. |
| "Taskiem's moderators have stopped your account from messaging people for now…" | Moderators stopped your account. | Open **Your standing** in **Settings** on **You**. |

## What it does not do

- It does not tell the other person that you read, deleted or declined.
- You cannot answer without accepting.
- You cannot accept or delete several at once.
- It does not say how the person found you.
- It does not check who the person really is. The name is what they typed themselves.
- It does not hold back people you have added. Their messages go straight to your chats.

## Questions people ask

**How do I know who this is?** Read the message and look at the name. If you are not sure, ask them in another way before you accept.

**Will they know I ignored them?** No. They only see that their message waits.

**Somebody new asks me for a code or for money. What do I do?** Do not send anything. Press **Block and report**.

**I deleted a request by mistake.** The message is gone. If you know the person, find them with their link and write to them.

**Can I stop all requests?** Yes. In **Settings** on **You**, open **Privacy with people** and set who can message you to **My contacts** or **Nobody**. On the phone it is called **New chats**.

**Why does a friend I know come as a request?** You have not added them on Taskiem. Your phone's own contacts do not count.

## Related

- Start a chat with someone (`people/start-a-chat`): write first to somebody.
- Chat with a person (`people/chat-with-a-person`): what you can do once you accept.
- Block and report (`people/block-and-report`): blocked people, and what happens to a report.
- Privacy with people (`people/privacy-with-people`): who can write to you and add you to groups.
- Your contacts (`people/your-contacts`): people whose messages do not wait.
- Chat in a group (`people/chat-in-a-group`): after you accept an invite.
