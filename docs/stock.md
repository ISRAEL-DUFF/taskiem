# Stock: a shop's stock, kept by chat

A shop keeps its stock in Taskiem from WhatsApp or the web. Its catalogue table, in its own Xenibase project, holds the count. Every change to a count is a **movement** Taskiem records first, so a count can always be explained, even one changed in the table by hand. The plan is [stock by chat](spec/stock.md) ([decision 0057](decisions/0057-stock-by-chat.md)); this guide says what is built.

## Keeping stock

Stock is a feature of the catalogue, not an area to turn on. A business keeps stock once its catalogue maps a whole-number **stock** column:

- **Keep my stock**, on **Storefront > Stock** (and offered on Get started), or the first `add 50 cartons of Indomie at 8,500` in chat, sets it up. A business with no storefront gets a draft one under its name: it holds the catalogue, and is never shown until the owner publishes it. A business with no catalogue gets a **products** table with the columns below.
- A catalogue the business already has keeps its own columns: Keep my stock maps the stock columns it has (by name and type) and adds those it lacks (`stock` always; the others while the plan's column limit allows).
- The catalogue's limit holds with or without a page: at most 500 items, or the plan's `storefront_items` when lower.

| Column | Mapped as | What it holds |
| --- | --- | --- |
| `stock` | `stock` | How many are left, in whole units |
| `unit` | `unit` | The unit: bag, carton, piece (none: pieces) |
| `cost_price` | `cost_price` | What one cost, in naira (or kobo, as the price is) |
| `reorder_level` | `reorder_level` | At or below this, the item is low |
| `target_level` | `target_level` | What a low item is ordered back up to |
| `supplier` | `supplier` | Who the business buys it from |
None of these but `stock` is on the public page; a sold-out item shows as before. An item added for stock with no selling price is not shown on the page until it has one (`available` false).

## Movements

A movement is one change to one item's stock: the change, the count before and after, why (`reason`), who, when, and what it came from.

| Reason | Made by |
| --- | --- |
| `order` | A storefront order accepted (`decide`), one per catalogue row, naming the order's reference. When the order is then declined, cancelled, left refund due or not paid for in time, a second `order` movement puts back what the first took ("Put back: the order did not go ahead"), once however often the step is retried; an order its rider delivered keeps what it took |
| `sale` | A sale recorded: `sold 3 bags of rice 45,000 cash`, **Record a sale**, `record_sale`, one per item, naming the sale's reference |
| `received` | Goods received: an item added with its quantity, `add 20 cartons of Indomie`, **Record stock** |
| `adjustment` | A correction with a reason: `adjust rice -2 spoilt` |
| `count` | A count: `stock rice 12`, **Record stock > I counted** |
| `outside` | A count changed in the table outside Taskiem, found when the catalogue is read |

How a movement reaches the table:

1. It is recorded in Taskiem's database in the transaction of what caused it, under an idempotency key: the same order, the same chat confirmation or the same `Idempotency-Key` is the same movement.
2. Taskiem reads the item's count and records, on the movement, the count it read and the count it will set. A decrease never takes a count below zero (nor further below it, when the table already held less); what it asked for beyond is kept as `short`.
3. The change is sent to the table only while the table still holds the count read, under a key of the movement and that count, so a retried send lands once. When the count moved first, it is read again (up to five times; then the sweep tries later).
4. Done, its `change` is what landed, and the public page's copy of the count is updated at once.

A movement that cannot reach the table (the project is down) stays pending and is sent again every minute, then less often, up to every hour; the Stock page no longer says so: since [what a business buys](spec/what-a-business-buys.md) S1a a movement is made in Taskiem's database only, never pending. A movement for an item that is gone is void and moves nothing.

**An item's count is the sum of its movements.** The table is the owner's: anyone with `table.edit` may change a count on the table's page or in Xenibase. When the catalogue is read (every 15 minutes for a catalogue keeping stock, published or not, and before each change Taskiem sends), a count that differs from the sum of the item's movements, while no change of Taskiem's is on its way, is recorded as an `outside` movement ("Changed in the table"; the first count Taskiem sees is "First count seen in the table"). Times are compared on the database's clock, never the application's.

Movements are a record: what was asked and why never change after they are made, and done or void ones never change at all. They are copied, within a minute of landing, to a [kept table](data-tables.md#kept-tables) `stock_movements` in the business's project, for reading, exporting and workflows.

## Sales

A sale is items, how many, the amount and how it was paid: `cash`, `transfer` or `pos` (the terminal). Recording one writes, in one transaction of Taskiem's database:

- the sale (`stock_sales`, with a reference like `S-7QX4KD`), `recorded` when paid in cash, else `waiting` for its money;
- a `sale` movement per item, sent to the table as any movement is; a sale of more than the count is recorded, never refused, and the item is named in the sale's `short`;
- for cash, a `cash` entry in the [money log](money-log.md), naming the sale.

With no amount, the amount is the items' catalogue prices; an item with no price needs the amount.

A sale says where it was made (`via`: `counter`, `chat`, `voice`, `web` or `workflow`), and the day's figures add up by it (`by_via`). A cash sale may say what the buyer gave (`tendered_kobo`); the change is that less the amount.

**A price other than the listed one.** From the web, the app and the API, a line sold at another price than its item's, or a sale for an amount that is not its lines' total, needs the permission `sale.price` (the owner, an admin and a shift manager hold it; a cashier does not). Without it the sale is refused with 403 and nothing is recorded. Each change is in the audit log with the listed and the sold price (`price_changes` on `stock.sale`), and the line keeps the listed price (`listed_kobo`). An item with no listed price is sold at the price given; an amount may set that item's money, but never lowers what the priced lines come to. An API key made before this rule keeps `sale.price` if it had `table.edit` (still cut to what its owner may do). A terminal's sale given its items is for the money that came. Sales recorded in chat are as before.

## The counter

**Sell** (in the menu on the web, the Sell tool and Record a sale in the app) is one screen a cashier stays on, one buyer after another ([the plan](spec/counter.md), phases C0 and C1; [decision 0076](decisions/0076-the-counter.md)).

- **Adding items.** A search by name, the most sold of the last 14 days to tap, or a scan. Each scan adds one; the same code again adds one more to its row. A row's count is stepped up and down, and stepping to nothing removes it. An item running out is said on its row before the sale ("2 left", "Only 2 in stock"); the sale is never refused for it.
- **Scanning.** In the app, **Scan** opens the camera above the sale and keeps it open; one pass of the camera is one item, and the same code counts again after a second and a half. On the web, **Scan** uses the browser's own barcode reader where it has one (Chrome and Edge); elsewhere the screen says so. A USB or Bluetooth scanner works on both with nothing to set up: it types the code and presses Enter, and the counter takes fast typing ended by Enter as a scan wherever the cursor is, never as search text.
- **A barcode the shop does not know.** The counter asks which item it is. Picking one saves the code on it (`PATCH /v1/stock/items/{id}`) and sells it; the next scan asks nothing. **Add it as a new item** takes a name and a price, for those with `sale.price`; a cashier is told to ask a manager. Put away, nothing is saved. A scan never picks the nearest name.
- **Take payment.** Cash (what the buyer gave is optional; the change is shown and kept), Transfer (the shop's account is shown to read out, when the business has its own account number for money in), Terminal, or On credit (a customer found by name, with what they owe, or someone new by name and phone).
- **A price changed meanwhile.** The counter sends the total it showed. When an item's listed price was changed since the screen read the list, the sale is refused, the list is read again, the rows follow the new prices, and the cashier sees the new total before taking payment again. An item taken off sale is not offered and is not found by its barcode.
- **Tried again.** A sale sent again after no answer is recorded once. A sale changed after such a try (another item, another way of paying) is a new sale.
- **Sold.** The amount, how it was paid, the change, the lines and the reference; then **Next sale**. Any scan or tap on an item starts the next sale too.

- **A receipt.** No receipt is forced on a sale. For a buyer who asks, **Send a receipt** on the Sold page takes their phone number once and either opens WhatsApp on the seller's device with the message written to that number, or sends a text message from the business (it counts against the month's text messages). Its link can be copied instead, and on the web opened as a PDF. The number is kept only in the message sent to it, sealed as every message to a customer is, and is masked in the audit log. The receipt is the same one the chat's Sale card shares: a page that shows the receipt and nothing else of the business's to anyone with its signed link, until the sale is undone or 90 days have passed; for a cash sale where the seller said what was given, it shows that and the change.

- **With no connection** (the phone app). The counter opens from its last read of the items. A sale by cash, transfer or terminal is kept on the phone and shown as **Waiting to send**; it is sent, in order, when the network is back, once. It stands at the price the screen showed: where the listed price changed meanwhile the sale keeps both, and the owner's daily summary says how many such sales the phones sent that day. One the server refuses (an item removed since) stops the sending and says why; it can be tried again or removed. Credit needs a connection. Signing out asks first when sales are waiting. The web's counter does not queue: it says the sale is not recorded yet and keeps it on the screen.

**Who may do what.** Selling at the listed price needs `table.edit`. Changing a row's price needs `sale.price`. Selling on credit needs `invoice.manage`, or `table.edit` where the owner turned on **Cashiers may sell on credit** (the counter's **Settings** on the web; `cashier_credit` in the stock settings; off by default).

**On credit.** In chat, `sold 3 bags of rice 45,000 credit to Ada` (also `on credit to Ada`, `to Ada on credit`) is a sale no money pays yet: the stock moves as for any sale, and what Ada owes is a [notebook debt](invoices.md#the-debtor-book) with the sale's lines (one line when one price was given for all of it), recorded in the same transaction; the sale is `paid_how` and `status` `credit` and names it (`invoice_id`). Ada is found in the debtor book as `Ada owes` finds her; a name not in it is a new customer, and several matches ask for the full name. The read-back says what she will owe in all. It needs `invoice.manage` besides changing stock. Her payments count towards the debt as towards any of hers, never towards the sale; the evening total lists it as **On credit**.

**Matching.** A sale by transfer or on the terminal waits for its money. Every minute, a waiting sale is matched to money in of that amount (a transfer or payment for `transfer`, a terminal's `pos_sale` for `pos`) within 12 hours of it, the sale's reference in the money's reference first, then the nearest in time. Each money entry counts for one sale only, and once matched it is no longer an unmatched leak. Money a sale takes (its cash takings too) counts like an invoice's or an order's: it is not offered for an invoice or order, cannot be matched to one, and what the matcher had offered it for is closed. A sale naming an item on two lines moves its stock by both.

**Terminal sales with no items.** A terminal's sale is money, not items. Those of a day that no sale names are listed on the Stock page and in the evening total, so the owner can say what was sold (**Say what was sold**, or `sold … pos`): the sale takes that money, for its amount, and the items come off the stock. Nothing is guessed.

**The evening total.** After closing (the storefront's hours for the day, else 21:00 Lagos), the people who get the [money summary](money-reports.md#who-gets-them) are sent today's sales once: the total, by cash, transfer and terminal, what sold most, the sales still waiting for their money, the terminal's sales with no items, and what is low now. A day with no sales sends nothing. Outside WhatsApp's 24-hour window it goes as the alert template. The next morning's money summary carries a line for the sales recorded too.

## Suppliers and purchase orders

A **supplier** is a person or business outside yours ([decision 0039](decisions/0039-reaching-people-outside.md)), kept by name and mobile number (the number sealed, as a rider's is). Added, they get the business's tap-in link by SMS; one tap opens WhatsApp, and from then on their orders reach them there. The items they supply are the catalogue's items whose `supplier` column names them: adding a supplier with items sets it, and renaming one carries the new name to their items.

A **purchase order** is a supplier, lines (an item, how many, the price of one: the item's last cost price when drafted) and a total. It is:

1. **Drafted**, by hand or from the low list: **Order what is low** (`order from Dangote` in chat, `draft_purchase` in a workflow) drafts one order per supplier for the low items naming them and on no open order, each for how many to order (up to its order-up-to level, else twice its reorder level). A low item whose supplier Taskiem does not know is named, not guessed.
2. **Approved and sent** in one step. Above the business's limit (**Suppliers > Approving orders**), the person who drafted it may not send it, nor may a workflow: another owner or admin does. Sent, it goes to the supplier on the chat app they tapped in on, with **Confirm** and **Change**; outside WhatsApp's 24-hour window as the update template, which says to reply CONFIRM or CHANGE. A supplier not yet tapped in gets it by SMS with the link.
3. **Confirmed** by the supplier's tap or word (CONFIRM), which works from their own number only, or marked confirmed by the owner when they answered by phone. **Change** asks them to send `change P-7QX4KD` and what they can supply instead; it is kept on the order and the owners are told. Their words find their order across businesses through a definer function that answers only orders they may still answer.
4. **Received**, in part or in full (**Goods came in**, `received 10 bags of rice` in chat, `receive` with `purchase` in a workflow): a `received` movement per item naming the order, the item's cost price set to the order's, and the value received owed to the supplier until paid. Once every line has come, the order is received.
5. **Paid**, in cash or by transfer (**Record a payment**, `paid Dangote 425,000 transfer`): an `expense` in the [money log](money-log.md) with the supplier as its vendor and the order in its description. What is received and not yet paid is owed to the supplier, shown on **Suppliers** and in chat (`suppliers`).

An order takes no more than it ordered. Goods received beyond what is still to come on a line are refused, with how many are still to come: record that many on the order, and the rest as goods received on their own (`add 2 bags of rice`). A payment beyond what is left of the order's total is refused, with what is left. Neither is recorded in part. (A linked supplier's delivery is counted by **All came** and **Not all came**, as below.)

An order can be cancelled until anything is received on it. A supplier that is also a business on Taskiem, linked to yours, can be marked as that business (**On Taskiem** on the Suppliers page): its orders then arrive as orders in its business rather than messages, and its answers come back to the order. Before it accepts an order, a cancel cancels it on both sides; once it has, a cancel is a request it accepts or declines, which is narrower than the rule above. Say where they deliver (**Where linked suppliers deliver** on the Suppliers page) and their rider brings your orders there. When it delivers, **All came** or **Not all came** records what came; with neither, its count is taken a day later. Those are the only way such an order is received: **Goods came in** on the Stock page opens the order's page for it once it is delivered, and `received …` in chat answers with **All came**; neither records a receipt by hand. **Not all came** after the day still counts: your count is kept as a dispute on the order, and when the supplier agrees it, what did not come is taken off its invoice (your bill) and off your stock. It may also draft an order for you (an order taken by phone): it waits on its page for your **Confirm**, where you say which of your items each line is ([business links](spec/business-links.md) §16.3). A linked supplier may share a **price list** with you (**Prices** on its row; `prices from Dangote` in chat): its items at your prices, with a minimum and whether each is available. Order from it (**Draft the order**, or `order 20 bags of rice from Dangote`), saying the first time which of your items each of theirs is; that is remembered, and those items reach them as their own. Your own price lists, for the businesses you supply, are under **Storefront > Price lists** ([business links](spec/business-links.md) §16.5). The morning [money summary](money-reports.md#the-daily-summary-in-chat) lists what is low, with how many to order.

**Credit with a linked supplier.** A linked supplier may give your business **days to pay** and a **credit limit** (its trade settings for the link). You see both, and what is left to use, on the link's **Statement** (**Statement** on the supplier's row), and the days set the due date of every bill they send you. An order that would take what you owe them, across open bills and accepted orders not yet invoiced, past the limit still reaches them, but waits flagged rather than being accepted by itself: your purchase order says why, and the people who pay your bills are told, with the bills to pay. Paying brings it within the limit on the next hourly check, or the supplier accepts it anyway. A workflow's `link@1 low_orders` lists what the low items would order from each linked supplier at their prices, and `place_order` sends such an order; `reorder-from-linked-suppliers` (below) does both every morning ([business links](spec/business-links.md) §16.6, §16.7).

## Counts, shrinkage and leaks

A **count** is how many of each item are on the shelf: `count rice 12, indomie 40` (a reason after a colon: `count rice 12: rats`), `count` to be asked item by item (a number, *skip*, or *done*), or **Count the shelf** on the Stock page (a sheet to fill, or a CSV of names and counts it reads into the sheet). Shown first and written on **yes**: each item whose count differs gets a `count` movement naming the count (`C-7QX4KD`), with the reason as its note and the item's cost price. A count of every item holding a count is a full count, closing a counting period. `stock rice 12` is still a count of one item. In the phone app, **Count the shelf** also has **Scan to count**: each scan of an item's barcode adds one to its count, and a code no item has yet is said which item and kept on it ([device fields D2](spec/device-fields.md#16-as-built-d2)).

**Barcodes.** The barcode on a pack is kept on the **stock item** (`stock_items.code`, migration 00590), not in the catalogue: a material has one as a product does, and the products one stock item counts (a bottle and a pack of 6) share it, the scans going to the one sold singly. `PATCH /v1/stock/items/{id}` with `code` sets it (by the product's id, the material's, or the stock item's): trimmed, at most 64 characters, no control characters; empty clears it; audited as an item's other changes (`stock.item_change`, columns `code`). One current stock item of a business has a code, in any case: another's is refused with 409 `code_taken`, naming the item that has it. A retired stock item keeps its code, which a current one may take; brought back, it gives it up if so. Not for a product not counted, nor for one sold in sizes and colours (each size's stock item has its own). `GET /v1/stock` items and `GET /v1/stock/stock-items` rows carry `code`; the public page never does.

**A count stands.** The shelf already shows every sale, receipt and adjustment made before the count, so a change of an item's that had not reached the table when its shelf was counted lands first, as what it was, and the count then sets the number: the table ends on the number counted, and the count books only the difference those changes do not explain (a sale still on its way is sold, not lost). While such a change cannot reach the table, the count waits behind it.

Every movement keeps the item's cost price when Taskiem knows it (sales, goods received, counts, changes from the web), so **shrinkage** is valued at cost: for a period, what came in, what was sold (sales and orders) and what was lost (counts and adjustments that took stock off), each item's, the largest loss first (`GET /v1/stock/shrinkage`, the Stock page's **Counts and losses**). The morning money summary says what was lost the day before, and the monthly email the month's.

Three things are **leaks**, valued at cost and closed with a reason as other [leaks](leaks.md) are: a sale of more than the stock, a count below zero in the table, and a count missing more than the business's limit (₦5,000 unless set on the Stock page; an item with no cost price always, in units). Two are **owner alerts**, not leaks: an item low for a week with nothing ordered, and an order confirmed and not received after its expected days (three by default). The stock watch looks every hour.

## Templates

Four templates start from the Stock record (Templates, or the Start page), and a fifth needs a linked supplier's price list:

| Template | What it does |
| --- | --- |
| `low-stock-alert` | Every morning, the items at or below their reorder level, each with how many are left and how many to order |
| `reorder-from-supplier` | Every morning, an order to each supplier for their low items (on no open order), sent after one approval; above the business's limit an order is left for a second person |
| `reorder-from-linked-suppliers` | Every morning, one order per linked supplier for the low items on its price list (on no open order), at its prices and minimums, shown to the approver as one list and sent on approval; above the business's limit an order is left for a second person; low items no linked supplier lists are named ([business links](spec/business-links.md) §16.7) |
| `sales-day-total` | Every evening, the day's sales recorded by chat or the Stock page, by cash, transfer and terminal, with what sold most |
| `stock-count-reminder` | Once a week, a reminder to count the shelf |

The sheet-based `stock-reorder-alert` and `daily-sales-summary` stay for businesses that keep stock or sales in a Google Sheet; a business keeping stock in a table is offered `low-stock-alert` instead of the first, and one recording sales `sales-day-total` instead of the second.

## In chat

On WhatsApp and Telegram (each change shown first, written on **yes**):

| Send | What happens |
| --- | --- |
| `add 50 cartons of Indomie at 8,500` | Tops up the item there with 50 received and the cost price (`add 20 bags rice`, `add 6 Indomie Chicken`, `stock in 20 bags rice`; the price after `at`, `@` or `for` is the cost of one). Something new asks **Do you sell it?** first: **Yes** adds it to the products too, **No** only keeps count of it (fabric, thread, bags: something used, not sold) |
| `stock indomie`, `how many bags of rice do I have?` | The count, in its unit, whether it is low, and the last movement |
| `stock` | The items at or below their reorder level, with how many to order |
| `adjust rice -2 spoilt` | An adjustment with its reason (`+3 found` adds) |
| `stock rice 12` | A count |
| `add supplier Dangote Depot 0803 123 4567 for rice, indomie` | A supplier, with the items they supply |
| `suppliers` | Each supplier, their open orders and what is owed to them |
| `order from Dangote` | Their low items as an order, sent on **yes** (or left for a second person above the limit: `send P-7QX4KD`) |
| `order 1 sewing machine from Singer Ltd` | From a linked supplier's price list (and `@`/`#` mentions). Each line Taskiem does not remember for that supplier is asked first, one at a time: **Just record it**, **Add to stock** (which stock item, or a new one) or **Keep track of it** (more than 50 asks first; more than 200 is just recorded), then its label (three, **Another**, **No label**). Typed works too: `keep track of it, machines`; a reply in words of its own (`add 10 bags of rice`) is read by the model, given the question, as its answer. Into a stock item counted in another unit (rice bought in bags, counted in grams) it asks once how many of it one is (`How many g is one bag?`). The answer is remembered; then **yes** sends it |
| `received 10 bags of rice` | Goods received on the open order from the item's supplier; with none, goods received as `add` |
| `we bought 10 bags of rice at 1,500` | Counted in as `add` is (`bought 5 cartons of Indomie`, `I bought …`; who from, `from Dangote`, is left out): a quantity in a unit bought is stock, not an expense. Bought with an amount and no unit (`bought snacks for 8,000`) is an expense ([WhatsApp](whatsapp.md)); `buy 10 bags of rice` is neither, as it has not come yet |
| `paid Dangote 425,000 transfer` | A payment on the supplier's oldest order with something owed |
| `confirmed P-7QX4KD` | The supplier said yes by phone |
| `count rice 12, indomie 40: rats` | A count, with its reason; `count` alone asks item by item |
| `sold 3 bags of rice 45,000 cash` | A sale (`transfer`, `pos`; several items: `sold 2 cartons indomie, 1 bag rice 60,000 transfer`; no amount takes the prices; `credit to Ada` records it as her debt) |

Items are found as `price` finds them: the exact name, else the one the words start, else one containing them, a unit's plural or singular alike; several give a numbered list. Seeing stock needs `table.read`; changing it, `table.edit`; starting to keep stock where nothing does, `storefront.manage` too. Recording a sale needs `table.edit`. The stock words are English; the sale words come in Pidgin, Yoruba, Hausa and Igbo too (`i don sell 3 bags rice 45,000 cash`), after the person's language is set (drafts, under review), and so do the words for goods received (`i don receive 10 bags rice`), a count (`i don count rice 12`), an item's stock or what is low (`check stock`, `mélòó ni rice`), and stock taken off with why (`comot rice 2 spoil`). Suppliers and their orders need `storefront.manage`; goods received, `table.edit`. A voice note is read the same way, where voice notes are on.

## On the web

**Storefront > Stock** lists **what you count**: stock items, not products ([what a business buys](spec/what-a-business-buys.md) §4.5). The low ones come first. Each row has its count and unit, its levels, cost and supplier, and what it is **Sold as**: its product or products, with how many of it one sale uses when more than one ("Malt, pack of 6 (uses 6 bottles)"), or **Not sold** for a material. A product's sizes and colours have a stock item each, grouped under the product. A filter offers **All**, **Sold** and **Not sold**; the line above the list says how many there are, what they are worth at cost and how many are low, of those shown. Each row has **Record stock** (goods came in; some were spoilt, lost or found, with why; I counted) and **History**, both on the stock item itself. **Change** sets its unit, cost, levels and supplier. It sets the name only for a material, or for a stock item sold as one product, one for one; that product's selling price too. **Add something to count** asks **Do you sell it?**: Yes adds its product too, counted by it, with a selling price when given; No adds a material only, nothing in the catalogue. Then every change, by item and reason. Above them, **Today's sales** in a pine card (the total, by how paid, how many wait for their money) with **Record a sale** (items, how many, the price of one, how it was paid, the amount taken); the terminal's sales with no items, each with **Say what was sold**; and each sale of the day. A product's form in the chat's Products tool shows **Counted by**: its stock item, how many one sale uses and the count, with **Change** to choose another stock item and its uses, or none. A product sold in sizes and colours has none of its own, and says so. The chat's Stock tool lists materials as Not sold and offers **Add something to count**. **Orders to suppliers** lists the recent orders with **Approve and send**, **Mark confirmed**, **Goods came in**, **Record a payment** and **Cancel** as each fits, and **Order what is low**. **Counts and losses** shows this month's shrinkage, the latest counts, **Count the shelf** and the count's leak limit. **Storefront > Suppliers** lists the suppliers with where their orders reach them and what is owed, **Add a supplier** (with the items they supply), **Change**, **Send the link again**, **Retire**, and the approval limit.

**Things we have** ([what a business buys](spec/what-a-business-buys.md) §5.3) is what the business keeps track of rather than counts, one row each. It is under Money, and the Stock page leads to it too (a card on the web, **Kept, not counted** in the app). Someone who may see stock but not invoices (`table.read` without `invoice.read`) has **Things we have** in the menu, and Money shows them only that. The list can be searched by name, label, supplier, serial or note; a row's supplier is changed on its page (`PATCH /v1/things/{id}` with `supplier_id`, or `clear_supplier`; audited). **Add something we have** pre-selects the label Taskiem suggests from its name. On an order, the question asks how many of a stock item one line is when the stock item is counted in another unit, and each line's label is the one kept (a label merged since shows as the one it was merged into).

## API

| Route | What it does |
| --- | --- |
| `GET /v1/stock` | Whether the business keeps stock, and its products and materials with their counts, low ones flagged with how many to order, and when each was last counted or corrected by hand and by whom (`counted_at`, `counted_by`) |
| `GET /v1/stock/stock-items?show=all\|sold\|not_sold` | The Stock page's rows: stock items, each with what it is `sold_as` (none: a material), grouped by `group_of`; `value_kobo` and `low` of those listed |
| `PUT`/`DELETE /v1/stock/products/{id}/counted-by` | What a product is counted by (`stock_item_id`, `uses`), or none |
| `POST /v1/stock/setup` | Keep my stock (`storefront.manage` and `table.edit`) |
| `POST /v1/stock/items` | Something to count and how many there are, with an `Idempotency-Key`: a product counted by a new stock item, or with `material: true` a material; 409 `item_exists` with its id |
| `PATCH /v1/stock/items/{id}` | An item's name, prices, unit, levels or supplier; its stock changes by movements only |
| `GET /v1/stock/movements` | Movements, the latest to land first, by `item`, `reason`, `since`, `until` |
| `POST /v1/stock/movements` | Goods received, an adjustment or a count, with an `Idempotency-Key`; 202 while it has not reached the table |
| `POST /v1/stock/sales` | A sale, with an `Idempotency-Key`: `lines` (`item_id`, `quantity`, `price_kobo`), `amount_kobo`, `paid_how` (`cash`, `transfer`, `pos`, `credit`), `note`, `via` (`counter` or `web`), `tendered_kobo` for cash, `customer` (`key`, or `name` and `phone`) for credit; `entry_id` gives a terminal's sale its items (409 when that money counts for something already); a changed price needs `sale.price`; `expect_kobo` is the total the seller's screen showed, and a sale that comes to another amount is refused (409 `prices_changed`); the same key sent with other items or another way of paying is refused (409 `key_used`); `offline: true` with `sold_at` is a sale the phone made with no connection (the counter's, not credit, every line priced, at most 14 days old): it stands at its prices. A key sent before is answered with its sale first, whatever has changed since |
| `GET`/`POST /v1/stock/suppliers`, `PATCH /v1/stock/suppliers/{id}`, `POST .../retire`, `POST .../invite` | Suppliers (`storefront.manage`) |
| `GET`/`PUT /v1/stock/settings` | `purchase_limit_kobo` (above it, a second person sends an order) and `count_limit_kobo` (a count's loss above it is a leak), and `cashier_credit` (a cashier may sell on credit); a PUT changes only what it names |
| `GET`/`POST /v1/stock/counts` | Counts; a count is `lines` (`item_id`, `count`) and a `reason`, with an `Idempotency-Key` |
| `GET /v1/stock/shrinkage?from=&to=` | A period's received, sold and lost, at cost (this month by default) |
| `GET`/`POST /v1/stock/purchases`, `POST /v1/stock/purchases/low` | Orders, drafted by hand or for what is low, with an `Idempotency-Key` |
| `GET /v1/stock/purchases/{id}` | One order, with a linked supplier's side of it |
| `POST /v1/stock/purchases/{id}/send`, `/confirm`, `/cancel`, `/receive`, `/pay` | An order's steps; `receive` and `pay` take an `Idempotency-Key` |
| `PUT /v1/stock/suppliers/{id}/link`; `POST /v1/stock/purchases/{id}/accept-change`, `/all-came`, `/not-all-came` | A linked supplier, and an order's steps with it ([business links](spec/business-links.md) §16.3) |
| `GET /v1/stock/sales?day=2026-10-29` | A day's sales (today in Lagos by default), added up by how paid and by where they were made (`by_via`), the top items, how many wait, and the terminal's sales with no items |
| `POST /v1/stock/sales/{id}/receipt/send` | `phone` and `how`: `sms` queues a text message with the receipt's link once for a sale and a number; `whatsapp` sends nothing and answers `open`, a link that opens WhatsApp with the message written (`table.edit`; audited as `stock.receipt_send` with the number masked). The link is the sale's `receipt_url` (`GET /v1/stock/sales/{id}`) |
| `GET /v1/counter` | What the Sell screen opens with (`table.edit`): the items to sell with their barcodes, the ids of the most sold (`top`), what the caller may do (`may.price`, `may.credit`, `may.add_item`), and the shop's `account` for a transfer when it has one |
| `GET /v1/counter/customers?q=` | The customers a sale on credit may name (at most nine), each with `owes_kobo` and the end of their phone number; 403 for someone who may not sell on credit |
| `GET /v1/stock/lookup?code=` | The item a barcode is; 404 `code_unknown` when no item has it |

## In workflows: `stock@1`

A platform connector acting on the run's own business, needing no connection:

| Action | What it does |
| --- | --- |
| `list_items` | Items and their stock; `low` for those at or below their reorder level (each with `suggest`), by `supplier` or `name` |
| `get_item` | One item by its row id |
| `adjust` | A change with a note |
| `receive` | Goods received, naming where from (`reference`), or on a purchase order (`purchase`) |
| `count` | A count |
| `movements` | Movements, by item, reason and time |
| `low_items` | The low items, by supplier |
| `draft_purchase` | Orders for what is low (one per supplier, or one supplier's), or an order of lines to a supplier |
| `send_purchase` | A drafted order approved and sent; refused above the limit |
| `list_purchases` | Orders, open ones only with `open` |
| `record_sale` | A sale: lines by row id with quantity and price, the amount and how it was paid |
| `sales_day` | A day's sales added up (today when `day` is absent): the total, by how paid, how many, what sold most |

Changes carry the step's idempotency key: a retried step moves stock once.

## For developers

`engine/stock` records and sends movements (`RecordTx`, `Apply`, `Outside`, `OrderLines`), reads items (`Items`), and sweeps (`Sweeper`: pending movements, and the kept copy). The table is reached through `storefront.XenibaseStock`, whose `Change` is the storefront's compare-and-set. The movements are migration 00261; `taskiem_stock_due_tenants` (a definer) finds the businesses with work for the sweep, and `storefronts.keeps_stock` makes `taskiem_storefronts_due` refresh a catalogue keeping stock whether or not its page is published.

Sales are `engine/stock/sales.go` (`RecordSale`, `MatchSales`, `DayTx`), the sentence parser `salewords.go`, and the evening total `evening.go` (`Evening`, queued as `money_digests` kind `sales_evening` and sent by the WhatsApp/Telegram outbox, written at send time). Migration 00262 holds `stock_sales`; a sale's money entry is unique to it. Migration 00276 adds `credit` and `invoice_id` (a sale on credit, `SaleIn.OnCredit`, which the chat gives `RecordCredit`).

Suppliers and purchase orders are `engine/stock/purchases.go` (`Purchases`: suppliers, `DraftLowTx`, `SendTx`, `ConfirmTx`, `CounterTx`, `ReceiveTx`, `PayTx`) and migration 00263 (`suppliers`, `purchase_orders`, `purchase_payments`, `stock_settings`, `taskiem_supplier_orders`). The order goes through the chat outbox (kind `supplier`, the order and the supplier's contact); its buttons are signed for the business, the order and the contact (`api/whatsapp_purchases.go`).

Counts and shrinkage are `engine/stock/counts.go` (`CountTx`, `RecordCount`, `ShrinkTx`) and `watch.go` (`Watch`: `stock_low`, the two alerts); the leaks are three of `engine/leaks`' queries. Migration 00264 adds `stock_movements.cost_kobo`, `stock_counts`, `stock_low`, `stock_settings.count_limit_kobo`, `purchase_orders.expected_days` and the leak kinds.
