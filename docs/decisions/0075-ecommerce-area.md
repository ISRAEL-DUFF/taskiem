# 0075 — E-commerce is an area: orders are given to sales people, and an agent is a rider with stock

Date: 2026-12-07 · Status: **Accepted** (7 December 2026: the founder took every recommendation of the plan's §14; E0 being built) · Plan: [E-commerce](../spec/ecommerce.md) · Builds on: [0059](0059-fronts.md) (fronts), [0055](0055-dispatch-with-own-riders.md) and [0065](0065-riders-are-organisations.md) (riders), [0057](0057-stock-by-chat.md) and [0070](0070-stock-apart-from-products.md) (stock), [0045](0045-tally-in-taskiem.md) (the money log), [0068](0068-taskiem-for-everyone.md)

## Context

A business that sells from order forms and is paid on delivery has a chain of people between the form and the money: someone confirms each order with the buyer, an agent who holds the goods delivers it, the agent sends the money back, and the owner works out what was made. [Forms that sell](../spec/forms-that-sell.md) built the form and its follow-ups; riders, paying at the door, stock, staff and the money log were built before. The middle was not: an order is accepted by its owner and by nobody else, a delivery can only succeed, stock is counted in one place, and nothing says what a product, a sales person, a state or an advert made.

The founder asked on 6 December 2026 for an e-commerce area as Schools is an area, to stand against Sniper (sniper.ng), and on 7 December 2026 took each recommendation of the plan as the decision. This record writes down what the code will depend on.

## Decision

1. **E-commerce is a seventh area** (`ecommerce`), off for every business until an owner turns it on, as Schools is. It needs `storefront`, `orders`, `stock` and `money`, and turning it on turns them on. Off, its pages are hidden and its API refuses; nothing is deleted. Turning it on changes no order form: a form's orders go to the desk only once its owner chooses that for it.
2. **The first customer is a team**: sales people and delivery agents in several states. The order desk is built first (§14, 1).
3. **A sales person's Confirmed is the order's acceptance.** The order's own status is `accepted`, as an owner's yes makes it today; the desk changes who is asked, not what an order is. No step of a workflow confirms an order without a person's answer. An amount above which a manager is asked as well is a setting (§14, 2).
4. **An order is given to one person.** The desk gives each order to one sales person and keeps who holds it. A sales person sees the orders given to them and those buyers' details, never the business's other orders, its customers as a list, costs or profit, and cannot export.
5. **Two permissions and one built-in role.** `desk.work` (answer the orders given to me) and `desk.manage` (every order on the desk, giving and taking back, the blocked list, the desk's settings). **Sales person** is a built-in role holding `desk.work` alone, and the server refuses such a session every route but the desk's, as it does a Gate session at a school. A **Desk manager** role is offered when the area is turned on, as Bursar is for Schools.
6. **An agent is a rider with stock**, not a new record (§14, 3). Stock gains holders in E3; a business with no agents sees stock as before.
7. **The blocked list is a business's own**, kept as keyed hashes, never shared between businesses (§14, 4). A held order still reaches the desk.
8. **Commission is on orders delivered and paid**, never on orders confirmed (§14, 5).
9. **Where a buyer came from is a word on the seller's own link** (`?src=`), kept on the order. **No pixel and no conversion API** until a decision record of its own reverses forms that sell's "not tracking" for businesses that turn it on (§14, 6).
10. **A commitment fee** is a setting of an order form, off by default, for every buyer or for held orders only (§14, 7).
11. **A form left half-filled is never given to a sales person.** Its one follow-up message stands as built (§14, 8).
12. **Orders from other tools** reach the desk last, by a signed webhook and a file (§14, 9).
13. **Price and limits** are the founder's with the pricing in [billing](../billing.md); until set, the area is offered on every plan with no limit of its own (§14, 10).
14. **The words in the app** are E-commerce in settings, and **Desk**, **Agents** and **Profit** in the menu (§14, 11).

## What E0 builds

- The area's switch, with what it needs, in the areas API, the web's settings and the app's.
- `desk.work` and `desk.manage`; the Sales person role and its confinement; the Desk manager role offered.
- The desk's record of who holds an order, a platform connector `desk@1` that gives an order to a person, and the template `ecommerce-order`, whose first step is the desk in place of the owner's approval.
- The desk's page on the web with the orders given to me (everyone's for a manager), and Confirmed and Cancelled. The other answers, call-backs, rotation by who is clocked in and the chat cards are E1.
- The source word kept on an order.

## What E1 builds

- Not reached and Not now beside Confirmed and Cancelled, with call-backs, and lapsing as never reached or unanswered.
- The order's card in its holder's chat, and the answers as its buttons.
- A sweep that brings back call-backs, gives orders nobody holds, passes on an order nobody opened, and lapses what nobody answers.
- Rotation that gives nothing to someone clocked out.
- The desk in the phone app.

## What E2 builds

- A rider's Could not deliver, with a reason; the order back with its sales person, to try again or close.
- Orders held with a mark: the same order again, a blocked number, orders not taken before.
- The blocked list, kept as keyed hashes.
- A failed delivery does not change what an order's statuses are: the failure is kept on the delivery and on the desk (the plan's §23).

## What E3 builds

- What each rider holds of the business's stock, and what is on the way to one, kept beside the item's one count, which is unchanged.
- Sending stock to a rider, its arrival, what was lost on the way; counting and taking back.
- An order offered to a rider who holds the goods; Delivered lowers what they hold.

## What E4 builds

- A rider can keep their delivery fee from the cash they collect: they owe the rest, and the fee is not paid again.
- One transfer in the money log, counted once on a person's word, clears as many of a rider's orders as it covers.
- A rider's statement for a period, on the web and sent to their chat.

## What E5 builds

- What the desk made in a period, in total and by product, sales person, area, rider and source.
- Commission rules, earned only on orders delivered and paid.
- Sources with a link each, and what was spent on them entered by hand; the desk's line in the morning's summary.

## What E6 builds

- On an order form: one extra under its packages, discount codes, and a commitment fee paid when ordering by buyers who pay on delivery.
- Orders from other tools onto the desk: a signed webhook (WooCommerce, or a plain shape) and a CSV file.
- Left for later: the offer on the status page after ordering, and a commitment fee for held orders only.

## Consequences

- An order form on the desk depends on a sales person being there to answer: an unopened order passes on, an unanswered one lapses after three days, and a manager sees every waiting order and may answer or give it to someone else.
- The Sales person role is a second confined role beside Gate; both are held by one list of what a confined session may reach, so a third is a row, not new code.
