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
- **Phone, email.** Nigerian numbers as people group them, E.164 out; emails.
- **Date and time,** Lagos time: "tomorrow 3pm", "next Friday" (next week's), "on Friday", "end of month", "in 3 days", "15th", "Dec 25th", "15/01", "2026-12-20", "noon". A weekday before a capitalised word is a name ("Sunday Etim"), unless "on" or "by" says it is a day.
- **Name,** three ways, surest first: by a **label** ("Name:", "Acct name", "A/C name", "Beneficiary", "Receiver", "in the name of", or a label alone on a line with the name on the next, as receipts read from photos); by **layout** (a line that is only a name); by **elimination** (what is left of the line once the number, bank, amount, what it is for and the filler words are taken out). What is left must look like a name: one to four words of letters (six for a business: "Bright Stores Ltd", "Chop Life Kitchen"), no everyday word, written as names are (capitalised or in capitals), or among about 360 common Nigerian first names and surnames. The list is a signal, not a gate: "Francise" (a typo) and "Tamunotonye" are read by how they are written; in a message written all in lower case, words beside the account count. Titles come off ("Mrs Bisi Adeyemi" is Bisi Adeyemi; "Mr Okoli" is Okoli), except in a business's name ("Mama Put Ventures"). Initials stay ("A. Bello").
- **The business's own things** (`Options.Known`): by name or nickname, `@name`, one letter off in a longer word; two that fit as well are both said.
- **What for**: "for rent", "for the goods", a receipt's "Narration". "for" before a number or a name is "to" (Pidgin), not a purpose.

The word lists cover English, Pidgin, Yoruba, Hausa and Igbo (please, send, pay, to and the small words around them). Those in the four languages are drafts, as `engine/lang`'s are, until native speakers review them.

### Frames: how a feature plugs in

A feature declares the reading it wants as a `Frame`: its type, its fields (each a kind of entity, needed or not, an anchor without which there is no reading, the choices of a choice field) and examples, which are tested. `Analysis.Fill(frame)` gives a `Reading`: the values, `found`, `missing`, `unsure`, a confidence, `by` (rules, or rules+model) and `ask_model`.

Payments' frame is `PayAccount`. **The chat's catalogue is a frame too**: `actionFrame` (`api/chat_understanding.go`) turns an action's fields into one by kind (account, bank, money, phone, a choice, a saved payee, rider or product from the business's own, a person's name), so "pls send 45k to 0123456789 gtb chidi okeke for stock bought" fills Pay an account number's number, bank, amount and what for. A new feature adds its fields to the catalogue (or declares a frame), adds its examples, and gets the readers; a new kind of thing is a new recogniser, tested on its own, and every frame that names the kind gets it.

### The model, grounded

Asked only when the rules' reading is in doubt and the message looks like something to do (a word of paying, money, ten digits): a needed field missing with words the rules could not place, two banks as close, or ten digits the rules did not believe. Through `engine/ai` (`ai.Redacted`), at low effort, with a structured answer per frame (`fits` and the fields' values, copied from the message). Then every value is checked by the recognisers:

- an account must be one of the masked numbers, ten digits, not a phone and not a reference;
- a bank must resolve to a bank **and** be named in the message (as written or misspelt): the model cannot add one;
- a name must be words of the message, contiguous, that can be a name and are not a bank;
- an amount must be one the message says; a choice one of the field's; a known thing one of the business's.

What the rules were sure of stays. What fails is dropped and listed (`refused`). An unusable answer leaves the rules' reading. In the API it runs within the plan's AI feature, the business's monthly budget (`reserveAI`) and 20 an hour a person, with a 15 second limit, and the call is recorded (`ai_interactions`, kind `understanding`) with its tokens and outcome but **no words**.

## Privacy: what leaves the server

Nothing, on the rules' path, which reads every message. When the model is asked: the message with **every number of eight digits or more replaced** before it leaves (`[NUMBER_1 (10 digits)]`, `[PHONE_1]`), so no account number, phone, BVN or card is sent (`pii.Redact` masks phones, BVNs, NINs, cards and emails but not account numbers; this masks more, and `ai.Redacted` still runs after it). The model points at a placeholder and the server maps it back. Names and banks are sent as written, as the chat's other model calls send a person's words: the model's job is to say which words are the name. Nothing is kept by the model call's record but tokens and outcome. A provider bank list is read from the business's own connection, as the Pay sheet already does.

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

On the 45 held-out messages, first read, the rules had every number, bank and amount right and 28 of 35 names (80%); the seven misses (an initial, a title before one surname, words in lower case, a misspelt "bank" after a bank, a business name with an everyday word) became general rules, not fixes for those messages. The corpus is engineering's; real messages from dogfooding, reviewed by people, are the next measure (needs-people AI2).

## Rollout

Phase 1 is on for everyone at once: the rules replace the old reader behind the same endpoints, whose answers keep their shape and gain fields (`purpose`, `pay_for`, `confidence`, `missing`, `unsure`, `read_by`). The app and the web fill the Pay sheet's number, bank, amount, name to compare and, now, what it is for. The model path needs nothing turned on: it follows the plan's AI and the budget.

## Phases

1. **Payments** (built): the engine, `POST /v1/payments/read`, Save as and Add to the list (`saved.Read`'s bank accounts), lists to pay (`readBatchLines`), forwarded messages and replies of "pay", the corpus and its gate.
2. **Places and contacts**: `saved.Read`'s address, phone and email onto recognisers (a street, an area, a landmark; Lagos's areas as a list), with a corpus of their own.
3. **The Taskiem chat**: `understand.go` given the engine's entities beside the message (the model's values for an action checked by `actionFrame` as payments' are), and simple messages filled without the model at all; the business's own things passed in as `Known`.
4. **Orders, sales, stock, bookings**: frames for each ("2 cartons of Indomie for Mama Tunde, deliver tomorrow"), products and customers from `Known`, quantities and units as a recogniser.
5. Real messages, reviewed, as the corpus; the word lists reviewed by native speakers.
