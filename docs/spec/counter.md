# The counter: selling at a till, and selling by scanning

Status: **decided 9 December 2026: the founder took every recommendation of §13** ([decision 0076](../decisions/0076-the-counter.md)); **C0 and C1 built 10 December 2026 at the founder's ask ("Build the first two phases"), after a demo of the screens; §17 says what was built and what was not. C2 (the receipt) built the same day at the founder's ask ("Proceed with the next phase"), §19. C3 to C7 are not built.** Written 9 December 2026 at the founder's ask ("a plan for adding barcode scanning to our POS; before that we have to add POS to our app, so dig into the codebase to find what already exists and what to add"), and read against the code on main that day (§3). §13 lists what the founder had to decide, each with the recommendation that is now the decision. Builds on [stock by chat](stock.md) ([0057](../decisions/0057-stock-by-chat.md)), [stock apart from products](what-a-business-buys.md) ([0070](../decisions/0070-stock-apart-from-products.md)), [device fields](device-fields.md) (Scan to count, D2), [chat tools](chat-tools.md) (the cashier's Sell and the handover), [POS terminals](../decisions/0040-pos-terminals.md), [no sheet needed](no-sheet-needed.md) (credit sales) and [voice](voice.md).

**What Taskiem is for** ([0068, amendment](../decisions/0068-taskiem-for-everyone.md#amendment-2026-11-19-what-taskiem-is-for)): this plan is weighed by the work it takes off a shop. A provisions store or a pharmacy today sells from memory and a calculator, writes the day in a notebook, and learns what is missing when a shelf is empty or the cash is short. After this plan the person at the counter scans or taps what is bought, takes the money, and the stock, the day's takings and the cash to hand over are already right.

## 1. Summary

Most of a point of sale is already in Taskiem. A sale of several items, paid in cash, by transfer, on a card terminal or on credit, lowers the stock and lands in the money log through one engine path, from chat, voice, the web and the phone app. Each stock item can already hold a barcode, and the phone app already scans barcodes to count stock.

What is missing is the counter itself:

1. **No screen is built for selling all day.** Selling is a sheet opened from a chat, or a form on the Stock page. Neither is a till: nothing shows the change to give, nothing stays open between buyers, and the buyer gets no receipt.
2. **The scanner does not sell.** The app's scanner adds to a count, never to a sale. The web shows no barcode anywhere on its stock screens.
3. **A sale needs a connection.** The app keeps voice notes and chat messages when the network drops, but a sale tapped on the screen fails.
4. **The cashier's day is not kept.** The handover adds up the day live and tells the managers, but nothing stores the float a cashier started with, what the drawer should hold, or what was short.
5. **A sale cannot be taken back** once its money is matched, except by adjusting stock by hand.

This plan adds:

| # | What | Built on |
| --- | --- | --- |
| 1 | **The counter** (§5): one screen to sell from, on the phone app and the web, with the change, a customer for credit, and the next sale ready at once | `stock.RecordSale`, the sell sheet, the cashier role |
| 2 | **Selling by scanning** (§6): the phone's camera, a handheld scanner, and on the web the browser's own reader; a code that is not known yet is taught at the counter | `stock_items.code`, the app's `CodeScanner`, the web's `CodeScan` |
| 3 | **A receipt** (§7): on the screen, sent to the buyer's WhatsApp, and later printed | The receipt PDF fonts, school and payment receipts |
| 4 | **Selling without a connection** (§8) in the phone app | The app's encrypted store and its voice queue; the sale's idempotency key |
| 5 | **The cashier's day** (§9): a float, the cash the drawer should hold, the cash counted, and a cashier whose app is the counter and nothing else | `staff_clock`, the handover, the one-screen session of the gate |
| 6 | **Taking a sale back** (§10) | `stock_sales` and its movements |

The first three are the plan's core. A shop can use the counter with no scanner at all; scanning makes it faster.

## 2. Words used here

| Word | Meaning |
| --- | --- |
| **Counter** | The screen a shop sells from, **Sell** in the menu. This plan's name for what the trade calls a POS (§13, 1) |
| **Terminal** | The bank's card machine (Moniepoint, OPay). In Nigeria "POS" means this machine, and in the code `pos` is already the way of paying by it |
| **Sale** | One buyer's items and what they paid: a `stock_sales` row, reference `S-XXXXXX` |
| **Item** | Something the shop sells: a catalogue row, counted by a stock item |
| **Code** | The barcode's number, kept on a stock item (`stock_items.code`) |
| **Scanner** | The phone's camera, or a handheld device that reads a barcode and types its number |
| **Float** | The cash a cashier starts the day with, for change |
| **Cash-up** | Counting the drawer at the end of a shift and comparing it with what the sales say |

## 3. Where we are

Read from main on 9 December 2026.

**Sales.** `engine/stock/sales.go` is the one path. A sale has 1 to 50 lines, an amount (the lines' total, or one the seller says), and one way to pay: `cash`, `transfer`, `pos` (a terminal) or `credit`. `RecordSale` writes the sale, one stock movement per item, a cash entry in the money log for cash, and matches transfer and terminal sales to the money when it arrives. Its idempotency key makes a repeat harmless. A sale is never changed (a trigger keeps it); it can be undone once, only while its money is unmatched (`UndoSaleTx`).

**Where a sale is made today.**

| Door | Where | Notes |
| --- | --- | --- |
| Chat and voice | `sold 3 bags of rice 45,000 cash` (`api/whatsapp_stock.go`, five languages); voice runs the same words | The only door that takes **credit** and an item not in the catalogue |
| Web | **Record a sale** on the Stock page; the **Sell** sheet in the staff chat (`web/src/pages/ChatStaff.tsx`) | Cash, transfer, terminal |
| Phone app | The sell sheet (`mobile/lib/chat/sell_sheet.dart`); a sale form on the stock page | A basket with steppers and a search box |
| API | `POST /v1/stock/sales` (`table.edit`, an `Idempotency-Key`) | Lines priced by the server from the catalogue |
| Workflows | `stock@1 record_sale` | |

**Items and codes.** A product is a row of the catalogue table; a stock item counts it (`product_stock`, with `uses`: a pack of 6 uses 6 of its item). `stock_items.code` (migration 00590) is the item's barcode: up to 64 characters, one item per code among a business's current items. `PATCH /v1/stock/items/{id}` sets it and answers 409 `code_taken` with the other item's name. Nothing else carries a code: not a product, not a size, not a pack. `GET /v1/stock` returns every item with its code (a business has at most 5,000), and each screen searches that list itself; there is no search or lookup route.

**Scanning.**
- The phone app has `mobile_scanner` and one scanner of its own (`mobile/lib/chat/code_scanner.dart`): `scanOne`, `scanMany` (a second and a half between reads), six formats (QR, EAN-13, EAN-8, UPC-A, UPC-E, Code 128), and typing "the numbers under the barcode" when the camera cannot read.
- **Scan to count** uses it (`stock_page.dart`): each scan adds one to the item whose code matches; a code nobody knows is asked about ("Which item is this?") and saved.
- The web reads codes with the browser's own `BarcodeDetector` in a form's scan field only (`web/src/forms/DeviceField.tsx`), with typing as the fallback. Safari has no `BarcodeDetector`.
- The camera permission is declared on Android and iOS, and asked only on a tap.

**People.** The built-in **cashier** role (`table.read`, `table.edit`, `order.handle`, `invoice.read`) exists, and its chat shows only Sell, Orders and Stock. It is not held to one screen. A **shift manager** role adds the handover. `staff_clock` records clocking in and out. The handover (`POST /v1/chat-handover`) takes the cash counted and a note, clocks the person out, and tells the managers; nothing of it is stored but an audit line.

**Receipts.** None for a counter sale. Schools and payments have PDF receipts with a page that proves them (`engine/schools/receiptpdf.go`, `api/payments_receipt.go`), and there are receipt fonts in `engine/pdf`. Nothing prints to a thermal or Bluetooth printer.

**Offline.** The app's encrypted store keeps chat messages, voice commands and form answers and sends them when the network is back. A voice sale survives; a tapped sale does not. The web keeps nothing.

**Terminals.** Money from a Moniepoint or OPay terminal arrives by itself as a `pos_sale` entry and is matched to a sale by amount within twelve hours. The Moniepoint connector can also push an amount to a terminal (`request_payment`), but only a workflow can call it.

**Already said to be out of scope** in [stock](stock.md) §12: barcodes and scanning (now partly built), and fractional quantities and selling by weight.

## 4. Who this is for

A shop with one to three people selling: a provisions store, a mini-mart, a pharmacy, a phone accessories or cosmetics shop. They sell five to thirty items to a buyer, take cash, transfers and a terminal, and give credit to people they know. Many of their goods carry a manufacturer's barcode; many (loose rice, local snacks, repackaged goods) carry none.

It is **not** for a supermarket lane. A lane's fixed scanner reads in under a tenth of a second at any angle, weighs produce, and serves a trolley of sixty items. A phone's camera needs aiming for each item. That is fine at five to thirty items and too slow at sixty. With a handheld scanner paired to the phone or a laptop (§6.3) the gap narrows, and that is this plan's answer for a busier shop.

## 5. The counter

### 5.1 The screen

One screen, on the phone app and on the web, opened from the home tabs and the menu as **Sell**.

- **Top:** a search box and a **Scan** button. Typing filters the shop's items by name; a handheld scanner's code is taken here too (§6.3).
- **Middle:** the sale so far, a row an item: name, a stepper for how many, the price, the line's total. A row is removed by stepping to nothing. Below the rows, the total.
- **Bottom:** **Take payment**.

Below the search box, while the sale is empty, are the shop's most sold items as large buttons (the day's `top` from `stock.Day`), for goods with no barcode.

A row's price can be changed only by someone who may (§5.4). An item the shop has run out of can still be sold: the sale is recorded and says what was short, as today (`CounterSale.Short`); the counter shows "2 left" in amber before, not a refusal after. A buyer at the counter is holding the goods.

### 5.2 Taking payment

**Take payment** shows the total and four choices, the ways the engine already has:

| Way | The counter asks | What is recorded |
| --- | --- | --- |
| **Cash** | What the buyer gave (optional). It shows the change | The sale, and cash in the money log, as today. The amount given is kept with the sale (§11) |
| **Transfer** | Nothing; it shows the shop's account to read out, where one is set | A sale that waits for its money and is matched when it lands |
| **Terminal** | Nothing in the first build. Later, **Send to terminal** pushes the amount to the shop's Moniepoint terminal (§12, C6) | A sale that waits for the terminal's money |
| **On credit** | Who: a customer from the notebook, or a new name and phone | The sale and the customer's debt, as chat does today (`OnCredit`). This is new for the web and the app: `POST /v1/stock/sales` gains the customer |

One way to pay a sale, as the engine has it. Part cash and part transfer is a decision (§13, 5).

After payment the screen shows **Sold**, the receipt (§7), and **Next sale**, which is also what any scan or tap on the next item does. The cashier never goes back to a list between buyers.

### 5.3 What it writes

Nothing new in the engine for a plain sale: the counter calls `POST /v1/stock/sales` with its lines, way of paying and a key it made when the sale began, and the server prices the lines from the catalogue. Chat, voice, the Stock page and the counter stay one record. A sale made at the counter is marked as such (`via`, §11), so the day's figures can say how much was sold where.

### 5.4 Who may do what

| Action | Who |
| --- | --- |
| Sell at the listed price, by any way of paying but credit | Anyone who may edit the table (`table.edit`): the cashier role and above |
| Sell on credit | As chat today: those who may manage invoices, or a cashier where the owner allows it (a setting, off by default) |
| Change a line's price, or the sale's amount | A new permission, `sale.price` (owner, admin, shift manager by default). Without it the price is fixed. Each change is audited with the listed and the sold price |
| Undo a sale | As today: the person who made it, or a manager, while its money is unmatched |
| See cost and profit | Not on the counter at all |

## 6. Selling by scanning

### 6.1 What a scan does

A scan reads a code and adds one of its item to the sale. The same code again adds one more to that row. The screen answers each read with a sound and a short buzz, and the row flashes, so the cashier need not look down.

The match is made on the device, against the list the counter already holds (`GET /v1/stock`, every item with its code). That is what makes a scan instant and what lets it work without a connection (§8). The server adds `GET /v1/stock/lookup?code=` for a shop past the list's size and for other clients, answering the same item.

In the phone app the camera stays open across scans (`scanMany`), in the top third of the screen with the sale below it, so a cashier scans five items without touching the screen. The gap between two reads of the same code stays a second and a half, so one pass of the camera is one item.

### 6.2 A code the shop does not know

Three cases, each with one answer:

- **The item exists, without a code.** The counter says "This barcode is new. Which item is it?" and lists the items by name. Picking one saves the code on it (`PATCH /v1/stock/items/{id}`, as Scan to count does) and adds it to the sale. The shop's barcodes are learnt while selling, never in a setup session. Saving a code needs `table.edit`; a cashier has it.
- **The item is new.** "Add it" takes a name and a price and makes the item with its code, then sells it. Only for those who may add items; a cashier is told to call the manager, and may sell it as an item by name meanwhile.
- **Nothing to do with the shop.** "Not now" closes the question and nothing is saved.

A code another item already has is refused with that item's name, as today.

### 6.3 A handheld scanner

A USB or Bluetooth scanner types the code's digits and presses Enter, as a keyboard would. The counter listens for that: digits arriving faster than a person types, ended by Enter, are a scan wherever the cursor is, and never land in the search box as text. This works on the web (a laptop at the counter with a USB scanner) and in the phone app (a Bluetooth scanner paired to the phone), with no driver and no setting. It is the cheapest way to a fast counter, and the scanner costs less than a phone.

**Phone and scanner together.** A Bluetooth scanner paired to the phone and the phone's own camera feed the same sale, with nothing to switch: the handheld for most items, the camera when the handheld is charging or out of reach. This is the setup for a busier shop. The phone stays the till (the sale, the payment, the receipt, the stock) and the handheld gives it a lane's reading speed.

Two things a paired scanner brings, to be handled in the build and tried in a shop first (§15):

- **The phone may hide its own keyboard**, because it takes the scanner for a keyboard, and the cashier then cannot type a name into search. The counter is made to need typing as little as it can (the buttons of §5.1, the short numbers of §6.6), the search box says how to bring the keyboard back, and the guide shows the phone's setting and the scanner's own button for it.
- **A scanner sleeps and its pairing drops.** The counter cannot ask a keyboard whether it is there, so it shows when it last heard from one ("Scanner: a moment ago") and offers the camera at once when a cashier taps Scan.

### 6.4 The web's camera

The web uses the browser's own reader where there is one (Chrome and Edge on Android and on computers). Where there is none (Safari, Firefox), the counter says so in plain words and offers the two things that work: a handheld scanner, or the phone app. Adding a reader written in script to cover those browsers is a decision (§13, 6): it is a large download and reads slower than the app.

### 6.5 Packs and singles

A carton and a piece of the same goods are two products counted by one stock item, and in the shops this plan is for they have different barcodes. Today a code lives on the stock item, so one code cannot say which was scanned (the app guesses the single).

This plan moves the code to where it is unambiguous: **a product may have its own code** (`product_codes`, §11), and the stock item's code is the fallback for the product that uses one of it. A carton's barcode then sells a carton and lowers the stock by its `uses`. Scan to count keeps reading the stock item's code and learns the carton's as "one carton, 24 pieces". A product sold in sizes keeps a code for each size, as now.

### 6.6 Goods with no barcode

Three ways, in the order built:

1. **The buttons** of §5.1 and the search box. Nothing to set up.
2. **A short number.** An item may have a number of two to four digits the cashier types ("14" for a sachet of water); typed and Enter, it is a scan. It is kept as a code.
3. **The shop's own labels** (later, §12 C7): Taskiem makes a code for an item and a sheet of labels to print and stick.

**Sold by weight** (rice from a sack, by the kilo) needs quantities that are not whole numbers, which stock does not keep today. It stays out of this plan (§14), with the barcodes a scale prints that carry a weight or a price.

### 6.7 What a scan must never do

- Sell something the cashier did not see: every read is shown on the sale before payment, and a row is removed with one tap.
- Read twice by accident: the gap of §6.1.
- Guess: a code that matches nothing asks (§6.2). It never picks the nearest name.
- Ask for the camera before it is wanted: the permission is asked on the first tap of **Scan**, as everywhere in the app.

## 7. A receipt

After **Sold** the counter shows the receipt: the shop's name, the sale's reference and time, each item with how many and its price, the total, how it was paid, the change, and who sold it.

- **Send it.** A buyer's phone number, typed once, sends the receipt to their WhatsApp (else SMS) as a short message with a link. The number is asked only when the buyer wants a receipt, is sealed like every customer's, and is not kept as a contact unless the shop saves it.
- **The link** opens a page of the shop's that shows the receipt and proves it is the shop's, as a school's receipt page does. It shows nothing but the receipt.
- **A PDF** in the narrow shape of a till roll, from the same fonts the other receipts use, for a buyer who asks for a file.
- **Print** (a later phase, §12 C5): on the web, the browser's print to a receipt printer the laptop already knows; in the app, a Bluetooth receipt printer. Printing is the one part of this plan that needs hardware tried in a real shop first (§15).

No receipt is forced on a sale. Most buyers at a provisions store want none.

## 8. Selling without a connection

In the phone app, a sale made with no connection is kept on the phone and sent when the network is back, as a voice command is today.

- The counter keeps the items, their prices and codes from its last read, so scanning and search work offline.
- A sale's key is made when the sale begins. Sent twice, it is one sale; the server already promises this.
- A kept sale shows on the counter as **Waiting to send (3)**, oldest first. Each is sent in order; one the server refuses (an item removed since) stops there and says why, and nothing behind it is lost.
- Prices are those of the last read. A price the owner changed while the phone was away is not applied to a sale already made: the buyer paid what the screen said. The sale records the price sold at, as a price change does today.
- Stock can go below what was there: two phones offline can each sell the last one. The sale stands and is marked short, and the owner's morning list says so. A shop cannot unsell goods that left.
- **Credit and Send to terminal need a connection**, and say so: one writes a debt against a person, the other talks to a machine.
- The day's totals and the cash-up (§9) say when sales are still waiting on a phone.

The web's counter needs a connection in this plan. It says "You are offline" and keeps the sale on the screen until the network is back; it does not queue.

## 9. The cashier's day

### 9.1 A shift

A cashier **opens** the counter by saying the float in the drawer, and **closes** it by counting the cash. Between the two, every sale they make belongs to the shift.

At close the counter shows what the drawer should hold: the float, plus cash sales, less cash given back for returns (§10), less cash taken out and noted ("paid the water seller 2,000"). The cashier types what they counted. The difference is kept, with a note where there is one, and the managers are told when it is past an amount the owner sets.

This stores what the handover works out live today. A shop that does not want shifts never sees them: a counter with no shift open simply sells, as now, and the handover stays as it is.

### 9.2 A cashier's app is the counter

A member with only the cashier role signs in to the counter and nothing else: no menu, no money pages, no settings. The server refuses every other route, as it does for a school's gate.

On main only the school's gate is held this way (`access.GateOnly`). The [e-commerce](ecommerce.md) work makes the one-screen session general (a `confined` list in `api/desk.go`, in its pull request, not yet on main). This phase uses that and so follows its merge. Today's cashier, who also sees Orders and Stock in chat, becomes a choice the owner makes when adding the person: **Counter only**, or **Counter, orders and stock**.

### 9.3 More than one till

Two cashiers on two phones are two shifts, each with its own float and cash-up. A named till ("Till 1") is not needed for that. Several branches with their own stock are another plan (§14).

## 10. Taking a sale back

A buyer returns a tin; a cashier rang up the wrong thing an hour ago and the transfer has landed. Undo no longer applies.

A **return** names the sale and the items coming back. It puts those items back in stock (or not, for spoiled goods, with the reason), and records the money given back: cash out of the drawer, a transfer the owner makes, or the customer's debt lowered for a credit sale. The sale itself is never changed, as the trigger insists; the return is its own record that points at it, and the day's figures net the two.

Who may: a manager, or a cashier up to an amount the owner sets. Every return is audited and shows in the cash-up.

## 11. Storage and API, in outline

Named so the size is seen; migration numbers are taken when each phase is built, after main's.

- **`stock_sales`** gains `via` (`counter`, `chat`, `voice`, `web`, `workflow`), `tendered_kobo` for cash, `shift_id`, and the price listed beside the price sold on a line whose price was changed. The trigger that keeps a sale unchanged stays; these are written with the sale.
- **`product_codes`**: tenant, code, product id; one product per code among a business's current products. `stock_items.code` stays as the code of the product that uses one of its item.
- **`counter_shifts`**: who, opened and closed at, the float, cash expected, cash counted, the note.
- **`counter_cash_moves`**: cash taken out of or put into the drawer in a shift, with why.
- **`stock_returns`**: the sale, the lines, whether each went back to stock, how the money went back, by whom.
- **`sale_receipts`**: the sale, a link's hash, where it was sent, sealed.
- **API** under `/v1/counter/`: `GET /v1/counter` (the items, the open shift, what is waiting), `shifts` (open, close, cash moves), `returns`, `receipts`; `GET /v1/stock/lookup?code=`; `PUT /v1/stock/products/{id}/code`. `POST /v1/stock/sales` gains `via`, `tendered_kobo` and a customer for credit. OpenAPI and the app's client as always.
- **A permission**, `sale.price`, and a setting each for credit by cashiers (off by default), the return a cashier may make alone, and the cash difference that tells the managers.
- **The phone app's store** gains a table of sales waiting to send, beside its voice queue.

## 12. Phases

Each is a pull request that can ship by itself.

| Phase | What | Done when |
| --- | --- | --- |
| C0 | **The counter** on the phone app and the web (§5): the screen, the buttons and search, cash with change, transfer, terminal, credit with a customer, `via`, the price permission | A cashier sells four items to three buyers in a row without leaving the screen; a credit sale made on the app shows in the customer's notebook |
| C1 | **Selling by scanning** (§6.1 to §6.4, §6.7): the app's camera, a handheld scanner on app and web, the web's camera where the browser reads, teaching a new code, the lookup route, barcodes shown on the web's stock screens | Ten barcoded items are sold by scanning alone; an unknown code is taught at the counter and sells the next time with no question |
| C2 | **A receipt** on the screen, by WhatsApp and as a PDF (§7) | A buyer's phone opens the shop's receipt for a sale made a minute ago |
| C3 | **Without a connection** in the phone app (§8) | Five sales made in flight mode are in the day's figures, once each, within a minute of the network returning |
| C4 | **Packs and short numbers** (§6.5, §6.6): a product's own code, a typed number | A carton's barcode sells a carton and lowers the pieces by 24 |
| C5 | **The cashier's day** (§9) and **printing** (§7) | A cashier opens with a float, sells, closes 500 short, and the manager is told; a receipt prints on a Bluetooth printer |
| C6 | **Returns** (§10) and **Send to terminal** (§5.2) | A tin sold an hour ago comes back, the stock and the drawer are right; the terminal shows the sale's amount without it being typed |
| C7 | **The shop's own labels** (§6.6) | An item with no barcode gets one, printed, and scans |

C0 and C1 together are the answer to the ask. C1 is small because the scanner, the code column and the teaching of a code are built; it is mostly the counter using them.

## 13. For the founder to decide

On 9 December 2026 the founder took each recommendation below as the decision ([0076](../decisions/0076-the-counter.md)); any can still be changed, and the build follows when it is asked for.

| # | Question | Decided |
| --- | --- | --- |
| 1 | What is it called? | **Sell** in the menu, "the counter" in guides. Not "POS": to a Nigerian shop that is the card machine, and the app already uses the word for it |
| 2 | Who is the first customer: a shop with one or two people selling, or a supermarket? | **The small shop.** A supermarket lane needs a fixed scanner, a scale and sixty items a minute; the phone cannot be that, and the plan should not pretend |
| 3 | Is the counter part of Stock, or an area of its own to turn on? | **Part of Stock**, on for everyone who keeps stock. It is the same record as chat's `sold`, and hiding it behind a switch would hide the fastest way to use what they have |
| 4 | Does scanning wait for the counter, or go into today's sell sheet first? | **With the counter (C1 after C0).** A scanner on a sheet that closes after each sale teaches the wrong habit |
| 5 | Part cash, part transfer on one sale? | **Not in this plan.** One way to pay keeps matching money to sales simple. A cashier makes two sales. Ask again after a pilot |
| 6 | A script-based reader for browsers with none (Safari, Firefox)? | **No.** Say so plainly and point to a handheld scanner or the app. It is a large download for a slower read |
| 7 | Handheld scanners: support them from the start? | **Yes, in C1.** It is listening for fast typing, no driver, and it is what makes the web's counter worth having |
| 8 | A discount on a sale (a percent off, a promo)? | **Only the price change of §5.4 for now**, behind its permission and audited. Discount codes exist for order forms; a counter's promotions are a later plan |
| 9 | May a cashier sell on credit? | **Off by default, a setting.** Credit is a decision about a person; the owner chooses who makes it |
| 10 | Is the cashier held to the counter (§9.2)? | **Yes as a choice when adding them**, default Counter only. It follows the e-commerce work's merge |
| 11 | Printing in the first build? | **No (C5).** WhatsApp receipts cost nothing and need no hardware. Printing needs printers tried in a shop first |
| 12 | Offline on the web too? | **No.** The phone app is the device that leaves the network; a laptop at a counter mostly has it |
| 13 | What does it cost? | **In every plan that has Stock**, with shifts and returns in the paid plans. A founder's call with the pricing in [billing](../billing.md) |

## 14. What this is not

- **A supermarket's lane system.** No fixed scanner, scale, customer display, or cash drawer that opens by itself.
- **Selling by weight**, or quantities that are not whole numbers; and the barcodes a scale prints.
- **Several branches** with their own stock and transfers between them.
- **Batches and expiry dates.** A pharmacy can sell at the counter, but the counter does not know which batch a pack came from or warn of one past its date. [Stock](stock.md) §12 leaves that for later.
- **A loyalty scheme**, gift cards or store credit beyond the notebook's debts.
- **A tax receipt.** The receipt says what was sold and paid. A VAT invoice is [invoices](../invoices.md).
- **A new way to record a sale.** Every sale still goes through `stock.RecordSale`; chat's `sold` and the counter are one record.
- **Card payments taken by Taskiem.** The bank's terminal takes the card; Taskiem matches its money to the sale.

## 15. Needs a person

| What | Who |
| --- | --- |
| Three cheap scanners (USB, Bluetooth, a phone sled) bought and tried on the app and the web's counter, with the barcodes of twenty common goods from a Lagos shop | The founder or a field agent |
| How many goods in a real provisions store, a pharmacy and a cosmetics shop carry a readable barcode | A field agent, a count in three shops |
| A Bluetooth receipt printer or two tried from Android and iOS before C5 is planned in detail | An engineer with the hardware |
| A pilot shop for C0 and C1, and its cashier's first day watched | The founder |
| Whether a receipt sent by WhatsApp needs a template of its own approved by Meta | Whoever handles the WhatsApp account |

## 16. Tests

| Area | Tests |
| --- | --- |
| The counter | A sale by each way of paying; the change; credit with a known and a new customer; a price changed with and without the permission, audited; sold out sold short; `via` on the day's figures |
| Scanning | A known code adds one, again adds one more; the gap between reads; an unknown code taught to an item, made a new item, or dismissed; a code already another item's refused with its name; a handheld scanner's typing taken as a scan and never as search text; a browser with no reader told so |
| Packs | A carton's code sells a carton and lowers stock by its `uses`; the stock item's code still counts singles |
| Receipts | The page shows the receipt and nothing else, by its link alone; the number sealed; the PDF's shape |
| Offline | Sales made with no network sent once each, in order; one refused stops and says why; a price changed meanwhile not applied; two phones selling the last one |
| The cashier's day | Open, sell, take cash out, close short and over; the managers told past the amount; a cashier-only session refused every other route |
| Returns | Goods back to stock or not; cash, transfer and credit given back; the sale unchanged; the cash-up nets it |
| The app and the web | The counter at 360 and 390 px, light and dark, with axe; the app's screens in the calm look, in the parity and looks tests; every word against the plain-words list |
| End to end | A cashier with a Bluetooth scanner opens with a float, scans six items, takes cash and gives change, sends the receipt, sells two more offline, closes the shift, and the owner's morning summary has all of it |

## 17. As built: C0 and C1 (10 December 2026)

The founder saw a working demo of the screens first, then asked for the build. What is in the code:

**The server.**

- Migration `01580_counter.sql` (numbered 01400 at first; moved above main's and the e-commerce branch's when main took 01400): `stock_sales.via` and `stock_sales.tendered_kobo` (cash only, the amount or more), and `stock_settings.cashier_credit` (off by default). No new table. A line whose price was changed keeps `listed_kobo` in the sale's lines; no column was needed. `shift_id` waits for C5.
- The permission `sale.price` (`engine/access`): the owner, an admin and a shift manager hold it.
- `POST /v1/stock/sales` (`api/stock_sales.go`) takes `via` (`counter` or `web`), `tendered_kobo` and a `customer` for a sale on credit, made in the sale's transaction as chat's is (`creditFromAPI`, sharing `creditDraft` with chat). A price that is not the listed one is refused without `sale.price` and audited with it (`priceChanges`).
- `GET /v1/counter`, `GET /v1/counter/customers` and `GET /v1/stock/lookup` (`api/counter.go`), in the Stock area.
- Chat marks its sales `chat` or `voice`, a workflow's are `workflow`; the day adds up by where (`Day.ByVia`).

**The web.** `/sell` (`web/src/pages/Sell.tsx`, logic in `lib/counter.ts`), in the menu for anyone with `table.edit` and in a cashier's phone tab bar. The items stay beside the sale on a wide screen. The camera uses the browser's own reader and says so where there is none. The Stock page's rows show each item's barcode. **Settings** on the counter (for `storefront.manage`) holds **Cashiers may sell on credit**.

**The app.** `SellScreen` (`mobile/lib/chat/counter.dart`), opened by the Sell tool and Record a sale in place of the old sell sheet. The camera is set into the screen above the sale and stays open (`sellCamera` in `code_scanner.dart`); the row just read is scrolled into view. A scanner paired to the phone is read from the hardware keys.

**Tests.** `api/counter_test.go` (`TestCounter`); `web/src/lib/counter.test.ts`, `web/e2e/sell.spec.ts`, the page in the accessibility and plain-words lists; `mobile/test/counter_test.dart` with the screen's pictures (`sell-empty`, `sell-sale`, `sell-sold`, light and dark).

**Where the build differs from §5 and §6, or stops short.**

| The plan | As built |
| --- | --- |
| The most sold as large buttons (§5.1) | Tiles on the web; rows in the app, as its calm look draws a list to tap |
| The most sold are the day's `top` | The last 14 days', so a morning opens on yesterday's; with none sold yet, the list's first items |
| "Scanner: a moment ago" (§6.3) | "Scanner connected" once a scan has been heard; no clock on it |
| A cashier may not add a new item (§6.2) | The counter offers **Add it as a new item** only with `sale.price`. The route `POST /v1/stock/items` still takes anyone with `table.edit`, as chat's "add" does: the rule is the counter's, not the server's |
| The price rule (§5.4) | On the web's, the app's and the API's sales. Chat's "sold … 45,000" still takes the amount said, by anyone who may sell |
| A sound on each read (§6.1) | A beep on the web; the phone's click and a buzz in the app |
| A product in sizes and colours | Its sizes are found by search and by their own barcodes, named "Sneakers (42, Black)"; there is no picker by choice on the counter |
| An item with no price | Not offered at the counter: a cashier is never asked for a price |
| The receipt after payment (§5.2) | The Sold page lists the sale; sending and printing are C2 and C5 |
| Undo a sale (§5.4) | Not on the counter yet; a sale is undone where it was before |

**Needs a person.** The camera in a real browser and on a real phone, and a real Bluetooth scanner paired to a phone (the two caveats of §6.3), were not tried: the tests stand a camera in and send the scanner's keys. The first shop's first day (§15) is still to do.

## 18. Reviewed for bugs and gaps (10 December 2026)

After main was merged in, the build was read again by a second reader and by its author. Fixed:

| What was wrong | Now |
| --- | --- |
| An item with no listed price on a sale switched the amount check off, so a cashier could sell priced items for any amount | The amount may set an unpriced line's money only above what the other lines come to; anything less, or giving it away, needs `sale.price` (`priceChanges`) |
| The sale's key lived until a sale succeeded, so a sale changed after a try that did not answer was answered with the first sale and the change lost (web and app) | A key for each sale as it stands (`saleSignature`); the server refuses a key sent with other items or another way of paying (409 `key_used`) |
| Rows could be changed while a sale was on its way, and were then wiped | The sheet stays while a sale is sent (web); adding, stepping and pricing wait (app) |
| The item list was read once, so a listed price changed during the day was charged without being shown | The screen sends the total it showed (`expect_kobo`); a mismatch is refused (409 `prices_changed`), the list read again, and the rows follow the new prices |
| Items taken off sale, and sizes retired, were sold at the counter | Not offered, nor found by their code (server and both screens) |
| The web offered items with no price for a new barcode, putting a ₦0 row on the sale | Only what the counter sells is offered |
| A handheld scan while a question was open left its digits in the box with the cursor (the amount given, a price) | The web takes them back out and sounds the refusal |
| A price change went missing from the audit log when the first try's audit was not written | Written on a retry too |
| The app's cash amounts dropped kobo, so the exact amount of a total with kobo read as short | Kept |
| Adding a new item for a barcode reused one key for each barcode | A key for each try |
| The Orders tab's Record a sale still opened the old sheet | It opens the counter |
| Put away with Not now, a barcode still in the camera's view asked again every second and a half | Not asked again by the camera until the screen is left; a handheld scan still asks |
| A UPC-A code read by some phones as 13 digits with a 0 in front, or in another case, did not match | Matched (`codeForm`, `sameCode`) |
| The web's camera read more kinds of code than the app's | The same five |
| Pressing Enter on a customer's name made a second customer though the first was listed under it | Someone new is made only by its button |
| API keys made before `sale.price` lost the right to send a price or an amount | The migration gives them `sale.price` where they had `table.edit` |
| `GET /v1/stock/lookup` answered cost and supplier; on a phone the web's Sold page sat under the item tiles | Left out; the tiles give way |

Also added: a code typed into the web's search box and Enter adds its item (a barcode too worn to read); the Stock page's sale form says the price rule to those it applies to.

**Left as they are, for the founder to decide or for a later phase.**

- **A cashier can still change an item's listed price** (`PATCH /v1/stock/items/{id}` with `price_kobo` needs only `table.edit`, as chat's price commands do), sell at it, and change it back. The change is audited as an item change, not as a sale's. Closing it means deciding who may set prices everywhere, not only at the counter.
- **Field agents** (`agentPermissions`) and the **builder** role have `table.edit` and not `sale.price`: they can no longer send a price or an amount by the API.
- **A custom role** with `table.edit` does not get `sale.price` by itself; its owner adds it in the role editor.
- **In the app, a handheld scan while a sheet is open** types into the sheet's box; the app cannot take the keys back as the web does.
- **A scanner slower than 60 ms a key** is not taken for a scan. To be tried with real Bluetooth scanners (§15).
- **No typed code in the app** (the web has it); short numbers are C4.
- **The app's Stock page sale form** still shows the price and amount boxes to everyone; the server refuses with words.

## 19. As built: C2, a receipt (10 December 2026)

**The server** (`api/sale_receipt.go`).

- A sale's receipt is read from the sale itself: the shop's name, the reference and time, the lines, the total, how it was paid, what was given and the change, whether the money has come in (`paid`, `waiting` or `credit`), and the seller by name. A sale undone has none.
- `GET /v1/stock/sales/{id}/receipt` and `.../receipt/pdf` for those who may see sales. The PDF is one page 80 mm wide and as long as the sale needs, in the fonts the other receipts use (`engine/pdf`).
- The link is `/receipt/<code>`, where the code is the business and the sale signed with the server's chat key, as a payment's receipt link is. `GET /v1/sale-receipts/{token}` and `.../pdf` answer it to anyone: the receipt and nothing else. It stops when the sale is undone and 90 days after it. The code is kept out of request logs.
- `POST /v1/stock/sales/{id}/receipt/send` with a phone and `sms` or `whatsapp`. A text message is queued once for a sale and a number, from the business, through the same queue invoices use; the month's allowance and the per-number limits apply and are said in words. `whatsapp` sends nothing: it answers a `wa.me` link with the message written.

**The web.** **Send a receipt** on the Sold page opens a sheet: the buyer's number, **Send on WhatsApp**, **Send as a text message**, **Copy its link**, **Open it as a PDF**. The Sold page also shows the sale's time. The receipt's own page (`pages/SaleReceipt.tsx`, at `/receipt/…`) is a signed-out page with no menu.

**The app.** **Send a receipt** under the Sold page's lines opens a sheet with the number, **Send on WhatsApp** and **Text message**, and **Copy its link**.

**Tests.** `api/sale_receipt_test.go` (`TestSaleReceipt`: the receipt, another business refused, the link alone, a changed link, the PDF's width, one text a sale and a number, WhatsApp queueing nothing, the number masked in the audit); `web/src/lib/receipt.test.ts`; `web/e2e/sell.spec.ts` (sending from the Sold page, and a buyer opening the page signed out, with axe in both themes); `mobile/test/counter_test.dart`.

**Where the build differs from §7 and §11.**

| The plan | As built |
| --- | --- |
| "Sends the receipt to their WhatsApp (else SMS)" from the business | WhatsApp is opened on the seller's own device with the message written, and the seller presses send. A message from the business's WhatsApp number to someone who never wrote to it needs a template approved by Meta (§15), which nobody has asked for yet. The text message is sent by the business as planned |
| A table `sale_receipts` (the sale, a link's hash, where it was sent) | None. The link is signed, not stored, as a payment's receipt link is; where it was sent is in the message queued (sealed) and in the audit log (masked) |
| "A page of the shop's … proves it is the shop's, as a school's receipt page does" | A page of the Taskiem web app at a signed link, saying the shop recorded it on Taskiem. It is not on the shop's own storefront address and does not carry its theme |
| The PDF for the buyer | On the receipt's page and on the web's sheet; the app's sheet copies the link and has no PDF button of its own |
| The Sold page "shows the receipt" | It shows the sale's lines, total, payment, change, reference and time. The shop's name and the seller's are on the receipt itself, not repeated on the Sold page |

**Not tried.** A text message actually delivered to a phone (the test checks it is queued), and WhatsApp opening from the link on a real phone.

## 20. Folded into main's Sale card (11 December 2026)

While this branch waited, main shipped the chat's selling cards (decided with the founder on 10 December): a sale made from the Taskiem chat's Sell sheet stays in the chat as a Sale card, and "Send receipt" there shares a signed link to the sale's receipt page and PDF (`api/stock_sale_card.go`). That receipt and §19's were the same thing built twice, at the same addresses. Merging main in, they were made one:

| | Now |
| --- | --- |
| The receipt's link, page and PDF | Main's (`GET /v1/sale-receipts/{token}` and `/pdf`, a page drawn by the server, an A5 PDF). §19's own page in the web app, its till-roll PDF, `GET /v1/stock/sales/{id}/receipt` and `.../receipt/pdf` are gone. The receipt's link is the sale's `receipt_url` (`GET /v1/stock/sales/{id}`) |
| What the buyer gave, and the change | Added to main's receipt page and PDF, shown when a cash sale said it |
| Sending to a buyer's number (§19) | Kept: `POST /v1/stock/sales/{id}/receipt/send`, the counter's **Send a receipt** sheet on the web and in the app. It sends main's link |
| The Taskiem chat's Sell tool in the app | Main's: the sell sheet, so the sale stays in the chat as its card. §17 had pointed it at the counter. The counter opens from Record a sale on the Orders tab, from a business chat's Sell tool and from the menus' Record a sale; on the web, from **Sell** in the menu |
| A sale from the chat's sheet | Marked `via` chat |
| The migration | `01580_counter.sql`, above main's (to 01481) and the e-commerce branch's (01490 to 01570) |

Left out by this: the PDF in a till roll's shape (§7) and "who sold it" on the receipt. Both can be added to main's receipt when printing (C5) is built.

## 21. As built: C3, without a connection (11 December 2026)

Decided with the founder on 11 December: a sale made offline **stands at the price the screen showed**; where that is no longer the listed price it is kept as a price change (the audit log, the line's `listed_kobo`) and the owner's morning summary says so.

**The server** (`api/stock_sales.go`, `engine/stock/sales.go`, migration `01580_counter.sql`: `stock_sales.offline`).

- `POST /v1/stock/sales` takes `offline: true` with `sold_at`, the time on the phone. Such a sale is the counter's, by cash, transfer or terminal; every line gives its price; no `amount_kobo`, `entry_id` or customer. `sold_at` may be at most 14 days old and 5 minutes ahead of the server's clock.
- It is not refused for a price that changed (`expect_kobo` is not checked) and needs no `sale.price` for a line that differs from the list: the cashier did not change the price, the list moved. A line at another price than the list's keeps the listed price beside it, and the audit entry says `offline`.
- The key is the sale's own, so one sent twice is one sale. An item removed or taken off sale since is refused as for any sale.
- The owner's daily summary adds a line when there were any: "Sold offline at a price that has changed since: 2, ₦1,400 in all. See them on the Stock page." (`money.daily.offline_prices`, in the five languages, the four others not yet reviewed). The day's figures carry `offline_priced` and `offline_priced_kobo`.

**The app** (`chat/sale_queue.dart`, `chat/counter.dart`, `app/store.dart`).

- The counter's list (`GET /v1/counter`) is kept from its last read, so the screen opens, searches and scans with no connection.
- A sale that gets no answer from the network is kept in the phone's own encrypted store (`sale_out`) under the key it was made with, with its lines, their prices, how it was paid, what was given and the time. The Sold page shows as always, with **Sent: Waiting to send: no connection**, and no Send a receipt until the server has it.
- A row at the top of the counter says **Waiting to send (3)**. It opens the list, oldest first, with **Send now**. Sending is in order, one at a time: when the network is back, when the counter opens, and on a retry after 5, 15 and 30 seconds, then every minute.
- A sale the server refuses stops the sending. The list says why in the server's words, with **Try again** and **Remove** (asked first). The sales behind it wait; none is lost.
- **On credit** says it needs a connection. The phone keeps at most 200 sales; past that it says to find a connection.
- Signing out asks first: "3 sales have not been sent. Sign out anyway?" Sales kept for another business on the phone are counted too.

**The web.** With no answer from the network the counter says the sale is not recorded yet and keeps it on the screen; recording it again uses the same key. It does not queue. The Stock page's line for a sale says "sold offline", or "sold offline, at a price that has changed since".

**Tests.** `api/counter_test.go` (`TestCounter`: an offline sale at an old price by a cashier stands, is marked, keeps the listed price, is one sale sent twice; credit, a missing price, a time too old or ahead are refused; `TestOfflineSalesInTheMorning`); `mobile/test/counter_test.dart` (two sales kept with no connection and sent in order as they stood; a refused one stops the rest, is removed, the next goes; the body sent; the sign-out words); pictures `sell-offline`; `web/src/lib/stock.test.ts`.

**Where the build differs from §8.**

| The plan | As built |
| --- | --- |
| "The day's totals and the cash-up say when sales are still waiting on a phone" | Not built. The server cannot know what a phone has not sent; the phone itself says it, on the counter and at sign-out. The cash-up is C5 |
| "The owner's morning list says" a sale went below the count | A sale that went short is marked as any sale is (`short`), on the Stock page. The morning summary's new line is about prices only |
| Send to terminal needs a connection | Send to terminal is C6; nothing to refuse yet |

**Not tried.** A real phone in flight mode, the app closed and opened again with sales waiting, and a phone whose clock is wrong by more than five minutes (its sales would be refused and shown with the reason).

## 22. C0 to C3 reviewed for bugs and gaps (11 December 2026)

Two independent readings (the server, the phone app) and one of the web, after C3.

**Fixed.**

| What was wrong | Now |
| --- | --- |
| A sale sent again (its answer lost) was refused when a price had changed, the item was gone, or it had aged past 14 days, though it was already recorded; the cashier would take payment again | The key is looked up first: a sale sent before is answered as it was recorded, before today's items, prices or clock are asked (`Stock.SaleByKey`) |
| The owner's summary counted an offline sale on the day it was made, so one sent a day or more late was never told | Counted on the day the phone sent it (`created_at`) |
| The app lost a sale when the cashier left the counter while it was sending and the send then failed | Kept on the phone first, whether or not the screen is still there |
| A session ended elsewhere: the queue's own send signed the phone out, which wipes its store and the sales waiting | The queue's sends do not end the session (`endsSession: false`, as voice) |
| Waiting sales were sent only once the counter was opened again | The queue starts with the app's home |
| A sale the server kept failing on (a fault of its own) held every sale behind it, with no way out | After five such answers it is shown as held, to try again or remove |
| Two barcodes in the camera's view added an item on every frame | Each code is remembered by itself |
| An unknown barcode was asked about again while its item was being saved, and on every pass after a failed save | Not asked while saving; put away after a failed save |
| The queue read whichever store the session had at the moment | It keeps to the store it began with |
| The phone's store failing to keep a sale left the screen on "Recording…" | Said in a notice; the sale stays on the screen |
| The web showed the general offline words, not that the sale is not recorded | Fixed, with a browser test that drops the connection and records again under the same key |

**Left, for the founder.**

- **Offline is a way round the price rule.** The server cannot tell a sale truly made offline from one sent with `offline: true`. Anyone who may sell can send any price that way, dated up to 14 days back. It is audited and in the owner's summary (now on the day it arrives), but not refused. Closing it needs the server to know what prices the phone could have shown: a history of each item's price, checked against `sold_at`.
- **A sale dated in the past** puts its cash in that past day's totals after the summary went out, and lowers stock now. A count taken between the sale and its sending books the gap as loss, then the sale lowers stock again.
- **A session that ends by any other request's 401, or at app start,** still signs the phone out and wipes the sales waiting. Only the manual sign-out asks. Keeping them past a forced sign-out means deciding who may see them after.
- **An offline sale of an item since removed** can never be recorded; the phone offers only Remove. So can one from a phone whose clock is more than five minutes ahead, until the clock is right.
- **Nothing outside the counter says sales are waiting**, and a phone that never opened the counter online for a business cannot sell offline. The kept list can be up to 30 days old with no age shown. The 200 limit is checked after payment is taken, not before.
- **The price rule is on this route only.** Chat's and voice's "sold … 45,000" still take any amount; a terminal's sale given its items skips it by design. Roles made by the business, and the builder role, have `table.edit` but not `sale.price`, so they lose the Stock page's custom amount.
- **Cost prices** are kept off the counter's own routes, but `GET /v1/stock` and a sale's lines still carry them to anyone with `table.read`, as before this work.
- **Receipt text messages** are once for a sale and a number, but any seller can send to any number for any sale, within the month's allowance and the per-number limits.
- **Credit to "someone new" with a phone already in the book** goes on the customer who has that phone, under their name; with no phone, each new sale makes a new customer of that name.
- **A scan while a sale is recording** is dropped with no sound; a handheld scan with a sheet open types into the sheet (§18).
- **The summary's "See them on the Stock page"**: the Stock page lists a day by when sales were made, so one sent late is under its own day there.

