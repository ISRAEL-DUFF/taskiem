---
id: voice/type-by-voice
title: Type by voice
area: voice
also_called: [dictate, dictation, speak instead of typing, voice typing, talk to type, microphone in the box, Type by voice, Typed by voice, Take it out, full stop, new line, comma, long boxes, "Listening… the words go in when you finish."]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone]
sources: [web/src/voiceType.tsx, web/src/lib/voiceType.ts, web/src/lib/partRecorder.ts, web/src/pages/Voice.tsx, web/src/pages/Invoices.tsx, mobile/lib/voice/voice_type.dart, mobile/lib/voice/voice_settings.dart, mobile/lib/chat/approve.dart, api/voice_type.go, api/voice_allowance.go, api/voice_v2.go, engine/voice/marks.go, engine/voice/voice.go]
verified: 7906bc8cd
---

# Type by voice

## What it is

In a long box, you can speak instead of typing. Tap the small microphone in the corner of the box, say what you want to write, and the words go into the box.

It only writes. Nothing you say in a box records a sale, sends a message or pays anybody. You still read the words and press **Save** or **Send** yourself.

The recording is not kept. Only the words stay, in the box.

## When to use it

- You are writing a long note, such as a comment, a reason or a description.
- You speak faster than you type.
- Your hands are busy, or the keyboard is small.

## Words you will see

- **Type by voice**: the name of the small microphone, on the web.
- "Listening… the words go in when you finish.": it is recording you.
- **Done**: you have finished speaking.
- "Writing it down…": your words are on their way.
- **Typed by voice**: the last words in the box came from your voice.
- **Take it out**: removes those words again.
- **Try again** and **Throw it away**: what you said was not written down yet. It is kept until you choose.

## Where to find it

- **Web:** in the bottom corner of a long box. One example is **Note for the customer** when you make a new invoice: **Money**, **Invoices**, **New invoice**.
- **Phone:** in the corner of a long box, such as a teacher's comment on a student.
- **Turn it on or off:** on the web, the tray beside **Say it**, **Voice settings**, **Typing by voice**. On the phone, the round microphone, **Settings**, **Typing by voice**.

It is only in long boxes: three lines or more, or room for 200 characters or more. A box for a name, an amount or a phone number has none. The box where you write a chat message has another microphone, which sends a voice note.

## Who can use it

Everybody who has the microphone can type by voice. No role is needed beyond being able to open the box.

Voice may not be on yet for every business. When it is off, or your business has turned off **Use your voice**, long boxes have no microphone. Type with the keyboard.

## How to

### Say what you want to write

**On the web**

1. Click in the box where the words should go.
2. Press the small microphone in the corner of the box. The first time, your browser may ask to use the microphone: allow it.
3. Speak. The clock shows how long, up to 5:00.
4. Press **Done**. **Cancel** throws it away.
5. Read the words, correct them, and save as usual.

**On the phone**

1. Tap in the box where the words should go.
2. Tap the small microphone in the corner of the box.
3. Speak, then tap **Done**. **Cancel** throws it away.
4. Read the words, correct them, and save as usual.

**What happens next:** the words go in where you were typing, or at the end. If you had chosen some words, the new ones take their place. The line under the box says **Typed by voice**. While it is listening or writing on the web, the page does not save. One box listens at a time. On the phone, if you go to another app while it listens, it stops there and types what it heard. If you leave the page, what you said is thrown away.

**To undo it:** press **Take it out** under the box, before you change the words. After that, delete them with the keyboard.

### Put in full stops, commas and new lines

**On the web**

1. Press the microphone in the box, and say the mark in English where you want it.

**On the phone**

1. Tap the microphone in the box, and say the mark in English where you want it.

| Say | You get |
| --- | --- |
| "full stop" or "period" | . |
| "comma" | , |
| "question mark" | ? |
| "exclamation mark" or "exclamation point" | ! |
| "colon" | : |
| "new line" | the next line |
| "new paragraph" | an empty line, then the next |

These were tried:

| Said | Written |
| --- | --- |
| "abeg make una bring change comma POS no dey work full stop" | Abeg make una bring change, POS no dey work. |
| "Is Friday okay question mark" | Is Friday okay? |
| "Bring these, colon, new line, two coolers, comma, ice, full stop" | Bring these: (next line) Two coolers, ice. |

**What happens next:** a word after a full stop or on a new line starts with a capital letter. Pause a little after "new line", and before and after "new paragraph", "colon" and "period". Straight after "full stop", "new line" needs no pause. Without the pause they may stay as words, because people also use them in a sentence: "the school period ends soon" stayed as it was said.

**To undo it:** press **Take it out**, or correct it with the keyboard.

### Turn typing by voice off for yourself

**On the web**

1. Press the tray beside **Say it**, then **Voice settings**.
2. Under **Typing by voice**, press the switch beside **In long boxes**.

**On the phone**

1. Tap the round microphone, then **Settings**.
2. Under **Typing by voice**, tap **In long boxes**.

**What happens next:** the small microphone goes from the boxes for you, on this browser or this phone only. **Say it** and the round microphone stay. Other people are not touched.

**To undo it:** press the switch again.

## Every setting

### In long boxes

- **What it does:** shows the small microphone in long boxes.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** at once, for you, on this browser or phone. Another computer or phone keeps its own choice.
- **Who can change it:** each person, for themselves.
- **Where:** **Voice settings**, **Typing by voice**, on the web and the phone.

**Language**, **Kept** and **Counted** beside it are only there to read. They say that it hears the app's language, with Pidgin, Yorùbá, Hausa and Igbo in beta; that only the words are kept; and that the time counts in the month's voice minutes.

## Messages it sends

None. Nobody is told, and nothing leaves the box until you save or send it yourself.

To be turned into words, the recording goes to a speech company outside Taskiem. The names under **Names I listen for** go with it: your products, and the first names of staff and riders. Taskiem does not keep the recording. This manual cannot say how long that company keeps it: ask a person at Taskiem, through **Help** in **Settings** or on **You**.

## If something goes wrong

When it did not work, nothing is put in the box and what was there stays. If the network or the speech service failed, what you said is kept: press **Try again**. **Throw it away** lets it go, and so does leaving the page. For the other messages, say it again.

| What you see | Why | What to do |
| --- | --- | --- |
| "Nothing was heard: try again, closer to the microphone", or **Nothing heard** on the phone | No words were heard | Come closer and say it again |
| "What you said could not be written down just now. It is kept here: try again.", or **Not written down yet** on the phone | The speech service did not answer | Press **Try again** in a moment |
| "No network, so what you said is not written down yet. It is kept here: try again when you are back online.", or **No network** on the phone | No network | Stay on the page, and press **Try again** when the network is back |
| "Typing by voice needs the network. Your keyboard's own microphone works without it." | There was no network when you pressed the microphone | Type, or use the microphone on your phone's keyboard |
| "Over today's voice: typing by voice is back tomorrow. The keyboard still works" | You spoke for your hour today | Type, or wait for tomorrow |
| "Over this month's voice: typing by voice is back next month. The keyboard still works" | Your business has used its voice minutes | Type. An owner can see the minutes in **Voice settings** |
| "Voice is off for this business (Settings, Voice)", or **Typing by voice is off** on the phone | An owner or admin turned voice off | Type, or ask them |
| "Typing by voice isn't set up here", or **Typing by voice is not here yet** on the phone | Speech is not turned on for you by Taskiem | Type |
| "Typing by voice is five minutes at most", or "The recording is too big: 8 MB at most" | You spoke for too long | Say it in parts |
| "The recording's length could not be read: record it again" | The sound file was not whole | Say it again |
| "No microphone was found. Connect one and try again." | The computer has none | Connect one, or type |
| "The microphone could not be used. Allow it for this page and try again." | The browser may not use the microphone | Allow it in the browser, by the address |
| **No microphone** on the phone, "Taskiem may not use the microphone. Allow it in the phone's settings." | The phone does not let Taskiem use it | Allow it in the phone's settings |
| "The microphone is busy. Close what else is using it and try again.", or **The microphone is busy** on the phone, "Another app or a call has it. Try again in a moment." | A call or another app has it | End the call, or close the other app, and try again |
| "120 over: shorten it to save, as you would a typed one." | The words are longer than the box allows | Shorten them. Nothing is cut for you, and it does not save until then |
| "Your words are still being written. Leave anyway?" | You are leaving the page too early | Stay until the words are in |
| There is no microphone in the box | The box is short, it is a chat, voice is off, or you turned it off for yourself | Look under **Typing by voice** in **Voice settings** |

### How long and how many

| What | Limit |
| --- | --- |
| One time | 5 minutes, and 8 MB. At 5 minutes it stops by itself, and the words go in |
| Words from one time | 10,000 characters |
| In a day | It counts in your 60 minutes of voice |
| In a month | It counts in your business's voice minutes |

Time in which nothing was heard still counts. Time does not count when the speech service did not answer, or when you press **Cancel**.

## What it does not do

- It does not do what you say. "Sold 3 rice" in a box is only words. To record a sale, use **Say it** or the round microphone.
- It does not work without a network.
- It does not keep the recording, so you cannot play it again.
- It does not write in short boxes or in chats.
- It does not check your spelling or change your meaning. Read it before you save.

## Questions people ask

**Can my boss listen to what I said in a box?**
No. There is no recording to play. They see only what you save.

**Is it the same as the microphone on my keyboard?**
No. That one belongs to your phone. It works without Taskiem, and does not use your voice minutes.

**Can I use it in Pidgin?**
Yes, Pidgin is in beta. Say the marks in English, such as "full stop".

**Why did it write "new line" instead of going to a new line?**
You said it without a pause. Pause, say "new line", and pause again.

## Related

- Voice settings (`voice/voice-settings`): the business's voice, and the minutes.
- Talk to Taskiem (`voice/talk-to-taskiem`): record a sale by speaking.
- Keep notes by voice (`voice/voice-notes`): a note that Taskiem keeps, with its recording.
- Voice languages (`voice/voice-languages`): Pidgin, Yoruba, Hausa and Igbo.
- Writing and sending (`chat/writing-and-sending`): the microphone in a chat.
