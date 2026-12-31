---
id: people/run-a-group
title: Run a group
area: people
also_called: [group admin, group info, group settings, make admin, remove someone from a group, add people to a group, group invite link, group QR code, reset group link, approve new members, let someone in, only admins can send, group closed by moderators, appeal a closed group, mute mentions, group media]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/Groups.tsx, web/src/pages/GroupChat.tsx, web/src/lib/groups.ts, mobile/lib/chat/group_info.dart, mobile/lib/chat/group_media.dart, mobile/lib/chat/groups.dart, mobile/lib/chat/group_chat.dart, mobile/lib/chat/people_find.dart, api/people_groups.go, api/people_group_safety.go, api/people_group_messages.go, api/ops_people_groups.go, api/people_safety.go]
verified: 8e46a3225
---

# Run a group

## What it is

Every group has a page called **Group info**. There you see who is in the group. An admin also uses it to add and remove people, choose who may write, and share the group's invite link.

Whoever makes a group is its first admin. An admin can make other members admins too. All admins have the same power: any of them can remove any other, also the one who made the group.

Groups are on **You**, your own side of Taskiem, not in any business.

## When to use it

- Somebody joined who should not be there.
- You want only the committee to write, and the rest to read.
- You want a link or a QR code to share, so that people join by themselves.
- You are going away, and somebody else should run the group.
- Taskiem's moderators closed your group, and you think it was a mistake.
- You want the group quiet, but still want to hear when somebody mentions you.

## Words you will see

- **Admin**: a member who runs the group.
- **Group info**: the page with the group's members and settings.
- **Invited**: people who were asked to join and have not answered.
- **Waiting to join**: people who opened the link and need an admin to let them in.
- **Invite link**: a web address that brings people to the group. The **QR code** is the same link as a picture.
- **Approve new members**: with this on, nobody comes in by the link until an admin says yes.
- **Moderators**: people at Taskiem who look at what was reported.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. Press **Chats**, then the group. Then press the group's name at the top, or the three dots, then **Group info**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. On **Chats**, tap the group. Then tap the group's name at the top, or the three dots, then **Group info**.
- **Chat:** no. You cannot run a group by writing to Taskiem on WhatsApp or Telegram.

## Who can use it

| Who | What they can do |
| --- | --- |
| Every member | See the members, media and files. Mute, archive, leave, report and block. |
| An admin | All of that, and add and remove people, make admins, change the settings, run the invite link, and appeal. |
| Members, if the admins allow it | Change the name, the photo and the description. |

Your role in a business changes nothing here. If you do not see **Add people** or **Invite link**, you are not an admin of the group. The refusal for others is "Only the group's admins can do this."

## How to

### Change the name, the description or the photo

**On the web**

1. Open **Group info**.
2. Press **Edit name and description**, change them, and press **Save**.
3. For the picture, press **Add a photo** or **Change photo**. To take it off, press **Remove photo**.

**On the phone**

1. Open **Group info**.
2. Tap **Edit**, change the words, and save.
3. For the picture, tap the photo at the top, then **Choose a new photo** or **Remove the photo**.

**What happens next:** everybody sees the change. A line in the chat says who changed it.

**To undo it:** change it back the same way.

### Add people

**On the web**

1. Open **Group info** and press **Add people**.
2. Tick the people and press **Add**.

**On the phone**

1. Open **Group info** and tap **Add people**.
2. Tap each person, then the button at the bottom, such as **Add 2 people**.

**What happens next:** you see for each person if they were **Added** or **Invited**. Somebody is added at once only if they are in your contacts and their own settings allow it. The others get an invite, and must accept. New members see only what is written from then on.

**To undo it:** remove the person, or take back the invite.

### Take back an invite

**On the web**

1. Open **Group info**. Under **Invited**, press **Take back** beside the person.

**On the phone**

1. Open **Group info**. Under **Invited**, tap the person, then **Take it back**.

**What happens next:** the invite goes from their Requests. Taskiem sends them no message about it. They may have seen the first notification.

**To undo it:** invite them again.

### Remove a member

Everybody in the group sees a line that says you removed them, and so do they.

**On the web**

1. Open **Group info**. Beside the member, press **Remove**.
2. Press **Remove** again.

**On the phone**

1. Open **Group info** and tap the member.
2. Tap **Remove from the group**, and say yes.

**What happens next:** they keep their copy up to that moment, and see nothing new. If they open the group's link again, they must wait until an admin lets them in.

**To undo it:** add them again. They do not get what was written meanwhile.

### Make someone an admin, or stop it

Another admin can do everything you can do, also remove you. Choose somebody you trust. On the web it happens at the first press, with no question.

**On the web**

1. Open **Group info**. Beside the member, press **Make admin**, or **Remove as admin**.

**On the phone**

1. Open **Group info** and tap the member.
2. Tap **Make admin**, or **Remove as admin**.

**What happens next:** **Admin** shows beside their name. A line in the chat tells everybody.

**To undo it:** use the other button.

### Stop being an admin yourself

A group must have at least one admin. If you are the only one, make somebody else an admin first.

You cannot make yourself an admin again. Another admin must do it.

**On the web**

1. Open **Group info**. In your own row, press **Stop being an admin**.
2. Read the question, and press **Stop being an admin** again.

**On the phone**

1. Open **Group info** and tap your own row, **You**.
2. Tap **Stop being an admin**, then **Stop being an admin** again.

**What happens next:** you stay in the group as a member. A line in the chat tells everybody.

**To undo it:** ask another admin to make you one.

### Share the group's invite link

Anybody who gets the link can see the group's name, its photo and how many people are in it. They can also join. Do not put it where strangers see it, unless you turn on **Approve new members** first.

**On the web**

1. Open **Group info**. Under **Invite link**, press **Turn on the invite link** if it is off.
2. Press **Copy** or **Share**, and send it. Or let people scan the QR code.

**On the phone**

1. Open **Group info** and tap **Invite link**.
2. If it is off, tap **Turn on the link**.
3. Tap **Share** or **Copy**. Or let people scan the QR code on your screen.

**What happens next:** people who open it can join. A line in the chat says who joined.

**To undo it:** replace the link, or turn it off.

### Replace the invite link, or turn it off

Do this when the link reached the wrong people. The old link and its QR code stop working at once, everywhere you shared them, and do not come back.

**On the web**

1. Open **Group info** and go to **Invite link**.
2. Press **Replace link** or **Turn off**, and press it again in the question.

**On the phone**

1. Open **Group info** and tap **Invite link**.
2. Tap **Replace the link**, then **Replace link**. Or tap **Turn the link off**, then **Turn link off**.

**What happens next:** people who are in the group stay. Whoever opens the old link reads that it no longer works.

**To undo it:** the old link cannot come back. Turn on a new one, and share that.

### Let someone in, or turn them away

The admins get a notification when somebody waits: "Someone is waiting to join. Open Group info to let them in." It comes once while anybody is waiting, not once for each person. An admin who muted the group does not get it.

**On the web**

1. Open **Group info** and go to **Waiting to join**.
2. Beside the person, press **Let in** or **Turn away**.

**On the phone**

1. Open **Group info**. **Waiting to join** is near the top.
2. Tap **Let in** or **Decline**.

**What happens next:** somebody you let in is a member at once. They get a notification, if theirs are on. Somebody you turned away is not told.

**To undo it:** remove the person you let in. Somebody you turned away can open the link and ask again.

### See the group's media and files

**On the web**

1. Open **Group info** and go to **Media and files**. For more, press **Show older**.

**On the phone**

1. Open **Group info** and go to **Media and files**. For more, tap **See all**.

**What happens next:** you see the photos and files sent since you joined. If nothing was sent, the part is not there.

**To undo it:** nothing to undo.

### Appeal when moderators closed your group

Taskiem's moderators can close a group that broke the rules. Then nobody can write in it or join it, and it says on which day the group will be deleted with all its messages. Only an admin can appeal, before that day, and only once for the whole group. So agree on the words with the other admins first.

**On the web**

1. Open **Group info**. Under **Closed by Taskiem's moderators**, read why.
2. Write in **Your appeal** why the group should stay, in up to 2,000 letters.
3. Press **Appeal**.

**On the phone**

1. Open **Group info**, or the group, and tap **Appeal**.
2. Write under **Why it should open again**, and tap **Send appeal**.

**What happens next:** you see "Thank you. A moderator will read your appeal, and we will tell you what they decide." A different moderator reads it. If they agree with you, the group opens again.

**To undo it:** you cannot take back or change an appeal.

## Every setting

The first three are yours alone. The others are for the whole group, and only admins see them.

### Mute notifications

- **What it does:** it stops notifications for new messages in this group. The messages still come.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it counts from the next message, on every phone and browser you use. The others are not told.
- **Who can change it:** each member, for themselves.
- **Where:** web, **Group info**, **Your settings**, **Mute notifications**. Phone, **Group info**, **Notifications**, **Mute**.

### Notify me when I'm mentioned, even when muted

- **What it does:** you still get a notification when somebody writes `@` and your name in a group you muted.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** it counts from the next message. The others are not told.
- **Who can change it:** each member, for themselves.
- **Where:** web, **Group info**, **Your settings**. Phone, **Group info**, **Notifications**, **Mentions while muted**.

### Archived

- **What it does:** it moves the group out of your list of chats, to **Archived**.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** it moves at once, only for you. You stay a member.
- **Who can change it:** each member, for themselves.
- **Where:** web, **Group info**, **Your settings**, **Archived**. Phone, **Group info**, **Archive** or **Unarchive**.

### Who can send messages

- **What it does:** it decides who may write in the group.
- **Choices:** **Everyone**, or **Only admins**.
- **Starts as:** **Everyone**.
- **When you change it:** it counts at once. With **Only admins**, the others lose the box to write in, and can only read. A line in the chat says that you changed the settings.
- **Who can change it:** admins.
- **Where:** web, **Group info**, **Group settings**. Phone, **Group info**, **Settings**.

### Everyone can edit the group's info

- **What it does:** it decides who may change the group's name, photo and description.
- **Choices:** on the web, on or off. On the phone it is **Who can edit the info**: **Only admins** or **Everyone**.
- **Starts as:** off, which is **Only admins**.
- **When you change it:** it counts at once. A line in the chat says that you changed the settings.
- **Who can change it:** admins.
- **Where:** web, **Group info**, **Group settings**. Phone, **Group info**, **Settings**.

### Approve new members

- **What it does:** people who join by the link wait until an admin lets them in.
- **Choices:** on or off.
- **Starts as:** off. Whoever opens the link can come in at once.
- **When you change it:** it counts from the next person. People who are in the group stay. People you add yourself do not wait.
- **Who can change it:** admins.
- **Where:** web, **Group info**, **Group settings**. Phone, **Group info**, **Settings**, or on **Invite link**.

### Invite link

- **What it does:** it lets people join by a link or a QR code.
- **Choices:** on or off, and you can replace it with a new one.
- **Starts as:** off.
- **When you change it:** an old link stops at once and never works again.
- **Who can change it:** admins.
- **Where:** web and phone, **Group info**, **Invite link**.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Ada Obi made Bayo Adeyemi an admin", "Ada Obi removed Tolu Martins", "Ada Obi changed the group's settings" | Everybody in the group, as a small line in the chat | An admin does it | No |
| "Ada Obi invited you to the group" | The person invited, as a notification | You add somebody who must accept first | Yes, by them: **Message requests** in **Notifications** |
| "Taskiem closed a group you run", with the reason | The admins, as a notification | Moderators close the group | No |
| "Someone is waiting to join. Open Group info to let them in." | The admins, as a notification, once while anybody is waiting | Somebody opens the link and must wait | Yes: mute the group, or turn off **Groups** in **Notifications** |
| "Ada Obi added you to the group" | The person you added at once, as a notification | You add them | Yes, by them: **Groups** in **Notifications** |
| "You are in the group now. An admin let you in." | The person let in, as a notification | You let them in | Yes, by them: **Groups** in **Notifications** |
| "Taskiem turned off your group's invite link", with the reason | The admins, as a notification | Moderators turn the link off | No |

Notifications may not be on yet for everybody. Taskiem sends none when somebody is made an admin.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| No **Add people**, **Invite link** or **Group settings** | You are not an admin. | Ask an admin. |
| "Only the group's admins can do this." | You are not an admin, or no longer one. | Ask an admin. |
| "Only the group's admins can change its name, photo and description." | The admins keep it for themselves. | Ask an admin to change it. |
| "A group needs at least one admin." | You are the last admin. | Make somebody else an admin first. |
| "This group is full: a group has at most 256 people." | There is no more room. | Remove somebody who no longer needs it. |
| "Invited", not "Added" | They must accept first. | Tell them to look in **Invites to groups** on their chats. |
| "You have invited many people you haven't added to your contacts today. Add them to your contacts first, or try again tomorrow." | Too many invites to people who are not in your contacts. | Share the group's link. |
| "This request is no longer waiting: they joined or left the group since asking." | It was already settled. | Nothing to do. |
| "Too many new links. Wait a minute." | You replaced the link several times. | Wait a minute. |
| "Group links are not set up on this Taskiem." | Links are not on. | Add people one by one. |
| "Send the photo as a form with a file field, at most 10 MB." | The photo is too big. | Choose a smaller one. |
| "Taskiem's moderators turned off this group's invite link, so a new one can't be made for now." | The link was used for something bad. | Add people yourself. |
| "Taskiem's moderators closed this group, so no one can send messages in it or join it. Its admins can appeal from the group's info." | The group broke the rules. | An admin can appeal once. |
| "Only the group's admins can appeal its closing." | You are a member. | Ask an admin. |
| "This group's closing was already appealed. Its admins are told when a moderator decides." | Another admin did it. | Wait for the decision. |
| "The time to appeal the closing of this group has ended." | The last day passed. | It cannot be appealed now. |
| "This group isn't closed, so there is nothing to appeal." or "This decision is no longer in force, so there is nothing to appeal." | The group is open again. | Nothing to do. |
| "Say why you think the decision is wrong, in up to 2,000 characters." | It is empty or too long. | Write a short reason. |

## What it does not do

- An admin cannot delete another member's message for everyone.
- An admin cannot see a member's phone number, unless the member shows it.
- You cannot delete a group for everybody with one button. Remove the members, or leave: the group is closed when the last one leaves.
- There is no way to add several people by typing their phone numbers.
- Taskiem does not tell you who saw the link.

## Questions people ask

**Can the other admins remove me, though I made the group?** Yes. All admins have the same power.

**I made my friend an admin by mistake.** Open **Group info** and choose **Remove as admin** on their row.

**Will the person know that I removed them?** Yes. They read "You were removed from this group." and see your name in the chat.

**How do I stop strangers from joining?** Replace the link or turn it off, so that the old one stops. If you go on using a link, turn on **Approve new members**, so that nobody gets in before an admin says yes. Remove any stranger who is already in the group.

**What happens if the only admin leaves?** The member who has been in the group longest becomes admin.

**Can I make a group where only I write?** Yes. Set **Who can send messages** to **Only admins**, and be the only admin.

**Nobody told me that people were waiting to join.** You get one notification while anybody is waiting, and none if you muted the group or turned off **Groups**. Look at **Waiting to join** in **Group info**.

**Can I use a group for my business's announcements?** You can, but it is yours as a person. For your business's own chats, see Chatting with customers (`orders/chatting-with-customers`).

**I need help from a person.** On **You**, open **Settings** and go to **Help**, then **Ask a person at Taskiem**.

## Related

- Make or join a group (`people/make-or-join-a-group`): start one, and what people see when they open the link.
- Chat in a group (`people/chat-in-a-group`): writing, mentions, leaving and clearing.
- Block and report (`people/block-and-report`): when a member or the group is bad.
- Your contacts (`people/your-contacts`): the people you can add at once.
- Your standing (`people/your-standing`): when moderators decide about your own account.
