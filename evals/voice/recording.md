# Recordings to test the hearing

How to collect the recordings that choose the speech service (VT10, [voice.md](../../docs/spec/voice.md) §49). About 200 are enough to choose. They are people's voices: **they never go in this repository**, in a chat, or in an email.

## Who, and where

- 10 to 15 shop owners or staff, about 20 recordings each. Men and women, different ages and home languages, at least three who speak Pidgin as they normally do.
- On their own phone. Half in a quiet room; half in the shop, the market, or beside a generator.
- The phone's own recorder is fine (M4A). Also have a few people send five of theirs as WhatsApp voice notes and save those files (OGG), since WhatsApp's sound is different.

**Yoruba, Hausa and Igbo** (VT12): the same again for each, 10 speakers with 20 recordings, from different places (Hausa from Kano and from the south, Igbo from Anambra, Imo and Enugu, Yoruba from Lagos, Ibadan and Ekiti). Ask them to speak as they do in the shop, with English words where they use them. Someone who speaks the language writes down `said`, with tone marks and dots if they can. Do these after the native speaker's check of the words.

## Consent

Read this to each person, and have them sign it or say yes in a first recording:

> I agree that these recordings of my voice are used only to test how well Taskiem hears people. To test that, they are sent to the speech services being compared. They are not used for anything else and not shared with anyone else. I can ask for mine to be deleted at any time, and it will be.

Write down the day. A recording with no day is refused by the tool. When someone asks for theirs to be deleted: delete the files and their lines in `clips.jsonl` and `heard.jsonl`.

**Made-up names, phone numbers and account numbers only.** Give them the names below to use.

## What to say

Give the situation, not the sentence, so they say it their own way. The made-up business is Ada Stores. It sells rice, Indomie, garri and beans. Tunde and Kemi work there. Bisi, Chinedu, Mama Tunde and Alhaji Musa buy there.

1. You sold two bags of rice for ninety thousand. They paid cash.
2. Someone bought three cartons of Indomie, by transfer. You choose the price.
3. Mama Tunde took a bag of rice and paid half. She will bring the rest on Friday.
4. Bisi gave you two thousand from what she owes.
5. Chinedu owes you seventeen thousand five hundred.
6. You want to know how much Bisi is owing.
7. You bought fuel for the generator.
8. You paid someone to repair the freezer.
9. You want Alhaji Musa to pay you. Ask Taskiem to remind him.
10. Send Bisi an invoice for two cakes and delivery.
11. You counted the rice. It is not what the book says.
12. New goods came from your supplier.
13. The garri has finished.
14. You want to know how the shop did today.
15. Tell Tunde to do something before closing.
16. You made a mistake in the last one. Correct it.
17. Two things in one breath: something you sold, and something you spent.
18. Kemi did not come to work today.
19. A price has changed. Tell Taskiem.
20. Anything you would really say to it on a normal day.

## The folder

A folder of its own, outside the repository, on an encrypted disk or in private storage. Only those doing the test can open it.

`clips.jsonl`, one line for each recording:

```json
{"file": "s03-07.m4a", "said": "I buy fuel five thousand for gen", "names": [], "language": "pcm", "speaker": "s03", "phone": "Tecno Spark 10", "place": "noisy", "consent": "2027-01-05"}
```

| Field | Meaning |
| --- | --- |
| `file` | The recording, in this folder: m4a, ogg, opus, mp3, aac, wav, webm or amr |
| `said` | What was really said, word for word, by someone who listened to it. Not what they meant to say |
| `names` | The people and products named, spelled as the business spells them |
| `language` | `en`, `pcm`, `yo`, `ha` or `ig` |
| `speaker` | A code, never their name |
| `phone`, `place` | The phone; `quiet` or `noisy` |
| `consent` | The day they agreed |
| `made` | `true` for a made voice: a guide only, counted apart, no consent needed |

`names.json`, the business's names. Only products and staff are sent to a service, as Taskiem does:

```json
{"products": ["Rice", "Indomie", "Garri", "Beans"], "staff": ["Tunde", "Kemi"], "customers": ["Bisi", "Chinedu", "Mama Tunde", "Alhaji Musa"]}
```

## Comparing

```sh
export OPENAI_API_KEY=… ELEVENLABS_API_KEY=… INTRON_API_KEY=…
go run ./tools/voicecompare -clips ~/taskiem-clips -check     # checks the folder and says the cost; sends nothing
go run ./tools/voicecompare -clips ~/taskiem-clips            # spends money, at most -max-dollars (5)
```

`-services` picks others (`openai:gpt-4o-transcribe,elevenlabs:scribe_v2,intron`), and `-no-names` shows what sending the names is worth. What was heard is kept in `heard.jsonl` beside the recordings and is not paid for twice; the figures go to `report.md` there.

How to read them, in this order: **amounts right**, then names, then Pidgin and noisy places (their own tables), then time and cost. "If an unsure number waited for a tap" is for setting `voice.UnsureUnder`: a good bar catches most wrong amounts and stops few right ones.
