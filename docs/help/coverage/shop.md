# Shop: everything in it

Your shop on the web and what is sold through it: the page and its look, more pages beside it, products and services, order forms, bookings, being found in Discover, ratings, selling at the counter, and the public pages customers see.

## Setting up your shop's page

Making the page customers open: its card, address and opening hours, and putting it on the web.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your shop's page, where you change it | Screen | Storefront, "Page" | In the chat with Taskiem, by typing | Type `my page` or `make my page` | `shop/set-up-your-shop.md` | To do | `route:/storefront` `web:pages/Storefront#StorefrontEditor` `chat:page.see` |
| Turn the Online shop part of Taskiem on or off for the business | Setting | Settings, "What your business uses", Online shop | Settings, "What your business uses" | No | `shop/set-up-your-shop.md` | To do | `area:storefront` |
| Make your page by answering questions: name, one line about you, area, hours and a logo | Action | In the chat with Taskiem | In the chat with Taskiem | Type `make my page`; `skip` passes a question | `shop/set-up-your-shop.md` | To do | `chat:page.see` `api/whatsapp_storefront.go` |
| Save your changes without showing them yet ("Save draft") | Action | Storefront, "Save draft" | No | No | `shop/set-up-your-shop.md` | To do | `api:PUT /v1/storefront` `web:pages/Storefront#StorefrontEditor` |
| Put your page on the web, or put your changes on it ("Publish", "Save and publish") | Action | Storefront, "Publish" | In the chat with Taskiem | Type `publish` | `shop/set-up-your-shop.md` | To do | `api:POST /v1/storefront/publish` `web:pages/Storefront#StorefrontEditor` |
| Where your page stands: Draft, With Taskiem for a check, Live, Closed for now or Suspended | Screen | Storefront, "Status" | In the chat with Taskiem | Type `my page` | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#StorefrontEditor` `web/src/lib/trust.ts` |
| Close your shop for now, with a message for customers | Action | Storefront, "Close for now", "Message for customers" | In the chat with Taskiem | Type `close shop`, or `close shop Back on Monday` | `shop/set-up-your-shop.md` | To do | `api:POST /v1/storefront/close` `web:pages/Storefront#CloseDialog` `chat:page.shut` |
| Open your shop again ("Reopen") | Action | Storefront, "Reopen" | In the chat with Taskiem | Type `open shop` | `shop/set-up-your-shop.md` | To do | `api:POST /v1/storefront/reopen` `chat:page.shut` |
| Page address | Setting | Storefront, Address, "Page address" | No | No | `shop/set-up-your-shop.md` | To do | `api:PUT /v1/storefront` `web:pages/Storefront#StorefrontEditor` |
| Business name on your page | Setting | Storefront, Business card, "Business name" | In the chat with Taskiem | Asked by `make my page` | `shop/set-up-your-shop.md` | To do | `api:PUT /v1/storefront` `web:pages/Storefront#StorefrontEditor` |
| Tagline | Setting | Storefront, Business card, "Tagline" | In the chat with Taskiem | Asked by `make my page` | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| About | Setting | Storefront, Business card, "About" | No | No | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Area | Setting | Storefront, Business card, "Area" | In the chat with Taskiem | Asked by `make my page` | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Address | Setting | Storefront, Business card, "Address" | No | No | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Map search | Setting | Storefront, Business card, "Map search" | No | No | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#TextInput` `api:PUT /v1/storefront` |
| Phone, for the call button | Setting | Storefront, Business card, "Phone" | No | No | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#StorefrontEditor` `api:PUT /v1/storefront` |
| WhatsApp number, for the chat on WhatsApp button | Setting | Storefront, Business card, "WhatsApp number" | No | No | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#StorefrontEditor` `api:PUT /v1/storefront` |
| Opening hours for each day, with more than one opening in a day, and "Same as Monday" | Setting | Storefront, "Opening hours" | In the chat with Taskiem | Type `hours mon-sat 8-6` | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#HoursEditor` `chat:page.hours` `api:PUT /v1/storefront` |
| Note on the hours | Setting | Storefront, Opening hours, "Note on the hours" | No | No | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#HoursEditor` |
| See how your page will look before you publish | Screen | Storefront, the preview | No | No | `shop/set-up-your-shop.md` | To do | `web/src/pages/StorefrontPreview.tsx` |
| Your page's QR code, to download or print on a card | Action | Storefront, Share, "Download PNG", "Print card" | In the chat with Taskiem | Type `qr` | `shop/set-up-your-shop.md` | To do | `web/src/pages/Storefront.tsx` `chat:page.see` |
| Who may change the page: owners, managers and those who manage the shop | Limit | Storefront | In the chat with Taskiem | Yes, the same | `shop/set-up-your-shop.md` | To do | `api:PUT /v1/storefront` |
| A page address is at most 30 letters | Limit | Storefront, "Page address" | No | No | `shop/set-up-your-shop.md` | To do | `engine/storefront/words.go` |
| A tagline is at most 120 letters, About 1,000, the area 80, the address 200, the map search 200 and the note on the hours 120 | Limit | Storefront, Business card | No | No | `shop/set-up-your-shop.md` | To do | `web/src/lib/storefront.ts` |
| The message for a closed shop is at most 200 letters, with no links | Limit | Storefront, "Close for now" | In the chat with Taskiem | Yes, the same | `shop/set-up-your-shop.md` | To do | `web:pages/Storefront#CloseDialog` `api:POST /v1/storefront/close` |

## The look of your pages

Theme, colour, logo and cover photo for your shop, order, booking and form pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The Look page | Screen | Storefront, "Look" | No | No | `shop/look.md` | To do | `route:/storefront/look` `web:pages/Look#LookEditor` |
| Theme: Clean, Bold, Editorial, Kitchen, Fashion, Salon or Grocery | Setting | Look, "Theme" | No | No | `shop/look.md` | To do | `web:pages/Look#LookEditor` `web/src/lib/brand.ts` |
| Colour: pick one, type a colour code, or take a suggested one | Setting | Look, "Colour" | No | No | `shop/look.md` | To do | `web:pages/Look#LookEditor` |
| Logo | Setting | Look, "Logo" | In the chat with Taskiem | The photo you send when `make my page` asks for it | `shop/look.md` | To do | `web:pages/Look#ImageField` `api:POST /v1/storefront/media` |
| Cover photo | Setting | Look, "Cover photo" | No | No | `shop/look.md` | To do | `web:pages/Look#ImageField` `api:POST /v1/storefront/media` |
| Save the look | Action | Look, "Save the look" | No | No | `shop/look.md` | To do | `web:pages/Look#LookEditor` |
| See each page in your look: Storefront, Order form, Booking and Form | Screen | Look, the preview | No | No | `shop/look.md` | To do | `web/src/pages/Look.tsx` |
| A logo or cover photo is a JPEG, PNG or WebP of at most 10 MB | Limit | Look | No | No | `shop/look.md` | To do | `web:pages/Look#ImageField` `engine/media/image.go` |

## Checks by Taskiem

Why a page waits, proving your business is real, and what to do if your page is taken down.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Trust: what your business has proved, and what waits for a check | Screen | Storefront, "Trust" | No | No | `shop/checks-by-taskiem.md` | To do | `web/src/pages/StorefrontTrust.tsx` |
| Ask Taskiem to verify your business: legal name, address, CAC number and a note | Action | Storefront, Trust, "Verify your business" | No | No | `shop/checks-by-taskiem.md` | To do | `api:POST /v1/storefront/verification` `web:pages/StorefrontTrust#VerifyForm` |
| Appeal when your page is not put live, or is suspended | Action | Storefront, "Appeal", "Send appeal" | In the chat with Taskiem | Type `appeal` and what you changed | `shop/checks-by-taskiem.md` | To do | `api:POST /v1/storefront/appeal` `web:pages/StorefrontTrust#AppealForm` |
| You are told when a check or an appeal is decided | Message | No | No | To you on WhatsApp or Telegram | `shop/checks-by-taskiem.md` | To do | `web/src/pages/StorefrontTrust.tsx` |
| Orders and bookings are paused when your page has taken all your plan allows | Limit | Storefront, the notice at the top | No | No | `shop/checks-by-taskiem.md` | To do | `web/src/pages/StorefrontTrust.tsx` |
| To publish, your WhatsApp or Telegram must be linked | Limit | Storefront, Trust | No | Yes, the same | `shop/checks-by-taskiem.md` | To do | `web/src/pages/StorefrontTrust.tsx` |
| Taking payment when ordering needs a business verified by Taskiem, and a plan that includes it | Limit | Storefront, Forms, "Payment" | No | No | `shop/checks-by-taskiem.md` | To do | `web:pages/StorefrontForms#FormCard` |
| Legal name is at most 200 letters, the address 300, the CAC number 20, the note 500 and an appeal 1,000 | Limit | Storefront, Trust | No | No | `shop/checks-by-taskiem.md` | To do | `web:pages/StorefrontTrust#VerifyForm` `web:pages/StorefrontTrust#AppealForm` |

## What you sell on your page

Your products: adding them, their prices and photos, and showing or hiding them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your products | Screen | Storefront, "Catalogue"; or the chat's tools, "Products" | Products, from the chat's tools or Today | Type `add product Jollof rice 2000` to add one | `shop/products.md` | To do | `phone:chat/products_page#ProductsPage` `phone:chat/products_page#_ProductsPageOpen` `web:pages/Storefront#CatalogueCopy` |
| Start your list of products ("Make my catalogue") | Action | Storefront, Catalogue, "Make my catalogue" | In the chat with Taskiem | The first `add product` starts it | `shop/products.md` | To do | `api:POST /v1/storefront/catalogue/make` |
| Add a product: name, price, what it is sold by, photos, category and how many you have | Action | Storefront, Catalogue, "Add"; or Products, "Add product" | Products, +, "Add product" | Type `add product Jollof rice 2000`, or send a photo with those words | `shop/products.md` | To do | `web:pages/ChatToolForms#ProductAdd` `phone:chat/product_form#ProductAdd` `web:pages/Storefront#CatalogueCopy` |
| Change a product: its name, price, category and count | Action | Products, the product | Products, the product | Type `price jollof rice 2500` | `shop/products.md` | To do | `web:pages/ChatToolForms#ProductForm` `phone:chat/product_form#ProductForm` |
| Show on your storefront | Setting | The product, "Show on your storefront" | The product, "Show on your storefront"; or Products, "Hide or show products" | Type `hide jollof rice` or `show jollof rice` | `shop/products.md` | To do | `web:pages/ChatToolForms#ProductForm` `phone:chat/product_form#ProductForm` `phone:chat/products_page#ProductsPage` |
| Change a price, and see how it compares with now | Action | The product, "Price" | Products, "Change a price" | Type `price jollof rice 2500` | `shop/products.md` | To do | `phone:chat/products_page#PriceSheet` |
| Category, chosen from those you use or typed | Setting | The product, "Category" | The product, "Category" | No | `shop/products.md` | To do | `phone:chat/product_form#CategoryField` `web:pages/ChatToolForms#ProductForm` |
| Find a product: search, or show only hidden, low or one category | Action | Products, the search box | Products, "Search products" and the chips | No | `shop/products.md` | To do | `phone:chat/products_page#ProductsPage` |
| Add photos of a product: take one, choose some, or paste a link | Action | Storefront, Catalogue, "Add photo", "Add another photo" | The product, "Add a photo": "Take a photo", "From your phone", "Paste a link" | Send a photo with `add product` and its name | `shop/products.md` | To do | `api:POST /v1/storefront/catalogue/rows/{row}/photo` `phone:chat/product_form#PhotoAdd` |
| Make a photo the main one | Action | Storefront, Catalogue, the photo | The product, "Make main" | No | `shop/products.md` | To do | `api:PUT /v1/storefront/catalogue/rows/{row}/photo/main` `mobile/lib/chat/product_form.dart` |
| Remove a photo | Action | Storefront, Catalogue, the photo | The product, "Remove" | No | `shop/products.md` | To do | `api:DELETE /v1/storefront/catalogue/rows/{row}/photo` `mobile/lib/chat/product_form.dart` |
| Remove a product from your catalogue | Action | Storefront, Catalogue, "Remove" | No | No | `shop/products.md` | To do | `web:pages/Storefront#CatalogueCopy` |
| Correct how many you have, and say why: counted wrong, spoilt, missing or used | Action | The product, "In stock" | Products, "Correct a count" | Type `count rice 12`, or `adjust rice -2 spoilt` | `stock/goods-in-and-corrections.md` | Written | `phone:chat/products_page#CountSheet` `web:pages/ChatToolForms#ProductForm` |
| The price on a price list, who the list is shared with, and the lowest price staff may agree | Setting | The Products tool, a product, "Trade prices" (the list's name), "Shared with", "Lowest price" | The Products tool, a product, the list's name, "Shared with", "Lowest price" | No | `stock/price-lists.md` | Written | `web:pages/ChatToolForms#ProductForm` `phone:chat/product_form#ProductForm` `phone:chat/product_form#_ListPick` |
| Sizes and colours of a product: up to 3 choices, a count for each, prices that differ, a photo for each colour | Action | The product, "Sizes and colours" | The product, "Sizes and colours" | No | `stock/sizes-and-colours.md` | Written | `web:pages/SizesForms#SizesEditor` `phone:chat/sizes_forms#SizesEditor` |
| Some cost more or less than the product: a price of its own for each size and colour | Setting | Sizes and colours, "Some cost more or less than" | Sizes and colours, "Some cost more or less than" | Type `price ankara sandals 42 black 9800` | `stock/sizes-and-colours.md` | Written | `web:pages/SizesForms#SizesEditor` `phone:chat/sizes_forms#SizesEditor` |
| Make one product out of several items that differ by size or colour | Action | Products, pick them, "Make one product" | Products tool, pick them, "Make one product" | No | `stock/sizes-and-colours.md` | Written | `web:pages/SizesForms#GroupForm` `phone:chat/sizes_forms#GroupForm` |
| Use a table you already have as your catalogue ("Catalogue table") | Setting | Storefront, Catalogue, "Use a table you already have" | No | No | `shop/products.md` | To do | `web:pages/Storefront#CatalogueMapping` `api:PUT /v1/storefront` |
| Which column holds the name, price, description, category, photo, availability, stock and order of your items | Setting | Storefront, "Catalogue settings" | No | No | `shop/products.md` | To do | `web:pages/Storefront#CatalogueMapping` |
| Prices in the table are in Naira or Kobo | Setting | Storefront, Catalogue settings, "Prices in the table are in" | No | No | `shop/products.md` | To do | `web:pages/Storefront#CatalogueMapping` |
| Read your catalogue again after changing the table ("Refresh") | Action | Storefront, Catalogue, "Refresh" | It is done by itself when you save | No | `shop/products.md` | To do | `api:POST /v1/storefront/catalogue/refresh` `web:pages/Storefront#CatalogueCopy` |
| At most 500 items on a page | Limit | Storefront | The same | Yes, the same | `shop/products.md` | To do | `engine/storefront/store.go` |
| A product has at most 6 photos, each at most 10 MB | Limit | Storefront, Catalogue | The product's photos | Yes, the same | `shop/products.md` | To do | `engine/storefront/store.go` `phone:chat/product_form#PhotoAdd` |
| A product's name is at most 120 letters, its category 60 and its price ₦100,000,000 | Limit | Storefront, Catalogue | The product's form | Yes, the same | `shop/products.md` | To do | `engine/storefront/words.go` `phone:chat/product_form#ProductForm` |

## More pages beside your shop

A menu, hire items, tickets or one product, each on a page of its own (Fronts on the web, Other pages on the phone).

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your other pages | Screen | Storefront, "Fronts" | "Other pages", from the chat menu | Type `fronts` | `shop/more-pages.md` | To do | `route:/storefront/fronts` `phone:chat/front_items_page#FrontsPage` `phone:chat/front_items_page#_FrontsPageOpen` `chat:page.fronts` |
| One of your pages | Screen | Fronts, the page | Other pages, the page | Type `fronts` | `shop/more-pages.md` | To do | `route:/storefront/fronts/:id` `web:pages/StorefrontFronts#StorefrontFront` `phone:chat/front_items_page#FrontItemsPage` `phone:chat/front_items_page#_FrontItemsPageOpen` |
| Add a page: its name and what it is for | Action | Fronts, "Add a front" | In the chat with Taskiem | Type `add front Snacks` | `shop/more-pages.md` | To do | `api:POST /v1/storefront/fronts` `web:pages/StorefrontFronts#AddFront` |
| What a page is for: Shop, One product, Food, Hire, Spaces, Tickets, Classes, Quotes, Questions, Call-backs or Custom | Setting | Fronts, Add a front, "What is it for?" | No | Said with it, such as `add food front Snacks` | `shop/more-pages.md` | To do | `web:pages/StorefrontFronts#AddFront` `api/chat_fronts.go` |
| Turn a page on or off | Setting | Fronts, "Turn on" or "Turn off" | In the chat with Taskiem | Type `front Snacks on` or `front Snacks off` | `shop/more-pages.md` | To do | `api:PATCH /v1/storefront/fronts/{id}` `web:pages/StorefrontFronts#StorefrontFront` |
| A page's name, the line under it and its address | Setting | Fronts, the page, "About this front" | No | No | `shop/more-pages.md` | To do | `api:PATCH /v1/storefront/fronts/{id}` `web:pages/StorefrontFronts#StorefrontFront` |
| Remove a page | Action | Fronts, the page, "Remove this front" | No | No | `shop/more-pages.md` | To do | `api:DELETE /v1/storefront/fronts/{id}` `web:pages/StorefrontFronts#StorefrontFront` |
| Add an item to a page | Action | The page, Items, "Add an item" | The page, + | Type `add dish Jollof rice 2500 to Snacks` | `shop/more-pages.md` | To do | `api:POST /v1/storefront/fronts/{id}/items` `web:pages/FrontItems#ItemSheet` `web:pages/FrontItems#FrontItems` `phone:chat/front_items_page#FrontItemPage` `phone:chat/front_items_page#_FrontItemPageOpen` |
| Change an item: name, price, description, category and photo | Action | The page, the item, "Change" | The page, the item | No | `shop/more-pages.md` | To do | `api:PATCH /v1/storefront/fronts/{id}/items/{row}` `web:pages/FrontItems#ItemSheet` `phone:chat/front_items_page#FrontItemPage` |
| Show on the page, or hide an item from customers | Setting | The page, the item, "Hide" or "Show" | The page, the item's switch; or "Show on the page" | Type `sold out Jollof rice` | `shop/more-pages.md` | To do | `api:PATCH /v1/storefront/fronts/{id}/items/{row}` `web:pages/FrontItems#FrontItems` `phone:chat/front_items_page#FrontItemsPage` |
| Remove an item from a page | Action | The page, the item, "Remove" | The item, "Remove this item" | No | `shop/more-pages.md` | To do | `api:DELETE /v1/storefront/fronts/{id}/items/{row}` `web:pages/FrontItems#FrontItems` `phone:chat/front_items_page#FrontItemPage` |
| Add a photo to an item, choose the main one, or remove one | Action | The page, the item, "Add photo", "Add another photo" | The item, its photos | No | `shop/more-pages.md` | To do | `api:POST /v1/storefront/fronts/{id}/items/{row}/photo` `api:DELETE /v1/storefront/fronts/{id}/items/{row}/photo` `api:PUT /v1/storefront/fronts/{id}/items/{row}/photo/main` `phone:chat/product_form#PhotoAdd` |
| Notes on items: customers can add a note to each item, such as "No pepper" | Setting | The page, "Notes on items" | The page, "Notes on items" | No | `shop/more-pages.md` | To do | `web:pages/FoodHours#LineNotesCard` `phone:chat/front_items_page#FrontItemsPage` `api:PATCH /v1/storefront/fronts/{id}` |
| Notes on items on your shop’s own page | Setting | Fronts, your home page, "Notes on items" | Other pages, "Your shop’s own page", "Notes on items" | No | `shop/more-pages.md` | To do | `phone:chat/front_items_page#FrontsPage` `web:pages/FoodHours#LineNotesCard` |
| Its own hours, not the business's (a food page) | Setting | The page, "Opening hours" | No | No | `shop/more-pages.md` | To do | `web:pages/FoodHours#FoodHoursCard` `api:PATCH /v1/storefront/fronts/{id}` |
| Turn on orders for a page | Action | The page, "Turn on orders" | In the chat with Taskiem | Type `turn on orders for Snacks`; also hire, bookings, tickets, enrolment, quotes, questions, call-backs and deliveries | `shop/more-pages.md` | To do | `web/src/pages/FrontItems.tsx` `api:POST /v1/storefront/actions/{kind}/setup` `api/chat_fronts.go` |
| A page's name is at most 80 letters, the line under it 120 and its address 40 | Limit | The page, "About this front" | No | No | `shop/more-pages.md` | To do | `web:pages/StorefrontFronts#StorefrontFront` |
| An item's name is at most 120 letters, its description 1,000 and its category 60 | Limit | The item | The item | No | `shop/more-pages.md` | To do | `web:pages/FrontItems#ItemSheet` `phone:chat/front_items_page#FrontItemPage` |

## Choices and extras on an item

Letting a customer pick a size, a flavour or extras, and what each adds to the price.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add choices to an item ("Add choices", such as Size or Extras) | Action | The item, choices | The item, "Add choices" | No | `shop/choices-and-extras.md` | To do | `web:pages/OptionsEditor#OptionsEditor` `web:pages/OptionsEditor#F` `phone:chat/option_groups#_GroupSheet` |
| Customers choose: one of them, any number or none, or up to a number | Setting | The item, choices | The item, Choices, "Customers choose" | No | `shop/choices-and-extras.md` | To do | `web:pages/OptionsEditor#OptionsEditor` `phone:chat/option_groups#_GroupSheet` |
| What a choice adds to the price ("Adds") | Setting | The item, choices | The item, Choices, "Adds" | No | `shop/choices-and-extras.md` | To do | `web:pages/OptionsEditor#OptionsEditor` `phone:chat/option_groups#_GroupSheet` |
| Remove a choice, or a whole group of choices | Action | The item, choices | The item, Choices, "Remove this group" | No | `shop/choices-and-extras.md` | To do | `web:pages/OptionsEditor#OptionsEditor` `phone:chat/option_groups#_GroupSheet` |
| Pick an item's choices when you write an order for a customer | Action | The slip in the customer's chat, the buttons under the item | New order, "Add" or + beside the product | No | `orders/new-order.md` | Written | `phone:chat/option_groups#_ChoicesSheet` |
| At most 5 groups of choices on an item, 10 choices in a group, and 40 letters in a name | Limit | The item | The item | No | `shop/choices-and-extras.md` | To do | `engine/storefront/options.go` |

## Order forms

How customers order, ask or book from your page: showing a form, payment, delivery and pickup.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your forms: Orders, Questions, Call-backs and Bookings, and those of your other pages | Screen | Storefront, "Forms"; or Fronts, the page, "Forms" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#FormCard` |
| Set a form up ("Set up") | Action | Storefront, Forms, "Set up" | In the chat with Taskiem | Type `turn on orders` | `shop/order-forms.md` | To do | `api:POST /v1/storefront/actions/{kind}/setup` `web:pages/StorefrontForms#FormCard` |
| Show this form on your page | Setting | Storefront, Forms, "Show this form on your page" | No | Type `turn on orders` | `shop/order-forms.md` | To do | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` |
| Button label | Setting | Storefront, Forms, "Button label" | No | No | `shop/order-forms.md` | To do | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` |
| Payment for an order: after you accept, when ordering, or no online payment | Setting | Storefront, Forms, Orders, "Payment" | No | No | `shop/order-forms.md` | To do | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` `web/src/lib/orders.ts` |
| Payment for a booking: when booking, after I confirm, or at the appointment | Setting | Storefront, Forms, Bookings, "Payment" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#FormCard` `web/src/lib/orders.ts` |
| Which Paystack connection takes the payment | Setting | Storefront, Forms, "Paystack" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#FormCard` |
| Deposit (per cent) | Setting | Storefront, Forms, "Deposit (per cent)" | No | No | `shop/order-forms.md` | To do | `api:PUT /v1/storefront/actions/{kind}` `web:pages/StorefrontForms#FormCard` |
| Keep the deposit when a customer cancels a paid booking | Setting | Storefront, Forms, Bookings, "Keep the deposit when a customer cancels a paid booking" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#FormCard` |
| Pickup: customers can collect | Setting | Storefront, Forms, Orders, "Pickup" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` |
| Delivery: you deliver to customers | Setting | Storefront, Forms, Orders, "Delivery" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` |
| Where do they collect? | Setting | Storefront, Forms, Orders, "Where do they collect?" | The order's card, "Add address" | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` `api:PUT /v1/storefront/actions/{kind}` |
| Delivery note | Setting | Storefront, Forms, Orders, "Delivery note" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` |
| Areas you deliver to, each with its fee | Setting | Storefront, Forms, Orders, "Areas you deliver to" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#DeliveryAreas` `api:PUT /v1/storefront/actions/{kind}` |
| Customers may pay at the door: by bank transfer to an account number the rider gets, or in cash | Setting | Storefront, Forms, Orders, "Customers may pay at the door" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` |
| Line above the button: a warning customers read before they order | Setting | Storefront, Forms, Orders, "Line above the button" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#OrderOptions` |
| Your own questions on a question, call-back or quote form | Setting | No | No | No | `shop/order-forms.md` | To do | `api:PUT /v1/storefront/actions/{id}/form` |
| A deposit is 1 to 100 per cent | Limit | Storefront, Forms, "Deposit (per cent)" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#FormCard` |
| A button label is at most 40 letters, a delivery note 120, the pickup address 300 and the line above the button 160 | Limit | Storefront, Forms | No | No | `shop/order-forms.md` | To do | `web/src/lib/orders.ts` `web:pages/StorefrontForms#OrderOptions` |
| At most 30 delivery areas, 40 letters each, with a fee up to ₦100,000 | Limit | Storefront, Forms, "Areas you deliver to" | No | No | `shop/order-forms.md` | To do | `web:pages/StorefrontForms#DeliveryAreas` `engine/storefront/actions.go` |

## Selling one product in packages

A page or a form that sells one product: 1 for this much, 2 for that much.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add an order form that sells a product in packages | Action | Fronts, the page, "Add an order form" | No | Type `sell Ear cleaner on a page` | `shop/selling-in-packages.md` | To do | `api:POST /v1/storefront/fronts/{id}/actions` `web:pages/SellForm#SellSheet` `api/chat_oneproduct.go` |
| The product the page or form sells | Setting | Add an order form, the product; or Add a front, One product, "The product" | No | No | `shop/selling-in-packages.md` | To do | `web:pages/SellForm#SellSheet` `web:pages/OneProductFront#OneProductFields` |
| Packages: how many items, the price for all of them, and the words | Setting | Add an order form, or Add a front, "Packages" | No | No | `shop/selling-in-packages.md` | To do | `web:pages/SellForm#SellSheet` `web:pages/OneProductFront#OneProductFields` |
| Change what an order form sells after it is made | Setting | No | No | No | `shop/order-forms.md` | To do | `api:PUT /v1/storefront/actions/{id}/sells` |
| Sizes in a package: one choice for the whole package, or a choice for each item in it | Setting | Add an order form, the sizes | No | No | `shop/selling-in-packages.md` | To do | `web:pages/SellForm#SellSheet` |
| Promise line, at the top of a One product page | Setting | The page, "Promise line" | No | No | `shop/selling-in-packages.md` | To do | `web:pages/OneProductFront#OneProductSettingsCard` |
| Say how many are left, from your stock | Setting | The page, "Say how many are left" | No | No | `shop/selling-in-packages.md` | To do | `web:pages/OneProductFront#OneProductSettingsCard` |
| Feature chips: short lines with an icon | Setting | The page, "Feature chips", "Add a chip" | No | No | `shop/selling-in-packages.md` | To do | `web:pages/OneProductFront#OneProductSettingsCard` |
| At most 6 packages, 20 items in one, and 60 letters in a package's words | Limit | Packages | No | No | `shop/selling-in-packages.md` | To do | `engine/storefront/packages.go` |
| A promise line is at most 80 letters; at most 6 feature chips of 40 letters | Limit | The page | No | No | `shop/selling-in-packages.md` | To do | `engine/storefront/oneproduct.go` |

## People who left without ordering

Reminding customers who typed their number into your order form and went away.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Left without ordering: who left, what they chose, and who came back | Screen | An order form, "Left without ordering" | The card in Today or the chat, "See who left" | No | `shop/left-without-ordering.md` | To do | `route:/storefront/left/:id` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| Follow up people who leave without ordering | Setting | Left without ordering, "Follow up people who leave without ordering" | Left without ordering, "Follow up people who leave" | Type `follow ups on` or `follow ups off`, and `for` a form's name | `shop/left-without-ordering.md` | To do | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` `api/chat_followups.go` |
| Wait before the message: 10 minutes to 24 hours | Setting | Left without ordering, "Wait before the message" | Left without ordering, "Wait before the message" | No | `shop/left-without-ordering.md` | To do | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| Also follow up on WhatsApp from my number | Setting | Left without ordering, "Also follow up on WhatsApp from my number" | Left without ordering, "Also follow up on WhatsApp from my number" | No | `shop/left-without-ordering.md` | To do | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| Send follow-ups that were held because many people left at once ("Release follow-ups") | Action | Left without ordering, "Release follow-ups" | Left without ordering, "Release follow-ups" | No | `shop/left-without-ordering.md` | To do | `api:PATCH /v1/storefront/actions/{id}` `web:pages/StorefrontLeft#StorefrontLeft` `phone:chat/left_page#LeftPage` |
| A reminder to a customer who left, with a link to finish the order | Message | No | No | To the customer: SMS, email or WhatsApp | `shop/left-without-ordering.md` | To do | `engine/publicweb/back.go` `engine/lang/messages/en.json` |
| The page a reminder opens: "Finish my order", or "Stop these messages" | Screen | The customer's browser | The customer's browser | No | `shop/left-without-ordering.md` | To do | `public:back` |
| People who left are kept for 7 days | Limit | Left without ordering | Left without ordering | No | `shop/left-without-ordering.md` | To do | `web:pages/StorefrontLeft#StorefrontLeft` |

## Bookings

Seeing who is coming, moving or cancelling, and taking a day off.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Bookings for this week or the next 30 days | Screen | Storefront, "Bookings" | Orders tab, +, "Booking"; or the chat's tools | Type `bookings`, `bookings today` or `bookings Sat` | `shop/bookings.md` | To do | `route:/storefront/bookings` `web:pages/StorefrontBookings#BookingList` `phone:chat/bookings_page#BookingsPage` `phone:chat/bookings_page#_BookingsPageOpen` `chat:bookings.today` |
| Move a booking to a new day and time | Action | Bookings, the booking, "Move" | Bookings, the booking, "Move to" a free time | Type `move TK-A1B2C3 to Sat 11:00` | `shop/bookings.md` | To do | `api:POST /v1/storefront/bookings/{reference}/move` `web:pages/StorefrontBookings#MoveDialog` `phone:chat/bookings_page#BookingSheet` `phone:chat/bookings_page#_MoveForm` `chat:bookings.move` |
| Cancel a booking; its time is freed and the customer is told | Action | Bookings, the booking, "Cancel" | Bookings, the booking, "Cancel booking" | Type `booking TK-A1B2C3 cancel` | `shop/bookings.md` | To do | `api:POST /v1/storefront/bookings/{reference}/cancel` `web:pages/StorefrontBookings#CancelDialog` `phone:chat/bookings_page#askCancelBooking` `phone:chat/bookings_page#BookingSheet` `chat:bookings.cancel` |
| Call or text the customer who booked | Action | No | Bookings, the booking, "Call" or "Text" | No | `shop/bookings.md` | To do | `phone:chat/bookings_page#BookingSheet` |
| Mark a customer who did not come (a no-show) | Action | In the chat with Taskiem | In the chat with Taskiem | Type `booking TK-A1B2C3 no show` | `shop/bookings.md` | To do | `api/chat_order_steps.go` |
| Take a day off by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `off 25 Dec` | `shop/bookings.md` | To do | `chat:bookings.off` |
| Your booking is confirmed, declined, moved, or must be paid for within a day | Message | No | No | To the customer: SMS, email or their chat | `shop/bookings.md` | To do | `engine/lang/messages/en.json` |
| A reminder the day before, and hours before, a booking | Message | No | No | To the customer: SMS, email or their chat | `shop/bookings.md` | To do | `engine/lang/messages/en.json` |
| A cancelled booking that was paid for shows "Refund due" until you refund it | Limit | Bookings | Bookings | Yes, the same | `shop/bookings.md` | To do | `web:pages/StorefrontBookings#CancelDialog` `phone:chat/bookings_page#askCancelBooking` |

## Booking settings

What customers can book, your booking hours, days off and the rules.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Services: what customers can book, how long each takes and its price | Screen | Bookings, "Services" | Bookings, "Services" | Type `add service Haircut 30 2000` | `shop/booking-settings.md` | To do | `route:/storefront/bookings` `phone:chat/bookings_page#BookingsPage` |
| Start your list of services ("Make my services") | Action | Bookings, Services, "Make my services" | Bookings, "Services" | The first `add service` starts it | `shop/booking-settings.md` | To do | `api:POST /v1/storefront/catalogue/make` |
| Add or change a service | Action | Bookings, Services, "Add" | Bookings, Services, "Add a service", or the service | Type `add service Haircut 30 2000` | `shop/booking-settings.md` | To do | `phone:chat/service_form#ServiceForm` `web/src/pages/StorefrontBookings.tsx` |
| Remove a service | Action | Bookings, Services, "Remove" | The service, "Remove this service" | No | `shop/booking-settings.md` | To do | `phone:chat/service_form#ServiceForm` `web/src/pages/StorefrontBookings.tsx` |
| Use a table you already have for your services ("Services table") | Setting | Bookings, Services, "Use a table you already have" | No | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#ServicesMapping` |
| Which column holds a service's name, duration, price, description, category, photo, availability, how many customers at once, the free minutes after it, and its order | Setting | Bookings, "Services settings" | No | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#ServicesMapping` `web/src/lib/bookings.ts` |
| Same as opening hours | Setting | Bookings, Booking hours, "Same as opening hours" | Bookings, Booking hours, "Same as opening hours" | No | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#AvailabilityEditor` `phone:chat/bookings_page#BookingsPage` |
| Booking hours of your own, with more than one period in a day ("Add a period") | Setting | Bookings, "Booking hours", "Period" | Bookings, "Booking hours", "Add a period" | No | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#AvailabilityEditor` `phone:chat/bookings_page#BookingsPage` |
| Days off, and removing past ones | Setting | Bookings, "Days off", "Add day off" | Bookings, "Days off", "Add a day off" | Type `off 25 Dec` | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#AvailabilityEditor` `phone:chat/bookings_page#BookingsPage` |
| How far ahead customers may book (30 days unless you change it) | Setting | Bookings, Booking rules, "How far ahead (days)" | Bookings, "How far ahead" | No | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web/src/pages/StorefrontBookings.tsx` `phone:chat/bookings_page#BookingsPage` |
| The soonest a booking can start | Setting | Bookings, Booking rules, "How soon" | Bookings, "Soonest a booking can start" | No | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#NoticeInput` `phone:chat/bookings_page#BookingsPage` |
| How late a customer may change or cancel | Setting | Bookings, Booking rules, the change cut-off | Bookings, "Change or cancel" | No | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web:pages/StorefrontBookings#NoticeInput` `phone:chat/bookings_page#BookingsPage` |
| Confirm bookings automatically | Setting | Bookings, Booking rules, "Confirm bookings automatically" | Bookings, "Confirm by themselves" | No | `shop/booking-settings.md` | To do | `api:PUT /v1/storefront/bookings` `web/src/pages/StorefrontBookings.tsx` `phone:chat/bookings_page#BookingsPage` |
| Customers may book at most 180 days ahead, and you can set at most 400 days off | Limit | Bookings | Bookings | No | `shop/booking-settings.md` | To do | `engine/storefront/slots.go` |
| A service takes 5 to 480 minutes, and its name is at most 120 letters | Limit | Bookings, Services | The service | Yes, the same | `shop/booking-settings.md` | To do | `phone:chat/service_form#ServiceForm` `web/src/lib/bookings.ts` |

## Events, classes, hire and spaces

Selling tickets and places, and hiring things or halls out by the day or hour.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Check a ticket in at the door | Action | In the chat with Taskiem | In the chat with Taskiem | Type `check in` and the ticket's code | `shop/events-classes-hire-and-spaces.md` | To do | `api/chat_fronts.go` |
| How many tickets or places are left | Screen | In the chat with Taskiem | In the chat with Taskiem | Type `tickets left` or `places left` | `shop/events-classes-hire-and-spaces.md` | To do | `api/chat_fronts.go` |
| Your tickets, with a code for each seat | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | To do | `engine/lang/messages/en.json` |
| A class is full, so the customer is on its waiting list | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | To do | `engine/lang/messages/en.json` |
| A hire is confirmed, is due back today, came back, or came back late with a fee | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | To do | `engine/lang/messages/en.json` |
| A space booking is confirmed, and a reminder the day before | Message | No | No | To the customer: SMS, email or their chat | `shop/events-classes-hire-and-spaces.md` | To do | `engine/lang/messages/en.json` |
| A class can be paid for in at most 4 instalments | Limit | The page | No | No | `shop/events-classes-hire-and-spaces.md` | To do | `engine/storefront/answers.go` |

## Your own web address

Showing your page on a domain you own, such as adakitchen.ng.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your own domain | Screen | Storefront, "Your own domain" | No | No | `shop/your-own-web-address.md` | To do | `web:pages/StorefrontDomains#StorefrontDomains` |
| Add a domain | Action | Your own domain, "Add domain" | No | No | `shop/your-own-web-address.md` | To do | `api:POST /v1/storefront/domains` `web:pages/StorefrontDomains#StorefrontDomains` |
| The records to create where you bought the domain, with each value to copy | Screen | Your own domain, "Where did you buy" it | No | No | `shop/your-own-web-address.md` | To do | `web:pages/StorefrontDomains#DomainCard` |
| Check that the domain is ready ("Check now") | Action | Your own domain, "Check now" | No | No | `shop/your-own-web-address.md` | To do | `api:POST /v1/storefront/domains/{id}/check` `api:POST /v1/storefront/domains/{id}/verify` `web:pages/StorefrontDomains#DomainCard` |
| Make a domain your page's main address | Action | Your own domain, "Make main address" | No | No | `shop/your-own-web-address.md` | To do | `api:POST /v1/storefront/domains/{id}/primary` |
| Remove a domain | Action | Your own domain, "Remove" | No | No | `shop/your-own-web-address.md` | To do | `api:DELETE /v1/storefront/domains/{id}` |
| Your page stopped showing on your domain | Message | No | No | To the owner, in their chat with Taskiem | `shop/your-own-web-address.md` | To do | `engine/storefront/domains.go` |
| At most 5 domains | Limit | Your own domain | No | No | `shop/your-own-web-address.md` | To do | `engine/storefront/domains.go` |

## Your page on your own website

Putting your shop, or one order form, inside a website you already have.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| On your website: the websites that may show your page | Screen | Storefront, "On your website" | No | No | `shop/your-page-on-your-website.md` | To do | `web:pages/StorefrontEmbedSites#StorefrontEmbedSites` `web:pages/StorefrontEmbedSites#SiteCard` |
| Add a website, and how you will prove it is yours | Action | On your website, "Add website" | No | No | `shop/your-page-on-your-website.md` | To do | `api:POST /v1/embed-sites` `web:pages/StorefrontEmbedSites#StorefrontEmbedSites` |
| Check that a website is yours ("Check now") | Action | On your website, "Check now" | No | No | `shop/your-page-on-your-website.md` | To do | `api:POST /v1/embed-sites/{id}/verify` `web:pages/StorefrontEmbedSites#SiteCard` |
| The code for your website | Screen | On your website, "The code for your website" | No | No | `shop/your-page-on-your-website.md` | To do | `web:pages/StorefrontEmbedSites#SiteCard` |
| The code for one form | Screen | Storefront, Forms, the form's code; or On your website, "Which order form" | No | No | `shop/your-page-on-your-website.md` | To do | `web:pages/StorefrontForms#FormCard` `web:pages/StorefrontEmbedSites#OneOrderForm` |
| Send the code to my web designer | Action | On your website, "Send to my web designer" | No | No | `shop/your-page-on-your-website.md` | To do | `api:POST /v1/embed-sites/{id}/send-to-designer` `web:pages/StorefrontEmbedSites#SiteCard` |
| The code and how to prove the website is yours | Message | No | No | By email, to your web designer | `shop/your-page-on-your-website.md` | To do | `api:POST /v1/embed-sites/{id}/send-to-designer` |
| Remove a website | Action | On your website, "Remove" | No | No | `shop/your-page-on-your-website.md` | To do | `api:DELETE /v1/embed-sites/{id}` |
| At most 10 websites, unless your plan says otherwise | Limit | On your website | No | No | `shop/your-page-on-your-website.md` | To do | `engine/embedsites/embedsites.go` |

## Being found in Discover

Letting the public find your business in the Taskiem app.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your listing in Discover, and whether customers see it | Screen | Settings, "Discover" | Settings, Customers, "Discover" | No | `shop/discover.md` | To do | `route:/settings/discover` `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Found by the public in the Taskiem app | Setting | Discover, "Found by the public in the Taskiem app" | Discover, "Found by the public in the Taskiem app" | No | `shop/discover.md` | To do | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Go back to the default: on while businesses can find you in Explore | Action | Discover, "Go back to the default" | Discover, "Use the default" | No | `shop/discover.md` | To do | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your category in Discover | Setting | Discover, "Category" | Discover, "Category" | No | `shop/discover.md` | To do | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Listing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your area in Discover | Setting | Discover, "Area" | Discover, "Area" | No | `shop/discover.md` | To do | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Listing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Opening hours for Discover, or your shop page's hours | Setting | Discover, "Set hours for Discover", "Use my page's hours" | Discover, "Opening hours", "Use your shop’s hours" | No | `shop/discover.md` | To do | `api:PUT /v1/settings/discover` `web/src/pages/DiscoverSettings.tsx` `phone:chat/discover_settings#DiscoverHoursSheet` |
| Your place on the map, so customers near you see you first | Setting | Discover, "Your place on the map": "Use where I am now", "Type the place", "Remove the place" | No | No | `shop/discover.md` | To do | `api:PUT /v1/settings/discover` `web:pages/DiscoverSettings#Place` |
| How customers see you in a search | Screen | Discover, "How customers see you" | Discover, "Your listing" | No | `shop/discover.md` | To do | `web/src/pages/DiscoverSettings.tsx` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your listing is hidden, because of reports, a decision by Taskiem or a suspended page | Screen | Discover, the notice | Discover, the notice | No | `shop/discover.md` | To do | `web:pages/DiscoverSettings#Standing` `phone:chat/discover_settings#DiscoverSettingsPage` |
| Your place is kept to about 100 metres | Limit | Discover, "Your place on the map" | No | No | `shop/discover.md` | To do | `web:pages/DiscoverSettings#Place` |
| An area is at most 80 letters | Limit | Discover, "Area" | Discover, "Area" | No | `shop/discover.md` | To do | `web:pages/DiscoverSettings#Listing` `phone:chat/discover_settings#DiscoverSettingsPage` |

## Ratings

What people who ordered or booked thought of you, and what to do about a bad one.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your ratings: stars and words from people who bought | Screen | No | Settings, Customers, "Ratings" | No | `shop/ratings.md` | To do | `phone:chat/ratings_page#RatingsPage` |
| Report a rating that breaks the rules, and say why | Action | No | Ratings, "Report" | No | `shop/ratings.md` | To do | `api:POST /v1/ratings/{id}/report` `phone:chat/ratings_page#RatingsPage` |
| Rate an order or a booking: stars, and words if you like (as the customer) | Action | The chat with the business, "Rate your order" | The chat with the business, "Rate your order" | No | `shop/ratings.md` | To do | `phone:chat/rating#RateSheet` `web:pages/OrderCard#RateSheet` |
| You cannot change or hide a rating, only report it; a reported one is hidden until Taskiem looks at it | Limit | No | Ratings | No | `shop/ratings.md` | To do | `phone:chat/ratings_page#RatingsPage` |
| Words with a rating are at most 500 letters | Limit | Rate your order | Rate your order | No | `shop/ratings.md` | To do | `phone:chat/rating#RateSheet` `web:pages/OrderCard#RateSheet` |

## Selling at the counter

Recording what you sell face to face, and handing the till to the next person.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Sell: pick the items and how many | Screen | The chat's tools, "Sell" | Orders tab, +, "Record a sale"; or the chat's tools, "Sell" | Type `sold 3 bags of rice 45,000 cash` | `shop/selling-at-the-counter.md` | To do | `web:pages/ChatStaff#SellSheet` `phone:chat/sell_sheet#SellSheet` `phone:chat/sell_sheet#_SellSheetOpen` `phone:chat/sell_sheet#_SizeSheet` |
| How was it paid: cash, transfer or POS | Action | Sell, "How was it paid?" | Sell, "How was it paid?" | Said with the sale | `shop/selling-at-the-counter.md` | To do | `web:pages/ChatStaff#SellSheet` `phone:chat/sell_sheet#_PaidSheet` |
| A sale you made: its items, total and how it was paid | Screen | The sale's card in the chat, "See the sale" | The sale's card in the chat; or Stock, today's sales | No | `shop/selling-at-the-counter.md` | To do | `web:pages/ChatSaleCard#SaleSheet` `phone:chat/sale_page#SalePage` `phone:chat/sale_page#_SalePageOpen` |
| Send the customer a receipt | Action | The sale's card in the chat, "Send receipt" | The sale's card in the chat, "Send receipt" | No | `shop/selling-at-the-counter.md` | To do | `web/src/pages/ChatSaleCard.tsx` `mobile/lib/chat/sale_card.dart` |
| Delete the recording of a sale you said by voice; the words stay | Action | No | The sale, "Delete the recording" | No | `shop/selling-at-the-counter.md` | To do | `phone:chat/sale_page#SalePage` |
| Hand the shift over: sales so far, open orders, deliveries, what is low, the cash you counted and a note | Action | The chat's tools, "Hand the shift over" | The chat's tools, "Hand the shift over" | Type `/handover` | `shop/selling-at-the-counter.md` | To do | `web/src/pages/ChatStaff.tsx` `phone:chat/sell_sheet#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` |
| A note for the next shift is at most 500 letters | Limit | Hand the shift over | Hand the shift over | No | `shop/selling-at-the-counter.md` | To do | `web/src/pages/ChatStaff.tsx` `phone:chat/sell_sheet#HandoverSheet` |

## What customers see

The public pages: your shop, one item, the order and booking forms, and following an order.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your shop's page: your card, open or closed, what you sell, your hours, where you are and your other pages | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | To do | `public:storefront` |
| One item: its photos, sizes and choices, a note and how many | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | To do | `public:item` |
| Book a service: pick it, then a day and a free time, then your name and phone number | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | To do | `public:booking` |
| Follow an order or a booking: where it is, what was bought, and how to pay | Screen | The customer's browser, from the link in the message | The customer's browser, or the Taskiem app | No | `shop/what-customers-see.md` | To do | `public:status` |
| Pay the balance of an order, or pay by bank transfer to the number shown | Action | The customer's page for the order | The customer's page for the order | No | `shop/what-customers-see.md` | To do | `public:status` `engine/publicweb/ordertransfer.go` |
| Accept or decline a quote, or a new total after prices changed | Action | The customer's page for the order, "Accept the quote", "Confirm new total" | The same page | No | `shop/what-customers-see.md` | To do | `public:status` `engine/publicweb/changes.go` |
| Move a booking to another time, or cancel it, as the customer | Action | The customer's page for the booking, "Move to another time", "Cancel booking" | The same page | No | `shop/what-customers-see.md` | To do | `public:status` `public:booking` `engine/publicweb/changes.go` |
| Rate a delivery from the link in the message | Action | The customer's page for the order | The same page | No | `shop/what-customers-see.md` | To do | `public:status` `engine/publicweb/orderrate.go` |
| Report a page that looks like a scam | Action | Your shop's page, "Report this page" | The same page | No | `shop/what-customers-see.md` | To do | `public:report` |
| Page not found | Screen | The customer's browser | The customer's browser | No | `shop/what-customers-see.md` | To do | `public:notfound` |
| A note on an item is at most 80 letters | Limit | The item's page | The same page | No | `shop/what-customers-see.md` | To do | `public:item` |

## Parts of other pages found among the shop's

Rows whose home is another list, kept here so that nothing is lost.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| "What do you sell?": pick a category or two, so businesses find you | Action | Explore, "What do you sell?" | Explore, "What do you sell?" | No | `linked/finding-businesses.md` | To do | `web:pages/CategoryPicker#AskCategories` `mobile/lib/chat/explore.dart` |
| Book a service of a business you are linked with | Action | The chat with the business, "Book" | The chat with the business, "Book" | No | `linked/chatting-with-a-business.md` | To do | `web:pages/ChatBook#BookSheet` `phone:chat/book_sheet#BookSheet` |
| Mark the money for items taken off an order as sent back | Action | Money to send back, "Sent", "Yes, I sent it" | Money to send back, "Mark sent", "Yes, it's sent" | No | `stock/made-daily.md` | Written | `api:POST /v1/storefront/part-refunds/{id}/refunded` |
| Sales in a customer's chat, and one sale's papers | Screen | The customer's chat, menu, "Sales" | The customer's chat, menu, "Sales" | No | `orders/what-a-customer-has-bought.md` | Written | `route:/chat/customer/:id/sales` `phone:chat/sales#SalesListPage` `phone:chat/sales#SaleDetailPage` `phone:chat/sales#_SaleOpen` |
| Your suppliers, by typing | Screen | In the chat with Taskiem | In the chat with Taskiem | Type `suppliers` | `stock/suppliers.md` | Written | `chat:buying.list` |
| Say goods came from a supplier, by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `received 50 cartons of indomie` | `stock/orders-to-suppliers.md` | Written | `chat:buying.got` |
| Say you paid a supplier, by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `paid Dangote 425,000 transfer` | `stock/orders-to-suppliers.md` | Written | `chat:buying.pay` |
| Add a supplier by typing | Action | In the chat with Taskiem | In the chat with Taskiem | Type `add supplier Dangote Depot 0803 123 4567 for rice` | `stock/suppliers.md` | Written | `chat:buying.add` |
| Send one order to a saved place, by typing (linked suppliers only) | Action | In the chat with Taskiem | In the chat with Taskiem | Type `deliver P-7QX4KD to @warehouse` | `stock/orders-to-suppliers.md` | Written | `chat:buying.deliver` |
