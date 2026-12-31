# Shop: everything in it

Your shop on the web and what is sold through it: the page and its look, more pages beside it, products and services, order forms, bookings, being found in Discover, ratings, selling at the counter, and the public pages customers see.

## Setting up your shop's page

Making the page customers open: its card, address and opening hours, and putting it on the web.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your shop's page, where you change it | Screen | Selling, Storefront, "Page" | In the chat with Taskiem, by typing | Type `my page` or `make my page` | `shop/set-up-your-shop.md` | Written | `route:/storefront` `web:pages/Storefront#StorefrontEditor` `chat:page.see` |
| Turn the Online shop part of Taskiem on or off for the business | Setting | Settings, "What your business uses", Online shop | No | No | `shop/set-up-your-shop.md` | Written | `area:storefront` |
| Make your page by answering questions: name, one line about you, area, hours and a logo | Action | In the chat with Taskiem | In the chat with Taskiem, by typing | Type `make my page`; `skip` passes a question | `shop/set-up-your-shop.md` | Written | `chat:page.see` `api/whatsapp_storefront.go` |
| Save your changes without showing them yet ("Save draft") | Action | Storefront, "Save draft" | No | No | `shop/set-up-your-shop.md` | Written | `api:PUT /v1/storefront` `web:pages/Storefront#StorefrontEditor` |
| Put your page on the web, or put your changes on it ("Publish", "Save and publish") | Action | Storefront, "Publish" | In the chat with Taskiem | Type `publish` | `shop/set-up-your-shop.md` | Written | `api:POST /v1/storefront/publish` `web:pages/Storefront#StorefrontEditor` |
| Where your page stands: Draft, With Taskiem for a check, Live, Closed for now or Suspended | Screen | Storefront, "Status" | In the chat with Taskiem | Type `my page` | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#StorefrontEditor` `web/src/lib/trust.ts` |
| Close your shop for now, with a message for customers | Action | Storefront, "Close for now", "Message for customers" | In the chat with Taskiem | Type `close shop`, or `close shop Back on Monday` | `shop/set-up-your-shop.md` | Written | `api:POST /v1/storefront/close` `web:pages/Storefront#CloseDialog` `chat:page.shut` |
| Open your shop again ("Reopen") | Action | Storefront, "Reopen" | In the chat with Taskiem | Type `open shop` | `shop/set-up-your-shop.md` | Written | `api:POST /v1/storefront/reopen` `chat:page.shut` |
| Page address | Setting | Storefront, Address, "Page address" | No | No | `shop/set-up-your-shop.md` | Written | `api:PUT /v1/storefront` `web:pages/Storefront#StorefrontEditor` |
| Business name on your page | Setting | Storefront, Business card, "Business name" | In the chat with Taskiem | Asked by `make my page` | `shop/set-up-your-shop.md` | Written | `api:PUT /v1/storefront` `web:pages/Storefront#StorefrontEditor` |
| Tagline | Setting | Storefront, Business card, "Tagline" | In the chat with Taskiem | Asked by `make my page` | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| About | Setting | Storefront, Business card, "About" | No | No | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Area | Setting | Storefront, Business card, "Area" | In the chat with Taskiem | Asked by `make my page` | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Address | Setting | Storefront, Business card, "Address" | No | No | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Map search | Setting | Storefront, Business card, "Map search" | No | No | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Phone, for the call button | Setting | Storefront, Business card, "Phone" | No | No | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#StorefrontEditor` `api:PUT /v1/storefront` |
| WhatsApp number, for the chat on WhatsApp button | Setting | Storefront, Business card, "WhatsApp number" | No | No | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#StorefrontEditor` `api:PUT /v1/storefront` |
| Opening hours for each day, with more than one opening in a day, and "Same as Monday" | Setting | Storefront, "Opening hours" | In the chat with Taskiem | Type `hours mon-sat 8-6` | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#HoursEditor` `chat:page.hours` `api:PUT /v1/storefront` |
| Note on the hours | Setting | Storefront, Opening hours, "Note on the hours" | No | No | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#HoursEditor` |
| See how your page will look before you publish | Screen | Storefront, the preview | No | No | `shop/set-up-your-shop.md` | Written | `web/src/pages/StorefrontPreview.tsx` |
| Your page's QR code, to download or print on a card | Action | Storefront, Share, "Download PNG", "Print card" | In the chat with Taskiem | Type `qr` | `shop/set-up-your-shop.md` | Written | `web/src/pages/Storefront.tsx` `chat:page.see` |
| Who may change the page: owners, admins, and a role of your own making that includes managing the shop | Limit | Storefront | In the chat with Taskiem | Yes, the same | `shop/set-up-your-shop.md` | Written | `api:PUT /v1/storefront` |
| A day has at most 3 openings | Limit | Storefront, "Opening hours" | No | Yes, the same | `shop/set-up-your-shop.md` | Written | `web/src/pages/Storefront.tsx` `engine/storefront/model.go` |
| A business name is at most 80 letters, a tagline 120, About 1,000, the area 80, the address 200, the map search 200 and the note on the hours 120, with no links or email addresses | Limit | Storefront, Business card | No | No | `shop/set-up-your-shop.md` | Written | `web/src/lib/storefront.ts` `engine/storefront/model.go` |
| The message for a closed shop is at most 200 letters, with no links | Limit | Storefront, "Close for now" | In the chat with Taskiem | Yes, the same | `shop/set-up-your-shop.md` | Written | `web:pages/Storefront#CloseDialog` `api:POST /v1/storefront/close` |
| A page address is 3 to 30 lower-case letters, digits and hyphens, free, and not a word or name Taskiem keeps | Limit | Storefront, "Page address" | No | No | `shop/set-up-your-shop.md` | Written | `engine/publicnames/publicnames.go` `web/src/lib/storefront.ts` |
| Close your shop until a day, and it opens by itself | Action | No (it stays closed until "Reopen") | In the chat with Taskiem | Type `close shop today` or `close shop till friday` | `shop/set-up-your-shop.md` | Written | `api/whatsapp_storefront.go` `chat:page.shut` |
| Publishing needs a verified phone | Limit | Storefront, "Publish" | In the chat with Taskiem | Yes, the same | `shop/set-up-your-shop.md` | Written | `api/moderation.go` |
| The first publish of a business that is not verified waits for Taskiem to check it | Limit | Storefront, "Status", With Taskiem for a check | In the chat with Taskiem | Type `my page` | `shop/set-up-your-shop.md` | Written | `api/moderation.go` `api/trust.go` |
| Told that the page is live, was turned down, is suspended or is back | Message | No (the status is on Storefront) | No | WhatsApp or Telegram, if linked | `shop/set-up-your-shop.md` | Written | `api/trust.go` |
| A customer opens the shop's page | Screen | The page's link, in a browser | The page's link, in a browser | No | `shop/set-up-your-shop.md` | Written | `engine/publicweb/storefront.go` |

## The look of your pages

Theme, colour, logo and cover photo for your shop, order, booking and form pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The Look page | Screen | Selling, Storefront, "Look" | No | No | `shop/look.md` | Written | `route:/storefront/look` `web:pages/Look#LookEditor` |
| Theme: Clean, Bold, Editorial, Kitchen, Fashion, Salon or Grocery | Setting | Look, "Theme" | No | No | `shop/look.md` | Written | `web:pages/Look#LookEditor` `web/src/lib/brand.ts` |
| Colour: pick one, type a colour code, or take a suggested one | Setting | Look, "Colour" | No | No | `shop/look.md` | Written | `web:pages/Look#LookEditor` |
| Logo | Setting | Look, "Logo" | No | No (the photo sent when `make my page` asks for it is not shown at the top of the page) | `shop/look.md` | Written | `web:pages/Look#ImageField` `api:POST /v1/storefront/media` |
| Cover photo | Setting | Look, "Cover photo" | No | No | `shop/look.md` | Written | `web:pages/Look#ImageField` `api:POST /v1/storefront/media` |
| Save the look | Action | Look, "Save the look" | No | No | `shop/look.md` | Written | `web:pages/Look#LookEditor` `api:PUT /v1/settings/brand` |
| See each page in your look: Storefront, Order form, Booking and Form | Screen | Look, the preview | No | No | `shop/look.md` | Written | `web/src/pages/Look.tsx` |
| A logo or cover photo is a JPEG, PNG or WebP of at most 10 MB and 25 million pixels | Limit | Look | No | No | `shop/look.md` | Written | `web:pages/Look#ImageField` `engine/media/image.go` |
| Who may change the look: owners, admins, and a role of your own making that includes managing the shop | Limit | Storefront, "Look" | No | No | `shop/look.md` | Written | `api:PUT /v1/settings/brand` `web:pages/Look#LookEditor` |

## Checks by Taskiem

Why a page waits, proving your business is real, and what to do if your page is taken down.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Trust: what your business has proved, and what waits for a check | Screen | Storefront, "Trust" | No | Type `my page` for how the page stands | `shop/checks-by-taskiem.md` | Written | `web/src/pages/StorefrontTrust.tsx` |
| Ask Taskiem to verify your business: legal name, address, CAC number and a note | Action | Storefront, Trust, "Verify your business" | No | No | `shop/checks-by-taskiem.md` | Written | `api:POST /v1/storefront/verification` `web:pages/StorefrontTrust#VerifyForm` |
| Appeal when your page is not put live, or is suspended | Action | Storefront, "Appeal", "Send appeal" | In the chat with Taskiem | Type `appeal` and what you changed | `shop/checks-by-taskiem.md` | Written | `api:POST /v1/storefront/appeal` `web:pages/StorefrontTrust#AppealForm` |
| Owners and admins are told when a check is decided, a page is suspended or back, or orders are paused | Message | No | No | To you on WhatsApp or Telegram | `shop/checks-by-taskiem.md` | Written | `web/src/pages/StorefrontTrust.tsx` |
| Orders and bookings are paused when your page has taken all your plan allows | Limit | Storefront, the notice at the top | No | No | `shop/checks-by-taskiem.md` | Written | `web/src/pages/StorefrontTrust.tsx` |
| To publish, an owner's or admin's WhatsApp or Telegram must be linked, or a field agent set the page up | Limit | Storefront, Publish; and Trust | No | Yes, the same | `shop/checks-by-taskiem.md` | Written | `web/src/pages/StorefrontTrust.tsx` |
| Taking payment when ordering needs a business verified by Taskiem, and a plan that includes it | Limit | Storefront, Forms, "Payment" | No | No | `shop/checks-by-taskiem.md` | Written | `web:pages/StorefrontForms#FormCard` |
| Legal name is at most 200 letters, the address 300, the CAC number 20, the note 500 and an appeal 1,000 | Limit | Storefront, Trust | No | No | `shop/checks-by-taskiem.md` | Written | `web:pages/StorefrontTrust#VerifyForm` `web:pages/StorefrontTrust#AppealForm` |
| Until Taskiem verifies the business, its page takes at most 50 orders and bookings a day | Limit | Storefront, Trust | No | No | `shop/checks-by-taskiem.md` | Written | `api/trust.go` |
| Words that are not allowed stop a publish, and are named | Screen | Storefront, Publish | In the chat with Taskiem | Type `publish` | `shop/checks-by-taskiem.md` | Written | `api/moderation.go` |
| A plan shows up to so many products and services | Limit | Storefront, Publish | No | Yes, the same | `shop/checks-by-taskiem.md` | Written | `api/moderation.go` |

## What you sell on your page

Your products: adding them, their prices and photos, and showing or hiding them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your products | Screen | Storefront, "Catalogue"; or the chat's tools, "Products" | Today, "Products", "Your products"; or the chat's tools, "Products" | Type `/products` | `shop/products.md` | Written | `phone:chat/products_page#ProductsPage` `phone:chat/products_page#_ProductsPageOpen` `web:pages/Storefront#CatalogueCopy` |
| Start your list of products ("Make my catalogue") | Action | Storefront, Catalogue, "Make my catalogue" | Type the first `add product` in the chat with Taskiem | The first `add product` starts it | `shop/products.md` | Written | `api:POST /v1/storefront/catalogue/make` |
| Add a product: name, price, what it is sold by, photos, category and how many you have | Action | Storefront, Catalogue, "Add"; or Products, "Add product" | Products, +, "Add product" | Type `add product Jollof rice 2000`, or send a photo with those words | `shop/products.md` | Written | `web:pages/ChatToolForms#ProductAdd` `phone:chat/product_form#ProductAdd` `web:pages/Storefront#CatalogueCopy` |
| Change a product: its name, price, category and count | Action | Products, the product | Products, the product | Type `price jollof rice 2500` | `shop/products.md` | Written | `web:pages/ChatToolForms#ProductForm` `phone:chat/product_form#ProductForm` |
| Show on your storefront | Setting | The Products tool, a product, "Show on your storefront" | The product, "Show on your storefront"; or Products, "Hide or show products" | Type `hide jollof rice` or `show jollof rice` | `shop/products.md` | Written | `web:pages/ChatToolForms#ProductForm` `phone:chat/product_form#ProductForm` `phone:chat/products_page#ProductsPage` |
| Change a price, and see how it compares with now | Action | The Products tool, a product, "Price" (no comparison) | Products, "Change a price" | Type `price jollof rice 2500` | `shop/products.md` | Written | `phone:chat/products_page#PriceSheet` |
| Category, chosen from those you use or typed | Setting | The product, "Category" | The product, "Category" | No | `shop/products.md` | Written | `phone:chat/product_form#CategoryField` `web:pages/ChatToolForms#ProductForm` |
| Find a product: search, or show only hidden, low or one category | Action | The Products tool, "Search products" and the chips | Products, "Search products" and the chips | Type `/products`, then search | `shop/products.md` | Written | `phone:chat/products_page#ProductsPage` |
| Add photos of a product: take one, choose some, or paste a link | Action | The Products tool, a product, "Take a photo", "From your computer", "Paste a link"; or Storefront, Catalogue, "Add photo", "Add another photo", "Change photo" | The product, "Camera", "Gallery", "Link" | Only with a new product: send the photo with its name and price | `shop/products.md` | Written | `api:POST /v1/storefront/catalogue/rows/{row}/photo` `phone:chat/product_form#PhotoAdd` `phone:chat/product_form#ProductPhotos` |
| Make a photo the main one | Action | The Products tool, a product, "Make main"; or Storefront, Catalogue, the photo | The product, "Make main" | No | `shop/products.md` | Written | `api:PUT /v1/storefront/catalogue/rows/{row}/photo/main` `mobile/lib/chat/product_form.dart` |
| Remove a photo | Action | The Products tool, a product, "Remove"; or Storefront, Catalogue, the photo | The product, "Remove" | No | `shop/products.md` | Written | `api:DELETE /v1/storefront/catalogue/rows/{row}/photo` `mobile/lib/chat/product_form.dart` |
| Remove a product from your catalogue | Action | Storefront, Catalogue, "Remove" | No | No | `shop/products.md` | Written | `web:pages/Storefront#CatalogueCopy` |
| Correct how many you have, and say why: counted wrong, spoilt, missing or used | Action | The product, "In stock" | Products, "Correct a count" | Type `count rice 12`, or `adjust rice -2 spoilt` | `stock/goods-in-and-corrections.md` | Written | `phone:chat/products_page#CountSheet` `web:pages/ChatToolForms#ProductForm` |
| The price on a price list, who the list is shared with, and the lowest price staff may agree | Setting | The Products tool, a product, "Trade prices" (the list's name), "Shared with", "Lowest price" | The Products tool, a product, the list's name, "Shared with", "Lowest price" | No | `stock/price-lists.md` | Written | `web:pages/ChatToolForms#ProductForm` `phone:chat/product_form#ProductForm` `phone:chat/product_form#_ListPick` |
| Sizes and colours of a product: up to 3 choices, a count for each, prices that differ, a photo for each colour | Action | The product, "Sizes and colours" | The product, "Sizes and colours" | No | `stock/sizes-and-colours.md` | Written | `web:pages/SizesForms#SizesEditor` `phone:chat/sizes_forms#SizesEditor` |
| Some cost more or less than the product: a price of its own for each size and colour | Setting | Sizes and colours, "Some cost more or less than" | Sizes and colours, "Some cost more or less than" | Type `price ankara sandals 42 black 9800` | `stock/sizes-and-colours.md` | Written | `web:pages/SizesForms#SizesEditor` `phone:chat/sizes_forms#SizesEditor` |
| Make one product out of several items that differ by size or colour | Action | Products, pick them, "Make one product" | Products tool, pick them, "Make one product" | No | `stock/sizes-and-colours.md` | Written | `web:pages/SizesForms#GroupForm` `phone:chat/sizes_forms#GroupForm` |
| Use a table you already have as your catalogue ("Catalogue table") | Setting | Storefront, Catalogue, "Use a table you already have" | No | No | `shop/products.md` | Written | `web:pages/Storefront#CatalogueMapping` `api:PUT /v1/storefront` |
| Which column holds the name, price, description, category, photo, availability, stock and order of your items | Setting | Storefront, Catalogue, "Catalogue settings" | No | No | `shop/products.md` | Written | `web:pages/Storefront#CatalogueMapping` |
| Prices in the table are in Naira or Kobo; shown only when the price column was read as kobo | Setting | Storefront, Catalogue settings, "Prices in the table are in" | No | No | `shop/products.md` | Written | `web:pages/Storefront#CatalogueMapping` |
| Read your catalogue again after changing the table ("Refresh") | Action | Storefront, Catalogue, "Refresh" | No; it is done by itself, within about 15 minutes | No; it is done by itself, within about 15 minutes | `shop/products.md` | Written | `api:POST /v1/storefront/catalogue/refresh` `web:pages/Storefront#CatalogueCopy` |
| At most 500 items on a page | Limit | Storefront | The same | Yes, the same | `shop/products.md` | Written | `engine/storefront/store.go` |
| A product has at most 6 photos, each at most 10 MB | Limit | Storefront, Catalogue | The product's photos | Yes, the same | `shop/products.md` | Written | `engine/storefront/store.go` `phone:chat/product_form#PhotoAdd` |
| A product's name is at most 120 letters, its category 60 and its price ₦100,000,000 | Limit | Storefront, Catalogue | The product's form | Yes, the same | `shop/products.md` | Written | `engine/storefront/words.go` `phone:chat/product_form#ProductForm` |
| A hidden product still shows on the shop page, marked "Unavailable", and cannot be ordered | Limit | The shop page | The shop page | No | `shop/products.md` | Written | `engine/publicweb/templates/kitchen/storefront.html` |
| A customer is charged the price they saw for up to 2 hours after it changes | Limit | No | No | No | `shop/products.md` | Written | `engine/storefront/price_history.go` |
| Your plan may show fewer products and services than 500 | Limit | Storefront, "Publish" | No | Yes, the same | `shop/products.md` | Written | `api/moderation.go` |

## More pages beside your shop

A menu, hire items, tickets or one product, each on a page of its own (Fronts on the web, Other pages on the phone).

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your other pages | Screen | Storefront, "Fronts" | "Other pages", from Your page in the chat with Taskiem | Type `fronts` | `shop/more-pages.md` | Written | `route:/storefront/fronts` `phone:chat/front_items_page#FrontsPage` `phone:chat/front_items_page#_FrontsPageOpen` `chat:page.fronts` |
| One of your pages | Screen | Fronts, the page | Other pages, the page | Type `fronts` | `shop/more-pages.md` | Written | `route:/storefront/fronts/:id` `web:pages/StorefrontFronts#StorefrontFront` `phone:chat/front_items_page#FrontItemsPage` `phone:chat/front_items_page#_FrontItemsPageOpen` |
| Add a page: its name and what it is for | Action | Fronts, "Add a front" | In the chat with Taskiem, by typing | Type `add front Snacks` | `shop/more-pages.md` | Written | `api:POST /v1/storefront/fronts` `web:pages/StorefrontFronts#AddFront` |
| What a page is for: Shop, One product, Food, Hire, Spaces, Tickets, Classes, Quotes, Questions, Call-backs or Custom | Setting | Fronts, Add a front, "What is it for?" | In the chat with Taskiem, by typing | Said with it, such as `add food front Snacks` | `shop/more-pages.md` | Written | `web:pages/StorefrontFronts#AddFront` `api/chat_fronts.go` |
| Turn a page on or off | Setting | Fronts, "Turn on" or "Turn off" | In the chat with Taskiem, by typing | Type `front Snacks on` or `front Snacks off` | `shop/more-pages.md` | Written | `api:PATCH /v1/storefront/fronts/{id}` `web:pages/StorefrontFronts#StorefrontFront` |
| A page's name, the line under it and its address | Setting | Fronts, the page, "About this front" | No | No | `shop/more-pages.md` | Written | `api:PATCH /v1/storefront/fronts/{id}` `web:pages/StorefrontFronts#StorefrontFront` |
| Remove a page | Action | Fronts, the page, "Remove this front" | No | No | `shop/more-pages.md` | Written | `api:DELETE /v1/storefront/fronts/{id}` `web:pages/StorefrontFronts#StorefrontFront` |
| Add an item to a page | Action | The page, Items, "Add an item" | The page, + | Type `add dish Jollof rice 2500 to Snacks` | `shop/more-pages.md` | Written | `api:POST /v1/storefront/fronts/{id}/items` `web:pages/FrontItems#ItemSheet` `web:pages/FrontItems#FrontItems` `phone:chat/front_items_page#FrontItemPage` `phone:chat/front_items_page#_FrontItemPageOpen` |
| Change an item: name, price, description, category and photo | Action | The page, the item, "Change" | The page, the item | Type `price Puff puff 600` (the price only) | `shop/more-pages.md` | Written | `api:PATCH /v1/storefront/fronts/{id}/items/{row}` `web:pages/FrontItems#ItemSheet` `phone:chat/front_items_page#FrontItemPage` |
| Show on the page, or hide an item from customers | Setting | The page, the item, "Hide" or "Show" | The page, the item's switch; or "Show on the page" | Type `sold out Jollof rice` or `show Jollof rice` | `shop/more-pages.md` | Written | `api:PATCH /v1/storefront/fronts/{id}/items/{row}` `web:pages/FrontItems#FrontItems` `phone:chat/front_items_page#FrontItemsPage` |
| Remove an item from a page | Action | The page, the item, "Remove" | The item, "Remove this item" | No | `shop/more-pages.md` | Written | `api:DELETE /v1/storefront/fronts/{id}/items/{row}` `web:pages/FrontItems#FrontItems` `phone:chat/front_items_page#FrontItemPage` |
| Add a photo to an item, choose the main one, or remove one | Action | The page, the item, "Add photo", "Add another photo" | The item, its photos | Send a photo with `add dish Jollof rice 2500 to Snacks` as its caption (a new item only) | `shop/more-pages.md` | Written | `api:POST /v1/storefront/fronts/{id}/items/{row}/photo` `api:DELETE /v1/storefront/fronts/{id}/items/{row}/photo` `api:PUT /v1/storefront/fronts/{id}/items/{row}/photo/main` `phone:chat/product_form#PhotoAdd` |
| Notes on items: customers can add a note to each item, such as "No pepper" | Setting | The page, "Notes on items" | The page, "Notes on items" | No | `shop/more-pages.md` | Written | `web:pages/FoodHours#LineNotesCard` `phone:chat/front_items_page#FrontItemsPage` `api:PATCH /v1/storefront/fronts/{id}` |
| Notes on items on your shop’s own page | Setting | Fronts, your home page, "Notes on items" | Other pages, "Your shop’s own page", "Notes on items" | No | `shop/more-pages.md` | Written | `phone:chat/front_items_page#FrontsPage` `web:pages/FoodHours#LineNotesCard` |
| Its own hours, not the business's (a food page); orders outside them are made when it opens | Setting | The page, "Opening hours" | No | No | `shop/more-pages.md` | Written | `web:pages/FoodHours#FoodHoursCard` `api:PATCH /v1/storefront/fronts/{id}` |
| Turn on orders for a page | Action | The page, "Turn on orders" | In the chat with Taskiem, by typing | Type `turn on orders for Snacks`; also hire, bookings, tickets, enrolment, quotes, questions, call-backs and deliveries | `shop/more-pages.md` | Written | `web/src/pages/FrontItems.tsx` `api:POST /v1/storefront/actions/{kind}/setup` `api/chat_fronts.go` |
| A page's name is at most 80 letters, the line under it 120 and its address 40, with no links | Limit | The page, "About this front" | No | No | `shop/more-pages.md` | Written | `web:pages/StorefrontFronts#StorefrontFront` |
| An item's name is at most 120 letters, its description 1,000, its category 60, its price ₦100,000,000 and it has at most 5 photos | Limit | The item | The item | No | `shop/more-pages.md` | Written | `web:pages/FrontItems#ItemSheet` `phone:chat/front_items_page#FrontItemPage` |
| Make and turn on a page for one product by typing | Action | No (Fronts, "Add a front", One product) | In the chat with Taskiem, by typing | Type `sell Ear cleaner on a page 1 for 25000, 2 for 45000` | `shop/more-pages.md` | Written | `api/chat_oneproduct.go` |
| A page with orders or a workflow cannot be removed, only turned off | Limit | Fronts, the page, "Remove this front" | No | No | `shop/more-pages.md` | Written | `engine/storefront/fronts.go` |
| Who may change other pages: owners, admins, and a role of your own making that includes managing the shop | Limit | Storefront, "Fronts" | Other pages | Yes, the same | `shop/more-pages.md` | Written | `api/storefront_fronts.go` |

## Choices and extras on an item

Letting a customer pick a size, a flavour or extras, and what each adds to the price.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add choices to an item ("Add choices", such as Size or Extras) | Action | The Products tool, a product, "Choices", "Add choices" | The product, "Add choices" | No | `shop/choices-and-extras.md` | Written | `web:pages/OptionsEditor#OptionsEditor` `web:pages/OptionsEditor#F` `phone:chat/option_groups#_GroupSheet` |
| Customers choose: one of them, any number or none, or up to a number | Setting | The product, Choices, "Customers choose" | The item, Choices, "Customers choose" | No | `shop/choices-and-extras.md` | Written | `web:pages/OptionsEditor#OptionsEditor` `phone:chat/option_groups#_GroupSheet` |
| What a choice adds to the price ("Adds") | Setting | The product, Choices, "Adds" | The item, Choices, "Adds" | No | `shop/choices-and-extras.md` | Written | `web:pages/OptionsEditor#OptionsEditor` `phone:chat/option_groups#_GroupSheet` |
| Remove a choice, or a whole group of choices | Action | The product, Choices, "Remove" | The product, Choices, the x or "Remove this group" | No | `shop/choices-and-extras.md` | Written | `web:pages/OptionsEditor#OptionsEditor` `phone:chat/option_groups#_GroupSheet` |
| Pick an item's choices when you write an order for a customer | Action | The slip in the customer's chat, the buttons under the item | New order, "Add" or + beside the product | No | `orders/new-order.md` | Written | `phone:chat/option_groups#_ChoicesSheet` |
| At most 5 groups of choices on an item, 10 choices in a group, and 40 letters in a name | Limit | The item | The item | No | `shop/choices-and-extras.md` | Written | `engine/storefront/options.go` |
| A customer picks a size and extras on the product's page, and the price adds up | Action | The shop page, the product | The shop page, the product | No | `shop/choices-and-extras.md` | Written | `engine/publicweb/templates/shared/shop.html` |
| What a customer picked shows in brackets on the order | Screen | The order | The order | In the message that asks to accept it | `shop/choices-and-extras.md` | Written | `web/src/lib/orders.ts` `engine/storefront/options.go` |

## Order forms

How customers order, ask or book from your page: showing a form, payment, delivery and pickup.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your forms: Orders, Questions, Call-backs, Bookings, and Quotes, Hire, Space bookings, Tickets and Enrolment of your other pages | Screen | Storefront, "Forms"; or Fronts, the page, "Forms" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` |
| Set a form up ("Set up") | Action | Storefront, Forms, "Set up" | In the chat with Taskiem | Type `turn on orders`, or `turn on` a form `for` a page, such as `turn on quotes for Catering` | `shop/order-forms.md` | Written | `api:POST /v1/storefront/actions/{kind}/setup` `web:pages/StorefrontForms#FormCard` |
| Show this form on your page | Setting | Storefront, Forms, "Show this form on your page" | No | Type `turn on orders` (on only; it cannot be turned off in chat) | `shop/order-forms.md` | Written | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` |
| Button label | Setting | Storefront, Forms, "Button label" | No | No | `shop/order-forms.md` | Written | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` |
| Payment for an order: after you accept, when ordering, or no online payment | Setting | Storefront, Forms, Orders, "Payment" | No | No | `shop/order-forms.md` | Written | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` `web/src/lib/orders.ts` |
| Payment for a booking: when booking, after I confirm, or at the appointment | Setting | Storefront, Forms, Bookings, "Payment" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` `web/src/lib/orders.ts` |
| Which connection takes the payment: Paystack, or another service that takes bank transfers | Setting | Storefront, Forms, "Paystack" or "Payments connection" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` |
| Deposit (per cent) | Setting | Storefront, Forms, "Deposit (per cent)" | No | No | `shop/order-forms.md` | Written | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` |
| Keep the deposit when a customer cancels a paid booking | Setting | Storefront, Forms, Bookings, "Keep the deposit when a customer cancels a paid booking" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` |
| Pickup: customers can collect | Setting | Storefront, Forms, Orders, "Pickup" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#OrderOptions` |
| Delivery: you deliver to customers | Setting | Storefront, Forms, Orders, "Delivery" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#OrderOptions` |
| Where do they collect? | Setting | Storefront, Forms, Orders, "Where do they collect?" | The order's card, "Add address" | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#OrderOptions` `api:PUT /v1/storefront/actions/{kind}` |
| Delivery note | Setting | Storefront, Forms, Orders, "Delivery note" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#OrderOptions` |
| Areas you deliver to, each with its fee | Setting | Storefront, Forms, Orders, "Areas you deliver to" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#DeliveryAreas` `api:PUT /v1/storefront/actions/{kind}` |
| Customers may pay at the door: by bank transfer to an account number the rider gets, or in cash (kept only with an online payment choice) | Setting | Storefront, Forms, Orders, "Customers may pay at the door" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#OrderOptions` |
| Line above the button: a warning customers read before they order | Setting | Storefront, Forms, Orders, "Line above the button" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#OrderOptions` |
| Your own questions on a question, call-back or quote form | Setting | No | No | No | `shop/order-forms.md` | Written | `api:PUT /v1/storefront/actions/{id}/form` |
| A deposit is 1 to 100 per cent | Limit | Storefront, Forms, "Deposit (per cent)" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` |
| A button label is at most 40 letters, a delivery note 120, the pickup address 300 and the line above the button 160 | Limit | Storefront, Forms | No | No | `shop/order-forms.md` | Written | `web/src/lib/orders.ts` `web:pages/StorefrontForms#OrderOptions` |
| At most 30 delivery areas, 40 letters each, with a fee up to ₦100,000 | Limit | Storefront, Forms, "Areas you deliver to" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#DeliveryAreas` `engine/storefront/actions.go` |

## Selling one product in packages

A page or a form that sells one product: 1 for this much, 2 for that much.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add an order form that sells a product in packages | Action | Fronts, the page, "Add an order form" | No | No; type `sell Ear cleaner on a page` to make a whole page for it | `shop/selling-in-packages.md` | Written | `api:POST /v1/storefront/fronts/{id}/actions` `web:pages/SellForm#SellSheet` `api/chat_oneproduct.go` |
| The product the page or form sells | Setting | Add an order form, the product; or Add a front, One product, "The product" | No | Type `sell Ear cleaner on a page` | `shop/selling-in-packages.md` | Written | `web:pages/SellForm#SellSheet` `web:pages/OneProductFront#OneProductFields` |
| Packages: how many items, the price for all of them, and the words | Setting | Add an order form, "Packages" (with words); or Add a front, "Packages" (no words) | No | Type `sell Ear cleaner on a page 1 for 25000, 2 for 45000` | `shop/selling-in-packages.md` | Written | `web:pages/SellForm#SellSheet` `web:pages/OneProductFront#OneProductFields` |
| Change what an order form sells after it is made | Setting | No | No | No | `shop/order-forms.md` | Written | `api:PUT /v1/storefront/actions/{id}/sells` |
| Pickup, delivery, note and areas on a hire form | Setting | Storefront, Fronts, a Hire page, "Forms" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` |
| Open a form as a customer sees it ("Open the form") | Action | Storefront, Forms, "Open the form" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` |
| Set up needs somebody who may edit and publish workflows, and may wait for a second person under Approvals | Limit | Storefront, Forms, "Set up" | No | No | `shop/order-forms.md` | Written | `web:pages/StorefrontForms#FormCard` `api/storefront_orders.go` |
| What each form does when a customer sends it | Message | Orders, Bookings and Approvals | Orders, and the chat | The request to accept, or the card to mark answered or called | `shop/order-forms.md` | Written | `templates/library/storefront-order.json` `engine/lang/messages/en.json` |
| Orders on Shop and Food pages go in one order with the home page, under its form's delivery and payment | Limit | Storefront, Forms, Orders | No | No | `shop/order-forms.md` | Written | `engine/publicweb/joint.go` `engine/storefront/orders.go` |
| Mend a form whose steps were stopped with `turn off orders` in chat | Action | Workflows, Orders, Settings, "Description", then "Publish" | No | No | `shop/order-forms.md` | Written | `web/src/pages/Editor.tsx` `api/chat_office_find.go` |
| Sizes in a package: one choice for the whole package, or a choice for each item in it | Setting | Add an order form, the sizes | No | No | `shop/selling-in-packages.md` | Written | `web:pages/SellForm#SellSheet` |
| Promise line, at the top of a One product page | Setting | The page, "Promise line" | No | No | `shop/selling-in-packages.md` | Written | `web:pages/OneProductFront#OneProductSettingsCard` |
| Say how many are left, from your stock | Setting | The page, "Say how many are left" | No | No | `shop/selling-in-packages.md` | Written | `web:pages/OneProductFront#OneProductSettingsCard` |
| Feature chips: short lines with an icon | Setting | The page, "Feature chips", "Add a chip" | No | No | `shop/selling-in-packages.md` | Written | `web:pages/OneProductFront#OneProductSettingsCard` |
| At most 6 packages, 20 items in one, and 60 letters in a package's words | Limit | Packages | No | Yes, the same numbers | `shop/selling-in-packages.md` | Written | `engine/storefront/packages.go` |
| A promise line is at most 80 letters; at most 6 feature chips of 40 letters | Limit | The page | No | No | `shop/selling-in-packages.md` | Written | `engine/storefront/oneproduct.go` |
| Make a page for one product by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `sell Ear cleaner on a page 1 for 25000, 2 for 45000` | `shop/selling-in-packages.md` | Written | `api/chat_oneproduct.go` |
| What the order button says, and the line above the button | Setting | Add an order form, "Button" and "Line above the button" | No | No | `shop/selling-in-packages.md` | Written | `web:pages/SellForm#SellSheet` |
| A customer picks a package and orders it | Action | The one product page, or the form's button | The same page | "Order in a chat" | `shop/selling-in-packages.md` | Written | `engine/publicweb/oneproduct.go` |

## People who left without ordering

Reminding customers who typed their number into your order form and went away.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Left without ordering: who left, what they chose, and who came back | Screen | Storefront, Forms or Fronts, an order form, "Left without ordering"; or "See who left" on the card in the chat | The card in Today or the chat, "See who left" | No | `shop/left-without-ordering.md` | Written | `route:/storefront/left/:id` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| Follow up people who leave without ordering | Setting | Left without ordering, "Follow up people who leave without ordering" | Left without ordering, "Follow up people who leave" | Type `follow ups on` or `follow ups off`, and `for` a form's name | `shop/left-without-ordering.md` | Written | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` `api/chat_followups.go` |
| Keep people who leave without ordering: the same switch where a form's link or its code for a website is given out | Setting | Where the order form's link is given, or a form under Forms, "Sell with it": "Keep people who leave without ordering" | No | No | `shop/left-without-ordering.md` | Written | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#KeepLeavers` |
| Wait before the message: 10 minutes to 24 hours | Setting | Left without ordering, "Wait before the message" | Left without ordering, "Wait before the message" | No | `shop/left-without-ordering.md` | Written | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| Also follow up on WhatsApp from my number | Setting | Left without ordering, "Also follow up on WhatsApp from my number" | Left without ordering, "Also follow up on WhatsApp from my number" | No | `shop/left-without-ordering.md` | Written | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| Send follow-ups that were held because many people left at once ("Release follow-ups") | Action | Left without ordering, "Release follow-ups" | Left without ordering, "Release follow-ups" | No | `shop/left-without-ordering.md` | Written | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| A reminder to a customer who left, with a link to finish the order | Message | No | No | To the customer: SMS, email or WhatsApp | `shop/left-without-ordering.md` | Written | `engine/publicweb/back.go` `engine/lang/messages/en.json` |
| The page a reminder opens: "Finish my order", or "Stop these messages" | Screen | The customer's browser | The customer's browser | No | `shop/left-without-ordering.md` | Written | `public:back` |
| People who left are kept for 7 days | Limit | Left without ordering | Left without ordering | No | `shop/left-without-ordering.md` | Written | `web:pages/StorefrontLeft#StorefrontLeft` |
| At most 50 follow-ups a day for one order form and 100 for the business, besides the plan's month; one message for one order left | Limit | Left without ordering | Left without ordering | No | `shop/left-without-ordering.md` | Written | `engine/forms/followup.go` |
| What the order form says about follow-ups, under the phone and email | Screen | The customer's browser | The customer's browser | No | `shop/left-without-ordering.md` | Written | `engine/lang/messages/en.json` `public:form` |
| Alert: people left your order form today, or follow-ups are held | Message | A card in the chat with Taskiem | A card in Today and in the chat | To an owner or admin | `shop/left-without-ordering.md` | Written | `api/storefront_followups.go` |

## Bookings

Seeing who is coming, moving or cancelling, and taking a day off.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Bookings for this week or the next 30 days | Screen | Storefront, "Bookings" | Orders tab, +, "Booking"; or the chat's tools | Type `bookings`, `bookings today` or `bookings Sat` | `shop/bookings.md` | Written | `route:/storefront/bookings` `web:pages/StorefrontBookings#BookingList` `phone:chat/bookings_page#BookingsPage` `phone:chat/bookings_page#_BookingsPageOpen` `chat:bookings.today` |
| Bookings as a week, seven days beside each other, with "The week before", "This week" and "The week after"; "Week" or "List" | Screen | Storefront, "Bookings", "Week", on a wide screen | No | No | `shop/bookings.md` | Written | `web/src/pages/BookingWeek.tsx` |
| Move a booking to a new day and time | Action | Bookings, the booking, "Move" | Bookings, the booking, "Move to" a free time | Type `move TK-A1B2C3 to Sat 11:00` | `shop/bookings.md` | Written | `api:POST /v1/storefront/bookings/{reference}/move` `web:pages/StorefrontBookings#MoveDialog` `phone:chat/bookings_page#BookingSheet` `phone:chat/bookings_page#_MoveForm` `chat:bookings.move` |
| Cancel a booking; its time is freed and the customer is told | Action | Bookings, the booking, "Cancel" | Bookings, the booking, "Cancel booking" | Type `booking TK-A1B2C3 cancel` | `shop/bookings.md` | Written | `api:POST /v1/storefront/bookings/{reference}/cancel` `web:pages/StorefrontBookings#CancelDialog` `phone:chat/bookings_page#askCancelBooking` `phone:chat/bookings_page#BookingSheet` `chat:bookings.cancel` |
| Mark a customer who did not come (a no-show) | Action | Approvals, "Did they come?"; or in the chat with Taskiem | The card "Did they come?" in the chat with Taskiem, or type it there | Type `booking TK-A1B2C3 no show` | `shop/bookings.md` | Written | `api/chat_order_steps.go` `templates/library/storefront-booking.json` |
| Take a day off by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `off 25 Dec` | `shop/bookings.md` | Written | `chat:bookings.off` |
| Your booking is confirmed, declined, moved, cancelled, could not be confirmed in time, or must be paid for within a day | Message | No | No | To the customer: SMS, email or their chat | `shop/bookings.md` | Written | `engine/lang/messages/en.json` `engine/storefront/bookings.go` |
| A reminder the day before, and 2 hours before, a booking | Message | No | No | To the customer: SMS, email or their chat | `shop/bookings.md` | Written | `engine/lang/messages/en.json` `templates/library/storefront-booking.json` |
| A cancelled booking that was paid for shows "Refund due" until you refund it | Limit | All customer orders, "Refund due" | From customers, "Refund due" | Yes, the same | `shop/bookings.md` | Written | `web:pages/StorefrontBookings#CancelDialog` `phone:chat/bookings_page#askCancelBooking` |
| Accept or decline a booking (the owner, or someone the owner hands it to) | Action | Approvals, "Approve" or "Reject"; or the card in the chat with Taskiem | The card in the chat with Taskiem, "Approve" or "Decline" | The request in WhatsApp or Telegram; not by typing | `shop/bookings.md` | Written | `templates/library/storefront-booking.json` `web/src/pages/Approvals.tsx` `api/approvals.go` `mobile/lib/chat/alerts.dart` |
| The customer's full name and number: open the booking and show the details | Action | The booking, "Show customer's details" | Older orders, From customers, the booking, "Show", then "Call" (the Bookings page never shows Call or Text, its numbers are hidden) | No | `shop/bookings.md` | Written | `phone:chat/bookings_page#BookingSheet` `web/src/pages/StorefrontOrders.tsx` `mobile/lib/chat/storefront_orders_page.dart` |
| Book a time (as the customer): up to 5 services in one visit, no account needed | Action | The business's page, "Book" | The same page; or the chat with the business in the app, "Book" | No | `shop/bookings.md` | Written | `engine/publicweb/booking.go` `engine/publicweb/visit.go` `web/src/pages/PersonTools.tsx` `mobile/lib/chat/book_sheet.dart` |
| Move or cancel your booking (as the customer) | Action | The link in the message, "Move to another time" or "Cancel booking" | The same link | No | `shop/bookings.md` | Written | `engine/publicweb/changes.go` `engine/publicweb/status.go` |
| Book with a linked business in your chat with it | Action | The chat with the business, tools, "Book" | The chat with the business, tools, "Book" | No | `shop/bookings.md` | Written | `api/link_bookings.go` `web/src/pages/ChatBook.tsx` `mobile/lib/chat/book_sheet.dart` |
| To the owner: a customer moved or cancelled a booking, and each morning the day's bookings | Message | Notifications | Notifications | No | `shop/bookings.md` | Written | `engine/storefront/bookings.go` `engine/alerts/alerts.go` |
| A booking not answered in 24 hours is declined; one whose time comes unanswered ends | Limit | Bookings | Bookings | Yes, the same | `shop/bookings.md` | Written | `templates/library/storefront-booking.json` `engine/storefront/bookings.go` |

## Booking settings

What customers can book, your booking hours, days off and the rules.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Services: what customers can book, how long each takes and its price | Screen | Bookings, "Services" | Bookings, "Services" | Type `add service Haircut 30 2000` | `shop/booking-settings.md` | Written | `route:/storefront/bookings` `phone:chat/bookings_page#BookingsPage` |
| Start your list of services ("Make my services") | Action | Bookings, Services, "Make my services" | Bookings, "Services" | The first `add service` starts it | `shop/booking-settings.md` | Written | `api:POST /v1/storefront/catalogue/make` |
| Add or change a service | Action | Bookings, Services, "Add"; to change one, the Services tool in the chat with Taskiem | Bookings, Services, "Add a service", or the service | Type `add service Haircut 30 2000` to add; no typing to change | `shop/booking-settings.md` | Written | `phone:chat/service_form#ServiceForm` `web/src/pages/StorefrontBookings.tsx` |
| Remove a service | Action | Bookings, Services, "Remove" | The service, "Remove this service" | No | `shop/booking-settings.md` | Written | `phone:chat/service_form#ServiceForm` `web/src/pages/StorefrontBookings.tsx` |
| Use a table you already have for your services ("Services table") | Setting | Bookings, Services, "Use a table you already have" | No | No | `shop/booking-settings.md` | Written | `web:pages/StorefrontBookings#ServicesMapping` |
| Which column holds a service's name, duration, price, description, category, photo, availability, how many customers at once, the free minutes after it, and its order | Setting | Bookings, "Services settings" | No | No | `shop/booking-settings.md` | Written | `web:pages/StorefrontBookings#ServicesMapping` `web/src/lib/bookings.ts` |
| Same as opening hours | Setting | Bookings, Booking hours, "Same as opening hours" | Bookings, Booking hours, "Same as opening hours" | No | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#AvailabilityEditor` `phone:chat/bookings_page#BookingsPage` |
| Booking hours of your own, with more than one period in a day ("Add a period") | Setting | Bookings, "Booking hours", "Period" | Bookings, "Booking hours", "Add a period" | No | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#AvailabilityEditor` `phone:chat/bookings_page#BookingsPage` |
| Days off, and removing past ones | Setting | Bookings, "Days off", "Add day off" | Bookings, "Days off", "Add a day off" | Type `off 25 Dec` | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#AvailabilityEditor` `phone:chat/bookings_page#BookingsPage` |
| How far ahead customers may book (30 days unless you change it) | Setting | Bookings, Booking rules, "How far ahead (days)" | Bookings, "How far ahead" | No | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web/src/pages/StorefrontBookings.tsx` `phone:chat/bookings_page#BookingsPage` |
| The soonest a booking can start | Setting | Bookings, Booking rules, "How soon" | Bookings, "Soonest a booking can start" | No | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#NoticeInput` `phone:chat/bookings_page#BookingsPage` |
| How late a customer may change or cancel | Setting | Bookings, Booking rules, "Change cut-off" | Bookings, "Change or cancel" | No | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#NoticeInput` `phone:chat/bookings_page#BookingsPage` |
| Confirm bookings automatically | Setting | Bookings, Booking rules, "Confirm bookings automatically" | Bookings, "Confirm by themselves" | No | `shop/booking-settings.md` | Written | `api:PUT /v1/storefront/bookings` `web/src/pages/StorefrontBookings.tsx` `phone:chat/bookings_page#BookingsPage` |
| Customers may book at most 180 days ahead, and you can set at most 400 days off | Limit | Bookings | Bookings | No | `shop/booking-settings.md` | Written | `engine/storefront/slots.go` |
| A service takes 5 to 480 minutes, and its name is at most 120 letters | Limit | Bookings, Services | The service | Yes, the same | `shop/booking-settings.md` | Written | `phone:chat/service_form#ServiceForm` `web/src/lib/bookings.ts` |
| How many customers one service takes at the same time ("Customers at once") | Setting | Build, Tables, Services, "Customers at once", then Refresh on Bookings | Taskiem's tools, Tables, Services, "Customers at once" | No | `shop/booking-settings.md` | Written | `api/whatsapp_storefront.go` `engine/storefront/slots.go` |
| Minutes kept free after each booking ("Buffer") | Setting | Bookings, "Services settings", "Buffer column (optional)" | No | No | `shop/booking-settings.md` | Written | `web/src/lib/bookings.ts` `engine/storefront/slots.go` |
| Copy the services list to the page at once ("Refresh"); it happens by itself every 15 minutes | Action | Bookings, Services, "Refresh" | No | No | `shop/booking-settings.md` | Written | `web/src/pages/StorefrontBookings.tsx` `api/storefront.go` |
| Open booking hours at most 3 periods a day, each ending the same day | Limit | Bookings, "Booking hours" | Bookings, "Booking hours" | No | `shop/booking-settings.md` | Written | `engine/storefront/slots.go` |
| The notice before a booking and the change cut-off are at most a week each | Limit | Bookings, "Booking rules" | Bookings, "How you take bookings" | No | `shop/booking-settings.md` | Written | `engine/storefront/slots.go` `web/src/lib/bookings.ts` |

## Events, classes, hire and spaces

Selling tickets and places, and hiring things or halls out by the day or hour.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Check a ticket in at the door, once per code (an owner or an admin) | Action | In the chat with Taskiem | In the chat with Taskiem | Type `check in AK-7QX4KD-2` | `shop/events-classes-hire-and-spaces.md` | Written | `api/chat_fronts.go` `engine/storefront/tickets.go` |
| How many tickets or places are left, and how many are in | Screen | In the chat with Taskiem | In the chat with Taskiem | Type `tickets left` or `places left` | `shop/events-classes-hire-and-spaces.md` | Written | `api/chat_fronts.go` |
| Your tickets, with a code for each seat | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | Written | `engine/lang/messages/en.json` `templates/library/storefront-tickets.json` |
| A class is full, so the customer is on its waiting list | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | Written | `engine/lang/messages/en.json` `templates/library/storefront-classes.json` |
| A hire is confirmed, is due back today, came back, or came back late (the fee is always ₦0: no screen sets one) | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | Written | `engine/lang/messages/en.json` `templates/library/storefront-hire.json` |
| A space booking is confirmed, and a reminder the day before | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | Written | `engine/lang/messages/en.json` `templates/library/storefront-space.json` |
| At most 10 tickets or 5 class places in one order; a hire or space is at most 90 days and starts within 365 | Limit | The page | The page, in the browser | No | `shop/events-classes-hire-and-spaces.md` | Written | `engine/storefront/kinds/tickets.json` `engine/storefront/kinds/classes.json` `engine/storefront/answers.go` |
| A class is paid for in 2 instalments, 30 days apart; no screen changes it (the most the server takes is 4) | Limit | The page | The page, in the browser | No | `shop/events-classes-hire-and-spaces.md` | Written | `engine/storefront/answers.go` `engine/storefront/kinds/classes.json` |
| Set how many tickets, places or pieces there are, and the date and place | Setting | Tables, Events, Classes, Hire items or Spaces, "Edit"; then Storefront, Page, Catalogue, "Refresh" | The chat's tools, Tables, the table, the item | Only for a new one: type `add to events` | `shop/events-classes-hire-and-spaces.md` | Written | `web/src/pages/Tables.tsx` `mobile/lib/chat/table_tool.dart` `engine/storefront/kinds/tickets.json` |
| Accept or decline a hire or a space (the owner; 24 hours, else declined) | Action | Approvals, "Approve" or "Reject"; or the card in the chat with Taskiem | The card in the chat with Taskiem | The request in WhatsApp or Telegram; not by typing | `shop/events-classes-hire-and-spaces.md` | Written | `templates/library/storefront-hire.json` `templates/library/storefront-space.json` |
| Say that hired things are back | Action | Approvals, "Approve" or "Reject"; or the card in the chat with Taskiem | The card in the chat with Taskiem | The request in WhatsApp or Telegram; not by typing | `shop/events-classes-hire-and-spaces.md` | Written | `templates/library/storefront-hire.json` |
| Offer a place to someone on a class's waiting list | Action | Approvals, "Approve" or "Reject"; or the card in the chat with Taskiem | The card in the chat with Taskiem | The request in WhatsApp or Telegram; not by typing | `shop/events-classes-hire-and-spaces.md` | Written | `templates/library/storefront-classes.json` `engine/storefront/classes.go` |
| Cancel a hire, a space or a class place | Action | The order, "Cancel order" | The order, "Cancel order" | Type `cancel order TK-A1B2C3` | `shop/events-classes-hire-and-spaces.md` | Written | `web/src/pages/StorefrontOrders.tsx` `mobile/lib/chat/storefront_orders_page.dart` |
| Cancel a paid ticket or class place: its codes stop working, its seats are free, and its money is due back | Action | The order, "Cancel order" | The order, "Cancel order" | Type `cancel order TK-A1B2C3` or `refund TK-A1B2C3` | `shop/events-classes-hire-and-spaces.md` | Written | `web/src/pages/StorefrontOrders.tsx` `api/storefront_bookings.go` |
| Tickets and classes cannot be turned on with no way to be paid | Limit | "customers can't pay for these yet" | No | "Not turned on: customers can't pay for these yet." | `shop/events-classes-hire-and-spaces.md` | Written | `engine/storefront/matched.go` |
| A customer buys tickets, enrols, joins a waiting list, hires or books a space | Action | The business's page | The same page, in the browser | No | `shop/events-classes-hire-and-spaces.md` | Written | `engine/publicweb/hire.go` `engine/storefront/answers.go` |
| A customer moves a hire or a space (until it is answered) or cancels it (until it starts) | Action | The link in their message, "Move to other days" or "Cancel hire" | The same link | No | `shop/events-classes-hire-and-spaces.md` | Written | `engine/publicweb/changes.go` `engine/db/migrations/01533_public_change_held.sql` |
| Half is paid to confirm a hire or a space; no screen changes it | Limit | The page | The page, in the browser | No | `shop/events-classes-hire-and-spaces.md` | Written | `engine/storefront/kinds/hire.json` `engine/storefront/kinds/spaces.json` |
| You are enrolled; the next instalment is due; a place is offered; the class or event is tomorrow; what is left to pay | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | Written | `engine/lang/messages/en.json` `templates/library/storefront-classes.json` `templates/library/storefront-tickets.json` |
| A customer moved or cancelled a hire or a space | Message | Notifications | Notifications | To the business: its chat with Taskiem | `shop/events-classes-hire-and-spaces.md` | Written | `engine/storefront/bookings.go` |

## Your own web address

Showing your page on a domain you own, such as adakitchen.ng.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your own domain | Screen | Storefront, Page, "Your own domain" | No | No | `shop/your-own-web-address.md` | Written | `web:pages/StorefrontDomains#StorefrontDomains` |
| Add a domain | Action | Your own domain, "Add domain" | No | No | `shop/your-own-web-address.md` | Written | `api:POST /v1/storefront/domains` `web:pages/StorefrontDomains#StorefrontDomains` |
| The records to create where you bought the domain, with each value to copy | Screen | Your own domain, "Where did you buy" it | No | No | `shop/your-own-web-address.md` | Written | `web:pages/StorefrontDomains#DomainCard` |
| Check that the domain is ready ("Check now") | Action | Your own domain, "Check now" | No | No | `shop/your-own-web-address.md` | Written | `api:POST /v1/storefront/domains/{id}/check` `api:POST /v1/storefront/domains/{id}/verify` `web:pages/StorefrontDomains#DomainCard` |
| Make a domain your page's main address | Action | Your own domain, "Make main address" | No | No | `shop/your-own-web-address.md` | Written | `api:POST /v1/storefront/domains/{id}/primary` |
| Remove a domain | Action | Your own domain, "Remove" | No | No | `shop/your-own-web-address.md` | Written | `api:DELETE /v1/storefront/domains/{id}` |
| Your page stopped showing on your domain | Message | The bell | The bell | To the owners, on WhatsApp or Telegram, if linked | `shop/your-own-web-address.md` | Written | `engine/storefront/domains.go` `engine/alerts/owners.go` |
| At most 5 domains | Limit | Your own domain | No | No | `shop/your-own-web-address.md` | Written | `engine/storefront/domains.go` |
| What a domain may not be: a government address, only an ending, or one with the name of a bank or a big company | Limit | Your own domain, "Add domain" | No | No | `shop/your-own-web-address.md` | Written | `engine/publicnames/publicnames.go` `engine/storefront/domains.go` |
| Who may add a domain: owners, admins, and a role of your own making that includes managing the shop | Limit | Storefront | No | No | `shop/your-own-web-address.md` | Written | `api/storefront_domains.go` |

## Your page on your own website

Putting your shop, or one order form, inside a website you already have.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| On your website: the websites that may show your forms | Screen | Storefront, Page, "On your website" | No | No | `shop/your-page-on-your-website.md` | Written | `web:pages/StorefrontEmbedSites#StorefrontEmbedSites` `web:pages/StorefrontEmbedSites#SiteCard` |
| Add a website, and how you will prove it is yours | Action | On your website, "Add website" | No | No | `shop/your-page-on-your-website.md` | Written | `api:POST /v1/embed-sites` `web:pages/StorefrontEmbedSites#StorefrontEmbedSites` |
| Check that a website is yours ("Check now") | Action | On your website, "Check now" | No | No | `shop/your-page-on-your-website.md` | Written | `api:POST /v1/embed-sites/{id}/verify` `web:pages/StorefrontEmbedSites#SiteCard` |
| Your forms stopped showing on your website | Message | The bell | The bell | To the owners, on WhatsApp or Telegram, if linked | `shop/your-page-on-your-website.md` | Written | `engine/embedsites/embedsites.go` `engine/alerts/owners.go` |
| The code for one form | Screen | Storefront, "Forms", "Code for your website"; or On your website, "Which order form" | No | No | `shop/your-page-on-your-website.md` | Written | `web:pages/StorefrontForms#FormCard` `web:pages/StorefrontEmbedSites#OneOrderForm` |
| Send the code to my web designer | Action | On your website, "Send to my web designer" | No | No | `shop/your-page-on-your-website.md` | Written | `api:POST /v1/embed-sites/{id}/send-to-designer` `web:pages/StorefrontEmbedSites#SiteCard` |
| The code and how to prove the website is yours | Message | No | No | By email, to your web designer | `shop/your-page-on-your-website.md` | Written | `api:POST /v1/embed-sites/{id}/send-to-designer` |
| Remove a website | Action | On your website, "Remove" | No | No | `shop/your-page-on-your-website.md` | Written | `api:DELETE /v1/embed-sites/{id}` |
| At most 10 websites, unless your plan says otherwise | Limit | On your website | No | No | `shop/your-page-on-your-website.md` | Written | `engine/embedsites/embedsites.go` |
| The code for your whole shop page | Screen | On your website, "The code for your website" | No | No | `shop/your-page-on-your-website.md` | Written | `web:pages/StorefrontEmbedSites#SiteCard` |
| This form can't show here yet, on a website that is not proved | Screen | The website, in a browser | The website, in a browser | No | `shop/your-page-on-your-website.md` | Written | `engine/publicweb/embednotice.go` |
| A website must start with https, and may not be a government address or have the name of a bank or a big company in it | Limit | On your website, "Add website" | No | No | `shop/your-page-on-your-website.md` | Written | `engine/embedsites/embedsites.go` `engine/publicnames/publicnames.go` |

## Being found in Discover

Letting the public find your business in the Taskiem app.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your listing in Discover, and whether customers see it | Screen | Settings, "Discover" | Settings, Customers, "Discover" | No | `shop/discover.md` | Written | `route:/settings/discover` `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Found by the public in the Taskiem app | Setting | Discover, "Found by the public in the Taskiem app" | Discover, "Found by the public in the Taskiem app" | No | `shop/discover.md` | Written | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Go back to the default: on while your shop page is published or businesses can find you in Explore | Action | Discover, "Go back to the default" | Discover, "Use the default" | No | `shop/discover.md` | Written | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your category in Discover | Setting | Discover, "Category" | Discover, "Category" | No | `shop/discover.md` | Written | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Listing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your area in Discover | Setting | Discover, "Area" | Discover, "Area" | No | `shop/discover.md` | Written | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Listing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Opening hours for Discover, or your shop page's hours | Setting | Discover, "Set hours for Discover", "Use my page's hours" | Discover, "Opening hours", "Use your shop’s hours" | No | `shop/discover.md` | Written | `api:PUT /v1/settings/discover` `web/src/pages/DiscoverSettings.tsx` `phone:chat/discover_settings#DiscoverHoursSheet` |
| Your place on the map, so customers near you see you first | Setting | Discover, "Your place on the map": "Use where I am now", "Type the place", "Remove the place" | No | No | `shop/discover.md` | Written | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Place` |
| How customers see you in a search | Screen | Discover, "How customers see you" | Discover, "Your listing" | No | `shop/discover.md` | Written | `web/src/pages/DiscoverSettings.tsx` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your listing is hidden, because of reports, a decision by Taskiem or a suspended page | Screen | Discover, the notice | Discover, the notice | No | `shop/discover.md` | Written | `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your place is kept to about 100 metres | Limit | Discover, "Your place on the map" | No | No | `shop/discover.md` | Written | `web:pages/DiscoverSettings#Place` |
| An area is at most 80 letters | Limit | Discover, "Area" | Discover, "Area" | No | `shop/discover.md` | Written | `web:pages/DiscoverSettings#Listing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| A notice that your shop is in Discover, once, when you are listed without choosing it; and notices when Taskiem takes the listing out or puts it back | Message | No | No | To the owners: a notification, WhatsApp or Telegram | `shop/discover.md` | Written | `engine/discover/sweep.go` `api/discover.go` `api/trust.go` |
| What the listing could still add: a category, an area, a photo or hours | Screen | Discover, the notice | Discover, the notice | No | `shop/discover.md` | Written | `engine/discover/discover.go` |
| The listing has no Chat button, because orders are off or you are not taking chats | Screen | Discover, the notice | Discover, "Shows without Chat" | No | `shop/discover.md` | Written | `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| At most four openings a day in Discover's hours | Limit | Discover, "Set hours for Discover" | Discover, "Opening hours" | No | `shop/discover.md` | Written | `engine/discover/discover.go` |

## Ratings

What people who ordered or booked thought of you, and what to do about a bad one.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your ratings: stars and words from people who bought (the newest 100) | Screen | No | Settings, Customers, "Ratings" | No | `shop/ratings.md` | Written | `phone:chat/ratings_page#RatingsPage` |
| Report a rating that breaks the rules, and say why | Action | No | Ratings, "Report" | No | `shop/ratings.md` | Written | `api:POST /v1/ratings/{id}/report` `phone:chat/ratings_page#RatingsPage` |
| Rate an order or a booking: stars, and words if you like (as the customer; a booking only on the phone) | Action | On your own side, the chat with the business, "Rate your order" | The chat with the business, "Rate your order", or the card's stars | No | `shop/ratings.md` | Written | `phone:chat/rating#RateSheet` `web:pages/OrderCard#RateSheet` |
| You cannot change or hide a rating, only report it; a reported one is hidden until Taskiem looks at it | Limit | No | Ratings | No | `shop/ratings.md` | Written | `phone:chat/ratings_page#RatingsPage` |
| Words with a rating are at most 500 letters | Limit | Rate your order | Rate your order | No | `shop/ratings.md` | Written | `phone:chat/rating#RateSheet` `web:pages/OrderCard#RateSheet` |
| Change a rating, for 30 days (as the customer) | Action | No | The card "You rated it", "Change" | No | `shop/ratings.md` | Written | `mobile/lib/chat/rating.dart` `api/ratings.go` |
| Your average shows to others from 3 ratings; an item's page shows its 5 newest with words | Limit | No | Discover, in the app | No | `shop/ratings.md` | Written | `engine/discover/ratings.go` `mobile/lib/chat/market.dart` |
| "How was your order?" or "How was your booking?", once, a day after | Message | A card in the customer's chat | A card in the customer's chat | No | `shop/ratings.md` | Written | `api/ratings.go` |
| Taskiem kept, or removed, a rating you reported | Message | Notifications | Notifications | To the business: its chat with Taskiem | `shop/ratings.md` | Written | `api/ratings.go` |

## Selling at the counter

Recording what you sell face to face, and handing the till to the next person.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Sell: pick the items and how many | Screen | The chat's tools, "Sell" | Orders tab, +, "Record a sale"; or the chat's tools, "Sell" | Type `sold 3 bags of rice 45,000 cash` | `shop/selling-at-the-counter.md` | Written | `web:pages/ChatStaff#SellSheet` `phone:chat/sell_sheet#SellSheet` `phone:chat/sell_sheet#_SellSheetOpen` `phone:chat/sell_sheet#_SizeSheet` |
| How was it paid: cash, transfer or POS | Action | Sell, "How was it paid?" | Sell, "How was it paid?" | Said with the sale | `shop/selling-at-the-counter.md` | Written | `web:pages/ChatStaff#SellSheet` `phone:chat/sell_sheet#_PaidSheet` |
| A sale you made: its items, total and how it was paid | Screen | The sale's card in the chat, "See the sale" | The sale's card in the chat; or Stock, today's sales | No | `shop/selling-at-the-counter.md` | Written | `web:pages/ChatSaleCard#SaleSheet` `phone:chat/sale_page#SalePage` `phone:chat/sale_page#_SalePageOpen` |
| Send the customer a receipt | Action | The sale's card in the chat, "Send receipt" | The sale's card in the chat, "Send receipt" | No | `shop/selling-at-the-counter.md` | Written | `web/src/pages/ChatSaleCard.tsx` `mobile/lib/chat/sale_card.dart` |
| Delete the recording of a sale you said by voice; the words stay | Action | No | The sale, "Delete the recording" | No | `shop/selling-at-the-counter.md` | Written | `phone:chat/sale_page#SalePage` |
| Hand the shift over: sales so far, open orders, deliveries, what is low, the cash you counted and a note | Action | The chat's tools, "Hand the shift over"; or `menu`, Sales, "Hand over a shift" | The chat's tools, "Handover"; or `menu`, Sales, "Hand over a shift" | Type `/handover` or `menu` to open the form | `shop/selling-at-the-counter.md` | Written | `web/src/pages/ChatStaff.tsx` `phone:chat/sell_sheet#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` |
| A note for the next shift is at most 300 letters | Limit | Hand the shift over | Hand the shift over | No | `shop/selling-at-the-counter.md` | Written | `web/src/pages/ChatStaff.tsx` `phone:chat/sell_sheet#HandoverSheet` |
| Undo a sale from its card | Action | The sale's card, "See the sale", "Undo this sale" | The sale, "Recorded by mistake? Undo this sale" | No | `shop/selling-at-the-counter.md` | Written | `web:pages/ChatSaleCard#SaleSheet` `phone:chat/sale_page#SalePage` |
| When a shift is handed over, the other owners, admins and shift managers are told | Message | The bell | The bell | WhatsApp or Telegram | `shop/selling-at-the-counter.md` | Written | `api/chat_briefing.go` |

## What customers see

The public pages: your shop, one item, the order and booking forms, and following an order.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your shop's page: your card, open or closed, what you sell, your hours, where you are and your other pages | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | Written | `public:storefront` |
| One item: its photos, sizes and choices, a note and how many | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | Written | `public:item` |
| Book a service: pick it, then a day and a free time, then your name and phone number | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | Written | `public:booking` |
| Follow an order or a booking: where it is, what was bought, and how to pay | Screen | The customer's browser, from the page after sending or the link in a message | The customer's browser, or the Taskiem app | No | `shop/what-customers-see.md` | Written | `public:status` |
| Pay for an order, or its balance, by card or by bank transfer to the number shown | Action | The customer's page for the order | The customer's page for the order | No | `shop/what-customers-see.md` | Written | `public:status` `engine/publicweb/ordertransfer.go` |
| Accept or decline a quote, or a new total after prices changed | Action | The customer's page for the order, "Accept the quote", "Confirm new total" | The same page | No | `shop/what-customers-see.md` | Written | `public:status` `engine/publicweb/changes.go` |
| Move a booking to another time, or cancel it, as the customer; a hire or space, "Move to other days" | Action | The customer's page for the booking, "Move to another time", "Cancel booking" | The same page | No | `shop/what-customers-see.md` | Written | `public:status` `public:booking` `engine/publicweb/changes.go` |
| Rate a delivery from the link in the message | Action | The customer's page for the order | The same page | No | `shop/what-customers-see.md` | Written | `public:status` `engine/publicweb/orderrate.go` |
| Report a page that looks like a scam | Action | Your shop's page, "Report this page" | The same page | No | `shop/what-customers-see.md` | Written | `public:report` |
| Page not found | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | Written | `public:notfound` |
| A note on an item is at most 80 letters | Limit | The item's page | The same page | No | `shop/what-customers-see.md` | Written | `public:item` |
| Put things in the bag, change them, and order: pickup or delivery, area, name and phone number | Action | The customer's browser, "Add to bag", "Checkout", "Send order" | The customer's browser | No | `shop/what-customers-see.md` | Written | `public:form` `engine/publicweb/forms.go` |
| The bag is kept for 14 days in the same browser | Limit | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | Written | `engine/publicweb/bag.go` |
| At most 20 of one item and 50 different items in an order; a message is 500 letters, a question 1,000, an address 200 | Limit | The order form | The order form | No | `shop/what-customers-see.md` | Written | `engine/publicweb/forms.go` |
| A delivery can be rated for 14 days, once | Limit | The customer's page for the order | The same page | No | `shop/what-customers-see.md` | Written | `engine/publicweb/orderrate.go` `engine/db/migrations/00243_dispatch.sql` |
| A customer may move or cancel a booking until 2 hours before, unless the business chose another time | Limit | The customer's page for the booking | The same page | No | `shop/what-customers-see.md` | Written | `engine/storefront/slots.go` |
| At most 5 new account numbers an hour and 20 in all for an order | Limit | The customer's page for the order | The same page | No | `shop/what-customers-see.md` | Written | `engine/invoicing/accounts.go` `engine/publicweb/ordertransfer.go` |
| The page of a shop that is closed for now, or not taking orders | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | Written | `engine/publicweb/forms.go` |

## Parts of other pages found among the shop's

Rows whose home is another list, kept here so that nothing is lost.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| "What do you sell?": pick a category or two, so businesses find you | Action | Chat, "Let them find me", or Find a business, "Let other businesses find me", then "What do you sell?" | Chats, "Let them find me", or Find a business, "Let other businesses find me", then "What do you sell?" | No | `linked/finding-businesses.md` | Written | `web:pages/CategoryPicker#AskCategories` `mobile/lib/chat/explore.dart` |
| Book a service of a business you are linked with | Action | The chat with the business, "Book" | The chat with the business, "Book" | No | `linked/chatting-with-a-business.md` | Written | `web:pages/ChatBook#BookSheet` `phone:chat/book_sheet#BookSheet` |
| Mark the money for items taken off an order as sent back | Action | Money to send back, "Sent", "Yes, I sent it" | Money to send back, "Mark sent", "Yes, it's sent" | No | `stock/made-daily.md` | Written | `api:POST /v1/storefront/part-refunds/{id}/refunded` |
| Sales in a customer's chat, and one sale's papers | Screen | The customer's chat, menu, "Sales" | The customer's chat, menu, "Sales" | No | `orders/what-a-customer-has-bought.md` | Written | `route:/chat/customer/:id/sales` `phone:chat/sales#SalesListPage` `phone:chat/sales#SaleDetailPage` `phone:chat/sales#_SaleOpen` |
| Your suppliers, by typing | Screen | In the chat with Taskiem | In the chat with Taskiem | Type `suppliers` | `stock/suppliers.md` | Written | `chat:buying.list` |
| Say goods came from a supplier, by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `received 50 cartons of indomie` | `stock/orders-to-suppliers.md` | Written | `chat:buying.got` |
| Say you paid a supplier, by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `paid Dangote 425,000 transfer` | `stock/orders-to-suppliers.md` | Written | `chat:buying.pay` |
| Add a supplier by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `add supplier Dangote Depot 0803 123 4567 for rice` | `stock/suppliers.md` | Written | `chat:buying.add` |
| Send one order to a saved place, by typing (linked suppliers only) | Action | In the chat with Taskiem | In the chat with Taskiem | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-suppliers.md` | Written | `chat:buying.deliver` |
