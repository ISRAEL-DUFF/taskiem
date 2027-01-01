---
id: team/do-and-follow-tasks
title: Do and follow tasks
area: team
also_called: [my tasks, to-do list, finish a task, mark as done, DONE, "CAN'T", "I'll do it", late task, remind staff, reassign a task, cancel a task, call off a task, stop a repeating task, photo proof, tasks for staff, who has not done their work]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [api/staff_tasks.go, api/staff_clock.go, api/chat_office_do.go, api/chat_history.go, api/chat_briefing.go, api/whatsapp_chat.go, api/dispatch.go, api/desk.go, api/server.go, api/auth.go, engine/access/access.go, engine/media/image.go, web/src/pages/Tasks.tsx, web/src/pages/TaskiemChat.tsx, web/src/lib/tasks.ts, web/src/App.tsx, mobile/lib/chat/team_pages.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/pick_problem.dart]
verified: 96f1c2666
---

# Do and follow tasks

## What it is

**Tasks** is the list of what is to be done in the business. Staff see their own tasks there, and say when each one is done, or that they can't do it. Those who run the business see everyone's tasks: what is open, late, done or sent back.

You can do most of it from chat too, by tapping a button or typing `done`.

## When to use it

- You are staff, and somebody gave you a task.
- You finished it, or you cannot do it.
- You gave a task, and want to know if it was done.
- A task is late, and you want to remind the person, or give it to somebody else.
- A daily task is not needed any more.

## Words you will see

- **Mine** and **Everyone's** on the web, **Yours** and **Everyone's** on the phone: your own tasks, and all the tasks in the business.
- **Repeating**: tasks that come back every day or every week.
- **I'll do it**: you take a task that was given to your role.
- **Late**: the time has passed and it is not done.
- **Can't**, or **Sent back**: the person said they can't do it.
- **Called off**: it is not needed any more.
- **photo when done**: it needs a photo to finish.

## Where to find it

- **Web:** in the menu, choose **Tasks**. Or in **Chat**, open **Taskiem**, press the four small squares and choose **Tasks**.
- **Phone:** tap the **Today** tab, then **Your tasks** under **Your team**. That line shows only when you have an open task, or if you are an owner or an admin. Or tap **Chats**, then **Taskiem**, then the four small squares, then **Tasks**.
- **Chat:** write `my tasks` to Taskiem.

The four small squares show only when **Chat tools** is on for your business.

## Who can use it

**Everybody in the business** sees and answers their own tasks, and tasks for their role that nobody has taken.

**An owner, an admin, a shift manager and an operator** also see **Everyone's** and **Repeating**. They can remind, give to someone else, call off and stop, whoever gave the task. Others do not see these.

**A sales person who works only on the Desk, and a person at a school's gate,** cannot open Tasks or the Taskiem chat. If they have linked WhatsApp or Telegram, they can answer a task there.

A reminder you gave yourself is seen by you alone.

Nothing has to be turned on. WhatsApp, Telegram and Slack may not be on yet for every business.

## How to

### See what is on me

**On the web**

1. In the menu, choose **Tasks**. On a computer the tasks are in columns: **Late**, **Today**, **Later**, **Can't** and **Done**. On a small screen they are one list, the soonest at the top.
2. On each one, read when it is due and who gave it.
3. On a wide screen, press a task to open it beside the others. There you see everything about it, and every button.

**On the phone**

1. Open **Tasks**. Late ones are first, then **Open**, then **Sent back or called off**, then **Done**.
2. Tap a task to see all you can do with it.

**In chat**

1. Write `my tasks`.
2. Taskiem lists them with numbers: "1. Count the cash float, by 23:30, from Ada (with a photo)". It says who gave each one, which ones need a photo and which are late.

**What happens next:** nothing changes. Nobody is told that you looked.

**To undo it:** there is nothing to undo.

### Take a task that is for my role

When a task is for any cashier, every cashier sees it. The first to take it has it.

**On the web**

1. In the menu, choose **Tasks**.
2. Beside the task, press **I'll do it**.

**On the phone**

1. Open **Tasks**.
2. Beside the task, tap **I'll do it**.

**In chat**

Tap **I'll do it** under the message. If there is no button, reply `I'll do it`. If more than one is waiting for somebody, Taskiem lists them: reply `I'll do it 2` for the second one.

**What happens next:** it says "It is yours". The others no longer see it on their list, but nobody sends them a message. The person who gave it is told that you took it, and again when you finish. If you were second, you see "Blessing Eze has it already".

**To undo it:** you cannot put it back for the others. Press **Can't**, and the person who gave it can give it to somebody else.

### Say a task is done

**On the web**

1. In the menu, choose **Tasks**.
2. Beside the task, press **Done**.

**On the phone**

1. Open **Tasks**.
2. Beside the task, tap **Done**.

**In chat**

1. Tap **Done** under the message, or write `done`.
2. If you have more than one task, Taskiem lists them. Write `done 2` for the second one.
3. The numbers change each time a task leaves the list. If they have changed since you last saw them, Taskiem shows the new list and closes nothing.

**What happens next:** Taskiem says "Done. Thank you." The person who gave it is told the time, and how late it was if it was late.

**To undo it:** you cannot. Tell the person who gave it. They can give a new one.

### Finish a task that needs a photo

The photo can be a JPEG, PNG or WebP, up to 10 MB.

**On the web**

1. In the menu, choose **Tasks**.
2. Beside the task, press **Done, with a photo**.
3. Choose the photo. In a phone's browser, the camera may open.

**On the phone**

1. Open **Tasks** and tap **Done** beside the task.
2. Tap **Take a photo**, or **Choose from your photos** for one you have already.

**In chat**

1. First write `done`, with the number if you have more than one task, or tap **Done**.
2. Taskiem says "Send a photo of it to finish: Clean the freezer."
3. Send the photo in the same chat within 30 minutes.

**What happens next:** Taskiem says "Done, with the photo". The person who gave the task can open the photo in **Tasks**. If you do not send it within 30 minutes, the task stays open. Write `done` again.

**To undo it:** you cannot change the photo after you send it.

### Say I can't do a task

Give the reason, so that they know what to do next.

**On the web**

1. In the menu, choose **Tasks**. Press **Can't** on the task. On a wide screen, press the task first.
2. Type the reason under **Why**, such as "No fuel".
3. Press **Send it back**.

**On the phone**

1. Open **Tasks** and tap the task itself, not its button.
2. Tap **Can't do it**.
3. Type the reason and tap **Send it back**.

**In chat**

1. Write `can't` and the reason: `can't no fuel`.
2. If you have more than one task, write the number first: `can't 2 no fuel`.
3. The **Can't** button sends it back at once. Taskiem then asks why: reply `can't` and the reason within 15 minutes, and they are told.

**What happens next:** the person who gave it is told, with your reason. It is no longer yours to do.

**To undo it:** you cannot take it back yourself. Ask them to give it to you again.

### See how everyone's tasks are going

For an owner, an admin, a shift manager and an operator.

**On the web**

1. In the menu, choose **Tasks**, then **Everyone's**.
2. **Late**, **Can't** and **Done** are columns, or words beside a task on a small screen. **Called off** shows on the task. A task sent back shows the reason.
3. If a photo was sent, press **See the photo**. On a wide screen, press the task first.

**On the phone**

1. Open **Tasks** and tap **Everyone's**. The top says how many are done, open and late.
2. Tap a task, then **See the photo** if there is one. It opens in your browser.

**In chat**

You cannot see everyone's tasks in chat. The morning briefing says how many are due today and how many are late.

**What happens next:** nothing changes. You see open tasks, and those done, sent back or called off in the last 7 days.

**To undo it:** there is nothing to undo.

### Remind the person

This sends them a message at once. You can remind once in 10 minutes for each task.

**On the web**

1. In the menu, choose **Tasks**, then **Everyone's**.
2. Beside the task, press **Remind**.

**On the phone**

1. Open **Tasks** and tap **Everyone's**.
2. Beside the task, tap **Remind**.

**In chat**

When a task is late, Taskiem tells the person who gave it. Tap **Remind** under that message.

**What happens next:** you see "Reminded Tunde". They get "Ada Obi reminds you: buy ice", with the name of whoever pressed **Remind**. For a task nobody has taken, everyone in the role gets the message again.

**To undo it:** a message sent cannot be called back.

### Give a task to someone else

You can do this with an open task, or one that was sent back.

**On the web**

1. In the menu, choose **Tasks**, then **Everyone's**.
2. Press **Give to someone else** on the task. On a wide screen, press the task first.
3. Under **Who it is for now**, choose a person or a role. Fill **A new time (optional)** if the old one will not do.
4. Press **Give it**.

**On the phone**

1. Open **Tasks** and tap **Everyone's**.
2. Tap the task, then **Give to someone else**.
3. Tap the person or the role.
4. If the task has a time, tap **Keep the time it has**, or **Choose a new time**.

**In chat**

You cannot pass on a task in chat. Use the web or the phone.

**What happens next:** the new person gets it as a new task. The one who had it is told "Given to someone else" and "You need not do it now." The time stays the same unless you choose a new one. The person who first gave the task is told that you gave it to someone else. The result still goes to them, not to you.

**To undo it:** give it back in the same way.

### Call a task off

**On the web**

1. In the menu, choose **Tasks**, then **Everyone's**.
2. Press **Call off** on the task, and say yes to the question. On a wide screen, press the task first.

**On the phone**

1. Open **Tasks** and tap **Everyone's**.
2. Tap the task, then **Call it off**. Tap **Call it off** again, or **Keep it** to stop.

**In chat**

You cannot call off a task in chat. Use the web or the phone.

**What happens next:** the person who has it is told "Called off" and "Nothing more to do." If it was for a role and nobody has taken it, everyone in the role is told. If somebody else gave it, they are told that you called it off.

**To undo it:** you cannot open it again. Give a new task.

### Stop a repeating task

**On the web**

1. In the menu, choose **Tasks**, then **Everyone's**.
2. Go down to **Repeating**. Beside the task, press **Stop**, and say yes.

**On the phone**

1. Open **Tasks** and tap **Repeating**.
2. Beside the task, tap **Stop**, then **Stop it**.

**In chat**

You cannot stop a task you gave to staff in chat. Use the web or the phone.

**What happens next:** no more tasks come from it. Tasks it made already stay open: call them off if they are not needed. Nobody is told.

**To undo it:** give the repeating task again.

## Every setting

There is nothing to set here. What is to be done, who, when and the photo are set when the task is given. See Give a task (`team/give-a-task`).

## Messages it sends

| Who | When | What it says |
| --- | --- | --- |
| The person who has it, or everyone in the role | 30 minutes before it is due, once | "Soon: Boil the water, by 22:11" |
| The person who has it, or everyone in the role | Somebody presses **Remind** | "Ada Obi reminds you: buy ice" |
| The person who has it | It is given to someone else | "Given to someone else: buy ice" |
| The person who has it, or everyone in the role if nobody took it | It is called off | "Called off: count the float" |
| Whoever gave it | Somebody in the role takes it | "Tunde has taken it: wash the coolers" |
| Whoever gave it | Somebody else gives it to another person, or calls it off | "Sam gave it to Blessing: buy ice", or "Sam called it off: buy ice" |
| Whoever has it and whoever gave it | The order or invoice it is about is finished or cancelled | "Closed: Pack order AD-XUWHK3", and why |
| Whoever gave it | It is done | "Tunde did: Boil the water. Done at 21:58 (3 hours late)." |
| Whoever gave it | It is sent back | "Tunde can't: Count the cash float", and the reason |
| Whoever gave it | The time passes, once | "Print the menu is 1 hour 36 minutes late (Tunde)", with **Remind** |

A task given less than 30 minutes before its time gets no "Soon" message.

Each message goes to the bell on the web, and to every chat the person has linked: WhatsApp, Telegram and Slack. With none linked, it goes to their chat with Taskiem. On a phone it can also show as a notification, if **Alerts** is turned on there. These messages cannot be turned off. Customers are told nothing.

A task about an order or an invoice closes by itself when the order is ready, completed or cancelled, or the invoice is paid or cancelled. Whoever has it and whoever gave it are told.

## If something goes wrong

### The Done button does nothing

In the Taskiem chat on the web and in the phone app, a task's buttons work for as long as the task is open, on older messages too. Buttons about other things work only on the newest message, for 30 minutes. If a task's button is gone, the task is closed or is no longer yours: open **Tasks** to see.

### My photo is not taken

- In chat, write `done` first, then send the photo. A photo sent before that is not kept: Taskiem asks if it is for the task, and tells you to reply `done` and send it again.
- If 30 minutes have passed since `done`, write `done` again.
- If the photo is over 10 MB, take a smaller one.

### I can't see a task somebody says they gave me

- Another person may have taken it, if it was for your role.
- You may be in more than one business. Tasks shows the business you have open.
- Your role may have changed.
- Ask them to look under **Everyone's** and see whose name is on it.

### I can't see Everyone's

Your role shows only your own tasks. Only an owner, an admin, a shift manager or an operator sees all.

### What Taskiem says, and what to do

| What it says | What to do |
| --- | --- |
| "this task needs a photo when it is done" | Send the photo with **Done, with a photo**. |
| "add the photo (up to 10 MB)" | The photo did not come through. Send it again. |
| "the photo is over 10 MB; send a smaller one" or "That photo is over 10 MB. Send a smaller one." | Take a smaller photo. |
| "that time has passed; choose a later one" | Choose a time that is still to come. |
| "The numbers have changed. Your tasks:" and the list | Write `done` and the number it has now. |
| "that is not a photo (a JPEG, PNG or WebP)" | Choose a photo, not a document. |
| "the photo could not be kept; try again" or "The photo could not be kept. Send it again in a moment." | Wait a little and send it again. If it fails again, take a smaller photo. |
| "The photo did not come through. Send it again." | Send it again. |
| "Taskiem isn't allowed to use your camera." | In your phone's settings, allow **Camera** for Taskiem. |
| "Blessing Eze has it already" | Somebody took it before you. There is nothing for you to do. |
| "that task is for Tunde" or "that task is for any cashier" | It is not yours. An owner cannot press **Done** for somebody else either. |
| "that task is done", "that task is sent back" or "that task is called off" | It is closed. |
| "They were reminded a moment ago." | Wait 10 minutes, or call them. |
| "You have no tasks open." | Nothing is on you now. |
| "That task is no longer here." | It was removed, or it belongs to a business you left. |
| "only those who run the business see everyone's tasks" or "Only those who run the business remind people of tasks." | Ask an owner or an admin. |
| "You're offline. Try again when you're back online." | Find network, then try again. |

### The person who has the task left the business

When somebody is removed, their open tasks go back to whoever gave them, and that person is told. Their repeating tasks stop. Give the work to somebody else.

## What it does not do

- It does not let you change a task's words or photo choice after it is given. The time changes only when you give it to someone else.
- It does not let an owner mark somebody else's task as done.
- It does not show tasks closed more than 7 days ago.
- It does not stop a daily task from piling up. If yesterday's is not done, it stays beside today's.
- It does not cut anybody's pay for a late task.
- It does not show a history of who had a task before.

## Questions people ask

**How do I know the freezer was really cleaned?** Ask for a photo when you give the task. Then open **Tasks**, **Everyone's**, **See the photo**.

**I press Done by mistake. How I go take am back?** You no fit. Tell the person wey give you the task, make them give you another one.

**Two of us are cashiers. Must both of us do it?** If it says "for any cashier", only one does it: the first to take it.

**Will my oga know I was late?** Yes. When the time passes, they are told once. When you finish, they are told how late it was.

**Who sees my reason for "can't"?** The person who gave the task, and everybody who can open **Everyone's**.

**I am an owner and I did the task myself. How do I close it?** Give it to yourself with **Give to someone else**, then press **Done**. Or call it off.

## Related

- Give a task (`team/give-a-task`): giving one, and what each choice means.
- A staff member's page (`team/a-staff-members-page`): how many tasks a person did in a period.
- Your staff (`team/your-staff`): what happens when somebody is removed.
- What each role may do (`team/what-each-role-may-do`): who sees everyone's tasks.
- Words that work (`chat/words-that-work`): what you can type, and reminders for yourself.
- Cards that need you (`chat/cards-that-need-you`): the morning briefing, with its count of tasks.
- Notifications (`settings/notifications`): hearing of tasks on your phone.
