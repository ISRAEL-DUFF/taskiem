# Understanding messages: one engine for every feature

Status: **phase 1 built** (2 December 2026): the engine (`engine/understanding`), payments on it (`POST /v1/payments/read`, Save as, Add to the list, lists to pay, forwarded messages), the corpus and its score (`evals/understanding`). Later phases below.

## Why

The founder, December 2026: "The NLP ability of Taskiem chat is quite low. In payments it can't properly detect simple patterns such as `0123456789 Access, Francise John` … I don't want a quick fix, I want an intelligent system."

What was there: each feature read messages with its own regular expressions (payments, places, contacts, the chat's commands). On the payments corpus below, the old reader (`saved.Read`) found most numbers (96%), but the **name only 23% of the time** (only when written as "Account name: …" or alone on a line), amounts 79%, and banks 89%, by about forty exact words ("Acess", "zenit", "moniepont" were missed). Every new feature would have added more expressions, each with its own gaps.

## What it is

One pipeline every message can go through, in layers. Each layer is plain code that works without a model; the model is a last, checked step.

| Layer | What it does | Where |
| --- | --- | --- |
| 1. Clean and cut | Curly quotes, dashes, odd spaces, WhatsApp's `*bold*`, bullets and bars set aside; the words cut into tokens, each kept as written (spans point at it), folded (lower case, no tone marks: "Ẹ jọ̀ọ́" is "e joo") and with shorthand spelt out ("acct", "a/c", "acc" are account; "pls", "abeg", "biko" are please; "bnk" is bank) | `normalise.go`, `lexicon.go` |
| 2. Recognisers | Each finds one kind of thing and **checks** it, giving a value, its span, how sure it is (0 to 1) and how it knew | `numbers.go`, `banks.go`, `names.go`, `dates.go`, `known.go` |
| 3. Frames | A feature's typed reading (a bank account to pay: number, bank, name, amount, what for), filled from the entities, with how sure it is, what is missing and what is in doubt | `frames.go` |
| 4. The model, grounded | Only when the rules are unsure of something that looks like something to do: asked through `engine/ai`, numbers masked, and every value it gives checked again by the recognisers | `model.go` |

The engine holds no database, vault or principal (as `engine/ai`): the API passes in what the business has (its payments provider's banks, its customers, staff, riders, suppliers, saved payees, products) and gets readings back.

### The recognisers

- **Account number.** Ten digits, however spaced or dashed ("0123 456 789", "012-345-6789"), on one line. Not one when a word before or after says it is a reference (order, ref, tracking, invoice, receipt, ticket, code, token, meter, waybill, ID…), when stuck to letters ("FT2611305566"), when it is a phone, or part of a longer number (a card, a session ID). Believed when a word says account, a bank is named nearby, a word of paying is there, or it is alone; ten digits among other words with none of these are not taken for an account (the chip does not show on "Chidi said 1234567890"). In a list to pay (`Options.Paying`) ten digits are its account unless a word says reference. The NUBAN check digit, against the named bank's CBN code, raises confidence when it fits; it is a signal, never a gate (some providers' numbers are not NUBANs).
- **Bank.** Two layers. Taskiem's own **directory** of the banks people pay most (about fifty: commercial, microfinance and payment service banks), each with its full name, CBN code and the names people write ("GTB", "GTCO", "Guaranty", "FBN", "ALAT", "Paycom", "Monie Point", "9 PSB"); and the **full list** (`engine/understanding/data/banks_ng.json`, about 690 institutions: commercial, merchant and non-interest banks, payment service banks, about 500 microfinance banks, mortgage banks, finance companies, wallets), from a payments provider's bank list, written by `go run ./tools/banklist -in list.json` (names tidied, the same bank listed twice kept once, the CBN's own accounts left out; `-check` says what was added, renamed or gone). Each directory entry names the list codes it stands for; every other bank in the list is read by the short name its full name gives ("Ekondo Microfinance Bank" is "Ekondo"; "Al-Barakah" also "Al Barakah"), **only** beside a word that says what kind of bank it is ("Ekondo MFB", "Abbey Mortgage", "Akwa Savings and Loans": the word picks between banks of one name, so "FCMB MFB" is FCMB's microfinance bank and "FCMB" is FCMB), beside "Bank" (less sure for an everyday word: "Peace Bank"), or right beside an account number or after "Bank:" ("0123456789 Ekondo"). Short names that are everyday words, places or people's names ("Peace", "Light", "Standard", "Destiny", "Chibueze") are never read by themselves, nor are payments companies people talk about ("through Interswitch"). Then the payments provider's own list (`list_banks`), where the business has one: matched to ours by full name first, our directory before the full list; a bank only the provider lists is found by its listed name, and every bank read carries the provider's code. A misspelling one letter off (two for long names) is read ("Acess", "zenit", "moniepont", "fristbank"; "Ekondu MFB" only with the word after it), never for a short word, a name or an everyday word ("Kunle", "kudi"). **When two banks are as close, neither is picked:** the reading says both (`unsure: ["bank"]`, and the Pay sheet lists those banks first). The list's codes are NIBSS institution codes, not CBN codes: the check digit is worked only for banks whose CBN code is known.
- **Amount.** "45k", "1.2m", "₦45,000", "N45000", "NGN 5,000.00", "#8000", "45 thousand", "250,000 naira", "5,000/=", "Amount: 75000", or a number after a word of paying ("send 45000"). Not "2 bags", "order #12345" or "INV-2291". Of several amounts, the one after a word of paying, or the one labelled; none when it is not clear which ("5k or 10k").
- **Phone, email.** Nigerian numbers as people group them, E.164 out; emails. In a message, "234…" without "+" is a phone too (sign-in still asks for "+", as the web and the app do).
- **Address** (phase 2): its street, area, local government, state and landmark; see Places below.
- **Date and time,** Lagos time: "tomorrow 3pm", "next Friday" (next week's), "on Friday", "end of month", "in 3 days", "15th", "Dec 25th", "15/01", "2026-12-20", "noon". A weekday before a capitalised word is a name ("Sunday Etim"), unless "on" or "by" says it is a day.
- **Name,** three ways, surest first: by a **label** ("Name:", "Acct name", "A/C name", "Beneficiary", "Receiver", "in the name of", or a label alone on a line with the name on the next, as receipts read from photos); by **layout** (a line that is only a name); by **elimination** (what is left of the line once the number, bank, amount, what it is for and the filler words are taken out). What is left must look like a name: one to four words of letters (six for a business: "Bright Stores Ltd", "Chop Life Kitchen"), no everyday word, written as names are (capitalised or in capitals), or among about 360 common Nigerian first names and surnames. The list is a signal, not a gate: "Francise" (a typo) and "Tamunotonye" are read by how they are written; in a message written all in lower case, words beside the account count. Titles come off ("Mrs Bisi Adeyemi" is Bisi Adeyemi; "Mr Okoli" is Okoli), except in a business's name ("Mama Put Ventures"). Initials stay ("A. Bello").
- **The business's own things** (`Options.Known`): by name or nickname, `@name`, one letter off in a longer word; two that fit as well are both said.
- **What for**: "for rent", "for the goods", a receipt's "Narration". "for" before a number or a name is "to" (Pidgin), not a purpose.

The word lists cover English, Pidgin, Yoruba, Hausa and Igbo (please, send, pay, to and the small words around them). Those in the four languages are drafts, as `engine/lang`'s are, until native speakers review them.

### Frames: how a feature plugs in

A feature declares the reading it wants as a `Frame`: its type, its fields (each a kind of entity, needed or not, an anchor without which there is no reading, the choices of a choice field) and examples, which are tested. `Analysis.Fill(frame)` gives a `Reading`: the values, `found`, `missing`, `unsure`, a confidence, `by` (rules, or rules+model) and `ask_model`.

Payments' frame is `PayAccount`. **The chat's catalogue is a frame too**: `actionFrame` (`api/chat_understanding.go`) turns an action's fields into one by kind (account, bank, money, phone, a choice, a saved payee, rider or product from the business's own, a person's name), so "pls send 45k to 0123456789 gtb chidi okeke for stock bought" fills Pay an account number's number, bank, amount and what for. A new feature adds its fields to the catalogue (or declares a frame), adds its examples, and gets the readers; a new kind of thing is a new recogniser, tested on its own, and every frame that names the kind gets it.

### The Taskiem chat (phase 3)

A message to Taskiem's own chat that no command recognised is read by the engine **before** the model (`api/chat_engine.go`):

1. **The words pick the action.** Each action the engine reads has the words that say it (`chatIntents`): "send", "pay", "transfer" and their Pidgin, Yoruba, Hausa and Igbo words for paying; "owes", "owing", "dey owe" for a debt; "paid", "don pay" for a payment against one; "balance" or "what she owes" to send a customer theirs; "invoice"; "spent"; "cash in", "cash out". Words that say it is not ("who owes", "I paid") rule it out, and an action needs what it cannot be without: an account number for *Pay an account number*, a saved payee **and** an amount for *Pay someone*, an amount for money spent. Only the actions the person may use here are read. A weightier word wins ("send Ada her balance" is the balance, not a payment); an account number makes a payment to it over a payee of the same name; two as good: neither is picked.
2. **The readers fill it.** The action's fields as a frame (`engineFrame`: a field's kind and, for one of the business's own things, the kinds that fill it, so a payee field is never filled by a saved place). A person's name the readers left ("remind Ngozi of what she owes") is read from the words written as a name (`NameRuns`), with the title people call them by kept ("Mama Tunde", "Iya Bisi"); free words after their word ("spent 12k **on** diesel", "invoice Kemi 18,500 **for** hair braiding") with `After`; what a payment is for, as the Pay forms' choices ("for transport" is a delivery).
3. **Sure: done with no model.** Every needed value read and none in doubt, it is done as the menu's row would be: what only shows something at once, what changes something after the person's Yes, and a payment never without their PIN or passkey (the same paths as the model's answers).
4. **Not sure: the model, told the engine's reading.** A value missing or two actions as likely, the model is asked as before, with one more line: "Taskiem's own reading of the message (it may be wrong; the message decides)", naming the action and the values read, never an account's number. With no model (none, off on the plan, out of budget), the engine's action is asked for the rest.
5. **The model's values are checked.** Whatever action the model answers, each value of a field the engine reads is checked against the message (`Analysis.Check`): an account number among its digits and not a phone or reference, a bank it names, money it says, a name written in it; a saved thing must be one of the person's own of the field's kinds (the message may call it otherwise: "wetin be mama number?" is @mum). Fields the engine does not read yet (riders, products, an order's number, a choice) pass as before, checked by the action's questions. One it does not hold is not used: the engine's own value stands in when it read one ("Chinedu needs to settle 9k" stays ₦9,000 whatever the model says), else it is asked. Free words pass as they are, checked by the action's questions as before.
6. **What rules a reading out, or keeps it from being sure** (review, 3 December 2026):
   - *Not.* A word of not up to three words before the action's word, in its clause, rules the action out: "don't", "do not", "never", "not", "didn't", "hasn't", "won't", "stop", "cancel" ("don't pay Chidi", "Ada hasn't paid", "I'm not off on 25 December"); Pidgin "no" and Yoruba "ma"/"má" right before it or with one helper between ("no send", "I no go pay", "má ṣe san"); Hausa "kar", "kada", "ban"; Igbo "ejela" and the other e…la forms (the Hausa, Igbo and Yoruba words are drafts). The model or the menus read it.
   - *Money to the owner.* "send me", "dash me", "nye m", "send 5k to me", or the payer named before "should/go/to send" ("Chidi should send me 5k", "tell Chidi to pay") is not a payment by the owner: no reading.
   - *Questions.* A message that starts with a question word (how, what, when, where, why, who, which, is, are, do, does, did, has, have, should, shall) or ends with "?" is asked, not told: no reading, for every action. "Can you / could you / will you …" is a request; "do not …" says not to.
   - *In doubt, asked.* Two amounts of money ("5k or 10k", "50k, sorry I mean 5k", "2k for delivery and 3k for a bill"): the amount is in doubt. One of the person's saved things one letter off ("pay emeke" for @emeka): read, never sure. What the engine read in doubt is never used: with no model, or the model's value refused, it is asked.
   - *A weightier word.* When a weightier action's own words are said ("send Chidi an invoice for 5k"), a lighter one is never done; the weightier is picked and asked for the rest.
   - *Forwarded.* A forwarded message is someone else's words: never done by the engine, and not asked for the rest (forwarded account details are still offered to pay, as before).
   - *A payee must be named.* A model's saved payee is used only when the message names it (its name, a nickname, or one letter off); a person's name only when the message writes it as a name ("owes" is not one). A possessive is dropped ("Ada's balance" is Ada).
   - *Bookings by whole names.* A booking is found by whole words of its customer's name ("Ada" is not Adaeze); the cancel and move prompts name the customer.

### Things: sales, stock, customers' orders (phase 4)

**The item reader** (`engine/understanding/items.go`) reads lines of things with no catalogue: "I sell 3 bag rice and 2 carton indomie, 45k cash" is 3 × bag × rice and 2 × carton × indomie. How many as digits or words ("two", "a", "dozen"), the unit as people write it ("ctn", "pcs", "paint", "derica"), the name as written; a small number before a thing is how many even when the amount reader took it ("3 bread"), and the money is what is said besides (`MoneyBesides`: "for 12k", or a plain number after the things, "2 chicken 14500 pos"). Words around them (who, the verbs of selling and counting in, how it was paid, greetings, when) are not part of a line, and a word alone that is an everyday word, a title or a unit is no thing ("per crate"). A line keeps its words as written (`Text`) for staff to see.

**In the Taskiem chat** the engine reads three more actions with it: a sale ("sold", "sell", "I don sell": `sales.sell`, its things, the money and how it was paid), stock that came in ("came in", "arrived", "received": `stock.add`, its cost only with "each", "per" or "at"), and a count corrected ("spoilt", "expired", "missing", "stolen": `stock.adjust`, one thing, less by how many, and why). A question ("how many cartons are missing?") and talk of a price ("selling price of rice") record nothing. These commands show what they will do and ask Yes themselves, so the engine's reading goes straight to them. The things are matched to the catalogue by the stock words as before (sizes asked, two that fit said).

**Things not in the catalogue are never thrown away.** In a sale, such a line is kept as written and its money recorded with the sale (no stock moves by it; `unlisted:` lines); with no amount, the amount is asked for; once recorded, adding it is one message away, at the price for one the sale says ("send *add product malt 3,000*"). Stock that came in of something new asks Do you sell it?, as before.

**Customers' orders** (`api/order_drafts_engine.go`) are read by the engine first: plainly an order (an order word, "I need", "send me", "deliver", and every line with how many), it is read with no model, with how it reaches them ("pick up", "deliver to …": the rest of the line is the address) and when; any other message goes to the model as before (a question about a price, an answer to the business's questions, an order in loose words). Lines of things with how many are an order **even when they name nothing in the catalogue**: before, such a message was not read at all. A line that names nothing is kept as written, and on the card staff:

- **pick the item**, as before;
- **add it as a new product** (`new_product`: its name from the customer's words, "3 crates of malt" is Malt, and a price; added to the catalogue on sale, for someone who looks after the page, and put on the line);
- or say **we don't sell it** (`not_sold`: taken off, and the customer is told with the order: "Sorry, we don't sell: 3 crates of malt").

**Plain orders are read on every plan** (the founder, 3 December 2026): with Orders on, a plain order is read by the engine whether or not the plan has AI; the model reads the rest only within the plan's AI and the business's budget, as before.

**A sale on credit names the customer** ("we just sold a carton of Indomie to Mama Tunde on credit", "… she will pay later"): the engine reads the name, the title people call them by kept, and the sale command writes the debt against them, as "sold … credit to Ada" does. A sale's amount (the catalogue's prices fill it) and how it was paid (cash when not said) are not needed for the engine to be sure: the sale's own confirmation shows them.

**Money for each, credit with no name, units** (review, 3 December 2026): a sale's money said for one ("3 bags of rice at 45,000 each", "@ 9,000", "45k a bag") is times how many when one thing is sold (₦135,000), and in doubt when several are. "On credit" with no customer named is not sure (who is asked), never recorded as cash. A count corrected keeps the unit said: "2 cartons indomie spoilt" is *adjust indomie -2 carton spoilt*.

**Units: how a business's things come** (`api/item_units.go`, `item_units`, migration 00840). "1 carton of Indomie is 40 pieces" in the chat keeps it for the thing (which must be the business's, counted or sold in the second unit when it says one). A sale, an order to a supplier or a customer's order in another unit than the thing is counted or sold by is converted by it ("Counted as: 2 cartons = 80 pieces."); with nothing told, the sale and the supplier's order ask how big the unit is, and a customer's line asks staff how many ("They asked for 3 crates. Malt is sold by the bottle: how many bottles?"). Staff's answer teaches it: 72 for 3 crates keeps 24 to a crate. Never guessed.

**Orders to a supplier by their lines** (`api/supplier_lines.go`): "order 20 bags of rice and 10 cartons of indomie from Dangote" (also "buy", "I need to order", "… for me") drafts a purchase order of those lines from any supplier by name, each matched to the stock it adds to and converted by its units, shown and sent on Yes as "order from Dangote" is. Something not counted yet is said, not ordered ("Not counted yet, so not on the order: malt."). One line from a linked supplier is ordered from its price list instead; "@Dangote" orders are read as before.

**Bookings in the owner's words**: "please move Bola's booking to 6 December 3pm", "cancel Tunde's appointment", "I'm off on 25 December". Moving or cancelling needs a booking word (booking, appointment, slot, reschedule); the booking is found among the business's next two months' by its customer's name (and, to cancel, its day or time), only when one fits; the time is read by the date reader. The booking commands show the change and ask Yes as before. A question ("how many bookings today?") changes nothing; a polite request ("can you move …?") is a request. Bookings are still made by customers on the page: there is no booking for staff to make from the chat.

**The words customers use are learnt.** When staff pick or add the item for a line that matched nothing, its words for the thing ("zobo", folded, without how many or the unit) are kept for the business (`order_words`, migration 00830), and the next order that says them is matched at once. Nothing of who said them is kept.

The business's own things are passed in as `Known`: the saved things the person reaches (theirs and their business's), a saved account with its title and checked name as other names ("pay Chidi Okeke" is @chidi). Customers, staff, riders and products are next.

### The model, grounded

Asked only when the rules' reading is in doubt and the message looks like something to do (a word of paying, money, ten digits): a needed field missing with words the rules could not place, two banks as close, or ten digits the rules did not believe. Through `engine/ai` (`ai.Redacted`), at low effort, with a structured answer per frame (`fits` and the fields' values, copied from the message). Then every value is checked by the recognisers:

- an account must be one of the masked numbers, ten digits, not a phone and not a reference;
- a bank must resolve to a bank **and** be named in the message (as written or misspelt): the model cannot add one;
- a name must be words of the message, contiguous, that can be a name and are not a bank;
- an amount must be one the message says; a choice one of the field's; a known thing one of the business's.

What the rules were sure of stays. What fails is dropped and listed (`refused`). An unusable answer leaves the rules' reading. In the API it runs within the plan's AI feature, the business's monthly budget (`reserveAI`) and 20 an hour a person, with a 15 second limit, and the call is recorded (`ai_interactions`, kind `understanding`) with its tokens and outcome but **no words**.

## Privacy: what leaves the server

Nothing, on the rules' path, which reads every message. When the model is asked: the message with **every number of eight digits or more replaced** before it leaves (`[NUMBER_1 (10 digits)]`, `[PHONE_1]`), so no account number, phone, BVN or card is sent (`pii.Redact` masks phones, BVNs, NINs, cards and emails but not account numbers; this masks more, and `ai.Redacted` still runs after it). The model points at a placeholder and the server maps it back. Names and banks are sent as written, as the chat's other model calls send a person's words: the model's job is to say which words are the name. Nothing is kept by the model call's record but tokens and outcome. A provider bank list is read from the business's own connection, as the Pay sheet already does.

### Places (phase 2)

**Nigeria's own list** (`engine/understanding/data/places_ng.json`): the 36 states and the FCT, with their capitals; their 774 local governments (from the npm package `nigerian-states-and-lgas` 1.0.8, ISC licence, Katsina's name and two Ogun names put right); and about 500 areas and towns people write that are no local government by name (Lekki, Wuse 2, Rumuokoro, Bodija, Trans-Ekulu…), each with its local government and state, with the names people use ("VI", "PH", "AMAC", "Wuse II"). The areas were compiled by engineering, the big cities first, and are to be reviewed (needs-people AI2). Every state is there; an area the list does not hold is still read, as written.

**An address in its parts** (`ReadAddress`, and `Analysis.AddressIn` for the address in a message after "deliver to", "address:", "my address is"…):

- **the street by its shape**: a house number or plot and a word that names a street ("No 5 Adeniyi Jones Avenue", "Plot 12B Admiralty Way", "Blk 4 Flat 2, 7 Bode Thomas St"), or "off Allen Avenue"; a place named for its road ("Ikorodu Road") is the street, not the area;
- **the area, local government and state** from the list, as written, a short form ("V.I.") or one letter off ("Surelere"), only when one place is that close; an estate ("Lekki Gardens Estate") is an area, less sure than the list's;
- **a landmark** by the words before it ("opposite Mr Biggs", "beside the filling station", "for back of the church", "after the bridge");
- **two places of one name** (Surulere in Lagos and in Oyo; Obalende, Ikeja) told apart by the state said with them; with none, the area is read and the state left out rather than guessed.

**Where it is used.** Saved places (`saved.Read`): an address in one line becomes its street, area and landmark. **Customers' orders**: the delivery address is read by it, and it picks the business's **delivery area** whose name says the address's place ("Lekki / Ajah" for an address in Lekki Phase 1, "VI & Ikoyi" for Victoria Island, by its local government when the area is not named), with that area's fee; two areas that fit as well: neither is picked, staff choose. When staff pick an area for an address the list read to a place, that place is kept for that area (`order_words`, as "zone <place>"), so the next address there is given it.

## Cost

The rules cost nothing and answer in well under a millisecond. The model is asked for a small share of messages (6 of the corpus's 295); each call is about 350 tokens in and 60 out at low effort, within the business's budget. Without a model, or with AI off on the plan or the budget spent, everything works as the rules read it.

## Evaluation

`evals/understanding/payments.jsonl`: 313 messages (synthetic seeds pending review by people, as the other suites): the founder's four, one-line and multi-line, labelled and not, the name first or last, typos in banks and names, Pidgin, Yoruba, Hausa and Igbo requests, amounts in every shape, an account with a phone, order references, codes and cards that are **not** accounts, OCR text from receipts and screenshots, WhatsApp forwards, microfinance and mortgage banks and everyday words that are bank names (`mfb`); 45 of them (`holdout`) were written after the readers, in other shapes, to check they were not fitted to the rest, and 5 (`model`) carry a recorded model answer.

- `go test ./engine/understanding` scores the rules per field (precision: of the values read, how many are right; recall: of those there, how many were read) and fails below the bar in `eval.go` (account 100% precision, 99% recall; bank 99%/99%; name 98%/97%; amount 99%/99%), or on any account read from a message that holds none.
- `go run ./tools/aieval -mode understanding` runs the rules and the model path: offline with the recorded answers (CI compares with `evals/understanding/baseline.json` at zero tolerance, as the other suites), and nightly with the real model (`.github/workflows/ai-eval.yml`).

| Field | Before (`saved.Read`), precision / recall | Rules now | With the model (recorded) |
| --- | --- | --- | --- |
| Account number | 99.2% / 95.6% | 100% / 99.6% | 100% / 100% |
| Bank | 99.5% / 89.4% | 100% / 100% | 100% / 100% |
| Name | 95.0% / 23.3% | 100% / 99.2% | 100% / 100% |
| Amount | 97.8% / 79.1% | 100% / 100% | 100% / 100% |
| Messages with no account read as one | 2 | 0 | 0 |

`evals/understanding/chat/messages.jsonl`: 96 messages (60 at first, then sales, stock, credit and bookings) to the Taskiem chat with the action the engine should pick ("" for none), its values and whether it should be sure; 25 (`holdout`) written after the rules. `go test ./api -run TestEngineChatCorpus` fails below 95% of actions and of values right, below 80% of the sure readings wanted, on any sure reading with a wrong action or value, and on any action read from a message that says none. First read of the 25 held-out messages: every action and value right; they are simpler than real messages will be.

`evals/understanding/places/addresses.jsonl`: 65 addresses across the states (Lagos, Abuja, Port Harcourt, Ibadan, Kano, Enugu, Benin and smaller towns), with Pidgin landmarks, short forms and misspellings, each with its street, area, local government, state and landmark; 15 (`holdout`) written after the reader. `go test ./engine/understanding -run TestAddressCorpus` fails on any part wrong. First read of the 15 held-out: 14 right; the miss was the label's, not the reader's (a place named for its road).

On the 45 held-out messages, first read, the rules had every number, bank and amount right and 28 of 35 names (80%); the seven misses (an initial, a title before one surname, words in lower case, a misspelt "bank" after a bank, a business name with an everyday word) became general rules, not fixes for those messages. The corpus is engineering's; real messages from dogfooding, reviewed by people, are the next measure (needs-people AI2).

## Rollout

Phase 1 is on for everyone at once: the rules replace the old reader behind the same endpoints, whose answers keep their shape and gain fields (`purpose`, `pay_for`, `confidence`, `missing`, `unsure`, `read_by`). The app and the web fill the Pay sheet's number, bank, amount, name to compare and, now, what it is for. The model path needs nothing turned on: it follows the plan's AI and the budget.

## Phases

1. **Payments** (built): the engine, `POST /v1/payments/read`, Save as and Add to the list (`saved.Read`'s bank accounts), lists to pay (`readBatchLines`), forwarded messages and replies of "pay", the corpus and its gate.
2. **Places and contacts** (built): Nigeria's states, local governments and areas as a list; the address reader (street, area, local government, state, landmark); `saved.Read`'s addresses onto it; phones in messages written "234…"; customers' orders read the delivery address and pick the delivery area and its fee, learning the places staff give an area; the address corpus and its test.
3. **The Taskiem chat** (built): the engine reads a message before the model; an action its words say with every value read is done with no model; the model is told the engine's reading, and its values are checked against the message; the person's saved things passed in as `Known`; the chat corpus and its test. Next: customers, staff, riders and products as `Known`, and more actions (riders, stock, saved things).
4. **Things** (built): the item reader; sales, stock in and corrections in the chat; things not in the catalogue kept (a sale's money recorded, adding it offered); customers' orders read with no model when plain, an order of unlisted things still an order, new product and not sold on the card, the words customers use learnt. Then: plain orders on every plan; a sale on credit names the customer; units ("1 carton of Indomie is 40 pieces") converted in sales, orders to suppliers and customers' orders, asked when unknown and learnt from staff's answers; orders to a supplier by their lines; bookings moved, cancelled and days off in the owner's words.
5. Real messages, reviewed, as the corpus; the word lists reviewed by native speakers.
