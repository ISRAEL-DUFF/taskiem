# Film: the story of Taskiem

Three minutes and a quarter, wide (1920 x 1080, 30 frames a second) and
upright (1080 x 1920), 29-30 December 2026. It tells what Taskiem is from the owner's side: the small jobs
round one sale, done by hand; the same sale on Taskiem; and why it can do
that: underneath, it is a workflow. In the look of the website and the help
page: deep pine, one line of light, phones in real 3D (three.js).

| Scene | What is said |
| --- | --- |
| `hand` | Saturday morning. One sale by hand, seven small jobs; forty times today |
| `sale` | The same sale on Taskiem, at Zuri Atelier: message, order, bill, money, receipt, stock, rider |
| `under` | Look underneath: When… Then… It is called a workflow. You decide once; Taskiem does it, every time |
| `kinds` | It works for every kind of business |
| `phones` | Techline Gadgets: "I have sent the money" is not the money. The receipt waits for the real payment |
| `bulk` | Gwarzo Distributors: who is late, and the reminders |
| `kitchen` | Ada's Kitchen: the rice runs low, the order is prepared, the owner says yes |
| `smarto` | Paying the supplier by name: `@bayo` |
| `boss` | A big payment waits for the owner |
| `night` | Where did the money go: in, out, and what does not add up |
| `wall`, `end` | Staff, pay day, bookings, school, wallet; the customers are still in their chats; Start with Taskiem |

It never says that Taskiem replaces the chats, and promises no hours saved.
"You decide, once" is there because the owner sets these things up first
(`sale` happens by itself only with "Accept every order by itself" on, which
`under` shows being turned on).

## What is real

Every phone screen is the app itself, drawn by
`mobile/test/film_story_test.dart` with stand-in answers in the server's own
shapes; the wall of phones is the app's own screenshot tests, drawn larger. The
businesses, people, numbers and amounts are made up, and agree with each
other: Nneka's ₦30,000 is the same order, bill, payment and receipt all along.
The papers, the workflow tiles, the slips, the SMS cards (the words of
`chase-overdue-invoices`), the bags of rice and the light are drawn for the
film and are not screens of the app.

## Making it again

```
W=<a work folder>
npm install                                       # here: three, esbuild and the fonts
TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_story_test.dart    # in mobile/
STORE_DIR=$W/store flutter test                      # in mobile/: the pictures on the wall (test/looks.dart)
python3 screens.py $W/films $W/store $W/screens
python3 timeline.py                               # every time in the film, from the phrases
node render.mjs $W/screens $W/frames --stills sale:12,under:18,cover:a    # look first
PAGES=3 node render.mjs $W/screens $W/frames      # every scene, or the ones named; frames already there are kept
python3 mix.py $W/mix.wav && python3 finish.py $W/frames $W/mix.wav $W/film.mp4
```

### Upright

The same scenes, set again for a phone held upright (1080 x 1920): the words
over the phone, the seven jobs in a grid seen from above, the workflow in two
columns. What differs is written in place, as `fit(wide, tall)`. The words stay
between 200 px from the top and 1,600 px, clear of what the apps draw there.

```
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall                             # a folder of its own
python3 finish.py $W/tall $W/mix.wav $W/story-upright.mp4                     # all of it: 3:15
export TIMELINE=timeline-short.json                                           # 2:59, for Reels and Shorts, which stop at three minutes:
python3 mix.py $W/short.wav && python3 finish.py $W/tall $W/short.wav $W/story-short.mp4    # without the wholesaler (bulk), and a shorter end
unset TIMELINE
python3 parts.py $W/story-upright.mp4 $W                                      # three parts for WhatsApp Status (90 s each at most)
```

`mix.py` cuts the voice only where the take is silent; the times in
`timeline.py` come from a transcript and are only a guide. Transcribe the
finished film to check that no word is lost or said twice.

`kit.js` holds the 3D parts (phones, papers, cards, the line of light, the
mark), `film.js` the scenes, `film.html` the grounds and the words over them.

The voice is ElevenLabs' "Mama Adunni - Warm Nigerian Storyteller", an AI
voice, in one take (`audio/voice.mp3`); the music is ElevenLabs' too: a ticking
piece while the work is done by hand (`audio/music-hand.mp3`), then the main
one (`audio/music-main.mp3`). The other sounds are made in `mix.py`; the chime
is `../smarto-card/audio/chime.mp3`.

The voice and music files (`audio/*.mp3`) are not in the repository: the founder
keeps them, in `taskiem-film-audio.zip`. Unzip it into the top folder of the
repository before running `mix.py`; the chime comes from `smarto-card`, which is
in the same zip.
