# Series: Taskiem saved things (save it once, call it by name)

"What saved things are, the problem they solve, how each one is saved and used, how they are kept
safe, how several parts share one name, how to make your own kinds, and how a business shares its
list with its team." Part of [the series plan](../README.md). Plan and verification:
[`PLAN.md`](PLAN.md); film workers' guide: [`WORKER-GUIDE.md`](WORKER-GUIDE.md); source write-up:
*Saved objects in Taskiem* (21 December 2026), checked against the code.

**Taskiem is not a replacement for WhatsApp or Telegram.** It sits beside them and automates a
business's work alongside its conversations. This series is about the details you type again and
again (an account, a person, a place, a note) and using them by a short name. Same pattern as the
other series: Episode 0, then one episode per chapter, recap and bridge lines (English and a Pidgin
draft), a Next card, Flow character clips, 9:16 and 16:9. **Pidgin lines are drafts for a native
speaker to check.** English is the source.

**Do not claim:** end-to-end encryption (say only that account numbers are kept encrypted and
shown as ••6789), "save N hours", customer numbers, that Taskiem replaces WhatsApp, or a download
from the app stores.

## 1. The cast (all invented; full prompts in [`characters.md`](characters.md), draft)

| Person | Role |
| --- | --- |
| **Bisi Oladipo**, 34 | Baker in Yaba, Lagos; owner of Bisi's Bakes; the hero |
| **Mama Bisi**, 58 | Her mother; has an account on Bisi's list |
| **Tolu Bankole**, 30 | A customer she invoices by name |
| **Dami Eze**, 24 | The bakery's helper; sees the list, cannot change it |
| **Alhaji Musa**, 62 | The flour supplier she pays by name |
| **Kunle**, 28 | The rider who delivers to a saved place |

The app's own names in the films (`@mum`, `@warehouse`, `@gate-code`, `@home-meter`, `@ade`,
`@flour-man`, `@landlord`, `@rider-kunle`, `@shop`) are the saved names on Bisi's lists.

## 2. Episodes

| # | Episode | Films | Hero feature |
| --- | --- | --- | --- |
| 0 | Nothing typed twice | a reel built from the others | The whole week |
| 1 | Why saved things | `saved-the-idea` | The problem, and one name for what you retype |
| 2 | Save it in words | `saved-save-in-words`, `saved-save-more-words` | `save mum: GTBank 0123456789`; the card; Save |
| 3 | Save it from the app | `saved-save-from-app`, `saved-six-kinds` | You › Settings › Saved things; the six kinds |
| 4 | Save without typing | `saved-save-as-message`, `saved-save-from-photo`, `saved-save-offers` | Save as…, a photo, the offers after a payment |
| 5 | Call it up | `saved-call-it-up`, `saved-which-one` | `@mum`, questions, yours first |
| 6 | Use it to pay and buy | `saved-pay-by-name`, `saved-airtime-and-bills`, `saved-invoice-and-deliver` | Pay, airtime and data, bills, invoice, deliver |
| 7 | Use it on forms | `saved-forms-fill`, `saved-forms-account` | The Saved button |
| 8 | Keep it safe | `saved-reveal-number`, `saved-who-sees` | ••6789, a passkey, who sees what |
| 9 | One name, many parts | `saved-group-offer`, `saved-smarto-sheet`, `saved-which-account` | Groups (Smartos), main part, "Which account for @ade?" |
| 10 | Your own kinds | `saved-make-a-kind`, `saved-car-and-reminder` | Make a kind, sensitive fields, reminders |
| 11 | For the business | `saved-business-list`, `saved-import-csv`, `saved-share-card`, `saved-runs` | The shared list, CSV import, a shared card, runs |
| 12 | The rules in a minute | a recap reel | Yours or the business's; checked; protected; never money on the words alone |

Episodes 0 and 12 are reels cut from the others' footage (their `reel` beats are filled after
the films exist). Episode 12 ends on the series' call to action, **Start with Taskiem**, not a
bridge. Paying by name, airtime and data, and bills work fully and are filmed in full.

## 3. Using this folder
`series.json` (the cards and call to action), `films.json` (each film's phone clock),
`episodes/NN-slug/episode.json` (headline, films, recap, bridge, Next card, Flow clips,
narration), `captions/` (caption overrides, if any), `characters.md`, `FIDELITY.md`,
`FILMING-NOTES.md`. Build with `python3 video/series/build_package.py saved --films <dir> --out <dir> --zip`.
