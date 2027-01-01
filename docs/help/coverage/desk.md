# Desk: everything in it

Selling by order form with people who call each buyer first, the riders who carry the goods, and the cash and stock they hold.

## The order desk

What the desk is, turning it on, and how orders reach the people who call buyers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Turn E-commerce on or off for the business (the desk, agents and profit; off until an owner turns it on) | Setting | Settings, "What your business uses", E-commerce | No | No | `desk/order-desk.md` | Written | `area:ecommerce` |
| The Sales person role: sees only the orders given to them, and nothing else | Setting | Staff, "Add staff", "What they do", "Sales person"; or Members & keys | Today, Your team, Staff, "Add staff" | `add Bisi 0803 777 1201 as sales` | `desk/order-desk.md` | Written | `role:sales` |
| The Desk: orders waiting for a call | Screen | Desk (menu) | The app opens on the Desk for a sales person; owners and managers have no Desk page | Orders given to you come as cards | `desk/order-desk.md` | Written | `route:/desk` `phone:app/sales_desk#SalesDeskScreen` |
| Show orders to call, to call back, confirmed, cancelled, that could not be delivered, held, or all | Action | Desk: To call, To call back, Confirmed, Cancelled, Could not deliver, Held, All | Desk, chips: To call, Call back, Not delivered | No | `desk/order-desk.md` | Written | `web/src/lib/desk.ts` `phone:app/sales_desk#SalesDeskScreen` |
| One order on the desk: the buyer, their number and address, and what they ordered | Screen | Desk, an order | Desk, tap an order | The order's card | `desk/order-desk.md` | Written | `web:pages/Desk#DeskOrderOpen` `phone:app/sales_desk#DeskOrderPage` |
| Call the buyer | Action | Desk, an order, the phone number | Desk, an order, "Tap to call" | The number is on the card | `desk/order-desk.md` | Written | `web:pages/Desk#DeskOrderOpen` `phone:app/sales_desk#DeskOrderPage` |
| A sales person's own last 30 days | Screen | Desk, top of the page | No | In the morning summary | `desk/order-desk.md` | Written | `web/src/pages/Desk.tsx` `api/desk_briefing.go` |
| How many orders were confirmed in 7 days, and how fast the first call was | Screen | Desk, top of the page, for managers | No | In the morning summary | `desk/order-desk.md` | Written | `web/src/pages/Desk.tsx` |
| Link your WhatsApp or Telegram to get your orders there | Action | Desk (sales person), "Get your orders in your chat" | Desk, "Get your orders in your chat" | No | `desk/order-desk.md` | Written | `web/src/pages/Desk.tsx` |
| Stop or start your own morning summary, for a person who is only a sales person | Setting | Desk, "Get your orders in your chat", "Send me the morning summary" | Desk, "Morning summary" | No | `desk/order-desk.md` | Written | `api:PUT /v1/desk/briefing` `web:pages/Desk#DeskBriefing` `phone:app/sales_desk#SalesDeskScreen` |
| A new order is given to you | Message | Bell, but a person who is only a sales person has no bell | Bell, but a person who is only a sales person has no bell | A card with Confirmed, Not reached and More, on WhatsApp, Telegram or Slack; else in the Taskiem chat, for a person who has another role too | `desk/order-desk.md` | Written | `bell:api/desk_work#deskTell` |
| An order was passed on because nobody opened it for 30 minutes, told to managers | Message | Bell | Bell | To managers, in the chat each linked | `desk/order-desk.md` | Written | `bell:api/desk_work#deskTickTenant` |
| An order was given on because the person may no longer work the desk, told to managers | Message | Bell | Bell | To managers, in the chat each linked | `desk/order-desk.md` | Written | `bell:api/desk_work#deskTickTenant` |
| The desk in the morning summary: orders to call, delivered, adverts, cash with riders and what is running out | Message | No | No | On WhatsApp or Telegram, from 7:00 | `desk/order-desk.md` | Written | `engine/desk/briefing.go` `api/desk_briefing.go` |
| An order not opened in 30 minutes passes to the next person, between 8am and 8pm, once round | Limit | The same | The same | The same | `desk/order-desk.md` | Written | `api/desk_work.go` |
| An order nobody answers lapses after 3 days, and no order waits longer than 14 days | Limit | The same | The same | The same | `desk/order-desk.md` | Written | `engine/desk/desk.go` |
| Add a Desk manager role when turning E-commerce on (needs a plan with roles of your own) | Setting | Settings, "What your business uses", E-commerce, "Add a Desk manager role" | No | No | `desk/order-desk.md` | Written | `web/src/pages/Areas.tsx` |
| Who gets the next order: the fewest waiting, then who waited longest; once anyone on the desk has clocked in, those clocked out get none for 14 days | Limit | The same | The same | The same | `desk/order-desk.md` | Written | `engine/desk/desk.go` |
| An order nobody can take waits as "Given to nobody yet" and is given by itself later; managers are told | Limit | The same | No | No | `desk/order-desk.md` | Written | `engine/desk/desk.go` |
| An order has nobody to call the buyer, or is held because the number is blocked, told to managers | Message | Bell | Bell | No | `desk/order-desk.md` | Written | `api/desk_work.go` |
| Turning E-commerce off: orders that come meanwhile never reach the desk | Limit | The same | The same | The same | `desk/order-desk.md` | Written | `engine/areas/areas.go` |
| A desk list shows 100 orders at most | Limit | The same | The same | No | `desk/order-desk.md` | Written | `engine/desk/desk.go` |

## Answering an order after you call

The four answers a sales person gives, and what each does.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say the buyer confirmed ("Confirmed") | Action | Desk, an order, "Confirmed" | Desk, an order, "Confirmed" | Tap "Confirmed" on the order's card | `desk/answering-orders.md` | Written | `api:POST /v1/desk/orders/{reference}/answer` `web:pages/Desk#DeskOrderOpen` `phone:app/sales_desk#DeskOrderPage` |
| Say you could not reach the buyer ("Not reached") | Action | Desk, an order, "Not reached" | Desk, an order, "Not reached" | Tap "Not reached" on the order's card | `desk/answering-orders.md` | Written | `api:POST /v1/desk/orders/{reference}/answer` |
| Keep it for the day the buyer wants ("Not now") | Action | Desk, an order, "Not now", "Which day does the buyer want it?", "Keep it for that day" | Desk, an order, "Not now", then the day | Tap "More", "Not now", then Tomorrow, In 3 days or In a week | `desk/answering-orders.md` | Written | `api:POST /v1/desk/orders/{reference}/answer` |
| Cancel it and say why ("Cancelled") | Action | Desk, an order, "Cancelled", "Why was it cancelled?" | Desk, an order, "Cancelled", then why | Tap "More", "Cancelled", then why | `desk/answering-orders.md` | Written | `api:POST /v1/desk/orders/{reference}/answer` |
| Give an order to another sales person, or take it back | Action | Desk, an order, "Give it to" | No | No | `desk/answering-orders.md` | Written | `api:POST /v1/desk/orders/{reference}/give` `web:pages/Desk#DeskOrderOpen` |
| The buyer is told that you tried to call, after the first call that did not reach them | Message | No | No | To the buyer, by SMS or email, or in the chat they ordered from | `desk/answering-orders.md` | Written | `api/desk_work.go` |
| The buyer is told their order is confirmed (or accepted, with a link to pay) or cancelled | Message | No | No | To the buyer, by SMS or email, or in the chat they ordered from | `desk/answering-orders.md` | Written | `api/desk_work.go` |
| Not reached comes back after 1 hour, then 3 hours, then the next morning at 8am; the fourth time the order ends | Limit | The same | The same | The same | `desk/answering-orders.md` | Written | `engine/desk/desk.go` |
| The buyer may ask to be called up to 10 days ahead, and no more than 11 days after the order came | Limit | The same | The same | The same | `desk/answering-orders.md` | Written | `engine/desk/desk.go` |
| An order put aside is back to call ("Call again"), told to its sales person | Message | Bell, but a person who is only a sales person has no bell | Bell, but a person who is only a sales person has no bell | The card again, with Confirmed, Not reached and More | `desk/answering-orders.md` | Written | `bell:api/desk_work#deskTell` |
| Accept and Decline on Orders do not work for an order on the desk | Limit | Orders, an order on the desk | The same | The same | `desk/answering-orders.md` | Written | `api/order_batch.go` |

## When a delivery fails

An order a rider could not deliver: sending it again or closing it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send it out again now ("Try again") | Action | Desk, Could not deliver, an order, "Try again" | Desk, Not delivered, an order, "Try again" | Tap "Try again" | `desk/failed-deliveries.md` | Written | `api:POST /v1/desk/orders/{reference}/delivery` `web:pages/Desk#DeskOrderOpen` `phone:app/sales_desk#DeskOrderPage` |
| Send it out on another day ("Try on a day") | Action | Desk, an order, "Try on a day", "Send it out that day" | Desk, an order, "Try on a day", then the day | Tap "Try tomorrow" | `desk/failed-deliveries.md` | Written | `api:POST /v1/desk/orders/{reference}/delivery` |
| Close it, which cancels the order ("Close it") | Action | Desk, an order, "Close it" | Desk, an order, "Close it" | Tap "Close it" | `desk/failed-deliveries.md` | Written | `api:POST /v1/desk/orders/{reference}/delivery` |
| A rider could not deliver your order, and why, told to its sales person | Message | Bell, but a person who is only a sales person has no bell | Bell, but a person who is only a sales person has no bell | With Try again, Try tomorrow and Close it, on WhatsApp, Telegram or Slack | `desk/failed-deliveries.md` | Written | `bell:api/desk_work#DeskCouldNot` `bell:api/desk_work#deskSend` |
| An order failed twice, or failed once and has nobody on the desk, told to managers | Message | Bell | Bell | To managers, in the chat each linked | `desk/failed-deliveries.md` | Written | `bell:api/desk_work#DeskCouldNot` |
| A delivery failed once and nobody decided for a day, told to managers and its sales person | Message | Bell | Bell | In the chat each linked | `desk/failed-deliveries.md` | Written | `bell:api/desk_work#deskFailedIdleTx` |
| The buyer is told the new day of a delivery that failed | Message | No | No | By SMS or email, or the chat they ordered in | `desk/failed-deliveries.md` | Written | `api/desk_work.go` |
| An order that was to go out again could not be offered to a rider | Message | Bell | Bell | With Try again and Close it | `desk/failed-deliveries.md` | Written | `bell:api/desk_work#deskSend` |
| After two failed deliveries only a manager sends it out again; with no word for a day it closes | Limit | The same | Only on the web | The same | `desk/failed-deliveries.md` | Written | `engine/desk/desk.go` |
| Try again and Try on a day ask the rider who had it last, or another one if they no longer ride for you | Limit | The same | The same | The same | `desk/failed-deliveries.md` | Written | `api/desk_work.go` |
| The buyer is told when an order closes after a failed delivery, and nothing when a delivery fails | Limit | The same | The same | The same | `desk/failed-deliveries.md` | Written | `api/desk_work.go` |
| An order closed by itself, after three days without an answer or two failed deliveries, told to managers and its sales person | Message | Bell | Bell | In the chat each linked | `desk/failed-deliveries.md` | Written | `bell:api/desk_work#deskEnded` |

## Repeat and blocked buyers

Orders held or marked because of the number they came from.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Block a number from an order ("Block this number") | Action | Desk, an order, "Block this number" | No | No | `desk/blocked-numbers.md` | Written | `api:POST /v1/desk/orders/{reference}/block` `web:pages/Desk#DeskOrderOpen` |
| Block a number by typing it | Action | Desk, Blocked numbers, "Block a number" | No | No | `desk/blocked-numbers.md` | Written | `api:POST /v1/desk/blocked` `web:pages/Desk#DeskBlockedList` |
| Take a number off the blocked list | Action | Desk, Blocked numbers, "Take off the list" | No | No | `desk/blocked-numbers.md` | Written | `api:DELETE /v1/desk/blocked/{id}` `web:pages/Desk#DeskBlockedList` |
| Keep two orders that look the same as two ("They are two orders") | Action | Desk, an order, "They are two orders" | No | No | `desk/blocked-numbers.md` | Written | `api:POST /v1/desk/orders/{reference}/release` `web:pages/Desk#DeskOrderOpen` |
| Let through an order from a blocked number | Action | Desk, Held, an order, "Let it through" | No | No | `desk/blocked-numbers.md` | Written | `api:POST /v1/desk/orders/{reference}/release` `web:pages/Desk#DeskOrderOpen` |
| A mark on an order: the same order again, earlier orders not taken, or let through from a blocked number | Screen | Desk, an order | Desk, an order | On the order's card | `desk/blocked-numbers.md` | Written | `web/src/lib/desk.ts` `mobile/lib/app/sales_desk.dart` `engine/desk/desk.go` |
| An order from a blocked number that is not let through in 3 days lapses | Limit | Desk, Held | No | No | `desk/blocked-numbers.md` | Written | `web:pages/Desk#DeskBlockedList` |
| Held orders from blocked numbers ("Held"); nobody is told when one is held | Screen | Desk, "Held", for managers | No | No | `desk/blocked-numbers.md` | Written | `web:pages/Desk#DeskOrderOpen` |
| Confirming one of two same orders closes the other, and the buyer is told of both | Limit | The same | The same | The same | `desk/blocked-numbers.md` | Written | `engine/desk/desk.go` |
| The blocked list shows no numbers, and the newest 500 entries | Limit | Desk, Blocked numbers | No | No | `desk/blocked-numbers.md` | Written | `engine/desk/desk.go` |

## Order forms on the desk

Putting an order form on the desk, and adding an extra product, a discount code box or a commitment fee.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send a form's orders to the desk ("Use the order desk") | Action | Desk, Order forms, "Use the order desk" | No | No | `desk/order-forms.md` | Written | `api:POST /v1/desk/forms` `web:pages/Desk#DeskForms` |
| The extra product, offered as a tick box under the packages; only a form that sells in packages shows it | Setting | Desk, Order forms, "More on this form", "The extra product" | No | No | `desk/order-forms.md` | Written | `api:PUT /v1/desk/forms/more` `web:pages/DeskMore#FormMoreSheet` |
| Its price with an order (₦) | Setting | More on this form, "Its price with an order (₦)" | No | No | `desk/order-forms.md` | Written | `web:pages/DeskMore#FormMoreSheet` |
| The words buyers read (optional, 60 letters) | Setting | More on this form, "The words buyers read (optional)" | No | No | `desk/order-forms.md` | Written | `web:pages/DeskMore#FormMoreSheet` |
| Ask buyers for a discount code | Setting | More on this form, "Ask buyers for a discount code" | No | No | `desk/order-forms.md` | Written | `web:pages/DeskMore#FormMoreSheet` |
| Paid when ordering, by buyers who pay on delivery (₦) (the commitment fee; empty for none) | Setting | More on this form, "Paid when ordering, by buyers who pay on delivery (₦)" | No | No | `desk/order-forms.md` | Written | `web:pages/DeskMore#FormMoreSheet` |
| Replace a workflow you made yourself when a form goes on the desk ("Replace this form's workflow?") | Action | Desk, Order forms, "Use the order desk", then "Use the order desk" or "Keep it" | No | No | `desk/order-forms.md` | Written | `api:POST /v1/desk/forms` `web:pages/Desk#DeskForms` |
| A form cannot be taken off the desk again | Limit | Desk, Order forms | No | No | `desk/order-forms.md` | Written | `api/desk.go` |
| Take the extra, use a code, or pay the commitment fee, as a customer | Action | The order form, and the order's page | The same | No | `desk/order-forms.md` | Written | `engine/publicweb/packages.go` `engine/publicweb/status.go` |
| A commitment fee needs a verified business, a form whose buyers may pay at the door, and a way to be paid online | Limit | More on this form | No | No | `desk/order-forms.md` | Written | `api:PUT /v1/desk/forms/more` |

## Discount codes

Words buyers type on an order form to pay less.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Discount codes, and what each has brought | Screen | Desk, Discount codes | No | No | `desk/discount-codes.md` | Written | `web/src/pages/DeskMore.tsx` |
| Add a discount code | Action | Desk, Discount codes, "Add a code" | No | No | `desk/discount-codes.md` | Written | `api:POST /v1/desk/codes` `web:pages/DeskMore#AddCode` |
| Code: the word buyers type ("The code") | Setting | Add a code, "The code" | No | No | `desk/discount-codes.md` | Written | `web:pages/DeskMore#AddCode` |
| Code: What it takes off (A percent of the goods, or An amount) | Setting | Add a code, "What it takes off" | No | No | `desk/discount-codes.md` | Written | `web:pages/DeskMore#AddCode` |
| Code: Percent off, or Amount off (₦) | Setting | Add a code, "Percent off" or "Amount off (₦)" | No | No | `desk/discount-codes.md` | Written | `web:pages/DeskMore#AddCode` |
| Code: Last day it works (optional) | Setting | Add a code, "Last day it works (optional)" | No | No | `desk/discount-codes.md` | Written | `web:pages/DeskMore#AddCode` |
| Code: How many orders may use it (optional) | Setting | Add a code, "How many orders may use it (optional)" | No | No | `desk/discount-codes.md` | Written | `web:pages/DeskMore#AddCode` |
| Switch a code off or on | Action | Discount codes, "Switch off", "Switch on" | No | No | `desk/discount-codes.md` | Written | `api:POST /v1/desk/codes` `web/src/pages/DeskMore.tsx` |
| Remove a code | Action | Discount codes, "Remove" | No | No | `desk/discount-codes.md` | Written | `api:DELETE /v1/desk/codes/{code}` |
| A code is 3 to 20 letters and numbers | Limit | Add a code | No | No | `desk/discount-codes.md` | Written | `engine/desk/codes.go` |
| A buyer types a code when ordering ("Have a code?") | Action | The shop's order form | The shop's order form, in the browser | No | `desk/discount-codes.md` | Written | `engine/publicweb/packages.go` |
| A code is refused ("That code cannot be used.") | Message | The shop's order form | The shop's order form, in the browser | No | `desk/discount-codes.md` | Written | `engine/publicweb/packages.go` |
| Change what a code takes off, its last day or its limit | Action | Discount codes, "Change" | No | No | `desk/discount-codes.md` | Written | `api:POST /v1/desk/codes` |
| A code for some products only | Action | No | No | No | `desk/discount-codes.md` | Written | `engine/desk/codes.go` |
| A business keeps up to 200 codes | Limit | Add a code | No | No | `desk/discount-codes.md` | Written | `engine/desk/codes.go` |

## Orders from other tools

Bringing in orders from WooCommerce, another tool or a file.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Links for other tools, and how many orders each brought | Screen | Desk, "Orders from other tools" | No | No | `desk/orders-from-other-tools.md` | Written | `web:pages/DeskMore#DeskInbound` |
| Add a link for a tool | Action | Orders from other tools, "Add a link for a tool" | No | No | `desk/orders-from-other-tools.md` | Written | `api:POST /v1/desk/inbound` `web:pages/DeskMore#AddHook` |
| Link: Name | Setting | Add a link for a tool, "Name" | No | No | `desk/orders-from-other-tools.md` | Written | `web:pages/DeskMore#AddHook` |
| Link: What sends the orders (WooCommerce or Another tool) | Setting | Add a link for a tool, "What sends the orders" | No | No | `desk/orders-from-other-tools.md` | Written | `web:pages/DeskMore#AddHook` |
| Link: The form its orders join (only with more than one form) | Setting | Add a link for a tool, "The form its orders join" | No | No | `desk/orders-from-other-tools.md` | Written | `web:pages/DeskMore#AddHook` |
| The link and its secret, shown only once | Screen | After adding, "Your link is ready" | No | No | `desk/orders-from-other-tools.md` | Written | `web:pages/DeskMore#DeskInbound` |
| Remove a link | Action | Orders from other tools, "Remove" | No | No | `desk/orders-from-other-tools.md` | Written | `api:DELETE /v1/desk/inbound/{id}` |
| Bring in orders from a file ("Bring in a file") | Action | Orders from other tools, "Bring in a file" | No | No | `desk/orders-from-other-tools.md` | Written | `api:POST /v1/desk/orders/import` `web:pages/DeskMore#DeskInbound` |
| A file is a CSV of at most 500 orders and 1 MB | Limit | Bring in a file | No | No | `desk/orders-from-other-tools.md` | Written | `api/desk_inbound.go` |
| Which WooCommerce orders are taken, and which are left | Limit | No | No | No | `desk/orders-from-other-tools.md` | Written | `api/desk_inbound.go` |
| An order from another tool could not come in, or was cancelled there, told to managers | Message | Bell | Bell | To managers, in the chat each linked | `desk/orders-from-other-tools.md` | Written | `bell:api/desk_inbound#inboundOrder` |
| The columns of a file, and why a row could not be read | Screen | Orders from other tools, after "Bring in a file" | No | No | `desk/orders-from-other-tools.md` | Written | `api/desk_inbound.go` |
| A business has at most 10 links | Limit | Add a link for a tool | No | No | `desk/orders-from-other-tools.md` | Written | `api/desk_inbound.go` |
| An order from another tool has at most 50 lines and 256 KB | Limit | No | No | No | `desk/orders-from-other-tools.md` | Written | `engine/storefront/outside.go` `api/desk_inbound.go` |

## Agents who hold your stock

Riders who keep some of your goods: sending stock, counting it, and taking it back.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Agents: your riders, what each holds, what was lost and what each owes | Screen | E-commerce, Agents | No | No | `desk/agents.md` | Written | `route:/desk/agents` |
| Send stock to a rider | Action | Agents, "Send stock" | No | No | `desk/agents.md` | Written | `api:POST /v1/desk/agents/sendings` `web:pages/DeskAgents#SendStock` |
| Sending: Rider, What and How many | Setting | Send stock, "Rider", "What", "How many" | No | No | `desk/agents.md` | Written | `web:pages/DeskAgents#SendStock` |
| Sending: Sent by (optional) | Setting | Send stock, "Sent by (optional)" | No | No | `desk/agents.md` | Written | `web:pages/DeskAgents#SendStock` |
| Sending: Waybill number (optional) | Setting | Send stock, "Waybill number (optional)" | No | No | `desk/agents.md` | Written | `web:pages/DeskAgents#SendStock` |
| Stock on the way to riders | Screen | Agents, "On the way" | No | No | `desk/agents.md` | Written | `web/src/pages/DeskAgents.tsx` |
| Say it all arrived | Action | Agents, "It all arrived" | No | The rider taps "It arrived" | `desk/agents.md` | Written | `api:POST /v1/desk/agents/sendings/{id}/arrived` |
| Say how many came when some did not | Action | Agents, "Not all came" or "Record how many came" | No | The rider taps "Not all came", then you record how many on the web | `desk/agents.md` | Written | `api:POST /v1/desk/agents/sendings/{id}/arrived` `web:pages/DeskAgents#HowManyCame` |
| Count what a rider holds (only downwards; the rest is lost) | Action | Agents, a rider, "Count" | No | No | `desk/agents.md` | Written | `api:POST /v1/desk/agents/{rider}/count` `web:pages/DeskAgents#ChangeHolding` |
| Take stock back from a rider | Action | Agents, a rider, "Take back" | No | No | `desk/agents.md` | Written | `api:POST /v1/desk/agents/{rider}/return` `web:pages/DeskAgents#ChangeHolding` |
| Stock is on its way to a rider | Message | No | No | To the rider on WhatsApp or Telegram, with "It arrived" and "Not all came" | `desk/agents.md` | Written | `api/desk_agents.go` |
| A rider says not all the stock came, told to managers | Message | Bell | A notification, where alerts are on | To managers, in the chat each linked | `desk/agents.md` | Written | `bell:api/desk_agents#riderStockPress` |
| Stock recorded as lost, told to the rider | Message | No | No | The rider's chat | `desk/agents.md` | Written | `api/desk_agents.go` |
| At most 1,000,000 of an item in one sending | Limit | Send stock | No | No | `desk/agents.md` | Written | `engine/riderstock/riderstock.go` |
| How well a rider delivers in the last 30 days, and the stock they lost | Screen | Agents, "Your riders" | No | No | `desk/agents.md` | Written | `web/src/lib/agents.ts` |
| How many days a rider's stock will last ("7 days left at their pace") | Screen | Agents, a rider's item | No | No | `desk/agents.md` | Written | `web/src/lib/daysleft.ts` |
| Cancel a sending | Action | No | No | No | `desk/agents.md` | Written | `api/desk_agents.go` |
| The carrier and the waybill number are at most 80 letters | Limit | Send stock | No | No | `desk/agents.md` | Written | `engine/riderstock/riderstock.go` |
| An order goes to a rider who holds all of its goods in the area | Limit | No | No | No | `desk/agents.md` | Written | `engine/dispatch/dispatch.go` |

## Cash with riders

Money riders took at the door: what they owe, how it comes back, and being told when it is late.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cash with riders: what came back today and what is still with them | Screen | Agents, "Cash with riders"; or Pay riders, "Cash riders owe" | Pay riders, "Cash they owe you" | In the morning summary on WhatsApp or Telegram | `desk/cash-with-riders.md` | Written | `web/src/pages/DeskAgents.tsx` |
| A rider's money in 7, 30 or 90 days | Screen | Agents, a rider, "Money" | No | No | `desk/cash-with-riders.md` | Written | `web:pages/DeskAgents#RiderMoney` |
| Count a transfer you received as the rider's cash | Action | A rider's money, "Count this transfer" | No | No | `desk/cash-with-riders.md` | Written | `api:POST /v1/desk/agents/{rider}/remit` `web:pages/DeskAgents#RiderMoney` |
| Record cash a rider handed in | Action | Agents, a rider, Money, "Record cash"; or Pay riders, "Record cash handed in" | Pay riders, "Handed in" | No | `desk/cash-with-riders.md` | Written | `api:POST /v1/desk/agents/{rider}/remit` `api:POST /v1/riders/{id}/remit` `web:pages/Dispatch#RemitModal` `phone:chat/riders_page#_Remit` |
| Keeps their delivery fee from the cash | Setting | A rider's money, "Keeps their delivery fee from the cash" | No | No | `desk/cash-with-riders.md` | Written | `api:PATCH /v1/desk/agents/{rider}` `web:pages/DeskAgents#RiderMoney` |
| Send a rider their statement | Action | A rider's money, "Send to their chat" | No | The rider gets it in their chat | `desk/cash-with-riders.md` | Written | `api:POST /v1/desk/agents/{rider}/statement/send` |
| Days a rider may hold cash (1 to 30, starts at 2) | Setting | Agents, Cash with riders, "Change when you are told" | No | No | `desk/cash-with-riders.md` | Written | `api:PUT /v1/desk/agents/late-cash` `web:pages/DeskAgents#LateCashLimit` |
| A rider has held your cash past the days you set | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/cash-with-riders.md` | Written | `engine/dispatch/cash.go` |
| A rider owes more cash than you allow | Message | Money leaks | Money leaks | In the chat with Taskiem | `desk/cash-with-riders.md` | Written | `engine/leaks/leaks.go` |
| A transfer whose words name the order counts by itself, within 14 days | Limit | Agents, a rider, "Money" | No | No | `desk/cash-with-riders.md` | Written | `engine/dispatch/door.go` |
| Recorded cash and counted transfers cannot be undone | Limit | Agents, a rider, "Money"; Pay riders | Pay riders | No | `desk/cash-with-riders.md` | Written | `web:pages/DeskAgents#RiderMoney` `engine/dispatch/door.go` |
| Cash that fees cover is taken off what the rider owes | Limit | Agents, a rider, Money, "Set against their pay" | Pay riders, "less … cash" | No | `desk/cash-with-riders.md` | Written | `engine/dispatch/payouts.go` `engine/dispatch/statement.go` |

## Profit from the desk

What orders made after goods, delivery, adverts and sales people, and which people and adverts do best.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Profit in the last 7, 30 or 90 days | Screen | E-commerce, Profit | No | The main figures of yesterday are in the morning summary | `desk/profit.md` | Written | `route:/desk/profit` `web:pages/DeskProfit#DeskProfitPage` |
| Why orders were cancelled | Screen | Profit, "Why orders were cancelled" | No | No | `desk/profit.md` | Written | `web/src/pages/DeskProfit.tsx` |
| Why deliveries failed | Screen | Profit, "Why deliveries failed" | No | No | `desk/profit.md` | Written | `web/src/pages/DeskProfit.tsx` |
| Results by product, sales person, area, rider, source or discount code | Screen | Profit, "By product" and the lists after it | No | No | `desk/profit.md` | Written | `web/src/lib/profit.ts` |
| From visit to delivered: how many who opened a form ordered | Screen | Profit, "From visit to delivered", By form or By source | No | No | `desk/profit.md` | Written | `web/src/pages/DeskProfit.tsx` `engine/desk/funnel.go` |
| What sales people earn for each delivered and paid order | Screen | Profit, "What sales people earn" | No | No | `desk/profit.md` | Written | `web/src/pages/DeskProfit.tsx` |
| What each sales person earns: Nothing, An amount for each order, or A percent of what the buyer paid | Setting | Profit, "Change what they earn" | No | No | `desk/profit.md` | Written | `api:PUT /v1/desk/commission` `web:pages/DeskProfit#CommissionForm` |
| How sales, goods, delivery, adverts and sales people make Made or Lost | Screen | Profit, "In all" | No | No | `desk/profit.md` | Written | `engine/desk/profit.go` |
| Shares confirmed, delivered and refused, First call, Confirmed in, Average order, Repeat buyers | Screen | Profit, "In all" | No | No | `desk/profit.md` | Written | `web/src/lib/profit.ts` `engine/desk/hours.go` |
| A sales person's own last 30 days and what they earned | Screen | Desk, at the top | No | No | `desk/profit.md` | Written | `api/desk_profit.go` |
| Costs are hidden from a desk manager who may not see the business's money | Limit | Profit | No | No | `desk/profit.md` | Written | `api/desk_profit.go` |
| An order counts as delivered when a rider or you delivered it, or the buyer collected it | Limit | Profit | No | No | `desk/profit.md` | Written | `engine/desk/profit.go` |
| A rule pays at most ₦1,000,000 an order, or 100 percent | Limit | Change what they earn | No | No | `desk/profit.md` | Written | `engine/desk/profit.go` |
| At most 20,000 orders on one page | Limit | Profit | No | No | `desk/profit.md` | Written | `engine/desk/profit.go` |

## Where buyers come from

A link for each advert or marketer, and what you spent on it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Where buyers come from, with a link for each advert or marketer | Screen | Profit, "Where buyers come from", "Copy link" | No | No | `desk/adverts-and-marketers.md` | Written | `web/src/pages/DeskProfit.tsx` |
| Add an advert or marketer ("Add a source") | Action | Where buyers come from, "Add a source" | No | No | `desk/adverts-and-marketers.md` | Written | `api:POST /v1/desk/sources` `web:pages/DeskProfit#AddSource` |
| Source: This is a marketer | Setting | Add a source, "This is a marketer" | No | No | `desk/adverts-and-marketers.md` | Written | `web:pages/DeskProfit#AddSource` |
| Remove a source, and what was entered as spent on it | Action | Where buyers come from, "Remove" | No | No | `desk/adverts-and-marketers.md` | Written | `api:DELETE /v1/desk/sources/{word}` |
| Enter what you spent on it, for a day or the whole month | Action | A source, "Enter spending" | No | No | `desk/adverts-and-marketers.md` | Written | `api:POST /v1/desk/sources/{word}/spend` `web:pages/DeskProfit#EnterSpend` |
| Spending: This is for the whole month | Setting | Enter spending, "This is for the whole month" | No | No | `desk/adverts-and-marketers.md` | Written | `web:pages/DeskProfit#EnterSpend` |
| Take back an amount you entered | Action | A source, the amount, "Remove" | No | No | `desk/adverts-and-marketers.md` | Written | `api:DELETE /v1/desk/sources/spend/{id}` |
| A source's name is at most 80 letters, and a business keeps up to 200 | Limit | Add a source | No | No | `desk/adverts-and-marketers.md` | Written | `engine/desk/profit.go` |
| Source: Name, and the word made from it | Setting | Add a source, "Name" | No | No | `desk/adverts-and-marketers.md` | Written | `web:pages/DeskProfit#AddSource` `engine/desk/profit.go` |
| Which links keep the source: an order form's address and a One product page do, the home page does not | Limit | Where buyers come from | No | No | `desk/adverts-and-marketers.md` | Written | `engine/publicweb/forms.go` `engine/publicweb/oneproduct.go` |
| Change a source's name | Action | A source, "Rename" | No | No | `desk/adverts-and-marketers.md` | Written | `engine/desk/profit.go` |
| What each order cost in adverts, and what each naira brought | Screen | Profit, "By source" | No | A line in the morning summary | `desk/adverts-and-marketers.md` | Written | `web/src/lib/profit.ts` `engine/desk/briefing.go` |
| Spending cannot be for a day to come, or more than two years back | Limit | Enter spending | No | No | `desk/adverts-and-marketers.md` | Written | `engine/desk/profit.go` |

## Your riders

Adding the people who deliver for you, and seeing who is free.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Riders: who is free, busy, off or on leave | Screen | Storefront, tab Riders (cashiers and shift managers: Orders, "All customer orders", Riders) | Riders, from the "Deliveries" tile of the morning summary, or "Add a rider" while giving an order | Type `riders`, `free riders` or `rider Musa` | `desk/riders.md` | Written | `route:/storefront/riders` `phone:chat/riders_page#RidersPage` `chat:riders.list` |
| Add a rider | Action | Riders, "Add a rider" | Riders, "+" | Type `add rider Musa 0803 123 4567 Ikeja` | `desk/riders.md` | Written | `api:POST /v1/riders` `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` `chat:riders.add` |
| Change a rider | Action | Riders, a rider, "Change" | Riders, a rider, "Change" | No | `desk/riders.md` | Written | `api:PATCH /v1/riders/{id}` `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: Name and Mobile number (the number cannot be changed later) | Setting | Add a rider, "Name", "Mobile number" | Add a rider, "Name", "Mobile number" | Said when adding | `desk/riders.md` | Written | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: Areas they cover | Setting | Add or change a rider, "Areas they cover" | Add or change a rider, "Areas they cover" | Said after the number when adding | `desk/riders.md` | Written | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: Fee per delivery (₦) | Setting | Add or change a rider, "Fee per delivery (₦)" | Add or change a rider, "Fee per delivery" | No | `desk/riders.md` | Written | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: On leave (keep them, but offer them nothing) | Setting | Change a rider, "On leave" | Change a rider, "On leave" | No | `desk/riders.md` | Written | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Retire a rider | Action | Riders, a rider, "Retire" | Riders, a rider, "Retire" | No | `desk/riders.md` | Written | `api:POST /v1/riders/{id}/retire` |
| See retired riders | Action | Riders, "Show retired riders" | Riders, chips: Current, Retired | No | `desk/riders.md` | Written | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| Send a rider the joining link again | Action | Riders, a rider, "Send the link again" | Riders, a rider, "Send the link again" | No | `desk/riders.md` | Written | `api:POST /v1/riders/{id}/invite` |
| Copy or share the link for riders | Action | Riders, "The link for riders", "Share on WhatsApp" | Riders, "The link for riders", "Share" | No | `desk/riders.md` | Written | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| The areas you deliver to and their fees | Screen | Riders, when adding a rider | Riders, "Areas and fees" | No | `desk/riders.md` | Written | `mobile/lib/chat/riders_page.dart` `web/src/pages/StorefrontRiders.tsx` |
| The rider gets a link by SMS to take your deliveries in chat | Message | No | No | An SMS to the rider | `desk/riders.md` | Written | `api:POST /v1/riders` `api:POST /v1/riders/{id}/invite` |
| A rider's ratings fall below your mark | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/riders.md` | Written | `engine/dispatch/dispatch.go` |
| A rider's name is at most 60 letters | Limit | The same | The same | The same | `desk/riders.md` | Written | `engine/riders/riders.go` |
| Wait 10 minutes before sending a rider's link again | Limit | The same | The same | No | `desk/riders.md` | Written | `engine/riders/riders.go` |
| Riders and deliveries need text messages, so the pages say so where Taskiem has none | Limit | The same | The same | The same | `desk/riders.md` | Written | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| Sales people do not see riders; shift managers and cashiers see them with the number partly hidden and no fee or link | Limit | Riders | Riders | `rider Musa` works; `riders` is refused | `desk/riders.md` | Written | `api/riders.go` `engine/access/access.go` |
| A rider who leaves three offers unanswered in a day is passed over until they answer something | Limit | Riders, "not answering offers today" | "not answering today", when giving an order | No | `desk/riders.md` | Written | `engine/riders/riders.go` `engine/dispatch/dispatch.go` |
| A rider whose number is a business on Taskiem is linked, or that business is asked to link | Action | Add a rider | Add a rider | When adding | `desk/riders.md` | Written | `api/riders.go` `api/whatsapp_riders.go` |
| Bring back a retired rider by adding the same number | Action | Riders, "Add a rider" | Riders, "+" | `add rider` | `desk/riders.md` | Written | `engine/riders/riders.go` |

## Giving orders to riders

Offering an order to a rider, following it to the door, and taking it back.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Deliveries: who has each order and how far it got | Screen | Storefront, tab Deliveries | Taskiem chat, "Deliveries" in the morning summary | Type `deliveries` | `desk/giving-orders-to-riders.md` | Written | `route:/storefront/deliveries` `web:pages/Dispatch#StorefrontDeliveries` `phone:chat/storefront_orders_page#DeliveriesPage` `chat:riders.today` |
| See deliveries under way now, or on another day | Action | Deliveries, "Under way now", "Day" | Deliveries, chips: Today, Under way now, Another day | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#StorefrontDeliveries` `phone:chat/storefront_orders_page#DeliveriesPage` |
| Offer an order to the next free rider | Action | An order, Delivery, "Offer to a free rider" | An order, "Offer to a free rider" | Type `order TK-A1B2C3 to any rider` | `desk/giving-orders-to-riders.md` | Written | `phone:chat/storefront_orders_page#OrderDelivery` `web/src/pages/Dispatch.tsx` |
| Give an order to a rider you choose | Action | An order, Delivery, "Choose the rider" | An order, "Choose the rider" | Type `order TK-A1B2C3 to Musa` | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#ChooseRider` `phone:chat/storefront_orders_page#OrderDelivery` `chat:riders.give` |
| Take an order back from a rider | Action | An order, Delivery, "Take it back" | An order, "Take it back" | Type `release TK-A1B2C3` | `desk/giving-orders-to-riders.md` | Written | `web/src/pages/Dispatch.tsx` `phone:chat/storefront_orders_page#OrderDelivery` `chat:riders.back` |
| The rider's photo from the door, where they were, and what they said | Screen | An order, Delivery, "See the photo from the door", "Where the rider was", "The rider said" | An order, the same words | No | `desk/giving-orders-to-riders.md` | Written | `web/src/pages/Dispatch.tsx` `phone:chat/storefront_orders_page#OrderDelivery` |
| Turn on deliveries, so confirmed orders go to riders by themselves | Action | Deliveries, "Turn on deliveries" | Deliveries, Offering orders, "Riders take orders by themselves" | Type `turn on deliveries` | `desk/giving-orders-to-riders.md` | Written | `api:POST /v1/dispatch/workflow` `web:pages/Dispatch#StorefrontDeliveries` `chat:riders.auto` |
| When an order is ready for a rider: Offer it to free riders in turn, or Ask me in chat who takes it | Setting | Deliveries, "How orders are offered" | Deliveries, "How orders are offered" | No | `desk/giving-orders-to-riders.md` | Written | `api:PUT /v1/dispatch/settings` `web:pages/Dispatch#DispatchSettingsModal` `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Minutes a rider has to accept (1 to 60, starts at 5) | Setting | How orders are offered, "Minutes a rider has to accept" | How orders are offered, "Minutes a rider has to accept" | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Minutes to pick up (5 to 240, starts at 20) | Setting | How orders are offered, "Minutes to pick up" | How orders are offered, "Minutes to pick up" | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Minutes to get to the customer (10 to 600, starts at 90) | Setting | How orders are offered, "Minutes to get to the customer" | How orders are offered, "Minutes to get to the customer" | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Ask riders for a photo at the door | Setting | How orders are offered, "Ask riders for a photo at the door" | How orders are offered, "Ask riders for a photo at the door" | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Cash a rider may owe (₦) (starts at ₦20,000) | Setting | How orders are offered, "Cash a rider may owe (₦)" | How orders are offered, "Cash a rider may owe (₦)" | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Tell me when a rider's rating falls below (1 to 5) (starts at 3) | Setting | How orders are offered, "Tell me when a rider's rating falls below (1 to 5)" | How orders are offered, the same words | No | `desk/giving-orders-to-riders.md` | Written | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| You are asked who takes an order | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, with how each rider stands; reply `order TK-A1B2C3 to Musa` | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| No rider took an order, a rider did not take it, or gave it back | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| A rider has not picked up or not arrived in the time you set | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| A rider is at the door and cannot reach the customer | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/said.go` |
| A rider says they collected less cash than was due | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/said.go` |
| A rider says a step they said by voice was wrong | Message | Bell | No bell; a phone notification if "Alerts" is on | On WhatsApp or Telegram, for owners who have that on | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/said.go` |
| The customer is told the order is on its way, at the door, and delivered, with a link to rate it | Message | No | No | To the customer, by SMS or email, or in their chat with you | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| The customer is told the rider is at the door and could not reach them | Message | No | No | To the customer, by SMS or email, or in their chat with you | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/said.go` |
| The customer is given an account number to pay at the door, and told when it is paid | Message | No | No | To the customer, by SMS or email, or in their chat with you | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/door.go` |
| A rider who had an order before is offered it again only when you press Offer to a free rider and nobody else is free, or choose them | Limit | The order, "Offer to a free rider" | The same | The same | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| If a rider covering the area holds your stock, only a rider with enough of it is asked | Limit | The same | The same | The same | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| Send an order out again after Could not deliver | Action | The order, "Choose the rider" | The order, "Choose the rider" | Type `order TK-A1B2C3 to Musa` | `desk/giving-orders-to-riders.md` | Written | `engine/dispatch/dispatch.go` |
| Only owners and admins turn on deliveries and change how orders are offered | Limit | Deliveries | Deliveries | The same | `desk/giving-orders-to-riders.md` | Written | `api/server.go` |

## Paying riders

Riders' delivery fees: one delivery, one rider, all riders, or every week.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay riders: what each is due and what each owes | Screen | Storefront, Riders, "Pay riders" | Riders, "Pay riders" | No | `desk/paying-riders.md` | Written | `route:/storefront/riders/pay` `phone:chat/riders_page#RidersPayPage` |
| Confirm a delivery and pay its fee | Action | An order, Delivery, "Confirm, pay the fee" | An order, "Confirm, pay the fee" | Type `confirm TK-A1B2C3` | `desk/paying-riders.md` | Written | `api/dispatch_confirm.go` `phone:chat/storefront_orders_page#OrderDelivery` |
| Say you paid the fee in cash | Action | An order, Delivery, "Paid in cash" | An order, "Paid in cash" | Type `confirm TK-A1B2C3 cash` | `desk/paying-riders.md` | Written | `api/dispatch_confirm.go` `phone:chat/storefront_orders_page#OrderDelivery` |
| Pay one rider | Action | Riders or Pay riders, "Pay" | Riders, "Pay Musa" | No | `desk/paying-riders.md` | Written | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| Pay all riders at once | Action | Pay riders, "Pay all riders" | Riders, "Pay all riders" | No | `desk/paying-riders.md` | Written | `web/src/pages/Dispatch.tsx` `mobile/lib/chat/riders_page.dart` |
| Pay riders now, after you approve | Action | Pay riders, "Pay riders now" | Pay riders, "Pay riders now" | You approve it in the chat | `desk/paying-riders.md` | Written | `api:POST /v1/riders/pay` |
| Weekly pay: Day | Setting | Pay riders, "Set up weekly pay", "Day" | Pay riders, "Set up weekly pay", "Day" | No | `desk/paying-riders.md` | Written | `api:PUT /v1/riders/pay/setup` `web:pages/Dispatch#PaySetupModal` `phone:chat/riders_page#_PaySetup` |
| Weekly pay: Time (Lagos) | Setting | Pay riders, "Set up weekly pay", "Time (Lagos)" | Pay riders, "Set up weekly pay", the time | No | `desk/paying-riders.md` | Written | `api:PUT /v1/riders/pay/setup` `web:pages/Dispatch#PaySetupModal` `phone:chat/riders_page#_PaySetup` |
| A rider's bank account | Setting | Pay riders, "Add bank account" | Pay riders, "Add bank" | No | `desk/paying-riders.md` | Written | `api:PUT /v1/riders/{id}/bank` `web:pages/Dispatch#BankModal` `phone:chat/riders_page#_Bank` |
| Mark a payment to a rider as not paid | Action | Pay riders, Recent payments to riders, "Mark not paid" | Pay riders, Recent payouts, tap one still being paid, "Mark not paid" | No | `desk/paying-riders.md` | Written | `api:POST /v1/riders/payouts/{id}/not-paid` |
| Changing a rider's bank account needs your passkey or authenticator code | Limit | The same | The same | No | `desk/paying-riders.md` | Written | `web:pages/Dispatch#BankModal` `phone:chat/riders_page#_Bank` |
| A fee taken off the cash a rider holds sends nothing to the bank | Limit | Pay riders, Recent payments to riders | Pay riders, Recent payouts | Said in the answer to `confirm TK-A1B2C3` | `desk/paying-riders.md` | Written | `engine/dispatch/payouts.go` |
| A riders' payout waits 2 days for approval; one waits at a time | Limit | Approvals | The chat with Taskiem | The chat with Taskiem | `desk/paying-riders.md` | Written | `engine/dispatch/payouts.go` |
| The rider is told you paid them | Message | No | No | To the rider in their chat, for "Pay" and "Pay all riders" only | `desk/paying-riders.md` | Written | `engine/dispatch/paid_directly.go` |

## Delivering for a business

For a rider: taking a delivery, each step to the door, cash, photos, and saying when you are free.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your deliveries: held, offered and done today | Screen | Orders, "All linked orders", shown as "Deliveries" | Deliveries tab | Type `my deliveries` in the chat that brings them | `desk/for-riders.md` | Written | `phone:chat/deliveries_tab#DeliveriesTab` `web/src/pages/RiderDeliveries.tsx` `route:/trade-orders/:id?` |
| One delivery: pick-up, drop, cash to collect and your fee | Screen | Deliveries, a delivery | Deliveries, tap a delivery | The message you got when you accepted | `desk/for-riders.md` | Written | `phone:chat/deliveries_tab#DeliveryPage` `web/src/pages/RiderDeliveries.tsx` |
| Accept a delivery | Action | A delivery, "Accept" | A delivery, "Accept" | Tap or type `Accept` | `desk/for-riders.md` | Written | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `api:POST /v1/trade-orders/{id}/{step}` |
| Pass on a delivery | Action | A delivery, "Can't deliver", then "Can't take it" | A delivery, "Can't take it" | Tap or type `Can't` | `desk/for-riders.md` | Written | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `api/dispatch.go` |
| Say you picked it up, are at the door, or delivered it | Action | "Picked up", "At the door", "Delivered" | "Picked up", "At the door", "Delivered" | Tap or type `Picked up`, `Arrived`, `Delivered`; or say it in a voice note | `desk/for-riders.md` | Written | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `api/dispatch.go` |
| Say the customer is not home | Action | At the door, "Customer not home" | At the door, "Customer not home" | Say "customer not home" in a voice note | `desk/for-riders.md` | Written | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `engine/dispatch/said.go` |
| Say you could not deliver it, and why | Action | A delivery, "Could not deliver", then why | A delivery, "Could not deliver", then why | Tap "Could not deliver", then why: Not reachable, Not at the address, No money, Refused the goods, Wants another day or Wrong address | `desk/for-riders.md` | Written | `api/dispatch.go` `web:pages/RiderDeliveries#CouldNotSheet` `mobile/lib/chat/deliveries_tab.dart` |
| Take the photo at the door | Action | Delivered, "Take the photo" | Delivered, "Take the photo" | Send the photo in the chat | `desk/for-riders.md` | Written | `web:pages/RiderDeliveries#PhotoSheet` `phone:voice/voice_riders#askDeliveryPhoto` `api/dispatch.go` |
| Say the customer paid you cash | Action | At the door, "Cash received" | At the door, "Cash received" | Tap "Cash received" | `desk/for-riders.md` | Written | `web:pages/RiderDeliveries#RiderQuestions` `phone:chat/order_view#askCashTaken` `api/dispatch.go` |
| Answer when Taskiem asks which delivery you meant, or how much cash | Action | Deliveries, the question, "Answers" | Deliveries, the question | Tap an answer | `desk/for-riders.md` | Written | `web:pages/RiderDeliveries#RiderQuestions` `phone:chat/deliveries_tab#DeliveriesTab` |
| Say a step you said by voice was wrong | Action | A delivery, Said, "Wrong one?" | A delivery, Said, "Wrong one?" | Reply `WRONG` within 30 minutes | `desk/for-riders.md` | Written | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` |
| Whether you are free, busy or off, for every business you ride for | Setting | Chat, tools, "Availability" | Deliveries, "Your availability" | Type `on`, `free`, `off`, `busy` or `busy till 3pm` | `desk/for-riders.md` | Written | `web:pages/ChatAvailability#AvailabilitySheet` `phone:chat/availability_sheet#AvailabilitySheet` `api:PUT /v1/availability` |
| A delivery is offered to you | Message | Deliveries, for a rider with a business on Taskiem | Deliveries tab | Accept and Can't on WhatsApp or Telegram; by SMS only a link to tap | `desk/for-riders.md` | Written | `whatsapp:taskiem_delivery_offer` `api/dispatch.go` |
| A business took a delivery back, or its offer has passed | Message | No | No | To the rider in their chat | `desk/for-riders.md` | Written | `api/dispatch.go` |
| Join as a rider from the SMS link | Action | No | No | Tap the link, send the message that is ready | `desk/for-riders.md` | Written | `api/dispatch.go` `engine/riders/riders.go` |
| Get a new account number for the customer to pay into | Action | No | No | Tap "New number" | `desk/for-riders.md` | Written | `api/dispatch.go` `engine/dispatch/door.go` |
| Send where you are, kept with the delivery | Action | No | No | Send your location | `desk/for-riders.md` | Waiting: sending a location was read in the code only | `api/dispatch.go` |

## Where suppliers deliver to you

Your own address for goods you buy, kept with the stock pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The address and number linked suppliers' riders use to deliver to you | Setting | Suppliers, "Where linked suppliers deliver" | Suppliers, "Where linked suppliers deliver" | No | `stock/orders-to-a-linked-supplier.md` | Written | `api:PUT /v1/stock/deliver-to` |
| Change the address of an order before the supplier has it | Action | The order, "Delivered to", "Change" | The order, "Deliver to a saved place" (a saved place only) | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-a-linked-supplier.md` | Written | `api:PUT /v1/stock/purchases/{id}/deliver-to` |
