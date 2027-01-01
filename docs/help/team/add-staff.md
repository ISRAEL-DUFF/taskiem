---
id: team/add-staff
title: Add staff
area: team
also_called: [invite staff, add a cashier, add a worker, add my sales girl, new staff, invitation, invite someone, send again, resend invitation, cancel invitation, waiting to join, join a business, I got an invitation, tap Join, invite by WhatsApp, invite by phone number, ask to join, "That invitation has ended or was answered already", "it was sent a few minutes ago"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [WhatsApp connected to Taskiem]
on: [web, phone, chat]
sources: [web/src/pages/Staff.tsx, web/src/pages/SavedFill.tsx, web/src/lib/team.ts, web/src/App.tsx, mobile/lib/chat/team_pages.dart, mobile/lib/chat/today_tab.dart, api/staff.go, api/chat_invites.go, api/roles.go, api/onboarding.go, api/server.go, api/whatsapp_chat.go, api/telegram.go, api/slack_install.go, api/chat_office_find.go, api/bills.go, engine/access/access.go, engine/whatsapp/templates.go, engine/whatsapp/mask.go, engine/lang/messages/en.json, engine/db/migrations/00271_chat_invites.sql, engine/db/migrations/00417_staff.sql]
verified: bdc756d52
---

# Add staff

## What it is

Add somebody to your business with only their mobile number. Taskiem sends them a message on WhatsApp. They tap **Join**, and they are in, with the role you chose. They need no email and no password.

There is another way: **Invite someone**, on **Members & keys**, adds a person by email. Use that one for somebody who has an email and works on a computer. Use **Add staff** for somebody who works from their phone.

## When to use it

- You have a new cashier and want them to record sales from today.
- You want your manager to help you run the shop.
- You sent an invitation, and the person says nothing came.
- You sent it to the wrong number.
- You are the one invited, and you want to join, or to say no.

## Words you will see

- **Invitation**: the message that asks somebody to join your business.
- **Waiting to join**: people you invited who have not answered.
- **What they do**: the person's role. It decides what they can see and do.
- **Join**: the button the person taps to say yes.
- **Stop** or **No**: the button that says no.
- **Send again**: sends the same invitation once more.

## Where to find it

- **Web:** in the menu, under Team, choose **Staff**. Press **Add staff**.
- **Phone:** tap the **Today** tab. Under **Your team**, tap **Staff**. The page is called **Team**. Tap **Add staff** at the bottom.
- **Chat:** write to Taskiem: `add Tunde 0803 123 4567 as cashier`.
- **If you are invited:** look in your WhatsApp for a message from Taskiem.

## Who can use it

An **owner** and an **admin** can add staff, send an invitation again and cancel it. So can somebody with a role of your own that may manage members.

- You can give only a role that can do no more than you can. An admin cannot add an owner, an approver or somebody at the school gate.
- Everybody else has no **Staff** in the menu or on the **Today** tab. In chat they read "Only someone who manages the people of Ada's Kitchen can invite or approve."

The invitation goes by WhatsApp, which may not be on yet for every business.

## How to

### Add somebody to your business

Taskiem sends the message at once. Check the number first: whoever has that WhatsApp can join.

**On the web**

1. In the menu, under Team, choose **Staff**, then press **Add staff**.
2. Type **Their name**. Your business sees this name from then on.
3. Type **Their mobile number**, such as 0803 123 4567. Or press **Saved** and pick a number your business saved.
4. Under **What they do**, choose a role. A line under **Cashier**, **Shift manager** and **Admin** says what each can do.
5. Press **Send the invitation**.

**On the phone**

1. Tap the **Today** tab, then **Staff** under **Your team**.
2. Tap **Add staff**.
3. Type **Their name** and **Their mobile number**, or tap **Saved** and pick a number.
4. Under **What they do**, tap a role.
5. Tap **Send the invitation**.

**In chat**

1. On WhatsApp or in your Taskiem chat, write `add`, the name, the number, `as` and the role: `add Tunde 0803 123 4567 as cashier`. `invite +2348031234567 as viewer` works too, without a name.
2. Taskiem asks "Invite Tunde (+2348031234567) to Ada's Kitchen as cashier?" Tap **Yes**.

If you leave the role out, as in `add Tunde 0803 123 4567 to my staff`, Taskiem asks what they will do. Always write the number: to `add Tunde as cashier` alone, Taskiem answers by asking for it. On Telegram and Slack it goes another way: see the tasks for them on this page.

**What happens next:** you see "Invitation sent to Tunde". Their name shows under **Waiting to join** until they answer. When they join, everybody who can add staff is told: "Tunde joined Ada's Kitchen". The invitation works for 7 days.

**To undo it:** cancel the invitation while it waits. After they join, remove them from the Staff page.

### Invite somebody on Telegram

Taskiem cannot write first to a person on Telegram. It gives you a link, and you send it to them yourself.

**On the web**

You cannot do this on the web. **Add staff** there sends a WhatsApp message.

**On the phone**

You cannot do this on the Taskiem app.

**In chat**

1. In your own Telegram chat with Taskiem, write `invite +2348031234567 as cashier`.
2. Tap **Yes**.
3. Taskiem answers with a link. Forward it to the person.

**What happens next:** they open the link, tap **Join**, and share their own number with **Share my number**. It must be the number you typed, so the link is no use to anybody else. Then they are in. The link works for 7 days. To have their name on your Staff page, write it in your message: `add Tunde 0803 123 4567 as cashier`. While you wait, they show on the web and the phone under **Waiting to join**.

**To undo it:** press **Cancel** beside them under **Waiting to join**. The link then stops working. If they have joined, remove them.

### Invite somebody in your Slack workspace

**On the web**

You cannot do this on the web.

**On the phone**

You cannot do this on the Taskiem app.

**In chat**

1. In Slack, write to Taskiem: `invite @ada as viewer`. Pick the person's name as Slack offers it.
2. Tap **Yes**.

**What happens next:** Taskiem writes to them in Slack with **Join** and **No**. It works for 7 days.

A person in your Slack workspace who is not in your business can also ask. They tap **Ask to join** in Slack. Every owner gets a message on their linked Slack, WhatsApp and Telegram, with **Viewer**, **Operator** and **Decline**. If an owner taps a role, the person gets an invitation and must still tap **Join**. If you tap **Decline**, they are told "The owners of Ada's Kitchen did not let you in this time."

While you wait, they show on the web and the phone under **Waiting to join**.

**To undo it:** press **Cancel** beside them under **Waiting to join**. If they have joined, remove them.

### Send the invitation again

**On the web**

1. In the menu, under Team, choose **Staff**.
2. Under **Waiting to join**, find the person and press **Send again**.

**On the phone**

1. Tap the **Today** tab, then **Staff**.
2. Under **Waiting to join**, tap **Send again** beside the person. Or tap the person, then **Send the invitation again**.

**In chat**

There is no word for this. Use the web or the phone.

**What happens next:** you see "Sent again to Tunde". The 7 days start again. You must wait 5 minutes between one sending and the next. An invitation by Telegram or in Slack has no **Send again**: cancel it and invite them again.

**To undo it:** cancel the invitation.

### Cancel an invitation

**On the web**

1. In the menu, under Team, choose **Staff**.
2. Under **Waiting to join**, press **Cancel** beside the person, and say yes.

**On the phone**

1. Tap the **Today** tab, then **Staff**.
2. Under **Waiting to join**, tap the person, then **Cancel the invitation**.
3. Tap **Cancel invitation**, or **Keep it** to stop.

**In chat**

There is no word for this. Use the web or the phone.

**What happens next:** the person leaves the list, and **Join** no longer works. They are not told. If they tap it, they read "That invitation has ended or was answered already."

**To undo it:** add them again.

### If you are invited: join the business

**On the web**

You cannot answer this invitation on the web. Answer it in WhatsApp.

**On the phone**

You cannot answer it in the Taskiem app. Answer it in WhatsApp.

**In chat**

1. Open the WhatsApp message from Taskiem. It says who invited you, to which business and as what. If you do not know them, tap **Stop**.
2. Tap **Join**, or write `join`.
3. If you are new to Taskiem, it sends the terms and privacy notice. Read them, then tap **Yes**, or type `yes`.

If your invitation came as a Telegram link, open it, tap **Join**, then **Yes** if it asks, then **Share my number**.

**What happens next:** you read "You are in Ada's Kitchen. Send help to see what you can do here." You can start in the same chat. If you already work in another business on Taskiem, the chat now works for the new one, and says how to go back: until you do, `in` clocks you in at the new one. Your WhatsApp is now joined to your Taskiem account. If you already used Taskiem from this number, you keep that account, and the new business is added to it. Your chat then works in the new business: send `switch` and a name to go back to the other one.

To open Taskiem on the web, send `sign in` in the chat. For the phone app, sign in with this number.

**To undo it:** ask an owner or an admin to remove you. You cannot leave by yourself.

### If you are invited: say no

**On the web**

You cannot do this on the web. Answer in WhatsApp.

**On the phone**

You cannot do this in the Taskiem app. Answer in WhatsApp.

**In chat**

Tap **Stop** under the WhatsApp message, or **No** where Taskiem shows it. If you are new to Taskiem, you can type `no`.

**What happens next:** you read "OK, you did not join. Nothing more will be sent about it." The owners and admins of the business are told that you said no.

**To undo it:** ask them to invite you again.

## Every setting

### Their name

- **What it does:** the name your business sees for them.
- **Choices:** 1 to 80 letters. No web address, @ or < >.
- **Starts as:** empty. The web and the phone need it. In chat you may leave it out.
- **When you change it:** it cannot be changed after they join. Before that, add them again with the same number and the right name. Somebody who already has a name on Taskiem keeps their own.
- **Who can change it:** an owner or an admin.
- **Where:** web, phone, and in the message in chat.

### Their mobile number

- **What it does:** where the invitation goes. Only this number can answer it.
- **Choices:** any number that is on WhatsApp. 0803 123 4567 and +234 803 123 4567 both work. For a number outside Nigeria, type + and the country code.
- **Starts as:** empty.
- **When you change it:** cancel the invitation and add them with the right number.
- **Who can change it:** an owner or an admin.
- **Where:** web, phone, and in the message in chat.

### What they do

- **What it does:** the role they get when they join.
- **Choices:** **Cashier** sells, keeps the stock and works the orders. **Shift manager** does a cashier's work, plus payments and handing the shift over. **Admin** does almost everything, but not billing or owners. After these come the other ready-made roles and the ones you made. **Gate** is for a school's gate. You pick one.
- **Starts as:** **Cashier**.
- **When you change it:** while they have not answered, add the same number again with the other role: the invitation changes and the message goes again. After they join, change it on **Members & keys**.
- **Who can change it:** an owner or an admin.
- **Where:** web, phone, and after `as` in chat.

To make somebody an owner, use **Members & keys**, or write `as owner` in chat. Only an owner can.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Ada Obi invited you to work with Ada's Kitchen on Taskiem, as cashier", with **Join** and **Stop** | The person, on WhatsApp | You send or send again | No. The person can say no |
| "Tunde joined Ada's Kitchen" | Everybody who can add staff: the bell, and their linked chats | The person joins | No |
| "Tunde said no to joining Ada's Kitchen" | The same people | The person says no | No |
| "Invited Tunde as cashier" | You, in your own Taskiem chat | You add from the web or the phone | No |

Nobody is told when an invitation runs out, or when you cancel one. One that ran out stays under **Waiting to join** for two weeks and says so.

## If something goes wrong

### If you sent the invitation

| What you see | Why | What to do |
| --- | --- | --- |
| The person says nothing came | The number is wrong, or is not on WhatsApp. | Look at the number under **Waiting to join**. If it is right, press **Send again**. The person can also write `join` to Taskiem on WhatsApp: that answers the invitation. |
| "Tunde is added, but the WhatsApp message did not go. Try Send again in a little while.", or **not sent yet** | WhatsApp did not take the message. | Press **Send again** later. |
| "The WhatsApp message did not go. Try again in a little while." | The same, on **Send again**. | Try later. |
| "it was sent a few minutes ago; wait a little before sending it again" | It went less than 5 minutes ago. | Wait 5 minutes. |
| "ran out" beside a name under **Waiting to join** | 7 days passed with no answer. | Press **Send again**, or add them again. |
| The name is gone from **Waiting to join**, and is not under **Your staff** | They said no, somebody cancelled it, or it ran out more than two weeks ago. If they said no, you got a message. | Ask them, then add them again. |
| "Give their name.", "give their name (up to 80 letters)" | The name is empty, too long, or has a web address or a sign in it. | Type a plain name. |
| "Give their mobile number, like 0803 123 4567.", or "0803 is not a mobile number Taskiem can reach (like 0803 123 4567)" | The number is not complete, or is not a mobile, such as 01 333 4444. | Type the whole mobile number. |
| "that number was sent an invitation a few minutes ago; wait a little before sending another" | You sent several to the same number in 5 minutes. Adding the same person again in that time sends nothing new. | Wait 5 minutes. |
| "you cannot give or take away the role approver: it can do what you may not:" and what it can do, or in chat "You cannot give the approver role: it can do things you cannot." | The role can do something your role cannot. | Ask an owner to add this person. |
| "only an owner can make someone an owner" | You are an admin. | Ask an owner. |
| "there is no role called chef" | You wrote a role that does not exist. | Choose a role from the list, or make one first. |
| "To invite someone, send: invite +2348012345678 as viewer." | Taskiem could not read your message. | Write the number, `as` and the role. |
| "What is Tunde's phone number?" | You wrote `add` with no phone number. | Send it as the message shows, with the number. |
| "The invitation could not be sent just now. Try again later, or invite them on the web." | The message did not go from chat. | On WhatsApp or in the Taskiem chat it is saved: look under **Waiting to join** and press **Send again** later. |
| You cannot see **Staff** | Only an owner or an admin has it. | Ask an owner. |

### If you were invited

| What you see | Why | What to do |
| --- | --- | --- |
| "That invitation has ended or was answered already." | 7 days passed, it was cancelled, or you answered it before. | Ask the business to add you again. |
| Taskiem offers **Start my business** | There is no invitation waiting for this number. | Do not start a business. Ask them which number they typed. |
| "That is not the number this invitation was for. Share your own number, the one you were invited on." | On Telegram, your number is not the one they typed. | Ask them to invite the number your Telegram uses. |
| "This chat is linked to another Taskiem account, so it cannot join here." | The chat belongs to another account. | Sign in to that account and unlink it, or ask for an invitation to another number. |
| "This chat was quiet for 90 days..." | Your number is resting. | Link it again, then tap **Join**. |

### How long and how many

| Limit | How many |
| --- | --- |
| How long an invitation works | 7 days from when it was last sent |
| Time between sending and sending again | 5 minutes |
| Letters in a name | 80 |
| Asking to join from Slack | Once an hour for each business |

## What it does not do

- It does not send an SMS or an email. For email, use **Invite someone** on **Members & keys**.
- It does not take away a role. If you add somebody who is already on your staff, they get the new role as well as the old one.
- It does not keep a list of old invitations.
- It does not set their hours or pay. Do that on their own page after they join.

## Questions people ask

**Does my cashier need an email?**
No. A mobile number with WhatsApp is enough.

**My worker has no WhatsApp. How do I add them?**
Add them by email on **Members & keys**, or send a Telegram link.

**How much is it to add staff?**
Nothing. No plan has a price for each person.

**I chose the wrong role. What do I do?**
If they have not joined, add the same number again with the right role. If they have, change it on **Members & keys**.

**I already use Taskiem with my email. What happens if I tap Join?**
If this WhatsApp is linked to your account, the business is added to it. If it is not, Taskiem makes a new account for this number. So link your WhatsApp first, then tap **Join**.

**Can I be staff in two businesses?**
Yes. One chat works for both. Send `switch` and the name to change.

**Will the person who invited me ask for a code?**
No. You only tap **Join** and **Yes**. Never give a code, password or PIN to anybody.

## Related

- Your staff (`team/your-staff`): who works with you, and how to remove somebody.
- A staff member's page (`team/a-staff-members-page`): their hours, job and pay after they join.
- Members and their roles (`team/members-and-roles`): adding by email, and changing a role.
- Accept an invitation (`team/accept-an-invitation`): answering one that came by email.
- What each role may do (`team/what-each-role-may-do`): choosing the right role.
- Clock in and out (`team/clock-in-and-out`): what new staff do first.
- Link your WhatsApp (`settings/link-whatsapp`): joining your number to your account.
- Signing in (`settings/signing-in`): opening the web or the app after joining by phone.
