---
id: team/a-staff-members-page
title: A staff member's page
area: team
also_called: [staff profile, employee record, job title, staff hours, usual hours, work schedule, rota, roster, staff salary record, pay for your records, how my staff is doing, staff performance, sales by staff, hours worked, my week, my day, my month, my hours, my figures, note about staff, days missed, late days]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/StaffPerson.tsx, web/src/lib/team.ts, web/src/pages/Payroll.tsx, mobile/lib/chat/team_pages.dart, mobile/lib/app/links.dart, mobile/lib/chat/storefront_orders_page.dart, api/staff_profile.go, api/staff_figures.go, api/staff_pay.go, api/staff_clock.go, api/staff.go, api/server.go, api/auth.go, engine/access/access.go, engine/db/migrations/00418_staff_profiles.sql]
verified: bdc756d52
---

# A staff member's page

## What it is

Everybody who works with you has a page of their own. It shows their job, their usual hours, what you pay them, and how they are doing: hours worked, sales, orders and tasks. You keep it up to date yourself.

The pay on this page is a note for you. Taskiem pays nobody because of it.

## When to use it

- You want to write down somebody's job, hours and pay.
- You want Taskiem to tell you when somebody is late. It needs their usual hours.
- You want to know what a cashier sold this week, or how many hours they worked.
- You want to call a worker, or pay one.
- You are staff, and you want to see your own hours and sales.

## Words you will see

- **Usual hours**: the days and times a person normally works.
- **Pay, for your records**: the amount, and if it is for an hour, a day, a week or a month.
- **Hours** (web) or **Hours worked** (phone): time between clocking in and out. A shift still open counts up to now.
- **Late**: they clocked in more than 15 minutes after their usual start.
- **Did not come** (web) or **missed** (phone): a day in their usual hours with no clock-in, once 3 hours have passed.
- **Orders worked** (web): how many orders they did something on.
- **Handovers** (web) or **Till** (phone): the cash they counted when they handed over a shift, against the cash sold in that shift. **short** means less, **over** means more.
- **Where we pay them**: the bank account linked to them, for payments outside payroll.
- **Payrolla**: the service that pays salaries.

## Where to find it

- **Web:** in the menu, under Team, choose **Staff**, and press the person's name. On a wide screen it opens beside the list.
- **Phone:** tap the **Today** tab. Under **Your team**, tap **Staff**, then the person.
- **Chat:** the page is not in chat. For your own figures, type `my week`.

## Who can use it

An **owner** and an **admin** can open and change the page of everybody, their own too. So can somebody with a role of your own that may manage members.

- Only an **owner** can say where a person is paid.
- **Pay** shows only to somebody who may pay people. That is the owner, unless you gave it to another role.
- An admin sees the pay and the note you wrote, but only the last 4 digits of the phone number.

A **staff member** cannot open this page, not even their own. They do not see their pay record or the note. In chat, everybody can ask for their own figures.

## How to

### See how somebody is doing

**On the web**

1. In the menu, under Team, choose **Staff**, and press the person's name.
2. Find "How Tunde is doing".
3. Press **Today**, **This week** or **This month**. The week starts on Monday, the month on the 1st.

**On the phone**

1. Tap the **Today** tab, then **Staff**, then the person.
2. At the top, tap **Today**, **This week** or **This month**.
3. Read **Hours worked** and what is under it, such as "late once · 1 day missed". **This week** also shows each day, coloured if they came, were late or missed.
4. Go down for **Sales**, **Tasks** and **Till**.

**In chat**

You cannot ask for another person's figures in chat.

**What happens next:** nothing changes, and the person is not told. If they never clock in, the hours say **None clocked**, or **None** on the phone.

**To undo it:** there is nothing to undo.

### If you are staff: see your own figures

**On the web**

There is no page for it. Open **Chat**, then **Taskiem**, and type `my week`.

**On the phone**

There is no page for it. Tap the **Chats** tab, then **Taskiem**, and type `my week`.

**In chat**

Type `my day`, `my week` or `my month`, on WhatsApp, Telegram or in your Taskiem chat. `my hours` and `my figures` give this week too.

**What happens next:** Taskiem answers with your hours, how often you were late, days you did not clock in, your sales, your handovers, the orders you worked and your tasks. It leaves out what you have none of. For example: "Your week (from Mon 28 Dec): Hours: 15 hours 47 minutes over 3 shifts, late once. Sales: ₦480,000 in 26 sales (cash ₦148,800, transfer ₦247,400, POS ₦83,800)."

**To undo it:** there is nothing to undo.

### Change somebody's job, hours, pay or note

**On the web**

1. Open the person's page and press **Change**.
2. Fill in what you want. You can leave anything empty.
3. Under **Usual hours**, tick each day they work. Two times show: when they start and when they finish.
4. Press **Save**.

**On the phone**

1. Open the person's page. Beside **Their job**, tap **Change**.
2. Fill in what you want. Tap **Started** to choose the day.
3. Under **Usual hours**, tap each day they work, then tap a time to change it.
4. Tap **Save**.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Saved". The person is not told. From now on, Taskiem uses the new hours to say who is late. **Late** and missed days already shown are counted again with the new hours.

**To undo it:** press **Change** again and put back what was there. Taskiem does not keep the old words for you.

### Call or write to somebody

**On the web**

There is no button. The page shows their number, or their email if no WhatsApp is linked.

**On the phone**

1. Open the person's page.
2. Tap **Call**, or **WhatsApp**.

The buttons show only if their WhatsApp is linked. For an admin, who sees only 4 digits, **WhatsApp** does not show and **Call** does not reach them.

**In chat**

You cannot do this in your chat with Taskiem.

**What happens next:** your phone's dialler or your own WhatsApp opens. You are writing as yourself, not as Taskiem.

**To undo it:** there is nothing to undo.

### Pay somebody

This is for money outside payroll, such as wages for a day, an advance or expenses paid back. Money sent cannot be called back in Taskiem. An owner must link their account first: see What staff may pay.

**On the web**

1. Open the person's page and press **Pay** at the top.
2. Check the account under "To the account linked to". Type the amount.
3. Press **Check and pay**, and confirm.

**On the phone**

1. Open the person's page and tap **Pay**.
2. Type the amount, check it, and confirm.

**In chat**

Not from this page. Pay someone tells how to pay by typing.

**What happens next:** the money goes to the linked account. What it is for starts as **wages**, and you can change it. The rest, such as who must approve, is in Pay someone.

**To undo it:** you cannot. Ask the person to send it back.

### Link or unlink where somebody is paid

**On the web**

1. Open the person's page. Under **Where we pay them**, an owner presses **Link an account**, or **Change** or **Unlink**.
2. Choose one of your saved bank accounts and press **Link this account**.
3. Confirm with your passkey, or a code from your authenticator app.

**On the phone**

1. Open the person's page. Under **Where we pay them**, an owner taps **Link**, **Change** or **Unlink**.
2. Choose the account, say yes, and confirm with your passkey.

**In chat**

You cannot do this in chat.

**What happens next:** the page shows the account with only its last 4 digits. What staff may pay explains the rest.

**To undo it:** link the first account again.

## Every setting

### Job title

- **What it does:** says what they do in your own words. It gives no rights: the role does that.
- **Choices:** up to 60 letters, such as Head chef. Or empty.
- **Starts as:** empty. The phone then shows their role.
- **When you change it:** it shows on their page at once.
- **Who can change it:** an owner or an admin.
- **Where:** their page, **Change**, on the web and the phone.

### The day they started

- **What it does:** shows how long they have been with you. Days before it are never counted as missed.
- **Choices:** a date, up to a year from now. Or none. The phone calls it **Started**.
- **Starts as:** empty.
- **When you change it:** missed days are counted again. Days before they joined on Taskiem are never counted, whatever you choose.
- **Who can change it:** an owner or an admin.
- **Where:** their page, **Change**, on the web and the phone.

### Pay, for your records

- **What it does:** keeps what you agreed to pay. Nothing is paid, and payroll does not read it.
- **Choices:** ₦0 to ₦1,000,000,000, for **an hour**, **a day**, **a week** or **a month**. Or empty.
- **Starts as:** empty, and shows **Not set**.
- **When you change it:** the page shows the new amount. The old one is not kept.
- **Who can change it:** an owner or an admin. Only they see it.
- **Where:** their page, **Change**, on the web and the phone.

### Usual hours

- **What it does:** tells Taskiem when to expect them, so it can say who is late and end a shift they forgot.
- **Choices:** each day on or off, with one start and one finish. If the finish is before the start, the shift ends the next day: 20:00 to 04:00 is a night shift.
- **Starts as:** no days. A day you turn on starts as 08:00 to 16:00.
- **When you change it:** it counts at once, also for days already past. With no hours set, nobody is ever late.
- **Who can change it:** an owner or an admin.
- **Where:** their page, **Change**, on the web and the phone.

### Note

- **What it does:** keeps something about the person for you, such as "Holds the keys to the back store".
- **Choices:** up to 500 letters. Or empty.
- **Starts as:** empty.
- **When you change it:** the new note takes the place of the old one.
- **Who can change it:** an owner or an admin. The person does not see it, unless they are one.
- **Where:** their page, **Change**, on the web and the phone.

### Where we pay them

- **What it does:** says which account **Pay** on their page sends to.
- **Choices:** one of your business's saved bank accounts, or none.
- **Starts as:** none.
- **When you change it:** the next payment goes to the new account.
- **Who can change it:** an owner, with a passkey. On the web, a code from an authenticator app works too.
- **Where:** their page, on the web and the phone.

## Messages it sends

None. The person is not told when you open or change their page, or link their account. Messages about a payment are in Pay someone.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot open staff pages. | For your own figures, type `my week` in chat. |
| "A job title is at most 60 letters." or "A note is at most 500 letters." | It is too long. | Make it shorter. |
| "The pay is a number of naira, like 80000." | There is a letter in the amount, such as 80k. | Type only the number. |
| "the pay is from ₦0 to ₦1,000,000,000" | The amount is too big. | Type a smaller one. |
| "Wednesday starts and ends at the same time." | The two times are the same. | Change one of them. |
| "Give Monday's hours, like 08:00 and 16:00." | A time is empty. | Fill it in, or turn the day off. |
| "the day they started is a date, like 2026-03-01" | The date is not real, or is more than a year from now. | Choose another day. |
| "not found" | The person was removed from the business. | Go back to **Staff**. |
| Hours say **None clocked**, but they came | They did not type `in`. | Ask them to clock in. You cannot add hours for them. |
| A shift is far too long | They forgot to clock out, and Taskiem ended it. | On the web, open **Staff**, choose the **Day**, and press **Correct** beside the shift. |
| Sales are lower than you expect | Only sales the person recorded themselves count, not sales by somebody else, and not ones undone. | Ask each cashier to record from their own account. |
| There is no **Pay** | No account is linked, or you may not pay people. | An owner links the account. |
| "No bank accounts saved yet. Save theirs under Saved, then link it here." | Your business has no saved account. | Save their account in Saved things. |
| "Only an owner says where a staff member is paid." | You are not an owner. | Ask an owner. |

Other refusals about linking and paying are in What staff may pay.

## What it does not do

- It does not pay salaries. Those are paid through Payrolla.
- It does not work out wages from the hours and the pay.
- It does not let you change a clock-in or a clock-out.
- It does not take two shifts in one day in **Usual hours**. A person can still clock in twice.
- It does not show a date range of your own, or last month.
- It does not change their name, phone number or role.

If you use payroll, the web page also has **In Payrolla** and **Add to payroll**, for those who may see or prepare the payroll. On the phone both are lines under **Where we pay them**.

## Questions people ask

**Can my cashier see what I wrote about them?**
No. Only owners and admins see the pay and the note.

**I put the pay as ₦80,000 a month. Will Taskiem pay it?**
No. It is only for your records.

**Tunde works Monday to Saturday, 8 to 4. How do I set it?**
Open his page, press **Change**, turn on each day from Monday to Saturday, and press **Save**. Each day starts as 08:00 to 16:00.

**Our guard works from 8 at night to 6 in the morning. Can I set that?**
Yes. Put 20:00 to 06:00. The shift ends the next day.

**Can I see how my staff did last month?**
No. The page shows today, this week and this month only.

**Does the till line mean my cashier took money?**
It only says that the cash counted was less or more than the cash sales recorded. Money that was in the till before the shift makes it look over.

## Related

- Your staff (`team/your-staff`): the list, and removing somebody.
- Clock in and out (`team/clock-in-and-out`): where the hours come from, and who is told about somebody late.
- What staff may pay (`paying/what-staff-may-pay`): linking a person's account, step by step.
- Pay someone (`paying/pay-someone`): the amount, the check and the confirmation.
- Members and their roles (`team/members-and-roles`): changing what a person may do.
- Hand a shift over (`team/hand-a-shift-over`): the cash counted at the end of a shift.
- Selling at the counter (`shop/selling-at-the-counter`): recording the sales that count here.
- Add to payroll (`payroll/add-to-payroll`): the **Add to payroll** button.
- Do and follow tasks (`team/do-and-follow-tasks`): the tasks counted here.
