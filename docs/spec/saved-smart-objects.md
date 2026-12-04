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
| Deliver ("deliver to @adeyemi"; an order's address) | place | a person's address. One outside the business's delivery areas is said, with his other address or pickup offered |
| Invoice ("invoice @adeyemi 50k") | person | a place for the address |
| Remind ("remind me of @adeyemi's birthday") | a date field: a person's birthday, a made-up kind's date | |
| A question ("what's @adeyemi's number?") | the field named, from any part | |
| Share ("share @adeyemi's address with Bola") | the part named | |
| Bills ("pay light bill for @home") | an account with a provider of that type | |

### 6.2 Which part

**Saying which.** A smart thing with several parts of a kind (two accounts, two phones, two addresses) is told which by any of these, so nobody has to remember labels exactly:

| Way | Said | Rule |
| --- | --- | --- |
| A label right after the name | "@adeyemi opay", "@adeyemi office", "@adeyemi mtn" | Only right after the name, or after "'s", "his", "her", "on", "at": "send 20k to @adeyemi for opay charges" picks nothing by "opay" |
| The thing in words | "to his Opay", "on his Airtel line", "at his office" | Bank names, networks and place words matched to the parts' labels and details |
| The last digits | "@adeyemi ending 5485", "the 0803 number" | The surest for money: one part only, and shown masked anyway |
| The part's own name | "@adeyemi-opay" | Always: parts keep their names |
| The picker | `@adeyemi ›` opens its parts: GTB ••6789 (main), Opay ••5485 | The part picked shows in the message as "@adeyemi · Opay" |

**The order.** When a smart thing has parts of the kind needed, Taskiem takes:

1. **The one said**, by any way above. Two that fit as well are asked.
2. **The one the request points to.** An MTN recharge takes the part whose number's prefix is MTN's; a light bill takes the electricity account.
3. **The only one** of that kind.
4. **The main one** (the default) of that kind.
5. **Otherwise it asks**, and nothing is done until the person picks: in the app and on the web a short sheet ("Which account for Adeyemi?" GTB ••6789 · Opay ••5485); on WhatsApp, Telegram and Slack a numbered list, answered "2", "opay" or "5485". A voice note's words are read the same way ("Adeyemi Opay").

With **none** of that kind it says so and offers what can be done: "Adeyemi has no account saved. Send his account details, or pay an account number instead." For a delivery: "Adeyemi has no address saved. Where should it go?"

**The main one is never changed by itself.** When the person picks the same part that is not the main one twice for one kind of request, Taskiem offers once: "Make Opay his main account?"

A phone's network from its prefix is a guess (numbers move between networks), so an airtime purchase shows the network and the number on its confirmation, never buys on the guess alone.

**One detail from two parts.** A person part carries one phone and one address of its own; a place part is an address too. A smart thing with a person part (his address: Yaba) and a place part (Office, Ikeja) has two addresses for a delivery: both are candidates, labelled "home (from his details)" and "office", and the order above picks or asks. The same for phones (a person's phone and an account with a provider for a phone), and for a made-up kind with a bank account field, which is an account part like a saved account.

### 6.3 Money is never guessed

A payment to a smart thing is a payment to its account part, with every check of [paying people from the chat](chat-pay-people.md): the bank's checked name shown large, the changed-account and first-payment warnings, the PIN or passkey, the owner's OK over a limit. The card says which part was taken ("Adeyemi · GTB ••6789"), so a default the owner forgot is seen before paying. When it was not the one they meant, **Change** on the card lists the other accounts.

- **The bank's name for the account is not the smart thing's name** (`@adeyemi` holds an account the bank calls "BOLA MUSA"): the card adds an amber line, "This account is in the name BOLA MUSA, not Adeyemi." A wrong account slipped into a trusted name is how this kind of fraud would work; the line makes it seen before paying. Names are compared loosely (any of the title's words in the bank's name, initials, a married name's first word), so "ADEYEMI OLUWASEUN" for "Adeyemi" brings no line.
- **The main account removed since**: the only one left becomes main; with several, Taskiem asks. Never silent.
- **A pay list** ("pay these: @adeyemi 5k, @bola 3k"): each line takes its part on its own; a line Taskiem cannot settle is marked on the list to fix, the rest are not held.
- **The duplicate check** ("Pay again?") and the changed-account warning belong to the account part: paying by `@adeyemi` or by `@adeyemi-gtb` is the same account.
- **The person's own smart thing paid from the business**: owners only, booked as personal, as today. A smart thing never widens who may pay.

### 6.4 The smart thing alone

- "@adeyemi" alone (or **Use** on the Saved page) answers with each part's summary, masked: "Adeyemi: GTB ••6789 (main) · Opay ••5485 · MTN ••4567 · Home: 12 Allen Avenue, Ikeja".
- A question names a part's field: "what's @adeyemi's Opay number?" answers that one, masked as today; the full number only on the Saved page, after a passkey.

### 6.5 Sharing

Sharing a smart thing shares **one part**, the one named ("share @adeyemi's address"). "share @adeyemi" alone asks which, listing the parts; sharing all of them is a choice in that list, with the sensitive ones named before sending, as sharing asks today. In a customer's or a business's chat the same: sharing someone's whole bundle is rarely meant. A card shared is a copy of that part, as now.

A question with two parts that fit ("what's @adeyemi's account number?" with two accounts) answers both, masked, or the one named.

### 6.6 The chat's engine and the model

- The engine is given a smart thing as one of the owner's own names, with the kinds of its parts ("adeyemi: account, phone, place"), so "send 20k to @adeyemi" is read as a payment to a saved payee, and "deliver to adeyemi" (no `@`) as a saved place, as for any saved thing.
- The model sees the same: names and kinds, never a value. It answers with `@adeyemi`; the server takes the part (§6.2).
- A label is an everyday word often ("home", "main", "work"): it counts only where §6.2 says. A label that is also another saved thing's name (`@opay` saved on its own): the word after `@adeyemi` is read as his part, `@opay` alone is the other thing.
- `@adeyemi` among the person's own things and the business's (one smart, one not): asked which, as two of one name are today.
- A name one letter off ("@adeyem") still finds it, never sure enough to pay without the card. Without `@` ("send 20k to adeyemi") it is read as the chat's own names are.

### 6.7 Workflows

A workflow cannot ask anyone while it runs.

- **A workflow fixes the part it uses when it is saved.** "pay @landlord on the 1st" with two accounts in `@landlord` asks which in the builder, and keeps that part's id. A part with only one of its kind is fixed the same way. If the fixed part is removed, or its account changes, the run stops and tells the owner; it never takes another part.
- **Workflows made before grouping** that read `saved.adeyemi` expecting an account keep the part they were made with (the account's id, kept when the name moved to the smart thing). New workflows read a part by its kind: `saved.adeyemi.account`, `saved.adeyemi.phone`, `saved.adeyemi.place`, or by label: `saved.adeyemi.opay`.

## 7. Changing and removing

- **A part removed or deleted** leaves the smart thing. A smart thing with no parts left is removed, and the owner is told.
- **Deleting a smart thing** never deletes its parts: they stay saved under their own names. The smart thing's name is free again.
- **Renaming a part** changes nothing in the smart thing (parts are held by id).
- **A part's details changed** (a new phone, a new account) are used at once everywhere the smart thing is. An account changed still needs the passkey and brings the red warning on the next payment, as today.
- **Moving a part to another owner** (Mine to a business) removes it from the smart thing first, saying so.
- **Ungrouping** ("ungroup @adeyemi", or **Ungroup** on its sheet) removes the smart thing; its parts stay saved. When one part is left, Taskiem offers to give it back the plain name: "Call his GTB account @adeyemi again?"
- **Importing a file** whose names are already taken never groups by itself: the import's report lists them, with **Group them?** for each name.
- **Two people grouping at once**: the database keeps one main part a kind and each part once; the second change is answered "It changed while you were on it: look again", as a stale version is today.
- **Too many**: over 5 of one kind or 20 parts, Taskiem says so and offers a second smart thing ("@adeyemi-work").

## 8. Safety and privacy

- The smart thing holds nothing sensitive; each part is sealed and masked as it is today. Revealing a part's number needs a fresh passkey, as today, from the part.
- A smart thing is seen and used by exactly who may see and use its owner's saved things (§5 of [saved objects](saved-objects.md)). Grouping never lets someone reach a part they could not reach alone (same owner only).
- Every grouping, ungrouping, label change and default change is recorded in the owner's audit, as other changes to saved things are.
- The AI is never given a part's value: only names, kinds and labels.
- Grouping never gives anyone more than they had: those who may not manage the business's saved things cannot group them, and a part's full number still needs the passkey for that part.
- Limits: a smart thing counts as one saved thing towards the owner's limit; its parts count as themselves.

## 9. Airtime and data

Recharging airtime or sending data needs a provider Taskiem buys them through (as payments need a payments provider). That is its own piece of work: a provider chosen and connected, the purchase confirmed with the PIN or passkey like a payment, and its record in the money log. The smart thing is ready for it: the request says it needs a phone, §6.2 picks the number, and the confirmation shows the network and number. Until it is built, "recharge … to @adeyemi" answers that airtime is not available yet.

## 10. Edge cases, at a glance

| Case | What happens | § |
| --- | --- | --- |
| Two accounts, nothing said | The main one, shown on the card with **Change** | 6.2, 6.3 |
| Two accounts, no main one | Asked: a sheet in the app and on the web, a numbered list elsewhere | 6.2 |
| A label word used for something else ("for opay charges") | Not a pick: labels count only right after the name or "his/'s/on/at" | 6.2 |
| A person part's address and a place part | Both addresses offered, labelled | 6.2 |
| None of the kind needed | Said, with what can be done instead | 6.2 |
| The bank's name is not the smart thing's | An amber line on the payment's card | 6.3 |
| The main account removed | The only one left becomes main, else asked | 6.3 |
| A pay list naming smart things | Each line on its own; an unsettled line marked, the rest go on | 6.3 |
| Paid by its part's name or the smart thing's | One account: the duplicate and changed-account checks see one | 6.3 |
| Airtime on a number whose network moved | The network said wins; the confirmation shows network and number | 6.2, 9 |
| "share @adeyemi" | Asks which part | 6.5 |
| A question two parts answer | Both, masked, or the one named | 6.5 |
| A label that is also an everyday word or another saved thing's name | Read by position, as above | 6.6 |
| `@adeyemi` in Mine and the business's | Asked which | 6.6 |
| A misspelt name | Found, never sure enough to pay without the card | 6.6 |
| A workflow and two accounts | Fixed when saved; a removed or changed part stops the run | 6.7 |
| A workflow made before grouping | Keeps its part | 6.7 |
| A part removed, the last part removed, a part moved owner | Leaves; the smart thing goes with its last part; moved ones leave first | 7 |
| Ungrouping | Parts stay; the last one may take the name back | 7 |
| An import with taken names | Listed, grouped only on **Group them?** | 7 |
| Two people grouping at once | One wins; the other is told to look again | 7 |
| Over 5 of a kind or 20 parts | Said; a second smart thing offered | 7 |
| A staff member without the right to manage saved things | Cannot group the business's things | 8 |
| A delivery address outside the business's areas | Said, with the other address or pickup offered | 6.1 |

## 11. Data model, server and API

- **Kind** `smart` in `engine/saved`, among the kinds Taskiem knows: no fields, no details, no sealed values.
- **`saved_parts`** (new): `smart_id` and `part_id` (both `saved_objects`, `ON DELETE CASCADE`), `label`, `is_default`, `position`, `created_by`, `created_at`. Unique `(smart_id, part_id)`; at most one default per smart thing and kind (the part's kind, checked on write). Row-level security as `saved_objects`: through the person's own scope for Mine, tenant isolation for a business's. A check on write that both belong to the same owner and the part is not smart.
- **Archived parts** (`archived_at`) are left out wherever parts are read; a smart thing whose parts are all archived is archived with them.
- **One resolver** in the server: `savedPart(owner, name, need, words)` gives the part (or the parts to choose from, or none) by §6.2. Every place in §6.1 calls it instead of reading a saved thing by name directly.
- **Network by prefix**: a small table of Nigerian prefixes to networks (MTN, Airtel, Glo, 9mobile), in `engine/phone`.
- **Names compared** for the amber line (§6.3): the smart thing's title against the account's checked name, in `engine/saved`, loosely (words, initials).
- **Workflows**: a step's saved input keeps the part's id it was saved with (§6.7); the expression root gains `saved.<name>.<kind or label>`.
- **The main one offered**: the last parts picked by request kind, per smart thing and person, for the "Make Opay his main account?" offer (two picks).
- **API** (OpenAPI, the app's client and the SDK as always):
  - `POST /v1/saved` and `/v1/me/saved` with `kind: smart` and `parts` (ids, labels, default);
  - `GET` of a smart thing returns its parts (each part's id, name, kind, label, default, hint);
  - `PUT /v1/saved/{id}/parts` (and `/v1/me/saved/{id}/parts`) sets them;
  - saving a thing under a taken name answers `409` with `group_offer` (the thing that has the name, and the names each would take), and `POST …/group` does the grouping of §5.1 in one step;
  - `GET /v1/saved/resolve?name=&need=` answers the part §6.2 picks, or the ones to choose from.
- **Migration** `00860_saved_parts.sql`: the table, its policies, and `smart` added to the kind check.

## 12. Screens

- **The Saved page**: a smart thing is a row with its photo or initials, title, `@name`, and a hint of its parts ("GTB · MTN · Home"); the kind chips gain **Smart**. Its sheet lists the parts by kind (labels, **Main**, **Remove from**), with **Add a part** and **Use**.
- **The picker**: a smart thing shows with its parts' hint; picked in a request that needs one kind, the chip shows the part taken ("@adeyemi · GTB").
- **The group offer** (§5.1) as a sheet on the web and in the app, and as words with Yes on WhatsApp, Telegram and Slack.
- **Which part** (§6.2): a short sheet of the parts of the kind needed, each masked, on the web and in the app; a numbered list elsewhere.
- **The payment's card** with the part taken, **Change**, and the amber line when the names differ (§6.3).
- Web and app alike, in the app's calm look, light and dark, at 360 px.

## 13. Phases

1. **The kind and grouping.** `smart`, `saved_parts`, the resolver, the group offer when a name is taken, grouping in words, the Saved page on the web and in the app, "@adeyemi" alone.
   - Done when: saving a phone as `@adeyemi` where an account is already `@adeyemi` offers to group them; on Yes both are parts, and "@adeyemi" lists both, masked.
2. **Smart things in requests.** Pay, deliver, invoice, remind, questions, share and bills take the part they need (§6.1, §6.2), in the chat (its engine and the model), on the Pay sheet, at checkout and in forms; the card shows the part taken, with **Change**.
   - Done when: "send 20k to @adeyemi for baby snacks" opens the payment to his GTB account; "deliver 2 bags of rice to @adeyemi" fills his home; with two accounts and nothing said, the main one is used and shown, and **Change** offers the other.
3. **Airtime and data** (§9), when a provider is chosen.
4. **Suggestions.** Saved things whose titles name the same person ("Adeyemi GTB", "Adeyemi") offered for grouping; after paying a new account for someone saved, "Add this account to @adeyemi?".

## 14. Tests

- **Server:** grouping on a taken name renames and links as §5.1, and the old `@name` still pays; the same-owner rule (Mine with a business's refused, in the API and the database); no smart thing inside another; one default per kind; the resolver's order (§6.2) for each need, including two of a kind asked and none said; removing and deleting parts (§7); a smart thing's reveal goes through the part's passkey; the model's context holds names and kinds only; the audit lines; migrations down and up.
- **The chat's engine:** the chat corpus gains smart things for each request in §6.1, with a label named, a network named, two accounts unnamed (the default, not sure enough to pay without the card), and none of the kind; and each wording case of §6.2 and §6.6: a label word used for something else, last digits, the part's own name, a label that is another saved thing's name, a misspelt name.
- **The edge cases of §10**, each as a test: the amber line (and none for a name that fits loosely), the main account removed, a pay list with one unsettled line, the duplicate check across the two names, two addresses from two parts, a workflow's fixed part removed, ungrouping giving the name back, an import's clashes, two people grouping at once, the limits.
- **Web end-to-end and app:** the group offer when saving; a smart thing on the Saved page and its sheet; the picker's hint; a payment's card showing the part and **Change**; axe in both themes; 360 px.

## 15. To settle

| # | Question | Recommended |
| --- | --- | --- |
| 1 | What the kind is called in the product | **"Smart"** on the Saved page's chips and the New menu; one is "a smart saved thing". Shorter alternatives: "Contact card", "Bundle" |
| 2 | May one part be in several smart things | **Yes** (§4): an office address for two people; it belongs to neither |
| 3 | With two accounts and nothing said, pay the default or ask | **The default**, shown on the card with **Change** (§6.3). Asking every time would make the smart thing slower than typing the account |
| 4 | Renaming on grouping (§5.1) | **Rename the parts** by label (`@adeyemi-gtb`), so `@adeyemi` is the smart thing; the parts stay usable on their own |
| 5 | The bank's name not the smart thing's (§6.3) | **An amber line** on the payment's card, names compared loosely |
| 6 | Workflows and several parts (§6.7) | **Fixed when the workflow is saved**; a removed or changed part stops the run, never another taken |
| 7 | One detail from two parts (§6.2) | **Both offered**, labelled, by the usual order |
| 8 | Ungrouping (§7) | **Parts stay**; the one left is offered the plain name back |
