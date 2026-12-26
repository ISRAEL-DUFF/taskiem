# The chat's understanding: build plan (item 4), model first

The finishing touches' item 4 (`docs/spec/app-finishing-touches.md`), with 3c to 3f from the tester's report of 16 December 2026: simple requests misread, questions asked again, answers sent away to the web. Drafted 18 December 2026 from the code on `main`; **model first** chosen by the founder the same day: the model reads what people write in their own words, the rules check what it read and do the work; the decisions below made with the founder the same day. Nothing here is built yet.

## The approach

| A message that is… | Read by | Why |
| --- | --- | --- |
| a button, a menu row, a form, an answer to a question waiting, a number picking from a list | the chat as now | already exact |
| a command in its own form ("invoice Ada 25,000 for rice", "show rice", "/stock", "@Dangote 10 bags of rice") | the command as now | exact, instant, free |
| anything else typed in the person's own words | **the model first**, with the conversation so far; the rules check every value and do it | everyday words, any language, what was said before |
| anything, when the model is not there (not on the plan, the budget spent, the provider down) | the rules alone, improved | the chat still works without it |

What does not change: the model never does anything by itself. It answers with one of the person's actions and its values (or a question, or "Taskiem can't do that"); every value is checked against what the person wrote; anything that changes money or a record is read back for a Yes; a payment still needs the PIN or passkey.

## What is there today

Most of what this needs is built (`docs/spec/understanding.md`, `docs/spec/chat-menus.md` §8):

- **The model path** (`waUnderstand`, `api/chat_understand.go:176`; `engine/ai/understand`): the person's catalogue of actions and commands, their saved things' names and the business's tools sent with the message; numbers of eight digits or more masked before it leaves (`maskForModel`); a structured answer of six kinds (action with values, topic, command, ask, cannot, tool); the model's action and values checked (`knownToModel`, `groundModel`: a value not in the message is not used); within the plan's AI feature (`aiOnPlan`, `billing.FeatureAI`, set per plan by the operator), the business's monthly budget (`aiBudget`, `reserveAI`) and 30 an hour a chat (`understandPerHour`); each call recorded with its tokens and outcome, no words (`recordModelCall`, `ai_interactions`).
- **The rules** (`engine/understanding`, `chatIntents` in `api/chat_engine.go:199`): readers for money, names, banks, dates, places and things, 27 actions by their words, and the checks the model's values go through (`Analysis.Check`).
- **The corpus**: 200 messages for the rules (`evals/understanding/chat/messages.jsonl`, `TestEngineChatCorpus`), and the payments corpus with recorded model answers run offline in CI and with the real model nightly (`tools/aieval`, `.github/workflows/ai-eval.yml`).

What makes it misread now:

1. **The model comes last.** A message goes through about sixty handlers first (`waCommand`, `api/whatsapp_chat.go:934`); only one no handler claimed reaches the rules (`:1563`) and then the model (`:1568`). A handler that claims too much answers in its own terms: any `@` is an order from a linked supplier (`api/whatsapp_purchases.go:362`), any "show …" is the shop's (`api/whatsapp_storefront.go:179`).
2. **The model sees one message.** It is sent the message alone (`understand.Request`, `engine/ai/understand/understand.go:114`), never what was said before, except the one it asked about itself.
3. **Nothing is remembered.** One question waiting at most (`chat_sessions`, deleted when idle). In the app and on the web, an action read with a value missing shows its card and **keeps no question** (`api/chat_understand.go:559-564`): the next words are read as new.
4. **A guess is asked as a command**: "I think you mean: */invoices*. Shall I do it?" (`api/chat_understand.go:278`).
5. **Some answers are a link**: "/invoices" and Your invoices answer with a page on the web (`api/chat_tool_requests.go:144`, `opensPage`).
6. **Nothing tests a message the whole way**: the corpus reads messages with the rules alone, never through the chat's routing, and never with the model's answer.

## The tester's messages, traced

| Message | What answered | Why | Model first |
| --- | --- | --- | --- |
| "I want to issue an invoice of 1500 naira to @iSpend" | "You are not linked with iSpend…" | `@` taken as a supplier order (`waMentionOrder`) | Not a command in its form: the model reads Send an invoice, iSpend, ₦1,500; checked; "Send iSpend an invoice for ₦1,500?" Yes |
| "Show me the people owing me" | "Nothing in your catalogue is called me the people owing me" | "show …" taken by the shop; the rules read a debt for someone called "Show" | The model reads Who owes you; the card is shown at once |
| "I have a due invoice" | "I think you mean: */invoices*. Shall I do it?" | the model's guess asked as a command | Your invoices, shown at once, in the chat |
| "/invoices" | a link to the web | tools answer with links | Your invoices in the chat, with See all on the web |
| "ispend", "They paid 17,000", "Their name is ispend" | the same questions again | nothing kept between messages | The model is given the conversation: ispend's payment of ₦17,000, read back for a Yes |
| "the order is paid" | "record a sale?" | no action for an order paid | A new action, Mark an order paid, which the model can pick |

## The plan

Three pull requests.

### PR 1: model first, and the suite that measures it (about two and a half days)

**1. The real-message suite, first.** Messages sent through the chat exactly as the app sends them (`taskiemRun`, the whole of `waCommand`), to a test business with invoices, the debtor book, stock, purchases, a page, a linked supplier and saved people, checking what was done (the action, what it changed: an invoice made, a debt recorded, nothing) and words the reply must or must not say. Cases can be several messages long. Kept in `evals/understanding/chat/real.jsonl`. It runs two ways, as the payments corpus does:
- **with the model's recorded answers**, in `go test ./api` on every PR (no model needed: the answer a case expects from the model is in the case, and the chat's checks run on it);
- **with the real model**, nightly and on demand (a new `tools/aieval -mode messages`; `-mode chat` is the tables suite), to see the model still answers what the recordings say; a case it now answers differently is shown, not silently passed;
- **and with no model**, to keep the chat working on plans without AI.

It starts with every message from the testers' reports, variants of each (other wordings, Pidgin, all lower case, with and without `@`), and the corpus's invoice and debt messages sent the whole way. The chat notes which handler took a message (for tests and the server's log, never the words), so a failure says where.

**2. The model first for the person's own words** (`api/whatsapp_chat.go`, `api/chat_understand.go`). An idle typed message that is not a command in its own form goes to the model before the commands of the idle block (`:1265`), when the model is there. "In its own form" is a check that already exists for answers to the model (`wholeCommand`, `api/chat_understand.go:401`): grown to every command of the idle block (a slash command, "show" followed by a product or category, "@" a linked supplier with lines, "invoice NAME AMOUNT", "cash in 20k", the rules' own sure readings…). The model's answer is done as now: an action through its form or its questions, a command through the commands, a question asked and waited for.

**3. The commands give way when the model is not there too** (`api/whatsapp_purchases.go`, `api/whatsapp_stock.go`, `api/whatsapp_storefront.go`, `api/whatsapp_invoices.go`): `@` is a supplier order only when the message is an order; "show me …" is the shop's only when the rest names a product or category; `invoice` claims that word only (not "invoices"), and its form takes "naira" after the amount and "to" before the name. So with no model, these messages reach the rules and then the menus, never a wrong answer.

**4. The actions the model can pick** (`api/chat_actions.go`):
- **Your invoices, in the chat**: how many are open and what they come to, the late ones first (number, customer, how late), Record a payment and See all; for "/invoices", "my invoices", "I have a due invoice".
- **Who owes you** (exists; shown at once, as the card).
- **Mark an order paid**: cash or a transfer to match, as the Orders tab records it, with Undo.
- **Every customer known by name**: the customers of invoices sent to a phone or an email, not only the book's, sent with the saved names (the list Who owes you's search uses).

**5. How the answer is said** (`api/chat_understand.go`):
- An action that only shows something is shown at once.
- An action that changes something is read back in words with what was read: "Send iSpend an invoice for ₦1,500?" Yes, Change (the form filled in). Never a command's text.
- "Taskiem can't do that" names what is nearest, as now.

**Done when**: every message in the testers' reports does what they meant with the model's recorded answers and does no harm without the model; the rules' corpus, the invoice, debt and order suites, and the chat's existing tests pass.

**Built (18 December 2026), and how it differs from the above:**
- The suite runs in `go test ./api` (`api/chat_real_test.go`): with the model's recorded answers and with no model, each case in a chat of its own. A case the chat still gets wrong is marked `open` (`rules_open` with no model) and logged; once it passes it fails until the mark is taken off. 15 cases: 14 pass with the model's answers, the last ("They paid 17,000" after "ispend") waits on PR 2. The handler that took a message is not noted yet; the messages' kinds (a card, a menu) are checked instead. `tools/aieval -mode messages` (the real model, nightly) is left for PR 3, with the measuring.
- **Own form** (`ownForm`): a press, a quoted reply, a `/` shortcut, a word or two (the many one- and two-word commands: "links", "my suppliers"; the model still reads them after the commands, as before), a word list's command (except those whose words say money or things moved: invoice, spent, cash, sold, owes, paid…), a catalogue command typed by its own words (`typedInFull`: "who owes me", not "show me …"), an order to a supplier by name or by `@` a linked one, a business's own tool by its words, a saved thing's name alone, a topic's name, or a whole command (`wholeCommand`). Anything else goes to the model first. When the model cannot help, the commands read the message as before (but not the rules' unsure guess, nor the topic its words point to) and the model's words are said if none of them does; the model's gates (the plan's AI, the budget, the hourly limit) are looked at before anything is read for it; when the model is not there, out of budget or over its hourly limit, nothing changes.
- **English only for now**: in Yorùbá, Hausa, Igbo and Pidgin the word lists and the model's routing read first, as before (PR 3, "language words").
- Commands give way as planned, and "people owing" / "customers owing" are never someone owing ("Show me the people owing me" with no model: the Who owes you menu).
- An invoice to a customer known by that very name goes to their email or phone, read back for Yes ("Send ispend (p•••@ispend.test) an invoice for ₦1,500: Amount due?"); `@iSpend`, no saved thing but a customer, is them. "For what" is optional, as the typed command always allowed.
- **Your invoices** is a list in the chat (not paid, late first, at most 8, the rest counted; on WhatsApp the page's link). Record a payment beside it is not built.
- **Mark an order paid**: "mark order TK-A1B2C3 as paid" asks Cash or Transfer (Transfer only for those who manage the money, as Money's To match; nothing with a key limited to one environment; Undo only on an order of the person's places; the customer masked as the order's view shows them; "TK-A1B2C3 is paid?" shows the order); cash is recorded and counted (Undo takes both back); a transfer is one of exactly what the order asks now, the matcher's suggestion for it or one waiting to be matched, the latest offered for Yes; none yet is said. The app opens the action in its general form for now (no order picker of its own yet).
- **Read back**: a change whose own command already reads itself back with Yes (a sale, stock in, a count, a price, a debt, a payment counted, an order moved on, a booking moved) runs at once, never asked twice; any other change, and any action whose command could change something without asking (a task given, a balance sent, a saved thing shared), is read back as its title and values in words ("Add a product: Fried rice, ₦2,500. Shall I do it?") with Yes, Change and No (`readBackFirst`, `api/chat_menus.go`). Change opens its form filled in (app, web) or asks its questions again (WhatsApp). A model's command that is one of the catalogue's becomes that action, said the same way; "I think you mean: *…*" is left only for the commands outside the catalogue (language, sign in).

### PR 2: the conversation (design agreed first, then about two days)

**1. The model is given the conversation**: the last messages within 15 minutes, at most 10, (the person's and Taskiem's, masked as now) and what is waiting (the action and the values read, the question asked). "They paid 17,000" after "ispend" is read as ispend's payment; "send her the balance" after "Ada owes 5,000" as Ada's; "no, I meant Ade" changes what is waiting.

**2. Checked against the conversation, not the message alone.** A value the model gives must be in this message **or in what was said in the window** (`groundModel`): ispend from the message before, never a name nobody wrote. Anything that leans on an earlier message, or on "her" or "they", is always read back before anything is done ("ispend paid ₦17,000?"), never done by itself; when two could be meant, Taskiem asks which.

**3. In the app and on the web, an action with a value missing keeps its question** as on WhatsApp: the card shows, and the next words typed answer it, unless they stand alone as a new request (`api/chat_understand.go:559-564`).

**4. What is kept**: the last messages are already in `chat_history` (sealed, 90 days); the window reads them back. What is waiting stays in `chat_sessions` as now. Nothing new kept about people.

**5. Cost**: the catalogue, the same for every message of a person, sent so the provider keeps it (`ai.SystemBlock{Cache: true}`), so each message pays mainly for its own words and the window.

#### PR 2 design (18 December 2026, for agreement; added to PR #299)

**What the code shows.** "They paid 17,000" after "ispend" already reaches the model with "ispend" (the model's question keeps what was said, `waUnderstandReply`), and the model reads it right: Someone paid, ispend, ₦17,000. It fails after that: "cash or transfer?" is missing, and in the app and on the web a missing value shows the form card and saves nothing (`modelPicked`), so the next words typed are read as a new message. That is also the "questions asked twice" of the tester's report. So PR 2 has four parts, the first being the one that fixes the tester's case.

**1. A missing value keeps its question, in the app and on the web too.** The action's card is shown as now (its form, filled in), and under it the first missing question in words: "Someone paid: ispend, ₦17,000. Cash, or transfer?", with the choices as buttons where it has them. The questions are kept waiting (`chatSteps`, as on WhatsApp), so typed words answer them; the form still works; a message that stands alone as a new request (`wholeCommand`) lets them go, as an answer to the model's question does now. When every value is in, it is read back or done as PR 1 says.

**2. The window: what was said, given to the model.** Read back from `chat_history` (nothing new kept about people):
- the person's messages and Taskiem's replies in this conversation (this business, this person, this channel: the app's and WhatsApp's are two conversations), the last 10 at most, within 15 minutes, after the window was last cleared, before this message;
- the words only: a button pressed as its title, a card as what it is ("Taskiem showed: Who owes you"), never a photo, voice note, form or location; codes and long numbers are not in the history at all;
- masked as the message is (`maskForModel`, one mask over the window and the message, so a number from earlier comes back as written), cut to 2,000 characters, the oldest first to go;
- with what is waiting, in words: "Waiting: Someone paid, ispend, ₦17,000; asked: Cash, or transfer?".

The model is told plainly that the window is earlier messages, for meaning only ("they", "her", "the same", "no, I meant Ade"), and that only the last message is the request.

**3. Checked against the window, and read back when it leans on it.** A value the model gives must be in the message (as now); if not there, in the **person's own** earlier messages in the window (never Taskiem's words: a number Taskiem said is never taken as one the person gave), or one of the business's known things (a customer, a product) as now. Any value taken from the window marks the answer as leaning: a change is then always read back (PR 1 already reads back every change; leaning also stops the few that run at once, the self-reading ones, from being shown as anything but a question), and an action that only shows something is shown, as it changes nothing.

**4. The window is cleared** (a time kept per person, business and channel, `chat_windows`, migration 01525; messages before it are not given):
- on *cancel* or *stop*;
- when something is done: a Yes that a change was waiting for, and No to a read-back (the subject is closed);
- on sign-out (that person's windows, every channel);
- by itself after 15 minutes with nothing said.

**5. Cost.** The model's request becomes three parts: the rules (cached, as now), the person's catalogue (cached: the same for their next messages), then the window, what is waiting and the message (not cached). The window adds about 300 to 600 tokens to a message that uses it; the catalogue's caching takes off more than that.

**Tests.** The suite's they-paid case passes and its `open` comes off; new cases: "send her the balance" after "Ada owes 5,000"; "no, I meant Ade" changing what is waiting; a name only Taskiem said refused; a window cleared by cancel, by a Yes and by sign-out not given; a typed answer under a card in the app; WhatsApp and the app kept apart; masking across the window; the request's three parts and its cache marks.

**Chosen (18 December 2026):** the app's and WhatsApp's conversations kept apart; in the app and on the web, the missing question asked in words under the card.

**Built (18 December 2026), in PR #299:**
- The card and the question under it (`modelPicked`), its values in words ("Someone paid: ispend, ₦17,000. Cash, or transfer?"); the tester's "They paid 17,000" now ends at "Record ₦17,000 from ispend in cash?". Under a card, an answer is a few words (at most 6) that fit the question (one of its choices, a value of its kind); anything else (a longer message, words that do not fit, a whole command) lets the question go and is read as a new message, the model told what was waiting, so "who owes me" there is Who owes you, not "that doesn't look like an amount".
- The window (`api/chat_window.go`): read from `chat_history` as designed; Taskiem's buttons given by their titles, a card as what it was; the business's name before a chat app's words left out. Masked with the message (`maskWithEarlier`). What is waiting given in words (`waitingWords`).
- The request in three parts (`understand.RequestFor`): the rules (with what the earlier messages are for) and the person's commands, both kept by the provider; then the tools, the earlier messages, what is waiting, Taskiem's own reading of the message (moved out of the commands, so they stay the same) and the message.
- Grounding (`groundEarlier`): a value the message does not hold is looked for in the person's own earlier words only; one found there is logged as leaning. Every change is already read back (PR 1), so leaning changes nothing else yet.
- Cleared (`chat_windows`, migration 01525): cancel or stop; Yes or No to something waiting; signing out (this business) and "sign out everywhere" (every business); 15 minutes.
- Other languages: the window is given wherever the model is asked (after the commands there, as before).
- **Fixes from the review (19 December 2026):** a model's command from the catalogue has its values read by the command's own shape and checked against the person's words like an action's (never a number only Taskiem said), before one that asks by itself is run; a bare number the person wrote ("…, 1500") counts as theirs for an amount. Under a card, a pressed button always answers, and words that do not fit let the question go only when the model can read them (else asked again, as before). Change on WhatsApp asks each question with what was read ("Now: ₦500. Send *same* to keep it."). The window is cleared on every answer to Yes or No ("y", "n", "confirm") and whenever an action is carried out. The actions whose commands ask by themselves (a balance sent, a task, a run, a saved thing kept or shared, a school's reminders) are not read back twice.
- Tests: the suite (25 cases, all passing with the model's answers: a value from the person's earlier words, never a number only Taskiem said, cleared by cancel and by a No; the question under a card answered, and let go); the app's and WhatsApp's windows apart, and signing out (`TestChatWindowIsTheChannelsOwn`); the request's parts (`TestRequestWithTheConversation`).

### PR 3: measured, and kept right (about a day, then ongoing)

- The cost per message and per business, from `ai_interactions` (tokens only), on staging for two weeks before it goes to every business: the budget each plan needs.
- The nightly real-model run of the suite, failing loudly when the model's answers drift.
- Each tester's report adds its messages to the suite in the PR that fixes it.
- The budget sized again from the cost measured (decision 2), and "paused until 1 …" said once when a business's budget is spent.
- The new words in Pidgin, Yoruba, Hausa and Igbo for the rules' path, as drafts until speakers review them.

### The model decides (19 December 2026, the founder's ask)

The founder's test, "I want to issue an invoice to ismarty for testing Taskiem" from the Taskiem business, went to the model, which read it right, and was then undone around it: the check refused "ismarty" (only a capitalised name, a common Nigerian one or a known customer passed), and put the rules' own reading in its place, "Taskiem", the one customer it knew in the words (in the book from testing). So the model is made the decider, and the rules only check it:
- **The check asks, never substitutes a name** (`groundValues`, `api/chat_engine.go`): a name the model gives that the message writes word for word is taken, in any case (`writtenIn`), never one of the action's own words; a name refused is asked ("Who is it for?"), never replaced by the rules' reading of who. A value the message says one way only (its one amount) still stands for a wrong one.
- **The model gets the business's people**, by name only where they are businesses (`modelBusinessLine`, `modelPeopleHint`, `api/chat_understand.go`): the business's own name (never the customer, the one who owes or the one paid), the businesses linked with it (up to 100), and of its customers only those the message itself names; the book is never sent.
- **Every language to the model first** (`modelCanRead`): Yorùbá, Hausa, Igbo and Pidgin as English, told the person's language; the word lists and the intent routing read after it, and when the model is not there.
- **Only a command word alone skips the model** (`ownForm`): a word list's command with more words after it ("status of my order from yesterday") is the person's own words, for the model first; the commands read it after when the model cannot help. Buttons, `/` shortcuts, exact command forms ("invoice Ada 25,000") are as before.
- **A message about a linked business is never sent to it unless it is one** (`toolsDirect`, `api/chat_tools.go`): with chat tools on, "@Ismarty owes me 100 for a refund" was sent to Ismarty (the founder's tester saw it there); words of an invoice or a debt are now Taskiem's to do, a private debt.
- With no model (AI off the plan, the budget spent, the hourly limit), the rules read as before, now knowing linked businesses by name, never the business's own name as the customer, and a name after "for" left out when one is said before it.
- Tests: `TestGroundModelLowercaseName`, `TestModelToldTheBusinessesPeople`, `TestMentionedDebtNotSentToTheBusiness`, `TestInvoiceToLinkedBusinessByName`, the real-message suite's `invoice-lowercase-name`; `TestChatEngineReadsBeforeTheModel` and `TestWhatsAppModelRoutesOtherLanguages` changed for the new order.

## Decided (18 December 2026)

1. **Every plan has the model**, each with a monthly budget (the plan's AI feature on for every plan; the operator sets it).
2. **The budget**: one, shared with the other AI features (`ai_monthly_tokens`, `aiBudget`), sized to start for about **500 typed sentences a month** on the lower plans, set again from PR 3's measurements. **When it is spent**, sentences are read by the rules alone until the month ends, and the chat says so once ("Taskiem's understanding of everyday words is paused until 1 January; commands and menus still work").
3. **The provider**: a commercial account with Anthropic and its data processing terms (AI1: the founder and legal; the staging key is a test key). Before model first goes to every business: the account, the terms signed, legal's word that masked messages may leave Nigeria, and a line in Taskiem's privacy notice.
4. **The window**: 15 minutes, at most the last 10 messages; cleared at once on "cancel", when a task is done, and on signing out.
5. **What leans on what was said before is always read back** ("ispend paid ₦17,000 by cash?" Yes, Change), whatever it does; when it is not clear who is meant (two named, "her"), Taskiem **asks** ("Do you mean Ada or Bisi?").
6. **No "That's not what I meant" button**: misreads come from testers' reports and the nightly real-model run; nothing more is kept.

## Risks and how they are handled

- **The model reads wrong**: it never acts alone; values are checked against what was written; changes are read back for a Yes; the suite with recorded answers runs on every PR and the real model nightly.
- **The model is slow or down**: about a second or two more for typed sentences only (commands, buttons and forms stay instant); when it fails, the rules answer as today.
- **A command that worked stops working**: commands in their own form are never sent to the model; the suite holds each one ("show rice", "@Dangote 10 bags").
- **Cost**: only typed sentences go to the model, within the plan and the budget, 30 an hour a chat; the catalogue cached; measured before going wide.
- **Privacy**: numbers masked as now; no words kept by the model's records; the provider's terms (AI1) before it goes to every business.
