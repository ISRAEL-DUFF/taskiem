# Build plan: voice for invoices, stock, payments and automations (temporary)

Written 21 December 2026, after the voice fixes (VF1 to VF9, `build-plan-voice-fixes.md`). The founder asked whether voice works for invoices, stock, payments (sending money, airtime, data, electricity) and automations. This plan makes each work fully, phase by phase, so it can be followed one step at a time. Deleted once every phase is built and voice.md says so.

## 1. Where each stands today

Checked on the code and by saying real sentences to a test business (21 December). The test business had no stock set up, no payments account, no bills provider and no AI, so some lines say what the code shows.

| Area | Works | Falls short |
| --- | --- | --- |
| Invoices | "Invoice Bisi 5,000 for cake" is made at once and held for Send (D12). Debts: "Ada owes", "Ada paid", "send Ada her balance". | A customer with no phone or email ends as "I wasn't sure what to do with this", not "What is Bisi's phone number or email?". No items or quantities said. No "mark it paid", "send it now", "void it". |
| Stock | "sold 2 bags of rice for 90,000", "add 20 bags at 45,000", adjustments, "we received the rice", "how much rice do we have". | "We counted 18 bags of rice" is not understood (a generic "Stock: what would you like to do?"). "Do you sell it?" for a new thing is a confirm, not its two answers. Selling before stock is kept only says to set it up. "Used", "damaged", "spoilt", "we have 18 left" not read. |
| Sending money | "pay @chidi 5k", "send 5,000 to 0123456789 GTBank" are filled in and wait for Pay with a PIN on the device (D3). Money never moves by voice alone. | "pay Chidi 5k" (no @, Chidi saved) not understood. A name not saved has no question ("Who is Chidi? Pick an account or add one"). No payments account: a dead end. Payroll and suppliers' bills by voice untried. |
| Airtime, data, electricity, TV | The typed chat prepares them (`airtime_chat.go`, `bills_chat.go`), confirmed with a PIN as any payment. | Voice has no rule for them: not in the money-out class (`voicePay`), so not certain to wait for Pay; the phone, meter and smartcard numbers are not sealed or masked as voice's words; nothing is asked when the network or the product is unclear. **To check first (VC1-0):** whether any tap on a voice command can buy one without the PIN. |
| Automations | — | "build every Friday text my customers who owe me" and "run Salary reminders" are kept as notes. Building is a conversation of several questions; voice asks one question at a time and reads the whole again. Running one would message people, so it must wait for a tap, as Send does. |

Underneath several of these is one gap: **when the chat asks something back, voice often says "I wasn't sure what to do with this"**. VC0 fixes that once for everyone: a question one tap settles is asked in To sort, and the rest goes on in the Taskiem chat (option B, §1a).

## 1a. Where voice is heard, and where each addition shows

There are three ways to speak to Taskiem, and they do not work alike:

| Where you speak | What it becomes | Where its answer and questions show |
| --- | --- | --- |
| **The microphone**: the round button in the middle of the phone's bottom bar, on every screen; *Say it* in the web's side bar (the top bar on a narrow screen) | A voice command, read in the background (`api/voice_commands.go`) | A quiet line over the page you are on; what needs you in the mic's **To sort**, with its taps |
| **A voice note to Taskiem on WhatsApp or Telegram** | A voice command, by the same reader (`api/voice_chat.go`) | Back in that chat, a message with buttons; a reply (typed or a voice note) answers it |
| **A voice note in the Taskiem chat** in the app or on the web | Not a voice command: put in words and read as typed (`api/whatsapp_voice.go`) | In the chat, which asks its own questions in turn, as when typing |

**Decided (21 December 2026, the founder): option B.** What needs a conversation is had in the Taskiem chat, not built again in the voice command:

- **One tap settles it** (Which Chidi?, Do you sell it?, Which one?, Did Tunde pay you or did you pay Tunde?, a bill's network or bundle): asked in **To sort** on the phone and the web, or as a message with buttons on WhatsApp, as today.
- **More than one question** (a new account's number, bank and name; a new customer's phone and terms; building an automation; anything the chat would ask in turn): the command says **Continue in chat**. On the phone and the web that opens the Taskiem chat with what was said already started there, the chat's first question waiting; on WhatsApp and Telegram the chat simply goes on in that same chat. The command is then marked *Continued in chat*, with a link to where it went on.
- **Money and messages keep their gates wherever they finish**: Pay with the PIN on the person's device; Send or Run tapped.

What each addition looks like, by where it was said:

| Said | Microphone (phone, web) | WhatsApp, Telegram | The Taskiem chat (app, web) |
| --- | --- | --- | --- |
| "Buy 500 MTN airtime for 0803…" | Line "Ready to pay: ₦500 MTN airtime to ••4567"; **Pay** opens the purchase's page and its PIN | A message with **Pay**, which opens the same page on the phone; never a PIN in the chat | The chat's purchase card, then the PIN, as typed |
| "Pay Chidi 5k" | "Ready to pay: ₦5,000 to CHIDI OKEKE, GTBank ••6789", **Pay**; two Chidis: Which one? in To sort; not saved: **Continue in chat** (number, bank, the name checked) | The same, as messages and buttons; not saved: the chat asks on | As typed |
| "Invoice Bisi 2 cakes at 5,000" | Made and held, **Send** / **Don't send**; Bisi has no number: **Continue in chat** | Held, Send; the chat asks Bisi's number | As typed, with the lines (VC3) |
| "We counted 18 bags of rice" | "Rice: 18 bags (2 fewer)" with **Undo** | The same, with Undo | As typed (VC4 teaches the chat the words) |
| "Run Salary reminders" | Held: **Run** / **Don't run** | A message with Run, Don't run | Asked "Run Salary reminders now?" |
| "Build every Friday text my customers who owe me" | **Continue in chat**: the build started there | The build goes on in the chat | The build, as typed |

## 2. The rules every phase keeps

The VF plan's rules (§2 there) hold here: a failing test first; every surface (server, web, phone; WhatsApp and Telegram where said); words in every language (English reviewed, the others drafts); phone screens in the calm look with the `mobile-screen` skill; migrations take the next free number when the phase starts; a review before merging, its findings fixed in the same phase; CI green; the docs in the same PR. And:

1. **Money never leaves by voice alone.** Anything that pays (a person, an account, payroll, a supplier, airtime, data, electricity, TV) ends at *Ready to pay*, paid only with the PIN, fingerprint or passkey on the person's own device, as D3. No Yes, tap or answer skips it.
2. **Nothing reaches anyone else by voice alone.** An invoice, a reminder, an automation that messages people: made, held for Send or Run (D12).
3. **Numbers are private.** Phone, meter, smartcard and account numbers said are sealed in the command's words as today's are, and masked (••4567) in every line and question.
4. **A question, never a guess.** Where the chat asks something back, voice asks the same, its choices as taps.

## 3. Decisions for the founder (asked before the phase that needs them)

| # | Question | Recommended |
| --- | --- | --- |
| VD1 | Airtime, data, electricity and TV by voice: wait for Pay with the PIN, as sending money does? | Yes, always: even ₦100 of airtime. |
| VD2 | Airtime or data to a number said aloud (not a saved person): allowed by voice? | Allowed, the number read back masked and checked with the network before Pay. |
| VD3 | Building an automation, and anything else of more than one question, by voice: answered one by one in To sort, or continued in the Taskiem chat? | **Decided: continued in the Taskiem chat** (option B, §1a). |
| VD4 | Running an automation by voice: run at once, or wait for a **Run** tap? | **Decided (22 December 2026): wait for Run** (it may message people), as Send does. Status questions ("did Salary reminders run?") answered at once. |
| VD5 | Invoices by voice with items ("invoice Bisi 2 cakes at 5,000 and delivery 1,500"): the lines read from the words, or one line with the total? | **Decided (22 December 2026): lines from the words**, each a product when it matches one. |
| VD6 | A sale said before stock is kept: record the sale as money in (no stock), or ask to start keeping stock? | **Decided (22 December 2026): record it as money in**, and say once "Keep stock too? Start with add …". |

## 4. Phase VC0: one tap in To sort, the rest continued in the chat (server, phone, web) — built 22 December 2026

Everything after builds on this (option B, §1a).

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **One-tap questions** | `vc-ask-one` | When the chat asked a question with a few choices (a numbered menu, Yes or No, a pick of names), the voice question is that question with its choices as taps, never "I wasn't sure what to do with this". A tap is put to the chat as the reply to that question on the reading again. | "we counted 18 bags of rice" before VC4: the stock menu's choices as taps; a tap records it. |
| **Continue in chat** | `vc-continue` | When the chat asked for something typed (a phone number, an account number, a goal), or a second question follows the first, the command ends **Continue in chat**: the person's own conversation with Taskiem (the Taskiem chat in the app and on the web; the WhatsApp or Telegram chat it came from) is put where the reading left it, with the words said and the question waiting, as if typed there. The command is marked `continued` with where. Phone and web: a **Continue in chat** button on the line, in To sort and on the command's page, opening the Taskiem chat at that question. WhatsApp and Telegram: the question is simply the chat's next message. | "invoice Bisi 5,000 for cake", Bisi new: **Continue in chat**; in the chat, "What is Bisi's phone number or email?" waiting; answering it makes the invoice held for Send. |
| **Never two conversations** | `vc-continue-one` | A command continued while the chat already waits on another question: the person is asked first in the chat ("You were adding Ada's debt. Leave that and go on with this?"); nothing is lost either way. | Both orders, in a test. |
| **A command is never a note** | `vc-not-note` | Words that start with an action's verb (build, run, pay, send, buy, recharge, invoice, count, add) are never kept as a note: continued in the chat, or refused with why (AI off, no right). | "build every Friday …" with AI off: "Building automations needs Taskiem's AI, on the Pro plan", not a note. |
| **Phone and web** | `vc-continue-screens` | The button, the state *Continued in chat* in the voice list (a grey line, as Answered), and opening the chat at the question (the app's Taskiem chat, the web's). Drawn for the founder first. | Widget and e2e tests; pictures in light and dark. |

**Done when:** no reading the chat asked about ends as "What did you mean?"; every one is a tap in To sort or goes on in the chat.

**Built (22 December 2026):**
- `vc-ask-one`: a reading the chat asked about is asked in the chat's own words (ask `chat`); the chat's buttons, list rows or numbered menu are its taps (`voiceTapsOf`), each pressed again after the words on the reading again (a button by its id, a menu by its number); words answered are typed as the reply ("invoice Bisi 5,000 for cake", answered "0803…": the invoice held for Send). Test: `TestVoiceAsksWhatTheChatAsks`.
- `vc-continue`: every question that waits has **Continue in chat** (value `continue`); tapped by who said it, the words are said in their Taskiem chat as if typed (the WhatsApp or Telegram chat when it came from there), its question waiting there; the command is *answered*, "Continued in your Taskiem chat", `continued: web` (or the chat). The phone and the web open the Taskiem chat at once, and the command's page has **Open the chat**. Someone else's command cannot be continued in their chat. Tests: `TestVoiceAsksWhatTheChatAsks`, `e2e/voice.spec.ts` ("Continue in chat opens the Taskiem chat"), `voice_test.dart` (Continue in chat).
- `vc-continue-one`: **simpler than drafted:** while the person's chat waits on another question, Continue is refused ("your chat with Taskiem is waiting on another question: answer or cancel it there first"), rather than asking in the chat; nothing is lost.
- `vc-not-note`: words that start with what to do (build, run, pay, send, buy, recharge, invoice, count, add, record, remind, book, cancel, refund, give, order, sell, spent, create, set up) are never kept as a note: the chat reads them and says why when it does not do them ("Building with AI is not set up…"; "No workflow … matches 'salary reminders'").
- `vc-chain`: one answer is the chat's reply; a second question goes on in the chat (option B).
- `vc-continue-screens`: **not drawn first:** Continue in chat is one more of a question's taps, as the others look (the phone's `TkAnswers`, the web's answer buttons), and Open the chat the command page's button where Pay and Send are; WhatsApp's is one more button on the question. Migration `01536_voice_ask_pick_chat` (ask `chat`).


## 5. Phase VC1: airtime, data, electricity and TV by voice (server first) — built 21 December 2026

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Check today's risk first** | `vc-bill-check` | **Done 21 December 2026: nothing said by voice buys anything.** Checked in the code and with iswallet's stand-in (staging was not used: it needs a business with a funded wallet, real purchases and a real recording). A voice reading only prepares a purchase (`prepareBill`, status `prepared`); a payment is sent only through `POST /v1/payments/{id}/confirm`, which wants a PIN, a passkey or an authenticator code, and no voice code calls it; the WhatsApp PIN form is never sent from a voice reading (it has no WhatsApp channel). Every tap and answer tried (Yes, words, "1234", "123456", Send, Undo) left every payment prepared and the wallet untouched. Found on the way, for VC1: the purchase made ready ends *unsorted* with "Ready to buy … " as its reason and "I wasn't sure what to do with this" as its question, with no **Pay**; each answer prepares another purchase; electricity's company is asked in words, not taps; "recharge 1k airtime 0803…" is kept as a note. | `TestVoiceNeverBuysABill` |
| **Bills are money out** | `vc-bill-pay` | Airtime, data, electricity and TV are in voice's money-out class (VD1): read, prepared as the chat prepares them, ending *Ready to pay* with the purchase's card (the payment's link), never a Yes said for the person. | Each of the four said: `ready_to_pay`, a payment of kind bill prepared, nothing bought until the PIN. |
| **Numbers sealed and masked** | `vc-bill-private` | The phone, meter or smartcard number said is sealed in the command's words and masked in its line, question and list row. | The number appears nowhere unmasked in the API's answers or the audit. |
| **Questions for what is missing** | `vc-bill-ask` | No network ("buy 500 airtime for 0803…"): the guess from the prefix as a tap with the others. No size ("buy data for @ada"): the network's bundles as taps. No meter: "Which meter?" with saved ones. The name the biller found read back before Pay. | Each asks, and the answer prepares the purchase. |
| **Saved people and places** | `vc-bill-saved` | "recharge @adeyemi", "pay the shop's light" (a saved meter) by voice as typed. | Both prepare on the saved number. |
| **Phone and web** | `vc-bill-screens` | The command's page shows the purchase card (what, for whom masked, the biller, the amount) and **Pay** opening the device's confirm, as a payment's does. | Widget and e2e tests; pictures in light and dark. |

**Done when:** every bill said by voice ends at Pay with the PIN, and no tap skips it.

**Built (21 December 2026):**
- `vc-bill-pay`: the chat's own words for airtime, data, electricity and TV (`readAirtime`, `readBillWords`) are money out to voice (`voicePay`, `bills.buy`): read, prepared by the chat, ending *Ready to pay* with the purchase (`made_kind: payment`) and the question "Buy ₦500 MTN airtime for MTN ••4567?"; no Yes is said for the person. A purchase read again lets the one before go (cancelled), so one is ready at a time. "recharge 1k airtime 0803…" (the number said last, no "for") is read, by voice and typed alike. Tests: `TestVoiceBillsReadyToPay`, `TestVoiceNeverBuysABill`.
- `vc-bill-private`: the number is masked (••4567) in the line and the question; the words are sealed as every command's are.
- `vc-bill-ask`: a company or a plan the chat must ask for is asked with a tap each (new question kind `pick`, migration `01536_voice_ask_pick`), each tap the words said with that choice; electricity's company, then its meter type, are two taps to *Ready to pay*. Asked by the chat itself (`voiceAsk`), so in every language.
- `vc-bill-saved`: saved people and places are read as typed ("recharge @adeyemi"), by the same words.
- `vc-bill-screens`: nothing new needed: *Ready to pay* already shows **Pay** on the phone and the web, opening the payment's page, which buys a purchase (the web's "Buy MTN airtime …", the phone's payment confirm) with the PIN.


## 6. Phase VC2: sending money by voice — built 22 December 2026

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Saved people by name** | `vc-pay-name` | "pay Chidi 5k", "send Chidi 5,000 for delivery": a saved account found by its name (not only @chidi); two that fit: "Which Chidi?" with both. | Each prepares to the saved account. |
| **Someone not saved** | `vc-pay-new` | "Who is Tunde?" in To sort: the saved accounts closest as taps, and **Add an account**, which continues in the chat (`vc-continue`: the number, the bank, the name checked with the bank, read back before Pay). | "pay Tunde 5k", Tunde not saved: a saved one tapped makes it ready; Add an account goes on in the chat and ends ready to pay. |
| **No payments account** | `vc-pay-setup` | A question that opens Settings › Payments (owners), or says who can set it up, never a dead end. | The question and its link. |
| **Payroll and suppliers** | `vc-pay-more` | "pay salaries", "pay Dangote's bill" (`pay.payroll`, `buying.pay`) said: prepared, ready to pay, as their pages do. | Both end `ready_to_pay`. |
| **Read back** | `vc-pay-readback` | The ready line says who (the name the bank holds), the bank, the account masked, the amount and what for; a big amount (D21) says so. | The line's words. |

**Built (22 December 2026):**
- `vc-pay-name`: the chat reads a payee by the name as said ("pay Chidi 5k", "send 5k to Chidi Okeke", "pay Chidi Okeke 5,000"): the saved account whose name, title or a word of its title it surely is (`payAccountsLike`), typed or said alike; voice treats every payment the chat reads as money out. Test: `TestVoicePaysByName`.
- `vc-pay-new`: a name no saved account surely is: the chat asks "Who is Tunde? Send their account number and bank, like 0123456789 GTBank, or tap one of your saved accounts.", the closest (or the most recent) as buttons; an account number and bank, a saved account tapped, or @name as the answer prepares the payment with the amount and what it was for kept; Cancel lets it go. By voice the buttons are taps and the account number a typed answer (VC0); Continue in chat goes on there. Words that are a thing paid for, not a person ("pay rent 50k", "pay electricity 5k for meter …", "pay the staff …"), are left to what reads them. Tests: `TestVoicePaysByName`, `TestReadPayWords`.
- `vc-pay-setup`: no payments account: the line says where to set one up ("… Set one up on the web, in Settings › Payments."). **Simpler than drafted:** words, not a button: the phone has no payments settings page of its own. Test: `TestVoicePayNoAccountAndPayroll`.
- `vc-pay-more`: "pay salaries", "run payroll" are asked as payroll (Payrolla's runs and their approvals), never a payment to no one. **Not as drafted:** payroll is paid through its runs, not prepared as one payment; and "paid Dangote 425,000" (`buying.pay`) records a payment already made, not money sent from Taskiem, so it is left as it is. Test: `TestVoicePayNoAccountAndPayroll`.
- `vc-pay-readback`: Ready to pay asks with the payment as the bank holds it: "Pay ₦5,000 to Chidi Okeke (BAYO RICE MILLS), Access Bank ••6789, for a delivery?", and "It is a big amount: check it was heard right." over the business's big figure (D21).

## 6a. Review of VF1 to VC2 — fixed 22 December 2026

A review of the whole of PR #303 found eight things; each has a test that fails on the code before its fix.

| Found | Fixed | Test |
| --- | --- | --- |
| A name one letter off a saved account was paid ("pay Ola 5k" to Olu); an exact name with a near one beside it was asked | Only a name, title or title word said exactly is taken; the rest asked | `TestPayByNameReviewed` |
| The typed chat asked "Who is supplier Dangote?", "Who is the shop?", "Who is savings?" | Words for a thing, or another action's, are left to it | `TestPayByNameReviewed` |
| An answer could press a button its question never offered, in the speaker's chat | Only offered taps (and Continue in chat when offered) are taken | `TestVoiceChatAnswerOnlyOffered` |
| Continue in chat marked the command before the chat had it; a WhatsApp voice note past its 24 hours went on where nothing arrives | The chat first, the command marked after; past 23 hours, the Taskiem chat | `TestVoiceContinueFromWhatsApp` |
| "recharge airtime 500 08031234567" took "500 08031234567" as the phone | A number said last is a phone number's shape | `TestAirtimeNumberSaidLast` |
| A recording kept over the allowance, deleted, freed its place under the day's cap | Kept in `voice_deleted_use` (`over`) and counted | `TestVoiceDeletedNoteStaysUsed` |
| The phone's microphone stayed "Still connecting…" when the business was known after the queue was made | The queue reads the business as it is now | `voice_test.dart` (VF3, background sender) |
| "clear Tunde Bakare Bola eight" left "Bakare Bola" with the eight | The longest name first, mid-part and last in it | `TestReadingClearTakesTheWholeName` |

## 7. Phase VC3: invoices by voice — built 22 December 2026

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **The contact asked** | `vc-inv-contact` | Through `vc-continue`: "What is Bisi's phone number or email?" waits in the chat; answered there, the invoice made and held for Send. | As in VC0. |
| **Items said** | `vc-inv-lines` | (VD5) "invoice Bisi 2 cakes at 5,000 and delivery 1,500": two lines, a product matched where one fits, the total read back. | The invoice's lines. |
| **Doing things to an invoice** | `vc-inv-acts` | "send Bisi's invoice", "Bisi paid the invoice by transfer", "void the last invoice for Bisi" (held for a tap), "remind Bisi about the invoice" (held for Send). | Each, with the invoice it names; two that fit: "Which one?". |
| **Questions answered** | `vc-inv-ask` | "who hasn't paid?", "how much is Bisi owing?": answered with the figure and the page, as §27's questions. | The answers. |

**Built (22 December 2026):** typed or said, in the chat and by voice.
- Items said (`api/invoice_lines.go`): "invoice Bisi 2 cakes at 5,000 and delivery 1,500" is two lines (a quantity at a price "at" or "each" is the unit price), each matched to a product where one fits, the total and the lines read back before Yes. A comma splits only when a space follows it, never inside "5,000" (`TestParseInvoiceLines`, `TestInvoiceLinesSaid`).
- Doing things (`api/invoice_words.go`): "send Bisi's invoice", "send Bisi her invoice", "remind Bisi about the invoice" send what she owes, as "send Bisi her balance" (held for Send by voice); "Bisi paid the invoice by transfer" is a payment of all she owes; "void the last invoice for Bisi" and "void INV-0001" ask Yes first (a tap by voice), and two open invoices for her ask which by number. All are read before a new invoice is.
- Names of two words with no quantity said ("invoice Ade Bello cake 5,000 and delivery 1,500") are taken whole where the book has the customer; a new one is still its first word. An invoice already void is said so, never asked Yes again; with money paid on it, it is changed on its page.
- Questions: "who hasn't paid?" lists who owes; "how much is Bisi owing?" and "how much does Bisi owe?" give her balance, no longer taken for a stock price (`TestInvoiceWords`).

## 8. Phase VC4: stock by voice — built 22 December 2026

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Counting** | `vc-stock-count` | "we counted 18 bags of rice", "rice is 18 bags now", "we have 18 left": a count (`stock.count`), the difference read back. | Each recorded as a count. |
| **Used, damaged, lost** | `vc-stock-out` | "used 3 bags of flour", "2 crates spoilt", "1 carton missing": stock out with its reason. | Each recorded with the reason. |
| **New things** | `vc-stock-new` | "Do you sell it?" asked with **Yes, I sell it** and **No, I only use it** as taps (today a confirm). | Both answers. |
| **Selling before stock is kept** | `vc-stock-start` | (VD6) recorded as money in, and the offer to keep stock said once. | The sale recorded; the offer once. |
| **Prices and levels** | `vc-stock-ask` | "how much is rice?", "what's running low?": answered. | The answers. |

**Built (22 December 2026)** (`api/stock_words.go`), typed or said, only where the business keeps stock:
- Counting: "we counted 18 bags of rice", "we have 17 bags of rice left", "rice is 16 bags now" are counts, the difference read back; by voice, recorded at once as a count is.
- Out: "used 3 bags of rice", "2 bags of rice spoilt", "lost 1 carton of milo" take stock off with the reason.
- New things: "Do you sell it?" is never answered Yes for the person: by voice it is asked with its taps (**Yes, I sell it**, **No, I don't**, the chat's own buttons), and a tapped Yes is pressed on the same question read again.
- Before stock is kept (VD6): "sold 2 bags of rice for 90,000 cash" is money in, and "Keep count of your stock too?" is said once to the business (`tenant_said_once`, migration 01537).
- "how much is rice?" says its price and how many; "what's running low?" what is low (`TestStockWords`, `TestSaleWithNoStock`).

## 9. Phase VC5: automations by voice — built 22 December 2026

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Build** | `vc-auto-build` | Through `vc-continue`: "build every Friday text my customers who owe me" is continued in the Taskiem chat, the build started there with what was said, its questions going on in the chat. AI off or no right: said why. | The build started in the chat; the command marked continued. |
| **Run** | `vc-auto-run` | (VD4) "run Salary reminders": the automation found by name (two that fit: "Which one?"), held for **Run**; run on the tap. | Held; run on the tap; a name that fits none: "I have no automation called …", with the closest. |
| **Status** | `vc-auto-status` | "did Salary reminders run?", "what ran today?": answered at once. | The answers. |
| **Phone and web** | `vc-auto-screens` | **Run** and **Don't run** on a held run, as Send and Don't send. | Widget and e2e tests. |

**Built (22 December 2026)** (`api/automation_words.go`):
- Run (VD4): "run Salary reminders", where an automation is called that, is held for **Run**: the chat's own Start question, run only on the tap, never with Send all (refused by the server too). Words that pay salaries ("run payroll", "pay salaries for March") still go to payroll; an automation named for them ("Salary reminders") no longer does. Two that fit: the chat's "Which one?" list. A name that fits none is read by the chat as before ("No workflow … matches"); the closest name is not offered yet.
- Status: "did Salary reminders run?" says its last run (or that it has not run), "what ran today?" and "did anything fail?" the day's runs, typed or said.
- Build: continued in the Taskiem chat (VC0); with AI off, said why.
- To sort counts a held run as "to run", never as a message (`to_sort_by.to_run`); run times are said in Lagos time, in "did … run?" and "what ran today?" alike.
- Phone and web: a held run's buttons are **Run** and **Don't run**, its page "Run to check" (`heldWords`; phone `voice_test.dart`, web `voice.test.ts`). The server's behaviour is covered end to end by `TestAutomationWords`; there is no Playwright test of the web page's Run.

## 10. Order

VC0 first (the others lean on it), then VC1 (money and privacy), VC2, VC3, VC4 and VC5. One pull request for VC0 and VC1 together is fine; the rest one each, or together as the founder prefers. Each phase's decisions (§3) are asked when it starts.

## 11. Waiting on something outside the code

| Item | What it waits for |
| --- | --- |
| Bills on staging (`vc-bill-check`) | iswallet's staging account, as used for #297. |
| Yoruba, Hausa and Igbo words for the new questions | Native review of the drafts, as for VF. |
| Building automations by voice | The AI plan being on for the business (Pro). |
