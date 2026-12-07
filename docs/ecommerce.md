# E-commerce

For a business that sells from order forms and is paid on delivery, with people who call each buyer to confirm before anything is sent. The plan is [the e-commerce spec](spec/ecommerce.md) and the decisions are in [0075](decisions/0075-ecommerce-area.md). This page says what is built; today that is the first phase, the **order desk**.

## Turning it on

E-commerce is one of the [parts of Taskiem a business uses](guide/what-your-business-uses.md), off until an owner turns it on in **Settings → What your business uses**. It needs the online shop, orders, stock and money, and turns them on with it. Turning it off hides the desk and refuses its API; nothing is deleted, and turning it on again brings everything back.

Turning it on changes no order form. A form's orders go to the desk only when you put that form on it.

## The people

| Role | What they can do |
| --- | --- |
| **Sales person** (`sales`) | Answer the orders given to them. Their session shows the desk and nothing else: not your other orders, not your customers as a list, not costs or reports. The server refuses everything else, it is not only hidden. |
| **Desk manager** (offered when you turn the area on, where your plan has custom roles) | See every order on the desk, give an order to somebody else, answer any order. |
| Owner and admin | Everything a desk manager can, and putting forms on the desk. |
| Operator | Answer orders given to them, beside their other work. |

Add a sales person as you add any member, with the role **Sales person**.

## Putting a form on the desk

On the **Desk** page, an owner chooses **Use the order desk** beside an order form (the home page's, or any page's own). The form's workflow is then made from the template *Orders confirmed by your sales people, delivered by your agents* (`ecommerce-order`) and published in place of the one it had:

1. Each new order is **given to one sales person**: the one holding the fewest unanswered orders.
2. That person opens the order, sees the buyer's name, phone and address, and calls.
3. **Confirmed** accepts the order, exactly as your own Accept does: the customer is told, payment is asked for where the form takes it, and an order for delivery is offered to your riders.
4. **Cancelled** (with a reason: changed their mind, the price, ordered by mistake, wrong number, bought elsewhere already, or a fake order) declines it, and the customer is told.
5. An order nobody answers in three days lapses and is declined.

If the form starts a workflow you made yourself, you are asked before it is replaced.

## What a sales person sees

Only the orders given to them. The list shows what was ordered, the total, where it goes and where the buyer came from, never a phone number; the buyer's details show when an order is opened, and the first time each person opens an order's details is in your audit log.

A manager sees every order with who holds it, and can give an unanswered order to another person or take it back.

## In the phone app

A sales person who signs in to the app sees the orders given to them, each with what was ordered, the total and where it goes, and nothing else of the business. Calling the buyer and answering are on the web for now: they open Taskiem in a browser and sign in there.

## Where a buyer came from

Add `?src=` and a short word to an order form's link, a different word for each place you share it: `…/a/order?src=ig-ad1`, `…/a/order?src=whatsapp-status`. The word is kept on the order and shown on the desk. It is your own word on your own link: no pixel, no cookie, nothing sent to an advertising company. Lower-case letters, digits, `-` and `_`, forty at most; anything else is ignored.

## In workflows

- `desk@1 give` gives an order (`reference`) to a sales person, or to a named one (`to`). It answers `given` with the person, `nobody` when no one works the desk, or the answer the order already has.
- The signal `desk.answered` arrives when the order is answered, with `reference`, `status` (`confirmed` or `cancelled`), `reason` and `by`.
- An order's `trigger.body.source` is its source word, when it has one.

## The API

`/v1/desk/*` in the [API reference](sdk.md): the orders, one order with its buyer, the answer, giving an order, the people, and the forms. `GET /v1/me` says `sales_only` for a sales person's session.

## Not yet

The other answers (no answer, call back, switched off), call-back reminders, the desk in the phone app and in chat, agents who hold stock, remittance, and profit by product, person, state and source are the plan's next phases.
