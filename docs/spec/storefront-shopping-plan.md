# Shopping on a business's pages: build plan

The founder, 19 December 2026: "The storefront pages and fronts don't behave like a real e-commerce application. When a user taps on the + button, instead of adding to cart like a real e-commerce store, it just opens up another page that has a list of other products. Store fronts and pages should work as e-commerce platforms." Raised from a real shop on a phone (Gee Global Nuts, bold look): + opened the long order form, the order form showed grey squares instead of photos, the floating "Ready to order?" bar sat over the products, and "Order now" wrapped onto two lines.

Agreed 19 December 2026 (all six decisions below); open for the founder's additions before anything is built. It replaces item 1 of [app-finishing-touches.md](app-finishing-touches.md) (no feedback when adding to the cart), which is one of the issues below (W1).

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
6. **Extras that can be several or none** ("add Plantain and Egg", or nothing) need option groups that take any number of choices. Today a group is one choice, the first pre-picked (`storefront/options.go`, `forms.go:248-263`). It changes the catalogue's shape, the app's and the web's product forms. Decided 19 December 2026, in its own later step (P6).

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

Six steps, each its own PR, in this order (the first is the founder's complaint).

**P1. The cart (A1-A14, W1, W2).** One cart for every look, kept in the page:
- + adds in place: the button becomes − n +, a short message "Puff-puff is in your bag · View bag", the count on the header's bag bumps, and the fixed bar at the foot shows "3 items · ₦12,500 · View bag" (not over the last card: the page leaves room for it).
- The cart opens in a drawer over the page (lines with photos, −/+, Remove, subtotal, delivery said, Checkout); closing it leaves the buyer where they were.
- Kept in the browser per business (decision 2), sent with checkout; an old link carrying a bag in its address fills the cart. Without JavaScript the page says to turn it on, or offers the business's WhatsApp (0077).
- Emptied once the order is sent (A9); back after sending says "Already sent: TK-…" with its link, not a second order (C7).
- The one-page form goes as the place + leads (decision 3); "Order now" opens the cart or the menu.
- The plain looks load the cart; each look styles its drawer and bar.
- The web chat's shop: the app's toast with View bag on every add (W1, W2).

**P2. Checkout (C1-C9).** One short page: the cart's summary on top with photos and Change; Pickup or Delivery chosen first, and only the fields it needs; the area picked from the business's areas with its fee added (decision 5); the total with delivery; the right words per look and kind; "too fast" said kindly ("Just a moment, then send again"), never as an error in the details.

**P3. The grid and the item page (B1-B13).** The photo opens the item; a fixed Add bar with −/+ on the item page; the price right on load and following the option, the option's price on its chip; "Choose" on items with sizes; a sold-out page with others like it; products higher on the page; the floating bar never over content, never wrapping; 44 px targets; each look's fixes (bold's white quantity, editorial's bag, the empty bag's button).

**P4. After the order (D1-D5).** The status page as a receipt: items with photos and quantities, subtotal, delivery and total, pickup place or delivery address, what happens next, Pay, WhatsApp and Call the business, Back to the shop; words per kind (tickets with their codes, hire with its dates and return, a deposit said as one); hire and spaces cancel and move where bookings can; the question's confirmation with a copy and when to expect a reply.

**P5. Fronts (F1-F16).** Every front can be bought from in every look (F1-F4); hire, tickets, spaces and classes take several items at once (F5), with delivery for hire (F6), a running total (F7), what is free shown before sending (F8), units, dates and venues (F9); a front's own words, photo, blocks and links to the others (F12-F15); Food's own hours (F10); the small ones (F16). Bookings (F17) in the same step: several services in one visit, photos.

**P6. Extras that take several or none (decision 6, F11).** Option groups of "choose any" with a most, on the product forms in the app and on the web, and on the pages; a note per dish.

Each step: tests in `engine/publicweb` for what the server answers, a browser test per look for the flow (add three items without leaving the page, checkout, the receipt), screenshots of every look at 390 and 360 px looked at before the PR, and the sample shop of `preview_test.go` given photos, sizes and extras so the previews show what a real shop does.

## Not in this plan

- Payment providers, and how money is matched: unchanged.
- The business's side (the Orders tab, the app's and the web's product forms) except where P6 needs them.
