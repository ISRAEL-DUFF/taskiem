# Languages and voice notes

Taskiem can talk to people on [WhatsApp](whatsapp.md), [USSD](ussd.md) and SMS in Nigerian Pidgin, Yoruba, Hausa and Igbo as well as English, and can transcribe WhatsApp voice notes (spec 11.6, decision [0029](decisions/0029-languages-and-voice-notes.md)). This is milestone A4 of [Phase 3](phase-3-status.md).

**The translations are drafts.** They were written without native speakers and have not been reviewed. They are not accurate enough to rely on, and nothing in the product presents them as final. Every language other than English is off until an operator or a tenant turns it on, and a person who chooses one is told it is a draft. Each needs review by native speakers before launch ([needs people](needs-people.md#phase-3), L1 to L4). Voice notes are a beta, off by default.

## What is covered

| Covered | Not covered (English only) |
| --- | --- |
| Every reply in the WhatsApp conversation: help, status, run and its confirmation, inputs asked in chat (the wording around each field), builds, approvals by button, step-up hand-off and PIN messages, forms' messages and buttons, switching organisation, errors and rate limits; public menus on own numbers | Template messages outside the 24-hour window: Meta approves each template per language (`TASKIEM_WHATSAPP_TEMPLATE_LANGUAGE`), so only the language they were approved in is sent |
| How runs started from WhatsApp ended, inside the window | A workflow's field titles, descriptions and options, and its step names: they are the tenant's own words |
| Approval requests inside the window: their heading, expiry and buttons | Connector and action names in the read-back: they are the connector's own |
| Field questions generated from a workflow's input schema (`Enter Amount (a whole number)`), and why an answer does not fit; yes and no to a yes-or-no field also in the person's language | Template parameter hints after a build |
| The workflow steps read back after a build on WhatsApp (`engine/wdtext`): triggers, schedules, step kinds, durations, days | The template gallery's preview in the web app |
| Taskiem's own USSD screens (busy, ended, expired, too many requests, not taken, not available), the USSD language list, and the reconciliation SMS | USSD menus and their outcome SMS: the tenant writes them, in any language, within the plain-ASCII rule |
| | The web app, emails and the CLI |

## How it works

**Catalogues.** Everything Taskiem says is a message id in `engine/lang/messages/<language>.json`. English (`en.json`) is the source: each entry has a `context` saying where it is sent. A message is filled with named placeholders such as `{workflow}`, which every translation must keep. A message missing from a catalogue is sent in English and logged once (`language catalogue: message missing`). A test fails the build when an English id is missing from any catalogue, when placeholders differ, or when a catalogue has an id English does not. It also fails when a translation is still the English words, unless the entry says `"same": true` (the English is right as it stands: a brand, a bare placeholder, a Pidgin word English shares); so a new message cannot ship untranslated (build-plan-gaps H8).

**Words for commands.** `engine/lang/intents/<language>.json` lists, per language:

- *phrases*: whole messages that mean a command (`wetin fail today` is `status`);
- *prefixes*: words that start one, followed by what it is about (`abeg run payroll`, `bẹ̀rẹ̀ payroll`);
- *fillers*: polite words a command may start with (`abeg`, `biko`, `don allah`);
- *markers*: words typical of the language, used to recognise it;
- *for_words*: the word for "for" in an invoice or an expense (`fún`, `don`, `maka`), besides English's `for` ([invoices and money](whatsapp.md#invoices-and-money-in-other-languages));
- *topics*: the words a message about each of the [chat menus'](spec/chat-menus.md) topics tends to have, by the topic's id (`"money": ["owó", "ìnáwó"]`). With no model to read a message nothing recognised, the topic whose words it has, and no other as many, shows its menu: each language's best is scored, the person's language winning a tie (a weak match in it never beats a stronger English one), without accents or tone marks, a word of four letters or fewer whole (with an English ending such as *s*, *ed*, *ing*), a longer one as a word's start, so *owo* in Yoruba is the Money topic and *obi* does not find *obinrin*. A test holds every language to the catalogue's topics, with words for each.

Messages are compared without case, accents or tone marks, so `bẹ́ẹ̀ni` and `beeni` match. English commands always work, whatever the language. Yes, no and cancel come only from these lists.

**Which language a number gets.**

1. The language it chose with `language <name>` (`language yoruba`, `èdè hausa`, `language english`), if that language is on.
2. Otherwise, the language detected from its messages: when one language other than English clearly leads, it is recorded and the reply says so, with how to change it. A chosen language is never replaced by a detected one.
3. Otherwise, the tenant's default language, if it is on.
4. Otherwise, English.

A number's language is the person's, not the tenant's (`channel_languages`, reached only through two functions). It applies in every organisation where that language is on.

**When the word lists do not match.** In a language other than English, the message goes to the [model layer](ai.md) with its language named (`engine/ai/intent`). The model may only route: help, status, approvals, switch, run, build, language, connect or plan, with a short argument. It can never confirm, cancel or answer yes. What it returns is then handled exactly as the typed command, with the person's permissions, so `run` still ends in a summary and an explicit **yes**. The call is redacted, counts against the tenant's AI budget, is limited per number and is recorded in `ai_interactions` with kind `intent`: its tokens and outcome, never the message or the model's answer. Without a model, on a plan without the `ai` feature, or over budget, the message is simply not understood. A build goal in another language goes to the builder with its language named.

**When nothing recognises a message, in any language** (`engine/ai/understand`, `api/chat_understand.go`). Instead of sending every command the person could have typed, the model reads that list (the person's own, as *help* gives it: their role and the business's areas decide it) beside their message, and answers one of three ways: the message as one command from the list, with the values the person gave; one short question for a value it lacks, whose answer is read with the message; or a line saying Taskiem cannot do that, with the nearest command and how to see the rest. A command it gives is read as if typed, once (what that does not recognise gets the short answer, never the model again). One that only shows something (*status*, *orders*, *who owes me*, *find* …) or asks by itself (*invoice*, *spent*, *run*, *build*, *add to* …) is done at once; any other is shown ("I think you mean: …") and done only on **Yes**. It can never be yes, no, cancel or a button's words. The call is redacted, counts against the AI budget, is limited to 30 an hour per chat and is recorded with kind `understand`, never the words. Without a model, on a plan without `ai`, or over the budget or the limit, the answer is one line: "Sorry, I did not understand that. Send *help* to see what I can do." The whole list comes only for *help all*; *help* shows the topics as a menu ([menus in the chat](spec/chat-menus.md)).

**The ways in.** The word lists also hold `signup` ("I wan open account"), `connect`, `invite` and `plan` ([chat as the way in](spec/chat-way-in.md#11-c6-words-templates-and-the-gate)). A stranger writing to the shared number or bot in any language whose message the lists do not recognise is asked of the model for one thing only: whether it means "sign me up". On the platform's account, since there is no business yet; at most five times an hour per chat; anything else it answers is not acted on, and the person gets the usual offer.

**USSD and SMS.** USSD answers within two seconds and its input is digits. When more than one language is on for the tenant and its menu starts with a menu screen, the session's opening screen ends with `0. Language` (0 is never an option there). It lists the languages on by their own names; the caller picks one by number, or `0` to go back. The choice is recorded for the number like `language <name>` on WhatsApp, the opening screen comes back with a line naming it (marked draft until reviewed), and the menu goes on from there: `0*2*1` is the language list, the second language, then option 1. A line is added only while the screen stays within the menu's size, and a menu that starts by asking for input gets no entry. Taskiem's own USSD screens and SMS use the caller's language when one is recorded, else the tenant's default. The tenant's menu is its own words and does not change. Both are folded to plain ASCII (accents and tone marks dropped, `ɗ` written `d`), because USSD screens and SMS carry the GSM 7-bit alphabet. A test keeps these texts within 160 characters.

## Turning languages on

| Where | How |
| --- | --- |
| For every tenant | `TASKIEM_LANGUAGES=pcm,yo,ha,ig` (any subset; English is always on) in the deployment's environment |
| For one tenant | `PUT /v1/languages` with `{"languages": ["yo", "pcm"], "default_language": "en"}` (`secret.manage`; audited `channel.languages.update`). `GET /v1/languages` shows what is on and each catalogue's review progress |

The default language must be English or a language that is on. Turning a language off sends that language's people English again; their choice is kept for when it is back on.

## Voice notes

A beta. A voice note (or audio message) from a person whose number is linked, in a tenant with voice on (Settings › Voice, the one switch for voice: on unless the business turns it off), on a deployment with a transcription provider, is (a voice note recorded in the web app's or the phone's Taskiem conversation, a business's or the person's own on You, comes with its message instead of being downloaded, and is otherwise the same; on WhatsApp and Telegram a linked person's voice note is kept as a voice command instead):

1. looked up and downloaded from Meta (only from Meta's media host, refused above the size cap without downloading when Meta reports the size, checked against Meta's digest);
2. checked: an audio type, within the size cap, and for Ogg (WhatsApp's voice notes) within the duration cap, read from the stream itself (the largest granule position of any page);
3. sent to the provider, with the person's language as a hint where the provider takes one (not for Pidgin, which has no ISO 639-1 code);
4. read as if typed. The reply starts *"Voice notes are in beta, so please check this. I heard: "…""*, with personal data in the transcript masked.

A voice note can only start something: help, status, approvals, run, build. While Taskiem waits for an answer or a **yes**, a voice note gets *"Please type your answer"*. A run still needs a typed or tapped **yes**. Any failure asks the person to type: transcription off, too long, too large, not audio, nothing heard, or the provider down. Unlinked numbers' voice notes are never fetched. Voice notes are limited per number (five, then one every 30 seconds) and per tenant (30, then one every 2 seconds).

The audio is held in memory only and wiped after the call. The transcript is personal data. It is stored sealed under the tenant's subject keys, like inputs typed in chat (`voice_transcripts`), with refusals and failures recorded by reason only. It is never logged, and is deleted after the retention period by the WhatsApp notifier. Native-speaker testers with `pii.reveal` read transcripts with `GET /v1/languages/transcripts` (audited `voice.transcripts.read`), to compare what was said with what was heard.

| Variable | |
| --- | --- |
| `TASKIEM_TRANSCRIBE_PROVIDER` | `openai`: the OpenAI-compatible transcription API; `elevenlabs`; `intron` (Sahara, made for African speech). Unset: voice notes are off |
| `TASKIEM_TRANSCRIBE_API_KEY` | The provider's key, from the deployment's Secret |
| `TASKIEM_TRANSCRIBE_BASE_URL` | The service's own by default. For `openai`, `https://api.openai.com`, or any https server speaking the same API, such as a self-hosted speech server |
| `TASKIEM_TRANSCRIBE_MODEL` | `openai`: `gpt-transcribe` by default at OpenAI itself, `whisper-1` at any other base URL. **OpenAI turns `whisper-1`, `gpt-4o-transcribe` and `gpt-4o-mini-transcribe` off on 26 February 2027**: if one of them is set here for OpenAI, or for a gateway that passes on to it, change it before then (for OpenAI itself the server warns in its log). `elevenlabs`: `scribe_v2` by default. `intron`: none to set |
| `TASKIEM_TRANSCRIBE_MAX_SECONDS` | Longest voice note taken, default 60, at most 300 |
| `TASKIEM_TRANSCRIBE_MAX_BYTES` | Largest file taken, default 1 MiB, at most 16 MiB |
| `TASKIEM_TRANSCRIBE_RETENTION` | How long sealed transcripts are kept, default `168h`, between `1h` and `2160h` |

Voice notes follow each business's Settings › Voice (`PUT /v1/voice/settings`, `on`), on by default; there is no switch of their own (the old `voice_notes` of `PUT /v1/languages` is taken and ignored, since 23 December 2026). A person's own Taskiem chat on You takes voice notes too (`POST /v1/me/taskiem-chat/files`).

The provider is reached through the egress guard, to the configured host only. Before production, the operator needs a provider account and a data-processing agreement that covers voice recordings of Nigerian data subjects, with no training on the audio and a stated retention ([needs people](needs-people.md#phase-3), L5). OpenAI's guide lists mp3, mp4, mpeg, mpga, m4a, wav and webm, not Ogg; whether its endpoint takes WhatsApp's Ogg/Opus voice notes is untested (L5). A self-hosted server that takes Ogg avoids both the question and the third party.

The client was built from OpenAI's public speech-to-text guide and API reference (developers.openai.com: "Speech to text" and "Create transcription", read 8 October 2026), and the WhatsApp side from Meta's public Cloud API media documentation ("Retrieve media URL", "Download media"), under the [clean-room policy](clean-room-policy.md).

## Checking what voice knows

What voice reads in Yoruba, Hausa and Igbo ([voice §51](spec/voice.md#51-yoruba-hausa-and-igbo-as-built-vt12)) comes from word lists of its own, `engine/understanding/tongues/words/<language>.json`. They are drafts too. To have a native speaker check them, make them a sheet that opens in Excel or Google Sheets:

```sh
go run ./tools/voicesheet yo > yo.csv   # or ha, ig
```

It has the sentences voice is tested on, the numbers, every word and what Taskiem takes it to mean, and what Taskiem says back. They answer yes or no and write how people really say it. Ask them to start with the sentences, then the words for who owes whom. When their corrections are in, put their name and the date in the file's `"reviewers"`, set `"reviewed": true` and say so in `"status"`. A test refuses a reviewed list with no reviewer.

## Reviewing a language

A native speaker of the language, ideally two who check each other, reviews it. They need no code: in the operator console, Content downloads a sheet of the language, they fill it in Excel or Google Sheets, and Content loads it back ([translations](operator-console.md#translations), [decision 0097](decisions/0097-content-set-in-the-console.md)). It is used within a minute, over what is in the files.

What was loaded in the console holds only where it was loaded. To keep it for every installation, or to review in the files instead:

1. Open `engine/lang/messages/<language>.json` beside `en.json`. For each entry, read the English `context` (where it is sent) and the draft. Fix the text. Keep every `{placeholder}` and every `*command*` word exactly as in English: commands are matched in English as well. Keep it short: buttons hold 20 characters, and USSD and SMS texts are folded to ASCII and must fit 160 characters (the tests check both).
2. Set `"reviewed": true` on each entry you checked.
3. Do the same for `engine/lang/intents/<language>.json`: the phrases and prefixes people would really type, and fillers and markers that are common in the language but not in English or the other three, the invoice, expense and cash words (`invoice`, `expense`, `cash_in`, `cash_out`), `for_words`, and each topic's words (`topics`). A word must not mean a different command in English (a test checks).
4. Add yourself to `"reviewers"` with the date (`"Ada Obi, 2026-11-02"`). When every entry is reviewed, set the file's `"reviewed": true` and change `"status"` from DRAFT to a line saying who reviewed it and when. A test refuses entries marked reviewed with no reviewer named.
5. Run `go test ./engine/lang/` and open a pull request. The tester then uses the language on a test number, including voice notes, and records what failed.

Until a file is reviewed, a person who chooses the language is told: *"This translation is a draft that native speakers have not checked yet."*

## Not yet

- Templates in other languages (each needs Meta's approval per language).
- The language entry on USSD menus that start by asking for input, or on screens after the first.
- Template parameter hints after a build, the template gallery's preview, and the web app.
- Streaming or longer recordings; video and documents.
