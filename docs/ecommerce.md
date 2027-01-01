# E-commerce

For a business that sells from order forms and is paid on delivery, with people who call each buyer to confirm before anything is sent. The plan is [the e-commerce spec](spec/ecommerce.md) and the decisions are in [0075](decisions/0075-ecommerce-area.md). This page says what is built; today that is the **order desk**.

## Turning it on

E-commerce is one of the [parts of Taskiem a business uses](guide/what-your-business-uses.md), off until an owner turns it on in **Settings → What your business uses**. It needs the online shop, orders, stock and money, and turns them on with it. Turning it off hides the desk and refuses its API; nothing is deleted, and turning it on again brings everything back.

Turning it on changes no order form. A form's orders go to the desk only when you put that form on it.

## The people

| Role | What they can do |
| --- | --- |
| **Sales person** (`sales`) | Answer the orders given to them. Their session shows the desk and nothing else: not your other orders, not your customers as a list, not costs or reports. The server refuses everything else, it is not only hidden. |
| **Desk manager** (offered when you turn the area on, on every plan; if you left it out, add it later under Settings > What your business uses) | See every order on the desk, give an order to somebody else, answer any order. |
| Owner and admin | Everything a desk manager can, and putting forms on the desk. |
| Operator | Answer orders given to them, beside their other work. |

Add a sales person as you add any member, with the role **Sales person**.

## Putting a form on the desk

On the **Desk** page, an owner chooses **Use the order desk** beside an order form (the home page's, or any page's own). The form's workflow is then made from the template *Orders confirmed by your sales people, delivered by your agents* (`ecommerce-order`) and published in place of the one it had:

1. Each new order is **given to one sales person**: the one holding the fewest unanswered orders. Where your sales people clock in, someone clocked out is given nothing.
2. That person is told in their own chat (WhatsApp, Telegram, or the Taskiem chat), with what was ordered and the buyer's name and number, and calls. A sales person who has linked no chat sees the order on their desk instead; their session cannot open the Taskiem chat.
3. They give one of four answers, from the chat, the web or the app:

| Answer | What happens |
| --- | --- |
| **Confirmed** | The order is accepted, exactly as your own Accept does: the customer is told, payment is asked for where the form takes it, and an order for delivery is offered to your riders. |
| **Not reached** | The order is kept and brought back to them after an hour, then after three hours, then the next morning. After the first, the buyer gets one message saying you tried to call. The fourth time, asked first, the order lapses as *never reached* and is declined. |
| **Not now** | The buyer wants it on a later day (tomorrow to ten days on, and no later than eleven days after the order came). The order is kept and brought back that morning. |
| **Cancelled** | With a reason: changed their mind, the price, ordered by mistake, wrong number, bought elsewhere already, or a fake order. The order is declined, and the customer is told. |

4. An order its holder has not opened in thirty minutes, between 8 in the morning and 8 at night, **passes to the next person**, and your desk managers are told. It passes once round your people, then stays for a manager to give by hand.
5. An order nobody answers in three days (from when it was made, or last brought back) lapses and is declined. Whatever else, an order still unanswered fourteen days after it came lapses.
6. An order that arrives when nobody can take it waits on the desk, and is given as soon as someone can (a sales person is added, or clocks in).
7. An order held by someone who may no longer work the desk (they left, or their role changed) is given to the next person, opened or not, and your desk managers are told.

If the form starts a workflow you made yourself, you are asked before it is replaced. A form on the desk offers its orders to your riders itself: Deliveries shows as on, and turning deliveries on leaves the form on the desk.

## When a delivery cannot be made

Beside **Delivered**, a rider has **Could not deliver** (not once they have taken the cash), and says why: the buyer could not be reached, nobody was at the address, the buyer had no money, refused the goods, wants another day, or the address was wrong. A rider who is a business on Taskiem has it on the order in their own Taskiem too, on the web and in the app.

The order comes back to the sales person who confirmed it, in their chat and under **Could not deliver** on the desk. They choose:

- **Try again**: it is offered to the rider again, now or on the morning of a day they pick.
- **Close it**: the order is cancelled.

A buyer whose order is kept for a day is told the day. A first failure nobody answers for a day is told once more to its sales person and to the managers. After two failed deliveries only a desk manager can send it out again, and the managers are told. With no word for a day, the desk closes it. A closed order whose cancel did not go through is cancelled by the desk later. If a delivery kept for a day cannot be offered to a rider when the day comes, it comes back to its sales person to try again or close.

## Agents: riders who hold your stock

A delivery agent is one of your riders who keeps some of your stock and delivers from it, in Kano or Port Harcourt while you are in Lagos. Nothing here changes for a business whose riders hold nothing.

**Your stock count stays one number.** Of it, Taskiem keeps how much each rider holds and how much is on the way to one. What is on your own shelf is the count less both.

On the **Agents** page a desk manager:

- **Sends stock** to a rider, with the carrier and waybill number if there is one. It leaves your shelf and is **on the way** until it arrives. The rider gets a card in their chat with **It arrived** and **Not all came**.
- Records an arrival for a rider who is not on chat, or after **Not all came**: you say how many arrived, and the rest is recorded as a stock loss, on the item and against that rider.
- **Counts** what a rider holds. Fewer than was thought is a loss against them and comes off the item's count; the rider is told of a loss. More is refused: stock reaches a rider by being sent.
- **Takes stock back** to the shelf. A rider who still holds stock, or has some on its way, cannot be retired.

**Who an order goes to.** Where a rider covering the order's area holds some of what it takes, the order is offered only to one who holds all of it. If none holds enough, the order waits and you are told who is short, so you can send stock or name a rider yourself. It is not offered by itself when the stock arrives. Where no rider in the area holds any of it, the goods come from your shelf and riders are offered the order in turn as before.

**Delivered** by a rider who holds the goods lowers what they hold. An order closed after a failed delivery moves nothing: the goods are still with the rider.

## Riders' money: what each owes and sends back

A rider who takes cash at the door owes it to you until they send it back. On the **Agents** page each rider's row says what they owe now, and **Money** opens their statement.

- **Keeps their delivery fee from the cash.** Tick this for a rider who takes their fee out of what they collect and sends you the rest, as most agents in other states do. From then on each order's cash owes you the cash less their fee, and that fee is not paid to them again. Left unticked, they owe all the cash and you pay their fee as before. Changing it does not change deliveries already made.
- **One transfer for many orders.** When a rider sends one transfer for several orders, their statement lists the transfers you received in the last two weeks that are not counted for anything yet and are no more than they owe, with the one for just what they owe first. **Count this transfer** counts all of it against their orders, oldest first, and it cannot be counted again. Transfers reach your records from your payment provider, a bank statement you upload, or by hand under Money.
- **Cash handed in** is recorded with its amount. More than they owe is refused.
- **Cash with riders.** The top of Agents says what riders sent back today (cash handed in and transfers counted) and what is still with them. Each rider's row splits what they hold by how long they have had it: under a day, 1 to 3 days, over 3 days.
- **Cash held too long.** When a rider has held cash for more than 2 days, you get a notice in Taskiem and in your chat, once; again only if they come back under it and pass it anew. **Change** sets the days, from 1 to 30.
- **The statement** covers the last 7, 30 or 90 days: how many they delivered and could not deliver, the cash they collected, the fees they kept, the fees you owe them, what they sent back, what they still owe and for how many orders, and your stock with them. **Send to their chat** sends it to the rider in their language.

## Profit: what the desk made

The **Profit** page is for the last 7, 30 or 90 days. It says how many orders came, were confirmed and were delivered, and for the orders delivered:

| Figure | From |
| --- | --- |
| Sales | What buyers paid. An order delivered and not paid for counts nothing |
| Goods | What was delivered, at the cost price Stock has for each item |
| Delivery | The riders' fees, whether you pay them or they keep them from the cash |
| Adverts | What you entered as spent on your sources |
| Sales people | What they earned (below) |
| **Made** | Sales less the rest |

It shows them in total and **by product, by sales person, by area, by rider, by source and by discount code**. Beside them: the **first call** (how long an order waited for its sales person to open or answer it) and the time to **confirm**, each the middle of the orders and counting only 8am to 8pm; the **average order** (sales over orders delivered); each rider's time from taking a delivery to delivering it; how many of a product's orders took the form's extra and what it added; and for each code, its orders, what came off and how many were delivered. The Desk shows a manager the first call beside the confirmation rate, and each code's last 30 days. A time with nothing behind it is not shown. A product's row has its sales and goods only. If a delivered order took goods with no cost price, the page says so: give each item its cost price under Stock.

**What sales people earn.** Set an amount for each order, or a percent of what the buyer paid, for everyone or for one person (a person's own rule wins). It is earned only on an order that was **delivered and paid for**, never on one that was only confirmed. Profit shows what each earned; paying it is yours to do. A sales person sees their own last 30 days on their desk: their orders, confirmed, delivered, and what they earned.

**Where buyers come from.** Add a source for each advert or marketer ("Facebook December", "Tunde"). Each gets a word and a link to each of your forms that carries it (`?src=facebook-dec`); an order made through the link is counted under the source. A source can be renamed; its word and its orders stay. Enter what you spent on a source for a day, or for a whole month (a period then counts the month's amount by the share of its days in it). Nothing is read from an advertising account.

**From visit to delivered.** Profit shows, for each order form on the desk and for each source, how many times the form was opened, how many orders came, and how many of those are confirmed and delivered now, with the share at each step ("of visits, ordered"). A visit is counted on Taskiem's server each time a person's phone or computer opens the form's page from its link: no cookie, no pixel, no script, and nothing about the visitor is kept, only the total for the form, the link's word and the day. Someone who opens the form twice counts twice. Robots and the apps that fetch a link to show its preview (WhatsApp, Facebook, X, Slack, Telegram) are not counted. Orders from other tools never opened a form and are left out. Visits are counted from the day this came to your account; before then the section says so. A desk manager sees it.

Cost, profit, commission rules and spending are for people who may see your business's money, and so is removing a source, which takes its spending with it. A desk manager who may not sees the counts and the sales, and can add sources.

**The morning briefing.** With E-commerce on, the morning's summary comes at 7am (Lagos) instead of 8am, with a few lines at its top, each left out when it has nothing to say:

> *Orders yesterday:* 48 orders · 31 confirmed (65%) · 27 delivered · ₦1.18M sales · ₦412k made
> *Adverts:* ₦95k spent · ₦3,500 per delivered order · Instagram lost ₦12k
> *Desk:* 6 still to call · slowest first call: Tunde (2h 10m)
> *Riders:* ₦310k cash out · Musa holding ₦84k for 4 days

On Mondays the same lines are for last week, Monday to Sunday, each figure with its change on the week before ("48 orders (+12%)"), with two more: your best and lowest sales person (by how many of their orders were delivered, among those given at least 10 orders) and your best and worst source (by what each made for every ₦1 spent on its adverts). Owners get all of it; a desk manager who may not see your money gets it without sales, made, adverts and cash; a sales person gets only their own line: the orders given to them, confirmed, delivered and what they earned. Someone who turns the daily summary off under Settings > Notifications gets neither; a sales person, who has no Settings, turns it off on their desk.

## More on an order form

On the **Desk**, each order form has **More on this form**:

- **An extra.** One more product offered as a tick box under the form's packages (so only on a form that sells in packages), at a price you set for it there ("Add the carrying case for ₦3,000"). Ticked, it is a line of the order, priced by Taskiem from your published form, and taken from stock as any line is. A form offers one.
- **Discount codes.** Tick **Ask buyers for a discount code** and the form shows **Have a code?**. You make codes under **Discount codes** on the Desk: a word, a percent or an amount off, a last day and how many orders may use it, all but the word changed with **Change**. A code comes off the goods, never the delivery fee. One that is unknown, off, past its day or used up is refused when the form is sent, and the buyer keeps what they typed. If its last use went to another order in the moment between, the order is kept without it and the buyer is asked to accept the full price, as for a price that changed. An order that did not go ahead gives its use back. A code can be tied to one of your sources, so a marketer's code counts their orders.
- **A commitment fee.** For a form whose buyers may pay at the door: an amount a buyer who chooses to pay on delivery pays when ordering. The order waits for it, reaches your desk once it is paid, and the rider takes the rest at the door. It is off unless you set it, because it lowers how many people order, and it needs a business that may take payment when ordering.

Saving publishes your page again, so buyers see the change at once.

## Orders from other tools

If you sell on WooCommerce, or keep orders in a sheet, send them to your desk. Such an order is kept as the other tool has it: its items and prices are the other tool's and are not checked against your catalogue, so it moves no stock here. It joins one of your order forms and follows it: onto the desk, to a sales person, then to a rider.

**A link for a tool.** Under **Orders from other tools**, **Add a link for a tool** gives you an address and a secret, shown once.

- *WooCommerce:* in WooCommerce open **Settings → Advanced → Webhooks**, add two webhooks, one with the topic **Order created** and one with **Order updated**, each with the address as its **Delivery URL** and the secret as its **Secret**. Taskiem takes orders that are *processing* or *on hold*. One still waiting for an online payment is left, and comes with Order updated once it is paid, which is why both are needed. An old order that is already *completed* when Taskiem first hears of it (you edited it) is left, as it needs no call. An order sent many times to one webhook is still one order; two shops, each with its own webhook, may both have an order 1234, and each is its own. The order's total is the shop's own: tax and other charges the shop added are a line of their own, and a coupon's discount comes off. An order Taskiem cannot take (a phone number that is not a Nigerian mobile, no name) is answered with the reason and left, and those who manage the desk are told. An order WooCommerce says is paid is kept as paid, also when it says so after the order was taken; any other is paid on delivery. One cancelled or refunded in the shop after it was taken goes on here until you cancel it: those who manage the desk are told.
- *Another tool:* `POST` the address with JSON `{"ref", "name", "phone", "address", "area", "note", "paid", "delivery_kobo", "lines": [{"name", "quantity", "price_kobo"}]}` and the header `X-Taskiem-Signature: sha256=<hex>`, the body's HMAC-SHA256 made with the secret. The window that shows the secret has these words to copy.

A delivery is trusted by its signature alone. The same order sent twice is one order.

**A file.** **Bring in a file** takes a CSV, one order a row, up to 500 rows; rows with the same `ref` and phone are one order of several items. Its columns may be parted by commas, semicolons or tabs. Its first row names the columns: `name`, `phone`, `item`, `quantity` and `price` are needed; `address`, `area`, `delivery`, `paid` (yes or no), `ref` and `note` may be given. Prices are in naira. Rows that cannot be read are listed with why, and the rest go ahead. The same file again brings nothing in twice.

## Orders held before a person's time is spent

An order is never refused for these; it is marked, and shown below the others.

| Mark | When | What happens |
| --- | --- | --- |
| **The same order again** | The same phone ordered the same thing from you in the last day, and that order is still unanswered | Both go to the same sales person. Confirming one closes the other, and the buyer is told it was the same order. A manager can say they are two orders, and then neither closes the other. |
| **Blocked** | The phone is on your blocked list | The order is taken and given to nobody; the form tells the buyer nothing. A manager sees it under **Held** and lets it through. If nobody does in three days it lapses like any unanswered order, and the buyer is then told it was declined. |
| **Not taken before** | Two or more of the phone's orders ended as never reached, fake, or closed after being refused at the door | The order is given as usual, and its card says how many were not taken. |

### The blocked list

A desk manager blocks a number from any order (**Block this number**), or by typing it under **Blocked numbers** on the Desk page. The list is your own and is never shared with another business. It keeps no number: each entry is a keyed hash, shown as the order it was blocked from, or the note typed with it, and when. Take an entry off the list at any time.

## What a sales person sees

Only the orders given to them, in two lists: **To call**, and **To call back** for those put aside. The list shows what was ordered, the total, where it goes and where the buyer came from, never a phone number. The buyer's details show when an order is opened or its card is sent to their chat, and the first time each person is shown an order's details is in your audit log.

A sales person links their own WhatsApp or Telegram from the desk (**Get your orders in your chat**). On WhatsApp the card has Confirmed, Not reached and More; More leads to Not now and Cancelled.

A manager sees every order with who holds it, and can give an unanswered order to another person or take it back.

## In the phone app

A sales person who signs in to the app has the desk and nothing else: their orders to call and to call back, and each order's page with the buyer, a tap to call, and the four answers.

## Where a buyer came from

Add `?src=` and a short word to an order form's link, a different word for each place you share it: `…/a/order?src=ig-ad1`, `…/a/order?src=whatsapp-status`. The word is kept on the order and shown on the desk. It is your own word on your own link: no pixel, no cookie, nothing sent to an advertising company. Visits to the form are counted under the word as totals only (Profit's **From visit to delivered**). Lower-case letters, digits, `-` and `_`, forty at most; anything else is ignored.

## In workflows

- `desk@1 give` gives an order (`reference`) to a sales person, or to a named one (`to`). It answers `given` with the person, `nobody` when no one works the desk, or the answer the order already has.
- The signal `desk.answered` arrives when the order's wait ends, with `reference`, `status` (`confirmed` or `cancelled`), `reason` (a person's reason, or `never_reached` or `unanswered` when it lapsed) and `by`. Not reached and Not now do not end the wait.
- An order's `trigger.body.source` is its source word, when it has one.

## The API

`/v1/desk/*` in the [API reference](sdk.md): the orders, one order with its buyer, the answer, giving an order, the people, the forms, and under `/v1/desk/agents` riders' stock, statements and money sent back; `/v1/desk/profit`, `/v1/desk/commission` and `/v1/desk/sources` for what the desk made; `/v1/desk/codes`, `/v1/desk/forms/more`, `/v1/desk/inbound`, `/v1/desk/orders/import` and the address another tool sends to, `/v1/in/orders/{id}`. `GET /v1/me` says `sales_only` for a sales person's session.

## Not yet

Giving a form's orders to named people, correcting the address or package while confirming, a manager's say above an amount, asking a rider to count their own stock in chat, sending stock by a chat command, a rider's statement sent on a day you choose, paying a rider for a delivery that could not be made, adding commission to a month's payroll, a QR code for a source's link, and Profit in the phone app are not built yet. An offer of one more thing on the status page after ordering, a commitment fee asked only of held orders, choosing the products a code is for on the web (the API takes them), and matching another tool's items to your stock are not built yet.
