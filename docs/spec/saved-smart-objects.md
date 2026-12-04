# Smart saved things: one name for everything you keep about someone

Status: **plan, for the founder's review** (4 December 2026). Settled with the founder: a new kind that only **refers to** other saved things (option A), and **only things of the same owner** grouped together.

Builds on: [saved objects](saved-objects.md) (the kinds, owners, names, sealing and the picker), [paying people from the chat](chat-pay-people.md) (a saved account paid, its checks), [understanding messages](understanding.md) (the chat's engine reading `@name`), [Taskiem for everyone](taskiem-for-everyone.md) (You, a person's own things).

## 1. Summary

Today a saved thing is one kind: `@adeyemi` is a bank account, or a person with a phone, or a place. To pay Adeyemi, recharge his phone and deliver to his house, the owner keeps three things under three names and has to remember which is which.

A **smart saved thing** is one name for all of them. `@adeyemi` holds no details of its own: it **refers to** Adeyemi's saved account, his saved phone and his saved home. Each request takes the one part it needs:

| Said | The request needs | `@adeyemi` gives |
| --- | --- | --- |
| "send 20k to @adeyemi for baby snacks" | a bank account | his account (bank, number, the bank's checked name) |
| "recharge N500 MTN airtime to @adeyemi as gift" | a phone | his MTN number |
| "deliver 2 bags of rice to @adeyemi" | an address | his home |
| "invoice @adeyemi 50k for catering" | who it is to | his name, email or phone, his address |
| "what's @adeyemi's Opay number?" | one detail | that account's number, masked |
| "share @adeyemi's address with the rider" | one part to share | his home only, as a card |

Nothing is copied. Each part keeps its own checks (the bank's name for an account, the phone's format, the address reader), its own sealing and masking, its own passkey to see a full number. Changing Adeyemi's number in one place changes it everywhere `@adeyemi` is used.

## 2. Words used here

| Word | Meaning |
| --- | --- |
| Smart thing | A saved thing of kind **smart**: a name, a title, and a list of **parts** |
| Part | A saved thing a smart thing refers to (an account, a person, a place, an account with a provider, a text, a file, a made-up kind), with a short **label** |
| Label | What a part is called inside its smart thing: "GTB", "Opay", "home", "office", "MTN line". Taken from the part when grouped (the bank's short name, a place's title, the phone's network) and changed by the owner |
| Default | The part of a kind used when nothing says which: one per kind at most |
| Need | The kind of part a request needs: an account to pay, a phone to recharge, a place to deliver to |

## 3. Where we are

| Today | Where | What this needs from it |
| --- | --- | --- |
| Saved things of one kind each: bank account, person (phone, email, one address, a birthday), place, text, account with a provider, file, made-up kinds | `engine/saved/saved.go`, `kinds.go`, `custom.go` | A new kind, **smart**, that holds parts and no details |
| Names unique per owner, whatever the kind | `saved_objects_person_name`, `saved_objects_tenant_name` (migration 00491) | Unchanged: the smart thing takes the name, its parts get their own (§5) |
| `@name` read by commands and the chat's engine: a payee for a payment, a saved place for a delivery, a person for an invoice, a question about a field | `api/saved_question.go`, `api/chat_engine.go` (`chatKnown`), `api/payments_chat.go` | Each place that takes a saved thing says what kind it **needs**, and a smart thing gives its part of that kind (§6) |
| A saved thing alone ("@mum") answers with its details, masked | `api/saved_chat.go` | A smart thing answers with each part's summary |
| The Saved page and the picker, on the web and in the app | `web/src/pages/Saved*.tsx`, `mobile/lib/chat/saved*.dart` | A smart thing listed with its parts; the picker's hint names them |
| No airtime or data purchase | none | A separate piece of work (§9): the smart thing is ready for it |

## 4. The smart kind

- **Holds only parts.** A smart thing has a name, a title, an optional photo, and its parts: each a saved thing's id, a label, whether it is the default of its kind, and an order. No details, nothing sealed.
- **Same owner only.** Every part belongs to the same owner as the smart thing: Mine with Mine, a business's with the same business's. A person's own account and their business's place are never in one smart thing.
- **Not inside another.** A smart thing's parts are never smart things.
- **One part, several smart things.** A part may be in more than one smart thing (an office address both Ada and Bola use). It belongs to neither: removing it from one leaves it in the other and saved on its own.
- **Up to 20 parts**, at most 5 of one kind.
- **Kinds a part may be:** bank account, person, place, account with a provider, text, file, a made-up kind.

## 5. Making one

### 5.1 When a name is already taken (the usual way)

Saving a second thing under a name the owner already uses offers to group them instead of refusing:

> **@adeyemi** is already Adeyemi's account (GTB ••6789).
> Put this phone with it, under @adeyemi?
> **[Yes, group them]** **[Use another name]**

On **Yes**:

1. A smart thing `@adeyemi` is made, titled as the first thing was ("Adeyemi").
2. The first thing is renamed by its label: `@adeyemi-gtb`. The new one is saved as `@adeyemi-phone`. Each keeps its own title.
3. Both become its parts, each the default of its kind.
4. Taskiem says what happened: "@adeyemi now holds his GTB account and his phone. Each is still there on its own as @adeyemi-gtb and @adeyemi-phone."

Saving a third thing under `@adeyemi` adds it straight away (the smart thing exists), saying so: "Added his home to @adeyemi." A second thing of a kind already there (an Opay account) is added, not made the default; Taskiem says which is: "GTB stays the account used when you don't say which."

Everything said or written with `@adeyemi` before keeps working, because `@adeyemi` now gives the account to a payment, as before.

### 5.2 In words, in the chat

- "group @mum-gtb @mum-home @mum-phone as @mum"
- "add @adeyemi-opay to @adeyemi", "remove @adeyemi-opay from @adeyemi"
- "make Opay @adeyemi's main account" (the default for its kind)
- "call @adeyemi's home house" (a label)

Each shows what will change and asks Yes, as saving does today.

### 5.3 On the Saved page

- **New** offers **Smart (several things under one name)**: a name, then the owner's saved things to pick, grouped by kind.
- A saved thing's sheet has **Add to…**, listing the owner's smart things.
- A smart thing's sheet lists its parts by kind, each with its label, **Main** on the default, and **Remove from @adeyemi**.

### 5.4 Labels

A part's label is taken when it is grouped, and the owner can change it (1 to 20 letters, digits, spaces):

- a bank account: the bank's short name ("GTB", "Opay", "Access");
- a phone (a person's phone, or an account with a provider for a phone): its network from the number's prefix ("MTN", "Airtel", "Glo", "9mobile");
- a place: its title, or "home" for the owner's default place;
- anything else: its kind ("email", "file", "car").

Two parts with one label get a number ("GTB 2").

## 6. Using one

### 6.1 Each request says what it needs

Every place that takes a saved thing names the kind it needs. A smart thing gives the part of that kind (§6.2); any other saved thing is used as it is today.

| Request | Needs | Also takes |
| --- | --- | --- |
| Pay ("send 20k to @adeyemi") | bank account | |
| Airtime or data ("recharge N500 MTN to @adeyemi") | a phone: an account with a provider for a phone, else a person's phone | the network said |
| Deliver ("deliver to @adeyemi"; an order's address) | place | a person's address |
| Invoice ("invoice @adeyemi 50k") | person | a place for the address |
| Remind ("remind me of @adeyemi's birthday") | a date field: a person's birthday, a made-up kind's date | |
| A question ("what's @adeyemi's number?") | the field named, from any part | |
| Share ("share @adeyemi's address with Bola") | the part named | |
| Bills ("pay light bill for @home") | an account with a provider of that type | |

### 6.2 Which part

When a smart thing has parts of the kind needed, Taskiem takes, in order:

1. **The one named.** A label or a word of it after the name: "@adeyemi opay", "@adeyemi's office", "his MTN line". Two that fit as well are asked.
2. **The one the request points to.** An MTN recharge takes the part whose number's prefix is MTN's; a light bill takes the electricity account.
3. **The only one** of that kind.
4. **The default** of that kind.
5. **Otherwise it asks**, in the chat or on the sheet: "Which account for Adeyemi: GTB ••6789 or Opay ••5485?"

With **none** of that kind it says so and offers what can be done: "Adeyemi has no account saved. Send his account details, or pay an account number instead." For a delivery: "Adeyemi has no address saved. Where should it go?"

A phone's network from its prefix is a guess (numbers move between networks), so an airtime purchase shows the network and the number on its confirmation, never buys on the guess alone.

### 6.3 Money is never guessed

A payment to a smart thing is a payment to its account part, with every check of [paying people from the chat](chat-pay-people.md): the bank's checked name shown large, the changed-account and first-payment warnings, the PIN or passkey, the owner's OK over a limit. The card says which part was taken ("Adeyemi · GTB ••6789"), so a default the owner forgot is seen before paying. When it was not the one they meant, **Change** on the card lists the other accounts.

### 6.4 The smart thing alone

- "@adeyemi" alone (or **Use** on the Saved page) answers with each part's summary, masked: "Adeyemi: GTB ••6789 (main) · Opay ••5485 · MTN ••4567 · Home: 12 Allen Avenue, Ikeja".
- A question names a part's field: "what's @adeyemi's Opay number?" answers that one, masked as today; the full number only on the Saved page, after a passkey.

### 6.5 Sharing

Sharing a smart thing shares **one part**, the one named ("share @adeyemi's address"). "share @adeyemi" alone asks which, listing the parts; sharing all of them is a choice in that list, with the sensitive ones named before sending, as sharing asks today. A card shared is a copy of that part, as now.

### 6.6 The chat's engine and the model

- The engine is given a smart thing as one of the owner's own names, with the kinds of its parts ("adeyemi: account, phone, place"), so "send 20k to @adeyemi" is read as a payment to a saved payee, and "deliver to adeyemi" (no `@`) as a saved place, as for any saved thing.
- The model sees the same: names and kinds, never a value. It answers with `@adeyemi`; the server takes the part (§6.2).

## 7. Changing and removing

- **A part removed or deleted** leaves the smart thing. A smart thing with no parts left is removed, and the owner is told.
- **Deleting a smart thing** never deletes its parts: they stay saved under their own names. The smart thing's name is free again.
- **Renaming a part** changes nothing in the smart thing (parts are held by id).
- **A part's details changed** (a new phone, a new account) are used at once everywhere the smart thing is. An account changed still needs the passkey and brings the red warning on the next payment, as today.
- **Moving a part to another owner** (Mine to a business) removes it from the smart thing first, saying so.

## 8. Safety and privacy

- The smart thing holds nothing sensitive; each part is sealed and masked as it is today. Revealing a part's number needs a fresh passkey, as today, from the part.
- A smart thing is seen and used by exactly who may see and use its owner's saved things (§5 of [saved objects](saved-objects.md)). Grouping never lets someone reach a part they could not reach alone (same owner only).
- Every grouping, ungrouping, label change and default change is recorded in the owner's audit, as other changes to saved things are.
- The AI is never given a part's value: only names, kinds and labels.
- Limits: a smart thing counts as one saved thing towards the owner's limit; its parts count as themselves.

## 9. Airtime and data

Recharging airtime or sending data needs a provider Taskiem buys them through (as payments need a payments provider). That is its own piece of work: a provider chosen and connected, the purchase confirmed with the PIN or passkey like a payment, and its record in the money log. The smart thing is ready for it: the request says it needs a phone, §6.2 picks the number, and the confirmation shows the network and number. Until it is built, "recharge … to @adeyemi" answers that airtime is not available yet.

## 10. Data model, server and API

- **Kind** `smart` in `engine/saved`, among the kinds Taskiem knows: no fields, no details, no sealed values.
- **`saved_parts`** (new): `smart_id` and `part_id` (both `saved_objects`, `ON DELETE CASCADE`), `label`, `is_default`, `position`, `created_by`, `created_at`. Unique `(smart_id, part_id)`; at most one default per smart thing and kind (the part's kind, checked on write). Row-level security as `saved_objects`: through the person's own scope for Mine, tenant isolation for a business's. A check on write that both belong to the same owner and the part is not smart.
- **Archived parts** (`archived_at`) are left out wherever parts are read; a smart thing whose parts are all archived is archived with them.
- **One resolver** in the server: `savedPart(owner, name, need, words)` gives the part (or the parts to choose from, or none) by §6.2. Every place in §6.1 calls it instead of reading a saved thing by name directly.
- **Network by prefix**: a small table of Nigerian prefixes to networks (MTN, Airtel, Glo, 9mobile), in `engine/phone`.
- **API** (OpenAPI, the app's client and the SDK as always):
  - `POST /v1/saved` and `/v1/me/saved` with `kind: smart` and `parts` (ids, labels, default);
  - `GET` of a smart thing returns its parts (each part's id, name, kind, label, default, hint);
  - `PUT /v1/saved/{id}/parts` (and `/v1/me/saved/{id}/parts`) sets them;
  - saving a thing under a taken name answers `409` with `group_offer` (the thing that has the name, and the names each would take), and `POST …/group` does the grouping of §5.1 in one step;
  - `GET /v1/saved/resolve?name=&need=` answers the part §6.2 picks, or the ones to choose from.
- **Migration** `00860_saved_parts.sql`: the table, its policies, and `smart` added to the kind check.

## 11. Screens

- **The Saved page**: a smart thing is a row with its photo or initials, title, `@name`, and a hint of its parts ("GTB · MTN · Home"); the kind chips gain **Smart**. Its sheet lists the parts by kind (labels, **Main**, **Remove from**), with **Add a part** and **Use**.
- **The picker**: a smart thing shows with its parts' hint; picked in a request that needs one kind, the chip shows the part taken ("@adeyemi · GTB").
- **The group offer** (§5.1) as a sheet on the web and in the app, and as words with Yes on WhatsApp, Telegram and Slack.
- Web and app alike, in the app's calm look, light and dark, at 360 px.

## 12. Phases

1. **The kind and grouping.** `smart`, `saved_parts`, the resolver, the group offer when a name is taken, grouping in words, the Saved page on the web and in the app, "@adeyemi" alone.
   - Done when: saving a phone as `@adeyemi` where an account is already `@adeyemi` offers to group them; on Yes both are parts, and "@adeyemi" lists both, masked.
2. **Smart things in requests.** Pay, deliver, invoice, remind, questions, share and bills take the part they need (§6.1, §6.2), in the chat (its engine and the model), on the Pay sheet, at checkout and in forms; the card shows the part taken, with **Change**.
   - Done when: "send 20k to @adeyemi for baby snacks" opens the payment to his GTB account; "deliver 2 bags of rice to @adeyemi" fills his home; with two accounts and nothing said, the main one is used and shown, and **Change** offers the other.
3. **Airtime and data** (§9), when a provider is chosen.
4. **Suggestions.** Saved things whose titles name the same person ("Adeyemi GTB", "Adeyemi") offered for grouping; after paying a new account for someone saved, "Add this account to @adeyemi?".

## 13. Tests

- **Server:** grouping on a taken name renames and links as §5.1, and the old `@name` still pays; the same-owner rule (Mine with a business's refused, in the API and the database); no smart thing inside another; one default per kind; the resolver's order (§6.2) for each need, including two of a kind asked and none said; removing and deleting parts (§7); a smart thing's reveal goes through the part's passkey; the model's context holds names and kinds only; the audit lines; migrations down and up.
- **The chat's engine:** the chat corpus gains smart things for each request in §6.1, with a label named, a network named, two accounts unnamed (the default, not sure enough to pay without the card), and none of the kind.
- **Web end-to-end and app:** the group offer when saving; a smart thing on the Saved page and its sheet; the picker's hint; a payment's card showing the part and **Change**; axe in both themes; 360 px.

## 14. To settle

| # | Question | Recommended |
| --- | --- | --- |
| 1 | What the kind is called in the product | **"Smart"** on the Saved page's chips and the New menu; one is "a smart saved thing". Shorter alternatives: "Contact card", "Bundle" |
| 2 | May one part be in several smart things | **Yes** (§4): an office address for two people; it belongs to neither |
| 3 | With two accounts and nothing said, pay the default or ask | **The default**, shown on the card with **Change** (§6.3). Asking every time would make the smart thing slower than typing the account |
| 4 | Renaming on grouping (§5.1) | **Rename the parts** by label (`@adeyemi-gtb`), so `@adeyemi` is the smart thing; the parts stay usable on their own |
