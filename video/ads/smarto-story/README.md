# Film: "Smarto", one name and then two

A vertical story film (1080 x 1920, 30 frames a second, with a storyteller's
voice, soft music and the sounds of the app) that teaches Smarto step by step.
It is one set of scenes, joined three ways (`CUTS` in `timeline.py`):

| File | What it is |
| --- | --- |
| `smarto-full` | The whole story in one go |
| `smarto-1-meet-smarto` | Part 1, with its own ending |
| `smarto-2-when-there-are-two` | Part 2, with its own opening (`remember`, not in the full film) and ending |
| `clip-money`, `clip-airtime`, `clip-rice`, `clip-invoice`, `clip-it-asks` | One moment each, for a Status or a Reel |

The star is **Smarto**; `@ade` is only its example. The story: Ade's guests
arrive at six and he is stuck on the road, so he calls Bisi, who cleans his
guest house. She has everything about him under one name. Later he opens a
second house, and there are two of everything.

| Step | What is taught | What Bisi types |
| --- | --- | --- |
| 1 Save it | One of each, under one name | `save ade: GTBank 0123455432`, then his phone, email and address |
| 2 Use it | No question, there is only one of each | `send 20k to @ade for groceries`, `recharge @ade N500 airtime`, `deliver 2 bags of rice to @ade`, `send a 50k invoice to @ade for cleaning services` |
| 3 Add another | The same way, the same name | `save ade: OPay 8129904410` … |
| 4 It asks which | Two fit, so it asks; one word answers | `opay`, `glo`, `oshodi`, `bookings` |
| 5 Or say which one | The word right after the name, and no question | `send 20k to @ade opay for groceries` … |

The strip at the top shows the step and what the Smarto holds (a `2` when it
holds two of a kind); the part being used is lit.

## What is real

Every phone screen is the app itself, played at its own speed, filmed by
`mobile/test/film_ad_smarto_story_test.dart`. Taskiem's answers are what the
server gives to these very messages (`api/smarto_two_test.go` keeps them so),
bank names, references and balances apart. The people, numbers and amounts are
made up. Moments are held longer to be read, and waits between two moments are
cut out; nothing is sped up. The guest houses, the road, the chat bubbles and
the tiles are drawn for the film and are not screens of the app.

Things the words must keep to:

- Taskiem asks which whenever two fit, and never picks by itself.
- Money and airtime go out only with Bisi's PIN; an order and an invoice only
  when she says yes.
- With two phones, the rider is given the main one, and the draft says which.
- It needs the server of 24 December 2026 or later (`opay`, `oshodi` and
  `bookings` as answers, and emails asked for an invoice).

## Making it again

```
W=<a work folder>
TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_ad_smarto_story_test.dart   # in mobile/
python3 ../smarto/screens.py $W/films $W/screens story- save@12:12 money@13:40 …   # each film with the time its chat shows
python3 timeline.py $W/films                                    # every time in the film
node render.mjs $W/screens $W/frames --stills save:3,money:9,cover:full   # look first
node render.mjs $W/screens $W/frames                            # every scene, or the ones named
for c in smarto-full smarto-1-meet-smarto …; do python3 mix.py $c $W/$c.wav; python3 finish.py $W/frames $c $W/$c.wav $W/$c.mp4; done
```

The voice is ElevenLabs' "Mama Adunni - Warm Nigerian Storyteller"
(`eleven_v4`), an AI voice, in two takes (`audio/one.mp3`, `audio/two.mp3`;
the time of each word in `audio/words.json`). The music is ElevenLabs' too.
