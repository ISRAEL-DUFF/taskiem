# Build plan: voice that owners can rely on (temporary)

Status: **VT1 to VT12 are built** (24 December 2026, [voice §40](voice.md#40-what-was-said-before-it-is-recorded-as-built-vt1) to [§51](voice.md#51-yoruba-hausa-and-igbo-as-built-vt12)), reviewed and put right on 25 December ([§52](voice.md#52-what-the-review-of-vt1-to-vt12-changed)). VT9 is still to be measured with a real model, and VT10's speech service to be chosen on recordings of real people; VT11 has no real figures until it is in use; VT12's words are drafts until native speakers have checked them. When every phase is done, what was built is folded into [voice](voice.md)'s "as built" and this file is deleted.

The founder asked for voice to be a real selling point, and for a proper plan over every part of Taskiem a voice can act on. This plan comes from a test of current main (`d9a2d07e`), not from the spec.

## 1. Where voice stands

**How it was tested.** 225 sentences an owner might say were put through the voice reader in test businesses with stock, a shop, orders, riders, services and a school set up. Useful means it did the right thing, answered, or asked the right question.

**What this does not show.** The words were given as text, so nothing here measures *hearing*. AI was off, as on Shop and Shop Plus. The sentences were written by engineering, not taken from owners, and marked by hand by one reader. The two sentences fixed since (§2) are counted as useful. Some areas had little data in them (no bookings, no saved things), so read the scores as a guide to where the gaps are, not as an accuracy figure.

| Area | Useful | Of | What happens today |
| --- | --- | --- | --- |
| Sales | 10 | 13 | The strongest. Part payments and "she paid by transfer" are missed. |
| Stock | 10 | 16 | Counts and additions work. "Rice is finished", "indomie don finish" become notes. |
| Invoices | 7 | 11 | Making and sending work. "Show me unpaid invoices", "has Bisi paid her invoice" do not. |
| Debts | 6 | 12 | "Who is owing me" works, "who owes me money" does not. |
| Schools | 5 | 12 | Fees questions and payments work. Reminders and student lists do not. |
| Automations | 4 | 10 | Run and status work by exact name. |
| Money in and out | 5 | 24 | Only "spent X on Y", "cash in" and a few questions. |
| Paying and bills | 3 | 11 | "Pay Bisi 5k" and airtime with a number work. "Pay my NEPA bill" does not. |
| Orders and riders | 3 | 19 | Only when the order's code (AD-T48LNX) is said, which nobody will. |
| Follow-ups ("no, it was 3") | 2 | 8 | The first record works; nothing can be corrected or undone by voice. |
| Everyday mix (notes, thanks, reminders) | 5 | 15 | Notes and several things at once work. |
| Products and prices | 1 | 10 | Adding a product, putting a price up, out of stock: none. |
| Staff and tasks | 1 | 12 | "What are my tasks" only. |
| Payroll and messages | 0 | 10 | None as people say them. |
| Suppliers | 0 | 8 | None. |
| Shop page | 0 | 7 | "Close the shop till Monday" becomes a note. |
| Bookings | 0 | 7 | None. |
| Saved things and reminders | 0 | 7 | None. |
| Lists | 0 | 5 | None. |
| Account and help | 0 | 8 | "What can you do" is not understood. |
| **All** | **62** | **225** | **About 28%** |

### 1.1 The five causes

1. **Things that did not happen are recorded as if they did.** The worst, because the books are wrong and nobody is asked (§2).
2. **Words become a note before the chat is asked.** With no action read, voice keeps the words as a note or as "Kept, nothing to do" *before* the Taskiem chat or its AI sees them (`voiceReadWords`, `api/voice_commands.go`). "Close shop", "my tasks", "approvals", "stock", "hours mon-sat 8-6" all work typed and are lost when said. The owner believes the shop was closed. **Turning AI on would not fix these.**
3. **55 of the chat's 83 actions have no spoken reading.** They have a menu entry and a typed command only (§4).
4. **Things are known by code, not by name.** Orders, bookings, deliveries and purchases want `TK-A1B2C3`. People say "Bola's order" or "the last one".
5. **Each sentence stands alone.** "No, it was 3", "cancel that", "same for Indomie" have nothing to refer to.

And one we cannot see: **hearing and speed have never been measured** (§6).

## 2. Wrong records found

| Said | What was saved | State |
| --- | --- | --- |
| "Rice is now 48,000 naira" | A count of 48,000 bags | **Fixed**, `2551b585` |
| "Um so I sold 2 bags of rice" | A sale of "1 um" too | **Fixed**, `2551b585` |
| "We owe Bisi 40,000", "I owe Bisi 3,000", "I dey owe Bisi 2k" | **Bisi owes you** the money; reminders could then go to Bisi | Fixed (VT1) |
| "I will sell 2 bags of rice for 90,000 cash tomorrow", "I want to sell…", "If I sell…" | A sale, today | Fixed (VT1) |
| "I almost sold 1 bag…" | A sale, and an item called "almost" | Fixed (VT1) |
| "I need to spend 5,000 on fuel", "I plan to spend…" | ₦5,000 spent | Fixed (VT1) |
| "Sold 1 bag of rice for 45 cash" (a ₦45,000 bag) | A ₦45 sale | Fixed (VT1) |
| "Received 50,000 from Bisi" | Not saved, but asked as 50,000 of new stock | Fixed (VT1) |
| "Yesterday I sold 1 bag…" | A sale; which day it is under is to be checked | Fixed (VT1) |

Already right: "I didn't sell…", "I did not spend…", "Bisi will pay me tomorrow", "Bisi has not paid me" record nothing.

## 3. The rules every phase keeps

1. **A wrong record is worse than a question.** In doubt, ask. No phase is done with a wrong record in the test.
2. **Never lost in silence.** Words that ask for something are done, asked about, or refused with why. Never filed as a note.
3. **Money never leaves by voice alone** (PIN on the person's device), and **nothing reaches anyone else by voice alone** (held for Send).
4. **A name is enough.** No code is ever needed. Two that fit: "Which one?" as taps.
5. **Typed and said alike.** A new reading is built in the chat, so typing gains it too.
6. **What a person may not do by hand, they may not do by voice.**
7. A failing test first; the phone, the web, WhatsApp and Telegram; words in five languages (English reviewed, the others drafts).

## 4. Every part voice can act on

Does it: ✅ said as people say it · ◐ only some ways or an exact wording · ❌ not by voice. How it ends: **at once** (with Undo) · **answer** · **Send** (held) · **Pay** (PIN) · **tap** (Yes first).

| Part | Actions | Today | Ends | Phase |
| --- | --- | --- | --- | --- |
| **Sales** | Record a sale | ✅ | at once | VT3, built |
| | Sale part paid, by transfer said after, on another day | ✅ | tap | VT3, built |
| | Today's, this week's, best sellers, what a person sold | ✅ | answer | VT3, built |
| | Hand over a shift | ✅ | tap | VT7, built |
| **Stock** | Add, count, take off, how many, what is low | ✅ | at once / answer | VT3, built |
| | Finished, "don finish", eaten, stolen, given out | ✅ | at once | VT3, built |
| | Something new to count | ✅ | tap | VT3, built |
| **Money** | Spent | ✅ | at once | VT3, built |
| | Bought, paid for, used, "transport 2,000" | ✅ | at once | VT3, built |
| | Money received from someone | ✅ | tap | VT1, built |
| | Cash in or out, till to bank | ✅ | at once | VT3, built |
| | Money in, balance, biggest spending, statement | ✅ | answer | VT3, built |
| **Debts** | They owe me, they paid, who owes | ✅ | at once / answer | VT3, built |
| | Send a balance, remind one, remind everyone | ✅ | Send | VT3, built |
| | I owe them | ❌ (a note, not in the books) | see D2 | VT1, built |
| **Invoices** | Make, send, paid, void | ✅ | Send / tap | VT3, built |
| | List unpaid, has it been paid | ✅ | answer | VT3, built |
| **Paying** | A person, an account | ✅ | Pay | — |
| | Airtime, data, light, TV, "my" number or meter | ✅ | Pay | VT3, built |
| | Payments made, saved payees | ✅ | answer | VT7, built |
| **Payroll** | Who is on it, add someone, bonus, deduction, pay | ✅ | tap, then its approvals | VT7, built |
| **Orders** | Open orders, one order, ready, delivered, paid, refund | ✅ | answer / Send | VT5, built |
| | Accept, decline, cancel | ✅ | tap | VT5, built |
| **Riders** | Who is free, add, give, take back, today's deliveries, offer all | ✅ | answer / tap | VT5, built |
| | A rider's own steps | ✅ | at once | — |
| **Bookings** | Today's, move, cancel, did not come, a day off | ✅ | answer / tap | VT5, built |
| **Products** | Add, price, up or down by, hide, show, add a service, price lists | ✅ | tap / answer | VT6, built |
| **Shop page** | See it, its link, hours, close, open, other pages | ✅ | answer / tap | VT6, built |
| **Suppliers** | List, add, order, goods received, pay, deliver to, bills | ✅ | answer / tap | VT6, built |
| **Staff** | Give a task, my tasks, done, approvals waiting | ✅ | Send / answer | VT7, built |
| | Clock in and out, who is at work, invite someone | ✅ | at once / answer / tap | VT7, built |
| **Lists** | See, find, add, make | ✅ | answer / tap | VT7, built |
| **Saved things** | Save, ask, share, remind me, my reminders, import | ✅ (import opens its page) | tap / answer / Send | VT7, built |
| **Automations** | Run, status | ✅ | tap / answer | VT7, built |
| | Build, pause | ✅ (build needs AI) | continue in chat / tap | VT7, built |
| **Schools** | Who owes, a balance, today's fees, a payment | ✅ | answer / at once | — |
| | Remind parents, students in a class, clearance | ✅ (VT8) | Send / answer | VT8 |
| **Linked businesses** | Message one, order from one | ✅ | Send / tap | VT6, built |
| **Account** | Switch business, language, plan, minutes left, help, a person | ◐ (switching is in the app; no person to pass to) | tap / answer | VT7, built |
| **Any page** | "Open payroll", "take me to settings" | ✅ | a button that opens it | VT7, built |
| **Personal space (You)** | Pay a person or account; save, ask, remind | ❌ (no voice there) | Pay / answer | not yet |

**The 55 with no spoken reading.** Sales: week, handover. Stock: low, new, count (some words were added by hand in VC4). Products: add, service, price lists. Page: see, hours, shut, other pages. Orders: open, refund. Riders: list, add, today, offer all. Bookings: today. Suppliers: list, received, add, deliver, bills. Money: week, invoices. Paying: list, payroll, payees. Debts: list. Staff: mine, approvals. Lists: all, find, add, new. Automations: status, build, run. Saved: all, add, reminders, share, import. School: students, debtors, balance, today, remind, pay, clearance (the school's own word reader covers some). Account: switch, language, sign in, plan.

**Never by voice; voice opens the page instead** (D5): passwords, PINs and passkeys; changing a bank account; a member's rights or removal; approving payroll or a payment batch; publishing results; API keys, connections and billing; deleting anything for good.

**Asked for, but I found no such feature in Taskiem** (to confirm when the phase starts): a booking made by the owner for a customer; one message to all customers; profit for the whole business; money the business owes someone not linked; a customer's return; VAT owed. Voice cannot offer these until they are built (D6).

## 5. The phases

### VT1: never record what did not happen (first): built

With four fixes from the hearing test (VT10): full stops, small numbers in words, thousands with no comma, other signs for naira.

| Task | Fix | Test |
| --- | --- | --- |
| `vt-happened` | One check before anything is recorded at once: did it happen? Plans (will, want to, need to, plan to, going to, "I go sell"), conditions (if, when I), near misses (almost, nearly) and denials record nothing. They are kept as a note, with its day. For every at-once action, in all five languages. | Every form with every at-once action: nothing recorded. |
| `vt-direction` | Who owes whom, and who paid whom, read from the words. "We owe Bisi" is never Bisi's debt. | §2's three, and with each name order. |
| `vt-received` | "Received 50,000 from Bisi" is money, not stock: asked whether it pays what Bisi owes. | Money and goods both. |
| `vt-odd-price` | An amount far from the item's price (₦45 for a ₦45,000 bag) waits: "₦45, or ₦45,000?" as taps. | Both taps. |
| `vt-day` | "Yesterday", "on Monday" set the record's day, or ask. | The day in the books. |

### VT2: nothing lost, and a test that stays: built

As built: [voice.md §41](voice.md). **Score on 24 December 2026: 104 of 250** in `evals/voice/said.jsonl` (79 of §1's 225, all 25 of VT1's and the menus'), and **10 of the 50 unseen**. Every sentence not yet right is marked with the phase that is to fix it. §1's 62 were marked by hand and more kindly, so the two are not to be compared; from here on this score is the one to watch. The unseen score is much the lower: most of what people say in their own way is still not read, which is VT3's work. None of the 300 put a wrong record in the books.

| Task | Fix | Test |
| --- | --- | --- |
| `vt-corpus` | The 225 sentences and VT1's become `evals/voice/said.jsonl`: the words, what should happen, the values. Scored per area; run in CI; a score may not fall. 50 more are written by someone else and never looked at while building, so we do not only learn the test. | The gate fails on a worse score. |
| `vt-before-note` | The chat's commands are tried before words become a note. A note is only what nothing reads. | Every phrase the menus teach, said and typed, ends alike. |
| `vt-no-silence` | "Kept, nothing to do" is only for thanks and talk. Words asking for something Taskiem cannot do say so, with the nearest thing it can. | "How much profit did I make" never answers "Nothing in your catalogue is called profit". |

### VT3: the everyday sentences: built

Sales, stock, money, debts, invoices and bills as people say them, English and Pidgin: "I bought fuel 5k", "transport 2,000", "I paid the electrician 15k", "indomie don finish", "how much Bisi dey owe me", "remind everybody owing me", "recharge my phone", "pay my light bill". The questions: what sold, what came in, what went out, who paid, what is unpaid.

As built: [voice.md §42](voice.md#42-the-everyday-sentences-as-built-vt3). **Score on 24 December 2026: 151 of 250** in `said.jsonl` (104 before) and **27 of the 50 unseen** (10 before). 146 more everyday sentences were written for this step, in `everyday.jsonl`: 144 are right (18 before). They were used while building, so that figure is flattering; the unseen one is the honest measure, and it says about half of what people say in their own way is still not read. None of the 446 put a wrong record in the books. No sentence is still marked for VT3.

### VT4: "no, it was 3": built

| Task | Fix |
| --- | --- |
| `vt-last` | Voice remembers the person's last few records for ten minutes: theirs only, in that business only. |
| `vt-undo` | "Undo that", "cancel that sale", "delete the last one": undone, and says what was undone. |
| `vt-correct` | "No, it was 3", "change that to 6,000", "it was transfer, not cash": the record is undone and made again, one line saying before and after. |
| `vt-again` | "Same for Indomie, 2 cartons"; "what did I just record?" |

A message already sent, a payment made and stock counted since are never undone this way: said why, with the page.

As built: [voice.md §43](voice.md#43-no-it-was-3-as-built-vt4). **Score on 24 December 2026: 158 of 250** in `said.jsonl` (152 before) and still **27 of the 50 unseen**: this step adds what can be said after a record, not new ways to say one. No sentence is still marked for VT4.

### VT5: orders, riders and bookings by name: built

One finder for all three: by customer, by what was ordered, by "the last", "the new one", "today's". Then every order, rider and booking action in §4. Two that fit are asked. The customer is told only on Send.

As built: [voice.md §44](voice.md#44-orders-riders-and-bookings-by-name-as-built-vt5). **Score on 24 December 2026: 182 of 250** in `said.jsonl` (158 before): orders 19 of 19, bookings 7 of 7. Still **27 of the 50 unseen**. The test businesses for the shop and for bookings now have the orders service, as every real one does; without it none of their order or booking sentences could be read. No sentence is still marked for VT5.

### VT6: products, shop page and suppliers: built

Every action in §4 for the three, and messages and orders to linked businesses. "Increase rice by 2,000", "close till Monday", "Dangote delivered 20 bags". All changes to the shop ask first.

As built: [voice.md §45](voice.md#45-products-the-shop-page-suppliers-and-linked-businesses-as-built-vt6). **Score on 24 December 2026: 201 of 250** in `said.jsonl` (182 before): all 19 sentences marked for this step. Still **27 of the 50 unseen**: this step was for the shop and its suppliers, not for new ways to say the everyday things. The practice shop was given a published page and an unpaid delivery from Dangote so that the sentences have something to be about.

### VT7: staff, payroll, lists, saved things, account, any page: built

Each action in §4. "What can you do?" answers with five things *this* person can say in *this* business. "Open payroll" opens it. What §4 says is never by voice opens its page.

As built: [voice.md §46](voice.md#46-staff-payroll-lists-saved-things-the-account-and-any-page-as-built-vt7). **Score on 24 December 2026: 243 of 250** in `said.jsonl` (201 before). Seven of its expected answers were changed first, as they asked for what the practice shop cannot give: payroll is not connected there, nothing is saved, and one "undo that" now rightly drops the reminder before it. No sentence is still marked for VT7; the 7 left are the school's (VT8). On sentences nobody had built for, **about half** are read (39 of 70, then 35 of 70); those are now `office.jsonl`, and what is not read is marked for VT9. Still **27 of the 50 unseen** in `holdout.jsonl`: this step was not for sales and stock.

### VT8: schools: built

Reminders to parents (held), students in a class, clearance, two students of one name, a payment naming the class.

As built: [voice.md §47](voice.md#47-schools-as-built-vt8). **Score on 24 December 2026: 250 of 250** in `said.jsonl` (243 before), so no sentence there is marked open any more. Those were written with the plan, so it says only that what was planned is built. On school sentences nobody had built for, read once before any change: 20 of 60, then 38, 47 and 43 of 60 as it was widened, and **67 of 80** on the last set. All 320 are now `school.jsonl`. Two things asked for in schools are not built because Taskiem has nothing to do them with: a daily register, and a notice to a whole class's parents (question 3 for the founder in [schools-in-the-chat.md](schools-in-the-chat.md)).

### VT9: AI for the rest: built, not measured

After VT3 to VT8, what is still not read goes to the AI reader: it picks an action from the list and copies values from the words. It may not invent a name or an amount, and what it reads always asks before recording. Measured on the test: how many more are right, how many wrong, the cost of each command, the time added. Then D3 is decided on figures.

As built: [voice.md §48](voice.md#48-the-ai-reader-as-built-vt9). The measuring run is ready and waits for the AI key (N6). Of the 1,021 sentences, about 100 reach the reader; the rules read the rest.

### VT10: hearing: built, no service chosen yet

As built: [voice.md §49](voice.md). **The names and the unsure words are done; the services are ready to compare.** What is left needs people: the recordings (§6.1, [how](../../evals/voice/recording.md)) and a key for each service. **OpenAI turns the model used by default off on 26 February 2027**, so the choice has a date.

| Task | What |
| --- | --- |
| `vt-clips` | `evals/voice/clips`: recordings with consent, each with its true words and result (§6.1). Kept in private storage, never in the repository. |
| `vt-compare` | The same clips through each speech service considered: words right, names right, **amounts right**, time, cost, and whether it takes the phone's and WhatsApp's formats. |
| `vt-names` | Products, staff and riders sent as hints (as today); a misheard name matched to the business's own. Customers' names stay on Taskiem. |
| `vt-unsure` | Where the service says how sure it is, an unsure amount or name waits for a tap. |

**A first hearing test (23 December 2026).** 72 sentences read by three made voices with Nigerian accents (216 clips), through an open copy of Whisper (large-v2) and ElevenLabs Scribe, then what Taskiem did with the words as heard.

| | Whisper | Scribe |
| --- | --- | --- |
| Amounts heard wrong | 0 | 0 |
| Names heard wrong (of 93) | 58 | 0 |
| Pidgin "don" heard as a no (of 9) | 8 | 1 |
| Naira written as $ | 34 | 0 |
| Taskiem did the same as with the true words, before VT1 (of 216) | 141 | 187 |
| The same, after VT1 | 156 | 211 |

It is a guide, not a choice: the voices were made by ElevenLabs, so Scribe was hearing its own, and the open Whisper stands in for the service. Real recordings decide.

### VT11: speed, and how it does in real use: built, no real figures yet

As built: [voice.md §50](voice.md#50-speed-and-how-it-does-in-real-use-as-built-vt11). The page is **Voice** in the operator console.

Time from the end of speaking to the line on screen, in parts (upload, hearing, reading), as a middle and a slowest-in-20 figure. Counts, never words: undone, corrected, asked, not read, by area and language. A page for the team. It can start any time.

### VT12: languages: built as drafts, not checked

As built: [voice.md §51](voice.md#51-yoruba-hausa-and-igbo-as-built-vt12). It reads 26 of 60 sentences it had never seen, and always waits for a tap. Still to do: native speakers' checks (N4, with `go run ./tools/voicesheet`), clips in each language, and §7.

VT1 to VT8's words in Yoruba, Hausa and Igbo, checked by native speakers, then clips in each. A language is *beta* until it passes §7.

### Order

**VT1 → VT2 → VT3 → VT4** first: they make what owners do all day safe and dependable. Then VT5 to VT8, in the order the founder's customers need. VT9 after VT8, or sooner if VT3's score stalls. **VT10 depends on the recordings, so collecting starts now.** VT11 beside any phase. One pull request a phase; VT1 on its own, so it reaches owners soonest.

## 6. What is needed from the founder

| # | What | For | When |
| --- | --- | --- | --- |
| N1 | **Recordings** (§6.1) | VT10 | Start now |
| N2 | **The speech service's account** and its data agreement (needs-people L5), and which model staging uses today | VT10, VT11 | Before VT10 |
| N3 | **20 to 50 real sentences** owners have said or typed, names changed | VT2's test | During VT1 |
| N4 | A native speaker each for Pidgin, Yoruba, Hausa and Igbo | VT1's and VT12's words | Pidgin first |
| N5 | iswallet's staging account | Bills by voice, end to end | During VT3 |
| N6 | The AI key as the repository secret `ANTHROPIC_API_KEY`, for the measuring run; then AI switched on for a staging business | VT9 | Now |

### 6.1 The recordings

- **Who:** 10 to 15 owners or shop staff, men and women, different ages and home languages. At least three speaking Pidgin as they normally do.
- **What:** about 20 each. Give the situation, not the sentence ("You sold two bags of rice to a woman who paid half"), so they say it their own way.
- **Where:** their own phone, half in a quiet place and half in the shop, market or beside a generator.
- **With each:** what was really said, written down; phone type; quiet or noisy; language.
- **Consent:** each signs that the clip is used only to test Taskiem's hearing and can be deleted on request. **Made-up names, phone and account numbers only.**
- **How many are enough:** about 200 clips can choose between services. They cannot prove [voice §21](voice.md#21-how-we-know-it-works)'s bar: showing fewer than 1 wrong record in 200 takes about 600 records with none wrong. The rest comes from VT11.

## 7. When it is top notch

| Measure | Today | Target |
| --- | --- | --- |
| Sentences saved wrongly | All 12 found are fixed (§2) | 0 |
| Useful, everyday areas (sales, stock, money, debts, invoices, bills) | 41 of 87 (47%) | 90% |
| Useful, all areas | 62 of 225 (28%) | 85% |
| Useful, sentences never seen while building | not measured | within 10 points of the above |
| Asked for something and lost in silence | many | 0 |
| Amounts heard right | not measured | set after VT10's comparison; the bar is voice §21's |
| End of speaking to the line on screen | measured from VT11 on; no real figures yet | proposed 3 s for a short sentence on good network; set on the first month of real figures |

## 8. Decisions for the founder

| # | Question | Recommended |
| --- | --- | --- |
| D1 | "I will sell…", "I need to spend…": what becomes of it? | A note with its day. Never a record. |
| D2 | "We owe Bisi 40,000": Taskiem keeps bills from linked businesses, but I found no place for this. | In VT1, a note that says it was not added to the books. Then build "Who I owe" as its own feature. |
| D3 | AI reading for voice on every plan, Shop and Shop Plus too? | Decide when the voice measuring run has been made (voice §48). Neither has any AI allowance today. |
| D4 | "Undo that" and "no, it was 3": at once, or a tap first? | At once within ten minutes, saying what changed, with a way back. A tap for a big amount. |
| D5 | §4's list of what is never done by voice? | As listed; voice opens the page. |
| D6 | Which missing features to build, and in what order? | Who I owe, customer returns, a booking made by the owner. One message to all customers later, with its own limits. |
| D7 | Should Taskiem speak its answers aloud, for busy hands? | Not now. After VT11, once the answers are right and quick. |

## Appendix: the sentences

Kept here until VT2 makes them the test. **Bold** was useful.

- **Sales:** **sold 2 bags of rice for 90,000 cash** · **I sold two bags of rice ninety thousand naira cash** · **I just sold 3 cartons of indomie to Mama Tunde** · **sold rice 2 bags and indomie 1 carton** · Mama Tunde bought 2 bags of rice, she paid 50k and will pay the balance on Friday · **I don sell two bag of rice for 90k** · customer bought one bag rice transfer · **please record that I sold five cartons of Indomie today** · **um so I sold like 2 bags of rice this morning for 90 thousand** · **sold 2 bags of rice at 45k each** · **sold half bag of rice 23,000** · **sold 1 bag of rice on credit to Bisi** · Sold two bags of rice to Bisi for ninety thousand naira. She paid by transfer.
- **Money:** **spent 5,000 on fuel** · I bought fuel five thousand naira · I paid the electrician 15k · we used 5,000 for diesel · I buy fuel 5k · transport 2,000 · paid shop rent 250 thousand · received 50,000 from Bisi · **how much did I make today** · **how much did we spend this week** · what's my balance · how much profit did I make this month · how much money came in yesterday · **how did we do this week** · how much is in my account · send me my statement for November · how much did I collect by transfer today · what did I spend most on this month · **cash in 50k** · I took 10,000 from the till · bank 200,000 from the till · who paid me today · how much VAT do I owe · send my report to my accountant
- **Debts:** **Bisi owes me 5,000** · **Bisi is owing me five thousand naira for rice** · **Bisi paid me 2,000** · **Bisi don pay 2k** · **who is owing me** · who owes me money · **how much is Bisi owing me** · how much Bisi dey owe me · remind everybody that is owing me · remind Bisi to pay me · Bisi has paid everything · send Bisi her account statement
- **Invoices:** **invoice Bisi 2 cakes at 5,000 and delivery 1,500** · create an invoice for Bisi for 20,000 for catering · **make invoice for Bisi, twenty thousand naira, catering service** · **send Bisi an invoice of 20k** · **bill Bisi 10,000 for hair** · **send Bisi's invoice** · has Bisi paid her invoice · show me unpaid invoices · **void the last invoice for Bisi** · how many invoices are unpaid · **Bisi paid her invoice by transfer**
- **Stock:** **we counted 18 bags of rice** · rice remain 18 bags · **I have 12 bags of rice left** · **how many bags of rice do I have** · how much is a bag of rice · **add 10 bags of rice** · **I bought 10 bags of rice at 40,000 each** · we received 20 cartons of indomie from the supplier · **change the price of rice to 48,000** · **rice is now 48,000 naira** · rice is finished · indomie don finish · **2 bags of rice spoilt** · rat ate one bag of rice · **what is running low** · **what should I restock**
- **Paying and bills:** **send 5,000 to Bisi** · transfer five thousand naira to Bisi · **pay Bisi 5k** · **buy 500 naira airtime for 08031234567** · recharge my phone with 1000 · buy me 2gb data · buy light 5,000 · pay my NEPA bill · renew my DStv · pay salaries · send money to my wife
- **Automations:** **run Salary reminders** · run the salary reminder · start the salary reminders automation · **did salary reminders run** · **what ran today** · **did anything fail today** · every Friday remind people who owe me · remind me every morning to check stock · stop the salary reminders · send me a sales report every evening
- **Everyday mix:** remind me to call Bisi tomorrow at 10 · **note that Bisi wants 5 cakes on Saturday** · **Bisi wants to order 3 cakes for Saturday** · what orders do I have today · book Bisi for hair on Friday 2pm · cancel Bisi's booking · what did I sell today · what sold the most this week · undo that · delete the last one · no it was 3 bags not 2 · **thank you** · **good morning** · how do I add my staff · **sold 2 bags of rice for 90,000 and spent 5,000 on fuel**
- **Follow-ups:** **sold 2 bags of rice for 90,000 cash** · sorry it was 3 bags · cancel that sale · **spent 5,000 on fuel** · change that to 6,000 · same thing for Indomie, 2 cartons · what did I just record · repeat that
- **Orders and riders:** what orders do I have · any new orders · show me Bola's order · **mark (code) ready** · Bola's order is ready · **give (code) to Musa** · give Bola's order to Musa · who is free to deliver · where is Musa · Musa has collected the order · Bola has paid for the order · **refund (code)** · cancel Bola's order · today's deliveries · add Sule as a rider 08031110099 · take the order back from Musa · Bola's order has been delivered · accept the new order · how many orders did we get this week
- **Bookings:** book Bisi for a haircut on Friday 2pm · what bookings do I have today · who is coming tomorrow · move Bisi's booking to 3pm · cancel Bisi's booking · I'm not working on Saturday · Bisi didn't show up
- **Products:** add a new product, meat pie, 1,500 naira · add meat pie to my shop at 1500 · change rice to 48,000 · increase the price of rice by 2,000 · rice is out of stock, remove it from my shop · **hide indomie** · show indomie again · do 10 percent discount on rice · add a service, haircut 3,000, 30 minutes · show me my price list
- **Shop page:** show me my shop page · send me my shop link · we open 8 to 6 on weekdays · we are closed today · close the shop till Monday · open the shop · how many people visited my page today
- **Suppliers:** who are my suppliers · add Dangote as a supplier 08031230000 · order 20 bags of rice from Dangote · Dangote delivered 20 bags of rice · we owe Dangote 400,000 · how much do I owe Dangote · I paid Dangote 200k cash · what bills do I have to pay this week
- **Staff:** tell Tunde to sweep the shop before 8am · give Tunde a task to count the stock tomorrow · **what are my tasks** · I have finished sweeping · what is waiting for my approval · approve Tunde's request · who is at work today · I'm at work · I'm closing for today · hand over my shift to Tunde · add Kemi as cashier 08035550001 · how much did Tunde sell today
- **Payroll and messages:** pay salaries for December · who is on payroll · add Kemi to payroll, 80,000 a month · give Tunde 5,000 bonus · deduct 2,000 from Tunde · who have I paid this week · send Bisi a message that her cake is ready · tell all my customers we open on Saturday · give me a payment link for 20,000 · refund Bisi 3,000
- **Lists:** show my lists · make a list of my wholesale customers · add Bisi to my wholesale customers · find Bisi's phone number · what is Bisi's address
- **Saved things:** save my account number 0123456789 GTBank · what is my account number · save this address, 12 Admiralty Way Lekki · remind me on 30 December that my shop rent is due · what are my reminders · share my account number with Bisi · when does my CAC expire
- **Account:** switch to my other business · change language to Pidgin · what plan am I on · upgrade my plan · sign me in on my laptop · how many voice minutes do I have left · what can you do · I need help, I want to talk to a person
- **Schools:** **who hasn't paid school fees** · **how much is Tolu Okafor owing** · **how much fees did we collect today** · **Tolu Okafor paid 50,000 cash for school fees** · **Tolu's mother brought fifty thousand** · remind parents that owe fees · is Ike Okafor cleared for exams · how many students are in JSS 2 · Ada Obi in JSS 2 paid 20k transfer · mark Tolu absent today · send a message to all JSS 2 parents that school closes Friday · show me students in JSS 1
