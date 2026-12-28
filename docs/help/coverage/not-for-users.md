# Not for users: everything in it

What nobody at a business, and none of its customers, ever sees. It is here so that it is not mistaken for something forgotten.

## Taskiem's own team

The operator console, which only Taskiem's own staff can sign in to.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The operator console: every page | Screen | The console, `/ops` | No | No | None | Not for users: only Taskiem's own staff can sign in to it | `route:/ops*` |
| The operator console: its forms and decisions | Action | The console, `/ops` | No | No | None | Not for users: only Taskiem's own staff can sign in to it | `web:ops/*` |

## Taskiem's field agents

The app an agent uses to sign a business up beside its owner. What the owner does (inviting an agent, agreeing to a visit) is in the settings list.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The agents' app: its pages | Screen | The agents' app, `/agent` | No | No | None | Not for users: only Taskiem's field agents can open it (`docs/agents.md` is their guide) | `route:/agent*` |
| Sign a business up as its agent | Action | The agents' app, New business | No | No | None | Not for users: only Taskiem's field agents can do it | `web:pages/Agent#NewBusiness` `api:POST /v1/agent/businesses` |
| Record a visit to a business | Action | The agents' app, a visit | No | No | None | Not for users: only Taskiem's field agents can do it | `web:pages/Agent#RecordVisit` `api:POST /v1/agent/sessions/{id}/attest` |
| Ask the owner for a code, and end the session | Action | The agents' app, a session | No | No | None | Not for users: only Taskiem's field agents can do it | `api:POST /v1/agent/sessions/{id}/code` `api:POST /v1/agent/sessions/{id}/end` |

## Partners who build on Taskiem

Software companies that put Taskiem inside their own product. They are developers and read the API's own pages.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The partner API: businesses, invitations, connections, limits and apps made by a partner | Action | No | No | No | None | Not for users: for partners' developers, by API key only (the API reference explains it) | `api:DELETE /v1/partner/*` `api:POST /v1/partner/*` `api:PUT /v1/partner/*` |
| The workflow builder inside a partner's own product | Screen | In the partner's product | No | No | None | Not for users: it carries the partner's name, and the partner helps its own users (`docs/embedding.md` is for them) | `web:embed/*` `api:POST /v1/embed/*` `api:PUT /v1/embed/*` |
