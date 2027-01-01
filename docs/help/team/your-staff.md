---
id: team/your-staff
title: Your staff
area: team
also_called: [staff list, team, my workers, employees, people in my business, who is at work, who is late, in today, remove staff, sack a worker, delete a staff member, staff left, On Chat, Web Only, call someone who is late, "you cannot remove yourself"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Staff.tsx, web/src/lib/team.ts, web/src/App.tsx, web/src/lib/navGroups.ts, mobile/lib/chat/team_pages.dart, mobile/lib/chat/today_tab.dart, mobile/lib/app/links.dart, mobile/lib/chat/storefront_orders_page.dart, api/staff.go, api/staff_clock.go, api/staff_tasks.go, api/roles.go, api/riders.go, api/server.go, api/payroll_team_heard.go, engine/alerts/owners.go, api/chat_office_said.go, engine/access/access.go, engine/db/migrations/00266_chat_signup.sql]
verified: 96f1c2666
---

# Your staff

## What it is

One page with everybody who works in your business. You see who is at work today, who is late, what each person does, and who has not answered your invitation. You also remove somebody here when they leave.

## When to use it

- You are not at the shop and want to know who has come.
- Somebody is late and you want to call them.
- A worker has left, and must not see your business again.
- You want to open one person's page, to see their hours or change their job.

## Words you will see

- **Today**: who clocked in today, and who is late. On the web, change **Day** to see another day.
- **In Now** (web) or **In** (phone): clocked in, and not out yet.
- **Not In Yet** (web) or **Late** (phone): 15 minutes or more after their usual start, and not clocked in.
- **Gone** (phone): came today and clocked out.
- **Not in** (phone): not clocked in today, and not marked late. It is also what you see before they are due.
- **closed by Taskiem**: the person did not clock out, so Taskiem ended the shift.
- **handed over**: the shift ended when they handed it over.
- **On Chat**: their WhatsApp is linked, so Taskiem can write to them there. **On Telegram**: it is their Telegram.
- **Web Only** (web) or **on the web only** (phone): neither is linked.
- **Waiting to join**: people you invited who have not answered. One that ran out stays for two weeks and says so.

## Where to find it

- **Web:** in the menu, under Team, choose **Staff**.
- **Phone:** tap the **Today** tab. Under **Your team**, tap **Staff**. The page is called **Team**.
- **Chat:** type `who is in`. The full list is on the web and the phone.

## Who can use it

An **owner** and an **admin** see the page and can remove people. So can somebody with a role of your own that may manage members.

A **shift manager** and an **operator** cannot open the page, but they can type `who is in` in chat.

Everybody else does not see **Staff** in the menu or on the **Today** tab. If they open its address, they read "You do not have access to this. An owner can give it to you, under Team."

An owner sees whole phone numbers. An admin sees only the last 4 digits.

## How to

### See who is at work today

**On the web**

1. In the menu, under Team, choose **Staff**.
2. Look at **Today**. On a wide screen it is beside the list; if somebody's page is open there, close it with **✕**. Late people come first, with the time they were due. Then each shift, with the time it started and ended. If a time is wrong, press **Correct**. See Clock in and out.

**On the phone**

1. Tap the **Today** tab, then **Staff** under **Your team**. The line there already says how many are in and how many are late.
2. At the top, **In today** says how many came, such as "3 of 5". Under it is each person, with their time.

**In chat**

Type `who is in`. Taskiem answers "In now: Kemi Balogun (since 08:02). Not in yet: Tunde (due 08:00)." or "No one is clocked in."

**What happens next:** nobody is told that you looked. The phone page brings itself up to date every 30 seconds. On the web, open the page again.

**To undo it:** there is nothing to undo.

### Call somebody who is late

**On the web**

There is no button to call. The person's number is beside their name if their WhatsApp is linked.

**On the phone**

1. Tap the **Today** tab, then **Staff**.
2. Tap **Call Kemi** under "Kemi Alabi is late".

The button shows only when one person is late and their WhatsApp is linked. If several are late, tap each person and use **Call** on their page. An admin sees only 4 digits of the number, and has no **Call**: ask an owner for the number.

**In chat**

You cannot call from chat.

**What happens next:** your phone's own dialler opens with the number.

**To undo it:** there is nothing to undo.

### Remove somebody from the business

They lose every role they have in your business at once, and cannot open it again. You cannot open their page after that either, so first write down what you need from it, such as hours worked. To take away only one role, use **Members & keys**.

**On the web**

1. In the menu, under Team, choose **Staff**.
2. Press the person's name, then **Remove**. On a small screen, **Remove** is beside the person in the list.
3. Read the question. It says what they lose, that their open tasks go back and that tasks that repeat for them stop. Say yes.

**On the phone**

1. Tap the **Today** tab, then **Staff**, and tap the person.
2. At the bottom, tap **Remove Tunde from the business**.
3. Tap **Remove**, or **Keep them** to stop.

**In chat**

You cannot remove anybody in chat.

**What happens next:**

- You see "Tunde removed". The person is not told.
- What they did stays, such as the sales they recorded. Their page, with their hours and your note, can no longer be opened.
- Tasks that were on them go back to whoever gave each one, who is told "Back to you: Clean the freezer". Tasks that repeat for them stop. Tasks they gave to others now belong to the person who removed them.
- The bank account linked to them is unlinked. The saved account itself stays.
- Orders they were working on are let go, so another person can take them.
- If they are in Payrolla, their employment there goes on. The owners are asked if they want to end it.
- Their own Taskiem account stays theirs. If yours was their only business, Taskiem answers them "Your Taskiem account has no business at the moment."

**To undo it:** add them again with the same number. When they tap **Join**, their page comes back with their hours, usual pay and your note. The account you pay them to must be linked again, and tasks do not come back to them.

## Every setting

There is nothing to set up on this page. Each person's usual hours, which decide who is late, are on their own page.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Back to you: Clean the freezer. Tunde left the business, so the task is yours again. Give it to someone else in Tasks." | The one who gave the task, in the bell and on linked chats. Not the one who removed the person | You remove somebody with open tasks | No |
| "Still in Payrolla" | The owners, in the bell and on a linked chat | You remove somebody who is linked to Payrolla | The chat message, yes: **Settings**, **Notifications**. The bell, no |

The person you remove gets no message. The message about somebody late is on Clock in and out.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "you cannot remove yourself" | You pressed it for your own name. On your own name the button does not show. | Ask another owner or admin. |
| "only an owner can remove an owner" | You are an admin. | Ask an owner. |
| "a business keeps at least one owner" | This is the only owner. | Make somebody else an owner first. |
| "you cannot give or take away the role approver: it can do what you may not:" and what it can do | The person has a role that can do something yours cannot. | Ask an owner to remove them. |
| "not found" | The person was removed already. | Open the page again. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot open Staff. | Type `who is in`, or ask an owner. |
| "Only those who run the business see who is in." | Your role may not ask this in chat. | Ask your manager. |
| A person is at work, but is not **In Now** | They did not clock in. | Ask them to type `in` to Taskiem. |
| A person did not come, but nobody shows as late | They have no usual hours for today, or their shift has ended. | Look at their usual hours and at **Time keeping** on their page. |
| "No name yet" | They joined with no name typed. | Nobody can add it now. To have it, remove them and add them again with their name. |
| The removed person still shows under **Today** | The page has not refreshed. | Open the page again. |

## What it does not do

- It does not tell a person that you removed them.
- It shows one day at a time. For a person's week or month, open their page.
- It does not search or sort. Late people and shifts have their own place at the top.
- It does not let anybody leave by themselves. An owner or an admin removes them.
- It does not stop somebody for a few days. You remove them, or you leave them.

## Questions people ask

**I sacked somebody. Is removing them enough?**
It takes away everything they can do in your business on Taskiem.

**Will I lose the sales they recorded?**
No. What they did stays. Only their own page, with their hours, can no longer be opened.

**What if I only want to change what they do?**
Do not remove them. Change their role on **Members & keys**.

**Why can I not see my staff member's phone number?**
It shows only when their WhatsApp is linked. Telegram gives no number. If you are an admin, you see the last 4 digits.

**Can my cashier see this list?**
No. Only owners and admins can.

**Can two owners remove each other?**
Yes, but the last owner always stays.

## Related

- Add staff (`team/add-staff`): inviting somebody, and people waiting to join.
- A staff member's page (`team/a-staff-members-page`): one person's hours, sales, job and pay.
- Clock in and out (`team/clock-in-and-out`): how people get on this list as in or late.
- Members and their roles (`team/members-and-roles`): taking one role away, and making an owner.
- Give a task (`team/give-a-task`): what goes back when somebody leaves.
- What staff may pay (`paying/what-staff-may-pay`): the account linked to a person.
