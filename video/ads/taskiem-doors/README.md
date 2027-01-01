# Film: Two Doors

Four and a quarter minutes (4:16), wide (1920 x 1080, 30 frames a second) and
upright (1080 x 1920), 31 December 2026. It shows business apps (pull request
335): **a company's own `/name` in everyone's Taskiem chat**. The big company
plugs in what it has; the small one makes what it needs; their customers see
the same thing.

| Scene | What is said |
| --- | --- |
| `doors` | Two businesses. One has engineers and a system that works; the other a chair, a mirror and a phone that won't stop ringing |
| `gorro` | This is Gorro. It all works, and now it opens one more door |
| `plug` | One address and a key. Taskiem asks; Gorro's own system answers |
| `tolu` | `/gorro`, the account she already has, then she just says it: "save 5k with gorro for rent" |
| `ajo` | Eight market women: a card in their group, one by one they join; who has paid, whose turn it is |
| `circle` | Five friends, one trip: whoever asks sees how close they are |
| `cluster` | One purse, three people guard it. All three agree, and the money moves |
| `turn` | But what if all you have is your hands, and your phone? |
| `chair` | Morenike's hands are in somebody's hair, and there is a notebook somewhere |
| `sentence` | One sentence; Taskiem writes the first draft: commands, a table, workflows |
| `mirror` | The code, where every customer looks |
| `night` | Eleven is taken, so it tells Bisi what is free. Booked. And Morenike? Asleep |
| `morning` | Saturday is already filled in. The notebook was under a towel |
| `end` | A name you can type, a business that answers. Start with Taskiem |

## What is real

- **Gorro** is a real company and agreed to be in the film. Its system is played
  by the demo in `demo/demo.patch`, in the shape a company's system answers
  Taskiem. Post the film only once `/gorro` works for everyone.
- **Every phone screen** is the app itself, drawn at 1170 x 2532 by
  `mobile/test/film_doors_test.dart` (in the patch) from a real server's answers
  (`demo/answers.json`; names, week numbers and times apart).
- **The web's parts** (Your app, Connection, Try a request, Make your app, the
  bookings table, the workflow) are taken of the real pages by `demo/web.cjs` and
  `demo/salon.cjs`.
- The bookings table is shown twice: before Bisi booked (without the newest row)
  and in the morning.
- Morenike's Chair and every person are made up. The rooms, coins and lock
  screen are drawn for the film.

The screens are of 335 at `5556941cd`. If one changes before it is merged,
film that one again.

## Running the two examples

`kit/` is the same two examples for real use on a live Taskiem: a pretend Gorro to
put online, and the salon's app. Start with [`kit/GUIDE.md`](kit/GUIDE.md).

## Making it again

```
W=<a work folder>
(cd ../taskiem-story && npm install)                  # three, esbuild and the fonts
# on 335's code: git apply demo/demo.patch, run the demo server, then
node demo/web.cjs …; node demo/salon.cjs …            # → $W/cap (their ports are at the top)
TZ=Africa/Lagos VIDEO_RATIO=3 DOORS=<answers.json> VIDEO_DIR=$W/films flutter test test/film_doors_test.dart
python3 screens.py $W/films $W/screens $W/cap
python3 timeline.py                                   # every time in the film, from the phrases
cd ../taskiem-story; export FILM=../taskiem-doors
node render.mjs $W/screens $W/wide --stills ajo:13,night:12,cover:a   # look first
PAGES=4 node render.mjs $W/screens $W/wide            # frames already there are kept
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall
python3 $FILM/mix.py $W/mix.wav
python3 finish.py $W/wide $W/mix.wav $W/doors.mp4
python3 finish.py $W/tall $W/mix.wav $W/doors-upright.mp4
python3 parts.py $W/doors-upright.mp4 $W/doors-upright  # WhatsApp Status, under 90 seconds each
```

## The sound

The voice is ElevenLabs' (eleven_v4, "Mama Adunni"), cut only in its own
silences (`audio/narration.sil`). Two pieces of music made for the film
(`audio/gorro.mp3`, `audio/salon.mp3`). The sounds are made in `mix.py`.

The voice and music files (`audio/*.mp3`) are not in the repository: the founder
keeps them, in `two-doors-audio.zip` (`voice-take-1-used` is `narration.mp3`,
`voice-night-used` is `night.mp3`, `music-gorro` and `music-salon` are
`gorro.mp3` and `salon.mp3`). The chime comes from `smarto-card`, in
`taskiem-film-audio.zip`.
