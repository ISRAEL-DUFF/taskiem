# Filming the Taskiem social ads (five short films)

Read `video/series/FILM-GUIDE.md` first (environment, Film API, loop, rules, **the founder's rule:
every step reproducible by a viewer in the real app**), then `mobile/CLAUDE.md`. Main was merged
recently: the app has a new calm look, chat cards, new bottom bar (Chats, Today, Wallet, Orders)
and redrawn Money and Stock pages. **Film against the CURRENT app** (`mobile/lib` as it is now);
older film tests may not pass any more; adapt them and fix the route, never fake a screen.

## What an ad is
Audience: Nigerian small-business owners on social media. Length **15 to 28 s of footage**.
Hook in the first 3 s (the first caption states the pain or the payoff), one idea, a clear
result on screen for 2 to 3 s, then **stop 2.5 s early: the end card (taskiem.ng) is added by
the director**. Captions 6 to 10 words (shorter than the how-to series: ads move faster), none
shorter than 1.8 s, first caption with `who:` (Ada · Ada's Kitchen). Tight pacing: hold 0.5 s
after a settle, 2 s on the moment that matters, no dead air. Light theme, `--time 13:00` unless
the app prints a time.

## Story
**Ada's Kitchen**, a food business in Lagos; owner **Ada** (use the Food series names: see
`video/series/food/FILMING-NOTES.md`; customer **Chiamaka Eze**, company **Okoro & Sons Ltd**).
Invented products only, no real brands. Amounts in the app's own formatting.

## Rules
- Taskiem works **alongside** WhatsApp and chats; never say it replaces them. No encryption claims,
  no "save X hours", no customer numbers, no promises about speed beyond what the film shows.
- **Nothing that pays someone** (no Pay sheet, no Send, no Withdraw): the security review is not
  done. No payroll.
- Reproducible: a real button and a real route to each screen; a cut to a second person's phone
  is fine; stand-in data is fine. If a step in the outline cannot be reached in the current app,
  film what is real and report it.
- Files: films named `ad-<name>` (frames in `<out>/ad-<name>/`), test
  `mobile/test/film_ad_<name>_test.dart`. Shared helper files need unique names
  (`film_ad_<name>_world.dart`). Do not edit existing films, tests or `mobile/lib`; import or copy.
  `flutter analyze` clean. One real render at a time (`flutter test --timeout 40m`, in the
  background). Compose a 9:16 preview, **look at stills** of the hook, the key tap and the result.
- Report: files, output folder, running time, captions with times, the real route (button labels),
  stand-ins, and anything that differs from the real app. Do not commit.

## The five ads
| film | idea | adapt |
| --- | --- | --- |
| `ad-paid-matched` (hero) | "Your customer pays. Taskiem knows." A transfer arrives; the payment card shows the likely invoice; one tap matches it; the invoice shows Paid. | `film_food_match_payment_test.dart` and the money-in chat cards (Alerts e2e: payment card, likely invoices) |
| `ad-sold-in-chat` | "Sold in the chat." A customer's message becomes an order card; Ada confirms; the sale and receipt follow. | `film_food_customer_order_test.dart`, the sale card (See the sale, Send receipt) |
| `ad-stop-chasing` | "Stop chasing." Ada sends an invoice by SMS to Okoro & Sons Ltd; later the card shows it paid. | `film_food_send_invoice_test.dart` + the match step |
| `ad-where-money-went` | "Where did the money go?" The leak card and the weekly money card in the chat; Ada closes one (Undo is there for 24 hours). | the leak card and weekly money card tests (app chat) |
| `ad-beside-whatsapp` | "Works alongside your chats." A chat list with a customer's message; the Taskiem chat answers with a card (a low-stock card with Reorder, or the briefing); one tap. Brand ad. | `film_food_know_your_numbers_test.dart` and the stock card tests |
