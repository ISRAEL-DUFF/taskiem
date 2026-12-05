# Voice: using Taskiem by speaking

**Status: for review (5 December 2026).** Decided with the founder on 5
December 2026: voice is to be one of the main ways people use Taskiem, not
an extra. Nothing here is built beyond what §4 says is there today. The
founder reviews this and adds touches before anything is drawn or built.

Builds on: [decision 0029](../decisions/0029-languages-and-voice-notes.md)
(languages and voice notes, a beta), [architecture §11.6](architecture.md)
(languages and voice), [understanding](understanding.md) (one engine that
reads every message), [the chat's flows](chat-five-more-flows.md)
(customers' voice notes read for orders), [school results](school-results.md),
[the phone app's look](mobile-app-look.md), [the transaction PIN](transaction-pin.md).

## Contents

1. [Summary](#1-summary)
2. [Decisions](#2-decisions)
3. [Words used here](#3-words-used-here)
4. [What is there today](#4-what-is-there-today)
5. [The loop: say it, see it, confirm it](#5-the-loop-say-it-see-it-confirm-it)
6. [Where the microphone is](#6-where-the-microphone-is)
7. [What each person can say](#7-what-each-person-can-say)
8. [Questions, answered on the screen](#8-questions-answered-on-the-screen)
9. [Typing by voice](#9-typing-by-voice)
10. [On WhatsApp](#10-on-whatsapp)
11. [Languages, accents and noise](#11-languages-accents-and-noise)
12. [Safety](#12-safety)
13. [Privacy](#13-privacy)
14. [Cost and limits](#14-cost-and-limits)
15. [Turning it on](#15-turning-it-on)
16. [How the server does it](#16-how-the-server-does-it)
17. [How we know it works](#17-how-we-know-it-works)
18. [Phases](#18-phases)
19. [Open questions](#19-open-questions)

## 1. Summary

Many of the people Taskiem is for would rather talk than type: a trader
with stock in both hands, a rider on a bike, a teacher with forty report
cards, a bursar at a queue of parents. Voice becomes a first way in,
beside typing and tapping, everywhere a person works:

- **A microphone within reach** on the main pages of the app and the web,
  not only inside a chat.
- **Say it, see it, confirm it.** What a person says is put in words,
  read by the [understanding engine](understanding.md), and shown as the
  thing it would do, already filled in: the Pay page, a sale, an order, an
  invoice, a task, a score sheet. Nothing is done until they tap it, and
  money also takes the PIN.
- **Questions answered on the screen.** "How much came in today?", "Who
  still owes in JSS2?", "How many cartons of Indomie remain?"
- **Typing by voice** in any long box: a report card comment, a product's
  description, a note.
- **The same on WhatsApp.** A voice note to Taskiem does what the app's
  microphone does, and its confirmation is a card with buttons.
- **The way Nigerians speak:** English, Pidgin, Yoruba, Hausa and Igbo,
  and words of one in a sentence of another, in a market or on the road.

## 2. Decisions

Settled with the founder on 5 December 2026, one question at a time.

| # | Question | Decision |
| --- | --- | --- |
| D1 | Who is it for first? | **Everyone**, in this order: business owners first, then school staff, then staff and riders, then customers and parents. |
| D2 | Where can people speak to Taskiem? | **In the app (and the web) and on WhatsApp.** Taskiem answers on the screen or in text; it does not speak back (a later choice). |
| D3 | How far does voice go by itself? | **Always confirm.** Voice fills in anything; every action waits for a tap, and money also for the PIN (or the passkey). On WhatsApp, a card with Confirm. Nothing is done on voice alone. |
| D4 | Who puts speech in words? | **The outside service Taskiem already supports** (`engine/voice`: OpenAI's transcription, or a service speaking the same API). Recordings are sent, put in words and not kept. The provider can be changed later; each language's quality is checked with native speakers before it is offered. |

## 3. Words used here

- **Speaking**: a person pressing the microphone and saying something.
- **What was heard** (the transcript): the words the speech service gave
  back.
- **A reading**: what the [understanding engine](understanding.md) made of
  those words: an action (pay, a sale, an order…) with its values, what is
  missing and what is in doubt.
- **The filled page**: the app's own page or sheet for that action, opened
  with the reading's values in it (the Pay page with the account, bank,
  amount and what for).
- **Typing by voice** (dictation): words spoken into one box, with no
  action read from them.

## 4. What is there today

Voice is there as a **beta** ([decision 0029](../decisions/0029-languages-and-voice-notes.md)):

- **Putting speech in words** (`engine/voice`): one small interface in front
  of a speech service; OpenAI's endpoint, or a self-hosted one speaking its
  API (`TASKIEM_TRANSCRIBE_*`). Audio is held in memory only, capped in
  size (1 MB) and length (60 seconds, read from the stream for Ogg; other
  formats are held to the size cap only). The person's language is sent as
  a hint.
- **Off unless switched on twice**: the deployment needs a provider, and the
  business turns voice notes on (Settings › Languages, `voice_notes`).
- **To Taskiem on WhatsApp** (`api/whatsapp_voice.go`): a voice note is
  put in words and read **exactly as if it had been typed**; the reply says
  it is a beta and what was heard. Only new requests are taken by voice: an
  answer, a confirmation or a "yes" must be typed or tapped. Five a person
  each 30 seconds, thirty a business every two seconds.
- **To Taskiem in the app and on the web** (`POST /v1/taskiem-chat/files`):
  a voice note sent in the Taskiem conversation is read the same way.
- **Customers' voice notes** to a business's own WhatsApp number are put in
  words, replacing "Voice note" in the thread, and read for an order
  (`customerVoice`).
- **What was heard is kept sealed** for seven days (`voice_transcripts`),
  never logged; the audio is never kept.
- **Voice notes between people** (chats, linked businesses) are recorded,
  sent and played as WhatsApp's are; they are not put in words.

What is missing is the rest of this spec: voice is a message someone reads,
not yet a way to *do* things from wherever the person is.

## 5. The loop: say it, see it, confirm it

Every use of voice that does something follows one loop.

1. **Say it.** The person presses the microphone and speaks. The app
   shows it is listening: a moving line for the sound, the seconds, and
   Done and Cancel. Done (or a tap of the microphone again) ends it;
   silence for two seconds after speech ends it too. Cancel, or sliding
   away, throws it away; nothing is sent.
2. **Hear it.** The recording goes to the server, is put in words and read.
   While that happens the app says "Listening…" then "Reading…", never a
   blank wait. Aim: under three seconds for ten seconds of speech.
3. **See it.** The app shows **what was heard**, in the person's words,
   with the values Taskiem read marked (an amount, a name, a bank), and
   under it **what Taskiem will do**: one row naming the action ("Pay
   ₦45,000 to Chidi Okeke, GTBank"). Tapping it opens the **filled page**.
   - Words heard wrong are fixed **by hand** (Change the words) and read
     again, at no new cost; or the person speaks again.
   - Something missing is asked on the filled page as any empty field is
     (no bank: the bank picker opens).
   - Something in doubt is shown as such (two banks as close: both listed
     first).
   - Words that ask nothing Taskiem can do: "I didn't catch something to
     do in that", with what was heard, Speak again, and Send to the
     Taskiem chat (where the model may help, as typed messages are).
4. **Confirm it.** On the filled page, the page's own button, as if the
   person had typed it all: Pay asks for the PIN, a sale asks nothing more
   than its button, an invoice is sent with Send. Nothing is done before.

The filled pages are the app's existing ones. Voice adds a way to open
them filled; it does not add a second way to pay, sell or send.

## 6. Where the microphone is

**In the app**, one microphone, the same everywhere:

- **Today, Money, School and Orders**: a round microphone button at the
  bottom right, over the page (the one floating button these pages have).
  What is heard there can be anything Taskiem does; the page only decides
  which reading wins when two are as likely (on School, a school action).
- **The Taskiem chat**: the composer's microphone, as today; a voice note
  there is answered in the thread, with the same filled card (§5 step 3)
  instead of text alone.
- **A page with a list**, beside its search: say what to find ("Ada
  Obi", "unpaid this week") and the list is filtered.
- **Every long text box** (comments, descriptions, notes, a message): a
  microphone in the box, for typing by voice (§9).
- **Holding the microphone** records while held and stops when let go
  (as a voice note in a chat); a tap records until Done. Both are taught
  once, the first time.

**On the web**, the same microphone sits in the head of Today, Money and
School, and in long boxes; the browser asks for the microphone once.

**Not** on sign-in, the PIN, the passkey or any page that asks for a secret.

The look (to be drawn for review, as for school results): calm, as the
rest of the app (`docs/spec/mobile-app-look.md`); the microphone in grey
line icons, green only while listening; "what was heard" as a quiet panel
with the read values in the accent.

## 7. What each person can say

What can be said is what the [understanding engine](understanding.md)
reads (phases 1 to 4 built): every action it reads by its words, with its
Pidgin, Yoruba, Hausa and Igbo words. Voice adds no reader of its own; a new
action for voice is a new action for typing too, and the reverse.

### 7.1 Business owners (first)

Already read today, from typing, and so from speech:

- **Money**: "send 45k to 0123456789 GTB Chidi Okeke for cement"; "pay
  Mama Tunde 20k"; "I paid Dangote 425k by transfer"; "spent 12k on
  diesel"; "cash in 50k".
- **Sales and stock**: "I sell 3 bags of rice and 2 cartons of Indomie, 45k
  cash"; "20 cartons of Peak milk came in"; "2 cartons of Indomie spoilt";
  "change jollof rice price to 2,800"; "hide jollof rice".
- **Customers**: "Ada owes 15k"; "Ada paid 5,000 cash"; "send Mama Tunde
  her balance"; "invoice Kemi 18,500 for hair braiding".
- **Orders and riders**: "give TK-A1B2C3 to Kunle"; "mark TK-A1B2C3
  delivered"; "order 20 bags of rice from Dangote".
- **Bookings and the team**: "move Bola's booking to 6 December 3pm"; "tell
  Tunde to sweep the shop before 8am".
- **Saved things**: "what's mum's number", "remind me when car insurance is
  due".

New for voice, because people say them more than they type them:

- **Several things at once**: "sold two rice and one beans, and Ada paid
  5k" gives two rows under what was heard, each confirmed on its own.
- **Numbers as spoken**: "forty-five thousand", "one point two million",
  "five k", "zero one two three…" read digit by digit; "double five" (55);
  Pidgin "ten thousand naira" and the four languages' numbers (drafts,
  checked by native speakers). The speech service writes many of these as
  digits; the engine reads the rest.

### 7.2 School staff (second)

- **The bursar**: "Ada Obi paid 120 thousand cash for school fees" (a
  payment recorded, for a second person's approval as cash is today); "who
  still owes in JSS2?"; "send a reminder to the Okafors"; "how much came in
  today?". These need the school words the chat does not have yet
  ([schools in the chat](schools-in-the-chat.md), "Words in the Taskiem
  chat"); they are built for typing and voice together.
- **A teacher's scores**, on the class's score sheet for one subject: the
  teacher reads down the register, "Ada Obi sixty-five, Bola Ade seventy-two,
  Chinedu absent…". Each name is matched to the class's students (as
  uploads match them, [school results §5](school-results.md)), each score
  checked against the column's top mark; the sheet is shown filled, names
  in doubt or missing marked, and nothing is saved until **Save**. ABS for
  "absent", "not there", "no show".
- **Comments**: a report card comment by typing by voice (§9), for one
  student or down the class as the comments page goes.
- **The head**: "approve JSS1 results" opens the approval with its checks,
  as the button does; publishing is never by voice alone.

### 7.3 Staff and riders (third)

- **Riders**: "delivered TK-A1B2C3", "picked up", "customer not home",
  "I'm on my way"; the rider's order page opens with that change ready to
  confirm (one tap; no PIN unless money moves).
- **Staff**: "task done", "out of rice", "count: Indomie 38 cartons", a
  sale at the counter, a customer's order taken by phone.

### 7.4 Customers and parents (fourth)

Mostly on WhatsApp (§10), and in the app for those who have it:

- **Customers**: an order by voice note to a business's number (already
  read today); "what do I owe?"; "is my order ready?".
- **Parents**: "how much do I still owe for Ada?"; "has the result come
  out?" (the family page's own answers: never another child's).

## 8. Questions, answered on the screen

A question is shown, never done: "how much came in today?" opens Money's
today with the figure on top and "what was heard" above it; "who owes
in JSS2?" opens the class's owing list. When there is no page for it,
the answer is a short line in the voice panel (the figure, and "See all"
to the nearest page). The engine's question rules hold ("is", "how
many"… ask, never tell; [understanding](understanding.md), phase 3).

What a person may hear about is what their role may read: a teacher asking
"how much came in today?" is told they cannot see the school's money, as
the page would.

## 9. Typing by voice

In a long box the microphone puts the words into the box where the cursor
is, and nothing more: no action is read. The person changes them as typed
words.

- Up to five minutes a time (the service's ceiling, `engine/voice`), longer
  than an action's 60 seconds.
- Punctuation from the service; "full stop", "comma", "new line" spoken
  are made the marks.
- The words go through the same length limits as typed ones (a comment's
  500).
- Where the phone's own speech typing already works well (English on most
  phones), the keyboard's microphone is still there; Taskiem's adds Pidgin
  and the four languages, and the same hearing as the rest of the app.

## 10. On WhatsApp

A voice note to Taskiem's number does what the app's microphone does
(D2), within WhatsApp:

- Taskiem replies with **what was heard** and, when there is something to
  do, a **card with buttons**: Confirm, Change, Cancel (WhatsApp's reply
  buttons, as the chat's other cards). Money goes on to the PIN as typed
  payments do today (the PIN or passkey page, never the PIN in the chat).
- The rule kept from today: voice starts a request; **the answer to a
  question, a "yes" or a confirmation is tapped or typed**, never a voice
  note (a voice note mid-question is told to tap or type).
- The "beta" words stay in the reply until each language is out of beta
  (§11).
- **Customers and parents** on a business's or school's number: their voice
  note is read as their typed message is (an order, a question about what
  they owe); staff see the words in the thread, as today.
- Telegram, where it is on, the same as WhatsApp.

## 11. Languages, accents and noise

- **Hints, not a lock.** The person's language (Settings › Language) is
  sent as a hint; a sentence that mixes English and Pidgin, or Yoruba
  numbers in English, is common and must be read.
- **Each language has a state**, shown in Settings › Languages: *ready*
  (checked), *beta* (works, still checked), *not yet*. A language is
  *ready* when native speakers' recordings (§17) reach the bar; until then
  it is offered as beta, with "beta" in the reply. English and Pidgin are
  expected first; Yoruba, Hausa and Igbo after their checks.
- **Names**: Nigerian names are the hardest part to hear. The business's
  own names (customers, staff, riders, suppliers, products, students) are
  passed to the speech service as a prompt where it takes one, and the
  engine matches what was heard to them, one letter off as it does for
  typing. A name never matched is shown as heard, for the person to fix.
- **Numbers are never guessed.** An account number heard with nine or eleven
  digits is shown as heard and asked, not padded. Amounts are read back
  in figures to be checked on the filled page.
- **Noise**: a market, a road, a generator. The app records in a format
  that holds speech well (AAC, mono); "I couldn't hear that clearly" when
  the service hears almost nothing, rather than reading a few stray words.

## 12. Safety

- **Nothing on voice alone (D3).** Every action stops at its page's
  button. Money stops again at the PIN or the passkey, as typed. The PIN
  is **never** spoken: no microphone on the PIN pad, and a PIN said in a
  recording is not read.
- **Someone else's voice.** Voice gives no more than the person's phone
  already gives: the person signed in, their role and their permissions.
  Recorded speech played back, or another person nearby, reaches no further
  than the signed-in phone's buttons would.
- **Read back what matters.** On the filled page the amount, the account
  and the name are shown large enough to check, the bank's checked name
  under the account as today.
- **Weightier words win** and **not** rules out, as for typing
  ([understanding](understanding.md), phase 3): "don't pay Chidi" pays no
  one.
- **Forwarded voice notes** on WhatsApp are someone else's words: shown,
  never made into an action (as forwarded text).

## 13. Privacy

- **The audio is never kept**: in memory only, sent to the speech service,
  then dropped. Each provider's terms are checked before it is used: it
  must not train on the audio, and where it offers keeping nothing at all
  (zero retention), that is asked for. (OpenAI's API does not train on it
  by default, but may hold it for a short time for abuse checks unless
  zero retention is agreed.)
- **What was heard is kept sealed** for seven days (as today), for the
  person to see and for fixing mistakes, then deleted. It is personal data
  (sealed, as `voice_transcripts`), and must be in what a person's data
  export gives and what erasure removes (to be checked in V1).
- **The first time** a person uses the microphone, one line says their
  recording is sent to a speech service to be put in words and is not kept,
  with a link to more. The phone's own permission is asked then, not at
  sign-in.
- **What leaves the server** is the recording and the language hint; never
  the person's name, phone or business. The business's own names sent as a
  prompt (§11) are names only, and only where the person turns that on
  (§19).

## 14. Cost and limits

Speech services charge by the minute. Voice is to be used often, so the
costs are kept in sight:

- **An action**: up to 60 seconds (today's cap); most are under ten.
  **Typing by voice**: up to five minutes.
- **Per person**: today's five every 30 seconds, and a daily cap (proposed
  100 actions or 60 minutes); **per business**: a monthly budget within the
  plan, as the AI's (`reserveAI`), counted in minutes.
- **Plans**: voice on every plan for actions (the founder's "major means"
  needs it everywhere); typing by voice and the daily cap per plan (§19).
- Each recording is counted (`voice_usage`: seconds, provider, business,
  kind) and shown to the business owner in Settings, as AI use is.
- When the budget is spent, the microphone says so and offers typing; it
  is never a silent failure.

## 15. Turning it on

Today voice notes are off until a business turns them on (§4). For voice to
be a main way in:

- **On by default** wherever the deployment has a provider: for every
  business, and for people's own accounts. A business can turn it off
  (Settings › Languages › Voice).
- The microphone shows only where it is on; where it is off, it is not
  there at all (never a microphone that says "off" when pressed).

## 16. How the server does it

One new endpoint, for the app and the web:

- **`POST /v1/voice/read`**: a recording (multipart, as `taskiem-chat/files`),
  where it was said (`today`, `money`, `school`, `orders`, `chat`, a page's
  search, or `dictate` with the box's kind) and the person's language.
  Answers:
  - `heard`: the words, with spans for the values read;
  - `actions`: zero or more readings, each with its action, values,
    `missing`, `unsure`, and **where to open it** (a route the app knows:
    the Pay page, a sale, an order, the score sheet) with its values;
  - `answer`: for a question, the figure or line and the page to open;
  - or `dictated` text, for typing by voice.
- **Read with the same engine** as the Taskiem chat (`api/chat_engine.go`),
  with the business's `Known` names, so speech and typing never differ.
  The model is asked only where it is asked for typed words, and its values
  checked the same way.
- **Nothing is done** by this endpoint: it only reads. Doing is the filled
  page's own endpoint, with its own checks and the PIN.
- **Checks before sending audio** (`voice.Check`), extended: the length of
  an MP4/M4A recording (the app's own format) read from its header, as Ogg's
  is, so the 60-second cap holds for the app's recordings too.
- **The speech service** behind `voice.Provider` as today; a second provider
  can be added and chosen per language (§19), with the business's names as
  a prompt where the service takes one.
- **Changed words** (Change the words, §5) are read again by
  `POST /v1/voice/read` with `text` in place of a recording: no new
  transcription.
- In `api/openapi/openapi.yaml`, with server tests for each kind of answer,
  as every endpoint.

## 17. How we know it works

- **A corpus of recordings** (`evals/voice/`), as `evals/understanding`'s
  messages: owners, teachers, riders and customers saying the things in §7,
  in English, Pidgin, Yoruba, Hausa and Igbo, in quiet and in noise, each
  with what should be heard and done. Recorded with consent by native
  speakers; kept only for testing.
- **Scores**, per language and per action: words heard right; the action
  right; every value right (amount, account, name, bank). A language is
  *ready* (§11) when actions are right in at least 95% and money values in
  99% of its corpus (the founder to set the bar, §19).
- **In use**: how often what was heard is changed by hand, how often a
  reading is cancelled, how long from speaking to the filled page; seen by
  language, never with the words.

## 18. Phases

Each phase is drawn for the founder's review first, as school results was.

| Phase | What | Who |
| --- | --- | --- |
| **V1** | The loop on the phone and the web: the microphone on Today, Money and Orders; `POST /v1/voice/read`; what was heard and the filled page, for every action the engine reads today; Change the words; the first-time note; on by default; the MP4 length check; usage counted. | Owners |
| **V2** | Questions answered on the screen (§8); several actions in one recording; numbers as spoken; the business's names as a prompt. | Owners |
| **V3** | WhatsApp's voice notes end in a card with Confirm (§10), as the app's; the Taskiem chat's microphone shows the same card. | Owners |
| **V4** | Schools: the school words (bursar), scores read down the register, the head's approve, the microphone on School. | School staff |
| **V5** | Typing by voice in every long box (§9): report card comments first. | Everyone |
| **V6** | Riders' and staff's words (§7.3), the microphone on a rider's order. | Staff and riders |
| **V7** | Customers and parents by voice (§7.4): the customer door and family page answers. | Customers and parents |
| **V8** | Each language out of beta once its corpus passes (§17). | Everyone |

## 19. Open questions

For the founder's review.

1. **On by default** (§15) for every business wherever there is a provider,
   or still turned on by each business?
2. **The daily cap and the plans** (§14): voice on every plan for actions;
   typing by voice on every plan too, or on paid plans?
3. **The bar for "ready"** (§17): 95% of actions right and 99% of money
   values, per language?
4. **The business's names sent as a prompt** to the speech service (§11):
   they help it hear Nigerian names, but they are the business's customers'
   names leaving the server. On by default, off by default, or never?
5. **A second speech provider** for Yoruba, Hausa and Igbo, if the first is
   weak in them (to be measured in V1): may we add one chosen per language?
6. **Taskiem speaking back** (D2 says not now): read answers aloud in the app
   later, or not at all?
7. **The floating microphone** on Today, Money, School and Orders (§6), or one
   microphone in the bottom bar's middle, reachable from every tab?
