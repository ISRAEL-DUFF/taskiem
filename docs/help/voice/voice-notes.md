---
id: voice/voice-notes
title: Keep notes by voice
area: voice
also_called: [note, notes, voice note, remember this, reminder note, memo, keep this, take note, note am, jot down, write this down, notes about a customer, search my notes, "Kept as a note", "Kept, nothing to do", voice notes in chat, record a voice note]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone, chat]
sources: [web/src/voice.tsx, web/src/pages/Voice.tsx, web/src/pages/VoiceNote.tsx, web/src/pages/ChatVoiceNote.tsx, web/src/pages/ChatComposer.tsx, web/src/pages/Invoices.tsx, web/src/lib/voice.ts, mobile/lib/voice/voice_notes.dart, mobile/lib/voice/voice_list.dart, mobile/lib/voice/voice_command.dart, mobile/lib/voice/voice_mic.dart, mobile/lib/chat/composer.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/invoices_page.dart, api/voice_notes.go, api/voice_used.go, api/voice_commands.go, api/voice_chat.go, api/whatsapp_voice.go, api/chat_voice_note.go, api/chat_refs_search.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 7906bc8cd
---

# Keep notes by voice

## What it is

Say something you want to remember, and Taskiem keeps it as a note. It keeps your words and, for a time, the recording.

Say "note Chidi Okafor will pay on Friday". Taskiem answers "Kept as a note · about Chidi Okafor · Friday 1 January". On Friday the note comes back to you.

A note is only a note. It records no sale and no debt, it messages nobody, and no customer sees it.

## When to use it

- A customer promises to pay on a day.
- You learn what a customer likes, such as no pepper.
- Something in the shop needs care, such as the freezer or the generator.
- You want to know later what you said about a person or a product.

## Words you will see

- **Kept as a note**: your words are saved.
- **Kept, nothing to do**: Taskiem heard no work in it, such as "good morning". It is saved, but it is not among your notes.
- **About**: the names and the day that Taskiem found in the note.
- **Customer, Product, Supplier, On the team**: what kind of name it is.
- **The day it is about**: the day the note comes back.
- **From your notes**: the notes an answer was taken from.

## Where to find it

- **Web:** press **Say it** at the bottom of the side menu to speak. On a small screen it is a microphone at the top. The small tray beside **Say it** opens **Voice**. Your notes are under **Notes**.
- **Phone:** tap the round microphone in the middle of the bottom bar, then **Notes**. Or open **Today** and, under **More**, tap **Voice**.
- **Chat:** send a voice note to Taskiem on WhatsApp or Telegram. You cannot open your list of notes there, but you can ask about them.

## Who can use it

Everybody on the team can keep notes, except gate staff and sales people who only work the order desk.

- **You** see your own notes.
- **An owner, an admin and an auditor** see everybody's notes and can play them.
- **Only the person who said a note, an owner or an admin** can change it or delete it. An auditor only looks. The auditor sees: "Ada Obi said it: only they, or who manages the business, can change or undo it."
- Another member of staff who opens the address of your note sees "This voice note is not here: it may be someone else's, or deleted."

Taskiem joins a customer's name to a note only for somebody who may send invoices: an owner, an admin, a shift manager or an operator. For the others the words are kept, without the name under **About**.

Voice may not be on yet for every business. When it is off, there is no microphone in the menu, and a voice note on WhatsApp is answered "Voice notes are not available here yet. Please type your message." WhatsApp and Telegram may not be on yet for everybody either.

## How to

### Keep a note

Start with "note", "make a note", "take note", "note am", "remember", "keep this" or "for the record". "Please" and "abeg" may come first. All of these were kept:

- "note Chidi Okafor will pay on Friday"
- "abeg make a note say Bola Ade no dey like pepper"
- "remember the POS paper dey finish"
- "make a note, the landlord is coming tomorrow"
- "note am say light bill go come on Monday"
- "for the record, I gave the driver the spare key"

You may leave the word out when you speak about the business. "Mama Tee Foods will bring rice next Tuesday" and "no light since yesterday" were kept too.

**Say a note alone, or pause after it.** "note buy oil. sold 2 rice, 7,000", with a pause, gave a note and a sale. Without the pause all of it can be kept as the note, and the sale is not recorded.

If you say only "note", Taskiem asks "What should I note?". Say or type it, and it is kept.

**On the web**

1. Press **Say it**, and speak.
2. Press **Done**.

**On the phone**

1. Hold the round microphone, speak, and let go. Or tap it, tap **Talk**, speak and finish.

**In chat**

1. Send the voice note to Taskiem on WhatsApp or Telegram.

This is for voice only. The word "note" typed to Taskiem is not kept as a note. A voice note in the **Taskiem** chat on the web or the phone is not kept as one either: use the microphone.

**What happens next:** you see "Kept as a note" with the first names and the day. If you said a name in full, it is joined to the note. A first name is enough when only one person or product has it. The day is read from words such as today, tomorrow, Friday, next week, next month and end of the month, and from dates such as "on the 24th" and "24 December". It is the next such day.

**To undo it:** delete the note.

### Find a note

**On the web**

1. Open **Voice** with the tray beside **Say it**, and press **Notes**.
2. Type in **Search your notes**. It looks in your words and in the names.
3. Press the note to open it. Press **Show older** at the foot for earlier ones.

**On the phone**

1. Tap the round microphone, then **Notes**.
2. Type in **Search your notes**, and tap the note.

**In chat**

Ask, in a voice note. These were answered:

- "what did I say about Chidi?"
- "what did I note about the landlord?"
- "wetin I talk about generator?"
- "what is in my notes about Bola Ade"

You can ask the same with the microphone on the web and the phone.

**What happens next:** Taskiem answers with the newest one: "You noted today: “make a note, the landlord is coming tomorrow”". When there are several it says how many. Open the answer on the web or the phone to see them all under **From your notes**. For an owner, an admin or an auditor the answer also uses notes that others said, and it names them: "Sam Eze noted today: …".

**To undo it:** nothing is changed by looking.

### See every note about one name

**On the web**

1. Open a note.
2. Under **About**, press the name. **Notes about** that name opens.

Some invoices also have a **Notes about** link.

**On the phone**

1. Open a note.
2. Under **About**, tap the name. Some invoices also have a **Notes about** row.

**In chat**

There is no list in chat. Ask "what did I say about Chidi?".

**What happens next:** you see the newest 100 notes about that customer, product, supplier or person on the team. You see only notes you may see.

**To undo it:** nothing is changed by looking.

### Join a note to a customer or a product

Do this when Taskiem did not find the name by itself. You cannot join a supplier or a person on the team by hand.

**On the web**

1. Open the note and press **Join it to a customer or product**.
2. Choose **A customer** or **A product**.
3. Type the name and press it.

**On the phone**

1. Open the note and tap **Join it to a customer or product**.
2. Search, and tap the customer or the product.

**In chat**

You cannot do this in chat. Say the full name in the note, and Taskiem joins it by itself.

**What happens next:** the web says "Joined", and the name shows under **About**. The search finds customers who have written to your business in a chat, and customers who owe you. Those who owe show only to somebody who may send invoices. Another customer gives "Nothing found." For them, say the name in the note.

**To undo it:** take the name off.

### Take a customer or a product off a note

**On the web**

1. Open the note.
2. Under **About**, press **Take off** beside the name.

**On the phone**

1. Open the note.
2. Under **About**, tap **Remove** beside the name.

**In chat**

You cannot do this in chat.

**What happens next:** the name goes from **About**, and the note stays. Suppliers and people on the team have no such button.

**To undo it:** join it again.

### Make a note into a debt, a task or a reminder

**On the web**

1. Open the note. Beside **Make it into something**, press **Make**.
2. Choose **A debt**, **A task** or **A reminder**.
3. In **Say it as I should read it**, put the words as in the table.
4. Press **Make it**.

**On the phone**

1. Open the note and tap **Make it into something**.
2. Tap **A debt**, **A task** or **A reminder**.
3. Put the words as in the table, and tap **Make it**.

**In chat**

You cannot do this from a note in chat. Send the same words to Taskiem as a new voice note.

The box starts with words for you, such as "Chidi Okafor owes", "Tell Sam to …" or "Remind me on 5 January: …". Finish them. When a name is missing, the line under the box says where to put it, and **Make it** waits until you do. These work:

| To make | Write | What came of it |
| --- | --- | --- |
| A debt | "Chidi Okafor owes 3,000 for tray" | Recorded at once, for a customer you already have |
| A task | "tell Sam to give the caterer the big cooler on Friday" | Asks you first |
| A reminder | "Remind me on Friday to call Chidi" | Asks you first |

**What happens next:** the new thing shows under **Made from this note**. A debt is recorded at once, and the customer is not messaged. For a task or a reminder, open it there and press **Yes**. After **Yes**, the person given the task is told in their own Taskiem chat. You need the right to do the thing itself: a viewer who tried a debt was told "You cannot record debts or payments in" the business.

**To undo it:** open what was made and undo it there. The note stays either way.

### Keep something as a note after all

For something that says "Kept, nothing to do".

**On the web**

1. Open **Voice**, then **Everything**, and press it.
2. Press **Keep it as a note**.

**On the phone**

1. Tap the round microphone, then **Recordings**, and tap it.
2. Tap **Keep it as a note**.

**In chat**

You cannot do this in chat. Say it again, starting with "note".

**What happens next:** it is now among your **Notes**. A question that Taskiem still asks you has **Just keep it**, which does the same.

**To undo it:** delete the note.

### Change the words of a note

**On the web**

1. Open the note. Beside **Change the words**, press **Change**.
2. Correct the words and press **Read it**.

**On the phone**

1. Open the note and tap **Change the words**.
2. Correct them and tap **Read it**.

**In chat**

You cannot do this in chat.

**What happens next:** the names and the day follow the new words. A customer or a product that you joined by hand stays. If the new words are a sale or a debt, they can be recorded as one. The recording stays as you said it.

**To undo it:** change the words back.

### Delete a note

**Warning:** this cannot be undone. The words and the recording go, for everyone. If you said several things in one go, the recording can go for all of them. Taskiem tells you before you delete.

**On the web**

1. Open the note. Beside **Delete the note**, press **Delete**.
2. Press **Delete** again.

**On the phone**

1. Open the note and tap **Delete the note**.
2. Tap **Delete**. **Keep it** leaves it alone.

**In chat**

You cannot do this in chat.

**What happens next:** the note is gone from every list. What was made from it, such as a debt, stays. Something kept with nothing to do has **Delete it** in the same place.

**To undo it:** you cannot. Say the note again.

### Send a voice note in a chat

The microphone in a chat's message box is a different one. In a chat with a person it sends them your voice. In the **Taskiem** chat, Taskiem reads what you said as if you had typed it.

**On the web**

1. Press **Chat**, and open the chat. The message box must be empty.
2. Hold the microphone, speak and let go. It is sent at once. Slide left before you let go to cancel.
3. Or press it once, speak, and press **Done**. Then press **Send**. **Cancel** throws it away.

**On the phone**

1. Tap **Chats**, and open the chat. The message box must be empty.
2. Hold the microphone, speak and let go. Slide left to cancel.
3. Or tap it, speak, and send when you are done.

**In chat**

Record a voice note in WhatsApp or Telegram as you always do.

**What happens next:** in the **Taskiem** chat, the answer starts with what was heard and "Voice notes are in beta, so please check this." "who owes me", spoken there, was answered with the list of debtors. Nobody else in the business can play this voice note, not even the owner. Words that begin with "note" are kept as a note, and you find them in **Voice**, under **Notes**.

**To undo it:** nothing is recorded until you agree to what Taskiem reads back. To take away the recording in the Taskiem chat, see Your recordings (`voice/recordings`).

## Every setting

Notes have one setting: **Bring notes back on their day**, on the **Voice settings** page. It is explained in Voice settings (`voice/voice-settings`).

## Messages it sends

Nothing goes to a customer. You see these inside Taskiem:

| Message | Who sees it | When | How to stop it |
| --- | --- | --- | --- |
| Your note, with "Your note today" under it, or "Sam Eze’s note today" when somebody else said it | Who said it, and an owner, an admin or an auditor | On the day it is about: web **Voice**, **Today**; phone **Today** | An owner or admin turns off **Bring notes back on their day** |
| "3 notes last week", with how many were about customers, products, suppliers and staff | The same people, each for the notes they may see | On Mondays, in the same places | It cannot be turned off alone |

No WhatsApp message, text message or email is sent for a note.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "I didn't catch that one. Play it and tell me?" | Nothing was heard | Open it in **Questions**, play it, and type what you said |
| "I couldn't read this one. Play it and tell me what you said?" | The speech service did not answer | Open it and type the words, or say it again |
| The words are wrong | It was heard wrong | **Change the words** |
| My sale was kept as a note | You said "note" first, or the sale came after a note with no pause | Say the sale again, alone. Then delete the note |
| "Kept, nothing to do" | Taskiem heard nothing about the business | **Keep it as a note** |
| The customer's name is not under **About** | The customer is not in your invoices or debts, another has the same first name, or your role may not send invoices | Say the full name, or **Join it to a customer or product** |
| "Nothing found." when you join a customer | The customer never wrote to you in a chat and owes nothing, or their name is written another way | **Change the words** so that they hold the full name |
| "Your role does not show customers." when you join one | Your role may not see customers | Ask who manages the business to join it, or join a product |
| "a note is joined to 6 names at most" | The note has 6 names already | Take one off first |
| The note did not come back on its day | No day was heard, or the setting is off | Look at **The day it is about** on the note, and change the words. Ask an owner about the setting |
| "only a note, or something kept with nothing to do, is deleted" | It recorded something, such as a sale | Undo the sale instead |
| "only who said it, or who manages the business, makes something of it" | It is another person's note | Ask them, an owner or an admin |
| "Please type your answer: voice notes only start something new." | In the Taskiem chat, Taskiem is waiting for an answer | Type the answer |
| "You have sent several voice notes just now. Please type your message." | Too many voice notes in a short time in the Taskiem chat | Wait a little, or type |
| "I can only listen to voice notes and audio. Please type your message." | The file is not a sound file | Record a voice note |
| "The microphone could not be used. Allow it for this page and try again." | The browser may not use the microphone | Allow it in the browser, by the address |

### How long and how many

| What | Limit |
| --- | --- |
| One recording | 60 seconds |
| A voice note in the Taskiem chat | 60 seconds |
| The words of a note | 1,000 characters |
| Names joined to one note | 6 |
| Notes shown about one name | The newest 100 |

The words of a note stay until somebody deletes it. The recording goes after the time your business keeps recordings, 90 days unless an owner or admin changed it.

## What it does not do

- It does not keep a note that you type. Notes come from your voice.
- It does not remind you at an hour. A note comes back on its day. For an hour, make a reminder.
- It does not let you choose the day by hand. Change the words instead.
- It does not send a note to a member of staff. Make a task for that.
- It does not hide your notes from an owner, an admin or an auditor.

## Questions people ask

**Can my boss see my notes?**
Yes. An owner, an admin and an auditor see and play everybody's notes. Other staff do not see yours.

**Does the customer know I made a note about them?**
No. Nothing is sent.

**Does a note that Chidi owes me money count as a debt?**
No. It is only words. Make it into a debt, or say "Chidi Okafor owes 3,000".

**Do notes use my voice minutes?**
Yes. Everything you say counts in the month, a note that you later delete too.

**Can I write a note without speaking?**
Not a new one. You can only change the words of one you said.

## Related

- Talk to Taskiem (`voice/talk-to-taskiem`): the microphone, step by step.
- Your recordings (`voice/recordings`): play, save and delete what you said.
- Voice settings (`voice/voice-settings`): bring notes back, and how long recordings are kept.
- What you can say (`voice/what-you-can-say`): sales, money and the rest.
- Talking to Taskiem (`chat/talking-to-taskiem`): what you can do there by typing. A typed note is not kept as a note.
