# Saved objects series: guide for film workers

Read `PLAN.md` here, `video/series/FILM-GUIDE.md` and `video/series/REFILM-GUIDE.md` first. This file is only what is new.
The app is the branch after merging main (d795e4c4). **Do not edit `mobile/lib`.** Never fake a route or invent a screen.

## The hero (one character)
**Bisi Oladipo**, 34, Lagos. She keeps things of her own (You › Settings › Saved things) and runs a small bakery,
**Bisi's Bakes** (invented; no real brands, no real names). Caption `who:` on the first caption of a film:
`Bisi · her phone` (own) or `Bisi · Bisi's Bakes` (the business).

Her own saved things: `@mum` (Mum, GTBank ••6789, phone 08031230001), `@warehouse` (place: 14 Herbert Macaulay Way, Yaba,
opposite the filling station, rider phone 08031230002), `@gate-code` (text "4471, press twice"), `@home-meter` (Ikeja Electric
0123456789012), `@ade` (a Smarto: GTBank + OPay + phone). The bakery's: `@flour-man` (Alhaji Musa, Zenith, name checked),
`@landlord`, `@rider-kunle`, `@shop`. A customer: Tolu Bankole (`@tolu`). Clock Tue 24 Nov 2026; compose `--time 13:00`, light.
Amounts in naira with the app's formatting. Payment by `@name`, airtime and data are fully working: film them in full.

## The world (`mobile/test/film_saved_world.dart`)
A stateful stand-in server: what a film saves, changes or removes stays in the lists.

```dart
bisiSetUp();                                   // FakePasskeys in place (restored by addTearDown)
final w = SavedWorld();                        // mine, business, myKinds, kinds; w.api = the shell's routes
await pumpBisiPersonal(t, w);                  // You home (Chats), the app's own shell
await pumpBisiBusiness(t, w);                  // the business's Chats (Settings › Saved things)
```
- Add a route in `SavedWorld.also` (one section per feature; return an `http.Response`, or null to let the shell answer).
  Shell routes the app needs besides saved ones: `w.api.routes['GET /v1/…'] = (r) => {...}` (the `Api` of `my_chats_test.dart`).
- Builders: `savedThing`, `savedKind` (saved_stub.dart), `smartoOf`, `starterKinds` (Car, Generator, Pet, Medical card),
  `bisiOwnThings()`, `bakeryThings()`, `bisiNow`. `w.connected = false` for a bakery with no payments account;
  `w.numbers[id]` is the number in full (reveal); `w.bankNames[number]` the bank's name for it; `w.fail['/v1/saved'] = 500`.
- A 409 for a name taken has no `group_offer` yet: add it when a film needs the Group them sheet (`SavedGroupOffer.of`).
- Route helpers (real taps): `openOwnSaved(film, t)`, `openBusinessSaved(film, t)`, `scrollTo(film, t, finder, sheet: true)`.
  Inline them (see `film_saved_save_from_app_test.dart`) when each tap needs its own caption.
- In a sheet, use `fill(film, t, 'Label', 'text', kind: 'text'|'number')` and `boxOf('Label')` from
  `film_saved_save_from_app_test.dart` (copy them): they scroll the field into view first. A tap on a field that is
  off-screen lands on the sheet's barrier and closes it.
- Keyboard: `film.type` brings it up; it drops by itself 0.45 s after the last key or before the next non-field tap.

## The real routes and labels (verified in `mobile/lib`)
- **Own list:** Chats › More (`bySemanticsLabel('More').last`) › Settings › scroll › **Saved things** → page "Saved".
  Footnote "Only you see these. No business you work in sees this list." Rows end with **Save something**; sections "Your own kinds" with **Make a kind**.
- **Business list:** Chats › `bySemanticsLabel('More about the chats')` › Settings › section "Saved" › **Saved things**. Needs `saved.manage`
  (the world gives it). Extra rows: **Import from a file** ("A CSV of up to 200 things"). Bank rows say Checked / Not checked.
  No payments account: "Connect a payments account" with **Open a Taskiem wallet** and **I already have an account**.
- **Save something** opens the chooser: made kinds first ("A car"…), then **A bank account, A person, A place, A text, A photo or document, An account with a provider**.
- **Bank sheet** "Save an account", button **Save account**: Name to call it up by, Title, Bank (**Choose the bank**, a list), Account number
  (10 digits), Note. Business: a callout "The bank's name for it" / "The bank has no account with that number" / "The bank's name is not checked yet".
- **Other sheets** "Save a person | place | text" and "Save an account with a provider", button **Save**. Person: Phone, Email, Address, Birthday.
  Place: Street and number, Area, Landmark, Phone for the rider. Text: The text. Provider: What the provider is, Provider, Number with them, Name on the account.
  File: "Save a photo or document".
- **A row** opens a menu: **Change**, **Show the number** (bank, passkey), **Show hidden** (a made kind), **Open** (file), **Remove** (asks "Remove @name?" → **Remove**, toast "@name removed").
- **Groups (Smartos):** row "@ade · GTB · Opay · Phone"; the Smarto sheet: parts with **Main**, a part's menu **Make main / Rename label / Remove from @x**,
  **Add a part**, **Ungroup**; name taken → sheet "Group under @x?" (**Group them**, **Choose another name**); one part left → "Give it the name @x back?" Yes / Not now.
- **Make a kind:** "Make a kind" sheet, a **Start from** button per starter (Car, Generator, Pet, Medical card), fields with Label, What it is, Required,
  Sensitive, Never share; **Add a field**; button **Make it**.
- **Saved button** (`SavedButton`, label "Saved") on invoices, orders, bills, riders, staff, students, bookings, people's cards; pickers "Saved phone numbers / places / accounts / dates".
  An account's number needs the passkey; without one only the bank is filled ("Only the bank is filled: the number needs your passkey.").
- **@ picker** in the composer (Taskiem chat, business chat, people chats): type `@`; rows "@name" with "title · hint", "Yours" / "The business's"; **Save "@name"…** when nothing has the name.
- **Save as…** on a held message; on a photo **Save the account** (phone reads the text; "Read it with AI" when none found).
- **Chat words are the server's** (the phone only shows a bubble with buttons, `TaskiemMessageButtonsItem`): `save mum: GTBank 0123456789`
  → "Save this as @mum? … It goes in …" with **Save / Keep it to myself / Cancel**; "Saved as @mum. Type @mum any time to call it up."; "Which bank is 0123456789 with?";
  "Which @mum? 1. Your own … 2. … Reply 1 or 2."; "Which account for @ade? …"; pay: "Ready to pay …"; airtime; invoice; deliver; reminders ("I'll remind you on …").
  Use the exact wording from `engine/lang/messages/en.json` (keys `wa.saved.*`, `wa.smart.*`, `wa.pay.*`, `wa.airtime.*`, `wa.remind.*`) when you script a reply,
  and film the chat the way `film_ad_where_money_went_test.dart` / `film_ad_sold_in_chat_test.dart` do.
- Limits are enforced by the server (the phone hides the add rows when the list is full): 500 own, 2,000 business, 20 places, 40 kinds × 30 fields.

## Rules (founder's, and ours)
- Reproducible: every step a real button on a real route; captions match the frame; no word about tests or stand-ins. Cutting to another phone is fine.
- Positioning: Taskiem works beside WhatsApp and Telegram, never replaces them. No encryption claims beyond the doc ("account numbers are kept encrypted"). No "save N hours" claims.
- No real brands (banks as the app lists them are fine; people, shops and numbers are invented).
- Captions 8–12 words, none under 2 s, first with `who:`; hold 0.6–1 s after a screen settles and 2–3 s on the point; no `settle()` where something visible happens.
- 15–60 s per film. Name each film exactly as listed; frames go to `$S/films/saved/<name>/`; dry-run first (`VIDEO_DRY=1`), one real render at a time.
- Write films under `mobile/test/film_saved_<name>_test.dart` (name with `_`), add routes only to `film_saved_world.dart` (keep sections), report as in REFILM-GUIDE.

## Film list (owner episode in brackets)
0. **Taskiem, nothing typed twice** (overview reel from the others; no film).
1. The problem and the idea
   - `saved-the-idea` — Taskiem chat: `@mum` shows the card; the same account typed twice in a form vs the Saved button. 25–35 s.
2. Save it in words
   - `saved-save-in-words` — `save mum: GTBank 0123456789`, the card, Save, "Saved as @mum". 35 s.
   - `saved-save-more-words` — a place and a text in words; a missing bank ("Which bank is…"); Keep it to myself. 40 s.
3. Save it from the app
   - `saved-save-from-app` — **done (exemplar)**: bank account, place, change, remove.
   - `saved-six-kinds` — person, text, provider account, photo or document. 45 s.
4. Save without typing
   - `saved-save-as-message` — hold a message › Save as…; the `@` picker's Save "@name"…. 35 s.
   - `saved-save-from-photo` — a photo of account details › Save the account; Read it with AI. 35 s.
   - `saved-save-offers` — Add to saved after a payment; the name sheet after a delivery. 35 s.
5. Call it up
   - `saved-call-it-up` — `@mum`, `mum?`, `what is @mum's phone`, `where is @warehouse`. 40 s.
   - `saved-which-one` — "Which @mum?" yours or the business's; the `@` picker in a chat. 35 s.
6. Use it to pay and buy
   - `saved-pay-by-name` — `send 20k to @mum for rent`, the prepared card, PIN or passkey, receipt. 50 s.
   - `saved-airtime-and-bills` — `airtime 1k for @mum`, data, light for `@home-meter`. 45 s.
   - `saved-invoice-and-deliver` — `invoice @tolu 25k for a cake`, `deliver P-… to @warehouse`. 45 s.
7. Use it on forms
   - `saved-forms-fill` — the Saved button on an invoice and an order's address. 40 s.
   - `saved-forms-account` — a rider's/bill's account: bank only without a passkey, the number with it. 35 s.
8. Keep it safe
   - `saved-reveal-number` — ••6789, Show the number with a passkey, gone on reload. 30 s.
   - `saved-who-sees` — your own vs the business's; staff without the right see no Save something. 40 s.
9. One name, many parts
   - `saved-group-offer` — name taken › Group under @ade. 35 s.
   - `saved-smarto-sheet` — Make main, Rename label, Add a part, Ungroup, name back. 50 s.
   - `saved-which-account` — chat: "Which account for @ade?" and the answer. 30 s.
10. Your own kinds
   - `saved-make-a-kind` — Start from Car, fields, required, sensitive, never share. 50 s.
   - `saved-car-and-reminder` — save a car, Show hidden, `remind me when @car-insurance is due`, `my reminders`. 45 s.
11. For the business
   - `saved-business-list` — the bakery's list, Checked / Not checked, connect a payments account. 40 s.
   - `saved-import-csv` — Import from a file: what will be saved first, then Save. 40 s.
   - `saved-share-card` — share `@our-account` with a customer; their phone: Save this. 40 s.
   - `saved-runs` — a flow that read `@flour-man`: "Runs that read it". 25 s.
12. Recap (cards and reel from the above; no film).

Film count: 24 plus the two reels (Episodes 0 and 12).
