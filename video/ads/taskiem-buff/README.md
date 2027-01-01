# Film: Zero Buffering

Eight minutes (8:11), wide (1920 x 1080, 30 frames a second) and upright
(1080 x 1920), 1 January 2027. Made for Buff WiFi, a fibre internet company
in Port Harcourt, to show what an internet company does with Taskiem: an app of
its own in the chat its customers already use, and its whole back office.

The circle everybody knows from a film that stops is the picture of the whole
film: a **ring that turns while somebody waits, and closes when they don't**. It
turns round a film, a price, an engineer, a payment; Taskiem closes each one.
"You already took the buffering out of the internet. Now take it out of your
business."

After each moment the storyteller names the feature that did it and what Buff
gets, and its name comes up on a plate (`FEATURES` in `film.js`). The two halves
end with their names together: "How Buff grows" (`grow`) and "How Buff runs"
(`runs`).

| Scene | What is said |
| --- | --- |
| `circle` | You know this circle. Buff builds fibre so you never see it. But there is another kind of buffering |
| `make` | Buff describes its app in one sentence; Taskiem writes the first version; its word is `/buffwifi` |
| `find` | Boma has just moved to Woji. Searches "internet", finds Buff, asks: do you cover Woji? |
| `order` | The days that are really free, ₦42,000 from the wallet, booked, engineer given, on the way, live |
| `share` | The estate's group: one card, four neighbours |
| `night` | The plan ends, the line goes off at 11:40 at night, and is back at 11:41 |
| `cable` | A cable is cut, and everybody in Woji hears it from Buff first |
| `grow` | How Buff grows |
| `crew` | That Saturday from the inside: clocking in, the order on a form, photo, place and signature, a task in one line |
| `first` | The first of the month: every invoice by itself; who to switch off, approved by a person |
| `payday` | Payroll, checked, approved, paid; Tamuno's phone on the ladder |
| `runs` | How Buff runs |
| `zero` | One company, one chat. Nobody is waiting |

## What is real

- **Buff WiFi** is a real company; its plans and prices are from its own page.
  Its system is played by the test server in `demo/demo.patch`. Every person is
  made up, and so are their addresses at `buffwifi.ng`.
- **Every phone screen** is the app itself, drawn at 1170 x 2532 by
  `mobile/test/film_buff_test.dart` (in the patch) from a real server's answers
  (`demo/buff-answers.json`, `demo/office.json`).
- **The page where the app is made, and the workflows**, are the web's own, taken
  by `demo/web.cjs`.
- The film that stops, the router in the photo, the rooms, the laptop, the
  monitor, the ladder and the text messages are made for the film.

Before it is posted: Buff agrees to be in it, with made-up people; `/buffwifi` is
the word it wants; and it takes the first month's money when the installation is
booked.

The screens are of `main` at `9b9542652`.

## Making it again

```
W=<a work folder>
(cd ../taskiem-story && npm install)                  # three, esbuild and the fonts
# on main's code: git apply ../taskiem-sides/demo/demo.patch demo/demo.patch, run the test server (zz_buff, zz_crew), then
node demo/web.cjs make; node demo/web.cjs outage; node demo/web.cjs invoices
TZ=Africa/Lagos VIDEO_RATIO=3 ROUTER=<a photo> SIDES=<buff-answers.json> OFFICE=<office.json> VIDEO_DIR=$W/films flutter test test/film_buff_test.dart
python3 screens.py $W/films $W/screens $W/cap
python3 timeline.py                                   # every time in the film, from the phrases
cd ../taskiem-story; export FILM=../taskiem-buff
node render.mjs $W/screens $W/wide --stills order:42,zero:13,cover:a      # look first
PAGES=4 node render.mjs $W/screens $W/wide            # frames already there are kept
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall
SCREENS=$W/screens node $FILM/demo/trace.mjs crew     # when phones are pressed; then demo/sounds.py
python3 $FILM/mix.py $W/mix.wav
python3 finish.py $W/wide $W/mix.wav $W/zero-buffering.mp4
python3 finish.py $W/tall $W/mix.wav $W/zero-buffering-upright.mp4
```

The frames take about 5 GB a shape. With less room, draw one scene at a time
(`node render.mjs $W/screens $W/wide circle`), make its clip, and delete them.

## The sound

The voice is ElevenLabs' (eleven_v4, "Mama Adunni"), cut only in its own
silences (`a.segs`, `b.segs`, `c.segs`). Two pieces of music made for the film:
`out` for the customers' half and `in` for the company's. While a line is off the
music goes under, and comes back with it. Presses come from what the phones
really do (`figures/sounds.json`); the rest of the sounds are made in `mix.py`.

`audio/*.mp3` is not in the repository: the founder keeps it, in
`zero-buffering-audio.zip`. The chime comes from `smarto-card`, in
`taskiem-film-audio.zip`.
