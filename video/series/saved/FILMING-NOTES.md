# Filming the saved things series

Read `video/series/FILM-GUIDE.md` and `video/series/REFILM-GUIDE.md` first (environment, the Film
API, the loop, and **the founder's rule: every step reproducible by a viewer in the real app**),
then [`WORKER-GUIDE.md`](WORKER-GUIDE.md) here (the shared stand-in world, the real routes and
labels, the film list) and [`PLAN.md`](PLAN.md).

## Rules specific to this series
- Films are named `saved-<name>` (frames in `<out>/saved-<name>/`), tests
  `mobile/test/film_saved_<name>_test.dart`. Shared helpers are in `film_saved_world.dart`; add your
  own routes in your own `film_saved_world_<x>.dart`, never in another worker's file.
- Do not edit `mobile/lib`, the app's own tests or other films.
- **Reach each screen by taps** from a tab (You › Settings › Saved things; Settings › Saved ›
  Saved things). Never open a sheet from test code. The chat words after "Taskiem says" are
  scripted with the server's exact wording from `engine/lang/messages/en.json`.
- Positioning: Taskiem sits beside WhatsApp and Telegram; never say it replaces them. No
  encryption claim beyond "account numbers are kept encrypted". No "save N hours".
- Payments by `@name`, airtime and data, and bills work fully: film them in full.
- Captions: 8 to 12 words, present tense, none shorter than 2 s, the first with `who:`
  ("Bisi · her phone" for her own list, "Bisi · Bisi's Bakes" for the business). No word about
  tests or stand-ins.
- Cuts to a second person's phone (Dami, Tolu) are fine.
- `flutter analyze` clean. One real render at a time (background). Compose a 9:16 preview and
  **look at stills** at the key moments (tap rings, keyboard, result), checking each caption
  against its frame.
- Report back: files, output folders, running time, captions with times, the real route to each
  screen, and every stand-in or difference.
