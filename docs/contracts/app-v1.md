# Business app `app/v1`

A business's own `/name` in people's Taskiem chat ([decision 0101](../decisions/0101-business-apps.md), [the plan](../spec/business-apps.md)). Your system answers each request; Taskiem carries the question, says who is asking, and draws the answer. This page is what a developer needs to connect one.

- The document: `schemas/app-v1.schema.json`, checked by `engine/bizapps`.
- What is here is phase A1. Later phases only add; they are listed [at the end](#still-to-come).

## In short

1. In Taskiem, open **Build → Your app**, choose the word and write your commands.
2. Prove your website (**Storefront → On your website**) and give an `https` address on it, or under it.
3. Make the key. It is shown once.
4. Answer the `POST` below: check the signature first, then answer with JSON.
5. Use **Try a request**, then **Check and publish**. A person at Taskiem checks your company before the first version is live.

## The request

```http
POST /taskiem HTTP/1.1
Content-Type: application/json
Taskiem-Request: req_0193f0c27a5b7c3e9d1f2a4b6c8d0e1f
Taskiem-Signature: t=1799229720,v1=<64 hex digits>

{"v":1,"request":"req_0193f0c27a5b7c3e9d1f2a4b6c8d0e1f","kind":"command","command":"balance","input":{},"preview":false,
 "customer":{"id":"cus_8f2k6m1qzt4w7hbn3xpd","name":"Tolu Ade","phone":"+2348031234567","language":"en"},
 "channel":"app","mode":"live"}
```

| Field | Meaning |
| --- | --- |
| `request` | The number in `Taskiem-Request` again, so that it is signed too: use this one |
| `kind` | `command`; `added` and `removed` if you ask for them. Answer `204` to a kind you do not know |
| `command`, `input` | Which command, and its form's values, already checked against the form |
| `preview` | `true`: say what would happen and **change nothing**. The person has not said yes |
| `customer.id` | `cus_` and 20 letters and digits: this person at your company, always the same, and different at every other company. Use it as the key |
| `customer.id` in `removed` | The same id, with `language` and nothing else about them |
| `customer.name`, `phone`, `phone_verified_at`, `email`, `wallet_account` | Only what you asked to see and the person agreed to. They can take each one back, and may not have it at all, so any of them can be missing: say so with `sorry`. `wallet_account` is an object: `number`, `bank`, `name` |
| `mode` | `live`, or `test` for your own tries and our checks. Change nothing real in `test` |

Read the fields you know and ignore the rest: new ones are added.

## The signature

`v1` is the HMAC-SHA256, in hex, of the time `t`, a dot, and the exact body, with your key. While a key is being changed there are two `v1`: accept either.

1. Refuse a `t` more than five minutes from now.
2. Compute the HMAC over the **raw** bytes of the body, before reading the JSON.
3. Compare in constant time. Answer `401` when none matches.

```js
// Node, with the body as a Buffer
const crypto = require("node:crypto");
function fromTaskiem(header, body, key) {
  const parts = header.split(",").map((p) => p.trim().split("="));
  const t = parts.find(([k]) => k === "t")?.[1];
  if (!t || Math.abs(Date.now() / 1000 - Number(t)) > 300) return false;
  const want = crypto.createHmac("sha256", key).update(`${t}.`).update(body).digest();
  return parts.some(([k, v]) => {
    const got = Buffer.from(v ?? "", "hex");
    return k === "v1" && got.length === want.length && crypto.timingSafeEqual(got, want);
  });
}
```

```python
import hashlib, hmac, time

def from_taskiem(header: str, body: bytes, key: str) -> bool:
    parts = [p.strip().partition("=")[::2] for p in header.split(",")]
    t = next((v for k, v in parts if k == "t"), "")
    if not t.isdigit() or abs(time.time() - int(t)) > 300:
        return False
    want = hmac.new(key.encode(), t.encode() + b"." + body, hashlib.sha256).hexdigest()
    return any(k == "v1" and hmac.compare_digest(v, want) for k, v in parts)
```

A check to try yours with: key `tak_example`, `t` `1799229720`, body `{"v":1}` gives `3b1e311443a0d9d05b86aa6e82a86be934a2af792704649b8005ed174e36e2ca`.

## The same request twice

`request` (and `Taskiem-Request`) is the same when Taskiem sends a request again. **Keep your answer by it and give the same answer again**, without doing the work twice. A preview has its own number, ending in `_preview`.

- A command that only shows something is tried once more by itself, when your system failed quickly. One that took too long is not: the person has waited already.
- One that changes something is sent once after the person's yes. If we do not hear back, the person is told we do not know, and asking again uses the **same** number, for 7 days.
- `added` and `removed` are told once, with one more quick try. Do not count on them: the first request from a `customer.id` you do not know is a new person.

## The answer

Answer `200` with one of these, or `204` when there is nothing to say, within **8 seconds** (**3** for the home card) and 64 KB. Redirects are not followed.

```json
{"answer": {"type": "card", "title": "₦45,000", "state": {"text": "On track", "tone": "good"},
            "pairs": [{"label": "Rent", "value": "₦35,000"}, {"label": "Everyday", "value": "₦10,000"}],
            "buttons": [{"label": "Save", "command": "save"}]}}
```

```json
{"sorry": {"text": "Withdrawals open again on Monday.", "buttons": [{"label": "Call us", "call": "+2348031234567"}]}}
```

| `type` | Holds | At most |
| --- | --- | --- |
| `text` | `text` | 600 letters |
| `card` | `title`, and `sub`, `state`, `text`, `pairs` (`label`, `value`) | 8 pairs |
| `list` | `title`, `rows` (`title`, `sub`, `value`, `state`, `button`), and `empty`: what to say when there are none | 20 rows |
| `steps` | `title`, `steps` (`title`, `sub`, `state`: `done`, `now` or `next`) | 10 steps |
| `home` | `title`, `tiles` (`label`, `value`, `sub`) | 4 tiles |

- Any answer may have up to 4 `buttons`. Each does one thing: `command` with `input` (one of your own commands), `call` (a phone number), or `link` (an `https` page on a website you proved).
- `state.tone` is `good`, `warn` or `bad`.
- Write a figure as it should be read (`"₦45,000"`). A `value` has at most 40 letters and is never cut: a longer one is refused.
- Titles and labels that are too long are cut with "…". Control characters and `https://` are taken out of words.
- An account number written beside a bank's name or the word account is shown with its last four digits only.
- An answer that asks a person to type a PIN, a code, a password, a BVN or a card is refused.

Anything else is trouble. The person is told in plain words, and you see why under **Activity**:

| You send | The person is told | Sent again |
| --- | --- | --- |
| `5xx`, `408`, `429`, or no connection | You did not answer | Reads: once more |
| Nothing in time | You did not answer | No |
| `401`, `403`, another `4xx`, a redirect, or JSON we cannot draw | You sent something we could not show | No |

When it does not answer, answers `5xx`, or answers `401` 5 times one after another, we ask your system once a minute until it answers, and tell your owners once. Another `4xx` does not count: it is a no to one request.

## Previews

A command that is not `answers_at_once` comes first with `"preview": true`. Answer with what will happen ("Save ₦5,000, new balance ₦50,000"), or `sorry` when it cannot be done. The person sees it with **No** and **Yes**. A yes sends the request with `"preview": false`.

## The document

**Your app** writes it for you; it is also what `GET` and `PUT /v1/app` hold.

```json
{
  "app": "app/v1",
  "handle": "gorro",
  "name": "Gorro",
  "about": "Savings, loans and Ajo",
  "colour": "purple",
  "sees": ["name", "phone"],
  "connection": {"url": "https://api.gorro.example/taskiem", "test_url": "https://test.gorro.example/taskiem"},
  "home": {"command": "balance"},
  "commands": [
    {"name": "balance", "title": "Balance", "about": "What you have saved", "says": ["how much have I saved"], "answers_at_once": true},
    {"name": "save", "title": "Save money", "about": "Put money in your savings",
     "input": {"type": "object", "required": ["amount"],
               "properties": {"amount": {"type": "integer", "title": "How much", "minimum": 100}}}}
  ],
  "on": {"added": true, "removed": true},
  "help": {"phone": "+2348031234567", "hours": "Monday to Friday, 9 to 5"}
}
```

| Part | Rules |
| --- | --- |
| `handle` | 3 to 20 small letters and digits, starting with a letter. Look-alikes count as the same word (`g0rro` is `gorro`). It can change once a year |
| `sees` | Any of `name`, `phone`, `email`, `wallet_account` |
| `home` | A command that answers at once and needs nothing filled in |
| `commands` | 1 to 24. `help`, `remove`, `report` and `settings` are Taskiem's in every app |
| `commands[].input` | Up to 10 fields: `string`, `number`, `integer` or `boolean`, each with a `title`; `enum`, `format`, limits. No PIN, password, code, BVN, NIN or card, and no field called `customer` |
| `commands[].answers_at_once` | It only reads. Say it only when it is true: nobody is asked first |
| `commands[].workflow` | The id of a workflow of yours that is a tool for customers, in place of your system. Take `input` and `answers_at_once` out: the workflow says them. Inside it, `trigger.customer` is who is asking |
| `help` | A phone number or an email people can reach you by |

## What is tried before it is published

Every command of your own system on your test address (one that changes something as a preview only; one by workflow is not tried here); a request with a wrong signature, which must get `401`; and the same request twice, which must get the same answer. All are sent with `"mode": "test"`, for a customer you do not know: answer `sorry` or an empty list, not an error and never someone else's data.

What your app says (its name, its lines, its commands) is read too: some words are refused, and some wait for a person at Taskiem ([what is not allowed](../moderation.md#what-is-not-allowed)). Giving a live app another word or another web address, and closing it, ask you for a passkey or an authenticator code.

## Still to come

Not accepted yet, and refused if sent: `ask` (one more question), `pin` (your own PIN, locked so only you can open it), `wait` (answer later) and `link` (bring an account they have) in phase A2; `pay` in phase A3. Choices from your system in a form, and messages you start, come in A2.
