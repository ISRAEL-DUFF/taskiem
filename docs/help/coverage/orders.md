# Orders: everything in it

Orders from customers and how they are worked, from the first order to the money: the Orders page, its settings and places, one order, refunds, orders taken in a chat, customers' chats, and every message a customer is sent.

## The Orders page

Where the day's orders are, step by step, and how to find one.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The Orders page: every order that still needs work, by step | Screen | Orders (menu) | Orders tab | Type `orders` | `orders/orders-page.md` | To do | `route:/orders` `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#OrdersTab` `phone:chat/orders_tab#_Orders` `chat:orders.open` |
| Turn the Orders part of Taskiem on or off for the business | Setting | Settings, "What your business uses", Orders | Settings, "What your business uses" | No | `orders/orders-page.md` | To do | `area:orders` |
| The steps an order goes through: To accept, Preparing, your second step, Ready, On the way | Screen | Orders, the "Stages" list | Orders tab, the tabs along the top | Type `orders` | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| Orders waiting for a rider ("Needs a rider") | Screen | Orders, from the orders bar in the chat with Taskiem | Chat menu, "Give to a rider", "Ready" | Type `deliveries` | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| How many orders came today, and how much money | Screen | No | Orders tab, top of the page | Type `orders today` | `orders/orders-page.md` | To do | `phone:chat/orders_tab#_Orders` `api/order_days.go` |
| Orders for a day, a week or a month | Screen | Orders, "All customer orders" | Orders tab, Older orders, "From customers" | Type `orders today`, `orders yesterday`, `orders this week`, `orders last week`, `orders this month` or `orders last month` | `orders/orders-page.md` | To do | `chat:orders.open` `route:/storefront/orders` |
| Orders waiting for the customer to say yes | Screen | Orders, "Waiting for the customer" | Orders tab, "Waiting for the customer" | No | `orders/orders-page.md` | To do | `web/src/pages/WaitingOrders.tsx` `phone:chat/orders_tab#_Orders` |
| Send an order to the customer again after you changed it | Action | Orders, "Waiting for the customer", "Send again" | Orders tab, "Waiting for the customer", "Send again" | No | `orders/orders-page.md` | To do | `web/src/pages/WaitingOrders.tsx` `api:POST /v1/order-drafts/{id}/ask` |
| Show only one place's orders | Action | Orders, "Place:" | Orders tab, "Place: All places" | No | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/order_places#pickOrderPlace` |
| Show only paid orders, or only pay on delivery | Action | Orders, "Paid" or "Pay on delivery" | Orders tab, Filter, "How they pay" | No | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_OrderFilters` |
| Show only orders from customers, or only from linked businesses | Action | Orders, "Customers" or "Linked businesses" | Orders tab, Filter, "Who from" | No | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_OrderFilters` |
| Show the next orders in a long list ("Show more") | Action | Orders, "Show more" | Orders tab, "Show more" | No | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| See what still has to be made today | Action | Orders, "To make today" | Orders tab, "To make today" | No | `stock/made-daily.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| Start something new from the Orders tab: a new order, a sale, stock in or a booking | Action | No | Orders tab, the + button | No | `orders/orders-page.md` | To do | `phone:chat/orders_tab#_Orders` |
| Orders you sent to your own suppliers | Screen | Suppliers | Orders tab, "Buying from suppliers" | Type `suppliers` | `stock/orders-to-suppliers.md` | To do | `phone:chat/orders_tab#_Orders` |
| Order from a supplier by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `order from Dangote` | `stock/orders-to-suppliers.md` | To do | `chat:buying.order` |
| What each order shows about its money: Paid, Part-paid, Pay on delivery, On credit or Not paid | Screen | Orders, on each order | Orders tab, on each order | Type `orders` | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| Work through orders with the keyboard: arrows to move, X to select, A to accept, D to decline, R for ready, T for "I'm on it", Enter to open | Action | Orders, "Keyboard" keys | No | No | `orders/orders-page.md` | To do | `web:pages/OrderQueue#Queue` |

## Accepting and declining orders

Saying yes or no to a new order, one at a time or many at once. A linked business's order is on this page too; its rows are in [linked](linked.md).

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Accept an order | Action | Orders, "To accept", tick it, "Accept" | Orders tab, "Accept" on the order, or swipe it right | Type `accept order TK-A1B2C3` | `orders/accepting-and-declining.md` | Written | `api:POST /v1/orders/batch` `phone:chat/order_decide#_DecideSheet` `web:pages/ChatPageOrderCard#ChatPageOrderCard` `phone:chat/page_order_card#PageOrderChatCard` |
| Accept many orders at once | Action | Orders, tick them or "Select all shown", "Accept" | Orders tab, "Select", "Accept" | No | `orders/accepting-and-declining.md` | Written | `api:POST /v1/orders/batch` `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| Decline an order | Action | Orders, tick it, "Decline" | Orders tab, swipe it left, "Decline" | Type `decline order TK-A1B2C3` | `orders/accepting-and-declining.md` | Written | `api:POST /v1/orders/batch` `web:pages/OrderQueue#Decline` `phone:chat/order_decide#_DecideSheet` |
| Decline many orders at once | Action | Orders, tick them, "Decline" | Orders tab, "Select", "Decline" | No | `orders/accepting-and-declining.md` | Written | `api:POST /v1/orders/batch` `web:pages/OrderQueue#Decline` `phone:chat/orders_tab#_Orders` |
| Accept or decline from the request on the Approvals page | Action | Approvals, "Approve" or "Reject", "Confirm" | No | In WhatsApp or Telegram, "Approve" or "Reject"; or type `approvals` | `orders/accepting-and-declining.md` | Written | `web/src/pages/Approvals.tsx` `api/whatsapp_approvals.go` |
| Say why you decline ("Why (if you want to say)"); a customer is not sent it | Action | Orders, Decline, "Why (if you want to say)" | Only for a linked business's order | No | `orders/accepting-and-declining.md` | Written | `web:pages/OrderQueue#Decline` |
| Try again the orders that did not go through | Action | Orders, "Try again" | No, do it again | No | `orders/accepting-and-declining.md` | Written | `web:pages/OrderQueue#Queue` |
| An order that was accepted by itself says so | Screen | Orders, "Accepted by itself" | Orders tab, "Accepted by itself" | No | `orders/accepting-and-declining.md` | Written | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| Why some orders in a group were not accepted or declined | Message | Orders, after you press | Orders tab, after you press | No | `orders/accepting-and-declining.md` | Written | `api/order_batch.go` |
| A customer's order nobody answers in 24 hours is declined by itself | Limit | The order, "No answer within a day" | The order, "No answer within a day" | No | `orders/accepting-and-declining.md` | Written | `templates/library/storefront-order.json` |
| An accepted or declined order cannot be put back | Limit | The question before you decline | The question before you accept or decline | The question before you decline | `orders/accepting-and-declining.md` | Written | `web:pages/OrderQueue#Decline` `phone:chat/order_decide#_DecideSheet` |
| At most 500 orders in one go | Limit | Orders | Orders tab | No | `orders/accepting-and-declining.md` | Written | `api/order_batch.go` |
| A reason for declining is at most 500 letters | Limit | Orders, Decline | A linked business's order, Decline | No | `orders/accepting-and-declining.md` | Written | `web:pages/OrderQueue#Decline` |

## Moving an order on

Marking who is on an order, and taking it through your steps until the customer has it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say you are working on an order ("I'm on it"), so others leave it | Action | The order, "I'm on it" | The order, or Orders tab, Actions, "I'm on it" | No | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/{reference}/take` `mobile/lib/chat/order_take.dart` `web/src/pages/OrderQueue.tsx` |
| Let go of an order you were on ("Let go") | Action | The order, "Let go" | The order, or Actions, "Let go" | No | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/{reference}/let-go` `mobile/lib/chat/order_take.dart` |
| Take several orders at once ("Take") | Action | Orders, tick them, "Take" | Orders tab, "Take", for the first 10 nobody is on | No | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/batch` `phone:chat/orders_tab#_Orders` |
| See who is on an order, or who was asked to do it | Screen | Orders, on the order's row | Orders tab, on the order's row | No | `orders/moving-an-order-on.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |
| Give an order to another member of staff, or to nobody | Action | No | No | No | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/{reference}/reassign` |
| Move an order to the next step, such as Preparing or Ready | Action | Orders, tick it, "Mark ready"; or the order's own page | Orders tab, swipe right, or Actions, "Move to" | Type `order TK-A1B2C3 ready`, or tap Mark ready or delivered in the menu | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/batch` `chat:orders.move` `phone:chat/order_pickers#MarkOrderSheet` `phone:chat/order_pickers#OrdersPickPage` `phone:chat/storefront_orders_page#orderActions` `web/src/pages/OrderNext.tsx` |
| Undo the last move of an order | Action | No | Orders tab, "Undo" after you move it | No | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/{reference}/move` |
| Mark an order on the way | Action | Orders, Ready, "On the way" | Orders tab, Actions | Type `order TK-A1B2C3 on the way` | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/batch` `api/whatsapp_storefront.go` |
| Mark an order delivered, or collected by the customer | Action | Orders, "Delivered"; or the order, "They've collected it" | Orders tab, Actions, "Delivered" or "Collected" | Type `order TK-A1B2C3 delivered` | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/batch` `chat:orders.move` `phone:chat/order_pickers#MarkOrderSheet` |
| Deliver an order yourself ("I'll deliver it") | Action | Orders, "I'll deliver"; or the order, "I'll deliver it myself" | Orders tab, Actions, "I'll deliver it myself" | Tap I'll deliver it myself on the order's card | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/batch` `phone:chat/order_pickers#GiveRiderSheet` `web:pages/ChatPageOrderCard#ChatPageOrderCard` |
| Mark an order delivered for the rider | Action | The order, "Mark delivered for the rider" | The order, "Mark delivered for the rider" | Tap it on the order's card | `orders/moving-an-order-on.md` | To do | `phone:chat/storefront_orders_page#orderActions` `web:pages/ChatPageOrderCard#ChatPageOrderCard` `phone:chat/page_order_card#PageOrderChatCard` |
| Move an order to another of your places | Action | The order, "Move to another place" | The order, or Actions, "Move to another place" | No | `orders/moving-an-order-on.md` | To do | `api:POST /v1/orders/{reference}/place` `web:pages/StorefrontOrders#MoveToPlace` `phone:chat/order_places#pickOrderPlace` |
| An order left alone goes back to the list after 15 minutes to 2 hours | Limit | Orders settings, "Let go of an order after" | Orders settings, "Let go of an order after" | No | `orders/moving-an-order-on.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |

## Orders settings

How orders move at your business: accepting by itself, the steps you use, your day and what customers see.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Orders settings | Screen | Orders, "Settings" | Orders tab, the gear, "Orders settings" | No | `orders/orders-settings.md` | To do | `route:/orders/settings` `phone:chat/orders_settings#OrdersSettingsPage` `api:PUT /v1/order-settings` |
| How an order moves here: the steps in order | Screen | No | Orders settings, top of the page | No | `orders/orders-settings.md` | To do | `phone:chat/orders_settings#OrdersSettingsPage` |
| Accept every order by itself (with several places, one switch for each place) | Setting | Orders settings, "Auto-accept" | Orders settings, "Auto-accept" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#AutoAccept` `phone:chat/orders_settings#OrdersSettingsPage` `api:PUT /v1/order-settings` |
| Preparing: use this step or not | Setting | Orders settings, "Stages you use" | Orders settings, "Stages you use" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |
| Ready: use this step or not | Setting | Orders settings, "Stages you use" | Orders settings, "Stages you use" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |
| On the way: use this step or not | Setting | Orders settings, "Stages you use" | Orders settings, "Stages you use" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |
| What you call a step, such as "Cooking" for Preparing | Setting | Orders settings, "What you call" the step | Orders settings, tap the step | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#_NameSheet` |
| Second step: one more step of your own between Preparing and Ready | Setting | Orders settings, "Second step" | Orders settings, "Add a second step", and "Remove" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#_NameSheet` |
| The day ends at (18:00 to 03:00; 22:00 unless you change it) | Setting | Orders settings, "The day ends at" | Orders settings, "The day ends at" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |
| Let go of an order after 15, 30, 45, 60, 90 or 120 minutes | Setting | Orders settings, "Let go of an order after" | Orders settings, "Let go of an order after" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |
| Show how long orders usually take (customers see the usual wait) | Setting | Orders settings, "Customers" | Orders settings, "Customers" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Customers` `phone:chat/orders_settings#OrdersSettingsPage` |
| At least one step must stay in use | Limit | Orders settings, "Stages you use" | Orders settings, "Stages you use" | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#OrdersSettingsPage` |
| A step's name is at most 30 letters | Limit | Orders settings | Orders settings | No | `orders/orders-settings.md` | To do | `web:pages/OrderSettings#Working` `phone:chat/orders_settings#_NameSheet` |
| Only those who manage the shop can change Orders settings | Limit | Orders settings | Orders settings | No | `orders/orders-settings.md` | To do | `api:PUT /v1/order-settings` |

## Places you sell from

More than one shop, kitchen or pickup point: which orders each gets, its hours and its staff.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your places | Screen | Orders settings, "Places" | Orders settings, "Places" | No | `orders/places.md` | To do | `route:/orders/settings` `phone:chat/order_places#PlacesPage` |
| One place's page | Screen | Orders settings, Places, the place | Orders settings, Places, the place | No | `orders/places.md` | To do | `route:/orders/settings/places/:id` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Add a place | Action | Orders settings, "Add a place" | Places, "Add a place" | No | `orders/places.md` | To do | `api:POST /v1/order-places` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Put your places in order | Action | Orders settings, Places, "Put in order", "Up" and "Down" | Places, "Reorder" | No | `orders/places.md` | To do | `api:PUT /v1/order-places` `phone:chat/order_places#PlacesPage` |
| Which place gets an order, explained | Screen | No | Places, "Which place gets an order" | No | `orders/places.md` | To do | `phone:chat/order_places#PlacesPage` |
| A place's name | Setting | The place, "Name" | The place, "Name" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| A place's address | Setting | The place, "Address" | The place, "Address" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Customers can pick up here | Setting | The place, "Customers can pick up here" | The place, "Customers can pick up here" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Delivery areas it serves | Setting | The place, "Delivery areas it serves" | The place, "Delivery areas it serves" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| A place's opening hours: the shop's, or its own | Setting | The place, "Use the shop's hours" or "Set its own hours" | The place, "Use your shop's hours" or "Set its own hours" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Accept orders by itself (one place) | Setting | The place, How it runs, "Accept orders by itself" | The place, How it runs, "Accept orders by itself" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Show customers the usual wait (one place) | Setting | The place, How it runs, "Show customers the usual wait" | The place, How it runs, "Show customers the usual wait" | No | `orders/places.md` | To do | `api:PUT /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Close a place ("Close this place"); its open orders go to your main place | Action | The place, "Close this place" | The place, "Close this place" | No | `orders/places.md` | To do | `api:DELETE /v1/order-places/{id}` `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` |
| Staff by place: who works where | Screen | Orders settings, Places, staff | Places, "Staff by place" | No | `orders/places.md` | To do | `route:/orders/settings/staff` `web:pages/OrderPlaces#StaffPlaces` `phone:chat/order_places#StaffByPlacePage` |
| Change the places a member of staff sees ("Change places") | Setting | Staff by place, "Change places" | Staff by place, the person | No | `orders/places.md` | To do | `api:PUT /v1/order-staff/{user}` `web:pages/OrderPlaces#StaffPlaces` `phone:chat/order_places#StaffPlacesSheet` |
| Where customers collect: your pickup address | Setting | The order's card, "Add address"; or the order form, "Where do they collect?" | The order's card, "Add address" | Tap Add address on the order's card | `orders/places.md` | To do | `api:PUT /v1/order-pickup-address` `web:pages/PickupAddress#PickupAddressSheet` `phone:chat/pickup_address#PickupAddressSheet` |
| Tell the customers already waiting where to collect ("Save and tell") | Action | Where customers collect, "Save and tell" | Where customers collect, "Save and tell" | No | `orders/places.md` | To do | `api:PUT /v1/order-pickup-address` `web:pages/PickupAddress#PickupAddressSheet` `phone:chat/pickup_address#PickupAddressSheet` |
| Your main place cannot be closed | Limit | The place | The place | No | `orders/places.md` | To do | `api:DELETE /v1/order-places/{id}` |
| Owners and managers always see every place | Limit | Staff by place | Staff by place | No | `orders/places.md` | To do | `api:PUT /v1/order-staff/{user}` |
| A place's name is at most 80 letters, its address 200, and a pickup address 300 | Limit | The place; Where customers collect | The place; Where customers collect | No | `orders/places.md` | To do | `web:pages/OrderPlaces#PlaceEditor` `phone:chat/order_places#PlacePage` `phone:chat/pickup_address#PickupAddressSheet` |
| A customer is shown at most 10 pickup places in a chat | Limit | The customer's chat | The customer's chat | Yes, 3 of them as buttons | `orders/places.md` | To do | `api/order_drafts_places.go` |

## All customer orders

The full list of what customers sent, old and new, of every kind.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| All customer orders | Screen | Orders, "All customer orders" | Orders tab, Older orders, "From customers" | Type `orders` | `orders/all-customer-orders.md` | To do | `route:/storefront/orders` `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |
| Show only orders with one status, such as Completed, Declined, Expired or Refund due | Action | All customer orders, "Show" | From customers, the chips | No | `orders/all-customer-orders.md` | To do | `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |
| Show only orders from one of your pages | Action | All customer orders, "From" | From customers, "From: Every front" | Type `orders for Snacks` | `orders/all-customer-orders.md` | To do | `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` `api/chat_fronts.go` |
| What came in: an order, an order from a chat, an order in the app, a question, a call-back, a booking, a hire, a space booking, tickets, an enrolment or a quote | Screen | All customer orders, on each row | From customers, on each row | Type `orders` | `orders/all-customer-orders.md` | To do | `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |
| Load the newest orders now | Action | All customer orders, "Refresh" | From customers, pull down | No | `orders/all-customer-orders.md` | To do | `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |
| Go to orders from linked businesses | Action | Orders, "All linked orders" | Orders tab, Older orders, "From linked businesses" | No | `linked/orders-from-linked-businesses.md` | To do | `web:pages/OrderQueue#Queue` `phone:chat/orders_tab#_Orders` |

## One order

Everything about one order: what was bought, who bought it, how it was paid and what happened.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| One order | Screen | All customer orders, the order | The order, from any list | Type `order TK-A1B2C3` | `orders/one-order.md` | To do | `route:/storefront/orders/:reference` `phone:chat/storefront_orders_page#StorefrontOrderPage` `phone:chat/storefront_orders_page#_StorefrontOrder` `chat:orders.one` |
| The order's card in the chat with Taskiem, with its buttons | Screen | In the chat with Taskiem | In the chat with Taskiem | Comes by itself, or type `order TK-A1B2C3` | `orders/one-order.md` | To do | `web:pages/ChatPageOrderCard#ChatPageOrderCard` `phone:chat/page_order_card#PageOrderChatCard` |
| What the order says: status, when it came, items, new prices, total, how it is had, payment, when payment expires, note, who decided | Screen | The order, "Details" | The order | Type `order TK-A1B2C3` | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Show customer's details that are hidden | Action | The order, "Show customer's details" | The order, "Show customer's details" | No | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Showing a customer's details is written in the audit log, and needs the right to see personal details | Limit | The order | The order | No | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Call the customer, write to them on WhatsApp or by email, or open their place on the map | Action | The order, "Customer" | The order, "Call", "WhatsApp", "Email", "Map" | No | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Write to a customer who ordered in the Taskiem app | Action | The order, "Write to them in the app" | The order, "Write to them in the app" | No | `orders/one-order.md` | To do | `api:POST /v1/customer-chats/app` `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Save the customer for next time, with their address | Action | The order, "Save" the customer for next time | The order, "Save" the customer for next time | No | `orders/one-order.md` | To do | `api:POST /v1/storefront/orders/{reference}/save-customer` `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Undo a payment matched to the wrong order ("Undo the match") | Action | The order, Money, "Undo the match" | The order, Money, "Undo the match" | No | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Invoice an order, or send its invoice | Action | The sale's page, "Invoice this order" | The order, "Invoice this order" or "Send invoice" | No | `orders/one-order.md` | To do | `route:/chat/customer/:id/sales/:sale` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| Open the linked order an order came from | Action | The order, "Open the linked order" | The order, "Open the linked order" | No | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#_StorefrontOrder` |
| See where the order's workflow is | Action | The order, "See where the workflow is" | No | No | `orders/one-order.md` | To do | `web/src/pages/StorefrontOrders.tsx` |
| Mark an order paid, in cash or by a transfer that came in | Action | In the chat with Taskiem | In the chat with Taskiem | Type `order TK-A1B2C3 paid cash` or `order TK-A1B2C3 paid transfer` | `orders/one-order.md` | To do | `chat:orders.paid` |
| Undo an order marked paid in cash | Action | In the chat with Taskiem | In the chat with Taskiem | Tap Undo under the answer | `orders/one-order.md` | To do | `api/chat_order_paid.go` |
| Fill in the chat menu's questions about an order (which order, ready or delivered, cash or transfer) | Action | In the chat with Taskiem, the menu | In the chat with Taskiem, the menu's form | Send `menu`, then Orders | `chat/menus.md` | To do | `phone:chat/menu_card#_ActionForm` `phone:chat/menu_card#ActionFormSheet` `phone:chat/menu_card#ActionFormSlip` `phone:chat/menu_card#_ActionAnswer` |

## Cancelling and refunds

Stopping an order after you took it, and sending the customer's money back.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cancel an order | Action | The order, "Cancel order"; or the order's card | The order, "Cancel order"; or the order's card | Type `cancel order TK-A1B2C3` | `orders/cancelling-and-refunds.md` | To do | `api:POST /v1/storefront/orders/{reference}/cancel` `phone:chat/storefront_orders_page#orderActions` `web:pages/ChatPageOrderCard#ChatPageOrderCard` `phone:chat/page_order_card#PageOrderChatCard` |
| Orders whose money is due back ("Refund due") | Screen | All customer orders, Show, "Refund due" | Chat menu, "Refund an order"; or From customers, "Refund due" | No | `orders/cancelling-and-refunds.md` | To do | `phone:chat/order_pickers#OrdersPickPage` `web:pages/StorefrontOrders#StorefrontOrders` |
| Refund a card payment through Paystack | Action | The order, "Refund through Paystack" | The order, "Refund through Paystack" | Type `refund TK-A1B2C3` | `orders/cancelling-and-refunds.md` | To do | `api:POST /v1/storefront/orders/{reference}/refund` `chat:orders.refund` `phone:chat/storefront_orders_page#orderActions` |
| Send the money back to the customer's bank account ("Pay it back") | Action | The order, "Pay it back" | The order, "Pay it back" | No | `orders/cancelling-and-refunds.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#orderActions` |
| Mark an order refunded after you sent the money yourself | Action | The order, "Mark refunded" | The order, "Mark refunded" | Type `refunded TK-A1B2C3` | `orders/cancelling-and-refunds.md` | To do | `api:POST /v1/storefront/orders/{reference}/refunded` `phone:chat/order_pickers#RefundSheet` `api/whatsapp_bookings.go` |
| Say how you sent a refund: bank transfer, cash or other | Action | No | Refund an order, "How did you send it?" | No | `orders/cancelling-and-refunds.md` | To do | `phone:chat/order_pickers#RefundSheet` `phone:chat/order_pickers#_choose` |
| Money to send back for items taken off orders ("Money to send back") | Action | Orders, "Money to send back" | Orders tab, "Money to send back" | No | `stock/made-daily.md` | To do | `route:/orders/send-back` |
| Only an owner who may pay can use "Pay it back" | Limit | The order | The order | No | `orders/cancelling-and-refunds.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#orderActions` |
| A refund through Paystack comes from your Paystack balance | Limit | The order, before you refund | The order, before you refund | Yes, the same | `orders/cancelling-and-refunds.md` | To do | `web/src/pages/StorefrontOrders.tsx` |

## Items sold out after the order

When something ordered has run out: marking it out, and what happens to the orders that have it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How an item is sold and whether it is out today | Screen | The item, "How it is sold" | The product's form, "How it is sold" | No | `stock/made-daily.md` | To do | `route:/orders/items/:id` |
| Change how an item is sold | Setting | The item, "How it is sold" | The product's form, "How it is sold" | No | `stock/made-daily.md` | To do | `api:PUT /v1/order-items/{id}/kind` |
| Mark an item out for today, and take it off the orders that have it, decline them or keep them | Action | The item, "We're out for today" | The product's form, "We're out for today" | No | `stock/made-daily.md` | To do | `api:POST /v1/order-items/{id}/out` |
| Put an item back on sale the same day | Action | The item, "Back on sale today" | The product's form, "Back on sale today" | No | `stock/made-daily.md` | To do | `api:DELETE /v1/order-items/{id}/out` |

## Orders and your riders

What an order shows about its delivery. How riders are added, offered orders and paid is in the desk list.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| An order's delivery: who has it, how far it got, the fee and the customer's rating | Screen | The order, "Delivery" | The order, "Delivery" | Type `order TK-A1B2C3` | `desk/giving-orders-to-riders.md` | To do | `phone:chat/storefront_orders_page#OrderDelivery` `web/src/pages/Dispatch.tsx` |
| Offer an order to a free rider from the order's own page | Action | The order, "Offer to a free rider" | The order, "Offer to a free rider"; or "Next free rider" in "Give to a rider" | Tap "Next in turn" when asked who takes it | `desk/giving-orders-to-riders.md` | To do | `api:POST /v1/storefront/orders/{reference}/offer` `phone:chat/storefront_orders_page#OrderDelivery` `phone:chat/order_pickers#GiveRiderSheet` |
| Pick the rider for an order from its card | Action | The order's card, "Give to a rider" | The order's card, "Give to a rider" | Tap "Give to a rider" on the order's card | `desk/giving-orders-to-riders.md` | To do | `api:POST /v1/storefront/orders/{reference}/offer` `phone:chat/storefront_orders_page#RiderSheet` `phone:chat/order_pickers#GiveRiderSheet` `phone:chat/page_order_card#PageOrderChatCard` `web:pages/ChatPageOrderCard#ChatPageOrderCard` |
| Orders ready for a rider, and orders already with one | Screen | Orders, "Ready" | Chat menu, "Give to a rider" | Type `deliveries` | `desk/giving-orders-to-riders.md` | To do | `phone:chat/order_pickers#OrdersPickPage` |
| Take back an order a rider has, from a list of them | Action | The order, "Take it back" | Chat menu, "Take an order back"; or the order, "Take it back" | Type `release TK-A1B2C3` | `desk/giving-orders-to-riders.md` | To do | `api:POST /v1/storefront/orders/{reference}/release` `phone:chat/order_pickers#OrdersPickPage` `phone:chat/storefront_orders_page#OrderDelivery` |
| Confirm a delivery, and pay the rider's fee or say it was paid in cash, from the order | Action | The order, "Confirm, pay the fee" or "Paid in cash"; or the order's card | The order, "Confirm, pay the fee" or "Paid in cash"; or the order's card | Type `confirm TK-A1B2C3` | `desk/paying-riders.md` | To do | `api:POST /v1/storefront/orders/{reference}/confirm` `phone:chat/storefront_orders_page#OrderDelivery` `phone:chat/page_order_card#PageOrderChatCard` `web:pages/ChatPageOrderCard#ChatPageOrderCard` |
| Riders who were offered an order before | Screen | The order, "Earlier offers" | The order, "Show earlier offers" | No | `desk/giving-orders-to-riders.md` | To do | `phone:chat/storefront_orders_page#OrderDelivery` `web/src/pages/Dispatch.tsx` |
| Add a rider, or call the one who has the order, from the order's card | Action | The order's card, "Add a rider" | The order's card, "Add a rider", "Call rider" | Type `add rider Musa 0803 123 4567 Ikeja` | `desk/riders.md` | To do | `phone:chat/page_order_card#PageOrderChatCard` `web:pages/ChatPageOrderCard#ChatPageOrderCard` |
| The Deliveries page, and turning deliveries on | Screen | Deliveries | Deliveries, "Turn on deliveries" | Type `turn on deliveries` | `desk/giving-orders-to-riders.md` | To do | `phone:chat/storefront_orders_page#DeliveriesPage` |
| How orders are offered to riders: the settings page | Screen | Deliveries, "How orders are offered" | Deliveries, "How orders are offered" | No | `desk/giving-orders-to-riders.md` | To do | `phone:chat/storefront_orders_page#_DispatchSettings` |
| A delivery sent to you to ride: its page, and the question before you accept it | Screen | The chat with the business | Deliveries, or the chat with the business, "Accept this delivery?" | The delivery's card | `desk/for-riders.md` | To do | `phone:chat/order_view#DeliveryView` `phone:chat/order_decide#_DeliverySheet` |
| Free, Busy till a time, or Off: whether you can be offered work | Setting | The chat's tools, "Availability" | Deliveries, "Your availability" | Type `on`, `off` or `busy till 3pm` | `desk/for-riders.md` | To do | `api:PUT /v1/availability` `web:pages/ChatAvailability#AvailabilitySheet` `phone:chat/availability_sheet#AvailabilitySheet` |

## Quotes, questions and call-backs

Requests that need an answer from you before they become an order.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Requests waiting for a price | Screen | All customer orders, a Quote | From customers, a Quote | Type `quotes` | `orders/quotes-and-questions.md` | To do | `api/chat_fronts.go` `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |
| Send a customer the price of what they asked for | Action | In the chat with Taskiem | In the chat with Taskiem | Type `quote TK-A1B2C3 45000` | `orders/quotes-and-questions.md` | To do | `api:POST /v1/storefront/orders/{reference}/quote` `api/chat_fronts.go` |
| A question a customer sent from your page | Screen | All customer orders, a Question | From customers, a Question | Its card in the chat | `orders/quotes-and-questions.md` | To do | `web:pages/StorefrontOrders#StorefrontOrders` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |
| A customer asking to be called back, and the best time | Screen | All customer orders, a Call-back | From customers, a Call-back | Its card in the chat | `orders/quotes-and-questions.md` | To do | `web/src/pages/StorefrontOrders.tsx` `phone:chat/storefront_orders_page#StorefrontOrdersPage` |

## Order notifications

How much you are told about new orders, and the day's totals.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How often you are told about orders ("Order notifications", just for you) | Setting | Settings, Notifications, "Order notifications" | Settings, Notifications, "Order notifications" | No | `orders/order-notifications.md` | To do | `api:PUT /v1/order-notices` `web:pages/NotificationSettings#OrderNotifications` `phone:chat/order_notices#_NoticesSheet` |
| Every order: told each time | Setting | Order notifications, "Every order" | Order notifications, "Every order" | No | `orders/order-notifications.md` | To do | `web:pages/NotificationSettings#OrderNotifications` `phone:chat/order_notices#_NoticesSheet` |
| Summaries when busy: one message for many orders | Setting | Order notifications, "Summaries when busy" | Order notifications, "Summaries when busy" | No | `orders/order-notifications.md` | To do | `web:pages/NotificationSettings#OrderNotifications` `phone:chat/order_notices#_NoticesSheet` |
| Only what needs me | Setting | Order notifications, "Only what needs me" | Order notifications, "Only what needs me" | No | `orders/order-notifications.md` | To do | `web:pages/NotificationSettings#OrderNotifications` `phone:chat/order_notices#_NoticesSheet` |
| More than 5 orders in 5 minutes counts as busy, and a summary comes every 5 minutes | Limit | Order notifications | Order notifications | Yes, the same | `orders/order-notifications.md` | To do | `web:pages/NotificationSettings#OrderNotifications` `phone:chat/order_notices#_NoticesSheet` |
| An order needs you: a new one, or one waiting | Message | The bell | Phone notification | WhatsApp, Telegram or Slack, for those who handle orders | `orders/order-notifications.md` | To do | `push:orders` |
| An order is waiting for a rider, a delivery or a pickup | Message | The bell | Phone notification | WhatsApp, Telegram or Slack | `orders/order-notifications.md` | To do | `api/order_finish.go` |
| The day at a glance: a card that keeps today's orders up to date | Message | In the chat with Taskiem, the orders bar | In the chat with Taskiem, the orders card | WhatsApp, Telegram or Slack | `orders/order-notifications.md` | To do | `web/src/pages/ChatOrderDay.tsx` `mobile/lib/chat/order_day_card.dart` `api/order_days.go` |
| The end of the day: how many orders, how much, how many done and cancelled | Message | The bell | Phone notification | WhatsApp, Telegram or Slack | `orders/order-notifications.md` | To do | `api/order_days.go` |

## Taking an order in a customer's chat

Turning what a customer writes into an order they confirm, with its price, delivery and payment.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| An order in a customer's chat: its card, before and after the customer confirms | Screen | The customer's chat, the order's card | The customer's chat, the order's card | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#OrderCard` `phone:chat/customer_orders#_WholeOrder` `api:PUT /v1/order-drafts/{id}` |
| Start an order for the customer | Action | The customer's chat, "Start an order" | The customer's chat, "Start an order" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/customer-chats/{id}/orders` `web/src/pages/CustomerOrders.tsx` `mobile/lib/chat/customer_orders.dart` |
| Make an order from what they wrote or said ("Make the order", or "Change it" first) | Action | The customer's chat, "An order in their words" | The customer's chat, "An order in their words" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/customer-chats/{id}/messages/{message}/make_order` `web/src/pages/CustomerVoice.tsx` `mobile/lib/chat/customer.dart` |
| Record a promise to pay as a payment plan ("Record the promise") | Action | The customer's chat, "A promise to pay, in their words" | The customer's chat, "A promise to pay, in their words" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/customer-chats/{id}/messages/{message}/record_plan` `web/src/pages/CustomerVoice.tsx` `mobile/lib/chat/customer.dart` |
| Say which of your products a line means | Action | The order's card, the line | The order's card, the line | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#LineRow` `phone:chat/customer_orders#_Settle` `api:PUT /v1/order-drafts/{id}` |
| Change how many, or choose the size, colour or choices of a line | Action | The order's card, the line | The order's card, the line | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#LineRow` `phone:chat/customer_orders#_Settle` `api:PUT /v1/order-drafts/{id}` |
| Give the price for one | Action | The order's card, the line | The order's card, the line | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#LineRow` `phone:chat/customer_orders#_Settle` `api:PUT /v1/order-drafts/{id}` |
| Add what they asked for as a new product | Action | The order's card, the line, "Add as a product" | The order's card, the line, "Add as a product" | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#LineRow` `phone:chat/customer_orders#_Settle` `api:PUT /v1/order-drafts/{id}` |
| Say you do not sell it | Action | The order's card, the line, "We don't sell it" | The order's card, the line, "We don't sell it" | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#LineRow` `phone:chat/customer_orders#_Settle` `api:PUT /v1/order-drafts/{id}` |
| Add an item to the order, or take one off | Action | The order's card, "Add an item" | The order's card, "Add an item" | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#AddItem` `phone:chat/customer_orders#_WholeOrder` `api:PUT /v1/order-drafts/{id}` |
| How they get it: delivered, or they pick it up and where | Action | The order's card, "How they get it", "Pick up from" | The order's card, "How they get it", "Pick up from" | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#Details` `phone:chat/customer_orders#_WholeOrder` `api:PUT /v1/order-drafts/{id}` |
| Deliver to: the address, the delivery area and the delivery fee | Action | The order's card, "Deliver to", "Delivery area", "Delivery fee" | The order's card, "Deliver to", "Delivery area", "Delivery fee" | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#Details` `phone:chat/customer_orders#_WholeOrder` `api:PUT /v1/order-drafts/{id}` |
| How they pay: now by bank transfer, when it arrives, or arranged with them | Action | The order's card, "How they pay" | The order's card, "How they pay" | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#Details` `phone:chat/customer_orders#_WholeOrder` `api:PUT /v1/order-drafts/{id}` |
| Write a note on the order | Action | The order's card, the note | The order's card, the note | No | `orders/taking-an-order-in-a-chat.md` | To do | `web:pages/CustomerOrders#Details` `phone:chat/customer_orders#_WholeOrder` `api:PUT /v1/order-drafts/{id}` |
| Ask the customer to confirm the order | Action | The order's card, "Ask them" or "Send again" | The order's card, "Ask them" or "Send again" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/order-drafts/{id}/ask` `web:pages/CustomerOrders#OrderCard` `phone:chat/customer_orders#_WholeOrder` |
| Confirm the order for the customer, once they have agreed | Action | The order's card, "Confirm" | The order's card, "Confirm" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/order-drafts/{id}/confirm` `web:pages/CustomerOrders#OrderCard` `phone:chat/customer_orders#_WholeOrder` |
| Tell the customer again about a confirmed order ("Send it again") | Action | The customer's chat, "Send it again" | The customer's chat, "Send it again" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/order-drafts/{id}/tell` `web/src/pages/CustomerOrders.tsx` `mobile/lib/chat/customer_orders.dart` |
| Drop an order that will not happen | Action | The order's card, "Drop" | The order's card, "Drop" | No | `orders/taking-an-order-in-a-chat.md` | To do | `api:POST /v1/order-drafts/{id}/drop` `web:pages/CustomerOrders#OrderCard` `phone:chat/customer_orders#_WholeOrder` |
| Forget the item Taskiem learnt for some words, or the delivery area it learnt for a place | Action | In the chat with Taskiem | In the chat with Taskiem | Type `forget order words zobo` or `forget zone Yaba` | `orders/taking-an-order-in-a-chat.md` | To do | `api/order_words.go` |
| At most 30 lines on an order | Limit | The order's card | The order's card | No | `orders/taking-an-order-in-a-chat.md` | To do | `engine/orders/read/read.go` |
| A price for one is at most ₦10,000,000 | Limit | The order's card | The order's card | No | `orders/taking-an-order-in-a-chat.md` | To do | `api/order_drafts.go` |
| A new product's name is at most 120 letters, the address 300 and the note 500 | Limit | The order's card | The order's card | No | `orders/taking-an-order-in-a-chat.md` | To do | `api/order_drafts.go` `web:pages/CustomerOrders#Details` |
| A chat order to be paid by transfer lapses after 48 hours without the money | Limit | The order's card | The order's card | Yes, the same | `orders/taking-an-order-in-a-chat.md` | To do | `engine/storefront/chat.go` |

## New order, on the phone

Writing an order yourself for a customer, from the Orders tab.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| New order: who is it for? | Screen | No | Orders tab, +, "New order" | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderWhoPage` |
| New order: what they are buying | Screen | No | New order, after the customer | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderPage` `api:POST /v1/customer-chats/{id}/orders` |
| Add something that is not in your products ("Add something not in the list") | Action | No | New order, "Add something not in the list" | No | `orders/new-order.md` | To do | `phone:chat/new_order#_OwnLineSheet` |
| Change a product's price for this order only | Action | No | New order, the price of the item | No | `orders/new-order.md` | To do | `phone:chat/new_order#_PriceSheet` |
| Pickup or delivery, and the delivery fee, on a new order | Action | No | New order | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderPage` |
| Note to them | Action | No | New order, "Note to them" | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderPage` |
| Send a new order to the customer to confirm | Action | No | New order, "Send to" the customer "to confirm" | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderPage` `api:POST /v1/order-drafts/{id}/ask` |
| Make the order at once ("They've already agreed") | Action | No | New order, "They've already agreed" | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderPage` `api:POST /v1/order-drafts/{id}/confirm` |
| How are they paying: a pay link, paid in cash, by transfer, on delivery, or arranged with them | Action | No | New order, "How are they paying?" | No | `orders/new-order.md` | To do | `phone:chat/new_order#NewOrderPage` |
| Undo an order just marked paid in cash | Action | No | Orders tab, "Undo" right after the new order is made | No | `orders/new-order.md` | To do | `api:POST /v1/order-drafts/{id}/cash/undo` `phone:chat/orders_tab#_Orders` |
| Something not in your list is at most 120 letters, and a note 500 | Limit | No | New order | No | `orders/new-order.md` | To do | `phone:chat/new_order#_OwnLineSheet` `phone:chat/new_order#NewOrderPage` |

## Chatting with customers

Reading and answering customers who write on WhatsApp or in the Taskiem app.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A customer's conversation | Screen | Chats, the customer | Chats, the customer | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` `api:POST /v1/customer-chats/{id}/read` `api:POST /v1/customer-chats/{id}/typing` |
| Every customer who has written, and the archived ones | Screen | Chats, "Customers" | Chats, "Customers" | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChatSettings#CustomersSheet` `phone:chat/chat_link_page#_CustomersSheet` |
| Search your customers | Action | Chats, Customers, the search box | Chats, Customers, the search box | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChatSettings#CustomersSheet` `phone:chat/chat_link_page#_CustomersSheet` |
| Reply to a customer | Action | The customer's chat, "Reply" | The customer's chat, "Reply" | No | `orders/chatting-with-customers.md` | To do | `api:POST /v1/customer-chats/{id}/messages` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Your reply goes on WhatsApp, or in the app | Action | The customer's chat, "Your reply goes" | The customer's chat, "Your reply goes" | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#LineChooser` `phone:chat/customer#CustomerScreen` |
| Edit a message you sent | Action | The customer's chat, the message, "Edit"; or the up arrow key | The customer's chat, hold the message, "Edit" | No | `orders/chatting-with-customers.md` | To do | `api:PATCH /v1/customer-chats/{id}/messages/{message}` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Send a photo, a PDF or a voice note | Action | The customer's chat, the clip and the microphone | The customer's chat, + and the microphone | No | `orders/chatting-with-customers.md` | To do | `api:POST /v1/customer-chats/{id}/files` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer_app#_CardPicker` |
| Send a card: an order, a pay link, a delivery, an invoice, a booking or a product | Action | The customer's chat, "Send a card" | The customer's chat, + | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerCards#CardSheet` `phone:chat/customer_app#_CardPicker` `api:POST /v1/customer-chats/{id}/messages` |
| Send a message as an offer | Action | The customer's chat, "Send as an offer" | The customer's chat, +, "Send as an offer" | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer_app#_CardPicker` `api:POST /v1/customer-chats/{id}/messages` |
| Archive a customer's chat, or bring it back | Action | The customer's chat, menu, "Archive" or "Unarchive" | The customer's chat, menu, "Archive" or "Unarchive" | No | `orders/chatting-with-customers.md` | To do | `api:PUT /v1/customer-chats/{id}` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Mute notifications from a customer, or turn them on again | Action | The customer's chat, menu, "Mute notifications" | The customer's chat, menu, mute | No | `orders/chatting-with-customers.md` | To do | `api:PUT /v1/customer-chats/{id}` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Block a customer | Action | The customer's chat, menu, "Block this customer" | The customer's chat, menu, block | No | `orders/chatting-with-customers.md` | To do | `api:POST /v1/customer-chats/{id}/block` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Unblock a customer | Action | The customer's chat, menu, "Unblock this customer" | The customer's chat, menu, unblock | No | `orders/chatting-with-customers.md` | To do | `api:DELETE /v1/customer-chats/{id}/block` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Orders link: turn a customer's own page of orders, invoices and receipts off, or on with a new link | Setting | The customer's chat, menu, "Orders link" | The customer's chat, menu, "Orders link" | No | `orders/chatting-with-customers.md` | To do | `api:PUT /v1/customer-chats/{id}/orders-link` `api:PUT /v1/customer-sales/{who}/orders-link` `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Delete the recording of a customer's voice note; its words stay | Action | The customer's chat, the voice note, "Delete the recording" | The customer's chat, hold the voice note, "Delete the recording" | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Save what a customer wrote or sent ("Save as…") | Action | The customer's chat, the message, "Save as…" | The customer's chat, hold the message, "Save as…" | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| Whether a message was sent, delivered, read or not delivered | Screen | The customer's chat, the ticks | The customer's chat, the ticks | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| What Taskiem answered a customer at once ("Answered at once") | Screen | The customer's chat, under their message | The customer's chat, under their message | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| A customer who sent STOP: what they wrote is deleted, and you cannot write to them until they send START | Screen | The customer's chat | The customer's chat | The customer sends `STOP` or `START` | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` `api/customer_chat.go` |
| A customer wrote to you | Message | The bell | Phone notification | No | `orders/chatting-with-customers.md` | To do | `bell:api/customer_chat#tellCustomerMessageTx` `push:customers` |
| Your reply sent as a WhatsApp message the customer answers to carry on, more than a day after they wrote | Message | No | No | To the customer on WhatsApp | `orders/chatting-with-customers.md` | To do | `whatsapp:taskiem_customer_reply` |
| A customer confirmed the order you sent | Message | The bell | Phone notification | No | `orders/chatting-with-customers.md` | To do | `bell:api/order_drafts#tellOrderConfirmedTx` |
| A customer said yes to an order you changed since, or that cannot be placed now | Message | The bell | Phone notification | No | `orders/chatting-with-customers.md` | To do | `bell:api/order_drafts#tellYesHeldTx` |
| A message is at most 2,000 letters | Limit | The customer's chat | The customer's chat | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `phone:chat/customer#CustomerScreen` |
| More than a day after a customer wrote on WhatsApp, a reply is at most 900 letters | Limit | The customer's chat | The customer's chat | No | `orders/chatting-with-customers.md` | To do | `web:pages/CustomerChat#CustomerPane` `api/customer_chat.go` |
| A photo is at most 10 MB, a PDF 25 MB and a voice note 5 minutes | Limit | The customer's chat | The customer's chat | No | `orders/chatting-with-customers.md` | To do | `api:POST /v1/customer-chats/{id}/files` |
| A customer gets at most 2 offers a week, and only if they said yes to offers | Limit | The customer's chat | The customer's chat | No | `orders/chatting-with-customers.md` | To do | `api:POST /v1/customer-chats/offers` |

## Customer chats settings

The link customers start a chat from, and what happens when nobody answers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The Customer chats page: your link, and how you take chats | Screen | Settings, "Customer chats" | Settings, Customers, "Customer chats" | No | `orders/customer-chats.md` | To do | `route:/settings/customers` `web:pages/CustomerChatSettings#YourChatLink` |
| Copy your chat link, or the words to send with it | Action | Customer chats, "Copy the words", "Copy the link" | Customer chats, copy or share | No | `orders/customer-chats.md` | To do | `web:pages/CustomerChatSettings#YourChatLink` |
| Make a new chat link; the old one stops working | Action | Customer chats, "Make a new link" | Customer chats, "New link" | No | `orders/customer-chats.md` | To do | `api:POST /v1/customers/chat-link` `web:pages/CustomerChatSettings#YourChatLink` |
| Customers can start a chat with you in the Taskiem app | Setting | Customer chats, "Customers can start a chat with you" | Customer chats, "Take chats in the Taskiem app" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/settings/customer-chats` `web:pages/CustomerChatSettings#TakingChats` |
| The chat button on your shop's page: both, in Taskiem, or WhatsApp | Setting | Customer chats, "On your shop's page" | Customer chats, "Your shop's chat button" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/settings/customer-chats` `web:pages/CustomerChatSettings#TakingChats` |
| End updates to customers on Taskiem's WhatsApp number with your chat link | Setting | Customer chats, "End updates to customers on Taskiem's WhatsApp number with your chat link" | Customer chats, "Your link at the end of updates" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/settings/customer-chats` `web:pages/CustomerChatSettings#TakingChats` |
| Offer WhatsApp on your chat link's page | Setting | Customer chats, "Offer WhatsApp on your chat link" | Customer chats, "Offer WhatsApp on your chat link" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/settings/customer-chats` `web:pages/CustomerChatSettings#TakingChats` |
| Answer when you are closed, in your own words | Setting | Customer chats, "Answer when you are closed", "Your words" | Customer chats, "Answer when you're closed", "Your words" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/customers/chat-settings` `web:pages/CustomerChatSettings#WhenNobodyAnswers` |
| Put a customer waiting 30 minutes on Needs you | Setting | Customer chats, "Put a customer waiting 30 minutes on Needs you" | Customer chats, "Needs you" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/customers/chat-settings` `web:pages/CustomerChatSettings#WhenNobodyAnswers` |
| Tell the owner when a customer waits 2 hours | Setting | Customer chats, "Tell the owner when a customer waits 2 hours" | Customer chats, "Tell the owner" | No | `orders/customer-chats.md` | To do | `api:PUT /v1/customers/chat-settings` `web:pages/CustomerChatSettings#WhenNobodyAnswers` |
| Send one offer to every customer who said yes to offers | Action | Customer chats, "Send an offer" | Customer chats, "Send an offer" | No | `orders/customer-chats.md` | To do | `api:POST /v1/customer-chats/offers` `web:pages/CustomerChatSettings#SendOffer` |
| A customer has waited 2 hours for an answer | Message | The bell, for owners | Phone notification, for owners | No | `orders/customer-chats.md` | To do | `bell:api/customer_app#ownersTick` |
| Your answer for when you are closed is sent once a day to a customer who writes | Message | No | No | To the customer, in their chat | `orders/customer-chats.md` | To do | `api/customer_app.go` |
| Your words for when you are closed are at most 300 letters, with no links | Limit | Customer chats | Customer chats | No | `orders/customer-chats.md` | To do | `api/customer_app.go` |
| For 30 days, an old chat link says it no longer works | Limit | Customer chats, "Make a new link" | Customer chats, "New link" | No | `orders/customer-chats.md` | To do | `api:POST /v1/customers/chat-link` |

## What a customer has bought

The sales in a customer's chat: what they bought, what is paid and what is still owed.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Sales to a customer: sold, paid and still owed | Screen | The customer's chat, menu, "Sales" | The customer's chat, menu, "Sales" | No | `orders/what-a-customer-has-bought.md` | To do | `route:/chat/customer/:id/sales` `phone:chat/sales#SalesListPage` |
| Search a customer's sales, or show only those to pay, part paid, paid or cancelled | Action | Sales, the search box and the choices | Sales, the search box and "Show" | No | `orders/what-a-customer-has-bought.md` | To do | `route:/chat/customer/:id/sales` `phone:chat/sales#SalesListPage` |
| One sale: its order, invoice, payments and receipts together | Screen | Sales, the sale | Sales, the sale | No | `orders/what-a-customer-has-bought.md` | To do | `route:/chat/customer/:id/sales/:sale` `phone:chat/sales#SaleDetailPage` `phone:chat/sales#_SaleOpen` |
| Send the sale's invoice, or remind them to pay | Action | The sale, "Send invoice" or "Remind them" | The sale, "Send invoice" or "Remind them" | No | `orders/what-a-customer-has-bought.md` | To do | `route:/chat/customer/:id/sales/:sale` `phone:chat/sales#_SaleOpen` |
| See the sale in the chat | Action | The sale, "See in chat" | The sale, "See in chat" | No | `orders/what-a-customer-has-bought.md` | To do | `route:/chat/customer/:id/sales/:sale` `phone:chat/sales#_SaleOpen` |
| Download everything about a sale ("Download all") | Action | The sale, "Download all" | The sale, "Download all" | No | `orders/what-a-customer-has-bought.md` | To do | `route:/chat/customer/:id/sales/:sale` `phone:chat/sales#_SaleOpen` |

## What your customers are told

Every message an order sends the customer. They go by email first and by text message when there is no email, or in the chat the customer ordered from.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your order is accepted, with a link to pay within a day | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your order is confirmed: we will deliver it, or tell you when to collect it | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your payment was received | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your order cannot be taken, and whether your payment will be refunded | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your payment link has expired, or the order was not paid in full in time and closed | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your order is ready, and where to collect it | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` `api/pickup_from.go` |
| Your order is on its way, with the rider's name and phone number | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| An item sold out and was taken off your order, and how the money comes back | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your deposit came, and how much is left to pay | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| Your quote is ready, with a link to accept it | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| We have your question, or we will call you back | Message | No | No | To the customer: email, SMS or their chat | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` |
| The order you wrote for a customer in a chat, asking them to confirm it | Message | No | No | To the customer in their chat, with Confirm to tap or `YES` to reply | `orders/what-customers-are-told.md` | To do | `api/order_drafts.go` |
| Money is due back to a customer whose order closed before it was paid in full | Message | The bell | Phone notification | WhatsApp, Telegram or Slack | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` `push:orders` |
| A customer is asked to rate a delivery or an order | Message | No | In the Taskiem app, for those who ordered there | To the customer: SMS with a link | `orders/what-customers-are-told.md` | To do | `engine/lang/messages/en.json` `web:pages/OrderCard#RateSheet` |

## Ordering from a business you are linked with

Buying from a supplier on Taskiem in your chat with them. Its page is the one about orders to a supplier on Taskiem.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Order from a linked business in the chat: search, choose sizes, say how many | Screen | The chat with the business, "Order" | The chat with the business, "Order" | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/ChatBuyer#OrderSheet` `phone:chat/order_sheet#OrderSheet` `phone:chat/order_sheet#SizesSheet` |
| Order the same as last time | Action | The order form, "Same as last time" | The order form, "Same as last time" | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/ChatBuyer#OrderSheet` `phone:chat/order_sheet#OrderSheet` |
| Make an offer on the price, or ask for a quote | Action | The order form, "Make an offer" or "Ask for a quote" | The order form, "Make an offer" or "Ask for a quote" | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/ChatBuyer#OrderSheet` `phone:chat/order_sheet#OrderSheet` |
| Say where the order goes: the delivery area and address, and keep it as your delivery address | Action | The order form, the address, "Save as our delivery address" | The order form, the address, "Save as our delivery address" | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/ChatBuyer#OrderSheet` `phone:chat/order_sheet#DeliverToSheet` `phone:chat/checkout_look#AddressSheet` `phone:chat/checkout_look#CheckoutAreaField` |
| An offer lapses in 48 hours | Limit | The order form | The order form | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/ChatBuyer#OrderSheet` `phone:chat/order_sheet#OrderSheet` |
| A bill from a linked business, in the chat: pay it, question it, or say you paid outside Taskiem | Screen | The chat with the business, the bill | The chat with the business, the bill | No | `paying/supplier-bills.md` | To do | `web:pages/ChatBuyer#BillView` |

## Parts of other pages found among orders

Rows whose home is another list, kept here so that nothing is lost.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Pay for your Taskiem plan, or an unpaid bill for it | Action | Settings, Billing | No | No | `settings/billing.md` | To do | `api:POST /v1/billing/checkout` |
| Put the photos on your business's profile in order | Action | Settings, your business's profile, the photos | Settings, your business's profile, the photos | No | `settings/business-profile.md` | To do | `api:PUT /v1/business-profile/gallery/order` |
| Show just one order form on your own website | Action | Storefront, "On your website", "One order form" | No | No | `shop/your-page-on-your-website.md` | To do | `web:pages/StorefrontEmbedSites#OneOrderForm` |
| How customers get their order, on your order form | Setting | Storefront, Forms, Orders, "How customers get their order" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` |
| Booking hours for each day | Setting | Bookings, "Booking hours" | Bookings, "Booking hours" | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#AvailabilityEditor` |
| Bookings a day, to move or cancel, from the chat menu | Screen | Bookings | Chat menu, "Move a booking" or "Cancel a booking" | Type `bookings` | `shop/bookings.md` | To do | `phone:chat/order_pickers#BookingsPickPage` |
| Cancel a booking and say why: we are closed, the stylist is away, they asked, or your own words | Action | No (it cancels without a reason) | Chat menu, "Cancel a booking" | No (it cancels without a reason) | `shop/bookings.md` | To do | `phone:chat/order_pickers#CancelBookingSheet` |
| Record a sale by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `sold 3 bags of rice 45,000 cash` | `shop/selling-at-the-counter.md` | To do | `chat:sales.sell` |
| Today's sales by typing | Screen | In the chat with Taskiem | In the chat with Taskiem | Type `how did we do today` | `shop/selling-at-the-counter.md` | To do | `chat:sales.today` |
| How the week went, by typing | Screen | In the chat with Taskiem | In the chat with Taskiem | Type `how did we do this week` | `shop/selling-at-the-counter.md` | To do | `chat:sales.week` |
| Hand over a shift by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `/handover` | `shop/selling-at-the-counter.md` | To do | `chat:sales.handover` |
| The page that says "Please try again later" when Taskiem cannot show a public page | Screen | Your shop's page | No | No | `shop/what-customers-see.md` | To do | `public:unavailable` |
