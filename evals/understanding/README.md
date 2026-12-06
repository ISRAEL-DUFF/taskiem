# Understanding evaluation suite

**Synthetic seeds pending review by people.** Every message here was written by engineering from the messages people send to be paid, and every one outside English is a draft until a native speaker reviews it ([needs-people AI2](../../docs/needs-people.md#phase-3)). Account numbers are made up (those for deposit money banks fit their bank's check digit).

The suite checks the understanding engine ([docs/spec/understanding.md](../../docs/spec/understanding.md)) on its first frame, a bank account to pay: each message must give the account number, bank, name and amount expected, and a message with no account (an order's reference, a phone, a code, a card) must give none.

- `go test ./engine/understanding` reads every message with the rules alone and fails below the bar in `engine/understanding/eval.go`, or on any account read from a message that holds none.
- `go run ./tools/aieval -mode understanding` reads them with the rules, then through the model path where the rules ask for it and for every case with a recorded answer (`model`): offline, the fake provider gives that recorded answer, so the grounding is measured (a bank or a number the model invents is refused); `-provider anthropic` asks the real model. `-compare evals/understanding/baseline.json -tolerance 0` is the CI gate.

`chat/messages.jsonl` is the Taskiem chat's (phase 3): a message, the saved things the business has (`known`), and the action the engine should pick (`""` for none: the model or the menus read it), the values it should read, as the action's fields take them, and whether it should be `sure` enough to act with no model. `go test ./api -run TestEngineChatCorpus` scores it.

`places/addresses.jsonl` is the address reader's (phase 2): an address as people write it and its parts (`street`, `area`, `lga`, `state`, `landmark`; "" when it says none). `go test ./engine/understanding -run TestAddressCorpus` scores it.

## Format

```json
{"id": "founder-1", "text": "0123456789 Access, Francise John", "want": {"account": "0123456789", "bank": "Access Bank", "name": "Francise John", "amount_kobo": 0}, "tags": ["founder", "one-line", "typo"], "source": "synthetic"}
```

| Field | Meaning |
| --- | --- |
| `text` | The message, as it arrives (several lines, emoji and all) |
| `want.account` | The account number, ten digits; "" when the message holds none |
| `want.bank` | The bank's full name as Taskiem keeps it (`engine/understanding/banks.go`); "" when the message does not name one, or names one the reader may not pick |
| `want.name` | The name as written, without a title; "" when none |
| `want.amount_kobo` | The amount to pay; 0 when none, or when it is not clear which |
| `model` | A recorded model answer (`{"fits", "values"}`), for the model path offline |
| `tags` | `founder`, `one-line`, `multi-line`, `labelled`, `typo`, `pidgin`, `yoruba`, `hausa`, `igbo`, `amount`, `ocr`, `whatsapp`, `two-numbers`, `negative`, `ref`, `mfb` (a microfinance or mortgage bank of the full list, or an everyday word that is one's name), `template` (made from a realistic shape with varied names, banks and amounts), `holdout` (written after the readers, to check they were not fitted to the rest), `model` |

Changing or adding cases changes the baseline: regenerate it with `go run ./tools/aieval -mode understanding -baseline-out evals/understanding/baseline.json` in the same change.
