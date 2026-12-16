# Taskiem pitch for a parfait business

Two videos that sell Taskiem to the owner of a fresh-fruit parfait shop. Both show the real Taskiem app running
a demo shop, Berrybowl Kitchen. Berrybowl, its people (Bisi, Tunde, Sam, Ibrahim, Chiamaka), dishes and prices are
made up for the demo; any likeness to a real business is by chance.

There are no captions, boxes or frames around the footage. The phone is lifted off its plain backdrop and set on a
softly blurred scene, and the camera moves in to wherever the action is on the screen. The only words on screen
are the Taskiem wordmark (opening and end) and taskiem.ng (end card).

## The videos

| File | What it is | Length |
| --- | --- | --- |
| `taskiem-berrybowl-ad-9x16.mp4` | The ad, vertical, for Status, Reels and TikTok | 0:37 |
| `taskiem-berrybowl-ad-16x9.mp4` | The ad, widescreen | 0:37 |
| `taskiem-berrybowl-short-16x9.mp4` | The short pitch, widescreen, for the meeting | 1:42 |
| `taskiem-berrybowl-short-9x16.mp4` | The short pitch, vertical, to send on a phone | 1:42 |
| `taskiem-berrybowl-pitch-16x9.mp4` | The full walkthrough, widescreen | 6:14 |
| `taskiem-berrybowl-pitch-9x16.mp4` | The full walkthrough, vertical | 6:14 |

The two full walkthroughs are not in the repository because of their size; they were sent in the conversation.

### The ad

1. A layered berry parfait. "Your parfaits are made fresh every morning."
2. The owner at her counter. "With Taskiem, your whole business can run just as smoothly."
3. Ordering on the shop's own page and in the chat. "Customers order from your own page, or right in the chat."
4. The account number, the card turning Paid, the order showing paid. "They pay by transfer, and Taskiem matches
   the money to the order. By itself."
5. Accept, then Completed. "Your team accepts it, sends a rider, and follows it to the door."
6. A counter sale, then the shift handover. "At the counter, every sale is recorded. At closing, the shift adds
   itself up."
7. The morning briefing. "And every morning, your briefing is waiting. Sales, what's owed, what's running low."
8. End card. "Taskiem. Run your business beside your chats."

### The short pitch

Made because the full walkthrough felt long. It keeps one or two moments from each chapter, plays the footage up to
2.6 times faster where she types or scrolls, and narrates what Taskiem does for the owner rather than every tap:

- "Running a parfait business? Taskiem's got you covered."
- Your customer orders from your own page or the chat, checks out, gets an account number made for her order, and
  the order shows Paid the moment her transfer lands.
- Taskiem matches the money to the order by itself and sends the receipt.
- The paid order lands in your chat; one tap to accept, assign a rider, follow it to the door with a photo.
- The counter sale, the shift added up at closing (₦500 short), the morning briefing, reordering stock, and the
  weekly money check that flags fee leaks.
- "Taskiem. Run your business beside your chats."

### The full walkthrough

It follows one order from first tap to the owner's money, then the rest of the day, in five chapters. A
cinematic scene opens each chapter: the customer at home (ordering and paying), the owner at her counter (the money
arrives), a rider at the door (the team takes over) and the kitchen at work (the rest of the business). It opens
with "This is Taskiem, running a parfait business from first order to last." and closes on the Taskiem end card.
The narration is the English column of the package's `narration.md`, lightly smoothed for speech; each line plays
at the moment its action happens on screen.

## How it was made

- **Footage:** the screen recordings from the package (9:16 footage, used for both shapes), unchanged.
- **Narration:** ElevenLabs, eleven_v4, voice Mgbeke (warm Nigerian female).
- **Music:** ElevenLabs Eleven Music, a 90-second instrumental Afro-house underscore, looped for the main video
  and ducked under the voice.
- **Scenes:** ElevenLabs image generation (gpt-image-2.5): the parfait, the customer, the owner, the rider and the
  kitchen team. All the people are made up; no text, logos or number plates are in the pictures.
- **Edit:** composited frame by frame in Python, 30 fps, H.264 with AAC audio at about -14 LUFS.

## Checks

- Never says "available now" or "live"; no claims about hours saved, customer numbers or testimonials.
- No captions on screen; the only words are the Taskiem wordmark and taskiem.ng.
- No real brands, logos or number plates in the generated pictures.
