# The chat's understanding: build plan (item 4)

The finishing touches' item 4 (`docs/spec/app-finishing-touches.md`), with 3c to 3f from the tester's report of 16 December 2026: simple requests misread, questions asked again, answers sent away to the web. Drafted 18 December 2026 from the code as it is on `main`; nothing here is built yet.

## What is there today

Taskiem's chat already has an understanding engine (`docs/spec/understanding.md`, `engine/understanding`): readers for money, names, banks, dates, places and things; **frames** per action; 27 actions it reads by their words (`chatIntents`, `api/chat_engine.go:199`); a model asked only when the rules are unsure, every value it gives checked against the message (`api/chat_understand.go`); and a corpus of 200 messages with a pass bar (`evals/understanding/chat/messages.jsonl`, `TestEngineChatCorpus` in `api/chat_engine_internal_test.go`).

The misreads are not the engine being weak at reading. Three things in how a message gets to it:

1. **The first command that claims a message wins, and the engine comes last.** A message goes through about sixty handlers in order (`waCommand`, `api/whatsapp_chat.go:934`): buttons, pending answers, then the idle commands, each a fixed form (`invoice …`, `show …`, anything with `@`…). Only a message no handler claimed reaches the engine (`:1563`), then the model (`:1568`). A handler that claims too much answers in its own terms, however wrong.
2. **Some things people ask have no reading.** "Who owes me" is a fixed form (`whoOwesRe`, `api/chat_debtors.go:84`); the engine has no action for it, nor for listing invoices, nor for an order paid.
3. **Nothing is remembered between messages** but one question waiting (`chat_sessions`, one row a chat, deleted when idle; `saveSession`, `api/whatsapp_chat.go:909`). In the app and on the web, an action read with a value missing becomes a menu card with the values in it, **and no question is kept**: the next words typed are read as a new message (`api/chat_understand.go:559-564`). The model is sent the message alone (`engine/ai/understand/understand.go:114`), never what was said before, except when it asked a question itself.

And the corpus tests the engine alone (`engineRead`, one message), never the way a message is routed, so a message can pass it and still be taken by a handler before the engine sees it.

## The tester's messages, traced

| Message | What answered | Why (code) | What the engine reads if it got there |
| --- | --- | --- | --- |
| "I want to issue an invoice of 1500 naira to @iSpend" | "You are not linked with iSpend…" | Any `@` goes to orders from a linked supplier: `waPurchaseCommand` → `waMentionOrder` (`api/whatsapp_purchases.go:362`, `api/mentions.go:268`), reached from the shop and stock commands before invoices | Nothing: `money.invoice` reads "invoice NAME AMOUNT" only, and iSpend (an email customer) is not among the names it knows (`api/chat_known.go` passes the book's customers only) |
| "Show me the people owing me" | "Nothing in your catalogue is called me the people owing me" | "show me …" is the shop's (`waStockCommand` → `waShopCommand` → `waShopChange("show", …)`, `api/whatsapp_stock.go:104`, `api/whatsapp_storefront.go:179`) | `owe.add` with **who = "Show"**: a debt for someone called Show (not sure, so not done, but wrong) |
| "I have a due invoice" | "I think you mean: */invoices*. Shall I do it?" | No command or engine reading; the model answered the command `/invoices` and the chat asks before any command it doesn't know to be harmless (`api/chat_understand.go:278`) | Nothing |
| "/invoices" | A link to the web | The tools list answers every tool with its link (`waToolsCommand`, `api/chat_tool_requests.go:144`); the menu's Your invoices opens the page | (a command) |
| "ispend paid 17,000" | "No one called ispend owes you" | Fixed in #296 (the book found no email customer) | Nothing (lower case, not a known name) |
| "the order is paid" | "Can't mark an order paid; record a sale?" | No command or reading for an order paid: orders move only to ready, delivered, collected (`api/whatsapp_storefront.go:128`); the model named the nearest action, Record a sale | "mark order TK-A1B2C3 as paid" is read as **looking the order up**, sure (`orders.one`) |
| "ispend", "They paid 17,000", "Their name is ispend" | The same questions again | In the app, the action's card was shown and nothing kept; each message read alone | Nothing for any of the three alone |

## The plan

Two pull requests. The first is the test suite, the routing, the missing readings and how a guess is asked, with no new storage. The second is memory, after a short design agreed with you.

### PR 1: real messages pass (about two days)

**1. The real-message suite (first, so every fix is measured).** A test that sends messages through the chat exactly as the app does (`taskiemRun`, the whole of `waCommand`), to a test business with invoices, the debtor book, stock, purchases, a page, a linked supplier and a saved person, and checks the answer: which action it took (or none), what it changed (an invoice made, a debt recorded, nothing), and words the reply must or must not say. Cases can be several messages in turn ("ispend" / "They paid 17,000"). Kept in `evals/understanding/chat/real.jsonl`, run by `go test ./api` on every PR. It starts with every message from the testers' reports, a few variants of each (other wordings, Pidgin, lower case, with and without `@`), and the corpus's invoice and debt messages sent the whole way. A case known to fail is marked so, and the mark taken off as each fix lands; nothing is skipped. To say which handler claimed a message, the chat notes the handler's name on the message (for tests and the server's log, never the words).

**2. Commands that claim too much give way** (`api/whatsapp_purchases.go`, `api/whatsapp_stock.go`, `api/whatsapp_storefront.go`, `api/whatsapp_invoices.go`):
- `@` is an order from a supplier only when the message is an order (an order word, "buy", "order", "get … from", "I need", or lines with how many); otherwise it goes on. In the Taskiem chat, `@name` of a saved person or a customer is that person (an invoice to `@iSpend`).
- "show me …" is the shop's only when the rest names a product or a category; a sentence ("show me the people owing me") goes on.
- `invoice …` claims the word "invoice" or "bill" only, not "invoices" or "invoiced"; the form takes "naira" after the amount, "₦ 1500" with a space, and "to" before the name ("invoice to Ada 1500").
- A command that cannot read the message it claimed (a bad form) says how to write it only when the message began with its word; otherwise it lets the engine read it.

**3. The readings that are missing** (`api/chat_engine.go`, `api/chat_known.go`, the corpus):
- **Invoices in everyday words**: "issue / raise / create / make / prepare / send an invoice", "an invoice of ₦1,500 to iSpend", "invoice iSpend 1500 naira", "send iSpend an invoice for 1,500"; the customer after "to" or "for", the amount with "naira".
- **Every customer is a name the engine knows**: the customers of invoices sent to a phone or an email, not only the book's (the same list Who owes you's search uses, `SearchCustomers`), so "iSpend" is read as a customer.
- **Who owes you, asked**: "who owes me", "show me the people owing me", "customers owing", "my debtors", "how much am I owed": answers with the Who owes you card. "owing me" and "owe me" never record a debt.
- **Your invoices, asked**, answered in the chat, not with a link: "my invoices", "unpaid / due / overdue invoices", "I have a due invoice", and `/invoices`: how many are open and what they come to, the late ones first (number, customer, how late), Record a payment and See all.
- **An order paid**: "mark TK-A1B2C3 (as) paid", "TK-A1B2C3 has paid", "they paid for TK-A1B2C3 by transfer": records the order's payment as the Orders tab does (cash, or a transfer to match), with Undo; never read as looking the order up.

**4. When unsure, ask the thing itself, filled in** (`api/chat_understand.go`):
- A guess that only shows something (your invoices, who owes you, a stock count) is shown at once; nothing to undo.
- A guess that changes something asks in words with what was read: "Send iSpend an invoice for ₦1,500?" with Yes and Change (Change opens the form filled in), never "I think you mean: */invoices*".
- The model's guess names the action and its values; the chat says it, never a command's text.

**Done when**: every message in the testers' reports does what they meant (in the suite, the whole way through), the 200-message corpus still passes its bar, the invoice and debt suites pass, and nothing that worked before changes (the chat's existing tests).

### PR 2: remembering what was said (design first, then about two days)

**What it fixes**: "ispend" / "They paid 17,000" / "Their name is ispend" asked again; "she", "them", "that one"; "no, I meant Ade".

The design to agree before building:
- **In the app and on the web, an action with a value missing keeps its question** as on WhatsApp: the card shows, and the next words typed answer it (the amount, the name), unless they stand alone as a new request. This is the one change that alone stops the questions asked three times.
- **A short memory of the conversation**, kept a few minutes (15 to start), one per person a chat: the last action with its values, and the last customer, supplier, order and amount named. It lets a message lean on the one before: "They paid 17,000" after "ispend" is ispend's payment; "send her the balance" after "Ada owes 5,000" is Ada's. Names in it sealed, as the chat's history is; gone at the end of the window, on "cancel", and when the person signs out.
- **Corrections**: "no, I meant Ade", "not 5,000, 15,000", "change it to transfer" change the action waiting or the one just done (with Undo where it was done).
- **The model, when it is asked, is told the last few messages** (masked as now) and what is waiting, so its reading of "Their name is ispend" is the answer to the question.
- A case in the suite for each, several messages long.

**To decide with you before PR 2**: how long the memory lasts (15 minutes?); whether a pronoun ever does something without asking (proposal: never; "send her the balance" always reads the name back); and whether testers get a "That's not what I meant" button that keeps the exchange for us to review (useful, but it keeps people's words: their consent first).

### After: languages and real messages

The new readings' words in Pidgin, Yoruba, Hausa and Igbo, as drafts until reviewed by speakers (as the rest of the engine's). Each tester's report adds its messages to the suite in the PR that fixes it, so a misread fixed stays fixed.

## Risks and how they are handled

- **A command that worked stops working** when it gives way: every existing command test runs, and the suite holds each command's own forms ("show rice", "@Dangote 10 bags").
- **The engine acts on a wrong reading**: it acts with no model only when sure, as now; the new readings add cases that must not be sure (questions, "don't", two amounts).
- **The model is not always there** (plan, budget): every fix here works with the rules alone; the model only reads what they leave.
- **Memory saying the wrong person**: it never acts by itself on a pronoun; it reads the name back.
