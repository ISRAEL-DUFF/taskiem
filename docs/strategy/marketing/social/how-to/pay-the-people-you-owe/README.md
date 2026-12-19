# How to: Pay the people you owe

Episode 2 of Taskiem's how-to series. It is 76 seconds long and uses the real app recording of Ada's Kitchen paying three people.
It opens with the problem, then shows **three ways** to pay.
This is the "ways" form of the template: the header reads `WAY n OF 3`, with a three-part progress bar.

| File | What it is |
| --- | --- |
| `taskiem-howto-pay-people-you-owe-9x16.mp4` | 1080×1920, 76 s, −14 LUFS, cover embedded (Shorts, Reels, Status) |
| `taskiem-howto-pay-people-you-owe-16x9.mp4` | 1920×1080, 76 s, −14 LUFS, cover embedded (YouTube) |
| `thumb-16x9.jpg`, `thumb-16x9-1280x720.jpg`, `thumb-9x16.jpg` | Covers (the Musa Gas chat with "Pay this account") |

## Timing and script

| Time | Section | Voice |
| --- | --- | --- |
| 0–9.9 s | The problem: the chats list, with pine type | "Ada owes three people today: her rice supplier, a rider, and the gas man. Paying them shouldn't mean copying account numbers between apps." |
| 9.9–14.3 s | Title card: HOW TO / Pay the people you owe / on Taskiem, 3 ways | "Here's how to pay the people you owe on Taskiem. Three ways." |
| 14.3–33.3 s | **Way 1: Pay someone you've paid before.** Wallet, Send, Saved person, @bayo, ₦65,000, Stock bought, the confirm screen (first-payment warning), Pay, PIN, sent, Recent transactions | "Way one: someone you've paid before. On Wallet, tap Send, then Saved person. Pick them, type the amount, and say what it's for. Check the name, tap Pay, and type your PIN. It shows right away in your recent transactions." |
| 33.3–48.6 s | **Way 2: Just ask in your Taskiem chat.** "send 8k to @emeka for a delivery", the Ready to pay card, Check and pay, Pay, PIN, sent, the card says Paid | "Way two: just ask. Open your Taskiem chat, and type it in your own words. Taskiem gets the payment ready. Tap Check and pay. Confirm, type your PIN, and the card in the chat says Paid." |
| 48.6–66 s | **Way 3: Pay an account sent in a chat.** The Musa Gas message, Pay this account, the filled-in form, the confirm screen (fingerprint, Save as a beneficiary), Pay, sent, "Saved as @musa" | "Way three: an account sent in a chat. Under the message, tap Pay this account. The number, bank and amount fill in for you. Check the name, and tap Pay. Touch your fingerprint, and you're done. Musa Gas is saved for next time." |
| 66–71 s | Recap | "Saved people. Your own words. Any account in a chat." |
| 71–76 s | End card: logo and wordmark, "Pay anyone, the easy way.", taskiem.ng | "Taskiem. Pay anyone, the easy way." |

The narration file supplied with the footage (`narration-en.txt`) was used as a guide to what each part shows, not read word for word.

## Notes

- **Real bank names replaced:** the recording showed Wema Bank, Guaranty Trust Bank and Access Bank. Each one is redrawn as
  **Mulbos Bank**, a made-up name, in the app's own font (Inter), on every screen where it appears:
  - the wallet card;
  - the confirm and sent screens for Bayo, Emeka and Musa Gas;
  - the "Ready to pay" card;
  - the Musa Gas message and its preview in the chats list;
  - the "Which bank is it with?" field.

  Colours are sampled from each frame, so the patch also holds on screens dimmed behind a sheet. The code is in `_toolkit/ep2/banks.py`.
- **Checked against the code:** "Pay this account" fills in the number, bank and amount from the message (`mobile/lib/chat/pay_chip.dart`), and
  "Save as a beneficiary" is offered for a new account (`mobile/lib/chat/pay_sheet.dart`).
- **Made with ElevenLabs:**
  - voice: eleven_v4, Ifeoma Odumodu, one take;
  - music: Eleven Music, 90 s, light Afro-pop, at the template's lower level;
  - sound effects: tap, swoosh and chime, reused from episode 1.

  Credits: about 1,210 (voice 533, music 675).
