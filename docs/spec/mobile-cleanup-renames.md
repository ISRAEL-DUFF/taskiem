# The phone app's renames (W0 of the cleanup)

Status: **renamed** (W1, 6 December 2026), in the phone app, the web app, the server's words that reach their screens (an error, a refusal), the public invoice and family pages, and the guides in `docs/guide`. The rules and the start of this list were approved on 5 December (D1), the whole list on 6 December; it was found by reading every label the app shows (`mobile/test/words_limits_test.dart`, `--dart-define=WORDS_CSV=…`).

Changed from the proposal while renaming, each for the reason given:

| Now | Proposed | Built | Why |
| --- | --- | --- | --- |
| Fees taken | Fees | **Fees paid** | Money already has a row called Fees (each payments account's charges); two rows of one name |
| Counted by | Unit | **Stock item** | It names the stock item a sale lowers (a pack of 6 counted by the bottles), not a unit such as kg |
| Media and files | Media, links and docs | **Media and docs** | A group's media page has no links: photos, and videos, voice notes and files |
| Videos, voice notes and files | Media, links and docs | **Videos, audio, docs** | The section on that page, not the page |
| Told by the payments account | (drop the row) | The row **Recorded**, "08:00 · Payments account" | Dropping it would lose when the payment was recorded |

Not renamed in W1:

- **Spending by label, Your labels, By label → categories.** "Label" is one idea across the app, the web and the server (a payment's Label field, a line's label, the labels page). Renaming three of its places would make two words for one thing (rule 8). Renamed all at once, or not at all: the founder's call.
- **The fee shows after paying.** Replaced by the fee range in P2 (D3), which needs the server's fee tables.
- **The chat bot's words** (`engine/lang/messages`, in English, Hausa, Igbo, Pidgin and Yoruba) and the money digest's email. They use some of the old words (Put … on Things we have, Leaks). Changing them needs the four other languages drafted again; a follow-up.
- Words inside longer sentences that W2 to W4 cut anyway.

*App* and *web* are how many files hold the old words today, found by a plain search. They are high where the old words are also part of longer words ("Go to" in "Go to the chat"). W1 changes the label, not every match.

The tables below are the list as proposed; the one above says where the built word differs.

## Money, assets and spending

| Now | Proposed | App | Web |
| --- | --- | --- | --- |
| Things we have | Assets | 9 | 10 |
| On Things we have | In assets | 2 | 3 |
| Add something we have | Add an asset | 1 | 4 |
| What we still have | Current assets | 1 | 0 |
| No longer had | Disposed | 1 | 0 |
| Kept, not counted | Not tracked | 1 | 0 |
| Bought to sell or make with | Stock & materials | 1 | 1 |
| Bought to keep | Equipment | 1 | 1 |
| Leaks found | Issues found | 1 | 0 |
| Open leaks | Open issues | 1 | 1 |
| Leaks | Issues | 1 | 2 |
| Where it came from | Source | 3 | 1 |
| To match | Unmatched | 7 | 11 |
| Still due | Outstanding | 2 | 3 |
| Spending by label | Spending by category | 2 | 1 |
| Your labels | Categories | 1 | 1 |
| By label | By category | 2 | 0 |
| Fees taken | Fees | 1 | 1 |
| Collected for others | Collected on behalf | 2 | 2 |
| Transfers to confirm | Pending transfers | 1 | 1 |
| Told by the payments account | (drop the row) | 1 | 1 |
| The fee shows after paying | Fee range (D3) | 1 | 3 |
| Show who paid | Payer details | 1 | 1 |
| What it cost | Cost | 1 | 3 |
| Add what it sold for | Record sale price | 1 | 0 |
| Added by hand | Manual entry | 1 | 1 |
| Your bank account for shares | Payout account | 2 | 0 |
| What it pays | Payment limits | 1 | 0 |
| Left today | Remaining today | 1 | 0 |

## Today, chats and You

| Now | Proposed | App | Web |
| --- | --- | --- | --- |
| Needs you | To do | 7 | 6 |
| Needs a look | Needs attention | 3 | 0 |
| Running for you | Automations | 1 | 1 |
| Working for you | Automations | 1 | 1 |
| Go to | Shortcuts | 7 | 16 |
| Asks to link | Link requests | 2 | 3 |
| Waiting for an answer | Pending | 1 | 1 |
| Put it in the chat | Send to chat | 1 | 1 |
| Videos, voice notes and files | Media, links and docs | 1 | 0 |
| Media and files | Media, links and docs | 2 | 2 |
| Turn the link off | Turn off link | 1 | 1 |
| Appeal the closing | Appeal | 1 | 0 |
| Requests from the authorities | Legal requests | 2 | 2 |
| Chats you work from | Work chats | 1 | 0 |
| Your standing | Account standing | 6 | 7 |
| What it is for | Purpose | 8 | 7 |

## Shop, orders, stock and riders

| Now | Proposed | App | Web |
| --- | --- | --- | --- |
| How you get it | Delivery options | 3 | 2 |
| Pick-up or delivery | Delivery options | 1 | 1 |
| Who wants what | Items by person | 1 | 1 |
| Hand the basket to | Send basket to | 1 | 1 |
| Or pay them yourself | Pay directly | 1 | 0 |
| Query this bill | Dispute this bill | 1 | 1 |
| What others may pay | Price tiers | 1 | 0 |
| terminal sales to explain | Unexplained POS sales | 1 | 0 |
| Terminal sales with no items | POS sales without items | 1 | 1 |
| Counted by | Unit | 2 | 1 |
| What you count | Stock items | 1 | 1 |
| Scan to count | Stock count | 1 | 0 |
| Sent back or called off | Returned or cancelled | 1 | 0 |
| Free now | Available | 2 | 1 |
| Due to riders now | Owed to riders | 1 | 1 |
| Due to each rider | Owed per rider | 1 | 1 |
| Fill from words | Fill from text | 1 | 2 |
| Being found | Visibility | 2 | 2 |
| Be found in Explore | Explore listing | 1 | 1 |
| Your business in Explore | Explore listing | 4 | 7 |

## Pages, tools and saved things

| Now | Proposed | App | Web |
| --- | --- | --- | --- |
| Page starters | Templates | 1 | 0 |
| From a starter | From a template | 1 | 1 |
| It brings | Includes | 1 | 1 |
| Make a kind | New type | 2 | 2 |
| The business’s own kinds | Custom types | 1 | 0 |
| Runs that read it | Used by | 1 | 1 |
| What this code starts | Linked workflow | 1 | 0 |
| Ready-made tools | Tool library | 2 | 0 |

## Payroll and the school

| Now | Proposed | App | Web |
| --- | --- | --- | --- |
| Left out this month | Skipped this month | 1 | 1 |
| Waiting on the rail | Queued | 1 | 0 |
| Cannot yet | Not ready | 1 | 0 |
| A second person | Second approval | 4 | 2 |
| The family page link lasts | Family link expiry | 1 | 0 |
| Grace on a plan’s instalment | Instalment grace period | 1 | 0 |
| Owing, by how late | Debt ageing | 1 | 0 |
| Owing the most | Top debtors | 1 | 0 |
| The day’s close | End of day | 2 | 0 |
| No day closed yet | No end of day yet | 1 | 0 |
| The family says it paid | Payment claimed | 1 | 0 |

## To decide with the list

- **Labels → Categories.** "Label" is a whole idea on the web and in the server's words (a payment's label, Spending by label). Renaming it is more than a word on a screen: the API's field stays `label`; only what people read changes.
- **Things we have → Assets** reaches the web's page of that name, its links and its help. The page's address (`/money/things`) stays.
- **To do** (for Needs you) and **Automations** (for Running for you) name sections on Today; on the web they are the same sections.
