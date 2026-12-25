# Ad: "One name" (paying with a Smarto)

A finished 46-second vertical ad (1080 x 1920, 60 frames a second, with voice,
music and sounds) that also teaches: save someone's two accounts under one
@name, say the payment, check it, PIN, sent.

| Time | What is seen | What is said |
| --- | --- | --- |
| 0–5.5 | Ade's two cards turn over and change places, as in a shell game | Ade has two bank accounts. And you? You never remember which one is which. |
| 5.5–11.5 | Taskiem: `save ade: OPay 8031234567`, "group them under @ade?", Save | So save him once. On Taskiem, two accounts become |
| 11.5–14.4 | The cards meet on the music's drop and become **@ade** | ONE name. We call it a Smarto. |
| 14.4–26.5 | `send 20k to @ade for lunch`; Taskiem asks which; `opay`; Check and pay | Now, just say it. … Taskiem doesn't guess. It asks. You say, Opay. |
| 26.5–34.4 | Confirm (the name, the amount), the PIN, Transfer successful | Check the name. Check the amount. Your PIN. And it's sent! |
| 34.4–40 | `send 5k to @ade opay for fuel`: straight to the card | In a hurry? Say it all in one line. No questions asked. |
| 40–46 | The end card, taskiem.ng | One name. Every account. Start with Taskiem. |

## What is real

Every phone screen is the app itself, filmed by
`mobile/test/film_ad_smarto_test.dart` with the server's own words
(`engine/lang/messages/en.json`). The pieces that rise off the glass are cut
from those same pictures. People, numbers and amounts are made up. The two
bank cards are drawn for the ad and are not a screen of the app.

- With two accounts that fit, Taskiem **always asks** which
  (`engine/saved/smart.go`); naming one after the @name skips the question
  (`api/saved_smart_requests_test.go`). Do not say it picks a main one.
- The receipt shows a ₦25 fee, the example in `docs/spec/chat-pay-people.md`:
  a transfer to a bank is not free, so no "free" anywhere.

## Making it again

`timeline.py` holds every time in the ad: the voice, headlines, camera, taps,
sounds. Change it there and both picture and sound follow.

```
VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_ad_smarto_test.dart   # in mobile/: the footage
python3 screens.py $W/films $W/screens      # whole phone screens
python3 timeline.py                         # timeline.json
node render.mjs $W/screens $W/frames        # the pictures (--stills 1.2,5 to look first)
python3 mix.py $W/audio $W/mix.wav          # the sound
python3 finish.py $W/frames $W/mix.wav smarto-ad.mp4
```

The voice is ElevenLabs' "Ifeoma - Bold Nigerian Ads" (`eleven_v4`), an AI
voice; the music `eleven_music_v2_5`; four sounds `eleven_text_to_sound_v3`;
the rest are made in `mix.py`. `audio/` keeps the ones used. "Opay" is sent as
`/ˈoʊ ˈpeɪ/`: written plainly it was read as "ope".

For WhatsApp: the same film at 720 x 1280, 30 frames a second, about 2.3 Mbit/s
(under 16 MB).
