# Storefronts

A storefront is a business's public page: who it is, what it sells, and how to reach it ([spec](spec/storefronts.md), decision 0036). Its home page has the business card, the catalogue and four forms (order, question, call-back, booking). Beside it the business can add **fronts**, more pages each made from a **kind** with its own list, its own forms and their own workflows ([plan](spec/fronts.md), decision [0059](decisions/0059-fronts.md)): the shop that also cooks, the tailor who hires out chairs, the church with a bookshop and a hall, on one page, one money log and one number.

| Kind | What it sells or takes | Its list | Its form and workflow |
| --- | --- | --- | --- |
| Shop | Products | `products` | Order now (`storefront-order`), Ask a question |
| Food | A menu, with options and how long each dish takes | `menu` | Order now, delivering by default (`storefront-order`, or `dispatch-orders` with riders) |
| Hire | Chairs, canopies, generators by the day | `hire_items` (how many, a rate per day) | Hire now: an item, the days, how many (`storefront-hire`: deposit, due back, Returned, late fee) |
| Spaces | A hall or room by the day or the hour | `spaces`, with a calendar | Book the space (`storefront-space`: deposit, balance, reminder) |
| Tickets | An event's tickets | `events` (when, where, how many) | Buy tickets, paid when bought (`storefront-tickets`: a code per seat, checked in at the door) |
| Classes | Places in a class | `classes` (when, places, the fee) | Enrol, in full or by instalment (`storefront-classes`, with a waiting list) |
| Quotes | Anything made to order | none | Request a quote (`storefront-quote`: priced in chat, accepted on the order page, a deposit) |
| Questions, Call-backs | A question, a call back | none | That one form |
| Custom | What no kind covers | your choice | Forms you add: blank, question, call-back, quote |

Every front's orders are ordinary storefront orders: the Orders page, matching, refunds and the money log treat a ticket, a hire and a dish alike. Below: [the page](#the-page), [fronts](#fronts), [orders](#orders-questions-and-call-backs) and [bookings](#bookings), [your own domain](#your-own-domain), and [running it from chat](#from-chat). For owners, [Sell more than one thing](guide/sell-more-than-one-thing.md) walks through it.

It is built and off by default: pages are served only by the [public host](public-host.md), and the web app's **Storefront** page needs `storefront.manage` (owners and admins).

## The page

| Part | What it is |
| --- | --- |
| Business card | Name, tagline, about, logo, area and address, a link to directions (never an embedded map), a **Call** button, a **Chat on WhatsApp** button, opening hours with "Open now" or "Closed now" in Lagos time |
| Catalogue | Items from one of the organisation's [data tables](data-tables.md), grouped by a category column: name, price in naira, description, photo, and "Unavailable" when its available column says so |
| Look | The business's [look](#look): one of three themes, its colour, logo and cover photo. The same look draws its forms, status pages and hosted forms |

Pages are rendered on the server and work without JavaScript. They send no cookies and allow no inline code. Each carries a short safety line. Shared links show the name, tagline and logo (Open Graph), so a link sent on WhatsApp shows a card.

## Look

How every public page of the business looks: the storefront, its order, booking, question and call-back forms, the status pages customers come back to, [hosted forms](forms.md), and the pages around them (closed, not found, report). It is set on **Storefront > Look** and belongs to the business, not to one page ([decision 0042](decisions/0042-public-page-themes.md)).

| Choice | What it is |
| --- | --- |
| Theme | **Clean**: light cards, a cover photo with the logo over it, soft corners. **Bold**: the colour fills the top of every page, with big type, a photo grid and dark summary panels. **Editorial**: black and white with serif headings, fine rules and square corners. Each theme lays every page out its own way |
| Colour | Any colour. Text on it is white, or near-black on a light colour; the colour as text is darkened until it reads at 4.5:1 |
| Logo | Square works best. Without one, the business's initials are shown |
| Cover photo | Shown across the top of the storefront (Clean and Editorial; behind the colour in Bold) |

The tab previews the real pages (storefront, order form, booking, form) in the look being chosen, with sample products and times, before it is saved. Saved, pages show it within 30 seconds.

A storefront that existed before themes kept its look: its classic layout became Clean, its bold layout Bold, its colour and logo the business's.

## Editing and publishing

1. **Draft.** The owner edits the card and chooses a **slug**: 3 to 30 letters, digits and hyphens, the page's address `<slug>.<preview domain>`.
   - Reserved words and protected names (banks, payment providers, agencies, Taskiem, and look-alikes of them) are refused ([public host](public-host.md#building-blocks-for-the-next-milestones)).
   - Saving a draft changes nothing anyone sees.
2. **Catalogue.** **Make my catalogue** (and **Make my services** for bookings; `POST /v1/storefront/catalogue/make`) makes the table and its mapping as chat does, and the owner then adds items in the editor with a name and a price in naira, and a photo, removing them there too: nobody opens the Tables page. A business that brings its own table picks it under **Use a table you already have** and maps its columns:

   | Mapping | Column type |
   | --- | --- |
   | name (required) | text |
   | price | integer or number, in naira or kobo |
   | description, category | text |
   | photo | text: a photo's id, set by **Add photo** |
   | available | boolean |
   | sort | integer or number |

   Personal columns (phone, email, or any marked personal) can never be mapped: a storefront never shows personal data.
3. **Publish.** Taskiem refreshes the catalogue copy, checks the card, and writes it as the next **version**, an immutable snapshot.
   - **Refused at publishing:** a protected name, links or email addresses in the text, phone numbers that are not Nigerian mobiles, a rejected logo.
   - Publishing claims the preview address. A new slug moves it, and the old address stops serving.
4. **Close for now.** The page shows the owner's message (up to 200 characters, no links) and its card instead of the catalogue, until **Reopen**.

Every step is audited: `storefront.save`, `storefront.publish`, `storefront.close`, `storefront.reopen` and `storefront.media_add`.

## The catalogue copy

Page views never reach Xenibase. Taskiem keeps a copy of the mapped columns of each published storefront's table, and pages read the copy.

**When it refreshes:**
- when the storefront is published;
- when the owner presses **Refresh**;
- when a row of the catalogue's table is added, changed or deleted on the **Tables** page or through its API, or a file is imported into it;
- every 15 minutes for every published storefront, which catches rows changed in Xenibase, in workflows or from chat.

Each business's scheduled refresh has at most 5 minutes, so a slow table or model does not hold up the others' refreshes or the [trust checks](moderation.md), which run on their own every few minutes.

If the table cannot be read, the old copy stays, the page keeps showing it, and the error is shown to the owner.

Taskiem knows when the copy is behind: it records each write it makes to the table's rows (the Tables page, an import, a workflow's step, chat) and when the copy's last refresh began to read. While a write is newer than the copy, or the last refresh failed, no linked business's order is accepted by itself at the copy's prices: the copy is read again first, and if that fails the order waits for a person ([business links](spec/business-links.md) §7.1). A row changed in Xenibase directly is not seen until the next refresh.

### Stock

Mapping an integer **stock** column tracks how many of each item are left:
- the page shows an item with none left as **sold out**, and the order form refuses it;
- the form offers no more of an item than is left, and refuses an order for more;
- **accepting** an order lowers the stock in the table (never below zero), and the copy at once. Where the business [keeps stock](stock.md), an accepted order that is then declined, cancelled, left refund due or not paid for in time puts back what it took, once; an order its rider delivered does not.

The table is changed only while it still holds the count that was read, so two orders accepted at the same moment both count; each change carries an Idempotency-Key and is recorded on the order before it is sent, so a retried step changes the stock once. An order accepted with too little left lowers it to zero, and its note says which items were short (`decide` returns them as `short`). Declining or cancelling puts nothing back: change the table if the items return to the shelf. Where Taskiem keeps the shop's [stock](stock.md), each lowering is a stock movement (reason `order`), recorded before it is sent, so the count can always be explained, and the Stock page adds sales at the counter, suppliers and purchase orders, counts and shrinkage. Stock is lowered only on Accept, so an order paid when ordering holds none while it waits. A catalogue holds at most 500 items, and the plan's `storefront_items` ([moderation](moderation.md#plans)).

## Photos

Logos and product photos are stored in the organisation's Xenibase storage ([media](media.md)):
- checked by their contents;
- turned upright;
- stripped of their metadata (GPS location, camera);
- stored at 2000, 800 and 320 pixels wide.

Pages load the size the screen needs, lazily.

**Moderation.** Each photo is recorded with a moderation state: `unreviewed`, `approved` or `rejected`.
- A rejected photo is never shown, and uploading it again does not clear it.
- Photos are recorded as unreviewed and shown; a reviewer approves them with the page, or rejects single ones ([trust and safety](moderation.md)). Publishing, and every catalogue item, also goes through the checks there: a page needs a verified phone, and a first publish waits for review unless the business is verified.

**Add photo** on a catalogue item stores the photo and writes its id into the item's row.

## Orders, questions and call-backs

The page offers up to four **forms**: **order** (the catalogue as a basket), **enquiry** (a question), **call-back** (a request to be called) and **booking** (a time for a service, [below](#bookings)). Each starts a workflow. A storefront with more than one kind of thing on it, each with its own actions and workflows, is planned in [fronts](spec/fronts.md) ([decision 0059](decisions/0059-fronts.md), proposed).

### Setting up

Under Storefront > Forms, **Set up** adds the form's default workflow from the template library (`storefront-order`, `storefront-enquiry`, `storefront-callback`) and publishes it. A form can be switched on only once a workflow with a storefront trigger for it (`{"type": "storefront", "config": {"action": "order"}}`) is deployed to prod, and only one workflow per form and environment. Publishing another workflow for a form that already starts one is refused with the form and that workflow named, and the editor offers **Replace it with this one**: the other workflow is taken out of use and this one published in one change, so the form never starts none or two (refused under four-eyes publishing, with the reason; [fronts F0](spec/fronts.md#131-as-built-f0)). It also offers **Make a new action for this workflow**: a second form like it, off, which this workflow starts, while the first form keeps its workflow ([fronts F2](spec/fronts.md#133-as-built-f2)). The new form shows under Storefront > Forms as its own card; switched on, it has its own button on the page and its own address (`/a/order-2`). The owner can edit the workflow like any other. The run gets the submission as `trigger.body`, Taskiem's record of it as `trigger.submission`, and the answers to any questions of the form's own as `trigger.answers`, kept apart from Taskiem's fields ([fronts F1](spec/fronts.md#132-as-built-f1)). A trigger may name its form by kind (`action`) or by the action's id (`action_id`).

**Order settings:**
- **Payment:**
  - after the owner accepts (the default);
  - when ordering;
  - no online payment.
- **Fulfilment:** pickup and/or delivery, with a note; with delivery, the **areas you deliver to**, each with its fee: the customer chooses one and its fee is added to the total ([dispatch](dispatch.md#delivery-areas)).
- **Payments connection:** which of the organisation's connections takes payments (default `main`). A Paystack connection takes card payments and bank transfers; any other that opens account numbers for one payment (iswallet, including a business's wallet with Taskiem, Flutterwave, OPay) takes bank transfers only, named `connector/name` (`iswallet/taskiem`). With no other such rail, the page offers the Paystack connections as before.

Saving a form re-publishes a published page, so its buttons match.

### How an order travels

1. **The customer sends the form.**
   - The public host checks it: a signed one-time token, the honeypot, the time taken, the per-address limit, a Nigerian phone number, no card numbers.
   - It prices the basket from the **catalogue copy**, never from the form, and refuses more than the stock left ([stock](#stock)). The prices are checked against the table again before the workflow starts ([the price check](#the-price-check)).
   - It writes the submission, **encrypted**, to an inbox, and shows the customer a status page.

   The public host holds no key to the vault, so it cannot seal personal data itself.
2. **Taskiem records it.** Within a second, the `api` role takes it from the inbox:
   - seals the customer's details under their personal-data subject (erasing the customer erases them; and once an order has ended, they are erased after the storefront's retention, 12 months unless `retention_days` says otherwise);
   - records the order with a reference such as `AK-7QX4KD`;
   - deletes the inbox row.
3. **Paid when ordering:** on a Paystack form, a checkout page is made at once. The customer's status page takes them to it, and Paystack sends them back.
   - Taskiem asks Paystack about waiting payments every 30 seconds, so no webhook needs setting up in the organisation's Paystack account. When the account does send its events, the payment is also in the [money log](money-log.md), and whichever Taskiem hears first marks the order paid: once ([payments and matching](#payments-and-matching)).
   - **By bank transfer** ([below](#paying-by-bank-transfer)): the status page offers **Pay by bank transfer** beside the card page, or alone on another rail's form.
   - Once paid, the workflow starts. An order not paid within 30 minutes expires and starts nothing.
4. **The workflow runs.** The default order workflow:
   - **Asks the owner to accept or decline**, in WhatsApp, Telegram or Approvals, showing the items, the total and how it is collected. No answer within a day declines it.
   - **Declined:** the customer is texted. An order already paid is left **refund due**, and the owner is asked whether to refund it now ([refunds](#refunds)).
   - **Accepted and paid on ordering:** the customer is texted that it is confirmed.
   - **Accepted and paid after acceptance:**
     - a payment link is made and texted;
     - the workflow waits for the payment;
     - paid, the customer is told; not paid within a day, the order expires and the customer is told.
   - Then it **asks the owner to mark it delivered or collected**, which completes the order.
   - **With riders of its own** ([dispatch](dispatch.md)), a business offers a confirmed order for delivery to a rider from its page or chat, or turns on deliveries so its workflow does. The rider's taps move the order to **With a rider**, **On the way** and **At the door**, tell the customer at each step, and their **Delivered** completes it. A customer may **pay at the door**, by an account number issued when the rider arrives, or in cash.

   The enquiry and call-back workflows acknowledge the customer by text, and ask the owner to mark them answered or called back.

**Messages to customers** go by SMS from the business's name, and by email when they gave one ([messages](messages.md)). The workflow names the order; the recipient is always the order's customer.

### Workflow actions

The **storefront** platform connector (`storefront@1`, no connection needed) is what a workflow uses on orders. It reads orders and bookings in any environment and changes them in `prod` only ([environments](environments.md#what-a-run-outside-prod-can-change)): the orders are the business's real ones.

| Action | Does |
| --- | --- |
| `decide` | `accept`, `decline`, `complete` or `cancel` the order (`reference`, optional `note`). Accepting lowers the [stock](#stock), returning the items that were `short`. A decision the order's status does not allow fails the step |
| `payment_link` | The checkout page for an accepted order paid after acceptance, made once. The run can then wait for the `storefront.payment` signal, correlated by the reference, whose payload's `status` is `paid` or `expired`, with `amount_kobo` (what the link asked) and `balance_kobo` (what is still to pay). On an order paid before, it asks for what is left (or `amount_kobo`, when given) with a page of its own: a balance, or a late fee ([part payments](#part-payments)) |
| `notify_customer` | An SMS, and an email when there is one, to the order's customer (`reference`, `text`, optional `subject`). `{link}` in the text becomes the customer's status link, where they confirm new prices or move and cancel a booking; no run sees the link itself |
| `recent_customers` | The customers who ordered or booked in the last `days` (7 unless said, up to 31), each once, the newest first, with their name, phone and email (personal data, sealed in the run) and how many orders were theirs; declined, cancelled and expired orders do not count. With a saved text, "every Monday, send `@price-list` to last week's customers" (saved objects S3) |
| `get_booking` | A booking's status, service and time (`when`, as customers read it), when its reminders fall (`remind_day_at`, `remind_hours_at`, and whether each is still to come) and its payment page |
| `issue_tickets` | A paid ticket order's codes, one per seat (`AK-7QX4KD-2`): `codes`, `count`, `event` and `when`. Asked again, the same codes |
| `offer_place` | Gives a name on a full class's waiting list its place when one is free (fails while it is still full); the order is then accepted and paid after acceptance, for a `payment_link` step |
| `mark_returned` | A hire's items are back: frees them for other dates, adds the late fee for each day late, and gives `late_days`, `late_fee`, `balance_kobo` and `balance`. Asked again, it gives the same answer and charges nothing more |
| `refund` | Refunds a refund-due order or booking in full through Paystack and tells the customer; put an approval before it ([refunds](#refunds)). A refusal fails the step and leaves it refund due |

`decide` also takes `no_show` for a booking the customer did not come to; declining or cancelling a booking frees its time.

It acts only for the organisation running the workflow, whatever the input says, and only inside a run.

The run's `trigger.body` holds:
- `reference` and `kind`;
- `customer` (`name`, `phone`, `email`, `address`, `message`, `best_time`; sealed where the inputs schema marks them `x-pii`, as the templates do);
- `basket`, `total_kobo`, `total` (₦) and `summary`;
- `fulfilment`;
- `payment` (`mode`, and `status`: `paid`, `due_after_accept` or `none`).

### Orders in the web app

**Storefront > Orders** lists orders, questions and call-backs, newest first, with the customer's details masked. Someone with `pii.reveal` can show them (audited), with links to call or WhatsApp the customer. Accepting and declining happen in the approval request.

**Statuses:**
- `received`, `awaiting_payment`, `paid`, `accepted`;
- `price_changed`: waiting for the customer to confirm new prices ([the price check](#the-price-check));
- `declined`, `refund_due`, `refunded`, `expired`, `cancelled`, `completed`, and `no_show` for a booking.

An order from a business you are linked with on Taskiem is listed with the rest, of the kind `trade`, the business as its customer: it starts the workflow of your page's built-in **Order** form (the one on your home front, [fronts](spec/fronts.md)), lowers your stock when accepted, and your riders deliver it to where the business said. It needs no page of yours and takes no payment here (its invoice becomes the business's bill), and it may also be `proposed` (you drafted it for them) or `changed` (you asked to change it). Its items and what was delivered of each are on its linked order ([business links](spec/business-links.md) §16.3). Your **credit limit** for that business (**Credit limit** and **Days to pay** with its orders) is checked when the order arrives and again when a run accepts it: an order that would take what they owe you, across open invoices and accepted orders not yet invoiced, past the limit is marked `over_limit_at` and waits for a person, who may accept it anyway; the buyer is told why it waits. Two templates run such orders on the `link` trigger's `order.received`: `tell-me-when-a-linked-customer-orders`, and `linked-order-to-delivery`, which accepts, dispatches and invoices an order at your own prices, up to an amount and within the credit limit, without a tap (`link@1 order_step`; the invoice follows the link's settings). A workflow is not a person: whichever step accepts such an order, `link@1 order_step` or your order workflow's own `storefront@1` decision, it is accepted only as an order is accepted by itself. An offer, a line at the buyer's price, an order over the limit, for more than you have left, or on a link that has ended waits for a person on the **Trade orders** page, and the step says why ([business links](spec/business-links.md) §7.1, §16.6, §16.7).

### Payments and matching

An order's payment is [matched](matching.md) to it as an invoice's is, and listed on the order page under **Money matched**, with how it was matched.

- **Through its checkout page:** matched exactly, with no one asked. The payment check and the Paystack event (in the money log) take one path: the money log entry, its match `order:AK-7QX4KD`, and the order moved to paid are written together, under the money's lock and the order's, so whichever comes first wins and the other finds it done. The order's paid flow (the workflow started, or the waiting workflow told it is paid, and the status page) happens once.
- **Any other money** (a bank transfer naming the order, a POS sale, a statement line) is suggested for orders waiting for money, beside open invoices, under **Invoices > To match**: an order waiting for its checkout payment (`awaiting_payment`), or one taken with **no online payment** that is not yet paid, cancelled, expired or decided against. An order paid after acceptance is not suggested until its payment link is made (its workflow sends the link and waits for that payment). Confirmed, matched by hand or matched automatically, the money must be at least what is paid online (the deposit, or the total); the order is then paid exactly as by its checkout page. An order taken with no online payment keeps its status (`received`, or `accepted` becomes `paid`); its workflow is already running and waits for nothing.

### Part payments

An order can be paid in parts ([plan](spec/fronts.md#136-as-built-f5)). Money less than it asks is counted towards it and the order waits; the part that reaches the deposit, or the total, moves it on as a payment in one go would. What an order costs is its total and anything added later (a hire's late fee); what is paid so far is kept from its payments. A later `payment_link` asks for the balance with its own page, and a transfer for part of it is suggested to match like any other. The status page says what is paid of what, what is due now, and **Pay the balance**. A card refund of an order paid in more than one step is made by hand.

**Undoing a match** takes the money out of the order and puts it back to be matched. It is refused when the order went on with the payment:
- the payment completed the order's checkout (it was `awaiting_payment`), so its workflow was started or told it was paid;
- the order has been decided since (accepted, completed, declined, refund due).

Then cancel or [refund](#refunds) the order instead. Otherwise the order goes back to unpaid: `received`, or `accepted` again. Money matched to an order that was already paid by its own check is undone without changing the order.

Money that reached a paid order by bank transfer has no Paystack payment to refund: an order declined after it is left refund due, to be refunded by the business itself.

### Paying by bank transfer

An order or booking waiting for its payment can be paid by transfer into a one-time account number on the form's rail ([plan N3](spec/iswallet-account-numbers.md#103-pay-by-transfer-on-the-storefront-n3)), as an invoice's page offers one:

- **On the status page**, **Pay by bank transfer** (`POST /o/{reference}/pay`) asks for the number. The public host only queues the request; within a second the `api` role checks the order is still waiting, lengthens its hold so the customer has time (at least an hour for an order, 30 minutes for a booking's time; the page says until when), and issues the number with the business's connection, keyed to the order so a retry is the same number. The page shows the number, bank, name, amount and minutes left, refreshing itself until the money arrives. At most 5 numbers an hour and 20 in all per order.
- **The numbers are the invoices' accounts** (`customer_invoice_accounts`, holding an order instead of an invoice): the payment id is recorded before the rail is asked, rails that can be asked are checked every 30 seconds, and the rail's payment event (in the money log) is matched exactly. Either way the order is paid along the path its card payment takes, once, and its workflow starts (or the waiting one is told).
- **Paid after acceptance** on another rail's form: the workflow's payment link is the order's status page, held for 24 hours.
- **Late or wrong amounts** are each rail's to return or report, as for invoices. A payment that reaches an order no longer waiting (expired, or paid another way) stays in the money log for a person (To match).

### Refunds

A paid order or booking that is declined or cancelled is left **refund due**. Taskiem never refunds unasked: the owner confirms, and then Taskiem refunds the payment in full through the business's own Paystack connection, from its Paystack balance.

**Paid by bank transfer** (or by money matched to it; the order's `paid_by` is `transfer` or `other`), there is no card payment to refund and Taskiem cannot send money back on those rails: the owner sends it back from their own bank and marks the order refunded (**Mark refunded** on the order page, `refunded AK-7QX4KD` in chat, or `POST /v1/storefront/orders/{reference}/refunded`, with an optional note). The customer is told. The workflow's refund step answers `by_hand: true` with what to do, and the order says so until it is marked.

- **In the default workflows:** after a paid order or booking is declined, the owner is asked "Refund the customer?": approve to refund now, reject to refund it yourself.
- **In chat:** `refund AK-7QX4KD`, confirmed with **yes** (audited; `storefront.manage`). Cancelling a paid booking in chat says so.
- **In the web app:** the order page's **Refund through Paystack**, or **Mark refunded** for one refunded outside Taskiem.
- **In a workflow of your own:** `storefront@1` `refund`, after an approval.

The order becomes **refunded** and the customer is told the money reaches them in about 5 to 10 working days. If Paystack refuses (most often, too little balance), the order stays refund due with Paystack's reason; try again later, or refund in Paystack. A second refund of the same payment is never made.

**Bookings cancelled by the customer:** a booking form chooses what a customer cancelling a paid booking gets back: everything (the default), or nothing of the deposit (**Keep the deposit**).

### The price check

Forms price from the catalogue copy, which can be up to a refresh behind the table. So before an order's or booking's workflow starts, Taskiem prices it again from the table itself:
- **Same prices:** it goes ahead.
- **A price moved, or an item went:** it waits as `price_changed`. The customer is texted the new total and a link to confirm or cancel within a day. Confirmed, it goes ahead at the new prices (a payment page is made then when paying on ordering); not confirmed in a day, it expires.
- **Nothing left** (every item, or a booking's service, gone): it is cancelled and the customer told.
- **The table does not answer** (Xenibase paused or unreachable): it is tried again for 10 minutes, then goes ahead at the form's prices with a note on the order, so no order is lost.

## Bookings

For services (a barber, a salon, a tailor's fitting, a tutor), customers book a time instead of ordering. One calendar per business: one chair, or one team booked as a whole.

### Setting up

Under Storefront > Bookings:
- **The services table.** A data table with a name and a **duration** column (minutes, 5 to 480), and optionally a price (a service without one shows "Price on the day"), a description, a photo, availability, a **capacity** (customers at once, default 1: a class may take 10) and a **buffer** (minutes kept free after each booking). It is copied like the catalogue and refreshed with it.
- **When bookings are taken:**
  - booking hours per day, up to three periods (for a break); empty means the opening hours;
  - days off;
  - how far ahead (default 30 days, at most 180) and how soon (default 2 hours from now);
  - the change cut-off: how close to the time a customer may still move or cancel (default 2 hours);
  - **confirm automatically**, or ask the owner each time (the default).
- **The booking form** under Storefront > Forms, with the default workflow `storefront-booking`. **Payment:** when booking (all or a deposit, a percentage of the price), after the owner confirms, or at the appointment.

### How a booking travels

1. **The customer picks** a service, a day and a free time, and gives their name and phone. Free times are the booking hours cut into the service's length plus its buffer, less what is taken; a class shares a time until its capacity is reached.
2. **The time is held** the moment they send the form, in the same database transaction that records it, so two customers can never take the same time. The hold lasts 10 minutes while the booking is recorded, until payment when paying on booking (30 minutes), then until its time while you have not answered it, and once accepted or paid for as long as the booking lives.
3. **The workflow runs.** The default one:
   - asks the owner to accept or decline in WhatsApp, Telegram or Approvals (or confirms at once); no answer within a day declines it, and a booking still unanswered when its time comes expires;
   - texts the customer that it is booked, with their link to move or cancel it, and a payment link when they pay after the owner confirms (not paid within a day, the booking is cancelled and the time freed);
   - reminds them a day before and two hours before (wait steps in the run, so they survive restarts);
   - after the appointment, asks the owner whether they came: approve for attended, reject for a no-show.
4. **The owner** gets the day's bookings at 07:00 (Lagos) in their alert channels.

### Changes

- **The customer**, from the link in their messages, up to the cut-off: **move** it to another free time, or **cancel** it. The owner is told in their alert channels.
- **The owner**, in chat or in the web app: `bookings` or `today` to see them; `booking AD-7QX4KD cancel`; `move AD-7QX4KD to Sat 11:00` (to any free time, even outside the booking hours); `off 25 Dec` for a day off. Each is shown and confirmed with **yes**, needs `storefront.manage`, and is audited. The customer is told; a cancel from the app may carry a reason (up to 200 characters), which ends the customer's text ("Reason: We are closed that day.").

A **moved** booking's run is ended and a new one started with the new time (`trigger.body.event` is `rescheduled`; one already confirmed is not asked about again), so its reminders follow the booking. A **cancelled** booking's run is ended. A paid booking cancelled by either side is left **refund due** for the owner to [refund](#refunds), unless the customer cancelled and the booking form keeps the deposit.

A booking run's `trigger.body` also holds `booking` (`service_id`, `service`, `starts_at`, `ends_at` in Lagos time, `when`, `auto_confirm`, the reminder times) and `event` (`new` or `rescheduled`).

## Fronts

A storefront can have more pages beside its home page: **fronts** ([plan](spec/fronts.md#134-as-built-f3)), such as a kitchen's menu on a shop's page. Under Storefront > **Fronts**, **Add a front** asks a name and a kind:
- **Shop**: products to order, with a `products` table, an order form and a question form.
- **Food**: a menu with prices, options (sizes, extras, each with its price) and how long each dish takes, with a `menu` table and an order form that delivers by default.
- **Hire**: chairs, canopies, generators, with a `hire_items` table (how many you have, a rate per day) and a **Hire now** form: an item, the first and last day, and how many. A hire is refused when that many are not free for those days. Its workflow takes a deposit, reminds the customer on the day it is due back, asks you **Are the items back?**, adds a late fee for each day late (the form's `late_fee_kobo`), and asks for the balance.
- **Spaces**: halls, event centres, studios, with a `spaces` table (a rate per day or per hour) and a **Book the space** form on the space list's own calendar: by the day (from 08:00 on the first day to 22:00 on the last) or by the hour (at least two hours), with an hour of setup kept clear between bookings. One booking of a space at a time. Its workflow takes a deposit, sends the balance's link, and reminds the customer the day before.
- **Tickets**: an event, with an `events` table (when it starts, where, how many tickets, the price; a row per ticket type) and a **Buy tickets** form, paid when bought, refused once the event's tickets are gone or it has started. Each seat gets its own code, sent to the customer and checked in at the door from chat.
- **Classes**: a course or workshop, with a `classes` table (when it starts, places, the fee) and an **Enrol** form: pay in full, or in up to four instalments (the first when enrolling, the rest asked for on their dates). A full class can keep a waiting list: you are asked to offer a place when one frees.
- **Quotes**: tailoring, catering, printing, anything made to order, with no table and a **Request a quote** form: what they need and by when. You are told what was asked; reply `quote AK-7QX4KD 45000` in chat to send a price. The customer accepts it on their order page and pays the deposit (half, by default); when you approve that the work is ready, they are asked for the balance. A quote stands for seven days.
- **Questions** and **Call-backs**: a page with that one form.

**What a request holds, and for how long.** A booking, a hire, a space, a ticket and a place each hold what they ask for from the moment the form is sent, so two customers never get the same thing. What is held without being paid for or confirmed is limited:

- A hire or a space you have not answered is held for 48 hours. After that the items or the space are free again, the request shows as expired with the note "not answered in time", its workflow ends and the customer is told. Accept it in time and it keeps what it holds for as long as it lives; nothing you accepted, and nothing paid for, is ever released this way. An answer that comes after the time ran out is refused, since someone else may have taken the items. Change the time with the form's `hold_hours` (1 to 720). A booking holds its slot until its time, as before, unless you set `hold_hours` on the booking form.
- A request paid when sent is held for 30 minutes while the payment is made, as before.
- One phone number can have 3 requests waiting at a storefront at once (neither paid for nor confirmed), and one connection 9. For tickets and places there is also a count: one number can hold two orders' worth unpaid (20 with the usual 10 per order), one connection six orders' worth. Past that the form says to finish one or try again later. Only keyed hashes of the number and the address are kept with the claim, never the values.
- One request cannot hold a whole stock. Of one hire item, for the days asked, one number can hold a quarter of what you have unpaid and unconfirmed, and never fewer than 5 (or all of it, when you have 5 or fewer); one connection twice that, and never all of a stock of more than 5: at least one is left for someone else. So with 500 chairs one request is for at most 125, and the form says so: "You can ask for at most 125 of these at once here. For more, ask the business." Other days are counted on their own.
- Of one space, one number can hold 30 days unpaid and unconfirmed, one connection 60, so one request is for at most 30 days.
- Tickets and places that cost nothing are confirmed at once, so they are counted too: of one event or class, one number can take one order's worth without paying (10, or the form's `max_per_order`), one connection three orders' worth. Places that are paid for are not counted here.
- What a connection holds does not start again at midnight: its hash for these limits stays the same from day to day.
- Bookings made in a chat with you are counted alike: a person can have 3 waiting with you that are neither paid for nor confirmed, a linked business 9.
- An order takes at most 10 tickets or places unless the form's `max_per_order` says otherwise.
- **Custom**: nothing to start with. Add forms to it (or to any front) through the API: a blank form whose questions you write, a question, a call-back or a quote request.

A front is made off. Add its items in its table (**Add your first item**), set up its forms (**Set up** makes each one's workflow), then **Turn on**: the page is published again, with its checks. A front's address is its name (`/small-chops`), changeable on its page, and its forms are at `/small-chops/a/order`. The home page lists the other fronts. Each front's list is copied for the page as the catalogue is, and its orders start its own forms' workflows; Orders can be filtered by front. A front with no orders or workflow can be removed; otherwise turn it off.

A Food dish's options go in its `options` cell as a list of groups: `[{"name": "Size", "choices": ["Regular", {"name": "Large", "price": 500}]}]`. The customer picks one choice in each group, and the dish is priced with its choices, checked again from the table before the order goes on.

Fronts are run from chat too ([below](#fronts-from-chat)).

### Forms that sell a product in packages

An order form can sell **one product in packages** at prices of their own, "1 for ₦25,000, 2 for ₦45,000, 3 for ₦65,000" ([forms that sell](spec/forms-that-sell.md#16-as-built-l0-l1)). On a front's page, **Add an order form** picks the product from its list, up to six packages (how many and the price for all of them, with your own words for each, or "2 items · ₦45,000" drawn for you), for a product in sizes and colours one choice for the whole package or one for each item, the button and the line above it. It takes the home page's order form's payment, delivery areas and paying at the door; **Set up** gives it the business's order workflow (the riders' one when deliveries are on), and it is shown once switched on. A form of the Forms page becomes one with **Sell something with this form** ([forms](forms.md#a-form-that-sells)).

- **The page.** The product at the top with its photo and line, and **Secure checkout** when it is paid through the payment page on a connected Paystack account (not paid at the door only, nor by another rail's bank transfers); the packages as choices, one the stock cannot fill greyed with **Not enough in stock**; the total with the area's fee; the order form's own **line above the button** in a warning colour ("Do not order if you are not ready to receive it in 2 to 4 days"; a form selling one product says "Please order only when you are ready to receive it." until the owner writes theirs, and `-` shows none). It works without JavaScript.
- **The price is the package's.** The server prices the order from the published packages, never from what the browser sends; a package of three takes three from the stock, refused when the stock cannot fill it; the price check prices the package's lines as the package, from the page as published. A package dearer per item than the product's own price is a **warning** when it is saved and published, not a refusal: a bundle may carry a gift.
- **The run** gets the package as one line of `trigger.body.basket` (and `lines`) and `trigger.submission.lines`, with `package_qty` and `package_kobo`; `total_kobo` has the area's fee. The order workflow runs unchanged: accept in chat, the customer told, the order offered to riders, paid at the door. Orders in the web app and the phone app say "Package of 2 for ₦45,000" under the line.
- **A basket of some items**: an order form's basket may show, and take, only the rows its `items` name (a row it does not name is refused when sent, and gone at the price check); a basket of one row sells that one product, drawn at the top.
- **At the price check** a package is had whole or not at all: when a size in it is gone, the whole package is gone and the buyer is asked to confirm. A page that cannot be read is tried again, then the order goes ahead noted *Prices were not checked*.
- **One form on a website.** An order form's card, and **On your website** under Page, give the code for that one form ([embed sites](embed-sites.md#one-order-form)).

### One product

A **One product** front is one product on a page of its own, the landing page a pay-on-delivery seller runs ([forms that sell](spec/forms-that-sell.md#17-as-built-l2)), made from a product of the catalogue: **Add a front** > One product (the product, and its packages) in the web app, or `sell Ear cleaner on a page 1 for 25000, 2 for 45000` in chat (`add a page for Ear cleaner …` too, and `make a page for …` when it names a product). Every word after the product's name is a package (how many `for` what price: `45000`, `45,000`, `45 000`, `45k`) or between two; anything else is refused naming the words not understood, and a package beyond twenty items is refused, never dropped. A package under a quarter of the product's own price an item is warned about, as one dearer than it is. The address shown before **yes** is the one the page gets (`-2` when the product's is taken). Its list is the catalogue's own table, so the product is not copied; its order form sells the product in its packages, delivered and paid at the door, with the home order form's delivery areas and payments; its workflow is `storefront-one-product` (the riders' `dispatch-orders` when the business's orders go to them), which takes orders paid at the door and, where the page takes payments, paid online: a payment link after acceptance, and a refund asked about when a paid order is declined.

The page, at `/<its address>`, in the page's look:

- **The promise line** at the top in the page's colour ("Pay on delivery nationwide", the owner's words, or none), and a **Pay on delivery** mark when the form takes payment at the door.
- **The stock line**, "Only 14 left", from the product's stock where it is kept, only when the owner turns it on; never a made-up number.
- **The headline and the reason to buy**: the front's name and line (the product's name and words to start with).
- **The photos**: the product's photo and the rest of its photos, to swipe.
- **Feature chips**: up to six short lines, each with an icon from a fixed set of twelve (truck, cash, shield, star, clock, tick, gift, leaf, phone, sparkle, heart, returns), so nothing uploaded can pass as a badge.
- **The form**: the order form itself, under the page, with its packages, the buyer's details, the delivery area and its fee, the line above the button, posting to the form's own address; then **Order via WhatsApp** to the business's WhatsApp with the product named in the first message, or, without one, its chat link.
- **The price bar**, fixed to the bottom on a phone: the cheapest package ("From ₦25,000"), and **Order now**, which goes to the form.

Closed, paused, not open yet or the product sold out, the page says so in place of the form, with no Order via WhatsApp either. With no line of its own, the reason to buy is the product's words, never words holding a link. The front's own screen (Storefront > Fronts) sets the promise line, the chips and the stock line under **The page**; its packages are its order form's. A One product front whose form sells nothing is drawn as any front is.

### Following up a buyer who left

An order form can **follow up** a buyer who typed their phone or email and left without sending it ([forms that sell](spec/forms-that-sell.md#18-as-built-l3) §6). It is off for an order form that exists and on for one added to a One product front; the owner turns it on under the form's **Left without ordering** (from its card under Fronts, the Forms page for a form that sells, or the chat's alert), or in chat with `follow-ups on` (`follow-ups on for Order the ear cleaner` when there are several; `follow-ups off` stops it).

- **On the form.** Under the phone and email: "If you leave before you send this, we may send you one message about this order, by text or email, with a link to finish it. You can stop these messages from that link." The words are Taskiem's, in the page's language; the owner cannot change them. With follow-ups off there is no line and nothing is kept.
- **What is kept.** Once a valid phone or email is typed, and when the page is left, the page sends the contact and what was chosen (the package, its size, the area, or the basket's lines), never a name, an address or another answer, and of the choice only what the form offers. One page keeps one contact: a number typed again (a typo corrected) takes the place of the first, a phone that of an email, and a page names three at most. Kept for 7 days; a buyer who sends the form within the wait is forgotten, and so is the page they sent it from, whatever contact it kept. Without JavaScript nothing is kept.
- **The message.** After the wait (30 minutes; 10 minutes to 24 hours), one message from the business's name, by text, email or WhatsApp: by **SMS** to a phone (whatever it matches: a typed number is never sent to anyone's chat), by **email** to an email: "Ada's Kitchen: You started an order for Smart Ear Cleaner (2 items, N45,000) and did not finish. Finish it here: https://ada-kitchen.…/back/… (you can stop these messages there)". Texts count in the plan's texts.
- **On WhatsApp** ([forms that sell L4](spec/forms-that-sell.md#19-as-built-l4)): follow-ups go by text, email or WhatsApp. A business whose own WhatsApp number is connected, and whose account Meta has approved the built-in "finish your order" template in (`taskiem_finish_order`, submitted from Settings > WhatsApp number like the other templates; nothing for the operator to set), follows a phone up there instead, unless the owner turns **Also follow up on WhatsApp from my number** off under **Left without ordering** (one choice for all its order forms): always that template from its own number, never a free-form message and never the shared number: "[Ada's Kitchen] You started an order for Smart Ear Cleaner (2 items, ₦45,000) and did not finish. Tap Finish my order to finish it, or Stop to get no more messages like this.", with **Finish my order** (the same link) and **Stop**. The line on the form then says "…on WhatsApp or by text or email… On WhatsApp, reply STOP to stop these messages; otherwise stop them from that link." Where Meta approved it as a **marketing** message in the business's account, the line stays as above and a box under it asks "Send that message on WhatsApp instead (reply STOP there to stop)": only a buyer who ticks it gets WhatsApp. When WhatsApp cannot carry it (the template not approved in the business's account, approved there in a category other than utility or marketing or with other words, the owner's choice turned off, past its WhatsApp allowance for a marketing template, refused, or the number is not on WhatsApp) the text goes instead, once; the form names WhatsApp only where it may go there, and a buyer is reached on WhatsApp only when the form they saw named it. The template is sent at most once: when WhatsApp's answer is unclear (a timeout) it counts as sent. A buyer who has stopped the business's marketing on WhatsApp is taken as having pressed Stop, and one past WhatsApp's own limit of marketing messages gets no text either. WhatsApp follow-ups count against the same limits per person as texts. **Stop**, or STOP typed to the business's number, stops its follow-ups to that number. The same limits count across channels. WhatsApp messages count in the plan's WhatsApp messages.
- **The link.** Opening it uses nothing up (a link preview restores nothing): **Finish my order** opens the order form with the package and area chosen, once, within 7 days; the buyer types their details again. A link works only on its own business's page, and one whose form has been taken off the page says so and still works if the form comes back. **Stop these messages** stops every follow-up from the business to that contact. Someone who orders after the message is counted as **Came back**, even on the link's last day (what was kept lasts a day past its link's use).
- **Limits.** One message per contact per form a week; one a day and three a week per contact across every business; 50 a day per form and 100 per business; the plan's `form_followups` a month ([operations](operations.md)). A form whose keeps jump (more than ten times its orders a day), or on which one connection names more than five numbers or emails within the hour, has its follow-ups **held**, with an alert, until the owner releases them; a connection naming more than ten different contacts in keeps is refused.
- **What the owner sees.** **Left without ordering**: this week's left, followed up and came back, and each who left, the product, the package, when, the channel it was followed up by (text, email or WhatsApp) and the contact masked (`… 1234`, `…@example.com`); in the chat, "3 people left your order form today; 2 were followed up". In the phone app the alert opens the same page. Nothing of it reaches the AI builder, a page or a tool; erasing a person erases what was kept of them.

## Your own domain

A business that already owns a domain can serve its page there instead of the preview address ([spec 6.6](spec/storefronts.md#66-addresses-domains-and-sharing)): `adakitchen.ng`, or a part of a domain it uses for something else, such as `shop.example.com`. This is Phase 5, S6. Buying a domain through the domain platform waits for its contract; embedding the page on a website comes later.

1. **Add it** (the editor's **Your own domain**, or `POST /v1/storefront/domains` with `{"domain": "adakitchen.ng"}`). What was typed is tidied to a host name (`https://AdaKitchen.ng/` is `adakitchen.ng`). Refused, as for [embed sites](embed-sites.md#adding-a-site):
   - IP addresses, punycode names and public suffixes themselves (`com.ng`);
   - government and protected names;
   - the platform's own domains: the web app's (`TASKIEM_PUBLIC_URL`) and the public host's (`TASKIEM_PUBLIC_DOMAINS`, so never a preview address).

   A registrable domain brings its `www.` twin with it, and `www.adakitchen.ng` brings `adakitchen.ng`; a subdomain such as `shop.example.com` is just itself. A storefront may have up to 5 domains.
2. **Create the records** the answer lists (`records`), at the company the domain was bought from:

   | Record | Why |
   | --- | --- |
   | TXT `_taskiem-verify.adakitchen.ng` = `taskiem-domain-verify=…` | Proves the business controls the domain. One record covers the domain and its `www.` twin. Keep it: it is checked again |
   | A / AAAA `adakitchen.ng` → the public host's addresses | Sends visitors to the page. A registrable domain cannot be a CNAME; without addresses configured, the answer says to use the DNS provider's ALIAS, ANAME or CNAME flattening to the CNAME target instead |
   | CNAME `www.adakitchen.ng` (or `shop.example.com`) → `pages.<preview domain>` | The same, for a subdomain |

3. **Check it** (`POST /v1/storefront/domains/{id}/verify`). The answer is 409 until the TXT record holds the value; DNS can take a few hours. Once verified the domain serves the page on every replica within 30 seconds, the proxy obtains its certificate the first time it is visited, and the page's address becomes the domain.

**Check now** (`POST /v1/storefront/domains/{id}/check`, no-technical-steps N9) looks each record up and says in plain words which is missing or wrong ("The TXT record named _taskiem-verify is not there yet", "adakitchen.ng points somewhere else (198.51.100.1)…"), with `all_ok` and `proven`; it changes nothing. Each record also has `short`, its name as registrars ask for it (`_taskiem-verify`, `@`, `www`). The web app's **Check now** calls it, then verify once the proof is there, and shows step-by-step guides for Whogohost, Qservers, DomainKing, GoDaddy, Namecheap and any other registrar, with each record's boxes filled in ([owners' guide](guide/own-domain.md)).

Each step needs `storefront.manage` and is audited: `storefront_domain.add`, `storefront_domain.verify`, `storefront_domain.primary`, `storefront_domain.remove`.

**Who gets a domain.** Any number of organisations may add the same domain, each with its own value to publish; the first to prove it serves it. Another can prove it only once the first removes it or it is unverified. Nothing is taken from a page serving it.

**One primary.** The first domain verified is the **primary**; `POST /v1/storefront/domains/{id}/primary` makes another verified domain the primary. While the page is published or closed, every other address of it (the preview address, the `www.` twin, other domains) answers a page view with a **301** to the same path on the primary, kept by browsers for an hour only (`Cache-Control: max-age=3600`), so a domain that later stops serving is not followed for long. Forms being sent (`POST`) and `/embed/` views are served where they are. A draft is not served on any address; a suspended page answers 410 on every address, with no redirect.

**Proven again.** As embed sites are, every 6 hours: a domain whose TXT record no longer holds its value, 4 checks in a row over at least 24 hours, is **unverified**. It stops serving at once (the proxy's `/tls/ask` answers 404 for it), the preview address serves the page again with no redirect, and `storefront_domain.unverified` is audited with the reason by `storefront-domain-checker`. A check that says nothing (a DNS timeout) is not counted. The editor shows the reason; putting the record back and checking again restores it. The owners hear of it on the chat they linked (WhatsApp, else Telegram) and on the alert channels: a `domain_unverified` alert ([alerts](alerts.md)) saying which record to check.

**Removing** a domain (`DELETE /v1/storefront/domains/{id}`) stops it serving at once, within the public host's 30-second cache.

**Links.** The storefront's `url` is its primary domain once verified, else `preview_url`. The web app's links, the QR code and printed card, the page's `og:url` and canonical link, the public host's `/qr.png` and the chat's links all use it. Status links already sent on the preview address keep working: they redirect.

**On the public host** a business's domain is a `public_hosts` row like the preview address, served with the same headers: no cookies, the strict Content-Security-Policy, no framing ([spec 8.3](spec/storefronts.md#83-isolation-from-the-app)). It serves nothing of the web app or the API.

**Operators** set where domains point:

| Variable | |
| --- | --- |
| `TASKIEM_PUBLIC_CNAME` | The name subdomains point at. Default `pages.<first of TASKIEM_PUBLIC_DOMAINS>`, which the preview domain's wildcard record already sends to the public host |
| `TASKIEM_PUBLIC_ADDRESSES` | The public host's IPv4 and IPv6 addresses (comma-separated), for registrable domains' A and AAAA records. Unset, owners are told to use ALIAS or CNAME flattening |

Certificates are issued on demand by the proxy in front of the public host ([public host](public-host.md#setting-it-up)).

## QR code and printable card

The web app shows the storefront's address as a QR code (`GET /v1/storefront/qr`, SVG or PNG) and prints an A6 card with the name, the QR code, the address and the phone, for the stall, the counter or the bag.

The public host serves the same code as `https://<host>/qr.png` on every published storefront's host: a PNG of the page's address (its [own domain](#your-own-domain) once live, else `<slug>.<preview domain>`, whichever of the storefront's hosts is asked), cacheable for an hour, holding nothing but the address. A draft has none. That is the image the chat sends.

## From chat

The owner runs the storefront from WhatsApp or Telegram (spec [5.1](spec/storefronts.md#51-the-owner-sets-up-from-chat) and [6.8](spec/storefronts.md#68-managing-it-from-chat)). Every command needs `storefront.manage`; those that change the catalogue's rows also need `table.edit`. Every change is shown and waits for **yes** (**no** or `cancel` drops it), goes through the same code as the web app's, and is audited with `channel` set to the chat.

| Message | What happens |
| --- | --- |
| `make my page` | With no storefront yet, five questions, one at a time: the business's name, one line of what it sells, the area or address, opening hours, a photo for the top of the page (`skip` leaves any but the name out). Each answer is checked as publishing checks it. Then the draft is saved at the first free address the name gives (`adas-kitchen`, then `adas-kitchen-yaba`, then `adas-kitchen-2`…), a **products** table (`name`, `price` in naira, `photo`, `available`, `stock`) is made in the organisation's Xenibase project and mapped as the catalogue, and Taskiem shows the summary and asks to publish. Where data tables are not available, it says so and the page is saved without a catalogue. On **yes**: the catalogue copy is refreshed, the draft published, and Taskiem sends the link, the QR code image and a status text to paste (`Order from Ada's Kitchen here: https://…`), then offers **Turn on orders?** |
| `turn on orders` (or **yes** to the offer) | The order form's workflow (and the booking form's, when the page has services) is made from its template and published from chat with the same checks as the Forms page and the [one-person approval rule](governance.md#one-person-businesses), the form switched on, and a published page published again. Payment after acceptance when Paystack is connected, otherwise none (paid on collection or delivery), with a link to connect Paystack |
| `my page`, `make my page` (once there is one) | The link, whether it is a draft, published or closed, and today's orders |
| `publish` | Publishes the draft as it is, on **yes** |
| `qr` | The QR code image, its address, and where the printable card is in the web app |
| `add product Jollof rice 2000`, or a photo captioned `Jollof rice ₦2,000` | Prices are read forgivingly (`2000`, `₦2,000`, `N2000`, `2k`, `2.5k`). Shown, then added to the catalogue table on **yes**, the photo stored as an upload is (resized, stripped, moderated: a rejected photo adds nothing) and its id written to the photo column; the copy is refreshed. A storefront without a catalogue gets the products table then. A name already there is refused with a hint to change its price |
| `price <item> <price>`, `hide <item>`, `show <item>`, `stock <item> <n>` | The item is found by name, case-insensitively: the exact name, else the one the words start, else one containing them; when several match, a numbered list to pick from. Shown old to new, then written by row id on **yes** to the mapped columns (an owner's own table keeps its own column names; a mapping without the column is refused), and the copy refreshed. `hide` marks the item unavailable. Where Taskiem keeps the shop's [stock](stock.md), `stock` is a count: a movement setting the stock |
| `hours mon-sat 8-6` | Opening hours, read forgivingly: `mon-sat 8-6`, `daily 9am-9pm`, `weekdays 8:30-17:30, weekends 2-6`, `mon-fri 9-1 2-6`, `mon-sat 8-6, closed sunday`, `open 24 hours`. Times without am or pm are a day's opening (`8-6` is 08:00 to 18:00). Saved in the draft, and a published page is published again |
| `add service Haircut 30 2000` | The name, the minutes (`30`, `45min`, `1h`) and the price. A storefront without a services table gets a **services** table (`name`, `price`, `duration_minutes`, `capacity`), mapped for [bookings](#bookings) with the availability kept; the service is added, the copies refreshed and a published page published again. Customers book it once the booking form is on |
| `close shop`, `close shop back on monday`, `close shop today` | [Close](#editing-and-publishing) with that message (or the default one). `close shop today` closes with "Closed today. We open again tomorrow." and reopens by itself at 06:00 Lagos time the next day (the scheduler's reopener; audited as `storefront.reopen`), which the confirmation says |
| `open shop` | Reopen |
| `orders` | The ten newest open orders, questions and call-backs: reference, items (or the service and time), total, status in words, the customer masked |
| `order AK-7QX4KD` | One order, the customer masked |
| `order AK-7QX4KD ready` | For an accepted or paid order: texts the customer that it is ready (by SMS, and email when they gave one), and leaves its status: it is not done until it is collected |
| `order AK-7QX4KD delivered` (or `collected`, `done`) | Completes it, as the order workflow's "mark it delivered or collected" step does. A run still waiting on that step finds it completed |
| `order AK-7QX4KD to Musa`, `release AK-7QX4KD`, `deliveries`, `turn on deliveries` | A business's own riders ([dispatch](dispatch.md#in-chat)) |

### Fronts from chat

[Fronts](#fronts) from WhatsApp or Telegram ([plan](spec/fronts.md#135-as-built-f4)), with the same permissions, confirmations and audit as the commands above, and through the same code as the Fronts tab. The storefront's other commands keep their meaning for the home page.

| Message | What happens |
| --- | --- |
| `fronts` | Each front: its name, kind, on or off, its address, how many items it has and how many of its forms are on |
| `add front Snacks` | The kind asked as a numbered list (Shop, Food, Hire, Spaces, Tickets, Classes, Quotes, Questions, Call-backs, Custom), each with its line; the number or the kind's word answers it. Then the front is shown (its list, its forms, that it starts off) and made on **yes**, its table made too (`table.edit`). The reply says what to add first and how to turn its form and the front on |
| `add food front Snacks`, `add questions front Ask us`, `add hire front Tools`, `add spaces front Halls`, `add tickets front Concerts`, `add class front Courses`, `add quotes front Tailoring` | The kind named: no question (`rental`, `hall`, `venue`, `event` and `course` name Hire, Spaces, Tickets and Classes too) |
| `front Snacks on`, `front Snacks off` | Turns a front on or off on **yes**; a published page is published again with its checks. Its items and orders stay when it is off. The home page is always on (`close shop` stops orders) |
| `add dish Jollof rice 2500` | To the Food front when there is one; otherwise name it with `to <front>`. Shown, then added to the front's own table on **yes** |
| `add item Chin chin 500 to Snacks`, `add product … to Snacks`, a photo captioned `Chin chin 500 to Snacks` | To that front's own table. Without `to <front>`, `add product` goes to the home page's catalogue, as before |
| `price`, `hide`, `show`, `sold out <item>` | Once other fronts have items, the item is found on any list; when the name is on more than one, the numbered pick names each one's front (`Puff puff (Snacks)`). `sold out` hides the item until `show`. Only the home page's catalogue keeps [stock](stock.md), so `stock` for another front's item says so |
| `turn on orders for Snacks`, `turn on questions for Ask us`, `turn on call-backs for …` | The front's own form: its workflow made from its kind's template, naming the form by id, and published from chat with the Forms page's checks (or kept, when one is deployed for it already); the form switched on and a published page published again |
| `turn on hire for Tools`, `turn on bookings for Halls`, `turn on tickets for Concerts`, `turn on enrolment for Courses` | A Hire, Spaces, Tickets or Classes front's form, the same way. An item added from chat starts with a count of one (one canopy, one ticket, one place): change it in its table |
| `quotes` | The quote requests waiting for a price, with what each asks and by when |
| `quote AK-7QX4KD 45000` | Sends a quote request its price (`45k` and `₦45,000` work too), once. The customer gets it with a link to accept or decline it |
| `check in AK-7QX4KD-2` | Lets a ticket in at the door, once; a second time says when it went in, and a refunded or cancelled order's tickets are refused |
| `tickets left`, `places left` | Each event's tickets left and checked in, or each class's places left |
| `turn on deliveries for Snacks` | The front's order form's workflow made from `dispatch-orders` in place of its plain one ([dispatch](dispatch.md#in-chat)); the home page's order form keeps its own |
| `orders Snacks` | That front's open orders; `orders` names each order's front when there is more than one |
| `sell Ear cleaner on a page`, `add a page for Ear cleaner`, with packages after it: `… 1 for 25000, 2 for 45k, 3 for 65k` | A [One product](#one-product) page for a product of the catalogue (one package of one at its price when none are typed): shown with its packages and address, then on **yes** the front and its order form are made, its workflow published from `storefront-one-product` with the Forms page's checks (or asked for under the approval rule, when the page stays off until it is published), the form and the front turned on and the page published again. Needs `workflow.edit` and `workflow.publish`, and the Orders area on. A product with a page already says where it is |

`fronts`, `add front`, switching a front on or off, `orders <front>` and `add a page for <product>` (`make page for` in Pidgin, `yi shafi don` in Hausa, `ṣe ojú-ìwé fún` in Yoruba, `mee peeji maka` in Igbo) have words in every language that is on (`make new front Snacks`, `orders for Snacks` in Pidgin; `fi front kún` and `tan front` in Yoruba; `ƙara front` and `kunna front` in Hausa; `tinye front` and `gbanyụọ front` in Igbo; drafts until reviewed). `add dish`, `sold out` and `turn on … for` are typed in English in every language, as `add product` is.

Photos are fetched from the chat (WhatsApp's media API, Telegram's `getFile`), at most 10 MB, held in memory only. A photo sent while something else is being answered is refused.

The commands work in the organisation's languages too (word lists in `engine/lang/intents`, drafts until reviewed): `àwọn àṣẹ mi` (orders) in Yoruba, `rufe shagona` (close shop) in Hausa, `mepee ụlọ ahịa m` (open shop) in Igbo, `wetin people order` in Pidgin, and `ti ṣetán AK-7QX4KD` (ready). Changing the hours or adding a service from chat republishes the page; when the draft held other changes not yet published, the reply says they went live too.

Customers' texts are in the business's language (its default chat language, Settings > Languages): the order and booking templates name Taskiem's customer messages (`notify_customer` with `say`, such as `order_confirmed_pickup`), and "your order is ready" from chat is the same.

## API

| Endpoint | |
| --- | --- |
| `GET /v1/storefront`, `PUT /v1/storefront` | The storefront and its draft |
| `POST /v1/storefront/publish`, `/close`, `/reopen` | Publish the draft; close and reopen |
| `GET /v1/storefront/catalogue`, `POST /v1/storefront/catalogue/refresh` | The catalogue copy, and refreshing it |
| `POST /v1/storefront/media` | Store a logo, cover or photo (the image as the body) |
| `GET /v1/settings/brand`, `PUT /v1/settings/brand` | The business's [look](#look): `theme`, `color`, `logo` and `cover` (media ids) |
| `POST /v1/settings/brand/preview` | The addresses of the public pages drawn in a look not yet saved, for an hour |
| `POST /v1/storefront/catalogue/rows/{row}/photo` | Store a photo and set it on a row |
| `GET /v1/storefront/qr` | The address as a QR code |
| `GET /v1/storefront/domains`, `POST /v1/storefront/domains` | The business's [own domains](#your-own-domain), and adding one |
| `POST /v1/storefront/domains/{id}/verify`, `/primary`, `DELETE /v1/storefront/domains/{id}` | Checking a domain's TXT record, making it the primary, removing it |
| `GET /v1/storefront/actions`, `PUT /v1/storefront/actions/{kind}` | The forms and their settings (an order form's `notice`, the line above its button) |
| `POST /v1/storefront/fronts` with `kind: one-product`, `item` and `packages`; `PATCH /v1/storefront/fronts/{id}` with `settings` | A [One product](#one-product) front from a product of the catalogue (refused, naming the area, while Storefront or Orders is off, and with 409 "make your page first" before there is a page, as every kind is), and its promise line, chips and stock line; a front's `settings` and `sells` say them back |
| `POST /v1/storefront/fronts/{id}/actions` with `kind: order` and `sells`, `PUT /v1/storefront/actions/{id}/sells`, `GET /v1/storefront/fronts/{id}/sellable` | An order form selling a product in packages (or a basket of some items): adding one, changing what it sells (answering `warnings`), the products it can sell |
| `GET /v1/storefront/embed?action=<id>` | One order form's code for a website: `frame` with `script`, or `plain` |
| `GET /v1/storefront/orders`, `GET /v1/storefront/orders/{reference}` | Orders, questions, call-backs and bookings; `?reveal=true` with `pii.reveal`. One order comes with the money matched to it (`payments`; undone with `POST /v1/money/order-payments/{id}/undo`, [matching](matching.md)) |
| `PUT /v1/storefront/bookings` | The services table, its mapping and when bookings are taken |
| `GET /v1/storefront/services` | The services copy and the availability in effect |
| `GET /v1/storefront/bookings?from=&to=` | The bookings holding their time (Lagos dates; today and the next 30 days by default) |
| `POST /v1/storefront/bookings/{reference}/cancel`, `/move` | The owner's changes (`move` takes `starts_at`) |
| `POST /v1/storefront/orders/{reference}/refund` | The owner's refund of a paid order or booking that is refund due |
| `GET /v1/storefront/image?src=` | One of the storefront's photos, for the web app, whose Content-Security-Policy allows images from its own origin only. Only the organisation's own public storefront images are fetched (its project host, its images path), through the egress guard |

`preview_url` is where the **published** version serves on the preview domain: a slug changed in the draft serves once published (`published_slug`). `url` is the page's address to share: its primary [own domain](#your-own-domain) once verified (`domain`), else `preview_url`. The OpenAPI document has the shapes.
