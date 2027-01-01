# Operator console

The operator console is where Taskiem's own operators review connector submissions, verify and suspend publishers, run the status page, and look at tenants' plans and limits, in the browser at `/ops`. It is for the people who run a Taskiem installation (Taskiem's staff on the cloud, your platform team on a self-hosted install), not for organisations using Taskiem: they sign in at `/login` and never see it.

Operators are their own identity, separate from every organisation's members. An operator account is not a role in a tenant, an operator's session is never accepted by the tenant API, and a tenant's session, API key or passkey never opens the console. Design: [decision 0027](decisions/0027-operator-console.md); threats: boundary B19 in the [threat model](security/threat-model.md).

The CLI keeps working for everything the console does (`taskiem catalogue`, `taskiem status`, `taskiem tenants`, `taskiem billing`, `taskiem pools`), and for what it does not.

## Accounts

The first Owner is made from the CLI, by someone with database access. After that Owners invite people from the console, two of them agreeing ([Staff](#staff)), or use the CLI. There is no sign-up.

```sh
taskiem operators add ada@taskiem.example --name "Ada Obi"    # the first is an Owner; prints a one-time enrolment link
taskiem operators add bola@taskiem.example --role support      # anyone after needs a role, or several: support,finance
taskiem operators role bola@taskiem.example finance            # replace what they may do, from their next click
taskiem operators                                              # list: roles, status, passkeys, SSO, last sign-in
taskiem operators enrol ada@taskiem.example                    # a new link: another passkey, or after a reset
taskiem operators reset ada@taskiem.example                    # lost device: remove passkeys, end sessions
taskiem operators disable ada@taskiem.example                  # leaver: sessions and unused links end at once
```

The enrolment link (`https://<public URL>/ops/enrol#<token>`) works once and lasts 24 hours (`--ttl`, at most 7 days). The token is in the URL fragment, which browsers never send to a server or in a `Referer`; the page removes it from the address bar. Give the link to the operator over a channel you trust: whoever opens it first enrols a passkey on the account. Opening it creates a passkey (fingerprint, face or PIN; user verification is required) and signs the operator in. `add` on the email of someone turned off brings them back with nothing that signed them in before: they make a new passkey.

To review catalogue submissions someone must also be on the reviewer list, which an Owner keeps in the console: **Connector reviewers**, with a reason and a passkey.

## Roles

Each person has one or more roles and may do what any of them allows ([decision 0078](decisions/0078-staff-roles-and-two-people.md)). The server checks on every request, with the roles as they are at that moment, and a page or action nobody has given to a role is Owners' only. What was refused is in the platform audit chain as `ops.refused`.

| | Owner | Support | Finance | Moderator | Engineer | Content | Read-only |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [Home](#home): totals, and what waits for you | Yes | Yes | Yes | Yes | Yes | Yes | Yes |
| Find and view a business | Yes | Yes | Yes | Yes | Yes | — | — |
| [Find a person](#find-a-person) and open their account | Yes | Yes | Yes | Yes | — | — | — |
| [Data requests](#data-requests): the log, writing to an account's owner, a number that is still theirs | Yes | Yes | — | — | — | — | — |
| Delete an account for its person | Ask, and approve | Ask, and approve | — | — | — | — | — |
| [Support cases](#support-cases), and staff's notes about a business or a person | Yes | Yes | Yes | View | View | — | — |
| [Orders, and refunds owed](#find-an-order): look | Yes | Yes | Yes | Yes | Yes | — | — |
| [Automation of a business](#automation-of-a-business), and a run by its id: look | Yes | Yes | Yes | Yes | Yes | — | — |
| [Messages, addresses and forms](#messages-and-addresses): look | Yes | Yes | Yes | Yes | Yes | — | — |
| [A school](#a-school)'s set-up and payments: look | Yes | Yes | Yes | Yes | Yes | — | — |
| [Sign-ups](#sign-ups): how many, and why one failed | Yes | Yes | Yes | Yes | — | — | — |
| Send a message again, turn a domain on, release an address, lift a form's guard | Yes | Yes | — | — | Yes | — | — |
| Help someone sign in: unlock codes, email a link, test notifications | Yes | Yes | — | — | — | — | — |
| [Lock an account](#lock-an-account), ask to unlock it, remove a payment PIN | Yes | Yes | — | Yes | — | — | — |
| Ask to [recover an account](#recover-an-account), to release a number or to disconnect a lost chat app | Yes | Yes | — | — | — | — | — |
| Ask to [replace a lost owner](#replace-a-lost-owner) of a business | Yes | Yes | — | — | — | — | — |
| Agree to unlock or recover an account, replace a lost owner, release a number or disconnect a chat app | Yes | — | — | — | — | — | — |
| Remind a business of refunds it owes, an approval or a connection | Yes | Yes | — | — | Yes | — | — |
| [Who pays Taskiem](#who-pays), and [its invoices](#invoices): look, email one again | Yes | Yes | Yes | — | — | — | — |
| Cancel one of Taskiem's invoices, say who they are from, give [credit](#credit-notes) | Yes | — | Yes | — | — | — | — |
| See a [month with its VAT](#month-end), take it for the accountant, close it | Yes | — | Yes | — | — | — | — |
| See the [emails about plans](#reminders), remind a business | Yes | Yes | Yes | — | — | — | — |
| [Payments to Taskiem](#payments-to-taskiem): look, ask to send one back | Yes | Yes | Yes | — | — | — | — |
| Agree to send one back, count one of too much as paid | Yes | — | Yes | — | — | — | — |
| [Look inside a business](#look-inside), when its owner says yes | Yes | Yes | — | — | Yes | — | — |
| Extend a trial | Yes | Yes | Yes | — | — | — | — |
| Give a plan free, or change a plan | Yes | — | Yes | — | — | — | — |
| Raise a limit until a date | Yes | A little; ask for more | — | — | A little; ask for more, and approve | — | — |
| Suspend or resume a business | Yes | Ask | Ask | Yes | — | — | — |
| [Close a business](#close-a-business), or open it again | Yes | Ask | Ask | — | — | — | — |
| Storefront reviews, [business apps](decisions/0101-business-apps.md), reports, forms, badges, people's safety, field agents | Yes | — | — | Yes | — | — | — |
| [Stop unwanted contact](#stop-unwanted-contact), [block sign-ups](#block-sign-ups), [undo an agent's check](#undo-an-agents-check) | Yes | — | — | Yes | — | — | — |
| How a business's chats and links go, in counts | Yes | Yes | Yes | Yes | Yes | — | — |
| Turn off a [leaked API key](#a-leaked-api-key) | Yes | — | — | — | Yes | — | — |
| Lawful requests | Yes | — | — | — | — | — | — |
| Connector publishers | Yes | — | — | Yes | — | — | — |
| Status page | Yes | View | View | View | Yes | — | — |
| Voice figures | Yes | View | View | View | View | — | — |
| [Money alarms](#money-alarms), the [records check](#records-check), and settling a stuck payment (two people) | Yes | — | Yes | — | — | — | — |
| [Background jobs](#background-jobs), queues and backups; why one failed, and marking one as switched off | Yes | View | View | View | Yes | — | — |
| [Emergency switches](#emergency-switches): new accounts, publishing, AI off at once; a connected service off, and anything back on (two people) | Yes | View | View | View | Yes | — | — |
| [AI and message cost](#costs): look; say what each costs | Yes | — | Yes | — | View | — | — |
| [Wallets](#wallets): whether money is being recorded | Yes | Yes | Yes | Yes | Yes | — | — |
| A business's wallet: look, ask for its account number again, read missed payments back | Yes | Yes | Yes | — | — | — | — |
| [Airtime and bills](#airtime-and-bills), [rider pay](#rider-pay): look, ask iswallet again, send a token again, remind | Yes | Yes | Yes | — | — | — | — |
| How a person's own wallet is, on their account | Yes | — | Yes | — | — | — | — |
| [Stop payments out](#payouts-on-hold), and turn them back on (two people) | Yes | — | Yes | — | — | — | — |
| Featured in Explore | Yes | — | — | — | — | Yes | — |
| [Growth](#growth): how many trials pay, which parts are used, how many businesses go quiet | Yes | Yes | — | — | — | Yes | — |
| [Announcements](#announcements): write one, agree to another's, take one down | Yes | — | — | — | — | Yes | — |
| [Translations](#translations): download a sheet, load it, take it back | Yes | — | — | — | — | Yes | — |
| [Public holidays](#public-holidays): add a day, take one off | Yes | — | Yes | — | — | — | — |
| [Payouts and terminals](#payouts-and-terminals) that cannot be read | Yes | — | Yes | — | — | — | — |
| [App versions](#app-versions): how many phones use each; lower the lowest one served, or raise it (two people) | Yes | — | — | — | Yes | — | — |
| [Ready workflows](#ready-workflows): how much each is used, take one down | Yes | — | — | — | Yes | Yes | — |
| [Partners](#partners) and their apps: look, switch off; make one or change its limits, and switch back on (two people) | Yes | — | — | — | — | — | — |
| [Moderation figures](#moderation-figures): how much comes, and how fast it is decided | Yes | — | — | — | — | — | — |
| [Waiting list and messages](#waiting-list-and-messages) from the website: read, mark as followed up | Yes | — | — | — | — | Yes | — |
| [Terms and privacy](#terms-and-privacy): publish, take back before the day | Yes | — | — | — | — | — | — |
| Staff and roles | Yes | — | — | — | — | — | — |
| [Platform audit](#the-record) | Yes | — | Money changes | — | — | — | — |

The connector review queue is for Owners, Moderators and anyone on the reviewer list, and only someone on that list can decide. Read-only has Home and nothing else. In code: [`engine/ops/roles.go`](../engine/ops/roles.go) says which roles have each permission, and [`api/ops_roles.go`](../api/ops_roles.go) which permission each route needs.

Everyone who had an account before roles is an Owner. Give each the role they need from [Staff](#staff). One Owner can run everything ([one Owner](#one-owner)); with two, what is hard to undo takes both.

## Two people

Some changes take two people: one asks, another approves, each with their passkey. **Requests** lists what waits for you, what you asked for, and what was decided.

- **Nobody approves their own request**, whatever their role. The person who asked can take it back.
- The approver reads who asked, for what and why. Approving does it at once, in the same transaction: if it can no longer be done, it says so and nothing changes. Refusing needs a reason.
- A request **lapses after 7 days**, and ends when the person who asked is turned off. It cannot be approved once they may not ask for it any more. The same thing waits only once. Suspending, resuming or closing a business ends what waits about it.
- **New staff approve nothing in their first 24 hours**, nor for 24 hours after they are given a role they did not have. They may refuse.
- It is refused at once when nobody else could approve it, unless who asks is the only Owner ([one Owner](#one-owner)).
- Everyone who may decide is told by email that a request waits, with who asked and what kind; whom it is about is in the console only. The person who asked is told what was decided.
- Both steps are in the platform audit chain (`ops.request.ask`, `ops.request.approved`, `ops.request.refused`, `ops.request.withdrawn`), and the business's own log says who asked for what was done to it.

| Request | Who asks | Who approves |
| --- | --- | --- |
| Suspend or resume a business | Support, Finance | Moderator, Owner (who can also do it themselves) |
| Raise a limit a lot ([limits](#plans-trials-and-limits)) | Support, Engineer, Owner | Another Engineer or Owner |
| Raise the [lowest app version](#app-versions) | Engineer, Owner | Another Engineer, or an Owner |
| Make a business a [partner](#partners), change its limits, or switch it back on; switch its app back on | Owner | Another Owner |
| [Close a person's account](#review-queues) for what they did to others | Moderator, Owner | Another Moderator, or an Owner |
| Delete an account for its person ([data requests](#data-requests)) | Support, Owner | Another in Support, or an Owner |
| Unlock an account ([locks](#lock-an-account)) | Support, Moderator, Owner | An Owner |
| [Recover an account](#recover-an-account), release a phone number, disconnect a chat app | Support, Owner | An Owner |
| [Replace a lost owner](#replace-a-lost-owner) of a business | Support, Owner | An Owner |
| [Close a business](#close-a-business), or open it again | Support, Finance, Owner | An Owner |
| Settle a stuck payment ([money alarms](#money-alarms)) | Finance, Owner | Another in Finance, or an Owner |
| Send back [money nobody owns](#money-to-send-back), or say how it ended | Finance, Owner | Another in Finance, or an Owner |
| Send a business [its payment](#payments-to-taskiem) back | Support, Finance, Owner | Another in Finance, or an Owner |
| Send back some of a paid invoice, with a [credit note](#credit-notes) | Support, Finance, Owner | Another in Finance, or an Owner |
| Turn [payments out](#payouts-on-hold) back on | Finance, Owner | Another in Finance, or an Owner |
| Switch a [connected service](#emergency-switches) off for everyone, or anything back on | Engineer, Owner | Another Engineer, or an Owner |
| Tell everyone something in the app ([announcements](#announcements)) | Content, Owner | Another in Content, or an Owner |
| Publish the terms or the privacy notice ([terms and privacy](#terms-and-privacy)); cannot be undone | Owner | Another Owner |
| Invite someone, or change someone's roles ([Staff](#staff)) | Owner | Another Owner, not the person it is about; nobody, with [one Owner](#one-owner) |

Each kind is an entry in [`api/ops_requests.go`](../api/ops_requests.go). Lawful requests keep [their own flow](moderation.md).

## One Owner

While there is one Owner, nobody could approve what they ask for, so they do it alone, with their passkey and a reason ([decision 0082](decisions/0082-one-owner-acts-alone.md)):

- **What can be undone happens at once**: inviting someone, changing roles, raising a limit a lot.
- **What cannot be undone waits 24 hours** (deleting an account, settling a stuck payment, sending money or a paid invoice back, publishing the terms), then goes through by itself. The Owner takes it back in **Requests** until then, and anyone whose role approves it can do so sooner, or refuse it. A lawful request they recorded is approved the same way, unless they refuse it; nothing is handed over until they export it.
- **They are emailed each time**, straight away: that it was done, or when it goes through. If someone else is using their passkey, this is how they find out.
- If it cannot be done when its time comes, **Requests** says why, they are emailed once, and Taskiem tries again every ten minutes until the request lapses.

It takes two again as soon as a second Owner has signed in and is past their first 24 hours; a request still waiting then needs that Owner. Turning the other Owner off, or resetting their passkey, does not leave one alone: that takes 24 hours too, and the one turned off is emailed. A new Owner cannot turn another off in their first 24 hours. The database holds these rules, not only the console.

In the record, what one did alone has `"alone": true`.

## Staff

**Staff** lists everyone with an account, for Owners.

- **Invite someone**: their name, work email, roles and why. Once another Owner approves (at once, with [one Owner](#one-owner)), they are emailed a link to make their passkey, which works once, for 24 hours. The link is never shown to either Owner: with it one of them could be both people. If the email did not arrive, one Owner sends a new one, saying why, for as long as the person has no passkey. When it cannot be emailed, an Owner who is [the only one](#one-owner) is shown the link, to hand over themselves.
- **Change roles**: another Owner approves (at once, with [one Owner](#one-owner)), and it holds from the person's next click. Nobody asks for, approves or refuses a change to their own. If their roles changed since it was asked, it is not done.
- **Turn off**: one Owner, with a reason, at once. What they had open ends with their next click, their unused links stop working, and requests they made, or that are about them, end. The other Owners are told by email, and so is the person when they were an Owner. Nobody turns themselves off, so an Owner is always left.
- **Someone who comes back** is invited again with the same email. Nothing that signed them in before works.

- **Replace a lost passkey**: one Owner, with a reason, at once, after speaking to the person to be sure it is them. Every passkey they have stops, they are signed out everywhere, an Owner's recovery codes end, and they get a link to make a new one. The other Owners are told by email. A new Owner cannot do it to another Owner in their first 24 hours.

With two Owners, taking the role from one of them is done from the CLI too (`operators role`): nobody else could approve it.

## Your account

Everyone opens it from their name, under the menu ([decision 0083](decisions/0083-staff-keep-their-own-ways-in.md)). Each change asks for the passkey, is in the platform audit, and is emailed to the person, in case it was not them.

- **Passkeys**: add one on another phone, computer or security key, up to ten, or remove one, never the last.
- **Recovery codes**, for Owners: ten, shown once and kept hashed. Each works once, at `/ops/recover` with the Owner's email, to make a new passkey within 30 minutes; the person and the other Owners are told. New codes end the ones before, and all end when they stop being an Owner or their passkey is replaced. Anyone who is not an Owner asks one instead.
- **Sign out everywhere else**, which also ends any link to a new passkey not used yet.

**Home** tells an Owner with one passkey and no codes: if they are the only one, nobody else could let them back in. With neither, the way back is the server (`taskiem operators reset`, then `enrol`).

**The console locks after 30 minutes without use.** The server refuses everything from that session until its person proves their passkey, or signs out. The page hides what it showed and keeps what was being written, so work goes on where it stopped. Reading or typing counts as use, in any tab. The session's length does not change: four hours after signing in it ends. Someone with no passkey (single sign-on only) signs in again.

## The record

**Platform audit** is everything staff did or looked at, newest first, in the platform's hash chain. Search it by:

- **who did it**: any part of their email (`cli:` for the command line);
- **what was done**: a kind, such as businesses suspended, lawful requests or what was refused;
- **which business or staff member**: a business's name or id, or a staff member's whole email. A name that fits more than 20 businesses has to be written out further. A business's own page links to its entries.

The search is in the page's address, and each search is itself recorded. Finance finds money changes only, whatever they search for (`MoneyActions` in `engine/ops/roles.go`: payments, wallets, payments out, purchases, plans, prices, and Taskiem's invoices, credit and refunds), and cannot check or download the chain.

## Signing in

| Way | How |
| --- | --- |
| Passkey | **Sign in with your passkey** at `/ops/login`. The passkey must be one enrolled as an operator: a passkey the same person uses as a member of an organisation does not sign them in here, and an operator's passkey does not sign in to an organisation. |
| Single sign-on | Optional: OpenID Connect from one issuer you configure (`TASKIEM_OPS_OIDC_*`). Only an existing, active operator signs in, by the verified email address; there are no accounts made by sign-in. The first sign-in pins the issuer's subject to the account, and a different subject with the same email is refused. SSO signs in only: writes still need the operator's passkey. |

A session lasts four hours (`TASKIEM_OPS_SESSION_TTL`, 5 minutes to 8 hours) and is not extended by use, and [locks after 30 minutes without any](#your-account). It is an `HttpOnly`, `SameSite=Strict` cookie (`taskiem_ops_session`, `Secure` in production) sent only to `/v1/ops`, so the browser never sends it to the tenant API. Requests other than `GET` need the `X-Taskiem-Request` header, as in the tenant console. Signing out ends the session in the database.

## Every write asks for the passkey again

Each change asks the browser for the operator's passkey, for that change only: the challenge names the operation and its target, and an assertion made for one is refused for any other (as tenants' step-up, [decision 0026](decisions/0026-bound-step-up-and-cookie-sessions.md)).

| Operation | Target |
| --- | --- |
| `ops.catalogue.review` | `<submission id>/approve` or `/reject` |
| `ops.catalogue.revoke` | `<connector>@<version>` |
| `ops.publisher.verify`, `ops.publisher.suspend`, `ops.publisher.reinstate` | the publisher's slug |
| `ops.status.open` | `incident` or `maintenance` |
| `ops.status.update` | `<incident id>/<new status>` |
| `ops.storefront.review` | `<review id>/approve` or `/reject` |
| `ops.review.take`, `ops.review.leave`, `ops.review.note` | `<queue>/<item id>`: `storefront`, `page`, `person`, `customer`, `held` or `appeal` |
| `ops.review.note_remove` | the note's id |
| `ops.photo.reject`, `ops.photo.restore` | the photo's id |
| `ops.photo.seen` | the photos' ids, by `,` |
| `ops.storefront.suspend`, `ops.storefront.restore` | the tenant id |
| `ops.form.suspend`, `ops.form.restore` | the form id |
| `ops.verification.remove` | the tenant id |
| `ops.report.dismiss`, `ops.report.action`, `ops.report.contact` | the report id |
| `ops.staff.off`, `ops.staff.link`, `ops.staff.reset` | the staff member's id |
| `ops.reviewer.add`, `ops.reviewer.remove` | the reviewer's email, in lower case |
| `ops.account.passkey.add`, `ops.account.codes`, `ops.account.sessions.end` | `self` |
| `ops.account.passkey.remove` | the passkey's id on Your account |
| `ops.money.alarm.close` | the alarm's id |
| `ops.money.record` | the alarm's id |
| `ops.data.add` | the kind of data request |
| `ops.data.warn` | `<request number>/<person id>` |
| `ops.data.answer` | the request number |
| `ops.data.close` | `<request number>/done` or `/refused` |
| `ops.case.open` | `new` |
| `ops.case.reply`, `ops.case.note`, `ops.case.close`, `ops.case.reopen` | the case's number |
| `ops.case.assign` | `<case number>/<staff member's id>`, or `/nobody` |
| `ops.refunds.remind` | the business's id |
| `ops.approval.remind` | the run's id |
| `ops.connection.remind` | the connection's id |
| `ops.message.retry` | the message's id |
| `ops.domain.verify`, `ops.domain.release` | the domain's id |
| `ops.address.release` | the business's id |
| `ops.form.lift_guard` | the form's id |
| `ops.person.unlock_codes`, `ops.person.email_link`, `ops.person.test_push`, `ops.person.lock`, `ops.person.pay_ways`, `ops.person.recovery_stop`, `ops.person.recovery_resend` | the person's id |
| `ops.inside.ask` | `<tenant id>/<part>` |
| `ops.note.add` | the business's or person's id |
| `ops.note.remove` | the note's id |
| `ops.person.keep_number` | the person's id |
| `ops.agent.add` | the agent's email, in lower case |
| `ops.agent.suspend`, `ops.agent.reactivate`, `ops.agent.retire` | the agent id |
| `ops.agent.undo` | `<agent id>/<visit ids>`, the ids by `,` |
| `ops.contact.stop`, `ops.contact.allow` | `<tenant id>/offers` or `/links` |
| `ops.signup.stop`, `ops.signup.allow` | `domain/<domain>` or `way/<way in>` |
| `ops.job.off` | The job's name |
| `ops.channel.off` | The channel's name |
| `ops.whatsapp.stop` | the tenant id |
| `ops.template.submit` | the template's name, or `all` |
| `ops.stuck.again` | `<kind>/<tenant id>` |
| `ops.switch.off` | `signup`, `publishing` or `ai` |
| `ops.announcement.stop` | the announcement's id |
| `ops.translation.load` | the language |
| `ops.translation.undo` | the sheet's id |
| `ops.workflow_template.hide`, `ops.workflow_template.show` | the template's id |
| `ops.legal.withdraw` | the text's id |
| `ops.holiday.add`, `ops.holiday.remove` | the day, as 2027-03-10 |
| `ops.app.lower` | the version |
| `ops.partner.off` | the business's id |
| `ops.embed_app.off` | the app's id |
| `ops.website.done`, `ops.website.undo` | `waiting-list/` or `messages/`, and the row's number |
| `ops.invoice.send` | the invoice's id |
| `ops.invoice.cancel` | the invoice's id, and for one that is owed `/end` or `/<plan>/<monthly or annual>`, with `/-<line>` for each line left out |
| `ops.invoice.issuer` | `invoices` |
| `ops.invoice.remind` | the business's id |
| `ops.month.close` | the month, such as `2026-12` |
| `ops.credit.give` | `<invoice's id>/<line, or all>/<kobo>` |
| `ops.credit.send` | the credit note's id |
| `ops.refund.count` | the payment's id |
| `ops.refund.ended` | the refund's id and `/went` or `/not` |
| `ops.price.set` | `<kind>/<what>/<calling code>/<first day>` |
| `ops.key.revoke` | the key's id |
| `ops.tenant.suspend`, `ops.tenant.resume` | the tenant id |
| `ops.tenant.owner_stop` | the tenant id |
| `ops.wallet.number` | the tenant id |
| `ops.wallet.read_back` | `<tenant id>/<days>` |
| `ops.records.check` | the day, `iswallet` or `paystack`, and the wallet's tenant, by `/` |
| `ops.purchase.look`, `ops.purchase.token` | the purchase's id |
| `ops.rider_pay.remind` | the business's id |
| `ops.payouts.hold` | `<tenant id>/<wallets or all>`, or `everyone/<wallets or all>` |
| `ops.payouts.freeze` | `number/<its last 4 digits>`, `person/<id>` or `business/<id>` |
| `ops.plan.trial` | `<tenant id>/<days>` |
| `ops.plan.give` | `<tenant id>/<plan>/<last day>` |
| `ops.plan.change` | `<tenant id>/<plan>` |
| `ops.limit.raise` | `<tenant id>/<limit>/<value>/<last day>` |
| `ops.limit.end` | the raise's id |

An operator signed in with single sign-on who has no passkey can read but not change anything.

## What the console does

The menu groups the pages (Support, Businesses and people, Trust and safety, Money, Platform health, Growth and content, Staff and audit) and shows only what the person's roles may use; a page opened by its address says it is not in their role. Every page is in [`web/src/ops/menu.tsx`](../web/src/ops/menu.tsx) with the permission it needs. The groups fold: the one of the page on screen is open, and what you open or fold yourself stays so in your browser. A role with 14 pages or fewer sees them all. On a phone the menu is a drawer.

**Jump to…** (at the top of the menu, or Ctrl+K, ⌘K on a Mac) finds a page by its name or its group, among those your roles may open, and looks for a business by what you typed. The arrow keys and Enter work.

How the console looks is in [building screens](brand/screens.md#the-operator-console) ([decision 0100](decisions/0100-the-consoles-own-look.md)).

| Page | What | Same as |
| --- | --- | --- |
| Connector reviews | Submissions in review (or in every state); a submission's package digests, signing key, licence and attestation, the manifest summary (hosts, actions and their classes, personal fields), every automated check and conformance case, lint findings, its history, and the [review checklist](connector-submissions.md#review-checklist). Approve with every one of the eight items confirmed and a note; reject with a note. | `taskiem catalogue queue`, `show`, `review` |
| Connector publishers | Namespaces and their status; verify, suspend (with a note the publisher sees: every version stops loading at once), reinstate | `taskiem catalogue publishers` |
| Connector reviewers | Who may review; an Owner adds one of the staff, or takes someone off | `taskiem catalogue reviewers` |
| Status page | Open an incident or schedule maintenance, post updates, resolve; the last 90 days with who posted each update (never shown on the public page) | `taskiem status` |
| All businesses | [Find a business](#find-a-business), and [its page](#one-business) (`GET /v1/ops/tenants?q=&filter=&limit=&offset=`, `GET /v1/ops/tenants/{id}`). Suspend or resume it, with a reason, recorded in the platform chain and the business's (`POST /v1/ops/tenants/{id}/suspend` or `/resume`); a suspension made here holds against a sub-tenant's partner, which cannot resume it, and it can take over one the partner made. For Moderators and Owners: its verification (what was given, what was taken away and why, and taking the Verified badge away), and its public forms: stop one, or restore it ([trust and safety](moderation.md#suspension)). | `taskiem tenants limits`, `taskiem pools` |
| Find a person | [Find someone by their number, email or id](#find-a-person), and their account (`POST /v1/ops/accounts/find`, `POST /v1/ops/accounts/{id}`) | — |
| Cases | [Who asked for help](#support-cases), and answering them (`/v1/ops/cases`, `/v1/ops/notes`) | — |
| Find an order | [An order by its number](#find-an-order): what holds it (`GET /v1/ops/orders/{number}`) | — |
| Find a run | [A run by its id](#automation-of-a-business), and a business's workflows, runs, approvals and connections (`GET /v1/ops/runs/{run}`, `GET /v1/ops/tenants/{id}/work`) | Remind who may approve, or ask for a service to be connected again, with a reason (`POST …/approvals/{run}/remind`, `POST …/connections/{connection}/remind`) |
| Find a form | [Whose form an address is](#messages-and-addresses), and a business's messages, addresses and forms (`GET /v1/ops/forms/{form}`, `GET /v1/ops/tenants/{id}/reach`, `GET …/domains/{domain}/check`) | With a reason: send a message again, turn a domain on or release it, release a page's address, lift a guard (`POST …/messages/{message}/retry`, `…/domains/{domain}/verify`, `…/release`, `…/page-address/release`, `…/forms/{form}/lift-guard`) |
| Sign-ups | [How many by each way in, and why one failed](#sign-ups) (`GET /v1/ops/signups`, `POST /v1/ops/signups/find`), and [what is blocked](#block-sign-ups) (`GET /v1/ops/signups/stops`) | Block an email domain or pause a way in, or allow it again (`POST …/signups/stop`, `…/allow`) |
| A business > School | [A school's set-up and payments](#a-school) (`GET /v1/ops/tenants/{id}/school`) | — |
| A business > Look inside | [Asking its owner, and one part of it for 24 hours](#look-inside) (`GET` and `POST /v1/ops/tenants/{id}/access`, `POST …/access/{request}/end`, `GET …/inside/{part}`, `GET …/inside/{part}/{item}`) | — |
| Refunds owed | [Businesses that owe customers money back](#find-an-order) (`GET /v1/ops/refunds`) | Remind the business, with a reason (`POST /v1/ops/tenants/{id}/refunds/remind`) |
| Data requests | What people asked about their data, and [deleting an account for its person](#data-requests) (`GET` and `POST /v1/ops/data-requests`, and `/{id}/look`, `/warn`, `/answer`, `/close`) | `taskiem people` |
| Money alarms | [What is wrong with money](#money-alarms), and stuck payments (`/v1/ops/money/alarms`, `/money/stuck`) | [Record or send back](#money-to-send-back) money nobody owns; `taskiem alarms`, `taskiem payments` |
| Background jobs | [Whether each job, queue and backup goes on](#background-jobs) (`GET /v1/ops/health/jobs`) | Mark a stopped one as switched off on purpose, with a reason (`POST /v1/ops/health/jobs/{job}/off`); `taskiem alarms`, `taskiem ran` |
| Records check | [Each day's records against iswallet's and Paystack's](#records-check) (`GET /v1/ops/records`) | Look at one again (`POST /v1/ops/records/check`) |
| Who pays Taskiem | [Each business's plan](#who-pays), and who has not paid (`GET /v1/ops/subscriptions?state=&offset=`) | — |
| Taskiem's invoices | [All of them](#invoices), and one (`GET /v1/ops/invoices?state=&month=&number=&offset=`, `GET …/{id}`, `…/{id}/pdf`, `GET /v1/ops/invoice-issuer`) | With a reason: email one again (`POST …/{id}/send`), cancel one (`…/{id}/cancel`), say who they are from (`POST /v1/ops/invoice-issuer`), give credit (`…/{id}/credit`), email a credit note again (`…/{id}/notes/{note}/send`, seen at `…/{note}/pdf`). Ask to give some back as money (`billing.note` in [Requests](#two-people)) |
| Emails about plans | [All of them](#reminders), or one business's (`GET /v1/ops/billing-emails?about=&tenant=&offset=`), and what a reminder would say (`GET /v1/ops/tenants/{id}/reminder`) | Remind it, with a reason (`POST` to the same) |
| Payments to Taskiem | [All of them](#payments-to-taskiem), and one (`GET /v1/ops/payments?state=&month=&reference=&offset=`, `GET …/{id}`) | Ask to send one back (`billing.refund` in [Requests](#two-people)). With a reason: count one of too much as paid (`POST …/{id}/count`), say how a refund ended (`…/{id}/refunds/{refund}`) |
| Month end and VAT | [A month](#month-end) (`GET /v1/ops/months/{month}`), and its files (`GET …/{month}/invoiced.csv`, `paid.csv`, `money.csv`) | Close it, with a note (`POST …/{month}/close`) |
| Emergency switches | [What is off for everyone](#emergency-switches), and what was (`GET /v1/ops/switches`) | Switch new accounts, publishing or AI off (`POST /v1/ops/switches/off`); ask for a connected service off (`connector.off`) or anything back on (`switch.on`) |
| Growth | [Trials that pay, parts of Taskiem in use, and businesses going quiet](#growth) (`GET /v1/ops/growth`, and by name `GET /v1/ops/growth/quiet`) | — |
| Announcements | [What everyone is told in the app](#announcements), and what they were, with how many businesses each reached (`GET /v1/ops/announcements`) | Ask for one (`announcement.post` in Requests); take one down (`POST /v1/ops/announcements/{id}/stop`) |
| Translations | [How much of each language is reviewed](#translations), and the sheets loaded (`GET /v1/ops/translations`, `…/{language}/sheet.xlsx`) | Load a filled sheet (`…/{language}/load`); take one back (`…/loads/{id}/undo`) |
| Ready workflows | [How much each is used](#ready-workflows), and which are taken down (`GET /v1/ops/workflow-templates`) | Take one down, or offer it again (`…/{id}/hide`, `…/{id}/show`) |
| Terms and privacy | [Every version](#terms-and-privacy), and how many agreed to each (`GET /v1/ops/legal`) | Ask to publish one (`legal.publish` in Requests); take one back before its day (`…/{id}/withdraw`) |
| Public holidays | [This year's and next year's](#public-holidays) (`GET /v1/ops/holidays`) | Add a day or take one off (`…/{day}/add`, `…/{day}/remove`) |
| Payouts and terminals | [Those that cannot be read](#payouts-and-terminals), and each payment company (`GET /v1/ops/payout-reads`) | — |
| App versions | [Phones in use by version](#app-versions), and the lowest served (`GET /v1/ops/app-versions`) | Ask to raise it (`app.minimum` in Requests); lower it (`…/lower`) |
| Partners | [Businesses that put Taskiem in their own app](#partners) (`GET /v1/ops/partners`, `…/{id}`) | Ask to make, change or switch one on (`partner.set` in Requests); switch it off (`…/off`), or one of its apps (`POST /v1/ops/embed-apps/{id}/off`; back on: `partner.app.on`) |
| Moderation figures | [Speed and volume of the review queues](#moderation-figures) (`GET /v1/ops/moderation-figures?days=7\|30\|90`) | — |
| Waiting list, Website messages | [Who joined or wrote from the website](#waiting-list-and-messages) (`GET /v1/ops/website/waiting-list`, `…/messages`) | Say it was followed up, or was not (`…/{row}/done`, `…/undo`) |
| AI and message cost | [What Taskiem uses and pays for](#costs), by month (`GET /v1/ops/costs?month=`) | Say what something costs from a day on, or take that away (`POST /v1/ops/costs/prices`) |
| Wallets | [Whether money is being recorded](#wallets), and businesses whose wallet has something wrong (`GET /v1/ops/money/health`, `/money/wallets`) | — |
| Wallets | [Holds on payments out](#payouts-on-hold) (`GET /v1/ops/money/holds`) | Stop everyone's, a business's or a person's (`POST`) |
| A business > Its wallet | [One business's wallet](#wallets) (`GET /v1/ops/tenants/{id}/wallet`) | With a reason: ask for its account number again, read payments back (`POST …/wallet/number`, `…/wallet/read-back`) |
| Airtime and bills | [How billers do, one purchase, orders paid from wallets, and bills between businesses](#airtime-and-bills) (`GET /v1/ops/purchases`, `POST /v1/ops/purchases/find`, `GET /v1/ops/purchases/{id}`) | With a reason: ask iswallet again, send a token to its buyer again (`POST …/look`, `…/token`) |
| Rider pay | [Businesses whose riders' pay or cash stands still](#rider-pay) (`GET /v1/ops/rider-pay`) | Remind the business, with a reason (`POST /v1/ops/tenants/{id}/rider-pay/remind`) |
| Voice | How voice commands do in real use, over 7, 30 or 90 days: how long from the end of speaking to the line on screen, in parts, and how many were recorded, asked about, not read, undone or put right, by area and by language. Counts and times only, never words or names ([voice §50](spec/voice.md#50-speed-and-how-it-does-in-real-use-as-built-vt11)). Read-only. | — |
| Requests | What waits for a second person ([two people](#two-people)) | — |
| Staff | Who works here and what they may do ([staff](#staff)) | `taskiem operators` |
| Platform audit | [The record](#the-record), searched; whether the chain verifies, and an export | — |
| Storefront reviews | Pages waiting for a person: first publishes, flagged changes and catalogue items, pages suspended for reports, appeals, requests to verify a business. Each with the page, its catalogue and photos, what the checks found, its verification, agent and reports. Approve or reject (with a note the owner is told), rejecting single photos ([trust and safety](moderation.md#the-review-queue-operators)) | — |
| Business apps | A business's own `/name` in people's Taskiem chat ([decision 0101](decisions/0101-business-apps.md)), waiting for a person: the first version, a new name, word or web address, or something new it asks to see. Each with its commands, what it asks to see, its web address, the websites the business proved and what was tried on its system (`GET /v1/ops/apps`) | Approve it with the company's registered name as you checked it, and its licence with the day to look again when its service needs one (a live app is listed again 30 days before that day), or refuse it with a reason; stop an app that harms people, or start it again (`POST /v1/ops/apps/{tenant}/{action}`) |
| Apps in Discover | What a company wants people to read of its app in Discover ([business apps §6.10](spec/business-apps.md#610-how-people-find-an-app)): its kind, its line, the words it is found by and its examples, beside what people see now. How many are there, and from how many people see any (`GET /v1/ops/app-listings`) | Put it in Discover, refuse it with a reason, or take it out with a reason (`POST /v1/ops/app-listings/{tenant}/{action}`). Refuse a promise it cannot keep, words that are not about it, and an example with a real person's details |
| Reports | Reports from pages' and hosted forms' footers, with how many people reported the same page and which form it is; dismiss, mark acted on, or reveal the reporter's contact (audited); suspend or restore the page, stop or restore the form, or find a form by its address | — |
| Photos | [New photos of businesses](#review-queues), those passed and those taken down (`GET /v1/ops/photos`) | Take one down or allow it again, with a reason; mark a page of them as fine |
| A business > Discover | Whether customers find it in Discover, and why not (`GET /v1/ops/discover/{tenant}`) | Take it out, or put it back, with a reason |
| Field agents | Register checked agents, their businesses and reports; suspend, reactivate, retire ([field agents](agents.md)). The visits each recorded, and [taking one back](#undo-an-agents-check) | — |
| Unwanted contact | [Businesses stopped](#stop-unwanted-contact) from sending offers or asking others to connect (`GET /v1/ops/contact-stops`) | Let one go on (`POST /v1/ops/tenants/{id}/contact/{offers or links}/allow`) |
| A business > Customer chats and links | How they go, in counts (`GET /v1/ops/tenants/{id}/contact`) | Stop its offers or its requests to connect, with a reason (`POST …/contact/{offers or links}/stop`) |
| Leaked API keys | [Whose a key is](#a-leaked-api-key) (`POST /v1/ops/keys/find`) | Turn it off, with a reason (`POST /v1/ops/keys/{id}/revoke`) |

**The reviewer is who signed in.** In the console the reviewer is the signed-in operator's email, not an email typed in (`--as` in the CLI). The database still decides: the reviewer must be on the list, must not be the submitter or a member of the publisher's organisation, and needs a note; approving needs every checklist item confirmed, which the database now checks too (migration 00143), for the CLI as well. A revocation from the console alerts every installing organisation, as from the CLI.

**Storefront reviews open a business's page,** its catalogue, photos and reports, and nothing else of it: the review needs them, and every decision is recorded in the platform chain and the business's.

## Home

The first page for everyone who works here: what waits for them, then how the platform is doing.

**Needs you** counts what someone with your roles can deal with, and links to the list. It names nobody, and nothing on it is for another role.

| Who | What |
| --- | --- |
| Everyone | [Requests](#two-people) they may approve or refuse, never their own |
| Owner | A second [passkey or recovery codes](#your-account) to make, when they have neither. Lawful requests to approve (not those they recorded) or to answer |
| Owner, Moderator | Storefronts to review, [photos](#review-queues) nobody looked at, reports of pages, people, groups and businesses, held messages, appeals of what others decided, account closings that wait, businesses [stopped by themselves](#stop-unwanted-contact) from contacting people |
| The reviewer list | Connectors to review |
| Owner, Support, Finance | People waiting for an answer from [support](#support-cases), and how many are late |
| Owner, Support, Engineer | [Refunds](#find-an-order) businesses have owed customers for more than 3 days |
| Owner, Finance | Open [money alarms](#money-alarms), and stuck payments |
| Owner, Finance, Support | Billers of airtime or bills that [fail today](#airtime-and-bills), and businesses whose [riders' pay stopped](#rider-pay) |
| Owner, Finance, Support | Plans not paid for |
| Owner, Finance, Support, Content | Trials that end within a week, and trials with no sale, order, invoice or run after 3 days, in the business or one under it. Content sees how many, not which |
| Owner, Support | Requests about people's data due within a week, and how many are late |
| Owner, Engineer | [Background jobs](#background-jobs) that stopped, queues behind, old runs not deleted in time, and open incidents or maintenance on the status page |
| Owner, Content | Featured businesses that come off within a week, or are not showing |

**How Taskiem is doing** sets the last 7 or 30 full days against as many before them: new businesses and people, sales, orders, money in and out of businesses' wallets, what businesses paid Taskiem, workflow runs, failed runs and AI tokens, with today so far. At the top is one figure, large, with its line day by day (sales, until you choose another or press a figure below); point at a day, or open **See the figures**, to read it. Under it is what there is now, against as many days ago, and below the figures are businesses by plan, payment and part of Taskiem. A change is green when it is good and red when it is not (more failed runs is not); money leaving wallets and AI tokens are neither. **Needs you** starts with what is broken or stopped for people, in red and always shown, then the rest, up to five until you ask for more. People's own money is said apart. Everything comes from the [daily totals](#totals), so opening Home reads no business. A figure that was not counted on every one of its days shows as "—" rather than part of a sum, and a day last counted before it was over is not counted yet: for an hour or two after midnight the days end the day before yesterday. Home reads again when you come back to it after five minutes, and the page says when the count is more than 3 hours old or left a business out.

In code: [`api/ops_home.go`](../api/ops_home.go), [`engine/totals/report.go`](../engine/totals/report.go), `web/src/ops/Home.tsx`.

## Find a business

Newest first, 50 at a time. Search takes part of a business's name, or the **whole** of something its owner or customer has in hand: its page's address, its own website (one it gave and has not proven says so), its WhatsApp number, the number of the wallet account it is paid into, or its id. A result says which of these it was found by. **On trial**, **Trial ending** (within a week), **Trial with nothing done** (3 days in, no sale, order, invoice or run), **Plan unpaid** and **Suspended** narrow the list. A person's own money space is never listed or found by its number: it opens by its id only.

## One business

First, what is wrong or waiting, in a sentence each: its plan is unpaid, its page takes no orders and why, a payment the bank has not answered for, runs that stopped for a person. Then a card each for:

- **Plan**: plan, state and dates, and [which parts of Taskiem it uses](guide/what-your-business-uses.md).
- **Team**: its owners' names, how many have each role (roles it made itself are added up, not named), and when anyone was last here.
- **Selling**: sales and orders, orders waiting for its answer, and its page: address (a link to it when it is live), state, whether it takes orders, what it sells as, and how many products, services, discount codes, places and websites it has.
- **Money**: whether its wallet has an account number; money in and out, withdrawals waiting or failed, payments the bank has not answered for or refused; when its bank account last changed (never the number); unpaid invoices and credit sales, as counts.
- **School**: how many pupils and classes, instalments missed in 30 days, and the term. Never which pupil.
- **Automation**: workflows, runs and failures, runs to check, approvals waiting, and which services it is connected to.
- **Channels**: WhatsApp, messages sent and failed, notices to staff and to people outside that could not be sent, websites, email addresses and USSD codes.
- **Taskiem's invoices to it**: the last 12, for Owners, Support and Finance.

Figures are the last 30 days, today included, against the 30 before, by the same code as [Totals](#totals) and the business's own pages. Under the cards are the limits it reached in 30 days, and every limit with what it has used.

**What the console shows about a business** is states, dates, counts, sums, kinds of error, its public addresses and its owners' names ([decision 0079](decisions/0079-what-staff-see-of-a-business.md)). Never what is in a message, an order, an invoice to a customer, a run or a workflow; never a customer's, a member's or a pupil's name; never a secret, a card or an account number. For trust and safety it adds verification records and public forms' titles, addresses and state. A person's own money space shows its status alone, and to Finance [how the wallet is](#wallets). Opening a business's page is recorded in the platform audit chain.

## Replace a lost owner

A business whose only owner died, left or cannot be found has nobody who can add another. On its page, **Who owns it** says when each owner last used Taskiem. When none has for 14 days, Support can ask for another; before that, an owner adds them in Members. An owner who only lost their phone gets [their own account back](#recover-an-account) instead.

1. The new owner needs a Taskiem account of their own. Support gives its number or email, **two proofs** that they may speak for the business (its registration papers, paper that the owner died or their own letter, an ID, others who work there, its bank account, what only they would know), and what they saw. Look, and keep no copy.
2. An Owner agrees. The business's owners and admins are told everywhere they can be reached, and it is in the business's own log.
3. For **72 hours, an owner who uses Taskiem at all stops it by that alone**. Anyone who may lock an account can stop it too, alone, with a reason (`ops.tenant.owner_stop`).
4. Then they are an owner. **The one before stays an owner**: the new one decides in Members who else does. Nothing else about the business changes. If it is stopped, everyone who was told hears that too.

It does not go through when the business is suspended meanwhile, or the new owner's account is closed or locked.

## Close a business

For a business that has ended ([decision 0090](decisions/0090-close-a-business.md)). Support or Finance asks from its page with a reason, and an Owner agrees.

- **It stops at once**, as when it is [suspended](governance.md#suspended-tenants), its plan is not billed again, a payment for it that was on its way is [owed back](#payments-to-taskiem), and its owners and admins are told, with the day its data goes. They hear once more a week before.
- **For 30 days it can be opened again**, asked for and agreed to the same way. It is as they left it; one that was suspended before stays suspended, by whoever suspended it: us, or its partner. It cannot just be resumed.
- **Then everything in it is removed for good**: its people's places in it, customers, products, pages, chats, workflows, runs, connections, files it kept with Taskiem and data tables. Nobody has a copy, so whoever wants its records downloads them, or writes to us, before then.
- **What stays** is its money records, which the law has a business keep, Taskiem's own record of it, and what it wrote in a chat with another business. No customer's name or number in them can be read any more. [`closing_kept.tsv`](../engine/db/closing_kept.tsv) lists every table and why. What it owed Taskiem is cancelled.

It is refused while its wallet holds money (more than the bank's fee to take it out) or does not say what it holds, while a payment, a bill's, a rider's pay or a withdrawal has not ended or its end is not known, while there are businesses under it, and while a legal demand about someone in it is open. The money and the demand are looked at again on the day: its data waits as long as they stand, Owners get an email, and Home counts it. The job goes on every minute or so until a business is done (`ops.tenant.remove` in the platform audit chain). To find them, choose **Closed** in Businesses.

## Review queues

Shop page reviews, public reports, reports of people and of businesses, held messages and appeals are lists of what waits, the oldest first, 50 to a page. Moderators and Owners use them.

- **Late.** Aim to decide within 4 working hours (Mon to Sat, 8am to 6pm in Lagos). What waited longer says **late**.
- **Who handles it.** Take an item with your passkey and the others see it is with you; put it back, or take over someone else's, who is then told by email. Taking one stops nobody else from deciding it. **Mine** and **Nobody's yet** narrow the list.
- **Notes** on an item are for staff only, sealed as [support notes](#support-cases) are. They go when the item goes. You can take your own away; an Owner can take anyone's.
- **The same business reported both ways.** A public report says how many open reports from chats the business has, and the other way round.
- **Ratings** a business reported come as one review. Tick those to remove and approve: the others show again. The business is told how many went and how many stayed.
- **Closing a person's account** takes a second Moderator or an Owner ([two people](#two-people)). It starts 30 days in which they can appeal, so with [one Owner](#one-owner) it is done at once and can be lifted. To stop someone now, suspend them.

**Photos** shows every photo businesses added that nobody has looked at. They are already up. **Take it down** needs a reason, which the owners are told: it leaves the shop page, the catalogue, the logo and cover, and Discover. **Allow it again** puts it back on the items that use it; a logo or cover is chosen again by the business. The file itself stays at its address until the business deletes it. What is not wrong is marked as fine a page at a time. A person's own photos are never here.

In code: [`api/ops_queue.go`](../api/ops_queue.go), `web/src/ops/Queue.tsx`, `web/src/ops/Photos.tsx`.

## Stop unwanted contact

A business that people keep turning away is stopped by itself, and staff may stop one or let it go on again.

- **Offers to customers** stop when at least 5 people, and at least 1 in 20 of those who got one, blocked the business within a week of an offer, in 30 days. Messages about orders and bookings still go.
- **Asking businesses to connect** stops when at least 5, and at least half of those it asked in 30 days, declined or blocked it. The businesses it is connected to stay, and others can still ask it. It is told that many said no, never who.

The owners are told in the app and on the chats they linked, with where to write, and it is in the business's own log. **Unwanted contact** lists every business that is stopped, and [Home](#home) counts those that stopped by themselves. Letting one go on needs a reason; only what happens from then on counts again. On a business's page, **Customer chats and links** says how both go, in counts only, and stops either.

A business can report another it is connected to from their conversation, as customers do from theirs. The last 20 messages go with the report, only when the person agrees, sealed. Staff read them under Reports of businesses, which says for whom the report was made; the other business is not told.

In code: [`api/ops_contact.go`](../api/ops_contact.go), [`api/link_report.go`](../api/link_report.go), migration 02230, `web/src/ops/Contact.tsx`.

## Look inside

Staff see states, times, counts and kinds of error, never contents. When that is not enough to answer someone, they ask the owner to let them look ([decision 0084](decisions/0084-staff-look-inside-when-the-owner-says-yes.md)): **Look inside, if the owner says yes** on a business's page, for Support, Engineers and Owners.

- **One part at a time**: orders, customer messages, invoices and payments, or workflow runs. Each is asked for by itself, with a reason the owner reads as it is written, and a passkey.
- **The owner is asked** in the bell and on their phone, and in the WhatsApp and Telegram chats they linked with Taskiem, where they press Yes or No. Any owner may answer; nobody else can, and never an API key or an agent. On the web it is **Settings › Taskiem support** (`/support-access`), and the same in the phone app. Whoever asked gets an email with the answer.
- **It is for 24 hours, and for the one who asked.** Another member of staff asks for themselves. The owner ends it early whenever they like, and staff press **I'm done**. The next page is refused at once: every page is checked against the owner's yes as it is opened.
- **It is for looking.** Nothing in it can be changed, sent or answered from the console.
- **The owner sees each thing that was opened**, with its time and a link to it. It is in the business's own audit log as `staff.inside.look`, and in the platform's. If it cannot be written down, it is not shown.
- **Hidden all the same**: passwords, PINs, codes and keys, and all but the last four digits of account and card numbers. Photos, files and voice notes are said to be there and not opened. Personal details a workflow keeps sealed stay sealed.
- **A school is never looked into**, even when its owner would say yes: its children's names are in its messages, its invoices and its workflows. That holds for a business that has the Schools area on, or has any pupil kept.
- A business is asked **5 times a day** at most, by all of us together. A request nobody answers lapses after **3 days**. There is no exception for an urgent case: ring the owner and ask them to press Yes.

In code: [`api/ops_inside.go`](../api/ops_inside.go) is the staff's side, [`api/support_access.go`](../api/support_access.go) the owner's, and migration 02090 holds the rules in the database: only an owner opens one, for 24 hours at most, and a look can only be written against one that is open.

## Find a person

Someone writes that they cannot sign in. **Find a person** takes the **whole** of their phone number, email or id, and nothing in part, so nobody can be browsed. It also finds the person by the number they use Taskiem from on WhatsApp or Telegram. What is found shows masked: `+234••••••1001`, the first letter of an email, how many businesses they are in. What was typed is never in an address or on the record. Each staff member can search 60 times an hour.

**Opening the account asks why**, and shows:

- **Contact**: phone, email and whether each is confirmed, and whether WhatsApp or Telegram is connected.
- **Signing in**: the ways that work now, and what stops one they might expect to: they turned off codes, chose a passkey only, or their businesses ask for single sign-on. The authenticator app and the chat PIN, and until when either is locked. Never a password, a PIN or a key.
- **Signed in now**: up to 20 devices, by kind and time, and sign-ins that wait for a second proof. Not the device's name or internet address.
- **Codes and links asked for**: the last of each kind, by what way, wrong tries, and whether it was used, ran out, is locked or could not be sent. "Handed on" is that WhatsApp or the SMS company took it: whether it arrived, Taskiem does not know. Never the code. A code someone else asked for to this number is not shown.
- **Businesses**: each they are in, with their role (a role a business made is not named); an owner's name on a business's page links here.
- **To look at**: a moderator suspended them from chats with people (the decision itself is for Moderators); someone asked for the account to be deleted; or its number went to someone else and it waits [90 days for its owner](runbooks/reissued-numbers.md).
- The status of their own money space. Never what is in it, or their chats.

Staff can [lock the account](#lock-an-account) here. When the account was not used for 180 days, a code to its phone asks "Is this a new number for you?"; Support, once sure of the person, says here that [the number is still theirs](runbooks/reissued-numbers.md), with how they made sure and their passkey (`person.keep_number`). **Look again** reads it afresh while the person tries. Search and opening are recorded as `account.find` and `account.open`, the second with the reason ([decision 0081](decisions/0081-finding-a-person.md)).

## Lock an account

When an account may be in someone else's hands, or a phone was stolen, Support, a Moderator or an Owner locks it from the person's account page, **at once and alone**, with a reason and a passkey ([decision 0088](decisions/0088-lock-an-account.md)). Lock first and ask questions after.

While it is locked:

- Every phone and browser is signed out (a page left open stops within 30 seconds, and none gets notifications), and **nobody can sign in**: not with a password, passkey, code, chat link or single sign-on. Links already sent for a new password stop working. Whoever proves who they are is told that the account is locked and to write to `TASKIEM_SUPPORT_EMAIL`; whoever does not learns nothing.
- WhatsApp, Telegram and Slack answer that it is locked, and do nothing else. On a business's own number they can still order as a customer.
- API keys they made do not work.
- Payments out of their own wallet are [on hold](#payouts-on-hold). Tick the businesses they own to stop those too: it stops everyone there from paying out, and its owners are told.
- Money still comes in, and the businesses they are in go on working for everyone else.

They are told on WhatsApp, Telegram and their confirmed email. Each business they are in has it in its audit log (`member.lock`), without the reason. **Find a person** lists the accounts locked now, and Home counts them.

**Unlocking takes two people**, the second an Owner. It is only for an account that was in its owner's hands all along: the same phone, email, passkeys and PIN work again, so if someone else had it, unlocking lets them back in. The holds that came with the lock end with it; one that Finance put on stays.

**Remove their payment PIN** takes away the PIN and every phone they pay with by fingerprint, locked or not, at most 3 times a day. They choose a new PIN in the app. Staff can never set or see one.

In the audit chain: `account.lock`, `account.unlock`, `account.pay_ways`. In code: [`api/ops_locks.go`](../api/ops_locks.go), [migration 02160](../engine/db/migrations/02160_account_locks.sql), whose triggers and functions do the refusing.

## Recover an account

For someone who lost every way in: the phone, and no email or passkey that opens it ([decision 0089](decisions/0089-recover-an-account.md)). It is where a thief would try, so it is slow on purpose.

1. **Lock the account** ([above](#lock-an-account)). Nobody uses it meanwhile.
2. **Support asks**, under the lock: the number they have now, whether they still open their email, and **two different proofs** that it is them. Look at a document, and keep no copy. Never ask for a code, a password or a PIN.
   - a government ID in their name, shown on a video call
   - what only they would know: when they joined, whom they dealt with
   - they wrote from the account's confirmed email
   - another owner of their business says it is them
   - the phone network's paper that the account's number is theirs
   - a bank account in their name that the account pays out to
3. **An Owner agrees** in Requests. Payments out of the businesses ticked stop, like those of their own wallet.
4. **Everyone the account can reach is told**: the old number by SMS, WhatsApp, Telegram and email, now and again a day before it ends. Any of them can **stop it** from the link. The new number gets a link to **say yes**: a number typed wrong is a stranger's, who does not.
5. **72 hours later** it opens with the new number. Every old session, phone, passkey, password, PIN, fingerprint, chat app and authenticator is gone, and so is every API key they made since 30 days before the lock.
6. **72 hours after that**, payments out start again by themselves. Money came in all along.

One of the staff can stop it alone at any time (Support, a Moderator or an Owner). The account stays locked after a stop.

| What you see | What to do |
| --- | --- |
| The new number has not said yes | **Text the new number again**, at most 3 times a day; check the number with them. After 11 days more it ends by itself |
| The new number is on another account now | If that account is theirs too, or its owner is content, release the number there. The recovery goes on by itself |
| Someone with a contact of the account stopped it | It may be the owner, stopping a thief: start with who is who. If whoever holds the stolen phone stopped it, the next one can be stopped only from their confirmed email |

**A contact that is not theirs any more**, on their account, also takes an Owner's yes:

- **Someone else has their number now**: it comes off the account, so whoever has it can use it. Everyone signed in with only a code to the number, or a link in a chat, is signed out, since it may be the number's new holder: their phones, notifications and codes not used yet go too. Someone signed in with a passkey, a password, their email or single sign-on, or who gave a second proof on that phone or browser, stays signed in and adds the number they have in Settings. Someone in a business signs in with their email or passkey and adds it; with neither, Taskiem refuses, and the account is recovered instead. Anyone else's account waits 90 days for them, with a link to their confirmed email, and is then deleted; with no confirmed email or passkey, [recover it](#recover-an-account) within the 90 days ([runbook](runbooks/reissued-numbers.md)).
- **They lost their WhatsApp or Telegram**: Taskiem stops writing there, and nothing written there reaches their account.

In the audit chain: `account.recovery`, `account.recovery_confirmed`, `account.recovery_stop`, `account.recovery_resend`, `account.recovery_done`, `account.recovery_pays`, `person.number_release`, `person.chat_unlink`; in the log of each business they are in, `member.recovery` and `member.recovered`. In code: [`api/ops_recovery.go`](../api/ops_recovery.go), [migration 02170](../engine/db/migrations/02170_account_recovery.sql).

## Support cases

Someone who needs a person at Taskiem opens a case: from **Help** in Taskiem (`/you/help` on the web, linked from You's settings and from a business's own menu; Settings › Help in the phone app), by saying "talk to a person" [in a chat with Taskiem](#talk-to-a-person), or by calling or writing, when staff **write it down**. Each has a number, what it is about, the person or where they wrote from, the business it is about when there is one, and one person looking after it.

**Support hours** are Monday to Saturday, 8am to 6pm in Lagos. The first answer is due within 4 of those hours: a case that comes on Saturday at 5pm is due on Monday at 11am. [Public holidays](#public-holidays) do not count. One still without an answer then says **Late**, here and on [Home](#home).

- **Answer** it as Taskiem support: the person never sees who wrote. The answer is in Help, and goes to their phone or browser as a notification, to the WhatsApp and Telegram chats they linked, and to their email when it is confirmed. The case says which of these it went to. To someone without an account it goes to their email; when they gave a phone number, call or write yourself and note it.
- **A note** in a case, and **Staff notes** on a business's or a person's page, are for staff alone. Whoever wrote one, or an Owner, may take it away.
- **Look after it**, or give it to someone who may answer cases. They are told by email, and each time the person writes again; when nobody looks after it, everyone in Support is told, or the Owners when there is none. A case with someone who left, or whose role no longer answers cases, is nobody's. Those emails name no one and quote nothing.
- **Close** it when nothing more is needed. The person is not told, and writing in it opens it again. One we answered that nobody writes or changes anything in for 14 days closes by itself, and says so in the case.
- When the person wrote after you opened the case, your answer or your closing is not taken: the page shows what they wrote, with your words still there to change or send. An answer sent twice, because the network broke, reaches them once.

A person may have 5 cases waiting for our answer and write 20 messages an hour. What is written is sealed under a key the platform's KMS keeps, and everything staff do here is in [the record](#the-record) without the words (`ops.case.*`, `ops.note.*`). A case is deleted a year after it closed; when a person deletes their account, their cases and the notes about them go with it. Never write down a password, a PIN or a code.

There is no live chat, no calls and no rating.

### Talk to a person

In the Taskiem chat (a business's, and one's own on You), on WhatsApp and on Telegram, "talk to a person", or the same in one's own words or language, asks what happened; the next message, word for word, opens the case. A message Taskiem did not understand has a **Talk to a person** button, and the menu has it under Your account. With a case open already, they choose between adding to it and something else. A staff answer on WhatsApp or Telegram is sent whole, as it was written, and has an **Answer** button: what is written after it goes into that case.

What happened is asked for in words, so a photo, a file or a voice note is not taken; *cancel* stops it, and 30 minutes later it is no longer waited for. The chat gives the link to Help instead on a business's own Meta app and in Slack, where others may read what is written, when said aloud, and to someone in no business, in a suspended one, or whose number no account has (with the support email, when `TASKIEM_SUPPORT_EMAIL` is set).

In code: [`api/ops_cases.go`](../api/ops_cases.go), [`api/support.go`](../api/support.go), [`api/chat_support.go`](../api/chat_support.go), [`api/support_box.go`](../api/support_box.go), [`engine/support`](../engine/support/support.go), `web/src/ops/Cases.tsx`, `web/src/pages/Help.tsx`, `mobile/lib/chat/help.dart`.

## Find an order

Someone asks "why wasn't my order sent?". **Find an order** takes the **whole** of its number (`AK-7QX4KD`), and nothing in part. Bookings, hires, tickets and orders between linked businesses have one too. **Where it is** says first, in a sentence each, what holds it: not paid, or paid in part; the business has not accepted it, or closed it; its order desk holds it or has not reached the buyer; no rider took it, or a rider could not deliver it and why; its workflow waits for an approval or failed; money the business owes back. Then:

- **Money**: the total, what is paid, how and when, shares, and what was sent back.
- **Delivery**: each rider it was offered to, and how it went. No rider is named.
- **What happened**: each status it came to, when, and whether by the business, the customer or by itself.
- **Workflow and messages**: where its workflow stands, and SMS and emails to the customer since it was made.

Never who ordered, what they ordered, where it goes, a note, or what a message said. When something failed the page says the **kind** of error (the connection was refused, the service did not answer, what was sent was wrong, nobody knows whether it happened) and which service, never the error itself: those quote customers.

Owners, Support, Finance, Moderators and Engineers can look, and each look is recorded with the order's number and its business (`order.view`). Nobody at Taskiem can change an order.

**Refunds owed** lists the businesses that owe a customer money back: orders that closed after they were paid, and items taken off a paid order. Taskiem sends no refund for a business. **Remind the business** (Owners, Support and Engineers) tells those who look after its orders how many wait and how much, in Taskiem and on their chats. It needs a reason and the passkey, once a day at most for a business, and is in the business's own audit log (`staff.refunds_reminder`). A share of an order that was paid too late shows on the order alone, since Taskiem is not told when it was sent back.

In code: [`api/ops_orders.go`](../api/ops_orders.go), [`api/ops_faults.go`](../api/ops_faults.go), `web/src/ops/Orders.tsx`.

## Automation of a business

**Its workflows, runs and connections**, from a business's Automation card, says how each stands:

- **To look at**: runs that failed in 30 days, or stopped until someone checks whether a step happened, each with the service and the [kind of error](#find-an-order); and how many wait for a turn.
- **Waiting for a yes**: approvals, since when, and how many of those needed have said yes.
- **Connections**: each service, whether it still lets Taskiem in, and whether its answers stopped looking as before.
- **Workflows**: what starts each one, whether it is live, its runs this week and when it goes next. They go by the start of their id, which the business sees in a workflow's address.
- **What starts them**: when a service was last asked for news and what kind of error it gave, and calls that started nothing because the business was suspended.

**Find a run** takes the address of a run's page, or its id, and lists its steps by service and action: which is done, failed or waits, when, and after how many tries. An order's page links to its run, and a run to its order.

Never shown: what a workflow, a step or a connection is called, what a run was given or answered, what an approval asks, or a key. Each run looked at is recorded with its business (`run.view`). Nobody at Taskiem starts, stops or changes a run, or decides an approval.

Two reminders, for Owners, Support and Engineers, each with a reason and the passkey, once a day at most, and in the business's own audit log:

- **Remind who may approve it** tells the people who may decide that approval now, however long it has waited (`staff.approval_reminder`). When nobody may, it says so: the business's owner gives someone the role.
- **Ask for a service to be connected again** sends those who look after connections the page that does it (`staff.connection_reminder`). Not for an account that is Taskiem's own.

In code: [`api/ops_work.go`](../api/ops_work.go), [`api/ops_faults.go`](../api/ops_faults.go), `web/src/ops/Work.tsx`.

## Messages and addresses

**Its messages, addresses and forms**, from a business's Channels card, says what did not go out and where the business can be found. Who a message was to and what it said are never shown.

- **Not sent in chat**: messages to staff and customers that gave up in 7 days, by what each was for, and the kind of reason. **Send it again** writes it afresh when it goes; one no longer needed (an approval already given) is dropped. Replies people typed to customers are counted: whoever wrote one sends it again.
- **SMS and email to customers**, 30 days: how many went, and why some did not. Taskiem forgets the number and the words once one is finished, so staff cannot send it again.
- **Its page's addresses.** **Check now** looks a domain's records up and says what to fix. When the proof is there but the domain is off, staff can turn it on, as the business's own button does. When the proof is gone, staff can **release** the domain at once, without the day's wait, for whoever has it now; one still proven stays. The Taskiem address of a page never published, and left alone for 90 days, can be released too: the draft is kept at another address. The business is told of both.
- **Websites** its shop or forms show on, and whether each still proves itself.
- **Forms**: open or why not, how many answers, and whether one is [under guard](forms.md). Staff may lift a guard early on a busy day; past 500 answers an hour again, it comes back by itself. **Find a form** takes a form's address and says whose it is.

**Help them in**, on a person's account, for Owners and Support. Each at most 3 times a day for one person, whoever asks, with how staff made sure it is them:

- **Unlock their sign-in codes**, when wrong tries or too many codes stopped them. A code already sent ends, so nobody gets more tries at it, and the person is told. Codes that guard a PIN, a new number or a payment stay locked for their hour.
- **Email a link** for a new password, or to confirm their email: to the address on their account and no other. Staff see neither the link nor a code, and set no password.
- **Send a test notification** to each phone and browser that takes theirs. The card lists what each is and when it was last reached, never its name or address.

In code: [`api/ops_reach.go`](../api/ops_reach.go), `web/src/ops/Reach.tsx`.

## Sign-ups

**Sign-ups** says how many people signed up in 7 and 30 days by each way in (the website by email, a code to a phone, the phone app, WhatsApp, Telegram, Slack, a field agent), and why the rest did not: a wrong email, a short password, an account they already had, too many tries, a country Taskiem is not open in, a code that could not be sent. They are tries, not people.

Staff find one person's by the whole number or email they used. For a number, it also says how the last sign-in code to it went, even with no account behind it: sent or not, wrong tries, locked until when; never the code. Each search counts as [looking for a person](#find-a-person), and is recorded without what was typed.

Taskiem keeps only a digest of the number or email with what came of it, for 30 days (`signup_tries`), so the list cannot be read by name.

**Terms agreed to**, on a person's account, lists each version of the terms and the privacy notice they were asked to agree to, when, and where.

### Block sign-ups

Moderators and Owners block an email domain (those under it too), or pause one way in, each with a reason. Whoever has an account keeps it and signs in as before.

- **A domain** can no longer be used to sign up, or be added to an account. Gmail and the other big services, and endings such as com.ng, cannot be blocked.
- **A way in** that is paused tells people to try again later or another way. Someone with an account is not stopped by it.

Both show among why sign-ups failed.

In code: [`api/ops_signups.go`](../api/ops_signups.go), [`api/ops_signup_stops.go`](../api/ops_signup_stops.go), `web/src/ops/SignupStops.tsx`.

## Undo an agent's check

A [field agent](agents.md)'s visit makes a business Verified. Suspending or retiring an agent takes back none of them. Under **Businesses and visits**, a Moderator or an Owner sees each visit an agent recorded, with the note and where it was, ticks those that were not true, and takes them back with a reason. A business that nothing else verifies stops being Verified; its owners are told, in the same words, and can ask to be verified again. The visit stays on the list as taken back.

## A leaked API key

When a business's key is seen in code online, a chat or an email, an Engineer or an Owner pastes it, or its first 14 characters, under **Leaked API keys**. The console says whose it is, its name, what it may do and when it was last used, and turns it off at once, with a reason the owners are told. What was pasted is not kept, shown or written in any record. Only the business can make a new key.

In code: [`api/ops_keys.go`](../api/ops_keys.go), `web/src/ops/Keys.tsx`.

## A school

**What is missing, and its payments**, from the School card of a business's page, answers a school's questions. No pupil, parent, score or amount is shown.

- **Set-up**: classes, the current term, its fees, pupils and their parents, who is in the term, and term invoices: each done or missing. Teachers, results and account numbers are said apart, since a term runs without them. The school does all of it itself.
- **Pupils' account numbers**: how many have one, and how many failed, by kind of reason. The payment company's own words, which may name a pupil, stay with the school.
- **School payments**: the last [daily close](schools.md#the-daily-close) and whether it agreed, payments on no invoice as of it, parents who say they paid, and what waits for a second person.

In code: [`api/ops_school.go`](../api/ops_school.go).

## Data requests

People may ask to see, copy, correct or delete their data, and are answered within 30 days. **Data requests** is the log of them, the first due first; [the runbook](runbooks/data-requests.md) says how to answer each.

- **Write one down** the day it comes: what they ask, where they wrote from, and the day it came.
- **Find the account** it is about, by the whole of its number, email or id. It shows masked, with what stops it from being deleted: a business they are in, money in their wallet, an authority's request. It counts with the searches for people.
- **Answer them**, for a copy or a correction: Taskiem writes to them how to do it themselves, in Settings, and closes the request. Staff never make or see a copy. If the message does not go, the request stays open.
- **Write to its owner** begins three days in which they can stop it by using the account: anything they do while signed in, on a phone or in a browser, or write in chat counts at once.
- **Delete** it after that, with how you made sure it is them. It takes [two people](#two-people); an Owner who is [alone](#one-owner) waits a day more. Everything is checked again when it is done: if its person came back meanwhile, or something else stops it, nothing is deleted and Requests says why. Then the request is closed, and Taskiem tells whoever asked, where they wrote from.
- **Close** any other once they are answered: where they wrote from is hidden from then on.

In code: [`api/ops_data.go`](../api/ops_data.go), [`api/data_requests.go`](../api/data_requests.go), and the copy itself in [`api/data_copy.go`](../api/data_copy.go).

## Money alarms

What is wrong with money that only a person can put right. Three parts, each for who may deal with it:

- **To put right** (Finance): a business owed [a payment back](#payments-to-taskiem), money for a wallet with no owner, a closed account that may still hold money, a day whose [records do not agree](#records-check). Each says how much, when, what to look it up by and what to do ([the runbook](runbooks/money-alarms.md) has the steps), and stays until someone closes it saying how it was dealt with. Closing moves no money. The second and third can be [recorded or sent back](#money-to-send-back) from here.
- **Stuck payments** (Finance): one queue of the payments whose end nobody knows, people's and businesses', the oldest first. A business's are its withdrawals and automatic sweeps to its own bank, payments to people, suppliers' bills, purchases, and what a workflow of its own paid. Each shows the amount, the bank with the account's last four digits, and when; a business's names the business, a person's not whose it is; never who was paid or what for. **Ask** says what the payment company's records have and changes nothing (`payment.check`). Settling one with its answer takes [two people](#two-people); an Owner who is [alone](#one-owner) waits a day. The company is asked again when it is done, so what it says then decides. Only for money out of a Taskiem wallet, when iswallet's records do not say, may what someone there told us settle it: a business asks its own payment company itself ([the runbook](runbooks/stuck-withdrawals.md)). It is in the business's log, and its owners are told.
- **Jobs that move or count money** (Engineer): which run, which stopped, and why one cannot finish. One that stopped starts by itself once what stops it is put right.

In code: [`api/ops_money.go`](../api/ops_money.go), [`engine/moneywatch`](../engine/moneywatch/moneywatch.go), [`api/stuck_payments.go`](../api/stuck_payments.go).

### Money to send back

**Look it up**, on an alarm for a wallet with no owner or a closed account, asks Taskiem's records whose wallet it is and iswallet what is in it (`money.look`). It changes nothing. Then one of these:

- **Record it**: someone holds the wallet after all. Taskiem reads it back from iswallet and writes the payment into its holder's list. One person does it, it moves no money, and the alarm closes. It is in the holder's own log (`money.recorded`). If iswallet does not have the payment, the alarm stays.
- **Send it back to who paid it**: nobody holds the wallet. iswallet's records say which bank account it came from, or which Taskiem wallet; staff cannot choose another.
- **Send it to the person**: what is left in a closed account's wallet, to a bank account they give. The bank says whose it is, and it must be in the name the wallet was in. Payments from others that came in after it closed go back first.

Sending takes [two people](#two-people); an Owner who is [alone](#one-owner) waits a day. The bank's fee comes out of it. Each can go only once: after a lost answer, iswallet is asked what became of it first. The alarm says how it stands, cannot be closed while the money is on its way, and closes by itself when it arrives. If the bank refuses it, look it up and ask again. A [hold](#payouts-on-hold) makes it wait. One to a [frozen account](#freeze-a-bank-account), or out of a wallet that has its owner again, does not go. One that may have left before is only looked up then.

When iswallet's records do not say how it ended after a day, ask them, then say on the alarm what they told you (`money.returned`). That takes two people too: arrived closes the alarm, and not arrived lets it be sent again.

 The account number is sealed until then, and forgotten after ([decision 0086](decisions/0086-money-sent-back.md)).

In code: [`api/ops_returns.go`](../api/ops_returns.go).

## Records check

Every morning Taskiem compares yesterday with what the payment companies have, for Finance:

- **Every Taskiem wallet, against iswallet.** Each payment in and out that iswallet lists, against the wallet's own money log.
- **What businesses paid Taskiem, against Paystack.** Each payment that went through, by its reference. A payment on the same Paystack account whose reference is not Taskiem's is left out. Off while billing is.

It starts at 4 in the morning, Lagos time. Days of the last week it missed are looked at with it. Payments are paired by the company's own id, else by amount, the nearest in time; for Paystack only by reference. Both sides are read a day further each way, so a payment on either side of midnight is no difference. One that is still on its way is not either.

What came into a wallet and is not here is read back from iswallet first. What still differs is looked at once more two hours later. Then the day raises one [money alarm](#money-alarms), however many wallets differ. A wallet that could not be looked at is tried every hour for a day, and counts in the alarm if it never could.

**The page** has the last 14 days, each with what both sides have, and what to look into from the last 30: how much, which way, when, the company's id for it, and the business. A person's wallet is said to be a person's, not whose. **Look again** (a passkey; `money.records.check` in the record) checks one at once. Nothing here changes a record or moves money.

In code: [`api/ops_records.go`](../api/ops_records.go), [`engine/moneycheck`](../engine/moneycheck/moneycheck.go), [migration 02150](../engine/db/migrations/02150_records_check.sql), [decision 0087](decisions/0087-records-checked-every-day.md).

## Wallets

**The whole platform's** (everyone with platform health). A line each, marked **Look** when something is off:

- **iswallet**: every 5 minutes Taskiem asks it, with its own key, for something that costs nothing. 20 minutes without an answer is a [job that stopped](#background-jobs), which raises an alarm.
- **Money recorded**: how many payments into wallets in the last 24 hours, and in the 24 before. None after a day with ten or more is off.
- **iswallet's notices**: payments it never told Taskiem of, found by reading back.
- **Reading back**: whether the [look-back](schools.md#the-look-back) runs, and how many wallets it cannot read.
- **Payments out, stuck**: how many by kind, for Support to say "we know, it is being settled". Finance settles them in [Money alarms](#money-alarms).

**Businesses to look at** (Support, Finance; Home counts all but the last kind): the last withdrawal or automatic sweep failed; one was sent a day ago and the bank has not said; its payments cannot be read back; an hour after it was opened it still has no account number.

**One business's wallet** (Support, Finance), from its Money card: when it was opened, its tier, whether it has an account number and at which bank, or iswallet's code for why not; whether a bank account for withdrawals is given; when money goes there by itself; its last 20 withdrawals, each with its amount, time and how it ended; and what failed or stopped in 30 days by kind of error. Never its balance, who paid it, or an account number. Two things can be done, each with a reason and a passkey, and both are in its own log:

- **Ask iswallet for the number again** (`wallet.number.ask`). It asks under the same reference, so there is never a second number. `KYC_REQUIRED` means that iswallet needs something from the owner first.
- **Read back** 7, 30 or 90 days (`wallet.read_back`), when someone paid and the payment does not show. What iswallet lists and Taskiem has not recorded is recorded now, once, and counts towards invoices like any payment. It moves no money.

**A person's own wallet** (Finance), on [their account](#find-a-person): open, held or closed; when it was opened; its tier; whether it has an account number; how many withdrawals are on the way or failed. Never what it holds.

In code: [`api/ops_wallet.go`](../api/ops_wallet.go), [`engine/lookback`](../engine/lookback/lookback.go), [migration 02110](../engine/db/migrations/02110_ops_wallets.sql).

## Airtime and bills

Airtime, data, electricity and TV, bought from a business's wallet or a person's own ([how a purchase works](spec/bills-airtime.md)). Support and Finance see and use this.

**Find a purchase** by the 12 characters after Reference on its receipt, or by its address. The latest 10 of 30 days are also on a business's wallet page and on a person's account. Its page says what kind it was, the biller, the amount, when, and how it stands. Whose number or meter it was for, and a token, are never shown. Why it failed shows when the words are Taskiem's own; a biller's words are not repeated.

**Ask iswallet again** (`purchase.look`), with a reason and a passkey, asks by the key the purchase was sent under, so nothing is bought twice.

| iswallet says | What happens |
| --- | --- |
| It ended, and the purchase still waits | It goes on as if iswallet's own notice had come: the money log's line, the token kept, the buyer told. The notice coming later changes nothing |
| It ended, but the purchase stopped before anyone knew | Nothing. [Two people settle it](#money-alarms) in Money alarms |
| Delivered, with a token Taskiem does not have | The token is kept for the buyer |
| It ended, and Taskiem is working on it | Nothing. Look again in a minute |
| Something other than what Taskiem has | Nothing. The page says to tell an engineer |
| On its way, no record, or no answer | Nothing. Ask again later |

**Send the token again** (`purchase.token`), once a day for each purchase, to whoever bought it and nobody else. A member of a business gets a notice that opens the purchase, and the token in their chat if they linked one; a person gets it in their chat with Taskiem. If the buyer has left the business, its owner can read the token on the purchase in Payments.

**How billers do**, over a day and a week. Purchases stopped by the buyer's side (too little money, a limit, a number the biller does not know, a payout hold) are counted apart. A biller is failing, on Home too, when more than half of five or more others failed in a day.

**Orders and invoices paid from a wallet**, over 30 days: counted; paid an hour ago or more and not counted yet; on the way for over a day; and those the order or invoice could not take, which wait in the business's To match.

**Bills between linked businesses** ([linked businesses](spec/business-links.md)): how many were paid in 30 days, are on the way for over a day, have no known end, or were paid 3 days ago or more and not matched by the supplier. Those with no known end are settled in Money alarms like any payment.

## Rider pay

Businesses whose riders' pay or cash stands still, the longest first (Support, Finance):

- **Stopped**: a payout whose run ended without saying whether it was paid. Only the business can say so, with **Not paid** on its Riders' pay page, after a look at its bank.
- **May or may not have left**: its run waits for an answer. Finance settles it in [Money alarms](#money-alarms).
- **On the way for 3 days or more**: most wait for a yes in the business.
- **Cash held past the limit** the business set for its riders.

**Remind the business** tells those who look after its riders what is stopped or held, once a day at most. Staff never mark a payout or take cash in.

In code: [`api/ops_bills.go`](../api/ops_bills.go), [migration 02140](../engine/db/migrations/02140_ops_purchases.sql).

## Background jobs

What Taskiem does by itself, for every business, on one page: green while it goes on, red once it stopped. Everyone with platform health sees it; an Engineer and an Owner also see why.

- **Every job**, by group. A job that went on finished a round within its own time: 15 minutes for most, 20 hours for a daily one. Later than that it has **stopped**, and raises an alarm by email on a single server, or through Prometheus. The alarm goes by itself when the job runs again. A job that never ran here, because what it needs is not set up, is not listed.
- **To look at** has the stopped ones, with why, and those that go on but failed for some businesses in the last day. How many is said, never which.
- **Queues**: the steps of workflows that wait for a worker, how many workers there are, and the longest wait. After 10 minutes a queue is behind, and an alarm goes out.
- **Backups and clean-up**: when the server last backed up its keys, archive and settings; and whether old runs are archived and deleted in time. The database is backed up by its own provider: look there for its last good date.

**It was switched off on purpose** (an Engineer or an Owner; a reason and a passkey; `ops.job.off` in the record) silences one that stopped, until it runs again. It stops and starts nothing.

What to do about each: [the runbook](runbooks/background-jobs.md). In code: [`engine/jobwatch`](../engine/jobwatch/jobwatch.go) lists every job, [`api/ops_health.go`](../api/ops_health.go), [migration 02240](../engine/db/migrations/02240_background_jobs.sql).

## Message channels

WhatsApp, each texts provider, email, Telegram, Slack, email in and USSD, on one page: whether each works now, when it last answered, when a real message last went or came, and the money left with a texts provider. Everyone with platform health sees it; an Engineer and an Owner also see what a failing one answered.

- **Each is asked every two minutes**, sending nothing to anyone: WhatsApp and Telegram whether our key and number still work, a texts provider what is left, the mail server to sign in, Slack whether it answers, and the mail server that takes email in whether it greets. USSD's callers come to us, so it is only judged by them.
- **Real messages count too.** One the channel refuses for a reason of its own, such as an account not paid for, is a failure; a wrong number or someone who blocked us is not.
- **Down** is two failed checks in a row, or three messages refused in a row with none taken since. An alarm goes out by itself, and goes when it works again.
- **To look at** also has what will stop it: money running out, Meta's warning of the number, message templates refused or not submitted.
- A channel that was never set up is not listed.

**It was taken off on purpose** (an Engineer or an Owner; a reason and a passkey; `ops.channel.off` in the record) silences one that is no longer on the server, until it is set up again.

### Businesses' own WhatsApp numbers

Under the channels: each number a business connected itself, with what Meta says of it, asked every hour, how many of its templates are approved, and how many it sent this month.

**Switch this number off** is for one that is abused. One person does it, with a reason and a passkey, and it works at once (within 30 seconds everywhere). The business's messages then go from Taskiem's shared number, as they do for a business without its own; it can connect no number until this is lifted, nor can another business connect that one. Its owners and admins are told, without the reason, which they can read in their audit log. To stop the business as a whole, suspend it.

**Switch it on again** takes a second person ([Requests](#two-people)). In the record: `ops.whatsapp.stop`, `ops.whatsapp.start`.

What to do about each: [the runbook](runbooks/message-channels.md). In code: [`engine/channelwatch`](../engine/channelwatch/channelwatch.go), [`api/ops_channels.go`](../api/ops_channels.go), [migration 02250](../engine/db/migrations/02250_channel_health.sql).

## Who pays

Every business has a plan of Taskiem's, once Taskiem charges for them ([billing](billing.md)). The page counts them by how they stand, with what those that pay come to in a month before VAT, and lists them: which have not paid and since when, what they owe, and what comes next. An unpaid plan stops a business's automation after its grace, and its customers' orders 30 days after it fell due. A business inside another is on that one's plan and is not listed; a person's own money space has none. Support, Finance and Owners see it.

A trial, a plan given free, a change of plan and a limit are on [the business's own page](#plans-trials-and-limits).

## Invoices

What Taskiem asked businesses to pay. They are found by month, by how they stand, or by the whole number. **Not finished** is an invoice for a plan a business chose and did not pay for: nobody owes it, and it is dropped when the business chooses again.

- **Email it again** (Support, Finance): as a PDF, to the business's owners and the address it gave for bills. Not twice in 10 minutes. If the email server does not take it, nothing is recorded as sent.
- **Cancel it** (Finance): only an unpaid one. An invoice is never changed and never deleted. One that a business owes needs what follows: a **new invoice** for a plan, for the same time and with the same credit, which gives the business its full time to pay again; or its **plan ends**. Lines for extra use it should not pay for are unticked, and left out of the new one. Without one of these the plan would stay unpaid with nothing to pay. It waits while a charge to a saved card is unanswered. If a payment for a cancelled invoice still comes in, a [money alarm](#money-alarms) is raised.
- **Who they are from** (Finance): the registered name, address, tax number and email printed on each new invoice. Those already issued keep what they had. Until someone gives them, an invoice says only "Taskiem".

Each has a reason and a passkey, and is in the business's audit log as well; its owners are emailed when one is cancelled. Nobody sees a card, and the list has no address of a person. In code: [`engine/billing/office.go`](../engine/billing/office.go), [`api/ops_invoices.go`](../api/ops_invoices.go), [migration 02290](../engine/db/migrations/02290_staff_invoices.sql).

## Credit notes

An invoice that was paid does not change. What a business should not have paid is **given back** from its page: any of it, or one line, such as WhatsApp messages or AI beyond the plan (**With extra use** lists the invoices that have such lines). The amount is before VAT, and never more than the invoice, or the line, has left.

- **As credit** (Finance, alone): it comes off the business's next invoice, before that one's VAT. No money moves. It is refused for a plan that has ended, is set to end, or is free with no end: none of them gets a next invoice.
- **As money** ([two people](#two-people): Support or Finance ask, Finance or an Owner approves): the business gets a **credit note**, a PDF with a number of its own (`TKM-CN-2026-000001`) and the VAT, and the money goes back [as any refund does](#payments-to-taskiem). If it does not go, the payment is **To send back** again.

The plan goes on either way. The business sees its credit, its credit notes and its refunds on its Billing page, and the reason in its audit log. A credit note's number finds its invoice in the search. An invoice that is **not paid** gets no credit: cancel it for another.

In code: [`engine/billing/credit.go`](../engine/billing/credit.go), [`api/ops_credits.go`](../api/ops_credits.go), [migration 02310](../engine/db/migrations/02310_credit_notes.sql), [decision 0094](decisions/0094-credit-notes.md).

## Reminders

**Emails about plans** lists what Taskiem emailed about paying: its own reminders, the end of a trial or a plan, changes staff made, invoices and credit notes sent. It says to how many addresses each went, never which; **Reached nobody** are businesses with no owner who has an email address. Emails from before this was counted say nothing. An address that fails is tried again alone for two days, so nobody hears twice, and an email that has reached nobody yet is not listed until then. A reminder that is not true any more, such as of an invoice paid meanwhile, is not sent.

From a business's page, or its unpaid invoice, the page shows that business alone and **what a reminder would say now**: that an invoice is not paid (sent with it, and what stops when), that a trial ends, or that the plan has ended. Support and Finance send it with a reason and a passkey, once a day at most, Taskiem's own reminders counted. A business whose plan is in order gets none.

## Payments to Taskiem

**Payments to Taskiem** lists what businesses paid for their plans, what is to be sent back first. Find one by its reference (`tkm-…`, on the business's receipt from the payment company), its month or how it stands. A payment is owed back when:

- another payment had paid the invoice already, or it was cancelled: all of it;
- it brought another amount than the invoice asks for, or another currency: all of it;
- it brought more, and Finance **counted it as paid**: the rest.

Each raises a [money alarm](#money-alarms). A payment that paid its invoice, with nothing over, is not owed back, unless some of the invoice is [given back](#credit-notes).

**Sending it back takes two people.** Support or Finance ask, with how much and why; another in Finance, or an Owner, approves. It is never more than what is owed back of that payment, whatever went before. Then:

1. Taskiem asks the payment company to send it to the card or account it came from, **once**. When the answer is lost, Taskiem looks for the refund there and never asks again. One that cannot be found is **Not found**: someone looks on the company's dashboard and says here whether it went.
2. The owners are emailed, and see it on their Billing page. The alarm closes.
3. Taskiem asks after it every hour until the company says it is back. One that did not go is owed again, with a new alarm and the company's words for why.

What was not paid in naira, or cannot go through the company, is sent **by hand** (a transfer, or on its dashboard) and then written down here, by two people as well. Never write an account number in the reason.

In code: [`engine/billing/refund.go`](../engine/billing/refund.go), [`api/ops_refunds.go`](../api/ops_refunds.go), [migration 02300](../engine/db/migrations/02300_billing_refunds.sql), [decision 0093](decisions/0093-sending-payments-back.md).

## Month end

**Month end and VAT** is a month of what Taskiem invoiced and was paid, for Finance and Owners. It has:

- **Invoiced**, by the day an invoice was issued, and **Paid**, by the day it was paid: invoices, those cancelled, credit notes, and the VAT of each. Ask the accountant which of the two the VAT return goes by. An invoice for a plan a business chose and did not pay for is not counted. One cancelled in a later month is taken off in that month.
- **Money in and back**, by payment company and currency, before what the company keeps. A refund counts once it is known to have gone.
- **Files for the accountant** (CSV): each invoice and credit note with its extra use, credit, rate and VAT, by issued or by paid; and each payment and refund with its reference. They name businesses, and each download is in the record.

To close a month:

1. Look at what the page lists first: payments to send back, refunds on the way, and whether Taskiem's tax number is on its invoices.
2. Compare the money with the payment company's statement.
3. Close it with a note and a passkey. The figures you looked at are kept with your name; if they changed since you opened the page, it asks you to look again.

Closing stops nothing. If a figure is different later, the page says **Changed since**, and the month can be closed again; every closing is kept. Home counts the last three months that are over and not closed.

In code: [`api/ops_months.go`](../api/ops_months.go), [migration 02320](../engine/db/migrations/02320_finance_months.sql), [decision 0095](decisions/0095-closing-a-month.md).

## Message templates

WhatsApp takes a message to someone who has not written in 24 hours only as a [template](whatsapp.md#templates) that Meta approved. The page lists those of the shared number, with Meta's reason for each it refused or stopped. Everyone with platform health sees it. An Engineer or an Owner:

- **asks Meta now**, which Taskiem does by itself every hour;
- **submits** one that Meta does not have, or all of them (a reason and a passkey; `ops.template.submit`).

One that Meta has is changed in WhatsApp Manager. The words of the templates are in the code, never written here. A business's own number has its own templates, which the business submits in its Channels page.

## Stuck work

What Taskiem should have done by now for a business and has not: orders and forms not taken in, bills and orders not copied between businesses, refunds not sent back to linked businesses, files of deleted forms not deleted, webhooks that are lost, data tables, and businesses' own keys. Each has a count, how long the oldest has waited, whose it is, and the kind of what went wrong. What is in them is never shown. Everyone with platform health sees it.

- What waits because of us raises an alarm by itself. What is most often the business's own, such as a connection that ended, is only shown here.
- **It is tried again by itself.** An Engineer or an Owner can have it done now (a reason and a passkey; `ops.stuck.again` in the record, and `stuck.again` in the business's own audit log). Nothing in it is changed.
- **Could not be read** lists what was dropped, because the key it was sealed with did not open it. It cannot be got back: tell the business.

## Connected services

How the services that businesses connect answer, such as Paystack or Gmail: calls that were answered, refused, or got no answer, across every business and never whose. One that fails for more than one business raises an alarm. Counted from workflows' steps and from asking for news, for 7 days.

It also has **what the server runs on**: the key that seals every secret, the Xenibase key for data tables, and the model that hears voice notes, each with the day it ends, and an alarm a month before. Their values are never shown; what a failing one answered is for an Engineer or an Owner.

**Voice** has which languages are on, and which model listens.

What to do about each: [the runbook](runbooks/stuck-work.md). In code: [`engine/stuckwatch`](../engine/stuckwatch/stuckwatch.go), [`api/ops_stuck.go`](../api/ops_stuck.go), [migration 02260](../engine/db/migrations/02260_stuck_work.sql).

## Costs

**AI and message cost** is what Taskiem itself uses from others, month by month, for Finance, Engineers and Owners: AI by model, voice notes put into words, texts by provider and country, and WhatsApp templates by kind and country. Sign-in codes are also shown by the way they went (WhatsApp, text, Telegram) and the country, and AI by what it was for and by business. People's own spaces are one line together, never named. What was said is never here.

- **It is counted as each call leaves**, whichever part of Taskiem made it, a day (in Lagos) at a time (`platform_usage`), written down every 20 seconds. What a process counted in its last seconds is lost if it is killed. AI and businesses' texts from before this page are filled in from what was kept; the rest begins with it.
- **Prices are given here, not on the server.** Finance or an Owner says what a thing costs from a day on, in naira or dollars, with why and a passkey (`ops.price.set` in the record), and the naira rate of the dollar. What was used from that day on is counted at it; earlier months keep the price they had. A country can have its own price; the price for every country holds for the others. Take prices from the provider's list or bill: Taskiem does not know them, and says **no price yet** rather than guess. Home counts what was used this month and has no full price.
- **It is an estimate.** Calls that failed, email, monthly fees and a business's own WhatsApp number (Meta bills the business) are not in it. A provider may round differently.

In code: [`engine/costs`](../engine/costs/costs.go), [`api/ops_costs.go`](../api/ops_costs.go), [migration 02270](../engine/db/migrations/02270_costs.sql).

## Emergency switches

For when something is badly wrong for everyone: an Engineer or an Owner stops one thing, with a reason and a passkey, and every part of Taskiem follows within about five seconds ([decision 0091](decisions/0091-emergency-switches.md)). Home counts what is off until it is on again, and those who can switch it back are emailed. **Businesses are not written to**: say it on the status page.

| Switch | Off | While it is off |
| --- | --- | --- |
| New accounts | One person, at once | Nobody signs up by any way: a form, a phone number, a chat, a field agent. Who has an account signs in as before, and may start another business; those a business invites can still join it |
| Publishing | One person, at once | No workflow is published or moved to another environment, and no page or storefront is published. What is live goes on as it is, and drafts are saved. A change to how a live storefront takes orders, bookings or quotes publishes it, so it is refused; the storefront can still be closed, and a workflow turned off. Results of a school and pages rebuilt by themselves are not stopped |
| AI | One person, at once | No model is asked, and no voice note is put into words. Chat reads messages by its word lists. Workflow steps that ask AI wait |
| One connected service | [Two people](#two-people) | Taskiem asks it nothing for any business: workflow steps, look-ups, checks and reading back missed events. Steps that use it wait |

Any of them comes back on with [two people](#two-people); an Owner who is [alone](#one-owner) does all of it at once. Payments out have [holds of their own](#payouts-on-hold).

- **A step that waits** looks again every minute and goes on once it is on, for a day at most; then it fails, saying the service was paused. No try of it is spent.
- **A payment does not wait.** Its step fails at once, so that it is not sent later, when nobody expects it. One that may have left before the switch is neither failed nor sent again until the service can be asked.
- **What the service tells Taskiem is still taken in**, such as a payment that came in. What is asked for instead of told is read from where it stopped, once it is on.
- **What it does not stop:** a workflow's plain web request to the same address, keeping connections signed in, and Taskiem's own messages (WhatsApp, texts, email). Pausing iswallet also makes the [records check](#records-check) say that it could not look.

In code: [`engine/switches`](../engine/switches/switches.go), [`api/ops_switches.go`](../api/ops_switches.go), [migration 02280](../engine/db/migrations/02280_switches.sql).

## Growth

For Content, Support and Owners. The hourly count that [Home](#home) reads keeps one row for each business: the days it did anything, the parts it used, when its trial began and when it first paid. No amounts, and nothing of what it did.

- **From trial to paid**: businesses by the month their trial began (Lagos), for 12 months, and how many have paid Taskiem since, even once. The share is of those whose trial is over. One that was given its plan free, or is still on trial, is said apart; one that closed is still counted. A payment sent back later still counts as one.
- **Parts of Taskiem in use**: of the businesses with a part on, those that used it in the last 30 days, against 30 days before. The shop is used when a customer orders or asks on it; orders, when the business answers one; stock, on a sale or a change of stock; money, on an invoice or money recorded; linked businesses, on a message or an order between two; schools, on a receipt, a score or a change to a student; e-commerce, when an order reaches the desk.
- **Going quiet**: active businesses that did something on 3 days or more of the last 62, and nothing in the last 14. Workflows that run by themselves count as use; customers' orders do not, so one that answers nobody is here. With nothing in all 62 days it is gone, and leaves the list. Those who can see a business see which ones, those that were used most first, and whether each has an open case. Content sees how many. White-label partners' businesses are the partner's to ask, and are left out.

A school on holiday, or a trade with a season, goes quiet and comes back.

In code: [`engine/totals`](../engine/totals/activity.go), [`api/ops_growth.go`](../api/ops_growth.go), [migration 02340](../engine/db/migrations/02340_growth.sql).

## Announcements

For telling every business something: a new price, a planned stop, a new part of the app. Someone in Content or an Owner writes a title (60 characters) and what to say (400), with a link if there is a page to read, who sees it, and its first and last day in Lagos. The page shows how it will look. A [second person](#two-people) reads the same and says yes; an Owner who is [alone](#one-owner) posts it at once ([decision 0096](decisions/0096-announcements.md)).

- **Who sees it:** owners and admins of businesses; everyone who works in a business; or everyone with an account, on their own side too. A white-label partner's businesses never do.
- **Where:** at the top of every page of the web app, and as one line over the phone app's bottom bar, which opens it. Each person closes it once, for all their devices. A tab left open looks again every ten minutes, and the phone app when it is come back to.
- **One shows at a time**, for at most 60 days. To put another in its place, take the first down.
- **One person takes it down at once**, with a reason; Content and Owners are emailed. It cannot be changed: write it again.
- **How many it reached** is the active businesses where someone it is for was shown it, of all of them, with how many people were and how many closed it. Someone who only uses Taskiem in WhatsApp is never shown it, nor someone whose role opens only the gate or the order desk in the phone app.

In code: [`api/announcements.go`](../api/announcements.go), [migration 02330](../engine/db/migrations/02330_announcements.sql). The app reads it at `GET /v1/me/announcement`.

## Translations

What Taskiem says in Pidgin, Yoruba, Hausa and Igbo was written as drafts. The page shows how much of each a native speaker has reviewed, and the review goes out and comes back as a sheet ([decision 0097](decisions/0097-content-set-in-the-console.md)).

1. **Download** what is left, or everything. Each row has where it is sent, the English, and what Taskiem says now.
2. The reviewer fills it in Excel or Google Sheets: **yes** where it is right, better words where it is not. What they did not check stays empty, so a language can be done in parts, by more than one person.
3. **Load it.** The page first says what the sheet would do, and which rows cannot be used and why: a `{placeholder}` or a `*command*` lost, a button over 20 letters, an SMS that no longer fits, a word that already means something else (the lists are looked at as they would all stand with this sheet used, so a word moves when both its lists are in it), or a text or its English that changed since the sheet was downloaded. The good rows can be loaded without them. Name the native speaker who checked it.

It is used within a minute, everywhere. When the English of a text changes in a later release, its reviewed words are set aside, and it is listed as changed until it is checked again. The server's log names every checked text it left out, and why. **Take it back** puts back what was said before that sheet.

Turning a language on for every business is still a setting of the server (`TASKIEM_LANGUAGES`); a business turns one on for itself. The words voice listens for have [a sheet of their own](languages.md).

In code: [`api/ops_translations.go`](../api/ops_translations.go), [`engine/content`](../engine/content), [`engine/lang/review.go`](../engine/lang/review.go), [migration 02350](../engine/db/migrations/02350_content.sql).

## Ready workflows

The [templates](templates.md) a business starts from: how many businesses and workflows use each, how many are live, how many were made in 30 days, and how many of the live ones' runs failed in 7 days. Counts only, never whose. A run can fail through the business's own doing, so one business failing says little; many do.

**Take one down** when it is broken, with a reason: nobody can start from it, or save a draft the assistant made from it, on the web or in a chat, and the assistant stops suggesting it, within a minute. Workflows made from it go on: if they do harm too, [suspend the business](#one-business) or [switch the connector off](#emergency-switches). One person does either, and **Offer it again** puts it back.

In code: [`api/ops_workflow_templates.go`](../api/ops_workflow_templates.go), `Hide` in [`templates`](../templates/templates.go).

## Terms and privacy

What people agree to when they join. An Owner pastes the lawyer's text (Markdown) with the day it starts, two days from now or later, and sees the page as it will be. A [second Owner](#two-people) reads the same page and says yes. An Owner who is [alone](#one-owner) waits 24 hours, since people agree to it and that cannot be undone.

- **A text and its day are published together.** The day is the version: the words of a version never change.
- **From its day** it is at `/terms` or `/privacy`, with every earlier version. HTML in it is left out, and so is a link that runs something.
- **People are asked for it** once both the terms and the privacy notice are in force here: when they join, and once each if they are here already, on the web, in the phone app and in chat, also when only one of the two changed ([the terms](onboarding.md#the-terms)). Before that, `/privacy` is the notice that comes with the web app, and people are asked for what the server was set up with.
- **Before its day**, one Owner can take it back. After it, publish another.
- The page shows how many people agreed to each version.

In code: [`api/legal.go`](../api/legal.go), [migration 02350](../engine/db/migrations/02350_content.sql).

## Public holidays

Payment companies pay nothing out on a public holiday, so a payout is not called late for one, and Taskiem's support is closed. Those with a fixed date, Easter's two, and the working day given for one that falls on a weekend are worked out every year. **Finance adds the rest**, such as Eid, when the government announces them: the day and its name, with a passkey. A day added by mistake is taken off with a reason.

- A day up to two weeks ago can still be added, for one announced late.
- Every process uses the list within a minute. Days in `TASKIEM_PUBLIC_HOLIDAYS` on the server count too, and are changed there.
- A support case that is open already keeps the time its person was told.

In code: [`engine/holidays`](../engine/holidays/holidays.go), [`api/ops_holidays.go`](../api/ops_holidays.go), [migration 02360](../engine/db/migrations/02360_holidays_app_versions.sql).

## Payouts and terminals

Taskiem asks each business's payment company what it paid out, and for the sales of each POS terminal ([reconciliation](money-log.md)). Finance sees where that has failed three times in a row: whose it is, which company, since when, and what kind of fault. Never an amount, a terminal's number or what the company answered. Home counts them. The business sees the same on its own Money page; most are put right by its owner connecting the company again.

A table shows each payment company with how many connections are read and how many fail: many failing at once is the company's fault, not the businesses'.

In code: [`api/ops_payout_reads.go`](../api/ops_payout_reads.go).

## App versions

How many phones used the app, signed in, in the last 30 days, by the version they run and by Android or iPhone. Never whose. An app from before it said which version it is counts as "Not known".

Below **the lowest version served**, the app says "Update Taskiem" and does nothing else. It asks when it is opened, and when it is come back to after ten minutes or more, so an app left open hears of it too. "Update Taskiem" asks again on **Try again** and every time the app is come back to, and goes away once the version is served. Engineers and Owners change it:

- **Raising it takes [two people](#two-people)**, who both read how many phones would have to update. It can be raised only to a version that a phone of every kind in use already runs, which shows that it is in the stores. An Owner who is [alone](#one-owner) does it at once.
- **Lowering it takes one**, at once: people are let back in.

Until staff set one here, `TASKIEM_APP_MIN_VERSION` on the server is the lowest; after, the console's stands ([decision 0098](decisions/0098-the-lowest-app-version.md)).

In code: [`api/ops_app_versions.go`](../api/ops_app_versions.go), [`api/devices.go`](../api/devices.go).

## Partners

A partner puts Taskiem in an app of its own, for businesses of its own ([embedding](embedding.md)). An Owner sees each with how many businesses are under it, how much they run against its limits, and its apps: where each is shown, how many people use it, and when one last signed in. Never who they are, nor what a workflow holds.

- **Making a business a partner, or changing what it may do, takes [two people](#two-people)**, who both read what it has and what it would have: the most businesses under it, the most runs a day and a month for all of them together, and two extras (leaving out Taskiem's name; its own web address). Empty means its plan's limit, or none. Only an active business of its own can be one, not a person's space or one under another partner. If it changed meanwhile, the request no longer fits and is asked again.
- **Switching a partner off takes one Owner, at once.** Its partner API and its apps stop for everyone. The businesses under it keep what they have, their own workflows run on, and the partner's limits still hold for them; suspend one on its own page to stop it. What its server is told about them waits, and is sent once it is on again. Switched on again, it gets back what it had unless the request changes it.
- **Switching off one app** stops only that app. The partner sees why, and cannot switch it on: two people do. It then has the status its partner last gave it. A partner can still make another app: to stop that, switch the partner off.
- The business's owners are told each time, with the reason, and its audit log keeps it.

In code: [`api/ops_partners.go`](../api/ops_partners.go), [migration 02370](../engine/db/migrations/02370_partners_website.sql), [decision 0099](decisions/0099-partners-and-website-in-the-console.md).

## Moderation figures

For 7, 30 or 90 days, for each review queue: how many came, how many were decided and how, how long half of them and 9 in 10 took, how many were decided within 4 working hours (support's hours, so nights, Sundays and public holidays do not count), and what waits now. Then how many each reviewer decided, what the automatic checks said, and how many people were warned, limited or suspended. Only an Owner sees them: they are about how staff work.

- What Taskiem decided by itself is counted apart and is in nobody's times.
- One that came before the period and was decided in it counts as decided, not as came. A page changed again while it waits keeps the time it first came.
- **A photo has no time of decision**, so photos are only counted.
- What is deleted leaves the figures: held messages after 90 days, and the reports of a closed business.

In code: [`api/ops_moderation_figures.go`](../api/ops_moderation_figures.go).

## Waiting list and messages

Taskiem's website has two forms, and both are Taskiem's own: its business account keeps them in its tables `waiting_list` and `website_messages` ([the website](../website/site/README.md)). Content staff read them here without signing in to that business, write back by email or WhatsApp, and say what they did. There is no other feedback form: people who use Taskiem write to support, which is [a case](#support-cases).

- **Which business is Taskiem's** is the one that proved a website listed in `TASKIEM_OWN_SITES` ([embed sites](embed-sites.md)). Nothing else names it, so no other business's table can ever be read here. Until then, or without the table, the page says what is missing.
- A row marked as followed up leaves "To follow up", with who did it, when and what they wrote. The mark is kept by the console; the row in the table is not changed. A row deleted there is gone from here.
- The record of the mark holds the row's number and what was written about it, never what the person sent.

In code: [`api/ops_website.go`](../api/ops_website.go).

## Payouts on hold

Finance or an Owner stops payments out **at once**, alone, with a reason and a passkey: a business's, on its wallet page; a person's, on their account under "Their own wallet"; or **everyone's**, on Wallets. Turning them back on takes [two people](#two-people); an Owner who is [alone](#one-owner) does it at once. Wallets lists the holds that stand and the last ones that ended, Home counts them until they are off, and Support sees them all but a person's ([decision 0085](decisions/0085-payments-out-on-hold.md)).

Two kinds:

- **Only from Taskiem wallets.** Withdrawals, automatic sweeps, payments to people and suppliers, purchases, and transfers between wallets.
- **All**: also what goes through a payment company of a business's own (Paystack, Moniepoint and the others), refunds to its customers included.

While a hold stands:

- **Nothing new is sent**, whoever or whatever starts it: a person, a schedule, a workflow, a chat. What is started by hand is refused in plain words before anyone is asked to approve it. A run that reaches its payment fails there, saying so; it is not sent by itself later, so whoever wants it sends it again.
- **Money going back to a linked business** for an order that was cancelled or came short waits, and goes by itself once the hold is off.
- **A payroll in Payrolla** cannot be locked, paid now or sent again from Taskiem, under a hold on all payments. One locked before still pays on its date: only Payrolla can stop it.
- **A payment sent before the hold goes on**, and its end is recorded. One that may or may not have left is only asked after, and never sent again until the hold is off.
- **Money that comes in is recorded**, invoices are matched and orders move on. That is the difference from [suspending](governance.md#suspended-tenants), which refuses the messages that say money came.

A business's owners are told when its payments stop and when they are back on, without the reason; the reason is in its own audit log. A person is told in the app and their own chats. Their wallet page says so meanwhile. Nobody is written to about everyone's: open an incident on the status page.

What a hold cannot stop: a payment made in the payment company's own dashboard, and one a business's workflow makes with a plain web request or a program of its own, which Taskiem cannot tell from any other.

### Freeze a bank account

When money went to a thief's account, or an account was taken over, Support, Finance or an Owner **freezes the bank account** at once, alone, with a reason and a passkey. From then on Taskiem pays nothing to it, for anyone. Unfreezing it is for Finance and Owners, and takes [two people](#two-people).

- **By its number**, on Wallets, when someone reports it.
- **From the page of whose it is**: a person's account, or a business's wallet page, when it may be a thief who saved it there. Staff do not see the number, only its last four digits, as everywhere. For a business it is the account its withdrawals go to, else its own on its invoices.

Every payment step asks right before it sends, a list of payments too: one frozen account in a list stops the whole list, so nothing is half paid. The run fails saying a frozen account is why; nothing is sent later by itself. A payment sent before goes on: ask the bank to hold it. The number counts at every bank, as payment companies call the same bank by different codes. Those whose page it was frozen from are told, without the reason, which a business reads in its own log; one frozen by its number has nobody to tell.

It is kept as a hash of its number, under a key the database does not have (`TASKIEM_MESSAGE_HASH_KEY`; without it accounts cannot be frozen). What it cannot stop is what a hold cannot, a payment to a recipient saved at the payment company before and named only by its id there, and a card refund.

In code: [`api/ops_frozen.go`](../api/ops_frozen.go), [`engine/payouts/accounts.go`](../engine/payouts/accounts.go), [migration 02190](../engine/db/migrations/02190_frozen_accounts.sql).

Holds, in code: [`api/ops_holds.go`](../api/ops_holds.go), [`engine/payouts`](../engine/payouts/payouts.go), [migration 02120](../engine/db/migrations/02120_payout_holds.sql).

## Plans, trials and limits

**Change its plan or limits**, on a business's page, does what the person's role allows. Each change has a reason, is recorded in the platform's audit chain and the business's own with what it was before, and asks for the passkey. None of them charges anyone. The owners are emailed about a trial or a plan.

| Change | What happens |
| --- | --- |
| Extend its trial | 1 to 14 more days, 14 in all however many times. A trial that ended with nothing ever paid starts again for those days, and its unpaid invoice is dropped |
| Give it a plan free | Until the end of a day at most a year away, not before what it has paid for runs out, nor before its trial ends. An unpaid invoice is dropped, and credit it had used comes back. After it, the business goes back to the plan it had chosen and is billed for that one; to a plan it had free with no end, still free; or, if it had cancelled, it ends. Only a business that never had a plan is billed for the one it was given |
| Change its plan | At once on a trial, else from its next invoice. Refused while the business uses more than the plan allows, with what to remove; while its plan is unpaid; and once its owner has cancelled. Choosing the plan it is on undoes a change that waits. For a business on a plan given free, this sets what it pays for after it |
| Raise a limit | Until the end of a day. Then it goes back by itself, within a minute or so, to what it was: the business's own limit if it had one, else its plan's |

**How much one person may raise:** at most twice what the business has without the raise, for at most 31 days. More, longer (a year at most) or no limit at all takes [two people](#two-people). Raising it again never counts from the raised number, and a smaller raise never replaces a bigger one: end that first. Container steps at once and the two bursts cannot be raised to no limit, as 0 is a small default there.

A raise also ends when the plan allows as much (a business that moves up is not held to it; the raise does not come back if it moves down again), when `taskiem tenants limits --set` or its partner sets that limit for good, and when someone who may raise it ends it early. What is raised now, until when, why and by whom is on the page under **Limits**. A raised limit does not count when a smaller plan is checked. AI used within a raised budget is not billed as overage. A trial is not extended, nor a plan given, while a saved card is being charged; a bank transfer already sent for a dropped invoice raises a [money alarm](runbooks/money-alarms.md) for a refund. A sub-tenant is never raised above its partner, and has no plan of its own.

The same from the CLI, for good and without a date: `taskiem billing grant` ([billing](billing.md)) and `taskiem tenants limits` ([plan limits](operations.md#plan-limits)).

## Totals

Taskiem's own figures are saved a row for each day (`platform_totals`), so a page about the whole platform never reads a business's tables. The scheduler counts every hour ([`engine/totals`](../engine/totals/totals.go)): it reads each business in that business's own scope, as its own pages do, and writes only the sums.

- **What happened on a day**: new businesses, businesses that did anything with any part of Taskiem (customers' orders alone do not count), new people, sales and orders (as a business's own briefing counts them: `engine/sales`), workflow runs and how many failed, AI tokens, what businesses paid Taskiem (VAT included), and money in and out of Taskiem wallets, with people's own money spaces apart.
- **What there was**: businesses, suspended ones, those that did anything in 30 days, open shops, people, money spaces, and businesses by plan, subscription and part of Taskiem.

A day is a day in Lagos, except that runs are by UTC day, as plans count them. Each round counts the last 62 days again, so an order cancelled later comes off its day, and days the job was down fill in. Failed runs are the exception: they are counted for today and yesterday only. What there was cannot be counted afterwards: it starts the day this first ran, and a day the job was down has none. A business that has closed since is still in the days it traded. One that could not be read is tried once more, then left out, and the day says how many were (`missed`); the scheduler's log names them. A round that missed more than the one before does not replace its figures until they are a day old.

Taskiem's own workspaces are not businesses: the field agents' and the one the [canary](reliability.md#synthetic-canary) probes are left out. Of people's own money spaces only the wallet is counted, not workflow runs or AI tokens.

## The platform audit chain

Every operator action is appended to the platform audit chain: sign-ins and sign-outs, enrolments, refused single sign-ons, reviews, revocations, publisher changes, status declarations and updates, tenant views, exports, and the CLI's account changes, each in the same transaction as the change it records. Every other page an operator reads (the tenant list, one part of a business and each look inside one, a storefront's photos, submissions, reports) is recorded as `ops.view` with its path before it is answered, and is not served if it cannot be recorded. It is the same hash chain as an organisation's ([audit anchoring](compliance.md#audit-chain-anchoring)), under the reserved chain id `ffffffff-ffff-ffff-ffff-ffffffffffff`, which no tenant can have (a check on `tenants`). The anchoring job signs its head and writes it outside the database with every tenant's (`anchors/ffffffff-ffff-ffff-ffff-ffffffffffff.jsonl`), so the platform chain is as tamper-evident as theirs.

Catalogue decisions are also recorded in the publisher's own chain, as the CLI records them (`reviewer:<email>`), so a publisher sees who reviewed its connector.

Download the chain from **Platform audit** (`GET /v1/ops/audit/export`) and check it offline:

```sh
taskiem audit verify audit-platform.jsonl
taskiem audit verify --anchors anchors/ffffffff-ffff-ffff-ffff-ffffffffffff.jsonl --key <anchor public key> audit-platform.jsonl
```

## Automation: status tokens

Scripts keep using the status admin API with operator tokens (`TASKIEM_STATUS_TOKENS`, [reliability](reliability.md#status-page)): a token is a bearer credential for incidents only, kept as its SHA-256, and is not accepted by the console. The console does not replace them; an operator session is for a person at a browser.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `TASKIEM_OPS_CONSOLE` | `true` | Serve the console's API (`/v1/ops`); `false` answers 404 there |
| `TASKIEM_OPS_SESSION_TTL` | `4h` | How long an operator session lasts (5m to 8h) |
| `TASKIEM_OPS_OIDC_ISSUER` | — | The one OpenID Connect issuer operators may sign in with (https); unset is passkeys only |
| `TASKIEM_OPS_OIDC_CLIENT_ID`, `TASKIEM_OPS_OIDC_CLIENT_SECRET` | — | The console's client at that issuer; register the redirect URI `https://<public URL>/v1/ops/auth/sso/callback` |
| `TASKIEM_OPS_OIDC_NAME` | `single sign-on` | The sign-in button's label |
| `TASKIEM_GRAFANA_URL` | — | The https address of your dashboards, linked to from [Background jobs](#background-jobs) |

Passkeys need `TASKIEM_PUBLIC_URL` (the relying party), as for organisations. The console's API is not in the public API reference: it is for a deployment's own operators, not integrators.

On a shared deployment, consider allowing `/ops` and `/v1/ops` only from your operators' network at the load balancer; the console's controls do not depend on it.
