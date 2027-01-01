---
id: team/give-a-task
title: Give a task
area: team
also_called: [assign a task, give work, delegate, to-do, job for staff, errand, "Give this to", send my staff to do something, "@Tunde", repeating task, daily task, weekly task, task with a photo, any cashier]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator]
who_can_change: [owner, admin, shift_manager, operator]
needs: []
on: [web, phone, chat]
sources: [api/staff_tasks.go, api/when_said.go, api/chat_office_do.go, api/chat_office_find.go, api/chat_actions.go, api/chat_named.go, api/desk.go, api/staff_clock.go, api/server.go, api/auth.go, engine/access/access.go, web/src/pages/Tasks.tsx, web/src/pages/ChatRefCard.tsx, web/src/pages/ChatAlerts.tsx, web/src/lib/tasks.ts, web/src/App.tsx, mobile/lib/chat/give_task.dart, mobile/lib/chat/team_pages.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/ref_card.dart, mobile/lib/chat/alerts.dart]
verified: 96f1c2666
---

# Give a task

## What it is

A task is something you ask one of your staff to do, such as "count the cash float". You can give it to one person, or to anyone in a role, such as any cashier. You can say by when, make it repeat, and ask for a photo when it is done.

The person hears of it in their chat, and answers there. You hear when it is done, late, or sent back.

## When to use it

- You want something done, and want to know that it was done.
- You want the shop opened, swept or locked every day without asking again.
- You want proof, such as a photo of the clean freezer.
- An order, an invoice or an item that is running low needs somebody to see to it.

## Words you will see

- **Any cashier**, **Any shift manager**: the task is for everybody who has that role. The first to take it has it.
- **Any time**: the task has no time. It is never late.
- **By a time**: it is due once, on a day and at a time.
- **Every day** and **Every week** (**Daily** and **Weekly** on the phone): the task comes back by itself.
- **Photo when done**: the person must send a photo to finish it.
- **Give this to…**: a button on a card in chat that starts a task about that thing.

## Where to find it

- **Web:** in the menu, choose **Tasks**, then press **Give a task**.
- **Phone:** tap the **Chats** tab, then **Taskiem**, then the four small squares beside the message box, then **Tasks**. Tap **Give a task**. An owner or an admin can also tap the **Today** tab, then under **Your team** tap **Your tasks**.
- **Chat:** write to Taskiem, starting with `@` and the person's name, such as `@Tunde count the float by 7am`.

The four small squares show only when **Chat tools** is on for your business.

## Who can use it

An owner, an admin, a shift manager and an operator can give tasks. So can somebody with a role your business made, if that role may manage invoices or members.

A cashier, a builder, an approver, an auditor and a viewer cannot. They see **Tasks** with their own tasks, but no **Give a task** button. In chat they are told "Only those who run the business give tasks."

Nothing has to be turned on to give tasks. WhatsApp, Telegram and Slack may not be on yet for every business. Somebody with none of them linked hears in their chat with Taskiem, on the web and in the phone app.

**A sales person who works only on the Desk, and a person at a school's gate, cannot open Tasks or the Taskiem chat.** Give them a task only if they have linked WhatsApp or Telegram.

## How to

### Give a task to a person or a role

The message goes at once, so check the words first. A task cannot be changed after you give it.

**On the web**

1. In the menu, choose **Tasks**, and press **Give a task**.
2. Under **What is to be done**, type it in a few words.
3. Under **Who it is for**, choose a name, or **Any** and a role.
4. Under **When**, leave **Any time**, or choose **By a time** and fill **Day** and **By**.
5. Tick **A photo when it is done** if you want one.
6. Press **Give the task**.

**On the phone**

1. Open **Tasks** and tap **Give a task**.
2. Type what is to be done at the top.
3. Tap the person's face, or a role, such as **Any cashier**.
4. Under **When**, tap **Any time**, or **By a time** and choose the day and the time.
5. Turn on **A photo when it is done** if you want one.
6. Tap **Give the task**.

**In chat**

1. Write `@`, the name, what to do and by when: `@Tunde sweep the shop by 5pm tomorrow, with a photo`.
2. For a role, write `@any cashier wash the coolers`.
3. Taskiem reads it back: "Make it a task for Tunde: sweep the shop, by tomorrow 17:00, with a photo?" Check the time, and tap **Yes**.

You can also send `staff` and tap **Give someone a task**. Taskiem asks who it is for, then what to do.

**What happens next:** the web and the phone say "Task given. They hear in their chat." In chat you get "Task given to Tunde" and "You will hear when it is done." The person gets a message with **Done** and **Can't**. For a role, everyone who has it gets a message with **I'll do it**. If you have the role yourself, you do not get one.

**To undo it:** call the task off in **Tasks**, under **Everyone's**. See Do and follow tasks (`team/do-and-follow-tasks`).

### Make a task repeat

**On the web**

1. In the menu, choose **Tasks**, and press **Give a task**. Fill in what is to be done and who it is for.
2. Under **When**, choose **Every day** or **Every week**.
3. For **Every week**, choose the day under **On**.
4. Fill **Due at**, and press **Give the task**.

**On the phone**

1. Open **Tasks** and tap **Give a task**. Say what is to be done and who it is for.
2. Under **When**, tap **Daily** or **Weekly**.
3. For **Weekly**, tap the day under **On**.
4. Tap **Time** and choose it, then tap **Give the task**.

**In chat**

1. Write `@Blessing count the float every day at 7am`, or `@Blessing clean the freezer every Friday at 4pm`.
2. Write am or pm. In a repeating task written with neither, 1 to 6 is taken as the afternoon.
3. Check what Taskiem reads back, and tap **Yes**.

**What happens next:** each time, it is a new task. If today's time has not passed, today's task is given at once. If it has passed, the first one comes on the next day it is due. After that, the person gets each task at 6 in the morning on its day. One that is due before 7 comes an hour before it is due. A task not done stays open, and the next one comes beside it.

**To undo it:** press **Stop** beside it, under **Repeating** in **Tasks**. Tasks it made already stay.

### Give an order, an invoice, a bill or a low item to somebody

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Type `#` and the number, such as `#INV-0001`, and send it. A card shows under your words.
3. Press the card to open it, and press **Give this to…**.
4. The task is written for you, such as "Follow up invoice INV-0001". Change the words if you like.
5. Choose who it is for and when, and press **Give the task**.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**. Type `#` and the number, and send it.
2. On the card, tap **Give this to…**.
3. Say who it is for and when, and tap **Give the task**.

**In chat**

There is no such button on WhatsApp, Telegram or Slack. Name the thing in your words: `@Tunde pack order AD-XUWHK3 by 3pm`, or `@Tunde deliver Grace's order by 3pm`.

The same button is on the card that says one item is running low. That card shows only when **Chat tools** is on. When several items are low together, the card does not have it: write the task yourself.

| The card is about | The task starts as |
| --- | --- |
| An order | Pack order AD-XUWHK3 |
| An invoice | Follow up invoice INV-0001 |
| A bill | Check bill INV-0002 |
| An order to a supplier | Receive order, and its number |
| A low item | Restock Chapman |

**What happens next:** the person gets the task like any other. A task given with the button closes by itself: as done when the order is ready or completed, or the invoice is paid, and as called off when the order or invoice is cancelled. Whoever has it and whoever gave it are told why it closed, and that no photo is needed. A task about a bill, a supplier order or a low item stays open until somebody presses **Done**.

**To undo it:** call the task off in **Tasks**. The order or invoice does not change.

### Remind yourself

If your role may give tasks, choose your own name under **Who it is for**. Everybody else does it in chat. Nobody else sees a task you give yourself, not even an owner.

**On the web**

1. In the menu, choose **Tasks**, and press **Give a task**.
2. Choose your own name, and set a time with **By a time**.
3. Press **Give the task**.

**On the phone**

1. Open **Tasks** and tap **Give a task**.
2. Tap your own face, choose the day and time, and tap **Give the task**.

**In chat**

Write `remind me tomorrow at 10 to call Bisi`. Anybody can do this, whatever their role. See Words that work (`chat/words-that-work`).

**What happens next:** Taskiem tells you when the time comes, not before it: "Reminder: call the landlord". With **Any time**, it stays in your tasks and does not remind you.

**To undo it:** open **Tasks** and press **Done** on it.

## Every setting

Everybody who may give a task sets these, once for each task. None of them can be changed after the task is given.

### What is to be done

- **What it does:** the words the person reads.
- **Choices:** 1 to 200 characters.
- **Starts as:** empty. From a card, words about that thing.
- **When you change it:** you can change it only before you press **Give the task**.
- **Who can change it:** the owner, admin, shift manager or operator giving the task.
- **Where:** web, phone, and in your message in chat.

### Who it is for

- **What it does:** says who gets the task.
- **Choices:** one person in the business, or anyone in one role that somebody has. **Any owner** is not on the list. In chat you can write `@owner`.
- **Starts as:** nobody chosen.
- **When you change it:** after the task is given, use **Give to someone else** in **Tasks**. The old person is told, and the new one gets the task. You can give it a new time then, or keep the one it has.
- **Who can change it:** the owner, admin, shift manager or operator giving the task.
- **Where:** web, phone, and after the `@` in chat.

### When

- **What it does:** says when the task is due, and if it comes back.
- **Choices:** **Any time**, **By a time**, **Every day** (**Daily** on the phone) or **Every week** (**Weekly** on the phone).
- **Starts as:** **Any time**.
- **When you change it:** you cannot change it once the task is given, except that **Give to someone else** can set a new time. Or call the task off, or stop the repeating one, and give a new one.
- **Who can change it:** the owner, admin, shift manager or operator giving the task.
- **Where:** web, phone, and in your message in chat.

### The day and the time

- **What it does:** sets when the task is due. The person is reminded 30 minutes before. After it, the task is late and you are told.
- **Choices:** any day and any time, in Nigerian time. For **Every week**, one day of the week. A time that has passed is refused: "That time has passed. Choose a later one."
- **Starts as:** today for the day, Monday for a weekly task, and no time. You must choose a time.
- **When you change it:** only when you give the task to someone else.
- **Who can change it:** the owner, admin, shift manager or operator giving the task.
- **Where:** web and phone. In chat it is in your words. The table below says how chat reads them.

| You write | It is due |
| --- | --- |
| `by 7am` | 07:00 today, or tomorrow if that has passed |
| `by 5pm tomorrow` | 17:00 tomorrow |
| `tomorrow morning` | 08:00 tomorrow |
| `on Saturday`, with no time | 18:00 on Saturday |
| `by 3pm on 5 January` | 15:00 on that day |
| `in two hours` | two hours from now |
| `by 2`, with no am or pm | no time: "by 2" stays in the words of the task, and the question says so |
| nothing about time | no time |

### A photo when it is done

- **What it does:** the task can be finished only with a photo.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** you cannot change it once the task is given.
- **Who can change it:** the owner, admin, shift manager or operator giving the task.
- **Where:** web and phone. In chat, end your message with `with a photo` or `send a photo`.

## Messages it sends

- **To the person:** "Ada Obi asked you: count the float, by tomorrow 07:00", with **Done** and **Can't**.
- **To everyone in the role:** "Ada Obi asked any cashier: wash the coolers, by tomorrow 18:00. The first to take it has it.", with **I'll do it**. It says if a photo is wanted, and that they can also reply `I'LL DO IT`.
- **To you:** who took it, when one of a role does.
- **Where it goes:** the bell on the web, and every chat the person has linked: WhatsApp, Telegram and Slack. If they have none, it goes to their chat with Taskiem. On their phone it can also show as a notification, if they turned on **Alerts**.
- **To customers:** nothing.

These messages cannot be turned off.

## If something goes wrong

### I can't see Give a task

Your role may not give tasks. Ask an owner or an admin to give the task, or to change your role.

### They say they did not get it

- Open **Tasks**, **Everyone's**, and check that the task is there and has the right name.
- If they have no WhatsApp, Telegram or Slack linked, tell them to look in **Tasks** or in their chat with Taskiem.
- If their WhatsApp has been quiet for 90 days, it is resting and gets nothing. They must link it again. See Link your WhatsApp (`settings/link-whatsapp`).
- A sales person or somebody at the gate cannot open **Tasks**. The task reaches them on WhatsApp or Telegram, where they can write `my tasks`.
- Press **Remind** to send it again.

### What Taskiem says, and what to do

| What it says | What to do |
| --- | --- |
| "Say what is to be done." | Fill the first box. |
| "Keep what is to be done to 200 letters." or "Say what is to be done (up to 200 letters)." | Make it shorter. |
| "Choose who it is for." | Choose a person or a role. |
| "Choose the time it is due." or "Choose the day it is due." | Fill the time or the day, or choose **Any time**. |
| "Tunde would never see it: their role has no Tasks, and no WhatsApp or Telegram of theirs is linked" | A sales person or a gate keeper has no **Tasks** page. Ask them to link their WhatsApp first, or choose somebody else. |
| "that person is not in the business" | They were removed. Choose somebody else. |
| "no one in the business is an approver" | Nobody has that role. Choose another. |
| "Which one: Tunde or Tunde Alli? Say the whole name" | Two names fit. Write the whole name. |
| "Say what Tunde is to do, like: @Tunde count the cash float by 7am." | You sent only the name. Write the task after it. |
| "No one called Tunda is on your team. Who should do this" | The name is wrong. Tap the right one, or write it again. |
| "You are not linked with Amaka. Send link with Amaka" | After `@`, no one on your team has that name. Check the name under **Staff**. |
| "Your role in Ada's Kitchen does not give tasks. Ask an owner, or whoever runs the shift, to give it to Tunde." | Ask one of them. |
| "Only those who run the business give tasks." | Your role may not give tasks. |
| "No task made." | You answered no. Write it again. |

### I typed yes and nothing happened

The question waits 15 minutes. After that, or if you wrote something else first, write the task again.

## What it does not do

- It does not let you change the words of a task you gave. Call it off and give a new one.
- It does not give one task to several named people. Give each of them their own, or use a role.
- It does not repeat every month, every hour, or on two days of the week. For two days, make two weekly tasks.
- It does not end a repeating task on a date. You stop it.
- It does not give a task to a customer, or to a business you are linked with.
- It does not pay anybody for a task.

## Questions people ask

**I want everybody to sweep, not just the first one.** A task for a role is for one of them. Give each person their own.

**Can my cashier give another cashier a task?** No. Only an owner, an admin, a shift manager or an operator can.

**I gave a daily task at 10am for 7am. When does it start?** Tomorrow. Today's time has passed.

**Na wrong person I give am. How I go change am?** Open **Tasks**, **Everyone's**, and press **Give to someone else** (on the phone, tap the task first).

**Can I give work to my rider here?** If the rider is on your team, yes. To send out an order for delivery, see Giving orders to riders (`desk/giving-orders-to-riders`).

**Must they have WhatsApp?** No. They can see it in **Tasks** on the web or in the phone app.

## Related

- Do and follow tasks (`team/do-and-follow-tasks`): how staff answer, and how you remind, pass on or call off.
- Your staff (`team/your-staff`): the names on your team.
- Add staff (`team/add-staff`): somebody must be in the business before you can give them a task.
- What each role may do (`team/what-each-role-may-do`): who may give tasks.
- Words that work (`chat/words-that-work`): what else you can type, and reminders for yourself.
- Writing and sending (`chat/writing-and-sending`): typing `#` to show a card.
- Notifications (`settings/notifications`): hearing of tasks on your phone.
