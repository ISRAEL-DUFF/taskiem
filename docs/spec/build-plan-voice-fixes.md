# Build plan: voice, the review's bugs and gaps

Status: **plan, temporary** (20 December 2026). Written from a read-only review of the voice system on main (`ad87778f`): the server core, riders, customers and schools, the phone app and the web, checked against [voice](voice.md)'s "as built" sections. Nothing here is built yet. When every phase below is done, its findings are folded into voice.md's "As built" and this file is deleted.

Every bug and gap the review found is a task in a phase below, or listed in §12 with what it waits for. §13 maps every finding to where it went, so nothing drops out.

## 1. What the review found

| State | Count |
| --- | --- |
| Bugs that put a record in the wrong place, lose what was said, let the limits be passed, or spoil words typed by voice | 14 (VF1 to VF5) |
| Found on building not to be a bug | 1 (`vf-wrong-rider`) |
| Smaller bugs | 20 (VF3 to VF8) |
| Gaps the spec already lists as not built, that can be built now | 7 (VF9) |
| Gaps waiting on a decision, a device or native speakers | 8 (§12) |

Line numbers are as on `ad87778f`; check them again when a phase starts.

## 2. The rules every phase keeps

1. **A phase is done only when every task in it is done.** No "Left" line. A task that cannot be built goes to the founder as a question, then to §12 with the answer.
2. **A failing test first.** Each bug gets a test that fails on main and passes with the fix (Go with the database, vitest, Playwright, Flutter widget tests). The phase's PR says so for each.
3. **Every surface the bug is on**, in the same phase: the server, the web and the phone where it applies; WhatsApp and Telegram where the spec says.
4. **Words in every language.** New words go into `engine/lang/messages/en.json` (reviewed) and into ha, ig, pcm and yo as drafts (`"reviewed": false`, context starting "Draft, not reviewed:").
5. **Phone screens** keep the calm look (`mobile/CLAUDE.md`, the `mobile-screen` skill): pictures looked at in light and dark; `looks_test`, `sizes_test`, `targets_test` pass.
6. **Migrations** take the next free number when the phase starts (01528 is the last on main today). Never edit a migration already on main.
7. **A review before merging** for security (tenant isolation, roles, personal data, money gates) and correctness; its findings fixed in the same phase.
8. **CI green**, all six browser shards included.
9. **Docs in the same PR:** voice.md's "As built" for what changed, this plan's phase marked done and its §13 rows.

## 3. Phase VF1: records go to the right thing (server) — built 21 December 2026

The worst kind: something recorded against the wrong delivery, student or sale, or twice.

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **A rider's word on a page acts only on that page's delivery** | `vf-rider-fixed` | `api/voice_riders.go:439-443` (`riderPick`), called at :574-582 | When the page's reference (`fixed`) is set and is not among the open jobs, refuse ("TK-A is no longer open with you") and never fall through to "the only one at that step". | On TK-A's page after it was delivered or taken back, "delivered" with TK-B the only other picked-up one: nothing moves, the rider is told. |
| **A name not in the class is a doubt, never a classmate** | `vf-score-name` | `engine/schools/readings_words.go:288-313` (`matchStudent`), `hear()` :420 | Drop only filler words before a name ("and", "next", "then"…); a heard name that fits only after dropping a real word is a name doubt (`n1`) with the partial match offered as a choice. | "Halima Yusuf eight" in a class with Amina Yusuf: a doubt, Submit refused; "Amina Yusuf 12 … Halima Yusuf 8" leaves Amina at 12. |
| **The bursar's words find every student** | `vf-bursar-cap` | `api/chat_school_words.go:512-515` (`schoolStudents`), used by `schoolPayFor`, `findStudents` | Match names in SQL across all of the school's students, not the first 1,000 by admission number; active students first, and "Which one?" when a withdrawn or graduated one also fits. | A school of 1,200 with two Ada Obis, one past row 1,000: "received 50,000 cash from Ada Obi" asks which; one alone past row 1,000 is found. |
| **A record made is never made again** | `vf-made-kept` | `api/voice_commands.go:2135-2137`, the error path :2074-2076 | Keep `made_kind`/`made_id` whenever a record was made, whatever state the reading ends in; before an unsorted command is read again (answer, Change the words), undo what it made or refuse ("This was recorded: undo it first"). | A sale made, then the audit or the deadline fails: the command keeps the sale, `can_undo` is true, and answering it does not record a second sale. |
| **WRONG names only the rider's own step** | `vf-wrong-rider` | `engine/dispatch/said.go:619-628` (`LastSaid`) | **No change needed.** A delivery's rider is never changed: giving an order to another rider makes a new delivery row (`engine/dispatch/dispatch.go`, the only `INSERT INTO deliveries`; no `UPDATE … rider_id` anywhere), and WRONG reads only the sender's own deliveries, so a line said by another rider cannot be reached. | — |

**Done when:** each test above fails on main and passes; no rider, student or sale can be reached by a word meant for another.

**Built (21 December 2026):**
- `vf-rider-fixed`: `riderPick` returns nothing when the page's delivery is not among the rider's open ones, and the rider is told "TK-… is no longer open with you: nothing was changed" (`rider.voice.not_open`; English, and drafts in pcm, ha, ig, yo). Test: `TestRiderPickFixedPageOnly`.
- `vf-score-name`: `matchStudent` lets go only filler words before a name (`readingFillers`); a name that fits a student only once a real word is let go is a doubt offering that student. Tests: `TestReadingMatchesTheRegister` (three new cases), `TestReadingNameNotInClassIsADoubt`.
- `vf-bursar-cap`: the bursar's words read every student (`schools.AllStudents`), not the first 1,000. Test: `TestAllStudentsPastTheListLimit` (1,001 students; the old listing shown cut at 1,000).
- `vf-made-kept`: a reading keeps what it made whatever state it ends in; Undo is offered on an unsorted command that made a record (`voiceUndoStates`); reading it again (Change the words, an answer) lets the record go first, or refuses when it can't be undone (`voiceUnmakeTx(…, reread)`). Nothing to do leaves the record, which can still be undone. Test: `TestVoiceMadeThenUnsortedNeverMadeTwice`.
- `vf-wrong-rider`: no change (above).

## 4. Phase VF2: the limits hold (server) — built 21 December 2026

Each of these spends the speech service's money past what the plan allows.

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **Deleting a command does not give its minutes back** | `vf-allow-delete` | `api/voice_notes.go:431-505` (`voiceDeleteNote`), `api/voice_allowance.go:41-55` (`voiceUseTx`) | Count use in an append-only table (as `voice_answers_heard` is): each recording's seconds written there when it is taken; `voiceUseTx` and Settings read it, not the live `voice_commands` rows. Migration: the table, and today's month copied into it. | 1 minute a month: five 60-second recordings, each marked Nothing to do and deleted; the second is over the allowance and kept unsorted; Settings shows the minutes used. Also the 300 a day. |
| **The length check cannot be fooled** | `vf-length` | `engine/voice/voice.go:145-181`, `engine/voice/length.go:47-117` | Refuse a file whose bytes per second over the measured length is above a real voice bitrate (set it from the phone's and the web's own encoders, with room); a WebM cluster timecode going back is an unknown length (refused, 400); chained Ogg: sum each link's granules. | An M4A whose header says 5 s with 1.9 MB of audio: refused. 21 WebM clusters of 30 s each restarting at 0: refused. Two chained Ogg links of 40 s: 80 s, refused. The phone's and the web's real recordings still pass. |
| **Voice notes in the Taskiem chat keep the rules** | `vf-chat-voice` | `api/whatsapp_voice.go:47-110` (`waVoice`), `api/chat_voice_note.go:173`, `voice.Check` `engine/voice/voice.go:105-139` | Before putting a chat voice note in words: Settings › Voice on (D13), `voiceMeasure` (WebM, MP3 and WAV measured or refused), and the allowance (a row as `voiceType` writes). Correct `keepChatVoice`'s comment. | Voice off: a chat voice note is not put in words, and the chat says why. Over the month: kept, not put in words. A 90-second WebM: refused. |
| **"Make it into something" is not a voice note** | `vf-made-count` | `api/voice_used.go:396`; the counts in `api/voice_allowance.go:44` and Settings | Leave rows made from a note out of the 300 a day and "voice notes this month" (`from_note IS NULL`). | Three notes made into records: the day's count and Settings unchanged. |

**Done when:** no way found in the review spends more than the day's or the month's allowance.

**Built (21 December 2026):**
- `vf-allow-delete`: migration `01529_voice_deleted_use` adds `voice_deleted_use`, append-only; deleting a note or a command kept with nothing to do writes there its seconds and its place in the day's count (when nothing after it takes on the recording's length). The person's day, the business's month (`voiceUseTx`), Settings › Voice and the family page's month (`taskiem_public_school_family_voice`, made again) add it in; the rider and customer voice role reads it (`dispatch_columns.txt`). Simpler than drafted: only what deletion took away is kept, not every recording copied. Test: `TestVoiceDeletedNoteStaysUsed`.
- `vf-length`: an M4A's length is also its tracks' sample tables (`stts`, what a decoder plays); a WebM cluster that starts before a block already read makes the length unknown (refused); an Ogg file's chained streams are added up. No bitrate rule was needed. Test: `TestLengthClaimsNotTrusted`.
- `vf-chat-voice`: `voice.Check` measures every container (Ogg, M4A, WebM, MP3) and refuses one it cannot measure, for chat and customers' voice notes alike; a voice note to Taskiem is counted in the person's day and the business's month at once, in the allowance's hold, refused over either ("You've used today's voice notes…", "This business has used its voice minutes for the month…", reasons `over_day`, `over_month`), and given back when the speech service gives no answer. **Settings › Voice off is not a refusal here:** as built since V3, it turns voice commands off and a voice note is then read as typed (the Languages switch turns voice notes off); the review's claim that this skipped D13 was wrong, and the tests that hold it (`TestWhatsAppVoiceNotes`, `TestVoiceOnWhatsApp`) stay. Tests: `TestTaskiemVoiceNoteKeepsTheRules`, `TestCheckLimits`.
- `vf-made-count`: records made from a note are left out of the day's count and Settings' voice notes, and add nothing when deleted. Test: `TestVoiceMadeFromNoteNotCounted`.

## 5. Phase VF3: nothing said is lost (server, phone, web) — built 21 December 2026

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **A refused recording says so on the phone** | `vf-phone-refused` | `mobile/lib/voice/voice_queue.dart:385-393` (refused), `_drop` :446-451 | Keep a row for it in Waiting to send, "Not taken: <the server's words>", until the person dismisses it; a quiet line through `news`. Correct the comment (the server keeps nothing it refuses). | A 400 `length_unknown`: the row and the line show the server's words; dismissing it removes it. |
| **A retry never loses a recording on the server** | `vf-store-first` | `api/voice_commands.go:380-392`, :511-537 | Store the file before the row is committed (or: while `audio_path` is empty, the same id answers 503, so the phone tries again and keeps its copy). The drain never claims a row with no audio. | The storage made slow; the same id sent again during it: the second is 503, the first finishes; the storage failing: the row gone and the phone still holds the recording. |
| **A recording in progress outlives the session ending (web)** | `vf-web-401-rec` | `web/src/pages/VoiceNote.tsx:84`, `App.tsx:385` | On unmount, stop keeping what was said and hand it to the shared queue (which outlives the shell), as one ended by Done. | Recording, then any request answers 401: the recording is in the queue, sent once signed in again. |
| **The phone never files a recording under no business** | `vf-phone-tenant` | `voice_queue.dart:204` (tenant read once), :251 (`_ours`), :350; `mobile/lib/app/auth.dart:432-440` | When `/me` cannot be read after a switch or sign-in, close `local` and do not record ("Connecting…"); a recording made with no business is not counted as any business's (`_ours`), kept apart and shown to be sorted. | Switch A to B with `/me` timing out: the mic waits; an old tenant-less recording is not uploaded under A. |
| **The phone keeps the order said** | `vf-phone-order` | `voice_queue.dart:396-400` (`continue` on errors) | Skip past only a refusal that belongs to that one recording (409 `other_business`, `id_taken`); on any other error (5xx, 403, 404) stop and try again later, as on 401 and 429. | #1 answers 500 once: #2 and #3 are not sent before it. |
| **An answer by voice keeps the session's rule** | `vf-phone-answer-401` | `mobile/lib/voice/voice_command.dart:293`; also the follow-up `GET ?ids=` (`voice_queue.dart:478`) and `loadSettings` | `endsSession: false` on these; the answer kept with Try again. | A 401 on an answer: nothing waiting is wiped; Try again sends it. |
| **No store, said** | `vf-phone-nostore` | `voice_queue.dart:353-357` | When the phone's store cannot open, the mic's card says "Not saved on this phone: keep the app open until it is sent", and only one waits at a time. | The store failing to open: the card shows it; a second recording waits for the first. |
| **The background sender never takes score readings** | `vf-phone-bg-reading` | `mobile/lib/voice/voice_background.dart:28` (`mine()`) | Share `_ours` (which leaves readings out) with `mine()`. | A score-reading part in `voice_out`: the background sender leaves it. |

**Done when:** every way the review found to lose a recording keeps it, or tells the person it was not taken and why.

**Built (21 December 2026):**
- `vf-store-first`: the recording is stored first and the command made with its place in one step; storage failing leaves no command (the app keeps it and sends it again); an upload of the same id finding the command made meanwhile gets it back (202), its own copy let go, never `id_taken`. Test: `TestVoiceStoredBeforeTheCommand`.
- `vf-phone-refused`: a recording refused for good stays on the phone marked with the server's words (`LocalStore.refuseVoice`), never sent again, said at once ("Not taken: …"), shown in Waiting to send and let go by the person (Let it go, asked first). The background sender does the same. Tests in `voice_test.dart`.
- `vf-web-401-rec`: the web's command microphone keeps what was said when its page goes (`keepOnUnmount`), and who said it, where and when are taken as it starts (`onStart`), so the shared queue keeps it after a 401. Test: `voiceQueue.test.ts`.
- `vf-phone-tenant`: nothing is recorded while the business is not known and a business's store is open ("Still connecting to your business"), so no recording is kept for no business in another's store. Simpler than drafted: recordings from before businesses were kept with them are still sent as before. Test in `voice_test.dart`.
- `vf-phone-order`: the queue and the background sender skip past only a refusal about that one recording (409 `other_business`, `id_taken`); anything else stops and tries again, so they are read in the order said. Test in `voice_test.dart`.
- `vf-phone-answer-401`: an answer by voice is sent with `endsSession: false`, kept with Try again on a 401. Left as they are: the follow-up and settings reads, whose 401 is the session truly ended (§28 accepts the clearing then).
- `vf-phone-nostore`: with no store on the phone, each recording says "Not saved on this phone: keep Taskiem open until it is sent". Simpler than drafted: no one-at-a-time cap, which would stop a trader in a rush.
- `vf-phone-bg-reading`: the background sender and the queue share `voiceOurs`, which leaves score readings to their own outbox. Test in `voice_test.dart`.

## 6. Phase VF4: the web's microphone — built 21 December 2026

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **Where it was said is where it started** (built with VF3, 21 December 2026: `onStart` takes where and when) | `vf-web-where` | `web/src/voice.tsx:269`, `web/src/lib/voice.ts:109`, `web/src/lib/voiceQueue.ts:198` | Take `voiceWhere(pathname)` and the time when the recording starts, and pass both to `queue.add`. (The phone already does.) | Start on delivery A's page, end on B's: sent with A's `where` and the start time. |
| **Answer by voice goes to the command it was started on** | `vf-web-answer` | `web/src/pages/Voice.tsx:381-396`, :651 | Take the id when recording starts; stop (and keep) the recording when the page's id changes; keep the file for Try again on a failed upload. | Recording an answer to X, opening part Y: nothing posted to Y; the mic closed; a failed upload offers Try again. |
| **A refusal says why, and sending wakes with the network** | `vf-web-retry` | `web/src/lib/voiceQueue.ts:271-279`, `web/src/voice.tsx:524` | Keep the last error on the job and show the server's words in the line (409 `voice_off`, 403, 429 `voice_limit`); stop retrying a `voice_off` until settings change; `online` wakes the retry wait. | Voice off: the line says so and the retries stop; network back: sent within a second. |
| **The close-tab warning stays on** | `vf-web-leave` | `web/src/voice.tsx:221,237,248` | Reset `leaving` when the switch does not happen; count a recording in progress in the warning. | A switch that fails: closing the tab with one waiting asks; recording when closing: asks. |
| **The box's mic closes if recording cannot start** | `vf-web-mic-open` | `web/src/voiceType.tsx:120-122,134` | try/catch around `new MediaRecorder` and `start()`; stop the tracks (`this.let()`) before throwing. | `MediaRecorder` throwing: the tracks stopped. |
| **No mic while a secret is asked** | `vf-web-stepup` | `web/src/stepup.tsx`; the Switch sheet's proof step | `<NoVoice/>` on both (§8). | The step-up sheet open: no mic in the shell. |
| **Only your own waiting recordings count to 200** | `vf-web-cap` | `voiceQueue.ts:193` vs `voice.tsx:329` | `add()` counts `waitingFor(here.user_id)`. | Another person's 200 kept on the same browser: yours is still taken. |

**Done when:** each test passes in vitest or Playwright (axe in both themes on any page touched).

**Built (21 December 2026):**
- `vf-web-where`: with VF3 (`onStart` takes where, who and when).
- `vf-web-answer`: Answer by voice goes to the command it was started on; another command opened meanwhile finishes it there (the microphone never stays open with no Done); a failed send keeps it with Try again and Let it go.
- `vf-web-retry`: a waiting recording keeps the server's words for a refusal (a 4xx; a 5xx or the network is still "Sending…"), shown as "Not sent yet: …" whatever else is on the line; the browser coming back online wakes the wait (`VoiceQueue.wake`). Simpler than drafted: Voice off is not stopped apart, it says so and is tried each minute until it is on again. Tests: `voiceQueue.test.ts`.
- `vf-web-leave`: agreeing to leave turns the close-tab warning off for ten seconds only; a recording under way is warned about too.
- `vf-web-mic-open`: typing by voice lets the microphone go when the recorder cannot start.
- `vf-web-stepup`: no microphone on the step-up sheet (a code) or on Prove it's you (a password, a passkey).
- `vf-web-cap`: the 200 counts this person's own. Test: `voiceQueue.test.ts`.

## 7. Phase VF5: typing by voice and spoken marks — built 21 December 2026

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **A spoken new line or paragraph is kept (web)** | `vf-type-newline` | `web/src/lib/voiceType.ts:41` (`words.trim()`) | Trim spaces and tabs only; no space added before words starting with a new line. Check the phone's insert (`mobile/lib/voice/voice_type.dart`) the same way and fix it there too if it trims. | "New paragraph. The next point." after "First point.": a blank line between them, web and phone. |
| **A full stop before a spoken mark is kept** | `vf-marks-stop` | `engine/voice/marks.go:21` (`spokenMark`) | The leading `[,.;:!?]*` takes only punctuation the speech service put around the mark word, not a sentence's own full stop: keep a full stop that ends words before it. | "Thanks, Ada. New line." is "Thanks, Ada.\n"; "well, full stop." is still one full stop. |
| **A second box's mic finishes the first, never throws it away (web)** | `vf-type-two` | `web/src/voiceType.tsx:386`, :376 | `listening` stops the other box keeping its words (`stop(true)`), and the other boxes' mics hide while one listens (as the phone, §32). | Box A listening, B's mic tapped: A's words go into A. |

**Done when:** the marks tests and the web and phone insert tests pass with the review's sentences.

**Built (21 December 2026):**
- `vf-marks-stop`: a sentence's own end (`.`, `?`, `!`) just before a spoken new line or new paragraph is kept; only what the speech service put around a mark it stands for is let go ("well, full stop." stays one full stop). Tests: three new cases in `TestMarks`.
- `vf-type-newline`: the web (`insertWords`) and the phone (`voiceInsert`) trim spaces and tabs only, and add no space beside a new line at the start or the end. Tests: `voiceType.test.ts`, `voice_type_test.dart`.
- `vf-type-two`: another box's microphone starting puts this box's words in (`stop(true)`), and the other boxes' microphones hide while one listens or writes. No page shows two voice boxes at once today (each is in its own form or sheet), so no end-to-end test reaches it; checked by type checking and the typing-by-voice specs.

## 8. Phase VF6: the phone — built 21 December 2026

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **The Talk sheet closes only itself** | `vf-phone-talk-pop` | `mobile/lib/voice/voice_mic.dart:735-737` | `Navigator.removeRoute(ModalRoute.of(context)!)`, and end (keeping) the recording when another route covers the sheet. | A page pushed over the sheet: the quiet stop leaves that page open; the recording kept. |
| **The voice list follows the readings** | `vf-phone-list` | `mobile/lib/voice/voice_list.dart:101-106` | Load again when `queue.news` fires or `readingCount` falls. | Being read, then read: the row shows what it came to without a pull. |
| **No recording left on the phone after sign-out** | `vf-phone-files` | `voice_mic.dart:76` (`command-*.m4a`), `voice_player.dart:141` (`voice-<id>.m4a`), `mobile/lib/app/store.dart:427` (`wipeAll`) | Sweep `command-*` and `voice-*` from the temp folder on start and in `onForget`. | Files left from a killed recording: gone after start, and after sign-out. |
| **Switching business with recordings waiting asks** | `vf-phone-switch` | `mobile/lib/screens/switcher.dart:144,153`, `mobile/lib/app/notify.dart:644` | Ask first, with `voiceSignOutWords`' count and softer words ("They stay with Mama's Kitchen and are sent when you are back"). | Two waiting: switching asks; Stay keeps the business. |

**Done when:** the tests pass and the pictures of any screen touched are looked at in light and dark.

**Built (21 December 2026):** no screen's look changed (the switch asks with the app's own `askSure`), so no pictures were redrawn.
- `vf-phone-talk-pop`: the Talk sheet closes its own route only (`removeRoute` when another is over it), and a page opened over it ends the recording, keeping what was said. Test in `voice_test.dart`.
- `vf-phone-list`: the voice list reads itself again when the count being read falls. Test in `voice_test.dart`.
- `vf-phone-files`: `voiceSweepTemp` deletes `command-…`, `voice-…` and `reading-…` recordings from the temporary folder on opening the app and when a session is forgotten. Test in `voice_test.dart`.
- `vf-phone-switch`: switching business (or to You) in the switcher asks first when this business's recordings wait ("1 recording has not been sent yet"; they stay with it). A switch from a notification's tap does not ask: there is no page to ask on then, and nothing is lost. Test in `everyone_test.dart`.

## 9. Phase VF7: reading and keeping (server) — built 21 December 2026

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **Each thing in a recording has its own time** | `vf-part-deadline` | `api/voice_commands.go:1666-1679` (`voiceDrain`'s `jctx`), :1948-1956 | Each part its own `context.WithTimeout(context.WithoutCancel(ctx), voiceReadTimeout)` (§28 "Each command has its own time limit"). | Ten parts, each slow: none ends "Could not be read just now" for the others' time. |
| **Saving Settings › Voice does not shorten what is kept** | `vf-keep-parts` | `api/voice_commands.go:1595-1599` | Recompute `audio_until` only when `keep_days` changes, from the latest `sorted_at` of the first and all its parts. | First received 80 days ago, part 2 answered today: turning off the evening reminder leaves it kept 90 days from today. |

**Built (21 December 2026):**
- `vf-part-deadline`: each thing in a recording is read with its own `voiceReadTimeout`, its claim made fresh as it starts so one waiting behind slow ones is never taken for stuck (the 3-minute sweep); telling what they came to has its own 30 seconds. No test reaches a deadline without slowing the chat engine on purpose; the multi-part tests (`voice_v2_test.go`) and the voice suite pass.
- `vf-keep-parts`: Settings › Voice moves keeping times only when a keeping time changes (the customers' and the business's, each on its own); when it does, a recording of several things counts from the last of them sorted. Test: `TestVoiceSettingsKeepPartsKept` (10 days left on main, 90 here).

## 10. Phase VF8: riders on WhatsApp — built 21 December 2026

| Task | Item | Where | Fix | Test |
| --- | --- | --- | --- | --- |
| **"Which one?" and the cash question can be answered on WhatsApp** | `vf-wa-rider-ask` | `api/voice_riders.go:1246-1260`, :1271 | Send them as buttons (as `deliveryButton`), each carrying the step said; or keep the step asked about against the rider's number for 10 minutes and read a typed reference, "all of it" or an amount as its answer. | A rider's "delivered" with two deliveries at that step on WhatsApp: tapping one moves it; "short" then "3000" typed records the cash question's answer. |

**Built (21 December 2026):** on WhatsApp, Which one? and the cash question come with a reply button for each answer (three at most), each carrying the words to read again with the answer, signed for the business and the rider's address (`rw1.`, `api/voice_riders_buttons.go`); a tap reads them through the same path as a voice note (`riderWords`, split from `riderVoiceNote`), counting no voice. Too long for a button, or on Telegram (whose buttons carry 64 bytes), the question is in text as before. Test: `TestVoiceRidersWhatsAppAnswers` (another's tap does nothing).

## 11. Phase VF9: gaps the spec lists that can be built now — built 21 December 2026

Each is drawn for the founder first where it changes a screen, as voice's phases were.

| Task | Item | Where it is listed | What |
| --- | --- | --- | --- |
| **Which did you mean?** | `vf-gap-which` | voice.md §25.6 B2 "Not built yet" | Two readings as likely ("Did Tunde pay you, or did you pay Tunde?"): the question `ask: which` with both as taps. |
| **Someone new** | `vf-gap-new` | §25.6 B2 | A customer not in the book: "Someone new" beside the names offered, making the customer. |
| **Amounts said with no "naira" or "k"** | `vf-gap-bare` | §27 "Not done yet" | "spent four thousand five hundred on diesel": read as money when the action needs one and there is one figure; still waits when two. |
| **Change the words on one part** | `vf-gap-part` | §27 | Reads that one again (today: the whole recording). Decide with the founder which is wanted. |
| **Spoken corrections in a score reading** | `vf-gap-score-fix` | §30 "Not built yet" | "no, Bola eight", "clear Tunde" change the row. |
| **A rider releasing a held delivery** | `vf-gap-release` | §34 "Not built yet" | "can't do it" on one already accepted, through the tap's own path. |
| **Telegram riders' voice notes tested** | `vf-gap-tg-rider` | §34 | Wired, not tested: an end-to-end test as WhatsApp's. |

**Built (21 December 2026):**
- `vf-gap-which`: "paid Tunde 5,000", with no one said before "paid", asks "Did Tunde pay you, or did you pay Tunde?" (`ask: which`, migration `01530_voice_ask_which`), nothing done; each tap is the words said that way ("Tunde paid 5000", "spent 5000 on Tunde"), read again; words answering it must say which way the money went. "Tunde paid 5,000" is read as said. The engine's own two-as-likely readings (`Others`) are not asked about yet: none was found in what people say. Test: `TestVoiceWhichDidYouMean`.
- `vf-gap-new`: a debt said for a name the book does not have, or has only others like, asks "Who is Adaeze? They're not in your customers yet.", the closest names and **Someone new**. A name tapped records it on them; Someone new reads the words again through the chat's own Someone new and *skip*: made as said, no phone. Test: `TestVoiceSomeoneNew`.
- `vf-gap-bare`: a figure said with no "naira" or "k" is the amount when it is the only figure said, ₦50 or more, and not a count ("spent four thousand five hundred on diesel" is recorded; "… for 3 generators" and "cash in 2 customers" wait). Test: `TestVoiceV2`.
- `vf-gap-part`: **already built in V3**, as the founder chose ("Just that line"): Change the words on one thing reads that one again (`j.by` set skips the split; §28's sheet says "Only this one is read again"). No change.
- `vf-gap-score-fix`: "no, Bola eight" and "I mean Bola eight" keep the later score, as a name said twice; "clear Tunde" (remove, delete, erase, cancel, scratch) takes Tunde's score, or a name not placed, out; "clear Tunde Bola Ade six" parts the names against the class. Test: `TestReadingSpokenCorrections`.
- `vf-gap-release`: a rider's Can't (tapped, typed or said) on one they accepted and have not picked up gives it back: released, the order ready to offer again, the business alerted (`dispatch.rider_released`), offered on by rotation when it came that way. Once picked up, Can't is refused: "take it back to the business, or call them". A dispatch company's or a linked rider's delivery is still released by the business. The apps' *Can't deliver* button stays on offers. Tests: `TestRiderGivesBackBeforePickup`, `TestVoiceRiderGivesBack`.
- `vf-gap-tg-rider`: a Telegram rider's voice note moves their delivery and is counted in the business's voice. Test: `TestVoiceRidersTelegram`.

## 11a. Review of VF1 to VF9 — fixed 21 December 2026

A review of the whole PR found eleven things; each has a test that fails on the code before the fix.

| Phase | Found | Fixed | Test |
| --- | --- | --- | --- |
| VF9 which | "You paid Tunde" recorded Tunde paying ("paid 5000 to Tunde" read the same way) | The tap is "spent 5000 on Tunde", money out; a tap is the person's Yes | `TestVoiceWhichDidYouMean` |
| VF9 which | An answer in words replaced what was said | Words must say which way the money went ("Tunde paid me", "I paid him"), else refused | `TestVoiceWhichDidYouMean` |
| VF9 bare | A count was taken as the amount ("3 generators" as ₦3) | A bare figure is ₦50 or more and followed by nothing or what it was on, for, to, how or when | `TestVoiceV2` |
| VF9 release | A typed Can't gave back the first of two held deliveries | Asks "Which one can't you do?", a button each; "can't TK-…" names one | `TestRiderTypedCantAsksWhich` |
| VF9 scores | "Bola seven, no, eight" was dropped | A correction alone scores the name heard last | `TestReadingCorrectionsReviewed` |
| VF9 scores | "Clear Tunde, Bola" said last in a part lost both | Tunde is cleared, Bola carried to the next part | `TestReadingCorrectionsReviewed` |
| VF7 parts | Later parts of a recording could be swept for stuck and made with nothing kept | Every part still waiting stays claimed; one whose claim was lost is not read | `TestVoicePartsStayClaimed` |
| VF2 chat | A chat voice note's count stayed after a timeout | Given back without the request's cancel | `TestChatVoiceGivenBackAfterTimeout` |
| VF2 length | Fragmented M4A, Ogg granules and WebM blocks could hide minutes | The length is what the audio plays: Opus packets, AAC samples (fragments included), at least a frame each; WebM and Ogg whose times go back, laced blocks, other codecs refused | `TestLengthIsWhatIsPlayed` |
| VF1 made | A record undone elsewhere blocked reading the command again | Let go when already undone, voided or corrected | `TestVoiceRecordGoneElsewhereReadsAgain` |
| VF3 web | Signing out while recording kept the recording for the next sign-in | It counts in Sign out's question and is thrown away | `e2e/voice.spec.ts` |

## 12. Waiting on something outside the code

| Item | What it waits for |
| --- | --- |
| `vf-wait-bg-send` Sending while the phone app is closed (§13, D7) | A background-work package set up and tested on real Android and iOS devices (no SDK or Xcode in the cloud sessions). The hook is `voiceSendKept` in `voice_background.dart`; VF3's `vf-phone-bg-reading` must be done first. |
| `vf-wait-langs` Yoruba, Hausa and Igbo out of beta, their numbers read (V8) | Native speakers' recordings and review (D15). |
| `vf-wait-drafts` The ha, ig, yo words of school answers, riders' words and customers' notice | Native review of the drafts. |
| `vf-wait-pages` Notes under a customer's and a product's page | Those pages being built in the apps; notes go under each as it is. |
| `vf-wait-buddy-lines` The record lines in the buddy's words | The chat's own replies changing (they are the chat's). |
| `vf-wait-tg-customers` Customers' voice notes on Telegram | Customer threads on Telegram existing. |
| `vf-wait-family` The family page link in a parent's WhatsApp answer; "Message the school" from an answer | A decision on minting family links per answer, and a message form on the family page. |
| `vf-wait-speak` Reading answers aloud (D18) | Later, a setting, off by default: the founder's call when. |

Also noted, not a task: on the web, other pages' Save does not wait while a box is over its limit (§32); the server refuses the save. Decide with the founder whether that is enough.

## 13. Every finding, and where it went

| Finding | Surface | Phase |
| --- | --- | --- |
| A rider's word moves another delivery when the page's is no longer open | Server | VF1 `vf-rider-fixed` |
| A name not in the class goes to a classmate | Server | VF1 `vf-score-name` |
| The bursar's words find only 1,000 students | Server | VF1 `vf-bursar-cap` |
| A record made is lost from its command, and made again | Server | VF1 `vf-made-kept` |
| WRONG flags another rider's step | Server | VF1 `vf-wrong-rider` (not a bug: no change) |
| Deleting a command gives its minutes back | Server | VF2 `vf-allow-delete` |
| The 60 s check fooled (M4A header, WebM timecodes, chained Ogg) | Server | VF2 `vf-length` |
| Taskiem chat voice notes skip the allowance and the length (voice off: not a bug) | Server | VF2 `vf-chat-voice` |
| Make it into something counts as a voice note | Server | VF2 `vf-made-count` |
| A refused recording vanishes on the phone | Phone | VF3 `vf-phone-refused` |
| A retry loses a recording when storing it fails | Server | VF3 `vf-store-first` |
| A recording in progress lost when the session ends | Web | VF3 `vf-web-401-rec` |
| Recordings filed under no business, sent under another | Phone | VF3 `vf-phone-tenant` |
| Recordings sent out of order after a server error | Phone | VF3 `vf-phone-order` |
| An answer by voice's 401 wipes everything waiting | Phone | VF3 `vf-phone-answer-401` |
| No store: recordings only in memory, unsaid | Phone | VF3 `vf-phone-nostore` |
| The background sender would send score readings | Phone | VF3 `vf-phone-bg-reading` |
| A rider's step tagged with the page it ended on | Web | VF4 `vf-web-where` |
| Answer by voice to the wrong command; mic left open | Web | VF4 `vf-web-answer` |
| Refusals retried forever, unsaid; no wake on network back | Web | VF4 `vf-web-retry` |
| The close-tab warning switched off for good | Web | VF4 `vf-web-leave` |
| The box's mic left open when recording fails to start | Web | VF4 `vf-web-mic-open` |
| The mic shows while a secret is asked | Web | VF4 `vf-web-stepup` |
| Others' recordings count to your 200 | Web | VF4 `vf-web-cap` |
| A spoken new line or paragraph dropped | Web (check phone) | VF5 `vf-type-newline` |
| A full stop before "new line" swallowed | Server | VF5 `vf-marks-stop` |
| A second box's mic throws the first's words away | Web | VF5 `vf-type-two` |
| The Talk sheet closes the wrong page | Phone | VF6 `vf-phone-talk-pop` |
| The voice list does not refresh after readings | Phone | VF6 `vf-phone-list` |
| Recording files left after sign-out | Phone | VF6 `vf-phone-files` |
| Switching business does not ask | Phone | VF6 `vf-phone-switch` |
| All parts share one deadline | Server | VF7 `vf-part-deadline` |
| Saving Settings › Voice shortens what is kept | Server | VF7 `vf-keep-parts` |
| WhatsApp riders cannot answer Which one? or cash | Server | VF8 `vf-wa-rider-ask` |
| No Which did you mean? | Gap | VF9 `vf-gap-which` |
| No Someone new | Gap | VF9 `vf-gap-new` |
| Amounts with no naira or k wait | Gap | VF9 `vf-gap-bare` |
| Change the words reads the whole recording | Gap | VF9 `vf-gap-part` |
| No spoken corrections in a score reading | Gap | VF9 `vf-gap-score-fix` |
| A rider cannot release a held delivery | Gap | VF9 `vf-gap-release` |
| Telegram riders' voice untested | Gap | VF9 `vf-gap-tg-rider` |
| Sending while the app is closed | Gap | §12 `vf-wait-bg-send` |
| Yoruba, Hausa, Igbo out of beta | Gap | §12 `vf-wait-langs` |
| Unreviewed drafts | Gap | §12 `vf-wait-drafts` |
| Notes on customer and product pages | Gap | §12 `vf-wait-pages` |
| Record lines in the buddy's words | Gap | §12 `vf-wait-buddy-lines` |
| Customers' voice on Telegram | Gap | §12 `vf-wait-tg-customers` |
| Family link and Message the school | Gap | §12 `vf-wait-family` |
| Reading answers aloud | Gap | §12 `vf-wait-speak` |

34 bugs, 7 gaps to build and 8 waiting: every finding is in a phase or in §12.

## 14. Order

VF1 and VF2 first (records and money), then VF3 (nothing lost); VF4 to VF8 can go side by side once VF3's queue changes are in (VF4 and VF6 touch the same queues); VF9 after, each drawn for the founder first. One pull request per phase.
