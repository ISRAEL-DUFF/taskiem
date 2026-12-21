# Introducing Taskiem: the pre-launch film's script

The words and story for the pre-launch film (how it is made:
[README](../../README.md)). One shop owner, Ngozi, of Ngozi's Store in
Surulere, Lagos, through one working day: the pressure of running it by
hand, then the same day run from the chat, by voice. The app's moments use
the people, products and prices of the website and the demo world
(`web/e2e/demo/`).

Settled with the founder on 20 December 2026:

- **Voice-over** by ElevenLabs, voice **Mgbeke – Warm Nigerian Female Ads**
  (`nFgSXwDibkofNBwz11az`), the script below read as written.
- **Real-life scenes** are photoreal stills made with ElevenLabs (one
  owner, kept the same in every picture), moved in the kit: slow push-ins,
  parallax, the chat's cards floating over them. The app's scenes are drawn
  in the kit from the app as built.
- **Voice is said plainly**: the founder confirms voice will be ready at
  launch, so the film shows it without a "beta" tag (claims register:
  voice notes, decision 0029, to be updated to match).
- **The end card** carries the tagline and **www.taskiem.ng**, no
  pre-launch wording.
- **Music** is our own (`music/compose.py`), with a tock for each tap and a
  chime for each good moment, mixed under the voice.

About 1 minute 59 seconds: the voice-over (take 2) is 1:55, with half a
second before it and the end card held 3 seconds after. The 16:9 times below
are take 2's, from its word timings (`vo/take2.words.json`), half a second in. Each scene is `scenes/<nn>-<name>.html`. The assembler reads the
caption from this table: keep its five columns. The caption is the short
line on screen; the whole voice-over is burned in as subtitles too, timed
from the voice-over's own word timings, so the film works muted.

| # | Time | Act | On screen | Caption |
| --- | --- | --- | --- | --- |
| 1 | 0:00–0:10 | Beginning | Dawn in Surulere: Ngozi rolls up the shop's shutter (S1); she stacks rice bags and Coke crates on the shelves (S2) | Running a business is not as easy as it looks. |
| 2 | 0:10–0:16 | Beginning | At the counter with her tea, phone in hand, thinking (S3); the day's to-dos float up beside her: orders, customers, sales | You wake up already thinking about the day. |
| 3 | 0:16–0:21 | Pressure | A customer walks in (S4); her phone buzzes, WhatsApp bubbles pile up beside it: "how much 25kg now?", "pls confirm my order", a voice note (S5) | One customer walks in, another sends a message. |
| 4 | 0:21–0:29 | Too much | Counting rice bags (S6); writing in a worn notebook with a calculator, the page reading "Chidi owes ₦15,000, will pay tomorrow" (S7) | Stock, sales, payments, and who owes you. |
| 5 | 0:29–0:37 | Too much | The frame splits into five, each a job at once: phone at her ear, a customer waiting, the notebook, the calculator, a transfer alert (S8) | Five things at the same time. |
| 6 | 0:37–0:39 | Too much | She looks up at us with a tired half-smile (S9) | Sounds familiar? |
| 7 | 0:39–0:59 | Imagine | The clutter (notebook, calculator, a spreadsheet, five app icons) slides into one phone; as each job is said (record a sale, check inventory, track expenses, confirm payments, create invoices, manage orders) its word lights up | One simpler way, without jumping between apps. |
| 8 | 0:59–1:07 | Taskiem | The relay mark draws itself; the wordmark; the phone opens on the Taskiem chat, Ngozi's Store at the top | Taskiem: your business, in a simple chat. |
| 9 | 1:07–1:16 | Voice | Ngozi holds the phone up and speaks (S10); the mic's wave; "sold 3 bags of rice, 45,000 cash" becomes a **Sale recorded** card, stock 6 → 3 | Need to record a sale? Just say it. |
| 10 | 1:16–1:23 | Voice | "How many bags of rice do I have?" → "3 left, below your reorder level of 5", **Reorder 10 from Bayo Rice Mills**; "spent 12,000 on diesel" → **Expense saved**; a transfer lands: **₦22,300 from Tunde Adeyemi, matched** | Ask about stock, expenses or payments. |
| 11 | 1:23–1:32 | Who for | Three quick businesses, each with its card: a shop (S11), a restaurant kitchen (S12), a salon (S13) | A shop, a growing business, your daily operations. |
| 12 | 1:32–1:47 | Closing | Ngozi serves a queue of customers, relaxed and smiling (S14); hands over a bag, her phone face-down on the counter (S15) | Customers to serve, a business to grow. |
| 13 | 1:47–1:59 | End | The mark draws itself; the wordmark; **Run your business from the chat.**; **www.taskiem.ng** | Run your business from the chat. |

## The voice-over

Read as written by Mgbeke, made on 20 December 2026 with `eleven_v4` in two
takes (984 credits each): `vo/take1.mp3` (1:56.6) and `vo/take2.mp3`
(1:55.0), the one in use. Both were checked word for word against the
script by a transcription (`vo/take<n>.words.json`, word timings from
Whisper small.en); both say "Taskiem" as task-YEM. Take 2 leaves a breath
after "Sounds familiar?", where the film turns. Each line is placed on its
scene above.

| Scene | Line |
| --- | --- |
| 1 | Let's be honest. Running a business is not as easy as it sometimes looks. There's a lot that happens behind the scenes that people don't always see. |
| 2 | You wake up thinking about the orders you need to fulfil, the customers you need to attend to and the sales you hope to make. |
| 3 | Then the day begins. One customer walks in, another sends a message. |
| 4 | You're checking your stock, recording sales, confirming payments and trying to remember which customer promised to pay you yesterday. |
| 5 | Before you know it, you're doing five different things at the same time. And somehow, you still have to keep track of everything. |
| 6 | Sounds familiar? |
| 7 | Now, imagine having a simpler way to handle all these everyday business activities. Imagine being able to record a sale, check your inventory, track your expenses, confirm payments, create invoices and manage orders without having to jump between different apps, notebooks and spreadsheets. Sounds better, right? |
| 8 | Well, that's where Taskiem comes in. Taskiem is designed to help you manage your business through a simple, intelligent chat. |
| 9 | And here's the interesting part: you don't always have to type. You can simply use your voice to tell Taskiem what you want to do. Need to record a sale? Just say it. |
| 10 | Want to check your stock? Ask. Need to keep track of your expenses or payments? Taskiem can help you handle that too. |
| 11 | Whether you're running a shop, managing a growing business or handling different daily operations, Taskiem brings the tools you need closer to you. |
| 12 | Because running a business already comes with enough responsibilities. Keeping track of everything shouldn't have to make it harder. You have customers to serve, ideas to develop and a business to grow. Let Taskiem help you take care of the everyday details. |
| 13 | Taskiem. Run your business from the chat. Visit www.taskiem.ng and discover a smarter way to manage your business. |

"Taskiem" was sent to the voice as `/tæskˈjɛm/` (task-YEM, brand guide), the
web address as "www dot taskiem dot N G", with a few tone tags (`[warmly]`,
`[happy]`, pauses around the two questions). The exact text sent is in
`vo/prompt.txt`.

## The pictures

Fifteen photoreal stills, made with ElevenLabs (`bytedance-seedream-5-lite`,
16:9 at 2560 × 1440) on 20 December 2026: `pictures/s01.jpg` to
`pictures/s15.jpg`, all on one sheet in `pictures/stills-sheet.jpg`. S8 and
S14 were made twice: the first takes' customers did not look like Lagos
shoppers (`pictures/rejected/`). Ngozi is made once as a
reference portrait and every other picture of her is made from it, so she
stays the same.

**Ngozi:** a Nigerian woman in her early thirties, dark skin, a short
natural afro, no headwrap, a light-blue denim shirt with the sleeves rolled
up under a plain dark-green shop apron; warm and practical, a little tired
in the first act and at ease in the last (option D of five portraits, chosen
by the founder on 20 December 2026; the others are in
`pictures/candidates/`). **Ngozi's Store:** a small provisions shop on a Surulere street,
a blue roll-up shutter, shelves of 25kg rice bags, Coke crates, Eva water
packs, noodles and tins, a wooden counter, a hand-painted sign. Light: warm
Lagos morning to soft evening; documentary photo, natural colour, 35 mm, no
text on anything but the sign.

| Still | Scene | Picture |
| --- | --- | --- |
| Ref | | Ngozi's portrait, front, plain background (the reference): `pictures/ref-ngozi.jpg` |
| S1 | 1 | Dawn, Ngozi rolling up the blue shutter, the street still quiet |
| S2 | 1 | Inside, stacking rice bags on a shelf |
| S3 | 2 | At the counter with a cup of tea, phone in hand, thinking |
| S4 | 3 | A customer walks in; Ngozi looks up from the counter |
| S5 | 3 | Close on her hand, the phone buzzing (its screen away from us; the chat is laid over it in the kit) |
| S6 | 4 | Counting rice bags, lips moving |
| S7 | 4 | Writing in a worn notebook beside a calculator and receipts |
| S8 | 5 | Phone at her ear, a customer waiting, the notebook open: the busiest moment |
| S9 | 6 | Looking at the camera with a tired half-smile |
| S10 | 9 | Holding the phone near her mouth, speaking to it, calm |
| S11 | 11 | Another shop owner, a man, at a busy counter with his phone |
| S12 | 11 | A woman running a small restaurant kitchen, phone on the pass |
| S13 | 11 | A salon owner between clients, phone in hand |
| S14 | 12 | Ngozi serving a small queue, smiling, at ease |
| S15 | 12 | Ngozi handing a customer a bag, evening light, the phone face-down on the counter |

## Cuts

```sh
node video/assemble.mjs launch --name intro --jobs 4    # out/launch/intro-16x9.mp4 and .srt
```

- **16:9** first cut made on 20 December 2026 (re-made on 21 December with
  scene 7's cards in place and the end card's full hold): 1:59, 1920 × 1080, the voice
  over the music at −16 LUFS, the subtitles burned in up to the end card
  (and in `intro-16x9.srt`). A transcription of the finished cut puts
  every key word within 0.05 s of its scene's moment. Renders in about
  15 minutes on four cores (`--keep` reuses the scenes: about 3).
- **9:16** (1080 × 1920) and **1:1** (1080 × 1080), made on 21 December
  2026, 1:59 each at −16 LUFS, from the same scenes
  (`--size 9x16`, `--size 1x1`): the stills recrop themselves (`--focus`);
  the scenes with floating parts place them for each size (`.portrait …`,
  `.square …` in each scene); in 9:16 the photo, the mark or the words sit
  above the phone, and the subtitles sit low, under the phone's foot. In
  9:16 the customer walking in (scene 3) falls outside the crop; she is
  seen looking up at him.

The scenes: stills that move (`.photo`, a kit part) for her day and the
close; the app's screens in the kit's phone for Taskiem (scenes 8–10), as
the website's chat shows them; the mark drawn from its own paths (8, 13).
What floats over the stills is in `scenes/launch.css`.

## Thumbnails

```sh
node video/films/launch/make-thumbnails.mjs    # out/launch/thumbnails/thumbnail-<name>.jpg and .png
```

Drawn in `thumbnails.html` from the film's stills, in the relay brand (the
on-pine mark, `docs/brand/relay/mark-reversed.svg`; lime only on pine):

| Name | Size | What it shows |
| --- | --- | --- |
| `say` | 1280 × 720 | Ngozi speaking to her phone, her voice note and the sale it recorded; "Run your business from the chat." |
| `familiar` | 1280 × 720 | Her knowing look; "Too much to keep track of?" and **Meet Taskiem** |
| `before` | 1280 × 720 | The notebook in grey beside her speaking to the chat; the tagline |
| `short` | 1080 × 1920 | The Short's cover: "Just say it." over the voice note and the sale |

## Credits

About 15,500 ElevenLabs credits were left on 20 December 2026 (Starter
plan). Spent the same day:

| What | Credits |
| --- | --- |
| Voice-over, two takes (`eleven_v4`) | 1,967 |
| Five owner portraits | 530 |
| 15 stills and two retakes (106 or 212 each) | 2,970 |
| Spent | about 5,470 |

The rest of the film (the scenes, the music, the cuts) is made here and
spends no credits.
