# Voice: everything in it

What people can do by talking to Taskiem: record sales and money, keep notes, ask questions, prepare payments and type by voice, with where it asks, what it keeps and how long.

## Talk to Taskiem

How to say something with the microphone, on the web, the phone, WhatsApp or Telegram, and what happens as it is read.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say something to Taskiem: tap, speak, Done | Action | Say it, in the side bar (a microphone at the top on a small screen) | Tap the round microphone, then **Talk**, speak, then Done or 2 seconds of quiet | Send a voice note to Taskiem on WhatsApp or Telegram | `voice/talk-to-taskiem.md` | Written | `web:voice#VoiceIntro` `phone:voice/voice_mic#VoiceMicButton` `api:POST /v1/voice/commands` `web/src/voice.tsx` `api/voice_chat.go` |
| Hold the microphone, talk, and let go to send | Action | Hold Say it | Hold the round microphone | Record a voice note as the chat app does | `voice/talk-to-taskiem.md` | Written | `phone:voice/voice_mic#VoiceMicButton` `web/src/voice.tsx` |
| Throw a recording away before it is sent | Action | Cancel, or the Esc key | Slide left while holding, or Cancel | No, the chat app's own way | `voice/talk-to-taskiem.md` | Written | `web/src/voice.tsx` `phone:voice/voice_mic#VoiceMicButton` |
| Open the microphone's menu: Talk, To sort, Notes, Recordings, Settings | Action | No, Voice is beside Say it | Tap the round microphone | No | `voice/talk-to-taskiem.md` | Written | `phone:voice/voice_mic#VoiceMicButton` |
| The first-time note, "I'm listening": what voice does and what is kept | Screen | The first press of Say it | The first press of the microphone | No | `voice/talk-to-taskiem.md` | Written | `web:voice#VoiceIntro` `phone:voice/voice_mic#showVoiceIntro` |
| Say several things in one recording | Action | Say it | The microphone | In one voice note | `voice/talk-to-taskiem.md` | Written | `api/voice_v2.go` `api:POST /v1/voice/commands` |
| What it came to, in a line that goes by itself, with Undo, Pay, See it, Answer or Take the photo | Message | At the foot of the page | Over the bar at the foot | The reply to the voice note | `voice/talk-to-taskiem.md` | Written | `web/src/voice.tsx` `phone:voice/voice_news#voiceNewsAction` `api/voice_chat.go` |
| To the person who sent a voice note on WhatsApp or Telegram: what it came to, with Undo, Send, Don't send, answers or Just keep it | Message | No | No | The reply, on WhatsApp or Telegram | `voice/talk-to-taskiem.md` | Written | `api/voice_chat.go` |
| "Your voice note was read, but the chat couldn't be told" | Message | The bell | No, the phone has no list of these | When the chat could not be answered | `voice/talk-to-taskiem.md` | Written | `bell:api/voice_chat#voiceTellSend` |
| Recordings waiting to be sent, or being read | Message | At the foot of the page | Over the bar, and on Today | No | `voice/talk-to-taskiem.md` | Written | `web/src/voice.tsx` `phone:voice/voice_news#voiceNewsAction` `phone:voice/voice_list#VoiceListPage` |
| Speak with no network: it is kept and sent later, at the time it was said | Action | Kept on this computer, then sent by itself | Voice, Waiting to send, Try sending now | No | `voice/talk-to-taskiem.md` | Written | `web/src/lib/voiceQueue.ts` `phone:voice/voice_list#VoiceListPage` |
| Let go of a recording Taskiem did not take | Action | No, it says why and is dropped | Voice, Waiting to send, Let it go | No | `voice/talk-to-taskiem.md` | Written | `phone:voice/voice_list#VoiceListPage` |
| Sign out with recordings not yet sent: asked first, as they are deleted | Action | Sign out, then Cancel or Sign out | Sign out, then Stay signed in or Sign out | No | `voice/talk-to-taskiem.md` | Written | `phone:voice/voice_sign_out#signOutAsking` `web/src/voice.tsx` |
| Switch business with recordings not yet sent: asked first, and they wait for this business | Action | Switch anyway, or Cancel | Switch, or Cancel | No | `voice/talk-to-taskiem.md` | Written | `phone:voice/voice_sign_out#switchAsking` `web/src/voice.tsx` |
| How long a voice note took to be read, counted by the app itself | Action | No | No | No | `voice/talk-to-taskiem.md` | Not for users: the app sends this by itself, for Taskiem's own measuring | `api:POST /v1/voice/commands/{id}/shown` |
| A recording is at most 1 minute | Limit | Say it stops by itself | The microphone's ring fills in a minute | A longer voice note is refused and not kept | `voice/talk-to-taskiem.md` | Written | `api:POST /v1/voice/commands` `mobile/lib/voice/voice_mic.dart` `web/src/lib/voice.ts` |
| Two seconds of quiet after you speak ends the recording | Limit | Say it, when tapped | Talk, from the menu | No | `voice/talk-to-taskiem.md` | Written | `mobile/lib/voice/voice_mic.dart` `web/src/voice.tsx` |
| At most 10 things in one recording | Limit | Say it | The microphone | In one voice note | `voice/talk-to-taskiem.md` | Written | `api/voice_v2.go` |
| At most 200 recordings waiting to be sent: connect first | Limit | On this computer, said when full | On this phone, said when full | No | `voice/talk-to-taskiem.md` | Written | `mobile/lib/voice/voice_queue.dart` `web/src/lib/voiceQueue.ts` |
| A person has 300 recordings or 60 minutes a day; over it, a recording is kept to play and fill in by hand | Limit | Voice, "Over today's voice" | Voice, "Over today's voice" | The reply says it was kept, not read; type or say "voice minutes" to see what is left | `voice/talk-to-taskiem.md` | Written | `api/voice_allowance.go` `api/voice_commands.go` `api:POST /v1/voice/commands` |
| No microphone shows where a PIN is asked | Limit | On a payment's page | On a payment's page | No | `voice/talk-to-taskiem.md` | Written | `web/src/voice.tsx` `mobile/lib/main.dart` |
| Voice notes on Slack are not taken as something said to Taskiem | Limit | No | No | Slack: type it instead | `voice/talk-to-taskiem.md` | Written | `api/voice_chat.go` |
| Ask how much voice is left ("voice minutes") | Action | Say it, or type it in the Taskiem chat | Say it, or type it in the Taskiem chat | Send `voice minutes` | `voice/talk-to-taskiem.md` | Written | `api/voice_allowance.go` `api/chat_office_find.go` |
| Undo on the line that says what came of it | Action | Undo, then Undo again | Undo, then Undo or Keep it | Undo under the reply, at once | `voice/talk-to-taskiem.md` | Written | `web/src/voice.tsx` `phone:voice/voice_news#voiceNewsAction` `api/voice_chat.go` |
| Over about 10 voice notes at once in a chat: "You have sent several voice notes just now" | Limit | No | No | WhatsApp and Telegram | `voice/talk-to-taskiem.md` | Written | `api/voice_chat.go` |
| Voice off, or not on yet: no microphone; a voice note is answered "Voice is off for this business", or "Voice notes are not available here yet" | Message | No microphone | No microphone | The reply | `voice/talk-to-taskiem.md` | Written | `api/voice_chat.go` `api/whatsapp_voice.go` `web/src/voice.tsx` `mobile/lib/voice/voice_queue.dart` |
| The microphone can't be used: refused, none, or busy | Message | A line at the foot, with why | No microphone, Open settings; or Not listening | No | `voice/talk-to-taskiem.md` | Written | `web/src/pages/VoiceNote.tsx` `mobile/lib/voice/voice_mic.dart` |
| A month's voice minutes used up: kept, not read, "Over this month's voice" | Limit | Voice, Questions | Voice, Questions | The reply asks what it was | `voice/talk-to-taskiem.md` | Written | `api/voice_allowance.go` |
| More than 10 things in one recording: "I took only the first 10 things" | Limit | Voice, Questions | Voice, Questions | In the reply | `voice/talk-to-taskiem.md` | Written | `api/voice_v2.go` |
| "Your role here can't …": said at once, nothing recorded | Message | The line, and the voice note | The line, and the voice note | In the reply | `voice/talk-to-taskiem.md` | Written | `api/voice_v2.go` |

## What you can say

The kinds of things Taskiem does by voice, which are recorded at once and which wait for you.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record a sale by voice | Action | Say it: "sold 3 bags of rice, 90,000" | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Add, change or count stock by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record money in, money out or spending by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record who owes you, and a debt paid, by voice; the customer can get a receipt at once | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record goods that came from a supplier by voice; what is owed to the supplier may not be kept | Action | Say it, then Yes | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record a school payment by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Prepare an invoice, or reminders to everyone who owes, by voice; it waits for Send | Action | Say it, then Send | The microphone, then Send | In a voice note, then Send | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_held.go` |
| Send a customer their balance, mark an order ready or collected, or refund one by voice; each waits for Send | Action | Say it, Check, then Send | The microphone, Check, then Send | In a voice note, then Send | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Remind a family, a class or a school about fees by voice; it waits for Send | Action | Say it, then Send | The microphone, then Send | In a voice note, then Send | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `web/src/pages/Voice.tsx` `phone:voice/voice_school#VoiceRemindersPage` |
| Reminders not sent: school reminders said by voice, waiting for Send | Screen | Voice, Questions | School, Needs you | No | `voice/what-you-can-say.md` | Written | `phone:voice/voice_school#VoiceRemindersPage` |
| Ask a question by voice: today's sales, who owes, stock, orders | Action | Say it; the answer and the page it is on | The microphone; the answer and the page it is on | In a voice note; answered in the chat | `voice/what-you-can-say.md` | Written | `api:POST /v1/voice/commands` `api/voice_v2.go` `phone:voice/voice_command#VoiceCommandPage` |
| Ask Taskiem to open a page by voice | Action | Say it: "open voice settings" | The microphone; or it says the page is not in the phone app yet | Say or type "open voice settings" | `voice/what-you-can-say.md` | Written | `api/chat_office_find.go` `phone:voice/voice_command#VoiceCommandPage` |
| Name an order, a rider or a booking by the person's name instead of its number | Action | Say it, then tap which one | The microphone, then tap which one | In a voice note, then tap which one | `voice/what-you-can-say.md` | Written | `api/voice_named.go` |
| Say "undo that", "no, it was 3" or "same for Indomie" about the last thing said | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api/voice_follow.go` |
| "Undo that" reaches back 10 minutes; for an older one, open it and tap Undo | Limit | Voice, tap it, Undo | Voice, tap it, Undo | The chat says so | `voice/what-you-can-say.md` | Written | `api/voice_follow.go` |
| A big figure is not recorded at once: it waits for your tap | Limit | Voice, Questions | Voice, Questions | Asked in the chat | `voice/what-you-can-say.md` | Written | `api/voice_commands.go` `web:pages/Voice#VoiceSettingsPage` |
| What is said in Yoruba, Hausa or Igbo always waits for your Yes | Limit | Voice, Questions | Voice, Questions | Asked in the chat | `voice/what-you-can-say.md` | Written | `api/voice_tongues.go` |
| Accept or cancel an order, or offer it to a rider, by voice; each asks for a Yes first | Action | Say it, Check, then Yes | The microphone, Check, then Yes | In a voice note, then Yes | `voice/what-you-can-say.md` | Written | `api/voice_commands.go` `api/voice_named.go` |
| Ask for a school's figures by voice: who owes in a class, a child's balance, today's collections | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | Written | `api/chat_school_words.go` |
| Add a product, a task, a reminder or a staff member, or close the shop, by voice; each asks "Shall I do it?" | Action | Say it, Check, then Yes | The microphone, Check, then Yes | In a voice note, then Yes | `voice/what-you-can-say.md` | Written | `api/voice_commands.go` |
| A plan ("I will sell…") is kept as a note: "Not recorded: it has not happened" | Limit | Voice, Notes | Voice, Notes | The reply says so | `voice/what-you-can-say.md` | Written | `api/voice_commands.go` |
| What you owe other people ("I owe Femi 2,000") is kept as a note, not in the books | Limit | Voice, Notes | Voice, Notes | The reply says so | `voice/what-you-can-say.md` | Written | `api/voice_commands.go` |
| A sale or spending said to be of another day is kept under that day | Limit | The line says "Kept under …" | The line says "Kept under …" | The reply says so | `voice/what-you-can-say.md` | Written | `api/voice_commands.go` |
| Someone new: a name that is not a customer yet is asked about | Message | Answer, Someone new | Answer, Someone new | A button under the reply | `voice/what-you-can-say.md` | Written | `api/voice_ask.go` |

## Your voice notes and Taskiem's questions

The Voice list, and how to answer what Taskiem was not sure of.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Voice: everything you said to Taskiem, in Questions, Notes and Everything | Screen | Voice, beside Say it in the side bar | The microphone's menu, To sort; or Today, Needs you | No (a voice note saying "open voice" gets only "Here is Voice.") | `voice/questions-and-answers.md` | Written | `route:/voice` `phone:voice/voice_list#VoiceListPage` `api/chat_office_find.go` |
| Show older voice notes | Action | Voice, Show older | Voice, Show older | No | `voice/questions-and-answers.md` | Written | `route:/voice` `phone:voice/voice_list#VoiceListPage` |
| One voice note: play it, what was heard, and what Taskiem did | Screen | Voice, tap one | Voice, tap one | No | `voice/questions-and-answers.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| What became of each: Recorded, Held, Ready to pay, Answered, Waiting for you, Kept as a note, Undone, Sent, Not sent | Message | Voice, on each row | Voice, on each row | In the reply to the voice note | `voice/questions-and-answers.md` | Written | `route:/voice` `phone:voice/voice_list#VoiceListPage` `web/src/lib/voice.ts` |
| Tap an answer to Taskiem's question | Action | The voice note, its answers | Voice, Questions, or the voice note, its answers | Tap a button under the question | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/answer` `route:/voice/:id` `phone:voice/voice_list#VoiceListPage` `phone:voice/voice_command#VoiceCommandPage` |
| Answer by voice | Action | The voice note, Answer by voice | The voice note, Answer by voice | Reply to the question with a voice note | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/answer` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Type the answer | Action | The voice note, Type it | The voice note, Type it | Reply to the question in words | `voice/questions-and-answers.md` | Written | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Change what I heard: put the words right, to be read again | Action | The voice note, Change what I heard | The voice note, Or, Change what I heard | No | `voice/questions-and-answers.md` | Written | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/text` |
| Do it myself: open the page it is done on, by hand; the words are not filled in | Action | The voice note, Do it myself | The voice note, Or, Do it myself | No | `voice/questions-and-answers.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| I did it myself: nothing more to do | Action | The voice note, I did it myself | The voice note, Or, I did it myself | No | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/filled` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Just keep it, with nothing recorded | Action | The voice note, Just keep it | Voice, Questions, or the voice note, Just keep it | The Just keep it button | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/keep` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_list#VoiceListPage` |
| Nothing to do, on a payment you no longer want | Action | The voice note, Nothing to do | The voice note, Nothing to do | The Nothing to do button | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/nothing` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Undo what a voice note recorded | Action | The voice note, Undo this sale (or money, debt, payment, stock change, invoice) | The voice note, the same | The Undo button | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/undo` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_news#voiceNewsAction` |
| Say the same thing said twice is fine | Action | The voice note, It was said twice: fine | The voice note, It was said twice: fine | No | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/seen` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| See each of the things said in one recording | Action | The voice note, "things in this voice note" | The voice note, "things in this voice note" | Listed in the reply, one line each | `voice/questions-and-answers.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api/voice_chat.go` |
| See what a voice note recorded | Action | The voice note, See what it recorded (See this sale, on a sale) | The voice note, tap what I did | No | `voice/questions-and-answers.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Go on in the Taskiem chat with something said: the whole sentence is sent again there; only by who said it, where the chat can go on | Action | The voice note, Continue in chat; then Open the chat | The voice note, Open the chat | The question waits in the chat | `voice/questions-and-answers.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api:POST /v1/voice/commands/{id}/answer` |
| See on a sale's money or an invoice that it was said by voice, and play it | Action | The transaction or the invoice, By voice | No | No | `voice/questions-and-answers.md` | Written | `web/src/pages/Voice.tsx` |
| In the evening: "Taskiem has a question when you have a minute" | Message | The bell | No, the phone has no list of these | No | `voice/questions-and-answers.md` | Written | `bell:api/voice_allowance#voiceTellTx` |
| Taskiem has questions for you | Message | The count beside Say it | Today, Needs you | No | `voice/questions-and-answers.md` | Written | `web/src/voice.tsx` `mobile/lib/chat/today_tab.dart` |
| Only who said it, an owner or an admin can answer, change or undo it; undoing also needs a role that may record it | Limit | The voice note | The voice note | No | `voice/questions-and-answers.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api/voice_commands.go` |
| At most 1,000 characters in changed or typed words | Limit | On the sheet | On the sheet | In the reply | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/text` `api/whatsapp_voice.go` |
| What was paid, sent, matched or counted since can't be undone by voice: change it where it is kept | Limit | The voice note | The voice note | The chat says why | `voice/questions-and-answers.md` | Written | `api:POST /v1/voice/commands/{id}/undo` `api/voice_undo.go` |
| Who sees what was said: an owner, an admin and an auditor see everybody's, others only their own | Limit | Voice | Voice | No | `voice/questions-and-answers.md` | Written | `api/voice_commands.go` |
| A chat question is answered by the next message within 10 minutes, or by replying to it | Limit | No | No | Type or say the answer; or reply to the question's own message | `voice/questions-and-answers.md` | Written | `api/voice_chat.go` |
| Said twice? is asked when the same record is said again within a minute | Limit | Voice, Questions | Voice, Questions | No | `voice/questions-and-answers.md` | Written | `api/voice_commands.go` |
| "Too many answers by voice at once: wait a minute, or type it" | Message | The voice note | The voice note | In the reply | `voice/questions-and-answers.md` | Written | `api/voice_ask.go` |

## Messages said by voice, waiting for Send

What would reach a customer waits here until you send it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send a message said by voice | Action | The voice note, Send | Voice, Send or pay, Send; or the voice note, Send | The Send button | `voice/messages-to-send.md` | Written | `api:POST /v1/voice/commands/{id}/send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_list#VoiceListPage` |
| Don't send it: kept, unsent | Action | The voice note, Don't send | The voice note, Don't send | The Don't send button | `voice/messages-to-send.md` | Written | `api:POST /v1/voice/commands/{id}/dont-send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Change it before sending: the words said are put right and read again; the message's own wording is not changed | Action | The voice note, Change first (Change what I heard, on a reminder) | The voice note, Change first (Change what I heard, on a reminder) | No | `voice/messages-to-send.md` | Written | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/text` |
| Send the messages: all that wait, at once, unticking any to leave | Action | Voice, Questions, Send the messages | Voice, Questions, Send the messages | No | `voice/messages-to-send.md` | Written | `web:pages/Voice#SendAllModal` `phone:voice/voice_list#VoiceSendAllSheet` `api:POST /v1/voice/commands/send` |
| Run something you asked for by voice, or don't | Action | The voice note, Run or Don't run | The voice note, Run or Don't run | The Send button | `voice/messages-to-send.md` | Written | `api:POST /v1/voice/commands/{id}/send` `api:POST /v1/voice/commands/{id}/dont-send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| At most 100 messages sent at once | Limit | Send the messages | Send the messages | No | `voice/messages-to-send.md` | Written | `api:POST /v1/voice/commands/send` `api/voice_held.go` |
| Don't send it: an invoice is kept as a draft; a balance or a reminder is not made | Action | The voice note, Don't send | The voice note, Don't send | The Don't send button | `voice/messages-to-send.md` | Written | `api:POST /v1/voice/commands/{id}/dont-send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Undo an invoice made by voice and not sent | Action | The voice note, Undo this invoice | The voice note, Undo this invoice | No | `voice/messages-to-send.md` | Written | `api/voice_undo.go` |
| "Nothing went to … just now: too many messages to them this hour, or past your plan's SMS allowance" | Message | The voice note, which still waits for Send | The voice note, which still waits for Send | In the reply | `voice/messages-to-send.md` | Written | `engine/lang/messages/en.json` |
| "who said it may no longer send invoices" | Message | The voice note, Send | The voice note, Send | In the reply | `voice/messages-to-send.md` | Written | `api/voice_held.go` |
| "A run waits for its own Run tap." | Message | Send the messages | Send the messages | No | `voice/messages-to-send.md` | Written | `api/voice_held.go` |
| Who may send: invoices and debt reminders need a role that may make invoices, runs a role that may start them | Limit | The voice note | The voice note | The Send button | `voice/messages-to-send.md` | Written | `api/voice_held.go` `engine/access/access.go` |

## Notes by voice

Saying something to remember, finding it again, and making it into something.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Keep a note by voice | Action | Say it: "note…", or anything that is not a sale or a payment | The microphone, the same | In a voice note | `voice/voice-notes.md` | Written | `api:POST /v1/voice/commands` `api/voice_notes.go` |
| Search your notes | Action | Voice, Notes, Search your notes | Voice, Notes, Search your notes | Ask in a voice note: "what did I say about Chidi?" | `voice/voice-notes.md` | Written | `route:/voice` `phone:voice/voice_list#VoiceListPage` |
| Notes about one customer, product, supplier or person on the team | Screen | A note, About, press the name; or Notes about… on some invoices | A note, About, tap the name; or Notes about… on some invoices | No | `voice/voice-notes.md` | Written | `route:/voice/about` `phone:voice/voice_notes#VoiceAboutPage` |
| Join a note to a customer (one who wrote in a chat, or who owes you) or a product | Action | A note, Join it to a customer or product | A note, Join it to a customer or product | No | `voice/voice-notes.md` | Written | `web:pages/Voice#JoinModal` `phone:voice/voice_notes#VoiceJoinPage` `api:POST /v1/voice/commands/{id}/links` |
| Take a customer or a product off a note | Action | A note, About, Take off | A note, About, Remove | No | `voice/voice-notes.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api:POST /v1/voice/commands/{id}/links` |
| Make it into something: a debt, a task or a reminder, with words begun for you | Action | A note, Do something with it, Make | A note, Do something with it, Make it into something | No | `voice/voice-notes.md` | Written | `web:pages/Voice#MakeModal` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/make` |
| Keep it as a note, for something kept with nothing to do | Action | The voice note, Keep it as a note | The voice note, Keep it as a note | No | `voice/voice-notes.md` | Written | `api:POST /v1/voice/commands/{id}/keep` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Change the words of a note: it is read afresh, and names joined by hand stay | Action | A note, Change the words | A note, Change the words | No | `voice/voice-notes.md` | Written | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/text` |
| Delete a note | Action | A note, Delete the note | A note, Delete the note | No | `voice/voice-notes.md` | Written | `api:DELETE /v1/voice/commands/{id}` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| See the notes an answer came from | Action | The answer, From your notes | The answer, From your notes | No | `voice/voice-notes.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| A note comes back on the day it is about | Message | Voice, Today | Today, Needs you | No | `voice/voice-notes.md` | Written | `route:/voice` `mobile/lib/chat/today_tab.dart` |
| On Mondays, how many notes you kept last week | Message | Voice, Today | Today, "notes last week" | No | `voice/voice-notes.md` | Written | `route:/voice` `mobile/lib/chat/today_tab.dart` |
| A note is joined to at most 6 names | Limit | A note, About | A note, About | No | `voice/voice-notes.md` | Written | `api:POST /v1/voice/commands/{id}/links` `api/voice_notes.go` |
| The newest 100 notes about one name are shown | Limit | Notes about… | Notes about… | No | `voice/voice-notes.md` | Written | `route:/voice/about` `phone:voice/voice_notes#VoiceAboutPage` |
| What makes something a note: note, make a note, take note, note am, remember, keep this, for the record; or words about the business | Limit | Say it | The round microphone | In a voice note on WhatsApp or Telegram | `voice/voice-notes.md` | Written | `api/voice_notes.go` |
| The days a note is read to be about: today, tomorrow, a weekday, next week, next month, end of the month, and dates such as the 24th | Limit | A note, About, The day it is about | A note, About, The day it is about | In the answer | `voice/voice-notes.md` | Written | `api/voice_notes.go` |
| Who sees a note: who said it, an owner, an admin and an auditor; who changes it: who said it, an owner and an admin | Limit | A note | A note | No | `voice/voice-notes.md` | Written | `api/voice_commands.go` `api/voice_notes.go` |
| Ask about your notes and get the newest one | Action | Say it: "what did I note about the landlord?" | The microphone, the same | In a voice note | `voice/voice-notes.md` | Written | `api/voice_used.go` |
| Made from this note: what a note was made into | Screen | A note, Made from this note | A note, Made from this note | No | `voice/voice-notes.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| The words of a note are 1 to 1,000 characters | Limit | Change the words; Make it | Change the words; Make it | No | `voice/voice-notes.md` | Written | `api:POST /v1/voice/commands/{id}/text` `api:POST /v1/voice/commands/{id}/make` |

## Pay by voice

Saying a payment, checking it, and confirming it with your PIN or passkey.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say a payment, then check it and pay | Action | Say it: "send 5k to Bayo"; it opens by itself, then Pay | The microphone; it opens by itself, then your PIN, passkey or fingerprint | In a voice note; the reply has a link to pay it in Taskiem | `voice/pay-by-voice.md` | Written | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` `api/voice_pay.go` `api:POST /v1/voice/commands` |
| Say airtime, data, electricity or TV to buy | Action | Say it, then Pay | The microphone, then your PIN | In a voice note | `voice/pay-by-voice.md` | Written | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` `api/voice_commands.go` |
| Choose which account, when a name has several | Action | Which account?, tap one | Tap one, or Say which one | Tap a button | `voice/pay-by-voice.md` | Written | `web:pages/VoicePay#VoicePay` `phone:voice/voice_pay#_pickAccount` `api:POST /v1/voice/commands/{id}/answer` |
| Say which bank | Action | Tap one of the likeliest, Another bank, or Say the bank | Which bank?, the same | Tap a button, or send the bank | `voice/pay-by-voice.md` | Written | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Say how much | Action | Tap an amount, Another amount, or Say the amount | The same | Tap one of two buttons, or send the amount | `voice/pay-by-voice.md` | Written | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Put right an account, phone, meter or smartcard number that was heard wrong | Action | Check the number, or Say the number again | Check the number, or Say the number again | Send the whole number | `voice/pay-by-voice.md` | Written | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Change this payment before paying | Action | Change, beside "Heard"; not on airtime, data, electricity or TV | Change, beside "Heard"; a purchase opens an empty form | No | `voice/pay-by-voice.md` | Written | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| "Who is Tunde?": say or type the account of someone not saved | Action | Type the account and Continue, or Say it | Say which one | Send the account number and bank | `voice/pay-by-voice.md` | Written | `web:pages/VoicePayAsk#PayWhoAnswer` `phone:voice/voice_pay_ask#PayAskSheet` |
| Save this account? Keep a new account by a name after paying it | Action | After paying, Save | After paying, Save | No | `voice/pay-by-voice.md` | Written | `web:pages/VoicePayAsk#SaveAccountAsk` `phone:voice/voice_pay_ask#SaveAccountSheet` |
| Prepare it again, when a payment ran out | Action | Prepare it again, on the payment in Pay people | Prepare it again, on the payment | On the page the link opens | `voice/pay-by-voice.md` | Written | `web:pages/VoicePay#VoicePay` `phone:voice/voice_pay#RanOutSheet` |
| Warnings before paying: a first payment, an account that changed, paid already today, a number that looks like another network | Message | On the payment | On the payment | Under the payment, and on the page the link opens | `voice/pay-by-voice.md` | Written | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| A payment said by voice waits 1 hour, then runs out; nothing is sent | Limit | This payment ran out; the bell says so once | This payment ran out; the bell says so once | The answer says until when it waits | `voice/pay-by-voice.md` | Written | `bell:api/voice_pay#voicePaymentsSettledTx` `api/voice_pay.go` `web:pages/VoicePay#VoicePay` `phone:voice/voice_pay#RanOutSheet` |
| A payment opens by itself only within 30 seconds of being said, on the same page | Limit | Else it is a line at the foot | Else it is a line over the bar | No | `voice/pay-by-voice.md` | Written | `web/src/voice.tsx` `mobile/lib/voice/voice_queue.dart` |
| Account numbers have 10 digits, phone numbers 11; Taskiem never guesses one | Limit | Check the number | Check the number | Asked in the chat | `voice/pay-by-voice.md` | Written | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` |
| Answer "Who is Tunde?", a name that is not saved | Action | Type the account number and bank, Say it, or a saved account to press | A saved account, or Say which one | Tap a button, or send the number and bank | `voice/pay-by-voice.md` | Written | `api/pay_ask.go` `api/voice_commands.go` `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| A payment you closed waits in Questions, or To sort | Screen | Voice, Questions, Pay | To sort, Pay | The link in the answer | `voice/pay-by-voice.md` | Written | `route:/voice` `mobile/lib/voice/voice_list.dart` `api/voice_pay.go` |
| Nothing to do: cancel a payment you said | Action | Voice, the payment, Nothing to do | To sort, the payment, Nothing to do | Nothing to do | `voice/pay-by-voice.md` | Written | `api:POST /v1/voice/commands/{id}/nothing` `api/voice_chat.go` |
| Say "cancel that" to cancel the payment just said | Action | Say it, then Yes, undo | The microphone, then Yes, undo | In a voice note, then Yes, undo | `voice/pay-by-voice.md` | Written | `api/voice_undo.go` |
| Much more than you usually send, or A big amount: the amount may be heard wrong | Message | On the payment | On the payment | No | `voice/pay-by-voice.md` | Written | `api/voice_pay.go` `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| Two payments in one recording: a line each, no box opens by itself | Limit | A line each, Pay | A line each, Pay | One answer with a link each | `voice/pay-by-voice.md` | Written | `api/voice_v2.go` `web/src/lib/voice.ts` `mobile/lib/voice/voice_pay.dart` |
| Voice never confirms a payment or approves one | Limit | The passkey or PIN | The PIN, passkey or fingerprint | The link, then the passkey or PIN | `voice/pay-by-voice.md` | Written | `api/voice_pay.go` `api/voice_commands.go` |
| How a payment started by a voice note ended | Message | No | No | On WhatsApp or Telegram, where it was said | `voice/pay-by-voice.md` | Written | `api/payments_chat_result.go` |
| Which data plan, electricity company, meter type or TV bouquet | Action | A list to press | A list to tap | Tap a button | `voice/pay-by-voice.md` | Written | `api/bills_chat.go` `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| Nothing is made ready for a payment sent already, in another country's money, for a later day, or by a role that may not pay | Message | The answer, over the page | The answer, over the bar | The answer, said or typed | `voice/pay-by-voice.md` | Written | `api/voice_pay_words.go` `engine/lang/messages/en.json` |
| A PIN said aloud is left out of the words, and its recording deleted | Limit | The voice note | The voice note | The answer | `voice/pay-by-voice.md` | Written | `api/voice_pin.go` |

## Riders by voice

What a rider can say about a delivery, and how to put a wrong one right.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say a delivery's step: picked up, on my way, at the door, delivered, customer not home, can't, I'll take it, cash collected | Action | Say it, on Deliveries or one delivery, of a rider business | The microphone, on a rider business | A voice note to Taskiem, or to the business's own WhatsApp | `voice/riders-by-voice.md` | Written | `api:POST /v1/voice/commands` `api/voice_riders.go` `mobile/lib/voice/voice_riders.dart` |
| Say which delivery, when more than one fits | Action | The question on Deliveries, its answers, or Neither | The question, its answers, or Neither | WhatsApp: tap a button; Telegram: say the step again with the number | `voice/riders-by-voice.md` | Written | `api:POST /v1/voice/commands/{id}/answer` `mobile/lib/voice/voice_riders.dart` `api/voice_riders_buttons.go` |
| Take the photo, where the business asks for one on delivery | Action | The voice note, Take the photo | Delivered needs a photo, Take the photo | Send the photo after; Delivered counts already | `voice/riders-by-voice.md` | Written | `phone:voice/voice_riders#askDeliveryPhoto` `route:/voice/:id` `api/voice_riders.go` |
| Wrong one? Tell the business a step was wrong | Action | The voice note, Wrong one? | The voice note, or its line, Wrong one? | Type WRONG | `voice/riders-by-voice.md` | Written | `phone:voice/voice_riders#voiceSayWrong` `api:POST /v1/voice/commands/{id}/wrong` `route:/voice/:id` `api/voice_riders.go` |
| The business is told that a step said by voice was wrong | Message | An alert, and on the delivery's order | An alert, and on the delivery's order | An alert, where the business gets them | `voice/riders-by-voice.md` | Written | `api:POST /v1/voice/commands/{id}/wrong` `api/voice_riders.go` |
| Wrong one? is offered for 24 hours in the app; WRONG on WhatsApp reaches back 30 minutes | Limit | Under Said on the delivery, or the voice note | Under Said on the delivery, or the voice note | WRONG | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` |
| A rider's step has no Undo: the customer was told already | Limit | The voice note | The voice note | No Undo button | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` `route:/voice/:id` |
| Say the cash collected; if it is not what is due, Taskiem asks | Action | All of it, short, or Type it | All of it, short, or Type it | All of it, or short | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` `engine/dispatch/said.go` `mobile/lib/voice/voice_riders.dart` |
| Say the cash was short: the business is told and nothing is recorded | Action | Say "collected 10,000 short"; the photo then waits for the business | The same | The same, or tap short | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` `engine/dispatch/said.go` |
| The rider said: the business reads its rider's words, when, and who was told | Screen | On the order, under Delivery | On the order's delivery | No | `voice/riders-by-voice.md` | Written | `web/src/pages/Dispatch.tsx` `web/src/lib/ridervoice.ts` `mobile/lib/chat/storefront_orders_page.dart` |
| The business reads a rider's words and cannot play the recording; in chat it is not kept | Limit | On the order | On the order | No | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` |
| A rider may send about 20 voice notes in chat, then one every 10 seconds | Limit | No | No | "You have sent several voice notes just now. Please type your message." | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` |
| The month's voice is used up, or voice is off, in the business a rider rides for | Limit | No | No | "this month's voice is used up", or "does not take voice notes" | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` `api/voice_allowance.go` |
| No step fits: "You have no delivery to pick up", "Not now: …", "I didn't catch a step in that" | Message | The line at the foot | The line over the bar | The answer | `voice/riders-by-voice.md` | Written | `api/voice_riders.go` `engine/lang/messages/en.json` |
| Customer not home: the customer and the business are told, at most once in 10 minutes | Message | An alert to the business | An alert to the business | SMS to the customer | `voice/riders-by-voice.md` | Written | `engine/dispatch/said.go` |

## Recordings: play, save and delete

What is kept of what you say, for how long, and how to delete it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Play a recording | Action | The voice note, its player | The voice note, its player | No | `voice/recordings.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Save or share a recording | Action | The voice note, Save the recording, Save | The voice note, Save or share the recording | No | `voice/recordings.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Delete a recording; its words stay | Action | The voice note, Delete the recording | The voice note, Delete the recording | No | `voice/recordings.md` | Written | `api:DELETE /v1/voice/commands/{id}/recording` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Delete the recording of a voice note in your Taskiem chat | Action | The Taskiem chat, the message's menu, Delete the recording | The Taskiem chat, hold the message, Delete the recording | No | `voice/recordings.md` | Written | `phone:chat/voice_note_card#deleteTaskiemRecording` `web/src/pages/TaskiemChat.tsx` |
| "The recording is no longer kept" | Message | The voice note | The voice note | No | `voice/recordings.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `mobile/lib/chat/voice_note_card.dart` |
| "Heard: …" over Taskiem's answer to a voice note | Message | The Taskiem chat | The Taskiem chat | In the reply | `voice/recordings.md` | Written | `mobile/lib/chat/voice_note_card.dart` `web/src/pages/ChatVoiceNote.tsx` |
| By voice: who said it, the words and the recording, on a payment or an invoice | Screen | Money, Transactions, the payment, By voice; or the invoice | The sale, What was said | No | `voice/recordings.md` | Written | `web/src/pages/Voice.tsx` `mobile/lib/chat/sale_page.dart` |
| Delete the recording of a sale from the sale | Action | The voice note, Delete the recording | The sale, Delete the recording | No | `voice/recordings.md` | Written | `mobile/lib/chat/sale_page.dart` `api:DELETE /v1/voice/commands/{id}/recording` |
| Who may play a recording: who said it, an owner, an admin, an auditor, and staff who may see the sale, stock, money or invoice it recorded | Limit | The voice note | The voice note | No | `voice/recordings.md` | Written | `api/voice_commands.go` |
| The recording goes for every thing said in it | Limit | Delete the recording? | Delete the recording? | No | `voice/recordings.md` | Written | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| What still waits for an answer keeps its recording until it is dealt with | Limit | The voice note | The voice note | No | `voice/recordings.md` | Written | `engine/db/migrations/01290_rider_voice_fixes.sql` |

## Voice settings

Turning voice on or off for the business, what is recorded at once, and how long recordings are kept.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Voice settings | Screen | Settings, Secrets & settings, Voice; or Voice, Voice settings | The microphone's menu, Settings; or the business's Settings, Voice, Talking to Taskiem | Type "open voice settings" | `voice/voice-settings.md` | Written | `route:/settings/voice` `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api/chat_office_find.go` |
| Use your voice | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Record at once | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Remind me in the evening (for the whole business) | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Bring notes back on their day | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Keep recordings: 30 days, 90 days or a year (counts for those already kept) | Setting | Voice settings, Recordings | Voice settings, Recordings | No | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| A big figure waits: learnt, or your own amount | Setting | Voice settings, Set your own amount or Use the learnt figure | Voice settings, A big figure waits, Learnt or Your own amount | No | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `phone:voice/voice_settings#_AmountSheet` `api:PUT /v1/voice/settings` |
| See the voice minutes used this month | Action | Voice settings, This month (for who manages the business) | Voice settings, Voice minutes this month | Type "voice minutes" | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api/chat_office_find.go` |
| This month's voice is used up; what is said is still kept | Message | Voice settings | Voice settings | The chat says so | `voice/voice-settings.md` | Written | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api/voice_allowance.go` |
| The business's voice minutes a month follow its plan | Limit | Voice settings, This month | Voice settings, Voice minutes this month | Type "voice minutes" | `voice/voice-settings.md` | Written | `api/voice_allowance.go` `web:pages/Voice#VoiceSettingsPage` |
| Only who manages the business changes these | Limit | Voice settings | Voice settings | No | `voice/voice-settings.md` | Written | `api:PUT /v1/voice/settings` `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` |
| Names I listen for: the names sent with each recording so they are heard right | Screen | Voice settings, Hearing, Names I listen for | Voice settings, Hearing, Names I listen for | No | `voice/voice-settings.md` | Written | `route:/settings/voice/names` `phone:voice/voice_settings#VoiceNamesPage` |
| No list of customers', suppliers', students' or families' names is sent (a name said aloud is in the recording) | Limit | Names I listen for | Names I listen for | No | `voice/voice-settings.md` | Written | `route:/settings/voice/names` `phone:voice/voice_settings#VoiceNamesPage` |
| Names I listen for: products, first names of staff and riders, school words, a rider's words, and common banks | Screen | Voice settings, Hearing, Names I listen for | Voice settings, Hearing, Names I listen for | No | `voice/voice-settings.md` | Written | `route:/settings/voice/names` `phone:voice/voice_settings#VoiceNamesPage` |
| Voice minutes: what is left this month and today | Message | No | No | Type "voice minutes" | `voice/voice-settings.md` | Written | `api/chat_office_find.go` |
| A person may speak 60 minutes, or 300 recordings, a day | Limit | Voice, the question | Voice, the question | Type "voice minutes" | `voice/voice-settings.md` | Written | `api/voice_commands.go` `api/voice_allowance.go` |
| The learnt figure: ten times the usual sale once there are 30 sales in 90 days, ₦100,000 before | Limit | Voice settings, A big figure waits | Voice settings, A big figure waits | No | `voice/voice-settings.md` | Written | `api/voice_commands.go` |
| Taskiem has N questions when you have a minute: the evening notice | Message | The bell | No | No | `voice/voice-settings.md` | Written | `api/voice_allowance.go` |
| Turning voice off also stops typing by voice and voice notes in chat | Limit | Voice settings, Use your voice | Voice settings, Use your voice | "Voice is off for this business, so nothing was recorded" | `voice/voice-settings.md` | Written | `api/voice_commands.go` `api/whatsapp_voice.go` |

## The languages Taskiem hears and answers in

Choosing English, Pidgin, Yoruba, Hausa and Igbo for voice and answers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Languages | Screen | Voice settings, Hearing, Languages | Voice settings, Hearing, Languages | No | `voice/voice-languages.md` | Written | `route:/settings/voice/languages` `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Pidgin | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Yoruba (Yorùbá on the phone) | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Hausa | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Igbo | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| I answer in | Setting | Voice settings, Languages, Answers | Voice settings, Languages, And, I answer in | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| "Ready", or "Beta: more waits for you to check", beside each language | Message | Languages | Languages | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| English is always on | Limit | Languages | Languages | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| What is said in Yoruba, Hausa or Igbo always waits for Yes, though Record at once is on | Limit | Voice, the question | Voice, the question | The answer asks for Yes | `voice/voice-languages.md` | Written | `api/voice_tongues.go` |
| "Read from Hausa, which I am still learning", "I took that as…", "I don't know the word…", "I did not get all of that in…" | Message | Voice, the question | Voice, the question | In the answer | `voice/voice-languages.md` | Written | `api/voice_tongues.go` |
| Only an owner and an admin open Languages | Limit | Languages | Languages is not shown | No | `voice/voice-languages.md` | Written | `api:PUT /v1/languages` |
| Turning off the language under I answer in sets it back to English | Limit | Languages | Languages | No | `voice/voice-languages.md` | Written | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |

## Type by voice

Speaking into a long box instead of typing.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Type by voice in a long box: comments, notes, descriptions, reasons, messages | Action | The microphone in the box, then Done | The microphone in the box, then Done | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `api:POST /v1/voice/type` `mobile/lib/voice/voice_type.dart` |
| Say the marks: "full stop", "comma", "question mark", "exclamation mark", "colon", "new line", "new paragraph" | Action | In the box | In the box | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| Typing by voice, in long boxes (for you, on this browser or phone) | Setting | Voice settings, Typing by voice | Voice settings, Typing by voice, In long boxes | No | `voice/type-by-voice.md` | Written | `web:pages/Voice#TypingByVoice` `phone:voice/voice_settings#_Typing` |
| Why nothing was typed: nothing heard, no network, the voice minutes used up, voice is off | Message | Under the box | Under the box | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` `api:POST /v1/voice/type` |
| At most 5 minutes at a time, and 8 MB | Limit | In the box | In the box | No | `voice/type-by-voice.md` | Written | `api:POST /v1/voice/type` `mobile/lib/voice/voice_type.dart` `web:voiceType#VoiceTextarea` |
| Only the words are kept, never the recording; its time counts in the month's voice minutes | Limit | Voice settings, Typing by voice | Voice settings, Typing by voice | No | `voice/type-by-voice.md` | Written | `web:pages/Voice#TypingByVoice` `phone:voice/voice_settings#_Typing` `api/voice_type.go` |
| The microphone is only in long boxes (three lines or more, or 200 characters or more) | Limit | Long boxes | Long boxes | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| Take out what was typed by voice (Take it out) | Action | Under the box | Under the box | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| Stop without typing (Cancel, while it listens) | Action | In the box | In the box | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| When the network or the speech service fails, what was said is kept: Try again, or Throw it away | Action | Under the box | Under the box | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| "120 over: shorten it to save, as you would a typed one.": words longer than the box are not cut, and it does not save | Message | Under the box | Under the box | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| "Your words are still being written. Leave anyway?" | Message | Leaving the page | No | No | `voice/type-by-voice.md` | Written | `web:voiceType#VoiceTextarea` |

## Customers' voice notes

What happens when a customer or a parent sends the business a voice note.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Play a customer's voice note and read its words | Action | Chat, the customer, the message | Chats, the customer, the message | No | `voice/customers-voice-notes.md` | Written | `web:pages/CustomerVoice#OrderInWords` `web/src/pages/CustomerVoice.tsx` `mobile/lib/voice/voice_customers.dart` |
| Make the order a customer said in a voice note | Action | An order in their words, Make the order | An order in their words, Make the order | No | `voice/customers-voice-notes.md` | Written | `web:pages/CustomerVoice#OrderInWords` `mobile/lib/voice/voice_customers.dart` |
| Pick up from: which shop, when making the order | Setting | An order in their words, after Make the order, Pick up from | Pick up from, after Make the order | No | `voice/customers-voice-notes.md` | Written | `web:pages/CustomerVoice#OrderInWords` |
| Change the order before making it | Action | An order in their words, Change it | An order in their words, Change it | No | `voice/customers-voice-notes.md` | Written | `web:pages/CustomerVoice#OrderInWords` `mobile/lib/voice/voice_customers.dart` |
| Record a promise to pay as a payment plan | Action | A promise to pay, in their words, Record the promise | The same, Record the promise | No | `voice/customers-voice-notes.md` | Written | `web/src/pages/CustomerVoice.tsx` `mobile/lib/voice/voice_customers.dart` |
| Delete the recording of a customer's voice note | Action | The customer's chat, the message's menu, Delete the recording | The customer's chat, hold the message, Delete the recording | No | `voice/customers-voice-notes.md` | Written | `api:DELETE /v1/customer-chats/{id}/messages/{message}/voice` |
| As a customer, delete the recording of your own voice note to a business | Action | Your chat with the business, the message's menu | Your chat with the business, hold the message | Reply DELETE to the business on WhatsApp: the latest one goes | `voice/customers-voice-notes.md` | Written | `api:DELETE /v1/me/chats/{id}/messages/{message}/voice` `api/voice_customers.go` |
| To a customer, once: their voice notes are kept so the business can play them back, and for how long | Message | In their chat | In their chat | In their WhatsApp chat | `voice/customers-voice-notes.md` | Written | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api/voice_customers.go` |
| To a customer: what they owe, or where their order or delivery is, answered at once from their own records | Message | In their chat | In their chat | In their WhatsApp chat | `voice/customers-voice-notes.md` | Written | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api/voice_customers.go` |
| Customers' voice notes: the settings | Screen | Voice settings, Customers' voice notes | Voice settings, Customers' voice notes | No | `voice/customers-voice-notes.md` | Written | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` |
| Keep customers' voice notes for: 30 days, 90 days or a year | Setting | Voice settings, Customers' voice notes | Customers' voice notes, Kept to play back | No | `voice/customers-voice-notes.md` | Written | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api:PUT /v1/voice/settings` |
| Answer their own questions at once | Setting | Voice settings, Customers' voice notes | Customers' voice notes, Their own questions | No | `voice/customers-voice-notes.md` | Written | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api:PUT /v1/voice/settings` |
| Customers' voice notes are taken on the business's own WhatsApp number and in the Taskiem app, not on Telegram | Limit | Chat, the customer | Chats, the customer | On the business's own WhatsApp number | `voice/customers-voice-notes.md` | Written | `api/customer_chat.go` `api/voice_customers.go` |
| Over the month's voice minutes, a customer's voice note is kept but not put in words | Limit | Chat, under the message | Under the message | No | `voice/customers-voice-notes.md` | Written | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api/voice_customers.go` |
| A voice note longer than 1 minute is kept but not put in words, and the line under it says so | Limit | Chat, under the message | Under the message | No | `voice/customers-voice-notes.md` | Written | `api/voice_customers.go` `engine/voice/voice.go` |
| The card for an order in a voice note shows only for the business's own WhatsApp number, not for the app | Limit | Chat, under the message | Under the message | No | `voice/customers-voice-notes.md` | Written | `api/voice_customers.go` |
| With voice off, a voice note on WhatsApp shows as "Sent a voice note" with nothing to play, and the customer is asked to type it | Limit | Chat, the message | The message | In the customer's WhatsApp chat | `voice/customers-voice-notes.md` | Written | `api/voice_customers.go` `api/customer_chat.go` |
| A customer's "yes" in a voice note confirms the order sent to them | Action | No | No | A voice note to the business | `voice/customers-voice-notes.md` | Written | `api/order_drafts.go` `api/voice_customers.go` |
| For customers: ask about your order or what you owe in a voice note | Action | Your chat with the business, Record a voice note | Your chat with the business, the microphone | A voice note to the business on WhatsApp | `voice/customers-voice-notes.md` | Written | `web/src/pages/PersonChats.tsx` `mobile/lib/chat/my_chat.dart` `api/voice_customers.go` |
| To a customer in the app: "Sent to …: they answer this one themselves." | Message | Under the voice note | Under the voice note | No | `voice/customers-voice-notes.md` | Written | `web/src/lib/customervoice.ts` `mobile/lib/voice/voice_customers.dart` |
| To a customer on WhatsApp who typed DELETE: the recording is gone, the words stay | Message | No | No | In their WhatsApp chat | `voice/customers-voice-notes.md` | Written | `api/voice_customers.go` `engine/lang/messages/en.json` |
| To a parent who asks about another family's child: only their own children are answered about | Message | In their chat | In their chat | In their WhatsApp chat | `voice/customers-voice-notes.md` | Written | `api/voice_parents_test.go` `api/voice_customers.go` |
| To a customer whose voice note is over a minute long: say it in shorter parts, or type it | Message | In their chat | In their chat | In their WhatsApp chat | `voice/customers-voice-notes.md` | Written | `api/voice_customers.go` |
| A customer who wants to cancel, complains, says they paid or asks for a refund is never answered at once: it waits for you | Limit | Chat, the customer | Chats, the customer | On the business's own WhatsApp number | `voice/customers-voice-notes.md` | Written | `api/voice_customers.go` |

## How to treat something you buy

The question on each line you buy: just record it, add it to stock, or keep track of it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| "How should we treat it?" on a line you are buying | Screen | The order, "How each is treated"; and when you order from a price list | The order, "How each is treated"; and when you order from a price list | Asked in the chat, with buttons, when an order is drafted from a supplier's price list | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| Just record it | Setting | How should we treat it? | How should we treat it? | The Just record it button | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| Add to stock | Setting | How should we treat it? | How should we treat it? | The Add to stock button | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| Keep track of it (on Things we have) | Setting | How should we treat it? | How should we treat it? | The Keep track of it button | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| Which stock item it goes into | Setting | Which stock item? | Stock item | Tap one, or type its name | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| How many of your stock item one of what you buy is (1 to 1,000,000; asked only when the units differ) | Setting | "How many … is one …?" | "How many … is one …?" | Asked in the chat, answered with a number | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| Make a new stock item from the line: its name, and whether you sell it | Action | Which stock item?, "A new stock item…" | Stock item, "Make a new one" | "A new one" (it takes the line's name) | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#NewStockItemSheet` `api/chat_purchase_treat.go` |
| Selling price (₦, optional) of the new stock item | Setting | A new stock item, Do you sell it?, "Yes, customers buy it" | No | No | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` |
| Unit of the new stock item | Setting | No, the line's unit is used | A new stock item, Unit | No, the line's unit is used | `stock/treat-what-you-buy.md` | Written | `phone:chat/treat_line#NewStockItemSheet` |
| Label: what the spending is grouped by | Setting | Label | Label | Tap a label, Another, or No label | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#LabelPickSheet` `phone:chat/treat_line#TreatQuestion` `api/chat_purchase_treat.go` |
| Remember for next time (shown when you change an item Taskiem knows) | Setting | "Change for this order", then "Remember for next time" | "Change", then "Remember for next time" | No | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` |
| Put many things on Things we have, one row each, or just record them | Action | Yes, one row each, or Just record them | Put them on, or Just record them | Yes, one row each, or Just record them | `stock/treat-what-you-buy.md` | Written | `phone:chat/treat_line#askTrackMany` `web/src/pages/TreatLine.tsx` `api/chat_purchase_treat.go` |
| More than 50 on one line asks before each gets its own row | Limit | When you save | When you save | Asked in the chat | `stock/treat-what-you-buy.md` | Written | `engine/stock/purchaselines.go` `phone:chat/treat_line#askTrackMany` |
| At most 200 on one line can be kept track of | Limit | How should we treat it? | How should we treat it? | The chat says so | `stock/treat-what-you-buy.md` | Written | `engine/stock/purchaselines.go` `api/stock_purchases.go` |
| At most 60 characters in a label | Limit | Label | Label | No | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#LabelPickSheet` |
| Once some of a line has come, how it is treated stays | Limit | "It came, so it stays as it is" | "it came, so it stays" | No, the chat cannot change a line | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` `phone:chat/treat_line#TreatQuestion` |
| Go back to what is remembered | Action | "As remembered" | No | No | `stock/treat-what-you-buy.md` | Written | `web:pages/TreatLine#TreatQuestion` |
