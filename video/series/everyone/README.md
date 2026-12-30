# Series: Taskiem for you (customers and everyone)

"How to deal with a business on Taskiem as a customer: find it, ask it, order, pay,
follow the order, book, share, plan together, and keep it safe." Part of
[the series plan](../README.md). Outline of 19 November 2026; **episodes reshaped
24 November 2026 to match the phone app**. Based on decision 0068 and the specs
(`docs/spec/taskiem-for-everyone.md`, `people-chatting*.md`).

**Taskiem is not a replacement for WhatsApp or Telegram.** It sits beside them and
automates a business's work alongside its conversations, so the series is about the
business matter (find, ask, order, pay, follow), never chatting for its own sake.
Same pattern as the other series: Episode 0, then one episode per chapter, recap and
bridge lines (English and a Pidgin draft), a Next card, Flow character clips, 9:16 and 16:9.
**Pidgin lines are drafts for a native speaker to check.** English is the source.

**Do not claim:** end-to-end encryption (the app says chats are **not**; Episode 10 says
so), calls (planned), a download from the app stores (not yet), a browser chat without the
app, "near you" (Discover says Near me is not here yet), the web pay page (not filmed), a
passkey or app lock for customers (no customer screens).

## 1. The cast (all invented; full prompts in [`characters.md`](characters.md), draft)

| Person | Role | Note |
| --- | --- | --- |
| **Tobi Adewale**, 27 | A young professional in Lagos; orders lunch, books a haircut, plans lunch | New |
| **Mama Tobi**, 54 | Tobi's mother; new to apps | New |
| **Chioma Nnadi** | A customer of Ada's Kitchen who shows how it is done | From the Food series |
| Ada Obi, Bayo Adeyemi, Kola Adebayo | The businesses Tobi finds and chats with | From the bible |

Other names in the films (Bola, Kemi, Bisi, Dapo Ige) are only app names; they have no clips.

## 2. Episodes (re-rendered on the current app, main 5436991b)

The eleven films are rendered from the phone app (the ten originals re-rendered, plus
`you-order-pay-wallet`). Where the app lacks a step the episode is **reshaped** (what each one
leaves out is in [`FIDELITY.md`](FIDELITY.md)). Each has a recap, a bridge (English and a Pidgin
draft), a Next card, Flow clips and one narration line per caption
(`episodes/NN-slug/episode.json`).

**Customers pay a business inside the app, in two ways:** **Pay by transfer** (an account number
to send to from the bank) and **Pay from my wallet** (confirmed with the PIN in the films; the
app's order is fingerprint, then PIN, then passkey). The filled **Pay** button opens the web pay
page and **Each pays their share's Pay my share** opens it too; neither is filmed.

| # | Episode | Film (length) | Hero feature | Reshaped from the outline |
| --- | --- | --- | --- | --- |
| 0 | Taskiem in a day | a reel of eleven stretches (88 s) | The whole day | Opening: Tobi's lunch break; two stretches for paying |
| 1 | Sign up with your phone | `you-sign-up` (28.9 s) | A number, a code, your name | Phone number, six-digit code, then **Make your account** (name, 18 or over, terms); lands on Chats with Wallet, Orders and Discover |
| 2 | Find a business | `you-find` (33.2 s) | Discover: businesses that chose to be found | **No "near you"**. **Area is a chip that opens a sheet** (Yaba), plus category chips; name search not filmed. The business page opens with **Chat**; **Their shop and Share are round buttons** |
| 3 | Chat with a business | `you-chat-business` (30.4 s) | Ask, and the business answers | Starts from the **chat-link card**; the **browser-without-installing way is not in the phone app** |
| 4 | Order and pay | `you-order-pay` (75.2 s), `you-order-pay-wallet` (31.2 s) | An order built in Their shop, paid in the app | Their shop, View bag, Check out, Deliver it to me, Place order; then **Pay by transfer** (account details, the card follows the payment, Paid) and **Pay from wallet** (Confirm, PIN, receipt, Paid). The **filled Pay button's web pay page is not filmed** |
| 5 | Follow your orders | `you-follow-orders` (36.9 s) | Orders in one place | Orders tab, the order page, delivery steps, **pull-to-refresh**; new **rating tail**: a day later Ada's chat asks how it was, five stars, per-item sheet, Send |
| 6 | Book a service | `you-book` (33.8 s) | A free time, booked from the chat | **Customers have no Bookings page**: a booking is a **row in Orders**; **Book** from the chat tools; **no booking card** |
| 7 | Share with someone | `you-share` (50.6 s) | A business or an order to a person | The round **Share** button on the business page; a **stranger's first message waits as a message request** |
| 8 | Groups for a purpose | `you-groups` (44.3 s) | A group with a name and a purpose | **New group** with a purpose; no order in the film |
| 9 | Order together | `you-order-together` (87.6 s) | One basket, everyone adds | One shared basket from **one business**; it now ends with **I'll pay all**, then **Pay from my wallet**. **Each pays their share** exists but **Pay my share opens the web pay page and is not filmed** |
| 10 | Keep it safe | `you-keep-safe` (83.1 s) | Mute, block, PIN, fingerprint, privacy | Mute, **About (chats are not end-to-end encrypted)**, Block, **Settings: the PIN page and turning on the fingerprint**, Privacy, Delete your account **(not completed)**. **No passkey and no app lock** (not customer screens) |

No film is trimmed. Episode 10 ends on the series' call to action (below), not a bridge.

## 3. What this series needs now

1. The approved reference sheets for Tobi and Mama Tobi from [`characters.md`](characters.md),
   then the Flow clips (Chioma, Ada and Emeka come from the bible and the Food series).
2. English narration recorded; the Pidgin drafts checked by a native speaker. New names
   are in `video/characters/pronunciation.md`.
3. The legal drafts (privacy notice, terms) finished before anything public.
4. A decision on the reshaped episodes (above) and on the open questions (below).

## 4. Call to action (open question for the founder)

**Open question, the call to action.** The other series end on **Start your free trial**;
that is for businesses. Customers have no trial and the app is **not in the stores yet**, so
"Get Taskiem" would promise a download that does not exist. This series uses a neutral line
for now: **Talk to a business on Taskiem** (`series.json`, with "Find a business, ask, order
and pay, beside the chats you already have"). Change it to "Get Taskiem" only once the app
is available, and say where. The builder's package README still prints a trial sentence and
a "Zuri Atelier" line from its template; do not use those for this series (the series
`cta` has no "trial" in it, so the generated README prints "Confirm this wording" instead).

## 5. Other open questions

1. **Who is Kola?** In the bible Kola Adebayo is a baker; in `you-book` the business "Kola"
   offers a **Haircut**. Decide: a barber named Kola (the bible face, a barber's cape),
   or change the film's business. Episode 6's Flow clips use Tobi only until then.
2. **Does this series go before, between or after the business series?** It speaks to a
   different audience (customers), so it could run in parallel.
3. **Is a public launch of the consumer app near enough to plan for?** Counsel's review and
   the store listings are pending.
4. **Name search on Discover** exists in the app but is not filmed; reshoot Episode 2 if it
   should be taught.
5. The film "Tobi" shares his name with Mrs Lawal's son in the Schools series (a different
   person); the pronunciation is the same.

## 6. Where it goes in the order

Open: see question 2.
