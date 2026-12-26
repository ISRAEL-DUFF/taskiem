# Smartos: one name for everything you keep about someone

Status: **plan, settled** (4 December 2026; §15). Phase 4 (suggestions) built 6 December 2026: [As built: phase 4](#as-built-phase-4-suggestions-6-december-2026), with its [review fixes](#phase-4-review-fixes-6-december-2026). Settled with the founder: a new kind that only **refers to** other saved things (option A), and **only things of the same owner** grouped together.

Builds on: [saved objects](saved-objects.md) (the kinds, owners, names, sealing and the picker), [paying people from the chat](chat-pay-people.md) (a saved account paid, its checks), [understanding messages](understanding.md) (the chat's engine reading `@name`), [Taskiem for everyone](taskiem-for-everyone.md) (You, a person's own things).

## 1. Summary

Today a saved thing is one kind: `@adeyemi` is a bank account, or a person with a phone, or a place. To pay Adeyemi, recharge his phone and deliver to his house, the owner keeps three things under three names and has to remember which is which.

A **Smarto** (a smart saved thing) is one name for all of them. `@adeyemi` holds no details of its own: it **refers to** Adeyemi's saved account, his saved phone and his saved home. Each request takes the one part it needs:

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
| Smarto | A saved thing of kind **smart**: a name, a title, and a list of **parts** |
| Part | A saved thing a Smarto refers to (an account, a person, a place, an account with a provider, a text, a file, a made-up kind), with a short **label** |
| Label | What a part is called inside its Smarto: "GTB", "Opay", "home", "office", "MTN line". Taken from the part when grouped (the bank's short name, a place's title, the phone's network) and changed by the owner |
| Default | The part of a kind used when nothing says which: one per kind at most |
| Need | The kind of part a request needs: an account to pay, a phone to recharge, a place to deliver to |

## 3. Where we are

| Today | Where | What this needs from it |
| --- | --- | --- |
| Saved things of one kind each: bank account, person (phone, email, one address, a birthday), place, text, account with a provider, file, made-up kinds | `engine/saved/saved.go`, `kinds.go`, `custom.go` | A new kind, **smart**, that holds parts and no details |
| Names unique per owner, whatever the kind | `saved_objects_person_name`, `saved_objects_tenant_name` (migration 00491) | Unchanged: the Smarto takes the name, its parts get their own (§5) |
| `@name` read by commands and the chat's engine: a payee for a payment, a saved place for a delivery, a person for an invoice, a question about a field | `api/saved_question.go`, `api/chat_engine.go` (`chatKnown`), `api/payments_chat.go` | Each place that takes a saved thing says what kind it **needs**, and a Smarto gives its part of that kind (§6) |
| A saved thing alone ("@mum") answers with its details, masked | `api/saved_chat.go` | A Smarto answers with each part's summary |
| The Saved page and the picker, on the web and in the app | `web/src/pages/Saved*.tsx`, `mobile/lib/chat/saved*.dart` | A Smarto listed with its parts; the picker's hint names them |
| No airtime or data purchase | none | A separate piece of work (§9): the Smarto is ready for it |

## 4. The smart kind

- **Holds only parts.** A Smarto has a name, a title, an optional photo, and its parts: each a saved thing's id, a label, whether it is the default of its kind, and an order. No details, nothing sealed.
- **Same owner only.** Every part belongs to the same owner as the Smarto: Mine with Mine, a business's with the same business's. A person's own account and their business's place are never in one Smarto.
- **Not inside another.** A Smarto's parts are never Smartos.
- **One part, several Smartos.** A part may be in more than one Smarto (an office address both Ada and Bola use). It belongs to neither: removing it from one leaves it in the other and saved on its own.
- **Up to 20 parts**, at most 5 of one kind.
- **Kinds a part may be:** bank account, person, place, account with a provider, text, file, a made-up kind.

## 5. Making one

### 5.1 When a name is already taken (the usual way)

Saving a second thing under a name the owner already uses offers to group them instead of refusing:

> **@adeyemi** is already Adeyemi's account (GTB ••6789).
> Put this phone with it, under @adeyemi?
> **[Yes, group them]** **[Use another name]**

On **Yes**:

1. A Smarto `@adeyemi` is made, titled as the first thing was ("Adeyemi").
2. The first thing is renamed by its label: `@adeyemi-gtb`. The new one is saved as `@adeyemi-phone`. Each keeps its own title.
3. Both become its parts, each the default of its kind.
4. Taskiem says what happened: "@adeyemi now holds his GTB account and his phone. Each is still there on its own as @adeyemi-gtb and @adeyemi-phone."

Saving a third thing under `@adeyemi` adds it straight away (the Smarto exists), saying so: "Added his home to @adeyemi." A second thing of a kind already there (an Opay account) is added, not made the default; Taskiem says which is: "GTB stays the account used when you don't say which." The reply after grouping lists the parts and says that when there are two of a kind, Taskiem asks which.

Everything said or written with `@adeyemi` before keeps working, because `@adeyemi` now gives the account to a payment, as before.

### 5.2 In words, in the chat

- "group @mum-gtb @mum-home @mum-phone as @mum"
- "add @adeyemi-opay to @adeyemi", "remove @adeyemi-opay from @adeyemi"
- "make Opay @adeyemi's main account" (the default for its kind)
- "call @adeyemi's home house" (a label)

Each shows what will change and asks Yes, as saving does today.

### 5.2a Of one thing known (26 December 2026)

A Smarto may be made of one thing: "/smarto new tunde: 08031234567", New Smarto (§16), or `POST …/saved/group` with `new: true` and a `title`. The thing is saved under its own name (`@tunde-mtn`) and `@tunde` holds it, so the next thing said of Tunde goes in without a question. A name something already has is refused (`409`, `name_taken`).

### 5.3 On the Saved page

- **New** offers **Smarto (several things under one name)**: a name, then the owner's saved things to pick, grouped by kind.
- A saved thing's sheet has **Add to…**, listing the owner's Smartos.
- A Smarto's sheet lists its parts by kind, each with its label, **Main** on the default, and **Remove from @adeyemi**.

### 5.4 Labels

A part's label is taken when it is grouped, and the owner can change it (1 to 20 letters, digits, spaces):

- a bank account: the bank's short name ("GTB", "Opay", "Access");
- a phone (a person's phone, or an account with a provider for a phone): its network from the number's prefix ("MTN", "Airtel", "Glo", "9mobile");
- a place: its title, or "home" for the owner's default place; its area when the title is only the Smarto's own name again ("save adeyemi: 12 Allen Avenue, Ikeja": "Ikeja", `@adeyemi-ikeja`);
- a person with an email and no phone: "Email";
- anything else: its kind ("email", "file", "car").

Two parts with one label get a number ("GTB 2").

## 6. Using one

### 6.1 Each request says what it needs

Every place that takes a saved thing names the kind it needs. A Smarto gives the part of that kind (§6.2); any other saved thing is used as it is today.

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

**Saying which.** A Smarto with several parts of a kind (two accounts, two phones, two addresses) is told which by any of these, so nobody has to remember labels exactly:

| Way | Said | Rule |
| --- | --- | --- |
| A label right after the name | "@adeyemi opay", "@adeyemi office", "@adeyemi mtn" | Only right after the name, or after "'s", "his", "her", "on", "at": "send 20k to @adeyemi for opay charges" picks nothing by "opay" |
| The thing in words | "to his Opay", "on his Airtel line", "at his office" | Bank names, networks and place words matched to the parts' labels and details |
| The last digits | "@adeyemi ending 5485", "the 0803 number" | The surest for money: one part only, and shown masked anyway |
| The part's own name | "@adeyemi-opay" | Always: parts keep their names |
| The picker | `@adeyemi ›` opens its parts: GTB ••6789 (main), Opay ••5485 | The part picked shows in the message as "@adeyemi · Opay" |

**The order.** When a Smarto has parts of the kind needed, Taskiem takes:

1. **The one said**, by any way above. Two that fit as well are asked.
2. **The one the request points to.** An MTN recharge takes the part whose number's prefix is MTN's; a light bill takes the electricity account.
3. **The only one** of that kind.
4. **The main one** (the default) of that kind.
5. **Otherwise it asks**, and nothing is done until the person picks: in the app and on the web a short sheet ("Which account for Adeyemi?" GTB ••6789 · Opay ••5485); on WhatsApp, Telegram and Slack a numbered list, answered "2", "opay" or "5485". A voice note's words are read the same way ("Adeyemi Opay").

With **none** of that kind it says so and offers what can be done: "Adeyemi has no account saved. Send his account details, or pay an account number instead." For a delivery: "Adeyemi has no address saved. Where should it go?"

**The main one is never changed by itself.** When the person picks the same part that is not the main one twice for one kind of request, Taskiem offers once: "Make Opay his main account?"

A phone's network from its prefix is a guess (numbers move between networks), so an airtime purchase shows the network and the number on its confirmation, never buys on the guess alone.

**One detail from two parts.** A person part carries one phone and one address of its own; a place part is an address too. A Smarto with a person part (his address: Yaba) and a place part (Office, Ikeja) has two addresses for a delivery: both are candidates, labelled "home (from his details)" and "office", and the order above picks or asks. The same for phones (a person's phone and an account with a provider for a phone), and for a made-up kind with a bank account field, which is an account part like a saved account.

How it is said (from 24 December 2026, with no model needed):

- **The person first too**: "recharge @adeyemi N500 MTN airtime", "top up @adeyemi 1k", "send @adeyemi 500 airtime", as "recharge N500 MTN airtime to @adeyemi".
- **An invoice as people ask for it**: "send a 50k invoice to @adeyemi for cleaning services rendered", "send @adeyemi an invoice of 50k for cleaning", "create a 50k invoice for @adeyemi for cleaning", as "invoice @adeyemi 50k for cleaning". "Create" with a schedule or an event ("every month", "when an order is paid") or a workflow still builds.
- **A delivery with no supplier said**: "deliver 2 bags of rice to @adeyemi" is an order to a linked supplier whose shared prices have everything asked. One has it: that one. Several: Taskiem asks which, with what each would cost. None: it says how to name one ("deliver 2 bags of rice from @supplier to @adeyemi"). The draft names the supplier, the total and the address, and is sent only on Yes. It does not take from the business's own stock.

**What a part is called** (`Part.Called`, `engine/saved/smart.go`), in a request right after the name and in the answer to "which?": its label; its bank's or provider's own name, short or the first word ("opay" for OPay Digital Services Limited); a place's area ("oshodi"); an email's words before the @ and its domain's first ("bookings" for bookings@adelodge.example). An answer that is one part's whole name is that part ("ade 2", not "ade"). Two that fit are asked again.

- **A delivery**: "deliver 2 bags of rice to @adeyemi oshodi", "buy … from @supplier, deliver to @adeyemi's Oshodi". Words after the name that are none of his places ("tomorrow") are not guessed at.
- **An invoice** goes to an email first: with one email that is the one, with two Taskiem asks "Which email for @adeyemi?", listing them masked. "send a 50k invoice to @adeyemi bookings for …" says which.
- **The rider's phone** is the address's own, else the Smarto's. With several phones it is the main one, and the draft says so before anything is sent: "The rider calls MTN ••4567."

### 6.3 Money is never guessed

A payment to a Smarto is a payment to its account part, with every check of [paying people from the chat](chat-pay-people.md): the bank's checked name shown large, the changed-account and first-payment warnings, the PIN or passkey, the owner's OK over a limit. The card says which part was taken ("Adeyemi · GTB ••6789"), so a default the owner forgot is seen before paying. When it was not the one they meant, **Change** on the card lists the other accounts.

- **The bank's name for the account is not the Smarto's name** (`@adeyemi` holds an account the bank calls "BOLA MUSA"): nothing extra. The card shows the bank's name for the account large, as every payment does (the founder, 4 December 2026).
- **The main account removed since**: the only one left becomes main; with several, Taskiem asks. Never silent.
- **A pay list** ("pay these: @adeyemi 5k, @bola 3k"): each line takes its part on its own; a line Taskiem cannot settle is marked on the list to fix, the rest are not held.
- **The duplicate check** ("Pay again?") and the changed-account warning belong to the account part: paying by `@adeyemi` or by `@adeyemi-gtb` is the same account.
- **The person's own Smarto paid from the business**: owners only, booked as personal, as today. A Smarto never widens who may pay.

### 6.4 The Smarto alone

- "@adeyemi" alone (or **Use** on the Saved page) answers with each part's summary, masked: "Adeyemi: GTB ••6789 (main) · Opay ••5485 · MTN ••4567 · Home: 12 Allen Avenue, Ikeja".
- A question names a part's field: "what's @adeyemi's Opay number?" answers that one, masked as today; the full number only on the Saved page, after a passkey.

### 6.5 Sharing

Sharing a Smarto shares **one part**, the one named ("share @adeyemi's address"). "share @adeyemi" alone asks which, listing the parts; sharing all of them is a choice in that list, with the sensitive ones named before sending, as sharing asks today. In a customer's or a business's chat the same: sharing someone's whole bundle is rarely meant. A card shared is a copy of that part, as now.

A question with two parts that fit ("what's @adeyemi's account number?" with two accounts) answers both, masked, or the one named.

### 6.6 The chat's engine and the model

- The engine is given a Smarto as one of the owner's own names, with the kinds of its parts ("adeyemi: account, phone, place"), so "send 20k to @adeyemi" is read as a payment to a saved payee, and "deliver to adeyemi" (no `@`) as a saved place, as for any saved thing.
- The model sees the same: names and kinds, never a value. It answers with `@adeyemi`; the server takes the part (§6.2).
- A label is an everyday word often ("home", "main", "work"): it counts only where §6.2 says. A label that is also another saved thing's name (`@opay` saved on its own): the word after `@adeyemi` is read as his part, `@opay` alone is the other thing.
- `@adeyemi` among the person's own things and the business's (one smart, one not): asked which, as two of one name are today.
- A name one letter off ("@adeyem") still finds it, never sure enough to pay without the card. Without `@` ("send 20k to adeyemi") it is read as the chat's own names are.

### 6.7 Workflows

A workflow cannot ask anyone while it runs.

- **Each run uses the main part of the kind it needs at that moment** (the founder, 4 December 2026). "pay @landlord on the 1st" pays whatever is `@landlord`'s main account when the run starts: changing the main account changes where later runs pay, with no question asked. A part named in the workflow ("pay @landlord opay") is used instead, as in the chat.
- **No main one when it runs** (the main account removed, two left; none of the kind): the run stops and tells the owner, never picks one.
- **Workflows made before grouping** that read `saved.adeyemi` expecting an account read the Smarto's main account from then on. New workflows may name a part by its kind or label: `saved.adeyemi.account`, `saved.adeyemi.phone`, `saved.adeyemi.place`, `saved.adeyemi.opay`.

## 7. Changing and removing

- **A part removed or deleted** leaves the Smarto. A Smarto with no parts left is removed, and the owner is told.
- **Deleting a Smarto** never deletes its parts: they stay saved under their own names. The Smarto's name is free again.
- **Renaming a part** changes nothing in the Smarto (parts are held by id).
- **A part's details changed** (a new phone, a new account) are used at once everywhere the Smarto is. An account changed still needs the passkey and brings the red warning on the next payment, as today.
- **Moving a part to another owner** (Mine to a business) removes it from the Smarto first, saying so.
- **Ungrouping** ("ungroup @adeyemi", or **Ungroup** on its sheet) removes the Smarto; its parts stay saved. When one part is left, Taskiem offers to give it back the plain name: "Call his GTB account @adeyemi again?"
- **Importing a file** whose names are already taken never groups by itself: the import's report lists them, with **Group them?** for each name.
- **Two people grouping at once**: the database keeps one main part a kind and each part once; the second change is answered "It changed while you were on it: look again", as a stale version is today.
- **Too many**: over 5 of one kind or 20 parts, Taskiem says so and offers a second Smarto ("@adeyemi-work").

## 8. Safety and privacy

- The Smarto holds nothing sensitive; each part is sealed and masked as it is today. Revealing a part's number needs a fresh passkey, as today, from the part.
- A Smarto is seen and used by exactly who may see and use its owner's saved things (§5 of [saved objects](saved-objects.md)). Grouping never lets someone reach a part they could not reach alone (same owner only).
- Every grouping, ungrouping, label change and default change is recorded in the owner's audit, as other changes to saved things are.
- The AI is never given a part's value: only names, kinds and labels.
- Grouping never gives anyone more than they had: those who may not manage the business's saved things cannot group them, and a part's full number still needs the passkey for that part.
- Limits: a Smarto counts as one saved thing towards the owner's limit; its parts count as themselves.

## 9. Airtime and data

Recharging airtime or sending data needs a provider Taskiem buys them through (as payments need a payments provider). That is its own piece of work: a provider chosen and connected, the purchase confirmed with the PIN or passkey like a payment, and its record in the money log. The Smarto is ready for it: the request says it needs a phone, §6.2 picks the number, and the confirmation shows the network and number. Until it is built, "recharge … to @adeyemi" answers that airtime is not available yet.

## 10. Edge cases, at a glance

| Case | What happens | § |
| --- | --- | --- |
| Two accounts, nothing said | The main one, shown on the card with **Change** | 6.2, 6.3 |
| Two accounts, no main one | Asked: a sheet in the app and on the web, a numbered list elsewhere | 6.2 |
| A label word used for something else ("for opay charges") | Not a pick: labels count only right after the name or "his/'s/on/at" | 6.2 |
| A person part's address and a place part | Both addresses offered, labelled | 6.2 |
| None of the kind needed | Said, with what can be done instead | 6.2 |
| The bank's name is not the Smarto's | Nothing extra: the card shows the bank's name large, as every payment does | 6.3 |
| The main account removed | The only one left becomes main, else asked | 6.3 |
| A pay list naming Smartos | Each line on its own; an unsettled line marked, the rest go on | 6.3 |
| Paid by its part's name or the Smarto's | One account: the duplicate and changed-account checks see one | 6.3 |
| Airtime on a number whose network moved | The network said wins; the confirmation shows network and number | 6.2, 9 |
| "share @adeyemi" | Asks which part | 6.5 |
| A question two parts answer | Both, masked, or the one named | 6.5 |
| A label that is also an everyday word or another saved thing's name | Read by position, as above | 6.6 |
| `@adeyemi` in Mine and the business's | Asked which | 6.6 |
| A misspelt name | Found, never sure enough to pay without the card | 6.6 |
| A workflow and two accounts | Each run pays the main one at that moment | 6.7 |
| A workflow run with no main one of the kind | The run stops and tells the owner | 6.7 |
| A workflow made before grouping | Reads the Smarto's main account | 6.7 |
| A part removed, the last part removed, a part moved owner | Leaves; the Smarto goes with its last part; moved ones leave first | 7 |
| Ungrouping | Parts stay; the last one may take the name back | 7 |
| An import with taken names | Listed, grouped only on **Group them?** | 7 |
| Two people grouping at once | One wins; the other is told to look again | 7 |
| Over 5 of a kind or 20 parts | Said; a second Smarto offered | 7 |
| A staff member without the right to manage saved things | Cannot group the business's things | 8 |
| A delivery address outside the business's areas | Said, with the other address or pickup offered | 6.1 |

## 11. Data model, server and API

- **Kind** `smart` in `engine/saved`, among the kinds Taskiem knows: no fields, no details, no sealed values.
- **`saved_parts`** (new): `smart_id` and `part_id` (both `saved_objects`, `ON DELETE CASCADE`), `label`, `is_default`, `position`, `created_by`, `created_at`. Unique `(smart_id, part_id)`; at most one default per Smarto and kind (the part's kind, checked on write). Row-level security as `saved_objects`: through the person's own scope for Mine, tenant isolation for a business's. A check on write that both belong to the same owner and the part is not smart.
- **Archived parts** (`archived_at`) are left out wherever parts are read; a Smarto whose parts are all archived is archived with them.
- **One resolver** in the server: `savedPart(owner, name, need, words)` gives the part (or the parts to choose from, or none) by §6.2. Every place in §6.1 calls it instead of reading a saved thing by name directly.
- **Network by prefix**: a small table of Nigerian prefixes to networks (MTN, Airtel, Glo, 9mobile), in `engine/phone`.
- **Workflows**: a step's saved input names the Smarto (and a label when one is said); each run takes its main part of the kind needed (§6.7). The expression root gains `saved.<name>.<kind or label>`.
- **The main one offered**: the last parts picked by request kind, per Smarto and person, for the "Make Opay his main account?" offer (two picks).
- **API** (OpenAPI, the app's client and the SDK as always):
  - `POST /v1/saved` and `/v1/me/saved` with `kind: smart` and `parts` (ids, labels, default);
  - `GET` of a Smarto returns its parts (each part's id, name, kind, label, default, hint);
  - `PUT /v1/saved/{id}/parts` (and `/v1/me/saved/{id}/parts`) sets them;
  - saving a thing under a taken name answers `409` with `group_offer` (the thing that has the name, and the names each would take), and `POST …/group` does the grouping of §5.1 in one step;
  - `GET /v1/saved/resolve?name=&need=` answers the part §6.2 picks, or the ones to choose from.
- **Migration** `00930_saved_parts.sql`: the table, its policies, and `smart` added to the kind check.

## 12. Screens

- **The Saved page**: a Smarto is a row with its photo or initials, title, `@name`, and a hint of its parts ("GTB · MTN · Home"); the kind chips gain **Smartos**. Its sheet lists the parts by kind (labels, **Main**, **Remove from**), with **Add a part** and **Use**.
- **The picker**: a Smarto shows with its parts' hint; picked in a request that needs one kind, the chip shows the part taken ("@adeyemi · GTB").
- **In the Taskiem chat**, `/smarto`: §16.
- **Its sheet** also has **Add something new** (an account, a phone, an email or an address typed there), and **Change** on a part, which opens the part's own form.
- **The group offer** (§5.1) as a sheet on the web and in the app, and as words with Yes on WhatsApp, Telegram and Slack.
- **Which part** (§6.2): a short sheet of the parts of the kind needed, each masked, on the web and in the app; a numbered list elsewhere.
- **The payment's card** with the part taken and **Change** (§6.3).
- Web and app alike, in the app's calm look, light and dark, at 360 px.

## 13. Phases

1. **The kind and grouping.** `smart`, `saved_parts`, the resolver, the group offer when a name is taken, grouping in words, the Saved page on the web and in the app, "@adeyemi" alone.
   - Done when: saving a phone as `@adeyemi` where an account is already `@adeyemi` offers to group them; on Yes both are parts, and "@adeyemi" lists both, masked.
2. **Smartos in requests.** Pay, deliver, invoice, remind, questions, share and bills take the part they need (§6.1, §6.2), in the chat (its engine and the model), on the Pay sheet, at checkout and in forms; the card shows the part taken, with **Change**.
   - Done when: "send 20k to @adeyemi for baby snacks" opens the payment to his GTB account; "deliver 2 bags of rice to @adeyemi" fills his home; with two accounts and nothing said, the main one is used and shown, and **Change** offers the other.
3. **Airtime and data** (§9), when a provider is chosen.
4. **Suggestions.** Saved things whose titles name the same person ("Adeyemi GTB", "Adeyemi") offered for grouping; after paying a new account for someone saved, "Add this account to @adeyemi?".

## 14. Tests

- **Server:** grouping on a taken name renames and links as §5.1, and the old `@name` still pays; the same-owner rule (Mine with a business's refused, in the API and the database); no Smarto inside another; one default per kind; the resolver's order (§6.2) for each need, including two of a kind asked and none said; removing and deleting parts (§7); a Smarto's reveal goes through the part's passkey; the model's context holds names and kinds only; the audit lines; migrations down and up.
- **The chat's engine:** the chat corpus gains Smartos for each request in §6.1, with a label named, a network named, two accounts unnamed (the default, not sure enough to pay without the card), and none of the kind; and each wording case of §6.2 and §6.6: a label word used for something else, last digits, the part's own name, a label that is another saved thing's name, a misspelt name.
- **The edge cases of §10**, each as a test: the main account removed, a pay list with one unsettled line, the duplicate check across the two names, two addresses from two parts, a workflow run paying the main account of that moment and stopping when there is none, ungrouping giving the name back, an import's clashes, two people grouping at once, the limits.
- **Web end-to-end and app:** the group offer when saving; a Smarto on the Saved page and its sheet; the picker's hint; a payment's card showing the part and **Change**; axe in both themes; 360 px.

## 15. Settled (4 December 2026)

The founder answered each question:

| # | Question | Settled |
| --- | --- | --- |
| 1 | What the kind is called in the product | **Smarto**: one is "a Smarto", several "Smartos" (the Saved page's chip and its New menu). The code calls the kind `smart` |
| 2 | May one part be in several Smartos | **Yes** (§4): an office address for two people; it belongs to neither |
| 3 | Two accounts and nothing said | **The main one**, shown on the card with **Change** (§6.3) |
| 4 | Renaming on grouping (§5.1) | **The Smarto takes the name**; the parts are renamed by label (`@adeyemi-gtb`) and stay usable on their own |
| 5 | The bank's name not the Smarto's (§6.3) | **Nothing extra**: the bank's name shown large, as every payment does |
| 6 | Workflows and several parts (§6.7) | **The main one at each run**; a run with none stops and tells the owner |
| 7 | One detail from two parts (§6.2) | **Both offered**, labelled, by the usual order |
| 8 | Ungrouping (§7) | **Parts stay**; the one left is offered the plain name back |

## 16. Smarto in the chat (26 December 2026)

The founder: a Smarto should be felt as a feature, with things to do by typing "/smarto …" in the chat. Drawn, then settled ("Build it now"), with coloured tiles as an exception to the calm look.

| Typed | What happens |
| --- | --- |
| `/smarto` | All of the person's Smartos (their own, and the business's), each opened with a tap, and **New Smarto** |
| `/smarto ade` | Ade's card: the account, phone, email and address as tiles (the main one of each, with how many when there are more), **Pay**, **Airtime**, **Deliver**, **Invoice**, and **Edit** |
| `/smarto new` | New Smarto: a name, and what is known; one thing is enough (§5.2a). `/smarto new tunde: 08031234567` does it in words |
| `/smarto add ade` | Which thing to add, then its form. `/smarto add ade Opay 9128940507` does it in words |
| `/smarto edit ade` | The Smarto's sheet (§12), where **Change the name** changes its title and its @name; `/smarto rename ade to kunle` opens it too |
| `/smarto delete ade` | Asks first; on Yes the Smarto goes and what it held stays saved |

The same in plain words: "my smartos", "show my smartos", "new smarto", "smarto ade". Plain words that name no Smarto are not taken: the message is read as any other. "@ade" alone shows the card where cards are drawn. "Smart object" is a Smarto too ("add new smart object", "list out the smart objects"). The menu has a **Smarto** topic (`smarto.list`, `smarto.new`, `smarto.open`), on You too.

**Whom the words name** (reviewed 26 December 2026). A name may be several words: a new one's is all of them before a colon, a new line, or where a number, an email, an address or a bank starts ("Tunde Bello GTBank 0123456789" is @tunde-bello, never @tunde), its accents and signs left out of the @name and kept in the title ("Adébáyọ̀ Olú" is @adebayo-olu). To add, the longest name that is one of theirs, said first or after "to" ("add bola stores GTBank …", "add 0803… to Bola Stores"); only with none is a new one offered. More said than the name after `edit` or `delete` opens its sheet: nothing is removed from words half read.

**Nothing half saved.** What a Smarto refuses (a sixth of a kind) is not left saved under a name of its own.

**The cards** (`api/saved_smarto_chat.go`) are messages of kind `smarto`, their text the card's JSON. What is kept is the view and which Smarto; what it holds is filled in, masked, each time the chat is read, so an old card never shows what is no longer so, and one removed says so; while cards are on the screen, they are read again after each thing said. A saved person with a phone, an email and an address has a tile for each; an address is shown in full, as on the Saved page. A button shows only when it can be used: Pay with an account and Airtime with a phone, for whoever may pay; Deliver with an address, for whoever runs the shop; Invoice, for whoever may invoice. A button starts the sentence in the message box ("Send ₦| to @ade"), so a payment is read, shown and confirmed exactly as when it is typed; nothing is paid from the card.

**In the app** they are paper (the founder, 26 December 2026, "Keep the new smarto design as drawn"): all of them a page of an address book, one a slip, its buttons a green icon over each word ([The app's look](mobile-app-look.md), "Paper slips").

**On the chat apps** it is words: WhatsApp and Telegram answer `/smarto …` with a list or the parts, masked, and what to type next. Slack keeps `/` for its own commands, so there it is the plain words.

**As it is typed** (the Taskiem chat on the web and in the app), "/sm" offers Your Smartos, New Smarto and the Smartos by name; after `add`, `edit` or `delete`, the Smartos to do it to. A tool or a page a business called "smarto" never takes the word.

**Older apps.** An app from before this shows the card's text as it came: it must be updated.

**Code.** Web: `lib/smarto.ts`, `pages/SmartoCard.tsx`, `SmartSheet`. App: `chat/smarto_card.dart`, `chat/smarto_sheets.dart`, `kit/tiles.dart`. Migration `01850_chat_smarto.sql`.

**Tests.** `api/saved_smarto_chat_test.go` and `_internal_test.go`; `web/src/lib/smarto.test.ts`, `web/e2e/smarto-chat.spec.ts` (360 px, axe in both themes); `mobile/test/smarto_chat_test.dart` (pictures `smarto-typed`, `-list`, `-one`, `-new`, `-which`, `-account`, `-edit`).

## As built: phase 4, suggestions (6 December 2026)

Suggestions are offers, never done by themselves. Migration `01030_saved_suggestions.sql` (`saved_dismissals`, its policies as `saved_parts`').

### Which things are one person's (`engine/saved/suggest.go`)

- **Whose a thing is** is its title's leading name words, folded (`lang.Fold`: lower case, tone marks gone, "Ádéyẹmí" is "adeyemi"), up to three, before the first word that says *what* rather than *whose*: a bank's name as people write it (understanding's bank directory and the short names, "GTB", "first bank"), a network (MTN, Airtel, Glo, 9mobile), a place word (home, office, shop…), a kind's word (account, phone, line, wallet, main…), or a number. "Adeyemi GTB", "Adeyemi", "adeyemi-opay" and "Mr Adeyemi MTN line" are all *adeyemi*; "Mum home" and "Mum" are *mum*. Fillers say nothing ("my", "the", "Mr", "Alhaji", "'s"). A title that says what first ("GTB Adeyemi") is read past it; a bank's name that is an everyday word ("Unity", "Sterling") is a name at the start. A title that starts with a place word ("Office (Lekki)") names a place, not a person, and is never grouped. A title naming nobody ("Home", "GTB 2") falls back to the thing's name; else it is left out.
- **The same person** is the same words. One word ("Adeyemi") joins a longer one that starts with it ("Adeyemi Bello GTB") only when **no other** longer one does: with "Adeyemi Bello" and "Adeyemi Okafor" both saved, "Adeyemi" alone is nobody's for sure, and nothing is offered for it. "Adeyemi Bello" and "Adeyemi Okafor" are never one person (decided here: a shared first name is not enough unless the rest of the name agrees).
- **What is offered:** among one owner's things (a business's, or a person's Mine: never across), a group holding **one Smarto** offers to add the rest to it; **two Smartos**, nothing (Smartos are not merged); **none**, two or more things are offered to group under a new one. Things already in a Smarto, and kinds a Smarto does not hold by a suggestion (a made-up kind), are never offered. The limits hold: what would go over 5 of a kind or 20 parts is left out of the offer.
- **The name:** a new Smarto takes the shortest words' name (*adeyemi*), else all of them (*adeyemi-bello*), when free or one of the things' own; taken by something else, nothing is offered. Its title is the thing's that had the name, else those words as written.

### On the Saved page (web and app)

A quiet row above the list for each offer, in the server's words: "Adeyemi GTB and Adeyemi look like the same person. Group them under @adeyemi?" (two titles alike are said by @name), or "Adeyemi Opay looks like one of Adeyemi's. Add it to @adeyemi?" (several: "… look like more of Adeyemi's. Add them to @adeyemi?"), with **Group** (**Add** into a Smarto) and **Not now** (in the app a quiet note, its first sentence the title and the question under it, the answers green words: the page keeps its one filled button). Only those who may manage the business's saved things see the business's; Mine on You.

- **Group** does it as grouping on a taken name does (§5.1, settled 4): only the one that had the name is renamed, by its label (its old name passes to the Smarto); every other thing keeps its own name, so each `@name` said or written before still reaches what it did (review fix 1); labels as §5.4, two alike numbered. The Smarto counts as one saved thing (the owner's limit asked). An offer that changed since it was shown (grouped, renamed, removed) is answered 409 `changed`, "It changed while you were on it: look again."
- **Not now** remembers each pair of the offer (`saved_dismissals`, `what = 'group'`, `a < b`): the same ones are not offered again; an offer with a new thing is (decided here: the new pair is news).

### "Add this account to @adeyemi?" after paying (`api/payments_add_to.go`)

- **When:** a payment to an account typed or read (not saved; no rider, staff member or owner's own account; a transfer, not a bill; not an order, invoice or share paid from the wallet on You, nor wallet to wallet) once it is **paid** (never while sending: review fix 6), for the payer's own owner: the person's Mine on You; the business's for one who may pay and manage its saved things (`money.pay`, `saved.manage`) and who prepared it or is an owner, else nothing.
- **Matched by name:** every person word of a saved thing or Smarto is among the bank's checked name for the account ("BELLO ADEYEMI" for *adeyemi-bello*, any order); never the name it was typed or said by (the founder's word). A saved name of one word must be the bank name's first or last word and no relationship word. One Smarto that fits is taken; else the one thing that fits; two that fit as well are not guessed between (the Saved page offers to group them first). Never for an account saved already (under any name: the same number at the same bank), a Smarto with 5 accounts or 20 parts, or one the payer said No to for that account (to it, a Smarto it is in, or a part of it).
- **Shown** on the payment's card after paying (the Pay sheet's Sent, the chat's diary line, the payment's page), as a quiet row: "Add this account to @adeyemi?", "As @adeyemi-access, beside Adeyemi's other things." (into a Smarto) or "Both go under @musa: this account as @musa-access, the one saved now as @musa-9mobile." (a single thing), with **Add it** and **No**. On the Pay sheet, a beneficiary name already taken by that person no longer fails: the offer shows instead.
- **Yes** saves the account (its number from the payment, sealed again for the owner; a business's checked with its bank as any saved account) titled by the bank's name for it, and groups it exactly as `POST …/saved/group` does: a Smarto gains it labelled by its bank; a single thing and it become a Smarto under its name. All in one transaction under the owner's lock, the offer read again inside: a second answer is 409 `changed`. **No** is remembered for that thing and that account (`what = 'add_account'`: the full number sealed, with the bank's code and last four to find the rows). Nothing is shown that the payment did not show: the account is masked as on its card.
- **In the chat apps:** "Paid … Received by the bank." gains "Add this account to @adeyemi? It would be @adeyemi-access." with Yes and No (`addto:yes:<payment>`); Yes answers "Added: @adeyemi holds this account now, as @adeyemi-access.", No "All right. It won't be offered again for this account.", and a second answer "That is not offered any more." (`wa.pay.result.add_to`, `wa.pay.add_to.*`, drafts in Pidgin, Hausa, Igbo and Yoruba, not reviewed). On You, the Taskiem chat's diary line carries it.

### Routes

| Route | What |
| --- | --- |
| `GET /v1/saved/suggestions`, `/v1/me/saved/suggestions` | `{suggestions: [{key, name, title, into?, things: [{id, name, title, kind, hint}], words}]}` (the business's: `saved.manage`) |
| `POST …/saved/suggestions/group {key}` | 201 `{saved}`: the Smarto with its parts; 409 `changed` |
| `POST …/saved/suggestions/dismiss {key}` | 204, Not now |
| `GET /v1/payments/{id}/add-to-saved`, `/v1/me/payments/{id}/add-to-saved` | `{offer: {payment, into, smart, label, new_name, holder_name?, words, sub}}`, `{}` for none |
| `POST …/payments/{id}/add-to-saved {answer: yes \| no}` | yes 201 `{saved, added, check_problem?}`; no 204; 409 `changed` |

The `/v1/me/` ones are on the personal allow-list. **Audit:** each grouping's renames (`saved.changed` with `was`) and the Smarto (`saved.changed`, `from: suggestion`, the names added); a business's Not now (`saved.suggestion_dismissed`), its No (`saved.add_account_declined`) and an account added from a payment (`saved.added_from_payment`, the payment); Mine in the person's own log as before.

### Tests

`engine/saved/suggest_test.go` (whose words, the offers, a shared first name, into a Smarto, two Smartos, limits, a name taken); `api/saved_suggest_test.go`: `TestSavedSuggestions` (found and not found, Mine kept apart, Not now remembered, Group renaming by labels and the old name still paying, into a Smarto, a stale offer, the audit, a viewer refused), `TestSavedSuggestionsMineAndLimits`, `TestAddPaidAccountToSmarto` (prepared, saved already, matched by the bank's name, a payer without `saved.manage`, Yes with its label, No remembered for the account, nobody's name, the chat's Yes and a second answer), `TestAddPaidAccountOnYou`. Web: `web/src/pages/SavedSuggest.test.ts`, `web/e2e/saved-suggest.spec.ts` (the Saved page's offers for the business's and Mine, Not now kept after a reload, Group; the offer on a paid payment's page, Add it; axe in both themes at 360 px). App: `mobile/test/saved_suggest_test.dart` (the Saved page's offers, Not now and Group, Mine, none for one who may not manage them; the payment's offer with Add it; No on its line in the chat), pictures `saved-suggestions`, `pay-add-to-saved`, `pay-add-to-saved-done`, `pay-diary-add-to`.

## Phase 4 review fixes (6 December 2026)

The review of phase 4 found eight bugs and seven gaps; each is fixed here.
Migration `01040_saved_suggestions_review.sql`.

**Decided with the founder:** relationship and role words break a name
(they are about someone related, never the person); after paying, the
offer matches the bank's checked name only.

### Grouping and names (`engine/saved/suggest.go`, `api/saved_suggest.go`)

1. **Old names keep paying.** Group renames only the thing that had the
   chosen name, by its label, as §5.1 does; every other thing keeps its
   own name. `@ade-opay` grouped under `@adeyemi` still pays, in the API
   and in the chat (and so in a workflow's `saved.<name>`, which the same
   resolver reads). The Saved page's "It stays saved under its own name
   too." is now exactly true.
2. **Relationship and role words.** Family words (wife, husband, brother,
   sister, son, daughter, mum, mother, dad, father, uncle, aunty, cousin…
   and iya, baba, mama, papa, nne, nna, egbon, aburo, nwanne, inna, kawu…)
   and roles (friend, driver, landlord, landlady, tenant, tailor,
   mechanic, boss, oga, madam, nanny, cook, gateman, security, plumber,
   electrician, barber, mallam…) end a name and mark the key ("Chidi's
   wife" is *chidi ~wife*, "Tunde driver" *tunde ~driver*, "Mama Chi"
   *chi ~mama*, "Uncle Tunde" *tunde ~uncle*). A marked key is never the
   plain name's, joins nothing, and never matches a bank's name. Alone
   ("Mum", "Landlord", "Mama") the word is the key, and it never joins a
   longer one. Honorifics (Mr, Mrs, Dr, Chief, Alhaji, Alhaja, Pastor)
   stay fillers: "Alhaji Bello" is Bello. Two honorifics before a name
   ("Mr. & Mrs. Bello"), or "and" between names ("Tunde and Bisi"), are a
   couple (*~couple*), never the one person.
3. **Banks that are names.** A bank's one-word name that is also a given
   name (Taj, Kuda, Titan, Skye, Wema, Momo) at a title's start, followed
   by another name word, with nothing else in the title saying bank (bank,
   MFB, account, a number), is a name: "Taj Bello" is *taj bello*, "Kuda
   Musa" *kuda musa*, "Kuda Bank Musa" *musa*. Decided here rather than in
   understanding's directory, so the chat's bank reading is unchanged.
   "O'Brien" and "Mc…" are one word.
- **Prefix join (nit).** A key joins the only longer key it starts, longest
  first ("Adeyemi" and "Adeyemi Bello" join "Adeyemi Bello John GTB");
  with two longer ones, nothing.

### "Add this account to @adeyemi?" (`api/payments_add_to.go`)

5. **Not for You's pays or wallet to wallet:** a payment with a `you_pays`
   row (an order, invoice or share paid from the wallet; its account is a
   one-time collection account), or `route = 'wallet'`, is never offered.
6. **Only once paid.** Never while sending; the clients let an offer go
   when the payment leaves paid (fails, sent back), and Yes to a payment
   not paid is 409 `changed`.
7. **The chat's buttons** need what REST needs, and more for both: `money.pay`
   and `saved.manage`, and the presser prepared the payment or is an owner.
8. **Yes and No in one go:** the whole answer (the "saved already" check,
   the offer read again, the account saved, the grouping, the audit) is
   one transaction under `lockSavedTx`; the business's bank name check is
   done before it, outside. Two Yeses at once: one saves, the other is
   409 `changed` ("That is not offered any more." in the chat, in the five
   languages).
9. **The bank's checked name only:** typed "adeyemi", the bank's "BOLA
   MUSA": nothing. A payment with no checked name is never offered.
10. **One word, after paying:** a saved name of one word matches only the
    bank name's first or last word, and never a relationship word ("Mama"
    is not offered for "MAMA CHI KITCHEN"; "Chi" is not either). Decided:
    a single "John" saved **is** offered for "JOHN OKAFOR" (first word);
    it is only an offer, with No.
11. **Saved already** compares the number **and** the bank (codes when
    both come from the same list, else the bank's name, as understanding
    reads it): one number at another bank is another account. Accounts in
    a made-up kind's bank field are not counted: they are a detail of
    something else, not an account saved to pay by name. **No** holds the
    full number, sealed for the owner as saved accounts are (bound to the
    row; `saved_dismissals.sealed`), so it hides that account only, not
    every account at the bank with the same last four; rows from before
    (none sealed) are read as before. No said to a thing holds for a Smarto
    it is grouped into, and for its parts.
- **check_problem (nit):** Yes passes on why the account's name was not
  checked just now; the web and the app say "Name not checked yet: …" as
  the normal save does.

### Words, clients, docs

4. **Web Pay sheet:** Save as a beneficiary under a taken name opens the
   §5.1 group offer (as the app's `saveOrGroup` does); Choose another name
   says "Not saved: @chidi is taken." Never a silent no-save.
12. **REST words are English by design** (no REST answer is localised; the
    web and the app are English): the offer's `words` and `sub` stay
    English. The chat's words are in the five languages; the Yoruba drafts
    gained their context notes.
13. Tests: see below.
14. `docs/spec/personal-money.md` lists the suggestion and add-to routes on
    You.
15. OpenAPI lists 400, 404 and 409 `changed` for group and answer, and 400
    and 404 for dismiss (Not now on an offer gone is harmless: no 409).
- **Accessibility (nit):** Add it and No (web diary line and row; the app's
  note) and the app's Not now name the `@name` to screen readers.
- **Web AddToSavedRow (nit)** reads the offer again after a 409.

### Tests

`engine/saved/suggest_test.go` (relationship words, couples, banks as
names, O'Brien, prefix join, one word after paying);
`api/saved_suggest_test.go` (old names pay after Group, by REST and in the
chat); `api/payments_add_to_test.go` `TestAddPaidAccountReviewFixes` (the
typed name not matched, sending then paid then failed, wallet and
`you_pays`, two Yeses at once, the same number at another bank, No for the
full number and kept once grouped, the chat's buttons for staff without
`money.pay` and for one who did not prepare it). Web:
`SavedSuggest.test.ts`, `e2e/saved-suggest.spec.ts` (no offer while
sending, a refused answer, the name not checked),
`e2e/pay-finished.spec.ts` (a taken beneficiary name, grouped or not).
App: `test/saved_suggest_test.dart` (no offer while sending, let go once
failed, screen-reader labels, a refused answer, the name not checked).
