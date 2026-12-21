# 0058 — Chat as a way in: signing up and connecting from WhatsApp, Telegram and Slack, beside the web

Date: 2026-10-29 · Status: **Accepted** (built 29 October 2026) · Plan: [chat as the way in](../spec/chat-way-in.md)

## Context

A person gets a Taskiem account in two ways today: the web form ([onboarding](../onboarding.md), [0022](0022-self-serve-onboarding.md)), which needs an email and a laptop or a patient phone browser, and a field agent who sits with the owner ([agents](../agents.md)). WhatsApp and Telegram are full clients of the platform ([WhatsApp](../whatsapp.md), [0035](0035-telegram-channel.md)), but only for a person who signed up on the web and linked their chat; a stranger who writes to the number or the bot is told to go to the web. Building in chat now goes all the way to publishing (N6), except where a workflow needs a service connected: then chat sends a link to the web's Connections page, behind a web sign-in.

The chat-first strategy ([gaps 1 and 2](../strategy/chat-first-nigeria.md#32-three-product-gaps-that-keep-the-chat-from-being-chat-first)) and the POS plan ([§5](../strategy/pos-terminals.md#5-what-this-does-not-do-yet-and-what-comes-next)) name signing up from WhatsApp and connecting from chat as the two milestones ahead of the pilot: a trader should never need a laptop.

The pieces exist. The field agent's sign-up already makes a business and an owner with no password from a proven WhatsApp number or Telegram contact; the conversation is one for every channel (`converse`); the guided connect form reads every key's help and checks from the manifest (N2); OAuth connections run through Taskiem's own apps (0034, 0051); WhatsApp forms (Flows) are encrypted to Taskiem. Slack is a third chat channel for approvals only ([0051](0051-platform-apps.md), K2): its bot sends but does not converse.

The founder asked for this way in on WhatsApp, the same on Telegram, the web's way in kept beside it, and Slack considered.

## Decision

1. **Chat is a way in, beside the web.** A person can sign up from Taskiem's shared WhatsApp number, its Telegram bot, and (by adding Taskiem's Slack app) Slack. The web form, linking a chat after it, and field agents stay as they are. One account model serves all: a chat-born person has an ordinary account, with no password and a placeholder sign-in name until they add an email, and can use the web, WhatsApp, Telegram and Slack in the same businesses.
2. **The channel proves who is writing; nothing else joins accounts.** A WhatsApp number, a Telegram account with its own shared contact (required to sign up there), or a Slack user in the installing workspace. An existing account is linked to a chat only with the existing proofs (the code, the Telegram link) or a one-time link sent to the account's email; a number alone joins only a chat-born account, whose only proof it is. A chat-born account's number stays its only credential until it adds an email, so phone numbers being reissued is met with a chat PIN set from the chat and a dormancy rule: a binding silent for 90 days, however it was made (the web's linking included), re-proves itself before it acts again, and is sent nothing that carries the business's data meanwhile. An email Slack holds is not taken as confirmed and never merges accounts. A proven channel counts in place of a confirmed email for the holds that protect others (inviting members, API keys), not for sending email for the business.
3. **Consent is explicit and recorded.** Nothing is made before the person replies **Yes** to the terms and privacy notice; which versions they accepted, when and in which channel is recorded for every way in, the web form and joining by invitation included; accounts from before are asked once.
4. **Secrets are never typed into a chat message.** A key is typed in a secure form: the WhatsApp Flow (encrypted to Taskiem), a Telegram Mini App (a Taskiem page opened inside Telegram, its user checked from Telegram's signed `initData`), or Taskiem's connect page. A key sent as a message is masked before it is kept and the person told to replace it.
5. **A connect link needs no web sign-in, for one connection only.** Chat sends a one-time link (15 minutes, spent when the connection is made) for one service, one business and one person; it starts OAuth with 0034's checks unchanged, or shows the guided key form; it needs `secret.manage` when opened; the chat says what was connected.
6. **Only shared channels sign people up.** A stranger on a business's own WhatsApp number is its customer and gets its public menu or updates; messages from people outside a business (updates, invoices, riders, suppliers) are handled before any sign-up offer.
7. **Channels ship together.** Each capability of this way in is built once, behind the one conversation, and ships on WhatsApp and Telegram at once. Slack follows where its model allows: a Slack business is a workspace, installed through **Add to Slack**; its members join by the owner's say, never by being in the workspace.
8. **Off by default, with limits.** Chat sign-up is offered per channel only where the operator turns it on, within limits per identity, per hour and per country, with every outcome counted by its way in.

## Alternatives considered

| Alternative | Why not |
|---|---|
| Keep sign-up on the web and only link chat afterwards (today) | Kept, but not enough: the traders Taskiem is for live on a phone, and the strategy's go-to-market starts in chat |
| A web sign-up link sent in chat | Still a web form and an email to confirm, the step that loses phone-only owners |
| Ask for keys as chat messages and delete them | Chat apps keep messages on their servers and on both phones; a bot cannot reliably delete a person's message; a key would sit in Taskiem's conversation records |
| Accounts keyed by phone number alone, with no consent step | No record of agreement to the terms, which the NDPA and the plans need |
| Join an existing account when the email from Slack (or typed in chat) matches | Whoever controls a workspace or types an address would take over that account |
| A Telegram bot or Slack app per business | Each needs setup at the provider that only a developer can do; the shared bot and app serve every business, as WhatsApp's shared number does |
| Sign-up on businesses' own WhatsApp numbers | Strangers there are the business's customers; offering them Taskiem accounts would be the business's number advertising Taskiem |

## Consequences

- A shared sign-up function, lifted from the field agent's, makes the person, the business and the binding for every way in; `tenant_onboarding.source` gains `whatsapp`, `telegram` and `slack`, and `taskiem_signups_total` a `source` label.
- The chat PIN can be set from the chat by a chat-born person (today it needs a passkey or authenticator), and bindings have a dormant state (`TASKIEM_BINDING_DORMANT_DAYS`).
- A Slack conversation is keyed by workspace and user with a current business and `switch`, since a workspace may hold several businesses; a platform-level Slack install record holds the sealed bot token until the business is made, for a day at most.
- New records: `terms_acceptances` (a person's), `chat_signups` (a person's state before there is a business, 30 minutes), connect links (a tenant's, one-time), Slack contacts, a platform-level Slack install request.
- New surfaces: the `taskiem_connect` Flow and the `taskiem_invite` template (WhatsApp); a Mini App page served by Taskiem (Telegram), which also gives Telegram forms for inputs and rows; `/channels/slack/events` for Taskiem's Slack app; the connect page `/c/<token>`.
- Configuration: `TASKIEM_CHAT_SIGNUP` (channels), `TASKIEM_CHAT_SIGNUP_PER_HOUR`, `TASKIEM_CHAT_SIGNUP_COUNTRIES`, `TASKIEM_BINDING_DORMANT_DAYS`, `TASKIEM_TERMS_VERSION`, `TASKIEM_PRIVACY_VERSION`.
- People: the terms and privacy texts, publishing the Flow and approving the template, the Slack app's events URL, Messages tab and `files:read` ([plan §13](../spec/chat-way-in.md#13-c0-people-and-decisions)).

## As built

Built in six milestones on one branch (the plan's §6.7, §7.5, §8.1, §9.1, §10.6 and §11.1 say what each became). Where the build differs from the decision above:

- **A key sent as a message is dropped, not masked and kept**: the guard reads it before anything stores the message, so there is nothing to mask, and the person is told to replace it (decision point 4).
- **Telegram's Mini App is the connect form only.** A run's inputs and a table's row are still asked one at a time on Telegram, and the chat PIN is set in WhatsApp's form; on Telegram a resting chat is woken from the web.
- **A Telegram sign-up with the number of an account that has an email** gets the email link; the separate Telegram-only account the plan allowed there is not offered, so every chat-born owner keeps a proven number.
- **Slack.** Add to Slack with no business seals the bot token with the platform's KMS key (`Vault.SealPlatform`) for its day; a workspace already a business's has every connection renewed with the new token, and a separate business is made only on the installer's choice. Members join by an owner's invitation or by asking (approved as Viewer or Operator from chat; other roles from the web). Slack modals for forms and files in the DM are not built.
- **The model** routes a stranger's free text to sign-up and nothing else, on the platform's account; members' routing gained connect and plan.
- **Not built:** the account a sign-in connected as, in the chat's "connected" message.

## Amendment, 2026-12-11: a connect link is used only by the person who asked

Point 5 said a connect link needs no web sign-in. A security review (finding GAP-6) showed what that allows. Anyone who sees a live link can attach their own account at the provider to the business, so its money or data goes to them. And a member can send a link to someone outside the business, on Taskiem's real address, to collect that person's key.

Point 5 now reads: **a connect link is for one connection, and only the person who asked can use it.** The key form and the start of a provider's consent are taken only from that person's own Taskiem session (`401` with `sign_in` otherwise). The page asks them to sign in first; an owner whose chat is their only way in signs in with a code sent to that chat. Telegram's key form is unchanged: the Mini App's signed `initData` already says who opened it. A provider's consent started from Telegram needs the session too, since it opens in a browser.

The rest of point 5 stands: one service, one business, one person, 15 minutes, spent when the connection is made.

## Amendment, 2026-12-11: account commands on a business's own number, to be revisited

A business can connect its own WhatsApp number on its own Meta app ([own numbers](../whatsapp.md#own-numbers)). On that number its members can still send the account commands (`sign in`, `password`, `sign out everywhere`) and set and use their PIN, as on Taskiem's shared number.

**The risk** (security review of 11 December 2026, findings CHAN-1, CHAN-2 and CHAN-6). Whoever holds the business's own Meta app holds its app secret, its webhook and its Flows key. They can:

- capture a member's sign-in link or password link sent to that number, and so enter the member's whole account, not only that business (CHAN-1);
- read a member's PIN, typed in a form on that app (CHAN-2);
- forge messages from a member's number, and so approve as them, get round second-person rules inside that business, and write the audit trail in their name (CHAN-6).

**What was decided.** On 11 December 2026 the founder chose to leave this as it is for now. No business has its own number live with real members yet.

**The two options on the table:**

- **A.** Account commands and the PIN work only on Taskiem's own number. A business's own number carries the business's work and nothing of the person's account.
- **B.** A sign-in from a business's own number makes a session for that business only, and the PIN used there is a separate PIN for that business.

**This must be revisited before the first business with its own number goes live with real members.** Until then the three findings stay open as accepted risks.

**Added 2026-12-21.** The chat `email` command on a business's own number is covered by this same accepted risk: whoever holds that Meta app can ask, as a member, for the link that confirms a new email on the member's account.

## Provenance

From the founder on 29 October 2026, after stock by chat (0057) merged: "write the plan for whatsapp as the way in. but don't remove the current way in today, they should coexists if possible. Also, whatever implementation we do for whatsapp, we should also do for telegram too. (and we should also consider doing them for Slack as well, is this even possible?)".
