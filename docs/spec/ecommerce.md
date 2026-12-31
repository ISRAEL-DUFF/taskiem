# E-commerce: an area for businesses that sell by order form and deliver across states

Status: **decided 7 December 2026: the founder took every recommendation of §14** ([decision 0075](../decisions/0075-ecommerce-area.md)); **E0 being built**. Written 7 December 2026 at the founder's ask ("just as we have the school area today, I want to have an e-commerce area too, challenging existing systems such as Sniper"), and read against the code the same day (§3). §14 lists what the founder has to decide, each with a recommendation. Builds on [forms that sell](forms-that-sell.md) (built, L0 to L4), [storefronts](../storefronts.md) and [fronts](fronts.md) ([0059](../decisions/0059-fronts.md)), [dispatch](../dispatch.md) ([0055](../decisions/0055-dispatch-with-own-riders.md), [0065](../decisions/0065-riders-are-organisations.md)), [stock](../stock.md) ([0057](../decisions/0057-stock-by-chat.md), [0070](../decisions/0070-stock-apart-from-products.md)), [the money log](../money-log.md) and [matching](../matching.md), [staff and their tasks](chat-five-more-flows.md), [business areas](business-areas.md) and [Schools](../schools.md), whose shape as an area this one follows.

**What Taskiem is for** ([0068, amendment](../decisions/0068-taskiem-for-everyone.md#amendment-2026-11-19-what-taskiem-is-for)): this plan is weighed by the work it takes off a seller. A pay-on-delivery business today runs on a form tool, a spreadsheet of orders, WhatsApp groups with its sales people and its delivery agents, and a notebook of who holds which stock and whose cash. After this plan an order travels from the form to the bank in one place, and each person in the chain does their part from their own chat.

## 1. Summary

A Nigerian e-commerce business of this kind sells a few products from landing pages. A buyer fills an order form and pays when the goods arrive. Between the form and the money there is a chain of people, and most of the work and most of the loss is in that chain:

1. A **sales person** calls or messages the buyer to confirm the order is real and still wanted.
2. A **delivery agent**, often in another state and holding the seller's stock, takes the goods to the buyer.
3. The agent collects the money and **sends it back**, less their fee.
4. The seller works out what was made after the goods, the delivery, the adverts and the sales people's pay.

Taskiem has both ends of this chain. The form that sells and its follow-ups are built ([forms that sell](forms-that-sell.md)). Riders, paying at the door, the cash a rider owes, stock, the money log and matching are built. It does not have the middle: nobody is given an order to confirm, an order has no outcome but delivered, stock is counted in one place, and no report says what a product, a sales person, a state or an advert made.

This plan adds an area, **E-commerce**, turned on by a business as Schools is. It adds five things, each on parts that exist:

| # | What | Built on |
| --- | --- | --- |
| 1 | **The order desk**: each order is given to a sales person, who confirms it with the buyer, from the web, the app or their own WhatsApp | Storefront orders, staff, tasks, the order's approval |
| 2 | **Outcomes and fake orders**: why an order was not confirmed, why a delivery failed, what came back; repeated and blocked numbers held | Orders, dispatch, the forms' guards |
| 3 | **Stock with agents**: what each delivery agent holds, sent to them and delivered from it | Stock movements, riders |
| 4 | **Remittance**: what each agent collected, kept as a fee and sent back, checked against the bank | The cash a rider owes, matching |
| 5 | **What it made**: profit by product, sales person, state, agent and where the buyer came from; the sales people's commission | The money log, stock's cost price, money reports |

And three smaller things for the form itself: an **extra offered on the form**, a **discount code**, and a **commitment fee** paid when ordering (§9).

## 2. Words used here

| Word | Meaning |
| --- | --- |
| **The area** | E-commerce, a switch of a business as Schools is. Its key is `ecommerce` |
| **Order form** | An action of a front that sells ([forms that sell](forms-that-sell.md) §5): the form on a One product page or on the seller's own site |
| **The desk** | The list of orders waiting for a person to confirm them with the buyer |
| **Sales person** | A member of staff who confirms orders. The trade's word is "closer"; the app says **sales person** |
| **Confirm** | The buyer said, to a person, that they want the order and where and when to bring it. In the order's own statuses this is `accepted` |
| **Agent** | A delivery agent: a rider or a rider's business ([0065](../decisions/0065-riders-are-organisations.md)) who holds some of the seller's stock and delivers from it. A rider with stock |
| **Remittance** | Money an agent collected from buyers and sent to the seller |
| **Source** | Where a buyer came from: an advert, a marketer, a page. A word the seller's own link carries |

## 3. Where we are

Read against the code on 7 December 2026, at the head of the forms-that-sell branch.

| Part | State | Where |
| --- | --- | --- |
| An order form with products, packages, delivery areas and fees, paid at the door | Built | `engine/storefront/packages.go`, `engine/publicweb/packages.go` |
| One product page; the form on the seller's own site | Built | `engine/storefront/oneproduct.go`, `form-embed.js` |
| A form left half-filled followed up by text, email or WhatsApp | Built | `engine/forms/left.go` |
| Guards on a form: one-time token, honeypot, time taken, limits by address and form | Built | `engine/formguard` |
| An order's statuses: received, awaiting payment, paid, accepted, with a rider, on the way, at the door, completed, declined, expired, cancelled, refund due, refunded | Built | [storefronts](../storefronts.md#orders-in-the-web-app) |
| Who accepts an order | **The owner**, by an approval in chat or Approvals. No order is given to one person, and nobody else is asked | The order workflow's approval step |
| Riders: offered by rotation, Accept and Can't, Picked up, Arrived, Delivered, a photo as proof, quiet riders raised | Built | `engine/riders`, `engine/dispatch` |
| A delivery that did not happen | **Not built.** A rider can only deliver or be taken off the order; there is no "could not deliver" and no reason | [dispatch](../dispatch.md#the-delivery) |
| Paying at the door by a one-time account number, or cash the rider then owes | Built | [dispatch](../dispatch.md#paying-at-the-door) |
| A rider's transfer naming the order counted against what they owe; cash owed over a limit raised as a leak | Built | `engine/matching`, `engine/leaks` |
| Stock: a count per item, every change a movement, cost price, low stock, suppliers and purchase orders | Built | `engine/stock` |
| Stock in more than one place | **Not built.** One count per item | `engine/stock` |
| Staff added by phone, profiles with pay, clocking in, tasks from WhatsApp, a page per person with the orders they worked | Built | `api/staff*.go`, `engine/tasks` |
| Part payments on an order, with a deposit | Built | [storefronts](../storefronts.md#part-payments) |
| Money in and out by day and month; exports | Built | [money reports](../money-reports.md) |
| Profit, by anything | **Not built.** Cost price is kept on stock; nothing sets it against sales | none |
| Where a buyer came from | **Not built**, and [forms that sell](forms-that-sell.md) §14 says "not tracking" | none |
| A discount code; an extra offered on the form | **Not built** | none |
| Areas a business turns on, refused by the server when off | Built for six areas | `engine/areas` |

## 4. The case: Sniper

Sniper (sniper.ng) is the tool this area is measured against. From its own site on 6 December 2026: it is for "eCommerce brands, direct-response marketers and cash-on-delivery merchants"; ₦12,000 a month for 5 products, 5 forms and 5 users, ₦15,000 for unlimited, 7 days free. What it lists, and where this plan stands on each:

| Sniper lists | This plan |
| --- | --- |
| Order forms embedded on the seller's site, with delivery fee, combos and variations | Built already (forms that sell) |
| Cart abandonment that captures the name and phone as typed | Built already, with a consent line and limits Sniper does not describe |
| Orders shared equally among sales reps, with notifications and follow-up reminders | §5 |
| Fake-order detection, blocked numbers, duplicate orders, banned addresses | §6 |
| Stock in a warehouse, a branch or with agents | §7 |
| Cash collected by agents and remittances reconciled | §8, on matching that reads the bank itself |
| Profit by product, sales rep, state and marketer; staff earnings | §10 |
| Order bumps, upsells, coupon codes, commitment fees | §9 |
| Pixels and conversion API; advert return | §11, as a decision (§14, 6) |
| Payroll, income statement, balance sheet | Payroll is built, on Payrolla. Accounts are not this plan's (§16) |
| WhatsApp, SMS and email automation | Built: every step of a workflow, and the chat itself |

Where Taskiem can be better, not only level:

- **Each person works from their own chat.** A sales person gets the order in WhatsApp with the buyer's number, and answers there. An agent already does.
- **The bank is read, not typed.** An agent's transfer is matched to the orders it pays. Sniper's remittance is entered by hand against an account.
- **The buyer can be someone on Taskiem**, with a chat where the order, its delivery and its receipt sit ([Taskiem for everyone](taskiem-for-everyone.md)).
- **It is not a closed product.** The chain is a workflow the business can change, with the money rules kept out of reach of its steps ([business areas](business-areas.md) §2).

## 5. The order desk

### 5.1 An order is given to a person

With the area on, an order from an order form is not sent to the owner to accept. It goes to **the desk** and is given to one sales person:

- **By rotation** among the sales people who are clocked in, or all of them where the business does not use clocking in: the one holding the fewest open orders, then the one given an order longest ago. This is the riders' rotation with other people in it.
- **By the form or the product**, where the owner has said a form's orders go to named people.
- **By the owner or a desk manager**, who may give any order to anyone, or take it back.

An order nobody has opened within the business's time (30 minutes by default, in working hours) passes to the next person, and the desk manager is told. A sales person who is clocked out is given nothing.

### 5.2 What the sales person does

They get the order in their own chat (WhatsApp, Telegram or the Taskiem chat), as a task card does today:

> New order AK-7QX4KD: 2 × Smart Ear Cleaner, ₦45,000, pay on delivery, Lekki. Ada, 0803 123 4567. Ordered 2 minutes ago from "Facebook, Dec".

with **Call**, **WhatsApp them**, and four answers:

| Answer | What happens |
| --- | --- |
| **Confirmed** | The order is `accepted`. They may first correct the address, the area, the package or the day the buyer wants it. The order goes on to delivery (§7.3) |
| **Not reached** | Kept on the desk and brought back to them later: after 1 hour, then 3 hours, then the next morning, then it lapses as **never reached**. The buyer is sent one message saying the business tried to call |
| **Not now** | The buyer wants it on a later day. Kept with that day, and brought back that morning |
| **Cancelled** | With a reason from a short list (changed mind, price, ordered by mistake, wrong number, already bought, fake). The order is `declined` with the reason |

The same answers are on the order's page in the web and the app. On the web, **Desk** is a page of the area: the orders in columns by state (new, to call back, confirmed today), each sales person's own by default, everyone's for a manager.

### 5.3 What they see

A sales person sees **their own orders**, and the buyer's name and phone for those, since they must call. Opening the buyer's details is recorded once per order in the audit log, as revealing personal data is today. They do not see other people's orders, the business's customers as a list, cost prices, or profit. They cannot export.

### 5.4 The workflow

The area's order workflow, `ecommerce-order`, is a template as `storefront-order` is. Its first step is **the desk**, a step that gives the order to a person and waits for one of the four answers, in place of the approval that asks the owner. The steps after it are the ones that exist: dispatch, the delivery, paying at the door. A business may change the workflow. It cannot make a step that marks an order confirmed without a person's answer, as no step marks an invoice paid.

## 6. Outcomes and fake orders

### 6.1 Every order ends with a reason

| Where it ended | Outcomes |
| --- | --- |
| On the desk | Confirmed; never reached; cancelled, with its reason |
| At delivery | Delivered; **could not deliver**, with a reason (not reachable, not at the address, no money, refused the goods, wants another day, wrong address); returned to stock |

**Could not deliver** is a new tap for the rider beside **Delivered**, with the reason as buttons. The order becomes `delivery_failed`. The sales person who confirmed it is told and may **Try again** (it is offered for delivery again, for a day they give) or **Close it**, which returns the goods (§7.4). Two failed tries close it unless a manager says otherwise.

### 6.2 Orders held before a person's time is spent

An order is **held** with a mark, not refused, when:

- the same phone ordered the same product from this business in the last 24 hours and that order is still open: the new one is shown as **the same order again**, and confirming one closes the other;
- the phone is on the business's **blocked list**;
- the phone has two or more orders with this business that ended **refused the goods**, **never reached** or **fake**: the card says "2 orders not taken before".

A held order still reaches the desk, at the bottom, so a real buyer is never silently dropped. A manager may say that a held order must pay a commitment fee before it is confirmed (§9.3).

### 6.3 The blocked list

A manager, or a sales person's **fake** answer confirmed by a manager, adds a phone to the list. It is the business's own list, kept as keyed hashes as contacts are, never shared between businesses (§14, 4). The form does not tell a blocked buyer anything: their order is taken and held.

Forms sent from one address faster than a person could type are already refused by the forms' guards. This plan adds nothing there.

## 7. Stock with agents

### 7.1 One item, counted in more than one place

A stock item's count becomes the sum of counts by **holder**: the business itself, and each agent that holds some. Stock's movements gain the holder they happened to, and two kinds:

| Movement | What it does |
| --- | --- |
| **Sent to an agent** | Takes from the business's count and adds to the agent's, once the agent says it arrived. Until then it is **on the way**, counted in neither |
| **Back from an agent** | The reverse, the same way |

A sale delivered by an agent lowers that agent's count. Everything else in stock is unchanged: a business with no agents has one holder and sees nothing new.

### 7.2 Sending stock

**Send stock to an agent** (on the web, or `send 20 ear cleaners to Musa Kano` in chat) makes a card in the agent's chat: what is coming, by which carrier and waybill number where given, with **It arrived** and **Not all came**. What did not arrive is a stock loss the owner sees, with the sending it came from.

### 7.3 An order goes to an agent who has the goods

A confirmed order is offered to the agents who cover its area **and hold the goods**, by the rotation that exists. Where none holds enough, the owner or manager is told which agent is nearest and short, and can send stock or pick another.

### 7.4 What comes back

An order closed after a failed delivery leaves the goods with the agent: nothing moves, since their count was never lowered. A count of an agent's stock is asked of them as a stock count is today (**Count what you hold**, a card they answer), and a difference is a loss against that agent, shown on their row.

## 8. Remittance

What is built: cash a rider took at the door is owed by them; a transfer from them naming an order is counted; cash handed in is recorded; what they owe is taken off their pay; over a limit it is a leak.

What an agent in another state needs on top:

- **Sent back net.** An agent keeps their fee and sends the rest. The business says, per agent, whether fees are **kept from the cash** or **paid separately**. Where kept, what the agent owes for an order is its cash less their fee for it.
- **One transfer for many orders.** An agent sends one sum for a day's deliveries. Matching already suggests a payment for more than one open item; here it is offered against the agent's oldest owed orders first, and a manager confirms it once.
- **A statement per agent**, by period: delivered, collected, kept as fees, sent back, still owed, stock held and its value at cost. Sent to the agent in their chat on the day the business chooses, and on the web.
- **Failed deliveries cost.** Where the business pays an agent for a failed try, it is a fee with no cash against it, shown on the statement.

## 9. More on the form

### 9.1 An extra offered on the form

An order form may offer **one extra** under its packages: another product at a price, as a tick box ("Add the carrying case for ₦3,000"). It is a line of the order, priced by the server from the published form as a package is, and taken from stock the same way. After the form is sent, the status page may offer **one more thing** for 10 minutes ("Add a second one for ₦18,000"), which adds a line to the same order before it is confirmed. One of each, so the form stays a form.

### 9.2 A discount code

A business makes codes: a word, an amount or a percent off, the products it is for, a last day and how many times it may be used. The form has **Have a code?**. The server takes it off the total; the form's own figure is never read. A code may be tied to a source (§11), so a marketer's code names them.

### 9.3 A commitment fee

An order form may ask for a part of the total when ordering, as a booking's deposit is today: the order waits as `awaiting_payment` for it, and the rest is paid at the door. It may be asked of every buyer, or only of held orders (§6.2). It is the business's choice and off by default, since it lowers how many people order.

## 10. What it made

A page of the area, **Profit**, for a period, and the morning briefing (§10.3). For each order delivered in the period:

| Figure | From |
| --- | --- |
| Sales | What the buyer paid |
| Goods | The cost price of what was delivered, as stock kept it when it was received |
| Delivery | The agent's or rider's fee, and fees for failed tries |
| Adverts | What the business says it spent, by source and day (§11) |
| Sales people | Their commission (below) |
| **Made** | Sales less the rest |

shown in total and **by product, by sales person, by state, by agent and by source**. Beside money, each row has the counts that explain it: orders, confirmed, delivered, and the share of each ("100 orders, 62 confirmed, 41 delivered").

**Commission.** The business sets a rule per sales person or for all: an amount or a percent **per order delivered and paid**, never per order confirmed, so nobody is paid for confirming orders that fail. The page shows what each has earned in the period. Paying it is the business's: it can be added to the month's payroll as a bonus where Payrolla is connected ([paying people](chat-pay-people.md)).

Figures a sales person or an agent may see are their own. Cost and profit are for those who may see the business's money (`invoice.read`).

### 10.1 How the desk is doing

Beside the money, Profit shows how the orders went, for the same 7, 30 or 90 days, in total and on each row where it means something. All of it comes from what the desk and the riders already record; nothing new is asked of anyone.

| Figure | What it is | Where it shows |
| --- | --- | --- |
| Confirmation rate | Confirmed of the orders that came, leaving out those still waiting to be called | Profit (in total, by product, sales person, area and source); a line on the Desk for a manager |
| Delivery rate | Delivered of the orders confirmed. For a rider: delivered by them of the confirmed orders they took | Profit; Agents, for each rider |
| Success rate | Delivered of every order that came | Profit |
| Refusal rate | Refused at the door, or closed after a failed delivery, of the orders sent out (taken by a rider and not given back). For a rider: refused at their door, or closed after their failure was the last | Profit; Agents |
| Why orders are cancelled | The share of each reason: a person's (changed their mind, the price, by mistake, wrong number, bought elsewhere, not a real order) and the desk's own (never reached, nobody answered, the same order twice) | Profit |
| Why deliveries fail | The share of each of the rider's six reasons (could not be reached, nobody at the address, no money, refused, another day, wrong address), counting each failed delivery, so an order that failed twice counts twice | Profit (in total, by rider, by area); Agents (a rider's most given reason) |
| Cost per order | What was spent on a source ÷ the orders that came through it | Profit, by source |
| Cost per delivered order | What was spent on a source ÷ its orders delivered | Profit, by source |
| Sales for each ₦1 of adverts | The sales of a source's orders delivered ÷ what was spent on it | Profit, by source |
| Made for each ₦1 of adverts | What a source made ÷ what was spent on it; a marketer's row is marked as one | Profit, by source |

**Whose they are.** On a sales person's row, the orders they hold (as Orders counts them); on a rider's, the orders they took; on an area's, a source's or a product's, the orders for it.

**Which day each figure counts by.** Orders by the day they came; Confirmed (the count) by the day it was answered; Delivered and the money by the day of delivery; spending by the days it was entered for. **The rates and both lists of reasons** are of the orders that came in the period, as they stand today: a rate's two counts are of the same orders, so it is never above 100%. Recent orders are still on their way, so the last 7 days read lower than they will. **The advert figures** set the period's spending against the orders that came in it (cost per order) and against those delivered in it (the rest), as the money on the page is.

A rate whose count to divide by is nothing is not shown (never 0%). The advert figures show only for a source with something spent on it, and, being money, only to those with `invoice.read`; the rates and reasons show to a desk manager. A sales person's own figures (`/desk/profit/mine`) do not change.

The server works them out with the figures it already has (`engine/desk/profit.go`, one reading of the orders) and sends the counts with each rate, so a page can say "36 of 50".

### 10.2 How fast, and the cash with riders

More figures from what is already recorded. None asks anything new of anyone.

| Figure | What it is | Counts by | Where it shows |
| --- | --- | --- | --- |
| First call | The middle (median) time from an order coming to its holder first opening it or answering it: opening it, pressing a button of its card, Not reached, Not now, or an answer. An answer of the desk's own (lapsed, nobody answered) is no one's call. Counted only in the desk's working hours, 08:00 to 20:00 Lagos, every day of the week: an order that came at 19:50 and was opened at 08:10 waited 20 minutes. | The orders that came in the period, by the day they came, under the person who holds them | Profit (in total, by sales person); a line on the Desk for a manager, beside the confirmation rate |
| Time to confirm | The middle time from an order coming to its being answered Confirmed, in the same working hours | The orders that came in the period and are confirmed | Profit (in total, by sales person) |
| A rider's delivery time | The middle time from the rider accepting a delivery to delivering it, by the clock (riders work at any hour) | The deliveries made in the period, by the day of delivery | Agents (each rider, last 30 days); Profit (by rider) |
| Average order | Sales ÷ the orders delivered | The orders delivered in the period, as the money is | Profit (in total and on each row; a product's is its sales over its orders delivered) |
| The extra taken | Of the orders that came for a product, how many also took the form's extra (§9.1), and what the extras came to on them | The orders that came in the period | Profit (by product), only where some took it |
| Discount codes | For each code: the orders that used it, what it took off them, and their delivery rate (delivered of confirmed, as §10.1) | The orders that came in the period | Profit (by code); the Desk's codes, last 30 days |
| Cash with riders, by age | What each rider collected at the door and has not sent back, split under a day, 1 to 3 days, over 3 days, by when they took it (the delivery). What is sent back pays the oldest first. | Now | Agents |
| Cash back today | Cash riders handed in and their transfers counted today (the Lagos day); not what was set against their pay | Today | Agents |
| Cash held too long | The owner is told, in the app and in their chat (as other rider alerts, `dispatch.late_cash`), when a rider's oldest cash has been with them longer than the business's limit: 2 days until it is changed on Agents (1 to 30 days, by those who manage the desk). Once each time a rider passes it: a rider who comes back under it (sends it, or the limit is raised) is told of again only on passing it anew. | The riders' sweep | Notice and chat; the limit on Agents |

A time with nothing to measure is not shown (never 0m). Times read "25m", "1h 20m", "1d 3h". The money among them (average order, what the extra and a code came to, the cash) is of what buyers paid, as Sales is, so a desk manager sees it without `invoice.read`; a sales person sees none of it, and their own figures (`/desk/profit/mine`) do not change.

The server works them out in the same reading of the orders as §10.1 (`engine/desk/profit.go`, `engine/desk/hours.go`), and the cash in `engine/dispatch/cash.go` (`CashTx`), so the morning's summary can use the same functions.

### 10.3 The morning briefing and the weekly report

A business with the area on gets its morning's summary (the daily money summary, [money reports](../money-reports.md)) at **07:00 Lagos** rather than 08:00, with the briefing at its top in place of the desk's one line it had (§27). One message, not two. Every figure is one this section already has; nothing new is asked of anyone.

> *Orders yesterday:* 48 orders · 31 confirmed (65%) · 27 delivered · ₦1.18M sales · ₦412k made
> *Adverts:* ₦95k spent · ₦3,500 per delivered order · Instagram lost ₦12k
> *Desk:* 6 still to call · slowest first call: Tunde (2h 10m)
> *Riders:* ₦310k cash out · Musa holding ₦84k for 4 days
> *Stock:* Hair Growth Oil runs out in 3 days · Shea Butter runs out in 4 days

| Line | What it is | Counts by |
| --- | --- | --- |
| Yesterday | Orders, Confirmed and Delivered as §10 counts them (each by its own day), the confirmation rate (§10.1, of the orders that came yesterday), sales and made | The Lagos day before (`desk.ProfitTx` for one day) |
| Adverts | What was spent, the cost per delivered order (§10.1), and the source something was spent on that made least, when it made below nothing ("Instagram lost ₦12k") | Yesterday |
| Desk | The orders waiting to be called now (on the desk, not put aside, not held from a blocked number), and the sales person whose first call (§10.2) was slowest, if they had **at least 3** first calls: fewer mean too little | Now; yesterday's orders |
| Riders | The cash riders hold now (`dispatch.CashTx`), and the rider past the business's late limit who has held theirs longest, with all they hold and for how many whole days | Now |
| Stock | The products whose days of stock left (§10.4) are under the business's number, the soonest out first: "Hair Growth Oil runs out in 3 days", at most two, then "and 2 more"; "runs out today" under a day, "has run out" with none left | Now |

A line with nothing to say is left out, and a figure with nothing to show is left out of its line (made and sales with nothing delivered; the rate with nothing answered; the cost per order with nothing delivered). Amounts are short (`storefront.CompactNaira`): ₦3,500 in full under ₦10,000, then ₦95k, ₦412k, ₦1.18M, ₦1.2B, to three figures.

**On Mondays, the weekly report instead.** Monday's message carries last week's report in the briefing's place (not as well): the same lines for Monday to Sunday, each count and amount with its change on the week before, "48 orders (+12%)", rounded to a whole percent; when the week before had none of it the change reads "(was 0)" (or "(was ₦0)"), and when neither week had any, nothing. The cost per delivered order changes only against a week that had one. The figures of now (still to call, cash with riders) have no change. Two more lines:

- **Sales people:** the best and the lowest by success rate (delivered of the orders given to them, §10.1), among those given at least **10** orders in the week; a tie goes to more delivered, then by name. Shown with two such people or more.
- **Sources:** the best and the worst by what each made for every ₦1 of adverts (§10.1), among the sources something was spent on in the week. Shown with two or more.

**Who gets what.** Read when the message is sent, from what the person may do then:

| Person | Gets |
| --- | --- |
| Owner, or anyone with `desk.manage` and `invoice.read` | Every line |
| A desk manager without `invoice.read` | The lines without money: Yesterday's counts and rate, Desk, and on Mondays Sales people. No sales, made, adverts or cash |
| Anyone of these who manages stock (`storefront.manage`, as the Stock page's settings) | The Stock line as well; nobody else gets it |
| A sales person (`desk.work` without `desk.manage`) | Only their own: *Yesterday, yours:* the orders given to them, confirmed, delivered and their commission (*Last week, yours:* on Mondays, with changes) |
| One who gets the money summary and does not work the desk (an accountant with `invoice.read`) | The Yesterday line, as the desk's one line was |

Desk managers and sales people get the message whether or not they get the money summary; a person who turned **Daily money summary (chat)** off under Settings > Notifications gets neither. One who gets no money summary, and everyone on a day the money was quiet (no movement, no invoice paid, no leak, no bill due), gets the briefing alone with the desk's link, and nothing when the briefing has nothing for them. Outside WhatsApp's 24-hour window the briefing's first line rides in the daily summary template's summary, or goes as the alert template with the desk's link for one without the money.

**Once.** The morning's summary is taken once per business and day (`money_digests`) as before; the weekly report is Monday's summary, so it needs no record of its own. The Digester (`engine/moneydigest`) looks every five minutes: from 07:00 a business with the area on (`taskiem_area_rows('ecommerce')`), from 08:00 the rest. It queues one outbox row (kind `money_daily`) per person, which is worded when sent, in the person's language (five, `brief.*`).

### 10.4 Stock, losses and buyers who come back

Phase 3 of the figures, again from what is already recorded.

| Figure | What it is | Counts by | Where it shows |
| --- | --- | --- | --- |
| Days of stock left | A product's (a stock item's) whole count, on the shelf, with riders and on the way to them, ÷ how many of it went with orders delivered a day: what the orders' stock movements took (`order:` less `order-back:`), of the orders delivered in the 14 whole Lagos days before today, ÷ 14. Whole days, rounded down, so "3 days" is never more than there is. Not shown (never 0) when none was delivered in those days; "None left" with nothing on hand. | Now, against the 14 Lagos days before today (today left out, so it does not move through the day) | The Stock page (**How long it lasts**, with E-commerce on), the soonest out first |
| A rider's days left | What a rider holds of an item ÷ what they themselves delivered of it a day, over the same 14 days. Not shown when they delivered none of it | As above | Agents, under each item a rider holds |
| Stock running low | The owner is told, in the app and in their chat (`dispatch.stock_running_low`, as other rider alerts), when a product's days left falls under the business's number, and when a rider's stock of one does. The number is **5 days** until it is changed on the Stock page (1 to 60, by those with `storefront.manage`, audited as `stock.low_days`). Once each time it falls under: one back at or above the number (stock received, sent, or the number changed) is told of again only on falling under anew (`stock_running_low`). | The riders' sweep, which also looks at a business with a delivery in the last 15 days | Notice and chat; the number on the Stock page |
| Stock lost | What was lost against each rider: never arrived from a sending, and missing at counts of what they hold (`rider_stock_moves.lost`), in units, and at cost (the item's cost price, else the last cost a movement of it kept) for those with `invoice.read`; units of an item with no cost price count nothing in the value and are said so | When the loss was recorded: the last 30 days on Agents, the statement's period (7, 30 or 90 days) in a rider's Money | Agents |
| Repeat buyers | Of the orders delivered in the period whose buyer's phone is in the phone index, those from a phone with another order of the business delivered before this one was (any time before). An order not delivered does not count as the earlier one. The phone is the index's keyed hash, as the blocked list and "the same order again" use it; the number is never read or shown | The orders delivered in the period, by the day of delivery | Profit (in all, and by source) |

The days left and the losses are units, which a desk manager sees; the value of what was lost is money, and only for `invoice.read`. The Stock line of the briefing (§10.3) is the products under the number now.

The server works them out in `engine/riderstock/days.go` (`LastsTx`, `LostTx`), the alert in `engine/dispatch/lowstock.go`, and repeat buyers in the same reading of the orders as §10.1 (`engine/desk/profit.go`). The Stock page reads `GET /v1/stock/days-left` and sets the number with `PUT /v1/stock/days-left`.

### 10.5 From a visit to delivered

Phase 4 of the figures (decision 2 of the plan): for each order form and each link's source word, the way from a visit to an order delivered. The owner chose to count visits on Taskiem's server, with no cookie and no pixel or script.

| Step | What it is | Counts by |
| --- | --- | --- |
| Visits | The times the public host served the form's page to a person (below) | The Lagos day it was served |
| Orders | Orders that came through the form (§10's Orders), not those from other tools | The day the order came |
| Confirmed, Delivered | Of those orders, as they stand today (§10.1, as the rates count them) | As the orders |
| Of visits, ordered | Orders ÷ visits | |
| Confirmation rate, success rate | §10.1's, of those orders | |

**What is a visit.** A `GET` of an order form's page by a browser: `/a/<form>` and `/<front>/a/<form>`, under `/embed/` too, and a One product page (whose order form is drawn on it), on its first step: no `step`, or the bag (`step=bag`) reached from anywhere but the form's own pages, as from the shop's page. Not a visit: a submit (`POST`), `HEAD`, a later step (`step=details`, the bag changed from the form), the free-dates lookups a form's script makes, static files, a form closed, paused or not open yet, a browser's prefetch or preview (`Sec-Purpose`, `Purpose`, `X-Purpose` or `X-Moz` saying prefetch, preview or prerender), and a robot: no browser line at all, or one with `bot`, `crawl`, `spider`, `slurp`, `preview` and the like in it, and the apps that fetch a shared link to draw its preview (WhatsApp, `facebookexternalhit`, Twitterbot, Slackbot, TelegramBot, Discord, Skype, Pinterest) or tools (`curl`, `python-`, `Go-http-client`) (`publicweb.IsBot`, tested).

**Page views, called visits.** A person who opens the form twice counts twice. Counting people once would mean telling them apart; phones on one Nigerian network often share an address and the same browser line, so a count by address would miss many people, and a cookie is what the owner ruled out.

**What is kept.** Only totals: the business, the form, the source word (none; or `~`, "other links", for the words past the 50 a form keeps in a day) and the day, and how many (`form_visits`). No address, no browser line, no visitor id, no cookie, no time of day: nothing that tells one visitor from another is written anywhere. The source word is the link's `?src=`, cleaned as an order keeps it (`storefront.CleanSource`); a word that is not one counts as none. A One product page now sends its link's word back with its form, so its orders keep it as the other forms' do.

**How it is written.** The public host adds to a count in memory and writes the counts every 10 seconds (`TASKIEM_PUBLIC_VISIT_FLUSH`) and once more as it stops, in one round trip, through `taskiem_public_form_visits`, which the public role alone may run: it counts only an enabled order form of a published shop of an active business, a day within about today, and a bounded number. A failed write keeps the counts for the next one (to 10,000 counts held; past that a new word counts as none and a new form is not counted), and never reaches the page. Visits held by a server that is killed outright are lost.

**The period.** The chosen 7, 30 or 90 days, starting no earlier than the day visits began to be counted (the day this came to the platform, `taskiem_form_visits_began`), so orders are never set against days when nobody counted. Until then, and while that day is inside the period, the page says from which day visits are counted.

**More orders than visits.** A form can have orders with no visit counted: a view a robot rule skipped, a page opened before midnight and sent after, an old link. Then "of visits, ordered" is not shown ("—", with a word why), never over 100%.

**Where it shows.** Profit, **From visit to delivered**: in all, each form on the desk (and any other form an order of the period came from), and each source. Counts only, no money: a desk manager sees it; a sales person does not (`desk.manage`). The server works it out in `engine/desk/funnel.go` (`FunnelTx`) and sends it with `GET /v1/desk/profit` (`funnel`).

## 11. Where the buyer came from

- **A link with a word.** A form's address may carry `?src=<word>` ("facebook-dec", "tunde"). The word is kept on the order, and on a form left half-filled. The business names its sources and makes a link for each on the form's page, with a code and a QR.
- **Marketers.** A source may be a person who is paid by what they bring. Their row on Profit is what a marketer's report is elsewhere.
- **What was spent.** The business enters what it spent on a source by day, or by month. Nothing is read from an advertising account in this plan.
- **Pixels and the conversion API** are a decision (§14, 6). [Forms that sell](forms-that-sell.md) §14 says no pixel, for a reason: a buyer's page that reports them to an advertiser is tracking. Sellers of this kind buy adverts that are tuned by those reports, and will ask for it.

## 12. The area

### 12.1 Turning it on

**E-commerce** is a seventh area (`ecommerce`), beside the six in [business areas](business-areas.md). It needs `storefront`, `orders`, `stock` and `money`, and turning it on turns them on. It is **off for every business**, old and new, as Schools is, and the question at sign-up offers it ("I sell online and deliver"). Off, its pages are hidden and its API refuses; nothing is deleted. Only an owner turns it on or off, and it is audited.

Turning it on changes nothing that exists: the business's order forms keep their workflow until the owner chooses **Use the order desk** for a form, which gives it `ecommerce-order`.

### 12.2 Its pages

| Page | Holds |
| --- | --- |
| **Desk** | §5: orders to confirm, by state, mine or everyone's |
| **Orders** | The storefront's Orders, with the area's columns: sales person, agent, outcome, source |
| **Agents** | The riders' page, with what each holds, owes and delivered; Send stock; Statement |
| **Profit** | §10 |
| **Forms and pages** | The business's order forms and One product pages, their sources and codes |
| **Settings** | The desk's times, who gets which form's orders, commission, the blocked list, fees kept or paid |

In the phone app each is a page in the app's calm look, built with the `mobile-screen` skill, the Desk first.

### 12.3 Who can do what

| Permission | Lets a person | Roles |
| --- | --- | --- |
| `desk.work` | See and answer the orders given to them; open those buyers' details | Sales person (new, built in), owner, admin, operator |
| `desk.manage` | See every order on the desk, give and take back, the blocked list, release a held order, the desk's settings | Owner, admin, and a **Desk manager** role the area offers to add |
| `order.handle`, `storefront.manage`, `invoice.read`, `member.manage` | As today: orders, the forms and pages, money and profit, staff and commission rules | As today |

**Sales person** is a built-in role with `desk.work` and nothing else, as Gate is for a school: the server refuses such a session every page and route but the desk's, not only hides them. An agent is not a member: they are a rider, reached in chat, as today.

### 12.4 In chat

For the owner and managers: `desk` (who holds what, what is waiting), `give AK-7QX4KD to Bisi`, `block 0803 123 4567`, `send 20 ear cleaners to Musa`, `musa's statement`, `profit this week`. For a sales person: their orders as cards, `my orders`, and the four answers as buttons or words. For an agent: what exists, with **Could not deliver**, **It arrived** and **Count what you hold**. Drafts in Hausa, Igbo, Pidgin and Yoruba for every message, as other areas have.

### 12.5 What the builder and templates learn

- **Templates:** `ecommerce-order` (the desk, then delivery by an agent with the goods, paid at the door, remitted); `ecommerce-remind-agents` (a statement to each agent who owes, on a day); `ecommerce-restock-agents` (an agent's stock at or below a level tells the owner).
- **`desk@1`**, a platform connector with no connection: read an order's desk state, give it to a person or the rotation, and wait for its answer. It has no action that answers for a person.
- **The builder** is told the area's words and templates, with product names and counts only, never a buyer's contact.

## 13. Security and abuse

| Concern | Control |
| --- | --- |
| A sales person taking the business's customers | They see only orders given to them; opening a buyer's details is audited per order; no list, no export; the Sales person role is refused every other route by the server |
| Orders confirmed that were never real, to earn commission | Commission is per order delivered and paid, never per order confirmed (§10) |
| An agent holding cash or stock | Cash owed over a limit is a leak, as today; stock is counted by the agent on a card and differences shown against them; statements go out on a set day |
| An agent's transfer counted twice | Matching uses a payment up once, as today |
| A real buyer blocked by mistake | Held orders still reach the desk; the form says nothing; a manager releases; the list is the business's own |
| A blocked list used across businesses to shut someone out | Not built (§14, 4) |
| A discount code guessed or shared | A last day and a count on every code; the per-address limits of the form; the total is the server's |
| A price changed in the form | Extras and codes are priced by the server from the published form, as packages are |
| A buyer followed around the web | No pixel unless §14, 6 is decided for it, and then only with the words on the form |
| Personal data kept too long | Buyers' details are sealed and erased with the storefront's retention, as today; the blocked list holds hashes only |
| The desk used as a call list for people who never ordered | Only an order makes a desk entry; a form left half-filled is followed up by its own one message, never given to a sales person (§14, 8) |

## 14. For the founder to decide

On 7 December 2026 the founder took each recommendation below as the decision ([0075](../decisions/0075-ecommerce-area.md)); any can still be changed, and the build follows.

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | Who is the first customer: a seller alone, or a team with sales people and agents in several states? | **The team.** It is who pays for Sniper, and it makes the desk the first thing built. A seller alone is served today by forms that sell |
| 2 | Does a confirmed order need the owner's approval as well? | **No.** The sales person's Confirmed is the acceptance. The owner may set an amount above which a manager is asked |
| 3 | Is an agent a rider with stock, or a new thing? | **A rider with stock.** One record, one chat, one statement; [0065](../decisions/0065-riders-are-organisations.md) already lets a rider be a business of its own |
| 4 | A blocked list shared between businesses, to stop known bad numbers everywhere? | **No, not now.** It would let any business mark a person for all. Per business only |
| 5 | Commission paid on confirmed or on delivered orders? | **Delivered and paid.** The other pays for bad confirmations |
| 6 | Pixels and the conversion API on order forms? | **Sources first (E5), pixels as their own later phase**, on the business's own pixel, with a line on the form saying so, and nothing sent for a buyer who has not ordered. It reverses "not tracking" in forms that sell for businesses that turn it on, so it needs a decision record of its own |
| 7 | The commitment fee: offered to every business in the area, or only for held orders? | **Both as settings, off by default** |
| 8 | May a sales person call someone who left a form half-filled? | **No.** They gave a contact to be sent one message, not to be called. Unchanged from forms that sell |
| 9 | Orders from other tools (WooCommerce, a Google Form, a spreadsheet) onto the desk? | **Yes, last (E6)**, as a signed webhook in and a file to bring in, so a seller can move without rebuilding their pages first |
| 10 | What does the area cost? | **In the Growing Business plan, with limits on sales people and agents; the Starter plan with a desk of two.** A founder's call with the pricing in [billing](../billing.md); Sniper's ₦12,000 and ₦15,000 are the figures a buyer will compare |
| 11 | The name in the app | **E-commerce** in settings; the menu says **Desk**, **Agents** and **Profit**, since those are what people open, under their own **E-commerce** heading |

## 15. Phases

Built in this order, after forms that sell is merged. The founder asked on 7 December 2026 for the phases to be built on one branch and merged as one pull request.

| Phase | What | Done when |
| --- | --- | --- |
| E0 | The decision record; the area's switch, its roles and permissions, the empty pages; `ecommerce-order` with the desk step; sources kept on an order (the word only) | An owner turns the area on, adds a sales person, and a form's order is theirs to answer |
| E1 | **The desk**: rotation, the four answers in chat, on the web and in the app, call-backs, lapsing, a manager's view, the audit of details opened | Two sales people share ten orders evenly; one confirms from WhatsApp, one from the app; an unanswered one passes on |
| E2 | **Outcomes and held orders**: reasons, Could not deliver and Try again, the same order again, the blocked list, "not taken before" | A rider's failed delivery returns to its sales person with a reason; a blocked number's order is held and released |
| E3 | **Stock with agents**: holders, sending and arriving, offering to an agent with the goods, counting | 20 units sent to an agent in Kano arrive; an order in Kano goes to that agent and lowers their count |
| E4 | **Remittance**: fees kept or paid, one transfer for many orders, statements | An agent's one transfer clears five orders net of fees, and their statement says nothing is owed |
| E5 | **Profit**: the page, commission rules, sources with links, codes and spend entered; the morning line | The owner sees what last week made by product, sales person, state, agent and source |
| E6 | **More on the form and from outside**: the extra, the offer after ordering, discount codes, the commitment fee; orders in by webhook and file | A form with an extra and a code takes a commitment fee; a WooCommerce order reaches the desk |

E1 is the first thing worth showing. E3 and E4 can swap if the first customers deliver in one city.

## 16. What this is not

- **Not a marketplace.** Buyers do not browse sellers here; [Explore](business-links.md) does that.
- **Not accounts.** No income statement, cash flow or balance sheet. The money log's journal exports to a bookkeeping tool, as today.
- **Not payroll.** Commission is a figure; paying it is Payrolla's.
- **Not advert buying.** Nothing is read from or sent to an advertising account, but for §14, 6 if decided.
- **Not a courier.** Agents are the business's own; no shipping rates or labels from carriers.
- **Not a call centre.** No dialler and no recording. **Call** opens the phone.

## 17. Needs a person

| What | Who |
| --- | --- |
| Three to five sellers of this kind to walk through their day, and one to pilot E1 | The founder |
| The reasons lists (§5.2, §6.1) checked with real sales people and agents | Product, with the pilot |
| The words in Hausa, Igbo, Pidgin and Yoruba reviewed | A reviewer per language |
| A WhatsApp template for the sales person's order card, approved by Meta, as `taskiem_staff_task` was | Operations |
| The plan's limits and price (§14, 10) | The founder |
| A legal read of the blocked list and of commitment fees under the consumer protection rules | Counsel |

## 18. Tests

| Area | Tests |
| --- | --- |
| The switch | Off refuses every route of the area and hides its pages; on turns on what it needs; a Sales person session is refused everything but the desk |
| The desk | Rotation is even and skips the clocked out; each answer's effect; call-backs at their times; lapsing; a manager gives and takes back; a sales person cannot read another's order (isolation test) |
| Outcomes | Could not deliver from a rider's chat, its reasons, Try again and the two-tries rule; the same order again closes its pair; a held order reaches the desk and is released |
| Stock with agents | Sending, arriving, not all came; a delivery lowers the agent's count; an order is offered only to agents with the goods; counts and differences; a business with no agents sees stock as before |
| Remittance | Fees kept or paid; one transfer over several orders used up once; the statement's figures equal the money log's |
| Profit | Each figure against a fixed set of orders; commission only on delivered and paid; a sales person sees only their own |
| The form | The extra and the code priced by the server; a code past its day or count refused; the commitment fee leaves the rest for the door |
| Chat | Every command and card in the five languages, against the plain-words list |
| The app and the web | The Desk at 360 and 390 px, light and dark, with axe; the app's pages in the calm look, in the parity and looks tests |
| End to end | A form order from "facebook-dec" is given to Bisi, confirmed in WhatsApp, offered to an agent in Kano holding the goods, delivered, paid in cash, remitted net of the fee, and shows on Profit under its product, Bisi, Kano, the agent and its source |

## 19. Storage and API, in outline

Named here so the size is seen; migration numbers are taken when each phase is built, after main's.

- **`business_areas`** gains `ecommerce`; `areas.DefaultOn` says off for it, as for Schools.
- **`desk_orders`**: the order, who holds it, since when, its state (new, call back at, confirmed, cancelled, never reached), the tries, the reason. **`desk_events`**: each giving, answer and details-opened, for the audit and the figures.
- **`storefront_orders`** gains the outcome and its reason, `delivery_failed` among its statuses, the source word, and the lines an extra or an offer added.
- **`order_blocks`**: a keyed hash of a phone, who added it, why.
- **`stock_holders`** and a holder on **`stock_movements`**; **`stock_sendings`** for stock on the way.
- **`riders`** gains whether fees are kept from the cash; **`rider_statements`** as sent.
- **`commission_rules`**, **`order_sources`**, **`source_spend`**, **`discount_codes`** and their uses.
- **API** under `/v1/ecommerce/`: `desk`, `desk/{order}` and its answers, `agents`, `agents/{id}/stock`, `agents/{id}/statement`, `sendings`, `profit`, `sources`, `codes`, `blocks`, `settings`. OpenAPI and the app's client as always.

## 20. What reading the code changed

| First thought | What the code says |
| --- | --- |
| A new kind of order for the desk | A storefront order's `accepted` is already "a person said yes"; the desk changes who is asked, not the order |
| A new table of delivery agents | Riders are that, with their offers, taps, proofs, fees and what they owe; an agent is a rider who holds stock |
| Remittance as a new ledger | Cash a rider owes, their transfers counted and the leak over a limit are built; what is missing is fees kept, many orders in one transfer, and a statement |
| Follow-up reminders for sales people as a new thing | Tasks already nudge, tell the giver when late and work from WhatsApp; the desk's call-backs are the same mechanism |
| Deposits as new work | Part payments with a deposit are built for bookings and hires; a commitment fee is that on an order form |
| Tracking as a feature to add | Forms that sell chose not to track; adding pixels is a reversal to decide, not a task |

## 21. As built: E0 (7 December 2026)

What is in the code after the first phase, and where it differs from the sections above. The guide is [E-commerce](../ecommerce.md).

- **The area.** `ecommerce` in `engine/areas`, off by default, needing `storefront`, `orders`, `stock` and `money`; `/v1/desk` is refused while it is off. It is turned on from What your business uses, where the Desk manager role is offered. A signup answer of its own ("I sell online and deliver") is not built: a business turns the area on.
- **Permissions and roles.** `desk.work` and `desk.manage`. Sales person (`sales`) is built in and holds `desk.work` alone; such a session is refused every route but `/v1/me`, sign-out and `/v1/desk`, by the same list that confines the gate (`confined` in `api/desk.go`). Desk manager (`desk_manager`: `desk.manage`, `desk.work`, `order.handle`) is stored as a custom role and comes with the area on every plan: added when the area is turned on, or later from the same page. A downgrade to a plan without custom roles counts it only if its permissions were changed. Owner and admin hold both permissions; operator holds `desk.work`.
- **The desk.** `desk_orders` keeps who holds each order and its answer, `desk_events` what happened (migration 01600). `desk@1 give` gives an order to the sales person holding the fewest unanswered orders (then the one given to longest ago); with nobody on the desk the order waits there, unheld, for a manager. Rotation by who is clocked in is E1.
- **The workflow.** `ecommerce-order`: `desk@1 give`, then a signal step waiting for `desk.answered` (72 hours, after which the order is declined as unanswered), then `storefront@1 decide` with the answer, and the rest as `dispatch-orders`. So Confirmed is the order's acceptance (§14, 2), recorded by the same step an owner's Accept uses. A form is put on the desk from the Desk page (`POST /v1/desk/forms`), which swaps the form's workflow as turning on deliveries does.
- **Answers.** Confirmed and Cancelled (with one of six reasons). No answer, call back, switched off, the call-back reminders and the amount above which a manager is asked as well are E1.
- **What a sales person sees.** The list carries no buyer's details; opening an order shows them and is audited the first time for each person. An order held by somebody else answers 404.
- **Sources.** `?src=` on an order form's link is kept on the order (`storefront_orders.source`), shown on the desk, and given to the workflow as `trigger.body.source`. Lower-case letters, digits, `-` and `_`, forty at most; anything else is dropped. Booking forms and hosted forms do not carry it yet.
- **Screens.** The web has the Desk page, the sales person's one screen, and Agents and Profit as pages that say what will be there. The phone app names the role and the area and shows a sales person where to work; the desk in the app and in chat is E1.

## 22. As built: E1 (7 December 2026)

The desk at work. Where this differs from §5 it is said.

- **The four answers.** Confirmed, Not reached, Not now and Cancelled, from the web, the app and the holder's chat (`deskAnswer` in `api/desk_work.go` is the one place all three go through). Not reached brings the order back after 1 hour, 3 hours and the next morning at 8 (Lagos time; there is no time zone per business), and the fourth lapses it as `never_reached`. The buyer's one message goes after the first. Not now takes a day from tomorrow to ten days on (§5.2 set no limit; the order's run does not wait for ever). Correcting the address, area, package or day while confirming is not built.
- **In chat.** The holder gets the order's card as a staff task's is sent: on each of WhatsApp, Telegram and Slack they have linked, otherwise in their Taskiem chat. WhatsApp takes three buttons, so the card has Confirmed, Not reached and More; More leads to Not now (Tomorrow, In 3 days, In a week) and Cancelled (the reasons, three at a time). Outside WhatsApp's 24 hours the card goes as the business message template, without buttons. The button ids are plain (`dsk:<verb>:<reference>`), as a task's are; what protects an order is that the answer is refused unless the person holds it or manages the desk.
- **Details opened.** Sending the card carries the buyer's name and number, so it is recorded and audited (`desk.details`) as opening them is, once per person and order. It does not count as the holder having opened the order.
- **The sweep** (`DeskTick`, every 20 seconds, over `taskiem_desk_waiting_tenants()`): call-backs due are brought back; orders nobody holds are given once someone can take them; an order unopened for 30 minutes between 8 and 20 Lagos time passes to the next person, at most once round the people on the desk, and those with `desk.manage` get a notice; an order with no answer for 72 hours from when it was made or last brought back lapses as `unanswered`. Nothing moves while the area is off. Working hours are fixed, not the business's own.
- **Lapsing** is the desk's now. `ecommerce-order` waits 15 days for the signal as a backstop, and its run may last 30 days.
- **Rotation and clocking in.** The desk's people are taken to clock in when one of them who has held an order clocked in during the last fortnight; then someone clocked out is given nothing, by rotation or by passing on. A manager may still give them an order by hand. Giving a form's or a product's orders to named people is not built.
- **A sales person's session** may also link and unlink its own WhatsApp and Telegram; the desk's one screen on the web offers it.
- **Screens.** The web's desk has To call, To call back, Confirmed, Cancelled and All in place of columns, and the four answers on an order. The app's desk is a list with To call and To call back and an order's page; it is built for a sales person's own session, and a manager uses the web.

## 23. As built: E2 (7 December 2026)

Outcomes and held orders. Where this differs from §6 it is said.

- **Could not deliver.** A rider's tap beside Delivered, from picked up or at the door, on WhatsApp and Telegram and as the words "could not deliver". They are asked why with the six reasons as buttons, three and three (`dispatch.Failed`, `dispatch.FailedFor`). Riders have no web page, and a dispatch company's riders (a linked rider business) do not have the tap yet.
- **No `delivery_failed` order status.** §6.1 says the order becomes `delivery_failed`. Built instead: the delivery is `failed` with its reason, and the order goes back to `accepted` (or `paid`), exactly as when a rider is released, so it can be offered again by the code that exists. What the plan wanted from the status is on the desk: `desk_orders.delivery` (`failed`, `retry`, `closed`), the reason and how many tries. A new order status would have had to be added to every list of statuses across the server, the web, the app and the five languages, for nothing a person would see differently.
- **Try again and Close it.** By the order's sales person or a manager, from the web, the app and the card in chat. Try again offers the order to the rider whose delivery failed (rotation alone leaves out everyone who had it before); on a day, the sweep offers it that morning. Close cancels the order and ends its run's wait; an order paid in full when ordered (status `paid`) is declined instead, which makes it refund due, so the business sends the money back (decision 9 of the metrics plan). Two failures are the sales person's limit; a manager may still send it out; with no word for a day the sweep closes it. Returning the goods to stock (§7.4) is E3.
- **The customer** is told nothing new by a failed delivery; the cancel of Close it is the order's ordinary cancel.
- **Held orders.** Decided when the order reaches the desk (`holdTx`), from the phone index's keyed hash of the buyer's phone (`customer_phone_index`), never the number: blocked first, then the same order again (same phone, an order still unanswered, in the last 24 hours, with one of the same things in it), then not taken before (two or more ended `never_reached`, `fake`, or with a delivery `refused`). Blocked is given to nobody until a manager releases it, then by rotation at the next sweep; the other two are given at once, the same order again to whoever has the first. All three sort below unmarked orders. Confirming one of a pair cancels the other as `duplicate`. A commitment fee for held orders (§9.3) is E6.
- **The blocked list** (`desk_blocked`): the keyed hash, the order it was blocked from, a note, who and when. A manager blocks from an order or by a number (hashed, not kept), and unblocks. A sales person's fake answer does not block by itself: a manager blocks from that order.
- **Orders with no phone in the index** (trade orders, or a server without the index's key) are never held.

## 24. Review of E0 to E2 (7 December 2026)

A review of the three phases together found these, all fixed in the same pull request:

- **Clocking in** (§22) took the whole desk to clock in when anyone who had ever held an order did, so an owner who clocks in for the shop and once gave themself an order made every sales person look clocked out. It is now decided from the people the desk gives orders to alone.
- **A delivery kept for a day** that could not be offered when the day came was left out of every list. It now goes back to be tried again or closed, and its sales person is told.
- **The same order again**: an order a manager let through is an order of its own and is no longer closed with its pair; a third sent again is closed with the first.
- **The source word** was lost through a hosted form's redirect to the form that sells, and from the bag step to the details. Both carry it now.
- **An answer whose workflow was not told** (the telling failed after the answer was kept, at a lapse or the fourth Not reached) left the run waiting for days. `desk_orders.signalled_at` marks the telling, and the sweep tells what is not marked.
- **Not taken before** counted an order refused at the door once and delivered on the second try. It counts a refusal only when the order was closed for it.
- **The second failed delivery** told the sales person a manager could send it out, and told no manager. Those with `desk.manage` get a notice then, and when the order has no holder.
- **A sales person with no chat linked** was sent their card to a Taskiem chat their session cannot open, with the audit of the buyer's details. Nothing is sent or audited then; they see the order on the desk.
- **A blocked number's order** lapses after three days like any other, and the buyer is then told it was declined. The guide said the buyer is told nothing; it now says the form tells them nothing.

Left as it is: the app's desk screen draws its own head, as the gate's screen does, since neither has a page to go back to.

## 25. As built: E3 (7 December 2026)

Stock with agents. Where this differs from §7 it is said.

- **One count, with a ledger beside it.** §7.1 has an item's count become the sum of counts by holder, with a holder on each movement. Built instead: `stock_items.count` and `stock_movements` are untouched (stock is taken when an order is accepted, by a trigger that owns the count), and three tables say where that count is: `rider_stock` (what each rider holds), `stock_sendings` (what is on the way to one) and `rider_stock_moves` (what happened to a rider's holding). The shelf is the count less what riders hold and what is on the way. So "on the way" is counted on neither the shelf nor with a rider, as §7.1 asks, and it is still in the item's own count until it is found lost. A business with no rider holding anything sees nothing new. The code is `engine/riderstock`.
- **Sending and arriving.** From the Agents page (`/v1/desk/agents`, `desk.manage`). The rider's card has It arrived and Not all came. Not all came does not ask the rider for a number (riders have no way to answer a question in chat): the business's managers are told and record how many arrived. What did not arrive is an `adjustment` stock movement of the item ("Lost on the way to a rider") and a `lost_on_way` row against the rider. The chat command `send 20 ear cleaners to Musa` is not built.
- **An order goes to a rider with the goods** (`candidates` in `engine/dispatch`): where a rider covering the area holds any of what the order takes, only riders holding all of it are offered it; with none, the order is `no_rider` and the owner's message says who holds the goods and who "holds some of the goods but not enough". Where nobody in the area holds any, rotation is unchanged. A rider the owner names is offered the order whatever they hold. "Nearest" is the riders who cover the area; there are no distances.
- **Delivered** lowers what the rider holds by what the order took, never below nothing, once per order and item. An order the owner marks completed by hand does not lower a rider's holding.
- **What comes back.** Stock is taken back to the shelf at once on the business's word (§7.1 has it on the way back, the same way as out). A count is recorded by a manager; **Count what you hold** as a card the rider answers is not built, for the same reason as above. A shortfall is an `adjustment` movement ("Missing at a count of a rider's stock") and against the rider.
- **Screens.** The web's Agents page. Nothing in the phone app yet: a manager uses the web, and a rider has their chat.

## 26. As built: E4 (8 December 2026)

Remittance. It builds on what riders already had (`rider_remittances`, one row for each delivery's cash, settled oldest first by `RemitTx`); it does not replace it.

- **Fees kept or paid.** `riders.keeps_fee`. When a rider who keeps their fee takes cash at the door, the delivery records `fee_kept_kobo` (the fee, or the cash if that is less) and the remittance row is for the cash less that; a delivery whose cash is all fee owes nothing. Fees due to a rider (`/v1/riders/pay`, the owner's confirm alert) leave out what was kept, so a fee is never paid twice. The setting acts from the next delivery; deliveries already made keep what they recorded.
- **One transfer for many orders.** `GET /v1/desk/agents/{rider}/statement` offers, with the statement, up to five money log entries that could be the rider's: money in, not cash, settled, in the last 14 days, with something left that is not counted for anything and no more than the rider owes; the one for exactly what they owe first. `POST /v1/desk/agents/{rider}/remit {"entry_id"}` counts all that is left of the entry against their orders oldest first, under the entry's lock, and ties the remittance parts to it, so it cannot be counted twice. `{"amount_kobo", "how": "cash"}` records cash handed in. Nothing is matched without a person's word: a transfer for the same amount may be a buyer's.
- **Statements.** For 7, 30 or 90 days: delivered, could not deliver, cash collected, fees kept, fees due, sent back, set against pay; and as of now, what is owed, for how many orders, since when, and the stock they hold with what it sells for. `POST .../statement/send` sends it to the rider's chat in their language (`rider.statement.*`). A statement sent by itself on a day the business chooses is not built.
- **Not built:** paying a rider for a delivery that could not be made (§8 leaves the amount to the business; there is no place yet to say it), and remittance by the rider's own word in chat ("I sent 27,500").
- **Screens.** The web's Agents page: what each rider owes on their row, and a Money sheet with the statement, the transfers to count, cash handed in, the setting, and Send to their chat. `desk.manage`.

## 27. As built: E5 (8 December 2026)

Profit. Where this differs from §10 and §11 it is said.

- **The figures** (`engine/desk/profit.go`, `GET /v1/desk/profit?days=7|30|90`). Three counts, each of what happened in the period: orders that came to the desk, orders answered Confirmed, orders delivered. Money is of the orders delivered in the period: sales is the order's total when it was paid (paid online, or cash or a transfer taken at the door), nothing otherwise; goods is the order's stock movements at the movement's cost, else the item's cost price, else the last cost a movement of the item kept; delivery is the delivering rider's fee, kept from the cash or not; adverts is what was entered as spent; commission by the rules. Made is sales less the rest. Fees for failed tries are not a cost yet (E4 did not build paying for them).
- **By product, person, state, agent and source.** A product's row has units, sales (its lines) and goods; delivery, adverts and commission are not shared out between products. A person's row counts orders by who holds them and money by who answered. State is the delivery area the buyer chose (`storefront_orders.zone`), which is what the order keeps. Agent is the rider who delivered, a holder of stock or not. Adverts are on the source's row and the total only.
- **Delivered orders with no cost** are counted (`no_cost`) and the page says so, since their goods count as nothing.
- **Commission** (`desk_commission`, `GET`/`PUT /v1/desk/commission`): an amount, or hundredths of a percent of what the buyer paid, for everyone or one person; a person's own rule wins. Earned only on an order delivered and paid. Adding it to payroll is not built.
- **Sources** (`desk_sources`, `desk_source_spend`, `/v1/desk/sources`): a name and a word (made from the name), a marketer or not; the links are each published form's address with `?src=<word>`, to copy. No code and no QR yet. Spending is entered for a day or a whole month; a month's amount counts by the share of its days in the period. Removing a source removes its spending, so it needs `invoice.read` as entering spending does; orders keep their word. Each desk order carries its source's name (`source_name`) beside the word, so a sales person, who cannot list the sources, reads "From Facebook December".
- **Who sees what.** The page is `desk.manage`. Without `invoice.read` the costs and what was made are zero and `costs` is false; the commission rules (reading or setting them) and entering or removing spending need `invoice.read` too. `GET /v1/desk/profit/mine` (`desk.work`) is a sales person's own orders, confirmed, delivered and commission, shown on their desk on the web. An agent's own figures are their statement (E4).
- **The morning line** is in the daily money summary sent to chat (`money.daily.desk`, `money.daily.desk_made`, five languages), for a business with the area on and a day with anything on the desk. Since replaced by the morning briefing (§10.3).
- **Screens.** The web's Profit page. Nothing in the phone app yet.
- One migration (`01650_desk_profit`). A page reads at most 20,000 orders; a business past that is told to choose a shorter period.

## 28. As built: E6 (8 December 2026)

More on the form, and orders from outside. Where this differs from §9 it is said.

- **Three options on an order form** (`ActionOptions`: `extra`, `codes`, `commitment_kobo`), published with the page as every option is, and set from the Desk (`PUT /v1/desk/forms/more`), which leaves the form's other settings alone and publishes the page again. The web's general form editor keeps them as they are when it saves.
- **The extra** (§9.1). An item of the form's list, a price and words, drawn as a tick box under the packages on a form that sells in packages. Ticked, it is a basket line marked `extra`, priced by the public page from the published option and again by the core when it takes the order in (`reprice`), never from the table and never from the browser. The form no longer offering it, or offering another, is a price change the buyer is asked about, as any is. Stock is checked and taken as for any line. **Not built:** the one more thing offered on the status page for ten minutes after ordering; it changes an order under a run that has started and needs its own care.
- **Discount codes** (§9.2). `discount_codes` (word, amount or hundredths of a percent, products, last day, most uses, a source); `storefront_orders.discount_kobo` and `discount_code`, with `total_kobo` after the discount, so every payment path is unchanged. The public page asks `taskiem_public_discount(storefront, code)` only when a form is sent (behind the form's rate limit), which answers nothing for a code that is unknown, off, past its day or used up; the core asks again in its own scope when it takes the order in, and a difference is a price change. Uses are the orders that used the code and went ahead, counted when asked, so a cancelled order gives its use back. A code's source is written on an order that came with none. On Profit a product's sales are before the discount and the order's are after. The web makes codes for every product; the API also takes the products a code is for.
- **The commitment fee** (§9.3). `storefront_orders.commitment_kobo`, set by the core from the form's option (never the submission) on an order paid on delivery whose total is above it. The order is `awaiting_payment` for that part; its payment page and the status page ask for it (`AskedKobo`, `taskiem_public_order_money`); reaching it moves the order to `received` and starts its run, with `paid_at` still empty, so every "is it paid" check at the door stays true. The door takes what is left (`Order.DoorKobo`: the total less what was paid), in cash or by the door's one-time account, and the rider owes that. Not reached in time, the order expires as one paid when ordering does. Setting one needs a form whose buyers may pay at the door and a business allowed payment when ordering. **Not built:** asking it only of held orders (§6.2): the hold is decided when the desk is given the order, after take-in, so it needs the hold moved earlier.
- **Orders from outside** (§14, 9). `Orders.PlaceOutsideTx` writes the order directly, not through the public inbox, whose price check would call every line that is not a catalogue row gone. Lines and prices are the other tool's; a line names no catalogue row, so no stock moves; the buyer's details are sealed and indexed as any order's, so holds and the blocked list apply. `outside_source` and `outside_ref` name it, unique for the business: `outside_source` is the webhook's own word (`woo-` or `plain-` and the webhook's id, so two shops' order 1234 are two orders) or `file` for a file brought in, while the order's `source` stays `woocommerce`, `plain` or `file`. A WooCommerce order is taken processing or on-hold; completed, it is answered only when taken before (an old order edited is done, not one to call). It joins an order form and starts that form's workflow. A webhook (`desk_inbound`, up to ten a business) has a secret sealed in the vault and shown once; `POST /v1/in/orders/{id}` has no session and trusts the body's HMAC-SHA256 alone: WooCommerce's `X-WC-Webhook-Signature`, or `X-Taskiem-Signature` for the plain shape. `taskiem_desk_inbound_tenant` (a definer listed for review) answers only which active business an address is. `POST /v1/desk/orders/import` brings in a CSV, each row its own order.
- **Screens.** The web's Desk: More on this form, Discount codes, Orders from other tools. Nothing new in the phone app.
- Three migrations: `01660_discount_codes`, `01670_order_commitment`, `01680_orders_from_outside`.

## 29. Review of E3 to E6 (8 December 2026)

A review of the four phases found these, fixed with it:

- **A kept fee was paid again.** Confirming a delivery by its reference netted and paid the rider's whole fee, though one who keeps their fee had taken it from the cash. The confirm now pays the fee less what was kept, and settles with nothing to pay when all of it was.
- **Cash handed in could be recorded twice** when a request was sent again after a lost reply. It is recorded once for the request's key.
- **A sending of which nothing arrived left no trace against the rider.** A loss against a rider who holds none of the item is now listed.
- **A commitment fee could be set by the general form save** by a business not allowed payment when ordering. That save and the publish gate now ask as the desk's route does.
- **An order from outside whose run did not start was stuck**: kept, never on the desk. The run is started whenever the order has none, so the tool sending it again (or the file brought in again) mends it, and a webhook delivery whose run could not start is answered as failed so that the tool does send again.
- **WooCommerce orders paid online did not arrive**: Order created comes while a gateway order is still pending. The guide and the screen now ask for Order created and Order updated. This is from WooCommerce's documented behaviour and has not been tried against a live shop.
- **An order the desk could not take failed its delivery**, and a shop's tool stops sending after repeated failures. Such an order from WooCommerce is answered taken false with the reason; two deliveries of one order at once are one order.
- **A WooCommerce order's total left out tax.** The shop's own total is kept: more than the lines and shipping is a line of its own, less is the order's discount.
- **Profit counted a day more of spending than of orders.** Its period is now whole days of the business's calendar, today among them.
- The new pages say money and dates with the shared `naira()` and `dateLabel()`.


## 30. Review of the whole area (21 December 2026)

A review of E0 to E6 after main was merged in found these, fixed with it:

- **A closed order whose cancel failed stayed open.** Close is kept on the desk before the order is cancelled, and a cancel that failed was only logged. The sweep now cancels each order closed on the desk that is still open in a status a cancel moves (`desk.ClosedOpenTx`), and `taskiem_desk_waiting_tenants` (01690) visits such a business. An order closed while paid (status `paid`) is declined instead, to refund due, by the close and by this sweep, which visits it too (01730).
- **Two shops' order 1234 were one.** An outside order was unique by its source word, shared by all of a business's webhooks, so a second shop's order of the same number was answered as the first. `outside_source` is now the webhook's own word (`woo-<id>`, `plain-<id>`); `source` stays the kind, so Profit's sources are unchanged. A file brought in keeps `file`, so a file brought in again is still nothing twice.
- **An old completed WooCommerce order reached the desk.** Order updated sends an edited old order, already completed, which was taken as new. A completed order is now answered only when it was taken before.
- **The desk could outlive its order's run.** The workflow waits 15 days for the answer, while Not now could be given again and again. Not now keeps an order no later than 11 days after it came (`desk.MaxAge` less the three days to answer), and an order still unanswered 14 days after it came lapses as unanswered, put aside or not.
- **An order stayed with someone who left the desk.** An order whose holder may no longer work the desk (removed, role changed, turned off) is given on by rotation in the sweep (`desk.GiveLeftTx`, event `given` with how `holder left`), opened or not, and the managers are told.
- **Could not deliver after the cash was taken.** It is refused once the rider has taken the cash; the order is delivered.
- **A code's last use could go to two orders at once.** The code is asked again as the order is kept, with its row locked (`FOR UPDATE`); one used up since is a price change, as a code gone is at the check.
- **Deliveries showed off for a form on the desk**, and turning them on with replace swapped the desk's workflow for dispatch-orders, taking the form off the desk. The desk's workflow offers riders itself: deliveries are on, and nothing is swapped.
- **The commission rules were shown to a desk manager who may not see money.** `GET /v1/desk/commission` needs `invoice.read`, as setting them does, and the web shows the section only to those who have it.
