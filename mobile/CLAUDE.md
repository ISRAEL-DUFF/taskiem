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
  danger; other colours only in charts and status pills;
- Inter only; titles 20 (a page) or 22 (a tab); rows 16.5 with a 14 grey
  line; figures 30 at most, and only where the figure is the page's point;
- the head one row: the back arrow, the title, plain grey icons;
- simple pages: one figure on top, every other figure a row, one filled
  button (`TkCta`), other actions green words (`TkTextButton`), states as
  words (colour only when there is something to do), no chevrons, and
  **nothing a page shows left out** ("Simple pages");
- no words under 12 px (`looks()` fails on them; a face's initials excepted);
- large figures: a summary row short only when it does not fit
  (`amountKobo:` + `summary: true`), a record always whole
  (`amountKobo:`), never a money figure cut with "…" ("Large figures");
- **few words** ("Words"): a label 1–3 words, a row's line one line (`TkListRow`'s default, `subLines: 1`) of
  about 6, a note a short title and one line; no paragraph on a screen:
  About this page for two short sentences, **Learn more** (`TkLearnMore`)
  for anything longer; the words people know from WhatsApp and a bank app.

A screen that works but looks like the old app (a paragraph under the
title, full-width grey buttons, cards of long wrapped lines, coloured
squares, capitals over a figure, a big bold title) is **not done**.
`test/calm_test.dart` fails on the commonest slips, and
`test/words_limits_test.dart` on more words over the limits than before.

To build or change a screen, use the `mobile-screen` skill
(`.claude/skills/mobile-screen/`): it has the steps and the scripts to
render and compare.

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
| One row | `TkListRow(title:, sub:, icon: 'b-…', square: look.x, onTap:)` (calm: drawn as a grey line icon; `square:` only says it is a place to go); `trailing:` for a switch or button, `chevron: false, trailing: TkTick(on)` for a choice with a tick (never `TkRadio`); `danger: true` for Sign out or Delete |
| The card at the top | `TkTopCard` (flat in the calm look); `TkPineCard` for the page's one green card (Today's money in); `MyPhotoCard` for the person (WhatsApp's profile row) |
| Fields | `TkFormGroup(title:, children: [TkKitField(label:, child:)])` |
| A code | `CodeBoxes` (from `screens/sign_in.dart`), inside a `TkFormGroup` |
| A code the test server answered (staging's test mode, `sent_via: test`) | `TestCodeCallout(code:, onFill:)` above the code boxes; `sentWords`/`sentToWords` for where a code went (`screens/test_code.dart`, `app/phone.dart`) |
| A field chosen, not typed (a bank, a class, a date) | `TkKitField(field: false, child: TkPickBox(label:, shown:, onTap:))`, opening `pickOneOf` or a date |
| The page's main button | `TkCta(label:)`; `danger: true` to delete |
| Two buttons side by side | `TkButtonRow([...])` |
| A small button in a row or under a list | `TkSmallButton` (`primary:` / `danger:`); on a simple page, an action in words: `TkTextButton` (`danger: true` for Remove, Unlink, Withdraw) |
| A money figure in a row | `TkListRow(amountKobo:)` for a record (always whole), `+ summary: true` for a total (short when it does not fit); never `amount: naira(…)` with an ellipsis |
| Shortcuts (Today's four and More) | `TkTiles`, or `MenuCard(shortcuts: true, tiles: 4)` for the topics |
| A figure with its label | `TkEyebrow` (the small grey label) over `tkFigure(context)` (28; 30 at most) |
| A link | `TkLink(label:, bold: true)` |
| A note, a warning, a locked thing | `TkCallout(leading:, title:, sub:, color:)` |
| Filters | `TkChips` (`off:` for ones that cannot be chosen) for a few short ones; a long list (categories) is `TkFilterBar` + `pickFilters` (`kit/filters.dart`): several at once, chips with ✕, Clear |
| A choice of a few inside a filters sheet (a date range, a status) | `TkChoiceChips` (`kit/filters.dart`): pills that wrap, not a row that scrolls |
| How much (Withdraw, Send money) | `TkAmountField` (`kit/amount.dart`): the amount large and centred, grouped as typed (₦50,000), quick amounts and All, Available under it; never a small ₦ box for the page's one amount |
| A PIN (paying, Set PIN, Change PIN) | `PinEntry` (`chat/pin_pad.dart`): four dots and the app's own pad, never the phone's keyboard; `askPin` for the sheet when paying; tests type on it with `typePin` |
| Round actions under a name (person info: Message, Pay, Search; a business's Search, Pin) | `TkRoundAction(icon:, label:, semantics:, onTap:)` (`kit/kit.dart`) |
| A chat's media (photos, voice notes, files) on its info | `MediaSection(source: MediaSource.group(d) / MediaSource.person(d), onJump:)` (`chat/group_media.dart`), See all opening `MediaScreen` |
| A wallet's balance (the Wallet tab) | `TkBalanceCard` (`kit/balance.dart`): pine, the figure with an eye, the account number with Copy and Share, round actions; `WalletCard` (`chat/wallet_page.dart`) reads and fills it |
| The person's own money on You (wallet, Send, bills, Transactions, the Taskiem chat) | The business's own screen given `auth.you` (`app/you_money.dart`): its calls go to `/v1/me/…` and anything else of a business is refused on the phone; `auth.isYou` for the few words or parts that differ (never a copy of the screen). New calls of You's own: `YouWalletPage`, `YouWithdrawConfirmPage`, `YouPayLimitPage`, `youProved` (PIN or passkey as the server's `step_up` says) in `chat/you_wallet.dart`; a payment or purchase sent with its `RequestKey` |
| A list of money movements | `txRow` (`chat/transactions_page.dart`, on `TkMoneyRow`): a round tinted icon, who, time and reference, the signed amount (money in green once settled), the state in coloured words only when not plain success; one run, no day headings (each row says its own day). Never a `TkListRow` for a transaction (docs/spec/mobile-app-look.md, "Money pages") |
| Paying or withdrawing (Send money, a payment, Withdraw) | Its own pages, never a sheet: `openPay(context, (_) => PaySheet(...))`, with the page's button fixed at the bottom (`TkPageScreen(foot:)`); the PIN only when Pay is tapped, on its sheet (`askPin`, `chat/pin_pad.dart`; `PayConfirm.pinPad`); the bank's name right under the bank, in the accent; Narration and Label optional, nothing chosen for them (docs/spec/mobile-app-look.md, "Paying a person") |
| A list to choose from with a search (banks) | A page with the search fixed under the head (`TkPageScreen(under: TkSearchBox(...))`, as `PayBankPage`): only the list scrolls |
| Money in and out side by side | `txInOut(context, inFigure:, outFigure:)` (one soft panel split in two; `apart: true` for two panels, as Money) |
| Search | `TkSearchBox` |
| A status mark | `CardPill(words, CardTone.x)` |
| A sheet with a form | `TkFormSheet(title:, action:, onAction:, children:)`; `foot:` a line over the buttons (how many, the total) |
| Pick several (people to pay) | `pickSeveral` (`chat/pay_many.dart`); `off:` those shown that cannot be picked, with why |
| Pick one of a few | `pickOneOf` (`chat/groups.dart`), a sheet as tall as its rows (`TkSheet(fit: true)` with a `shrinkWrap` list); of many (banks), with `searchHint:` for a search box over them (a full sheet); `icon:` in place of ticks for things to take one of (a saved person), not a setting; `icons:` (by value) for each its own (the kinds of bill) |
| Paying an order, an invoice or a share card from the person's own wallet | `payFromWallet(context, auth, WalletPays.order/invoice/share(...), amountKobo:)` (`chat/pay_from_wallet.dart`): prepares it with its `RequestKey`, then the `PaymentSheet` confirm; the button "Pay from wallet" only where the server says `pay_from_wallet` (`WalletKnown` keeps a people chat's or group's over live updates), beside the pay link or Mark as paid, never in their place; refusals titled by `youPaysTitle` |
| A purchase (airtime, data, electricity, TV) | `chat/bills.dart`: `billWhat`/`billWho` for its words, `BillFor` (the name the biller found, large in the accent, with the number masked and a meter's address), `BillToken` (a prepaid token in groups of four with Copy); bought from the Pay sheet's Airtime and bills (`buyBills`, `BuyBillPage`), confirmed in `PaymentSheet` as any payment |
| A form's Saved button | `SavedButton(semantics:, picking:, busy:, onPressed:)` (`chat/saved_fill.dart`) beside the field it fills (or in its section's head when the row is full), with a `_picking` flag so one picker opens at a time; it opens `pickSaved(kind:)` (a person, a place), `pickSavedPhone`, `pickSavedPlace` (fits 300 characters), `pickSavedAccount`/`fillSavedAccount` (number shown with a passkey) or `pickSavedDate` |
| A form filled from a photo (read on the phone, never sent) | `PhotoReadButton` + `readPhotoFromPhone`; a chat's photo `readChatPhoto` (`chat/photo_text.dart`), each giving a `PhotoReading` (its words, maybe ''); when the phone found nothing, `PhotoAI` (once per screen) says whether "Read it with AI" is offered: `PhotoAICallout` under the button in a sheet, `PhotoAI.offer` from a menu, then `readPhotoWithAI`; a chat photo's menu items `photoAccountItems` (`chat/save_as.dart`); tests swap `photoText` and `pickPhotoToRead` |
| People to pay collected from messages | `PayListBar(auth:)` (`chat/pay_collect.dart`) above a chat's box; `addReadingToList` for Add to the list; a chat photo's `photoAccountItems(from:)` and `PayChip(from:)` take the message as `MessageFrom` |
| A menu of actions | `pickAction` |
| Holding messages in a chat (WhatsApp's selection) | `MessageSelection(actsOf:, onDelete:, onForward:)` with `HeldActs` per message, the head in `SelectionHead`, the thread in `SelectionScope` and `ThreadView(selection:)` (`chat/menu.dart`); tests use `heldActions` and `chooseHeld` (`test/support.dart`) |
| "Are you sure?" | `askSure(danger: true)` |
| A longer explanation (how it works, what is kept, the law) | Its own page: `TkPageScreen(learnMore: TkLearnMore(title:, paragraphs:))` (under ⋮ and at the end of About), `TkLearnMoreLink(about)` under a form or row, `TkCallout(button: 'Learn more', onPressed: () => openLearnMore(context, about))` under a note (`kit/page.dart`) |
| Text that is several lines of facts | `TkLines` |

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
- A paragraph anywhere on a screen, a label that is a sentence, a row's
  line that wraps or is cut, a note longer than a title and a line: cut
  the words, or move them to Learn more (`TkLearnMore`). Words the
  cleanup has renamed ([renames](../docs/spec/mobile-cleanup-renames.md))
  in their old form.
- Underlined links: `TkLink(bold: true)`.
- A Show more button under Transactions or a chats list: `TkLoadMore(quiet:
  true)` loads as the list is scrolled (P8). Elsewhere, `TkLoadMore`'s
  auto-loading only where no test taps "Show more" itself; otherwise a
  `TkSmallButton` the person taps.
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
- **Code boxes vanish** on the page's ground: put them in a `TkFormGroup`.
- **A stamp over the words.** A bubble's time sits over the end of the last
  line; a longer stamp (with "on WhatsApp", a template's note) goes under
  the words (`BubbleFrame(inline: false)`).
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
- Its words keep to "Words" in `docs/spec/mobile-app-look.md`, and
  `test/words_limits_test.dart`'s counts are no higher (lower them when you cut).
- `flutter analyze` is clean and `flutter test` passes, including the
  screenshot tests (`test/looks_test.dart`). If you changed how a screen
  looks **on purpose**, update its pictures
  (`flutter test test/looks_test.dart --update-goldens`, on Linux), look at
  the new ones, and say so in the PR.
- Its row in `docs/spec/app-screens-to-redesign.md` is marked done.

## Running things

```sh
export PATH=/root/sdk/flutter/bin:$PATH   # where Flutter is in a cloud session
cd mobile
flutter analyze
flutter test                              # everything (about 12 minutes)
flutter test test/looks_test.dart         # the screenshot tests
SNAP_DIR=/some/dir flutter test test/you_settings_test.dart   # pictures from snap() calls
flutter test test/words_limits_test.dart --dart-define=WORDS_CSV=/some/dir/words.csv   # every word a screen shows, with those over the limits
```
