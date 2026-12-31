# Film: Give it a word

Under three minutes (2:52), wide (1920 x 1080, 30 frames a second) and upright
(1080 x 1920), 30 December 2026. It shows the workflow builder on the web, and
what no chat app or shop app gives a business: **a button of its own, that runs
its own rules**. Kemi has a printing press; Dayo runs its workshop. She builds
"My expense" on the canvas, gives it the word `/my-expense`, and it is on his
phone. Made of the story film's parts (`../taskiem-story`: phones and light in
real 3D).

| Scene | What is said |
| --- | --- |
| `calls` | "Madam, diesel." "Madam, the generator." Sometimes she is driving; sometimes she says yes, and nobody writes it down |
| `missing` | Under fifty thousand, just buy it; over, ask me first. No app comes with a button for that. So Kemi builds one |
| `canvas` | The builder: what starts it and what it asks, a question, ask the owner, save it, tell the accountant. No code; and a step for code too |
| `test` | She tests it: a tick for every step that runs. Nothing is sent, no money moves |
| `word` | Use it from chat; a word: my-expense. Publish. The empty place has its button |
| `small` | Dayo: `/my-expense diesel 4500`. Not over fifty thousand, so straight through. Saved, and the accountant knows |
| `big` | `/my-expense generator repair 85000`. Same word, different road: it stops, and it waits |
| `kemi` | She sees what it is for and how much, and approves; it carries on from where it stopped |
| `many` | Restock, Damage, Visit; and those that need no word: a payment, an order, a form, every Monday at nine |
| `end` | Build it once. Give it a word. Start with Taskiem |

## What is real

- **The canvas** is the web builder's own. `builder/my-expense.json` is the
  workflow, saved, tested and published on a real server; `builder/capture.cjs`
  opens it in the real builder (dark theme) and takes each card, label, pane and
  the window large and by itself; `figures/graph.json` has where each stands and
  the arrows' own paths. The film puts each card on a slab in the same place.
  The seven others in `many` are real drafts too (`builder/others.py`).
- **The word's panel**, the test's line ("3 steps ran with a sample. Nothing was
  sent.") and "Live" are the builder's.
- **The run** is what that server answered when Dayo ran it with 4,500 and with
  85,000, and when the owner approved (`builder/run.py`,
  `figures/server-answers.json`; names and times apart).
- **Every phone screen** is the app itself, drawn by
  `mobile/test/film_word_test.dart` from those answers.

The press, the car, the notes and the plate of keys are drawn for the film, as
is the accountant's notice (its words are the workflow's). The business and the
people are made up. `/expense` cannot be a word of one's own (it is kept for
Taskiem's), which is why it is `/my-expense`.

## Making it again

```
W=<a work folder>
(cd ../taskiem-story && npm install)                  # three, esbuild and the fonts
# with a demo server running: builder/my-expense.json posted and published, then
node builder/capture.cjs cards; … many, shell, panels, word, live      # → $W/cap
TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_word_test.dart    # in mobile/
python3 screens.py $W/films $W/screens $W/cap
python3 timeline.py                                   # every time in the film, from the phrases
cd ../taskiem-story; export FILM=../taskiem-word
node render.mjs $W/screens $W/wide --stills canvas:14,many:12,cover:a  # look first
PAGES=4 node render.mjs $W/screens $W/wide            # frames already there are kept
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall
python3 $FILM/mix.py $W/mix.wav
python3 finish.py $W/wide $W/mix.wav $W/word.mp4
python3 finish.py $W/tall $W/mix.wav $W/word-upright.mp4
python3 parts.py $W/word-upright.mp4 $W/word-upright  # WhatsApp Status, under 90 seconds each
```

## The sound

The voice is ElevenLabs' (eleven_v4, "Mama Adunni"), one take, cut only in its
own silences. Two pieces of music made for the film (`audio/calls.mp3` until the
canvas opens, `audio/music.mp3` after). The sounds are made in `mix.py`.

The voice and music files (`audio/*.mp3`) are not in the repository: the founder
keeps them, in `taskiem-film-audio.zip`. Unzip it into the top folder of the
repository before running `mix.py`; the chime comes from `smarto-card`, which is
in the same zip.
