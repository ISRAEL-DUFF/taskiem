# Voice: everything in it

What people can do by talking to Taskiem: record sales and money, keep notes, ask questions, prepare payments and type by voice, with where it asks, what it keeps and how long.

## Talk to Taskiem

How to say something with the microphone, on the web, the phone, WhatsApp or Telegram, and what happens as it is read.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say something to Taskiem: tap, speak, Done | Action | Say it, in the side bar (a microphone at the top on a small screen) | Tap the round microphone, then Talk | Send a voice note to Taskiem on WhatsApp or Telegram | `voice/talk-to-taskiem.md` | To do | `web:voice#VoiceIntro` `phone:voice/voice_mic#VoiceMicButton` `api:POST /v1/voice/commands` `web/src/voice.tsx` `api/voice_chat.go` |
| Hold the microphone, talk, and let go to send | Action | Hold Say it | Hold the round microphone | Record a voice note as the chat app does | `voice/talk-to-taskiem.md` | To do | `phone:voice/voice_mic#VoiceMicButton` `web/src/voice.tsx` |
| Throw a recording away before it is sent | Action | Cancel, or the Esc key | Slide left while holding, or Cancel | No, the chat app's own way | `voice/talk-to-taskiem.md` | To do | `web/src/voice.tsx` `phone:voice/voice_mic#VoiceMicButton` |
| Open the microphone's menu: Talk, To sort, Notes, Recordings, Settings | Action | No, Voice is beside Say it | Tap the round microphone | No | `voice/talk-to-taskiem.md` | To do | `phone:voice/voice_mic#VoiceMicButton` |
| The first-time note, "I'm listening": what voice does and what is kept | Screen | The first press of Say it | The first press of the microphone | No | `voice/talk-to-taskiem.md` | To do | `web:voice#VoiceIntro` `phone:voice/voice_mic#showVoiceIntro` |
| Say several things in one recording | Action | Say it | The microphone | In one voice note | `voice/talk-to-taskiem.md` | To do | `api/voice_v2.go` `api:POST /v1/voice/commands` |
| What it came to, in a line that goes by itself, with Undo, Pay, See it, Answer or Take the photo | Message | At the foot of the page | Over the bar at the foot | The reply to the voice note | `voice/talk-to-taskiem.md` | To do | `web/src/voice.tsx` `phone:voice/voice_news#voiceNewsAction` `api/voice_chat.go` |
| To the person who sent a voice note on WhatsApp or Telegram: what it came to, with Undo, Send, Don't send, answers or Just keep it | Message | No | No | The reply, on WhatsApp or Telegram | `voice/talk-to-taskiem.md` | To do | `api/voice_chat.go` |
| "Your voice note was read, but the chat couldn't be told" | Message | The bell | No, the phone has no list of these | When the chat could not be answered | `voice/talk-to-taskiem.md` | To do | `bell:api/voice_chat#voiceTellSend` |
| Recordings waiting to be sent, or being read | Message | At the foot of the page | Over the bar, and on Today | No | `voice/talk-to-taskiem.md` | To do | `web/src/voice.tsx` `phone:voice/voice_news#voiceNewsAction` `phone:voice/voice_list#VoiceListPage` |
| Speak with no network: it is kept and sent later, at the time it was said | Action | Kept on this computer, then sent by itself | Voice, Waiting to send, Try sending now | No | `voice/talk-to-taskiem.md` | To do | `web/src/lib/voiceQueue.ts` `phone:voice/voice_list#VoiceListPage` |
| Let go of a recording Taskiem did not take | Action | No, it says why and is dropped | Voice, Waiting to send, Let it go | No | `voice/talk-to-taskiem.md` | To do | `phone:voice/voice_list#VoiceListPage` |
| Sign out with recordings not yet sent: asked first, as they are deleted | Action | On Sign out | On Sign out | No | `voice/talk-to-taskiem.md` | To do | `phone:voice/voice_sign_out#signOutAsking` `web/src/voice.tsx` |
| Switch business with recordings not yet sent: asked first, and they wait for this business | Action | On switching business | On switching business | No | `voice/talk-to-taskiem.md` | To do | `phone:voice/voice_sign_out#switchAsking` `web/src/voice.tsx` |
| How long a voice note took to be read, counted by the app itself | Action | No | No | No | `voice/talk-to-taskiem.md` | Not for users: the app sends this by itself, for Taskiem's own measuring | `api:POST /v1/voice/commands/{id}/shown` |
| A recording is at most 1 minute | Limit | Say it stops by itself | The microphone's ring fills in a minute | For a voice note sent as a command too | `voice/talk-to-taskiem.md` | To do | `api:POST /v1/voice/commands` `mobile/lib/voice/voice_mic.dart` `web/src/lib/voice.ts` |
| Two seconds of quiet after you speak ends the recording | Limit | Say it, when tapped | Talk, from the menu | No | `voice/talk-to-taskiem.md` | To do | `mobile/lib/voice/voice_mic.dart` `web/src/voice.tsx` |
| At most 10 things in one recording | Limit | Say it | The microphone | In one voice note | `voice/talk-to-taskiem.md` | To do | `api/voice_v2.go` |
| At most 200 recordings waiting to be sent: connect first | Limit | On this computer, said when full | On this phone, said when full | No | `voice/talk-to-taskiem.md` | To do | `mobile/lib/voice/voice_queue.dart` `web/src/lib/voiceQueue.ts` |
| A person has 300 recordings or 60 minutes a day; over it, a recording is kept to play and fill in by hand | Limit | Voice, "Over today's voice" | Voice, "Over today's voice" | Type "voice minutes" to see what is left | `voice/talk-to-taskiem.md` | To do | `api/voice_allowance.go` `api/voice_commands.go` `api:POST /v1/voice/commands` |
| No microphone shows where a PIN is asked | Limit | On a payment's page | On a payment's page | No | `voice/talk-to-taskiem.md` | To do | `web/src/voice.tsx` `mobile/lib/main.dart` |
| Voice notes on Slack are not taken as something said to Taskiem | Limit | No | No | Slack: type it instead | `voice/talk-to-taskiem.md` | To do | `api/voice_chat.go` |

## What you can say

The kinds of things Taskiem does by voice, which are recorded at once and which wait for you.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record a sale by voice | Action | Say it: "sold 3 bags of rice, 90,000" | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Add, change or count stock by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record money in, money out or spending by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record who owes you, and a debt paid, by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record goods that came from a supplier by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Record a school payment by voice | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Prepare an invoice by voice; it waits for Send | Action | Say it, then Send | The microphone, then Send | In a voice note, then Send | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_held.go` |
| Send a customer their balance, give a rider a delivery, move an order on or refund one by voice; each waits for Send | Action | Say it, then Send | The microphone, then Send | In a voice note, then Send | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_commands.go` |
| Remind a family, a class or a school about fees by voice; it waits for Send | Action | Say it, then Send | The microphone, then Send | In a voice note, then Send | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `web/src/pages/Voice.tsx` `phone:voice/voice_school#VoiceRemindersPage` |
| Reminders not sent: school reminders said by voice, waiting for Send | Screen | Voice, Questions | School, Needs you | No | `voice/what-you-can-say.md` | To do | `phone:voice/voice_school#VoiceRemindersPage` |
| Ask a question by voice: today's sales, who owes, stock, orders | Action | Say it; the answer and the page it is on | The microphone; the answer and the page it is on | In a voice note; answered in the chat | `voice/what-you-can-say.md` | To do | `api:POST /v1/voice/commands` `api/voice_v2.go` `phone:voice/voice_command#VoiceCommandPage` |
| Ask Taskiem to open a page by voice | Action | Say it: "open voice settings" | The microphone; or it says the page is not in the phone app yet | Say or type "open voice settings" | `voice/what-you-can-say.md` | To do | `api/chat_office_find.go` `phone:voice/voice_command#VoiceCommandPage` |
| Name an order, a rider or a booking by the person's name instead of its number | Action | Say it, then tap which one | The microphone, then tap which one | In a voice note, then tap which one | `voice/what-you-can-say.md` | To do | `api/voice_named.go` |
| Say "undo that", "no, it was 3" or "same for Indomie" about the last thing said | Action | Say it | The microphone | In a voice note | `voice/what-you-can-say.md` | To do | `api/voice_follow.go` |
| "Undo that" reaches back 10 minutes; for an older one, open it and tap Undo | Limit | Voice, tap it, Undo | Voice, tap it, Undo | The chat says so | `voice/what-you-can-say.md` | To do | `api/voice_follow.go` |
| A big figure is not recorded at once: it waits for your tap | Limit | Voice, Questions | Voice, Questions | Asked in the chat | `voice/what-you-can-say.md` | To do | `api/voice_commands.go` `web:pages/Voice#VoiceSettingsPage` |
| What is said in Yoruba, Hausa or Igbo always waits for your Yes | Limit | Voice, Questions | Voice, Questions | Asked in the chat | `voice/what-you-can-say.md` | To do | `api/voice_tongues.go` |

## Your voice notes and Taskiem's questions

The Voice list, and how to answer what Taskiem was not sure of.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Voice: everything you said to Taskiem, in Questions, Notes and Everything | Screen | Voice, beside Say it in the side bar | Today, Voice; or the microphone's menu, Recordings | Type "open voice" | `voice/questions-and-answers.md` | To do | `route:/voice` `phone:voice/voice_list#VoiceListPage` `api/chat_office_find.go` |
| Show older voice notes | Action | Voice, Show older | Voice, Show older | No | `voice/questions-and-answers.md` | To do | `route:/voice` `phone:voice/voice_list#VoiceListPage` |
| One voice note: play it, what was heard, and what Taskiem did | Screen | Voice, tap one | Voice, tap one | No | `voice/questions-and-answers.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| What became of each: Recorded, Held, Ready to pay, Answered, Waiting for you, Kept as a note, Undone, Sent, Not sent | Message | Voice, on each row | Voice, on each row | In the reply to the voice note | `voice/questions-and-answers.md` | To do | `route:/voice` `phone:voice/voice_list#VoiceListPage` `web/src/lib/voice.ts` |
| Tap an answer to Taskiem's question | Action | The voice note, its answers | Voice, Questions, or the voice note, its answers | Tap a button under the question | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/answer` `route:/voice/:id` `phone:voice/voice_list#VoiceListPage` `phone:voice/voice_command#VoiceCommandPage` |
| Answer by voice | Action | The voice note, Answer by voice | The voice note, Answer by voice | Reply to the question with a voice note | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/answer` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Type the answer | Action | The voice note, Type it | The voice note, Type it | Reply to the question in words | `voice/questions-and-answers.md` | To do | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Change what I heard: put the words right, to be read again | Action | The voice note, Change what I heard | The voice note, Or, Change what I heard | No | `voice/questions-and-answers.md` | To do | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/text` |
| Do it myself: open the page it is done on, with what was read | Action | The voice note, Do it myself | The voice note, Or, Do it myself | No | `voice/questions-and-answers.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| I did it myself: nothing more to do | Action | The voice note, I did it myself | The voice note, Or, I did it myself | No | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/filled` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Just keep it, with nothing recorded | Action | The voice note, Just keep it | Voice, Questions, or the voice note, Just keep it | The Just keep it button | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/keep` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_list#VoiceListPage` |
| Nothing to do, on a payment you no longer want | Action | The voice note, Nothing to do | The voice note, Nothing to do | The Nothing to do button | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/nothing` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Undo what a voice note recorded | Action | The voice note, Undo this sale (or money, debt, payment, stock change, invoice) | The voice note, the same | The Undo button | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/undo` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_news#voiceNewsAction` |
| Say the same thing said twice is fine | Action | The voice note, It was said twice: fine | The voice note, It was said twice: fine | No | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/seen` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| See each of the things said in one recording | Action | The voice note, "things in this voice note" | The voice note, "things in this voice note" | Listed in the reply, one line each | `voice/questions-and-answers.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api/voice_chat.go` |
| See what a voice note recorded | Action | The voice note, See what it recorded | The voice note, tap what I did | No | `voice/questions-and-answers.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Go on in the Taskiem chat with something said | Action | The voice note, Open the chat | The voice note, Open the chat | The question waits in the chat | `voice/questions-and-answers.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api:POST /v1/voice/commands/{id}/answer` |
| See on a sale's money or an invoice that it was said by voice, and play it | Action | The transaction or the invoice, By voice | No | No | `voice/questions-and-answers.md` | To do | `web/src/pages/Voice.tsx` |
| In the evening: "Taskiem has a question when you have a minute" | Message | The bell | No, the phone has no list of these | No | `voice/questions-and-answers.md` | To do | `bell:api/voice_allowance#voiceTellTx` |
| Taskiem has questions for you | Message | The count beside Say it | Today, Needs you | No | `voice/questions-and-answers.md` | To do | `web/src/voice.tsx` `mobile/lib/chat/today_tab.dart` |
| Only who said it, or who manages the business, can answer, change or undo it | Limit | The voice note | The voice note | No | `voice/questions-and-answers.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api/voice_commands.go` |
| At most 1,000 characters in changed or typed words | Limit | On the sheet | On the sheet | In the reply | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/text` `api/whatsapp_voice.go` |
| What was paid, sent, matched or counted since can't be undone by voice: change it where it is kept | Limit | The voice note | The voice note | The chat says why | `voice/questions-and-answers.md` | To do | `api:POST /v1/voice/commands/{id}/undo` `api/voice_undo.go` |

## Messages said by voice, waiting for Send

What would reach a customer waits here until you send it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send a message said by voice | Action | The voice note, Send | Voice, Send or pay, Send; or the voice note, Send | The Send button | `voice/messages-to-send.md` | To do | `api:POST /v1/voice/commands/{id}/send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_list#VoiceListPage` |
| Don't send it: kept, unsent | Action | The voice note, Don't send | The voice note, Don't send | The Don't send button | `voice/messages-to-send.md` | To do | `api:POST /v1/voice/commands/{id}/dont-send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Change it before sending | Action | The voice note, Change first (Change it, on a reminder) | The voice note, Change first (Change it, on a reminder) | No | `voice/messages-to-send.md` | To do | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/text` |
| Send the messages: all that wait, at once, unticking any to leave | Action | Voice, Questions, Send the messages | Voice, Questions, Send the messages | No | `voice/messages-to-send.md` | To do | `web:pages/Voice#SendAllModal` `phone:voice/voice_list#VoiceSendAllSheet` `api:POST /v1/voice/commands/send` |
| Run something you asked for by voice, or don't | Action | The voice note, Run or Don't run | The voice note, Run or Don't run | The Send button | `voice/messages-to-send.md` | To do | `api:POST /v1/voice/commands/{id}/send` `api:POST /v1/voice/commands/{id}/dont-send` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| At most 100 messages sent at once | Limit | Send the messages | Send the messages | No | `voice/messages-to-send.md` | To do | `api:POST /v1/voice/commands/send` `api/voice_held.go` |

## Notes by voice

Saying something to remember, finding it again, and making it into something.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Keep a note by voice | Action | Say it: "note…", or anything that is not a sale or a payment | The microphone, the same | In a voice note | `voice/voice-notes.md` | To do | `api:POST /v1/voice/commands` `api/voice_notes.go` |
| Search your notes | Action | Voice, Notes, Search your notes | Voice, Notes, Search your notes | No, ask "what did Ada say about paying?" | `voice/voice-notes.md` | To do | `route:/voice` `phone:voice/voice_list#VoiceListPage` |
| Notes about one customer, product, supplier or person on the team | Screen | A note, About, tap the name; or an invoice, its customer | A note, About, tap the name | No | `voice/voice-notes.md` | To do | `route:/voice/about` `phone:voice/voice_notes#VoiceAboutPage` |
| Join a note to a customer or a product | Action | A note, Join it to a customer or product | A note, Join it to a customer or product | No | `voice/voice-notes.md` | To do | `web:pages/Voice#JoinModal` `phone:voice/voice_notes#VoiceJoinPage` `api:POST /v1/voice/commands/{id}/links` |
| Take a customer or a product off a note | Action | A note, About, Take off | A note, About, Remove | No | `voice/voice-notes.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `api:POST /v1/voice/commands/{id}/links` |
| Make it into something: a debt, a task or a reminder | Action | A note, Do something with it, Make | A note, Do something with it, Make it into something | No | `voice/voice-notes.md` | To do | `web:pages/Voice#MakeModal` `phone:voice/voice_command#VoiceCommandPage` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/make` |
| Keep it as a note, for something kept with nothing to do | Action | The voice note, Keep it as a note | The voice note, Keep it as a note | No | `voice/voice-notes.md` | To do | `api:POST /v1/voice/commands/{id}/keep` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Change the words of a note | Action | A note, Change the words | A note, Change the words | No | `voice/voice-notes.md` | To do | `web:pages/Voice#WordsModal` `phone:voice/voice_command#VoiceWordsSheet` `api:POST /v1/voice/commands/{id}/text` |
| Delete a note | Action | A note, Delete the note | A note, Delete the note | No | `voice/voice-notes.md` | To do | `api:DELETE /v1/voice/commands/{id}` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| See the notes an answer came from | Action | The answer, From your notes | The answer, From your notes | No | `voice/voice-notes.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| A note comes back on the day it is about | Message | Voice, Today | Today, Needs you | No | `voice/voice-notes.md` | To do | `route:/voice` `mobile/lib/chat/today_tab.dart` |
| On Mondays, how many notes you kept last week | Message | Voice, Today | Today, "notes last week" | No | `voice/voice-notes.md` | To do | `route:/voice` `mobile/lib/chat/today_tab.dart` |
| A note is joined to at most 6 names | Limit | A note, About | A note, About | No | `voice/voice-notes.md` | To do | `api:POST /v1/voice/commands/{id}/links` `api/voice_notes.go` |
| The newest 100 notes about one name are shown | Limit | Notes about… | Notes about… | No | `voice/voice-notes.md` | To do | `route:/voice/about` `phone:voice/voice_notes#VoiceAboutPage` |

## Pay by voice

Saying a payment, checking it, and confirming it with your PIN or passkey.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say a payment, then check it and pay | Action | Say it: "send 5k to Bayo"; it opens by itself, then Pay | The microphone; it opens by itself, then your PIN or fingerprint | In a voice note; the reply has a link to pay it in Taskiem | `voice/pay-by-voice.md` | To do | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` `api/voice_pay.go` `api:POST /v1/voice/commands` |
| Say airtime, data, electricity or TV to buy | Action | Say it, then Pay | The microphone, then your PIN | In a voice note | `voice/pay-by-voice.md` | To do | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` `api/voice_commands.go` |
| Choose which account, when a name has several | Action | Which account?, tap one | Tap one, or Say which one | Tap a button | `voice/pay-by-voice.md` | To do | `web:pages/VoicePay#VoicePay` `phone:voice/voice_pay#_pickAccount` `api:POST /v1/voice/commands/{id}/answer` |
| Say which bank | Action | Tap one of the likeliest, Another bank, or Say the bank | Which bank?, the same | Tap a button, or reply | `voice/pay-by-voice.md` | To do | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Say how much | Action | Tap an amount, Another amount, or Say the amount | The same | Tap a button, or reply | `voice/pay-by-voice.md` | To do | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Put right an account, phone, meter or smartcard number that was heard wrong | Action | Check the number, or Say the number again | Check the number, or Say the number again | Reply with the number | `voice/pay-by-voice.md` | To do | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` `api:POST /v1/voice/commands/{id}/answer` |
| Change this payment before paying | Action | Change, beside "Heard" | Change, beside "Heard" | No | `voice/pay-by-voice.md` | To do | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| Save this account? Keep a new account by a name after paying it | Action | After paying, Save | After paying, Save | No | `voice/pay-by-voice.md` | To do | `web:pages/VoicePayAsk#SaveAccountAsk` `phone:voice/voice_pay_ask#SaveAccountSheet` |
| Prepare it again, when a payment ran out | Action | Prepare it again | Prepare it again | No | `voice/pay-by-voice.md` | To do | `web:pages/VoicePay#VoicePay` `phone:voice/voice_pay#RanOutSheet` |
| Warnings before paying: a first payment, an account that changed, paid already today, a number that looks like another network | Message | On the payment | On the payment | No | `voice/pay-by-voice.md` | To do | `web:pages/VoicePay#VoicePay` `mobile/lib/voice/voice_pay.dart` |
| A payment said by voice waits 1 hour, then runs out; nothing is sent | Limit | This payment ran out | This payment ran out | On its page | `voice/pay-by-voice.md` | To do | `api/voice_pay.go` `web:pages/VoicePay#VoicePay` `phone:voice/voice_pay#RanOutSheet` |
| A payment opens by itself only within 30 seconds of being said, on the same page | Limit | Else it is a line at the foot | Else it is a line over the bar | No | `voice/pay-by-voice.md` | To do | `web/src/voice.tsx` `mobile/lib/voice/voice_queue.dart` |
| Account numbers have 10 digits, phone numbers 11; Taskiem never guesses one | Limit | Check the number | Check the number | Asked in the chat | `voice/pay-by-voice.md` | To do | `web:pages/VoicePayAsk#VoicePayAsk` `phone:voice/voice_pay_ask#PayAskSheet` |

## Riders by voice

What a rider can say about a delivery, and how to put a wrong one right.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say a delivery's step: picked up, on my way, at the door, delivered, customer not home, can't, I'll take it, cash collected | Action | Say it, on a rider business | The microphone, on a rider business | A voice note to Taskiem, or to the business's own WhatsApp | `voice/riders-by-voice.md` | To do | `api:POST /v1/voice/commands` `api/voice_riders.go` `mobile/lib/voice/voice_riders.dart` |
| Say which delivery, when more than one fits | Action | The voice note, its answers | The question, its answers | Tap a button | `voice/riders-by-voice.md` | To do | `api:POST /v1/voice/commands/{id}/answer` `mobile/lib/voice/voice_riders.dart` `api/voice_riders_buttons.go` |
| Take the photo, where the business asks for one on delivery | Action | The voice note, Take the photo | Delivered needs a photo, Take the photo | No, the reply asks for the photo | `voice/riders-by-voice.md` | To do | `phone:voice/voice_riders#askDeliveryPhoto` `route:/voice/:id` `api/voice_riders.go` |
| Wrong one? Tell the business a step was wrong | Action | The voice note, Wrong one? | The voice note, or its line, Wrong one? | Reply WRONG, or tap Wrong one? | `voice/riders-by-voice.md` | To do | `phone:voice/voice_riders#voiceSayWrong` `api:POST /v1/voice/commands/{id}/wrong` `route:/voice/:id` `api/voice_riders.go` |
| The business is told that a step said by voice was wrong | Message | On the delivery's order | On the delivery's order | In the business's chat | `voice/riders-by-voice.md` | To do | `api:POST /v1/voice/commands/{id}/wrong` `api/voice_riders.go` |
| Wrong one? is offered for 24 hours in the app; WRONG on WhatsApp reaches back 30 minutes | Limit | The voice note | The voice note | WRONG | `voice/riders-by-voice.md` | To do | `api/voice_riders.go` |
| A rider's step has no Undo: the customer was told already | Limit | The voice note | The voice note | No Undo button | `voice/riders-by-voice.md` | To do | `api/voice_riders.go` `route:/voice/:id` |

## Recordings: play, save and delete

What is kept of what you say, for how long, and how to delete it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Play a recording | Action | The voice note, its player | The voice note, its player | No | `voice/recordings.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Save or share a recording | Action | The voice note, Save the recording | The voice note, Save or share the recording | No | `voice/recordings.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Delete a recording; its words stay | Action | The voice note, Delete the recording | The voice note, Delete the recording | No | `voice/recordings.md` | To do | `api:DELETE /v1/voice/commands/{id}/recording` `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` |
| Delete the recording of a voice note in your Taskiem chat | Action | The Taskiem chat, the message's menu, Delete the recording | The Taskiem chat, hold the message, Delete the recording | No | `voice/recordings.md` | To do | `phone:chat/voice_note_card#deleteTaskiemRecording` `web/src/pages/TaskiemChat.tsx` |
| "The recording is no longer kept" | Message | The voice note | The voice note | No | `voice/recordings.md` | To do | `route:/voice/:id` `phone:voice/voice_command#VoiceCommandPage` `mobile/lib/chat/voice_note_card.dart` |
| "Heard: …" over Taskiem's answer to a voice note | Message | The Taskiem chat | The Taskiem chat | In the reply | `voice/recordings.md` | To do | `mobile/lib/chat/voice_note_card.dart` `web/src/pages/ChatVoiceNote.tsx` |

## Voice settings

Turning voice on or off for the business, what is recorded at once, and how long recordings are kept.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Voice settings | Screen | Settings, Voice, Open voice; or Voice, Voice settings | You, Voice; or the microphone's menu, Settings | Type "open voice settings" | `voice/voice-settings.md` | To do | `route:/settings/voice` `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api/chat_office_find.go` |
| Use your voice | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Record at once | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Remind me in the evening | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Bring notes back on their day | Setting | Voice settings | Voice settings | No | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| Keep recordings: 30 days, 90 days or a year | Setting | Voice settings, Recordings | Voice settings, Recordings | No | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api:PUT /v1/voice/settings` |
| A big figure waits: learnt, or your own amount | Setting | Voice settings, Set your own amount or Use the learnt figure | Voice settings, A big figure waits, Learnt or Your own amount | No | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `phone:voice/voice_settings#_AmountSheet` `api:PUT /v1/voice/settings` |
| See the voice minutes used this month | Action | Voice settings, This month (for who manages the business) | Voice settings, Voice minutes this month | Type "voice minutes" | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api/chat_office_find.go` |
| This month's voice is used up; what is said is still kept | Message | Voice settings | Voice settings | The chat says so | `voice/voice-settings.md` | To do | `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` `api/voice_allowance.go` |
| The business's voice minutes a month follow its plan | Limit | Voice settings, This month | Voice settings, Voice minutes this month | Type "voice minutes" | `voice/voice-settings.md` | To do | `api/voice_allowance.go` `web:pages/Voice#VoiceSettingsPage` |
| Only who manages the business changes these | Limit | Voice settings | Voice settings | No | `voice/voice-settings.md` | To do | `api:PUT /v1/voice/settings` `web:pages/Voice#VoiceSettingsPage` `phone:voice/voice_settings#VoiceSettingsPage` |
| Names I listen for: the names sent with each recording so they are heard right | Screen | Voice settings, Hearing, Names I listen for | Voice settings, Hearing, Names I listen for | No | `voice/voice-settings.md` | To do | `route:/settings/voice/names` `phone:voice/voice_settings#VoiceNamesPage` |
| Customers', suppliers', students' and families' names are never sent to the speech service | Limit | Names I listen for | Names I listen for | No | `voice/voice-settings.md` | To do | `route:/settings/voice/names` `phone:voice/voice_settings#VoiceNamesPage` |

## The languages Taskiem hears and answers in

Choosing English, Pidgin, Yoruba, Hausa and Igbo for voice and answers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Languages | Screen | Voice settings, Hearing, Languages | Voice settings, Hearing, Languages | No | `voice/voice-languages.md` | To do | `route:/settings/voice/languages` `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Pidgin | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Yoruba (Yorùbá on the phone) | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Hausa | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Igbo | Setting | Languages | Languages, I hear | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| I answer in | Setting | Languages, Answers | Languages | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| "Ready", or "Beta: more waits for you to check", beside each language | Message | Languages | Languages | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| English is always on | Limit | Languages | Languages | No | `voice/voice-languages.md` | To do | `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |

## Type by voice

Speaking into a long box instead of typing.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Type by voice in a long box: comments, notes, descriptions, reasons, messages | Action | The microphone in the box, then Done | The microphone in the box, then Done | No | `voice/type-by-voice.md` | To do | `web:voiceType#VoiceTextarea` `api:POST /v1/voice/type` `mobile/lib/voice/voice_type.dart` |
| Say the marks: "full stop", "comma", "new line" | Action | In the box | In the box | No | `voice/type-by-voice.md` | To do | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |
| Typing by voice, in long boxes (for you, on this browser or phone) | Setting | Voice settings, Typing by voice | Voice settings, Typing by voice, In long boxes | No | `voice/type-by-voice.md` | To do | `web:pages/Voice#TypingByVoice` `phone:voice/voice_settings#_Typing` |
| Why nothing was typed: nothing heard, no network, the voice minutes used up, voice is off | Message | Under the box | Under the box | No | `voice/type-by-voice.md` | To do | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` `api:POST /v1/voice/type` |
| At most 5 minutes at a time, and 8 MB | Limit | In the box | In the box | No | `voice/type-by-voice.md` | To do | `api:POST /v1/voice/type` `mobile/lib/voice/voice_type.dart` `web:voiceType#VoiceTextarea` |
| Only the words are kept, never the recording; its time counts in the month's voice minutes | Limit | Voice settings, Typing by voice | Voice settings, Typing by voice | No | `voice/type-by-voice.md` | To do | `web:pages/Voice#TypingByVoice` `phone:voice/voice_settings#_Typing` `api/voice_type.go` |
| The microphone is only in long boxes (three lines or more, or 200 characters or more) | Limit | Long boxes | Long boxes | No | `voice/type-by-voice.md` | To do | `web:voiceType#VoiceTextarea` `mobile/lib/voice/voice_type.dart` |

## Customers' voice notes

What happens when a customer or a parent sends the business a voice note.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Play a customer's voice note and read its words | Action | Customer chats, the message | Chats, the customer, the message | No | `voice/customers-voice-notes.md` | To do | `web:pages/CustomerVoice#OrderInWords` `web/src/pages/CustomerVoice.tsx` `mobile/lib/voice/voice_customers.dart` |
| Make the order a customer said in a voice note | Action | An order in their words, Make the order | An order in their words, Make the order | No | `voice/customers-voice-notes.md` | To do | `web:pages/CustomerVoice#OrderInWords` `mobile/lib/voice/voice_customers.dart` |
| Pick up from: which shop, when making the order | Setting | An order in their words, Pick up from | No | No | `voice/customers-voice-notes.md` | To do | `web:pages/CustomerVoice#OrderInWords` |
| Change the order before making it | Action | An order in their words, Change it | An order in their words, Change it | No | `voice/customers-voice-notes.md` | To do | `web:pages/CustomerVoice#OrderInWords` `mobile/lib/voice/voice_customers.dart` |
| Record a promise to pay as a payment plan | Action | A promise to pay, in their words, Record the promise | The same, Record the promise | No | `voice/customers-voice-notes.md` | To do | `web/src/pages/CustomerVoice.tsx` `mobile/lib/voice/voice_customers.dart` |
| Delete the recording of a customer's voice note | Action | The customer's chat, the message's menu, Delete the recording | The customer's chat, hold the message, Delete the recording | No | `voice/customers-voice-notes.md` | To do | `api:DELETE /v1/customer-chats/{id}/messages/{message}/voice` |
| As a customer, delete the recording of your own voice note to a business | Action | Your chat with the business, the message's menu | Your chat with the business, hold the message | Reply DELETE to the business on WhatsApp: the latest one goes | `voice/customers-voice-notes.md` | To do | `api:DELETE /v1/me/chats/{id}/messages/{message}/voice` `api/voice_customers.go` |
| To a customer, once: their voice notes are kept so the business can play them back, and for how long | Message | In their chat | In their chat | In their WhatsApp chat | `voice/customers-voice-notes.md` | To do | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api/voice_customers.go` |
| To a customer: what they owe, or where their order or delivery is, answered at once from their own records | Message | In their chat | In their chat | In their WhatsApp chat | `voice/customers-voice-notes.md` | To do | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api/voice_customers.go` |
| Customers' voice notes: the settings | Screen | Voice settings, Customers' voice notes | Voice settings, Customers' voice notes | No | `voice/customers-voice-notes.md` | To do | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` |
| Keep customers' voice notes for: 30 days, 90 days or a year | Setting | Voice settings, Customers' voice notes | Customers' voice notes, Kept to play back | No | `voice/customers-voice-notes.md` | To do | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api:PUT /v1/voice/settings` |
| Answer their own questions at once | Setting | Voice settings, Customers' voice notes | Customers' voice notes, Their own questions | No | `voice/customers-voice-notes.md` | To do | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api:PUT /v1/voice/settings` |
| Customers' voice notes are taken on the business's own WhatsApp number and in the Taskiem app, not on Telegram | Limit | Customer chats | Chats | On the business's own WhatsApp number | `voice/customers-voice-notes.md` | To do | `api/customer_chat.go` `api/voice_customers.go` |
| Over the month's voice minutes, a customer's voice note is kept but not put in words | Limit | Customer chats, under the message | Under the message | No | `voice/customers-voice-notes.md` | To do | `web:pages/Voice#CustomersVoice` `phone:voice/voice_customers#CustomerVoicePage` `api/voice_customers.go` |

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
