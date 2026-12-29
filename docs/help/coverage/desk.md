# Desk: everything in it

Selling by order form with people who call each buyer first, the riders who carry the goods, and the cash and stock they hold.

## The order desk

What the desk is, turning it on, and how orders reach the people who call buyers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Turn E-commerce on or off for the business (the desk, agents and profit; off until an owner turns it on) | Setting | Settings, "What your business uses", E-commerce | No | No | `desk/order-desk.md` | To do | `area:ecommerce` |
| The Sales person role: sees only the orders given to them, and nothing else | Setting | Members, a member's role, "Sales person" | Team, Add staff | No | `desk/order-desk.md` | To do | `role:sales` |
| The Desk: orders waiting for a call | Screen | Desk (menu) | The app opens on the Desk for a sales person; owners and managers have no Desk page | Orders given to you come as cards | `desk/order-desk.md` | To do | `route:/desk` `phone:app/sales_desk#SalesDeskScreen` |
| Show orders to call, to call back, confirmed, cancelled, that could not be delivered, held, or all | Action | Desk: To call, To call back, Confirmed, Cancelled, Could not deliver, Held, All | Desk, chips: To call, Call back, Not delivered | No | `desk/order-desk.md` | To do | `web/src/lib/desk.ts` `phone:app/sales_desk#SalesDeskScreen` |
| One order on the desk: the buyer, their number and address, and what they ordered | Screen | Desk, "Open and call" | Desk, tap an order | The order's card | `desk/order-desk.md` | To do | `web:pages/Desk#DeskOrderModal` `phone:app/sales_desk#DeskOrderPage` |
| Call the buyer | Action | Desk, an order, the phone number | Desk, an order, "Tap to call" | The number is on the card | `desk/order-desk.md` | To do | `web:pages/Desk#DeskOrderModal` `phone:app/sales_desk#DeskOrderPage` |
| A sales person's own last 30 days | Screen | Desk, top of the page | No | In the morning summary | `desk/order-desk.md` | To do | `web/src/pages/Desk.tsx` `api/desk_briefing.go` |
| How many orders were confirmed in 7 days, and how fast the first call was | Screen | Desk, top of the page, for managers | No | In the morning summary | `desk/order-desk.md` | To do | `web/src/pages/Desk.tsx` |
| Link your WhatsApp or Telegram to get your orders there | Action | Desk (sales person), "Get your orders in your chat" | No | No | `desk/order-desk.md` | To do | `web/src/pages/Desk.tsx` |
| A new order is given to you | Message | Bell | Bell | A card with Confirmed, Not reached and More, on WhatsApp, Telegram or Slack, else in the Taskiem chat | `desk/order-desk.md` | To do | `bell:api/desk_work#deskTell` |
| An order was passed on because nobody opened it for 30 minutes, told to managers | Message | Bell | Bell | By chat, as each manager has set | `desk/order-desk.md` | To do | `bell:api/desk_work#deskTickTenant` |
| An order was given on because the person may no longer work the desk, told to managers | Message | Bell | Bell | By chat, as each manager has set | `desk/order-desk.md` | To do | `bell:api/desk_work#deskTickTenant` |
| The desk in the morning summary: orders to call, delivered, adverts, cash with riders and what is running out | Message | Chat with Taskiem | Chat with Taskiem | In the morning summary | `desk/order-desk.md` | To do | `engine/desk/briefing.go` `api/desk_briefing.go` |
| An order not opened in 30 minutes passes to the next person, in the working day only | Limit | The same | The same | The same | `desk/order-desk.md` | To do | `api/desk_work.go` |
| An order nobody answers lapses after 3 days, and no order waits longer than 14 days | Limit | The same | The same | The same | `desk/order-desk.md` | To do | `engine/desk/desk.go` |

## Answering an order after you call

The four answers a sales person gives, and what each does.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say the buyer confirmed ("Confirmed") | Action | Desk, an order, "Confirmed" | Desk, an order, "Confirmed" | Tap "Confirmed" on the order's card | `desk/answering-orders.md` | To do | `api:POST /v1/desk/orders/{reference}/answer` `web:pages/Desk#DeskOrderModal` `phone:app/sales_desk#DeskOrderPage` |
| Say you could not reach the buyer ("Not reached") | Action | Desk, an order, "Not reached" | Desk, an order, "Not reached" | Tap "Not reached" on the order's card | `desk/answering-orders.md` | To do | `api:POST /v1/desk/orders/{reference}/answer` |
| Keep it for the day the buyer wants ("Not now") | Action | Desk, an order, "Not now", "Which day does the buyer want it?" | Desk, an order, "Not now", then the day | Tap "More", "Not now", then Tomorrow, In 3 days or In a week | `desk/answering-orders.md` | To do | `api:POST /v1/desk/orders/{reference}/answer` |
| Cancel it and say why ("Cancelled") | Action | Desk, an order, "Cancelled", "Why was it cancelled?" | Desk, an order, "Cancelled", then why | Tap "More", "Cancelled", then why | `desk/answering-orders.md` | To do | `api:POST /v1/desk/orders/{reference}/answer` |
| Give an order to another sales person, or take it back | Action | Desk, an order, "Give it to" | No | No | `desk/answering-orders.md` | To do | `api:POST /v1/desk/orders/{reference}/give` `web:pages/Desk#DeskOrderModal` |
| The buyer is told that you tried to call, after the first call that did not reach them | Message | No | No | To the buyer, by SMS or email, or in their chat with you | `desk/answering-orders.md` | To do | `api/desk_work.go` |
| The buyer is told their order is confirmed or cancelled | Message | No | No | To the buyer, by SMS or email, or in their chat with you | `desk/answering-orders.md` | To do | `api/desk_work.go` |
| Not reached three times and the order lapses; it comes back after 1 hour, then 3 hours | Limit | The same | The same | The same | `desk/answering-orders.md` | To do | `engine/desk/desk.go` |
| The buyer may ask to be called up to 10 days ahead | Limit | The same | The same | The same | `desk/answering-orders.md` | To do | `engine/desk/desk.go` |

## When a delivery fails

An order a rider could not deliver: sending it again or closing it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send it out again now ("Try again") | Action | Desk, Could not deliver, an order, "Try again" | Desk, Not delivered, an order, "Try again" | Tap "Try again" | `desk/failed-deliveries.md` | To do | `api:POST /v1/desk/orders/{reference}/delivery` `web:pages/Desk#DeskOrderModal` `phone:app/sales_desk#DeskOrderPage` |
| Send it out on another day ("Try on a day") | Action | Desk, an order, "Try on a day", "Send it out that day" | Desk, an order, "Try on a day" | Tap "Try tomorrow" | `desk/failed-deliveries.md` | To do | `api:POST /v1/desk/orders/{reference}/delivery` |
| Close it, which cancels the order ("Close it") | Action | Desk, an order, "Close it" | Desk, an order, "Close it" | Tap "Close it" | `desk/failed-deliveries.md` | To do | `api:POST /v1/desk/orders/{reference}/delivery` |
| A rider could not deliver your order, and why, told to its sales person | Message | Bell | Bell | With Try again, Try tomorrow and Close it, on WhatsApp, Telegram or Slack | `desk/failed-deliveries.md` | To do | `bell:api/desk_work#DeskCouldNot` `bell:api/desk_work#deskSend` |
| An order failed twice or has nobody, told to managers | Message | Bell | Bell | By chat, as each manager has set | `desk/failed-deliveries.md` | To do | `bell:api/desk_work#DeskCouldNot` |
| An order that was to go out again could not be offered to a rider | Message | Bell | Bell | With Try again and Close it | `desk/failed-deliveries.md` | To do | `bell:api/desk_work#deskSend` |
| After two failed deliveries only a manager sends it out again; with no word for a day it closes | Limit | The same | Only on the web | The same | `desk/failed-deliveries.md` | To do | `engine/desk/desk.go` |

## Repeat and blocked buyers

Orders held or marked because of the number they came from.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Block a number from an order ("Block this number") | Action | Desk, an order, "Block this number" | No | No | `desk/blocked-numbers.md` | To do | `api:POST /v1/desk/orders/{reference}/block` `web:pages/Desk#DeskOrderModal` |
| Block a number by typing it | Action | Desk, Blocked numbers, "Block a number" | No | No | `desk/blocked-numbers.md` | To do | `api:POST /v1/desk/blocked` `web:pages/Desk#DeskBlockedList` |
| Take a number off the blocked list | Action | Desk, Blocked numbers, "Take off the list" | No | No | `desk/blocked-numbers.md` | To do | `api:DELETE /v1/desk/blocked/{id}` `web:pages/Desk#DeskBlockedList` |
| Let through an order from a blocked number | Action | Desk, Held, an order, "Let it through" | No | No | `desk/blocked-numbers.md` | To do | `api:POST /v1/desk/orders/{reference}/release` `web:pages/Desk#DeskOrderModal` |
| A mark on an order from the same buyer within a day, or whose earlier orders were not taken | Screen | Desk, an order | Desk, an order | On the order's card | `desk/blocked-numbers.md` | To do | `web/src/lib/desk.ts` `mobile/lib/app/sales_desk.dart` `engine/desk/desk.go` |
| An order from a blocked number that is not let through in 3 days lapses | Limit | Desk, Held | No | No | `desk/blocked-numbers.md` | To do | `web:pages/Desk#DeskBlockedList` |

## Order forms on the desk

Putting an order form on the desk, and adding an extra product, a discount code box or a commitment fee.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Send a form's orders to the desk ("Use the order desk") | Action | Desk, Order forms, "Use the order desk" | No | No | `desk/order-forms.md` | To do | `api:POST /v1/desk/forms` `web:pages/Desk#DeskForms` |
| The extra product, offered as a tick box under the packages | Setting | Desk, Order forms, "More on this form", "The extra product" | No | No | `desk/order-forms.md` | To do | `api:PUT /v1/desk/forms/more` `web:pages/DeskMore#FormMoreSheet` |
| Its price with an order (₦) | Setting | More on this form, "Its price with an order (₦)" | No | No | `desk/order-forms.md` | To do | `web:pages/DeskMore#FormMoreSheet` |
| The words buyers read (optional, 60 letters) | Setting | More on this form, "The words buyers read (optional)" | No | No | `desk/order-forms.md` | To do | `web:pages/DeskMore#FormMoreSheet` |
| Ask buyers for a discount code | Setting | More on this form, "Ask buyers for a discount code" | No | No | `desk/order-forms.md` | To do | `web:pages/DeskMore#FormMoreSheet` |
| Paid when ordering, by buyers who pay on delivery (₦) (the commitment fee; empty for none) | Setting | More on this form, "Paid when ordering, by buyers who pay on delivery (₦)" | No | No | `desk/order-forms.md` | To do | `web:pages/DeskMore#FormMoreSheet` |

## Discount codes

Words buyers type on an order form to pay less.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Discount codes, and what each has brought | Screen | Desk, Discount codes | No | No | `desk/discount-codes.md` | To do | `web/src/pages/DeskMore.tsx` |
| Add a discount code | Action | Desk, Discount codes, "Add a code" | No | No | `desk/discount-codes.md` | To do | `api:POST /v1/desk/codes` `web:pages/DeskMore#AddCode` |
| Code: the word buyers type ("The code") | Setting | Add a code, "The code" | No | No | `desk/discount-codes.md` | To do | `web:pages/DeskMore#AddCode` |
| Code: What it takes off (A percent of the goods, or An amount) | Setting | Add a code, "What it takes off" | No | No | `desk/discount-codes.md` | To do | `web:pages/DeskMore#AddCode` |
| Code: Percent off, or Amount off (₦) | Setting | Add a code, "Percent off" or "Amount off (₦)" | No | No | `desk/discount-codes.md` | To do | `web:pages/DeskMore#AddCode` |
| Code: Last day it works (optional) | Setting | Add a code, "Last day it works (optional)" | No | No | `desk/discount-codes.md` | To do | `web:pages/DeskMore#AddCode` |
| Code: How many orders may use it (optional) | Setting | Add a code, "How many orders may use it (optional)" | No | No | `desk/discount-codes.md` | To do | `web:pages/DeskMore#AddCode` |
| Switch a code off or on | Action | Discount codes, "Switch off", "Switch on" | No | No | `desk/discount-codes.md` | To do | `api:POST /v1/desk/codes` `web/src/pages/DeskMore.tsx` |
| Remove a code | Action | Discount codes, "Remove" | No | No | `desk/discount-codes.md` | To do | `api:DELETE /v1/desk/codes/{code}` |
| A code is 3 to 20 letters and numbers | Limit | Add a code | No | No | `desk/discount-codes.md` | To do | `engine/desk/codes.go` |

## Orders from other tools

Bringing in orders from WooCommerce, another tool or a file.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Links for other tools, and how many orders each brought | Screen | Desk, "Orders from other tools" | No | No | `desk/orders-from-other-tools.md` | To do | `web:pages/DeskMore#DeskInbound` |
| Add a link for a tool | Action | Orders from other tools, "Add a link for a tool" | No | No | `desk/orders-from-other-tools.md` | To do | `api:POST /v1/desk/inbound` `web:pages/DeskMore#AddHook` |
| Link: Name | Setting | Add a link for a tool, "Name" | No | No | `desk/orders-from-other-tools.md` | To do | `web:pages/DeskMore#AddHook` |
| Link: What sends the orders (WooCommerce or Another tool) | Setting | Add a link for a tool, "What sends the orders" | No | No | `desk/orders-from-other-tools.md` | To do | `web:pages/DeskMore#AddHook` |
| Link: The form its orders join | Setting | Add a link for a tool, "The form its orders join" | No | No | `desk/orders-from-other-tools.md` | To do | `web:pages/DeskMore#AddHook` |
| The link and its secret, shown only once | Screen | After adding, "Your link is ready" | No | No | `desk/orders-from-other-tools.md` | To do | `web:pages/DeskMore#DeskInbound` |
| Remove a link | Action | Orders from other tools, "Remove" | No | No | `desk/orders-from-other-tools.md` | To do | `api:DELETE /v1/desk/inbound/{id}` |
| Bring in orders from a file ("Bring in a file") | Action | Orders from other tools, "Bring in a file" | No | No | `desk/orders-from-other-tools.md` | To do | `api:POST /v1/desk/orders/import` `web:pages/DeskMore#DeskInbound` |
| A file is a CSV of at most 500 orders and 1 MB | Limit | Bring in a file | No | No | `desk/orders-from-other-tools.md` | To do | `api/desk_inbound.go` |

## Agents who hold your stock

Riders who keep some of your goods: sending stock, counting it, and taking it back.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Agents: your riders, what each holds and what each owes | Screen | Agents (menu) | No | No | `desk/agents.md` | To do | `route:/desk/agents` |
| Send stock to a rider | Action | Agents, "Send stock" | No | No | `desk/agents.md` | To do | `api:POST /v1/desk/agents/sendings` `web:pages/DeskAgents#SendStock` |
| Sending: Rider, What and How many | Setting | Send stock, "Rider", "What", "How many" | No | No | `desk/agents.md` | To do | `web:pages/DeskAgents#SendStock` |
| Sending: Sent by (optional) | Setting | Send stock, "Sent by (optional)" | No | No | `desk/agents.md` | To do | `web:pages/DeskAgents#SendStock` |
| Sending: Waybill number (optional) | Setting | Send stock, "Waybill number (optional)" | No | No | `desk/agents.md` | To do | `web:pages/DeskAgents#SendStock` |
| Stock on the way to riders | Screen | Agents, "On the way" | No | No | `desk/agents.md` | To do | `web/src/pages/DeskAgents.tsx` |
| Say it all arrived | Action | Agents, "It all arrived" | No | The rider taps "It arrived" | `desk/agents.md` | To do | `api:POST /v1/desk/agents/sendings/{id}/arrived` |
| Say how many came when some did not | Action | Agents, "Not all came" or "Record how many came" | No | The rider taps "Not all came", then you record how many | `desk/agents.md` | To do | `api:POST /v1/desk/agents/sendings/{id}/arrived` `web:pages/DeskAgents#HowManyCame` |
| Count what a rider holds | Action | Agents, a rider, "Count" | No | No | `desk/agents.md` | To do | `api:POST /v1/desk/agents/{rider}/count` `web:pages/DeskAgents#ChangeHolding` |
| Take stock back from a rider | Action | Agents, a rider, "Take back" | No | No | `desk/agents.md` | To do | `api:POST /v1/desk/agents/{rider}/return` `web:pages/DeskAgents#ChangeHolding` |
| Stock is on its way to a rider | Message | No | No | To the rider, with "It arrived" and "Not all came" | `desk/agents.md` | To do | `api/desk_agents.go` |
| A rider says not all the stock came, told to managers | Message | Bell | Bell | By chat, as each manager has set | `desk/agents.md` | To do | `bell:api/desk_agents#riderStockPress` |
| At most 1,000,000 of an item in one sending | Limit | Send stock | No | No | `desk/agents.md` | To do | `engine/riderstock/riderstock.go` |

## Cash with riders

Money riders took at the door: what they owe, how it comes back, and being told when it is late.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cash with riders: what came back today and what is still with them | Screen | Agents, "Cash with riders" | No | In the morning summary | `desk/cash-with-riders.md` | To do | `web/src/pages/DeskAgents.tsx` |
| A rider's money in 7, 30 or 90 days | Screen | Agents, a rider, "Money" | No | No | `desk/cash-with-riders.md` | To do | `web:pages/DeskAgents#RiderMoney` |
| Count a transfer you received as the rider's cash | Action | A rider's money, "Count this transfer" | No | No | `desk/cash-with-riders.md` | To do | `api:POST /v1/desk/agents/{rider}/remit` `web:pages/DeskAgents#RiderMoney` |
| Record cash a rider handed in | Action | Agents, a rider, Money, "Record cash"; or Pay riders, "Record cash handed in" | Pay riders, "Handed in" | No | `desk/cash-with-riders.md` | To do | `api:POST /v1/desk/agents/{rider}/remit` `api:POST /v1/riders/{id}/remit` `web:pages/Dispatch#RemitModal` `phone:chat/riders_page#_Remit` |
| Keeps their delivery fee from the cash | Setting | A rider's money, "Keeps their delivery fee from the cash" | No | No | `desk/cash-with-riders.md` | To do | `api:PATCH /v1/desk/agents/{rider}` `web:pages/DeskAgents#RiderMoney` |
| Send a rider their statement | Action | A rider's money, "Send to their chat" | No | The rider gets it in their chat | `desk/cash-with-riders.md` | To do | `api:POST /v1/desk/agents/{rider}/statement/send` |
| Days a rider may hold cash (1 to 30, starts at 2) | Setting | Agents, Cash with riders, "Change when you are told" | No | No | `desk/cash-with-riders.md` | To do | `api:PUT /v1/desk/agents/late-cash` `web:pages/DeskAgents#LateCashLimit` |
| A rider has held your cash past the days you set | Message | Bell | Bell | By chat, for owners who have that on | `desk/cash-with-riders.md` | To do | `engine/dispatch/cash.go` |
| A rider owes more cash than you allow | Message | Money leaks | Money leaks | In the chat with Taskiem | `desk/cash-with-riders.md` | To do | `engine/leaks/leaks.go` |

## Profit from the desk

What orders made after goods, delivery, adverts and sales people, and which people and adverts do best.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Profit in the last 7, 30 or 90 days | Screen | Profit (menu) | No | The main figures are in the morning summary | `desk/profit.md` | To do | `route:/desk/profit` `web:pages/DeskProfit#DeskProfitPage` |
| Why orders were cancelled | Screen | Profit, "Why orders were cancelled" | No | No | `desk/profit.md` | To do | `web/src/pages/DeskProfit.tsx` |
| Why deliveries failed | Screen | Profit, "Why deliveries failed" | No | No | `desk/profit.md` | To do | `web/src/pages/DeskProfit.tsx` |
| Results by product, sales person, area, rider, source or discount code | Screen | Profit, "By product" and the lists after it | No | No | `desk/profit.md` | To do | `web/src/lib/profit.ts` |
| From visit to delivered: how many who opened a form ordered | Screen | Profit, "From visit to delivered", By form or By source | No | No | `desk/profit.md` | To do | `web/src/pages/DeskProfit.tsx` |
| What sales people earn for each delivered and paid order | Screen | Profit, "What sales people earn" | No | No | `desk/profit.md` | To do | `web/src/pages/DeskProfit.tsx` |
| What each sales person earns: Nothing, An amount for each order, or A percent of what the buyer paid | Setting | Profit, "Change what they earn" | No | No | `desk/profit.md` | To do | `api:PUT /v1/desk/commission` `web:pages/DeskProfit#CommissionForm` |

## Where buyers come from

A link for each advert or marketer, and what you spent on it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Where buyers come from, with a link for each advert or marketer | Screen | Profit, "Where buyers come from", "Copy link" | No | No | `desk/adverts-and-marketers.md` | To do | `web/src/pages/DeskProfit.tsx` |
| Add an advert or marketer ("Add a source") | Action | Where buyers come from, "Add a source" | No | No | `desk/adverts-and-marketers.md` | To do | `api:POST /v1/desk/sources` `web:pages/DeskProfit#AddSource` |
| Source: This is a marketer | Setting | Add a source, "This is a marketer" | No | No | `desk/adverts-and-marketers.md` | To do | `web:pages/DeskProfit#AddSource` |
| Remove a source | Action | Where buyers come from, "Remove" | No | No | `desk/adverts-and-marketers.md` | To do | `api:DELETE /v1/desk/sources/{word}` |
| Enter what you spent on it, for a day or the whole month | Action | A source, "Enter spending" | No | No | `desk/adverts-and-marketers.md` | To do | `api:POST /v1/desk/sources/{word}/spend` `web:pages/DeskProfit#EnterSpend` |
| Spending: This is for the whole month | Setting | Enter spending, "This is for the whole month" | No | No | `desk/adverts-and-marketers.md` | To do | `web:pages/DeskProfit#EnterSpend` |
| Take back an amount you entered | Action | A source, the amount, "Remove" | No | No | `desk/adverts-and-marketers.md` | To do | `api:DELETE /v1/desk/sources/spend/{id}` |
| A source's name is at most 80 letters | Limit | Add a source | No | No | `desk/adverts-and-marketers.md` | To do | `engine/desk/profit.go` |

## Your riders

Adding the people who deliver for you, and seeing who is free.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Riders: who is free, busy, off or on leave | Screen | Riders (your shop's tabs) | Riders, from Deliveries | Type `riders`, `free riders` or `rider Musa` | `desk/riders.md` | To do | `route:/storefront/riders` `phone:chat/riders_page#RidersPage` `chat:riders.list` |
| Add a rider | Action | Riders, "Add a rider" | Riders, "Add a rider" | Type `add rider Musa 0803 123 4567 Ikeja` | `desk/riders.md` | To do | `api:POST /v1/riders` `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` `chat:riders.add` |
| Change a rider | Action | Riders, a rider, "Change" | Riders, a rider, "Change" | No | `desk/riders.md` | To do | `api:PATCH /v1/riders/{id}` `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: Name and Mobile number (the number cannot be changed later) | Setting | Add a rider, "Name", "Mobile number" | Add a rider, "Name", "Mobile number" | Said when adding | `desk/riders.md` | To do | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: Areas they cover | Setting | Add or change a rider, "Areas they cover" | Add or change a rider, "Areas they cover" | Said after the number when adding | `desk/riders.md` | To do | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: Fee per delivery (₦) | Setting | Add or change a rider, "Fee per delivery (₦)" | Add or change a rider, "Fee per delivery" | No | `desk/riders.md` | To do | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Rider: On leave (keep them, but offer them nothing) | Setting | Change a rider, "On leave" | Change a rider, "On leave" | No | `desk/riders.md` | To do | `web:pages/StorefrontRiders#RiderModal` `phone:chat/riders_page#_RiderForm` |
| Retire a rider | Action | Riders, a rider, "Retire" | Riders, a rider, "Retire" | No | `desk/riders.md` | To do | `api:POST /v1/riders/{id}/retire` |
| See retired riders | Action | Riders, "Show retired riders" | Riders, chips: Current, Retired | No | `desk/riders.md` | To do | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| Send a rider the joining link again | Action | Riders, a rider, "Send the link again" | Riders, a rider, "Send the link again" | No | `desk/riders.md` | To do | `api:POST /v1/riders/{id}/invite` |
| Copy or share the link for riders | Action | Riders, "The link for riders", "Share on WhatsApp" | Riders, "The link for riders", "Share" | No | `desk/riders.md` | To do | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| The areas you deliver to and their fees | Screen | Riders, when adding a rider | Riders, "Areas and fees" | No | `desk/riders.md` | To do | `mobile/lib/chat/riders_page.dart` `web/src/pages/StorefrontRiders.tsx` |
| The rider gets a link by SMS to take your deliveries in chat | Message | No | No | An SMS to the rider | `desk/riders.md` | To do | `api:POST /v1/riders` `api:POST /v1/riders/{id}/invite` |
| A rider's ratings fall below your mark | Message | Bell | Bell | By chat, for owners who have that on | `desk/riders.md` | To do | `engine/dispatch/dispatch.go` |
| A rider's name is at most 60 letters | Limit | The same | The same | The same | `desk/riders.md` | To do | `engine/riders/riders.go` |
| Wait 10 minutes before sending a rider's link again | Limit | The same | The same | No | `desk/riders.md` | To do | `engine/riders/riders.go` |
| Riders and deliveries need text messages, so the pages say so where Taskiem has none | Limit | The same | The same | The same | `desk/riders.md` | To do | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |

## Giving orders to riders

Offering an order to a rider, following it to the door, and taking it back.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Deliveries: who has each order and how far it got | Screen | Deliveries (your shop's tabs) | Deliveries | Type `deliveries` | `desk/giving-orders-to-riders.md` | To do | `route:/storefront/deliveries` `web:pages/Dispatch#StorefrontDeliveries` `phone:chat/storefront_orders_page#DeliveriesPage` `chat:riders.today` |
| See deliveries under way now, or on another day | Action | Deliveries, "Under way now", "Day" | Deliveries, chips: Today, Under way now, Another day | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#StorefrontDeliveries` `phone:chat/storefront_orders_page#DeliveriesPage` |
| Offer an order to the next free rider | Action | An order, Delivery, "Offer to a free rider" | An order, "Offer to a free rider" | Tap "Next in turn" when asked who takes it | `desk/giving-orders-to-riders.md` | To do | `phone:chat/storefront_orders_page#OrderDelivery` `web/src/pages/Dispatch.tsx` |
| Give an order to a rider you choose | Action | An order, Delivery, "Choose the rider" | An order, "Choose the rider" | Type `order TK-A1B2C3 to Musa` | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#ChooseRider` `phone:chat/storefront_orders_page#OrderDelivery` `chat:riders.give` |
| Take an order back from a rider | Action | An order, Delivery, "Take it back" | An order, "Take it back" | Type `release TK-A1B2C3` | `desk/giving-orders-to-riders.md` | To do | `web/src/pages/Dispatch.tsx` `phone:chat/storefront_orders_page#OrderDelivery` `chat:riders.back` |
| The rider's photo from the door, where they were, and what they said | Screen | An order, Delivery, "See the photo from the door", "Where the rider was", "The rider said" | An order, the same words | On the card asking you to confirm | `desk/giving-orders-to-riders.md` | To do | `web/src/pages/Dispatch.tsx` `phone:chat/storefront_orders_page#OrderDelivery` |
| Turn on deliveries, so confirmed orders go to riders by themselves | Action | Deliveries, "Turn on deliveries" | Deliveries, Offering orders, "Riders take orders by themselves" | Type `turn on deliveries` | `desk/giving-orders-to-riders.md` | To do | `api:POST /v1/dispatch/workflow` `web:pages/Dispatch#StorefrontDeliveries` `chat:riders.auto` |
| When an order is ready for a rider: Offer it to free riders in turn, or Ask me in chat who takes it | Setting | Deliveries, "How orders are offered" | Deliveries, "How orders are offered" | No | `desk/giving-orders-to-riders.md` | To do | `api:PUT /v1/dispatch/settings` `web:pages/Dispatch#DispatchSettingsModal` `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Minutes a rider has to accept (1 to 60, starts at 5) | Setting | How orders are offered, "Minutes a rider has to accept" | How orders are offered, "Minutes a rider has to accept" | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Minutes to pick up (5 to 240, starts at 20) | Setting | How orders are offered, "Minutes to pick up" | How orders are offered, "Minutes to pick up" | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Minutes to get to the customer (10 to 600, starts at 90) | Setting | How orders are offered, "Minutes to get to the customer" | How orders are offered, "Minutes to get to the customer" | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Ask riders for a photo at the door | Setting | How orders are offered, "Ask riders for a photo at the door" | How orders are offered, "Ask riders for a photo at the door" | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Cash a rider may owe (₦) (starts at ₦20,000) | Setting | How orders are offered, "Cash a rider may owe (₦)" | How orders are offered, "Cash a rider may owe (₦)" | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| Tell me when a rider's rating falls below (1 to 5) (starts at 3) | Setting | How orders are offered, "Tell me when a rider's rating falls below (1 to 5)" | How orders are offered, the same words | No | `desk/giving-orders-to-riders.md` | To do | `web:pages/Dispatch#SettingsFields` `mobile/lib/chat/storefront_orders_page.dart` |
| You are asked who takes an order | Message | Bell | Bell | With your riders to pick from; reply `order TK-A1B2C3 to Musa` | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/dispatch.go` |
| No rider took an order, a rider did not take it, or gave it back | Message | Bell | Bell | By chat, for owners who have that on | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/dispatch.go` |
| A rider has not picked up or not arrived in the time you set | Message | Bell | Bell | By chat, for owners who have that on | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/dispatch.go` |
| A rider is at the door and cannot reach the customer | Message | Bell | Bell | By chat, for owners who have that on | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/said.go` |
| A rider says they collected less cash than was due | Message | Bell | Bell | By chat, for owners who have that on | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/said.go` |
| A rider says a step they said by voice was wrong | Message | Bell | Bell | By chat, for owners who have that on | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/said.go` |
| The customer is told the order is on its way, at the door, and delivered, with a link to rate it | Message | No | No | To the customer, by SMS or email, or in their chat with you | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/dispatch.go` |
| The customer is told the rider is at the door and could not reach them | Message | No | No | To the customer, by SMS or email, or in their chat with you | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/said.go` |
| The customer is given an account number to pay at the door, and told when it is paid | Message | No | No | To the customer, by SMS or email, or in their chat with you | `desk/giving-orders-to-riders.md` | To do | `engine/dispatch/door.go` |

## Paying riders

Riders' delivery fees: one delivery, one rider, all riders, or every week.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay riders: what each is due and what each owes | Screen | Riders, "Pay riders" | Riders, "Pay riders" | No | `desk/paying-riders.md` | To do | `route:/storefront/riders/pay` `phone:chat/riders_page#RidersPayPage` |
| Confirm a delivery and pay its fee | Action | An order, Delivery, "Confirm, pay the fee" | An order, "Confirm, pay the fee" | Type `confirm TK-A1B2C3` | `desk/paying-riders.md` | To do | `api/dispatch_confirm.go` `phone:chat/storefront_orders_page#OrderDelivery` |
| Say you paid the fee in cash | Action | An order, Delivery, "Paid in cash" | An order, "Paid in cash" | Type `confirm TK-A1B2C3 cash` | `desk/paying-riders.md` | To do | `api/dispatch_confirm.go` `phone:chat/storefront_orders_page#OrderDelivery` |
| Pay one rider | Action | Riders or Pay riders, "Pay" | Riders, "Pay Musa" | No | `desk/paying-riders.md` | To do | `web/src/pages/StorefrontRiders.tsx` `mobile/lib/chat/riders_page.dart` |
| Pay all riders at once | Action | Pay riders, "Pay all riders" | Riders, "Pay all riders" | No | `desk/paying-riders.md` | To do | `web/src/pages/Dispatch.tsx` `mobile/lib/chat/riders_page.dart` |
| Pay riders now, after you approve | Action | Pay riders, "Pay riders now" | Pay riders, "Pay riders now" | You approve it in the chat | `desk/paying-riders.md` | To do | `api:POST /v1/riders/pay` |
| Weekly pay: Day | Setting | Pay riders, "Set up weekly pay", "Day" | Pay riders, "Set up weekly pay", "Day" | No | `desk/paying-riders.md` | To do | `api:PUT /v1/riders/pay/setup` `web:pages/Dispatch#PaySetupModal` `phone:chat/riders_page#_PaySetup` |
| Weekly pay: Time (Lagos) | Setting | Pay riders, "Set up weekly pay", "Time (Lagos)" | Pay riders, "Set up weekly pay", the time | No | `desk/paying-riders.md` | To do | `api:PUT /v1/riders/pay/setup` `web:pages/Dispatch#PaySetupModal` `phone:chat/riders_page#_PaySetup` |
| A rider's bank account | Setting | Pay riders, "Add bank account" | Pay riders, "Add bank" | No | `desk/paying-riders.md` | To do | `api:PUT /v1/riders/{id}/bank` `web:pages/Dispatch#BankModal` `phone:chat/riders_page#_Bank` |
| Mark a payment to a rider as not paid | Action | Pay riders, Recent payments to riders, "Mark not paid" | Pay riders, Recent payouts, tap one that is pending | No | `desk/paying-riders.md` | To do | `api:POST /v1/riders/payouts/{id}/not-paid` |
| Changing a rider's bank account needs your passkey or authenticator code | Limit | The same | The same | No | `desk/paying-riders.md` | To do | `web:pages/Dispatch#BankModal` `phone:chat/riders_page#_Bank` |

## Delivering for a business

For a rider: taking a delivery, each step to the door, cash, photos, and saying when you are free.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your deliveries: held, offered and done today | Screen | Orders from linked businesses, shown as "Deliveries" | Deliveries tab | Type `my deliveries` in the chat that brings them | `desk/for-riders.md` | To do | `phone:chat/deliveries_tab#DeliveriesTab` `web/src/pages/RiderDeliveries.tsx` `route:/trade-orders` |
| One delivery: pick-up, drop, cash to collect and your fee | Screen | Deliveries, a delivery | Deliveries, tap a delivery | The delivery's card | `desk/for-riders.md` | To do | `phone:chat/deliveries_tab#DeliveryPage` `web/src/pages/RiderDeliveries.tsx` |
| Accept a delivery | Action | A delivery, "Accept" | A delivery, "Accept" | Tap or type `Accept` | `desk/for-riders.md` | To do | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `api:POST /v1/trade-orders/{id}/{step}` |
| Pass on a delivery | Action | A delivery, "Can't deliver" | A delivery, "Can't take it" | Tap or type `Can't` | `desk/for-riders.md` | To do | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `api/dispatch.go` |
| Say you picked it up, are at the door, or delivered it | Action | "Picked up", "At the door", "Delivered" | "Picked up", "At the door", "Delivered" | Tap or type `Picked up`, `Arrived`, `Delivered`; or say it in a voice note | `desk/for-riders.md` | To do | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `api/dispatch.go` |
| Say the customer is not home | Action | At the door, "Customer not home" | At the door, "Customer not home" | Say "customer not home" in a voice note | `desk/for-riders.md` | To do | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` `engine/dispatch/said.go` |
| Say you could not deliver it, and why | Action | No | No | Tap "Could not deliver", then why: Not reachable, Not at the address, No money, Refused the goods, Wants another day or Wrong address | `desk/for-riders.md` | To do | `api/dispatch.go` |
| Take the photo at the door | Action | Delivered, "Take the photo" | Delivered, "Take the photo" | Send the photo in the chat | `desk/for-riders.md` | To do | `web:pages/RiderDeliveries#PhotoSheet` `phone:voice/voice_riders#askDeliveryPhoto` `api/dispatch.go` |
| Say the customer paid you cash | Action | Say or type the amount when asked | Say or type the amount when asked | Tap "Cash received" | `desk/for-riders.md` | To do | `web:pages/RiderDeliveries#RiderQuestions` `api/dispatch.go` |
| Answer when Taskiem asks which delivery you meant, or how much cash | Action | Deliveries, the question, "Answers" | Deliveries, the question | Tap an answer | `desk/for-riders.md` | To do | `web:pages/RiderDeliveries#RiderQuestions` `phone:chat/deliveries_tab#DeliveriesTab` |
| Say a step you said by voice was wrong | Action | A delivery, Said, "Wrong one?" | A delivery, Said, "Wrong one?" | Reply `WRONG` within 30 minutes | `desk/for-riders.md` | To do | `web/src/pages/RiderDeliveries.tsx` `phone:chat/deliveries_tab#DeliveryPage` |
| Whether you are free, busy or off, for every business you ride for | Setting | Chat, tools, "Availability" | Deliveries, "Your availability" | Type `on`, `off` or `busy till 3pm` | `desk/for-riders.md` | To do | `web:pages/ChatAvailability#AvailabilitySheet` `phone:chat/availability_sheet#AvailabilitySheet` `api:PUT /v1/availability` |
| A delivery is offered to you | Message | Deliveries, for a rider with a business on Taskiem | Deliveries tab | A card with Accept and Can't, on WhatsApp, Telegram or SMS | `desk/for-riders.md` | To do | `whatsapp:taskiem_delivery_offer` `api/dispatch.go` |
| A business took a delivery back, or its offer has passed | Message | No | No | To the rider in their chat | `desk/for-riders.md` | To do | `api/dispatch.go` |

## Where suppliers deliver to you

Your own address for goods you buy, kept with the stock pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The address and number linked suppliers' riders use to deliver to you | Setting | Suppliers, "Where linked suppliers deliver" | Suppliers, "Where linked suppliers deliver" | No | `stock/orders-to-a-linked-supplier.md` | Written | `api:PUT /v1/stock/deliver-to` |
| Change the address of an order before the supplier has it | Action | The order, "Delivered to", "Change" | The order, "Deliver to a saved place" (a saved place only) | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-a-linked-supplier.md` | Written | `api:PUT /v1/stock/purchases/{id}/deliver-to` |
