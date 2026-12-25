# Voice sentences

What owners say to Taskiem, and what should come of it. The words are given as text, so this measures what Taskiem does with them, not how well speech is heard. That is measured with recordings, which are not kept here: [recording.md](recording.md). **Written by engineering, not taken from owners**; made-up names and numbers only. The rules are in [docs/spec/voice.md](../../docs/spec/voice.md) §40 to §52, the plan in [build-plan-voice-top-notch.md](../../docs/spec/build-plan-voice-top-notch.md).

- `said.jsonl`: 250 sentences: the plan's 225, 15 of what did not happen (VT1) and 10 the menus teach (VT2).
- `everyday.jsonl`: 146 more for VT3, sales to bills, written by another AI agent and used while building. Some of its expected answers were put right on review, where the sentence allowed another good end (a transfer or a new name may be asked about).
- `office.jsonl`: 255 for VT7: staff, payroll, lists, saved things, the account and automations, and shop talk that sounds like them. Written in three sets by AI agents that saw neither the rules nor the earlier sets; each set was scored before anything was built for it (voice.md §46), then used while building.
- `school.jsonl`: 320 for VT8: a school's bursar, head and front desk, and school talk that asks for nothing. Written in five sets the same way, each scored first (voice.md §47), then used while building.
- `review.jsonl`: 144 from the review of VT1 to VT12 (voice.md §52): what was read wrong, and right sentences near them that must stay right. In five kinds of business and written while fixing, so it guards what was fixed and says nothing of new sentences.
- `holdout.jsonl`: 50 more, written by a separate AI agent that was given only the business and this format, not the rules or `said.jsonl`. **Do not read them while building voice**: they show whether voice learnt the test or the language. Real owners' sentences should replace them (N3 in the plan).

- `yo.jsonl`, `ha.jsonl`, `ig.jsonl`: 80 each for VT12, in Yoruba, Hausa and Igbo, with the languages turned on. Written by AI agents, from public pages where there were any. **No native speaker has checked them.** `means` is the English, `doubt` what the writer was not sure of. An owed or paid sentence may also end in Taskiem asking what it lacks ("How did Bisi pay?"), as in English.
- `languages-more.jsonl`: 70 more in each, in more shapes, most not all read yet. Tested in `engine/understanding/tongues`: what is read must have the money said, and the number read only rises.
- `languages-holdout.jsonl`: 20 in each, as `holdout.jsonl`. **Do not read them while building voice.**

`go test -tags e2e ./api -run TestVoiceSaid -v` says each to a business that has what it speaks of and prints the score by area. It needs `TASKIEM_TEST_DATABASE_URL`, runs with the API's tests in CI, and AI is off.

`TASKIEM_VOICE_EVAL=claude-opus-5-5 ANTHROPIC_API_KEY=… go test -tags e2e ./api -run 'TestVoiceAIEval$' -v -timeout 50m` says them all with no model and then with each model named (commas between), and reports what the AI reader (voice.md §48) changed, its cost and its time. `TASKIEM_VOICE_EVAL=none` tries the run for nothing. In GitHub it is the *ai-eval* workflow with suite *voice*. **It spends money.** Of the unseen sentences it gives counts only.

## The gate

- A sentence that was right and is not any more fails.
- `open` marks one that is wrong today, with the step of the plan that is to fix it. It may fail. Once it is right the test fails until the mark is taken off, so the score only rises.
- A sentence that puts in the books what it should not fails, whatever its mark.
- Of the unseen 50, and the languages' 60, only the number right is printed. It may not fall under `voiceUnseenFloor` and `voiceLanguagesUnseenFloor` (`api/voice_corpus_test.go`); raise that when the number rises.

## Format

```json
{"id": "sales-1", "area": "sales", "world": "shop", "say": "sold 2 bags of rice for 90,000 cash", "want": {"state": ["recorded"], "action": ["sales.sell"], "has": ["₦90,000"], "lacks": []}, "open": "VT3"}
```

| Field | Meaning |
| --- | --- |
| `area` | What it is scored under. An area's sentences are said in order to one business, so a later one may lean on an earlier one |
| `world` | The business: `shop`, `auto` (an automation), `bookings`, `school`, `orders` (orders and a rider; `{ref}` and `{ref2}` are its orders), `office` (staff) |
| `want.state` | Any of: `recorded`, `held` (ready, sent on Send), `ready_to_pay`, `waiting` (for a Yes), `answered`, `unsorted` (asks back), `note`, `nothing` (talk) |
| `want.action` | Any of these actions of the catalogue (`api/chat_actions.go`); left out when it does not matter |
| `want.has`, `want.lacks` | What the reply, its question and its choices must and must not show |
| `open` | The step that is to put it right; left out when it is right |
