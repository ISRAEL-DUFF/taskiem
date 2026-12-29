# Stock: everything in it

What a business sells and uses, counted: sales, goods in, counts of the shelf, sizes and colours, suppliers and the orders sent to them, price lists for linked businesses, and food made each day.

## The Stock page

Turning stock on, what the Stock page shows, and seeing what is low.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The Stock page: today's sales, what is low, and everything you count | Screen | Stock (menu), "Stock" | Orders tab, menu, "Stock in"; also in search and the chat's tools | Type `stock` to see what is low | `stock/stock-page.md` | To do | `route:/storefront/stock` `web:pages/StorefrontStock#StorefrontStock` `phone:chat/stock_page#StockPage` `phone:chat/stock_page#_StockPageOpen` `chat:stock.low` |
| Turn stock on ("Keep my stock") | Action | Stock, "Keep my stock" | Stock, "Keep my stock" | The first `add 50 cartons of Indomie at 8,500` starts it | `stock/stock-page.md` | To do | `api:POST /v1/stock/setup` |
| Turn the Stock part of Taskiem on or off for the business | Setting | Settings, "What your business uses" | Settings, "What your business uses" | No | `stock/stock-page.md` | To do | `area:stock` |
| Today's sales: the total and how each was paid, and what still waits for its money | Screen | Stock, top of the page | Stock, top of the page, with bars for each hour | Type `how did we do today` | `stock/stock-page.md` | To do | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| What is low, and how many to order | Screen | Stock, "Low on stock" | Stock, "Needs a look", "Running low" | Type `stock`, `low stock` or `what is low` | `stock/stock-page.md` | To do | `api/whatsapp_stock.go` `web/src/pages/StorefrontStock.tsx` |
| What you count: every item, how many are left and what it is worth at cost | Screen | Stock, "What you count" | Stock, "What you count" | Type a category's name, such as `soft drinks`, or `show me sneakers` | `stock/stock-page.md` | To do | `mobile/lib/chat/stock_page.dart` `api/whatsapp_stock.go` |
| Show all items, only what you sell, or only what you do not sell | Action | Stock, "Show": All, Sold, Not sold | Stock, chips: All, Sold, Not sold | No | `stock/stock-page.md` | To do | `web/src/lib/stock.ts` |
| One item: how many are left, its cost, its price and what to order | Screen | Stock, the item's row | Stock, tap an item | Type `stock rice` or `how many rice` | `stock/stock-page.md` | To do | `phone:chat/stock_page#_ItemSheet` `chat:stock.one` |
| An item's history: every change to its number, who made it and why | Screen | Stock, an item, "History" | Stock, an item, "History" | No | `stock/stock-page.md` | To do | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| See every change to all items, by reason or by item | Action | Stock, "Every change", "Every reason", "Every item" | Stock, "Every change", "Every reason" | No | `stock/stock-page.md` | To do | `engine/stock/stock.go` |
| Things you keep but do not count, from Stock | Screen | Stock, "See Things we have" | Stock, "Kept, not counted" | No | `money/things-we-have.md` | Written | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| Say who a thing you have was bought from ("From whom") | Action | Things we have, adding a thing, "From whom"; or the thing, Change the details | Things we have, adding a thing, "From whom"; or the thing, "From" | No | `money/things-we-have.md` | Written | `web:pages/Things#SupplierSelect` |
| A business counts at most 5,000 items | Limit | Stock, adding an item | Stock, adding an item | Yes, the same | `stock/stock-page.md` | To do | `engine/stock/stock.go` |

## Adding and changing an item

Putting something new on the list of what you count, and changing what is kept about it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add something to count | Action | Stock, "Add something to count" | Stock, "Add something to count" | Type `add 20 yards of ankara fabric` | `stock/items.md` | To do | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` `api:POST /v1/stock/items` `chat:stock.new` |
| Change an item | Action | Stock, an item, "Change" | Stock, an item, "Change" | No | `stock/items.md` | To do | `web:pages/StorefrontStock#ChangeModal` `phone:chat/stock_page#_ItemForm` `api:PATCH /v1/stock/items/{id}` |
| Item: its name | Setting | "What is it" when adding, "Name" when changing | "Name" | Said when adding it | `stock/items.md` | To do | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` |
| Item: Do you sell it? (Yes, I sell it / No, I don't) | Setting | Adding an item, "Do you sell it?" | Adding an item, "Do you sell it?" | Asked after `add 20 yards of ankara fabric` | `stock/items.md` | To do | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` `chat:stock.new` |
| Item: How many you have, when it is added | Setting | Adding an item, "How many you have" | Adding an item, "How many you have" | The number typed | `stock/items.md` | To do | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` |
| Item: Unit (pieces, cartons, bags, yards) | Setting | "Unit" | "Unit" | The unit typed | `stock/items.md` | To do | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` |
| Item: what one costs you | Setting | "Cost price (₦)" | "Cost of one" | `at 8,500` when adding stock | `stock/items.md` | To do | `web:pages/StorefrontStock#ChangeModal` `phone:chat/stock_page#_ItemForm` |
| Item: Selling price | Setting | "Selling price (₦)" | "Selling price" | Type `price jollof rice 2500` | `stock/items.md` | To do | `web:pages/StorefrontStock#ChangeModal` `phone:chat/stock_page#_ItemForm` `chat:products.price` |
| Item: the number at which it is low | Setting | "Reorder at" | "Low at" | No | `stock/items.md` | To do | `web:pages/StorefrontStock#LevelFields` `phone:chat/stock_page#_ItemForm` |
| Item: Order up to | Setting | "Order up to" | "Order up to" | No | `stock/items.md` | To do | `web:pages/StorefrontStock#LevelFields` `phone:chat/stock_page#_ItemForm` |
| Item: the supplier you buy it from | Setting | "Supplier" | "Supplier", then choose one | No | `stock/items.md` | To do | `web:pages/StorefrontStock#LevelFields` `phone:chat/stock_items#SupplierBox` |
| An item's name is at most 120 letters, its unit 30 | Limit | The same | The same | The same | `stock/items.md` | To do | `engine/stock/stock.go` |

## Goods in and corrections

Recording what came in, and putting a number right when things are spoilt, lost or found.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record goods that came in | Action | Stock, an item, "Record stock", "Goods came in" | Stock, an item, "Record stock", "Goods came in" | Type `add 50 cartons of Indomie at 8,500` | `stock/goods-in-and-corrections.md` | To do | `web:pages/StorefrontStock#MoveModal` `phone:chat/stock_page#_MoveForm` `api:POST /v1/stock/movements` `chat:stock.add` |
| Record stock in from the chat's form ("Record stock in") | Action | Chat with Taskiem, the stock tool | Chat with Taskiem, the stock tool | Tap "Record stock in" on the low stock card | `stock/goods-in-and-corrections.md` | To do | `web:pages/ChatToolForms#StockInForm` `phone:chat/product_form#StockInForm` |
| Record goods in for every size and colour at once | Action | Chat with Taskiem, stock in, an item with sizes | Chat with Taskiem, stock in, an item with sizes | From the stock in form | `stock/goods-in-and-corrections.md` | To do | `api:POST /v1/stock/movements/grid` `web/src/pages/SizesForms.tsx` `mobile/lib/chat/sizes_forms.dart` |
| Take off what was spoilt or lost, or add what was found, and say why | Action | Stock, an item, "Record stock", "Some were spoilt, lost or found" | Stock, an item, "Record stock", "Spoilt, lost or found" | Type `adjust rice -2 spoilt` | `stock/goods-in-and-corrections.md` | To do | `web:pages/StorefrontStock#MoveModal` `phone:chat/stock_page#_MoveForm` `chat:stock.adjust` |
| Set an item to the number on the shelf | Action | Stock, an item, "Record stock", "I counted what is on the shelf" | Stock, an item, "Record stock", "I counted the shelf" | Type `stock rice 12` | `stock/goods-in-and-corrections.md` | To do | `web:pages/StorefrontStock#MoveModal` `phone:chat/stock_page#_MoveForm` |
| At most 1,000,000 of an item in one change | Limit | The same | The same | The same | `stock/goods-in-and-corrections.md` | To do | `engine/stock/stock.go` |
| A note or reason is at most 200 letters | Limit | The same | The same | The same | `stock/goods-in-and-corrections.md` | To do | `engine/stock/stock.go` |

## Recording sales

Writing down what was sold and how it was paid, so stock goes down and the day adds up.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record a sale | Action | Stock, "Record a sale" | Stock, "Record a sale" | Type `sold 3 bags of rice 45,000 cash` | `stock/recording-sales.md` | To do | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` `api:POST /v1/stock/sales` `chat:sales.sell` |
| Put several items in one sale | Action | Record a sale, "Add another item", "Take this item off" | Record a sale, "Add another item" | Name them with commas | `stock/recording-sales.md` | To do | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sale: Price for one, when it is not the usual price | Setting | Record a sale, the price | Record a sale, "Price for one" | The amount typed | `stock/recording-sales.md` | To do | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_KoboSheet` |
| Sale: How it was paid (Cash, Transfer or Terminal) | Setting | Record a sale, "How it was paid" | Record a sale, "How it was paid" | End with `cash`, `transfer` or `pos` | `stock/recording-sales.md` | To do | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sale: Amount taken, when it is not the full price | Setting | Record a sale, "Amount taken" | Record a sale, "Amount taken" | The amount typed | `stock/recording-sales.md` | To do | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sale: Note | Setting | Record a sale, "Note" | Record a sale, "Note" | No | `stock/recording-sales.md` | To do | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sell on credit to a customer | Action | No | No | Type `sold 3 bags of rice on credit to Bisi` | `stock/recording-sales.md` | To do | `api/whatsapp_stock.go` `engine/stock/sales.go` |
| Sold today: each sale and how it was paid | Screen | Stock, "Sold today"; "What was said" on a sale recorded by voice | Stock, "Sold today", then the sale | Type `how did we do today` | `stock/recording-sales.md` | To do | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| Say what was sold in a card payment that came with no items | Action | Stock, "Say what was sold" | Stock, "Needs a look", "Say" | No | `stock/recording-sales.md` | To do | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| A total of the day's sales, sent at closing time (or 9pm) to those who get the daily money summary | Message | No | No | On WhatsApp, or Telegram when WhatsApp cannot reach them | `stock/recording-sales.md` | To do | `engine/stock/evening.go` |
| At most 50 items in one sale | Limit | The same | The same | The same | `stock/recording-sales.md` | To do | `engine/stock/sales.go` |

## Counting the shelf

Counting what is really there, saying why it differs, and being told when too much is missing.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Count the shelf | Action | Stock, "Count the shelf" | Stock, "Count the shelf" | Type `count` (item by item, `skip`, `done`) or `count rice 12, indomie 40` | `stock/counting-the-shelf.md` | To do | `web:pages/StockCounts#CountModal` `phone:chat/stock_page#_CountForm` `api:POST /v1/stock/counts` `chat:stock.count` |
| Say why a count differs ("Why they differ") | Action | Count the shelf, "Why they differ" | Count the shelf, "Why they differ" | After a colon: `count rice 12: two spoilt` | `stock/counting-the-shelf.md` | To do | `web:pages/StockCounts#CountModal` `phone:chat/stock_page#_CountForm` |
| Fill a count from a file with names and numbers | Action | Count the shelf, "Or read a CSV" | No | No | `stock/counting-the-shelf.md` | To do | `web/src/pages/StockCounts.tsx` |
| Count by scanning barcodes, one scan adds one | Action | No | Count the shelf, "Scan to count" | No | `stock/counting-the-shelf.md` | To do | `mobile/lib/chat/stock_page.dart` |
| Say which item an unknown barcode belongs to | Action | No | Count the shelf, scanning, "Which item?" | No | `stock/counting-the-shelf.md` | To do | `mobile/lib/chat/stock_page.dart` `api:PATCH /v1/stock/items/{id}` |
| What was received, sold and lost this month, what was lost most, and the last counts | Screen | Stock, "Counts and losses" | Stock, "Counts and losses" | No | `stock/counting-the-shelf.md` | To do | `web/src/pages/StockCounts.tsx` `mobile/lib/chat/stock_page.dart` |
| A count missing more than this is a leak (₦) (starts at ₦5,000) | Setting | Stock, Counts and losses, "A count missing more than this is a leak (₦)" | Stock, Counts and losses, "When is it a leak?" | No | `stock/counting-the-shelf.md` | To do | `web:pages/StockCounts#CountLimit` `phone:chat/stock_page#_KoboSheet` `api:PUT /v1/stock/settings` |
| A count missing more than your limit shows as money that may be leaking | Message | Money leaks, and a card in chat | Money leaks, and a card in chat | A card in the chat with Taskiem | `stock/counting-the-shelf.md` | To do | `api/chat_leaks.go` `engine/stock/counts.go` |
| At most 1,000 items in one count | Limit | The same | The same | The same | `stock/counting-the-shelf.md` | To do | `engine/stock/counts.go` |

## When stock is running out

How many days an item will last, and what Taskiem tells you before it is finished.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How long each item will last at the pace of the last 14 days (online selling only) | Screen | Stock, "How long it lasts" | No | No | `stock/running-out.md` | To do | `web/src/pages/StockDaysLeft.tsx` |
| Days of stock left before you are told (1 to 60, starts at 5) | Setting | Stock, How long it lasts, "Change when you are told", "Days of stock left" | No | No | `stock/running-out.md` | To do | `web:pages/StockDaysLeft#LowDays` `api:PUT /v1/stock/days-left` |
| An item is about to run out, or has run out, told once to the owners | Message | Bell | Bell | By chat, for owners who have that on | `stock/running-out.md` | To do | `engine/dispatch/lowstock.go` |
| What a rider or agent holds is about to run out, told once to the owners | Message | Bell | Bell | By chat, for owners who have that on | `stock/running-out.md` | To do | `engine/dispatch/lowstock.go` |
| An item has been low for a week and nothing is ordered | Message | Bell | Bell | By chat, for owners who have that on | `stock/running-out.md` | To do | `engine/stock/watch.go` |
| The low stock card: what is low, with "Record stock in" and "Reorder" | Message | Chat with Taskiem | Chat with Taskiem | A card in the chat with Taskiem; "Later" puts it off | `stock/running-out.md` | To do | `web/src/pages/ChatStockCard.tsx` `api/chat_alerts.go` |
| What is low, in the morning summary | Message | Chat with Taskiem | Chat with Taskiem | In the morning summary | `stock/running-out.md` | To do | `api/chat_briefing.go` |
| Taskiem found old stock columns in your own tables that it no longer reads | Message | Bell | Bell | By chat, for owners who have that on | `stock/running-out.md` | To do | `engine/stock/oldcolumns.go` |

## Sizes and colours

One product in many sizes and colours, each counted by itself.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Give a product sizes and colours, and say how many of each | Action | Products, a product, sizes and colours | Products, a product, sizes and colours | No | `stock/sizes-and-colours.md` | To do | `api:PUT /v1/stock/items/{id}/variants` `web:pages/SizesForms#SizesEditor` `phone:chat/sizes_forms#SizesEditor` |
| Put a photo on a colour, or take it off | Action | Sizes and colours, a colour's photo | Sizes and colours, a colour's photo | No | `stock/sizes-and-colours.md` | To do | `api:POST /v1/stock/items/{id}/variants/photo` `api:DELETE /v1/stock/items/{id}/variants/photo` |
| Put separate items together as sizes of one product | Action | Products in the chat's tools, choose items, "Make one product of 3" | Products in the chat's tools, choose items, make one product | No | `stock/sizes-and-colours.md` | To do | `api:POST /v1/stock/group` `web:pages/SizesForms#GroupForm` `phone:chat/sizes_forms#GroupForm` |
| Counted by: the stock item a product takes from when it is sold | Setting | A product's form, "Counted by" | A product's form, "Counted by", "Stock item", "Count by none" | No | `stock/sizes-and-colours.md` | To do | `web:pages/ChatToolForms#CountedByForm` `phone:chat/stock_items#CountedBySheet` `api:PUT /v1/stock/products/{id}/counted-by` `api:DELETE /v1/stock/products/{id}/counted-by` |
| One sale uses: how many of the stock item one sale takes | Setting | Counted by, "One sale uses" | Counted by, "How many one sale uses" | No | `stock/sizes-and-colours.md` | To do | `web:pages/ChatToolForms#CountedByForm` `phone:chat/stock_items#CountedBySheet` |
| At most 3 choices (such as size and colour), 20 words in each, and 100 sizes and colours for a product | Limit | The same | The same | No | `stock/sizes-and-colours.md` | To do | `engine/variants/variants.go` |
| One sale uses from 1 to 1,000,000 of a stock item | Limit | The same | The same | No | `stock/sizes-and-colours.md` | To do | `engine/stock/stock.go` |

## Suppliers

Keeping the people you buy from: their number, what they supply, what you owe them, and what you usually buy.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Suppliers: everyone you buy from and what you owe each | Screen | Suppliers (menu) | Stock, "Suppliers" | No | `stock/suppliers.md` | To do | `route:/storefront/suppliers` `phone:chat/purchases_page#SuppliersPage` `phone:chat/purchases_page#_SuppliersPageOpen` |
| One supplier and what you can do with them | Screen | Suppliers, the supplier's row | Suppliers, tap a supplier | No | `stock/suppliers.md` | To do | `phone:chat/purchases_page#_SupplierSheet` `web/src/pages/StorefrontSuppliers.tsx` |
| Add a supplier: name, mobile number and what they supply | Action | Suppliers, "Add a supplier" | Suppliers, "Add a supplier" | Type `add supplier Dangote Depot 0803 123 4567 for rice` | `stock/suppliers.md` | To do | `web:pages/StorefrontSuppliers#SupplierModal` `phone:chat/purchases_page#_SupplierForm` `api:POST /v1/stock/suppliers` |
| Change a supplier's name (their number cannot be changed: retire them and add them again) | Action | Suppliers, a supplier, "Change" | Suppliers, a supplier, "Change" | No | `stock/suppliers.md` | To do | `web:pages/StorefrontSuppliers#SupplierModal` `phone:chat/purchases_page#_SupplierForm` `api:PATCH /v1/stock/suppliers/{id}` |
| Retire a supplier you no longer buy from | Action | Suppliers, a supplier, "Retire" | Suppliers, a supplier, "Retire" | No | `stock/suppliers.md` | To do | `api:POST /v1/stock/suppliers/{id}/retire` |
| Show retired suppliers | Action | Suppliers, "Show retired suppliers" | Suppliers, chips: Current, Retired | No | `stock/suppliers.md` | To do | `web/src/pages/StorefrontSuppliers.tsx` `mobile/lib/chat/purchases_page.dart` |
| Send a supplier the joining link again | Action | Suppliers, a supplier, "Send the link again" | Suppliers, a supplier, "Send the link again" | No | `stock/suppliers.md` | To do | `api:POST /v1/stock/suppliers/{id}/invite` |
| Say which linked business on Taskiem a supplier is | Action | Suppliers, a supplier, "On Taskiem" | Suppliers, a supplier, "On Taskiem" | No | `stock/suppliers.md` | To do | `web:pages/StorefrontSuppliers#LinkSupplierModal` `api:PUT /v1/stock/suppliers/{id}/link` |
| What you buy from a supplier, and how each item is treated | Screen | Suppliers, a supplier, "What you buy" | Suppliers, a supplier, "What you buy from them" | No | `stock/suppliers.md` | To do | `web:pages/StorefrontSuppliers#SupplierItemsModal` `phone:chat/supplier_items#SupplierItemsPage` |
| Change how an item you buy is treated: Just record it, Add to stock or Keep track of it | Action | What you buy, "Change" | What you buy, tap an item, "Save" | No | `stock/suppliers.md` | To do | `web:pages/StorefrontSuppliers#SupplierItemsModal` `phone:chat/supplier_items#_ItemSheet` `api:PUT /v1/stock/suppliers/{id}/items` `api:PUT /v1/item-links/{link}` |
| Forget how an item you buy is treated | Action | What you buy, "Forget" | What you buy, an item, "Forget" | No | `stock/suppliers.md` | To do | `api:DELETE /v1/stock/suppliers/{id}/items` `api:DELETE /v1/item-links/{link}/{item}` |
| The supplier gets a link by SMS to get your orders in chat | Message | No | No | An SMS to the supplier | `stock/suppliers.md` | To do | `engine/stock/purchases.go` `api:POST /v1/stock/suppliers/{id}/invite` |
| Wait 10 minutes before sending a supplier's link again | Limit | The same | The same | No | `stock/suppliers.md` | To do | `engine/stock/purchases.go` |
| A supplier's name is at most 80 letters | Limit | The same | The same | The same | `stock/suppliers.md` | To do | `engine/stock/purchases.go` |
| Suppliers and orders to them need text messages, so the pages say so where Taskiem has none | Limit | The same | The same | The same | `stock/suppliers.md` | To do | `api/stock_purchases.go` |

## Orders to suppliers

Ordering what is low or anything else, sending it, and recording what came and what was paid.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Orders to suppliers | Screen | Stock, "Orders to suppliers" (the latest 20) | Orders tab or Stock, "Supplies" | Chat with Taskiem, "Your orders" | `stock/orders-to-suppliers.md` | To do | `phone:chat/purchases_page#SuppliesPage` `phone:chat/purchases_page#_SuppliesPageOpen` `web/src/pages/StockPurchases.tsx` |
| See open, received or cancelled orders | Action | No | Supplies, chips: Open, Received, Cancelled | No | `stock/orders-to-suppliers.md` | To do | `mobile/lib/chat/purchases_page.dart` |
| One order to a supplier: what you ordered, what came and what you owe | Screen | Stock, Orders to suppliers, the order | Supplies, tap an order | Tap the order's card, or "Your orders" | `stock/orders-to-suppliers.md` | To do | `route:/purchases/:id` `web:pages/ChatBuyer#PurchaseView` `phone:chat/purchases_page#PurchasePage` `phone:chat/purchases_page#_PurchasePageOpen` `phone:chat/purchase_view#PurchaseView` |
| A linked supplier's statement | Screen | Suppliers, a supplier, "Statement" | Suppliers, a supplier, "Statement" | No | `linked/statements.md` | To do | `web/src/pages/StorefrontSuppliers.tsx` `route:/links/:id/statement` |
| Order everything that is low, one draft for each supplier | Action | Stock, "Order what is low" | Supplies, "Order" | Tap "Reorder" on the low stock card | `stock/orders-to-suppliers.md` | To do | `api:POST /v1/stock/purchases/low` |
| Write an order to a supplier by hand | Action | Stock, Orders to suppliers, "New order", "Draft the order" | No | Type `order from Dangote` | `stock/orders-to-suppliers.md` | To do | `web:pages/StockPurchases#OrderByHandModal` `api:POST /v1/stock/purchases` `chat:buying.order` |
| Approve and send an order | Action | The order, "Approve and send" | The order, "Approve and send" | Type `send P-7QX4KD` | `stock/orders-to-suppliers.md` | To do | `api:POST /v1/stock/purchases/{id}/send` |
| Mark an order confirmed when the supplier told you so | Action | The order, "Mark confirmed" | The order, "Mark confirmed" | Type `confirmed P-7QX4KD` | `stock/orders-to-suppliers.md` | To do | `api:POST /v1/stock/purchases/{id}/confirm` |
| Record the goods that came in on an order | Action | The order, "Goods came in" | The order, "Goods came in" | Type `received 50 cartons of indomie` | `stock/orders-to-suppliers.md` | To do | `web:pages/StockPurchases#ReceiveModal` `phone:chat/purchases_page#_CameSheet` `api:POST /v1/stock/purchases/{id}/receive` `chat:buying.got` |
| Record a payment to a supplier: Amount paid, and Transfer or Cash | Action | The order, "Record a payment" | The order, "Record a payment" | Type `paid Dangote 425,000 transfer` | `stock/orders-to-suppliers.md` | To do | `web:pages/StockPurchases#PayModal` `phone:chat/purchases_page#_PaySheet` `api:POST /v1/stock/purchases/{id}/pay` `chat:buying.pay` |
| Cancel an order, or ask a supplier on Taskiem to cancel it | Action | The order, "Cancel" | The order, "Cancel" | The order's card, "Cancel" | `stock/orders-to-suppliers.md` | To do | `api:POST /v1/stock/purchases/{id}/cancel` |
| Say how each line is treated: Just record it, Add to stock or Keep track of it | Action | The order, "How each is treated" | The order, "How each is treated" | The order opened in chat | `stock/orders-to-suppliers.md` | To do | `api:PATCH /v1/stock/purchases/{id}/lines/{position}` `mobile/lib/chat/treat_line.dart` |
| A second person sends orders above (₦) (empty: whoever drafts an order sends it) | Setting | Suppliers, Approving orders, "A second person sends orders above (₦)" | Suppliers, "Approving orders" | No | `stock/orders-to-suppliers.md` | To do | `web:pages/StorefrontSuppliers#LimitCard` `phone:chat/purchases_page#_LimitSheet` `api:PUT /v1/stock/settings` |
| Your order, sent to the supplier with "Confirm" and "Change" buttons | Message | No | No | To the supplier on WhatsApp, Telegram or SMS; they can type `confirm` or `change` with what they can supply | `stock/orders-to-suppliers.md` | To do | `api/whatsapp_purchases.go` |
| A supplier confirmed your order | Message | Bell | Bell | By chat, for owners who have that on | `stock/orders-to-suppliers.md` | To do | `api/whatsapp_purchases.go` |
| A supplier asks to change your order | Message | Bell | Bell | By chat, for owners who have that on | `stock/orders-to-suppliers.md` | To do | `engine/stock/purchases.go` |
| An order the supplier confirmed has not come in the days expected | Message | Bell | Bell | By chat, for owners who have that on | `stock/orders-to-suppliers.md` | To do | `engine/stock/watch.go` |
| An order has at most 50 lines and is at most ₦100,000,000 | Limit | The same | The same | The same | `stock/orders-to-suppliers.md` | To do | `engine/stock/purchases.go` |

## Orders to a supplier on Taskiem

When your supplier is a linked business: their prices, their answer, and saying whether everything came.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A linked supplier's prices | Screen | Suppliers, a supplier, "Prices" | Suppliers, a supplier, "Prices" (opens the order sheet) | Type `prices from Dangote` | `stock/orders-to-a-linked-supplier.md` | To do | `route:/storefront/suppliers/:link/prices` `api/price_lists_chat.go` |
| Draft an order from a linked supplier's prices | Action | The supplier's prices, "Draft the order" | The order sheet | Type `order 20 bags of rice from Dangote` | `stock/orders-to-a-linked-supplier.md` | To do | `api:POST /v1/supplier-prices/{link}/order` `mobile/lib/chat/order_sheet.dart` |
| Accept the change a supplier made to your order | Action | The order, "Accept the change" | The order, "Accept the change" | The order's card, "Accept the change" | `stock/orders-to-a-linked-supplier.md` | To do | `api:POST /v1/stock/purchases/{id}/accept-change` `web:pages/TradeOrders#BuyerActions` |
| Send your own price back to the supplier ("Counter") | Action | Conversation, the order's card, "Counter" | Conversation, the order's card, "Counter" | No | `stock/orders-to-a-linked-supplier.md` | To do | `api:POST /v1/stock/purchases/{id}/counter` `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` |
| Confirm an order your supplier drafted for you | Action | The order, "Confirm the order" | The order, "Confirm the order" | The order opened in chat | `stock/orders-to-a-linked-supplier.md` | To do | `api:POST /v1/stock/purchases/{id}/confirm-proposed` |
| Say all of it came | Action | The order, "All came" | The order, "All came" | The order's card, "All came" | `stock/orders-to-a-linked-supplier.md` | To do | `api:POST /v1/stock/purchases/{id}/all-came` |
| Say not all came, and how many of each did | Action | The order, "Not all came", "Record what came" | The order, "Not all came" | The order opened in chat | `stock/orders-to-a-linked-supplier.md` | To do | `api:POST /v1/stock/purchases/{id}/not-all-came` |
| Change where one order is delivered | Action | The order, "Delivered to", "Change" | The order, "Deliver to a saved place" | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-a-linked-supplier.md` | To do | `api:PUT /v1/stock/purchases/{id}/deliver-to` `web:pages/TradeOrders#DeliverToModal` `chat:buying.deliver` |
| Where linked suppliers deliver: Address (empty: you pick orders up) | Setting | Suppliers, "Where linked suppliers deliver", "Address" | Suppliers, "Where linked suppliers deliver", "Address" | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/StorefrontSuppliers#DeliverToForm` `phone:chat/purchases_page#_DeliverSheet` `api:PUT /v1/stock/deliver-to` |
| Where linked suppliers deliver: Number the rider calls at the door | Setting | Suppliers, "Where linked suppliers deliver", "Number the rider calls at the door" | Suppliers, "Where linked suppliers deliver", the number | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/StorefrontSuppliers#DeliverToForm` `phone:chat/purchases_page#_DeliverSheet` `api:PUT /v1/stock/deliver-to` |
| Save a delivery address as a place for next time | Action | After saving an address, "Save this place for next time?" | After saving an address, "Save this place for next time?" | No | `stock/orders-to-a-linked-supplier.md` | To do | `web/src/pages/TradeOrders.tsx` `mobile/lib/chat/purchases_page.dart` |
| Say All came or Not all came within a day of the delivery; after that the supplier's count is taken | Limit | The same | The same | The same | `stock/orders-to-a-linked-supplier.md` | To do | `web/src/pages/TradeOrders.tsx` `mobile/lib/chat/purchase_view.dart` |
| A delivery address is at most 300 letters | Limit | The same | The same | No | `stock/orders-to-a-linked-supplier.md` | To do | `web:pages/TradeOrders#DeliverToModal` |

## Price lists for businesses that buy from you

Prices for linked businesses, lower prices for more, and offers from buyers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Price lists | Screen | Price lists (menu) | Products, "Price lists" | Type `/prices` | `stock/price-lists.md` | To do | `route:/storefront/price-lists` `phone:chat/price_lists_page#PriceListsPage` `phone:chat/price_lists_page#_PriceListsPageOpen` `chat:products.prices` |
| Make a price list | Action | Price lists, "Make a price list" | Price lists, "Make a price list" | No | `stock/price-lists.md` | To do | `api:POST /v1/price-lists` |
| Rename a price list | Action | No | No | No | `stock/price-lists.md` | To do | `api:PATCH /v1/price-lists/{id}` |
| Delete a price list | Action | Price lists, a list, "Delete" | Price lists, a list, "Delete" | No | `stock/price-lists.md` | To do | `api:DELETE /v1/price-lists/{id}` |
| Choose the items on a price list | Action | A list, "Items" | A list, "Items" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` `api:PUT /v1/price-lists/{id}/items` |
| Price list item: Price (₦) | Setting | A list, Items, "Price (₦)" | A list, Items, the price | Type `/prices`, open a list, change a price | `stock/price-lists.md` | To do | `web:pages/PriceLists#ListItemsModal` `web/src/pages/ChatToolForms.tsx` `phone:chat/price_lists_page#_ListItems` `phone:chat/service_form#PriceListForm` |
| Price list item: At least, the fewest they can order | Setting | A list, Items, "At least" | A list, Items, "At least" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Price list item: Available | Setting | A list, Items, "Available" | A list, Items, "Available" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Price list item: Lower price for more | Setting | A list, Items, "Lower price for more" | A list, Items, "Add a lower price for more" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Share a price list with linked businesses | Action | A list, "Share" | A list, "Share" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#ShareModal` `phone:chat/price_lists_page#_Share` `api:PUT /v1/price-lists/{id}/links` |
| Give one business its own prices ("Their prices") | Action | Price lists, a business, "Their prices" | Price lists, a business, "Their prices" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#LinkPricesModal` `phone:chat/price_lists_page#_LinkPrices` `api:PUT /v1/link-prices/{link}` |
| Largest discount staff can agree (%) (1 to 90; empty: no limit) | Setting | Price lists, Offers from buyers, "Largest discount staff can agree (%)" | Price lists, Offers from buyers, "Largest discount staff can agree" | No | `stock/price-lists.md` | To do | `web:pages/PriceLists#OffersCard` `phone:chat/price_lists_page#_Offers` `api:PUT /v1/trade-floors` |
| A price list has at most 500 items, with 5 lower prices for more on each, and a name of 80 letters | Limit | The same | The same | The same | `stock/price-lists.md` | To do | `api/price_lists.go` |
| A linked business has one price list at a time | Limit | The same | The same | The same | `stock/price-lists.md` | To do | `api:PUT /v1/price-lists/{id}/links` |

## Made daily and made to order

Food and other things made each day: how many can be ordered, marking one finished, and what to make today.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How it is sold: Counted stock, Made daily, Made to order or Not limited | Setting | An item, "How it is sold" | A product's form, "How it is sold" | No | `stock/made-daily.md` | To do | `web:pages/MadeDaily#ItemSold` `web:pages/MadeDaily#HowSold` `api:PUT /v1/order-items/{id}/kind` `mobile/lib/chat/made_daily.dart` |
| Daily limit, for each place ("No limit" to have none) | Setting | How it is sold, "Daily limit" | How it is sold, "Daily limit" | No | `stock/made-daily.md` | To do | `web:pages/MadeDaily#HowSold` `mobile/lib/chat/made_daily.dart` |
| Most a day, for something made to order | Setting | How it is sold, "Most a day" | How it is sold, "Most a day" | No | `stock/made-daily.md` | To do | `web:pages/MadeDaily#HowSold` `mobile/lib/chat/made_daily.dart` |
| Say more were made today ("+10 made") | Action | How it is sold or To make today, "+10 made" | How it is sold or To make today, "+10 made" | No | `stock/made-daily.md` | To do | `api:POST /v1/order-items/{id}/made` |
| Put right the exact number made today ("Made today") | Action | No | How it is sold, "Made today" | No | `stock/made-daily.md` | To do | `phone:chat/made_daily#CountSheet` |
| Mark something finished for today ("We're out for today"), or back on sale | Action | How it is sold, "We're out for today", "Back on sale today" | How it is sold, "We're out for today", "Back on sale today" | No | `stock/made-daily.md` | To do | `web:pages/MadeDaily#OutDialog` `phone:chat/made_daily#ItemOutSheet` |
| Choose what happens to orders that have it: remove it from all, decline them all, or keep the orders | Action | We're out for today, the choice | We're out for today, the choice | No | `stock/made-daily.md` | To do | `web:pages/MadeDaily#OutDialog` `phone:chat/made_daily#ItemOutSheet` |
| Every order today that has one item | Screen | We're out for today, the orders | We're out for today, "See all" | No | `stock/made-daily.md` | To do | `phone:chat/made_daily#ItemOrdersPage` `web:pages/MadeDaily#OutDialog` |
| To make today: how many of each are ordered and still to make, for a place or all places | Screen | Orders, "To make today" | Orders tab, "To make today" | No | `stock/made-daily.md` | To do | `route:/orders/to-make` `web:pages/MadeDaily#ToMake` `phone:chat/made_daily#ToMakePage` |
| Money to send back for items taken off orders | Screen | Orders, "Money to send back" | Orders tab, "Money to send back" | No | `stock/made-daily.md` | To do | `web:pages/MadeDaily#SendBack` `phone:chat/made_daily#PartRefundsPage` `phone:chat/made_daily#_PartRefundsPageOpen` |
| Mark money sent back to a customer | Action | Money to send back, "Mark sent" | Money to send back, "Mark sent" | No | `stock/made-daily.md` | To do | `api:POST /v1/storefront/part-refunds/{id}/refunded` `web:pages/MadeDaily#SendBack` `phone:chat/made_daily#PartRefundsPage` |
| At most 10,000 added to what was made at a time | Limit | The same | The same | No | `stock/made-daily.md` | To do | `api:POST /v1/order-items/{id}/made` |

## Products by typing in chat

Adding, pricing and hiding products and services without opening the page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a product by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `add product Jollof rice 2000` | `shop/products.md` | To do | `chat:products.add` |
| Change a price by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `price jollof rice 2500` | `shop/products.md` | To do | `chat:products.price` |
| Hide a product or show it again by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `hide jollof rice` or `show jollof rice` | `shop/products.md` | To do | `chat:products.hide` |
| Add a service people can book by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `add service Haircut 30 2000` | `shop/products.md` | To do | `chat:products.service` |

## Tools your business made

Running a tool you built from the chat. It is here because it shares the word "made".

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Run one of your own tools from the chat: its form, then its answer | Screen | Chat with Taskiem, the tool | Chat with Taskiem, the tool | Type `/` and the tool's word | `chat/your-own-tools.md` | To do | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `phone:chat/made_tools#_SchemaForm` |
| Fill in a tool's form from words you type or a photo you scan | Action | The tool's form, "Fill from words", "Scan" | The tool's form, "Fill from words", "Scan" | The same form | `chat/your-own-tools.md` | To do | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#_SchemaForm` |
| A list a tool gives back | Screen | The tool's answer | The tool's answer, the full list | The answer card | `chat/your-own-tools.md` | To do | `phone:chat/made_tools#MadeListPage` `web:pages/MadeToolSheet#MadeToolSheet` |
| One of your own tools and who can use it | Screen | The tool's own page | The tool's sheet | No | `chat/your-own-tools.md` | To do | `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` |
| Always ask before it runs (the owner sets it) | Setting | The tool's page, "Always ask before it runs" | The tool's sheet, "Always ask before it runs" | No | `chat/your-own-tools.md` | To do | `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` |
| Ready-made tools you can add | Screen | Templates (Build menu) | Chat with Taskiem, "Add a tool", "Ready-made" | No | `building/ready-made-tools.md` | To do | `phone:chat/recipes#RecipesPage` `web/src/pages/Templates.tsx` |
| Add a ready-made tool as a draft, with the word to type and who can use it | Action | Templates, a template | Ready-made tools, a tool, "Add it as a draft" | No | `building/ready-made-tools.md` | To do | `phone:chat/recipes#_InstallSheet` `web/src/pages/Templates.tsx` |

## Connecting a service that sends to Taskiem

The address a connected service sends to, shown once after connecting.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The address to copy into the service you connected, shown only once | Screen | Connections, after connecting, "Copy the address" | Connections, after connecting | No | `building/connections.md` | To do | `web:pages/MadeWebhooks#MadeWebhooks` `mobile/lib/chat/connect.dart` |

## Airtime, data and bills

Buying airtime, data, electricity and TV from Taskiem.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Buy airtime, data, electricity or TV for the business | Action | Pay people, "Airtime, data and bills" | Wallet, "Airtime, data and bills" | From the chat's Pay a bill | `paying/airtime-data-electricity-tv.md` | To do | `api:POST /v1/bills/purchases` `web:pages/BillBuy#BillSheet` `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
| Buy airtime, data, electricity or TV for yourself | Action | You, Wallet, "Airtime, data and bills" | You, wallet, "Airtime, data and bills" | From the chat's Pay a bill, on your own side | `paying/airtime-data-electricity-tv.md` | To do | `api:POST /v1/me/bills/purchases` `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
