---
id: payroll/payroll-team
title: Payroll team
area: payroll
also_called: [people on payroll, payroll staff, employees, workers in Payrolla, change salary, raise pay, increase salary, cut pay, change department, end employment, remove from payroll, sack, staff left, who is on payroll]
for: [owner, staff]
who_can_see: [owner, a role you made that may see or prepare the payroll]
who_can_change: [owner, a role you made that may prepare the payroll]
needs: [Payrolla connected]
on: [web, phone, chat]
sources: [web/src/App.tsx, web/src/pages/PayrollTeam.tsx, web/src/pages/Payroll.tsx, web/src/lib/payrollteam.ts, mobile/lib/chat/payroll_team.dart, mobile/lib/chat/payroll_page.dart, mobile/lib/chat/payments_page.dart, api/payroll_team.go, api/payroll_team_heard.go, api/payroll_chat_words.go, api/chat_office_find.go, api/staff_profile.go, engine/access/access.go, engine/lang/messages/en.json]
verified: f03e7c9a9
---

# Payroll team

## What it is

**Team** in Payroll lists everybody your business pays through Payrolla: their monthly pay, their department and the bank account they are paid into.

Payrolla, a separate company, keeps this list. Taskiem shows it and lets you change it. A change you save here is made in Payrolla.

This is not the same as **Staff** under Team in the menu. Staff is who works with you in Taskiem. A person can be on one list and not on the other.

## When to use it

- You raise or cut somebody's pay.
- Somebody moves to another department, or their name was typed wrong.
- Somebody stops working for you and must not be paid any more.
- You want to check who is on the payroll before you prepare a month.

## Words you will see

- **Monthly pay**: the full pay for a month, before tax and pension are taken off.
- **Basic, housing and transport**: parts that a monthly pay can be split into.
- **New pay starts**: the first day of the new pay.
- **In your staff**: this person is linked to a staff member in Taskiem.
- **Account change waiting**: a new salary account was asked for, and nobody has approved it yet.
- **Has left** (web) or **Left** (phone): their employment has ended in Payrolla.
- **Staff not in Payrolla**: your Taskiem staff who are not linked to anybody on the payroll.

## Where to find it

- **Web:** in the menu, under Money, choose **Payroll**, then **Team**.
- **Phone:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**, then **Payroll**. Under **People**, tap **Team**.
- **Chat:** type `payroll team`. You get the names of up to 6 people, how many more there are, and a link.

## Who can use it

**An owner** sees and changes everything here.

**Other staff** need a role you made. With **payroll.read** they see the list and the pay, and change nothing. With **payroll.prepare** they also add people, change pay and end employment. A role with **payroll.approve** alone does not open Team.

**The ready-made roles**, such as Admin, Shift manager and Cashier, do not see this page. Making your own roles may need a plan that has it.

Changing somebody's pay does not wait for an approval. So give **payroll.prepare** only to a person you trust with everybody's pay.

## How to

### See who is on the payroll

**On the web**

Open **Payroll**, then **Team**. Each line shows the pay, the department, the bank and the last 4 digits of the account. People who have left are at the end. On a wide screen, press a name to open the person beside the list, with their phone, email and what you can change.

**On the phone**

Open **Payroll**, then **Team**. At the top you see how many people there are and what they are paid a month together, before deductions. If you may change them, tap a person to see their account and what you can do.

**In chat**

Type `payroll team`. The chat gives names only, never the pay.

**What happens next:** nothing changes, and nobody is told.

**To undo it:** there is nothing to undo.

### Change somebody's pay

If the pay is split into basic, housing and transport, the web's form shows the three parts. Change them too when you change the pay. Together they cannot be more than the monthly pay. The web's form also has **Pension is taken from this pay**. On the phone and in chat you change the total only: the parts and the pension stay as they were. The phone's form says that names, parts and pension are changed on the web.

**On the web**

1. On **Team**, find the person and press **Change**. On a wide screen, press their name first.
2. Type the new **Monthly pay**. To give or change the parts, use **Basic**, **Housing** and **Transport**, under **Split into basic, housing and transport**.
3. Under **New pay starts**, choose the day.
4. Press **Save**.

**On the phone**

1. On **Team**, tap the person, then **Change details or pay**.
2. Type the new **Monthly pay**.
3. Tap **New pay starts** and choose the day.
4. Tap **Save**.

**In chat**

1. Type the person's name with 's, and the new amount: `raise Zainab's pay to 250k from january`. You can also say `cut`, `reduce`, `change` or `set`, or only `Zainab's pay to 250k`. With no month, it starts today.
2. Read the question. It shows the old pay, the new pay and the day.
3. Press **Yes**.

**What happens next:** you see "Their new pay starts 1 January 2027." Payrolla uses it when a payroll is worked out from that day. A payroll already locked does not change. Taskiem does not tell the person.

**To undo it:** change it again to the old amount, parts and day.

### Change a name, an email or a department

**On the web**

1. On **Team**, find the person and press **Change**. On a wide screen, press their name first.
2. Type the new **First name**, **Last name**, **Email** or **Department**.
3. Press **Save**.

**On the phone**

1. On **Team**, tap the person, then **Change details or pay**.
2. Type the new **Department** or **Email**, and tap **Save**. Names are changed on the web.

**In chat**

For the department only, type `move Zainab to sales` and press **Yes**.

**What happens next:** it is changed in Payrolla at once. The person is not told by Taskiem.

**To undo it:** change it back the same way.

### End somebody's employment

You cannot bring them back from Taskiem, so be sure first. It takes effect today, and you cannot choose a later day. If they must be paid for this month, wait until that payroll is locked.

**On the web**

1. On **Team**, find the person and press **End employment**. On a wide screen, press their name first.
2. Read the warning, and press **Yes, end it today**. To stop, press **Keep them**.

**On the phone**

1. On **Team**, tap the person, then **End employment**.
2. Tap **Yes, end it today**.

**In chat**

Type `end Musa's employment` or `remove Musa from payroll`, then press **Yes**.

**What happens next:** the page says their employment ended today, and they are left out of any payroll worked out from now on. They stay on the list as having left. They also stay in your staff in Taskiem. To remove them there too, open **Staff** and see Your staff.

**To undo it:** Taskiem has no button for it. Do it in Payrolla.

## Every setting

### Monthly pay

- **What it does:** says what the person earns in a month, before anything is taken off.
- **Choices:** any amount up to ₦100,000,000.
- **Starts as:** what you typed when you added them.
- **When you change it:** the new pay counts from the day you choose. Past payslips do not change.
- **Who can change it:** an owner, or a role you made that may prepare the payroll.
- **Where:** web, **Team**, **Change**. Phone, **Team**, the person, **Change details or pay**. Chat, `raise Zainab's pay to 250k`.

### New pay starts

- **What it does:** says from which day the new pay counts.
- **Choices:** a day. On the phone, from a year back to two years ahead. In chat, `from january`, `from 1 january` or `from next month`.
- **Starts as:** today.
- **When you change it:** it holds for this change of pay only. Without a new monthly pay, it changes nothing.
- **Who can change it:** an owner, or a role you made that may prepare the payroll.
- **Where:** beside the monthly pay on the same form.

### Department

- **What it does:** says where the person works. It shows on their payslip.
- **Choices:** any words, or nothing.
- **Starts as:** what you typed when you added them.
- **When you change it:** it shows at once. Their pay does not change.
- **Who can change it:** an owner, or a role you made that may prepare the payroll.
- **Where:** web, **Team**, **Change**. Phone, **Team**, the person, **Change details or pay**. Chat, `move Zainab to sales`.

## Messages it sends

- **To the person, when you change their pay, name or department, or end their employment:** Taskiem sends nothing. Tell them yourself.
- **To the owners, when somebody linked to Payrolla is removed from your staff in Taskiem:** "Still in Payrolla", asking if you want to end their employment there too. It comes in the bell on the web, and on their linked WhatsApp or Telegram, or else by email. The chat and the email can be turned off under **Things to put right**, on the web in **Settings**, **Notifications**. It ends nothing by itself. Its link opens **End employment** for that person.

WhatsApp, Telegram and email may not be on yet for every business.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Give their monthly pay." | Type an amount in naira |
| "The monthly pay can be ₦100,000,000 at most." | Type a smaller amount |
| "That amount doesn't look right. Say it like: 100k, or ₦100,000." | Write the amount again in chat, up to ₦100,000,000 |
| "Say when the new pay starts, like: from january, or from 1 january." | Use a month or a day with its month |
| "There's no one called Ngozi in Payrolla." | Type `payroll team` and use the name you see |
| "Musa Ali has left already." | Their employment ended. Bring them back in Payrolla |
| "Their basic, housing and transport add up to more than that." (phone and chat) | On the web, open **Team**, press **Change**, and give smaller parts with the new pay |
| "That phone number doesn't look right." or "That email doesn't look right." | Check it and type it again |
| "Payrolla has no such person or account change. It may have been removed." | Open the page again |
| "You can't do that to the payroll here. Ask the owner." | Your role may not prepare the payroll |
| "You do not have access to this. An owner can give it to you, under Team." | You need a role with **payroll.read** or **payroll.prepare** |
| "Payrolla is no longer connected. Reconnect Payrolla." | The owner connects it again |
| "Something went wrong on our side. Try again in a minute." | Wait a minute and press the button again |
| "Payrolla did not answer just now; try again in a minute." | Wait a minute and try again |

### Save stays grey

Nothing on the form has changed yet, or an amount is not right.

### Somebody on the payroll is also under Staff not in Payrolla

They are not linked. Do not add them again. Link them under **Staff in Payrolla**. When Taskiem finds one person on the payroll with the same email, phone or name, it says "Looks like" and the name. If the email or the phone is the same, there is no **Add to payroll** beside them.

## What it does not do

- It does not change a phone number. Do that in Payrolla.
- It does not keep a job title. Use the department.
- It does not set a last day in the future.
- It does not pay anybody. Pay goes out with a payroll that was approved.
- It does not change one month only. For that, use a bonus or a deduction.
- It does not show the full account number.
- It does not remove somebody from your staff in Taskiem.
- It does not change many people's pay at once.

## Questions people ask

**I raised her pay in the middle of the month. What will she get?** Payrolla works that out from the day you chose. Look at the payroll before you approve it.

**Does my worker know when I change the pay?** Taskiem does not tell them. They see it on their next payslip.

**If I change the total only, what happens to basic, housing and transport?** They stay as they were, and so does the pension. To change them, use **Change** on the web.

**Can my manager change his own pay?** If his role may prepare payroll, he can change the pay of anybody on this list. The person who approves should check each month what is new.

**Must I end employment in two places?** Yes, if they are in your staff too. Remove them from **Staff** in Taskiem, and end their employment here.

**Will he still get this month's pay after I end his employment?** If the payroll is already locked, it is paid. If it is worked out after today, he is left out.

**How do I change a worker's bank account?** Press **New account** on the web, or **New salary account** on the phone. An approver must approve it.

## Related

- Add someone to payroll (`payroll/add-to-payroll`): a new person.
- Account changes (`payroll/account-changes`): a new salary account, and approving it.
- Staff in Payrolla (`payroll/staff-in-payrolla`): linking your staff to people on the payroll.
- Bonuses and deductions (`payroll/bonuses-and-deductions`): more or less pay for one month.
- Prepare a payroll (`payroll/prepare-payroll`): the month's payroll.
- Your staff (`team/your-staff`): removing somebody from Taskiem.
- Members and their roles (`team/members-and-roles`): giving a role that may prepare payroll.
