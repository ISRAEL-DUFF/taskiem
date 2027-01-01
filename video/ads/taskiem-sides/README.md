# Film: Both Sides of Gorro

Nine minutes (8:54), wide (1920 x 1080, 30 frames a second) and upright
(1080 x 1920), 1 January 2027. Gorro, a leading fintech company, is the star:
**one side its customers see, one side they don't, and Taskiem on both.** Each
side is also a film of its own (`halves.py`).

After each moment the storyteller names the feature that did it and what Gorro
gets, and its name comes up on a plate (`FEATURES` in `film.js`; `NAMED` in
`timeline.py` says after which phrase). Each side ends with all of its names
together: "How Gorro grows" (in `grow`) and "How Gorro runs" (`runs`).

| Scene | What is said |
| --- | --- |
| `gorro` | This is Gorro. Its own app, customers every day. Where are the people who have never heard of us? Both sides |
| `musa` | Musa had never heard of Gorro. He finds it where he already chats and pays, sees who runs it and what it will know, adds it, and saves from his wallet |
| `tolu` | Tolu has saved with Gorro for years. Gorro knows her, sends a code, and all she has saved is there |
| `church` | Grace Chapel: one card in the group; money goes out when three people agree |
| `ajo` | Ngozi is in that church; the market women start an Ajo |
| `circle` | Emeka too; five friends, one trip. Seyi sends ₦25,000 from his bank |
| `grow` | The church, the market, the friends. That is how Gorro grows |
| `work` | More customers means more work. Round to the other side |
| `team` | Clocking in with one word, a task in one line, his record for the week |
| `pay` | Payroll: from a spreadsheet to tax and pension worked out, checked, approved, paid |
| `kemi` | Two spreadsheets every evening, looking for the one that doesn't match |
| `draw` | They draw that evening once, on Taskiem's canvas. Kemi goes home |
| `night` | Eleven o'clock. It starts by itself, and finds Seyi's ₦25,000 missing from the books. It asks |
| `morning` | Yes, it's ours. The manager approves. It goes into Gorro by itself. Yesterday balances |
| `runs` | How Gorro runs: clock in and tasks, payroll, workflows, approvals |
| `both` | Seyi's friends ask: everybody's money is in. Both sides of Gorro. One Taskiem |

## What is real

- **Gorro** is a real company and agreed to be in the film. Its system is played
  by the test server in `demo/demo.patch`. Every person is made up.
- **Every phone screen** is the app itself, drawn at 1170 x 2532 by
  `mobile/test/film_sides_test.dart` (in the patch) from a real server's answers
  (`demo/sides-answers.json`, `demo/office.json`).
- **The canvas** is the web builder's own cards and arrows, taken by
  `demo/web.cjs` of the workflow in `demo/close-the-day.wd.json`.
- The spreadsheets, rooms, city, cloth, suitcase, hall and lock screen are drawn
  for the film.

Before it is posted: Gorro is happy with "a leading fintech company" and the
made-up staff; `/gorro` works for everyone; and Discover shows apps (it does
once ten companies' apps are there).

The screens are of `main` at `9b9542652`.

## Making it again

```
W=<a work folder>
(cd ../taskiem-story && npm install)                  # three, esbuild and the fonts
# on main's code: git apply demo/demo.patch, run the demo server, then
node demo/web.cjs cards; node demo/web.cjs            # → $W/cap/web (its paths are at the top)
TZ=Africa/Lagos VIDEO_RATIO=3 SIDES=<sides-answers.json> OFFICE=<office.json> VIDEO_DIR=$W/films flutter test test/film_sides_test.dart
python3 screens.py $W/films $W/screens $W/cap
python3 timeline.py                                   # every time in the film, from the phrases
cd ../taskiem-story; export FILM=../taskiem-sides
node render.mjs $W/screens $W/wide --stills pay:42.5,night:17.5,cover:a   # look first
PAGES=4 node render.mjs $W/screens $W/wide            # frames already there are kept
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall
python3 $FILM/mix.py $W/mix.wav
python3 finish.py $W/wide $W/mix.wav $W/both-sides.mp4
python3 finish.py $W/tall $W/mix.wav $W/both-sides-upright.mp4
python3 $FILM/halves.py $W/both-sides.mp4 $W
```

## The sound

The voice is ElevenLabs' (eleven_v4, "Mama Adunni"), cut only in its own
silences (`a.segs`, `b.segs`, and `c.segs` for the lines that name the features). Three pieces of music made for the film (`see`,
`work`, `quiet`); `see` and `quiet` go back over some of their own bars to be long
enough (`again` and `piece`). The sounds are made in `mix.py`.

`audio/*.mp3` is not in the repository: the founder keeps it, in
`both-sides-audio.zip`. The chime comes from `smarto-card`, in
`taskiem-film-audio.zip`.
