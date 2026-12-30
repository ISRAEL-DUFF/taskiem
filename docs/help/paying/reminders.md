---
id: paying/reminders
title: Reminders for saved dates
area: paying
also_called: [reminder, remind me, my reminders, birthday reminder, insurance is due, licence expires, renewal date, rent due, service due, vehicle papers, stop reminding me, remember a date]
for: [owner, staff, person]
who_can_see: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
who_can_change: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
needs: []
on: [web, phone, chat]
sources: [api/saved_reminders.go, api/saved_reminders_test.go, api/saved_pick.go, api/chat_actions.go, api/chat_office_do.go, api/chat_office_find.go, api/you_chat.go, api/push.go, api/storefront_orders.go, api/saved.go, engine/saved/saved.go, engine/lang/messages/en.json, web/src/pages/Saved.tsx, web/src/pages/SavedKinds.tsx, mobile/lib/chat/saved_one.dart, mobile/lib/chat/saved_accounts.dart]
verified: 2f3ed8539
---

# Reminders for saved dates

## What it is

When something you saved has a date in it, Taskiem can tell you when that date comes. Save your van with the day its insurance is due, then type `remind me when @van insurance is due`. On that day, from 8 in the morning, Taskiem tells you.

A reminder comes back every year, unless you say it is for one time only. It is for you alone: the person who asked is the person who is told.

You set reminders by asking Taskiem in chat, on the web or on the phone. There is no reminder button on the saved thing itself.

## When to use it

- The insurance or papers of your van run out once a year and you forget.
- Your shop's rent is due on the same day each year.
- A generator must be serviced on a certain day.
- You want to remember a customer's or a relative's birthday.
- You want to see every reminder you asked for, or stop one.

## Words you will see

- **Saved thing**: something you keep in Taskiem under a short name, such as `@van`.
- **Date field**: a place for a date on a saved thing, such as Insurance due.
- **Birthday**: the date on a saved person.
- **each year**: the reminder comes back every year.
- **just once**: words you add so that it comes one time only.
- **Remind me of a date**: the button in the Taskiem chat's menu that sets a reminder.
- **Your reminders**: the button that lists them.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem**. Type `menu`, choose **Saved things**, then **Remind me of a date** or **Your reminders**.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Type `menu`, tap **Saved things**, then **Remind me of a date** or **Your reminders**.
- **Chat:** type `my reminders`, or `remind me when @van insurance is due`.

Your saved things page does not show your reminders. Ask with `my reminders`.

## Who can use it

Everybody. In a business, any member of staff can set a reminder on a saved thing of the business, and on their own saved things. It is told only to the person who asked. If two people want to be told, each of them asks.

**To put a date on the business's saved thing,** you must be an owner or an admin, or be in a role that may manage saved things. On your own saved things, you do it yourself.

You do not see other people's reminders, and they do not see yours. An owner cannot see or stop a reminder a member of staff set.

Somebody who leaves the business is no longer told about the business's things.

Nothing has to be turned on. Being told on WhatsApp, Telegram, Slack or by a phone notification may not be on yet for every business.

## How to

### Put a date on a saved thing first

A reminder needs a date to read. Two sorts of saved things have one: a person has a **Birthday**, and a kind you made yourself can have date fields, such as Insurance due.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then press **Open saved accounts**.
2. For a person, press **Save something** and **Choose** beside **A person**, or press **Change** beside one you have. Fill in **Birthday** and save.
3. For a van, a generator or a shop, press **Make a kind** first. Give it a field for the date. Then save the thing with its date.

**On the phone**

1. Tap the **Chats** tab, the three dots at the top, then **Settings**, then **Saved things**.
2. Open the person and choose the **Birthday**, or tap **Make a kind** and give it a field for the date.
3. Save the thing with its date.

**In chat**

You cannot add a date field by typing. Use the web or the phone.

**What happens next:** the date is kept with the saved thing. Nobody is reminded yet. You must ask for the reminder.

**To undo it:** open the saved thing and clear the date. Any reminder on that date stops.

### Set a reminder

**On the web**

1. In your chat with Taskiem, type `menu`. Choose **Saved things**, then **Remind me of a date**.
2. Under **Which saved thing?**, press its name or type it, such as `van`.
3. Under **Which of its dates?**, type which one, such as `insurance`. Leave it empty if the thing has only one date.
4. Press **Remind me of a date**.

**On the phone**

1. In your chat with Taskiem, type `menu`. Tap **Saved things**, then **Remind me of a date**.
2. Say which saved thing and which of its dates, then send it.

**In chat**

- Each year: `remind me when @van insurance is due`.
- One time only: `remind me when @van insurance is due just once`.
- Days before: `remind me 7 days before @van insurance is due`, or `a week before`, or `the day before`.
- A birthday: `remind me on @chidi's birthday`.

**What happens next:** Taskiem says the day, such as "I'll remind you on 3 Mar 2027 that @van's Insurance due is due, and each year after." With days before, it says both days: "I'll remind you on 24 Feb 2027, 7 days before @van's Insurance due (3 Mar 2027), and each year after." Read the day and check it is the right one. If that day has passed this year, it takes the same day next year.

**To undo it:** type `stop reminding me about @van`.

### See your reminders

**On the web**

1. In your chat with Taskiem, type `menu`.
2. Choose **Saved things**, then **Your reminders**.

**On the phone**

1. In your chat with Taskiem, type `menu`.
2. Tap **Saved things**, then **Your reminders**.

**In chat**

Type `my reminders`.

**What happens next:** you get a list, the nearest day first: "@van: Insurance due, 3 Mar 2027, each year". One set for days before says so too. In a business chat it shows your reminders on the business's things and on your own. Things you asked to be reminded to do, such as "call Bisi, tomorrow at 10:00", are at the end.

**To undo it:** there is nothing to undo. You are only looking.

### Change a reminder

The reminder follows the date on the saved thing. Change the date and the reminder moves with it.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then press **Open saved accounts**.
2. Press **Change** beside the thing, put in the new date and press **Save**.
3. In chat, type `my reminders` and check the new day.

**On the phone**

1. Tap the **Chats** tab, the three dots, **Settings**, then **Saved things**.
2. Open the thing, change the date and save.
3. In chat, type `my reminders` and check the new day.

**In chat**

To change from every year to one time only, ask again with the words `just once`. To change back, ask again without them. To change the date itself, use the web or the phone.

**What happens next:** everybody who has a reminder on that date is told on the new day.

**To undo it:** put the old date back, and check with `my reminders`. A reminder that ended does not come back by itself: ask for it again.

### Stop a reminder

**On the web**

In your chat with Taskiem, type `stop reminding me about @van`. There is no button for it.

**On the phone**

In your chat with Taskiem, type `stop reminding me about @van`. There is no button for it.

**In chat**

Type `stop reminding me about @van`.

**What happens next:** Taskiem says "No more reminders about @van." This stops every reminder you have on `@van`, not only one of its dates. Other people's reminders on it go on.

**To undo it:** ask for the reminder again.

## Every setting

### How often

- **What it does:** says if the reminder comes back.
- **Choices:** every year, or one time.
- **Starts as:** every year.
- **When you change it:** ask again, with or without `just once`. The new one takes the place of the old one.
- **Who can change it:** the person who set it.
- **Where:** in the words you type to Taskiem.

### How many days before

- **What it does:** says if you are told ahead of the date.
- **Choices:** on the day, or any number of days before, up to 180. You can also say weeks or months: a month is 30 days.
- **Starts as:** on the day.
- **When you change it:** ask with the number you want. A reminder 7 days before and one on the day are two reminders, and you can have both.
- **Who can change it:** the person who set it.
- **Where:** in the words you type to Taskiem, such as `remind me 7 days before @van insurance is due`.

### The hour it is told

- **What it does:** says when in the day you are told.
- **Choices:** none. It is from 8 in the morning, Nigerian time, on the day itself, or on the day you asked for before it.
- **Starts as:** 8 in the morning.
- **When you change it:** you cannot.
- **Who can change it:** nobody.
- **Where:** nowhere. It is the same for everybody.

## Messages it sends

Only the person who asked is told. The person whose birthday it is, and the other staff, get nothing.

| Reminder on | Where you are told | What it says |
| --- | --- | --- |
| A saved thing of the business | The bell. Also your WhatsApp, Telegram or Slack if you linked one. If you linked none, your chat with Taskiem. | "@van: Insurance due", then "Delivery van: Insurance due is today (3 Mar 2027)." |
| A saved thing of your own | A notification on your phone or browser if you allowed them, and the WhatsApp or Telegram you linked yourself. Not the bell. | "@chidi: Birthday", then "Chidi: Birthday is today (15 Jan 2027)." |

One set for days before says how long is left: "Delivery van: Insurance due is 3 Mar 2027, in 7 days."

If you marked the date as sensitive when you made the kind, Taskiem never says it: not when you set the reminder, not in `my reminders`, and not in the reminder.

For your own saved things, if you have not allowed notifications and have linked no WhatsApp or Telegram, nothing reaches you. Taskiem says so when you set one: "I have no way to reach you yet." Allow notifications, or link WhatsApp or Telegram.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "@van holds no date to remind you of. Give its kind a date field on the Saved page." | Add a date field to that kind of thing, or save a birthday on the person. A bank account or a place has no date. |
| "Which of @van's dates? Insurance due, Service due." | Say it again with one: `remind me when @van insurance is due`. |
| "@van has no Insurance due saved." | The field is there but empty. Fill in the date first. |
| "@van's Service due was 1 Nov 2026, which has passed. Change it on the Saved page, or ask for a reminder each year." | You said just once and the day has gone. Change the date, or leave out `just once`. |
| "You have no reminders." | You have set none, or they ended because the thing or its date was removed. |
| "You have no reminders about @van." | There is nothing to stop. Check the name with `my reminders`. |

**"How many days before? Say it with a number, up to 180 days".** Taskiem did not understand how long before. Say it with a number: `remind me 7 days before @van insurance is due`.

**A birthday with "just once" is refused.** The birthday holds the year the person was born, which has passed. Ask without `just once`, and stop it after it comes.

**The reminder did not come.** Type `my reminders` and look at the day. For something of the business, look in the bell. Check too that nobody removed the saved thing or cleared its date: that stops the reminder and nobody is told.

**"remind me every Friday to…" does something else.** Words like "every Friday" are not about a saved date. This page is only for dates you saved.

## What it does not do

- It does not repeat each week or each month. It is each year, or once.
- It cannot be told to somebody else. Each person asks for themselves.
- It does not pay, renew or buy anything.
- It does not send a birthday message to the person.
- It does not have a page or a calendar of its own.
- It cannot stop one date of a thing and keep the others. Stop them all, then ask again for the one you want.
- It does not remind customers about invoices or bookings. That is somewhere else.

## Questions people ask

**How I go take remember my car papers?** Save the car with the date its papers end. Then type `remind me when @car` and the name of that date, `is due`.

**What time will it tell me?** From 8 in the morning, Nigerian time, on that day.

**Can it tell me a week before?** Yes. Type `remind me 7 days before @van insurance is due`.

**Can my manager get it too?** Yes, when they ask for it themselves. The thing must be one of the business's, so they can see it.

**Will Chidi know I saved his birthday?** No.

**I renewed the insurance. Do I set a new reminder?** No. Put the new date on the saved thing. The reminder moves. If you asked for it `just once` and it already came, it is gone: ask again.

**What if I delete the saved thing?** Its reminders go with it, everybody's.

**Does it work without WhatsApp?** For the business's things, yes: you are told in the bell and in your chat with Taskiem. For your own things you need notifications allowed, or a linked WhatsApp or Telegram.

**Can I set a reminder on a Smarto?** Yes, for the birthday of a person in it. If it holds more than one person's details, Taskiem asks which.

**What if the date is 29 February?** In a year with no 29 February you are told on 1 March.

**Can Taskiem remind me to call somebody tomorrow?** Yes, type `remind me tomorrow at 10 to call Bisi` and say yes. That is a reminder to do something, not a saved date. It shows in `my reminders` too.

## Related

- Saved things (`paying/saved-things`): saving a person with a birthday.
- Your own kinds (`paying/your-own-kinds`): making a kind with a date field, such as a van.
- Smartos (`paying/smartos`): one name for all of a person's details.
- Do and follow tasks (`team/do-and-follow-tasks`): work you give to yourself or to staff.
- Debtors (who owes you) (`invoices/who-owes-you`): reminding customers to pay.
