# Refilming a series on the frozen app (read with FILM-GUIDE.md)

The app is frozen at **main 5436991b** (the branch contains it). Every film in a series is re-rendered against
the current app: its calm look, its chat cards, the new bottom bar (Chats, Wallet, Orders, Discover for people;
Home, Chat, Money, Orders, Menu on the web back office), Money as a round button on the Wallet card.

## Environment (this container)
```sh
export PATH=/tmp/claude-0/s/815337669000/scratchpad/sdk/flutter/bin:$PATH CI=true FLUTTER_SUPPRESS_ANALYTICS=true BOT=true TZ=Africa/Lagos
cd <your worktree>/mobile && flutter pub get --enforce-lockfile      # once
```
(The scratchpad paths in FILM-GUIDE.md are from an older container; use these.) Film frames go to the shared
folder `/tmp/claude-0/s/815337669000/scratchpad/films/<series>/<film name>/`. **Never delete or overwrite a folder
you did not create.** Dry run: `VIDEO_DRY=1 VIDEO_DIR=<out> flutter test test/<file>`; real render in the
background, one at a time, `--timeout 40m`.

## What to do
- You own your film tests: edit them in place to fix routes. Do not edit `mobile/lib`, other films' tests or shared
  world files (copy a world file to a unique name if you must change it). Keep each film's name.
- Where the dry run fails, find what changed in the real route (read the screen's code in `mobile/lib`, the
  app's own test) and film the real current route. Never fake a route or invent a screen; if a step no longer
  exists, film what is real and report it.
- Founder's rule: every step a real button a viewer can repeat; captions match the frame; 8 to 12 words, none
  under 2 s, the first with `who:`; no word about tests or stand-ins in captions.
- **Payments work fully in the app** (founder): a customer pays a business inside the app by bank transfer
  (the order card's Pay by transfer: bank, number, name with Copy, exact amount, time left, follows the payment)
  or Pay from my wallet (Confirm, then PIN/fingerprint/passkey, receipt). The business side matches payments
  (Money, To match, Money matched, receipts). Never say or imply payments do not work. Paying other people (Pay
  sheet to a person, Send, Withdraw, payroll) is held until the security review.
- Compose a 9:16 preview: `python3 video/phone/compose.py --frames <out>/<film> --out <out>/<film>.mp4 --captions --time <clock>`
  and **look at stills** of the opening, each key tap and the result. Choose `--time` so the phone clock is after
  every time the app prints.
- Report per film: test file, frames folder, running time, the compose `--time`, captions with times, the real route
  (exact labels), and what differs from the old film. Do not commit. Disk is limited: remove only your own temp files.
