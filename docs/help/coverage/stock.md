# Stock: everything in it

What a business sells and uses, counted: sales, goods in, counts of the shelf, sizes and colours, suppliers and the orders sent to them, price lists for linked businesses, and food made each day.

## The Stock page

Turning stock on, what the Stock page shows, and seeing what is low.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The Stock page: today's sales, what is low, and everything you count | Screen | Storefront, "Stock" at the top, for an owner or admin; anyone else from Chat with Taskiem, the Stock tool, "Open stock" | Orders tab, +, "Stock in"; also in search and the chat's tools | Type `stock` to see what is low | `stock/stock-page.md` | Written | `route:/storefront/stock` `web:pages/StorefrontStock#StorefrontStock` `phone:chat/stock_page#StockPage` `phone:chat/stock_page#_StockPageOpen` `chat:stock.low` |
| Turn stock on ("Keep my stock") | Action | Stock, "Keep my stock" | Stock, "Keep my stock" | The first `add 50 cartons of Indomie at 8,500` starts it | `stock/stock-page.md` | Written | `api:POST /v1/stock/setup` |
| Turn the Stock part of Taskiem on or off for the business | Setting | Settings, "What your business uses" | No | No | `stock/stock-page.md` | Written | `area:stock` |
| Today's sales: the total and how each was paid, and what still waits for its money | Screen | Stock, top of the page | Stock, top of the page, with bars for each hour | Type `how did we do today` | `stock/stock-page.md` | Written | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| What is low, and how many to order | Screen | Stock, "Low on stock" | Stock, "Needs a look", "Running low" | Type `stock`, `low stock` or `what is low` | `stock/stock-page.md` | Written | `api/whatsapp_stock.go` `web/src/pages/StorefrontStock.tsx` |
| What you count: every item, how many are left and what it is worth at cost | Screen | Stock, "What you count" | Stock, "What you count" | Type a category's name, such as `soft drinks`, or `show me sneakers` | `stock/stock-page.md` | Written | `mobile/lib/chat/stock_page.dart` `api/whatsapp_stock.go` |
| Show all items, only what you sell, or only what you do not sell | Action | Stock, "Show": All, Sold, Not sold | Stock, chips: All, Sold, Not sold | No | `stock/stock-page.md` | Written | `web/src/lib/stock.ts` |
| One item: how many are left, its cost, its price and what to order | Screen | Stock, the item's row | Stock, tap an item | Type `stock rice` or `how many rice` | `stock/stock-page.md` | Written | `phone:chat/stock_page#_ItemSheet` `chat:stock.one` |
| An item's history: the latest 50 changes to its number, when and why (not who) | Screen | Stock, an item, "History" | Stock, an item, "History" | No: `stock rice` says only the last change | `stock/stock-page.md` | Written | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| See the latest 50 changes to all items, by reason or by item | Action | Stock, "Every change", "Every reason", "Every item" | Stock, "Every change", "Every reason" | No | `stock/stock-page.md` | Written | `engine/stock/stock.go` |
| Things you keep but do not count, from Stock | Screen | Stock, "See Things we have" | Stock, "Kept, not counted" | No | `money/things-we-have.md` | Written | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| Say who a thing you have was bought from ("From whom") | Action | Things we have, adding a thing, "From whom"; or the thing, Change the details | Things we have, adding a thing, "From whom"; or the thing, "From" | No | `money/things-we-have.md` | Written | `web:pages/Things#SupplierSelect` |
| A business counts at most 5,000 items, and sells at most 500, each size and colour as one | Limit | Stock, adding an item | Stock, adding an item | Yes, the same | `stock/stock-page.md` | Written | `engine/stock/items.go` `engine/storefront/store.go` |
| Search your stock, and show only the low ones or one category | Action | Chat with Taskiem, the Stock tool, "Search stock" | Chat with Taskiem, the Stock tool | Type the item's or category's name | `stock/stock-page.md` | Written | `web/src/lib/tools.ts` `mobile/lib/chat/tools.dart` |
| There is one count for the whole business, not one for each place | Limit | Stock | Stock | The same | `stock/stock-page.md` | Written | `engine/stock/stock.go` |

## Adding and changing an item

Putting something new on the list of what you count, and changing what is kept about it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add something to count | Action | Stock, "Add something to count"; or the Stock tool in the chat with Taskiem | Stock, + at the top | Type `add 20 yards of ankara fabric` | `stock/items.md` | Written | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` `api:POST /v1/stock/items` `chat:stock.new` |
| Change an item | Action | Stock, an item, "Change" | Stock, an item, "Change" | Only the price (`price jollof rice 3600`) and the cost (`add 10 cartons of milo at 9,000`) | `stock/items.md` | Written | `web:pages/StorefrontStock#ChangeModal` `phone:chat/stock_page#_ItemForm` `api:PATCH /v1/stock/items/{id}` |
| Item: its name | Setting | "What is it" when adding, "Name" when changing | "Name" | Said when adding it | `stock/items.md` | Written | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` |
| Item: Do you sell it? (Yes, I sell it / No, I don't), chosen once and not changed later | Setting | Adding an item, "Do you sell it?" | Adding an item, "Do you sell it?" | Asked after `add 20 yards of ankara fabric` | `stock/items.md` | Written | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` `chat:stock.new` |
| Item: How many you have, when it is added | Setting | Adding an item, "How many you have" | Adding an item, "How many you have" | The number typed | `stock/items.md` | Written | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` |
| Item: Unit (pieces, cartons, bags, yards) | Setting | "Unit" | "Unit" | The unit typed | `stock/items.md` | Written | `web:pages/StorefrontStock#AddModal` `phone:chat/stock_items#AddToCountSheet` |
| Item: what one costs you | Setting | "Cost price (₦)" | "Cost of one" when adding, "Cost price" when changing | `at 8,500` when adding stock | `stock/items.md` | Written | `web:pages/StorefrontStock#ChangeModal` `phone:chat/stock_page#_ItemForm` |
| Item: Selling price | Setting | "Selling price (₦)" | "Selling price" | Type `price jollof rice 2500` | `stock/items.md` | Written | `web:pages/StorefrontStock#ChangeModal` `phone:chat/stock_page#_ItemForm` `chat:products.price` |
| Item: the number at which it is low | Setting | "Reorder at" | "Low at" | No | `stock/items.md` | Written | `web:pages/StorefrontStock#LevelFields` `phone:chat/stock_page#_ItemForm` |
| Item: Order up to | Setting | "Order up to" | "Order up to" | No | `stock/items.md` | Written | `web:pages/StorefrontStock#LevelFields` `phone:chat/stock_page#_ItemForm` |
| Item: the supplier you buy it from | Setting | "Supplier" | "Supplier": type the name, or "Choose" for an owner or admin | No | `stock/items.md` | Written | `web:pages/StorefrontStock#LevelFields` `phone:chat/stock_items#SupplierBox` |
| An item's name is at most 120 letters, its unit 30 | Limit | The same | The same | The same | `stock/items.md` | Written | `engine/stock/stock.go` |
| Item: its barcode, set once and not changed or removed after | Setting | No | Count the shelf, "Scan to count", an unknown code, "Which item?" | No | `stock/items.md` | Written | `mobile/lib/chat/stock_page.dart` `api:PATCH /v1/stock/items/{id}` |
| Bring products in from a CSV file: names and prices, not counts | Action | Tables, Products, "Import CSV" | The Tables tool, Products, More, "Import CSV" | Send the file on WhatsApp or Telegram, then "Add to table" | `stock/items.md` | Written | `web:pages/Tables#Rows` `phone:chat/table_tool#TablePage` `api/chat_tables_files.go` |
| An item cannot be deleted from stock; a product taken off sale stays as "Not sold" | Limit | Stock | Stock | The same | `stock/items.md` | Written | `engine/stock/items.go` `web/src/pages/Storefront.tsx` |
| Clear an item's cost, low number or order up to number | Action | No: it says "Saved" but keeps the old one | Stock, an item, "Change", empty the box | No | `stock/items.md` | Written | `mobile/lib/chat/stock_page.dart` `web/src/lib/stock.ts` |
| Start selling something you only counted: a product counted by it | Action | The Products tool, "Add product", then "Counted by" | The Products tool, then "Counted by" | No | `stock/items.md` | Written | `web:pages/ChatToolForms#CountedByForm` `phone:chat/stock_items#CountedBySheet` |

## Goods in and corrections

Recording what came in, and putting a number right when things are spoilt, lost or found.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record goods that came in | Action | Stock, an item, "Record stock", "Goods came in" | Stock, an item, "Record stock", "Goods came in" | Type `add 50 cartons of Indomie at 8,500` | `stock/goods-in-and-corrections.md` | Written | `web:pages/StorefrontStock#MoveModal` `phone:chat/stock_page#_MoveForm` `api:POST /v1/stock/movements` `chat:stock.add` |
| Record stock in from the chat's form ("Record stock in") | Action | Chat with Taskiem, the stock tool | Chat with Taskiem, the stock tool | Tap "Record stock in" on the low stock card | `stock/goods-in-and-corrections.md` | Written | `web:pages/ChatToolForms#StockInForm` `phone:chat/product_form#StockInForm` |
| Record goods in for every size and colour at once | Action | Chat with Taskiem, stock in, an item with sizes | Chat with Taskiem, stock in, an item with sizes | From the stock in form | `stock/goods-in-and-corrections.md` | Written | `api:POST /v1/stock/movements/grid` `web/src/pages/SizesForms.tsx` `mobile/lib/chat/sizes_forms.dart` |
| Take off what was spoilt or lost, or add what was found, and say why | Action | Stock, an item, "Record stock", "Some were spoilt, lost or found" | Stock, an item, "Record stock", "Spoilt, lost or found" | Type `adjust rice -2 spoilt`, or `used 3 bags of flour` | `stock/goods-in-and-corrections.md` | Written | `web:pages/StorefrontStock#MoveModal` `phone:chat/stock_page#_MoveForm` `chat:stock.adjust` |
| Set an item to the number on the shelf | Action | Stock, an item, "Record stock", "I counted what is on the shelf" | Stock, an item, "Record stock", "I counted the shelf" | Type `count rice 12`; an owner or admin can also type `stock rice 12` for things they sell | `stock/goods-in-and-corrections.md` | Written | `web:pages/StorefrontStock#MoveModal` `phone:chat/stock_page#_MoveForm` |
| At most 1,000,000 of an item in one change | Limit | The same | The same | The same | `stock/goods-in-and-corrections.md` | Written | `engine/stock/stock.go` |
| A note or reason is at most 200 letters | Limit | The same | The same | The same | `stock/goods-in-and-corrections.md` | Written | `engine/stock/stock.go` |
| Say how many of your unit are in another, such as bottles in a carton, so goods can be added by the carton | Action | No | No | Type `1 carton of zobo is 24 bottles` | `stock/goods-in-and-corrections.md` | Written | `api/whatsapp_stock.go` |
| Take a stock change back: no undo, record the opposite change | Limit | Stock, an item, "Record stock" | Stock, an item, "Record stock" | `undo` is refused; what was said by voice has "Undo" in the voice list | `stock/goods-in-and-corrections.md` | Written | `web/src/pages/StorefrontStock.tsx` `api/voice_undo.go` |
| Stock cannot be moved between branches or shops | Limit | No | No | No | `stock/goods-in-and-corrections.md` | Written | `engine/stock/stock.go` |
| Taking off more than there is stops the count at 0 | Limit | The same | The same | The same | `stock/goods-in-and-corrections.md` | Written | `engine/stock/stock.go` `engine/leaks/leaks.go` |

## Recording sales

Writing down what was sold and how it was paid, so stock goes down and the day adds up.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Record a sale | Action | Stock, "Record a sale" | Orders, "+", "Record a sale"; or Stock, "Record a sale" | Type `sold 3 bags of rice 45,000 cash` | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` `api:POST /v1/stock/sales` `chat:sales.sell` |
| Put several items in one sale | Action | Record a sale, "Add another item", "Take this item off" | Record a sale, "Add another item" | Name them with commas or "and": one amount for all, or a price for every one | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sale: Price for one, when it is not the usual price | Setting | Record a sale, "Price for one" | Stock, Record a sale, "Price for one" | Type `at 3000 each` | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_KoboSheet` |
| Sale: How it was paid (Cash, Transfer or Terminal; POS in the Sell tool) | Setting | Record a sale, "How it was paid" | Record a sale, "How it was paid" | End with `cash`, `transfer` or `pos`; nothing said is cash | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sale: Amount taken, when it is not the full price | Setting | Record a sale, "Amount taken" | Stock, Record a sale, "Amount taken", "Change" | The amount typed | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sale: Note | Setting | Record a sale, "Note" | Stock, Record a sale, "Note" | No | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SaleModal` `phone:chat/stock_page#_SaleForm` |
| Sell on credit to a customer, all of it or with a part paid now | Action | No | No | Type `sold 3 bags of rice on credit to Bisi`, or add `, paid 1000 cash` | `stock/recording-sales.md` | Written | `api/whatsapp_stock.go` `engine/stock/sales.go` |
| Sold today: each sale and how it was paid | Screen | Stock, "Sold today"; "What was said" on a sale recorded by voice | Stock, "Sold today", then the sale | Type `how did we do today` (also counts orders and invoices), `what sold today` or `who sold the most today` | `stock/recording-sales.md` | Written | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` `api/chat_briefing.go` `api/chat_everyday_answers.go` |
| Say what was sold in a card payment that came with no items | Action | Stock, "Say what was sold" | Stock, "Terminal sales with no items", "Say" | Type the sale with the same amount and `pos` | `stock/recording-sales.md` | Written | `web/src/pages/StorefrontStock.tsx` `mobile/lib/chat/stock_page.dart` |
| A total of the day's sales, sent at closing time (or 9pm) to those who get the daily money summary | Message | No | No | On WhatsApp, or on Telegram for a person who has not linked WhatsApp | `stock/recording-sales.md` | Written | `engine/stock/evening.go` |
| At most 50 items in one sale, and 1,000,000 of each | Limit | The same | The same | The same | `stock/recording-sales.md` | Written | `engine/stock/sales.go` |
| Undo a sale recorded by mistake: its stock comes back, its money stops counting (it cannot be changed or deleted) | Action | Stock, Sold today, "Undo"; the Sale card, See the sale, "Undo this sale" | Stock, Sold today, a sale, "Recorded by mistake? Undo this sale" | `undo` says where | `stock/recording-sales.md` | Written | `api:POST /v1/stock/sales/{id}/undo` `web:pages/StorefrontStock#SalesToday` `web/src/pages/ChatSaleCard.tsx` `mobile/lib/chat/sale_page.dart` `api/stock_undo.go` |
| See the sales of another day | Action | Stock, Sold today, "Day" | Stock, Sold today, "Another day" | No | `stock/recording-sales.md` | Written | `web:pages/StorefrontStock#SalesToday` `mobile/lib/chat/stock_page.dart` |
| Record a sale of another day | Action | No | No | Type `sold 2 jollof rice yesterday 7000 cash` | `stock/recording-sales.md` | Written | `api/whatsapp_stock.go` |
| A transfer or terminal sale waits, and is joined to money of the same amount within 12 hours | Action | Stock, Sold today, "waiting for the transfer", "money came in" | Stock, Sold today | Said in the answer | `stock/recording-sales.md` | Written | `engine/stock/sales.go` `engine/stock/mirror.go` |

## Counting the shelf

Counting what is really there, saying why it differs, and being told when too much is missing.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Count the shelf | Action | Stock, "Count the shelf" | Stock, "Count the shelf" | Type `count` (item by item, `skip`, `done`) or `count coke 40, bottled water 12` | `stock/counting-the-shelf.md` | Written | `web:pages/StockCounts#CountModal` `phone:chat/stock_page#_CountForm` `api:POST /v1/stock/counts` `chat:stock.count` |
| Say why a count differs ("Why they differ") | Action | Count the shelf, "Why they differ" | Count the shelf, "Why they differ" | After a colon: `count parfait 6: two spoilt` | `stock/counting-the-shelf.md` | Written | `web:pages/StockCounts#CountModal` `phone:chat/stock_page#_CountForm` |
| Fill a count from a file with names and numbers | Action | Count the shelf, "Or read a CSV" | No | No | `stock/counting-the-shelf.md` | Written | `web/src/pages/StockCounts.tsx` |
| Count by scanning barcodes, one scan adds one; or type the code | Action | No | Count the shelf, "Scan to count", "Type the code instead" | No | `stock/counting-the-shelf.md` | Written | `mobile/lib/chat/stock_page.dart` `mobile/lib/chat/code_scanner.dart` |
| Say which item an unknown barcode belongs to | Action | No | Count the shelf, after scanning, "Which item?" | No | `stock/counting-the-shelf.md` | Written | `mobile/lib/chat/stock_page.dart` `api:PATCH /v1/stock/items/{id}` |
| What was received, sold and lost this month, what was lost most, and the last counts | Screen | Stock, "Counts and losses" | Stock, "Counts and losses"; the last count also under "Needs a look" | No | `stock/counting-the-shelf.md` | Written | `web/src/pages/StockCounts.tsx` `mobile/lib/chat/stock_page.dart` |
| A count missing more than this is a leak (₦) (starts at ₦5,000; each item by itself) | Setting | Stock, Counts and losses, "A count missing more than this is a leak (₦)" | Stock, Counts and losses, "A leak is more than ₦5,000 missing", "Change" | No | `stock/counting-the-shelf.md` | Written | `web:pages/StockCounts#CountLimit` `phone:chat/stock_page#_KoboSheet` `api:PUT /v1/stock/settings` |
| An item missing more than your limit at a count shows as money that may be leaking | Message | Money, Leaks, and a card in the Taskiem chat | Money, Leaks, and a card in the Taskiem chat | A card in the chat with Taskiem | `stock/counting-the-shelf.md` | Written | `api/chat_leaks.go` `engine/leaks/leaks.go` `engine/stock/counts.go` |
| At most 1,000 items in one count | Limit | The same | The same | The same | `stock/counting-the-shelf.md` | Written | `engine/stock/counts.go` |
| Undo or delete a count | Action | No | No | No; only a count of one item said by voice has Undo | `stock/counting-the-shelf.md` | Written | `engine/stock/counts.go` `api/stock_counts.go` `api/voice_undo.go` |
| Stock lost, in the morning's daily money message | Message | No | No | On WhatsApp or Telegram, for those who get the daily money summary | `stock/counting-the-shelf.md` | Written | `api/stock_counts.go` `api/money_digest.go` |
| Stock received, sold and lost, in the monthly money email | Message | By email | By email | No | `stock/counting-the-shelf.md` | Written | `engine/stock/counts.go` `engine/moneydigest/moneydigest.go` |

## When stock is running out

How many days an item will last, and what Taskiem tells you before it is finished.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How long each item will last at the pace of the last 14 days (goods delivered to customers only; the E-commerce part) | Screen | Stock, "How long it lasts" | No | No | `stock/running-out.md` | Written | `web/src/pages/StockDaysLeft.tsx` `engine/riderstock/days.go` |
| Days of stock left before you are told (1 to 60, starts at 5) | Setting | Stock, How long it lasts, "Change when you are told", "Days of stock left" | No | No | `stock/running-out.md` | Written | `web:pages/StockDaysLeft#LowDays` `api:PUT /v1/stock/days-left` |
| An item is about to run out, or has run out, told once to the owners | Message | Bell | No | On WhatsApp or Telegram, for owners who have "Things to put right" on | `stock/running-out.md` | Written | `engine/dispatch/lowstock.go` |
| What a rider or agent holds is about to run out, told once to the owners | Message | Bell | No | On WhatsApp or Telegram, for owners who have "Things to put right" on | `stock/running-out.md` | Written | `engine/dispatch/lowstock.go` |
| An item has been low for a week and nothing is ordered | Message | Bell | No | No | `stock/running-out.md` | Written | `engine/stock/watch.go` |
| The low stock card: what is low (at most 5 items), with "Record stock in" and "Reorder" | Message | Chat with Taskiem | Chat with Taskiem | A card in the chat with Taskiem; "Later" hides it for 4 hours, for that person | `stock/running-out.md` | Written | `web/src/pages/ChatStockCard.tsx` `mobile/lib/chat/stock_card.dart` `api/chat_alerts.go` |
| What is low, in the morning summary | Message | Chat with Taskiem, the morning briefing, "Low stock" | Chat with Taskiem, the morning briefing | In the daily money message on WhatsApp or Telegram, up to 5 items | `stock/running-out.md` | Written | `api/chat_briefing.go` `api/stock_sales.go` |
| Taskiem found old stock columns in your own tables that it no longer reads | Message | Bell | No | On WhatsApp or Telegram, for owners who have "Things to put right" on | `stock/running-out.md` | Written | `engine/stock/oldcolumns.go` |

## Sizes and colours

One product in many sizes and colours, each counted by itself.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Give a product sizes and colours, and say how many of each | Action | Products tool, a product, "Sizes and colours", "Set up" or "Change" | Products tool, a product, "Sizes and colours", "Set up" or "Change" | No | `stock/sizes-and-colours.md` | Written | `api:PUT /v1/stock/items/{id}/variants` `web:pages/SizesForms#SizesEditor` `phone:chat/sizes_forms#SizesEditor` |
| Put a photo on a colour, or take it off | Action | Sizes and colours, a colour's photo | Sizes and colours, a colour's photo | No | `stock/sizes-and-colours.md` | Written | `api:POST /v1/stock/items/{id}/variants/photo` `api:DELETE /v1/stock/items/{id}/variants/photo` |
| Put separate items together as sizes of one product | Action | Products in the chat's tools, choose items, "Make one product of 3" | Products in the chat's tools, choose items, make one product | No | `stock/sizes-and-colours.md` | Written | `api:POST /v1/stock/group` `web:pages/SizesForms#GroupForm` `phone:chat/sizes_forms#GroupForm` |
| Counted by: the stock item a product takes from when it is sold | Setting | Products tool, a product, "Counted by", "Change" | Products tool, a product, "Counted by", "Stock item", "Count by none" | No | `stock/sizes-and-colours.md` | Written | `web:pages/ChatToolForms#CountedByForm` `phone:chat/stock_items#CountedBySheet` `api:PUT /v1/stock/products/{id}/counted-by` `api:DELETE /v1/stock/products/{id}/counted-by` |
| One sale uses: how many of the stock item one sale takes | Setting | Counted by, "One sale uses" | Counted by, "How many one sale uses" | No | `stock/sizes-and-colours.md` | Written | `web:pages/ChatToolForms#CountedByForm` `phone:chat/stock_items#CountedBySheet` |
| At most 3 choices (such as size and colour), 20 words in each, and 100 sizes and colours for a product | Limit | The same | The same | No | `stock/sizes-and-colours.md` | Written | `engine/variants/variants.go` |
| One sale uses from 1 to 1,000,000 of a stock item | Limit | The same | The same | No | `stock/sizes-and-colours.md` | Written | `engine/stock/stock.go` |
| See, add to or sell one size by typing; Taskiem asks for a size left out | Action | No | No | Type `stock ankara sandals`, `add 3 ankara sandals 42 black`, `sold 1 ankara sandals` | `stock/sizes-and-colours.md` | Written | `api/whatsapp_sizes.go` `api/whatsapp_stock.go` |
| Stop selling a product in sizes and colours | Action | Sizes and colours, "Stop selling it in sizes and colours" | Sizes and colours, "Stop selling it in sizes and colours" | No | `stock/sizes-and-colours.md` | Written | `web/src/pages/SizesForms.tsx` `mobile/lib/chat/sizes_forms.dart` |

## Suppliers

Keeping the people you buy from: their number, what they supply, what you owe them, and what you usually buy.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Suppliers: everyone you buy from and what you owe each | Screen | Storefront (menu), "Suppliers" | Stock, "Supplies", the people button "Suppliers"; or Tools, Your orders, "Open suppliers" | Type `suppliers` (owner or admin) | `stock/suppliers.md` | Written | `route:/storefront/suppliers` `phone:chat/purchases_page#SuppliersPage` `phone:chat/purchases_page#_SuppliersPageOpen` |
| One supplier and what you can do with them | Screen | Suppliers, the supplier's row | Suppliers, tap a supplier | No | `stock/suppliers.md` | Written | `phone:chat/purchases_page#_SupplierSheet` `web/src/pages/StorefrontSuppliers.tsx` |
| Add a supplier: name, mobile number and what they supply | Action | Suppliers, "Add a supplier" | Suppliers, + ("Add a supplier") | Type `add supplier Dangote Depot 0803 123 4567` | `stock/suppliers.md` | Written | `web:pages/StorefrontSuppliers#SupplierModal` `phone:chat/purchases_page#_SupplierForm` `api:POST /v1/stock/suppliers` |
| Change a supplier's name (their number cannot be changed: retire them and add them again) | Action | Suppliers, a supplier, "Change" | Suppliers, a supplier, "Change" | No | `stock/suppliers.md` | Written | `web:pages/StorefrontSuppliers#SupplierModal` `phone:chat/purchases_page#_SupplierForm` `api:PATCH /v1/stock/suppliers/{id}` |
| Retire a supplier you no longer buy from | Action | Suppliers, a supplier, "Retire" | Suppliers, a supplier, "Retire" | No | `stock/suppliers.md` | Written | `api:POST /v1/stock/suppliers/{id}/retire` |
| Show retired suppliers | Action | Suppliers, "Show retired suppliers" | Suppliers, chips: Current, Retired | No | `stock/suppliers.md` | Written | `web/src/pages/StorefrontSuppliers.tsx` `mobile/lib/chat/purchases_page.dart` |
| Send a supplier the joining link again (only while they get orders by text message) | Action | Suppliers, a supplier, "Send the link again" | Suppliers, a supplier, "Send the link again" | No | `stock/suppliers.md` | Written | `api:POST /v1/stock/suppliers/{id}/invite` |
| Say which linked business on Taskiem a supplier is | Action | Suppliers, a supplier, "On Taskiem" | Suppliers, a supplier, "On Taskiem" | No | `stock/suppliers.md` | Written | `web:pages/StorefrontSuppliers#LinkSupplierModal` `api:PUT /v1/stock/suppliers/{id}/link` |
| What you buy from a supplier, and how each item is treated | Screen | Suppliers, a supplier, "What you buy" | Suppliers, a supplier, "What you buy from them" | No | `stock/suppliers.md` | Written | `web:pages/StorefrontSuppliers#SupplierItemsModal` `phone:chat/supplier_items#SupplierItemsPage` |
| Change how an item you buy is treated: Just record it, Add to stock or Keep track of it | Action | What you buy, "Change" | What you buy, tap an item, "Save" | No | `stock/suppliers.md` | Written | `web:pages/StorefrontSuppliers#SupplierItemsModal` `phone:chat/supplier_items#_ItemSheet` `api:PUT /v1/stock/suppliers/{id}/items` `api:PUT /v1/item-links/{link}` |
| Forget how an item you buy is treated | Action | What you buy, "Forget" | What you buy, an item, "Forget" | No | `stock/suppliers.md` | Written | `api:DELETE /v1/stock/suppliers/{id}/items` `api:DELETE /v1/item-links/{link}/{item}` |
| The supplier gets a link by SMS to get your orders in chat (not when they are on WhatsApp or Telegram with you already) | Message | No | No | An SMS to the supplier | `stock/suppliers.md` | Written | `engine/stock/purchases.go` `api:POST /v1/stock/suppliers/{id}/invite` |
| Wait 10 minutes before sending a supplier's link again | Limit | The same | The same | No | `stock/suppliers.md` | Written | `engine/stock/purchases.go` |
| A supplier's name is at most 80 letters | Limit | The same | The same | The same | `stock/suppliers.md` | Written | `engine/stock/purchases.go` |
| Suppliers and orders to them need text messages, so the pages say so where Taskiem has none | Limit | The same | The same | The same | `stock/suppliers.md` | Written | `api/stock_purchases.go` |
| Two suppliers cannot have the same name or the same mobile number | Limit | The same | The same | The same | `stock/suppliers.md` | Written | `engine/stock/purchases.go` |
| The supplier's side: the page the link opens, to get orders on WhatsApp or Telegram | Screen | The link, "Get updates on WhatsApp" or "Get updates on Telegram" | The same, in the phone's browser | Send the message that is ready; `stop` ends it | `stock/suppliers.md` | Written | `engine/publicweb/reach.go` `engine/reach/reach.go` |
| Bring back a retired supplier, or delete one | Action | No | No | No | `stock/suppliers.md` | Written | `engine/stock/purchases.go` |

## Orders to suppliers

Ordering what is low or anything else, sending it, and recording what came and what was paid.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Orders to suppliers | Screen | Stock, "Orders to suppliers" (the newest 20) | Stock, "Supplies"; or Orders tab, "Buying from suppliers" | Tools, "Your orders" | `stock/orders-to-suppliers.md` | Written | `phone:chat/purchases_page#SuppliesPage` `phone:chat/purchases_page#_SuppliesPageOpen` `web/src/pages/StockPurchases.tsx` |
| See open, received or cancelled orders | Action | No | Supplies, chips: Open, Received, Cancelled | No | `stock/orders-to-suppliers.md` | Written | `mobile/lib/chat/purchases_page.dart` |
| One order to a supplier: what you ordered, what came and what you owe | Screen | Stock, Orders to suppliers, "Open" | Supplies, tap an order | Tools, "Your orders", tap the order | `stock/orders-to-suppliers.md` | Written | `route:/purchases/:id` `web:pages/ChatBuyer#PurchaseView` `phone:chat/purchases_page#PurchasePage` `phone:chat/purchases_page#_PurchasePageOpen` `phone:chat/purchase_view#PurchaseView` |
| A linked supplier's statement | Screen | Suppliers, a supplier, "Statement" | Suppliers, a supplier, "Statement" | No | `linked/statements.md` | Written | `web/src/pages/StorefrontSuppliers.tsx` `route:/links/:id/statement` |
| Order everything that is low, one draft for each supplier | Action | Stock, "Order what is low" | Supplies, "Order" | Type `order from Dangote`, one supplier at a time | `stock/orders-to-suppliers.md` | Written | `api:POST /v1/stock/purchases/low` |
| Write an order to a supplier by hand | Action | Stock, Orders to suppliers, "New order", "Draft the order" | No | Type `order 5 bags of rice from Dangote` | `stock/orders-to-suppliers.md` | Written | `web:pages/StockPurchases#OrderByHandModal` `api:POST /v1/stock/purchases` `chat:buying.order` |
| Approve and send an order | Action | Stock, Orders to suppliers, "Approve and send" | Supplies, "Approve and send" | Type `send P-7QX4KD` | `stock/orders-to-suppliers.md` | Written | `api:POST /v1/stock/purchases/{id}/send` |
| Mark an order confirmed when the supplier told you so | Action | Stock, Orders to suppliers, "Mark confirmed" | Supplies, "Mark confirmed" | Type `confirmed P-7QX4KD` | `stock/orders-to-suppliers.md` | Written | `api:POST /v1/stock/purchases/{id}/confirm` |
| Record the goods that came in on an order | Action | Stock, Orders to suppliers, "Goods came in" | Supplies, "Goods came in" | Type `received 50 cartons of indomie from Dangote` | `stock/orders-to-suppliers.md` | Written | `web:pages/StockPurchases#ReceiveModal` `phone:chat/purchases_page#_CameSheet` `api:POST /v1/stock/purchases/{id}/receive` `chat:buying.got` |
| Record a payment to a supplier: Amount paid, and Transfer or Cash | Action | Stock, Orders to suppliers, "Record a payment" (only when goods came and are owed) | Supplies, "Record a payment" (the same) | Type `paid Dangote 425,000 transfer`, before the goods come too | `stock/orders-to-suppliers.md` | Written | `web:pages/StockPurchases#PayModal` `phone:chat/purchases_page#_PaySheet` `api:POST /v1/stock/purchases/{id}/pay` `chat:buying.pay` |
| Cancel an order, or ask a supplier on Taskiem to cancel it | Action | Stock, Orders to suppliers, "Cancel" | Supplies, "Cancel" | "Cancel" on an order just shown only stops it being sent; it stays a draft | `stock/orders-to-suppliers.md` | Written | `api:POST /v1/stock/purchases/{id}/cancel` |
| Say how each line is treated: Just record it, Add to stock or Keep track of it | Action | The order, "How each is treated" | The order, "How each is treated" | When an order is written in chat, for a line not known yet | `stock/treat-what-you-buy.md` | Written | `api:PATCH /v1/stock/purchases/{id}/lines/{position}` `mobile/lib/chat/treat_line.dart` |
| A second person sends orders above (₦) (empty: whoever drafts an order sends it) | Setting | Suppliers, Approving orders, "A second person sends orders above (₦)" | Suppliers, "Settings", the first line | No | `stock/orders-to-suppliers.md` | Written | `web:pages/StorefrontSuppliers#LimitCard` `phone:chat/purchases_page#_LimitSheet` `api:PUT /v1/stock/settings` |
| Your order, sent to the supplier with "Confirm" and "Change" buttons on WhatsApp and Telegram; an SMS has words and a link | Message | No | No | To the supplier; they can type `confirm` or `change` with what they can supply | `stock/orders-to-suppliers.md` | Written | `api/whatsapp_purchases.go` |
| A supplier confirmed your order (owners) | Message | Bell | Bell | By chat, for owners who have that on | `stock/orders-to-suppliers.md` | Written | `api/whatsapp_purchases.go` |
| A supplier asks to change your order (owners) | Message | Bell, and on the order in the list | Bell, and on the order in Supplies | By chat, for owners who have that on | `stock/orders-to-suppliers.md` | Written | `engine/stock/purchases.go` |
| An order the supplier confirmed has not come in 3 days (owners; the days cannot be changed) | Message | Bell | Bell | By chat, for owners who have that on | `stock/orders-to-suppliers.md` | Written | `engine/stock/watch.go` |
| An order has at most 50 lines and is at most ₦100,000,000 | Limit | The same | The same | The same | `stock/orders-to-suppliers.md` | Written | `engine/stock/purchases.go` |
| Goods recorded on an order cannot be undone | Limit | No | No | No | `stock/orders-to-suppliers.md` | Written | `engine/stock/purchases.go` |
| Take out a payment to a supplier recorded by mistake; the order owes it again | Action | Transactions, the payment, "Added by mistake? Take it out" | Transactions, the payment, "Added by mistake? Take it out" | No | `stock/orders-to-suppliers.md` | Written | `api/stock_undo.go` `engine/stock/undo.go` |
| Set the cost price of an item ordered with none (owner or admin; a supplier not on Taskiem) | Action | The order, "Set the price" | The order, "Set the price" | No | `stock/orders-to-suppliers.md` | Written | `api:PUT /v1/stock/purchases/{id}/lines/{position}/price` `web:pages/TradeOrders#SetPrice` `phone:chat/purchases_page#_LinePriceSheet` |
| An order or a supplier's link did not go because text messages are used up | Message | "was not told", "the link was not sent" | The same | The same | `stock/orders-to-suppliers.md` | Written | `engine/stock/purchases.go` `web/src/lib/purchases.ts` |
| Change the items, numbers or prices on an order | Action | No | No | No | `stock/orders-to-suppliers.md` | Written | `engine/stock/purchases.go` |

## Orders to a supplier on Taskiem

When your supplier is a linked business: their prices, their answer, and saying whether everything came.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A linked supplier's prices | Screen | Suppliers, a supplier, "Prices" | Suppliers, a supplier, "Prices" (opens the order sheet) | Type `prices from Dangote` | `stock/orders-to-a-linked-supplier.md` | Written | `route:/storefront/suppliers/:link/prices` `api/price_lists_chat.go` |
| Draft an order from a linked supplier's prices | Action | The supplier's prices, "Draft the order" | The order sheet | Type `order 20 bags of rice from Dangote` | `stock/orders-to-a-linked-supplier.md` | Waiting: the web page's "Draft the order" is always refused ("Idempotency-Key is 1 to 255 letters…"); the page sends people to the chat | `api:POST /v1/supplier-prices/{link}/order` `mobile/lib/chat/order_sheet.dart` |
| Accept the change a supplier made to your order | Action | The order, "Accept the change" | The order, "Accept the change" | The order's card in the chat with the supplier, "Accept the change" | `stock/orders-to-a-linked-supplier.md` | Written | `api:POST /v1/stock/purchases/{id}/accept-change` `web:pages/TradeOrders#BuyerActions` |
| Send your own price back to the supplier ("Counter") | Action | Conversation, the order's card, "Counter" | Conversation, the order's card, "Counter" | Type `counter 750k`, or `counter P-7QX4KD 750k` | `stock/orders-to-a-linked-supplier.md` | Written | `api:POST /v1/stock/purchases/{id}/counter` `web:pages/ChatDeal#DealActions` `phone:chat/deal#DealSlip` |
| Confirm an order your supplier drafted for you | Action | The order, "Confirm the order" | The order, "Confirm the order" | The order's card in the chat with the supplier, "Confirm" | `stock/orders-to-a-linked-supplier.md` | Written | `api:POST /v1/stock/purchases/{id}/confirm-proposed` |
| Say all of it came | Action | The order, "All came" | The order, "All came" | The order's card in the chat with the supplier, "All came" | `stock/orders-to-a-linked-supplier.md` | Written | `api:POST /v1/stock/purchases/{id}/all-came` |
| Say not all came, and how many of each did | Action | The order, "Not all came", "Record what came" | The order, "Not all came" | The order opened in chat | `stock/orders-to-a-linked-supplier.md` | Written | `api:POST /v1/stock/purchases/{id}/not-all-came` |
| Change where one order is delivered | Action | The order, "Delivered to", "Change" | The order, "Deliver to a saved place" | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-a-linked-supplier.md` | Written | `api:PUT /v1/stock/purchases/{id}/deliver-to` `web:pages/TradeOrders#DeliverToModal` `chat:buying.deliver` |
| Where linked suppliers deliver: Address (empty: you pick orders up) | Setting | Suppliers, "Where linked suppliers deliver", "Address" | Suppliers, "Where linked suppliers deliver", "Address" | No | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/StorefrontSuppliers#DeliverToForm` `phone:chat/purchases_page#_DeliverSheet` `api:PUT /v1/stock/deliver-to` |
| Where linked suppliers deliver: Number the rider calls at the door | Setting | Suppliers, "Where linked suppliers deliver", "Number the rider calls at the door" | Suppliers, "Where linked suppliers deliver", the number | No | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/StorefrontSuppliers#DeliverToForm` `phone:chat/purchases_page#_DeliverSheet` `api:PUT /v1/stock/deliver-to` |
| Save a delivery address as a place for next time | Action | After saving an address, "Save this place for next time?" | After saving an address, "Save this place for next time?" | No | `stock/orders-to-a-linked-supplier.md` | Written | `web/src/pages/TradeOrders.tsx` `mobile/lib/chat/purchases_page.dart` |
| Say All came or Not all came within a day of the delivery; after that the supplier's count is taken | Limit | The same | The same | The same | `stock/orders-to-a-linked-supplier.md` | Written | `web/src/pages/TradeOrders.tsx` `mobile/lib/chat/purchase_view.dart` |
| A delivery address is at most 300 letters | Limit | The same | The same | No | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/TradeOrders#DeliverToModal` |
| Order something to a saved place, with or without naming the supplier | Action | No | No | Type `deliver 10 brown rice to @warehouse` | `stock/orders-to-a-linked-supplier.md` | Written | `api/deliver_words.go` |
| Cancel an order to a linked supplier: at once before they accept or before it is paid, else you ask them | Action | The order, "Cancel the order" | The order, "Cancel the order" | The order opened from its card | `stock/orders-to-a-linked-supplier.md` | Written | `web:pages/TradeOrders#BuyerActions` `mobile/lib/chat/purchases_page.dart` |
| An accepted order that is to be paid now cancels itself if it is not paid in a day | Limit | The order | The order | The order's card | `stock/orders-to-a-linked-supplier.md` | Written | `api/link_pay_now.go` |
| Send a drafted order to a linked supplier | Action | Stock, Orders to suppliers, "Approve and send" | Supplies, "Approve and send" | Type `send P-7QX4KD` | `stock/orders-to-a-linked-supplier.md` | Written | `web/src/pages/StockPurchases.tsx` `mobile/lib/chat/purchases_page.dart` |

## Price lists for businesses that buy from you

Prices for linked businesses, lower prices for more, and offers from buyers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Price lists | Screen | Storefront, "Price lists" | The Price lists tool, "Open price lists"; or Products, the three dots, "Price lists" | Type `/prices` in the web chat with Taskiem | `stock/price-lists.md` | Written | `route:/storefront/price-lists` `phone:chat/price_lists_page#PriceListsPage` `phone:chat/price_lists_page#_PriceListsPageOpen` `chat:products.prices` |
| Make a price list | Action | Storefront, Price lists, "Make a price list" | Price lists, "New price list", "Make" | No | `stock/price-lists.md` | Written | `api:POST /v1/price-lists` |
| Rename a price list | Action | No | No | No | `stock/price-lists.md` | Written | `api:PATCH /v1/price-lists/{id}` |
| Delete a price list | Action | Price lists, a list, "Delete" | Price lists, the three dots beside a list, "Delete" | No | `stock/price-lists.md` | Written | `api:DELETE /v1/price-lists/{id}` |
| Choose the items on a price list | Action | A list, "Items" | Price lists, tap a list | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` `api:PUT /v1/price-lists/{id}/items` |
| Price list item: Price (₦) | Setting | A list, Items, "Price (₦)" | A list, Items, the price | Type `/prices`, open a list, change a price | `stock/price-lists.md` | Written | `web:pages/PriceLists#ListItemsModal` `web/src/pages/ChatToolForms.tsx` `phone:chat/price_lists_page#_ListItems` `phone:chat/service_form#PriceListForm` |
| Price list item: At least, the fewest they can order | Setting | A list, Items, "At least" | A list, Items, "At least" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Price list item: Available | Setting | A list, Items, "Available" | A list, Items, "Available" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Price list item: a lower price for more, up to 5 steps | Setting | A list, Items, "+ Lower price for more" | A list, Items, "Add a lower price for more" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Share a price list with linked businesses | Action | A list, "Share" | A list, "Share" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#ShareModal` `phone:chat/price_lists_page#_Share` `api:PUT /v1/price-lists/{id}/links` |
| Give one business its own prices ("Their prices") | Action | Price lists, a business, "Their prices" | Price lists, a business, "Their prices" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#LinkPricesModal` `phone:chat/price_lists_page#_LinkPrices` `api:PUT /v1/link-prices/{link}` |
| Largest discount staff can agree (%) (1 to 90; empty: no limit) | Setting | Price lists, Offers from buyers, "Largest discount staff can agree (%)" | Price lists, Offers from buyers, "Change" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#OffersCard` `phone:chat/price_lists_page#_Offers` `api:PUT /v1/trade-floors` |
| A price list has at most 500 items, with 5 lower prices for more on each, and a name of 80 letters | Limit | The same | The same | The same | `stock/price-lists.md` | Written | `api/price_lists.go` |
| A linked business has one price list at a time | Limit | The same | The same | The same | `stock/price-lists.md` | Written | `api:PUT /v1/price-lists/{id}/links` |
| Price list item: one size's own price | Setting | A list, Items, "some cost more or less" | A list, "Some cost more or less", "Change" | No | `stock/price-lists.md` | Written | `web:pages/PriceLists#ListItemsModal` `phone:chat/price_lists_page#_ListItems` |
| Keep an agreed price for a business for 7, 14 or 30 days | Setting | The order's card in the chat with the business, "Keep this price for them" | The same | No | `stock/price-lists.md` | Written | `web/src/pages/ChatDeal.tsx` `mobile/lib/chat/deal.dart` `api/trade_deals.go` |
| An offer staff accept below a limit waits for an owner or an admin: "Agree ₦…" | Action | Chat, Taskiem, the card, "Agree ₦…" | Chat with Taskiem, the card, "Agree ₦…" | The card | `stock/price-lists.md` | Written | `web/src/pages/ChatAlerts.tsx` `mobile/lib/chat/alerts.dart` `api/trade_deals.go` |
| A linked business you share no list with sees your shop page prices ("Storefront prices") | Limit | The same | The same | The same | `stock/price-lists.md` | Written | `engine/links/prices.go` |

## Made daily and made to order

Food and other things made each day: how many can be ordered, marking one finished, and what to make today.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How it is sold: Counted stock, Made daily, Made to order or Not limited | Setting | Products tool, a product, "How it is sold", "Open"; or Storefront, Stock, "How it is sold" | Products tool, a product, "How it is sold" | No | `stock/made-daily.md` | Written | `web:pages/MadeDaily#ItemSold` `web:pages/MadeDaily#HowSold` `api:PUT /v1/order-items/{id}/kind` `mobile/lib/chat/made_daily.dart` |
| Daily limit, for each place, 1 to 1,000,000 (empty on the web, "No limit" on the phone, to have none) | Setting | How it is sold, "Daily limit" | How it is sold, "Daily limit" | No | `stock/made-daily.md` | Written | `web:pages/MadeDaily#HowSold` `mobile/lib/chat/made_daily.dart` |
| Most a day, for something made to order, 1 to 1,000,000; one number for the business | Setting | How it is sold, "Most a day" | How it is sold, "Most a day" | No | `stock/made-daily.md` | Written | `web:pages/MadeDaily#HowSold` `mobile/lib/chat/made_daily.dart` |
| Say more were made today ("+10 made") | Action | How it is sold or To make today, "+10 made" | How it is sold or To make today, "+10 made" | No | `stock/made-daily.md` | Written | `api:POST /v1/order-items/{id}/made` |
| Put right the exact number made today ("Made today") | Action | No | How it is sold or To make today, "Made today" | No | `stock/made-daily.md` | Written | `phone:chat/made_daily#CountSheet` |
| Mark something finished for today ("We're out for today"), or back on sale | Action | How it is sold, "We're out for today", "Back on sale today" | How it is sold, "We're out for today", "Back on sale today" | No | `stock/made-daily.md` | Written | `web:pages/MadeDaily#OutDialog` `phone:chat/made_daily#ItemOutSheet` |
| Choose what happens to orders that have it: remove it from all, decline them all, or keep the orders | Action | We're out for today, the choice | We're out for today, the choice | No | `stock/made-daily.md` | Written | `web:pages/MadeDaily#OutDialog` `phone:chat/made_daily#ItemOutSheet` |
| Every order not made yet that has one item (not shown for a product with sizes or colours) | Screen | We're out for today, the orders | We're out for today, "See all" | No | `stock/made-daily.md` | Written | `phone:chat/made_daily#ItemOrdersPage` `web:pages/MadeDaily#OutDialog` |
| To make today: how many of each are ordered and still to make, for a place or all places | Screen | Orders, "To make today" (shows once something is made daily or to order) | Orders tab, "To make today" (shows once something is made daily or to order) | No | `stock/made-daily.md` | Written | `route:/orders/to-make` `web:pages/MadeDaily#ToMake` `phone:chat/made_daily#ToMakePage` |
| Money to send back for items taken off orders | Screen | Orders, "₦… to send back to … customers" | Orders tab, "₦… to send back" | No | `stock/made-daily.md` | Written | `web:pages/MadeDaily#SendBack` `phone:chat/made_daily#PartRefundsPage` `phone:chat/made_daily#_PartRefundsPageOpen` |
| Mark money sent back to a customer | Action | Money to send back, "Sent", "Yes, I sent it" | Money to send back, "Mark sent", "Yes, it's sent" | No | `stock/made-daily.md` | Written | `api:POST /v1/storefront/part-refunds/{id}/refunded` `web:pages/MadeDaily#SendBack` `phone:chat/made_daily#PartRefundsPage` |
| At most 10,000 added to what was made at a time | Limit | The same | The same | No | `stock/made-daily.md` | Written | `api:POST /v1/order-items/{id}/made` |
| A customer is told an item was taken off their order, with the new total and any money coming back | Message | No | No | No | `stock/made-daily.md` | Written | `engine/lang/messages/en.json` `engine/storefront/removed.go` |
| A customer is told money for an item was sent back | Message | No | No | No | `stock/made-daily.md` | Written | `engine/lang/messages/en.json` |

## Products by typing in chat

Adding, pricing and hiding products and services without opening the page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a product by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `add product Jollof rice 2000` | `shop/products.md` | Written | `chat:products.add` |
| Change a price by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `price jollof rice 2500` | `shop/products.md` | Written | `chat:products.price` |
| Hide a product or show it again by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `hide jollof rice` or `show jollof rice` | `shop/products.md` | Written | `chat:products.hide` |
| Add a service people can book by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `add service Haircut 30 2000` | `shop/services.md` | Written | `chat:products.service` |

## Tools your business made

Running a tool you built from the chat. It is here because it shares the word "made".

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Run one of your own tools from the chat: its form, then its answer | Screen | Chat with Taskiem, the tool | Chat with Taskiem, the tool | Type `/` and the tool's word | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `phone:chat/made_tools#_SchemaForm` |
| Fill in a tool's form from words you type, or a code you scan | Action | The tool's form, "Fill from words", "Scan" | The tool's form, "Fill from words", "Scan" | Type the word and the answer together | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#_SchemaForm` |
| A list a tool gives back | Screen | The tool's answer | The tool's answer, the full list | The rows as a message, first 10 | `chat/your-own-tools.md` | Written | `phone:chat/made_tools#MadeListPage` `web:pages/MadeToolSheet#MadeToolSheet` |
| One of your own tools and who can use it | Screen | The tool's own page | The tool's sheet | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` |
| Always ask before it runs (an owner sets it) | Setting | The tool's page, "Always ask before it runs" | The tool's sheet, "Always ask before it runs" | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` |
| Ready-made tools you can add | Screen | Templates (Build menu), Tools for the chat | Chat with Taskiem, "Add a tool", "Ready-made" | No | `building/ready-made-tools.md` | Written | `phone:chat/recipes#RecipesPage` `web/src/pages/Templates.tsx` |
| Add a ready-made tool as a draft, with the word to type and who can use it | Action | Templates, a template, Create draft | Ready-made tools, a tool, "Add it as a draft" | No | `building/ready-made-tools.md` | Written | `phone:chat/recipes#_InstallSheet` `web/src/pages/Templates.tsx` |

## Connecting a service that sends to Taskiem

The address a connected service sends to, shown once after connecting.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The address to copy into the service you connected, shown only once | Screen | Connections, after connecting, "Copy the address" | Connections, after connecting | No | `building/connections.md` | Written | `web:pages/MadeWebhooks#MadeWebhooks` `mobile/lib/chat/connect.dart` |

## Airtime, data and bills

Buying airtime, data, electricity and TV from Taskiem.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Buy airtime, data, electricity or TV for the business | Action | Pay people, Airtime, data and bills; or Wallet, Airtime and bills | Wallet, Bills | Type what you want to buy | `paying/airtime-data-electricity-tv.md` | Written | `api:POST /v1/bills/purchases` `web:pages/BillBuy#BillSheet` `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
| Buy airtime, data, electricity or TV for yourself | Action | You, Wallet, Airtime and bills | You, Wallet, Bills | Type it on your own side | `paying/airtime-data-electricity-tv.md` | Written | `api:POST /v1/me/bills/purchases` `web:pages/BillBuy#BillForm` `phone:chat/bills#BuyBillPage` |
