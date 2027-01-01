---
id: voice/questions-and-answers
title: Questions and answers by voice
area: voice
also_called: [voice questions, voice list, voice page, I have a question, answer by voice, type it, change what I heard, just keep it, do it myself, said twice, undo voice note, things you said, needs your tap, waiting for you, Taskiem has a question, wrong words heard]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [api/voice_commands.go, api/voice_ask.go, api/voice_undo.go, api/voice_chat.go, api/voice_allowance.go, api/whatsapp_voice.go, web/src/pages/Voice.tsx, web/src/lib/voice.ts, web/src/voice.tsx, web/src/App.tsx, mobile/lib/voice/voice_list.dart, mobile/lib/voice/voice_command.dart, mobile/lib/voice/voice_news.dart, mobile/lib/voice/voice_mic.dart, mobile/lib/chat/today_tab.dart]
verified: bdc756d52
---

# Questions and answers by voice

## What it is

When you speak and Taskiem is not sure, it does not guess. It asks you, such as "How much were the 3 bottles of Fanta?" Nothing is recorded until you answer.

The **Voice** page keeps these questions, with everything else you said. You can answer there, put wrong words right, or undo what was recorded.

## When to use it

- Taskiem asked you something and you were busy.
- It heard a wrong word, name or amount.
- You want to undo something you said earlier today.
- You are the owner and want to see what your staff recorded by voice.

## Words you will see

- **Questions**: what waits for you: questions, messages to send, payments to finish, and things said twice.
- **Notes**: what was only kept, with nothing recorded.
- **Everything**: all of it, newest first.
- **What I heard**: the words Taskiem took from your recording.
- **What I did**: what those words became.

Each thing you said has one of these words beside it:

| Word | What it means |
| --- | --- |
| **Recorded** | It is in your books |
| **Waiting for you** or **Waiting for your tap** | A question, or something that needs your **Yes** |
| **Held** | A message that waits for **Send** |
| **Ready to pay** | A payment that waits for you to confirm it |
| **Answered** | You asked something and got an answer, or Taskiem told you that your role does not allow it |
| **Kept as a note** | Only your words are kept |
| **Undone** | It was recorded, then taken back |
| **Sent** or **Not sent** | What you chose for a message |

## Where to find it

- **Web:** press **Voice**, beside **Say it** at the bottom of the menu at the side. A number there counts what waits.
- **Phone:** tap the microphone, then **To sort**. Or on **Today**, under **Needs you**, tap "Taskiem has 2 questions".
- **Chat:** the question comes as the reply to your voice note. There is no list in chat.

## Who can use it

Everyone who can speak to Taskiem can answer their own questions.

| Who | What they see here |
| --- | --- |
| Owner and admin | What everybody said, notes too. They can answer, change or undo it |
| Auditor | What everybody said, notes too. For what others said, an auditor only looks |
| Everyone else | Only what they said |

Voice may not be on yet for every business. If it is not, you do not see the microphone.

Undo also needs a role that may record that kind of thing. For example, a viewer cannot undo an expense, even one they said when they had another role.

## How to

### Answer a question

**On the web**

1. Open **Voice**. You are on **Questions**.
2. Press the question. It opens beside the list, or on its own page on a smaller screen. You can press the play button to hear what you said.
3. If one of the answers shown is right, press it.
4. If not, press **Type it**, write the answer, such as 1,500, and press **Answer**.
5. Or press **Answer by voice**, say it, and press **Done**.

**On the phone**

1. Open **Voice**, on **Questions**.
2. If the right answer is under the question, tap it.
3. If not, tap the question. Tap **Answer by voice** and speak, or **Type it**, write it and tap **Answer**.

**In chat**

1. Tap the right answer under the question.
2. Two answers show as buttons at most. The others are written after "Or answer:". Type one of those, or any other answer, or send a voice note. This works within 10 minutes, if the question is the last thing Taskiem said to you.
3. If it is older, or you have talked about something else, reply to that same message: press and hold the question, choose Reply, then answer.

**What happens next:** Taskiem puts your answer together with what you said, and records it. Sometimes it asks one more thing. If the answer is for something big, you press **Yes** at the end.

**To undo it:** when it is recorded, press **Undo this sale**, or the undo button for that kind of record.

### Put wrong words right

Use this when Taskiem heard you wrong.

**On the web**

1. Open the voice note.
2. Press **Change what I heard**.
3. Under **What was said**, write it as it should be, such as "sold 4 bottles of Pepsi for 2,000 cash".
4. Press **Read it**.

**On the phone**

1. Open the voice note.
2. Under **Or**, tap **Change what I heard**.
3. Put the words right and tap **Read it**.

**In chat**

This is on the web and in the phone app. In chat, tap **Just keep it** and send a new voice note.

**What happens next:** Taskiem reads the new words as if you had just said them. If they are clear, it records at once. The recording does not change.

**To undo it:** press the undo button on what it recorded.

### Keep it, or finish it yourself

| Button | What it does |
| --- | --- |
| **Just keep it** | Records nothing. Your words become a note |
| **Do it myself** | Opens the page where you do it by hand. The question stays until you say it is done |
| **I did it myself** | Closes the question. Taskiem writes "Filled in by hand" and records nothing |
| **Nothing to do** | On a payment you no longer want. No money moves |

**On the web**

1. Open the voice note.
2. Press **Do it myself**, and fill in the page that opens. Your words are not filled in for you.
3. Come back to **Voice**, open it again and press **I did it myself**.

**On the phone**

1. Open the voice note.
2. Under **Or**, tap **Do it myself**, and do it on the page that opens. What you said may not be filled in, so check it.
3. Come back to the voice note and tap **I did it myself**.

**In chat**

1. Tap **Just keep it**. The reply is "Kept as a note".

**What happens next:** the question leaves the list. Do not press **I did it myself** before you have done it, because nothing will be in your books.

**To undo it:** for a note, open it under **Notes** and press **Make it into something**, or **Change the words**. A question you closed with **I did it myself** cannot be opened again. Say it again if you need to.

### Undo what a voice note recorded

**On the web**

1. Open **Voice**, then **Everything**, and press the one you want.
2. Press the undo button. It has the name of the record: **Undo this sale**, **Undo this money**, and so on.
3. Read what will happen, and press **Undo**.

**On the phone**

1. Open **Voice**, then **Everything**, and tap the one you want.
2. Tap the undo button, then **Undo**. **Keep it** leaves it as it is.

**In chat**

1. Tap **Undo** under the reply. Or say "undo that" within 10 minutes.

**What happens next:** a sale's stock goes back, and its money comes out of the day's figures. The voice note stays in the list as **Undone**.

**To undo it:** an undo cannot be undone. Say it again to record it again.

### Look at something said twice

If you say the same thing twice within a minute, both can be recorded. Taskiem then asks **Said twice?**

**On the web**

1. Open the one that says **Said twice?**
2. If it happened two times, press **It was said twice: fine**.
3. If it happened once, press the undo button. The other one stays.

**On the phone**

1. Tap the one that says **Said twice?**
2. Tap **It was said twice: fine**, or the undo button.

**In chat**

This question is on the web and in the phone app only. In chat, tap **Undo** under one of the two replies.

**What happens next:** it leaves **Questions**. This is only for the same thing with the same amount. If you said it differently the second time, look at your sales yourself.

**To undo it:** after **It was said twice: fine**, you can still press the undo button.

### See what one recording became

**On the web**

1. Open **Voice**, then **Everything**, and press one.
2. If you said several things, they are listed under a title such as **2 things in this voice note**. Press one to open it.
3. Press **See what it recorded** to go to the page it is kept on. For a sale, press **See this sale**.
4. For older ones, press **Show older** at the end of the list.

An invoice or a transaction that was said by voice shows **By voice** on its own page, with who said it, when, and the words.

**On the phone**

1. Open **Voice**, then **Everything**, and tap one.
2. Tap a line under **2 things in this voice note** to open it, or tap what was recorded.
3. For older ones, tap **Show older**.

**In chat**

The reply lists each thing on its own line. Older ones are on the web and in the phone app.

**What happens next:** nothing changes when you only look.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings on this page. The evening reminder, **Remind me in the evening**, is in Voice settings (`voice/voice-settings`).

## Messages it sends

| Who gets it | Where | When |
| --- | --- | --- |
| You | The reply in WhatsApp or Telegram | When a voice note you sent there needs an answer |
| You | The bell on the web | Once in the evening after closing, only if something waits: "Taskiem has 2 questions when you have a minute" |

An answer can finish something that messages a customer. If you answer that a customer paid a debt, they can get a receipt at once. If you say **Yes** to accept or cancel an order, the customer is told.

## If something goes wrong

| What you see | What it means | What to do |
| --- | --- | --- |
| "I didn't catch that one. Play it and tell me?" | The recording had no clear words | Play it, then press **Type it** and write what you said |
| "I couldn't read this one. Play it and tell me what you said?" | The words could not be read | Press **Type it** and write what you said |
| "that has no amount in it: answer with how much, like 2,000" | Taskiem asked how much, and heard no figure | Say or type the amount alone |
| "Too many answers by voice at once: wait a minute, or type it" | You answered many by voice in one minute | Type the answer |
| "no more voice can be read today: type your answer" | The day's voice minutes are finished | Type the answer |
| "voice is off for this business: type your answer" | Voice was turned off | Type the answer |
| "this was answered already: look at it again" | You or somebody else answered it | Open it again to see what was recorded |
| "… so I can't undo it", with a reason | Something happened to it after, such as a payment or a stock count | Read the reason. Open the page it names and correct it there |
| "your role can't undo this: ask someone who manages the business" | Your role may not undo that kind of thing | Ask the owner or an admin to undo it |
| "This voice note is not here: it may be someone else's, or deleted." | It is not yours to see | Ask the person who said it, or the owner |
| "Your answer wasn't sent" on the phone | There was no network | Tap **Try again** |
| In chat, "Sorry, I did not understand that." after you answered | The question was too old, or was not the last thing Taskiem said | Reply to the question itself |

**I do not see Continue in chat.** It shows only on what you said yourself, and only when the chat can go on with it. For the rest, press **Type it**.

## What it does not do

- It does not record anything while a question waits.
- It does not change the recording when you change the words.
- It does not show what you said to other staff, only to an owner, an admin or an auditor.
- It does not change words after they are recorded. Undo it and say it again, or correct it within 10 minutes by saying, for example, "no, it was 3".
- It does not have a list in chat.

## Questions people ask

**How long will a question wait?** Until you answer it. You do not have to hurry. A payment is different: it waits one hour.

**Can I answer for my cashier?** Yes, if you are the owner or an admin. Press the answer, or **Type it**.

**Why does my list have things I did not say?** Owners, admins and auditors see what everybody said. The name of the person is on each one.

**I answered on WhatsApp. Must I answer here too?** No. It is one question. When you answer in one place, it is finished in all.

**How long can my answer be?** Up to 1,000 characters.

**Is my note seen by others?** An owner, an admin and an auditor can see it. See Notes by voice (`voice/voice-notes`).

**Can I delete what I said?** You can delete the recording. See Recordings (`voice/recordings`).

**Why does it say Answered when nothing was done?** Open it. Taskiem says there why it could not do it, such as a role that does not allow it.

## Related

- Talk to Taskiem (`voice/talk-to-taskiem`): how to speak, and the line that shows what was recorded.
- What you can say (`voice/what-you-can-say`): sentences that work, so it asks less.
- Messages waiting to be sent (`voice/messages-to-send`): **Send** and **Don't send**.
- Pay by voice (`voice/pay-by-voice`): payments that wait for you.
- Notes by voice (`voice/voice-notes`): what was kept as a note.
- Recordings (`voice/recordings`): how long the sound is kept.
- Voice settings (`voice/voice-settings`): the evening reminder.
