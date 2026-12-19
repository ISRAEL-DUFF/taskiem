# How to: Order together

The first video in Taskiem's how-to series. It is about 70 seconds long and uses the real app recording (the Office lunch group ordering from Ada's Kitchen).
It opens with the problem, then teaches the feature in six numbered steps.

| File | What it is |
| --- | --- |
| `taskiem-howto-order-together-9x16.mp4` | 1080×1920, 70 s, −14 LUFS, cover embedded (Shorts, Reels, Status) |
| `taskiem-howto-order-together-16x9.mp4` | 1920×1080, 70 s, −14 LUFS, cover embedded (YouTube) |
| `thumb-16x9.jpg`, `thumb-16x9-1280x720.jpg`, `thumb-9x16.jpg` | Covers |

## Structure (the series template)

| Time | Section | Voice |
| --- | --- | --- |
| 0–8.4 s | The problem: the group chat, with large pine type on mist | "Office lunch. Everyone wants something different… and one person ends up collecting orders, and chasing money." |
| 8.4–12 s | Title card on pine: HOW TO / Order together | "Here's how to order together on Taskiem." |
| 12–20 s | Step 1: Start it in your group chat | "In your group chat, tap the button beside the message box, then Order together." |
| 20–26.4 s | Step 2: Pick the business | "Pick the business. A basket appears in the chat, for everyone." |
| 26.4–34.5 s | Step 3: Everyone adds their own items | "Everyone taps Add my items, and puts in what they want." |
| 34.5–42.6 s | Step 4: Check who wants what, then close | "See who wants what. Choose pick-up or delivery, then close the basket." |
| 42.6–50.3 s | Step 5: Place it and choose who pays | "Place the order, and choose who pays: you pay all, or each pays their share." |
| 50.3–60 s | Step 6: Pay from your wallet | "Pay from your wallet, with your PIN. Done." |
| 60–65 s | Recap: three ticked lines | "One basket. Everyone's order. One payment to the business." |
| 65–70 s | End card: logo and wordmark, line, taskiem.ng | "Taskiem. Order together, the easy way." |

### Layout

- **The pine panel:** it rises for the title, shrinks into the step header (on top in 9:16, a left panel in 16:9), then fills the screen again for the recap.
- **Step header:** shows "STEP n OF 6" in lime, the step title in white, and a six-part progress bar.
- **Camera:** zooms gently onto each tap. The app's own tap rings show where to press.
- **Sound:** a soft tap sound plays on each press, a swoosh on each step change, and a chime when the payment succeeds.

## Notes

- **The step 1 button:** in the code it is "the +" of a people chat, but on screen it is the four-square button beside the message box, so the voice describes it that way.
- **Wording matches the app (`api/people_baskets.go`, `mobile/lib/chat/basket.dart`):** the holder closes and places the basket, and the placer chooses "I'll pay all" or "Each pays their share". Each share is that person's items plus an equal part of the delivery.
- **Brand:** lime appears only on pine. Names are from the demo (Office lunch, Ada's Kitchen, Bola Ige, Kemi Ade). There are no generated pictures.
- **Made with ElevenLabs:** the voice is eleven_v4, Ifeoma Odumodu (Nigerian narrator). The music is Eleven Music (light Afro-pop, eased to 70 s, kept low under the voice), and the sound effects are tap, swoosh and chime.
