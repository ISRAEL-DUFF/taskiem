# Film: Results night

Under three minutes (2:51), wide (1920 x 1080, 30 frames a second) and upright
(1080 x 1920), 30 December 2026. It tells what a school's results are like from
the teacher's side: at eleven at night the scripts are marked, and then comes
the part nobody sees. Made of the story film's parts (`../taskiem-story`:
phones and light in real 3D), with two sets of its own: a kitchen table under a
lamp, and a dark table at a pupil's home.

| Scene | What is said |
| --- | --- |
| `table` | Eleven at night, forty scripts, one red pen. Miss Ife has marked every one, "and now, the part nobody sees" |
| `sums` | The tests, the exam, add, write, forty times. Who came first? One number is wrong, and she starts again |
| `reads` | This term she reads them to her phone: a name, a score. The register fills |
| `asks` | "Seventy-four", where the exam is over seventy: it asks her. She checks the script: forty-seven. Nothing goes in until she says so |
| `others` | English sends a sheet, Science sends a sheet; it all comes together |
| `done` | Totals, grades, averages, who came first. Nobody touched a calculator |
| `head` | What stands out, who missed the exam, a word for each child. She approves, and she publishes |
| `card` | A report card in the school's name, with a code anybody can check |
| `home` | A phone lights up. Tobi's father reads it, reads it again, and calls his name |
| `end` | The lamp is off. Start with Taskiem |

## The figures

Bright Hill Academy, JSS 2A, First term 2026/2027, forty children. The scores
are made by `figures/class_test.go.txt` and everything else is **the app's own
sums on them** (`engine/schools`): totals, grades, averages, places, the report
card (a real PDF from `renderCards`), the family page and the page that checks
a card. `figures/class.json` is that result; the mark book, the sheets and the
class table in the film are drawn from it. Tobi Adeyemi: Mathematics 8 + 9 + 9 +
58 = 84; 78.4 on average, 3rd of 40. In the mark book his 84 is written 48, and
the places beside it are what that mistake makes them.

## What is real

Every phone screen is the app itself, drawn by
`mobile/test/film_results_test.dart` with stand-in answers in the server's own
shapes. The father's message is the server's wording (`resultWords` in
`engine/schools/resultsfamily.go`). The tables, the lamp, the scripts, the mark
book and the calculator are drawn for the film; the school and the people are
made up.

The film does not say more than the app does: it shows it asking when a score
cannot be right, it does not say that it hears every name, and it promises no
hours saved.

## Making it again

```
W=<a work folder>
(cd ../taskiem-story && npm install)                  # three, esbuild and the fonts
figures/make.sh $W/fig                                # the class, the report card, the family's pages
TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_results_test.dart    # in mobile/
python3 screens.py $W/films $W/screens $W/fig
python3 timeline.py                                   # every time in the film, from the phrases
cd ../taskiem-story; export FILM=../taskiem-results
node render.mjs $W/screens $W/wide --stills sums:7,home:9,cover:a      # look first
PAGES=4 node render.mjs $W/screens $W/wide            # frames already there are kept
TALL=1 PAGES=4 node render.mjs $W/screens $W/tall
python3 $FILM/mix.py $W/mix.wav
python3 finish.py $W/wide $W/mix.wav $W/film.mp4
python3 finish.py $W/tall $W/mix.wav $W/film-upright.mp4
python3 parts.py $W/film-upright.mp4 $W               # three parts for WhatsApp Status
```

The voices are ElevenLabs', both AI: the storyteller of the films before it
(`audio/narration.mp3`), and another for Miss Ife (`audio/miss-ife.mp3`), whose
reading the phone was filmed to. The music is ElevenLabs' too: `audio/night.mp3`
until she picks up her phone, then `audio/music.mp3`. The other sounds are made
in `mix.py`.

The voice and music files (`audio/*.mp3`) are not in the repository: the founder
keeps them, in `taskiem-film-audio.zip`. Unzip it into the top folder of the
repository before running `mix.py`; the chime comes from `smarto-card`, which is
in the same zip.
