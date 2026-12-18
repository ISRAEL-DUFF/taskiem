# "The Launch": 30-second Taskiem ad for gadget shops

A tech-keynote style ad: Taskiem presented the way a flagship phone is launched. A dark studio, light sweeps, a deep
narrator, and the real Taskiem app (a gadget shop, Techline Gadgets) shown on a phone that tilts in 3D while lime
callout lines draw onto each feature. Deliberately different from the bright, beat-cut product ad.

| File | Shape |
| --- | --- |
| `taskiem-launch-gadgets-9x16.mp4` | Vertical, for Status, Reels and TikTok |
| `taskiem-launch-gadgets-16x9.mp4` | Widescreen |
| `thumbnail-9x16-1080x1920.png` | Cover for the vertical ad (also embedded in the video) |
| `thumbnail-16x9-1920x1080.png` | Cover for the widescreen ad (also embedded in the video) |
| `thumbnail-16x9-1280x720.jpg` | The widescreen cover at YouTube's thumbnail size |

## Shot by shot

| Time | Picture | Voice |
| --- | --- | --- |
| 0–6.6 s | Pitch-black studio: an unbranded phone turns to face us as a strip of light glides over it (AI video) | "Every gadget shop has one device it will never sell." |
| 6.6–8 s | A white bloom; the phone's screen powers on to the Taskiem chat | "The one that runs the shop." |
| 8–10.7 s | 01 / STOCK. The Nova X5 stock grid, every colour and storage size | "Stock. Every colour, every size." |
| 10.7–13.3 s | 02 / ORDERS. A customer's message becomes an order card, ₦185,000, Ready to confirm | "Orders. Straight from the chat." |
| 13.3–16 s | 03 / PAYMENTS. A ₦1,200,000 transfer matched to its invoice | "Payments. Matched to the invoice." |
| 16–18.7 s | 04 / RESELLERS. A reseller's counter-offer, ₦3,450,000 | "Resellers. Haggling, handled." |
| 18.7–21.3 s | 05 / APPROVALS. Approve it? First payment to a new supplier account | "Approvals. Nothing leaves without your OK." |
| 21.3–24 s | A slow glide along a dark shelf of unbranded gadgets (AI video) | "Built for the way you sell." |
| 24–30 s | A light flare streaks across; the wordmark, "The gadget that runs your gadget shop.", taskiem.ng | "Taskiem. The gadget that runs your gadget shop." |

Each feature lasts one bar of the 90 BPM score, with a sub-bass hit on every bar.

## How it was made (ElevenLabs)

- **Voice:** eleven_v4, Chris D Razor (deep Nigerian baritone); lines cut at real pauses and placed on the bars.
- **Music:** Eleven Music, a dark tech-launch score (used from 2.64 s so its drop lands on the first feature).
- **Sound effects:** light sweep, screen power-on, sub-bass hits, UI blips, the logo-reveal impact.
- **Pictures:** gpt-image-2.5 start frames, animated with Kling 3 Pro (the hero phone turn, the shelf glide).
  Both clips were checked frame by frame: one consistent phone, nothing morphing.
- **Edit:** composited frame by frame in Python: phone cut out of the app recording, perspective tilt, light
  sweeps, callout lines, spec-sheet type in Plus Jakarta Sans and JetBrains Mono, the reversed wordmark.

## Checks

- No logos, brand names or text in the AI shots; the products are unbranded.
- Lime only on dark pine; no claims about time saved, customer numbers or testimonials; nothing says "available now".
- Techline Gadgets and the people in the app footage are taken to be a made-up demo business, like Berrybowl.
