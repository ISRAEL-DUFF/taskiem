# Field agents

A **field agent** is a person Taskiem has checked and registered who signs small businesses up in person: they sit with the owner at the shop or stall, make the business's page with them, take a photo of the place, and leave the owner running it from WhatsApp. This page is what is built (Phase 5, S5); the decisions are [0036](decisions/0036-storefronts.md) (9, 15 and 16).

An agent never holds an account in the businesses they help. They sign in as themselves and work in a business only through a **session** the owner agreed to, for a limited time, on the page and its tables only.

## Registering an agent (operators)

Operators register agents in the [operator console](operator-console.md), after checking them in person:

| | |
| --- | --- |
| Email, name, phone, region | The agent's own. A new person is emailed a link to choose their password (good for three days); someone who already has a Taskiem account keeps it |
| Checks | The ID seen (`id_type`, and `id_checked`, which must be true) and a referee's name and phone |

The agent gets a code such as `AG-7KQ2M`, printed on their card, and a workspace of their own where they land when they sign in (as a viewer, so never an administrator). Every registration, suspension, reactivation and retirement needs the operator's passkey and is in the platform audit chain. Suspending or retiring an agent ends their open sessions at once; a retired agent stays retired. Neither takes back the visits the agent recorded: an operator takes back the ones that were not true, and a business that nothing else verifies stops being Verified ([undo an agent's check](operator-console.md#undo-an-agents-check)).

The console lists the agents with what they have done: businesses signed up, pages published, businesses visited and verified, and sessions open now, and each agent's businesses.

## Signing a business up

1. **The agent enters** the business's name, the owner's name and the owner's WhatsApp number (`POST /v1/agent/businesses`). The business is made there and then, with the owner as its owner. An owner with no Taskiem account gets one, with no password: they work through WhatsApp.
2. **The owner agrees** by sending `AGREE` and the 6-digit code on the agent's screen to Taskiem's WhatsApp number, from their own phone. The agent's app shows a QR code the owner scans with their phone, and a link, each opening WhatsApp with the message written. The code works for 30 minutes; five wrong codes lock it, and the agent can make a new one.

   This proves the owner holds the number and agrees, without the owner ever reading a code to anyone: Taskiem's own codes always say never to share them, and this keeps that true.

   **On Telegram** instead: the owner opens the Telegram link (or its QR code), or sends `AGREE` and the code to Taskiem's bot. The bot asks them to tap **Share my number**, which sends the number registered to their Telegram account; it must be their own contact and the number the agent entered. Their Telegram account is then linked to the owner's account, as their WhatsApp number would be. A Telegram bot cannot see a number otherwise, so the code alone is never enough.
3. **The agent works** on the page for the next 24 hours: the storefront, its catalogue table, photos and opening hours, sending `X-Taskiem-Agent-Session: <session id>` with their own sign-in.
4. **The agent records the visit** (`POST /v1/agent/sessions/{id}/attest`): a photo of the shop or stall and where it was taken. The photo is kept in the business's private storage, cleaned of its metadata. The business is then **agent onboarded** (one of the verification levels, beside a confirmed phone and a verified business).
5. **Publishing ends the session.** The owner gets a WhatsApp message with the page's address and how to change it: send `MY PAGE`.

## What an agent may do in a business

In a session, an agent may use the storefront's and the data tables' API: the page, its catalogue and photos, its actions and booking settings, and the tables behind it: the page's own lists (products, services, a front's list) and any the agent makes. They may not:

- see customers' orders or bookings, or refund anything;
- open, or put on the page, any other table: not the ones Taskiem keeps (the money log, stock and its costs, a school's students), nor the business's own;
- export a table, or reach the storage project;
- manage members, connections, secrets, roles or anything else in the organisation;
- reveal personal data.

Everything the agent does is audited in the business's chain as `agent:<code>`, beside who they are. A session is opened, listed and ended only by the business's own requests: the database functions behind them refuse any other business than the one the request is scoped to (migration 00324), so no session can be opened in a business that did not ask for it.

## The owner's side

- **On WhatsApp or Telegram, or in Taskiem's own chat,** `STOP AGENT` ends every agent session on the businesses the owner owns.
- **In the app,** the owner (or anyone with `member.manage`) sees every agent session on the organisation (who, when, and how it ended), ends one, or **invites an agent back** for a support visit: the code on the agent's card and 1 to 8 hours (default 2). A support visit is active at once, with the same limits.

## Where it is in the web app

- **Agents** use `/agent` on their phone: who they are, their businesses, **New business**, the owner's code to send (with a link that opens WhatsApp with the message written, a countdown and **New code**), and **Record visit** (the phone's camera and location). Once the owner agrees, the business's page and tables open under a banner with the business's name, the time left and **End session**; every request there carries the session header. Publishing hands the page over and brings the agent back home.
- **Owners** see their agent sessions under **Members**: **End** one, or **Invite an agent back**.
- **Operators** register, suspend, reactivate and retire agents under **Field agents** in the operator console, and see each agent's businesses.

## API

| Endpoint | |
| --- | --- |
| `GET /v1/agent/me` | The signed-in agent |
| `POST /v1/agent/businesses` | Sign a business up; returns the onboarding and the consent code |
| `GET /v1/agent/sessions`, `GET /v1/agent/sessions/{id}` | The agent's sessions; poll one to see the owner agree |
| `POST /v1/agent/sessions/{id}/code` | A new consent code |
| `POST /v1/agent/sessions/{id}/attest?lat=&lng=&note=` | The visit's photo (the body) and place |
| `POST /v1/agent/sessions/{id}/end` | Leave the business |
| `GET /v1/agent-visits`, `POST /v1/agent-visits`, `POST /v1/agent-visits/{id}/end` | The owner: agent sessions, inviting one back, ending one (`member.manage`) |
| `GET /v1/ops/agents`, `POST /v1/ops/agents`, `GET /v1/ops/agents/{id}/businesses`, `POST /v1/ops/agents/{id}/{suspend,reactivate,retire}`, `GET /v1/ops/agents/{id}/visits`, `POST /v1/ops/agents/{id}/undo` | Operators |

A request in a session that has ended, or is not the agent's, is refused with `403` and `agent_session_ended: true`.

## Not yet

- Owners with neither WhatsApp nor Telegram: the owner agrees from one of them.
- Paying agents (commission on businesses that stay active), and agents' own performance pages.
- Owners of agent-made businesses signing in to the web app: they have no email or password until they add them.

## Signing in

An agent signing in on the web lands on the agent app (`/agent`; `field_agent` in `GET /v1/me`), not the workspace's workflows. The owner of a business an agent made has no password at first: they send `sign in` in WhatsApp or Telegram and get a one-time link to choose one ([WhatsApp](whatsapp.md#signing-in-on-the-web)).
