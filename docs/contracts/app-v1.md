# Business app `app/v1`

A business's own `/name` in people's Taskiem chat ([decision 0101](../decisions/0101-business-apps.md), [the plan](../spec/business-apps.md)). Your system answers each request; Taskiem carries the question, says who is asking, and draws the answer. This page is what a developer needs to connect one.

- The document: `schemas/app-v1.schema.json`, checked by `engine/bizapps`.
- What is here is phases A1 to A4. Later phases only add.
- A service to start from, with a helper for the request and the signature: [`examples/company-app`](../../examples/company-app/README.md). The signature check in Python, PHP, Ruby, Go and Java is in its `checks`.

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
 "customer":{"id":"cus_8f2k6m1qzt4w7hbn3xpd","name":"Tolu Ade","phone":"+2348031234567","language":"en","type":"person"},
 "channel":"app","mode":"live"}
```

| Field | Meaning |
| --- | --- |
| `request` | The number in `Taskiem-Request` again, so that it is signed too: use this one |
| `kind` | `command`; `added` and `removed` if you ask for them; `link`, `unlinked` and `stopped` for [more than one turn](#more-than-one-turn); `event` for the answer to [a message that asks](#messages-you-start); `choices` for [a field of a form](#choices-from-your-system); `paid` for [a payment](#being-paid); `call` for [a workflow of yours that asks](#a-workflow-that-asks-your-system). Answer `204` to a kind you do not know |
| `command`, `input` | Which command, and its form's values, already checked against the form |
| `preview` | `true`: say what would happen and **change nothing**. The person has not said yes |
| `customer.id` | `cus_` and 20 letters and digits: this person at your company, always the same, and different at every other company. Use it as the key |
| `customer.type` | `person`, or `business` when [a business added your app](#businesses-as-customers) |
| `asked_by` | Of a business only: who of it asked, as `id` (`mem_…`) and `name` |
| `customer.id` in `removed` | The same id, with `language` and nothing else about them |
| `customer.name`, `phone`, `phone_verified_at`, `email`, `wallet_account` | Only what you asked to see and the person agreed to. They can take each one back, and may not have it at all, so any of them can be missing: say so with `sorry`. `wallet_account` is an object: `number`, `bank`, `name` |
| `customer.account` | Your own number for them, once they [brought an account](#an-account-they-already-have) |
| `turn`, `first`, `pin`, `link` | [More than one turn](#more-than-one-turn) |
| `mode` | `live`, or `test` for your own tries and our checks. In `test` change nothing real, and answer with made-up people, never a real one's data |

Read the fields you know and ignore the rest: new ones are added.

## The signature

`v1` is the HMAC-SHA256, in hex, of the time `t`, a dot, and the exact body, with your key. While a key is being changed there are two `v1`: accept either.

1. Refuse a `t` more than five minutes from now.
2. Compute the HMAC over the **raw** bytes of the body, before reading the JSON.
3. Compare in constant time. Answer `401` (or `403`) when none matches: any other answer fails **Check and publish**.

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
- `added` is told once, with one more quick try; `removed` again for three days until you hear it, under the same number. Do not count on them: the first request from a `customer.id` you do not know is a new person.

## The answer

Answer `200` with one of these, or `204` when there is nothing to say, within **8 seconds** (**3** for the home card and for choices) and 64 KB. Redirects are not followed.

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
| `people` | `title`, `people` (`name`, `sub`, `state`: `done`, `waiting`, `late` or `no`, and `turn`: true for whose turn it is), and `sub`, `state`, `text`, `pairs` | 30 people, 8 pairs |
| `progress` | `title`, `progress` (`value`, `target`, `percent`), and `sub`, `state`, `text`, `pairs` | 8 pairs |
| `terms` | `title`, `terms`, and `sub`, `text`, `pairs`: see [Terms](#terms) | 12 pairs |
| `home` | `title`, `tiles` (`label`, `value`, `sub`) | 4 tiles |

- Any answer may have up to 4 `buttons`. Each does one thing: `command` with `input` (one of your own commands), `call` (a phone number), `link` (an `https` page on a website you proved), or `share` ([a card for their chats](#a-card-to-share)).
- Any answer may have a [`photo`](#a-photo), and a command that only reads may have a [longer answer](#opened-full).
- `state.tone` is `good`, `warn` or `bad`.
- Write a figure as it should be read (`"₦45,000"`). A `value` has at most 40 letters and is never cut: a longer one is refused.
- Titles and labels that are too long are cut with "…". Control characters and `https://` are taken out of words.
- An account number written beside a bank's name or the word account is shown with its last four digits only.
- An answer that asks a person to type a PIN (use [`pin`](#your-pin)), a code, a password, a BVN or a card is refused.

### A photo

`"photo": {"link": "https://www.gorro.example/classes/spin.jpg", "words": "A spin class"}` goes over the answer. The `link` is on a website you proved, or at the address your system answers at, and `words` say what it shows, for someone who cannot see it. A JPEG, PNG or WebP, at most 2 MB; a wide one looks best (800 by 400).

Taskiem fetches it when the person looks, makes it anew and shows it itself, so you do not learn who looked or from where. The request is a plain `GET` with no signature: a photo only one person may see needs an address nobody can guess. One that cannot be fetched is left out. It is shown for 7 days.

### Opened full

Put `"open": true` on the answer of a command that is `answers_at_once`, and the person sees **Open** under it. Pressed, the same command comes again with the same `input` and `"full": true`. Answer with up to 10 sections, each written as an answer is, whose `title` may be left out:

```json
{"full": {"title": "Your savings", "sub": "Since March",
          "sections": [
            {"type": "home", "tiles": [{"label": "Saved", "value": "₦45,000"}, {"label": "Loan left", "value": "₦21,000"}]},
            {"type": "progress", "title": "Rent", "progress": {"value": "₦35,000", "target": "₦100,000", "percent": 35}},
            {"type": "list", "title": "This month", "rows": [{"title": "Saved", "sub": "Monday", "value": "₦5,000"}]}],
          "buttons": [{"label": "Save", "command": "save"}]}}
```

It is a page of its own, and is not kept in the chat. Answer `answer` instead and it is shown alone.

### Terms

What a person gets, what they give, and everything else before they agree. Send it as the answer to a **preview**: the button under it says **Agree**, and their yes is the request without `preview`.

```json
{"answer": {"type": "terms", "title": "Your offer", "sub": "From Gorro Technologies Ltd",
            "terms": {"loan": {"received": "₦60,000", "repaid": "₦63,000", "interest": "₦3,000", "fees": "None",
                               "yearly_rate": "60%", "due": "8 January 2027", "late": "₦200 a day, ₦3,000 at most"}},
            "pairs": [{"label": "Repayments", "value": "3, of ₦21,000"}]}}
```

- **A loan** goes in `loan`, with every one of those seven. One that is empty is refused, and so are terms that read as a loan's and are not sent as one. Write `"None"` when there is none.
- **Anything else** (a gym contract, a booking) has `get` and `give`, each a `label` and a `value`, and the rest in `pairs`.
- `document` is a `label` and a `link` to the whole paper, on a website you proved.

### A card to share

```json
{"answer": {"type": "people", "title": "Market women", "sub": "₦10,000 a week", "state": {"text": "Round 3 of 8"},
            "people": [{"name": "Bola Ige", "state": "waiting", "turn": true}, {"name": "Ngozi A.", "state": "done"}],
            "buttons": [{"label": "Share it", "share": {
              "title": "₦10,000 a week", "sub": "Market women, an Ajo with Gorro",
              "pairs": [{"label": "Each turn gets", "value": "₦80,000"}],
              "progress": {"value": "6", "target": "8 have agreed", "percent": 75},
              "buttons": [{"label": "Join", "command": "save", "input": {"amount": 10000}}]}}]}}
```

The person chooses one of their chats or groups, and your card goes there as their message. It has one or two `buttons`, each a `command` or a `link`. Whoever presses **Join** adds your app if they have not, and that command comes to you as **theirs**, with the `input` you put on it: put your invitation's code there. You learn who pressed, and nothing of the chat, who else is in it or who shared it. The card stays as it was shared, and cannot be forwarded.

Anything else is trouble. The person is told in plain words, and you see why under **Activity**:

| You send | The person is told | Sent again |
| --- | --- | --- |
| `5xx`, `408`, `429`, or no connection | You did not answer | Reads: once more |
| Nothing in time | You did not answer | No |
| `401`, `403`, another `4xx`, a redirect, or JSON we cannot draw | You sent something we could not show | No |

When it does not answer, answers `5xx`, `408` or `429`, or answers `401` 5 times one after another, we ask your system once a minute until it answers, and tell your owners once. Another `4xx` does not count: it is a no to one request. To one of a workflow that the person paid in, every one of these is asked again for about three hours ([A workflow that asks your system](#a-workflow-that-asks-your-system)).

## Previews

A command that is not `answers_at_once` comes first with `"preview": true`. Answer with what will happen ("Save ₦5,000, new balance ₦50,000"), or `sorry` when it cannot be done. The person sees it with **No** and **Yes**. A yes sends the request with `"preview": false`.

## More than one turn

A command need not be over in one go. Instead of `answer` or `sorry`, send one of these. Taskiem asks the person in its own screens and sends the **same command again as its next turn**, with what they gave.

| You send | The person sees | What comes next |
| --- | --- | --- |
| `ask` | Your question, with choices or a field | The same `input`, and your field in it |
| `pin` | Taskiem's screen for **your** PIN | The same request, with `pin`: locked, for you alone |
| `wait` | Your words, and that they can leave the chat | Nothing. You answer later |
| `link` | "Bring the account you have" | Requests of `kind` `link`, and then the command from its start |

- **Each turn has a number of its own**, so "the same request, the same answer" still holds: `req_…`, `req_…_2`, `req_…_3`. From the second on, `turn` says which and `first` is the number without its turn.
- **Do nothing until you have what you asked for.** A person may leave: half an hour later the request is over, and you are not told.
- At most 3 questions in all, the same one again counted too; and 12 turns before the yes and 12 after it.
- In a preview you may send `ask` and `link`. `pin` and `wait` come after the yes.

### One more question

```json
{"ask": {"text": "Which savings?", "field": {"name": "from", "choices": [
  {"value": "sv_1", "label": "Rent", "sub": "₦40,000 · Locked until 1 June", "note": "₦50 fee"},
  {"value": "sv_2", "label": "Everyday", "sub": "₦10,000 · Any time", "note": "Free"}]}}}
```

Up to 20 choices: `value` comes back in `input`, the rest is shown. For something typed, give a `schema` in place of `choices`, written as a field of a form: `{"name": "amount", "schema": {"type": "number", "minimum": 100, "x-form": {"unit": "naira"}}}`. Something you always need belongs on the command's form.

### Choices from your system

When a field of a form can only be chosen from what you know (their parcels, the free times on a day), name the list in the document: `"parcel": {"type": "string", "title": "Parcel", "choices": "parcels"}`. As the form opens we send `"kind": "choices"`, with `"choices": {"name": "parcels", "field": "parcel"}` and in `input` what is filled in so far. Answer in **3 seconds**:

```json
{"choices": [{"value": "SG-1182", "label": "Shoes, to Lekki", "sub": "On the way", "note": "₦1,800"}], "empty": "You have no parcels yet."}
```

Up to 50. Always give `empty` when the list may be empty. When the choices depend on other fields, say which: `"choices_after": ["day"]`; the list is asked for once they are filled in, and again when one changes. What was chosen comes back as the field's `value`; check it, as anything that comes from outside. Words in a chat never fill such a field in: the person chooses.

### Your PIN

If people have a PIN with you, your system checks it. Taskiem never learns it: the phone locks it with your public key, and Taskiem's servers pass on what they cannot open. The locked one is forgotten when your system has answered; when a workflow asked for it, it stays in that run's record, still locked with your key.

1. Make a P-256 key pair. Keep the private half in your system. Put the public half in the document, under `pin`, with why you ask and how many digits. A person at Taskiem looks before it is live, and changing the key later asks you for a passkey.
2. After the yes, answer with `pin`: what it is for, and up to 8 pairs shown above it.

```json
{"pin": {"for": "Withdraw ₦5,000", "pairs": [{"label": "From", "value": "Everyday, at Gorro"}]}}
```

3. The next turn has `"pin": "eyJhbGciOi…"`: a JWE (RFC 7516) in compact form, `ECDH-ES` with `A256GCM`. `kid` is the thumbprint (RFC 7638) of the key it was locked with; `apv` is the number of this turn. Any JOSE library opens it, or:

```js
// Node. priv is your private key (crypto.createPrivateKey), request the
// number of the request it came with.
function openPin(jwe, priv, request) {
  const [head, , iv, body, tag] = jwe.split(".");
  const h = JSON.parse(Buffer.from(head, "base64url"));
  if (h.alg !== "ECDH-ES" || h.enc !== "A256GCM" || Buffer.from(h.apv, "base64url").toString() !== request) throw new Error("not for this request");
  const z = crypto.diffieHellman({ privateKey: priv, publicKey: crypto.createPublicKey({ key: h.epk, format: "jwk" }) });
  const n = (v) => { const b = Buffer.alloc(4); b.writeUInt32BE(v); return b; };
  const part = (s) => { const b = Buffer.from(s); return Buffer.concat([n(b.length), b]); };
  const key = crypto.createHash("sha256").update(Buffer.concat([n(1), z, part("A256GCM"), n(0), part(request), n(256)])).digest();
  const d = crypto.createDecipheriv("aes-256-gcm", key, Buffer.from(iv, "base64url"));
  d.setAAD(Buffer.from(head)); d.setAuthTag(Buffer.from(tag, "base64url"));
  const { pin, request: inside } = JSON.parse(Buffer.concat([d.update(Buffer.from(body, "base64url")), d.final()]));
  if (inside !== request) throw new Error("not for this request");
  return pin;
}
```

4. Compare the number inside with this request's, then check the PIN, and count the tries. Answer as usual; or that it was wrong, and the person is asked again; or `sorry` when there are none left.

```json
{"pin": {"error": "wrong", "tries_left": 2}}
```

When we do not hear back after a PIN, asking again sends the same number **without** the PIN: give the answer you kept by that number, or ask for the PIN again if you did nothing.

### An answer that comes later

```json
{"wait": {"text": "Looking for a rider. You can leave this chat.", "for": "20m", "stop": "Stop looking"}}
```

`for` is from `1m` to `24h` (an hour if you leave it out). When you know, send the answer yourself, with an API key that holds only **Business app: send answers** (`app.answer`; **Settings → API keys**):

```http
POST /v1/app/answers/req_0193f0c27a5b7c3e9d1f2a4b6c8d0e1f
Authorization: Bearer <your API key>

{"answer": {"type": "card", "title": "Musa is coming", "sub": "On a green motorbike, in about 8 minutes"}}
```

- `204`: it is a new card in their chat, and their phone says that you answered, not what. The same answer again is `204` too, and shown once.
- `409`: you answered already in another way, the person stopped or removed your app, or `wait` has not reached us yet (try again in a few seconds). `422`: it cannot be shown, with why. `503`: we have it, and could not put it in their chat yet; send the same again after `Retry-After`.
- After `for` the card says you have not answered; a later answer is still taken for 7 days.
- When the person presses your `stop` you get `kind` `stopped` with `first`, the number you are to stop. `204` or an answer: it is stopped. `sorry` ("The rider is already on the way."): it is not, and they read why.

### An account they already have

A phone number in Nigeria is given out again, so "has this number today" does not prove "is your old customer". Set `"accounts": true` and answer `{"link": true}` when you do not know `customer`. When the person says yes to bringing theirs, you get `kind` `link` with `"link": {"step": "start"}` and the `input` of what they first asked. Find the account, send your own code to where **you** reach them, and say where, mostly hidden:

```json
{"link": {"sent_to": "t•••@gmail.com", "digits": 6, "pairs": [{"label": "Account", "value": "GR••• 4471"}]}}
```

They type it in Taskiem, and you get `"link": {"step": "code", "code": "491735"}`. Answer with your own number for them, that the code was wrong, or `sorry`:

```json
{"account": "GR4471"}
```

```json
{"link": {"error": "wrong", "tries_left": 2}}
```

From then on every request has `customer.account`, until they remove your app or their phone number changes. Then you get `kind` `unlinked`, with the account it was.

## Being paid

Set `"pays": true` and open a Taskiem wallet for the business (**Receive money**). Then a command that needs money answers with `pay`:

```json
{"pay": {"amount_kobo": 500000, "for": "Rent savings", "ref": "sv_201", "wait": "30m"}}
```

| Field | Meaning |
| --- | --- |
| `amount_kobo` | In kobo, from 100 (₦1) |
| `for` | What it is for, up to 40 letters |
| `ref` | Your own number for this one payment: letters, digits, `.` `_` `:` `/` `-`, up to 64 |
| `wait` | How long it may be paid, from `1m` to `24h`; 30 minutes unless you say |

The person sees your registered name, the amount and what it is for, over the preview you gave, and pays on Taskiem's own payment screen with their Taskiem PIN, fingerprint or passkey. You never see that. It comes to your business's own Taskiem wallet at once, with no fee; an answer cannot name another account. They can also send it by bank transfer, to a number made for that one payment. Each person chooses the most your app may be paid from their wallet in a day (₦50,000 to start).

**When it is paid** you get a request of kind `paid`:

```text
{"v":1,"request":"req_…_2","first":"req_…","kind":"paid","command":"save","customer":{"id":"cus_8f2k6m1qzt4w7hbn3xpd"},
 "paid":{"ref":"sv_201","payment":"pay_0193f0c27a5b7c3e9d1f2a4b6c8d0e1f","amount_kobo":500000,"paid_at":"2027-01-06T13:31:05Z"}, …}
```

- Do what was paid for, and answer as any command: `answer` or `sorry`. What you say takes the place of the payment on the same card. `wait` is a later answer: we have your word that you have the payment. `204` is "I have it, nothing to add".
- **Until you answer we tell you again**, after 15 seconds, then further and further apart, for 30 days, always with the same `request` and `payment`. Count a `payment` once, and give the same answer again.
- `amount_kobo` is what came: a bank transfer can bring more than you asked for.
- After a minute the person's card says **Checking**, after 15 minutes your own people are told, and after 24 hours Taskiem's people are told. The person always has their receipt and a way to call you.
- Any of these is your answer to a payment: `answer`, `sorry`, `wait`, `204`, or sending **all** of it back.

**When your system confirms nothing for anyone**, people can still pay, and we tell them it is slow. It starts once one payment has waited 24 hours, or three from at least two people have waited an hour, with nothing confirmed since they were made. One person's problem does not start it while you confirm others. Payments a [workflow](#a-workflow-that-asks-your-system) asked for do not count.

| When | What happens |
| --- | --- |
| While it confirms nothing | Who is about to pay sees "Gorro is slow to confirm payments right now. You can still pay. It may take longer, and we'll tell you when Gorro confirms it." [Repeated payments](#repeated-payments) on a fixed date wait. You are told, and again each day |
| It confirms one | The warning goes, and we ask about all the others at once. **Your app → Payments → Ask it again now** (`POST /v1/app/payments/ask`) asks your system at once |
| A week in which it confirms nothing | Your app stops. People keep their receipts and your phone number. Taskiem's people reach you, and open it again once your system answers |
- `"late": true`: it came after `wait`, or after the person said not now (a bank transfer can). Take it, or send it back.
- `customer` has the id and your own `account` for them only. A payment is told to you even if they removed your app since.

**Not now** comes as kind `stopped`, with `"paid": {"ref": "sv_201"}` and no `payment`: nothing was paid. A payment nobody made in its time is over without a word.

**To look, or to send it back**, use the key of [later answers](#an-answer-that-comes-later):

- `GET /v1/app/payments/{payment}`: how it stands, and what was sent back.
- `POST /v1/app/payments/{payment}/refund` with `{"ref": "rf_12", "amount_kobo": 200000}`; without `amount_kobo`, all that is left of it. `ref` is your own number for the refund: the same one again is the same refund. `202`: it goes from your wallet to the person's, with no fee, and the person's card says so. With too little in your wallet it waits, and goes by itself once there is enough. `state` is `due`, `short`, `sent`, or `by_hand` when Taskiem cannot send it (a bank transfer with no account to send to) and you must. `409`: it was not paid, or less than that is left.

A second payment of the same request, and a transfer of less than you asked for, go back by themselves, to the payer's Taskiem wallet: you are not told of them as `paid`. When they have no wallet they are `by_hand`, and you send them back. All of them are under **Your app → Payments**.

## Repeated payments

A person agrees once, with their Taskiem PIN, and each later payment comes to your wallet by itself: a gym's monthly plan, a school's fees each term. They are told the day before each one, can skip one, and can stop at any time. You need `"pays": true`. A loan cannot be paid back this way.

**Who starts each payment** is yours to choose, for each thing you offer:

| `by` | Who starts it | The amount |
| --- | --- | --- |
| `date` | Taskiem, on its date. Your system does nothing | The same every time |
| `ask` | Your system [asks for each one](#asking-for-a-payment) | It can change, up to the most they agreed to |

Make them under **Your app → Repeated payments**, or in the document:

```json
{"plans": [{"name": "monthly", "for": "Monthly plan", "by": "date", "amount_kobo": 1500000, "every": "month", "months": 12, "day": 1, "first": "days_left"}],
 "commands": [{"name": "join", "title": "Join", "about": "₦15,000 every month", "plan": "monthly"}]}
```

| Field | Meaning |
| --- | --- |
| `name` | Yours, 2 to 24 small letters, digits or dashes |
| `for` | What it is for, up to 40 letters |
| `amount_kobo` | Each payment; of `ask`, the most one may be |
| `every` | `week`, `month` or `term` (three months) |
| `months` | For how long, 1 to 12; of `term`, 3, 6, 9 or 12. After that they agree again |
| `day` | The day everyone pays on: 1 to 31 of the month (31 is the last day of a shorter one), or 1 (Monday) to 7 of the week. Left out, it is the day each person joined |
| `first` | With `day`, what joining between two of those days costs: `full`, or only the `days_left` |
| `first_kobo` | The payment made as they agree, when it is not worked out from the above. Of `ask`, nothing is paid then unless you say it |

A command with `plan` shows it with nothing asked of your system. To decide for each person, answer any command with `agree`:

```json
{"agree": {"plan": "monthly", "ref": "m-204", "amount_kobo": 1200000, "wait": "1h"}}
```

`ref` is your own number for what they join, up to 50 letters. What you give beside `plan` takes the place of the plan's own; without `plan`, give all of it. `wait` is how long they have to agree, as for [a payment](#being-paid).

### What you are told

Each payment comes as any other, kind [`paid`](#being-paid), with `agreement` and `on` (its day) beside `ref`. The `ref` is the one you asked with, or, of a date, yours for what they joined and the day: `m-204:2027-02-01` (with `:2` after it, when they stopped and agreed again under the same `ref` that day). Answer it as any payment.

The rest comes as kind `agreement`. Answer `204`; until you do, we tell you again, for 30 days:

```text
{"v":1,"request":"req_…","kind":"agreement","customer":{"id":"cus_8f2k6m1qzt4w7hbn3xpd"},
 "agreement":{"id":"agr_0193f0c27a5b7c3e9d1f2a4b6c8d0e1f","ref":"m-204","plan":"monthly","what":"agreed","amount_kobo":1500000,"last":"2027-12-01","at":"2027-01-15T09:02:00Z"}, …}
```

| `what` | Meaning |
| --- | --- |
| `agreed` | They agreed. Keep `id`: you ask for payments with it |
| `skipped`, `not_skipped` | They skipped the payment of `on`, or put it back |
| `unpaid` | The payment of `on` was not made, and we stopped trying. `why` is `no_money` or `not_possible` |
| `new_price` | They agreed to your new price, from `on` |
| `ended` | Nothing more comes. `why`: `stopped` (they did), `removed` (they removed your app), `new_price` (they did not agree to it), `finished`, `company` (you did), or `closed` |

With too little in the wallet, we try for two days, then tell you both. Part of an amount is never taken. While your system [confirms nothing](#being-paid), these wait too.

### Asking for a payment

Only for `ask`. Use the key of [later answers](#an-answer-that-comes-later):

```text
POST /v1/app/collect
{"agreement": "agr_0193f0c2…", "amount_kobo": 1350000, "ref": "inv-88", "for": "February", "on": "2027-02-15"}
```

- `on` is from tomorrow to 14 days ahead; tomorrow when you leave it out. `for` is optional.
- The same `ref` again is the same payment, and answers how it stands: `planned`, `told`, `paying`, `unpaid` (we are trying again), `paid`, `skipped`, `missed` or `cancelled`.
- `409`, in words, and nothing is taken: more than they agreed to, a second one in the same week, month or term, one they skipped, too early, or after the end.
- A workflow does the same with **Ask for one of their repeated payments** (`app@1/collect`).

### Changing the price, and ending

- `POST /v1/app/agreements/price` with `{"plan": "monthly", "amount_kobo": 1800000, "from": "2027-05-01", "why": "Two new trainers", "who": "now"}`, or one `agreement` in place of `plan`; at least 7 days ahead. Each person is asked. Those who do not agree pay the old price until then, and their payments end. A lower price needs no yes. Changing the plan itself changes it only for who joins after.
- There, `who` is `now` (who pays already, when left out), `joiners` (who joins from now on: no `from`, and the plan is published with that price) or `both`. The last two need a `plan` and a key that may publish the app.
- `POST /v1/app/agreements/price/keep` with a `plan` or an `agreement` takes back a higher price that has not started: everyone who was asked is told that the old price stays, those who agreed too. A lower one stays.
- `POST /v1/app/agreements/{agreement}/end` ends one; the person is told.
- `GET /v1/app/agreements` lists them, 50 at a time (`before`; `status`: `active`, `unpaid` or `ended`; `plan`, with `answer`: `waiting`, `agreed` or `no`; `q`: a name, a phone or your number), with the `plans` people pay now and how many agreed to a new price, and `GET /v1/app/agreements/{agreement}` is one with its payments. `name` and `phone` are there when your app asks to see them and the person shares them. All of this is also under **Your app → Repeated payments**.

## Businesses as customers

Put `"for": ["people", "businesses"]` in the document (**Your app → Who and trust → Businesses can use this too**), and a business can add your app to its own Taskiem chat. `["businesses"]` alone closes it to people; those who have it already keep it. Without `for` it is for people only, and your system sees nothing new.

```text
{"v":1,"kind":"command","command":"send","input":{"to":"Yaba"},"preview":false,
 "customer":{"id":"cus_4m7q2x9vbt6k3hwn8zrc","type":"business","name":"Mama Bee Foods","phone":"+2348020000000","language":"en"},
 "asked_by":{"id":"mem_6t2h9w4kqz7x3nbv8mrc","name":"Chika Obi"},
 "channel":"app","mode":"live"}
```

- **The business is the customer**, whoever of it asks: one `customer.id`, one account, one balance. `name` and `phone` are the business's: `phone` is its own WhatsApp number, and is left out when it has none, so do not count on it. Nobody's own phone or email is sent.
- **`asked_by` is for your records**: "Sent by Chika". The id is the same each time, and only yours. It is not there when nobody asked, such as a payment on its date.
- **A PIN of yours is the business's one PIN.** Only its owners, and the staff they pick for it, are asked for it.
- **Messages you start** go to everyone the owner lets use your app. A later answer goes to who asked.
- **Payments come from the business's own Taskiem wallet**, in `paid` as from anyone. Staff may need an owner to approve first, so give a business longer to pay: `"wait": "24h"`. One approved after that time is refused, and nobody is charged. There is no bank transfer number for a business.
- **Repeated payments** are agreed to by an owner. The business can change owners; the agreement goes on until it is stopped.
- **The same person** may be your customer on their own side too. That is another `customer.id`. Do not join the two.

## Messages you start

`POST https://app.taskiem.ng/v1/app/tell`, with the same key as later answers, writes to one person who added your app. It comes as your card in their Taskiem chat, and their phone says "Gorro has a message for you", never what it is about.

```json
{
  "customer": "cus_7f3k2m9q4d8s1x6w0b5n",
  "id": "repay-2027-01-08",
  "kind": "due",
  "answer": {
    "type": "card",
    "title": "₦21,000",
    "sub": "Your last loan repayment, Friday 8 January",
    "state": { "text": "Due tomorrow", "tone": "bad" },
    "buttons": [{ "label": "See my balance", "command": "balance" }]
  }
}
```

`id` is your own name for the message, one for each to a person: the same one again is shown once, so send it again when you do not know whether it arrived. `answer` is a text, a card, a list or steps, and no other type.

| `kind` | For | When it may go |
| --- | --- | --- |
| `due` | Something is owed or due soon | 8 am to 6 pm, one a day, three in seven days |
| `done`, `changed` | What they asked for has happened; something of theirs is not as it was | 7 am to 9 pm |
| `ask` | A yes or a no | 7 am to 9 pm |
| `security` | Somebody may be in their account | At any hour, three a day, beside the others |
| `offer` | Something to buy or try, only to people who turned offers on | 7 am to 9 pm, one in seven days |

One person gets at most three a day from you, `security` apart. Times are Nigerian. Answers to what they asked, later ones too, are not counted.

- `204`: shown, now or before. `404`: nobody with that id has your app now.
- `409`: they muted you, have not turned offers on, or the `id` was used for other words. Do not try again.
- `429`: not now. `Retry-After` says in how many seconds, and the words say why.
- `422`: it cannot be shown, with why.
- `503`: we have it, and could not put it in their chat yet. Send the same again after `Retry-After`.

An `ask` has `yes` and `no`, the words on its two buttons (24 letters at most), and `for`, how long it may be answered (`1h` to `144h`; 72 hours unless you say). It has no other buttons. The answer comes to your address as a request of kind `event`, with `"event": { "id": "your id", "yes": true }`. Answer it with `answer` or `sorry`, or `204`. When we do not hear from you the person is told so and can press the same again, and it comes under the same number: count it once.

## On WhatsApp and Telegram

Your app answers in Taskiem's Telegram bot, and on Taskiem's WhatsApp number once you turn that on under **Your app › Share**. You change nothing: your system gets the same requests, and Taskiem draws your answers with the buttons, lists and forms each one has. WhatsApp has rules of its own:

- **Loans and debts are left out**, because WhatsApp does not allow them: a command, a button, a line or a whole answer about one. People do those in Taskiem.
- **Whole account, card and identity numbers are not shown or asked for.** An account number shows its last four digits, and a command that asks for one opens Taskiem.
- **Answer within a few seconds.** WhatsApp closes a form that waits ten. A later answer still arrives, in the chat.
- **Short words fit best:** 20 letters on a button, 24 on a line of a list.

Your PIN is typed in a form there, locked with your key as everywhere else, and never in a message.

## A workflow that asks your system

A command may be answered by a workflow you made in Taskiem instead of by your system (`commands[].workflow`). On its way the workflow can do three things a command of yours does. Find them under **Your app** in the workflow builder.

| Step | What it does |
| --- | --- |
| **Ask your system** (`app@1/call`) | Asks your system, signed as everything else, with who is asking added by us. The next steps read what it answered |
| **Ask for their PIN** (`app@1/ask_pin`) | Asks for [their PIN with you](#your-pin) and waits up to 30 minutes. The workflow gets it locked: give it to one **Ask your system** step, which only your system can open it on |
| **Ask them to pay** (`app@1/ask_to_pay`) | Asks for [a payment](#being-paid) and waits, 30 minutes unless you say (up to 24 hours). The workflow goes on when they paid, said not now, or the time was over; your system is not told apart from it. Money that comes later than that goes back by itself. Ask for a payment last: after one, the workflow asks the person for nothing else. When the workflow stops for any reason, its payment is not to be paid any more |

A workflow asks the person one thing at a time, and never in a loop. If it has a time limit of its own, make it longer than its steps wait. These steps work only when a command of your app starts the workflow: such a workflow is not offered in your chats with customers or on WhatsApp.

An **Ask your system** step after a payment is tried again for about three hours when your system does not answer, unless you set the step's retries yourself, and also when the person removed your app meanwhile: then `customer` has your `id` for them and the account they brought, and nothing they shared before. Every try has the same request number, so know a repeat by it.

A fourth step, **Ask for one of their repeated payments** (`app@1/collect`), is for any workflow of yours, such as one that runs each night: it is [the same call](#asking-for-a-payment).

After the person said not now, or the time was over, the card says that, and not what the workflow says after.

An ask comes as `"kind": "call"`: `command` is the word the step asks with, `input` what it asked with, `first` the number of the command the person gave, and `pin` the locked PIN when the step has one (`apv` is this request's number). Answer in 8 seconds with data for the workflow, not with a card, or with `sorry`, or `204` for nothing to say:

```json
{"data": {"balance_kobo": 4500000, "account": "Everyday"}}
```

No answer, or a `5xx`, is tried again under the same number. Once the person paid in the workflow, so is a `4xx` or an answer we cannot read, for about three hours; if it still fails, your owners and Taskiem's people are told, since the money is with you. What you answer is kept with the run, as every step's output is: send only what the workflow needs.

## The document

**Your app** writes it for you; it is also what `GET` and `PUT /v1/app` hold, and one file, `app.json`, [in Git](../git.md#repository-layout).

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
               "properties": {"amount": {"type": "integer", "title": "How much", "minimum": 100, "x-form": {"unit": "naira"}}}}}
  ],
  "pin": {"why": "To take money out", "digits": 4, "forgot": {"command": "balance"},
          "key": {"kty": "EC", "crv": "P-256", "x": "9shqzhdB9F86gaVZzV8f86vkm8syNS3YLmSMFTSdq1E", "y": "kV2tSYlz1qX8Tk-my5FrmNbQpgAu16rTfrLR4xcpIGE"}},
  "accounts": true,
  "pays": true,
  "on": {"added": true, "removed": true},
  "help": {"phone": "+2348031234567", "hours": "Monday to Friday, 9 to 5"}
}
```

| Part | Rules |
| --- | --- |
| `handle` | 3 to 20 small letters and digits, starting with a letter. Look-alikes count as the same word (`g0rro` is `gorro`). It can change once a year |
| `sees` | Any of `name`, `phone`, `email`, `wallet_account` |
| `for` | Who may add it: `people`, `businesses`, or both. Left out: `people` ([businesses as customers](#businesses-as-customers)) |
| `home` | A command that answers at once and needs nothing filled in |
| `commands` | 1 to 24. `help`, `remove`, `report` and `settings` are Taskiem's in every app |
| `commands[].input` | Up to 10 fields: `string`, `number`, `integer` or `boolean`, each with a `title`; `enum`, `format`, limits, or `choices` from [your system](#choices-from-your-system). A number that is an amount of money says `"x-form": {"unit": "naira"}`: the person sees ₦ and commas as they type, and ₦5,000 where it is said back; you get the plain number, in naira. No PIN, password, code, BVN, NIN or card, and no field called `customer` |
| `commands[].answers_at_once` | It only reads. Say it only when it is true: nobody is asked first |
| `commands[].workflow` | The id of a workflow of yours that is a tool for customers, in place of your system. Take `input` and `answers_at_once` out: the workflow says them. Inside it, `trigger.customer` is who is asking, with `trigger.customer.asked_by` when it is a business |
| `pin` | Only if your system checks a PIN of its own: `why`, `digits` (4 to 8), `key` (public, never the private half), and `forgot`: one of your commands, or an `https` page |
| `accounts` | People may have an account with you already, and bring it |
| `pays` | It may ask people to [pay](#being-paid), into the business's own Taskiem wallet |
| `plans` | Up to 12 [repeated payments](#repeated-payments) people can agree to |
| `commands[].plan` | The name of one of `plans`, in place of an answer from your system |
| `help` | A phone number or an email people can reach you by |

## What is tried before it is published

Every command of your own system on your test address (one that changes something as a preview only; one by workflow is not tried here); every list of choices that depends on nothing; a request with a wrong signature, which must get `401` or `403`; the same request twice, which must get the same answer; and what someone you do not know is shown, which Taskiem's people read when your app waits for them. All are sent with `"mode": "test"`, for a customer you do not know: answer `sorry` or an empty list, not an error and never someone else's data.

What your app says (its name, its lines, its commands) is read too: some words are refused, and some wait for a person at Taskiem ([what is not allowed](../moderation.md#what-is-not-allowed)). Giving a live app another word, another web address or another key for its PIN, and closing it, ask you for a passkey or an authenticator code.
