---
id: team/clock-in-and-out
title: Clock in and out
area: team
also_called: [attendance, time sheet, sign in for work, sign out from work, resume work, start shift, end shift, close from work, come late, lateness, late staff, hours worked, who is at work, who is in, clocking, share location, forgot to clock out, closed by Taskiem]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator]
who_can_change: [everyone]
needs: []
on: [web, phone, chat]
sources: [api/staff_clock.go, api/staff_figures.go, api/staff_profile.go, api/staff_tasks.go, api/bills.go, api/chat_actions.go, api/chat_briefing.go, api/chat_office_find.go, api/chat_office_said.go, api/whatsapp_chat.go, api/telegram.go, api/server.go, web/src/pages/Staff.tsx, web/src/pages/TaskiemChat.tsx, web/src/lib/team.ts, mobile/lib/chat/taskiem.dart, mobile/lib/chat/team_pages.dart, mobile/lib/chat/today_tab.dart, engine/access/access.go, engine/orderqueue/orderqueue.go, engine/desk/desk.go]
verified: 96f1c2666
---

# Clock in and out

## What it is

You tell Taskiem when you start work and when you finish, with one word: `in` and `out`. Taskiem keeps the time. The people who run the business see who is at work, and are told when somebody is late.

## When to use it

- You start work, or you finish.
- You run the business, and want to know who has come.
- You want to be told when somebody has not come on time.
- You want to know how many hours a person worked.

## Words you will see

- **Clock in**: say that you have started. **Clock out**: say that you have finished.
- **Shift**: the time between the two.
- **Usual hours**: the days and times a person normally works. An owner or admin sets them on the person's page.
- **Late**: 15 minutes or more after the usual start, with no clock-in.
- **closed by Taskiem**: the person did not clock out, so Taskiem ended the shift.
- **handed over**: the shift ended when they handed it over.
- **where**: a link to the place on a map, if the person shared it.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem**. Type `in`, or open the tools and choose **Clock in** or **Clock out**.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Type `in`, or open the tools and tap **Clock in** or **Clock out**.
- **Chat:** write `in` or `out` to Taskiem on WhatsApp or Telegram, where they are linked.
- **To see who came:** **Staff**. On the web it is in the menu under Team. On the phone it is on the **Today** tab, under **Your team**.

An owner or an admin does not have the **Clock in** and **Clock out** tools. They type `in` and `out`.

## Who can use it

**Everybody** in the business can clock in and out, whatever their role. Nobody can do it for somebody else.

- An **owner**, an **admin**, a **shift manager** and an **operator** can type `who is in`, and are told about late people.
- Only an **owner** and an **admin** can open **Staff**, see where somebody clocked in, and set usual hours.
- A role of your own can do the first if it may manage members or make invoices, and the second only if it may manage members.
- Everybody else who types `who is in` reads "Only those who run the business see who is in." They do not see **Staff** in the menu.

## How to

### Clock in when you start work

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Open the tools and choose **Clock in**. Or type `in` and send it.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Open the tools and tap **Clock in**. Or type `in` and send it.

**In chat**

1. Write `in` to Taskiem on WhatsApp or Telegram. `clock in`, `i'm in` and `start shift` work too.
2. You can also say it in a voice note. Taskiem asks "Clock in?" first, and you must tap to agree.

**What happens next:** Taskiem answers "Clocked in at 08:02. Have a good shift. Send out when you finish." Your name shows as in. If you work in more than one business, read the name at the start of the answer: it must be the right one.

**To undo it:** you cannot take back a clock-in. If you did it by mistake, clock out. It stays as a short shift, until an owner or an admin corrects it.

### Clock out when you finish

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Open the tools and choose **Clock out**. Or type `out`.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Open the tools and tap **Clock out**. Or type `out`.

**In chat**

Write `out` to Taskiem on WhatsApp or Telegram. `clock out`, `i'm out` and `end shift` work too.

**What happens next:** Taskiem answers "Clocked out at 16:30: 8 hours 5 minutes today. Thank you." The minutes are for this shift only. Orders you were working on are let go, so another person can take them. If you hand over a shift instead, Taskiem clocks you out by itself.

**To undo it:** you cannot. If you are still working, type `in` again. It starts a new shift, and both count in your hours.

### Send where you are with your clock-in

You choose whether to do this. Everybody who can open **Staff** can then see the place on a map.

**On the web**

You cannot send a place from the web.

**On the phone**

You cannot send a place from the Taskiem app. Use WhatsApp or Telegram.

**In chat**

1. On WhatsApp or Telegram, clock in with `in`.
2. Within 30 minutes, share your location in the same chat, the way you share it with a friend.

**What happens next:** Taskiem answers "Your location is with today's clock-in." It takes one place for each clock-in. A location alone does not clock you in.

**To undo it:** you cannot take the place off.

### See who has come, and where

**On the web**

1. In the menu, under Team, choose **Staff**.
2. Look at **Today**. It shows who is **Not In Yet**, who is **In Now**, and the shifts that ended.
3. Press **where** beside a shift to see the place on a map. It shows only if the person shared it.

**On the phone**

Tap the **Today** tab, then **Staff** under **Your team**. The place on the map is not on the phone.

**In chat**

Type `who is in`. The answer is such as "In now: Kemi Balogun (since 08:02). Not in yet: Tunde (due 08:00)."

**What happens next:** nobody is told that you looked. If somebody came twice today, the time is when this shift began. **Today** on the web shows each shift.

**To undo it:** there is nothing to undo.

### Correct somebody's hours

Use it when a person forgot to type `in` or `out`, or came at another time. The person must have at least one shift that day to correct: you cannot add a day they never clocked in.

**On the web**

1. In the menu, under Team, choose **Staff**.
2. Under **Today**, look for the shift. For another day, change **Day**.
3. Press **Correct** beside the shift.
4. Put when they **Started** and when they **Finished**, and press **Save**.

**On the phone**

You cannot correct hours in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot correct hours in chat.

**What happens next:** the page says "Hours corrected", and the person's hours count the new times. They are told "Your hours at Ada's Kitchen were corrected". The audit log keeps what the times were before, and who changed them.

**To undo it:** correct it again.

Only an owner and an admin can do this. An admin cannot correct their own hours: another person does it.

### Be told when somebody is late

Set the person's usual hours once. Without them, nobody is told.

**On the web**

1. In the menu, under Team, choose **Staff**, and press the person's name.
2. Press **Change**. Under **Usual hours**, tick each day they work, and put the start and finish.
3. Press **Save**.

**On the phone**

1. Tap the **Today** tab, then **Staff**, then the person.
2. Beside **Their job**, tap **Change**. Under **Usual hours**, tap each day, and tap a time to change it.
3. Tap **Save**.

**In chat**

You cannot set usual hours in chat.

**What happens next:** if they have not clocked in 15 minutes after their start, those who run the business get "Tunde has not clocked in. Due at 08:00." It comes once a day for each person. Taskiem never writes to the late person about it.

**To undo it:** open **Change** again and turn the days off.

## Every setting

The only setting is a person's **Usual hours**. It is on their page and is explained in A staff member's page. These rules are fixed, and nobody can change them:

- Somebody is late 15 minutes after their usual start.
- A clock-in up to 2 hours before the start counts for that shift.
- Nobody gets a message about a start that was more than 3 hours ago. The person still shows as not in, until their shift ends.
- All times are Nigerian time.

If somebody forgets to clock out:

- **If they have usual hours that day:** Taskiem ends the shift 4 hours after their usual finish. It writes the usual finish as the time. For example, with a finish of 16:00, it is closed at 20:00 and shows 16:00.
- **If they have none, or came after their usual finish:** Taskiem ends the shift after 16 hours, and all 16 hours count.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Clocked in at 08:02. Have a good shift. Send out when you finish." | The person, where they wrote | They clock in | No |
| "Clocked out at 16:30: 8 hours 5 minutes today. Thank you." | The person, where they wrote | They clock out | No |
| "Tunde has not clocked in. Due at 08:00." | Owners, admins, shift managers and operators: in the bell, and on WhatsApp, Telegram or Slack if linked, or else in their Taskiem chat | 15 minutes after the usual start, once a day for each person | No, but with no usual hours it never comes |

| "You did not say out at Ada's Kitchen", with the time Taskiem wrote | The person | Taskiem closes a forgotten shift | No |
| "Your hours at Ada's Kitchen were corrected", with the new times | The person | An owner or an admin corrects a shift | No |
 WhatsApp, Telegram and Slack may not be on yet for every business.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "You clocked in at 08:02. Send out when you finish." | You are in already. | Nothing. Your first time stays. |
| "You are not clocked in. Send in when you start." | You did not clock in, or Taskiem closed the shift. | Type `in` if you are starting now. |
| "Sorry, I did not understand that." after "I'm at work" | Typed, that may be only talk, so Taskiem does not clock you in. | Type `in`, or `clock me in`. |
| "Sorry, I did not understand that." after you share a location | You are not clocked in, more than 30 minutes passed, or a place was taken already. | Clock in first, then share it. |
| "Only those who run the business see who is in." | Your role may not see it. | Ask your manager. |
| "Your Taskiem account has no business at the moment." | You were removed, or you have not joined. | Ask the business to add you. |
| The answer names another business | Your chat is set to that one. | Type `out`, then `switch` to choose the right business, then `in`. |
| There is no **Clock in** in the tools | You are an owner or an admin. | Type `in`. |
| Somebody came, but shows as late | They have not typed `in`. | Ask them to do it now. The time will be now. An owner or an admin can correct it to when they came, after they finish. |
| Somebody is late, but no message came | They have no usual hours for that day, or it is not yet 15 minutes. | Look at **Usual hours** on their page. |
| "closed by Taskiem" beside a shift | They forgot to clock out. | Remind them to type `out`. If the time is wrong, press **Correct** on the web. |
| "the shift must end after it began", "the shift cannot end later than now" or "a shift is 24 hours at most" | The times you typed do not make one shift. | Check the day in both boxes. |
| "Tunde has another shift in those hours" | The new times run into another shift of the same person. | Correct the other shift first. |
| "someone else corrects your own hours" | You are an admin, and it is your own shift. | Ask an owner or another admin. |
| No message and no answer on WhatsApp | Your WhatsApp is not linked, or it is not on for your business. | Clock in from the web or the phone app. |

## What it does not do

- It does not let anybody add a shift for a day a person never clocked in, or delete one.
- It does not let you clock in for another person.
- It does not check that a person is at the shop. A place shows only if they share it.
- It does not keep breaks. Clock out and in again if you want them left out.
- It does not pay anybody or work out wages.
- It does not stop somebody from working in Taskiem when they are not clocked in. But if you share out online orders to sales people who clock in, one who is out is given none.
- It shows one day at a time. For a week or a month, open the person's page.

## Questions people ask

**Must my staff have the app to clock in?**
No. They can write `in` to Taskiem on WhatsApp or Telegram, if it is linked.

**I forgot to clock out yesterday. What happens?**
Taskiem ends the shift by itself. With usual hours, it counts to your usual finish. With none, it counts 16 hours. Taskiem writes to you with the time it put. If it is wrong, tell an owner or an admin: they can correct it.

**Can I clock in twice in a day?**
Yes. Clock out first. Each shift counts in your hours.

**How do I see my own hours?**
Type `my week` to Taskiem.

**Does Taskiem follow where I am?**
No. It has only the one place you choose to share after you clock in.

**Will a person who is off today be called late?**
Not if that day is off in their usual hours.

**Can I be told when somebody comes?**
No. Type `who is in`, or open **Staff**.

## Related

- A staff member's page (`team/a-staff-members-page`): usual hours, and hours for the week or month.
- Your staff (`team/your-staff`): everybody in the business, and who is in today.
- Hand a shift over (`team/hand-a-shift-over`): ending a shift with the cash counted, which also clocks you out.
- Link your WhatsApp (`settings/link-whatsapp`): so that you can clock in there.
- Link your Telegram (`settings/link-telegram`): the same on Telegram.
- Words that work (`chat/words-that-work`): every word you can type.
