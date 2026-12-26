# Shopping on a business's pages: build plan

The founder, 19 December 2026: "The storefront pages and fronts don't behave like a real e-commerce application. When a user taps on the + button, instead of adding to cart like a real e-commerce store, it just opens up another page that has a list of other products. Store fronts and pages should work as e-commerce platforms." Raised from a real shop on a phone (Gee Global Nuts, bold look): + opened the long order form, the order form showed grey squares instead of photos, the floating "Ready to order?" bar sat over the products, and "Order now" wrapped onto two lines.

Agreed 19 December 2026: the six decisions below, and the founder's additions (desktop and tablet, H and P2). Final; built in the order of its seven steps. It replaces item 1 of [app-finishing-touches.md](app-finishing-touches.md) (no feedback when adding to the cart), which is one of the issues below (W1).

## How the issues were found

- The sample shop drawn by `engine/publicweb/preview_test.go`, served in all seven looks (clean, bold, editorial; kitchen, salon and grocery drawn on clean; fashion on editorial: `engine/brand/brand.go`), with photos, an item with sizes and a sold-out item, opened in a phone-sized browser at 390 and 360 px: the home page, item pages, adding, the bag, checkout, sending an order and what follows, back and refresh.
- A shop with every kind of front (Food with sizes and extras, Hire, Spaces by the day and by the hour, Tickets, Classes, Quotes) and the order status page in its states, in every look.
- The code of `engine/publicweb` (handlers, templates, `static/` scripts and styles) for each finding.

About 85 findings, joined below where they are the same issue. Each has where it is in the code, how bad it is (**blocks** buying, **hurts** buying, **polish**) and which looks.

## The root cause

The pages were built to keep no cart anywhere: "The bag is not kept anywhere on the server: it is in the address … That keeps the page free of cookies and working without a script" (`engine/publicweb/bag.go:11-16`). So every tap on + has to load a new page, carrying the bag in its address.

On top of that:
- **The plain looks (clean, bold, editorial) have no bag at all.** Their + is a link to `/a/order?item=N`, the one-page form listing every item at 0 (`clean/storefront.html:63`, `bold:58`, `editorial:52`; `forms.go:399-406`). The script that keeps a bag between pages (`static/bagpill.js`) is loaded only for the skins (`shared/base.html:10`, `look.go:78`).
- **The skins (kitchen, fashion, grocery) have a bag, but every add loads the bag page.** Buying 3 items takes 9 page loads (home → bag → home → bag → home → item → bag → checkout → status). A shop takes about 3. Salon's + goes to the one-page form like the plain looks (`salon/storefront.html:36`).
- **The bag lasts between pages only through the browser's storage.** Where that is blocked (some in-app and private browsers), adding a second item drops the first (`bagpill.js:45`).
- **Each front has its own bag and its own checkout** (`bagpill.js:12`, `forms.go:306-330`).

A real shop keeps the cart on the page: + adds in place, says so, and the count and total stay in sight; the cart opens over the page; checkout is one step.

## Decisions for the founder

1. **The cart uses JavaScript, and the old rules go.** Decided 19 December 2026 ([decision 0077](../decisions/0077-shop-pages-as-a-real-shop.md)). The pages were built to work without JavaScript and to send no cookies ([0042](../decisions/0042-public-page-themes.md), [0036](../decisions/0036-storefronts.md)); the first design still had a small basket script ([storefronts 5.2](storefronts.md)), but fronts then carried the bag in the address, and the script that keeps a bag (`bagpill.js`) was only ever turned on for the skins. Modern shops have neither rule. So: + adds in place, the cart opens in a drawer, and the cart is kept in the browser (its storage, or a cookie carrying only the cart). Kept: a light page (budgets raised, still in CI), no business's own code, the CSP, no trackers, the server pricing every order.
2. **One cart for the whole business, or one for each page?** Decided with 0077: one cart across the shop and its Food and Shop fronts (things ordered and delivered together, one order, one payment). Hire, Spaces, Tickets and Classes keep their own forms, with dates and seats, but take several items at once (F5).
3. **The one-page order form ("Order now" with every item at 0) goes.** + adds to the cart; "Order now" opens the cart, or the menu when it is empty. The form stays only where there is no catalogue (a form with no items). Decided 19 December 2026.
4. **Every look gets the same cart** (clean, bold, editorial included), each in its own style. Decided with 0077.
5. **Delivery fees shown before sending.** The buyer picks their area from the business's delivery areas (not typed), and the fee is shown and added to the total. Decided 19 December 2026; where the business set no fee for an area, "Delivery fee: confirmed by {business}".
6. **Extras that can be several or none** ("add Plantain and Egg", or nothing) need option groups that take any number of choices. Today a group is one choice, the first pre-picked (`storefront/options.go`, `forms.go:248-263`). It changes the catalogue's shape, the app's and the web's product forms. Decided 19 December 2026, in its own later step (P7).

## The issues

### A. The cart (the founder's complaint)

| # | Issue | Where | Looks | How bad |
|---|---|---|---|---|
| A1 | + leaves the shop for the one-page form listing every item at 0 | `clean/storefront.html:63`, `bold:58`, `editorial:52`, `salon:36`; `forms.go:399-406` | clean, bold, editorial, salon; Food and Shop fronts | blocks |
| A2 | Every add loads the bag page; to add another you go back | `kitchen/storefront.html:44`, `fashion:39`, `grocery:33`; `bagpill.js:76-77` | kitchen, fashion, grocery | blocks |
| A3 | No word that it was added ("Added", a count bump) | all add buttons | all | hurts |
| A4 | No cart count or total while browsing, and the floating bar always says "Start your order" | `shared/base.html:10` loads `bagpill.js` only for skins | clean, bold, editorial, salon | hurts |
| A5 | Adding a second item from its own page throws away the first | `shared/shop.html:38` (form carries only its item); merge is in `bagpill.js` | clean, bold, editorial; any look with storage blocked | blocks |
| A6 | "Keep shopping" and the floating bar lose the bag, or open the empty one-page form | `clean/storefront.html:94`, `bold:89`; `bag.go:131` | all | blocks (plain), hurts (skins) |
| A7 | "Keep shopping" goes back to the top of the page, not where the buyer was | `bag.go:131` | all | hurts |
| A8 | The grid never shows what is already in the cart (no count on the card) | storefront templates | all | hurts |
| A9 | The cart isn't emptied after the order is sent: the next + adds to an order already gone | `status.html` has no `data-bag-clear` (only `formdone.html:19`) | all skins | hurts (duplicate orders) |
| A10 | No cart across fronts: a Food cart is not seen from the home page, and two orders and two payments are needed | `bagpill.js:12`; `forms.go:306-330` | all | hurts |
| A11 | In the bag, changing a quantity updates only the total: not the line, the count or the pill; a line at 0 stays; edits are lost on "Keep shopping" | `order.js:15-42` | all | hurts |
| A12 | Bag lines are in catalogue order, not the order added | `bag.go:53` | all | polish |
| A13 | Salon home shows no booking in progress (no bag link, no floating bar) | `salon/storefront.html:5-9, 41` | salon | hurts |
| A14 | Typing more than is left in the bag is blocked with only the browser's own tooltip | bag page | all | polish |

### B. The grid and the item page

| # | Issue | Where | Looks | How bad |
|---|---|---|---|---|
| B1 | The photo doesn't open the item; only the name (19-38 px tall) does | storefront templates | clean, bold, editorial | hurts |
| B2 | The item page's Add is below the fold, with no fixed Add bar | `shared/shop.html` | all | hurts |
| B3 | The item page has no −/+ (a bare number box): the steppers are built by `bagpill.js` | `shared/shop.html:45` | clean, bold, editorial | hurts |
| B4 | Bold: the quantity on the item page is white on white | `theme-bold.css:106`, `item-sheet.css:150` | bold | hurts |
| B5 | The price on Add is wrong on load when an extra is pre-picked (₦2,500 shown, ₦2,800 charged) | `static/item.js:25-33` (`sum()` runs only on change) | all | hurts |
| B6 | The big price doesn't follow the option picked (Large still says ₦25,000), and a chip doesn't say what it adds ("Large", not "Large · +₦5,000") | `item.js` (`.Sizes` only); `shared/shop.html:42` | all | hurts |
| B7 | An item with options shows the same + as others, but opens its page; nothing says it has sizes | storefront templates | clean, bold, kitchen, salon | polish |
| B8 | Sold out item page is a dead end: no similar items, no way back to its section | item page | all | hurts |
| B9 | Products start low: a blank cover band, the logo and four full-width buttons first (first product at about 690-950 px) | storefront templates | clean, editorial, kitchen, salon | hurts |
| B10 | The floating bar covers the last cards and their + (and sits over the first products on the first screen in kitchen and grocery); "Order now" / "Checkout →" can wrap | `theme-*.css` `.sticky`, `.sticky-go` | all | hurts |
| B11 | Back to the shop from an item goes to the top of the page | item page back link `/` | all | polish |
| B12 | Tap targets under 44 px: name links, bold's "Ask a question" (21 px), chips (39 px), editorial ADD (38 px), fashion's header links and tabs (23-26 px), kitchen's + squeezed on an item with options | various | all | polish |
| B13 | Editorial's bag: the rule cuts the heading, and the rounded summary box is out of style; clean and bold: the empty bag's button has dark text on dark green | `item-sheet.css:115` | editorial, clean, bold | polish |

### C. Checkout and the order form

| # | Issue | Where | Looks | How bad |
|---|---|---|---|---|
| C1 | The order form has no photos: bold draws grey squares, clean and editorial none | `bold/form.html:21` (an empty `line-img`) | clean, bold, editorial | hurts |
| C2 | On the order form, an item with options squeezes its name under the stepper, and its plain `<select>` makes the page scroll sideways (480-500 px wide at 390) | `clean/form.html:22-23`; `theme-bold.css:100-102` | all | hurts |
| C3 | Choosing a paid option on the order form doesn't change the total | `order.js:20-26` | all | hurts |
| C4 | Pickup chosen, it still asks for the delivery address, area, landmark and map pin; neither is chosen at first | form templates; `order.js` | all | hurts |
| C5 | The delivery fee is never shown; the total stays the items' | bag "Delivery is added at checkout" (`shop.html:83`) | all | hurts |
| C6 | Checkout puts the bag's summary and total after every field; bold's head says "Pick what you want…" on checkout | `bold/form.html:6` | clean, bold, editorial | polish |
| C7 | Back after sending reopens the filled checkout; sending again makes a second order | forms | all | hurts (duplicate orders) |
| C8 | Sending within 3 seconds of opening (autofill, one tap) is refused with "Please check your details and send again", nothing marked | `forms.go:546-550` | all | hurts |
| C9 | Words: salon's checkout asks "Pickup or delivery?" and says "Send order"; "We confirm your bag on WhatsApp" then "will confirm by SMS"; fashion's "Order online, pay securely" when payment is off; tickets and classes paid now say "Send" | look templates, `clean/form.html:77`, `fashion/storefront.html:6` | salon, fashion, all | polish to hurts |

### D. After the order

| # | Issue | Where | Looks | How bad |
|---|---|---|---|---|
| D1 | The status page shows no items, photos or quantities: a heading, the reference and a total | `OrderState` (`orders.go:53-63`); `status.html` | all | hurts |
| D2 | No way to contact the business, no "back to the shop", no "your orders"; its back goes to `/`, not the front | `status.go:119`; `status.html` | all | hurts |
| D3 | Every kind says "order": a ticket has no codes, a hire no dates or return day, a quote "Pay for your order"; hire and spaces have no cancel or move | `status.go:291-427`, `:160-182` | all | hurts |
| D4 | A deposit is paid without saying it is a deposit ("Pay ₦15,000", not "50% of ₦30,000, the rest when returned") | `status.go:398-405, 429-446` | all | hurts |
| D5 | The question's confirmation says almost nothing (no copy, no reply time) | enquiry status | all | polish |

### F. Fronts (Food, Hire, Spaces, Tickets, Classes, Quotes)

| # | Issue | Where | Looks | How bad |
|---|---|---|---|---|
| F1 | Hire, Spaces, Tickets, Classes and Quotes fronts have no buy button in the skins (a Quotes front is an empty page) | `kitchen/storefront.html:17`, `fashion:19`, `salon:8,16` draw only bookings; grocery none | kitchen, fashion, salon, grocery | blocks |
| F2 | Their item pages say "Orders are not open on this page yet" | `item.go:131-143` | all | blocks |
| F3 | Their cards have no button; only one in the header | `storefront.go:452-456` | all | hurts |
| F4 | Opening the form from an item doesn't pick that item | `forms.go:399-406` | all | hurts |
| F5 | One item per hire, ticket, space or class order (100 chairs and 2 canopies, or 2 Regular and 1 VIP, are two orders) | `shared/base.html:95-140`; `hire.go:137`, `count.go:66`, `space.go:58` | all | blocks (event hire) |
| F6 | Hire has no pickup or delivery and no delivery address | `clean/form.html:28, 47` | all | blocks |
| F7 | No price or total before sending a hire, space, ticket or class | `shared/base.html:95+`; `order.js` loaded only with `.Items` | all | hurts |
| F8 | Free days, free canopies and tickets left are only found out after sending | `shared/base.html` hire block; `forms.go:600-616` | all | hurts |
| F9 | Prices with no unit ("₦15,000", not "/day"); events with no date, time or venue on the card or its page | `storefront.go`; `count.go:28-35` | all | hurts |
| F10 | Food shows "Closed now" (the shop's hours) while it takes orders; no order for later | `storefrontView` | all | polish to hurts |
| F11 | No note for a dish ("no pepper") | Food | all | polish |
| F12 | A front's other blocks (text, photos, a second list) are never drawn | `storefront.go:445` | all | hurts |
| F13 | Front cards and pages never show the front's photo | `storefront.go:397-401` | all | polish |
| F14 | A front in a skin keeps the shop's words ("See the menu", "Today's plates" over canopies) | `kitchen/storefront.html` | kitchen and others | hurts |
| F15 | A front page can't reach the other fronts; its item's "Back to …" goes to the front | `serveFront` | all | polish |
| F16 | Front's own button drawn as secondary in plain looks; the hourly studio starts on an invalid time; a full class's waiting list is found only after a failed send | `clean/storefront.html:15`; `space.go:38-48`; `forms.go:607-611` | all | polish |
| F17 | Bookings: one service per booking, no photos for services, a page load per day tapped | `clean/booking.html` | all | polish to hurts |

### H. Desktop and tablet

Found 19 December 2026 at 1440, 1280, 1024 and 768 px, after the founder: "If you look at the fronts and pages, they are not good in desktop displays. They look distorted." The phone checks above were at 390 and 360 px only. Nothing scrolls sideways at any width; the faults are width, scale and alignment. (The business's own Pages, decision 0072, are not public pages: they are not in this plan.)

| # | Issue | Where | Looks | How bad |
|---|---|---|---|---|
| H1 | Every page is a phone column (608-640 px) in the middle of the screen, with about 400 px empty on each side, while some bars run full width; no desktop layout at all | `.page`, `.card`, `.masthead` at `max-width: 40rem` (`theme-clean.css:17,36`, `theme-bold.css:15`, `theme-editorial.css:20,40`); the only `@media` rules change the cover's height | clean, bold, editorial | broken |
| H2 | Item page: two columns inside 608 px (a 300 px photo, a 274 px text column), the title sized by the screen (68 px) so it breaks over 3-4 lines | `item-sheet.css:29-30` (two columns from 48rem inside the 40rem page), `:98` (`5.4vw`) | clean, bold, editorial | broken |
| H3 | Checkout: two columns inside 608 px (a 256 px form, inputs 224 px), names and labels wrapping | `item-sheet.css:138-141` | clean, bold, editorial | broken |
| H4 | The bag's summary falls below the items instead of beside them, edges not lined up | `item-sheet.css:119-127` (flex-wrap wider than the page) | clean, bold, editorial | poor |
| H5 | Bold: the tagline, the area and a status page's reference stick to the far left while everything else is centred | `theme-bold.css:33` (`.lede`), `:42` (`.facts`) override `:23` | bold | broken |
| H6 | Editorial: the order bar is a black band the whole screen wide, its words at the left edge and its arrow at the right | `theme-editorial.css:68` | editorial | broken |
| H7 | An empty tinted band 220-320 px tall across the top when the business has no cover photo; at 1440 x 900 it is all of editorial's first screen | `.cover` (`theme-clean.css:34,142`; `theme-editorial.css:38,135`) | clean, editorial | poor |
| H8 | Editorial lists the first item of each section with a 600 × 375 photo and the rest with 64 px thumbnails | `theme-editorial.css:55` (`.feature`) and `:58` (`.row-img`) | editorial | poor |
| H9 | Product grids fill the left half: 6 fixed columns of about 167 px, so 3 items take half a row and 1 takes a sixth; names wrap, + squashed, "Sold out" on two lines | `.kx-grid`, `.fx-grid` `repeat(6, 1fr)` (`theme-kitchen.css:73`, `theme-fashion.css:73`) | kitchen, fashion, salon | broken |
| H10 | Grocery stretches the last cards of a section: one item becomes a card the width of the page, with a 1060 × 240 strip of photo and a 1060 px Add | `theme-grocery.css:56` (`auto-fit` with `1fr`), `:58` | grocery | broken |
| H11 | The tagline is the giant headline (88-112 px, up to 7 lines): no product on the first screen at 1024, and the front's own name is a small panel lower down | `theme-kitchen.css:45`, `theme-salon.css:41`, `theme-fashion.css:103` | kitchen, salon, fashion | poor |
| H12 | Forms, Pay buttons and status pages stretched to 1080 px (inputs 1048 px, a 1080 px Send); the one-page form's stepper 900 px from its item's name | `.kx-narrow` and its copies at `max-width: 70rem` (`theme-kitchen.css:86`, salon, grocery, fashion); `.btn-block` | kitchen, fashion, salon, grocery | poor |
| H13 | The floating bar is phone-shaped on desktop: 608 px centred over a 1080 px grid (covering chips, names and prices), fashion's over its hero even with an empty bag, clean and bold over the first product's price | `.sticky` (`theme-clean.css:73`, `theme-kitchen.css:100`, `theme-grocery.css:104`, `theme-fashion.css:100`) | all | poor |
| H14 | Opening hours and "Where to find us" stretched across 1,000 px, each day 1,000 px from its hours; fashion's hours an unstyled table | `theme-clean.css:68-70`; none in `theme-fashion.css` | kitchen, salon, grocery, fashion | poor |
| H15 | The One product page's photo is a square of about 930 px, taller than the screen, the next one cut off; no product layout for desktop | `oneproduct.css:14`, `:30-33` | kitchen, fashion, salon, grocery | broken |
| H16 | Tablet portrait (768): the phone layout with a hero photo filling the first screen (728 × 728 to 728 × 910) and a 4,000-6,500 px page; nothing between 600 and 900 px | desktop rules start at 900 px (`theme-kitchen.css:71`, `theme-salon.css:66`, `theme-grocery.css:74`, `theme-fashion.css:71`) | kitchen, fashion, salon, grocery | poor |
| H17 | Edges not lined up: the header bar full width while the content is centred (clean, editorial); header and footer 72rem against 70rem content (fashion), 66rem against 70rem (salon); bold's tab line; kitchen's and salon's chips 16 px past the content's edge | `.bar` (`theme-clean.css:77`); `theme-fashion.css:32` against `:86`; `theme-salon.css:37` against `:82`; `.chips` (`theme-clean.css:52`) | all | polish |
| H18 | The booking's row of days runs past the column, cut off ("Sun 27 D…"), with no arrows for a mouse | `.days` (`theme-clean.css:120`) | clean, kitchen | polish |
| H19 | Grocery's fronts put search, the front's panel and categories above the business's hero | `grocery/storefront.html` | grocery | poor |
| H20 | Short pages end with the footer mid-screen | `body` | all | polish |

What holds up on desktop: the bag and checkout of kitchen and grocery (two columns, the summary beside), and the item pages of the four skins at 1024 and up (photo beside details); fashion's home is the closest to a real shop.

### W. The Taskiem web chat's shop

| # | Issue | Where | How bad |
|---|---|---|---|
| W1 | On an item's page, "Add to bag" says so only at the bottom of the page, out of sight; the bag's count is on the photo at the top | `web/src/pages/Shop.tsx` (`ShopItemView`) | hurts |
| W2 | No message on an add from the grid (the app says "… is in your bag · View bag") | `Shop.tsx` | polish |

## What works and stays

- The server prices every order from its own copy of the catalogue, never from the page, and holds hire and tickets atomically when sent: the new cart sends only items and quantities.
- The skins' bag page is a good base (thumbnails, each price, −/+, Remove, summary); the item page (large photo, size chips, running total on Add); the checkout's Change link; sold-out items marked on the grid; refused empty orders; a pressed Send disabled against a double tap; paying on the status page (Pay, bank transfer with its account and time left, refreshing by itself).
- No tracking: the only thing kept is the cart, in the browser (0077).

## The plan

Seven steps, each its own PR, in this order (the first is the founder's complaint).

**P1. The cart (A1-A14, W1, W2).** One cart for every look, kept in the page:
- + adds in place: the button becomes − n +, a short message "Puff-puff is in your bag · View bag", the count on the header's bag bumps, and the fixed bar at the foot shows "3 items · ₦12,500 · View bag" (not over the last card: the page leaves room for it).
- The cart opens in a drawer over the page (lines with photos, −/+, Remove, subtotal, delivery said, Checkout); closing it leaves the buyer where they were.
- Kept in the browser per business (decision 2), sent with checkout; an old link carrying a bag in its address fills the cart. Without JavaScript the page says to turn it on, or offers the business's WhatsApp (0077).
- Emptied once the order is sent (A9); back after sending says "Already sent: TK-…" with its link, not a second order (C7).
- The one-page form goes as the place + leads (decision 3); "Order now" opens the cart or the menu.
- The plain looks load the cart; each look styles its drawer and bar.
- The web chat's shop: the app's toast with View bag on every add (W1, W2).

*Built 19 December 2026* (`engine/publicweb/static/cart.js`, `cart.css`; `web/e2e/storefront-cart.spec.ts` in every look). Two differences from the above:
- Without JavaScript nothing needs saying: + is a small form that opens the bag's own page with the item in it, so the page still sells.
- One cart across the shop and its Food and Shop fronts, sent as one order (decision 2), is not in it. Each order form (the shop's, each front's) has its own cart in the browser. One order across fronts needs the order engine to price, check stock and daily limits against more than one list per order (`storefront/orders.go` `checkPrices` reads one list for an action), so it is a step of its own, **P1b**, before P6.

**P2. Every look on every screen (H1-H20).** A layout for phones, tablets and desktops in every look:
- a content width of about 1,200-1,280 px on desktop for the home and item pages, header, content and footer on the same edges; clean, bold and editorial given desktop designs, not only a wider column;
- product grids that fill the row with cards of one size: about 4 across from 1,280 px, 3 at 1,024, 2-3 at 768 (`auto-fill`, never a stretched last card);
- the business's name as the heading, the tagline as a line under it, sizes capped, so products show on the first screen;
- the item page in two columns sized by its own container (the title by the column, not the screen); the One product page the same;
- the bag and checkout side by side in every look, the summary staying in view as the page scrolls;
- forms and status pages at a reading width (about 560-640 px), never stretched;
- on desktop the cart in the header (P1's drawer from the side), no floating bar; on phones the bar never over content;
- a step for tablets (768-1,024 px);
- each look's own fixes (H5-H8, H14, H17-H20).

*Built 19 December 2026.* Pages with an item, a bag or checkout, and the One product page, are 76rem wide with two columns from 768 px (1,024 px for checkout and One product); forms and order pages keep 40rem; the footer stays at the foot. Clean: the header a band, products a grid of cards. Bold: the hero across the page. Editorial: a two-column menu with a photo to every item. The shop looks: the name (or the front's) as the heading, grids of one card size, a tablet step, the details side by side. On a desktop the cart is a button at the top and the bar is gone. The stylesheets a page loads are budgeted at 48 KB (about 10 KB compressed). Two choices: the booking's days wrap onto a second line on a wider screen rather than scroll with arrows (H18); grocery keeps its search and aisles above its banner on the home page as its design has them, and on a front the banner names the front (H19).

**P3. Checkout (C1-C9).** One short page: the cart's summary on top with photos and Change; Pickup or Delivery chosen first, and only the fields it needs; the area picked from the business's areas with its fee added (decision 5); the total with delivery; the right words per look and kind; "too fast" said kindly ("Just a moment, then send again"), never as an error in the details.

*Built 19 December 2026.* Checkout leads with the summary (photos, Change); on a phone the total and the button come again at the foot, on a wide screen they stay in the summary beside the details. Pickup or Delivery is chosen first and only the fields it needs show (a script puts the others away; without one every field shows, as before). The area's fee is added to the total ("Total: ₦38,000 with ₦1,000 delivery"); where the business set no areas, "Delivery fee: confirmed by {business}". A send in the first seconds waits a moment and goes by itself; if the server still finds it too soon, "Just a moment, then send again" is a note, not an error. The one-page form has the item's photo on each line, its choice on a row of its own, and a paid choice counted in the total. Words: bold's checkout and bag say what the step is for; paid tickets and classes say "Continue to pay", not "Send"; fashion says "pay securely" only where the order is paid online; the WhatsApp line no longer promises a confirmation. C7 (back after sending) came with P1. Not changed: salon's words for a bag ("booking") stay its look's choice.

**P4. The grid and the item page (B1-B13).** The photo opens the item; a fixed Add bar with −/+ on the item page; the price right on load and following the option, the option's price on its chip; "Choose" on items with sizes; a sold-out page with others like it; products higher on the page; the floating bar never over content, never wrapping; 44 px targets; each look's fixes (bold's white quantity, editorial's bag, the empty bag's button).

*Built 19 December 2026.* The photo opens the item in every look. On a phone the item page's −/+ and Add are fixed at the foot of the screen; a choice says what it adds ("Large +₦5,000"), and the price and Add's sum are right on load and follow the choice. An item with choices says "Choose" on its card. An item that cannot be ordered offers four others (its section's first) and a link back to its section. The bar shows only with something in the cart, and never wraps. Back to the shop by a link returns to where the buyer was. Products start higher on a phone (the header's forms two to a row, the shop looks' pictures shorter). Tap targets 44 px. The empty bag's button readable; editorial's summary square. Found on the way: the shop looks faded a whole unavailable card below readable contrast (now only its photo); salon's photo did not open its item. The page budgets are now counted as sent (gzip): stylesheets 14 KB a page, the basket's scripts 10 KB, a page's scripts 14 KB (0077).

**P5. After the order (D1-D5).** The status page as a receipt: items with photos and quantities, subtotal, delivery and total, pickup place or delivery address, what happens next, Pay, WhatsApp and Call the business, Back to the shop; words per kind (tickets with their codes, hire with its dates and return, a deposit said as one); hire and spaces cancel and move where bookings can; the question's confirmation with a copy and when to expect a reply.

*Built 19 December 2026.* An order's page is a receipt: its lines with photos, quantities, choices and amounts; the subtotal, delivery (the fee, "Free", or "Confirmed by {business}") and total; pickup from a place with its address, or delivery to the area; then WhatsApp and Call the business, and Back to the shop (the front it was ordered from, which the page's back goes to as well). Read by `taskiem_public_order_receipt` (migration 01529), by the reference and its key only, as the status is. Nothing of the customer is shown, the delivery address included: the link may be passed on. A deposit is said as one, with the rest ("Pay ₦15,000 deposit"; "The rest, ₦15,000 of ₦30,000, is paid when it is ready"). A quote is paid as a quote. A question's page says how the reply comes and to keep the page. Moved to P6, with the fronts: tickets' codes, hire's dates and return day, and cancelling or moving a hire or a space. Known: while an order is still being sent its page refreshes itself every 3 seconds (older than this plan), which axe counts against it.

**P6. Fronts (F1-F16).** Every front can be bought from in every look (F1-F4); hire, tickets, spaces and classes take several items at once (F5), with delivery for hire (F6), a running total (F7), what is free shown before sending (F8), units, dates and venues (F9); a front's own words, photo, blocks and links to the others (F12-F15); Food's own hours (F10); the small ones (F16). Bookings (F17) in the same step: several services in one visit, photos.

*P6a built 19 December 2026* (P6 is built in parts: a, fronts that sell; b, several items per hire, ticket, space and class order with F5-F8; c, one order across the shop and its Food and Shop fronts, P1b; d, bookings F17, Food's hours F10, and P5's tickets, hire dates and changes). A front of hire, spaces, tickets, classes or quotes leads to its own form in every look: a button in the header and on each card ("Hire", "Book", "Get tickets", "Ask for a price"), its item pages offer it instead of "Orders are not open", and the form opens with the item chosen. Prices say what they are for ("a day", "an hour", "a ticket", "a place"); events and classes their day, time and venue. A front's page says what it lists in its own words in the skins ("See what we hire", "For hire"), lists the other fronts and draws its form's button as the main one. The hourly studio offers only times that fit its fewest hours. Not drawn: a front's text and photo blocks and its own photo (F12, F13), since nothing in the app makes them yet; a full class's waiting list before sending moves to P6b with what is free (F8).

*P6b built 20 December 2026.* Hire, tickets and classes take several items in one order: each item of the list is a line with its photo, price, − and + (100 chairs and 2 canopies is one hire; 2 Regular and 1 VIP is one ticket order). A hire has one set of days for all its lines. A space is still one per booking. The order is claimed all or nothing: every line is checked under the list's lock, and if one is short the whole order is refused, nothing is held, and the buyer is told which line and how many are free ("Canopy: only 1 is free for those days. Choose fewer, or other days."). Claims are now a row per line, keyed by the order and the item (migration 01531, `taskiem_public_claim_lines`); a booking's hold is still one row. A hire is picked up or delivered like an order (F6): the owner turns on delivery and its areas for the hire form in Storefront forms, and the buyer chooses an area and gives an address, with the area's fee added to the total and to the deposit. The total runs as quantities and days change ("Total: ₦47,700 for 3 days"; before the days, the price a day) (F7). What is free is shown before sending (F8): seats or places left on each event and class; on a hire, once its days are chosen, how many of each item are free for them, asked of the page as the days change; a full class shows Full and "Join the waiting list", which opens that class's waiting list (nothing paid). The business sees every line (the order is named by all its items, "Canopy, Chairs"; the run's summary is "10 × Chairs, 2 × Canopy, …" with each line in `items`); payment, deposit and refunds cover the whole order; each ticket is for its own line's event, at the door and in the counts. A waiting list is for one class.

*P6c built 20 December 2026* (decided 20 December 2026: one order across the fronts, not one payment split into an order per front). Where the home page's order form takes a basket of every row (not one product, packages or chosen rows), a Food or Shop front's + puts its item in the shop's one bag, shared on every page; its bag link, its item pages and its own order address lead to the shop's, and one checkout sends one order with one delivery fee and one payment, under the shop's pickup, delivery, areas and deposit. A front's item is keyed "front:id" (two lists may share ids); the order's line keeps its front (`front` on each line), so the order engine prices it from that front's own list, a line of a front no longer open is gone as a sold-out item is, and only lines from the catalogue's own table take stock. Taking an item off an order names it by that key. Without the shop's order form open, a front still sells on its own, as before.

*P6d, first three parts built 20 December 2026.* An order's page says what it holds: a hire's days, how many are hired and the day it is due back; a space's times or days; when each event or class starts; and a paid ticket order's codes, a seat each, with its event and whether it was let in (the receipt's read gives its times and codes, migration 01532; an ended ticket order shows none). A hire or a space can be cancelled from its page until it starts (one paid is owed a refund), and moved to other days while the business has not yet answered it: the same length, so the same price, every line claimed again for the new days, all or none (migration 01533); a space by the hour keeps its hours on another day. Once accepted, it is changed by asking the business, since a move then would restart its workflow. The owner is told as for a booking, and a moved hire starts a new run. A Food front may have opening hours of its own (set on its page in Storefront fronts): its page is open and closed by them, and while it is closed its order form says orders sent now are made when it opens ("today at 11:00", "tomorrow", "on Monday"). Not built: choosing a time for later, and Food's hours inside the shop's one order (P6c). Bookings (F17) followed the same day:

*P6d finished 20 December 2026: bookings (F17).* A booking may take several services in one visit, back to back (decided 20 December 2026; another day is another booking). The customer ticks one or more services, each with its photo; the visit is one block of time, its services' lengths and the gaps between them together, taken by one customer at a time, offered only where it fits whole; its price is theirs together, each a line of the booking, and checked again before the run (a service gone stops the visit). It is held, moved and cancelled as one, so the booking's changes and the owner's work as before. Days are chosen without a page load (the times are fetched and put in place; without a script, the links still work), and the booking's page offers "Book another time", the form filled with the customer's name and phone kept in that browser only, never in the link.

*P7 built 21 December 2026.* A group of choices can take any number, up to a most, or none ("any" and "most" in the options cell), for any product with choices, not only food; a group of one still takes one, its first picked. The item page and the one-page form show such a group as ticks, the rest turned off once its most is reached, each extra added to the price; the cart carries them to checkout, and the price check holds to them. A line may take the buyer's note ("no pepper", "write Happy birthday Tolu"), up to 80 characters, where its front takes one: a Food front unless turned off, the shop and a Shop front when turned on ("Notes on items" in Storefront fronts); it is asked on the item page and on each line of the bag, shown at checkout, and reaches the order's line and the run's summary. On the web, a front item's form edits its choices (groups of one, any, or up to a number, each choice with what it adds), and new Shop fronts' tables have an options column. In the app, the menu's Other pages opens the storefront's pages with a list, each page's items (shown or hidden at once, with Undo; Notes on items for a Food or Shop page) and an item's own page with the same choices (`chat/front_items_page.dart`). The shop's own products take choices too (21 December 2026): set on a product from the web's and the app's product form (`PATCH /v1/stock/items/{id}` `options`), the products table gets an options column the first time (as categories do); a product in sizes and colours keeps them on each size, priced from its product's row. They are picked wherever the shop's products are ordered: the customer's shop in the Taskiem app and in the web chat (on the item's page, each group of one its first, extras up to their most, the same dish with other choices its own line; an order line names its picks, `orders` `lines[].options`), and staff's New order in the app and a customer's order card on the web (`PUT /v1/order-drafts/{id}` `add` with `options`, and `options` to change them; a line with none picked is priced as the shop takes it). Shared baskets cannot hold choices yet: such a dish is not offered there. *Reviewed 21 December 2026, and fixed:* choices are a product's, never a size's (setting them on a size is refused, and the stock list shows a size its product's); a change refused for another reason adds no column; a column named options of another type is said (409), not a 500; a viewer of the app's product form sees its choices; the web chat form's editor is in the chat's look. *Reviewed 21 December 2026, and fixed:* a Food or Shop front's settings (Notes on items, a Food front's hours) were saved but read back as none, so neither reached the pages; two groups of one name are refused, and told apart when the table has them ("Size 2"), since a line is priced again by its groups' names; a choices column of text takes them as JSON text; a note follows its line to the shop's form from a front, and to a size's line without a script; a refusal names a group only when it has too many; the item page's price falls back when extras are taken off; a note too long or with hidden characters stays in its box with what to fix; the drawer shows each line's note; the one-page form asks a note per line; the note shows on the business's order (web and app, with the line's choices), its approval card and chat card, the invoice made from it, the buyer's order and the receipt; in the app, Undo after leaving the page, an item's switch waits for its save, the home page's Notes on items, and an item's photos.

*P1 to P7 reviewed again, 21 December 2026, and fixed.* Sent lines are never put back in the cart from the bag page either, and a bag left with nothing clears the cart; one order holds to an item's stock once when the shop and a Shop front of its own table both offer it; a class is "full" only when none is free, and the server takes a waiting list only for a full class; a hire, space or booking cancelled by its customer after part of it was paid is owed back, with words of the customer's own cancel and no days held; a hire's free count is the most out at once, not every overlapping hire added up (`taskiem_claims_peak`); "00" is none; a hire, ticket or class order takes up to 30 lines, said before sending; a card number in a note is cleared; the note is off the shareable receipt; a sized product of a joined front orders through the shop's form with or without a script; a front's lines are gone once it no longer joins the shop's order; a Food front's own hours need a day open; on the web a Space, Tickets, Class or Quote form keeps its payment and options when saved, Notes on items keeps hours typed and not saved, the choices editor names each group; Bold's ticket codes read on dark; focus stays where it was in the cart.

**P7. Extras that take several or none (decision 6, F11).** Option groups of "choose any" with a most, on the product forms in the app and on the web, and on the pages; a note per dish.

Each step: tests in `engine/publicweb` for what the server answers, a browser test per look for the flow (add three items without leaving the page, checkout, the receipt), screenshots of every look at 360, 390, 768, 1,024 and 1,440 px looked at before the PR, and the sample shop of `preview_test.go` given photos, sizes and extras so the previews show what a real shop does.

## Not in this plan

- Payment providers, and how money is matched: unchanged.
- The business's side (the Orders tab, the app's and the web's product forms) except where P7 needs them.
