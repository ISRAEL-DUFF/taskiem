---
id: voice/talk-to-taskiem
title: Talk to Taskiem
area: voice
also_called: [voice, say it, speak, talk, microphone, mic, voice note, voice command, record by voice, speak a sale, hold to talk, listening, I'm listening, waiting to send, voice minutes, sending what you said, how to use voice]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [api/voice_commands.go, api/voice_v2.go, api/voice_chat.go, api/voice_allowance.go, api/voice_undo.go, api/voice_ask.go, api/whatsapp_voice.go, engine/access/access.go, engine/lang/messages/en.json, web/src/voice.tsx, web/src/App.tsx, web/src/pages/Voice.tsx, web/src/pages/VoiceNote.tsx, web/src/lib/voice.ts, web/src/lib/voiceQueue.ts, mobile/lib/main.dart, mobile/lib/chat/today_tab.dart, mobile/lib/voice/voice_mic.dart, mobile/lib/voice/voice_news.dart, mobile/lib/voice/voice_queue.dart, mobile/lib/voice/voice_list.dart, mobile/lib/voice/voice_background.dart, mobile/lib/voice/voice_sign_out.dart]
verified: 7906bc8cd
---

# Talk to Taskiem

## What it is

You can speak to Taskiem instead of typing. Press the microphone, say what happened, and Taskiem writes it down.

Say "sold 3 jollof rice, 10,500" and the sale is recorded. Ask "how much did I make today" and you get the figure.

Three things can come out of what you say:

- **It is recorded at once.** A sale, stock or money spent goes into your books, with an **Undo**.
- **Taskiem asks you.** When it is not sure, it keeps what you said and asks a question.
- **It waits for you.** Nobody is paid because you spoke. A payment waits for your PIN, passkey or password. An invoice or a reminder waits for **Send**.

**Be careful with one thing.** If you say a customer paid a debt, such as "Femi paid me 1,000 cash", it is recorded at once and the customer can get a receipt by SMS at once. Undoing it sends them another SMS to say the receipt was voided.

Anything else you say, such as "the generator is making noise", is kept as a note.

## When to use it

- Your hands are full and a customer has just paid.
- The shop is busy, and typing each sale takes too long.
- You want one quick answer, such as what you made today.
- You want to remember something before you forget it.
- The network is bad. On the web and the phone you can still speak, and it goes when the network is back.

## Words you will see

- **Say it**: the microphone button on the web.
- **Talk**: the same thing in the phone's microphone menu.
- **Listening**: Taskiem is recording you now.
- **Done**: you have finished, send it.
- "Sending what you said…": your recording is on its way. With no network it stays like this until it can go.
- "Reading what you said…", or **1 being read** on the phone: it has arrived, and Taskiem is working on it.
- **Waiting to send**: on the phone, recordings that have not gone yet.
- **Voice**: the page that lists everything you said and what came of it.
- **To sort**: in the phone's microphone menu, what still waits for you. On the Voice page it is called **Questions**.
- **Voice minutes**: how long your business may speak to Taskiem in a month.

## Where to find it

- **Web:** **Say it** is at the bottom of the menu at the side. On a small screen it is a microphone at the top. The small tray beside **Say it**, called **Voice**, opens the **Voice** page, and its number is how many things wait for an answer.
- **Phone:** the round microphone in the middle of the bar at the bottom. Hold it to talk. Tap it to open its menu: **Talk**, **To sort**, **Notes**, **Recordings** and **Settings**. The Voice page is also on **Today**, under **More**, **Voice**.
- **Chat:** send a voice note to Taskiem on WhatsApp or Telegram. Your number or account must be linked first: see Link your WhatsApp (`settings/link-whatsapp`).

## Who can use it

Everyone on the team except gate staff and field sales staff, who have no microphone.

Taskiem does for you only what your role lets you do. These were said by people in different roles:

| You say | Cashier | Shift manager | Owner or admin |
| --- | --- | --- | --- |
| "sold 1 asun, 5,000" | Recorded | Recorded | Recorded |
| "spent 2,000 on fuel" | "Your role here can't record money spent" | Recorded | Recorded |
| "how much did we make today" | Answered | Answered | Answered |

A builder can record a sale by voice. An approver, an auditor, a viewer and an operator cannot, but can keep notes.

Only you see what you said. An owner, an admin and an auditor can see everybody's.

Voice may not be on yet for every business. If Taskiem's own team has not turned on speech, or your business has switched it off, there is no microphone on the web or the phone. A voice note on WhatsApp is answered "Voice is off for this business, so nothing was recorded." if your business switched it off, or "Voice notes are not available here yet. Please type your message." WhatsApp and Telegram may not be on for every business either.

## How to

### Say your first sale

Speak as you would to a person beside you. Say what, how many and how much: "sold 3 jollof rice, 10,500".

**On the web**

1. Press **Say it**.
2. The first time, a box called **I'm listening** says what voice does. Press **Start talking**. Your browser may also ask to use the microphone: allow it.
3. When you see **Listening**, speak.
4. Stop talking. After 2 seconds of quiet it sends by itself. Or press **Done**.

**On the phone**

1. Tap the round microphone, then **Talk**.
2. The first time, read **I'm listening** and tap **Start talking**. Your phone may ask to let Taskiem use the microphone: allow it.
3. When you see **Listening…**, speak.
4. Stop talking and it sends by itself, or tap **Done**.

**In chat**

1. Open Taskiem on WhatsApp or Telegram.
2. Record a voice note the way you do for a friend, and send it.

**What happens next:** in a few seconds a line says what came of it, such as "Recorded S-NNHZU3: 3 plates Jollof rice, ₦10,500 in cash." On the web it is at the bottom of the page. On the phone it is just above the bar. In chat it is the reply. The line leaves by itself, but what you said stays on the **Voice** page.

**To undo it:** press **Undo** on the line. See "Undo what was just recorded" on this page.

### Hold the microphone while you talk

Holding is quicker. A pause does not end it, so use it when you stop to think or count.

**On the web**

1. Press **Say it** and keep holding.
2. Speak while you see "let go to send".
3. Let go.

**On the phone**

1. Hold the round microphone. It grows, and a ring round it fills up as your minute is used.
2. Speak.
3. Let go.

The first time you hold it, the phone only shows **I'm listening**. Tap **Got it**, then hold again.

**In chat**

WhatsApp and Telegram have their own way to hold and send a voice note. Use that.

**What happens next:** it is sent as you let go, and the line says what came of it.

**To undo it:** press **Undo** on the line if something was recorded.

### Throw a recording away before it is sent

**On the web**

1. Press **Cancel**, or the Esc key.
2. If you are holding the button, slide left instead.

**On the phone**

1. Tap **Cancel**.
2. If you are holding the microphone, slide your finger left.

**In chat**

Cancel it the way WhatsApp or Telegram lets you, before you send it. After you send it, use **Undo** under the reply.

**What happens next:** the recording is gone. Nothing is sent or kept.

**To undo it:** you cannot. Say it again.

### Say several things in one go

One recording can hold up to 10 things. Join them with "and", for example "sold 3 jollof rice, 10,500, and I spent 2,000 on fuel".

Say how much for each one. You can add a note too: begin it with the word "note", such as "sold 2 jollof rice, 7,000. note, the generator needs oil". If you say a sale after a note, Taskiem may ask you to check the sale first.

**On the web**

1. Press **Say it** and say them all.
2. Look at the lines at the bottom. Each thing has its own.
3. If there are more than fit, press **See them**.

**On the phone**

1. Hold the microphone, or tap it and then **Talk**, and say them all.
2. Look at the lines over the bar, under **From one voice note**.

**In chat**

1. Send one voice note with all of them.
2. The reply counts them: "2 things in your voice note", then 1 and 2.
3. Open the list under the reply to undo one: **Undo 1** or **Undo 2**.

**What happens next:** each thing is recorded or asked about on its own. A question about one does not hold back the others.

**To undo it:** undo each one alone, on its line or on the **Voice** page.

### Undo what was just recorded

**On the web**

1. Press **Undo** on the line.
2. A box asks, for example, "Undo this sale?" Press **Undo**.
3. If the line has gone, open the **Voice** page, choose **Everything**, open what you said and press **Undo this sale**.

**On the phone**

1. Tap **Undo** on the line.
2. Tap **Undo** again to agree, or **Keep it**.
3. If the line has gone, tap the microphone, then **Recordings**, open what you said and tap **Undo this sale**.

**In chat**

1. Tap **Undo** under the reply. It does not ask again.

**What happens next:** a sale is marked undone. Its stock goes back and its money comes out of the day's figures. The line or the reply now says "Undone: …" with what was taken back, and the **Voice** page says **Undone** too.

**To undo it:** an undo cannot be turned back. Say the sale again.

### Speak with no network

**On the web**

1. Speak as usual. The line says "Sending what you said…".
2. Leave Taskiem open, or open it again later on the same computer.

**On the phone**

1. Speak as usual. A line over the bar says **Waiting to send (1)**.
2. Tap that line to see what waits.
3. Tap **Try sending now** when you have network. If you do nothing, it goes by itself while the app is open.

**In chat**

WhatsApp and Telegram keep a voice note until they have network, then send it. Taskiem sees it only then.

**What happens next:** the recordings go in the order you spoke. A sale is kept under the time you said it, not the time it arrived. On the phone, **Today** shows how many wait, and they are not in the day's figures yet.

**To undo it:** a recording that waits cannot be taken back. Let it go, then undo it.

### Sign out or change business while recordings wait

Recordings that have not gone are only on that computer or phone.

**On the web**

1. Press **Sign out**. If something waits, it asks "1 recording has not been sent. Sign out anyway?"
2. Press **Cancel** and wait for it to go. **Sign out** deletes it.
3. If you change to another business, it asks too. **Switch anyway** keeps the recordings for this business and sends them when you open it again. If the box says "This browser cannot keep them", they are lost.

**On the phone**

1. Tap to sign out. If something waits, you are asked the same.
2. Tap **Stay signed in**. **Sign out** deletes the recordings.
3. If you change to another business, tap **Switch**. The recordings stay on the phone and go when you open this business again.

**In chat**

There is nothing to do. A voice note you sent has already gone.

**What happens next:** recordings are never sent to another business.

**To undo it:** a recording deleted by signing out cannot come back.

### See how much voice you have left

**On the web**

1. Press **Say it** and say "voice minutes". Or type `voice minutes` in the Taskiem chat.

**On the phone**

1. Say "voice minutes", or type it in the Taskiem chat.

**In chat**

1. Send `voice minutes`.

**What happens next:** Taskiem answers, for example, "You have 233 voice minutes left this month. You have used 67 of 300." It also says how long you can still speak today.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings on this page. Turning voice on or off, recording at once and how long recordings are kept are in Voice settings (`voice/voice-settings`).

These limits cannot be changed there:

| Limit | How much | What happens over it |
| --- | --- | --- |
| One recording | 1 minute | The web and the phone stop by themselves and send it. A longer voice note in chat is refused and not kept |
| Quiet that ends a recording | 2 seconds, only when you tapped | It is sent |
| Things in one recording | 10 | Only the first 10 are taken. A question says so: say the rest again |
| One person in a day | 300 recordings or 60 minutes | Kept, but not turned into words. Open it and type what you said. A new day starts at midnight in Nigeria |
| Your business in a month | Your plan's voice minutes | Kept, but not turned into words. Open it and type what you said |
| Recordings waiting for network | 200 | "Connect first: 200 recordings are waiting" |

## Messages it sends

| Who gets it | Where | What it says |
| --- | --- | --- |
| You, after you speak on the web or the phone | A line at the bottom of the screen | What was recorded, or the question, with a button such as **Undo**, **Answer** or **Pay** |
| You, after a voice note on WhatsApp or Telegram | A reply in the same chat | The same, with buttons |
| You, if Taskiem could not reply in that chat | The bell on the web | "Your voice note was read, but the chat couldn't be told" |
| A customer, when you say they paid a debt | SMS or the way they get receipts | "We received N1,000 for invoice INV-0004…", at once. If you undo it, that the receipt was voided |

Other messages to customers wait for **Send** or **Yes**. A rider's words are different: see Riders by voice (`voice/riders-by-voice`).

## If something goes wrong

| What you see | What it means | What to do |
| --- | --- | --- |
| No microphone at all | Voice is off for your business, or not on yet. It also hides on a payment's own page and while your PIN is asked | Leave the payment's page. Or ask the owner to look in Voice settings |
| "The microphone could not be used. Allow it for this page and try again." | Your browser was told not to let Taskiem listen | Allow the microphone for this page in the browser, then press **Say it** |
| "Taskiem may not use the microphone. Allow it in the phone's settings." | Your phone was told no | Tap **Open settings** and allow the microphone |
| "No microphone was found. Connect one and try again." | The computer has none | Plug one in, or use your phone |
| "The microphone is busy…" | A call or another app has it | End the call or close the app, and try again |
| "I didn't catch that one. Play it and tell me?" | No words were heard | Speak closer and say it again. Tap **Just keep it** on the old one |
| "I couldn't read this one. Play it and tell me what you said?" | The speech company did not answer | Your recording is kept. Open it and type what you said |
| It heard the wrong thing, or the wrong amount | | If it was recorded, press **Undo** and say it again. If it asks you, choose **Change what I heard** |
| "I kept this but couldn't read more today. Play it and tell me what to do?" | You used your 300 recordings or 60 minutes for today | Open it and type it, or type in the chat |
| "I kept this but couldn't read it this month…" | Your business used its voice minutes for the month | Open it and type it. An owner can choose a bigger plan |
| "Connect first: 200 recordings are waiting" | Too many wait on this computer or phone | Find network and let them go |
| **Taskiem did not take it**, on the phone | It can never go as it is, for example it is too long | Say it again. Tap **Let it go** to delete the old one |
| "Not sent: …", on the web | Taskiem refused it for good, and it is not kept | Say it again |
| "Still connecting to your business: try again in a moment" | The phone app is still opening | Wait a little and try again |
| "Nothing was recorded: one recording is 60 seconds at most. Say it again in shorter parts" | Your voice note was over 1 minute | Send shorter ones |
| "You have sent several voice notes just now. Please type your message." | Too many voice notes at once | Wait half a minute, or type |
| "Voice is off for this business, so nothing was recorded." | Your business switched voice off | Type it. An owner or an admin can turn it on in Voice settings, on the web or the phone |
| "Voice notes are not available here yet. Please type your message." | Voice is not on yet for that business | Type it |
| "Your role here can't record money spent: ask" the owner | Your role does not allow it. Nothing was recorded | Ask a shift manager or the owner to record it |

**It did not record my sale.** Look on the **Voice** page. If it is under **Questions**, Taskiem is waiting for your answer. If it says **Answered** or **Kept as a note**, nothing was recorded: open it and read why. If it is not there at all, it may still wait on the phone, under **Waiting to send**.

**It recorded my sale two times.** If you say a sale twice, it is recorded twice. When both are the same and within a minute, Taskiem asks **Said twice?** under **Questions**. Undo one of them.

## What it does not do

- It does not know who is speaking. Your voice proves nothing and approves nothing.
- It does not pay anybody by itself, or send an invoice or a reminder by itself.
- It does not listen until you press the microphone, and it stops after 1 minute.
- It does not take voice notes on Slack as something you said to Taskiem. Type there.
- The phone does not send waiting recordings while the app is closed. Open it.

## Questions people ask

**Who hears my recording?** It goes to a speech company outside Taskiem, which turns it into words. The recording is then kept in your business so it can be played back: 90 days, unless your business chose another time. You can play it, and so can people who manage the business and an auditor. If it recorded a sale or money, people who may see that sale or money can play it too. See Recordings (`voice/recordings`).

**Must I speak big English?** No. "I sold 2 bottles of Chapman for 3,000 cash" is enough. See What you can say (`voice/what-you-can-say`).

**Can I use it to pay somebody?** You can say it. Taskiem gets the payment ready, and you still confirm it. See Pay by voice (`voice/pay-by-voice`).

**Why did it stop before I finished?** You were quiet for 2 seconds. Hold the button while you talk and it will wait.

**I spoke on WhatsApp. Is it on the Voice page too?** Yes. Everything you said is there, wherever you said it.

**My staff said something wrong. Can I undo it?** An owner or an admin can. Open it on the **Voice** page under **Everything**.

**Do I need data to talk?** Not to speak on the web or the phone, if Taskiem is already open. You need it for Taskiem to read what you said.

## Related

- What you can say (`voice/what-you-can-say`): sentences that work, for sales, stock, money and more.
- Questions and answers by voice (`voice/questions-and-answers`): when Taskiem asks you something, and how to correct or undo.
- Messages waiting to be sent (`voice/messages-to-send`): invoices and reminders you said, before they go.
- Pay by voice (`voice/pay-by-voice`): saying a payment and confirming it.
- Notes by voice (`voice/voice-notes`): what is kept when it is not a sale or money.
- Recordings (`voice/recordings`): playing, sharing and deleting them.
- Voice settings (`voice/voice-settings`): turning it on or off, and recording at once.
- Voice languages (`voice/voice-languages`): speaking Pidgin, Yoruba, Hausa or Igbo.
- Riders by voice (`voice/riders-by-voice`): what a rider can say.
- Talking to Taskiem (`chat/talking-to-taskiem`): typing instead.
- Plans and limits (`settings/plans-and-limits`): the voice minutes in each plan.
- Link your WhatsApp (`settings/link-whatsapp`): linking your number first.
