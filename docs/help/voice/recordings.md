---
id: voice/recordings
title: Your recordings
area: voice
also_called: [recording, recordings, play back, listen again, play what I said, save voice note, share voice note, download recording, delete recording, erase my voice, who can hear me, privacy of voice, audio, "The recording is no longer kept", Heard]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone]
sources: [web/src/voice.tsx, web/src/pages/Voice.tsx, web/src/pages/ChatVoiceNote.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/Transactions.tsx, web/src/pages/Invoices.tsx, web/src/lib/voice.ts, web/src/lib/taskiemvoice.ts, mobile/lib/voice/voice_command.dart, mobile/lib/voice/voice_player.dart, mobile/lib/voice/voice_list.dart, mobile/lib/voice/voice_mic.dart, mobile/lib/chat/voice_note_card.dart, mobile/lib/chat/sale_page.dart, mobile/lib/chat/taskiem.dart, api/voice_commands.go, api/chat_voice_note.go, api/voice_v2.go, engine/access/access.go, engine/voice/openai.go, engine/voice/elevenlabs.go, engine/voice/intron.go, engine/db/migrations/01290_rider_voice_fixes.sql]
verified: 8e46a3225
---

# Your recordings

## What it is

When you speak to Taskiem, it keeps the recording for a time. You can play it again to check what you really said, save it, send it to somebody, or delete it.

The words are kept apart from the recording. When the recording goes, the words stay, and so does the sale or the note that came from them.

## When to use it

- A sale looks wrong, and you want to hear what was said.
- Taskiem did not understand you, and you must type it.
- You want to keep a recording for longer than Taskiem does.
- You said something that you do not want anybody to hear.

## Words you will see

- **What I heard**, or **What you said**: the words Taskiem wrote down.
- **The recording is no longer kept.**: it was deleted, or its time is over. The words are still there.
- **Heard: "…"**: over an answer in the **Taskiem** chat, the words Taskiem took from your voice note.
- **All that was said**: the whole of one recording, when you said several things in it.
- **By voice**: on a payment or an invoice, it was recorded by speaking.

## Where to find it

- **Web:** press the small tray beside **Say it** in the side menu. **Voice** opens. Press **Everything**, then the one you want. On a small screen the microphone and the tray are at the top.
- **Phone:** tap the round microphone in the bottom bar, then **Recordings**. Or open **Today** and, under **More**, tap **Voice**.
- **From what it recorded:** on the web, a payment under **Money**, **Transactions**, or an invoice, has a **By voice** card. On the phone, a sale has **What was said**.
- **Chat:** there is no list in chat. Your voice note stays in your own WhatsApp or Telegram, as any other.

## Who can use it

| Whose recording | Who can play and save it | Who can delete it |
| --- | --- | --- |
| Yours | You | You |
| Anybody's | An owner, an admin and an auditor | An owner and an admin |
| One that recorded a sale or a stock count | Also staff who may see sales and stock | You, an owner or an admin |
| One that recorded money, a debt or an invoice | Also staff who may see money and invoices, such as a cashier or a shift manager | You, an owner or an admin |
| A voice note you sent in the **Taskiem** chat of the web or the phone, whatever it recorded | Only you | Only you |

So if an owner says "spent 2,000 on diesel", a cashier who opens it can hear the owner say it. Notes and questions are not open to other staff in this way. Neither is a recording with several things said in it.

Gate staff, and sales people who only work the order desk, have no microphone and no recordings.

Voice may not be on yet for every business. When it is switched off, the microphone goes, but the **Voice** page and the recordings already kept stay.

### What is sent, kept and seen

This is what happens to your voice:

- **Sent out:** the recording goes to a speech company outside Taskiem, which turns it into words. Some names go with it: your products, the first names of staff and riders, and, for those who may pay, the names of common banks. **Names I listen for** in the voice settings shows them. Your list of customers is not sent. But a customer's name that you say aloud is in the recording.
- **Kept by Taskiem:** the recording, for the time your business chose: 30 days, 90 days or a year. It is 90 days unless somebody changed it.
- **Kept longer:** the recording of something that still waits for you, such as a question or a payment, is kept until you deal with it.
- **Kept for good:** the words, with what they recorded.
- **Not kept:** what you say when you type by voice in a long box. Only the words stay.

This manual cannot say how long the speech company keeps what it is sent. To ask, open **Help** in **Settings** or on **You** and talk to a person at Taskiem.

Your voice is not used to know who you are. Nothing is approved by voice.

## How to

### Play a recording

**On the web**

1. Open **Voice** with the tray beside **Say it**, and press **Everything**.
2. Press the one you want.
3. Press play.

**On the phone**

1. Tap the round microphone, then **Recordings**.
2. Tap the one you want, then the play button.

**What happens next:** you hear it. Nobody is told that you played it.

**To undo it:** nothing is changed by playing.

### Save a recording, or send it to somebody

Think before you send it: whoever gets the file can keep it, and deleting it in Taskiem does not delete their copy.

**On the web**

1. Open the voice note from **Voice**, **Everything**.
2. Beside **Save the recording**, press **Save**.

**On the phone**

1. Open the voice note from **Recordings**.
2. Tap **Save or share the recording**.
3. Choose where to keep it, or whom to send it to.

**What happens next:** the web says "Recording saved", and the file is with your downloads. Its name has the day and the time, such as `voice-2026-12-31-0238`. The phone opens its own list of places to save and share. When you said several things at once, the file has all of them.

**To undo it:** delete the file from your computer or phone.

### Delete a recording

**Warning:** this cannot be undone. If you said several things in one go, the recording goes for all of them. Taskiem tells you so before you delete.

**On the web**

1. Open the voice note from **Voice**, **Everything**.
2. Beside **Delete the recording**, press **Delete**.
3. "Delete the recording?" shows. Press **Delete**.

**On the phone**

1. Open the voice note from **Recordings**.
2. Tap **Delete the recording**.
3. Tap **Delete recording**. **Keep it** leaves it alone.

For a sale on the phone, you can also open the sale and tap **Delete the recording** there. It shows only to who said it, an owner or an admin.

**What happens next:** it says "Recording deleted". Nobody can play it, the owner included. The words stay, and the sale, debt or note stays as it was. The voice minutes it used are not given back.

**To undo it:** you cannot.

### Delete the recording of a voice note in your Taskiem chat

**Warning:** this cannot be undone.

**On the web**

1. Press **Chat**, then **Taskiem**.
2. Press the arrow on your voice note, or click it with the right button of the mouse.
3. Press **Delete the recording**, then **Delete**.

**On the phone**

1. Tap **Chats**, then **Taskiem**.
2. Press and hold your voice note.
3. Tap **Delete the recording**, then **Delete recording**.

**What happens next:** the note stays in the chat with "The recording is no longer kept." The answer under it stays too, with the words that were heard. For a voice note on WhatsApp or Telegram, delete the recording under **Voice** on the web or the phone. The voice note in your own WhatsApp or Telegram stays until you delete it there.

**To undo it:** you cannot.

### Check what was heard in the Taskiem chat

**On the web**

1. Press **Chat**, then **Taskiem**.
2. Over the answer to your voice note, read **Heard:** and the words.

**On the phone**

1. Tap **Chats**, then **Taskiem**.
2. Read **Heard:** over the answer.

**What happens next:** if the words are wrong, answer `cancel` if Taskiem is asking you something, and type what you meant.

**To undo it:** nothing is changed by reading.

## Every setting

How long recordings are kept is **Keep recordings for** on the web and **Keep recordings** on the phone, in the voice settings. An owner or an admin sets it for the whole business. See Voice settings (`voice/voice-settings`).

## Messages it sends

None. Taskiem does not tell anybody when a recording is played, saved or deleted, or when its time is over.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "The recording is no longer kept." | It was deleted, or its time is over | Nothing can bring it back. Read the words |
| "The recording is no longer kept." on something you typed | It was made by typing, such as a debt made from a note, and never had a recording | Nothing is lost. Play the note it was made from |
| "This voice note is not here: it may be someone else's, or deleted." | It is not yours, or it is gone | Ask who said it, an owner or an admin |
| No **Delete the recording** on the page | Somebody else said it | Ask them, an owner or an admin |
| "Couldn't load it · Try again" on the phone | The recording did not come through | Check your network and tap **Try again** |
| The words are wrong | It was heard wrong | Play it. If it recorded something, press **Undo** for that and say it again. For a note, use **Change the words** |
| No play button on what I said today | Its recording was deleted | Read the words |

### How long and how many

| What | How long |
| --- | --- |
| Recordings of what you say to Taskiem | 30 days, 90 days or a year, as the business chose |
| Recordings of voice notes in the **Taskiem** chat | The same, from the day you sent it |
| Recordings of something that waits for you | Until you deal with it, then the time above |
| Words | As long as what they recorded |
| Typing by voice | The recording is not kept at all |

Customers' voice notes to your business have their own time.

## What it does not do

- It does not bring back a deleted recording.
- It does not let you delete many recordings at once. A shorter keeping time removes the old ones.
- It does not cut or change a recording.
- It does not record on its own. It listens only after you press the microphone, until you finish or cancel.

## Questions people ask

**Can other staff hear me?**
They hear a recording that made a sale, stock, money, a debt or an invoice that they may see. They do not hear your notes and questions. An owner, an admin and an auditor can hear all of it, except voice notes in your **Taskiem** chat.

**If I delete the recording of a sale, does the sale go?**
No. Only the sound goes. To take the sale out, undo the sale.

**Will the owner know I deleted a recording?**
Nobody is messaged. The page shows "The recording is no longer kept.", and Taskiem keeps a record that it was deleted.

**Can I keep a recording for ever?**
Not in Taskiem. Save it to your phone or computer.

## Related

- Voice settings (`voice/voice-settings`): how long recordings are kept, and the names that are sent.
- Keep notes by voice (`voice/voice-notes`): change or delete a note.
- Talk to Taskiem (`voice/talk-to-taskiem`): how to speak, and what becomes of it.
- Selling at the counter (`shop/selling-at-the-counter`): undo a sale.
- When a customer asks you to erase their details (`settings/privacy-of-customers`): delete a customer's voice note.
