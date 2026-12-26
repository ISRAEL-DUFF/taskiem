# Filming the Food series

**Status:** all 17 films were **re-rendered on the current app (frozen main 5436991b)**; the facts
the footage settled are in [`FIDELITY.md`](FIDELITY.md) and the table below is the brief, updated to
what the films now show. Output folder of the re-render:
`/tmp/claude-0/s/815337669000/scratchpad/films/food/food-<name>/` (frames and `cues.json`). The
Gadgets series is these films retold; the tests are
`mobile/test/film_food_*_test.dart` with the shared worlds `film_ada_ep23_world.dart`,
`film_ada_ep45_world.dart` and `film_ada_team_world.dart`.

Read `video/series/FILM-GUIDE.md` first (environment, the Film API, the loop, rules, how to
report) and `video/series/food/README.md` (the story and its numbers). Each Food film is an
**adaptation of a Fashion film that already exists**: copy that film's test file
(`mobile/test/film_*_test.dart`), keep its flow and structure, and change the story to Ada's
Kitchen. The Fashion films renamed the app's fixtures to Zuri Atelier; for Food, **use the
fixtures' own names wherever you can** (the app's test data is already Ada's Kitchen, Tunde,
Bayo Rice Mills, Rivers Foods), and the story numbers below.

## Rules that differ from Fashion
- Films are named `food-<name>` (frames in `<out>/food-<name>/`), tests
  `mobile/test/film_food_<name>_test.dart`.
- Shared helper files you create must have **unique names** (add your episode numbers, for
  example `film_ada_ep3_world.dart`): two helpers once made files with the same name.
- Do not copy or edit the Fashion films or the Fashion shared world files
  (`film_zuri_world.dart`, `film_zuri_shop_world.dart`); import or copy from them if useful.
- Captions: 8 to 12 words, present tense, and **no caption shorter than 2 seconds** (merge
  steps that are quick; the re-render has none). Narration: one line per caption, at most 2.6
  words a second of that caption's time. The first caption has `who: 'Ada · Ada's Kitchen'` (or the person
  whose phone it is). Only what the app shows: say honestly what is a stand-in.
- Phone clock: set it through `films.json` (`time`) when composing; the current clocks are in
  `FIDELITY.md`; report it.
- Run `flutter analyze` on your files and fix everything (no unused imports; add
  `// ignore_for_file: depend_on_referenced_packages` only where a test needs a transitive
  package).
- Real renders: `flutter test --timeout 40m`. Run one render at a time, in the background.

## Food film, the Fashion film it adapts, what it shows now
| Food film | Adapt | Story as re-rendered |
| --- | --- | --- |
| `food-open-your-shop` | `film_signup_test.dart` | Ada Obi on the app's real first screen: **Welcome** (phone, code, name, 18 or over, terms, Create), then Chats > Start something > A business > business name > I sell things > Start the business. No category tile, no pay-methods step, no trial line |
| `food-be-found` | `film_befound_test.dart` | Chats > More about the chats > Your business in Explore > Be found in Explore; area **Yaba, Lagos**; What you sell **Food and drinks**; Save; then the buyer Chioma taps the green plus > Find a business and finds the card |
| `food-put-goods-in` | `film_put_goods_in_test.dart` | **Party pack, 10 plates**: photo (a drawn jollof picture), category Party packs, price **₦48,000**; the product's sizes editor with one choice, **Size: 5, 10, 20 plates**, a count in each |
| `food-sell-at-counter` | `film_sell_at_counter_test.dart` | Tunde: Sell sheet, **two jollof rice (₦3,500 each) and a zobo (₦1,500)**, ₦8,500 by **Transfer**, Record the sale, the sheet steps back to the item list (the app's real behaviour), Close. Stock does not visibly change: the caption is overridden |
| `food-customer-order` | `film_customer_order_test.dart` | Chioma Nnadi's WhatsApp message; the order card (₦8,500), delivery fee **1,500**, Save, Confirm **₦10,000**, **AK-1** |
| `food-send-invoice` | `film_send_invoice_test.dart` | Open tools > Invoices > New invoice, **Chinedu Okonkwo**, "Office lunch", 15 packs, **₦37,500**, Send it; **INV-0014 Sent** |
| `food-match-payment` | `film_match_payment_test.dart` | The chat's money-in card "A payment of ₦37,500 is not matched yet" > Match on INV-0014 > "Matched to INV-0014. It is now paid." with Undo > Invoices shows Paid |
| `food-deliver` | `film_deliver_test.dart` | Chats > Taskiem > Assign rider > **Emeka** > Orders tab; offered, accepted, picked up, delivered; paid ₦10,000 in cash at the door |
| `food-add-staff` | `film_add_staff_test.dart` | Today > Your team > Staff > Add staff; **Tunde as a Shift manager** (not a Cashier: Handover is a Shift-manager tool); Waiting to join; a cut to the Team page |
| `food-tasks-and-handover` | `film_tasks_and_handover_test.dart` | Task "Restock the drinks fridge by 2pm" (Open tools > Tasks > Give a task); Tunde's phone marks Done; then Handover: **₦148,500 in 23 sales, ₦500 short** (stand-in totals) |
| `food-find-a-supplier` | `film_find_a_supplier_test.dart` | Starts from the Chats plus button; search "rice"; **Bayo Rice Mills** (Mile 12) card; Connect; Requested |
| `food-reorder` | `film_reorder_test.dart` | "**Rice, 25kg bag**, is low: 4 left"; **Reorder 20 from Bayo Rice Mills**; his price list ₦32,500 a bag; 20 bags **₦650,000**; Place order |
| `food-price-list` | `film_price_list_test.dart` | List shared with **Rivers Foods**: Party pack **from 10 packs ₦43,000**; lowest price **₦41,500**. Ends after Save changes (no trim) |
| `food-a-deal` | `film_deal_test.dart` | Rivers offers **₦800,000** for 20 packs; **Tunde counters ₦840,000**; Rivers **₦820,000**, under Ada's lowest (₦830,000), so Accept waits; Ada's Needs your OK card; **Agree ₦820,000** |
| `food-know-your-numbers` | `film_numbers_test.dart` | The briefing (clock 11:00), then Wallet tab > Money button > This week. The briefing's own figures are not read out |
| `food-approve-a-payment` | `film_approve_test.dart` | **Tunde asks to pay Bayo ₦450,000**; the Approve sheet with the first-payment notice and a comment (no step-up); Ada approves |
| `food-app-lock` | `film_lock_test.dart` | Chats > More about the chats > Settings > App lock switch (fingerprint prompt) > "Every time it opens" row > Back to Settings; then the Unlock prompt |

## Not in the app: never shown or said
Any trial length (the app's sign-up no longer quotes one). **Payments work fully in the app** (a
customer pays by transfer or from the wallet; the business matches it): write nothing that says
otherwise.

Fashion's own films and their fidelity notes (`video/series/fashion/FIDELITY.md`) show what
is stand-in; `FIDELITY.md` here is the same kind of honest list.
