# Film: Did the money enter?

Under three minutes (2:46), wide (1920 x 1080, 30 frames a second) and upright
(1080 x 1920), 30 December 2026. It tells what reconciliation is for, from a
shop owner's side: money comes in through two makes of terminal, online and in
cash; nobody puts it in one place; Taskiem does. Made of the story film's parts
(`../taskiem-story`: phones and light in real 3D), with a set of its own: a
shop counter at closing time.

| Scene | What is said |
| --- | --- |
| `shop` | "Did the money enter?", all day. Then closing time: two machines, the alerts, the drawer, the notebook. It doesn't agree |
| `one` | The money came from everywhere, and nobody put it in one place. She connects her OPay and Moniepoint terminals and her online payments; the cash she types |
| `day` | One page: ₦433,000, and where it came from |
| `not` | What is not a sale: cash given out at the counter; Paystack's payout of yesterday's sales |
| `what` | What each payment was for: one matched by itself, one it asks about |
| `gone` | The sale that never reached her account; a late payout; a charge above what was agreed |
| `home` | She looks, locks the shop, and goes home |
| `end` | Start with Taskiem |

## The figures

Friday 27 November 2026, Halima Stores. They agree with each other everywhere:

- Counter 1, OPay: ₦186,500 (14 sales). Counter 2, Moniepoint: ₦119,200 (10
  sales) and ₦20,000 withdrawn, so the machine itself says ₦139,200. Online,
  Paystack: ₦85,000. Cash: ₦42,300. **Together ₦433,000.**
- Her notebook: 186,500 + 139,200 + alerts of 183,300 (the ₦85,000, and a
  ₦98,300 payout of yesterday's sales) + 22,300 left in the drawer (the
  ₦20,000 she gave out is gone from it) = ₦531,300: too much by the payout.

## What is real

Every phone screen is the app itself, drawn by
`mobile/test/film_money_test.dart` with stand-in answers in the server's own
shapes. The shop, its goods, the two plain terminals, the drawer, the notebook
and the alerts are drawn for the film, and so are the people and the amounts.

The film does not say more than the app does:

- only OPay's and Moniepoint's terminals connect; the others come in by a
  statement, so it never says "any POS";
- Taskiem does not find a missing terminal sale by itself: the owner says "I
  didn't get this", and Taskiem keeps it and writes the message;
- it never says that nothing is missing: proving the balance and closing the
  day are not built.

## Making it again

```
W=<a work folder>
(cd ../taskiem-story && npm install)                  # three, esbuild and the fonts
TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_money_test.dart    # in mobile/
python3 screens.py $W/films $W/screens
python3 timeline.py                                   # every time in the film, from the phrases
cd ../taskiem-story; export FILM=../taskiem-money
node render.mjs $W/screens $W/wide --stills one:14,home:9,cover:a      # look first
PAGES=4 node render.mjs $W/screens $W/wide            # about 35 minutes; frames already there are kept
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall
python3 $FILM/mix.py $W/mix.wav
python3 finish.py $W/wide $W/mix.wav $W/film.mp4
python3 finish.py $W/tall $W/mix.wav $W/film-upright.mp4
python3 parts.py $W/film-upright.mp4 $W               # three parts for WhatsApp Status
```

The voice is ElevenLabs' "Mama Adunni - Warm Nigerian Storyteller", an AI
voice, in one take (`audio/voice.mp3`); the music is ElevenLabs' too: a restless
piece while she counts (`audio/music-count.mp3`), then the main one
(`audio/music-main.mp3`). The other sounds are made in `mix.py`.

The voice and music files (`audio/*.mp3`) are not in the repository: the founder
keeps them, in `taskiem-film-audio.zip`. Unzip it into the top folder of the
repository before running `mix.py`; the chime comes from `smarto-card`, which is
in the same zip.
