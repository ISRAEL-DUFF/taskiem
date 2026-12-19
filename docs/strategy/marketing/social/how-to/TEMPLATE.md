# Taskiem how-to videos: template and flow

Every how-to teaches one task in Taskiem. It opens with the problem, then shows the fix on the real app in numbered steps.
It is sleek and vibrant like the ads, but its job is to teach.
The first one, [`ordering-together/`](ordering-together/), is the reference build; copy it.

---

## 1. The template

### Length and formats

- **Length:** 55–75 s. Aim for 6–9 s per step; no step under 5 s.
- **Formats:** 9:16 (1080×1920), for Shorts, Reels, Status and TikTok, and 16:9 (1920×1080), for YouTube. Both are 30 fps, H.264 CRF 17, AAC 256k, at −14 LUFS.
- **Steps:** 3 to 7. If a task needs more, split it into two videos.
- **The "ways" form:** when a task can be done more than one way (episode 2, paying people), each way is one section.
  The header reads `WAY n OF N`, with an N-part progress bar, and each way's voice still names every tap in order.
  Such a video may run to about 80 s.

### Structure

| Part | Time (approx.) | Picture | Voice |
| --- | --- | --- | --- |
| **1. The problem** | 0–8 s | The real app at the scene of the problem. Big pine type on mist, two short beats. | Who is stuck, and why it hurts, in two short lines. |
| **2. Title card** | 8–12 s | A pine panel rises: `HOW TO` (lime, mono), the task name (white, ExtraBold), "on Taskiem, in N steps", the wordmark | "Here's how to {task} on Taskiem." |
| **3. Steps 1…N** | 12 s to N×7 s | The pine panel becomes the step header. The phone shows the real recording, with the camera zooming onto each tap. | "Step one. {what to tap / what happens}." |
| **4. Recap** | 5 s | The panel fills the screen again: three lines, each with a lime tick | Three short benefit lines, each landing as its tick appears |
| **5. End card** | 5 s | **The logo lockup**: the Relay mark beside the reversed wordmark. Then one closing line (white) and `taskiem.ng` (lime, mono). | "Taskiem. {closing line}." |

### Writing the script

- **The problem:** a real, everyday scene ("Office lunch. Everyone wants something different…") and the pain in plain words.
  No statistics and no "Tired of…?".
- **Each step:** start with "Step one.", "Step two." and so on. Then give **one action** and **one result**. Name buttons exactly as they appear
  on screen ("Add my items", "Close the basket"). Describe a button by what the viewer **sees**, not by its name in the code:
  the code's "+" was a four-square icon on screen, so the voice says "the button beside the message box".
- **Step titles:** at most 5–6 words, starting with a verb: "Pick the business", "Pay from your wallet".
- **Recap:** three short lines that build: "One basket. Everyone's order. One payment to the business."
- **Closing line:** "Taskiem. {Task}, the easy way." or a line of similar weight.
- **Brand rules:**
  - Say "built", never "available now" or "live".
  - No customer numbers, testimonials, hosting claims or certifications.
  - All names are made up. Point people to taskiem.ng.
- **Accuracy:** check every claim against the code before recording. The README names the files used,
  for example `api/people_baskets.go`.

### Visual system

| Element | 9:16 | 16:9 |
| --- | --- | --- |
| Background | Mist `#F1F4EF` with two soft blurred mint `#DEECE4` circles | Same |
| Step panel (pine `#0D3B2E`, radius 48, soft shadow) | Header across the top: (48, 60)–(1032, 420) | Left panel: (56, 56)–(840, 1024) |
| "STEP n OF N" | JetBrains Mono Bold 32, lime, tracking 4, at (104, 112) | Same font at (120, 470). A big lime step number (ExtraBold 300) sits above it. |
| Step title | Plus Jakarta Sans ExtraBold 64, white, 2 lines max, width 860 | ExtraBold 76, white, 3 lines max, width 640 |
| Progress bar | N pills 128×10, gap 16, at y = 360. Lime up to the current step, `#346252` after. | Pills 92×10, gap 14, at y = 930 |
| Phone (screen recording with rounded mask, R = 110, soft shadow) | Centre (540, 1175), height 1380. Clipped below the header. | Centre (1385, 545), height 960 |
| Problem type | ExtraBold 96 and Medium 50, pine, top-left | ExtraBold 112 and Medium 58, pine, left of the phone |

**Colour rules:**

- Lime `#C8F169` is used **only on pine**.
- On mist, all type is pine.
- On the pine panel, titles are white and labels lime.
- Use the wordmark file, never generated text.

**Fonts:** Plus Jakarta Sans ExtraBold and Medium, and JetBrains Mono (Bold).

**The closing logo, always:** wherever the video names Taskiem at the end, show the **logo and the wordmark together**, never the
wordmark alone.

- **Files:** the mark is `docs/brand/relay/mark-reversed.svg` (a lime tile with the pine "t", for pine backgrounds). The wordmark is
  the reversed wordmark (white, with the i's dot lime).
- **Lockup:** the mark sits to the left, its height about 1.18× the wordmark's height, with a gap of half the mark's width
  (`docs/brand/README.md`). Centre the lockup.
- **Sizes:** in 9:16, a wordmark 540 px wide with the top of the lockup at y = 760; in 16:9, 600 px wide with the top at y = 320.
- **Spacing:** the closing line sits 100 px (9:16) or 90 px (16:9) below the lockup.

### Motion

- **Pine panel:**
  - slides up to full screen for the title (0.4 s);
  - morphs into the step header or panel (0.5 s, radius 0→48);
  - fills the screen again for the recap (0.45 s).
- **Step text:** fades in and rises 24 px over 0.35 s, and fades out over the last 0.25 s of the step. The progress bar stays visible.
- **Tap zoom:** the camera zooms the phone to ×1.3 about each tap point, keeping the tap where it was but pulling it 45 % toward the
  centre. It ramps up 0.65 s before the tap, holds 0.35 s, then eases out over 0.55 s.
  When taps come close together (+, + in a stepper), hold the zoom through all of them.
- **App tap rings:** the lime rings the app draws on each tap stay visible. They show the viewer where to press.
- **Easing:** smoothstep everywhere. Use 0.15 s dissolves where the recording is cut. No hard flashes.

### Sound

- **Narrator:** one voice for the whole series. **Ifeoma Odumodu** (`reGkImJki7uJOve2F4A0`), eleven_v4. Use `[warmly]` for the
  problem, `[brightly]` for the title and steps, and `[confidently]` for the end line.
- **Music:** Eleven Music, a light Afro-pop tutorial bed, 110 BPM, instrumental, with no drops. Generate it to the planned length, or ease
  it with `atempo` (keep within ±10 %). Keep it **in the background**: music gain is **0.33** before loudnorm (voice 1.0). It is ducked by
  about 50 % more while she speaks, with a 0.25 s fade in and a 1 s fade out. The first cut used 0.5 and was too loud; don't go above 0.33.
- **Sound effects:**
  - a soft UI tap on every tap (vol 0.35);
  - a light swoosh at each panel change or new step (0.3);
  - a two-note chime when the task succeeds and on the end card (0.3–0.35).
- **Master:** `loudnorm I=-14`, then trim the volume at mux so the final file measures **−14.0 LUFS**.

### Covers (thumbnails)

- **Background:** pine, full bleed.
- **Text:** `HOW TO` (lime, mono), the task name in huge white ExtraBold, one white line that sums it up, and the wordmark.
- **Phone:** the most telling screen of the task, tilted −5° to −6° with a deep shadow, on the right (16:9) or below (9:16).
- **Sizes:** 1920×1080, 1280×720 (YouTube) and 1080×1920. Embed the matching cover in each mp4.

---

## 2. The flow

### Step 1: Take in the footage

1. **Footage:** a clean screen recording of the whole task, with tap rings on.
   - Format: 1080×1920 at 30 fps, on the usual beige background, with the phone at crop
     `792×1640+144+140` (check the bounds each time).
   - No keyboard over the content if possible, no real brand or bank names, and made-up names only.
2. **Key frames:** make key-frame sheets every 3 s, and close-ups at each screen change (frame difference over 10 fps).
3. **Taps:** find every tap and where it is. Detect the app's lime tap ring as new lime pixels that weren't
   there 1 s before or after: `G−B > 75`, `R−B > 55`, `G > 215`, `R < 235`. That gives the tap time and its (x, y) on screen.
4. **Real names:** check for any real bank or brand name on screen.
   - **Banks:** **always replace a real bank with "Mulbos Bank"**, our made-up bank, redrawn in Inter (the app's font) with the
     colour sampled from each frame, so a field such as "Which bank is it with?" never ends up empty. Use `_toolkit/ep2/banks.py`:
     list each line's source-time range, a still to measure it on, its box, and the old and new text.
   - **Other brands:** for any other real brand, paint it out by blending the rows above and below, then paste back only the glyphs that stay.

### Step 2: Check it against the code

- **Feature:** find it in the code (`api/`, `mobile/lib/`, `web/src/lib/`) and read its header comment. Confirm the flow, the button names, who can do what, and what the business sees.
- **Words:** note anything the footage shows that the voice must say differently, such as the "+" that is a grid icon on screen.

### Step 3: Plan and script

- **Plan:** list the steps. For each, give the source time range, the taps in it, the title and the voice line.
- **Credits:** estimate them and tell the user before spending. A typical how-to costs:

  | Item | Credits |
  | --- | --- |
  | Voice | ~400 (about 0.5 a character) |
  | Music (64 s) | ~480 |
  | Sound effects | 8 each |
  | **Total** | **~1,000** |

  No AI pictures are needed.

### Step 4: Generate (ElevenLabs, one flow per video)

1. **Flow:** `creative_create_flow`, named "Taskiem how-to: {Task}".
2. **Voice:** one take (`generations_count 1`) of the whole script, with `[pause]` between lines.
3. **Music:** one generation, at the planned length (`duration_seconds`, `instrumental: true`).
4. **Sound effects:** tap, swoosh and chime. The node gives 4 takes at 8 credits each, which is fine.
   Reuse earlier sound effects when they suit.
5. **Never repeat a generation call to retry.** If one line is wrong, re-record **only that line** (about 50 credits) and splice it in.

### Step 5: Cut the voice

- **Word timings:** if the voice take comes back without word timings, get them from faster-whisper with `word_timestamps=True`.
  Look for the line boundaries by text, since pauses inside a sentence can be as long as the gaps between lines.
- **Where to cut:** cut each line at the middle of the real silence nearest its boundary (−55 dB runs ≥ 80 ms). Word timings run
  0.1–0.3 s late, so never cut on them.
- **Trim and fade:** trim each line to its sound above −50 dB, with 40 ms before and 80 ms after, and a 30 ms fade at each end.
- **Timings file:** save the lines as `lines.json` `{key: [file, start, end]}`. Work out when key words land:
  `start_out + (word_t − cut_start)`.

### Step 6: Map the footage to the voice

- **Time map:** build a piecewise-linear map from output time to source time, with keyframes on each tap.
  Line each tap up with the word that names it ("Add my items" lands on the Add my items tap).
  Speed up static stretches (up to about 2×). Never speed up a tap or the result screen right after it.
- **Cuts:** for long, dull stretches (navigating back, typing a PIN), use hard cuts with 0.15 s dissolves.
- **Tap list:** list each `(output_time, x, y)` for the zoom and the tap sound.

### Step 7: Render

- **Renderer:** `howto.py v|h out.mp4 [t0 t1]` draws each frame in Python (PIL) and pipes it to ffmpeg. Render four chunks in parallel,
  join them with `concat`, then mux with `mix.wav`.
- **Mix:** `mix.py` lays out the voice lines and the music (ducked) with the sound effects, then runs loudnorm. Use the cumulative-sum moving average (as in `ep2/mix.py`) for the ducking envelope; `np.convolve` with a long kernel takes minutes.
- **Test frames first:** render test PNGs at key moments: the problem, the title, each step's tap, the recap and the end card.

### Step 8: Check (every time)

- [ ] **Voice:** transcribe the final mix with faster-whisper `small.en`, with "Taskiem" as a hint. Every line reads back whole, with no clipped words.
- [ ] **Sync:** each step's voice lands on its tap and on the result screen.
- [ ] **Frames:** contact sheets of both formats every 2.9 s show no wrong screen, no stray frame and no text running off the panel.
- [ ] **Brand:** lime only on pine; no real brand or bank names; made-up names only; "built", never "live".
- [ ] **Loudness:** both files measure −14.0 LUFS and run to the planned length.

### Step 9: Deliver

- **Folder:** `docs/strategy/marketing/social/how-to/{task-slug}/`. It holds both mp4s (covers embedded), the three covers, and a
  README with the timing table, script, code references and credits.
- **Git:** commit and push to the working branch, then send the files.
- **YouTube description:**

  ```text
  {Problem in one or two sentences.}

  Here's how to {task} on Taskiem, in {N} steps:

  1. …
  2. …

  {One line on what the other side sees or what stays private, if it applies.}

  {Recap line.}

  Learn more at https://taskiem.ng

  The names and business in this video are from a demo.

  #Taskiem #HowTo #{Feature} … (10–14 hashtags, strongest three first; add #Shorts first for the 9:16 upload)
  ```

  Leave out chapter timestamps unless every chapter is 10 s or longer; YouTube ignores them otherwise.
- **Playlist:** add the video to the "Taskiem How-To" playlist.

---

## 3. Toolkit

The scripts used for the first video are in [`_toolkit/`](_toolkit/). To use them for a new video:

- **Copy:** copy them into a fresh working folder.
- **Edit `howto.py`:**
  - `MAP` and `CUTS`: the time map;
  - `TAPS`: the tap list;
  - `STEPS`: the step times and titles;
  - the problem and title text;
  - the recap rows and their word times.
- **Edit `mix.py`:** `starts`, `taps` and `sw`.
- **Helpers:** they also need the brand helpers (`brand.py`: fonts and the wordmark; `phone.py`: the rounded phone mask). Copies are
  in `_toolkit/`; fix the paths at the top of each script.

| Episode | Task | Status |
| --- | --- | --- |
| 1 | [Order together](ordering-together/) | Done |
| 2 | [Pay the people you owe](pay-the-people-you-owe/) (3 ways) | Done |
| 3 | | |
