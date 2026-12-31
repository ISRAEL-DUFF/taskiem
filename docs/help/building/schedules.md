---
id: building/schedules
title: Schedules
area: building
also_called: [on a schedule, set the time, change the time of a reminder, every day, every Monday, every month, How often, timer, alarm, cron, time zone, "This schedule was set up by hand", automatic every week]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web, chat]
sources: [web/src/canvas/PlainPickers.tsx, web/src/lib/plaincanvas.ts, web/src/lib/home.ts, web/src/pages/Editor.tsx, web/src/builder/triggers.ts, engine/ingest/cron.go, engine/ingest/triggers.go, engine/runtime/unpaid.go, engine/runtime/limits.go, api/whatsapp_build.go]
verified: 98fa5d1ab
---

# Schedules

## What it is

A **workflow** is a job Taskiem does by itself. A schedule tells it which days, and at what time. Each time it does the job is one **run**.

For example, Baba Tunde has three shops in Ibadan. Every Monday at 07:30 Taskiem reminds each shop to count its stock. He chose **Every week**, **on Monday** and 07:30 one time.

The time is Lagos time, wherever you are, unless somebody has set another time zone by hand. The page names the zone beside the time.

## When to use it

- A job must be done every hour, every day, every week or every month.
- You want a daily total, a weekly list of who owes you, or a monthly reminder to pay rent.
- A reminder comes too early or too late, and you want to move it.

If the job should start when something happens, such as an order, a schedule is not the right start.

## Words you will see

- **On a schedule**: the card, or the choice, that makes a workflow start at a time.
- **How often**: every day, every weekday, every week, every month or every hour. The box shows the choice, not these words.
- **Weekday**: Monday to Friday.
- **next**: in the table **Where it starts**, the next time it will run.
- **Cron**: a short code for days and times, for technical people only.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Workflows**, press the workflow, then the **Settings** tab. The schedule is under **When it runs**.
- **Phone:** under **Today**, **Running for you**, the app names your first workflow and when it runs. To change one, use your phone's browser.
- **Chat:** say the time when you ask for the workflow, such as `build every Monday at 7:30 remind me to count stock`.

## Who can use it

- **See a schedule:** an owner, an admin, a builder, an operator, an approver, an auditor and a viewer. The list of workflows shows it under **Starts**, such as "Every Monday at 07:30".
- **Set or change it:** an owner, an admin and a builder.
- **Publish the change:** an owner and an admin.

A cashier and a shift manager do not see workflows. They read "You do not have access to this. An owner can give it to you, under Team."

Saying it in chat needs building with AI, which may not be on yet for every business. Then chat says "Building with AI is not set up on this Taskiem. You can build workflows in the web app."

## How to

### Set the days and the time

**On the web**

1. Open the workflow and press the **Settings** tab.
2. Go to **When it runs**. In **It runs**, choose **On a schedule** if it is not chosen.
3. In the first box, choose how often, such as **Every week**.
4. For a week, choose the day, such as **on Monday**. For a month, choose the day from 1 to 28.
5. Choose the time. For **Every hour**, choose the minutes, such as **at 15 minutes past**.
6. Read the line under it. It says it back, such as "Every Monday at 07:30, Lagos time."
7. Press **Publish**. **Save draft** only keeps it, and the old time goes on.

**In chat**

Say the days and the time when you ask for a new workflow. Read step 1 of what Taskiem shows, such as "Every day at 08:00 (Africa/Lagos time)", before you say `yes`. You cannot change the time of a workflow you already have in chat.

**What happens next:** it runs by itself at the next time you chose. It does not run at once when you publish. If you chose 07:30 and it is now 09:00, the first run is on the next day that fits.

**To undo it:** put the old time back and press **Publish**. To stop it, type `stop` and the workflow's name in your chat with Taskiem.

### Check when it will run next

**On the web**

1. Open the workflow and press the **Settings** tab.
2. Go down to **Where it starts**. The line says "next", and the day and time.

It is in the schedule's own time zone, and the zone is named, such as "Mon 4 Jan, 07:30, Lagos time". So it is right even if your computer is set to another place. After you publish, the line shows the new time.

**In chat**

There is no list of next times in chat. Type `status` to see what ran in the last 24 hours.

**What happens next:** you are only looking.

**To undo it:** there is nothing to undo.

### Set days and times the simple choices do not have

This is for a technical person: twice a day, Monday to Saturday, or another time zone. If you do not know what this is, you do not need it. Without it, you can also make two workflows with two different times.

**On the web**

1. An owner or an admin turns on **Show the technical parts** in **Settings**, **Secrets & settings**, under **Advanced**.
2. Open the workflow's **Settings** tab. Under **Trigger** there are two boxes, **Cron** and **Time zone**.
3. In **Cron**, type five fields: minute, hour, day, month, weekday.
4. In **Time zone**, type its name, or leave it empty for Lagos.
5. Press **Publish**.

| To run | Cron |
| --- | --- |
| At 08:00 and 17:00, Monday to Saturday | `0 8,17 * * 1-6` |
| Every 15 minutes | `*/15 * * * *` |
| At 09:00 on the 31st, in months that have one | `0 9 31 * *` |
| At 06:00 on 1 January | `0 6 1 1 *` |

**In chat**

You cannot do this in chat.

**What happens next:** with the technical parts off again, the page says "This schedule was set up by hand. Turn on Advanced in Settings to change it, or start again: choose a schedule."

**To undo it:** first empty **Time zone** and publish, if one was set. Then press **choose a schedule**. It starts again at every weekday, 09:00. If a time zone is still kept, the line under it names that zone.

## Every setting

### How often

- **What it does:** says on which days it runs.
- **Choices:** **Every day**; **Every weekday (Monday to Friday)**; **Every week**, with the day; **Every month**, with a day from 1 to 28; **Every hour**.
- **Starts as:** **Every weekday (Monday to Friday)** for a new workflow. A template brings its own.
- **When you change it:** it counts once you press **Publish**. The new schedule takes the place of the old one.
- **Who can change it:** an owner, an admin and a builder. An owner or an admin publishes.
- **Where:** web, the workflow's **Settings** tab, **When it runs**.

### The time

- **What it does:** says at what time of the day it runs.
- **Choices:** any hour and minute, in Lagos time, or in the zone the page names.
- **Starts as:** 09:00.
- **When you change it:** it counts once you press **Publish**.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the workflow's **Settings** tab, beside how often.

### Minutes past the hour

- **What it does:** for **Every hour** only, says at which minute.
- **Choices:** **on the hour**, or **at 15**, **30** or **45 minutes past**.
- **Starts as:** **on the hour**.
- **When you change it:** it counts once you press **Publish**.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the workflow's **Settings** tab, beside how often.

### Cron

- **What it does:** sets the days and times with a code.
- **Choices:** five fields, in this order: minute, hour, day, month, weekday.
- **Starts as:** `0 9 * * 1-5`, which is every weekday at 09:00.
- **When you change it:** it counts once you press **Publish**.
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the workflow's **Settings** tab, under **Trigger**, only with the technical parts on.

### Time zone

- **What it does:** says which place's clock the schedule follows.
- **Choices:** the name of a zone, such as `Africa/Lagos` or `Europe/London`.
- **Starts as:** `Africa/Lagos`. Empty means the same.
- **When you change it:** it counts once you press **Publish**. The simple choices name the zone that is kept, such as "London time".
- **Who can change it:** an owner, an admin and a builder.
- **Where:** web, the workflow's **Settings** tab, under **Trigger**, only with the technical parts on.

## Messages it sends

The schedule itself sends nothing. When the time comes, the steps send what they say. Think of the hour: a text to customers set for 02:00 goes out at 02:00.

If a planned run could not start, because the plan is not paid, your plan's limit was reached, or a service it needs is not connected, Taskiem tells the owners: "A scheduled workflow did not start". It comes in the app, and on the WhatsApp or Telegram they linked. It comes once a week for each reason, not each time.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| It did not run at the time | It is a draft, or it was stopped in chat. | Look at **Where it starts** on its **Settings** tab. If there is no line with "next", press **Publish**. |
| It runs at the old time | The change is saved but not published. | Press **Publish**. |
| It runs an hour early or late | A time zone was set by hand. The line under the time names it. | Turn on the technical parts, empty **Time zone** and publish. |
| It missed some days, then went on | Your Taskiem plan was unpaid, or too many runs were waiting. A missed time is skipped, and the owners are told. | Pay the plan. Press **Start run** to do the missed job now. |
| "This schedule was set up by hand." | Somebody used **Cron**. | Press **choose a schedule**, or turn on the technical parts. |
| "cron … never fires" | No such day exists, such as 31 February. | Correct **Cron**. |
| "unknown timezone …" | The name is wrong. | Type `Africa/Lagos`, or empty the box. |
| "Not published yet.", and a line with "cron" | The code does not have its five fields. | Correct it, or press **choose a schedule** with the technical parts off. |

If Taskiem itself was down at the time, the workflow runs once when it is back, not once for each time it missed.

## What it does not do

- It does not know public holidays. **Every weekday** runs on a holiday too.
- A monthly schedule cannot be on day 29, 30 or 31, or on "the last day", with the simple choices. Cron can do day 31, but only in the months that have one: it has no "last day" either.
- One schedule has one time a day. For two times, make two workflows, or use **Cron**.
- It has no end date. It goes on until you stop it.
- You cannot skip one day only. You can stop it, and start it again later.

## Questions people ask

**Is it Lagos time if I am in London?**
Yes. It follows Lagos time, not your phone or computer.

**I published at 10:00 a reminder for 09:00. When is the first one?**
On the next day that fits.

**Can I be reminded of rent on the 30th?**
Choose day 28, which every month has. A technical person can set the 30th with **Cron**.

**Can I run it now, without waiting?**
Yes. Press **Start run**. The schedule goes on as before.

**Does every run count in my plan?**
A run uses the texts and messages its steps send. No plan has a daily limit of runs, unless one was set for your business.

## Related

- What starts a workflow (`building/what-starts-a-workflow`): the other ways to start.
- Start a run (`building/start-a-run`): doing the job now.
- Templates (`building/templates`): daily and weekly jobs that are ready.
- Publish a workflow (`building/publish-a-workflow`): making a new time count.
- Activity (`building/activity`): seeing if it ran.
- Settings for the whole business (`settings/business-settings`): **Show the technical parts**.
- Plans and limits (`settings/plans-and-limits`): how many runs may go at once.
