# Taskiem cinematic launch ads

Made with ElevenLabs from the social content brief (`taskiem-social-content`, 11 December 2026). These cover the **introduction** set (`02-introduction-slides.md`) plus a launch film. As of 12 December 2026.

## What's here

| File | Use | Size |
| --- | --- | --- |
| `taskiem-launch-film-9x16.mp4` | Launch film: Reels, TikTok, Stories, WhatsApp Status, Facebook. 33 s, voiceover, music, captions burned in | 1080 × 1920 |
| `taskiem-launch-film-4x5.mp4` | The same film cut for feeds: Instagram and Facebook feed, LinkedIn, X. Captions, chat and workflow card re-laid out for the shorter frame | 1080 × 1350 |
| `carousel-slide-1…6-*.png` | The introductory carousel (Instagram, Facebook, LinkedIn). Slide 1 uses the life-scene cover option | 1080 × 1350 |
| `single-image-1080x1350.png` | X, WhatsApp Channel, one-photo posts (slide 1 without `1 / 6 →`) | 1080 × 1350 |
| `story-1080x1920.png` | Story. Add the link sticker "See how it works" → taskiem.ng in the bottom 250 px | 1080 × 1920 |
| `features/` | One image for each of the 26 areas of Taskiem, feed and story sizes (see `features/README.md`) | 1080 × 1350, 1080 × 1920 |
| `plates/` | The clean AI pictures (no text) and the voiceover and music stems, to re-cut or reuse | — |

Post the carousel with the Instagram/Facebook or LinkedIn caption from `01-introductory-posts.md`.

## The film, shot by shot

| Time | Picture | Voiceover / on screen |
| --- | --- | --- |
| 0–4.6 s | Dawn, she opens her shop's shutter (AI video) | "You sell. You keep stock. You send invoices, chase who owes you," |
| 4.6–8 s | A kitchen packing an order for a rider (slow push-in on the still) | "pay staff, buy from suppliers." |
| 8–14 s | The notebook, calculator and cash on the counter | "Most days, that's five apps, a notebook… and a lot of reminding." |
| 14–20 s | She types on her phone and smiles (AI video) | "Taskiem puts it all in one place…" + an **example chat** (`sold 3 bags of rice 45,000 credit to Ada` → *Saved. Ada owes you ₦45,000.*) |
| 20–24.9 s | A wholesaler in his store room (AI video) | "Set it once, as a workflow…" + the workflow card (Every Friday 9am → Find who owes you → Send each their balance → With a way to pay) |
| 24.9–28.7 s | Golden hour, she relaxes in her doorway | "Taskiem. Run your business from the chat." |
| 28.7–33.5 s | Pine end card: wordmark, headline, `taskiem.ng` | "See how it works, at taskiem dot N G." |

## How it was made

- **Pictures:** ElevenLabs, GPT Image 2.5 (2K). Prompts follow the brand block: life scenes in Nigerian businesses, deep green accents, no text, no logos, no screens shown.
- **Motion:** ElevenLabs, LTX-2 Fast image-to-video (6 s clips at 1080p) for the shutter and store-room shots. The counter shot uses only the clip's first 1.4 s, then dissolves into a push-in on its still, because the clip jump-cuts at 1.6 s and 3.6 s. The kitchen shot is a push-in on the still alone, because in the clip the cook drops a takeaway pack into the rice pot. The notebook and golden-hour shots are push-ins on the stills.
- **Voice:** ElevenLabs v4, voice "Mgbeke – Warm Nigerian Female Ads" from the voice library.
- **Music:** ElevenLabs Music v2.5, an instrumental bed, ducked under the voice. Loudness −14 LUFS.
- **Words and the wordmark** were added afterwards, as the brief asks: Plus Jakarta Sans and JetBrains Mono, and the wordmark from `docs/brand/relay/`. The tool drew no text. ₦ is drawn in Inter, because Plus Jakarta Sans has no naira sign.
- The ElevenLabs project, where every piece can be edited and re-run, is the flow "Taskiem — cinematic launch ad" in the team's ElevenLabs workspace.

## Checks against the brief

- Says "built" and "see how it works", never "available now" or "live". No WhatsApp logo, number or app-store badge.
- Example chats are labelled **Example chat**. Ada is a made-up name from the brief.
- Lime is used only on pine (or the pine gradient), never on white or mist.
- The people are AI-generated and not real people. Before paid use, check every frame for stray artefacts.
- **Status: Ready.** Nothing in this set waits on a "Hold" condition.
