# Voice: using Taskiem by speaking

**Status: decided and drawn (5 December 2026); V1 built on the server, the phone and the web (§22.1). The founder's direction, *the listening buddy* (§25), is drawn for review (§26) and wins where it differs.**
Decided with the founder on 5 December 2026: voice is to be one of the main
ways people use Taskiem, not an extra. Every question is answered (§2, D1 to
D24). Each phase is drawn for the founder's review before it is built.

Builds on: [decision 0029](../decisions/0029-languages-and-voice-notes.md)
(languages and voice notes, a beta), [architecture §11.6](architecture.md)
(languages and voice), [understanding](understanding.md) (one engine that
reads every message), [the chat's flows](chat-five-more-flows.md)
(customers' voice notes read for orders), [offline](offline.md),
[school results](school-results.md), [the phone app's look](mobile-app-look.md),
[the transaction PIN](transaction-pin.md).

## Contents

1. [Summary](#1-summary)
2. [Decisions](#2-decisions)
3. [Words used here](#3-words-used-here)
4. [What is there today](#4-what-is-there-today)
5. [Speak, and keep going](#5-speak-and-keep-going)
6. [What happens to each recording](#6-what-happens-to-each-recording)
7. [The voice list](#7-the-voice-list)
8. [Where the microphone is](#8-where-the-microphone-is)
9. [What each person can say](#9-what-each-person-can-say)
10. [Questions, answered on the screen](#10-questions-answered-on-the-screen)
11. [Typing by voice](#11-typing-by-voice)
12. [On WhatsApp](#12-on-whatsapp)
13. [No network](#13-no-network)
14. [Recordings kept and played back](#14-recordings-kept-and-played-back)
15. [Languages, accents and noise](#15-languages-accents-and-noise)
16. [Safety](#16-safety)
17. [Privacy](#17-privacy)
18. [Cost and limits](#18-cost-and-limits)
19. [Turning it on](#19-turning-it-on)
20. [How the server does it](#20-how-the-server-does-it)
21. [How we know it works](#21-how-we-know-it-works)
22. [Phases](#22-phases)
23. [The V1 drawings](#23-the-v1-drawings)
24. [Answered questions](#24-answered-questions)
25. [The listening buddy](#25-the-listening-buddy)
26. [The listening buddy's drawings](#26-the-listening-buddys-drawings)
27. [V2: several things, questions, numbers and names](#27-v2-several-things-questions-numbers-and-names)

## 1. Summary

Many of the people Taskiem is for would rather talk than type: a trader
with stock in both hands, a rider on a bike, a teacher with forty report
cards, a bursar at a queue of parents. Voice becomes a first way in,
beside typing and tapping, everywhere a person works.

The founder's picture of it: **a busy trader in the rush hour**, saying
"sold two rice 5k", "Ada took one carton on credit", "sold three Indomie",
one after another, never stopping to confirm anything. Taskiem keeps up. It is **a listening buddy** (§25, which wins over
the rest): it listens, keeps the record, acts where it can, and waits
patiently to be told what it did not understand; what is said only to be
kept is **a note**, never a failure.

- **Speak, and keep going.** Each recording is saved the moment it ends,
  and the next can start at once. Taskiem reads them in the background,
  in the order they were said.
- **Recorded at once.** Sales, stock, customers' debts and payments, and
  orders and riders are recorded straight away, marked *by voice*, with
  the recording on the record. They can be checked, changed or undone
  later.
- **Nothing lost.** What Taskiem cannot understand waits in **Not sorted
  yet**, with its recording, for the person to sort when the rush is over.
  With no network, recordings wait on the phone and are sent when it is
  back.
- **Money out still asks.** Paying someone is never done by voice alone:
  it waits, filled in, for a tap and the PIN. Anything that would message
  a customer or a rider waits for a check too, so a word heard wrong never
  reaches them.
- **Recordings kept to play back.** Every voice command keeps its
  recording and its words, so the person can later hear what they said.
  The recording is deleted after the business's keeping time (90 days
  unless the owner chooses otherwise); the words stay with the record.
- **Questions answered on the screen**, **typing by voice** in long boxes,
  and **the same on WhatsApp**.
- **The way Nigerians speak:** English, Pidgin, Yoruba, Hausa and Igbo,
  and words of one in a sentence of another, in a market or on the road.

## 2. Decisions

Settled with the founder on 5 December 2026, one question at a time.

| # | Question | Decision |
| --- | --- | --- |
| D1 | Who is it for first? | **Everyone**, in this order: business owners first, then school staff, then staff and riders, then customers and parents. |
| D2 | Where can people speak to Taskiem? | **In the app (and the web) and on WhatsApp.** Taskiem answers on the screen or in text; it does not speak back (a later choice). |
| D3 | How far does voice go by itself? | **Records at once; money out always asks.** Sales, stock in and corrections, customers' debts and payments, cash in and money spent, and orders and riders are **recorded at once** with no tap (D5). **Paying someone**, and any other money leaving the business, always waits for a tap and the PIN (or the passkey). *(Replaces the first answer, "always confirm", the same day, once the founder added D5 and D6.)* |
| D4 | Who puts speech in words? | **The outside service Taskiem already supports** (`engine/voice`: OpenAI's transcription, or a service speaking the same API). The provider can be changed later; each language's quality is checked with native speakers before it is offered. |
| D5 | Can a person record many commands without waiting? | **Yes.** A person may record one command after another, whether or not the last was read or acted on. Each is saved as soon as it ends, read in the background in the order said, and recorded at once where D3 allows. Nothing is lost, understood or not. |
| D6 | What of a recording Taskiem cannot understand? | **It waits in a list to sort** (Not sorted yet), with its recording and whatever words were heard. The person listens later and fixes the words, or fills the record by hand. Nothing is recorded from it until then. *(§25 changes this: Taskiem asks one question, or keeps it as a note.)* |
| D7 | And with no network? | **Kept on the phone and sent later**, by itself, when the network is back ("Waiting to send"). Closing the app loses nothing. |
| D8 | Which recordings are kept? | **Every voice command**: its recording and its words, whether it recorded something, waits unsorted, or did nothing. |
| D9 | For how long? | **A set time** (D20: 90 days by default): then the recording is deleted; its words stay with the record as long as the record. |
| D10 | Who can play a recording back? | **Whoever can see the record** it made. |
| D11 | Who else records at once? | **Staff in the app** who may record those things (each record says who said it), and **voice notes to Taskiem on WhatsApp** (the reply says what was recorded, with Undo). |
| D12 | What of records that message someone? | **Recorded at once, the message held.** A record that would tell a customer or a rider (a debt or a balance sent to a customer, an invoice, an order given to a rider, a reminder) is kept, but nothing is sent until someone checks it in the voice list. A rider's own update ("delivered") goes through at once. |
| D13 | On by default? | **Yes**, for every business and personal account wherever the deployment has a speech service. A business can turn voice off, or turn off recording at once alone (§19). |
| D14 | Plans and limits? | **Everything on every plan**: voice commands and typing by voice. Each person up to **300 commands or 60 minutes a day**; the business's monthly minutes follow its plan. Over a limit, recordings are still kept, to sort by hand (§18). |
| D15 | When is a language ready? | When, on native speakers' recordings, **fewer than 1 in 200** records made at once have any wrong value and **fewer than 1 in 1,000** a wrong amount (§21). |
| D16 | Names sent to the speech service? | **Products, and staff's and riders' first names only**; never customers' names, which are matched on Taskiem's own servers after the words come back (§15). |
| D17 | A second speech service? | **Yes, per language**: if the first is weak in Yoruba, Hausa or Igbo, a second may be added and the better one used for each language, once checked for privacy (§20). |
| D18 | Taskiem speaking back? | **Later, as a choice**: not in the first phases; later a setting, *Read answers aloud*, off by default. |
| D19 | Where is the microphone? | **In the middle of the bottom bar**, on every tab, always in the same place (§8). |
| D20 | How long are recordings kept? | **90 days by default; the owner can choose 30 days, 90 days or a year** (§14). |
| D21 | What is a big figure? | **Ten times the business's usual** sale, debt or payment, learnt from its own records; **the owner can set a fixed amount instead** (§6). |
| D22 | Languages in beta? | **Stricter**: recorded at once only when the reading is sure and the speech service is sure of the words; otherwise To sort (§15). |
| D23 | Price changes, bookings, tasks, orders to suppliers? | **Wait for a tap**, filled in, in To sort (§9.1). |
| D24 | Customers' voice notes to a business's number? | **Kept to play back**, in the customer's thread with their words, for the business's keeping time; the business's notice to customers says so (§12). |

## 3. Words used here

- **A voice command**: one recording made to Taskiem, from the microphone
  or as a voice note to Taskiem on WhatsApp, from the press to Done.
- **What was heard** (the transcript): the words the speech service gave
  back.
- **A reading**: what the [understanding engine](understanding.md) made of
  those words: an action (a sale, a payment, an order…) with its values,
  what is missing and what is in doubt.
- **Recorded by voice**: a record (a sale, a debt…) made from a reading
  with no tap, marked so, with its voice command on it.
- **Held**: recorded, but the message it would send to a customer or a
  rider not sent yet (D12).
- **Not sorted yet**: a voice command Taskiem could not make into a sure
  reading (D6).
- **The voice list**: every voice command a person made, newest first,
  with what became of it (§7).
- **Typing by voice** (dictation): words spoken into one box, with no
  action read from them.

## 4. What is there today

Voice is there as a **beta** ([decision 0029](../decisions/0029-languages-and-voice-notes.md)):

- **Putting speech in words** (`engine/voice`): one small interface in front
  of a speech service; OpenAI's endpoint, or a self-hosted one speaking its
  API (`TASKIEM_TRANSCRIBE_*`). Audio is capped in size (1 MB) and length
  (60 seconds, measured by the server from the stream for Ogg, M4A and
  WebM; one it cannot measure is refused). The language the person uses
  in their Taskiem chat is sent to the speech service as a hint (the
  server looks it up; the phone and the web send none).
- **One switch**: the deployment needs a provider, and the business has
  voice on (Settings › Voice, on unless turned off). The separate *Voice
  notes on WhatsApp* setting (`voice_notes`) is gone (the founder, 23
  December 2026): voice notes in the Taskiem chat, on You, WhatsApp and
  Telegram, and customers' and riders' voice notes, follow Settings › Voice.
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
- **The audio is never kept**; what was heard is kept sealed for seven days
  (`voice_transcripts`), never logged. **D8 and D9 change this** (§14).
- **One at a time**: a voice note is read and answered before the next, and
  everything that changes something asks Yes first. **D3 and D5 change
  this** (§5, §6).
- **Voice notes between people** (chats, linked businesses) are recorded,
  sent and played as WhatsApp's are; they are not put in words.

## 5. Speak, and keep going

1. **Speak.** The person presses the microphone and speaks. The app shows
   it is listening: a moving line for the sound, the seconds, Done and
   Cancel. Done, a tap of the microphone again, or two seconds of silence
   after speech ends it. Cancel, or sliding away, throws it away: nothing
   is kept or sent.
2. **Saved at once.** The moment it ends, the recording is saved on the
   phone with the time it was said and a number of its own, and sent. A
   small line under the microphone counts what is on its way: "3 being
   read". **The microphone is free again at once**: the person can speak
   the next command straight away, as many as they like.
3. **Read in the background**, in the order said: put in words, read by
   the engine, and dealt with as §6 says.
4. **Told, without being stopped.** Each result appears for a moment as a
   quiet line over the page, without taking it over ("Sale recorded: 2 ×
   rice, ₦5,000 · Undo"), and stays in the voice list (§7). The person is
   never made to look, tap or wait.
5. **Sorted when there is time.** What waits (not sorted yet, held
   messages, payments to make) is counted on Today ("4 to sort") and in the
   voice list.

**The time of a record is the time it was said**, not the time it was read
or sent: a sale said at 12:41 in a market with no network, sent at 13:30,
is a 12:41 sale.

## 6. What happens to each recording

Each voice command ends in one of these, shown in the voice list:

| What Taskiem made of it | What happens | The person sees |
| --- | --- | --- |
| **A record, sure** (every value read, nothing in doubt): a sale, stock in, a count corrected, a customer's debt, a payment received, cash in, money spent, an order marked ready or delivered | **Recorded at once**, *by voice*, with the command on it (D3) | "Sale recorded: 2 × rice, ₦5,000 · Undo" |
| **A record that would message someone**: a debt or balance sent to a customer, an invoice, an order given to a rider, a reminder | **Recorded, the message held** (D12) | "Invoice for Kemi made, not sent yet · Check" |
| **Money out**: pay an account, pay a supplier by transfer, pay riders | **Waits, filled in**, for a tap and the PIN | "Ready to pay ₦45,000 to Chidi Okeke · Pay" |
| **A question** | Answered (§10) | the answer, and where to see more |
| **Not sure**: a value missing or in doubt, two actions as likely, words that ask nothing, nothing heard | **Not sorted yet** (D6); nothing recorded | "Not sorted yet: 'sold … rice' (no amount) · Sort" |
| **Several things** in one recording ("sold two rice and Ada paid 5k") | Each dealt with as above, on its own | one line each |

What is **sure** is the engine's own test for typed messages
([understanding](understanding.md), phase 3): every needed value read and
none in doubt, no "not", no question, not forwarded. Voice adds two more
before recording at once:

- **A name heard must be one the business has** (a customer, a product, a
  rider), matched as the engine matches typed names. A name it does not
  have is not sure: a sale on credit to a customer not in the book waits
  to be sorted rather than adding a customer from a mishearing.
- **A big figure is not sure** (D21). An amount over ten times the
  business's usual (its median sale, debt or payment of that kind over the
  last 90 days; for a new business, ₦100,000 until it has 30 records), or
  over a fixed amount the owner sets instead (Settings › Voice), waits to
  be sorted, so "fifteen thousand" heard as "fifty thousand" is caught where
  it matters most.

**Undo** is the record's own undo (a sale voided puts its stock back, a
debt removed, an order's status put back), and is there from the moment's
line, the voice list and the record itself. A record once checked, paid
against or sent on is changed as any record is, not undone.

**The same thing said twice** is recorded twice: in a rush a trader sells
three Indomie twice. Two records the same within a minute (whatever
number each was given, as a sale is) are marked
"said twice?" in the voice list for a look, never left out.

## 7. The voice list

One page for every voice command, reached from Today ("4 to sort"), from
the microphone's line, and from the record a command made. Newest first,
grouped by day; each row has its words (the read values in the accent),
its time, who said it (for the owner and managers, who see everyone's),
what became of it, and **Play**.

Its tabs:

- **To sort**: not sorted yet, held messages, payments ready, "said
  twice?". This is the work after the rush. Each opens what it needs:
  - **Not sorted yet**: Play, what was heard, **Change the words** (read
    again at no new cost), or **Fill it in** (the action's own page, with
    what was read), or **Nothing to do** (kept in All, done).
  - **Held**: the record and the message it will send; **Send**, or
    **Change** first, or **Don't send** (the record stays, nothing sent).
    **Send all checked** for a day's held messages at once.
  - **Ready to pay**: the Pay page filled; the PIN.
- **All**: everything, with what became of it ("Recorded", "Undone",
  "Answered", "Did nothing").
- **Waiting to send**: what is still on the phone (§13).

At the end of a trading day (the business's closing time, or 8pm) a
quiet notification says what is still to sort, if anything.

Who sees which commands: each person their own; those who may check the
business's records (the owner, managers) everyone's, and they can sort,
send or undo a staff member's commands. Held messages and payments are
sorted by someone allowed to send or pay them.

## 8. Where the microphone is

**In the app**, one microphone, the same everywhere:

- **The middle of the bottom bar** (D19): a round microphone between the
  tabs (Chats, Today | 🎙 | Money, School or Orders, You), on every tab,
  always in the same place, one thumb away. What is heard can be anything
  Taskiem does; the tab it was pressed on only decides which reading wins
  when two are as likely (on School, a school action). On a page pushed
  above the tabs (a customer, an order) the bar is not there; the voice
  list and the chat are a tap back.
- **The Taskiem chat**: the composer's microphone; a voice note there is a
  voice command, answered in the thread as well as in the voice list.
- **A page with a list**, beside its search: say what to find ("Ada
  Obi", "unpaid this week") and the list is filtered.
- **Every long text box** (comments, descriptions, notes, a message): a
  microphone in the box, for typing by voice (§11).
- **The bar's microphone records only while held** (founder, 8 December
  2026): let go, it is sent; slid left, it is thrown away; a pause while
  held does not end it. A tap records nothing (a pocket or a passing thumb
  never starts one): it opens the microphone's menu (9 December 2026,
  `docs/spec/mobile-app-look.md`, "The mic's menu"), five round buttons in
  an arc over the dimmed page, "Hold the mic to talk" above them: **Talk**
  (the sheet that records until Done), **To sort** (with its count),
  **Notes**, **Recordings** (the voice list) and **Settings**. Held, menu
  or not, the page dims and the microphone stays lit over it: it
  grows with the website's spring and a lime ring comes round inside its
  edge (the channel switch on the website's first page, `.ch`); recording,
  the ring fills with the minute and a soft halo breathes with the voice;
  a small card above it says what it hears, the clock, "Slide left to
  cancel" and "Let go to send". A screen reader's tap opens the menu too,
  and its Talk the sheet that records until Done, as holding is hard
  there. The first-time note says
  to hold. Long boxes (§11) and answers to a question keep their own tap.
- **What was said is always a tap away**: the microphone's menu, Today's
  **Voice** row (while voice is on), "Waiting to send" or "being read" over the bar (which also
  tries to send at once), and Settings › Voice › **Your recordings** open
  the voice list. A recording the server did not take says why there, in
  the server's words; one sent is counted as "being read" for 10 minutes
  at most (the server sorts one it could not finish within 3).

**On the web**, the microphone sits in the side bar's foot, on every page,
and in long boxes; the browser asks for the microphone once.

**Not** on sign-in, the PIN, the passkey or any page that asks for a secret.

The look (to be drawn for review, as for school results): calm, as the
rest of the app (`docs/spec/mobile-app-look.md`); the microphone in grey
line icons, green only while listening; the moment's lines quiet, over the
page's foot.

## 9. What each person can say

What can be said is what the [understanding engine](understanding.md)
reads (phases 1 to 4 built): every action it reads by its words, with its
Pidgin, Yoruba, Hausa and Igbo words. Voice adds no reader of its own; a new
action for voice is a new action for typing too, and the reverse.

### 9.1 Business owners (first)

Recorded at once when sure (§6):

- **Sales**: "I sell 3 bags of rice and 2 cartons of Indomie, 45k cash";
  "sold one carton to Mama Tunde on credit".
- **Stock**: "20 cartons of Peak milk came in"; "2 cartons of Indomie
  spoilt".
- **Customers and cash**: "Ada owes 15k"; "Ada paid 5,000 cash"; "spent 12k
  on diesel"; "cash in 50k"; "I paid Dangote 425k cash" (a payment made in
  cash, recorded against their bill).
- **Orders**: "mark TK-A1B2C3 ready", "TK-A1B2C3 delivered".

Recorded, message held (D12): "send Mama Tunde her balance"; "invoice Kemi
18,500 for hair braiding"; "give TK-A1B2C3 to Kunle"; "remind Ngozi of what
she owes".

Ready to pay (PIN): "send 45k to 0123456789 GTB Chidi Okeke for cement";
"pay Mama Tunde 20k"; "I paid Dangote 425k by transfer" when it is to be
paid from the business's account.

Other things **wait for a tap** (D23), filled in, in To sort: they change
the shop's settings or touch customers, staff or suppliers, and are rare in
a rush: "change jollof rice price to 2,800"; "hide jollof rice"; "move
Bola's booking to 6 December 3pm"; "tell Tunde to sweep the shop before
8am"; "order 20 bags of rice from Dangote".

New for voice, because people say them more than they type them:

- **Several things at once**: "sold two rice and one beans, and Ada paid
  5k".
- **Numbers as spoken**: "forty-five thousand", "one point two million",
  "five k", "zero one two three…" read digit by digit; "double five" (55);
  the four languages' numbers (drafts, checked by native speakers). The
  speech service writes many of these as digits; the engine reads the rest.

### 9.2 School staff (second)

- **The bursar**: "Ada Obi paid 120 thousand cash for school fees" (recorded
  at once, and for a second person's approval as cash is today); "who still
  owes in JSS2?"; "send a reminder to the Okafors" (held). These need the
  school words the chat does not have yet ([schools in the
  chat](schools-in-the-chat.md), "Words in the Taskiem chat"); they are
  built for typing and voice together.
- **A teacher's scores**, on the class's score sheet for one subject: the
  teacher reads down the register, "Ada Obi sixty-five, Bola Ade seventy-two,
  Chinedu absent…". Each name is matched to the class's students (as
  uploads match them, [school results §5](school-results.md)), each score
  checked against the column's top mark; the sheet fills as they speak,
  names in doubt or missing marked, and is saved as a draft at once (never
  lost), submitted only with **Submit**, as typed scores are. ABS for
  "absent", "not there", "no show".
- **Comments**: a report card comment by typing by voice (§11), for one
  student or down the class as the comments page goes.
- **The head**: "approve JSS1 results" opens the approval with its checks,
  as the button does; approving and publishing are never by voice alone.

### 9.3 Staff and riders (third)

- **Staff** who may record sales, stock or payments do so by voice as the
  owner does (D11); each record says who said it.
- **Riders**: "delivered TK-A1B2C3", "picked up", "customer not home",
  "I'm on my way": recorded at once (D12), the customer told as when the
  rider taps it.

### 9.4 Customers and parents (fourth)

Mostly on WhatsApp (§12), and in the app for those who have it:

- **Customers**: an order by voice note to a business's number (already
  read today, for staff to confirm as now); "what do I owe?"; "is my order
  ready?".
- **Parents**: "how much do I still owe for Ada?"; "has the result come
  out?" (the family page's own answers: never another child's).

A customer's or parent's voice note records nothing at once: what they say
goes to the business, which acts on it as it does on their typed messages.
Their recording is kept to play back (D24, §12).

## 10. Questions, answered on the screen

A question is shown, never done: "how much came in today?" gives the
figure in the moment's line, with **See** to Money's today; "who owes in
JSS2?" to the class's owing list. If the person has moved on, the answer
waits in the voice list. The engine's question rules hold ("is", "how
many"… ask, never tell; [understanding](understanding.md), phase 3).

What a person may hear about is what their role may read: a teacher asking
"how much came in today?" is told they cannot see the school's money, as
the page would.

## 11. Typing by voice

In a long box the microphone puts the words into the box where the cursor
is, and nothing more: no action is read, and it is not a voice command
(nothing is kept beyond the words typed).

- Up to five minutes a time (the service's ceiling, `engine/voice`), longer
  than a command's 60 seconds.
- Punctuation from the service; "full stop", "comma", "new line" spoken
  are made the marks.
- The words go through the same length limits as typed ones (a comment's
  500).
- Where the phone's own speech typing works well (English on most phones),
  the keyboard's microphone is still there; Taskiem's adds Pidgin and the
  four languages, and the same hearing as the rest of the app.

## 12. On WhatsApp

A voice note to Taskiem's number is a voice command, as from the app's
microphone (D2, D11):

- **Many in a row** are taken, each read in the order sent (D5); today's
  "one at a time" and "only new requests by voice" give way for these. A
  voice note in the middle of a question Taskiem asked is a new command,
  not the answer: the question stays open, to be answered by typing or a
  tap. *(§25.3 changes this: a reply to the question answers it.)*
- **Recorded at once** where §6 says, the reply short: "Recorded: sale, 2 ×
  rice, ₦5,000" with an **Undo** button. Several in a row are answered in
  one reply when they come close together ("Recorded 3: …").
- **Held, ready to pay and not sorted** are said in the reply with a link
  to the voice list in the app or on the web ("Not sorted yet: open
  Taskiem to sort"); a payment goes on to the PIN or passkey page as
  typed payments do, never the PIN in the chat.
- **Kept** as the app's are (D8): the voice note is fetched from WhatsApp
  and stored with its words (§14).
- The "beta" words stay in the reply until each language is out of beta
  (§15).
- **Customers and parents** on a business's or school's number: their voice
  note is read as their typed message is; staff see the words in the
  thread, as today, **and can play it** (D24): it is kept in the thread for
  the business's keeping time, as the business's own commands are, and the
  business's notice to its customers says voice notes are kept. Nothing is
  recorded at once (§9.4).
- Telegram, where it is on, the same as WhatsApp.

## 13. No network

Rush hour in a market is often where the network is worst (D7):

- Every recording is **saved on the phone first**, in the app's own
  storage, with the time it was said, the person, the business and a
  number of its own. Only then is it sent.
- With no network it waits, and the line under the microphone says
  "Waiting to send (3)". The person keeps recording.
- **Sent by itself** when the network is back, oldest first, even if the
  app was closed (the phone's background work), and on opening the app.
  Sending the same recording twice is harmless: the server knows it by its
  number and keeps one.
- It leaves the phone only when the server says it is safely stored. A
  phone that is lost or reset before then loses what was waiting; the
  voice list shows "Waiting to send" so the person knows.
- Up to 200 recordings (about an hour's speech) wait on a phone; beyond
  that the microphone says to connect first, never throwing one away.
- Signing out with recordings waiting asks first ("3 recordings have not
  been sent").
- Recorded at once still means **at once when it arrives**: a sale said
  offline is recorded when it reaches the server, at the time it was said.
  Today's figures on the phone show "+3 waiting to send" until then.

## 14. Recordings kept and played back

- **Every voice command is kept** (D8): the recording and its words,
  whether it recorded something, waits unsorted, or did nothing.
  A recording cancelled before Done was never a command: nothing is kept.
- **On the record**: a sale, a debt, a payment recorded by voice shows
  *by voice* and a small player; so does the voice list's row. Wherever
  the record is shown (the sale, the customer's statement, the day's
  sales), **Play** is there.
- **Who can play it** (D10): whoever can see the record. A command that
  made no record (unsorted, a question, nothing to do): its speaker, and
  those who may check the business's records.
- **For how long** (D9, D20): the recording is deleted after the business's
  keeping time, **90 days unless the owner chooses 30 days or a year**
  (Settings › Voice); **its words stay** with the record as
  long as the record. Something not sorted yet is not deleted unsorted
  without warning: seven days before, it is in the day's notice ("2 not
  sorted will lose their recordings on 12 March"). *(§25.5 replaces
  this: what waits keeps its recording until it is answered.)*
- **Deleting**: the speaker or the owner can delete a recording at any time
  (the record and its words stay). Undoing a record keeps its recording
  (it is why the record was undone).
- **Saving or sharing**: whoever can play a recording can save it, from its
  own page: the phone's share sheet, or a file in the browser
  (`voice-2026-12-26-1405.m4a`: when it was said; webm from a browser). A
  copy saved this way is theirs: deleting the recording in Taskiem does
  not take it back.
- **Stored** in the business's own storage (as photos and files are),
  sealed, never in a public place; played through a short-lived link only
  to someone allowed (§17).

## 15. Languages, accents and noise

- **Hints, not a lock.** The person's language (Settings › Language) is
  sent as a hint; a sentence that mixes English and Pidgin, or Yoruba
  numbers in English, is common and must be read.
- **Each language has a state**, shown in Settings › Languages: *ready*
  (checked), *beta* (works, still checked), *not yet*. A language is
  *ready* when native speakers' recordings (§21) reach the bar; until then
  it is offered as beta. English and Pidgin are expected first; Yoruba,
  Hausa and Igbo after their checks.
- **In beta, more waits to be sorted** (D22). Recording at once is only as
  good as the hearing. In a language still in beta, a reading is recorded at
  once only when it would be sure in a ready language **and** the speech
  service is sure of the words; otherwise it is not sorted yet.
- **Names**: Nigerian names are the hardest part to hear. The business's
  **products and its staff's and riders' first names** are passed to the
  speech service as a prompt where it takes one (D16); **no list of
  customers' or students' names is sent** (one said aloud is in the
  recording; one who may pay also has the banks most paid listened for:
  OPay, PalmPay, GTBank and the like, no one's name): the engine matches what was heard
  to them on Taskiem's own servers, one letter off as it does for typing. A
  name never matched is not sure (§6).
- **Numbers are never guessed.** An account number heard with nine or eleven
  digits is not sure, never padded. A big figure waits (§6).
- **Noise**: a market, a road, a generator. The app records in a format
  that holds speech well (AAC, mono); a recording with almost nothing
  heard is "Not sorted yet: nothing heard clearly", kept to play back,
  never read from a few stray words.

## 16. Safety

Recording at once (D3) is safe only with these:

- **Money out never moves by voice alone.** Paying someone waits for a tap
  and the PIN or passkey, as typed. The PIN is **never** spoken: no
  microphone on the PIN pad, and a PIN said in a recording is not read:
  it is left out of the words kept, the recording is deleted, and the
  person is told never to say it (`api/voice_pin.go`).
- **No one is told until it is checked** (D12): a customer, a rider or a
  supplier hears nothing from a record made by voice until someone checks
  it. The one exception is the rider's own update of their delivery.
- **Only what is sure is recorded** (§6): every value read, names the
  business has, no big figure, nothing in doubt. Everything else waits.
- **Every voice record but a school payment can be undone**, and carries its recording, so what
  was said can always be heard again when a figure looks wrong.
- **Someone else's voice.** Voice gives no more than the person's phone
  already gives: the person signed in, their role and their permissions.
  A staff member's voice records only what they may record by hand.
- **Weightier words win** and **not** rules out, as for typing
  ([understanding](understanding.md), phase 3): "don't pay Chidi" pays no
  one; "Ada hasn't paid" records nothing.
- **Forwarded voice notes** on WhatsApp are someone else's words: kept and
  shown in the voice list, never recorded.
- **Approvals stay.** Where a second person approves (a school's cash, a
  discount), a voice record waits for them as a typed one does.

## 17. Privacy

- **Recordings are kept** (D8, D9), which they were not before: this is
  personal data, the person's voice. It is stored sealed in the business's
  storage, played only to those allowed (§14), deleted after the keeping
  time, and in what a person's data export gives and what erasure removes.
- **The speech service** is sent the recording, the language hint and the
  business's product names and staff's and riders' first names (D16); never
  the person's name or phone, the business's name, or a list of customers
  or students (a name said aloud is in the recording). Each provider's terms are checked
  before it is used: it must not train on the audio, and where it offers
  keeping nothing at all (zero retention), that is asked for. (OpenAI's API
  does not train on it by default, but may hold it for a short time for
  abuse checks unless zero retention is agreed.)
- **The first time** a person uses the microphone, one line says their
  recording is kept for the business's keeping time so they can play it
  back, can be deleted, and is sent to a speech service outside Taskiem
  to be put in words. It promises nothing of what that service does with
  it, and says a customer recorded as paying may get their receipt at once. The phone's own permission is asked then, not at sign-in.
- **Staff are told** the same when they first speak: the business's owner
  and managers can play what they record.
- **Recordings waiting on the phone** (§13) sit in the app's own storage,
  which the phone keeps from other apps, and are deleted from it once sent.

## 18. Cost and limits

Speech services charge by the minute, and recordings take space. Voice is
to be used often, so the costs are kept in sight:

- **A command**: up to 60 seconds (today's cap); most are under ten.
  **Typing by voice**: up to five minutes.
- **Space**: about 0.4 MB a minute as recorded (AAC, mono, 48 kbps); a
  busy trader's 200 commands a day of 6 seconds each is about 8 MB a day,
  some 700 MB over 90 days (2.9 GB over a year, D20), with customers' voice
  notes besides (D24). Counted in the business's storage, as photos are.
- **Per person**: no limit on how fast commands are made in the app (D5;
  the server reads them as they come), and a daily cap of **300 commands or
  60 minutes** (D14); **per business**: a monthly budget of minutes that
  follows its plan, as the AI's (`reserveAI`).
- **Plans** (D14): voice commands and typing by voice on **every plan**,
  the free one too: the founder's "major means" needs it everywhere.
- Each command is counted (seconds, provider, business, kind) and shown to
  the owner in Settings, as AI use is.
- When the budget is spent, **commands are still kept**: recorded on the
  phone and stored, put in "Not sorted yet: over this month's voice" to
  play and fill in by hand, never lost; the microphone says so.

## 19. Turning it on

Today voice notes are off until a business turns them on (§4). For voice to
be a main way in:

- **On by default** (D13) wherever the deployment has a provider: for every
  business, and for people's own accounts. A business can turn it off
  (Settings › Languages › Voice), and can turn off **recording at once**
  alone, so every voice command waits in To sort for a tap.
- **Settings › Voice** has, for the owner: voice on or off; recording at
  once on or off; the keeping time (30 days, 90 days, a year); the big
  figure (learnt, or a fixed amount); and the month's minutes used.
- The microphone shows only where it is on; where it is off, it is not
  there at all (never a microphone that says "off" when pressed).

## 20. How the server does it

- **`POST /v1/voice/commands`**: one recording (multipart), with its own
  number (a UUID the phone made), the time it was said, where it was said
  (`today`, `money`, `school`, `orders`, `chat`, a page's search), the
  business it was made in (`tenant_id`: refused 409 `other_business` while
  another business is the current one, and kept on the phone or the web
  until it is) and, from the web, `channel=web`. The server **stores it
  first** and answers `202` with
  its state, `received`, in well under a second; sending the same number
  again answers the same, storing nothing twice. Nothing else is done
  while the phone waits.
- **Read in the background**, per person in the order said (the time said,
  then the number): put in words, read by the same engine as the Taskiem
  chat (`api/chat_engine.go`), with the business's `Known` names, so speech
  and typing never differ; the model asked only where it is for typed words,
  its values checked the same way. Then dealt with as §6 says, through each
  record's own code (the sale command, the debt book, an order's status),
  with `by_voice` and the command's number on what it records.
- **The command's state** is kept (`voice_commands`): `received`, `heard`,
  then `recorded`, `held`, `ready_to_pay`, `answered`, `unsorted`,
  `nothing`, `undone`, with what it made (each record's kind and id), what
  was heard (sealed) and the recording's place. The app is told of each
  change (the live updates the chat uses) and reads the list from
  `GET /v1/voice/commands`.
- **Sorting**: `POST /v1/voice/commands/{id}/text` (Change the words: read
  again, no new transcription); `…/nothing`; `…/undo`; `…/send` (a held
  message), `…/dont-send`; filling one in by hand is the action's own
  endpoint with the command's number, which marks it sorted.
- **Checks before sending audio** (`voice.Check`), extended: the length of
  an MP4/M4A recording (the app's own format) read from its header, as Ogg's
  is, so the 60-second cap holds for the app's recordings too.
- **Typing by voice**: `POST /v1/voice/dictate`, which only answers the
  words and keeps nothing.
- **WhatsApp's voice notes** go into the same `voice_commands`, fetched and
  stored before they are read (§12).
- **Keeping**: a nightly job deletes recordings past the business's keeping
  time, after the notice for unsorted ones (§14).
- **The speech service** behind `voice.Provider` as today; a second provider
  can be added and the better one chosen per language by its scores on the
  corpus (D17, §21), each checked for privacy first.
- In `api/openapi/openapi.yaml`, with server tests for each state, the
  order said, the same command sent twice, and a record undone.

**On the phone**: a small store of recordings waiting to send (§13), sent
by the phone's background work and on opening the app; the voice list read
from the server, with what is still on the phone at its top.

## 21. How we know it works

- **A corpus of recordings** (`evals/voice/`), as `evals/understanding`'s
  messages: owners, teachers, riders and customers saying the things in §9,
  in English, Pidgin, Yoruba, Hausa and Igbo, in quiet and in noise, each
  with what should be heard and recorded. Recorded with consent by native
  speakers; kept only for testing.
- **Scores**, per language and per action: words heard right; the action
  right; every value right (amount, name, product, account). Because records
  are made at once, the score that matters most is **recorded wrong**: a
  record made at once with a wrong value. A language is ready (D15) when
  fewer than 1 in 200 records made at once have any wrong value and fewer
  than 1 in 1,000 a wrong amount.
- **A rush test**: twenty commands in two minutes, some with no network,
  the app closed between; every one must end recorded or in To sort, in the
  order said, none twice.
- **In use**: how often a voice record is undone or changed, how many wait
  to be sorted, how long from speaking to recorded; seen by language, never
  with the words.

## 22. Phases

Each phase is drawn for the founder's review first, as school results was.

| Phase | What | Who |
| --- | --- | --- |
| **V1** | Speak and keep going on the phone and the web: the microphone on Today, Money and Orders; recordings saved on the phone first and sent later; `voice_commands`, stored and read in order; **recorded at once** for sales, stock, debts and payments, cash, and orders; held messages; ready to pay; not sorted yet; the voice list with Play, Change the words, Fill it in, Undo; recordings kept and deleted after the keeping time; the first-time note; the MP4 length check; usage counted. | Owners |
| **V2** | Questions answered on the screen (§10); several things in one recording; numbers as spoken; product and staff names as a prompt (D16). | Owners |
| **V3** | WhatsApp's voice notes as voice commands (§12), with Undo in the reply. Staff in the app (D11). | Owners and staff |
| **V4** | Schools: the school words (bursar), scores read down the register, the head's approve, the microphone on School. | School staff |
| **V5** | Typing by voice in every long box (§11): report card comments first. | Everyone |
| **V6** | Riders' updates (§9.3), the microphone on a rider's order. | Riders |
| **V7** | Customers and parents by voice (§9.4): the customer door and family page answers; customers' voice notes kept to play back (D24). | Customers and parents |
| **V8** | Each language out of beta once its corpus passes (§21); a second speech service where it hears a language better (D17). | Everyone |
| Later | *Read answers aloud*, a setting, off by default (D18). | Everyone |

### 22.1 V1 as built

Built (5 December 2026):

- **The server** (`api/voice_commands.go`, migration 01180):
  `POST /v1/voice/commands` stores the recording first (the business's
  private storage) and answers `202` at once; the same id twice stores
  once; Voice off (D13) answers 409. Over the day's or the month's
  allowance (D14) a recording is still kept, unsorted, and asked about
  (see below); past 200 a day for the business it answers 429
  `voice_limit`.
  Each person's commands are read one at a time in the order said, by the
  Taskiem chat itself in a conversation of their own (`voice:<id>`), so the
  person's own chat is never touched. Sales, stock, cash, money spent,
  debts and payments received are **recorded at once** (the chat's own Yes
  said for the person); a value missing or in doubt, words not understood
  and nothing heard are **not sorted yet** with why; money out is **ready
  to pay** (the payment filled in, the PIN on Pay); price changes,
  bookings, tasks and supplier orders **wait for a tap**; a big figure
  (D21: the owner's, or ten times the usual sale once there are 30, else
  ₦100,000) waits too. The same record twice within a minute is marked
  "said twice?". The words are sealed; recordings are played back to
  whoever may see the command, deleted by the speaker or the owner, and by
  the sweep after the keeping time (30, 90 or 365 days). The M4A length
  check is in `voice.Check`. Settings: `GET/PUT /v1/voice/settings`.
- **The phone**: the microphone in the middle of the bar (D19), the
  first-time note, listening with its wave, Done and Cancel, stopping on
  two seconds of quiet; every recording kept on the phone before it is
  sent, sent oldest first, kept through no network; the quiet lines of
  what each came to (three at most, five seconds each); the voice list
  (To sort, All, Waiting to send) with Play, Change the words, Send, Do
  it, Don't send, Pay, Nothing to do.

Then (5 December 2026, the rest of the phone's V1):

- **Today** (drawing 1): *N voice notes to sort* in Needs you, saying what
  waits ("2 not understood · 1 message · 1 to pay"), opening To sort; *Sales
  by voice* in Today, opening All. `GET /v1/voice/commands` gives
  `to_sort_by` and `sales_by_voice_today` for them.
- **One command, its own page** (drawings 8, 9; `voice_command.dart`): when
  and who, the recording with Play, what was heard, why it waits, what
  Taskiem did (or will make when sent), and the one thing to do: Change
  the words, Do it, Send, Pay, or *It was said twice: fine*; Nothing to do,
  Change first and Don't send in words; Delete the recording.
- **A sale by voice** (drawing 10; `chat/sale_page.dart`): the chat tells
  the reader which sale it made, so the command keeps it (`made_kind`
  sale); the day's sales say which were by voice (`by_voice`), Stock's Sold
  today marks them *by voice*, and a sale opens its own page: the total,
  *by voice*, the recording with Play and its words, the items, Delete the
  recording. Whoever can see the business's sales can play a sale's
  recording (D10).
- **Settings › Voice** (drawing 11; `voice_settings.dart`, from Settings ›
  Businesses): Use your voice, **Record at once** (new: off, every record
  waits for a tap), Keep recordings, A big figure waits (learnt, with the
  figure it is now, or the owner's own amount), and the month's minutes,
  voice notes and people.

Then (5 December 2026, the web's V1; `web/src/voice.tsx`,
`web/src/pages/Voice.tsx`, `web/src/lib/voice.ts`):

- **The microphone** (§8): *Say it* in the side bar's foot, beside the
  voice list with what waits to be sorted, and in the top bar on a phone's
  width; only in a business with voice on, and where the browser can
  record. Hold it and speak, let go to send; or press it, speak and press
  Done (Esc or Cancel throws it away). The browser asks for the
  microphone the first time.
- **Sent in order** (`lib/voiceQueue.ts`): each recording is kept in the
  page until Taskiem has it, sent oldest first with the same id each try,
  tried again after 2, 5, 15 and 30 seconds when the line drops, given up
  only on a refusal (too long, not sound), when the line says why. Closing
  the tab with one still unsent asks first. Then each is asked after
  until it has been read, and a quiet line at the foot of the page says
  what it came to (the record made, or why it waits) with *See it* or
  *Sort it*.
- **The pages**: *Voice commands* (`/voice`: To sort and All, what waits in
  words), one command (`/voice/:id`: when and who, the recording to play,
  what was heard, why it waits, what Taskiem did, and the one thing to do:
  Change the words, Do it, Send, Pay, *It was said twice: fine*; Nothing to
  do, Change first and Don't send in words; Delete the recording), and
  *Settings › Voice* (`/settings/voice`, from Secrets & settings), as the
  phone's. Stock's *Sold today* marks a sale *by voice* with *What was
  said*, opening its command.

Then (5 December 2026, the rest of V1; migration 01190,
`api/voice_undo.go`, `api/voice_held.go`, `api/voice_allowance.go`):

- **Undo** (§6): a command keeps what it made (`made_kind`, `made_id`: a
  sale, money in or out, a debt, a payment of debts, a stock change, an
  invoice, a payment to make) and says whether it can still be undone
  (`can_undo`); `POST …/{id}/undo` puts it back and the command is
  *Undone*, its line too (*Undone: 2 bags Rice, ₦90,000 in cash*), its
  recording kept. A sale is marked undone
  (`stock_sales.undone_at`): its stock goes back by movements of their
  own, a cash sale's money is reversed, a credit sale's debt is voided,
  and it leaves the day's figures, matching and staff figures. Money
  entered is reversed by a new entry (the log stays append-only); a debt
  or an invoice not yet sent is voided; a payment of debts is taken off
  the debts it paid, then reversed; a stock change is put back by an
  adjustment. A record once paid against, matched, sent, counted
  after or changed since is changed where it is kept, not undone. The phone and the web show
  *Undo this sale* (and so on) in red words, asked first.
- **Held messages (D12)**: an invoice said by voice is **made at once** and
  only its sending waits (*Made, waiting to be sent*); Send sends it, Don't
  send keeps it unsent, Undo voids it. Other held commands (a debt
  reminder, an order to a rider, an order moved) still wait whole, and
  Send reads them again with the person's Yes. **Send the messages (N)**
  on To sort sends the checked ones at once (`POST /v1/voice/commands/send`
  with their ids), saying any that could not go and why.
- **Fill it in**: a command not understood opens the place to do it by hand
  (Invoices, Payments, Money, else Today; on the web its own form), and
  *I filled it in* (`POST …/{id}/filled`) takes it out of To sort.
- **By voice and Play** on invoices, debts and money entered (the web's
  invoice and transaction pages: *By voice*, Play, *What was said*), as on
  sales.
- **The month's allowance** (D14): `voice_minutes_monthly` per plan (300
  on Free, 600, 600, 1,500, 5,000, none on Enterprise; `deploy/plans.yaml`).
  Over it, or over a person's day, a recording is **still kept**, in To
  sort with why (*Over this month's voice: play it and fill it in*), never
  refused. Settings › Voice shows the minutes *of* the plan's, and says
  when they are used up.
- **The evening notice** (§14): once a day, after the business closes (its
  closing time, else the evening sales total's hour, 9pm; not a fixed 8pm),
  each person with voice commands to sort is told in the bell how many
  and what ("2 not understood · 1 message"). **The warning**: recordings
  to sort that are deleted within seven days are said once, with the day.

Moved out of V1, by the phase table: the microphone in the web's long
boxes is typing by voice (V5), and each language's state in Settings ›
Voice is V8.

Still: recordings are scanned for malware when the server has a scanner;
where it has none, they are stored as cleaned audio only (their tags taken
out), as they are only ever played back inside the business.

## 23. The V1 drawings

Drawn on 5 December 2026 and agreed by the founder the same day: eleven
phone screens in the app's calm look, light and dark
([`voice/`](voice/): `v1-1`, `v1-2`, `v1-3`; drawn by `voice/mock.py`).

![Talking: Today, listening, results, first time](voice/v1-1-light.png)

1. **Today with the microphone** in the middle of the bottom bar (Chats,
   Today, the microphone, Wallet, Orders or School); *N voice notes to
   sort* in Needs you, with what waits; the money panel says how many sales
   were by voice.
2. **Listening**: a sheet with the sound's line, the seconds, Cancel and
   Done (the tick); it stops by itself after two seconds of silence; *2
   being read* says the last ones are still being read, never waited for.
3. **Results arrive as quiet lines** over the page, above the bar: *Sale
   recorded… Undo*, *Ada's payment… Undo*, *Not sorted yet… Sort*, and *1
   being read* under them.
4. **The first time**: what voice does, that most of it can be undone and
   paying asks for the PIN, the keeping time, and the speech service; Start
   talking or Not now.

![The voice list: to sort, all, waiting to send](voice/v1-2-light.png)

5. **To sort**: not understood (the reason in orange), messages to check
   (Send all), to pay, said twice; the values read in the accent; Play on
   each.
6. **All**: every voice note and what became of it (recorded, answered,
   undone, waiting for a tap, nothing to do).
7. **Waiting to send**: no network, the notes safe on the phone, and *Try
   sending now*.

![Sorting one, a held message, a sale by voice, Settings › Voice](voice/v1-3-light.png)

8. **One not understood**: the player, what was heard, why (*No amount
   heard*), what Taskiem read, **Fill it in**, Change the words, Nothing to
   do.
9. **A held message**: what was made, the exact message the customer would
   get, **Send**, Change first, Don't send.
10. **A sale by voice**: the total, the recording with Play and its words,
    *Kept until…*, the items, Undo this sale, Delete the recording.
11. **Settings › Voice**: voice on, record at once, the keeping time, the
    big figure, the month's minutes, each language's state.

Not drawn: a payment from To pay opens the existing Pay page filled in, then
the PIN. In screens 2 to 4 the Today behind the sheet is cut down.

## 24. Answered questions

The twelve questions this spec left open were answered by the founder on
5 December 2026, one at a time; they are D13 to D24 in §2. None is open.

## 25. The listening buddy

**The direction, set by the founder on 5 December 2026. Where this section
and an earlier one differ, this one wins.**

> Picture Taskiem's voice assistant as a listening buddy of yours who
> simply listens to you, keeps a record of the communication, takes action
> where it can, and waits patiently for you to clarify what it didn't
> understand, so it can take action or simply keep the record for you.

And on notes: *the business person may just be keeping a note for
himself, to be used for business decisions later. The buddy should be
smart enough to understand this and not count it as a failure.*

The V1 already built (§22.1) keeps its machinery: the recording saved
first, read in the order said, recorded at once where §6 allows, Undo,
held messages, ready to pay, the allowance. What changes is what happens
to everything that is not a record, how Taskiem talks, and how it waits.

### 25.1 Four things the buddy does

1. **Listens.** As §5: speak and keep going; the microphone is free again
   at once. Nothing said to it is ever thrown away.
2. **Keeps the record.** Everything said is kept, in its own words with its
   recording, and findable later. What is not an action is **a note**
   (§25.2), not a failure.
3. **Acts where it can.** As §6: a sale, stock, a debt, a payment are
   recorded at once; money out and messages to others wait for the
   person's tap, filled in.
4. **Waits patiently to be told.** What it could not finish, it **asks
   about**: one short question, the one thing it needs (§25.3). It waits
   for the answer as long as it takes; it reminds gently at most, and
   never deletes what it is still waiting on (§25.5).

### 25.2 Notes

A **note** is something said for keeping, not for doing: "Ada said she
will pay on Friday", "rice is going up next week, Mama Nkechi said",
"the freezer is making noise again", "remember to ask Tunde about the
carton he broke", "Saturdays are slow since the road was closed".

- **Taskiem tells a note from a failure.** Words that ask for no action
  and are about the business (a customer, a product, a supplier, a staff
  member, money, a price, a day, a plan, the shop) are a note. So is
  anything said after "note", "remember" or "keep this". Only a record
  half-said ("sold three Indomie for…", a value missing) or words heard
  too badly to read is something to ask about.
- **Kept, never counted against anyone.** A note is recorded at once, as a
  sale is, and the moment's line says so: *Kept as a note: Ada will pay on
  Friday*. It is never in a "not understood" count, never in the evening
  reminder, never in "to sort".
- **Joined to what it is about.** The names it mentions are matched as
  records' names are (customers, products, suppliers, staff): a note about
  Ada is on Ada's page under **Notes**; about rice, on the rice's page. A
  name the business does not have is kept as said, not guessed.
- **Dated as said**, with when it is about if it says ("on Friday" →
  Friday 13 March), so it can come back on the day: a note about a
  promised payment shows on Today that morning ("Ada said she'd pay
  today") when the owner turns on *Bring notes back on their day*
  (Settings › Voice; on by default).
- **Found and used.** The voice page's **Notes** lists them, newest first,
  with search. Questions use them (§10): "what did Ada say about paying?"
  answers from the notes about Ada, with Play; "what did I note about rice
  this month?" lists them. A week's notes are summed up in a line on
  Monday's Today if there are any ("6 notes last week: 3 about prices,
  2 about customers").
- **Changed or acted on later.** A note can have its words changed, be
  joined to a customer or product by hand, be deleted, or be **made into
  something** (*Make it a debt*, *a task*, *a reminder*), opening that
  form with what was said; the note stays, linked to what it made.
- **Talk not meant for Taskiem** ("okay, okay, I go call you back", a
  customer in the background, a song) is kept quietly in **Everything**
  as *Kept, nothing to do*, with its recording: not a note, not a
  question, not a failure. The person can make it a note.
- **Who sees a note**: the person who said it, and those who may check the
  business's records (the owner, managers), as §7. A staff member's notes
  are theirs and the owner's; a note joined to a customer shows on the
  customer's page only to those two.
- **Kept as long as the record** (the words); the recording follows the
  keeping time (§14), as any record's.

### 25.3 Asking, not sorting

What Taskiem could not finish, it asks about in its own words, as a person
would:

| Instead of | Taskiem asks |
| --- | --- |
| Not sorted yet: no amount heard | "How much were the 3 Indomie?" with the usual prices as taps (₦1,500 · ₦4,500) |
| No customer called Bisi | "Who is Bisi?" with the closest names (Bisola Ade · Bisi Market) and *Someone new* |
| A big figure (D21) | "₦150,000 for 2 bags of rice: is that right?" *Yes* · *It was ₦15,000* |
| Two actions as likely | "Did Tunde pay you, or did you pay Tunde?" |
| Nothing heard | "I didn't catch that one. Play it and tell me?" |
| Over the allowance (D14) | "I kept this but couldn't read it this month. Play it and tell me what to do?" |

- **One question each, the smallest thing needed**, with likely answers as
  taps where there are some, and **Answer by voice**: the question's own
  microphone, so the answer is never taken for a new command. Typing is
  there too. The answer finishes what was said: the sale is recorded with
  the amount given, the debt with the customer chosen.
- **Or keep it as said**: every question has *Just keep it* (a note,
  §25.2) beside it. Nothing is ever only "not understood".
- **On WhatsApp**: the question is a message with buttons; replying to it,
  in words or a voice note, answers it (a reply to the question is the
  answer). So are the next words, typed or said, when the question is the
  last thing Taskiem said there, not ten minutes old and still waiting,
  and they are no command of their own; else a voice note that replies to
  nothing is a new one. This replaces the last sentence of §12's first point.
- **Where**: the questions wait in the voice page's **Questions**, and
  Today says how many in one quiet row (*Taskiem has 2 questions*).
  The moment's line says it too: *One question about the Indomie ·
  Answer*.
- **Held messages and payments** are questions too, in the same words:
  "Send Kemi her invoice for ₦18,500?" *Send* · *Change first* · *Don't
  send*; "Pay Chidi Okeke ₦45,000 for cement?" *Pay*. They are in
  Questions, above the others.
- Fill it in, Change the words and Nothing to do (§7) stay, as the
  question's quieter choices (*Change what I heard*, *Do it myself*,
  *Just keep it*).

### 25.4 How Taskiem talks

The buddy speaks as **I** and to **you**, short and warm, in the app's
plain words; never as a machine reporting errors.

| Was | Is |
| --- | --- |
| Voice commands | Voice notes (the page: **Voice**) |
| To sort · Not sorted yet · Not understood | **Questions** · "I have a question" |
| Nothing to do | Kept, nothing to do |
| Sale recorded: 2 × rice, ₦5,000 | Recorded: 2 rice, ₦5,000 |
| Invoice for Kemi made, not sent yet · Check | I made Kemi's invoice. Send it? |
| N voice notes to sort (Today) | Taskiem has N questions |
| 2 not sorted will lose their recordings on 12 March | (no longer said, §25.5) |

The voice page's tabs: **Questions** · **Notes** · **Everything** (and
*Waiting to send* while there is any). Records made, notes and questions
answered are all in Everything, each saying what became of it.

D18 stands: Taskiem answers on the screen and in text; reading answers
aloud is a later setting, off by default. The buddy listens; it does not
talk over the shop.

### 25.5 Patient

- **A question waits as long as it takes.** No count of failures, no red,
  no "overdue".
- **Its recording is kept while it waits.** The keeping time (§14, D20)
  starts when a question is answered or kept as a note, not when it was
  said; so nothing waiting on the person loses its sound. The seven-day
  warning (§14, §22.1) goes.
- **Reminded gently, at most once a day.** The evening notification (§7)
  stays only as *Remind me in the evening* (Settings › Voice, on by
  default): one line, after closing, only when there is a question, in the
  buddy's words ("2 questions when you have a minute"). Notes are never
  in it.
- **Money and messages still wait for a tap.** Patience does not send or
  pay for anyone: a held message or a payment waits, as D3 and D12 say,
  until the person answers.

### 25.6 What changes in what is built

The server keeps `voice_commands`; what changes:

- **A new outcome, `note`**, with its links (`voice_note_links`: customer,
  product, supplier, staff, by id) and the day it is about (`about_on`:
  a weekday, tomorrow, or a date such as "the 24th", the next one).
  The reader learns notes as an intent (`note.keep`): said with "note",
  "remember", "keep this", or about the business and asking nothing. Talk
  not about the business stays `nothing`, shown as *Kept, nothing to do*
  (no new state was needed).
- **A question on what waits**: the state stays `unsorted` (no rename;
  the screens call it a question), and the question is three new
  columns: `ask` (what it asks for: `amount`, `customer`, `confirm`,
  `again`, `words`; `which` is not built yet), `question` (its sentence)
  and `choices` (the likely answers). `POST …/{id}/answer {value | words
  | audio}` finishes it; *Just keep it* is `POST …/{id}/keep`. Change the
  words and Fill it in stay.
- **The keeping time** counts from `sorted_at` for what waited; the
  sweep skips `unsorted`, `waiting`, `held` and `ready_to_pay`.
- **The notices**: the evening one only with a question, in the new
  words, behind the setting; the seven-day warning removed; *Bring notes
  back on their day* and the Monday line on Today.
- **The words** on the phone and the web as §25.4; the voice page's tabs
  as there; a customer's and a product's page get **Notes**.

The phases (§22) take it in this order, each drawn first:

| Phase | What |
| --- | --- |
| **B1** | Notes: kept and joined, the Notes tab, notes on a customer's and a product's page; the words of §25.4; *Kept, nothing to do*. |
| **B2** | Asking: questions with their taps, Answer by voice, Just keep it; held messages and payments as questions; patience (§25.5). |
| **B3** | Notes used: questions answered from notes, notes back on their day, the Monday line, Make it into something. |
| **B4** | On WhatsApp: questions as messages with buttons, replies as answers. |

**B1, as built (6 December 2026).**

- **The server** (migration 01200, `api/voice_notes.go`):
  - Words are a note when they start with a note word (note, remember,
    keep this, make a note…), or when no action was read, they ask
    nothing and they are not a record half-said ("spent on diesel",
    which is asked about, unsorted, with the chat's own line).
  - A note needs a note word, a link, a day, a business word or a
    figure. Otherwise it is *Kept, nothing to do*.
  - Links are matched by the whole name, or by a first name that only
    one record has. They cover:
    - invoice customers, and only for those who may manage invoices;
    - staff;
    - suppliers;
    - products.
    Their names are stored sealed, as personal data.
  - The day is read in Lagos time: today, tomorrow, a weekday, next
    week, next month, the end of the month.
  - The API:
    - `GET ?tab=notes` with `q=`, a search over the opened words;
    - `?about=kind:id`;
    - `POST …/{id}/keep` (*Just keep it*);
    - `DELETE …/{id}`, for a note or *Kept, nothing to do*;
    - Change the words, now also on a note.
- **The phone and the web:**
  - The voice page is **Voice**, with Questions, Notes (with a search)
    and Everything.
  - A note's page shows its About: each link opens **Notes about** it,
    and the day it is about. It has Change the words and Delete the
    note.
  - A question has *Change what I heard*, *Do it myself*, *I did it
    myself* and *Just keep it*.
  - Today says *Taskiem has N questions*.
  - The moment's lines: *Check*, *Answer*, *See*.
  - The first time is in the buddy's words.
- **Not built yet:**
  - **A customer's or a product's page.** Neither app has one yet, so
    for now:
    - a customer's notes open from an invoice (*Notes about Ada Obi*);
    - any link's notes open from a note's About.
    Notes go under each page as it is built.
  - **The record lines in the buddy's words** (*Recorded: 2 rice,
    ₦5,000*). These lines are the chat's own replies, and change with
    the chat.

**B2, as built (6 December 2026).**

- **The server** (migration 01210, `api/voice_ask.go`):
  - What waits has a question in a sentence, built from what the reader
    understood:
    - a sale or money said with no amount: "How much were the 3
      Indomie?", with the usual prices (the catalogue's price, times how
      many) as taps;
    - a customer not found: "Who is Bisi?", with the closest names;
    - a big figure: "₦250,000 for diesel: is that right?" *Yes*, and
      *It was ₦25,000* when ten times less is likely;
    - half said ("spent on diesel"): the field's own question;
    - nothing heard: "I didn't catch that one. Play it and tell me?";
    - over the month: in §25.3's words.
    Held messages and payments ask too: "Send Kemi the invoice for
    ₦18,500?", "Pay Chidi Okeke ₦45,000?".
  - `POST …/{id}/answer` takes `{value}` (a tap), `{words}` (Type it) or
    a recording (`file`, Answer by voice: heard, counted in the month,
    never a new command). The answer is put into what was read and read
    again; an answer is sure, so a record made at once is not asked
    about again (a big figure still is; held messages and payments still
    wait for Send and Pay).
  - A record said half ("sold three Indomie, uh, for") is a question,
    never *Recorded* with nothing made.
  - Patience: the sweep skips what waits; once answered, kept or sorted,
    the recording's keeping time starts again from then. The seven-day
    warning is gone.
  - The evening reminder is a setting, `remind_evening` (on), in the
    buddy's words: *Taskiem has 2 questions when you have a minute*.
- **The phone and the web:**
  - A question's page (drawing 4): what was said, the question, its taps,
    **Answer by voice** (its own microphone), **Type it**, and under
    *Or*: Change what I heard, Do it myself, I did it myself, Just keep
    it.
  - **Questions** (drawing 3): messages and payments first (*Send or
    pay*: Send, Don't send, Pay), then the questions, each its sentence
    with what was said, and its taps with *Just keep it*. On the web the
    list rows are the sentences; the taps are on the question's page.
  - Settings › Voice: **Remind me in the evening**.
- **Not built yet:** questions on WhatsApp (B4). *Which* and *Someone
  new* were built in VF9 (§37).

**B3, as built (6 December 2026).**

- **The server** (migration 01220, `api/voice_used.go`):
  - A question asked of the notes ("what did Ada say about paying?",
    "what did I note about rice this month?") is answered from them,
    never read as a record: *You noted on Tuesday: "Ada said she will
    pay on Friday"*, or *3 notes about Ada Obi, the newest: …*, or *I
    have no notes that say that.* The notes it came from are kept on the
    answer (`from_notes`, up to ten) to show and play.
  - `GET /v1/voice/today` gives the notes about today when *Bring notes
    back on their day* is on (`bring_back`, on by default), and on
    Mondays (Lagos time) last week's notes: how many, and how many were
    about customers, products, suppliers and staff.
  - `POST …/{id}/make {words}` makes something from a note or from *Kept,
    nothing to do*: the words are read as if said (said where: a note),
    and what it made keeps the note (`from_note`); the note stays.
    `GET …?from_note=` lists what a note made.
- **The phone** (drawings 2, 6 and 8): Today's *Needs you* has each note
  back on its day ("Ada said she will pay today", *Your note on Tuesday ·
  Ada Obi*); Today's *Today* has *6 notes last week*, opening the Notes.
  An answer from the notes shows **From your notes**, each opening the
  note to play. A note's page has **Do something with it**: *Make it into
  something* (a debt, a task or a reminder, its words begun for you:
  "Ada Obi owes ", "Tell Sam to …", "Remind me on 11 December: …"; with
  no name known, its place is left open and Make it waits for one),
  *Change the words*, *Delete the note*; and **Made from this note**.
  Settings › Voice: **Bring notes back on their day**.
- **The web**: the same on the voice pages; the notes back today and the
  Monday line are at the top of Voice (the web has no Today).
- **Simpler than drawn:** notes are matched to a question by their names
  and words (stems, not meaning); the Monday line counts by what the
  notes are joined to, so not "about prices"; the answer's notes open to
  play rather than playing in the row; a note is made into something by
  its words, read as said, not by opening the debt or task form.

**B4, as built (6 December 2026).**

- **First, the base it needed.** WhatsApp voice notes were still the beta
  of §12 (read as if typed, "I heard: …"); V3's WhatsApp half had not been
  built. It is now: a voice note to the business's WhatsApp (or Telegram)
  number is a voice command, kept like one said in the app (said where:
  WhatsApp), read in order in the background, and said back when read:
  *Recorded: diesel, ₦12,000* with **Undo**, *Kept as a note: …*, *Kept,
  nothing to do: "…"*. Over the month's allowance it is kept unsorted and
  said so at once.
- **Questions with buttons** (migration 01230, `api/voice_chat.go`): a
  question comes as a message with its words, the question, up to two
  likely answers and **Just keep it** as buttons, and *Reply to this
  message to answer, in words or a voice note.* A message held to send has
  **Send** and **Don't send**; a payment ready has its link to pay in
  Taskiem and **Nothing to do**. A tap answers it, Undo undoes it.
- **Replies as answers**: a reply to the question (WhatsApp's quoted
  message), typed or a voice note, is its answer, read as an answer is in
  the app; so are the next words within ten minutes, when nothing was said
  since and they are no command of their own (`waVoiceNext`); any other
  voice note replying to nothing is a new one. The reply says what was
  done.
- **Who and when**: only for the person who said it (another's button
  says *That one is not here any more*); a tap on something already sorted
  says so. It is on when the business turned on voice notes in Languages
  and voice is on in Settings › Voice; otherwise voice notes stay the
  beta, so a business that never turned them on sees no change.
- **Simpler than drawn:** each voice note is answered on its own (no
  *Recorded 3* gathered up); at most two likely answers as buttons (the
  rest typed or said); a payment is paid by its link, not in the chat; a
  reply that comes within a moment of the question, before its message is
  kept, is read as a new voice note; Telegram works the same, its buttons
  carrying the answer's place, not its words.

## 26. The listening buddy's drawings

Drawn on 5 December 2026 for the founder's review: ten phone screens in the
app's calm look, light and dark ([`voice/`](voice/): `b-1`, `b-2`,
`b-3`; drawn by `voice/mock.py`, parts 4 to 6).

![After a rush, Today, the Questions tab](voice/b-1-light.png)

1. **The moment's lines** in the buddy's words: *Recorded: 2 rice, ₦5,000*,
   *Kept as a note: Ada will pay on Friday*, *One question about the
   Indomie · Answer*.
2. **Today**: *Taskiem has 2 questions* (not "to sort"), and *Ada said she'd
   pay today* brought back on its day.
3. **Questions**: messages to send and payments first, then the questions,
   each in a sentence with its taps.

![One question, notes, a note](voice/b-2-light.png)

4. **One question**: "How much were the 3 Indomie?", the usual prices as
   taps, Answer by voice, Type it, and the quieter Change what I heard, Do
   it myself, Just keep it.
5. **Notes**: newest first, each with what it is about, search, Play.
6. **One note**: its words and recording, joined to Ada, the day it is
   about, Make it into something, Change, Delete.

![Notes on a customer, asking about notes, Everything, the first time](voice/b-3-light.png)

7. **A customer's page** with **Notes** about her.
8. **Asking about notes**: "what did Ada say about paying?" answered from
   her notes, with Play.
9. **Everything**: records, notes, questions answered and *Kept, nothing
   to do*, none of them red.
10. **The first time**, in the buddy's words.

## 27. V2: several things, questions, numbers and names

Drawn on 6 December 2026 for the founder's review ([`voice/`](voice/):
`v2-1`, `v2-2`; drawn by `voice/mock.py`, parts 7 and 8). V2 (§22) in the
buddy's words: what it hears better, and more of what is said is done.

![Several things in one voice note](voice/v2-1-light.png)

1. **Several things said at once**, a line each, under *From one voice
   note*: "sold two rice and one beans six thousand five hundred, Ada paid
   5k cash, and I bought gas" is a sale, a payment and a question.
2. **The voice note and the things in it**: the recording and its words
   once, then each thing with its own state and its own Undo, or its own
   question with its taps. Undoing one leaves the others. *Change the
   words* reads all of them again.
3. **Everything**: each thing its own row, marked *1 of 3*, so a question
   sits with the questions and a record with the records.

![A question answered, names and numbers](voice/v2-2-light.png)

4. **A question: the answer in the line**: "how much came in today?" gives
   *₦38,000 came in today, 14 sales · See*. Nothing is recorded.
5. **The answer, its own page**: the figure, what is in it, and the page
   to see more (*See today's money*).
6. **Asked what you can't see**: a staff member asking about the
   business's money is told so, as the page would (§10); a question they
   may ask ("how many rice left?") is answered.
7. **Names I listen for** (Settings › Voice › Hearing): the products and
   the staff's and riders' first names sent with each recording (D16);
   customers' and suppliers' names never sent, matched here; numbers said
   as people say them; account numbers never guessed.
8. **Settings › Voice** with *Hearing*: Names I listen for, Languages.

**How it is built** (to be confirmed by the review):

- **Several things**: the words are split where each side reads as a
  thing of its own ("and", "then", a comma), never inside one sale's
  list of items ("two rice and one beans" is one sale). A sale or money
  spent said after a note is its own thing, after a comma too; it waits
  for a tap when it may be the note's ("note the driver came, sold 2 rice
  7000"). Each thing is a
  voice command of its own sharing the recording (`part_of`, `part`), so
  Undo, questions, answers, WhatsApp's buttons and the keeping time work
  for each as they do now. On WhatsApp, one reply lists them all, each
  with its Undo or its question.
- **Questions answered**: the chat already answers them (`answered`).
  V2 keeps the answer's figure and parts (`answer`) for the line and the
  page, and *See* opens the page the answer is from. A question about
  something the person may not read is answered with that, never the
  figure.
- **Numbers as spoken**: the engine reads number words as figures before
  anything else ("forty-five thousand", "six thousand five hundred", "one
  point two million", "five k", "double five", digits said one by one),
  in English and Pidgin first; Yoruba, Hausa and Igbo numbers once native
  speakers have checked them (§15). An account number heard with nine or
  eleven digits stays a question.
- **Names as a prompt**: the business's product names and its staff's
  and riders' first names, up to what the speech service takes, are sent
  with each recording as its prompt (D16), cached per business and
  renewed when products or staff change.


**V2, as built (6 December 2026).**

- **Several things** (migration 01240, `api/voice_v2.go`): the words are
  split at *and*, *then*, *also*, a comma or a full stop, never inside a
  number said in words ("two hundred and fifty thousand"), only when the
  recording is read for the first time (not an answer, a note or Change
  the words). A piece that says no action of its own joins the one before
  it, so one sale's list stays one sale. Each piece is a voice command:
  the first keeps the recording (part 1 of n); the others have `part_of`
  the first, said a microsecond after it, and are read straight after, in
  order. Playing, *Delete the recording* and the keeping time are the
  first's, for all. The month's allowance and *voice notes this month*
  count the recording once. Up to 10 things: what is said after them is
  not read, and one question more says so and asks for them again. After
  an expense or a sale, *note, …*, a call to make or someone coming is its
  own thing, never the end of the record's words. A note deleted that was
  said with other things takes the recording with it, as *Delete* says;
  the others stay, the next one now first and counted in its place.
- **Questions answered**: a question the chat answers keeps its figure,
  its lines (sealed) and its page (`answer`: money, invoices, stock,
  orders, owing, bookings, riders, bills). The page shows the figure, the
  first line, *In it* with the rest, a button to the page, and *Only
  shown: nothing is recorded when you ask.* "How much came in today?"
  (and "what did we make today", "today's sales") is now read by the chat
  everywhere as Today's sales, asked in that page's own words so a shop's
  price question ("how much <item>?") does not take it. Asked by someone
  who may not see it: *You can't see today's sales here: ask Ada*, never
  the figure; only about what the business has (a part it has turned off
  is not someone else's to see).
- **Numbers as spoken** (`engine/understanding/spoken.go`): "forty-five
  thousand" 45000, "six thousand five hundred" 6500, "one point two
  million", "five k" 5k, "double five" 55, four or more digits said one
  by one as one run. A lone small number ("two rice") stays in words, as
  the engine reads it as how many. The words are kept as said; only the
  reading uses figures.
- **Names as a prompt**: the business's product names and its staff's and
  riders' first names, up to 600 characters, sent as the speech service's
  prompt, read afresh for each recording (as the chat reads them for each
  message), so a product added a moment ago is heard. `GET /v1/voice/names`
  and Settings › Voice › Hearing › *Names I listen for* (phone and web)
  show them as the person may see them (the team to those who manage it,
  the riders to those who handle orders; up to 60 of each, with how many
  more).
- **Phone and web**: the list says *2 of 3*; the first's line on the
  phone's quiet line is captioned *From one voice note*; a voice note's
  page lists *N things in this voice note*, this one marked, the others
  opening.
- **Not done yet, or simpler than drawn:**
  - A figure said with no "naira" or "k" waited for a tap: since VF9
    (§37) the one figure said is the amount.
  - Change the words on one thing reads that one again, not the whole
    recording (kept in V3, below).
  - Yoruba, Hausa and Igbo numbers wait for native speakers (§15).

**V3, as built (6 December 2026).**

- **Staff in the app (D11).** Everyone sees their own commands; those
  who may check the records (`audit.read`) or manage the business
  (`member.manage`) see everyone's and play them. Only **who said it, or
  who manages the business**, answers, sends, keeps, changes, makes
  something of or undoes one: anyone else gets 403 (`voiceSortable`,
  `voiceMakeFromNote`), and each command says so as `can_sort`. Undo also
  needs the right to make that kind of record: a sale or stock change
  `table.edit`, money, a debt, a payment received or an invoice
  `invoice.manage`, so a cashier undoes their sale but not money spent;
  `can_undo` is false otherwise. Deleting a note or a recording stays
  with who said it or who manages the business (404 to others, as
  before). On the phone and the web someone else's command shows its
  words, what it came to and its recording, with "Bola said it: only they,
  or who manages the business, can change or undo it." in place of its
  buttons; Send the messages lists only the ones the person may send.
- **One WhatsApp reply for several things** (`voiceTellParts`). The
  things in one voice note are read in order without a message each;
  then one message lists them, *3 things in your voice note:* and a line
  each, numbered as said, with a list (*Undo or send*) holding each one's
  *Undo 1*, *Send 2*, *Don't send 2* or *Nothing to do 3* (ten rows at
  most; the rest are undone in Voice). A thing that asks something says
  *asked below* and is asked after, in its own message (*2 of 3: …*), so a
  reply quoting it answers it. A tap answers with that thing's own line,
  as before. A part read again later (answered, changed) is told alone.
- **Change the words on one thing** reads that one again, as typed, not
  the whole recording: the others may already be recorded, and reading
  them again would record them twice. The sheet says so: *Only this one
  is read again; the others stay as they are.*
- **Settings › Voice › Hearing › Languages** (phone and web, owner):
  each language with its state (*Ready* when its words are checked,
  *Beta: more waits for you to check* until then; Pidgin says *Beta: a
  sale is recorded at once, as in English*), English and the
  operator's always on, the others switched on or off; *I answer in*, the
  business's language (each person can still choose their own in their
  chat). It is `GET`/`PUT /v1/languages`. (Its *Voice notes on WhatsApp*
  switch is gone: voice notes follow Settings › Voice.)
- **Not done yet:** Yoruba, Hausa and Igbo numbers wait for native
  speakers (§15).

## 28. Review of V1–V3: fixes, as built

A review of V1 to V3 found gaps on the server, the phone and the web. All
of them are fixed as below, each with a test; what is not done is said at
the end.

**What the app and the server agree.**
- An upload names the business it was recorded in (`tenant_id`). A
  recording for another business is refused with 409 `other_business`
  and nothing is stored; the app keeps it for that business and sends it
  when that business is open again, never to another one. The web sends
  `channel=web`.
- The app drops a waiting recording only when it is refused for good
  (400, 413, 415). Anything else, a 401 included, keeps it and tries
  again later, waiting longer each time.
- A recording is 60 seconds at most everywhere. The server measures the
  length itself (Ogg, M4A/MP4 and WebM); what the app says is only a
  hint. A recording it cannot measure is refused with 400.
- `GET /v1/voice/settings` says whether a speech service is set up
  (`available`) and whether this person may open Languages
  (`can_languages`). The month's use (`month`) is only for those who
  manage the business. A `PUT` changes only the fields it sends. The
  microphone shows only when voice is on and available, and the
  Languages row only with `can_languages`.
- Each part of a recording with several things carries the whole
  recording's words (`all_words`), shown as "All that was said".
- `POST …/seen` needs `can_sort`. `POST …/links` joins a note to a
  customer or product by hand, or unjoins it; one joined by hand stays
  when the words are changed. Lists page back with
  `before=` and show "Show older". `?ids=` also serves a command the
  person may only hear (a record they may see), with no buttons.

**Server.**
- **Own WhatsApp app.** A voice note to a business's own WhatsApp
  number, and its buttons and replies, are read with the same capped
  rights as typed messages there. Forwarded voice notes are never
  recorded at once.
- **Answer by voice.** The server checks that the person may answer
  before the answer is put in words. The answer's seconds count in the
  allowance, and answers are rate-limited like recordings.
- **Hearing.** Hearing rules follow the kind of record. A recording with
  several things plays only to whoever said it and to those who see
  everyone's.
- **Customer names.** The names a "Who is …?" question offers are shown
  only to those who may see the customer book.
- **Sealed.** What a command came to (its line, why it waits, its
  question and the choices) is sealed like its words, and so are the
  whole recording's words. Commands kept before this change are marked
  `unsealed` and sealed by the sweep a few hundred at a time
  (`taskiem_voice_unsealed`).
- **Sorting someone else's command** reads it as the person who said it,
  with their rights. The sorter is kept in `sorted_by`, and a speaker
  who has left gives 409.
- **Change the words, or "Nothing to do"** on something held or ready to
  pay undoes what was made first (the invoice is voided, the payment
  cancelled), or refuses and changes nothing.
- **Undo of a payment of debts** is refused, and `can_undo` is false,
  once the credit it left has paid another debt (the customer's own, or
  a sibling's) or a cash sale's takings were changed. **Debts and debt
  payments said by voice** ("Ada owes 500", "Ada paid 6,000 cash") are
  now recorded at once: the chat's own "Reply yes or cancel" counts as
  the read-back the voice reader says Yes to. Before, they stayed
  unsorted with a vague question.
- **WhatsApp answer buttons** pin the choice they answer
  (`vc:a:<id>:<i>:<pin>`). A tap on a question that has changed since,
  or on an older button without a pin, says "That question changed" and
  does nothing.
- **Sending held messages** claims the command (`sending`) in one
  statement, so two Sends never send twice. A reading keeps what it came
  to only while it still holds the command (`claim`). Each command has
  its own time limit, and a request the client gave up on still
  finishes.
- **Numbers.** Answers keep amounts said in words. "one point five k" is
  ₦1,500. "two fifty k" is ₦250,000. "one, two, three, four bags" stays
  a list, and "five thousand thousand" is never 6,000.
- **What is kept.** "Sales by voice today" leaves out undone sales. A
  recording is kept while any of its things waits or is being read, and
  one of them sorted keeps it for its full keeping time from then. The
  same id sent again stores no second file, and another person's id is
  refused. "Just keep it" claims the command like the other buttons.
  Deleting a part renumbers the rest.
- **The allowance** counts days and months in Lagos time. Its check and
  its count are one step. Recordings over it are kept but capped at 200 a
  day per business, then refused with 429 `voice_limit`. The figure in
  Settings counts the same seconds. The "to sort" counts include only
  what the person may sort.
- **WhatsApp replies.**
  - Undo is offered only where it would work.
  - Buttons and quoted replies answer the command in its own business.
  - A reply quoting a question already sorted goes on as a message.
  - The gathered reply fits WhatsApp's 1,024 characters, keeps each
    Send and Don't send together, and never cuts a figure on a button.
  - Outside the 24 hours, the bell says what WhatsApp could not
    (`untold_at`).
- **Notes search** looks through all the notes, not only the newest
  500.
- **Evening reminder.** A business with no shop page yet now gets its
  reminder after the usual evening hour. Before, the sweep failed for it
  every time.

**Phone.**
- **Waiting recordings.** They are kept for their own business, sent
  when the app opens or comes back and when the network returns, and
  retried with growing waits. They are never cleared when the local
  store expires or when the server answers 401 to an upload.
- **Up to 200 wait.** Then the mic says "Connect first: 200 recordings
  are waiting". The waiting list has "Try sending now", and Today shows
  "+N waiting to send".
- **Signing out or switching business** with recordings waiting asks
  first, counting every business's. Each business keeps its own
  recordings.
- **Answer by voice** keeps the answer until it is sent and offers "Try
  again".
- **The quiet line's buttons** open the command itself, and its Undo
  undoes.
- **The command page** reloads after every action and after a refusal.
  The list ignores late answers and pages back. Follow-ups stop for a
  missing command and pause in the background.
- **The mic.** It stops and keeps what was said on a call or when the app
  goes to the background. It records while held, and a tap still works.
  A busy mic says so.
- **Notes.** Seen only with `can_sort`, "All that was said", and joining
  a note to a customer or product.
- **Small fixes.** 0:60 is shown as 1:00, and the player deletes its
  temporary file. New pictures: voice-waiting, voice-answer-failed,
  voice-join and voice-settings-staff.

**Web.**
- **Waiting recordings** are kept in the browser (IndexedDB), each for
  its business, with the same drop rule, `channel=web` and 60 seconds
  at most.
- **The mic.** One recording at a time, and tapping again ends it. It
  stops after a short silence, holding works on phones, focus moves to
  Done, and "Listening" is announced once. It is hidden on pages that ask
  for a PIN.
- **Signing out or switching business** with recordings waiting asks
  first.
- **The quiet line.** Up to three lines, with errors kept until
  dismissed. It has Undo, reports each part of a recording, and follows
  each one for two minutes from when its reading started.
- **The voice list** refreshes after a reading, the command page follows
  "Being read", and the list has "Show older".
- **Also on the web:**
  - the first-time note;
  - Seen only with `can_sort`;
  - "All that was said";
  - joining notes;
  - the big-figure form keeps what was typed;
  - deleting part 1 says the recording goes for all its things.
- **Tests.** The accessibility checks cover a command's page and the
  page about voice, and the plain-words test covers `lib/voice.ts`.

**Not done.**
- **Sending while the phone app is closed (§13).** It needs a
  background-work package with its own Android and iOS set-up, which
  cannot be built or checked here (no Android SDK or Xcode). The app
  sends on opening, on coming back and when the network returns. The
  hook for a background task is in `voice_background.dart`
  (`voiceSendKept`).
- **A session that ends** (signed out by the server, not one upload's
  401) still clears what is kept on the phone, waiting recordings
  included, as it always has for privacy. Signing out by hand asks first.

## 29. V4: schools (drawings for review)

Drawn on 6 December 2026 for the founder's review: eleven phone screens in
the app's calm look, light and dark ([`voice/`](voice/): `v4-1`, `v4-2`,
`v4-3`; drawn by `voice/mock.py`, parts 9 to 11). The web has the same
pages: the mic in its bar, Read the scores on a subject's page.

![The bursar: School, cash and a reminder, who owes, the reminder](voice/v4-1-light.png)

1. **School with the microphone** in the bar (School in Orders' place).
   One voice note gives two quiet lines: *Cash ₦120,000 from Ada Obi:
   waits for Mrs Bello to approve* and *Reminder to the Okafors ready, not
   sent*. Needs you holds both.
2. **The voice note and its two things.**
   - The cash payment is recorded at once, but **waits for a second
     person**, as typed cash does today. Its receipt goes when it is
     approved.
   - The reminder is **held for Send**, as every message is.
   - The students and families are found by name in the school's own
     record, not the invoice book.
3. **"Who still owes in JSS2?"** is answered on its own page: the total,
   how many students and how many are overdue, those owing the most, and
   *See all 9 in Debtors*. Nothing is sent when you ask.
4. **The reminder held**: to the family's guardian, the children and what
   they owe, the message as it will go, then Send, Don't send or Change it.

![A teacher's scores: Read the scores, the register filling, Look at these, In](voice/v4-2-light.png)

5. **A subject's page** for its teacher. Each assessment shows whether its
   scores are in, from a sheet or none yet. *Read CA2 aloud* says how to
   read: a name, then a score, and "absent" for one who missed it.
   **Read the scores** sits beside Upload a sheet.
6. **Reading down the register.**
   - The register fills as the teacher speaks: each name matched to the
     class's students, each score with what was heard, and the next one
     to say.
   - A sheet at the foot shows the sound and the last words, with Pause
     and Done.
   - It is **saved as a draft as it goes**, so nothing is lost if it
     stops.
7. **Look at these, then Submit.**
   - A score over the column's top mark is asked: *Bola Ade: 12?*, with
     the taps 1.2, 10 and Type it.
   - A name not in the class is asked: *"Chinedu": not in SS 1 Science*,
     offering the student not yet said, or Not in this class.
   - **Submit** waits until both are settled. It is the only thing that
     puts the scores in, as an uploaded sheet does.
   - *Read on from a name* goes on from a student; *Play it* plays the
     recording.
8. **In.** CA2 shows *4 of 4 · read aloud*. The reading is kept under
   Uploads with who, when, its length and Play, as a sheet is, and can be
   undone as an upload is.

![The head: approve by voice opens the check; names](voice/v4-3-light.png)

9. **The head says "approve JSS 1 results".** JSS 1 has two classes
   ready, so the line says *2 classes to check first*, and Results opens
   on To check. Publishing stays its button, naming the classes.
10. **The class opens to check**, with a note of what was said. *Approve
    JSS 1A* is the button. **Approving and publishing are never done by
    voice alone.** "How did JSS 1 do?" is answered as any question is.
11. **Names I listen for.**
    - The school's words are sent with each recording: the assessments,
      the classes and the fee names.
    - **Students' and families' names are never sent** (they are
      children's). They are matched on our side, after the words come
      back: to the class register for scores, to the school's students
      for fees.
    - Scores are read as said ("seven and a half", "ten over ten",
      "absent"), and one over the column's top mark is asked.

**Questions for the founder.**
- **Who may read scores aloud.** Read the scores is offered to whoever may
  upload that subject's sheet (its teacher, results staff), only while
  sheets are open. Is that right?
- **Submit as an upload.** Submitted scores count as an upload of that one
  assessment. A sheet sent later for the same assessment replaces them, as
  sheets replace each other. Is that right?
- **Submit and what is in doubt.** Submit waits until every score in doubt
  is settled. The alternative is to submit the sure ones and keep the rest
  in the draft.
- **The bursar's words** ("who owes in JSS2", "Ada Obi's balance",
  "remind the Okafors", "cash … for school fees") are built for typing in
  the chat and for voice together, as schools-in-the-chat.md asks.

## 30. V4: schools, as built

Built on 6 December 2026 as drawn in §29. The founder said yes to all four
questions:
- Read the scores is offered to whoever may upload that subject's sheet,
  only while sheets are open.
- Submitted scores count as an upload of that one assessment.
- Submit waits until every doubt is settled.
- The bursar's words work typed in the chat and by voice alike.

**Reading scores aloud** (server: `engine/schools/readings*.go`,
`api/schools_readings.go`, migration `01260_school_readings.sql`).
- A reading is a draft per teacher, subject and assessment
  (`/v1/schools/results/…/readings`). It is sent in parts of at most 60
  seconds. The phone and web cut a part at a pause after 8 seconds, or at
  55. Parts are sent in order, kept on the device until they arrive, and
  retried.
- Names are matched to the class register on our side, never sent to the
  speech service. The service is sent only the school's words
  (`schoolSpeechHints`).
- Doubts are a score over the column's top mark (`max-<student>`, with
  the taps "1.2", "10" and Type it) and a name not in the class (`n1`, …).
  Submit is refused while either remains. Any row can be typed, marked
  absent or cleared by tapping.
- Submit replaces only that assessment's scores (not the whole sheet, as
  a sheet upload does). It records an upload of kind `voice`, with its
  `reading_id` and length, shown under Uploads with Play. It can be
  undone as an upload is. A subject's sheet now lists its `assessments`:
  how many scores are in, out of how many, from a sheet or read aloud,
  and when.
- Audio is kept as voice recordings are, and dropped by the same sweep
  (`taskiem_school_reading_audio_due`). The seconds count towards the
  monthly voice allowance.

**The bursar's and the head's words** (`api/chat_school_words.go`).
These work typed in the chat (WhatsApp, Telegram, the app) and by voice:
- Who owes, for a class, a level or the school.
- A student's balance. When two students share a name, typed gets a
  numbered list and voice asks "Which Ada Obi?" with taps.
- Today's collections.
- Remind a family, a student or a class. This is read back, or held for
  Send by voice, with the `reminder` object: who it goes to, the guardian
  and how they are reached, the children, what is owed, and the message.
- Cash or a transfer for school fees. This is recorded at once by voice
  (`made_kind` `school_payment`). At or over the cash limit, it waits for
  the approver (`approver` on pending postings, in both
  `/v1/schools/payments` and `/v1/schools/approvals`).
- The head's results words. These **never approve or publish**: they
  open Results on To check, or the class.
- "How did JSS 1 do?" is answered with each class's average and the
  subject most failed.

Voice answers carry `see` (`school_debtors`, `school_student`,
`school_payments`, `school_results`) and `see_query`. On a school's Names
page, the school's words are marked as sent, and students' and families'
names as never sent.

**Different from the drawings, and why.**
- A level's `see_query` is `level=<name>`, because a level is several
  classes.
- Undo of a voice cash payment works only while it waits for approval. It
  withdraws the request ("Withdrawn: undone by voice"). Once posted, it is
  corrected as typed cash is.
- Until a reminder is sent, its message shows "(their fees page link)",
  because the link is made when it is sent. When more than one family is
  reminded, `families` says how many. The guardian and message shown are
  the first family's.
- Saying "remind" again on the same day reads back the next rung, never
  past the one for the days the family is late. Tapping Send twice sends
  once.
- Every part of a reading is sent, even one that sounds silent, because a
  teacher who reads softly could otherwise lose scores.
- The reading page's "last heard" row is worked out on the phone and web
  from the parts. The server does not send it.

**Put right after review (7 December 2026).**
- Debtors by level: `GET /v1/schools/debtors?level=JSS 2` lists every
  arm of the level (JSS 2A, 2B…). The voice answer's `see_query` stays
  `level=<name>`.
- Undo of a reading checks, as Submit does, that the person may still
  upload the subject's sheet.
- Upload rows of a reading carry `playable` (true only for its reader,
  and those who set results up or approve them, while the sound is kept)
  and `can_undo` (sheets open, no score changed since, the person may
  still change it). Play and Undo show only when true.
- Cash read back in the chat says it waits for the approver when the
  amount, with what was entered for the student without a second person,
  reaches the limit: as posting weighs it (`CashWaits`).

**Phone, put right after review (7 December 2026).**
- A voice answer on a level opens Debtors filtered by it (`level=`), the
  level shown as the chosen pill.
- An upload row shows Play only when `playable`, and Undo (asked first)
  while `can_undo`, even long after Submit.
- The class opened by the head's words says "You said “…”" over it.

**Not built yet.**
- Spoken corrections inside a reading ("no, Bola eight", "clear Tunde"):
  built in VF9 (§37).
- Yoruba, Hausa and Igbo words for the school answers are English drafts,
  marked unreviewed. Pidgin is a real draft.
- The browser tests stand in for the speech service. Readings are tested
  end to end on the server (`api/schools_readings_test.go`).

## 31. V5: typing by voice (drawings for review)

Drawn on 6 December 2026 for the founder's review: nine phone screens,
light and dark ([`voice/`](voice/): `v5-1`, `v5-2`; drawn by
`voice/mock.py`, parts 12 and 13). The web has the same microphone in the
corner of its long boxes. This is §11 drawn: the words go into the box and
nothing more. Nothing is read as an action, nothing is recorded, and the
recording is not kept.

![A report card comment: the microphone, listening, the words in, over the limit](voice/v5-1-light.png)

1. **The microphone sits in the box**, at its bottom-right corner, in the
   class teacher's comment first. A line under the box says how: tap and
   say it. "Full stop", "comma" and "new line" become marks.
2. **Listening in the box.**
   - The box turns green and shows the sound, the time out of five
     minutes, and Done.
   - The words go in when you finish, not as you speak, because the
     speech service hears the whole recording at once.
   - Nothing is kept but the words.
3. **The words go in where the cursor is**, briefly marked. A quiet line
   says *Typed by voice · Take it out*. They are then the box's own words,
   changed as typed ones are.
4. **Over the limit.** The words go in whole, as a paste does. The count
   turns red and says how many are over, and Save waits until it is
   shortened. No words are cut without asking.

![Head's comments, every long box, chats, no network, settings](voice/v5-2-light.png)

5. **Head's comments down the class.**
   - Each student's box has the microphone.
   - *Next: Chidinma* moves on, and *Use the template* keeps the
     template.
   - Saying it, tapping Next and saying the next one is the whole loop.
6. **Every long box.**
   - Comments and notes: report cards, a student, an order, a customer.
   - Descriptions: a product, a service, the business.
   - Reasons and messages: send back, decline, a reminder's words, a
     broadcast.
   - Short boxes (a name, an amount, a phone number) keep only the
     keyboard.
7. **Chats keep the voice note.** The composer's microphone still sends
   your voice, with its words under it. Typing by voice is not added to
   chats.
8. **No network.** Typing by voice needs it. The keyboard's own microphone
   still works without it, in English.
9. **Settings › Voice.**
   - Typing by voice can be turned on or off for yourself.
   - It listens in the app's language: Pidgin, Yorùbá, Hausa and Igbo are
     beta.
   - It says what is kept: only the words you keep in the box.
   - Its minutes count in the month's voice allowance, as D14 already
     decided.
   - Voice off for the business turns it off too.

**Questions for the founder.**
- **Which boxes.** Every box of three lines or more (comments, notes,
  descriptions, reasons, messages), and no short boxes. Is that right?
- **Chats.** Chats keep the microphone for voice notes, with no typing by
  voice. The alternative is to type by voice when words are already in
  the composer.
- **Over the limit.** The words go in whole and you shorten them, as with
  a paste. The alternative is to put in what fits and offer the rest to
  copy.

## 32. V5: typing by voice, as built

Built on 7 December 2026 from §31. The founder said yes to all three
suggestions:
- **Which boxes:** three lines or more, or a limit of 200 characters or
  more. Short boxes keep only the keyboard.
- **Chats:** chats keep the voice note.
- **Over the limit:** the words go in whole, with a red count.

**Server** (`api/voice_type.go`, `engine/voice/marks.go`).
- `POST /v1/voice/type` takes the raw recording (m4a, webm, ogg or mp3),
  up to 5 minutes and 8 MiB. It answers `{"text", "seconds"}`.
- Nothing is kept: no audio, no voice command, nothing read as an action.
- The speech service gets the same names prompt as voice commands, and
  the school's words for a school.
- Spoken marks become marks: full stop, comma, question mark and
  exclamation mark always; period, colon, new line (newline) and new
  paragraph only at the end of a phrase (the founder's decision, V5
  review 8), so "the school period ends at two" stays words. The end of a
  phrase: nothing follows; or punctuation (`, . ; : ! ?`); or another
  spoken mark that is itself a mark (decided from the last backwards); or
  a word starting with a capital, other than "I", "I'm", "I'll", "I've",
  "I'd". Digits are not capitals. Spacing is fixed and a capital follows
  the end of a sentence. The web's own reading of marks follows the same
  rule.
- The seconds are counted in the allowance's hold before the words are
  asked for, so two recordings sent at once cannot both pass the month
  (V5 review 4); the count is taken back when the speech service gives
  no answer.
- The seconds count in the person's day and the business's month (D14),
  as answers do, through a `voice_answers_heard` row. When over either,
  nothing is heard and the answer is a 429 with words to show.
- Errors carry `code` and `message`: `voice_off`, `unavailable`,
  `over_day`, `over_month`, `nothing_heard`, `too_long`,
  `length_unknown`, `too_large`, `not_audio`, `no_answer`.

**Phone and web.**
- The rule lives in the shared box: `TkTextBox`, and the web's
  `VoiceTextarea`, used on 35 pages. A box only shows the microphone when
  voice is on and available for the business and the person's own
  setting is on (kept on the device).
- Words boxes only. Digits, money, secrets and phone numbers never get
  the microphone. Neither do chat composers, the code scanner's box,
  credentials and technical boxes, or lists of identifiers.
- Listening happens in the box, up to 5:00, with Done and Cancel. When
  the network or the speech service fails, the recording is kept in the
  box, with Try again and Throw it away.
- The words go in at the cursor, briefly marked, with *Typed by voice ·
  Take it out* under the box. That line sits under the box, not at the
  foot of the screen, where the keyboard would hide it.
- Over the limit: the box and its count turn red, and a line says "N
  over: shorten it to save". On the web, Save waits on the class
  teacher's comment, the class records and Head's comments; on the
  phone, on every page (below).
- Every error is shown in words, using the server's message where it
  sends one.
- Settings › Voice has a "Typing by voice" section as drawn.

**Head's comments, one student at a time** (drawing 5, built on 7
December 2026, phone and web).
- The students are rows: the name, the head's comment (or, in grey,
  "from the template when you approve"), the average on the right.
- One student is open at a time as the box, with the microphone: "Name ·
  average", the count, and the class teacher's comment under it. The
  first opened is the first student with no comment typed; tapping a row
  opens it.
- Under the box: *Use the template* (shown when there is one) clears the
  student's comment so the template fills it on approve, and moves on;
  *Next: Chidinma* opens the next student's box, focused. On the last
  student, *Done* closes the box.
- Saying it, tapping Next and saying the next one is the whole loop. Next
  never starts the microphone by itself: it is tapped for each student.
- What was typed stays across opening and closing, and the search; Save
  counts the changes and waits while one is over 500.

**Phone, put right after review (7 December 2026).**
- Save waits in the kit, on every screen: a box tells its page's boxes
  (`TkBoxes`) it is over or listening. `TkCta`, a sheet's button and a
  primary button wait by themselves; any other Save is wrapped
  (`TkBoxesWait`). `test/boxes_wait_list_test.dart` walks every long box.
- Save tapped while a box listens finishes it first: the words go in,
  then it saves (unless they took it over).
- One box at a time: starting a microphone finishes any other; the other
  microphones are hidden while one listens.
- Head's comments: Next (or a row) while the box listens finishes it
  first; the words stay with that student. Words still being written when
  a box goes still go in.
- Failures: `length_unknown` is "Not read", `too_large` "Too big".
- No microphone on a thing's name, a scanned code, or a kind's choices.

**Not built yet.**
- **Other web pages.** Their Save does not wait when a box is over its
  limit; the server refuses the save instead.

## 33. V6: riders by voice (drawings for review)

Drawn on 7 December 2026 for the founder's review: nine phone screens,
light and dark ([`voice/`](voice/): `v6-1`, `v6-2`; drawn by
`voice/mock.py`, parts 14 and 15). This is §9.3 drawn. A rider's own update
goes through at once, as their tap does (D12): "picked up", "I'm on my
way", "I'm at the door", "delivered", "customer not home". The customer is
told as when the rider taps it. The steps are the ones riders already
have (chat-riders.md, "The delivery").

![A rider's Deliveries, one delivery, a photo needed, which one](voice/v6-1-light.png)

1. **A rider's Deliveries** has the microphone in the bar (Deliveries in
   Orders' place). One voice note gives a quiet line: *TK-A1B2C3 delivered
   · Ngozi told*.
2. **One delivery.** The steps (Accepted, Picked up, At the door,
   Delivered), the pickup, the drop with the customer while it is held,
   cash to collect, and what was said, each with when and who was told.
3. **"delivered" when the business asks for a photo.** The step waits for
   the photo: *Take the photo* opens the camera, and it is done once the
   photo is taken. Voice never skips proof.
4. **"delivered" with two at the door** asks *Which one?*, with a tap for
   each. Saying the reference ("delivered Q7R8"), the area ("the Yaba
   one") or the business skips the question. With one held at that step,
   it is that one.

![Customer not home, cash, WhatsApp, the business's order, names](voice/v6-2-light.png)

5. **"customer not home"** is a new word. It tells the customer ("Your
   rider is at your door and could not reach you") and the business. The
   delivery stays at the door.
6. **Cash.** "delivered, collected eighteen thousand five hundred" records
   the cash at once when it is what is due. A different figure is asked:
   *₦15,000 cash?* with *all of it*, *short* and *Type it*.
7. **On WhatsApp, without the app.** A rider who works only from WhatsApp
   sends a voice note to the business's number. It is read as their step
   words (Pidgin too: "I don pick am", "I don deliver am"). The reply says
   what was done and who was told.
8. **The business's order** says *delivered 11:44 · said by voice*, with
   Play and the lines the rider said. The rider's voice is kept for the
   keeping time, as every voice command is.
9. **Names for a rider.** The speech service is sent the businesses the
   rider delivers for, the references they hold, the areas and the step
   words. **Customers' names are never sent**: they are matched to the
   deliveries held, after the words come back.

**Questions for the founder.**
- **Undo.** A rider's step tells the customer at once, so there is no
  Undo. "Wrong one?" (in the app, or WRONG on WhatsApp) tells the business,
  which puts it right. The alternative is to hold the customer's message
  for 30 seconds with an Undo.
- **Customer not home.** It tells the customer and the business. The
  alternative is to tell the business only.
- **Cash.** Cash that matches what is due is recorded at once, and a
  different figure is asked. The alternative is cash by tap only.
- **WhatsApp riders.** Riders without the app can send their steps as
  voice notes. The alternative is the app only, for now.

## 34. V6: riders by voice, as built

Built on 7 December 2026 from §33. The founder said yes to all four
suggestions: no Undo (Wrong one? instead), customer not home tells both,
cash recorded only when it matches what is due, and WhatsApp riders.

**Server** (`api/voice_riders.go`, `engine/dispatch/said.go`, migration
01270).
- **Who is heard.**
  - A rider business's own microphone (the app and the web).
  - A WhatsApp voice note from a legacy rider, or from a rider business's
    owner, to a business's number. It is read against that rider's
    deliveries for that business.
- **Words read**, in English and Pidgin: picked up, on my way, at the
  door, delivered, not home, and accept and can't for an offer.
- **Every step goes through the tap's own path** (`riderStepTx`). The
  customer's messages, both sides' cards and the diary lines are the
  same as a tap's.
- **Which one.** A reference (whole, its tail or spelled), an area or a
  business picks the delivery. Otherwise the only one held at that step.
  Two or more give *Which one?* (`ask` `delivery`) with a tap each and
  Neither.
- **A "delivered" that needs a photo** waits as `needs_photo`. The
  existing photo upload completes it, with any cash that was said.
- **Cash.**
  - Said as what is due: recorded at once.
  - Any other figure: asked (`ask` `cash`) with *all of it*, *short* and
    *Type it*.
  - Short cash is never recorded. The business is told. Until it records
    the cash, a photo or a tapped Cash received is refused (409), so the
    whole is never recorded for what was short; the whole amount said, or
    Wrong one?, lifts that.
- **A step said not to have happened** ("I have not picked up", "not at
  the door yet", "I no fit deliver am") moves nothing and tells nobody.
- **Could not deliver** is never marked by the words: the answer names the
  delivery and asks for the tap that says why.
- **A customer's message that was refused** (too many to one number) is
  said, "Halima was not told", in place of "Halima told".
- **Customer not home** tells the customer and the business, and the
  delivery stays at the door. It is also a tap: `POST
  /v1/trade-orders/{id}/not_home`. Said again within the
  ten minutes, the answer says they were told already and nothing was sent.
- **No Undo.** `POST /v1/voice/commands/{id}/wrong` (within 24 hours in
  the app), or WRONG on WhatsApp (within 30 minutes), tells the business.
  Nothing is reversed.
- **What was said** is kept on the business's delivery (`delivery_said`,
  the words sealed). The business's order shows the words and "said by
  voice" on its card.
- **No Play for the business.** A rider business's recording stays in
  that business, and a WhatsApp rider's voice note is not kept, so the
  business never plays a rider's recording (`playable` is false).
- **Counting.** A WhatsApp rider's voice notes count in the business's
  voice allowance.
- **Names** send rider words (`rider_words`): the businesses, references,
  areas and step words. Customers' names are never sent
  (`customers_never_sent`).

**Phone and web.**
- **The phone's bar.** A business that delivers has *Deliveries* in
  Orders' place, beside the microphone. The web keeps its microphone in
  the top bar.
- **The Deliveries list**: Held, Offered and Done today, with rider
  questions answered in place.
- **One delivery**:
  - its steps, the pickup, and the drop with Call while it is held;
  - the cash to collect, and what was said, each line with *Wrong one?*;
  - the next step as the button, *Customer not home*, and the photo
    sheet for a "delivered" said by voice.
- **Quiet lines** show *Wrong one?* where Undo would be, and *Take the
  photo* for one waiting.
- **The business's order** shows "said by voice" and the rider's lines.
- **The Names page** shows the rider words.

**Different from the drawings.**
- *Can't deliver* shows only on an offered delivery. Since VF9 (§37) a
  rider's Can't said or typed also gives back one accepted and not
  picked up; otherwise a held delivery is released by the business.
- The business's order has no Play, as above.
- On the web, the Deliveries list rows do not show the cash or "said by
  voice", because the list does not carry them. The phone reads them.

**Put right after review (7 December 2026; migration 01290).**
- Words are a rider's only when a delivery fits them, or when said on a
  delivery's page or the Deliveries page. Otherwise they are read as
  anything else: "received 20,000 from Chidi" is money.
- Which one: a named area, business or customer is matched against every
  open delivery first. Named but not at a step the word moves from, it is
  still the one (refused in dispatch's words), never an unnamed one. A
  first word names a business only when distinctive (not "the", "mama",
  "my"…, not shared by two). Step words are taken out before matching.
- The customer's name (first name, or name while held) is matched once
  the words come back, one letter off as typing is. It is never sent to
  the speech service. Cash said "from" someone no delivery goes to is not
  a rider's.
- Short said where a photo is asked is told to the business at once; the
  photo then takes the step. Cash said on an order paid already (or paid
  since) is dropped, so the photo goes through.
- A photo waited for on an order no longer the rider's (taken back,
  delivered another way) is closed by the sweep (state `nothing`), and its
  recording keeps to its own time (`taskiem_voice_photo_stale`,
  `taskiem_voice_recordings_due`).
- A *Which one?* answer keeps the cash and short said; only the cash
  question's answer replaces them.
- A WhatsApp note for another business's delivery (Taskiem's own number)
  checks that business's voice, allowance and language, and counts there.
- A dispatch company's own rider's on my way, not home and short are
  carried to the business behind it, so that business and its customer
  are told, as their taps are.
- Said lines carry `told` (who was told, "" if nobody). Trade orders, the
  list and one, carry the cash to collect (`cash_kobo`) and `needs_photo`
  with `needs_photo_command` while a photo is waited for, whatever the
  status.

**Phone, put right after review (7 December 2026).**
- Take the photo is offered whenever the order says `needs_photo`, on the
  Deliveries list and the page, even when only picked up.
- Delivered said with the cash (step `cash`) counts as said by voice.
- A said line shows `told`; the rider's recording is not played there.
- The list's cash comes from `delivery.cash_kobo`, sent from the offer on:
  a rider is told what they will collect before they accept.

**Not built yet.**
- A rider releasing a held delivery themselves: built in VF9 (§37),
  before the pickup.
- Telegram voice notes from riders: tested in VF9 (§37).
- The Yoruba, Hausa and Igbo rider words and replies are English drafts,
  marked unreviewed. Pidgin is a real draft.

## 35. V7: customers and parents by voice (drawings for review)

Drawn on 7 December 2026 for the founder's review: nine phone screens,
light and dark ([`voice/`](voice/): `v7-1`, `v7-2`; drawn by
`voice/mock.py`, parts 16 and 17). This is §9.4, §12 and D24 drawn. A
customer's or parent's voice note never records anything at once: it goes
to the business or school as a typed message does. What is new is that
their own questions ("is my order ready?", "how much do I owe?", "has the
result come out?") are answered at once from their own records, and that
their voice notes are kept to play back (D24). Today a customer's voice
note is put in words and not kept (`customerVoice`,
`api/customer_chat.go`).

![Customers: answered at once, one for the business, an order in her words, settings](voice/v7-1-light.png)

1. **"Is my order ready?"**, in the customer's own app or on WhatsApp, is
   answered at once from their own order: where it is, who has it, what
   was paid, with *Track it*. A line at the top of the thread says once
   that voice notes are kept 30 days.
2. **"How much I owe una?"** is answered from their own invoices with
   *Pay*. A note that is not a question about their own orders or
   invoices ("I go pay Friday") goes to the business, and the customer is
   told so.
3. **The business** sees each note with Play and the words, and how long
   it is kept. An order said by voice waits as a card, *An order in her
   words*, with *Make the order* and *Change it*: nothing is ordered until
   staff confirm it. Questions answered at once show the answer under them.
4. **Settings › Customers' voice notes.** Kept 30 days (the business's own
   keeping time), the notice customers are given, their own questions
   answered at once (on or off), and counted in the month's voice minutes.
   Over the minutes a note is kept but not put in words.

![Parents: the family page, the result, never another child's, WhatsApp, the bursar](voice/v7-2-light.png)

5. **The family page** (`/s/<token>`, schools.md §10, no login) has *Ask
   by voice*. "How much I still owe for Ada" answers ₦45,000, due 15 Dec,
   with *Pay into Ada's account*.
6. **"Has the result come out?"** answers from the published results:
   yes, the average and place, *See Ada's report card*.
7. **Never another child's.** Asked about a child not on the link, it says
   what it can answer and offers *Message the school*. A voice asked on the
   family page is put in words and not kept.
8. **A parent on WhatsApp** to the school's number gets the same answers,
   from that family only, with Ada's account and the family page link. A
   note that is not a question (a plan to pay) goes to the bursar.
9. **The bursar** sees the notes with Play and the words. A promise to pay
   in the parent's words is offered as *Record the promise*, which makes
   the payment plan (schools.md §10) once the bursar taps it.

**Questions for the founder, each with a suggestion.**
- **Answering at once.** Customers' and parents' questions about their own
  orders, invoices, fees and results are answered at once from their
  records, and everything else goes to staff. The alternative is to pass
  every note to staff in words. *Suggested: answer at once, on by default,
  with the business able to turn it off.* Most of these questions are
  what staff answer all day, and the answer only ever uses the asker's own
  records.
- **The family page's microphone.** It has no login, so anyone with the
  link can ask. *Suggested: yes, but only within the link (the children on
  it, its 72 hours), at most 20 questions a day a link, counted in the
  school's voice minutes, and the voice not kept.* The page already shows
  all of this to whoever holds the link; voice adds no reach.
- **Keeping customers' voice notes.** D24 keeps them for the business's
  keeping time. *Suggested: 30 days by default, the same as the business's
  own notes, and the notice said once in the thread ("Voice notes you send
  are kept 30 days so <business> can play them back") and in the
  business's customer notice.* A customer may ask for one to be deleted,
  as for a typed message.
- **Orders and promises by voice.** An order or a promise to pay said by
  voice becomes a card for staff, never an order or a plan on its own.
  *Suggested: yes, staff confirm, as the spec says; the same for Telegram.*
  The alternative of making the order at once would charge a customer for
  something a transcript got wrong.

## 36. V7: customers and parents by voice, as built

The server part of V7 (the four suggestions of §35, all agreed). The
phone and web parts are built against the same shapes.

**What is built.**

1. **Keeping (D24).** A customer's voice note to a business with voice
   on (Languages › voice notes, and Settings › Voice on), on WhatsApp to
   the business's own number or in the customer's own Taskiem app, is
   kept in the business's own private storage, as its own recordings are,
   for the customers' keeping time: `customer_keep_days`, 30 days unless
   the business chooses 90 or 365. Each has a row in `customer_said`
   (migration 01280), tied to the customer message: seconds, state
   (reading, answered, to_business, not_worded, nothing_heard), the
   words and the answer (both sealed under the customer's subject, as the
   message is), the recording's path and keeping time, and what staff made
   of it. In the app the business's copy of the file is the one kept; the
   person keeps their own copy, as for any file. The voice sweep deletes
   recordings past their time, and those whose message is gone (STOP,
   erasure): `taskiem_customer_voice_due()`, a sibling of the reading and
   recording sweeps. Over the month's voice minutes a note is kept and not
   put in words (`not_worded`), so staff still play it; one over a minute
   long the same, and says so (`too_long`); the customer is asked once an
   hour at most to say it in shorter parts or type it
   (`customer.voice.too_long`). When the speech service fails it comes to
   the business with no words, to be played. Voice off: neither kept nor put
   in words; on WhatsApp the thread says a voice note was sent, and the
   customer is asked to type it. Staff play it at
   `GET /v1/customer-chats/{id}/messages/{message}/voice` (the thread's
   access; another business 404); the customer plays their own at
   `GET /v1/me/chats/{id}/messages/{message}/voice`. `DELETE` on either
   deletes the recording (the customer's deletes both copies); the words
   stay. Message JSON gains `voice` {seconds, words, state, kept_until,
   playable, answered} (and `quiet` in the customer's copy).
2. **The notice.** The first voice note kept in a thread brings, once,
   "Voice notes you send are kept 30 days so <business> can play them
   back." (`customer.voice.notice`, English and Pidgin, Yoruba, Hausa and
   Igbo drafts unreviewed): on WhatsApp as a message from the business; in
   the app as `voice_notice` on the chat. The business's notice to its
   customers when a chat starts in the app says the same where it keeps
   them.
3. **Answered at once.** A customer's words (a voice note's, or typed:
   it is the same cheap reader, behind the same setting) asking about
   their own order ("is my order ready", "where is my order/delivery",
   "my order don ready?") or what they owe ("what do I owe", "how much I
   owe una", "my invoice") are answered at once from their own records
   with the business only (orders by their subject or, in the app, their
   person; invoices by their subject): the latest order's reference,
   state, where it goes, total and paid, and its page; or what they owe,
   each invoice and its pay page. On WhatsApp as a message; in the app as
   an `answer` card (title, lines, url, label). Pidgin is answered in
   Pidgin. Words that want to cancel, complain, ask for money back, or say
   they paid or do not owe are never answered so, a parent's the same: they
   come to the business (`customerForStaff`). Nothing found, or anything
   else: it comes to the business, and
   the app shows the quiet line "Sent to <business>: they answer this one
   themselves." (never a WhatsApp message). `customers.answer_at_once` in
   GET/PUT /v1/voice/settings, on by default.
4. **An order in their words.** The existing order reading (order
   drafts, phase 2) reads a voice note's words as it reads typed words; the
   draft it makes is shown on the message as `suggested_order`, and Make
   the order (`POST …/messages/{message}/make_order`) confirms that draft
   through the same path as Confirm. Nothing is ordered without the tap.
5. **Parents.** A guardian is known by the thread's subject (their
   phone's), matched to `school_guardians`. "How much I still owe for
   Ada", "has Ada result come out", "when do I pay" are answered from that
   family's children only (`schools.ReadFamilyAsk`, the same reader as the
   family page); a child's name not in the family is answered "I can
   answer about Ada and Tolu. For anything else, ask the school." A
   promise to pay ("I go pay half Friday, the rest next week") becomes
   `suggested_plan` on the message; Record the promise
   (`…/record_plan`, school.approve, by a person) requests the plan for
   the family and approves it, as the bursar would, and tells the family.
   A parent's words are never read as a shop order. An unknown phone comes
   to staff.
6. **The family page.** /s/{token} has *Ask a question*: a typed box that
   works with no script, and *Ask by voice* (family-ask.js records up to a
   minute and posts it to /s/{token}/ask?voice=1), hidden without script,
   with voice off, or past the school's minutes. Answers come from the
   link's own data only (each child's open fees by term with the due date
   and the pay action, results out or not with average and place as the
   page shows them and the card's link). 20 questions a day a link,
   typed and spoken together. The page allows the microphone on itself
   alone (Permissions-Policy). The recording is cleared after use; neither
   it nor the words are logged or stored.
7. **Counted.** Every note put in words, and every question asked by
   voice on a family page, counts its seconds in the business's month
   (`voice_answers_heard`, its user now nullable for those who are not
   members).
8. **Names prompt.** The speech service is told the business's product
   and service names and the customer's own order references; for a
   parent, their own children's first names. Never another customer's.

**Decisions, and why.**

- **How the family page reaches transcription.** The public process gets
  the speech service in-process (the same TASKIEM_TRANSCRIBE_* settings
  as the API, through the egress guard to its one host) and one more
  narrow database function, `taskiem_public_school_family_voice`, which
  checks a question (expired, voice off, over the month, 20 today) and
  counts it. The answer is made in the public process from what the page
  already reads. The alternative, sending the audio to the API through the
  inbox, does not work: the inbox is one-way and drained every few
  seconds, and the parent waits for an answer. The public role gains no
  read of the school's records beyond its own link.
- **The month's limit on the family page.** The limit comes from the
  plan, which SQL cannot read, so the school's minutes are copied onto
  each link when it is minted (`school_family_links.voice_minutes`; NULL:
  no voice on that link). A plan change reaches links minted after it.
- **00411 changed for voice notes only.** 00411 says customer media on
  an own number is not kept. A customer's voice note is now kept, for the
  customers' keeping time, where the business has voice on: staff need to
  play what a transcript may have got wrong (an amount, a name, an
  address), the founder agreed to keep them (D24, §35), and the customer
  is told once. Photos and files sent on WhatsApp are still not kept.
  The migration's header says so; 00411 itself is not edited.
- **A separate keeping time for customers.** The business's own
  recordings default to 90 days; customers' default to 30, as agreed, in
  their own setting (`customers.keep_days`, 30, 90 or 365). Made shorter,
  it moves the time of those still kept; made longer, those keep the time
  their sender was told, and each thread is given the notice again.
- **The notice only when kept.** It is said when a recording is actually
  kept (storage set up), so a business that only puts notes in words is
  not said to keep them.
- **"Nothing owed" only to a known customer.** A customer with no order
  or invoice with the business is not told they owe nothing; the question
  comes to staff, so a stranger (or a parent the school has not matched)
  is never answered from an empty record.
  Orders not paid yet and on no invoice are named with what is left on
  each; one done with no payment recorded leaves the question to staff.
- **A promise needs one child.** A promise names a child, or the family
  has one child owing; otherwise it comes to staff with no card.
- **Words.** The answers and lines speak of the customer without gender
  ("in their words").

**Phone, put right after review (7 December 2026).**
- Make the order sends the `version` shown; a 409 `draft_changed` shows
  its message and reads the thread again.
- Kept as the server sends it: no `kept_until`, or not `playable`, is
  "not kept", with no Play.
- `voice.deleted_by: "customer"` shows "Voice note · recording deleted by
  the customer".

**Not built yet.**

- **Telegram.** Customers do not write to a business on Telegram today
  (customer threads are on the business's own WhatsApp number and in the
  app), so there is nothing to keep there yet; the same code applies when
  that thread exists.
- **The family page link in a parent's WhatsApp answer.** The answer
  gives the figures and the account or pay page; it does not mint a fresh
  family link for each question. Results answered on WhatsApp have no card
  link for the same reason.
- **"Message the school" from a family page answer.** The page has no free
  message form; an answer about another child says "ask the school".
- **Order reading in the app.** A voice note in the app is answered at
  once and kept, but not read as an order: the app has its own shop.

**Review fixes, as built** (V7 review; migration 01300).

- **An app thread follows its person's number (privacy).** An app
  thread's `subject_id` was the subject of the person's phone when the
  thread began; after a number change it stayed on the old number, which
  can be another customer's, or a school's guardian's, now. Answers at
  once, the owed total, the customer card, the invoice card, the promise
  plan, the names prompt and the family match would then read that other
  person's records. Two fixes: a number change now moves the thread's
  `subject_id` with its shown number (and 01300 puts right the threads
  whose number moved before, leaving those marked apart as a phone that
  changed hands); and every reader of an app thread's records looks them
  up by the person's current verified number
  (`taskiem_customer_link_phone`), never by the stored subject. No
  verified number now: nothing is found by number. Old messages still
  open, each sealed under its own subject.
- **Who has it.** An answer about an order out for delivery (accepted,
  picked up, arrived) adds "With <rider's first name>, who is bringing
  it." (`customer.answer.with`).
- **An order before an answer.** On WhatsApp, words that read as an order
  (the business takes orders and they are shaped as one, or name its
  products) are read as an order first; a draft found goes to the
  business with its card and is not answered at once.
- **Make the order on the draft seen.** `suggested_order` carries the
  draft's `version`; `make_order` takes `{"version"}` and answers 409
  `draft_changed` when the draft changed since (without a version, the
  draft is made as it stands).
- **Answers off still reads a promise.** With answering at once off, a
  parent's promise is still shown as `suggested_plan`; nothing is
  answered.
- **Typed questions in the app** are read whether or not the thread
  looked like a question first (the same reader as voice).
- **The family page's Ask by voice** also needs the school's voice notes
  switch on, as every other voice of a business's customers does.
- **Keeping time on the person's copy.** A new customers' keeping time
  rewrites `voice.kept_until` on the person's copy of each app note still
  kept; the sweep (and any delete) sets the person's copy to not
  playable.
- **DELETE on WhatsApp** (the founder's decision). A customer replying
  DELETE deletes the recording of their latest voice note still kept in
  that thread. They are told "Deleted: your voice note of <time> is gone.
  Its words stay as a message." (`customer.voice.deleted`; English and
  Pidgin, Yoruba, Hausa and Igbo drafts unreviewed); the word itself is
  not kept. With nothing kept, DELETE is an ordinary message.
- **Deleted by the customer.** `customer_said.deleted_by` records who
  deleted a recording before its time (`customer`, `business`). The
  staff thread's message and the customer's own copy carry
  `voice.deleted_by`: "customer" (from WhatsApp or the app), "staff", or
  "" (kept, or past its time); the thread shows "recording deleted by the
  customer".
- **A class's marks said by voice** (V4 review 3): a new keeping time
  moves `audio_until` of each reading part still kept, from when it was
  heard.

## 37. Fixes from the December review, as built

The review of the whole voice system (20 December 2026) and its plan are in [the voice fixes build plan](build-plan-voice-fixes.md). Built so far:

**VF1, records go to the right thing (21 December 2026).**
- **A rider's word on a delivery's page** acts on that delivery only. When it is no longer open with them (delivered, taken back, cancelled), nothing moves and they are told "TK-… is no longer open with you: nothing was changed", never another delivery at that step.
- **A name read with the scores that is not in the class** is a doubt, with the classmate it sounds like offered, never that classmate: only filler words ("okay", "next") are let go before a name. Submit waits until it is settled.
- **The bursar's words** find a student among all of the school's, not the first 1,000; two of a name are asked about.
- **A reading that made a record and then failed or asked more** keeps the record with it: Undo is offered, and reading it again (Change the words, an answer) lets the record go first, or refuses when it cannot be undone. A sale is never made twice.

**VF2, the limits hold (21 December 2026).**
- **Deleting a note** no longer gives its minutes back or its place in the day's count: what it used is kept (`voice_deleted_use`).
- **A recording's length** is what a decoder plays: an M4A's sample tables, every link of a chained Ogg; a WebM whose clusters go back in time is refused. Every container is measured, and one that cannot be is refused.
- **A voice note to Taskiem** (WhatsApp, Telegram, the app's and the web's Taskiem chat) counts in the person's day and the business's month, and is refused over either, said in words; Settings › Voice off still turns off voice commands only, the note then read as typed.
- **A record made from a note** is not counted as a voice note.

**VF3, nothing said is lost (21 December 2026).**
- **The server** keeps a recording before it makes its command: a command never stands without its recording, and an upload that fails leaves the phone holding it.
- **A recording Taskiem refuses for good** (too long, its length not readable) stays on the phone with the server's words, in Waiting to send, until the person lets it go; it is said at once, never deleted without a word.
- **On the web**, a recording under way when the session ends is kept and sent once signed in again, and where it was said is where it started.
- **On the phone**, nothing is recorded while the business is not known; recordings are sent in the order said, an answer by voice is kept on a 401 with Try again, a phone that cannot keep recordings says so on each, and score readings are never sent as voice commands.

**VF4, the web's microphone (21 December 2026).**
- **Answer by voice** goes to the command it was started on, and a failed send offers Try again.
- **A recording Taskiem does not take** says why in its words while it waits; the network back sends at once.
- **Leaving** agreed to turns the close-tab warning off for a moment only; a recording under way is warned about.
- **No microphone** while a code, a password or a passkey is asked; the microphone is let go when recording cannot start; the 200 waiting are each person's own.

**VF5, typing by voice and spoken marks (21 December 2026).**
- **A full stop said before "new line"** is kept ("Thanks, Ada. New line." is "Thanks, Ada." and a new line).
- **A new line or new paragraph** said at the start or the end of the words goes in, on the web and the phone.
- **One box at a time**: another box's microphone hides while one listens, and if one starts, the first box's words go into it, never lost.

**VF6, the phone (21 December 2026).**
- **Talk** closes only its own sheet; a page opened over it ends the recording, keeping it.
- **The voice list** shows what each became as soon as it is read.
- **No recording stays** in the phone's temporary folder: swept on opening the app and on sign-out.
- **Switching business** with recordings waiting asks first; they stay with their business.

**VF7, reading and keeping (21 December 2026).**
- **Each thing in one recording** has its own time to be read, so a long one is read to its end.
- **Saving Settings › Voice** moves no recording's keeping time unless the keeping time changed; a recording of several things is kept from the last of them sorted.

**VF8, riders on WhatsApp (21 December 2026).**
- **Which one? and the cash question** come with a button for each answer on WhatsApp ("TK-…", "₦6,500, all of it", "₦5,000, short"); a tap answers them as the app's taps do. On Telegram they are asked in words, as before.

**VF9, gaps built (21 December 2026).**
- **Which did you mean?** "paid Tunde 5,000" (no one said before "paid") asks "Did Tunde pay you, or did you pay Tunde?", a tap each, nothing done until one is tapped (`ask: which`). "You paid Tunde" records money out; an answer in words must say which way it went.
- **Someone new.** A debt for a name not in the book asks "Who is Adaeze? They're not in your customers yet.", the closest names and *Someone new*, which makes them as said, with no phone.
- **Amounts with no "naira" or "k".** The one figure said is the amount when it is ₦50 or more and not a count ("spent four thousand five hundred on diesel" is recorded; "… for 3 generators" waits); two figures still wait.
- **Change the words on one thing** reads that one again: as built in V3, as the founder chose.
- **Spoken corrections in a score reading:** "no, Bola eight", "I mean Bola eight", "clear Tunde".
- **A rider gives back one they took**, before the pickup, by Can't (tapped, typed or said): released, the business alerted, offered on by rotation. After the pickup, refused with what to do. Not for a dispatch company's or linked rider's delivery.
- **Telegram riders' voice notes** are tested end to end.

**Review of VF1 to VF9 (21 December 2026).**
- A rider's typed Can't with more than one delivery asks which, a button each.
- Score readings: "Bola seven, no, eight" scores Bola again; "Clear Tunde, Bola" said last in a part carries Bola on.
- Every part of one recording stays claimed while the first are read.
- A chat voice note's count is given back after a timeout.
- A recording's length is what it plays (Opus packets, AAC samples, fragments included); a WebM or Ogg whose times go back, or of another codec, is refused.
- A record undone where it is kept no longer blocks reading its command again.
- Signing out on the web while recording keeps nothing.

## 38. Paying by voice (24 December 2026)

"Send 2k to @mum" said to the microphone never pays. It prepares the
payment, and the person confirms it with their PIN, fingerprint or passkey,
as any payment. The voice is never the proof.

**One sheet.** What was said opens as one sheet over the page the person is
on: how much, the bank's name for the account, the warnings any payment has
(first payment, a changed account, paid already today), "Heard: “send 2k to
@mum”" with **Change**, and the PIN. The fingerprint is not asked for by
itself: they tap for it. Change opens the usual form filled in, and the
payment said waits until the new one is sent; a bill's Change opens that
bill's page.

**When it opens by itself.** Only when all of these hold; otherwise a quiet
line, "Ready to pay ₦2,000 to Mum", with Pay:
- it is the last thing they said, no more than 30 seconds ago;
- they are still where they said it, the app or tab in front;
- nothing else is open, nothing is being typed, and they are not talking
  again;
- the recording held that one thing, and they may pay (`money.pay`).

**Which account.** With two or more accounts saved for the person and none
hinted, the accounts are asked first ("Which account for @mum?"), a tap
each, or said on the phone; then the sheet.

**Much more than usual.** An amount 5 times or more what the business
usually sends (the middle of its payments of the last 90 days; with fewer
than 5 of them, over its big figure) is said in amber on the sheet: "Much
more than you usually send. Check the amount."

**It waits 1 hour** (`payments.expires_at`). Closed, nothing is sent and it
waits in To sort. After the hour every way to confirm it is refused (409
`ran_out`) and it leaves To sort. Its page and sheet say "This payment ran
out" with **Prepare it again** (`POST /v1/payments/{id}/again`): a new
payment with an hour of its own, the account checked again. The bell says
once that it ran out.

**Never made ready** (`api/voice_pay_words.go`, typed in the chat too): one
said to be sent already (offered as money spent, on Yes), dollars, pounds or
euros, a day to come, two payments that cannot be told apart, or by a role
that may not pay. Each is said in words. On WhatsApp and Telegram a payment
said carries a typed one's warnings, and until when it waits.

**Who.** Staff who may not pay are told that their role cannot. On You there is no
microphone for voice commands: a voice note to the Taskiem chat gives the
chat's Ready to pay card, confirmed there.

**Where.** Server `api/voice_pay.go`; phone `voice/voice_pay.dart`
(`openVoicePay`, `voicePayNow`); web `pages/VoicePay.tsx`, opened from
`voice.tsx`. Tests: `api/voice_pay_sheet_test.go`,
`mobile/test/voice_pay_test.dart`, `web/e2e/voice-pay.spec.ts`.

## 39. Only what is missing (24 December 2026)

"Send 3k to this account number 0123456784", "recharge this MTN phone number
0803 123 4567": what was said is kept, and only the one thing missing or in
doubt is asked. Nothing is ever paid by an answer: the sheet of §38, with
the PIN, is always last.

**The questions**, each its own sheet on the phone, in the payment's own
dialog on the web, and a message with buttons in the Taskiem chat; answered
by a tap, typed or said:
- **How much airtime?** ₦100, ₦200, ₦500, ₦1,000, ₦2,000, Another amount, Say
  the amount (electricity from ₦1,000). For an account, the amount typed or
  said.
- **Which bank?** The banks the number's check digit fits, those paid most
  first, four at most; Another bank; Say the bank.
- **A digit is missing.** "I heard 9 digits. Account numbers have 10.": the
  number to put right, or say again.
- **Check the number.** When the bank says it has no such account, or could
  not be asked and the check digit does not fit the bank. The check digit
  alone never refuses a number the bank accepts: it misses some wrong
  numbers, and some banks (OPay) have no code to check with.

- **Check the phone number.** Airtime and data go to a whole phone number
  only (11 digits, 0803 123 4567); a meter or smartcard the company does not
  have is asked for again. What was said after the number ("… for
  08031234567 500") is the amount.

Two things missing are asked one after the other. An answer that is not one
("the usual one" for a bank) is asked again, with why; so is one that could
not be prepared (more than there is, less than is sold, not whole naira:
`problem`). Another command in the chat lets the question go. An answer goes
in the place of what was missing and the payment is prepared from its parts:
nothing is read again from words put together, and what was heard stays as
it was heard. A button tapped under an earlier question answers nothing.
The questions are the same on You.

**Which bank, exactly.** A bank by its whole name in the payments account's
own list comes before the closest one Taskiem knows ("Sterling Mobile" is not
Sterling Bank). A bank's name in passing ("I don't have access to it"), or
two of them, is no answer. A number saved at two banks is asked about.

**What is it for?** is no longer asked, by voice or in the chat. The payment
forms still show it, and it may be left empty.

**The number in full.** For a number said (an account, or a purchase's phone,
meter or smartcard; not a saved thing's, a rider's or staff's) the payment's `voice.account` has the whole number: large, in
groups, under the bank's name for it, "Check the name and number." Everyone
else, and every list, sees its last four digits as before.

**Save this account?** Once it is paid, the account is offered a name to call
it up by ("Next time, say “send 3k to Bayo”."), saved in a tap
(`voice.save_as`): only to who may manage saved things, and not when it is
saved already. A number already saved is paid as that saved account.

**The model reads before a note is kept.** Words with a number to pay or buy
for (an account, a phone, a meter) that no command was read in are read first
by the chat's model, where the plan and the business have it, the numbers
masked as in the chat: something to do is done as if typed in the chat, with
its tap or PIN; talk, a doubt, or no answer stays a note. Words with no such
number go to voice's own reader ([§48](#48-the-ai-reader-as-built-vt9)), so
the model is asked once. Words that start as a note ("note that …") and
forwarded ones are never sent to it for this.

**Who.** Only an owner pays an account number; staff pay saved accounts.

**Where.** `pay_ask` on the voice command, `account` and `save_as` on the
payment's `voice` (`api/openapi/openapi.yaml`). Server `api/pay_ask.go` (one
structure for the chat and voice), `voiceMeansCommand` in
`api/voice_commands.go`; phone `voice/voice_pay_ask.dart`; web
`pages/VoicePayAsk.tsx`. Tests: `api/pay_ask_test.go`,
`mobile/test/voice_pay_test.dart`, `web/e2e/voice-pay.spec.ts`.

## 40. What was said, before it is recorded, as built (VT1)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md) and a hearing test (§5 VT10 there). A wrong record is worse than a question. The rules are in `api/voice_said.go`.

- **Read as people type it.** A speech service ends sentences with a full stop, writes "four mudu", "15000" and "₤5,000". These are read as "4 mudu", "15,000" and "₦5,000", with no full stop. Of two bare figures ("4500 on diesel for 3 generators") neither is made money: it still waits (§37, VF9). What is kept and shown stays as it was heard. $, £ and € wait for a Yes, since they may be naira heard wrong or may not.
- **It must have happened.** A plan ("I will sell", "I wan sell", "I for sell"), a condition ("if I sell"), a near miss ("almost sold") or a no ("couldn't sell") is never recorded. It is kept as a note that says so. Only the record's own verb counts: "sold 2 bags, Bisi will pay tomorrow" is a sale. A plan carries over "and" ("I will sell 2 bags and spend 5,000"), but "…and I spent 5,000" is recorded.
- **What the business owes** ("we owe Bisi 40,000") is never Bisi's debt. Said, it is a note that says it is not in the books; typed, the chat says the same.
- **Money that came from someone** ("received 50,000 from Bisi") is money, for what they owe, and waits for a Yes; "cash, or transfer?" is asked when not said. A small bare figure with no "naira" ("received 100 from Dangote") is still read as goods.
- **A total far from the usual price** (under a fifth of it, or over five times) waits. When a figure fits better it is offered: "₦45, or ₦45,000?", a tap each. For several of one thing, the price of one is offered ("6 bags for 45,000": ₦270,000). A discount is not questioned.
- **The day.** "Yesterday", "on Monday", "3 days ago" put a sale, money spent and cash under that day, and the line says which. Other records, and times that name no day ("last week"), ask first, as they would go under today. The day is kept through an answer.
- **"Each"** is the price of one, typed or said: "2 bags at 45k each" is ₦90,000.
- **A small price is kept.** "I sold 1 bag of rice for 45 cash", typed or said, is never recorded at the list price instead. With no "for" ("1 iphone 13 cash") the amount is asked.
- **Who a sale on credit is to** is asked when the name is no customer's own, not in the book, only close to one, or shared by several: "Who is BC?", the closest names and *Someone new*, as for a debt. An odd price is asked first. Typed, the sale is read back with who owes, as before.
- **A story before a sale** ("I went to the bank and sold 2 bags") adds nothing to it. A sale naming something that is no thing ("90,000 cash, not 80") waits.

**Not yet:** in Yoruba, Hausa and Igbo voice records nothing at once; what it was read as is shown and waits for a Yes ([§51](#51-yoruba-hausa-and-igbo-as-built-vt12)). Money the business owes cannot be kept (D2).

## 41. Nothing lost, as built (VT2)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md).

- **The chat's commands are tried before words become a note** (`api/voice_typed.go`). "Close shop", "my tasks", "approvals", "stock", "hours mon-sat 8-6" do said what they do typed, read by the menus' own patterns, so a command the menus gain is read too. So are a topic alone ("suppliers"), "who is in", "sales today" and "my plan". "Sign in" is not taken by voice: its link is a key.
- **A command that acts typed with no question waits for a tap when said** (`api/chat_said.go`): offering an order to a rider, taking it back, confirming a rider's fee, adding a rider, sending an order to a supplier or a message to a linked business, a price to a customer, follow-ups and fronts on or off, checking in, clocking in or out, publishing an automation, signing out everywhere. It holds whichever way the command is reached, the model's reading too. Before this, "order TK-A1B2C3 to Musa" said was offered at once. After the tap the line is what the chat says it did, or why it did not. **A new command that acts with no question must be added there.**
- **What is asked for is never kept as if it were done.** Words that start with something to do ("renew my DStv", "undo that") are never a note or *Kept, nothing to do*. When nothing reads them, voice says it cannot do that yet or heard it wrong, and asks. "Undo that" was answered with where Undo is; it now undoes (§43).
- **What cannot be told yet is said, with the nearest thing that can** (`wa.cannot.*`), typed too: profit, VAT and tax; who visited the page.
- **"How much…" looks for a product only when it may be one.** "How much money came in" is no longer "Nothing in your catalogue is called money came in".
- **Approvals asked for by voice** go to the person's Taskiem chat, where they can be pressed. Before, this failed when something was waiting.
- **"Received 50,000 from Bisi"** is money in a shop that keeps suppliers too (VT1 had missed that one).
- **The sentences are a test that stays**: [evals/voice](../../evals/voice/README.md).

**Not yet:** a record said in words not read was still kept as a note: see §42.

## 42. The everyday sentences, as built (VT3)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). Said or typed, English or Pidgin. No AI is used. The two readers make the chat's own command from what was said, so what follows (the price check, Undo, who may see it) is the same as before.

- **A whole sentence of a known shape** (`api/chat_everyday.go`) ends as its command does: "I buy fuel 5k", "I paid the electrician 15k", "I took 200,000 to the bank", "Bisi has paid everything, cash". Shapes that could be only talk ("transport 2,000", "indomie don finish") wait for a Yes.
- **A sentence read by its parts** (`api/chat_everyday_loose.go`): who, what, how many, how much, how it was paid, in any order ("Na transfer Blessing use buy am, two carton Indomie, 18k"). It is a guess, so **it is always shown first**; an invoice is made as a draft and waits for Send. By voice it is tried when nothing else read the words, or when what read them made another kind of record than they say. Typed, it comes last, after every command, the understanding engine and the model. What is counted stays in the unit said: "2 dozen eggs" is never 2 crates.
- **What is refused.** A plan, a wish, a price, a rule, a dream, what another person paid or bought, a return, two people paying, two amounts. A word that makes it unsure stops the reader; a new shape must keep `TestEverydayParts`'s refused list passing.
- **Part paid.** "Bisi bought 2 bags, she paid 50k and will pay the balance on Friday" is a credit sale with ₦50,000 cash in. Undo takes back the payment, then the sale; once more is paid it can no longer be undone as one. **A part paid by transfer is not taken off** until it is seen in the account, and the question says so. The day the rest will be paid is not the day of the sale.
- **Figures said short.** "One thousand five" is ₦1,500 and "for nine five" is ₦9,500, always shown first.
- **Questions answered** (`api/chat_everyday_answers.go`): what sold and how many, best sellers, who sold what (the sales each person recorded; never the whole shop's as though theirs), what came in and how, who paid, what was spent on one thing, cash for the till, my statement; for today, yesterday, this week or this month. Each needs the right to see it. "My balance" with no wallet says it cannot see a bank's balance.
- **"Remind everyone who owes me"** shows how many, how much and who, and names those with no phone or email. Yes sends each what they owe, once, 50 at most.
- **"My" phone, meter or smartcard.** The person's own number is used when known. A meter or smartcard number is asked for, and the answer is put with what was said. Paying still needs the PIN.
- **One thing told in pieces** stays one; two expenses in one breath are two.

**Not yet:** about half of what people say in their own way (23 of the 50 unseen) is not read: it asks, or is kept as a note. VT9 is to read those with AI, always shown first. Taking back or changing the last record by voice: see §43.

## 43. "No, it was 3", as built (VT4)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). The words are read in `api/voice_fix.go`, what they do is in `api/voice_follow.go`. No AI is used. Voice only: typed in the chat, these words are read as before.

- **What is remembered.** The last things this person said in this business that made a record, or wait to, for ten minutes from when it was said or last changed. Never another person's, another business's or a forwarded recording's. Past that, voice says so and points to the voice list, where Undo has no such limit.
- **"Undo that", "cancel that sale", "delete the last one", "undo both".** Shown first (*Undo "2 bags Rice, ₦90,000 in cash"?*) and done on the tap, or on "yes" said. A kind said ("that sale", "that debt") finds the last of that kind. The tap undoes the record shown, whatever was said since. Said of something still waiting, it is left as it was.
- **"No, it was 3", "change that to 6,000", "it was transfer, not cash", "it was on credit to Bisi".** The question shows before and after. On the tap the old record is undone and the new one made, and its line ends *Before: 2 bags Rice, ₦90,000 in cash*. When the number of things changes, the total said is kept and the total at the same price each is offered beside it. The day it was put under and a part already paid are kept. A change to a change that still waits is of the same record. An invoice made and not sent is voided and made again, and still waits for Send.
- **If the new one is not made** after the old one was undone (a question still to answer, a right taken away), the question says the old one was undone and the new one is not recorded yet. *Continue in chat* is not offered for a change, as the old record would stay.
- **What was not done is never *Answered* or *Recorded*.** A send that reached no one stays held, with why; a record the chat refused waits with why; a role that may not do it is told so at once, and nothing is asked. *Continue in chat* is offered only where the chat waits for an answer, and only to who said it.
- **"Same for Indomie, 2 cartons"** makes the last record again for something else, shown first. When a number of things or a product is said it follows the last sale or stock change, not the last expense.
- **"What did I just record?"** tells the last two, and how many still wait.
- **Which one.** When several things were said in one recording, a change goes to the one it fits; when it fits more than one, or for "undo that", which is asked (`ask: follow`).
- **Never undone this way**, with why and the page: a message or invoice sent, a payment sent or waiting for approval, a debt paid on since, money matched since, and stock counted since. The Undo button now refuses the last one too.
- **Rights.** Both who said it and who taps must have the right to undo that kind of record. Each undo is audited as `voice.undo`.
- A count of one thing said by voice can now be undone. Before, it kept no link to what it changed.

**Not yet:** a price changed, a product added and a count of several things have no undo by voice: it says so. The words are read in English and Pidgin only (VT12).

## 44. Orders, riders and bookings by name, as built (VT5)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). No AI is used. `api/chat_named.go` reads the sentence, `api/chat_named_find.go` finds which one is meant, and the sentence goes on as the chat's own command with its number. The steps that had no words in chat before are in `api/chat_order_steps.go`. It works typed in the chat too.

- **How one is found.** By the customer's name, by what was ordered ("the fried yam order"), by "the last" or "the new one", by its number. An order that the step fits comes before one it does not: "accept the new order" is one still waiting to be accepted.
- **Never guessed.** When two fit, voice asks which, five at most, each with whose it is and what was ordered. A customer's name is masked ("C•••"), as in every list of orders in chat, but for the words of it the person said. A name that is only like a customer's ("Chidu" for Chidi) is asked about, though there is only one. When none fits, voice says so and offers the open ones; a name said in answer takes the place of the one not found.
- **Yes is to the one shown.** What was found is kept with the command (`voiceSaid.found`). If another order comes in, or this one moves on, before the tap, the tap is still for the one on the card, and voice says why when it can no longer be done.
- **Orders:** the open ones, how many in a day, week or month, one order, ready, delivered, paid (cash or transfer is a tap when it was not said), refund, accept, decline, cancel. Cancelling an order that is not accepted yet declines it.
- **Riders:** who is free, where one is and what is with them, add one (the phone number is asked for when not said), give an order, take it back, "Musa has collected the order", today's deliveries, offer every order.
- **Told by the business for its rider.** Picked up and delivered are the rider's own steps, taken for them: the customer is told the same, and it is audited as `dispatch.told_by_business`. An order the rider has not collected, or one paid on delivery and not marked paid, is not marked delivered: voice says why.
- **Bookings:** a day's or the week's, move (the day or the time not said stays as it was), cancel, a day off, and a customer who did not come, up to three days after.
- **A booking made for a customer** is not something Taskiem does (plan decision D6). Voice says so and gives the page's link.
- **Nothing is done and no customer is told before the tap.** "Ready" on an order for delivery sends its customer nothing, and the question now says so; before, it said a text would go.
- **Rights** are those of the command. A person who works at some places finds only their orders by name, and is not told that others exist.
- **Typed, a step that acts at once is asked first** when said in one's own words ("give Bola's order to Musa"). The exact command (`order TK-A1B2C3 to Musa`) still acts at once. **A forwarded message is never read this way**; that now holds for the everyday sentences of §42 too.

**Not yet:** a booking made for a customer (D6). An order is found among the 200 newest open ones. The words are read in English and Pidgin only (VT12).

## 45. Products, the shop page, suppliers and linked businesses, as built (VT6)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). No AI is used. `api/chat_shop_said.go` reads the sentence and `api/chat_shop_find.go` checks it against the products, the page, the suppliers and the links there are. The sentence goes on as the chat's own command, as in §44, and works typed in the chat too.

- **Every change to the shop asks first**, with what will change: "increase rice by 2,000" shows the old price and the new one. The new price is worked out when it is said and is the one the tap sets.
- **Products:** add, a price, up or down by an amount or a percent, hide, show, add a service, and "my prices". What was not said (the price, how long a service takes) is asked. A product already there is never added twice: its price is offered to be changed. A price that would come to nothing or less is not taken: voice asks what it should be. When two products fit, voice asks which, each with its old and new price.
- **The shop page:** see it, its link, its hours, close it, open it, turn another page on or off by its name. "We open 10 to 4 on Tuesdays" changes Tuesday only; the typed command `hours tue 10-4` still sets the whole week, as before.
- **"Close till Monday"** closes the shop and opens it again by itself on that day, and the page says until when. A day that can't be read is asked for. A salon or other business that takes bookings and is "closed today" takes a day off, as before.
- **Suppliers:** list, add, order, what came, pay, where an order is to go, and what is owed. "What do I owe" adds up linked suppliers' bills and goods received from other suppliers and not paid for. "This week" counts only bills due by Sunday, and shows the rest under it.
- **"I paid Dangote 200,000"** is taken off what is owed to Dangote when there is something to pay; otherwise it is money spent, as before. Cash or transfer is a tap when it was not said.
- **"Dangote delivered 20 bags of rice"** is counted against their order on its way when there is one; otherwise it is goods bought, as before.
- **"Pay Dangote's bill"** shows the bill, the account and the page to pay it on. No money moves. When there are two bills, voice asks which.
- **Linked businesses:** a message is shown and waits for Send. An order from one, of one thing or several, is drafted from its price list and waits for the tap. One that is no supplier yet is found by its name on Taskiem and ordered from at its shop's prices, as typed ([business links](business-links.md) §16.13). A supplier who is not linked can't be messaged here, and voice says so.
- **Typed, a step that acts at once is asked first** when said in one's own words. The exact commands do as they did. **Rights and switched-off areas** are those of the command. **A forwarded message is never read this way.**
- **The practice shop was changed** so that these sentences have something to be about: its page is now published, and Dangote has one delivered order not yet paid for (₦400,000). The sentences in `said.jsonl` were not changed.

Fixed on the way:

- "Add Tunde as a rider", typed, asked for the phone number and then did not read the answer.
- **The chat's questions, one after another** (`api/voice_replies.go`). A command is read again from its words at each answer, and only the last answer was kept, so a second question led back to the first. An order of something new from a linked supplier (how it is kept, its label, then the Yes) could not be finished by voice. Every answer is now kept with its question, 20 at most, and given again only to that same question.
- An order said by voice was drafted again at each reading, which left spare drafts on the Purchases page. It now finds the one it made.
- **A Yes does the command that was shown, not a second reading of it.** This holds for §44 too. Before, a Yes to goods from Dangote could be read again as plain stock coming in.
- "Received 20 bags of rice from Dangote" is counted against Dangote's order. Before, only an item that had Dangote saved as its supplier was; otherwise the order stayed open and what is owed was missed.

**Not yet:** where an order is to go works for linked suppliers only. Money owed to someone who is not a supplier is a note, not in the books (plan decision D2). The words are read in English and Pidgin only (VT12).

## 46. Staff, payroll, lists, saved things, the account and any page, as built (VT7)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). No AI is used. `api/chat_office_said.go` reads the sentence, `api/chat_office_loose.go` reads the ways people say it aloud, `api/chat_office_find.go` finds who and what is meant, and the sentence goes on as the chat's own command. What had no command before is in `api/chat_office_do.go`. The day and time are taken out of the words in `api/when_said.go`.

- **Tasks.** "Tell Tunde to sweep the shop tomorrow by 8am", "every Monday by eight, Tunde should sweep the front": shown with who and when, and given on the tap. Two of one name are asked about, and so is a name no one here has. "What are my tasks", "I have finished sweeping" (the task meant is found by its words), "what is waiting for my approval".
- **Reminders to oneself.** "Remind me to call Bisi tomorrow at 10", "every evening". The time is asked for when not said. It is told in the app, and by push where that is on, when it is due. "My reminders" lists them and "stop reminding me to…" ends one. They are tasks to oneself, so nobody else is told and no right is needed. Once, every day or every week; every month is asked for as one day.
- **At work.** "I just reach shop" asks to clock in, "I'm closing for today" to clock out. Who is at work, whether one person has come, and handing over a shift, which opens the page to count the cash.
- **Bringing someone in.** "Add Kemi as cashier" asks for the phone number. "How do I add my staff" says how.
- **Payroll.** Who is on it, add someone, a bonus, a deduction, leave someone out, pay salaries. Each is the chat's own payroll step, with its approvals. "Who have I paid this week", "the people I pay".
- **Customers.** "Send Bisi a message that her cake is ready" is shown as she will read it and waits for Send. A payment link for an amount is an invoice. A refund is of the whole order: a part said is answered so.
- **Lists.** See them, make one, add to one. A list not found is offered as a new one.
- **Saved things.** A phone number, address or account number asked for, saved or shared, and when a document expires.
- **Automations.** Run and stop one by its name (stop asks first), what ran, and "every Friday remind people who owe me", which goes to the builder where AI is set up.
- **The account.** The plan, voice minutes left, the language of one's own chat, and "what can you do?", answered with five things this person can say in this business.
- **Any page by its name.** "Open payroll" answers with a button that opens it. Opening is one tap: a recording is read on the server, so the app does not jump away by itself. A page this person may not see is said to be so.
- **Never by voice, its page instead** (plan decision D5): passwords, PINs and passkeys, bank accounts, what a member may do or removing them, approving payroll or a payment, API keys and connections, and closing the account.
- **As people say it.** Said, not typed, a sentence is also tried without the words around it ("Oga, … abeg"), with the time first, without a reason after it ("…, we don pay everybody") and in Pidgin. A part is left out only when it has no figure, no time and nothing to be done or recorded in it. "Clock me in, sold 2 bags of rice" is still two things. Typed, only the plainer sentences are read.
- **On the phone**, a page the app has opens over the command. One it does not have (billing, automations, members, settings, reports) is said to be in the browser, and no button opens something else in its place. The buttons to Stock, Bookings and Riders under an answer opened Today before; they now open their own pages.
- **Rights and switched-off areas** are those of the command. **A forwarded message is never read this way.**

**How well it reads.** 210 office sentences and 45 of shop talk were written in three sets by other AI agents that saw neither the rules nor the earlier sets. Before it was widened, about 15 of the first 70 came out right. After each round the next set was scored before anything was changed for it: 39 of 70, then 35 of 70. So **about half of what people say in their own way is read**, the same as for sales and stock (§42). All 255 are now in `evals/voice/office.jsonl` and 218 are right, but that figure is flattering as they were used while building. The rest are marked for VT9. None put a wrong record in the books.

Fixed on the way:

- "Indomie don finish, only one carton remain" was counted as none left. It is counted as 1.
- "Change language" said by voice claimed a change that was never made.
- A date in a command could show its year as money when undone.

**Not yet:**

- There is no person to pass someone to: Taskiem has no support contact to give. Voice says so.
- One message to every customer (plan decision D6). Voice says it writes to one at a time.
- Switching business is done in the app, at the top of the screen. Voice lists the businesses and says so.
- The personal space (You) has no voice.
- A reminder every month; a part refund; a document's expiry date saved in one sentence.
- The words are read in English and Pidgin only (VT12).

## 47. Schools, as built (VT8)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). No AI is used. It adds to what a school could already say (§29). `api/chat_school_said.go` reads sentences of a known shape and answers them. `api/chat_school_loose.go` reads the rest by their parts: the class, the student or parent and the amount wherever they are in the sentence, and what is asked of them. It is used only for what is said, never typed, and only in a business with a school.

- **Reminders to parents.** "Remind all the parents that are owing", "remind JSS 2A", "abeg tell Ike's mother say the fees never complete". Held for Send, as before. The question names the parent it goes to ("Send it to Chika Okafor?"), not the child. To more than one family the screen says how many, how much in all, and whose message is shown.
- **Students in a class.** "How many students are in JSS 2A", "read me the names in JSS 2B". Opens Students on that class.
- **Clearance.** "Is Ike cleared for exams", "who can't write in JSS 2A", "which students are cleared". Says why: paid, part paid with what is left, nothing paid, on a plan, or allowed until a date. Opens the student, or Clearance on that class. Clearing a student by hand stays on the page, with its reason.
- **Two students of one name** are asked about by name and class. A tap answers, and so does "the one in JSS 2". A class said in the sentence settles it, and so does the parent's name.
- **Payments.** "Ada Obi in JSS 1 paid 20k transfer" is recorded as before. Told in one's own words ("Mrs Obi came this morning, she brought ten thousand cash for her daughter"), it is shown first and recorded on the tap. How it was paid is asked when not said. What was promised, has not been seen, was given back or was given out by the school is never a payment.
- **Classes as they are heard**: "J S S two", "JSS2", "JSS 2, the A arm".
- **Rights** are those of the school's pages: who may not see fees is told so, with no figure.

**What it says it cannot do.** Taskiem keeps no daily register, so "mark Tolu absent" marks nothing and says so. It cannot write a notice to all the parents of a class, only fee reminders, and says that.

**How well it reads.** 320 sentences were written in five sets by other AI agents that saw neither the rules nor the earlier sets. Each set was scored before anything was changed for it: 20 of 60 with sentence shapes alone, then 38, 47 and 43 of 60, and 67 of 80 for the last. So after the first set **about three in four** of what a school's people say in their own way was read (195 of 260), and the last set was the best. All 320 are in `evals/voice/school.jsonl` and 317 are right, a flattering figure as they were used while building. The other three are marked for VT9. In the last set none put a wrong record in the books, though one offered money given back as money in; it is now a note that says so.

Fixed on the way:

- "Hundred and fifty thousand", with no "a" or "one" before it, was heard as 50,000. It is 150,000. This was wrong for every business, not only schools.
- "The maths teacher is asking for salary advance, 30k" was offered as money spent. It is a note.
- "Ngozi paid us twice so I returned her five thousand" was offered as money in. It is a note.

**Not yet:** the words are read in English and Pidgin only (VT12).

## 48. The AI reader, as built (VT9)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). **Not measured with a real model yet**: that needs the AI account's key (below). `api/voice_ai.go` asks and checks, `api/voice_ai_acts.go` is the list of what may be picked, and `engine/ai/voiceread` is the only part that speaks to the model.

**It comes last.** Every rule is tried first. Only what would have been kept as a note, or answered with "what did you mean?", goes to the model. It is not asked about: a sentence said as a note, a greeting, one or two words, an answer to a question, a reply to a message, or what someone else sent.

**It picks; it does not write.** The model is given the things voice can do (94, fewer for a shop, which is not told the school ones), each with an id, its values and an example, and answers with one id and the values, or nothing. Taskiem then makes its own command of them and reads it as it reads any other, with that person's rights and limits. The list is one for shops and one for schools, so the provider can keep it between sentences.

**What stops a wrong answer:**

- Every word of a value must be in what was said. A name, a thing or an amount that is not there is dropped, and asked for ("How much?"). "Cash", "transfer" and the like count only when they were said.
- What has not happened is refused: "I will", "if she comes", "I almost", "we owe", "she gave it back".
- **Nothing is recorded before Yes**, even where the business lets voice record at once: the line says "Check it was read right". An invoice is made on the Yes and then waits for Send. A message waits for Send, a payment for the PIN.
- Yes does the command that was shown. The model is not asked again.
- What was said is what is kept, with the command beside it.

**When it is not there** (no model, a plan without AI, the month's AI used up, more than 40 in an hour for one person, no answer in 8 seconds, or an answer that cannot be used), the sentence ends as it did before.

**What is sent:** the words, with long numbers replaced by a placeholder and phones and emails masked, as the typed chat does. A customer's name in the sentence is sent, as in the typed chat; the rule that customers' names never go to the speech service (D16) is unchanged. The call is recorded (kind `voice`) with its tokens and no words ([AI](../ai.md#data-handling)).

**Fixed on the way:**

- With AI on, spoken questions the rules answer ("how many garri do we have?", "how much profit did I make?") went to the AI's table reader first and got "I couldn't answer that from your tables". The rules now come first. The table reader is asked only when nothing else could read the question, and when it cannot answer, voice asks what was meant.
- With AI on, spoken words also went to the typed chat's reader, which could start a command of its own choice. Spoken words now go only to the reader here.
- "Save Musa's address, 12 Allen Avenue" asked for a Yes without showing the address. It is shown.

**Measuring it.** `TestVoiceAIEval` says all 1,021 sentences with no model and with each model named, and reports how many more are right, how many were read wrong and shown, any wrong record (which fails the run), the tokens, the cost and the time. With a model that reads nothing, about 100 of the 1,021 reach the reader and no score changes. To run it: GitHub, Actions, *ai-eval*, *Run workflow*, suite **voice**. It needs the repository secret `ANTHROPIC_API_KEY`.

**Plans.** Shop and Shop Plus have no AI allowance today (`ai_monthly_tokens` is 0, `deploy/plans.yaml`), so there voice works by the rules alone. Whether they get the reader is D3, to be decided on the measured cost.

## 49. Hearing, as built (VT10)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). **Not measured on real people yet, and no service is chosen**: that needs the recordings and the services' keys (below). The rules are in `api/voice_heard.go`; how names are compared is in `engine/voice/names.go`.

**A name heard as it sounds.** Speech services write a name they do not know as it sounds: "BC paid me 2,000", "2 bags of reis". Before, that was "no one called BC", or a sale of a thing not stocked, recorded at once with the rice still in the books.

- A name that is not one of the business's own, but sounds like one, is taken for it. **Nothing is recorded before a tap**: "I took “BC” for Bisi. ₦2,000: is that right?", with **Yes** and **No, BC**. No reads the words again as they were heard.
- Two that sound alike are asked about: "I heard “Phanta”. Who or what is that?", a tap each.
- A question is answered at once, with "I took “BC” for Bisi." on top.
- "BC owes me 5,000" may well be someone new, so it asks "Who is BC?" as before, now with Bisi as the first tap.
- Compared with: customers, people on open orders and bookings, products, stock, staff, riders, suppliers, students, each only for a person who may see them. What a thing is counted in ("5 derika of beans") is matched too.
- Only words heard. Words typed or put right by hand are taken as they are.
- **It is done on Taskiem, after the words come back. No customer's or student's name is sent to the speech service** (D16). Products, staff and riders' first names are still sent as hints.
- Voice notes in the Taskiem chat, WhatsApp and Telegram do the same, and say so under the answer. The chat asks for a yes before it records.

**What the service was not sure of.** ElevenLabs and OpenAI's `gpt-` models say how sure they are of each word. A number or a name under 0.5 waits for a tap: "Not sure I heard “90,000” right: check it". Other unsure words do not matter. `whisper-1` and Intron do not say, so nothing changes with them. 0.5 is a first guess (`voice.UnsureUnder`); the recordings will set it.

**The services.** Any of these can be set ([Languages](../languages.md#voice-notes)). The new ones are built from their published documentation, read 24 December 2026, and tried against stand-ins only.

| | Names sent as hints | Says how sure | Price published | Languages |
| --- | --- | --- | --- | --- |
| OpenAI `gpt-transcribe` (the default at OpenAI) | yes, one by one | yes | $0.0045 a minute | hints for Yoruba, Hausa, Igbo; no figures given |
| OpenAI `whisper-1` (the default until December 2026) | yes, as a sentence | no | $0.006 a minute | the same |
| ElevenLabs `scribe_v2` | yes, one by one | yes | $0.25 an hour with names | Hausa good, Igbo and Yoruba moderate, by its own account; Pidgin not listed |
| Intron Sahara | no | no | none found | English, Pidgin, Yoruba, Hausa, Igbo |

- **OpenAI turns `whisper-1`, `gpt-4o-transcribe` and `gpt-4o-mini-transcribe` off on 26 February 2027.** With OpenAI itself the default is `gpt-transcribe` since 27 December 2026; a deployment that set one of the three must change it before then, or voice stops (the server warns in its log when it starts). At any other base URL the default stays `whisper-1`, the name self-hosted servers use.
- Their stated formats cover the phone's M4A, the browser's WebM and WhatsApp's Ogg. AMR, from some old phones, is not listed by any.
- ElevenLabs keeps recordings unless the account has zero retention, which it sells to enterprises only. The terms are to be read before any business's voice is sent (needs-people L5).
- Spitch's documentation could not be read, so it is left out.

**Choosing one.** `tools/voicecompare` plays the same recordings to each service and reports amounts, names and words right, by language and by quiet or noisy place, the time, the cost, the formats, and what waiting on unsure numbers would catch and stop. [How to make the recordings](../../evals/voice/recording.md). It refuses a recording with no day of consent and a folder inside a repository, says the cost first, and stops at $5 unless told otherwise.

**What it is worth, on made voices.** The 216 recordings of the first hearing test (the plan, §5), said to Taskiem as they were heard, a Yes tapped when asked. How many ended the same as the true words:

| | Before | After |
| --- | --- | --- |
| Whisper (large-v2) | 150 | 179 |
| ElevenLabs Scribe | 213 | 215 |

A guide only: the voices were made, and by ElevenLabs. Whisper's "don't" for the Pidgin "don" remains; it is kept as a note, never as a record.

**Fixed on the way:**

- "I spent 5,000 on fuel and I sold 1 bag of rice for 45,000" was recorded as one expense, on "fuel and I sold 1 bag of rice". It is now two records. The same for "…and Bisi paid me 1,000", typed or said.
- "Invoice Bisi, 2 cakes at 5,000", with the pause a speech service writes as a comma, took the whole sentence for the name.

## 50. Speed, and how it does in real use, as built (VT11)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). **There are no real figures yet**: they start when this is in use. The rules are in `api/voice_measure.go`.

**What is kept,** on each command's own row (`voice_commands`, migration 01820). Times and kinds only, never words:

| | What |
| --- | --- |
| Came to | recorded; to check (made, waiting to be sent, paid or its photo taken); answered; a note; asked (part understood, the rest asked for); not read (heard, not understood); nothing heard. The first reading counts: answering or sorting it later does not change it. |
| Undone, put right | undone by the person; or put right, by changing its words or saying "no, it was 3" |
| Sending | from the end of speaking until Taskiem has the recording |
| Waiting | until Taskiem starts on it |
| Hearing | the speech service |
| Reading | from words to what is recorded or asked |
| Showing | until the line is on screen |

- The phone and the web tell Taskiem when the line showed (`POST /v1/voice/commands/{id}/shown`), once for each recording, by the person who said it.
- Only recordings sent at the first try, with the person still in the app, are timed to the screen. One that waited for a network, or was put away, says nothing about how fast Taskiem is.
- In WhatsApp and Telegram the end of speaking and the screen are not known, so only waiting, hearing and reading are.

**The page for the team** is **Voice** in the [operator console](../operator-console.md) (`GET /v1/ops/voice`), over 7, 30 or 90 days: the middle and the slowest in 20 of each part, by place; then what commands came to, by area and by language. No business or person is named. The slowest in 20 needs 20.

**How to read it:**

- The aim is 3 seconds for a short sentence (10 seconds of speech or less, in the apps). It is a proposal, to be set once there are real figures.
- The parts' middles do not add up to the middle of the whole.
- A record changed on another page, and a recording deleted since, are not counted. Real mistakes are therefore a little more than the page says.
- The phone asks every 1.5 seconds whether a command is read, and the web every 2. That wait is part of Showing, and is likely the first thing to shorten.

**Fixed on the way,** in a business that keeps no stock list:

- "Sold 3 bags of rice" was recorded at once as a **₦3** sale: how many was taken for how much. It now asks "How much were the 3 bags of rice?". A figure is the price when it is said as money ("5k", "₦5,000", "5,000 naira"), after "for" or "at", or is ₦100 or more with nothing after it that it could be counting.
- A sale recorded there could not be undone by voice. It can now, unless it was changed or matched to something since.
- "Sold 1000 sachets of water" was read as ₦1,000 spent. A sale is never read as spending.

## 51. Yoruba, Hausa and Igbo, as built (VT12)

Built 24 December 2026, from [the plan](build-plan-voice-top-notch.md). **Drafts: no native speaker has checked any of it, and no recording in these languages has been tried.** The three stay in beta until a native speaker has been through the words ([the sheet](../languages.md#checking-what-voice-knows)) and each passes [§21](#21-how-we-know-it-works).

**When it is used.** Only where the operator or the business has turned the language on ([Languages](../languages.md#turning-languages-on)). Off, nothing changes. English and Pidgin are read exactly as before, wherever a language is on.

**How it works.** Rules and word lists (`engine/understanding/tongues`) read what was said as one of Taskiem's own commands, in English, which then goes the way any command goes, with the same rights and checks.

| Said | Read as |
| --- | --- |
| "Mo ta àpò ìrẹsì méjì, ẹgbẹ̀rún lọ́nà àádọ́rùn-ún, cash" | sold 2 bags of rice for ₦90,000 cash |
| "Ina bin Bisi dubu uku" | Bisi owes ₦3,000 |
| "Bisi tana bina dubu uku" (I owe Bisi) | a note: what the business owes is not kept yet |
| "M ga-ere akpa osikapa abụọ echi" (I will sell) | a note: nothing is recorded |
| "fagi lé e", "soke shi", "kagbuo ya" | undo that |

What is read: sales, on credit too; money spent; someone paying a debt or school fees; what someone owes; stock in, spoilt and counted; questions about sales, money spent, debts, stock left and prices; undoing the last thing; talk. Several things said together are each read. Everything else in §40 to §47 is English and Pidgin only.

**What keeps it safe:**

- **It always waits for a tap,** whatever the business's setting for recording at once. The question starts "I took that as “…”", and the line says Taskiem is still learning the language. This is stricter than D22.
- **Every word must be known.** One that is not, in a sentence of five or more, is let by and said ("I don't know the word “…”"). Two, and it asks for it another way or in English. Where the AI reader (§48) is on, it is asked first.
- What has not happened (a no, a will, an if, a nearly) is never a record.
- Who owes whom is read by its own words, both ways, and tested.
- A number that may be two is not read. In Hausa "dubu goma da biyar" is 10,005, and short for 15,000 to some; in Igbo "iri puku anọ" may be 40,000, or ten of something and 4,000.
- Marks and dots are not needed. Where two words differ only by them, the marks are used when there are any, else Taskiem asks.

**In WhatsApp and Telegram** a voice note is read the same way. Taskiem says what it read it as, in the person's language, and asks for a yes. Typed messages are read as before ([Languages](../languages.md)).

**The score,** the words given as text, AI off:

| Sentences | Before | Now |
| --- | --- | --- |
| The 240 the rules were written with | 55 | 239 |
| 60 never seen while building | 14 | **26** |

**The second line is the honest one.** Nothing was put in the books wrongly in either. A further 210, written after the first rules, were first read at 32; with their words added it is 112. So people say these things in many more ways than the lists have. More made-up sentences help slowly. What should help most is native speakers' own ways of saying it, and the AI reader, which has not been measured (§48).

**Wrong before, and fixed on the way:**

- **Hausa debts were the wrong way round.** "Musa yana bina dubu biyar" (I owe Musa) was recorded as Musa owing the business, and 43 of Taskiem's own Hausa messages said debts backwards. The one who is owed comes first: "ina bin Musa" is Musa owes me ([Kamus](https://kamus.com.ng/owe.html)). A native speaker should check these first. A debt a business recorded in Hausa before this may be the wrong way round.
- **"Sold 2 cartons of indomie to Chidi", in English,** went down as a product called "indomie to Chidi", and the Indomie stayed in the stock count. The buyer is no longer part of the name.
- **"Eleven thousand eleven thousand", in English,** was 22,000. It is one number said twice.

## 52. What the review of VT1 to VT12 changed

Reviewed and fixed 25 December 2026. About 75 faults were found and 23 were serious: records made at once that were wrong, or something said that was lost without a word. Each has a test that failed before. 144 of the sentences, right ones among them, are kept in `evals/voice/review.jsonl` and run with the others.

**Recorded at once only when every word is in the record** (`api/voice_whole.go`). Before, words not followed were dropped and the rest recorded. Now what is left over is named in the question: "I did not follow “plus zumbuli”. ₦90,000 for 2 bags Rice: is that right?". A record also waits for a tap when:

- how many was not said, or more was sold than is in stock;
- it is said as another country's money, or of another day that kind of record cannot be kept under;
- it is only claimed, doubted or told as a story ("Tunde claims he sold…", "maybe we sold…");
- it is an expense that is a big amount, or the business has turned recording at once off. Expenses had passed both by.

**Who paid whom, and who owes whom.** "The shop owes Bisi", "Bisi says I owe her" and "Bisi owes Tunde" are not debts to the business. "Bisi paid her landlord" is not Bisi's debt paid. "They sold me 2 bags" is not a sale.

**Money.** Part paid and part owed is kept as that. Two expenses in one sentence are two. "Forty-five thousand five hundred", "1 million 500 thousand", "1.5 bags" and "hundred mudus" are read as said. A price far from the usual one is asked about.

**Nothing lost.** Two things said together are both read, though the first is a payment, a delivery or a task done. "Yes", "cash" or "no, it was Tunde", said while a question waits, answers it (`api/voice_reply.go`). An undo or a correction is of the newest thing said. "2 in the morning and 3 in the afternoon" is 5, and "Ike and Tolu paid 5k each" is two payments (`api/voice_short.go`).

**Orders, stock, bookings and hours.** Goods go on the order of the supplier named, in the unit said. "Closed today", tapped late, closes the day it was said of. "Bisi is not coming today" cancels today's booking and no other.

**Staff.** A reminder to oneself is seen by no one else: not in the list, the counts or the briefing. "Tomorrow by 8" is the time it is due. "Tell Tunde not to open the shop" is that. A time is counted from when it was said, except a tap on "In an hour", which counts from the tap.

**Schools.** A class or a child the school does not have is asked about. Before, a reminder of an unknown class was made ready for the whole school. Two classes are taken one at a time. What a fee was said to be for besides school fees ("for bus", "last term"), or dollars, is said before it is recorded.

**Hearing.**

- A word not heard for sure stays unsure through a question, and a spoken answer's own unsure words count. An invoice says so too.
- "I took “reis” for Rice", and its No, stay through a further question. After "No, reis" the record is shown before it is made.
- "Who or what is that?" takes a name, however it is said ("It is Fanta"). "Neither", "no" or the same word again is not a name.
- A first name many people have is never taken for another that sounds near it: Bassey is not Bisi, nor Bala Bola (`engine/voice/people.go`). Two spellings of one name still are (Shola, Sola).

**The AI reader** is never shown words with a PIN, a password, a one-time code, a BVN or a NIN in them, and does not read the answer to a question again. It can now pick yesterday and this month.

**Yoruba, Hausa and Igbo.** Asked about, not recorded: goods given back, money sent to someone, half of one, another day, and what someone only says. "Mo yá 5,000 lọ́wọ́ Bisi" (I borrowed from Bisi) is not Bisi's debt. "Otu nde na ọkara" is 1,500,000 and "ẹgbẹ̀rún méjì ààbọ̀" is 2,500. The new words are drafts, as all of them are, and are in the sheet for native speakers.

**The phone** times a recording with several things in it until the last one shows, as the web does. A record that waits for a tap is under "Will be recorded when you answer", not "What I did".

**The score now,** AI off, the words given as text: the plan's 250 are all right, and the 50 never seen are at **29** (28 before the review). The 60 never seen in the three languages are still at 26.

**Known and left:**

- "We used to have 18 bags" waits as a change to the stock, with "used to" named as not followed.
- "Garri at seven hundred naira each, cash", with no number of mudus, is kept as a note.
- Changing a record undoes the old one and then makes the new. If the second fails, Taskiem says the first was undone.
- Bookings for "today" and school reminders go by when the words are read, not when they were said.
- "Remind parents owing on Friday morning by 8" is not understood. Reminders go when Send is tapped.

**Not tried yet:** recordings of real people, the AI reader with a real model, and the apps on a real phone.

## 53. Paying an account number: the bank as it was said

Two recordings of 26 December 2026, both "send ₦2,000 to this account number … OPay". The sound was clear. "OPay" came back as "OP" and "OK", and the bank was asked for.

People always say the bank, in any spelling, and a speech service writes it as whatever English it sounds like. The name is what decides the bank, never the number: one account number can be at several banks.

**How a bank is read** (`understanding.BankMeant`, `engine/understanding/bankmeant.go`), typed or said. There is no list of misspellings. The words where the bank stands, after the account number or as the answer to "Which bank?", are compared with every name of every bank on the full list (690), two ways:

- **by letters**: typing slips, letters lost, swapped or doubled;
- **by sound**, as a Nigerian accent says it: "money point", "pam pay", "cooda", "you be a", "Senate Bank".

Then:

- One bank stands out: it is taken. Its full name, the account's name and the whole number are shown, and the PIN asked for, as before.
- More than one could be meant ("uni bank"): asked, with the nearest names first.
- Nothing like a bank ("OK", "thank you", "Ope Adebayo"): asked. The banks the number could be at are only offered, never taken.
- A bank few people use is taken over a well-known one only when its own name is said clearly, or with "MFB".

A bank said after a full stop ("… 5678. O pay.") belongs to the payment before it.

**The speech service is told of the banks most paid** with each recording of someone who may pay (`voicePrompt`, `api/voice_v2.go`).

**The score.** Names written by someone who had not seen the code, and not read while building it (`engine/understanding/testdata/banks_said_unseen.tsv`). They are written from knowledge of how people talk, not from real recordings:

| | Names | Right before | Right now | Offered to tap | Wrong bank |
|---|---|---|---|---|---|
| Typed | 102 | 84 | 93 | 5 | 3 |
| Misheard | 88 | 31 | 72 | 15 | 0 |
| In a sentence | 65 | 60 | 62 | 3 | 0 |

Of 45 that name no bank, 4 were taken for one (1 before). Of 15 that could be two banks, 6 were taken for one of them (2 before). The bank and the account's name on the payment are the check for these.

**Not fixed by this:** a digit heard wrong. The number shown before paying is the check.
