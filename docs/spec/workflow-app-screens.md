# Rich screens for workflow apps

Status: **S1 built** (2 January 2027, [0102](../decisions/0102-rich-screens-for-workflow-apps.md)); **S2 built**; **S3 built**, its pickers too (**More on it**); **S4 built**. Written against `main` at `9b9542652`, the merge of [business apps](business-apps.md) ([0101](../decisions/0101-business-apps.md)).

Builds on: [business apps](business-apps.md) and its contract [app/v1](../contracts/app-v1.md), [made tools §7](made-tools.md#7-the-answer) ([0073](../decisions/0073-made-tools.md)), [wd/v1](../contracts/wd-v1.md).

## 1. Summary

A business with no developer should be able to give its customers the same screens as a company with its own system. When this was written a workflow could answer with three kinds of screen, and a company's system with eight. This plan closes that gap.

The customer's screens are already built. What is missing is a way for a workflow to ask for them and a way to pick them in the builder. The safety check workflow answers skipped came first ([§6](#6-the-safety-check-first)).

## 2. The gap today

| What the customer sees | From an own system | From a workflow |
| --- | --- | --- |
| A sentence | Yes | Yes |
| A card with lines and buttons | Yes, 8 lines and 4 buttons | Yes, the same (S2) |
| A list | Yes, with a value on each row | Yes, with a value (S2) |
| Steps: done, now, next | Yes | Yes (S2) |
| People, and what each has done | Yes | Yes (S2) |
| A progress bar | Yes | Yes (S2) |
| A home card with up to 4 figures | Yes | Yes (S2) |
| Terms, with an **Agree** button | Yes | No |
| A photo | Yes, from the company's website | Yes, from its website or kept in Taskiem (S3) |
| **Open**, to a longer page | Yes | Yes, for a workflow that only looks things up (S3) |
| Buttons that call, open a page or share | Yes | Yes (S3) |

`appToolReply` (`api/person_apps.go`) turns a workflow's answer into an app's answer (`bizapps.Answer`). Everything after it is shared: the app card on the phone (`mobile/lib/chat/biz_app_card.dart`) and the web (`web/src/pages/BizAppCard.tsx`), and the picture sent to Telegram and WhatsApp (`engine/appcard`), draw all eight kinds.

## 3. What to build

| New kind | What it is for | Example |
| --- | --- | --- |
| `steps` | Where something has reached | A tailor: measured, cutting, first fitting, ready |
| `people` | Who has done their part | A savings group: who has paid this week, whose turn it is |
| `progress` | How far along something is | A school: ₦60,000 of ₦100,000 fees paid |
| `home` | The first card, with up to 4 figures | A salon: next booking, visits this year |

| Addition | What it does |
| --- | --- |
| A value on a list's row | The price or amount sits at the right of each row |
| A photo | One picture on top of the answer, with words for people who cannot see it |
| Open | A longer page: up to 10 parts, one under another, each any kind of answer |
| More buttons | Call a number, open a page on the business's own website, or share a card in a chat |

A card also goes from 6 lines and 3 buttons to 8 and 4. `amount` and `lines` both become lines of the app's card, so together they are at most 8.

**Left out on purpose: `terms`.** An own system shows terms in a preview, before the customer says yes. A workflow shows its answer only after it has run, so terms need a new kind of pause in the middle of a run. That is its own piece of work.

## 4. How a business makes one

By picking, in **Use it from chat** (`web/src/pages/UseFromChat.tsx`), where a sentence, a card and a list are picked today. No code.

1. They choose what the workflow answers with: Sentence, Card, List, **Steps**, **People**, **Progress** or **Home**.
2. They pick which of the workflow's results fills each part. Only results that fit are offered: a list for People, a number for Progress.
3. For Steps, they type the stages once and pick the result that says which one it is now. Taskiem marks the ones before it done and the ones after it next.
4. For People, they match their own words to what Taskiem draws: "Paid" is done, "Owing" is late.
5. They may add a photo, and an Open page.
6. A picture of the phone beside it changes as they pick. It uses the last run; with none yet, made-up values, and says so. The server draws it (`POST /v1/workflows/{wf}/answer-preview`) with the same code a customer's answer is drawn with.
7. An answer that is not complete says what is missing, in words, before publishing.

The ready-made starts (`engine/bizapps/startflow.go`) use the new kinds where they fit, so that a salon's first version opens on a proper Home card.

## 5. The contract

Everything is **added** to `tool.answer` in `wd/v1`. Nothing that exists changes meaning, so every workflow made today keeps working. A value is words or an expression over `outputs`, and over `item` inside a list, as now.

| Kind | Fields | Limits |
| --- | --- | --- |
| `steps` | `title`; then either `stages` with `now`, or `from` with `item` (`title`, `sub`, `state`) | 1 to 10 steps; `state` is done, now or next |
| `people` | `title`, `text`, `from`, `item` (`name`, `sub`, `state`, `turn`), `states`, `lines` | 1 to 30 people; `state` is done, waiting, late or no |
| `progress` | `title`, `text`, `value`, `target`, `money`, `lines` | Both are numbers, in kobo when `money` is true; Taskiem works out the percentage and keeps it from 0 to 100 |
| `home` | `text`, `tiles` (`label`, `value` or `amount`, `sub`) | 1 to 4 tiles |

| On any kind | Shape | Limits |
| --- | --- | --- |
| `photo` | `value`, `words` | One; 2 MB; `words` is required |
| `full` | `title`, `sub`, `sections` | 1 to 10 sections, each an answer with no `full` of its own; only for a workflow that only reads |
| `buttons` | Each does one thing: `tool` (with `inputs`), `call`, `link` or `share` | 4; a `link` is on a website the business proved is its own |

A list's `item` also takes `value`, or `amount` in kobo. `people`, `steps` and `home` keep the limits `engine/bizapps` already holds, so the two doors cannot drift apart: use its numbers, do not write them again.

A tailor's order:

```json
{
  "type": "steps",
  "title": "=outputs.item",
  "stages": ["Measured", "Cutting", "First fitting", "Ready"],
  "now": "=outputs.stage",
  "buttons": [{ "label": "Call us", "call": "0803 123 4567" }]
}
```

The number is written on the button. A run seals every phone number it meets as somebody's personal data, and an answer never opens what was sealed, so a number read from a step is left out and the business told why.

A savings group's week:

```json
{
  "type": "people",
  "title": "=outputs.week",
  "from": "members",
  "item": { "name": "=item.name", "state": "=item.status", "turn": "=item.collects" },
  "states": { "Paid": "done", "Not yet": "waiting", "Owing": "late" }
}
```

**When a value does not fit.** A word that is not in `states`, a `now` that is not one of the stages, a target of zero, or more people than fit must never draw a wrong screen. The answer falls back to a plain card: the same title, what fits as lines, and no state made up. The business sees why on the run's page, and in the builder before it publishes.

## 6. The safety check, first

Built, in S1. A company's own system always met it: words that ask the customer for a PIN, a code, a password, a BVN or a card are refused, and an account number beside banking words is hidden. A workflow's answer did not, and a test showed it: "Reply with your PIN" reached the customer's card.

- **One place.** `customerAnswer` (`api/tools_customers.go`) draws every answer a customer sees: in an app, in a business's chat and on its WhatsApp number. The check is there (`screenAnswer`, `api/tools_answer_words.go`, over `bizapps.Words`), so a door added later has it too.
- **Words only, for what exists.** No live answer is cut or refused for its length. When a new version is published, fixed words that ask for a secret, or that are longer than a card shows, are said with what to change (`bizapps.AnswerProblems`).
- **A run that already did something** is told as done, its details not shown: never that it failed, never offered again, and never raised with the business as a payment that went wrong. One that only reads says it cannot be shown.
- **The business is told why**, which line and never the words: its owners once a day for each version, and in an app beside what was asked, under **Activity**.

## 7. Rules that stay

- **Only public outputs are shown to customers.** `wd.PublicOutputs` drops the rest before the answer is drawn. That holds for tiles, people, sections, photos and buttons.
- **Who is asking comes from the sign-in**, `trigger.customer`, never from what was typed.
- **Customers cannot start a payout.** No screen or button changes that.
- **Facts, not designs.** A business chooses what is shown and Taskiem draws it. No colours, fonts or layouts.
- **A figure is never cut**, since half a figure is another figure.
- **Loans stay out.** Words that read as a loan's terms are refused from a workflow.
- **An opened page is not kept in the chat.** Opening it asks the workflow again with the same values.
- **Nothing an app answered goes to the model.**

## 8. What changes, part by part

| Part | Where | Change |
| --- | --- | --- |
| Definition | `schemas/wd-v1.schema.json`, `engine/wd/tool.go`, `sdk/src/wd.ts` | The new kinds and fields |
| Checks before publishing | `checkAnswer` in `engine/wd/tool.go`, `checkScreen` in `engine/wd/screens.go` | Each value reads an output that exists, of the right type, and public when customers see it |
| Drawing from results | `DrawAnswer` in `engine/wd/answerdraw.go`, `drawScreen` and `Plain` in `engine/wd/screens.go`; `madeAnswer` in `api/tools_answer.go`; `ToolAnswer` in `api/openapi/openapi.yaml`, then the phone's `api.g.dart` | Steps, people, progress, tiles, sections, and the fallback card |
| Into an app's answer | `appToolReply` and `appToolButtons` in `api/person_apps.go` | The new kinds; buttons, photo and longer answer in `api/person_apps_parts.go` |
| The safety check | `screenAnswer` in `api/tools_answer_words.go` | Every word of the new kinds too |
| Open | `openAppFull` in `api/person_apps.go` | Runs the workflow again with the same values, while it still only reads |
| Photos | `appPhotoOf` in `api/person_apps.go`, `engine/bizapps/full.go` | Fetches from a website the business proved, or one it keeps in Taskiem, with the same cleaning and token |
| Builder | `web/src/pages/AnswerEditor.tsx` in `UseFromChat.tsx`, `web/src/lib/toolbuild.ts`, `api/answer_preview.go` | The pickers, the matching of words, the picture beside them |
| Starts and drafting | `engine/bizapps/startflow.go`, `engine/ai/builder/prompt.go`, `tools/aieval/rules.go` | Use and know the new kinds |
| In words | `answerKind` in `engine/wdtext`, in every language it speaks | Names for the new kinds |
| Tests a business writes | `engine/wdtest` | Expect the new kinds |
| Business's own chat, for customers | `TheirAnswer` in `mobile/lib/chat/my_chat_their_tools.dart`, `TheirRunCard` in `web/src/pages/PersonTools.tsx`, `customerAnswerWords` for its WhatsApp | The same slips as staff see |
| Staff answers | `mobile/lib/chat/made_answer.dart`, `web/src/pages/ToolAnswerView.tsx`, `api/tools_answer_screens.go`, `toolAnswerWords` in `api/tools_chat.go` | Draw the new kinds, and say them in words in the history. The phone's `answerWords` must match the server's word for word |
| Pages | `FromTool` in `engine/pages/tools.go` | Only a list or a card can be pinned. Leave so, and keep its message true |
| Documents | `docs/contracts/wd-v1.md`, `made-tools.md` §7, `business-apps.md`, a new decision record | What was added and why |

**A phone not yet updated.** The app card needs nothing, since it knows all eight. A staff answer, and one in a business's own chat, of a new kind would reach an older phone as an empty card or "Done". So an app that draws them says so when it reads the answer (`?draws=screens`), and any other is given the plain card.

One small change to the database: `workflow_tools` lists the kinds an answer may be (`02650`). App answers are already kept whole and sealed, whatever their kind.

## 9. Phases and tests

Each phase can be merged by itself and leaves the product working.

| Phase | What | Done when |
| --- | --- | --- |
| **S1. The safety check** (built) | [§6](#6-the-safety-check-first) | A workflow that asks a customer for their PIN shows none of those words and its business is told why |
| **S2. Home, steps, people, progress** (built) | Definition, drawing, the app card, builder, starts, and a plain card everywhere else | A salon opens on a Home card with its figures, made without code |
| **S3. Photos, Open and more buttons** (built) | The additions of [§3](#3-what-to-build) | A style shows its photo, and a booking opens to its full page |
| **S4. Everywhere else** (built) | The new kinds drawn in the staff chat and in a business's own chat | Staff see the same steps the customer sees |

Customers can reach the same workflow outside the app, in the business's own chat or its WhatsApp menu, and staff can run it. So S2 includes the plain card of §8 everywhere the new kinds are not drawn yet; S4 replaces it with the real drawing.

As built in S4, in the staff chat and in a business's own chat:

- **Slips.** Steps with ticks, people with a face and the business's own word for where they are, a bar, figures in tiles, a photo, calls and pages of its website, and **Open**. Each button of a home card has the picture its business chose for that tool.
- **The longer answer comes with the card**, so Open does not run the workflow again here, as it does in an app.
- **No share button.** Its card's buttons work only from the business's app.
- **A photo has an address of its own**, `GET /v1/runs/{run}/answer/photos/{photo}` and the same under a customer's chat, read by whoever may read the answer. The picture's own address is never given.
- **In words, on WhatsApp and Telegram**: a tick on each step, a number to call and a page's link written out, a list's rows' own too. A photo and a longer answer are not sent there. WhatsApp takes three buttons or a list in a message, and cuts its words past 1,024 letters when it has either: what does not fit goes in the next message (`answerMessages`), so nothing is lost. Telegram has it all in one.
- **The business's own people** are shown its own words: a step that says BVN or an account to pay is drawn as it is, held to the limits of its shape alone. The check of [§6](#6-the-safety-check-first) is for what a customer sees. A tool for them is made with the same **More on it**, without a card to share.

- **Two customers, one workflow, every kind.** Nothing of one is ever shown to the other.
- **An output that is not public** never appears: in a list, a tile, a section or a button.
- **Values that do not fit.** An unknown word, no stage, a target of zero, an empty list, 31 people, a very long name, a figure in billions.
- **The same card from both doors.** The same facts from an own system and from a workflow make the same `bizapps.Answer`.
- **Every workflow made before** draws exactly as it did.
- **On real screens.** Phone and web, light and dark, large text, and the pictures for Telegram and WhatsApp. Phone screens follow `mobile/CLAUDE.md` and the `mobile-screen` skill.

## 10. For the founder to decide

| Question | Suggestion |
| --- | --- |
| Which phases first? | S1 by itself, at once, then S2 |
| Where may a photo come from? | Photos the business already keeps in Taskiem, as well as its own website. A salon may have no website |
| Does a published app need approval again when it starts using a new kind of screen? | No. It learns nothing new about the customer, and the safety check runs on every answer |
| Terms with an **Agree** button for workflows? | Later, as its own piece of work, and never for loans |
| Do staff get the new screens too? | Yes, in S4 |
| Is it part of the same paid plan as apps? | Yes, with no extra charge |

## 11. What this is not

Two other limits of workflow apps stay: a form has up to 10 fields, and a running workflow can ask the customer only for a PIN or a payment. Asking one more question in the middle is the natural next plan.
