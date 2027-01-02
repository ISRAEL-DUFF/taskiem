# The phone app: how its screens are built

The app has its own look: **calm, as WhatsApp's** (settled with the
founder on 1 December 2026, done on every page by 2 December). It is
written up at the top of `docs/spec/mobile-app-look.md` ("The look"); the
sections further down say what each area holds and how it behaves, and
where they name an older look (Direction B) the top wins. Every screen away
from the web-matched chat is built in it:

- white pages (near-black in the dark), no cards: rows flat on the page, a
  hairline under the words;
- grey line icons, never coloured squares; a face with no photo its
  initials on its own colour, as WhatsApp's (`TkFace`, `ChatAvatar`,
  `tkFaceTint`), never typed in;
- small grey section labels in sentence case, never capitals;
- one green accent (pine in the light, lime in the dark); red only for
  danger; other colours only in charts, status pills, the phone
  networks' marks (`NetworkMark`), the buttons of a chat's Attach sheet
  (`TkGridColour`, 11 December 2026) and a Smarto's tiles (`TkFactTile`,
  26 December 2026);
- Inter only; titles 20 (a page) or 22 (a tab); section names 17; rows 16 with a 13.5 grey
  line; figures 30 at most, and only where the figure is the page's point;
- the head one row: the back arrow, the title, plain grey icons;
- premium (8 December 2026): one short line under a row, never cut with
  "…"; no explaining lines; figures that belong together as
  tiles (`TkStatTiles`); places to go with no line as an icon grid
  (`TkTiles`) ("Premium: fewer words");
- simple pages: one figure on top, every other figure a row, one filled
  button (`TkCta`), other actions green words (`TkTextButton`), states as
  words (colour only when there is something to do), no chevrons, and
  **nothing a page shows left out** ("Simple pages");
- large figures: a summary row short only when it does not fit
  (`amountKobo:` + `summary: true`), a record always whole
  (`amountKobo:`), never a money figure cut with "…" ("Large figures").

A screen that works but looks like the old app (a paragraph under the
title, full-width grey buttons, cards of long wrapped lines, coloured
squares, capitals over a figure, a big bold title) is **not done**.
`test/calm_test.dart` fails on the commonest slips.

To build or change a screen, use the `mobile-screen` skill
(`.claude/skills/mobile-screen/`): it has the steps and the scripts to
render and compare.

**The open look (23 December 2026) is replacing calm, screen by screen**
(`docs/spec/mobile-app-look.md`, "The open look"). Today, the Wallet,
Orders, a shop, the business's Chats, one order, Transactions, one
transaction, Money, Add money, Send, buying airtime and bills, Bills to pay,
a bill, the ways to pay and the transfer sheet, Withdraw, the PIN's sheet and
the bottom bar are in it, and the You side's own pages (Chats, Wallet, Daily
limit, Orders, Discover and all it opens, Settings), and money owed and sales
(Invoices and one invoice with their sheets, To match, Debtors with its
sheets, a chat's Sales, one sale, the statement, a receipt, a credit note, a
recorded sale), and products, stock, bookings and suppliers with all their
pages and sheets (a tool's form in the chat's tools sheet too: `_openForms`,
`chat/tool_sheet.dart`), and everything under School (the tab, Debtors, a
student, money, clearance, the gate, the close, terms and fees, results and
their set-up, scores read aloud, a reminder said by voice), and Payroll, Team
and Tasks with all their pages and sheets (`PayrollChatCard` and the other
payroll cards in a chat stay the chat's), and a business's Settings with what
it opens (Notifications, App lock, WhatsApp, Telegram, Slack, Passkeys, Your
phones, the PIN, the fingerprint, Change number, a way to sign in, Customer
chats, Discover, Ratings), and Voice (its settings, the list, a voice note,
notes, the listening sheets, typing by voice), and Saved things on both sides
with all their sheets (saving from a chat too; `SavedCardView` and
`AddToSavedNote` stay the chat's), Saved addresses, and Orders settings (Places,
one place, Staff by place, moving an order) and Money's settings (Labels, Money
not for an invoice, Your accountant), and the pages behind You's Settings
(Notifications, Privacy, Privacy with people, Blocked people, Your standing, Your
contacts, Your link, A copy of your data, Delete your account), Archived, New chat, someone's link,
joining a group, From your contacts, Message requests, and Orders from linked
businesses with their sheets and terms, and the Chats side's own pages (New
group, a group's info with its sheets, its link and its media, searching
messages, Starred, a business's chat's search and its calendar, Contact info,
reporting someone, what to send and choosing it, a shared card opened, Your
share, Bank account for shares, Forward to, Send a place, Scan a QR code, and
Order together with its pages; what is drawn inside a conversation stays the
chat's), and the business's Payments (what others may pay), Spending by label,
Riders and Pay riders with their sheets, Who is it for and New order, Left
without ordering, a business's page from Find a business, and Paid to your bank
with a payout, a terminal's day and one sale, and Pages with one page, Page
starters, Tables, Ready-made tools, a tool's sheets and its full list, a
business's tools in a customer's chat, To fill in and signing, and Find a
business, and since 25 December the last pages too (the way in, the lock,
switching, search, the sales desk, paying several people and by voice, ordering
and booking from a chat, a business's page in Explore, Leaks, Cash and expenses,
the statement, Fees, matching, the Orders list and its sheets, and the sheets
opened from a chat), and since 26 December the small pop-ups (message info,
forwarding, blocking, asking to link, confirming a change, downloads, a page's
help, sorting, choosing a rider, the order card's choices, a business not linked),
and Asks to link with the other rows of businesses not linked yet (`LinkSection`).
Still on `showTkModal` (`kit/modal.dart`): Linked businesses, How orders are
offered, and a delivery that needs its photo (all left as they are on purpose). **So a new page or sheet is built in it.** What stays as it
was, on purpose: what is drawn inside a conversation (its cards,
the Tools tray, the tables tool in it), Linked businesses
(`links_screen.dart`), the deliveries pages (`deliveries_tab.dart`), a shop with
its photos and an item's page (`shop.dart`, `business_shop.dart`), the morning
summary card. It is: no cards at all, large DM Sans titles
and counts (`tkOpenType`), the green edge to edge on a money page (`TkScreen(hero:)`, `TkPageScreen(hero:)`), filters as
words over a line. A `TkOpen` (`lib/kit/open.dart`) above a screen puts it
in force and the kit draws itself so; on those, its rules win over the calm
ones here. Do not put a page in it, or take one out, unless asked; a
kit part changed must be looked at in both.

## Before you write a screen

1. Read the part of `docs/spec/mobile-app-look.md` for that area (Settings,
   signing in, sheets and chats, the school…), and the screen's row in
   `docs/spec/app-screens-to-redesign.md`.
2. Find the closest screen that is already in the new look and copy its
   structure. Good models:
   - a page of rows: `lib/screens/you.dart` (`YouSettingsScreen`), `lib/screens/signed_in.dart`;
   - a form page: `lib/screens/you.dart` (`ChangeNumberScreen`), `lib/screens/start_something.dart`;
   - a sheet with a form: the report sheet in `lib/chat/my_chat.dart`;
   - a list with filters: `lib/chat/discover.dart`, `lib/chat/your_orders.dart`;
   - signing in: `lib/screens/welcome.dart`, `lib/screens/second_proof.dart`.
3. Build from kit parts; never from raw `Container`s, `Column`s of `Text`s
   and colours typed in by hand.

## The parts to build with

| For | Use |
| --- | --- |
| A page | `TkPageScreen(title:, backLabel: 'Back to X', children:)`: the head is one row, the title at 20 (`titleSize` is kept for old callers and draws nothing more). A tab: `TkScreen`. |
| A group of rows | `TkSection(title:, children: [TkListRow(...)])` |
| One row | `TkListRow(title:, sub:, icon: 'b-…', square: look.x, onTap:)` (calm: drawn as a grey line icon; `square:` only says it is a place to go); `trailing:` for a switch or button, `chevron: false, trailing: TkTick(on)` for a choice with a tick (never `TkRadio`); `danger: true` for Sign out or Delete; `accent: true` for a row that adds what is missing (Add your delivery address), its words and icon in the accent; `merge: false` when `trailing:` holds controls of their own (a `TkStepper`'s − and +), each then heard and pressed on its own; `under:` for more whole lines in the row's one label (a rating's words, its items' stars) and `foot:` for an action of its own under the words (a rating's Report, `chat/ratings_page.dart`) |
| The card at the top | `TkTopCard` (flat in the calm look); `TkPineCard` for the page's one green card (Today's money in); `MyPhotoCard` for the person (WhatsApp's profile row) |
| Fields | `TkFormGroup(title:, children: [TkKitField(label:, child:)])` |
| A field's box (any box typed in or chosen: `TkTextBox`, `TkField`, `TkMoneyField`, `TkStepper`, `TkSearchBox`, `TkPickBox`, `CodeBoxes`, a search of its own) | `tkFieldBox(context, radius:)` and `tkFieldHint(context, style)` (`kit/kit.dart`): drawn as the Chats search box, the `soft` fill, no outline, nothing on focus but the caret, the hint muted; never `t.ring`, `t.fieldFocus` or a border (`test/calm_test.dart`). A password or secret box (`TkField(obscure: true)`, a one-line `TkTextBox(secret: true)`, `secretWhat:` "key" for a key) has a grey eye at its end by itself (`TkSecretEye`): "Show password" reads it in clear, the eye then struck through, "Hide password" hides it; 48 px, the caret, the words and the autofill kept, hidden again each time the screen opens. A PIN (`CodeBoxes(obscure: true)`) has none: it stays hidden |
| A long box (a comment, a note, a description, a reason) | `TkTextBox(lines: 3…)` or `max: 200…`: it gets the microphone for typing by voice by itself (`voice/voice_type.dart`, docs/spec/voice.md §31); `voice: false` for a reply composer or anything not words; `autofocus: true` for a box opened to type in (the next student's, as Head's comments' Next). Words typed by voice go in whole, past the limit: the box tells its page's boxes (`TkBoxes`, `kit/boxes.dart`) it is over, or listening, and the page's Save waits on them by itself (next row) |
| A page's Save, with long boxes on the page | `TkCta`, `TkFormSheet`'s button and a `primary:` `TkButton` or `TkSmallButton` wait by themselves while any box on the page or sheet is over its limit, and finish a box's listening first (its words go in) before they save; `TkCta(waits: false)` for a button that saves nothing typed. Any other Save (a danger `TkSmallButton`, a plain `TkButton`, Next in words) is wrapped: `TkBoxesWait(onTap:, builder: (go) => …)`; a page that moves on without a button (Next opening the next box) awaits `TkBoxes.of(context).settle()` first. One box listens at a time (`VoiceTyping.active`). `test/boxes_wait_list_test.dart` walks every long box and fails on a Save that would not wait |
| A code | `CodeBoxes` (from `screens/sign_in.dart`), inside a `TkFormGroup` |
| A code the test server answered (staging's test mode, `sent_via: test`) | `TestCodeCallout(code:, onFill:)` above the code boxes; `sentWords`/`sentToWords` for where a code went (`screens/test_code.dart`, `app/phone.dart`) |
| A field chosen, not typed (a bank, a class, a date) | `TkKitField(field: false, child: TkPickBox(label:, shown:, onTap:))`, opening `pickOneOf` or a date |
| A time of day, or a due day with a time | `TkTimeWheel(value: 'HH:MM', onChanged:)` (`kit/time_wheel.dart`): the hour, the quarters and am or pm on soft wheels, each a slider to a screen reader; `clockWords` for its words ("5:00 pm"). `pickDue(context, on:, at:)` (`chat/due_when.dart`) is the sheet "When is it due?", `pickClock` the time alone; `dueShort`, `dueLong` and `atClock` for a due day's words, `duePast` for whether it is late. The time is always optional: none is the end of the day |
| The page's main button | `TkCta(label:)`; `danger: true` to delete |
| Two buttons side by side | `TkButtonRow([...])` |
| A small button in a row or under a list | `TkSmallButton` (`primary:` / `danger:`); on a simple page, an action in words: `TkTextButton` (`danger: true` for Remove, Unlink, Withdraw; `quiet: true` for an answer that is not the way forward, a form's Can't; `lines: 2…` for one alone on its line, so large text wraps it rather than cut it) |
| A money figure in a row | `TkListRow(amountKobo:)` for a record (always whole), `+ summary: true` for a total (short when it does not fit); never `amount: naira(…)` with an ellipsis |
| Shortcuts (Today's four and More) | `TkTiles`, or `MenuCard(shortcuts: true, tiles: 4)` for the topics |
| A figure with its label | `TkEyebrow` (the small grey label) over `tkFigure(context)` (28; 30 at most) |
| Figures that belong together (Today's, In this period, a class's Top and Lowest) | `TkStatTiles([(label:, ink:, value:, line:)], onTaps:)` (`kit/look.dart`): soft tiles two across (three for three), the figure red when owed or failed, amber for the tiles in `warn:` (a sales list's Still owed), one short line each |
| A third fact on a row (a place, a count of entries, Fill in) | `TkListRow(amountSub:)` under the row's figure; `amountSubColor: look.accent` when it is the action the row's tap does. Never a line cut with "…" (docs/spec/mobile-app-look.md, "Premium") |
| Words someone said (a voice note's) under what it became | `TkListRow(sub: '“…”', subFade: true)`: one line that fades at its end, never "…", whole on the row's own page; the time at the row's end with `trailing: TkRowEnd(time, under:, action:)` (who said it when not the person, "Said 4 times", or the tap's action in the accent). As the Voice page (`voice/voice_list.dart`) |
| A list of many of the business's things to find, switch or pick (its products) | As Products (`chat/products_page.dart`): `TkPageScreen(under:)` with `TkSearchBox` and `TkChips` (a Category chip opening `pickOneOf`), the rows in their categories as `TkSection`s with counts, a photo in `leading:` (`ProductPhoto`), 60 drawn then Show more; a switch on each row saved at once with Undo in the toast; a pick opening its sheet with the figure now (`PriceSheet`). A menu row about them opens this page (`openActionInApp`, which also opens Record a sale, the handover and any `Page` the app has), never a form of chips or a link in words |
| One order, item, rider or booking to act on (Refund an order, Correct a count, Give to a rider, Cancel a booking) | As Refund an order (`chat/order_pickers.dart`): the list to pick from (`TkPageScreen(under: TkSearchBox)`, faces, the money at the end), then a `TkFormSheet` that shows the thing picked (who, the figure now with `tkFigure`, what it holds) and one button saying what it does ("Refund ₦12,500 to Chidi", "Change to 44 cartons"; `danger: true` for Cancel). Opened from the menus by `openActionInApp`; never the generic `ActionFormSheet` with a row of chips |
| Choosing several from a list (riders, chats to send to) | A round tick at each row's end (`TkRoundTick(on)`, as WhatsApp's), never `TkCheckbox` or `TkRadio`; chats to send to: `ChatPickView` (`chat/chat_pick.dart`; `hint:`, `face:` for a business's logo, `wrong:` over Send, `busy:`) |
| Picking one thing on a chat's card (an item, an area, a shop) | `showTkPaperPick(context, title:, over:, choices:, value:)` (`kit/paper_sheet.dart`): a slip, each name and its price on dots, the chosen one ticked |
| What a page is for, from its ⋯ | `TkPageScreen`'s own "About this page" (`showAboutPage`, `kit/page.dart`) |
| A link | `TkLink(label:, bold: true)` |
| A note, a warning, a locked thing | `TkCallout(leading:, title:, sub:, color:)` |
| Filters | `TkChips` (`off:` for ones that cannot be chosen) for a few short ones; a long list (categories) is `TkFilterBar` + `pickFilters` (`kit/filters.dart`): several at once, chips with ✕, Clear |
| Businesses to find (Discover on You, Find a business) | `chat/find_look.dart`: `FindPage` (the head one row, `FindSearch` fixed under it with the area inside past a thin line, `clears:` a cross once typed), then `FindChips` (the categories in words over a line, Clear and Filters under them), a `FindSectionHead` (`count:`, `sub:` under it) and `FindCarousel` of `FindCard`s (Near you, or the first section), the rest as `FindRows`, each business once (`findOnce`), `FindEmpty` (`mark:` its icon on a round), `FindFoot`; only for pages in the open look; each screen gives its own `FindBiz` (its data and its action: Chat, Connect); the page's quiet actions under ⋯ with `FindPage(menu:)` |
| Where a find page looks (Find a business's area chip) | `pickFindArea(context, now:, own:, recent:, busy:)` (`chat/find_look.dart`, `FindAreaSheet`): "Find businesses in", a search box over the areas, Near my business, Anywhere in Nigeria, Recent, Busy areas with counts, the one on ticked; answers a `FindWhere` (near, anywhere, an area). The chip says "Looking in <area>. Change where to look" and never opens a settings page (docs/spec/mobile-app-look.md, "Where to look") |
| A product or a service for sale (the market: Discover, Find a business) | `TkProductCard` / `TkServiceCard` (`kit/market.dart`) on a `TkMarketTile` (`marketTile(entry)` in `chat/market.dart` fills it): the square photo or a soft tile with the first letter (`TkItemPhoto`), Few left and a service's length on it, the name in two lines, a line that fades (or the free time in the accent), the price whole ("Price on request" without one), stars only from 3 ratings (`TkRatingLine`), the business with its shield · how far; one label to a screen reader |
| Products or services in a row, or two across | `TkMarketRail(label:, tiles:, service:)` under a `FindSectionHead` with See all (`marketRow` in `chat/market.dart`); `TkProductGrid(label:, tiles:, service:)` on a category's page, 20 then Show more (`TkSmallButton`) |
| A switch between a page's lists (Products, Services, Businesses), or two ways (Pickup, Delivery) | `TkSegments(label:, segments:, on:, onPick:)` (`kit/market.dart`): a soft track, the one chosen a raised pill; `icons:` (by value) a grey icon before each one's words, in the accent on the one chosen (a business's order: Pickup's bag, Delivery's bike, `chat/order_sheet.dart`) |
| Pickup or delivery in a checkout (a business's order review, a person's Check your order, ordering together) | `chat/checkout_look.dart`: `CheckoutWays` (Pickup \| Delivery, the bag and the bike), `CheckoutLabel`, `CheckoutPlaces` (rows with `TkRoundTick`, the line `checkoutPlaceLine`: address · open now), `CheckoutPickupAt` (one place: said, not chosen; no address: that they say it in the chat), `CheckoutAddressCard` (a plain row, Change in green) or `CheckoutAddAddress` (the green row), `CheckoutAreaField` (Area, over the one chosen and its fee) or `CheckoutAreaRow` (the same as a row, in Order together), opening `pickOneOf` with `checkoutFee`s, `CheckoutLines` for the items, the total over the button (`TkFormSheet(footTotal:)`); a person's address typed in `AddressSheet` ("Deliver to": Address, Landmark, Save this address, Name it); a business's in `DeliverToSheet` (`chat/order_sheet.dart`) |
| One chip that opens a choice of a few, on its own line over a page's other chips (Place: Lekki shop ▾ on the Orders tab and To make today) | `TkPickChip(words:, said:, onTap:)` (`kit/market.dart`): soft, the words and a caret, opening `pickOneOf` (`pickOrderPlace`, `chat/order_places.dart`) |
| Putting a short list in order (Places' Reorder) | `TkUpDown(what:, onUp:, onDown:)` (`kit/kit.dart`) at each row's end (`TkListRow(trailing:, merge: false)`): grey up and down arrows (in the open look, thin arrows in outlined rounds), 48 px each, null for the end that cannot move (faint), said "Move Lekki shop up"; the order sent once with Done (`chat/order_places.dart`) |
| Chips that each do their own thing (Sort, Filters, Open now) | `TkChipRow(label:, items: [(icon:, words:, on:, said:, onTap:)])` (`kit/market.dart`); Sort opens `pickOneOf`, Filters a `TkFormSheet` |
| A service's days and times | `TkDayStrip(days: [(key:, top:, number:, said:, free:)], on:, onPick:)` (`kit/market.dart`): a day with no free time off; that day's times as `TkChoiceChips`; sizes too, `off:` for one sold out |
| Stars (a rating) | `TkStars(value:)` to show (seen only), in `TkRatingLine(avg:, count:, words:)` ("★★★★★ 4.7 (128)", one label "4.7 stars from 128 ratings"); `TkStarPick(value:, onPick:, what:)` to give, five 48 px buttons "4 stars" (`kit/stars.dart`): the `b-star` icon filled in `t.star`, never the ★ character; only from 3 ratings |
| The rate card in a person's chat (`card.type` rate) | `RateCard` (`chat/rating.dart`), drawn by `DoorBubble(onRate:, onRateChange:, rated:)` on the person's side: a paper slip: the question, the order's line, five stars and "Tap a star to rate"; rated, "You rated it", the stars, Change for 30 days |
| The rate sheet | `openRateSheet(context, api:, chat:, reference:, stars:)` (`RateSheet`, a `TkFormSheet`): a row per item (photo, name, `TkStarPick`), the business's row, "Your words (optional)" (`TkTextBox`, 500), who the words show as; Send with one star; the business's ratings with Report: `RatingsPage` (`chat/ratings_page.dart`) |
| A product's or a service's page (the market) | `MarketItemScreen` (`chat/market.dart`): the photos with back and share over them, the price by size, Sold by, Delivery, More from, a fixed foot of a round Chat and one `TkCta` (Order from <business>, Book <when>, Connect to order); `MarketCategoryScreen` for a category or a search |
| A choice of a few inside a filters sheet (a date range, a status) | `TkChoiceChips` (`kit/filters.dart`): pills that wrap, not a row that scrolls |
| Likely answers to a question, each answering at once (₦1,500, Yes, Just keep it) | `TkAnswers` (`kit/filters.dart`): grey pills that wrap, none stays chosen |
| A business's page (Discover's profile, Find a business's page) | `BizPageView(page: BizPage(...), button:, under:, actions:)` (`chat/biz_page.dart`; `app:` is the line for its app in the Taskiem chat): each screen fills the `BizPage` from its data and gives its own button and round buttons; never a copy of the page (docs/spec/mobile-app-look.md, "A business's page") |
| Companies' apps to find (Discover) | `AppRows(auth:, apps:, onChanged:)`, or `AppStrip` across the page (`chat/discover_apps.dart`); `openFoundApp` opens one, `askFoundApp` adds one with the usual sheet |
| Products or services a search found, one under another | `MarketRows(reader:, items:)` (`chat/market.dart`) |
| A few actions under a page's main button (Their shop, Book, Share) | `TkRoundActions(items: [TkRoundAction(label:, icon:, onTap:, semantics:)])` (`kit/round_actions.dart`): soft grey rounds, the icon and word in the accent, 48 px, one row, a third of the width each; each only when it applies |
| Opening hours | `TkHoursRow(hours:, line:, openNow:)` (`kit/hours.dart`), alone in a `TkSection(title: 'Opening hours')`, only where `TkHoursRow.shows(hours, line)`: one row (the state, the week in a line, a chevron) that opens the week, today marked; `tkHoursNow` is its clock (tests set a day); `tkHoursWeek`/`tkHoursSummary`/`tkHoursState` for its words; `tkHoursOpenWords(hours)` for a place's line from its hours alone ("Open until 18:00", "Opens 14:00", "Opens tomorrow 08:00"; a seller's pickup places in the order sheet) |
| Words shown as pills, none to tap (the names Voice listens for) | `TkPills(words:, more:)` (`kit/filters.dart`): grey pills that wrap, a muted "+N" for the rest |
| A wallet's balance (the Wallet tab) | `TkBalanceCard` (`kit/balance.dart`): pine, the figure with an eye, the account number with Copy and Share, round actions; `WalletCard` (`chat/wallet_page.dart`) reads and fills it |
| The person's own money on You (wallet, Send, bills, Transactions, the Taskiem chat) | The business's own screen given `auth.you` (`app/you_money.dart`): its calls go to `/v1/me/…` and anything else of a business is refused on the phone; `auth.isYou` for the few words or parts that differ (never a copy of the screen). New calls of You's own: `YouWalletPage`, `YouWithdrawConfirmPage`, `YouPayLimitPage`, `youProved` (PIN or passkey as the server's `step_up` says) in `chat/you_wallet.dart`; a payment or purchase sent with its `RequestKey` |
| A list of records, each two lines (payments, receipts, payroll runs, orders to suppliers) | `TkListRow(two: TkTwoLines(state:, tone:, line:, end:))`: the title and the amount, then the state in colour, a few facts and when; facts that don't fit are left out whole (`cut: true` ends the line in "…" instead), `rated:` a star by the name; large text wraps. Whatever the row leaves out must be on what it opens |
| A list of money movements | `txRow` (`chat/transactions_page.dart`, on `TkMoneyRow`): two lines on every row, never more at the usual text size: who or what (one line, "…" when long; a payout names who was paid) with the signed amount (green in, grey when it failed), then the state in coloured words when not plain success, what it was for (Refund, Airtime, Transfer in) and the account where there is room, with the time at its end; large text wraps instead; one run, no day headings (each row says its own day). Never a `TkListRow` for a transaction (docs/spec/mobile-app-look.md, "Money pages") |
| Paying or withdrawing (Send money, a payment, Withdraw) | Its own pages, never a sheet: `openPay(context, (_) => PaySheet(...))`, with the page's button fixed at the bottom (`TkPageScreen(foot:)`); the PIN only when Pay is tapped, on its sheet (`askPin`, `chat/pin_pad.dart`; `PayConfirm.pinPad`); the bank's name right under the bank, in the accent; Narration and Label optional, nothing chosen for them (docs/spec/mobile-app-look.md, "Paying a person") |
| A list of chats (the business's Chats, You's Chats) | As `ChatsScreen` (`chat/chats.dart`): a `Column` of `ChatsHead` ("Chats", whose under it, `onSearch:` the full search, ⋯, the main round button) and `ChatsSearch` fixed under the phone's bar, then an `Expanded` list: `TkChips(padding: chatChipsPadding)`, the rows in `ChatRowsCard` 12 from the left, each a `ChatRow` (`shield: true` after a checked business's name, its words in the row's semantics label); typing narrows in place with `matchChats` / `matchWords` (`chat/words.dart`) |
| A list to choose from with a search (banks) | A page with the search fixed under the head (`TkPageScreen(under: TkSearchBox(...))`, as `PayBankPage`): only the list scrolls |
| Money in and out side by side | `txInOut(context, inFigure:, outFigure:)` (the open look: two figures with a thin line between) |
| In the open look: a bar of shares whose rows are its key; steps down a line; a short word that acts at a line's end (Show, Copy); a dashed line; a thing sold beside its name | `TkSection(lead: TkSplitBar(legend: false))` with `TkKeyDot` in each row's `leading:`, or `TkKeyLines`; `TkRail`; `TkInWords`; `TkOpenLine(dashed: true)` (`kit/open.dart`); `TkItemArt` (`kit/shop_art.dart`) |
| In the open look: an amount to type; the bank's name for a number; money confirmed or sent; bars on the green | `TkTextBox(money: true, prefix: '₦', figure: 31)` (44 and `bare: true` on the green), `end:` a word that acts on it; `TkKitField(under: TkCheckedName(...))`; `TkReceiptTop` with `TkMark` or a face, `TkReceiptWho`, `TkReceiptLines`, `TkReceiptWords`; `TkPineBars` (`kit/open.dart`) |
| In the open look: an account number or a bank with Copy at its end; how something stands, in words with a dot; a document's lines and total | `TkCopyLine(figure:)` (`kit/open.dart`); `CardStands` (`chat/cards.dart`); `TkBill` (`kit/look.dart`) |
| In the open look: a row in a chat list that is no chat (an invitation, requests); an order's lines and total; a note with a button under it; a small mark after a row's name; the quieter button under the main one | `ChatIconRow` (`chat/chats.dart`); `OrderLines` (`chat/order_lines.dart`); `TkCallout(under:)`; `TkListRow(mark: 'b-shield')`; `TkFormSheet(secondUnder: true)` |
| In the open look: what is owed or sold on the green | `TkMoneyTop(label:, end:, late:, kobo:, sub:, subLate:, lateFirst:, children:)` with `TkMoneyShares([(color:, words:, kobo:, amount:)], whole:)` in it (`kit/open_money.dart`); two figures side by side: `TkTwoFigures` |
| In the open look: a sheet of a page there; its words; sending from it | `showTkOpenSheet(context, builder)` (a pushed sheet is not under the page's `TkOpen`), `TkSheetWords`, the `TkSending` mixin (`kit/open_money.dart`): put away while it is sending, the sheet still answers its page once the result is known, and a failure is said as a toast; do not guard for that in the sheet |
| In the open look: a page's foot of a quieter action in words beside the filled one | `TkWordsFoot(label:, icon:, onTap:, cta:)` (`kit/open_money.dart`): one under the other with large text |
| In the open look: a quiet line in a section; something wrong or said; anything of the page's own on its margins; filters across the page | `TkQuiet`; `TkWrong`, `TkSaid`; `tkOnLine(child)`; `TkWide(child:)` (`kit/open_money.dart`); a few words that stand out in a quiet line: `tkStandOut(color)` (`kit/open.dart`), never a bare `FontWeight` |
| In the open look: a thing the business sells, counts or orders | `TkGoodsArt(name, letters: tileLetters(name), side: 46)` (`kit/shop_art.dart`); `ProductPhoto` where it may have a photo; as a bill's lines `TkBill(art:)` |
| In the open look: a sheet about one thing; how many of it; done of a whole; two short fields side by side; a figure typed at a row's end; a note under two fields; a place for a photo | `TkThingHead`; `TkStepper(big: true, under:)`; `TkDoneOf`; `TkTwoFields`; `TkCountBox`; `TkFieldNote`; `TkDashedSquare` (`kit/open_stock.dart`) |
| In the open look: words that act alone on their line; the one worded action of a row, for a finger anywhere on it; what is wrong with a long form | `TkWordsLine(TkInWords(…))` (`kit/open.dart`): room for a finger over and under; in a `Wrap` or an `Align`, `TkInWords(room:)` (space round the words that is the finger's too, taken out of the gaps beside them); `TkListRow(alsoTaps:)`; `TkFormSheet(wrong:)`, over the buttons, never at the end of what scrolls |
| In the open look: how many stand at each stage, on the green; the green's words in a colour of their own (what an order waits for) | `TkPineCounts([(words, n)])`; kinds of money in and out as rows there, each with its figure `TkPineKinds`; `TkMoneyTop(labelInk: tkLookOpenPine.limeInk)` (`kit/open_money.dart`) |
| In the open look: a row's name with what it is counted in; words that end its line; "from" before its price; a filter that opens a choice; words that act with a caret | `TkListRow(after:, subEnd:, amountLead:)`; `TkChips(opens:)`, `TkChips(icons:)` (an icon before each: pickup's bag, delivery's bike); `TkInWords(caret: true)` |
| In the open look: a school page's one figure; two or three figures on one line; rows down a line; from → to, before → after | `TkPageFigure`; `TkFigureLine`; `TkRailRows`; `TkBecame`, `TkNowAfter` (`kit/open_school.dart`); the shares' colours from `tkSchoolShares(context)` |
| In the open look: results | `TkSpread` (lowest, average, top), `TkScoreRow` (a bar with the pass mark), `TkMarksBar` (what the marks are made of), `TkOneToFive`, `TkFiveDots`, `TkQuoted` (`kit/open_school.dart`) |
| In the open look: what is being heard, over a page's end | `TkPageScreen(panel: TkHearing(time:, words:, wave:, quiet:, main:))` with `TkHearingButton`s, over a `TkRegister` (`kit/open_school.dart`); `panel:` is edge to edge, `foot:` keeps the margins and a line |
| In the open look: a page's green with more than one figure of money (`kit/open_pay.dart`) | `TkPineFigure` (how many of how many, hours: no money) with `TkPineKey` under a bar; `TkPineSays` (words, no figure); `TkPineWhole` (what the shares add up to); `TkPineCta` (the lime button on it), `TkPineQuietCta` (a quieter one beside it); `TkPineBars(over:)`; the shares' colours `tkPayShares`, `tkPineTeal` |
| In the open look: people on a page; a week; a task; two times to choose | `TkFaceUnder` (a face with its name and a word under it, `dot:` how they stand, `on:` chosen); `TkPageScreen(lead:)` (whose page it is); `TkWeekRounds`; `TkTaskRing`; `TkTimes` with `pickClock` (`chat/give_task.dart`) (`kit/open_pay.dart`) |
| In the open look: a sheet's figure or whose it is at its top; two answers at a row's end; a mark there; where money went; done; whom a page is for, with Change | `TkSheetFigure`, `TkSheetName`, `TkFormSheet(lead:)`; `TkEndActs`; `TkEndMark`; `TkPaidInto`; `TkDoneSheet`; `TkWhoHead` (`kit/open_pay.dart`); several of a few ticked, `TkCheckbox(deep: true)`; one of them, `TkTaskRing`; money a company says it paid, and asking it for what did not come, `PaidTop`, `AskCompany` (`chat/payouts_page.dart`) |
| In the open look: a saved thing in a row; the sheet of one; the fields it is saved with; picking its kind or another thing | `SavedRow`; `SavedOneSheet`, `SavedKindOneSheet`; `SavedNameBox` with `savedNameField`, `savedTitleField`, `savedNoteField`, `SavedDateBox`; `pickSavedKind`, `pickSavedThing` (`chat/saved_one.dart`) |
| In the open look: a mark where a face would be; two who may be one; a fact with a word that acts at its end (Show, Copy); what a page means; what may be done with one thing; a file chosen, a file's lines; how it came out (`kit/open_saved.dart`) | `TkSoftRound`; `TkTwoFaces`; `TkShownFact`, `TkShownTick`; `showTkAbout`, `showTkAboutWords` (About this page, in paragraphs); `showTkActs` (`goes: true` when each opens another, `crumb:` how they stand now), `showTkGoRows(crumb:)`; `TkDashedBox` (`kit/open_stock.dart`), `TkFileRow`, `TkFileLine`; `TkCameOut`; a sheet's "@name" in green: `TkSheet(at:)`, `TkFormSheet(at:)`, in any words `tkNamesIn` |
| In the open look: how a row stands, on its title's line | `TkListRow(stateUp: true, status:)`; what it is, a word in green after its name ("Main place"): `TkListRow(after:, afterInk:)` |
| In the open look: a code asked for before something is done in Payrolla | `PayrollCodeStep` (`chat/payroll_code.dart`), on `CodeBoxes(lined: true)` |
| In the open look: words a sheet is about, typed as large as its title; a row that is done or off | `TkTextBox(title: 23)`; `TkListRow(quiet: true)`; the time a late thing was due, amber: `subStartColor:` |
| In the open look: settings | `TkWhose` (whose they are), `TkEndWords` / `TkEndGoes` (how a row stands, how many, at its end), `TkLookChoice` (a small phone in light, dark or both, with its round tick), `showTkPick` (one of a few in a sheet, `TkPickRow`s), `TkPageSays` (a page's own words, large), `TkPineLinked` (what is linked, on the green), `TkStepsDown` (steps to do, numbered), `TkStepBars`, `TkMiddleWords` (another way, in words in the middle), `TkNotLoaded` (a page that could not be read, with Try again), `TkTurn` (a row's place in an order, numbered), `showTkPickChips` (one of a few short choices, as chips), `TkMeet` (who someone is, in the middle: a link opened, a group to join), `TkPoint` (an icon, a heading and what it means, before something is agreed to) (`kit/open_settings.dart`); blocked by the phone: `openPhoneSettings()` (`chat/pick_problem.dart`) |
| In the open look: what a business makes itself, its pages, tables and tools (`kit/open_pages.dart`) | `TkFigures` (figures side by side, on the green or the page); `TkLaneCounts` with `tkLaneColour` (a board's columns counted on the green); `TkLocked` (why it cannot be done here); `TkDone` (it is added: a tick, what it is called, one thing to do next); `TkPager`, `TkShowMore`; `TkSheetGroup` (a small heading over rows in a sheet); `TkYesNo`; a sheet's quiet line under its button `TkFormSheet(footUnder:)`; its words as large as a page's `TkSheetWords(loud: true)` |
| In the open look: something the phone is asked for (where it is, a photo, a code, a signature) | `TkPhoneAsks(label:, icon:, act:, why:, answered:, line:, picture:, cant:, needed:, trouble:, fix:)` with `TkMadePicture` (`kit/open_pages.dart`): asked, answered, or why it did not go; the caller reads the phone only at the tap |
| In the open look: sound and what was said | `TkVoiceWave` (bars, `played:`), `TkToldWords` (words that will be sent, with a line down their side), `TkGreenSheet` (the sheet that listens; put it in a `TkOpen`), `TkGreenPanel` (`kit/open_voice.dart`); a recording on the green is `VoiceRecording`, which draws itself lime there |
| In the open look: likely answers to a question that is the page's point; words shown in outline; nothing there; a row that waits | `TkAnswers(strong: true)`; `TkPills(lined: true)`; `TkEmpty(mark: 'b-…')` (`ring:` its mark in a round, `red:` for one that cannot be opened); `TkListRow(waits: true)` (its icon amber; `iconColor:` for another) |
| In the open look: a group or a person at the top of their page and what may be done with them; something to agree to; taking one out of a list; one shared thing in the middle of a sheet | `TkMeet(onFace:)` with `TkSoftActions` (rounds on the soft grey, none filled); `TkAgree`; `TkTakeOut`; `TkMiddleSheet` (`kit/open_chats.dart`); a link's code to scan on the green: `LinkOnGreen` (`chat/people_find.dart`); a report's reasons and what is sent: `PeopleReportFields` (`chat/people.dart`); the camera over a code: `ScanView` (`chat/people_scan.dart`) |
| In the open look: the way in | `WayIn` (`screens/sign_in.dart`): no green, Taskiem's mark in the middle at the top (`TkWayMark`), the title, then what is asked; `art:` on a first page only, life on Taskiem (`TkLifeArt`, `kit/way_in.dart`), folded for the keyboard and, with `busy:`, while it is sent; one filled button, other ways as rounds; with `WayInOther` (another way, in words), `WayInError` (keeps its room when nothing is wrong), `WayInHint`, `WayInTick`, `WayInTerms`; the lock's mark on its green `TkPineMark` (`kit/open.dart`); `TkSoftCta` (the second way, softer), `TkGroupHead` (a heading between two parts that are no lists) (`kit/open_pages.dart`); a kind to choose, `KindRow` (`screens/sign_up.dart`) |
| In the open look: a sheet that asks before it goes on; something being got ready; a sheet's button with words under it; a total over a sheet's button | `TkAsks`, `TkWorking` (`kit/open_settings.dart`); `TkCtaWords` (`kit/open_money.dart`); `TkFormSheet(footTotal:)` |
| In the open look: sizes to order; how many; likely answers that cannot be had | `SizesSheet`, `QtyStepper` (`chat/order_sheet.dart`); `TkChoiceChips(off:, struck: false)` when they are not to be struck through |
| A product's photo in a list of its own | `cataloguePhotos(transport)` with `ProductPhoto` (`chat/products_page.dart`) |
| A supplier's order that came short | `showNotAllCame(context, auth, purchase)` (`chat/purchases_page.dart`), from its page and from a chat |
| A section's count that is more than a number ("2 of 4") | `TkSection(countWords:)` |
| A sheet on the School side | `schoolSheet(context, sheet)` (`school/school_tab.dart`): true when it changed something; words it gives back are said as a toast |
| A number that may be left with nothing in it | `TkStepper(mayBlank: true, blank:, onCleared:)` |
| A large face of someone whose row shows their letters | `TkFace(tkInitials(name), size: 64, name: name)`: the same colour as their row |
| How many are unread | `UnreadCount` (`chat/chats.dart`): WhatsApp's green circle, white number, on both sides. Do not change its green |
| Search | `TkSearchBox` |
| A status mark | `CardPill(words, CardTone.x)` |
| A sheet with a form | `TkFormSheet(title:, action:, onAction:, children:)`; `foot:` a line over the buttons (how many, the total) |
| A payment said by voice (its sheet, which account first, ran out) | `openVoicePay(context, auth, command)` (`voice/voice_pay.dart`): every Pay of a voice command goes through it. It asks which account when two are saved (`pickOneOf`, with "Say which one"), then shows the amount, the bank's name and what was heard with Change (`VoicePayHead`) over the PIN pad (`PayConfirm`), or `BillProofSheet` where the PIN cannot; past its hour `RanOutSheet`. It opens by itself only through `voicePayNow` (docs/spec/voice.md §38). A payment's state in words: `paymentState(payment)`, never its raw status |
| A payment said by voice with one thing missing (how much, which bank, a digit lost), and keeping its account by a name once paid | `askPayNeed(context, auth, command)` (`PayAskSheet`, `voice/voice_pay_ask.dart`), only through `openVoicePay`; a refused answer said on the sheet, never a toast over its button; `HeardWords` for the soft row of what was heard, `groupedNumber` for an account number or a phone in full (0123 456 784), `nameWritten` for a bank's capitals as people write them; `SaveAccountSheet` after paying (docs/spec/voice.md §39) |
| Pick several (people to pay) | `pickSeveral` (`chat/pay_many.dart`); `on:` ticked to start, `amounts:` at the row's end and in all on the button, `off:` those shown that cannot be picked, with why |
| Pick one of a few | `pickOneOf` (`chat/groups.dart`), a sheet as tall as its rows (`TkSheet(fit: true)` with a `shrinkWrap` list); of many (banks), with `searchHint:` for a search box over them (a full sheet); `icon:` in place of ticks for things to take one of (a saved person), not a setting; `icons:` (by value) for each its own (the kinds of bill); `faces: true` when the choices are people (`icons:` then an icon on a face's round, for anyone in a role); `subLines:` for a choice's line that says what it does, whole (Order notifications, `chat/order_notices.dart`) |
| Paying an order, an invoice or a share card from the person's own wallet | `payFromWallet(context, auth, WalletPays.order/invoice/share(...), amountKobo:)` (`chat/pay_from_wallet.dart`): prepares it with its `RequestKey`, then the `PaymentSheet` confirm; the button "Pay from my wallet" only where the server says `pay_from_wallet` (`WalletKnown` keeps a people chat's or group's over live updates), beside the pay link or Mark as paid, never in their place; refusals titled by `youPaysTitle` |
| A purchase (airtime, data, electricity, TV) | `chat/bills.dart`: `billWhat`/`billWho` for its words, `BillFor` (the name the biller found, large in the accent, with the number masked and a meter's address), `BillToken` (a prepaid token in groups of four with Copy); bought from Airtime, data and bills (`buyBills`, `BuyBillPage`: the Wallet card's Bills, You's wallet's Bills, the Taskiem chat's Pay menu row `billsActionId` and its Attach's Pay a bill; never on Send's page), one page per kind in the banks' order: airtime and data the number first (Saved, My number), its network from the billers' `prefixes` (`billerOfNumber`) shown on `NetworkMark`s with "From the number", quick amounts (`TkChoiceChips`) or data plans by Daily/Weekly/Monthly/Other (`dataPlanGroup`); electricity the company, the type, the meter checked; TV the provider's marks, the smartcard checked, Renew its bouquet first; confirmed in `PaymentSheet` as any payment; a kind with no billers said in words (`billsNotAvailable`), no picker, Continue off |
| A phone network or TV provider | `NetworkMark(name:, on:, onTap:)` (`kit/network_mark.dart`): a round mark with its name under it, ringed when chosen; a logo from `assets/networks/<key>.png` once the app holds one. **The one place brand colours are allowed** (as charts and status pills): the networks' from the theme's `net*` tokens (shared with the web's `--net-*`), never typed into a screen; TV providers soft, with their names |
| A form's Saved button | `SavedButton(semantics:, picking:, busy:, onPressed:)` (`chat/saved_fill.dart`) beside the field it fills (or in its section's head when the row is full), with a `_picking` flag so one picker opens at a time; it opens `pickSaved(kind:)` (a person, a place), `pickSavedPhone`, `pickSavedPlace` (fits 300 characters), `pickSavedAccount`/`fillSavedAccount` (number shown with a passkey) or `pickSavedDate` |
| A form filled from a photo (read on the phone; what it cannot read, by Taskiem's AI) | `readPhotoFromPhone`, from a grey camera in the head (`TkPageScreen(action: TkHeadButton(icon: 'b-camera', label: 'Fill from a photo'))`), its sheet saying who may read the photo; a chat's photo `readChatPhoto` (`chat/photo_text.dart`), each giving a `PhotoReading` (its words, maybe ''); when the phone found nothing, `PhotoAI` (once per screen) says whether the AI reads it (`on`): then `readPhotoWithAI` with `PhotoReadingLine` showing, or `PhotoAI.read` for a chat's photo; a chat photo's menu items `photoAccountItems` (`chat/save_as.dart`); tests swap `photoText` and `pickPhotoToRead` |
| People to pay collected from messages | `PayListBar(auth:)` (`chat/pay_collect.dart`) above a chat's box; `addReadingToList` for Add to the list; a chat photo's `photoAccountItems(from:)` and `PayChip(from:)` take the message as `MessageFrom` |
| A menu of actions | `pickAction` (always the open look; `pickOneOf` too, unless `open: false`) |
| Holding messages in a chat (WhatsApp's selection) | `MessageSelection(actsOf:, onDelete:, onForward:)` with `HeldActs` per message, the head in `SelectionHead`, the thread in `SelectionScope` and `ThreadView(selection:)` (`chat/menu.dart`); tests use `heldActions` and `chooseHeld` (`test/support.dart`) |
| "Are you sure?" | `askSure(context, title:, body:, ok:, danger:)` (`chat/groups.dart`, on `TkSureSheet`, `kit/sure.dart`), always with what it is about: `mark: PersonFace(size: 68)` where there is a photo, `face:` a name, else `icon:`; money in it as `sum: ('They owe', '₦42,500')`, never inside the body; `ok:` says what it does ("Delete recording"), `cancel:` what is kept ("Keep it"; "Not now" unless given), never "Cancel" (`test/sure_test.dart` checks every call); accepting or declining orders: `askOrders`, a linked business's: `askTradeOrder`, `askTradeOrderCard` from a card (`chat/order_decide.dart`) |
| A change the server confirms (403 `step_up: required` with `methods`) | `withStepUp(context, title, send, auth:)` (`chat/step_up.dart`): the passkey where the server takes one and the phone has passkeys (`operation`/`target` from the 403), else a code from the authenticator app; closed, "Not confirmed: nothing was changed." |
| One quiet line over the bottom bar, opening a sheet (an announcement, new terms) | `NewsLine(icon:, words:, label:, onTap:)` (`screens/announcement.dart`) in `HomeTabs(news:)`, one at a time |
| A word after something is done (Saved, a failed save, Undo) | `showTkToast(context, text, error:, action:, onAction:)` (`kit/notice.dart`): the dark pill centred just above the bottom bar, as wide as its words, 3 s (an error 6 s, with a red mark), an action in bold lime (a long one, more than a word or two, under the words: "Change it in Money › Bills"); no ×: a swipe or a tap on its words puts it away ("Dismiss" to a screen reader); a new one replaces the one showing. Its colours are the theme's `toast*` tokens, the web notice's `--toast-*` (docs/spec/mobile-app-look.md, "The notice and the tip") |
| What came of something the page may be left before (a payment on its way) | `showTkToastOn(over, text, …)` (`kit/notice.dart`), with `over = Overlay.of(context, rootOverlay: true)` kept from before it was sent. No answer, or the server failing (`Offline`, 500 and over), is never "Not paid": it is "Not known yet", and the same key goes again (`PayConfirm`, `payNotKnown`) |
| A long list the server gives a page at a time (`next_offset`) | `readPages(transport, path, key, query:, want:)` (`app/pages.dart`) with `TkShowMore`; its totals from the server's own (`owed`, `totals`), never summed from the rows shown |
| A message in a chat that could not go (a customer's, a person's, a group's, a business's on You) | `UnsentList.of(auth, chat)` with `Unsent`, drawn by `NotSent` and `NotSentMark` (`chat/unsent.dart`): it stays with Retry and Delete, the same client id each time; `SinceAsked` keeps an older page from undoing what was done since |
| A tip about a button (a tap on one meant to be held) | `showTkTip(context, link:, text:)` (`TkTipBubble`, `kit/notice.dart`): the same dark pill with an arrow down to the button, which wraps itself in `CompositedTransformTarget(link:)`; it rises out of the button (0.9 to 1, 10 px), about 2.5 s, a touch anywhere hides it, a live announcement. `press: true` puts a small pressing finger before the words (`TkTipPress`: a lime ring pressed and let up every 1.2 s; still with less motion). The microphone no longer uses it: its tap opens its menu (next row) |
| A round button's menu (the bottom bar's microphone, the Orders tab's +) | `showTkArcMenu(context, link:, items: [TkArcItem(label:, icon:, onTap:, count:, countWords:)], label:, hint:, anchor:)` (`kit/arc_menu.dart`): round buttons spring out in an arc above the button over a dimmed, softly blurred page, a dark pill (`hint:`) over them, the button drawn lit over the dim by `anchor:` (given the opening, to turn its glyph into an ×); an item, the dim, back or Escape close it (`TkArcMenu.close`), and the button's own box stays pressable through it (a hold still records). The items are laid out by spacing (`tkArcSpots`: about 78 px apart, centred on the arc's middle angle, a tighter radius for a few, two rows from six; spread further where words would meet a disc); the radius shrinks on a narrow phone. `centre:` (a point on the screen), `from:`/`to:` (degrees; negative fans downward), `most:` (the largest radius of one row) and `anchorAt:` put the arc elsewhere than over the button. The microphone's: Talk, To sort (with `VoiceQueue.toSort`), Notes, Recordings, Settings (`VoiceMicButton`, `voice/voice_mic.dart`; docs/spec/mobile-app-look.md, "The mic's menu"). A chat's Attach is no longer an arc: a sheet (next row). The Wallet's Send is no longer an arc: a sheet as Bills' (`openWalletSend`, `chat/wallet_page.dart`: Bank account, Saved person, Several people, each with its line), one way at once, none says it is not set up ("Attach's and Send's arcs"). A glyph turning into an × over the dim: `TkArcGlyph` |
| A chat's tools (Taskiem's, a business's), where the keyboard sits (and what takes the keyboard's place without the box dipping) | `ToolsTray`, `ToolsFind` (`chat/tools_tray.dart`), `KeyboardRoom.heightOf(context)` (`kit/keyboard.dart`), colours `TkTrayLook.of(context)` |
| A card in a chat, the Taskiem chat's or a business's, as paper (docs/spec/mobile-app-look.md, "Paper slips") | `TkSlipFrame` round `TkSlip` (`under:` with `joined:`, `torn:`, `pile:`), `TkSlipHead`, `TkSlipLine`, `TkSlipRule`, `TkStamp(lands:)`, answers as words `TkSlipAnswers([slipAnswer(…)])`, `TkSlipPairs`, three or four as icons over their words `TkSlipActs([(answer:, icon:)])`; `TkSlipPlace` (not known yet), `TkSlipNote` (a suggestion), `TkBookPage` (a list of debts), `TkSlipChip` (Change), `TkSlipLabel`, `TkSlipRail`, `TkSlipBar`, `TkSlipSteps`, `TkSlipTicks`, `TkSlipPrint`, `TkSlipLeft`; choices to tear off `TkSlip(strips: [TkSlipChoice(…)])`, a yes and a no `TkSlipYesNo`; a book page's head, rows and pairs `TkBookHead`, `TkBookRow(value:)` (the money over how it stands), `TkBookPairs`; a form's question `TkSlipField`, `TkSlipPicks`; what is wrong with it `TkSlipField(error:)`; clipped to a message `TkSlipClip`; a document's slip `DocSlip` (`chat/doc_slip.dart`), its parts `TkSlipTop` (its name, the time, the figure, the stamp), `TkSlipFoot(answers:, more:)` (the way to the document on a row of its own where they do not fit one line), `TkSlipSays` (one line with an icon), `TkSlipWaits` (waiting, a live dot), `TkSlipCopy`, `TkSlipPick`; rows under the seam `TkSlipStub([…])` (`TkSlipMore(end:)` one with its state), a day `TkCalendarPage`, `TkSlipTop(big:, lead:, mark:, end:)` for a slip about a thing, not a figure; done, a small line `TkSlipDone`; colours `TkPaperLook.of(context)` (`kit/slip.dart`). A test finds an answer by its word, a screen reader hears it with whose it is ("Save: Expense ₦12,000") |
| A tool pressed in the tray, highlighted in the message box, with a short list over it | `ToolsController.hold` / `letGo`, `HeldBox`, `ToolFindsUnder` with `ToolOpens` (`chat/tool_in_box.dart`); in a test, the whole sheet is then "See all products", an own tool's form "Open the form" (docs/spec/mobile-app-look.md, "A tool in the message box") |
| A chat's message box where only words are sent (a question to Taskiem) | `WordsComposer(text:, onSend:, bottom:, label:, most:, busy:, wrong:)` (`chat/composer.dart`): the chat's box and round Send, why it was not sent in its top; under a `ThreadView` whose `tail:` is a `DayChip` saying how it stands (`chat/help.dart`) |
| Attach in a chat | `AttachTray` (`chat/attach_tray.dart`), drawn by `Composer` under the message box, where the keyboard sits, as the Tools tray (the two share `TrayTile`, `TrayRoom`): `AttachItem(label:, icon:, colour: AttachColour.…, onTap:)`, four to a row, each in its colour (the theme's `attach*` tokens, made from the web's `--attach-*`; never typed in). Named "Things to attach" to a screen reader. Photo, Camera, Document (where `rules.documents`), then the chat's own (`attachMore:`: a linked business's Order, Invoice them, Make an offer; a person's and the Taskiem chat's Send money, `openWalletSend`; the Taskiem chat's Pay a bill; Saved everywhere, `TagBox.beginSaved` + `ComposerState.focusBox`) (docs/spec/mobile-app-look.md, "Attach's and Send's arcs") |
| The message box, and what sits in it | `Composer`, `BoxTop(children:)` with `BoxQuote(who:, said:, line:, ink:, icon:, photo:, close:, onClose:)` (a reply; `BoxQuote.editing` an edit), its tools button inside it at the start, the file waiting, the link's card (`ComposerPreview`), all inside the one box, over its words; words marked in it `MarkedWords(marks)` drawn by `BoxWords(ghost:)` (faint words after the caret); the recording's bars `LiveBars` (`chat/composer.dart`; docs/spec/mobile-app-look.md, "The message box") |
| A message quoted, in the box or a bubble | `QuotePanel(who:, line:, ink: quoteInk(context, mine:, name:), ground: TkQuoteLook.of(context).…, icon: quoteIcon(kind), photo: QuotePhoto(m:, files:))` (`chat/quote.dart`); a person's colour in a chat is `senderInk` |
| What floats over the message box | `OverBox(left:, width:, gap:, child:)` (null for nothing) with `OverPaper` (`chat/over_box.dart`): the "/ # @" list (`TagPicker`, through `TagBox.anchor`), the tools "/" finds (`ToolsFind`), a sentence's shortcut (`MadeToolBubble`) |
| A slip of paper that comes up over the chat (a tool's form, what it asks before it runs) | `TkPaperSheet(title:, over:, children:, strips: [TkPaperStrip(…)], face:)` in `showTkOpenSheet` (`kit/paper_sheet.dart`): its head and strips stay, the rest scrolls; fields as anywhere (`TkKitField`, `TkTextBox`, closer together under `TkOnPaper`), choices `TkSlipBoxes` (boxes to tick), a line `TkSlipDots`, its answers `TkSlipAnswers` in `TkBoxesWait` |
| The order read from a customer's message | `CustomerOrders` (`chat/customer_orders.dart`): a small slip over the message box asking one thing at a time, and the whole order as a `TkPaperSheet`, both drawn from one `_Work` (what is saved, what is written and not saved, what changes it), so a new thing about an order goes there once and on both. In a test, what is on the whole order is found under `TkPaperSheet`: the small slip is still under it (docs/spec/mobile-app-look.md, "The order read from their message") |
| Text that is several lines of facts | `TkLines` |
| The ways to pay on an invoice's, bill's or order's card in a chat | a linked business's bill: words at its slip's foot (`cardAnswers`, `chat/cards.dart`). A person's card: `PayWays(onTransfer:, onWallet:, transferOff:)`, or `PayWays.paying()` while one is on its way (`chat/cards.dart`): "Pay by transfer" and "Pay from wallet", words at its slip's foot, as the server's `ways_to_pay` says; Pay by transfer off while a number is open, Pay from wallet stays; `bank` in `ways_to_pay` (the business's own account, `card.bank_account`) shows the account under the card (`BankDetailsCard`, `chat/pay_transfer.dart`) and asks for no number; "Ask to pay from wallet" for staff (`wallet_approval`). A person's card: `DoorCard(pay:)`; a linked bill's: `cardAnswers` reads the bill live (`BillsLive`, `chat/bill_pay_now.dart`) and falls back to the old Pay where it cannot (docs/spec/mobile-app-look.md, "Paying in the chat") |
| A transfer card in the thread (never a sheet) | a paper slip: `TransferLive(source:, ask:, hideNone: true, wrap:, onState:, time:, amountKobo:)` (`chat/pay_transfer.dart`) under its invoice's or order's card (`InvoiceTransferSource`, `OrderTransferSource`; a linked bill's is its own card, `BillTransferSource`): Copy, the countdown amber in the last 5 minutes, I need longer, expired struck with Get a new number, `closed` struck with "Closed: paid from your wallet. Don't send to this number." (an order invoiced: "Closed: this order was invoiced as INV-0007. Pay the invoice instead.", `transferClosedWords`). An order or pay card of an order invoiced (`card.invoice`): no ways to pay, a row at its foot ("Invoiced as INV-0007" with the invoice's state; `DoorCard(onInvoice:)`: the business opens the invoice, the person the sale, `openSaleOf`) |
| A business we trade with but are not connected to (docs/spec/business-links.md §16.12) | `chat/meet.dart`: `notConnected`, `notTaking` (the words, never written in a screen), `LinkFacts` and what it says of them, `MeetSlip` (the slips of its chat), `ConnectRow` (Connect with its words, or Withdraw), `askToConnect`, `answerConnect`, `blockBusiness` (each asks first where it must); a chat is one when `LinkConversation.connected == false` |
| Who a business lets pay later | `chat/pay_later_page.dart`: `PayLaterPage(auth:, backLabel:)` (the list), `PayLaterTermsPage(auth:, link:, name:, …)` (one business's: the limit, the days, when its invoice is raised; opened from any of its orders too), `readPayLater`, `payLaterCount`, `payLaterTerms`; an order's own words are in `chat/order_pay_words.dart` (`laterOf`, `overLimitWords`, `refundOf` for the money going back however it is paid) |
| Paying for an order between businesses as soon as it is accepted (docs/spec/mobile-app-look.md, "Paying for an order now") | `chat/order_pay.dart`: `PayHowPick` (Pay now or Pay later on the review), `payOrder(context, auth:, order: orderToPay(map), …)` (the pay sheet, then `payBillFromWallet` or the transfer), `OrderPayRows(auth:, order:, seller:, …)` (how it was paid, its refund, its bill; `has` says whether there are any), `readPurchase` (one purchase: the answer is wrapped); every word of it, the steps and the slip's lines in `chat/order_pay_words.dart` (`toPay`, `payStatus`, `paySlipLines`, `payByWords`, `ordersDue`): never write them in a screen |
| Pay from wallet on a linked bill | `payBillFromWallet(context, auth:, bill:)` (`chat/bill_pay_now.dart`): the PIN sheet (`askPin` with `PinAsk(head: BillPayHead(...))`: wallet to wallet or the bank's `note`, the wallet now and after, the warning when a number is open), the fingerprint on the pad, "Use passkey"; over the PIN's limit `BillProofSheet`; POST pay-now with its `RequestKey`; paid, paying (followed by `BillsLive`), failed, approval ("Sent to Tunde to approve"), `route_changed` (the sheet again); its notes are `TkCallout`s; the bill read with `quote: 'true'` only as the sheet opens. The line under the bill ("Sent to Tunde to approve", "Paying…") is read from the bill's `pending` (`BillsLive.pendingLine`), so it is there when the chat opens again |
| A company's own PIN, code or question (business apps) | `chat/biz_app_turns.dart`: `askAppPin` is the same PIN pad (`askPin`, with `PinAsk(lead:, digits:, prompt:, foot:, forgotWords:)`) with the company's mark and "Not your Taskiem PIN"; the PIN is locked with the company's key before it is sent (`lockPin`, `chat/lock_pin.dart`). `AppCodeSheet` (`CodeBoxes(lined: true)`) and `AppAskSheet` (`SchemaForm`) in a `TkFormSheet`; a label and its value `AppPairs`. A payment it asks for is view `pay` of `AppChatCard` (words and states in `chat/biz_app_pay.dart`), paid with `payFromWallet(WalletPays.app(…))`: Taskiem's own PIN. A photo on its card is `AppPhoto` (`TkSlip(over:)`, to the paper's edges); its longer answer `AppFullPage` (`chat/biz_app_full.dart`), each part drawn by `AppChatCard` itself (view `section`); an app offered in its business's chat `AppOffer`; the person's apps in the Tools tray `TrayTools(apps:)`, things to ask them under a few `TrayTools(asks:)`, a tile with its own mark `TrayItem(mark:)`; what a command is drawn with `appIcon(words)` (`chat/biz_apps.dart`; the website's twin `web/src/lib/appicon.ts`); a step that is over `TkSlipDone` |
| Another company's app inside a business (business-apps.md §14.6) | `chat/biz_app_inside.dart`: the same screens as a person's, told apart by `appsInside(auth)` (and `appOwner`, `appShop`); `AppsApi` asks `/v1/business` or `/v1/me` by itself. Given `auth.you` they are the person's own. Who uses an app `AppWho`, in `AddShopAppSheet` and `changeAppPeople`; what one cannot do and whom to ask `appNotYours`; an app's link, for the business or for You, `openAppLink` |
| A receipt or credit note in a chat, and its page | paper slips, the receipt torn: `ReceiptCardView(receipt:, who:, voided:, onView:, onPdf:)`, `CreditCardView(credit:, words:, business:)`; `ReceiptPage`, `CreditNotePage` (`TkPageScreen` of rows, Download PDF and Share at the foot) and `openDocPdf` (the PDF read from its route into `PdfViewerScreen`) in `chat/receipts.dart`; the void line and "You paid ₦N from your wallet" as `DiaryLine`s; the Taskiem chat's `customer_receipt` line opens the receipt (`openReceiptByNumber`) |
| A payment they say they made outside Taskiem (a claim) | `chat/claims.dart`: on the seller's slip `claimPill`, `claimLines` and `claimAnswers` (Confirm ₦N received, I didn't get it; It came after all: confirm), words at its foot; `openConfirmClaim` (`ConfirmClaimSheet`: From, Received, How, On each with Change, money already waiting in To match as Use this payment / Record it apart, "Count ₦N on INV-…" with what is left and who gets the receipt as its foot), `openDeclineClaim` (`DeclineClaimSheet`: the words they get, changeable, Send); a customer chat's claim card `ClaimDoorCard` (`DoorBubble(claim:)`); a person's "I paid another way" `openPaidAnotherWay` (`DoorCard(onDeclare:)`, where the card says `can_declare`) (docs/spec/invoices-and-money-log.md §6.10) |
| A change told in a chat (a diary line: a price, stock, an order's step) | `DiaryLine(words:, when:, time:)` (`chat/cards.dart`): a small white pill, a coloured round at the start of the first line for what it is (`DiaryMark`, read from the words by `diaryMarkOf`; `mark:` to say it; add a new kind of line to `chat/diary_mark.dart`), the time right after the last word (`WordsThenTime`); several folded with `foldDiary` + `DiaryFold` (`chat/diary_fold.dart`): one order's lines (`order_ref`) one line with "3 steps · see them", others within 5 minutes one line with "and 2 earlier changes"; a reference (P-F8N6E3) kept on one line by `keepCodesWhole` (docs/spec/mobile-app-look.md, "Notices") |
| Orders to other businesses in the Taskiem chat (docs/spec/mobile-app-look.md, "The other ways to order") | `BuySlip` (`chat/buy_slip.dart`), drawn for a message with `purchase`: one or several orders to send, each with how it is paid (`BuyHow`, the two rings on a slip; `BuyFrom`, a business and its amount), a business not connected yet, which of two, one to pay; `askHowToPay(context, …)` (`chat/order_pay.dart`) asks Pay now or Pay later in a sheet; `ConfirmPays`, `confirmQuote`, `payConfirmed` for an order a seller wrote for us |
| An approval asked for in the Taskiem chat | `ApprovalChatCard` (`chat/approval_card.dart`), drawn for a message with `approval`: the question, the order's lines and total or the subject's rows, facts in words, Reject and Approve that say what was decided in their place; `expiresWords` for an expiry (Lagos time) ("The approval card") |
| A tab's round button at its bottom right, above the bottom bar (the Orders tab's +) | `TkFab(label:, onTap:, expanded:)` (`kit/fab.dart`) in a `CompositedTransformTarget`, opening `showTkArcMenu` fanned up and to the left (`from: tkFabArcFrom, to: tkFabArcTo, most: tkFabArcRadius`), lit over the dim by `anchor: (c, open) => TkFabFace(open: open)`; the items as the person may use them, one opened at once, none no button; leave room under the last row (`SizedBox(height: 56)`). The Orders tab's: New order, Record a sale, Stock in, Booking (docs/spec/mobile-app-look.md, "New order") |
| An order for a customer, from outside their chat | `openNewOrder(context, auth)` (`chat/new_order.dart`): Who is it for? (faces, searched on the server too: `listCustomerChats(q:)`), then the order page on the chat's own order draft, its lines kept by their line ids; one-off lines (`op: own`), a price given on a line with none (`op: price`), stock left shown and stepped up to; dropped on every way out with nothing on it; it opens on Delivery (their last address filled in); it ends sent (open their chat: `Openers.customer`; the customer's yes, or a tap on Confirm or Confirm and pay under it, `OrderConfirmButtons` in `chat/door.dart`, confirms it), confirmed (They've already agreed: a pay link, paid in cash with Undo, by transfer matched when it comes, on delivery, or arranged), or their chat to open. Waiting for the customer on the Orders tab: grey Waiting, or "Changed since you sent it" in amber with Send again (its own green words, which ask first; the row's tap opens their chat); the chat's card says "Sent to <name>. Their yes confirms it" or "Changed since you sent it" with Send again |
| A photo in a chat's bubble | `BubbleFrame(photo:, under:)` with `AttachmentView` (`ChatPhoto`), sizes in `kit/photo_bubble.dart`; a stamp that may be on a photo is a `StampInk`, its read tick `TkPhotoInk.read` |
| A customer who owes, picked or shown (Debtors) | `chat/owing.dart`: `CustomerPickField(auth:, controller:, allowNew:)` (a form field with `picker: customer`: search as typed, "Did you mean" before someone new, the id in the form, `shownValue` for the words), `debtorRow` and `PickedCustomer`; Someone paid `openSomeonePaid(context, auth, who:, inChat:)`; a customer's sheet `openCustomerOwing`; the chat's `DebtorsChatCard` and `DebtPaidChatCard`; `owingChanged` tells the Taskiem chat and the cards to read again (docs/spec/mobile-app-look.md, "Who owes you") |
| What happened, in order (a sale's steps) | `TkTimeline(steps: [(done:, title:, time:, body:)])` (`kit/timeline.dart`), the open look's: a dot a step down a line, filled once done, the title with its time at the end (under it with large text), the body under: `TkStepWords` for its words (an order's statuses with their times on one line), `TkStepDoc(head:, rows:, open:, onOpen:, voided:)` for its document's facts as plain lines, figures whole, View … in words |
| How far something went, in stages (Ordered, Invoiced, Paid) | `TkStageBar(stages: [(label:, fill:, faint:)], label:, now:, size:)` (`kit/timeline.dart`): a bar in parts, each green as far as it went (half when part paid, faint for a stage it skipped), the words under it, `now:` the one it is at bold; a word that cannot fit under its part (many steps, large text) puts them in one line. Under a `TkOpen` it is thicker, each word under the start of its part |
| An order card's order as it is now (`card.order`: its steps, where it is, items taken off, the usual time, Rate your order) | `DoorCard` draws it by itself (`chat/door.dart`): the stamp `shortState(order.name)`, `TkSlipSteps`, grey lines (`usualWords`, `removedWords`), where a pickup is collected under a dashed line (`order.pickupFrom`), Directions, Call or Rate your order at the foot; the person's side gives `DoorBubble(onRateOrder:, rated:)` (`openRateSheet`), the business's none |
| What is known of someone, as coloured tiles (a Smarto's card in the chat, New Smarto) | `TkTileGrid([TkFactTile(tone:, icon:, what:, title:, count:, onTap:)])` (`kit/tiles.dart`), two across, `title: null` dashed with Add; `TkDoRow([(label:, icon:, said:, onTap:)])` what can be done with them, a green icon over each word, up to four, under the slip's seam. Smartos only: other figures are `TkStatTiles`. The card is `SmartoChatCard`, a paper slip (all of them: a page of an address book) (`chat/smarto_card.dart`), its sheets `newSmarto`, `addToSmarto`, `editSmarto` (`chat/smarto_sheets.dart`) |
| A chat's sales (the ⋯ menu's Sales, a sale's page) | `SalesWith.customer/doc/link/person` and `openSales` (`chat/sales.dart`): `SalesListPage` and `SaleDetailPage` for every kind of chat; the menu's note from `salesNote` (`showHeadMenu(notes:)`); a link both ways `SalesWith.link(twoWay: true, side:)` (`ConversationData.salesWith`): Sales | Purchases on one page, landing by `landingSide` or the card's side, the note `salesNote(bought:, twoWay: true)`; See in chat back to the chat at the message (`CustomerData.jump`, `MyChatData.jump`, `ConversationData.jump`, `?around=`) |
| A page's head with a line under its title ("14 sales since March 2026") | `TkPageScreen(sub:)` |
| A cancelled record's figure | `TkListRow(amountKobo:, amountStruck: true)` |
| Made of a limit, in a row (To make today's made and still to make) | `TkListRow(level:, levelAfter:, levelColor: look.accent)`: a thin bar, the first part in the colour, the second faint after it (`chat/made_daily.dart`) |
| A part of a tool form that saves by itself (how an item is sold, We're out for today) | `TkFormLive(child:)` among `TkToolForm`'s children: pressable even where the form is only to be seen |
| Add one of a thing to a list (New order's products) | `TkAddRound(semantics:, onPressed:)` (`kit/kit.dart`): a green ring with a +, 48 px, faint when off; then a `TkStepper` |
| How many of a thing, in a row | `TkStepper(label:, what:, value:, onChanged:, max:)` (`what:` says "One more Eggs"; `max:` what is left, the + off there and a bigger number typed brought down to it) in `TkListRow(trailing:, merge: false)`; Add before the first (`TkSmallButton`). Its box cleared is not yet typed: nothing changes, and the number comes back when the box is left, or when the page's Save is tapped (it is one of the page's `TkBoxes`), so what is saved is what is shown |

Icons are the mockup's own: `'b-…'` names in `lib/theme/look_icons.dart`.
Colours come from the theme: `TkTheme.tokens(context)` (`t.text`, `t.muted`,
`t.danger`, …) and the look: `TkLook.of(context)` (`look.lime`,
`look.teal`, `look.violet`, …). Never type a `Color(0x…)` for something the
theme has.

## Do not use (on a new or redesigned screen)

- A coloured square behind an icon, a card around rows, a gradient face:
  the kit draws calm on its own; do not draw these by hand.
- Capitals over a figure or a section (`toUpperCase()` on a label): sentence
  case, grey.
- A title over 22, a figure over 30, weights over 700, `InterTight`: one
  type scale ("The look").
- A colour typed in (`Color(0x…)`) for a page: the theme's tokens and
  `TkLook.of(context)` (`soft`, `icon`, `chipOn`, `line`).
- `TkButton` as a page's button: `TkCta` or `TkSmallButton`.
- `TkErrorBox` or a raw red `Container` for a note: `TkCallout` (a failed
  save is a toast, as the screens beside it do).
- A paragraph under the title: the description goes under the head's ⋮ as
  About this page (`TkPageScreen(description:)`), with the page's other quiet
  actions (`menu:`).
- Underlined links: `TkLink(bold: true)`.
- `TkLoadMore`'s auto-loading where the tests tap "Show more" themselves:
  a `TkSmallButton` the person taps.
- Material widgets (`ElevatedButton`, `ListTile`, `AlertDialog`…): the app
  does not use Material's look.

## Mistakes that have happened before

- **The chat's colours are WhatsApp's.** Bubbles, wallpaper and ticks
  are the web chat's tokens (`t.chatIn`, `t.chatOut`, `t.chatWallpaper`,
  `t.chatDoodle`, `t.chatTickRead`): your own bubble is light green with
  the theme's usual dark words, so use `t.text` and `t.tintText` in it,
  never white or lime typed in. A dark bubble with white words (pine, 16–20
  November 2026) was tried and dropped: it needed its own colours inside
  every bubble and kept breaking. The chat keeps the app's own shapes.
  Its wallpaper is `WallpaperBox` (the doodles of `tools/chatwallpaper`);
  change the doodles there, not in a screen.
- **A box for a character Inter's files lack.** Google's alphabet files
  have no arrows: "→" is drawn from `Inter-arrows.ttf` (`InterArrows` in
  `tkFallback`, cut from Inter 4.1's variable font). A new symbol the app
  shows as a box in the pictures is added there, never left to the phone.
- **The floating date over the first message.** The day chip held at the
  top shows only while the reader scrolls, never while the thread places
  itself on opening (`ThreadView._onScroll`).
- **Code boxes vanish** on the page's ground: put them in a `TkFormGroup`.
- **A notice drawn by hand.** A white box with a coloured bar, an × or an
  underlined link was the old toast (dropped 9 December 2026, "ugly and
  unprofessional"): call `showTkToast`, never a `Container` of your own.
  It fades as it goes: a test that puts one away pumps about 300 ms before
  it looks for it gone.
- **A stamp over the words.** A bubble's time sits over the end of the last
  line; a longer stamp (with "on WhatsApp", a template's note) goes under
  the words (`BubbleFrame(inline: false)`).
- **A notice as a pill.** A diary line in a pill (corners of 999) with its
  tick in a centred wrap became a fat oval with the tick alone on a line
  above its words once the words wrapped, and one order's steps stacked as
  ovals (dropped 11 December 2026). Since 26 December it is a pill again, with
  corners of 17 whatever its height and its round on the first line:
  `DiaryLine` and `DiaryFold`, never a box of your own.
- **An approval's raw words** ("paid: false", an expiry in UTC) in the
  chat: a message with `approval` is `ApprovalChatCard`.
- **A chip stretched to the full width**: no `alignment:` on a chip's
  `Container`.
- **The thread builds only what is near the view** (`ThreadView`, a lazy
  list as WhatsApp's): a test looking for a message far from where the
  chat opens moves to it first (`seeInThread` in `test/support.dart`).
  What a chat reads besides its messages (tags, services, tools) waits
  for the slide in (`afterSlideIn`, `kit/mobile.dart`).
- **A sheet in the wrong look**: open sheets inside the app's look
  (`TkAppLook`); a screen pushed above it keeps it.
- **A stand-in server that does not answer** shows "Something went wrong"
  in a preview: that is the test's server, not the screen. Fields the API
  marks `required` (see `api/openapi/openapi.yaml`) must be in the stand-in.

## When a screen is done

- It has been **rendered and looked at**, in light **and** dark, at phone
  size (340–390 wide), scrolled to the bottom as well as the top. Tests
  passing is not enough: look at the pictures.
- It matches its drawing in `docs/spec/mobile-app-look.md` (or the
  drawing the founder gave), and the screens around it.
- Large text (`test/sizes_test.dart`) cuts nothing off, and what can be
  pressed is labelled and 48 px (`test/targets_test.dart`).
- `flutter analyze` is clean and `flutter test` passes, including the
  screenshot tests (`test/looks_test.dart`). If you changed how a screen
  looks **on purpose**, update its pictures
  (`flutter test test/looks_test.dart --update-goldens`, on Linux), look at
  the new ones, and say so in the PR. They are lossless WebP (`test/looks.dart`
  writes them); commit only the ones you meant to change.
- Its row in `docs/spec/app-screens-to-redesign.md` is marked done.

## Running things

```sh
export PATH=/root/sdk/flutter/bin:$PATH   # where Flutter is in a cloud session
cd mobile
flutter analyze
flutter test                              # everything (about 12 minutes); never two runs in this folder at once: they damage build/test_cache and the compiler then hangs (move that folder away)
flutter test test/looks_test.dart         # the screenshot tests
SNAP_DIR=/some/dir flutter test test/you_settings_test.dart   # pictures from snap() calls
```
