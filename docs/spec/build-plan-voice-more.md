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

Underneath several of these is one gap: **when the chat asks something back, voice often says "I wasn't sure what to do with this"** instead of asking that question with its choices as taps. VC0 fixes that once for everyone.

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
| VD3 | Building an automation by voice: answer its questions one by one in the voice command (each a voice question), or say it once and continue in the chat? | Say it once; Taskiem sets up what it can and opens the build in the Taskiem chat for the rest, with a link on the command. |
| VD4 | Running an automation by voice: run at once, or wait for a **Run** tap? | Wait for Run (it may message people), as Send does. Status questions ("did Salary reminders run?") answered at once. |
| VD5 | Invoices by voice with items ("invoice Bisi 2 cakes at 5,000 and delivery 1,500"): the lines read from the words, or one line with the total? | Lines from the words, each a product when it matches one. |
| VD6 | A sale said before stock is kept: record the sale as money in (no stock), or ask to start keeping stock? | Record it as money in, and say once "Keep stock too? Start with add …". |

## 4. Phase VC0: the chat's questions become voice questions (server, phone, web)

Everything after builds on this.

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Ask what the chat asked** | `vc-ask-chat` | When a reading ends because the chat asked something (state not idle), the voice question is that question: its words, and its menu choices as taps (`c.menu`/numbered list read into `VoiceChoice`s), never "I wasn't sure what to do with this". An answer is put to the chat as the reply to that question on the reading again (the chat's own reply path), not added to the words. | "invoice Bisi 5,000 for cake" with Bisi new: asks "What is Bisi's phone number or email?"; answering "08031234567" makes the invoice held for Send. "we counted 18 bags of rice": the stock menu's choices as taps. |
| **A command is never a note** | `vc-not-note` | Words that start with an action's verb (build, run, pay, send, buy, recharge, invoice, count, add) are never kept as a note: asked about, or refused with why (AI off, no right). | "build every Friday …" with AI off: "Building automations needs Taskiem's AI, on the Pro plan", not a note. |
| **Answer chains** | `vc-chain` | A reading may ask up to three questions in a row (the contact, then the terms, then Yes); each answer keeps the ones before. | A new customer's debt: phone (or skip), terms, recorded, by three answers. |

**Done when:** no reading that the chat asked about ends as "What did you mean?".

## 5. Phase VC1: airtime, data, electricity and TV by voice (server first)

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Check today's risk first** | `vc-bill-check` | Before anything else, on staging with iswallet: say "buy 500 MTN airtime for 0803…", tap every tap the command offers. If any buys without the PIN, fix that first in its own PR, the same day. | The finding written here. |
| **Bills are money out** | `vc-bill-pay` | Airtime, data, electricity and TV are in voice's money-out class (VD1): read, prepared as the chat prepares them, ending *Ready to pay* with the purchase's card (the payment's link), never a Yes said for the person. | Each of the four said: `ready_to_pay`, a payment of kind bill prepared, nothing bought until the PIN. |
| **Numbers sealed and masked** | `vc-bill-private` | The phone, meter or smartcard number said is sealed in the command's words and masked in its line, question and list row. | The number appears nowhere unmasked in the API's answers or the audit. |
| **Questions for what is missing** | `vc-bill-ask` | No network ("buy 500 airtime for 0803…"): the guess from the prefix as a tap with the others. No size ("buy data for @ada"): the network's bundles as taps. No meter: "Which meter?" with saved ones. The name the biller found read back before Pay. | Each asks, and the answer prepares the purchase. |
| **Saved people and places** | `vc-bill-saved` | "recharge @adeyemi", "pay the shop's light" (a saved meter) by voice as typed. | Both prepare on the saved number. |
| **Phone and web** | `vc-bill-screens` | The command's page shows the purchase card (what, for whom masked, the biller, the amount) and **Pay** opening the device's confirm, as a payment's does. | Widget and e2e tests; pictures in light and dark. |

**Done when:** every bill said by voice ends at Pay with the PIN, and no tap skips it.

## 6. Phase VC2: sending money by voice

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Saved people by name** | `vc-pay-name` | "pay Chidi 5k", "send Chidi 5,000 for delivery": a saved account found by its name (not only @chidi); two that fit: "Which Chidi?" with both. | Each prepares to the saved account. |
| **Someone not saved** | `vc-pay-new` | "Who is Tunde? Pick an account, or add one": the saved accounts closest, and *Add an account* (account number and bank asked, the name checked with the bank, read back before Pay). | "pay Tunde 5k", Tunde not saved: asked; the account added and the payment ready. |
| **No payments account** | `vc-pay-setup` | A question that opens Settings › Payments (owners), or says who can set it up, never a dead end. | The question and its link. |
| **Payroll and suppliers** | `vc-pay-more` | "pay salaries", "pay Dangote's bill" (`pay.payroll`, `buying.pay`) said: prepared, ready to pay, as their pages do. | Both end `ready_to_pay`. |
| **Read back** | `vc-pay-readback` | The ready line says who (the name the bank holds), the bank, the account masked, the amount and what for; a big amount (D21) says so. | The line's words. |

## 7. Phase VC3: invoices by voice

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **The contact asked** | `vc-inv-contact` | Through VC0: "What is Bisi's phone number or email?", answered by voice or typed; the invoice made and held for Send. | As in VC0. |
| **Items said** | `vc-inv-lines` | (VD5) "invoice Bisi 2 cakes at 5,000 and delivery 1,500": two lines, a product matched where one fits, the total read back. | The invoice's lines. |
| **Doing things to an invoice** | `vc-inv-acts` | "send Bisi's invoice", "Bisi paid the invoice by transfer", "void the last invoice for Bisi" (held for a tap), "remind Bisi about the invoice" (held for Send). | Each, with the invoice it names; two that fit: "Which one?". |
| **Questions answered** | `vc-inv-ask` | "who hasn't paid?", "how much is Bisi owing?": answered with the figure and the page, as §27's questions. | The answers. |

## 8. Phase VC4: stock by voice

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Counting** | `vc-stock-count` | "we counted 18 bags of rice", "rice is 18 bags now", "we have 18 left": a count (`stock.count`), the difference read back. | Each recorded as a count. |
| **Used, damaged, lost** | `vc-stock-out` | "used 3 bags of flour", "2 crates spoilt", "1 carton missing": stock out with its reason. | Each recorded with the reason. |
| **New things** | `vc-stock-new` | "Do you sell it?" asked with **Yes, I sell it** and **No, I only use it** as taps (today a confirm). | Both answers. |
| **Selling before stock is kept** | `vc-stock-start` | (VD6) recorded as money in, and the offer to keep stock said once. | The sale recorded; the offer once. |
| **Prices and levels** | `vc-stock-ask` | "how much is rice?", "what's running low?": answered. | The answers. |

## 9. Phase VC5: automations by voice

| Task | Item | Fix | Test |
| --- | --- | --- | --- |
| **Build** | `vc-auto-build` | (VD3) "build every Friday text my customers who owe me": the build started as the chat starts it, with what was said; the command says "Started in your Taskiem chat" with a link that opens it there, where its questions go on. AI off or no right: said why. | The build started in the chat; the command's link. |
| **Run** | `vc-auto-run` | (VD4) "run Salary reminders": the automation found by name (two that fit: "Which one?"), held for **Run**; run on the tap. | Held; run on the tap; a name that fits none: "I have no automation called …", with the closest. |
| **Status** | `vc-auto-status` | "did Salary reminders run?", "what ran today?": answered at once. | The answers. |
| **Phone and web** | `vc-auto-screens` | **Run** and **Don't run** on a held run, as Send and Don't send. | Widget and e2e tests. |

## 10. Order

VC0 first (the others lean on it), then VC1 (money and privacy), VC2, VC3, VC4 and VC5. One pull request for VC0 and VC1 together is fine; the rest one each, or together as the founder prefers. Each phase's decisions (§3) are asked when it starts.

## 11. Waiting on something outside the code

| Item | What it waits for |
| --- | --- |
| Bills on staging (`vc-bill-check`) | iswallet's staging account, as used for #297. |
| Yoruba, Hausa and Igbo words for the new questions | Native review of the drafts, as for VF. |
| Building automations by voice | The AI plan being on for the business (Pro). |
