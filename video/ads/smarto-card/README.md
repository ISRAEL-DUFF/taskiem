# Film: "Smarto", with /smarto, in 3D

The Smarto story again (`../smarto-story`), refilmed on 29 December 2026 for
the app's open look and `/smarto` in the chat: new narration, new music, and
new graphics, a little clay world in real 3D (three.js). Vertical, 1080 x 1920,
30 frames a second. One set of scenes, joined several ways (`CUTS` in
`timeline.py`):

| File | What it is |
| --- | --- |
| `smarto-full` | The whole story in one go |
| `smarto-1-one-name` | Part 1: make one, use it |
| `smarto-2-when-there-are-two` | Part 2: add another; it asks which; or say which |
| `clip-…` | One moment each, for a Status or a Reel |

The star is **Smarto**; `@ade` is only its example, and is not on the covers.

| Step | What is taught | What Bisi does |
| --- | --- | --- |
| 1 Make it | One word starts it | `/smarto`, New Smarto, his name, then his account, phone, email and address; Save Smarto |
| 2 Use it | One of each, so no question | Pay and Airtime under the card, and only the amount; `deliver 2 bags of rice to @ade`, `Invoice @ade 50k for cleaning services rendered` |
| 3 Add another | The same Smarto | `/smarto add ade`, Account; or in one line, `/smarto add ade 09051238890` … |
| 4 It asks which | Two fit, so it asks; one word answers | `opay`, `glo`, `oshodi`, `bookings` |
| 5 Or say which | The word right after the name | `send 20k to @ade opay for groceries` … |

The four tiles over the phone are what his Smarto holds. A tile that is used
leaves its place and lands on the words it filled in; one she puts in rises
out of the screen.

## What is real

Every phone screen is the app itself, played at its own speed, filmed by
`mobile/test/film_ad_smarto_card_test.dart`. Taskiem's answers are what the
server answered to these very messages on 29 December 2026
(`mobile/test/film_assets/smarto-answers.json`), ids, times and the checked
name apart. The people, numbers and amounts are made up. Moments are held
longer to be read, and stretches of typing and waiting are cut out; nothing is
sped up. The houses, the road, the chat bubbles, the card that opens and the
tiles are drawn for the film and are not screens of the app.

## Making it again

```
W=<a work folder>
npm install                                                     # here: three and esbuild
TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_ad_smarto_card_test.dart   # in mobile/
python3 ../smarto/screens.py $W/films $W/screens card- make@12:12 money@13:40 airtime@14:25 rice@15:10 invoice@16:45 add@09:15 \
  ask-money@10:05 ask-airtime@10:40 ask-rice@11:20 ask-invoice@12:10 say-money@14:05 say-airtime@14:30 say-rice@15:15 say-invoice@16:20
python3 timeline.py $W/films                                    # every time in the film
node render.mjs $W/screens $W/frames --stills make:3,money:9,cover:full   # look first
PAGES=4 node render.mjs $W/screens $W/frames                    # every scene, or the ones named
for c in smarto-full smarto-1-one-name …; do python3 mix.py $c $W/$c.wav; python3 finish.py $W/frames $c $W/$c.wav $W/$c.mp4; done
```

`kit.js` holds the 3D parts (tiles, letters, houses, cars, people), `film.js`
the scenes and the phone, `ad.html` the words over them. `letters.json` is DM
Sans (the app's title face, SIL Open Font License) as outlines for the solid
letters.

The voice is ElevenLabs' "Mama Adunni - Warm Nigerian Storyteller"
(`eleven_v4`), an AI voice, in two takes (`audio/one.mp3`, `audio/two.mp3`;
the time of each word in `audio/words.json`). The music is ElevenLabs' too, at
100 beats a minute: `mix.py` goes back over whole bars, so it ends with the cut.

The voice and music files (`audio/*.mp3`) are not in the repository: the founder
keeps them, in `taskiem-film-audio.zip`. Unzip it into the top folder of the
repository before running `mix.py`; nothing else needs them.
