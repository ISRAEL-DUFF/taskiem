---
id: voice/voice-settings
title: Voice settings
area: voice
also_called: [turn voice on, turn voice off, switch off microphone, record at once, keep recordings, recording time, big figure waits, big amount, voice minutes, minutes used, voice used up, evening reminder, bring notes back, names I listen for, names sent, Use your voice, open voice settings, "This month's voice is used up"]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/Voice.tsx, web/src/pages/Settings.tsx, web/src/voice.tsx, mobile/lib/voice/voice_settings.dart, mobile/lib/voice/voice_mic.dart, mobile/lib/screens/you.dart, mobile/lib/chat/taskiem.dart, api/voice_commands.go, api/voice_allowance.go, api/voice_v2.go, api/voice_used.go, api/chat_office_find.go, engine/access/access.go, engine/stock/evening.go, engine/runtime/limits.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Voice settings

## What it is

One page decides how your business talks to Taskiem: whether the microphone is on, what is recorded without asking, how long recordings are kept, and which amounts wait for a tap. It also shows how many voice minutes the month has used.

The settings are for the whole business, not for one person. Only **Typing by voice** is your own.

## When to use it

- You want nothing recorded until somebody has checked it.
- You want recordings gone sooner, or kept for a year.
- Big amounts are recorded too easily, or ordinary ones keep waiting.
- Your voice minutes may run out before the month ends.
- You want to see which names leave Taskiem with a recording.

## Words you will see

- **Record at once**: a sale goes into your books as soon as you say it.
- **A big figure**: an amount so large that Taskiem asks before it records it.
- **Learnt**: Taskiem works out the big figure from your own sales.
- **Voice minutes**: how long your business may speak to Taskiem in a month. Your plan decides it.
- **Names I listen for**: names sent with a recording, so that they are heard right.
- **Hearing**: the part of the page with names and languages.

## Where to find it

- **Web:** press the small tray beside **Say it**, then **Voice settings**. Or open **Settings**, then **Secrets & settings**, and press **Voice**.
- **Phone:** tap the round microphone in the bottom bar, then **Settings**. With or without a microphone, you can also tap the **Chats** tab, the three dots, then **Settings**, and under **Voice** tap **Talking to Taskiem**.
- **Chat:** type `open voice settings` to Taskiem and open the link it sends. For the minutes, type `voice minutes`.

## Who can use it

**An owner and an admin** can change everything here. A role of your own that may manage members can too.

**Other staff** can open the page and read it, but the switches do not move for them. The page says "Those who manage the business change these." They do not see the month's minutes on the page, or **Languages**. They can turn **Typing by voice** on and off for themselves.

Gate staff and sales people who only work the order desk do not have the page.

Voice may not be on yet for every business. Where Taskiem's own team has not turned on speech, **Use your voice** says "Not heard here yet: the microphone shows once it can be", and there is no microphone.

### Which names are sent, and which are not

Speech is turned into words by a company outside Taskiem. Some names go with each recording, so that "Jollof rice" or "Tunde" is written right.

| Names | Sent? |
| --- | --- |
| Your products | Yes |
| Staff and riders | Yes, first names only |
| A school's words: subjects, classes, assessments, fees | Yes |
| A rider's words: the businesses, references and areas of the rides they hold | Yes |
| The banks people pay most, such as OPay and GTBank | Yes, for those who may pay |
| Customers and suppliers | No list is sent |
| Students and families | No list is sent |

The page says "No list of them is sent". If you say a customer's name aloud, it is in the recording, and the recording is sent.

When you have many products, only as many names as fit are sent. The page says so.

## How to

### Change a setting

**On the web**

1. Open **Voice settings**.
2. Press the switch or the choice you want. It is saved at once, with "Saved".

**On the phone**

1. Tap the round microphone, then **Settings**.
2. Tap the switch. For **Keep recordings** and **A big figure waits**, tap the row and choose.

**In chat**

You cannot change these in chat. Type `open voice settings` to get the page.

**What happens next:** it works from the next thing anybody says. Staff are not told.

**To undo it:** put it back the same way. But recordings already deleted because you chose a shorter time do not come back.

### Turn voice off, or on again

**On the web**

1. Open **Voice settings**.
2. Press **Use your voice**.

**On the phone**

1. Tap the round microphone, then **Settings**, and tap **Use your voice**.
2. To turn it on again there is no microphone to tap. Tap the **Chats** tab, the three dots, then **Settings**. Under **Voice**, tap **Talking to Taskiem**, then **Use your voice**.

**In chat**

You cannot do it by typing. `open voice settings` gives you the page.

**What happens next:** the microphone goes for everybody. Typing by voice stops too. A voice note to Taskiem on WhatsApp or Telegram is answered "Voice is off for this business, so nothing was recorded", with who can turn it on. The Taskiem chat on the web shows no microphone. What was said before stays on the **Voice** page.

**To undo it:** press **Use your voice** again.

### Set your own big figure

**On the web**

1. Under **A big figure waits**, press **Set your own amount**.
2. Type the amount in **A big figure waits over (₦)** and press **Save**.

**On the phone**

1. Tap **A big figure waits**, then **Your own amount**.
2. Type the amount and tap **Save**.

**In chat**

You cannot do this in chat.

**What happens next:** with ₦5,000 set, "sold 2 jollof rice, 7,000" waited with "₦7,000 for 2 plates Jollof rice: is that right?", and "sold 1 jollof rice, 3,500" was recorded at once. An amount equal to the figure does not wait; one over it does.

**To undo it:** press **Use the learnt figure**, or choose **Learnt** on the phone.

### See how many voice minutes are left

**On the web**

1. Open **Voice settings**, and go down to **This month**. An owner or an admin sees it.

**On the phone**

1. Tap the round microphone, then **Settings**. **Voice minutes this month** is at the top, for an owner or an admin.

**In chat**

1. Type `voice minutes` to Taskiem. Anybody on the team can ask.

**What happens next:** the page shows minutes used, how many voice notes and how many people. Chat answers like this: "You have 293 voice minutes left this month. You have used 7 of 300. Today you can still speak for 54 minutes." When the month is used up, it does not speak of today.

**To undo it:** nothing is changed by looking.

### See which names are sent

**On the web**

1. In **Voice settings**, under **Hearing**, press **Names I listen for**.

**On the phone**

1. Tap the round microphone, then **Settings**, then **Names I listen for**.

**In chat**

You cannot do this in chat.

**What happens next:** you see your products and the first names of staff and riders, or the school's or the rider's words. You cannot add or remove a name here: change the product or the person instead. Only an owner or an admin sees the staff names.

**To undo it:** nothing is changed by looking.

## Every setting

### Use your voice

- **What it does:** shows the microphone to everybody who can use it, and lets Taskiem read voice notes. People who work only the order desk have no microphone.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, nothing said is read, and typing by voice stops. Recordings and notes already kept stay.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone, **Voice settings**, at the top.

### Record at once

- **What it does:** records sales, stock, money and debts as soon as they are said, when Taskiem is sure.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, each one waits with "Record at once is off: tap to record it", until somebody presses **Yes**. Notes are still kept at once. Paying always asks, on or off.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone, **Voice settings**.

### Remind me in the evening

- **What it does:** once a day after closing, tells each person that Taskiem still has a question for them.
- **Choices:** on or off, for the whole business.
- **Starts as:** on.
- **When you change it:** off, nobody is reminded. The questions still wait under **Voice**.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone, **Voice settings**.

### Bring notes back on their day

- **What it does:** shows a note again on the day it is about.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, notes no longer come back. You still find them under **Notes**.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone, **Voice settings**.

### Keep recordings

- **What it does:** says how long the sound of what you said is kept. The words are not touched.
- **Choices:** 30 days, 90 days or a year.
- **Starts as:** 90 days.
- **When you change it:** it counts for recordings already kept too. **A shorter time deletes the older ones, and they cannot come back.** The time runs from when you spoke, or from when you answered Taskiem's question if that was later. A question that still waits keeps its recording. It covers voice notes in the **Taskiem** chat, and a school's scores read aloud.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Recordings**, **Keep recordings for**; phone, **Recordings**, **Keep recordings**.

### A big figure waits

- **What it does:** keeps an amount over the figure from being recorded until somebody taps, in case a zero too many was heard.
- **Choices:** **Learnt**, or your own amount, more than zero.
- **Starts as:** **Learnt**. It is ten times your usual sale, once you have 30 sales in the last 90 days. Before that it is ₦100,000. The page shows the figure now.
- **When you change it:** it works from the next thing said. What waits already still waits.
- **Who can change it:** an owner or an admin.
- **Where:** web and phone, **Voice settings**, **Recordings**.

### Typing by voice, In long boxes

- **What it does:** shows a small microphone in long boxes, so that you can speak instead of typing.
- **Choices:** on or off, for you, on this browser or phone.
- **Starts as:** on.
- **When you change it:** the microphone goes from the boxes for you only.
- **Who can change it:** each person, for themselves.
- **Where:** web and phone, **Voice settings**, **Typing by voice**. See Type by voice (`voice/type-by-voice`).

**Languages** are told in Voice languages (`voice/voice-languages`), and **Customers' voice notes** in Customers' voice notes (`voice/customers-voice-notes`).

## Messages it sends

| Message | Who gets it | When | How to stop it |
| --- | --- | --- | --- |
| "Taskiem has 3 questions when you have a minute", with "2 to answer · 1 message" | The person whose questions they are, in the bell on the web | Once a day, after your shop's closing time, or 9 in the evening if no hours are set | Turn off **Remind me in the evening** |

Customers get nothing from these settings.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| The switches do not move | Your role may not change them | Ask an owner or an admin |
| **Record at once**, **Remind me in the evening** and **Bring notes back on their day** are grey | Voice is off | Turn on **Use your voice** first |
| No **Languages** on the page | Only an owner and an admin have it | Ask one of them |
| "Not heard here yet: the microphone shows once it can be" | Speech is not turned on for you by Taskiem | Nothing you can change here. Ask through **Help** |
| "Those who manage the business change these." | Your role may only read the page | Ask an owner or an admin |
| "This month's voice is used up. What is said is still kept: play it and fill it in under Voice." | The plan's minutes are finished | Type instead, or open **Voice**, play each one and type it. Minutes come back on the 1st. A bigger plan has more |
| "I kept this but couldn't read it this month. Play it and tell me what to do?" | The same, for one thing you said | Open it, play it and type the words |
| "I kept this but couldn't read more today. Play it and tell me what to do?" | You spoke for your hour today | Type it, or speak tomorrow |
| My sale did not go in, it waits | **Record at once** is off, or the amount is over the big figure | Press **Yes** on it under **Voice** |
| No **Voice** in the settings of **You** | The settings are for a business | Switch to the business, then open its **Settings** |

### How long and how many

| What | Limit |
| --- | --- |
| Voice in a month | What your plan gives. The page shows it. See Plans and limits (`settings/plans-and-limits`) |
| Voice in a day | 60 minutes or 300 recordings for each person |
| When the month starts again | The 1st, at midnight in Nigeria |

Everybody's voice counts in the same month: the microphone, voice notes on WhatsApp and Telegram, typing by voice and customers' voice notes. Deleting a recording does not give its minutes back.

## What it does not do

- It does not turn voice off for one person only.
- It does not let you choose the hour of the evening reminder.
- It does not let you add names to the list by hand.
- It does not let a payment go without your PIN, passkey or password, whatever you choose here.
- It does not send a message when the minutes are nearly finished. Look at the page, or type `voice minutes`.

## Questions people ask

**What is the safest way to begin?**
Turn **Record at once** off. Everything you say then waits for **Yes**.

**If I choose 30 days, do I lose my sales from before?**
No. Only the sound goes. The sales and the words stay.

**Can I keep recordings for ever?**
No. A year is the longest. You can save one to your phone or computer.

**Why did an ordinary sale ask me to confirm?**
It was over your big figure. See the figure on the page, or set your own.

**Who used all the minutes?**
The page says how many people spoke, not who. Open **Voice**, **Everything** to see who said what.

## Related

- Talk to Taskiem (`voice/talk-to-taskiem`): how to speak, and what becomes of it.
- Your recordings (`voice/recordings`): play, save and delete them.
- Voice languages (`voice/voice-languages`): what Taskiem hears and answers in.
- Type by voice (`voice/type-by-voice`): speak into a long box.
- Customers' voice notes (`voice/customers-voice-notes`): how long they are kept, and answers at once.
- Plans and limits (`settings/plans-and-limits`): the minutes in each plan.
