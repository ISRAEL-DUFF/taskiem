# Embedding Taskiem (partner guide)

A **partner** puts Taskiem inside its own product so that its customers automate their work without signing up to Taskiem (spec 13.1, 13.4). Each of the partner's customers is a **sub-tenant**: a tenant of its own, with its own workflows, runs, audit chain and keys, isolated from the partner's other customers and from the partner's own staff. The people who use it are **end users**: the partner's users, known to Taskiem only by the id the partner gives them, acting through short-lived tokens the partner's server mints.

This page covers sub-tenants, the partner admin API, embed apps, end-user tokens, headless use of the API and partner webhooks (milestone C1); the embedded builder as an element or an iframe, theming, custom domains and white-label (C2); and the partner connector bridge, your own API as a pre-authenticated connector (C3); and one provider account shared by all your customers, with its events routed to the right sub-tenant. The design is in [decision 0015](decisions/0015-embedding-tenancy.md) and, for shared provider accounts, [decision 0031](decisions/0031-shared-provider-clients.md); and onboarding a customer with no step by Taskiem staff: inviting its people into its sub-tenant and installing your workflows there (C4). The design is in [decision 0015](decisions/0015-embedding-tenancy.md) and, for onboarding, [decision 0030](decisions/0030-partner-onboarding.md).

## Overview

```
 partner's server ──partner API key──▶ /v1/partner/...          (create sub-tenants, apps, mint tokens, observe)
        │ mints
        ▼
 end-user token ──▶ partner's page: <taskiem-builder> ──CORS──▶ /v1/embed/{app}/...   (build and run, inside one sub-tenant)
                    or an iframe of /embed/{app}/frame (token by postMessage)
                    or partner's server (headless) ──▶ /v1/embed/{app}/...
 partner's API ──as a shared connector, credentials provisioned per sub-tenant──▶ end users' workflows
 Taskiem ──signed webhooks──▶ partner's server                  (run outcomes, publishes, usage)
```

## 1. Become a partner

An operator makes a tenant a partner and sets its partner-wide caps (0: no cap):

```sh
taskiem tenants partner 0190f0c2-... --max-subtenants 500 --subtenant-runs-per-day 100000 --subtenant-runs-per-month 2000000
taskiem tenants partner 0190f0c2-... --disable   # stops the partner API and every end-user token; sub-tenants are kept
```

A sub-tenant cannot itself be a partner. Every change is audited (`partner.enable`, `partner.disable`).

The operator also sets what the partner's plan includes, replacing the list (`""` for none): `white_label` ([white-label](#11-white-label) apps) and `custom_domains` ([custom domains](#10-custom-domains)):

```sh
taskiem tenants partner 0190f0c2-... --capabilities white_label,custom_domains
```

The partner's owner then creates an API key for its server with the partner permissions (only owners hold them among the built-in roles; a custom role can carry them too):

```sh
curl -X POST $TASKIEM_URL/v1/api-keys -H "Authorization: Bearer $SESSION" \
  -d '{"name":"partner server","permissions":["partner.read","partner.manage"]}'
```

| Permission | Allows |
| --- | --- |
| `partner.read` | List sub-tenants; read a sub-tenant's workflows, runs (redacted), usage, roles, installed packages and your pending invitations; list embed apps, shared workflows and webhook deliveries |
| `partner.manage` | Create, suspend and resume sub-tenants and set their limits; invite people into them and define their custom roles; share workflows and install them into sub-tenants; register and change embed apps; rotate webhook secrets; mint and revoke end-user tokens; retry deliveries |

The partner API accepts only API keys that reach every environment: not sessions, and not environment-limited keys.

## 2. Create sub-tenants

```http
POST /v1/partner/sub-tenants
{"name": "Customer 1042", "region": "ng-lagos", "limits": {"max_workflows": 20, "runs_per_day": 500}}
→ 201 {"id": "...", "name": "Customer 1042", "status": "active", "limits": {...effective limits...}}
```

A sub-tenant gets a default workspace and the `dev` and `prod` environments. It copies the partner's plan and, unless given, its region.

**Limits.** A sub-tenant's limits default to the partner's own effective limits ([plan limits](operations.md#plan-limits)), and can only be lower: a value above the partner's, or `0` (no limit) where the partner has one, is refused with 400. They are checked when set (the database also refuses a value above the partner's own explicit limit, and any change to an organisation that is not a sub-tenant) and capped again whenever they are read, so lowering the partner's limits lowers every sub-tenant's at once. `null` returns a limit to the partner's value. On top of each sub-tenant's own quotas, the partner-wide caps (`subtenant_runs_per_day`, `subtenant_runs_per_month`) count the runs of all the partner's sub-tenants together, and `max_subtenants` caps how many it may create (429 `limit_exceeded`, `"limit": "max_subtenants"`): the cap an operator set on the partner, or else the plan's (`partner.max_subtenants` in the plan file), or no cap if neither has one. `GET /v1/partner` reports the cap that applies.

| Endpoint | Permission | Does |
| --- | --- | --- |
| `GET /v1/partner` | read | The partner's caps, its sub-tenants' total usage today and this month, and the ceiling of their limits |
| `GET /v1/partner/sub-tenants` | read | Sub-tenants: id, name, region, status |
| `POST /v1/partner/sub-tenants` | manage | Create one (above) |
| `PUT /v1/partner/sub-tenants/{sub}/limits` | manage | Change its limits, within the partner's: `{"runs_per_day": 100, "max_workflows": null}`. `max_payload_bytes` too ([payload size](#payload-size)) |
| `POST /v1/partner/sub-tenants/{sub}/suspend`, `/resume` | manage | Suspend or resume it. Suspended, it does no new work: no sign-in or tokens, no schedules, its webhooks and connector triggers answer 423, queued runs and repair jobs wait. Resumed, schedules continue from now without catching up ([suspended tenants](governance.md#suspended-tenants)). A sub-tenant a Taskiem operator suspended cannot be resumed by its partner (403) |
| `GET /v1/partner/sub-tenants/{sub}/workflows` | read | Its workflows: names and versions, not definitions |
| `GET /v1/partner/sub-tenants/{sub}/runs` | read | Its runs, redacted to their outcome: workflow, version, environment, status, who started them, timing, and for a failure the error's kind. Never inputs, outputs, step data or error messages. Filters: `status`, `before`, `limit` |
| `GET /v1/partner/sub-tenants/{sub}/usage` | read | Its effective limits, usage and recent limit hits |
| `GET /v1/partner/sub-tenants/{sub}/publish-requests`; `POST …/publish-requests/{wf}/{v}/approve`, `/reject` | read; manage | Its end users' pending publish requests under four-eyes, and deciding them as the key's owner ([end users and four-eyes](#end-users-and-four-eyes)) |

### Payload size

A sub-tenant's largest webhook body is its `max_payload_bytes` (1 MiB by default; larger deliveries get 413). You can raise it with `PUT /v1/partner/sub-tenants/{sub}/limits` up to your own value, which is also 1 MiB unless an operator raised it; no tenant can have more than 10 MiB. A payroll of 5,000 employees is close to 1 MB, so ask your Taskiem operator to raise yours first:

```sh
taskiem tenants limits <partner-tenant-id> --set max_payload_bytes=4194304   # operator: 4 MiB for the partner
```

```http
PUT /v1/partner/sub-tenants/{sub}/limits
{"max_payload_bytes": 2097152}
→ 200 {"id": "...", "limits": {..., "max_payload_bytes": 2097152}}
```

A value above yours, or above 10 MiB, is refused with 400.

**Suspending** a sub-tenant stops at once every end-user token and session in it, revokes its outstanding tokens (resuming does not revive them: mint new ones), and refuses new tokens with 409. The partner can still read it, and resume it, unless a Taskiem operator suspended it: then it is Taskiem's to resume. While an operator holds it, the partner's reads (`GET`) and end-user token revocations still work, and every other partner call for that sub-tenant (resume, limits, invitations, roles, workflows, connections, publish decisions) answers 403. An operator can also take over a suspension the partner made. While suspended it does no new work: its schedules do not fire, its webhooks and connector triggers answer 423, queued runs and repair jobs wait. Resuming continues its schedules from now, without catching up fires missed meanwhile ([suspended tenants](governance.md#suspended-tenants)).

## 3. Register an embed app

An embed app is one place the partner embeds Taskiem: a web app, an admin console, or a server (headless).

```http
POST /v1/partner/embed-apps
{
  "name": "payroll web",
  "allowed_origins": ["https://app.wagely.example"],
  "branding": {"colours": {"primary": "#0a7d5a", "background": "#ffffff"}, "font_family": "Inter, sans-serif",
               "logo_url": "https://cdn.wagely.example/logo.svg", "radius": "8px", "mode": "auto"},
  "allowed_connectors": ["paystack", "termii", "http"],
  "allowed_templates": ["daily-reminder"],
  "end_user_permissions": ["workflow.read", "workflow.edit", "workflow.publish", "run.read", "run.start"],
  "headless": false,
  "webhook_url": "https://api.wagely.example/taskiem/webhooks",
  "webhook_events": ["run.completed", "run.failed", "workflow.published", "usage.threshold", "domain.unverified"]
}
→ 201 {"id": "...", "webhook_secret": "whsec_...", "app": {...}}
```

| Field | Rules |
| --- | --- |
| `allowed_origins` | Exact origins, `https://host[:port]` (http only for `localhost`), no paths or wildcards; at most 20. Required unless `headless` |
| `branding` | Theming tokens for the embedded builder (C2): `colours` (`primary`, `on_primary`, `background`, `surface`, `text`, `muted`, `border`, `accent`, `danger`, `success`; `#rgb`, `#rrggbb` or `#rrggbbaa`), `font_family` (letters, digits, spaces, commas, hyphens), `font_url` and `logo_url` (https), `radius` (`8px`), `mode` (`light`, `dark`, `auto`). Anything else is refused, so a token can never carry markup or a style injection |
| `allowed_connectors` | Connector ids from the platform catalogue (`GET /v1/connectors`), plus `http`, `code` and `ai` to allow those step types, which reach the network or run code without a connector's declared actions. Empty: only control-flow and `transform` steps |
| `allowed_templates` | Ids from the [template library](templates.md) end users may start from (`GET /v1/templates` lists them; an unknown id is refused), or use as [template steps](templates.md#callable-templates): a template step's template must be listed, and the connectors and step types its steps use count as the workflow's own against `allowed_connectors`; a template step naming one of the customer's own workflows is refused (`workflow:<id>` in `not_allowed`) |
| `end_user_permissions` | What the app's end users may be given, a subset of `workflow.read`, `workflow.edit`, `workflow.publish`, `run.read`, `run.start`, `run.cancel`. Default: `workflow.read`, `workflow.edit`, `run.read`, `run.start` |
| `headless` | Tokens may be used without an `Origin` (from the partner's servers) |
| `white_label` | Leave out the platform's branding ([white-label](#11-white-label)); needs the `white_label` capability |
| `webhook_url`, `webhook_events` | Where [partner webhooks](#6-partner-webhooks) go (https; http only for localhost) and which events |
| `status` | `active` or `disabled`; disabling stops every token of the app at once |

`PUT /v1/partner/embed-apps/{app}` replaces the settings. Narrowing an app's connectors or end-user permissions applies at once to tokens already minted: they are checked against the app on every request. The webhook secret is shown once, when the app first gets a webhook URL; `POST /v1/partner/embed-apps/{app}/webhook-secret` rotates it (shown once). `GET /v1/partner/embed-apps` and `GET /v1/partner/embed-apps/{app}` show the rest, never the secret.

## 4. Mint end-user tokens on your server

When one of your users opens the embedded builder, your **server** asks for a token and hands it to your front end. Never mint from the browser: the partner key must not leave your servers.

```http
POST /v1/partner/embed-apps/{app}/tokens
{"end_user_id": "user-8812", "sub_tenant": "0190f0c3-...", "permissions": ["workflow.read", "workflow.edit", "run.read", "run.start"],
 "ttl": 900, "origin": "https://app.wagely.example"}
→ 201 {"token": "tsk_eut_...", "expires_at": "...", "end_user": {"id": "...", "external_id": "user-8812"}, ...}
```

- `end_user_id` is your id for the user (letters, digits and `._:@|-`, up to 128). Taskiem records them as `end_user:<app>/<end_user_id>` in the sub-tenant's audit chain and in run and workflow records. There is no platform account and no login.
- `permissions` must be among the app's `end_user_permissions`.
- `ttl` is in seconds: default 900 (15 minutes), at most 3600. Mint a new token before it expires; tokens cannot be refreshed.
- `origin`, optional, binds the token to one of the app's origins; without it, any of the app's origins may use it.
- The sub-tenant must be yours and active (409 when suspended).

Revoke a user's tokens (all of them, for this app and sub-tenant), for example when they sign out or lose access in your product:

```http
POST /v1/partner/embed-apps/{app}/tokens/revoke
{"sub_tenant": "0190f0c3-...", "end_user_id": "user-8812"}
→ 200 {"revoked": 2}
```

## 5. The embed API (and headless mode)

End users call `/v1/embed/{app}/...` with `Authorization: Bearer <token>`. The token must be for that app (its audience); nothing else in the API accepts it. A browser request must come from one of the app's allowed origins (and the token's bound origin); a request without an `Origin` is accepted only for a `headless` app. CORS answers only those origins, only on these routes, and allows no credentials (tokens are sent as headers, never cookies).

| Route | Permission | Notes |
| --- | --- | --- |
| `GET /me` | — | The end user, sub-tenant, permissions, the app's allowed connectors and templates, branding tokens, `white_label`, expiry |
| `GET /connectors` | — | The connectors the app allows, with their actions and schemas, and the allowed gated step types |
| `GET /workflows`, `GET /workflows/{wf}`, `GET /workflows/{wf}/versions/{v}` | `workflow.read` | As `/v1/workflows` |
| `POST /workflows` | `workflow.edit` | `{"name", "definition", "template"?}`; drafts may be incomplete and come back with `problems`, but must be an object with a `steps` list (400 otherwise) |
| `GET /templates` | — | The app's allowed templates, `available` when the app also allows their connectors |
| `POST /templates/{id}/instantiate` | `workflow.edit` | `{"params", "name"?}`; a draft from one of the app's templates ([templates](templates.md)) |
| `POST /workflows/{wf}/versions` | `workflow.edit` | Save a version (three-way merge with `parent_digest`, as `/v1`) |
| `PUT /workflows/{wf}/versions/{v}/layout` | `workflow.edit` | Canvas layout |
| `POST /validate` | `workflow.edit` | Validate a definition |
| `POST /workflows/{wf}/versions/{v}/publish` | `workflow.publish` | Publish |
| `POST /workflows/{wf}/runs` | `run.start` | Start a run (`Idempotency-Key` supported) |
| `GET /runs`, `GET /runs/{run}` | `run.read` | Runs and their history |
| `GET /runs/{run}/stream` | `run.read` | Server-sent events of a run's history (use `fetch` with the header; `EventSource` cannot send it) |
| `POST /runs/{run}/cancel` | `run.cancel` | Cancel |

**Allowed connectors and templates.** Every definition an end user saves, validates or publishes is checked against the app: a connector, or an `http`, `code` or `ai` step, that the app does not allow (anywhere, nested steps and the trigger included) is refused with 403 and `"not_allowed": [...]`. Starting a run checks the version that would run too, so narrowing an app later stops runs of what it no longer allows. A `template` must be one of the app's. Field names are taken as spelled: a body with `Definition` or `Template` (any other case) is refused with 400, so the check cannot be passed by changing case.

**Headless mode** is the same API without a browser: register the app with `"headless": true` and call these routes from your servers with an end-user token, to build your own UI on the engine. `TestHeadlessFlow` (`api/embed_test.go`) walks it end to end: list connectors, create from a template, validate, save a second version, lay out, publish, start a run, read it, stream it, list runs, and see the outcome, redacted, through the partner API.

What end users cannot do, by design: manage secrets, variables, connections, members, roles, policies, Git or alerts; read the audit log; reveal or erase personal data; decide approvals or publish requests. Those stay with the partner and platform; the partner provisions connections for them ([connector bridge](#12-the-partner-connector-bridge)).

### End users and four-eyes

When a sub-tenant has four-eyes publishing on ([governance](governance.md#four-eyes-on-change); the operator sets it, as sub-tenants have no owner of their own), an end user's `POST /workflows/{wf}/versions/{v}/publish` answers `202` with `"state": "pending_approval"`: it opens a publish request in the end user's name, and nothing is deployed. The builder says the version is waiting and fires `taskiem-publish-requested` instead of `taskiem-published`. A person decides it:

- **the partner**, through its API: `GET /v1/partner/sub-tenants/{sub}/publish-requests` (read) lists the pending requests, and `POST /v1/partner/sub-tenants/{sub}/publish-requests/{wf}/{v}/approve` or `/reject` (manage, optional `{"comment": "..."}`) decides one. A partner key acts as its owner, so the version is published by that person; the decision is audited in the sub-tenant's chain (`publish_request.approve`, `workflow.publish`, `via: partner`) and the access in both chains (`partner.subtenant.publish.approve`);
- or a **member of the sub-tenant** with `workflow.publish`, with the usual routes (`GET /v1/publish-requests`, `POST /v1/workflows/{wf}/versions/{v}/publish/approve`).

The second person is never the requester or the version's author (an end user, so any platform person qualifies). Your own end users and your partner key are both yours: four-eyes here means that a person at the partner, or in the sub-tenant, looks at what an end user wants to publish. API keys of the sub-tenant still cannot ask to publish.

## 6. Partner webhooks

Taskiem posts events about your sub-tenants to each active app with a `webhook_url` that subscribes to them:

| Event | When | `data` |
| --- | --- | --- |
| `run.completed`, `run.failed` | A sub-tenant's run ends (queued in the transaction that ends it) | `run`: id, workflow id, version, environment, status, start and end. No inputs or outputs |
| `workflow.published` | A sub-tenant publishes a version | `workflow`: id, version, time |
| `usage.threshold` | A sub-tenant reaches 80% and 100% of its daily or monthly run quota, or all your sub-tenants reach 80% and 100% of a partner-wide cap; once per period | `usage`: scope (`sub_tenant` or `partner`), limit, period, used, cap, percent |
| `domain.unverified` | One of the app's [custom domains](#10-custom-domains) failed re-verification long enough and stopped serving; sent to that app whether or not it lists the event | `domain`, `app_id`, `failures`, `failing_since`, `reason` |

```http
POST https://api.wagely.example/taskiem/webhooks
Content-Type: application/json
Taskiem-Signature: t=1791334800,v1=5f1c...
Taskiem-Event: run.completed
Taskiem-Delivery-Id: 4b1d...

{"id": "4b1d...", "event": "run.completed", "created_at": "...", "sub_tenant_id": "0190f0c3-...", "data": {"run": {...}}}
```

Verify every delivery as you would an [alert webhook](alerts.md): compute HMAC-SHA256 with your `whsec_...` secret over `<t>.` followed by the raw body, compare it in constant time with `v1`, and refuse timestamps more than five minutes old. Deduplicate on `Taskiem-Delivery-Id`: a delivery can arrive more than once.

Deliveries are retried with backoff (30 s, 2 min, 8 min, 32 min, about 2 h, then every 6 h; 10 attempts, about a day) until your endpoint answers 2xx. They go out through the egress guard, so private and internal addresses are refused. `GET /v1/partner/webhook-deliveries` (filters `app`, `status`, `event`, `before`, `limit`) is the delivery log, with each one's attempts, last HTTP status and error; `POST /v1/partner/webhook-deliveries/{id}/retry` sends a failed one again. The scheduler role sends them every 15 seconds.

## 7. Embed the builder: the script tag

Load the bundle from Taskiem (or from your [custom domain](#10-custom-domains)) and place the element where the builder should appear. Give it a token minted by your server; the element never sees your partner key.

```html
<script src="https://app.taskiem.com/embed/v1/taskiem.js" defer></script>

<taskiem-builder id="automations" app="0190f0c4-..."></taskiem-builder>

<script>
  const el = document.getElementById("automations");
  // Your own endpoint, which calls POST /v1/partner/embed-apps/{app}/tokens.
  const mint = async () => (await (await fetch("/taskiem-token", { credentials: "include" })).json()).token;
  el.addEventListener("taskiem-token-expiring", async () => el.setToken(await mint()));
  el.addEventListener("taskiem-token-expired", async () => el.setToken(await mint()));
  mint().then((t) => el.setToken(t));
</script>
```

The bundle is one script (about 145 kB compressed: React and the canvas included) that defines the elements and nothing else on your page. Each element renders in its own shadow root: your page's styles do not reach the builder and the builder's do not reach your page. It calls only `/v1/embed/{app}/...` on the origin it was loaded from, with the token in the `Authorization` header (never a cookie), and streams runs with `fetch` (an `EventSource` cannot send the header), reconnecting where it left off. The bundle is served with `Cache-Control: public, max-age=300, stale-while-revalidate=86400`, `Access-Control-Allow-Origin: *` and `Cross-Origin-Resource-Policy: cross-origin`, so it also loads under `crossorigin` and Cross-Origin-Embedder-Policy; `v1` changes only compatibly. Your page's Content-Security-Policy must allow it: `script-src` and `connect-src` for the Taskiem origin, and `img-src` for your logo's host.

| Element | Shows |
| --- | --- |
| `<taskiem-builder>` | The end user's automations: list, create, the canvas editor with the step panel (connectors and step types limited to the app's), validate, save, publish, start a run and watch it live |
| `<taskiem-runs>` | Their runs, and each run live on the canvas with its steps' states |

| Attribute or method | Meaning |
| --- | --- |
| `app` | The embed app's id (required) |
| `token` | An end-user token. Prefer `setToken()`: an attribute stays in the DOM |
| `base` | The API's origin, if it is not the one the bundle came from |
| `setToken(token)` | Hands over a new token; the element re-reads `/me` and carries on without a reload |

Events bubble and cross the shadow boundary (`composed`); `detail` carries the fields shown:

| Event | When | `detail` |
| --- | --- | --- |
| `taskiem-loaded` | The first token was accepted | `app`, `end_user`, `expires_at` |
| `taskiem-token-expiring` | 60 seconds before the token expires: mint a new one and call `setToken` | `expiresAt`, `remaining` (ms) |
| `taskiem-token-expired` | A request was refused with 401 (expired or revoked token) | — |
| `taskiem-published` | The end user published a version | `workflow`, `version` |
| `taskiem-run-started` | The end user started a run | `run`, `workflow` |
| `taskiem-run-completed`, `taskiem-run-ended` | A run the end user is watching finished (completed, or failed or cancelled) | `run`, `status` |

Tokens cannot be refreshed by the browser: only your server, with the partner key, mints them. Mint for 15 minutes (the default) or less and answer `taskiem-token-expiring`.

## 8. Iframe mode

Where a script on your page is not wanted, frame the builder instead. The frame page is `https://app.taskiem.com/embed/{app}/frame` (add `?view=runs` for the run list). It is the only Taskiem page that may be framed, and only by the app's allowed origins: it is served with `Content-Security-Policy: … frame-ancestors <the app's allowed origins>` and no `X-Frame-Options`, while every other page keeps `frame-ancestors 'none'` and `X-Frame-Options: DENY`.

The token never goes in the URL. The frame and your page exchange it with `postMessage`, each checking the other's origin:

```html
<iframe id="taskiem" src="https://app.taskiem.com/embed/0190f0c4-.../frame" title="Automations"
        style="width:100%;height:720px;border:0"></iframe>
<script>
  const TASKIEM = "https://app.taskiem.com"; // or your custom domain's origin
  const frame = document.getElementById("taskiem");
  const send = async () => frame.contentWindow.postMessage({ type: "taskiem:token", token: await mint() }, TASKIEM);
  window.addEventListener("message", (e) => {
    if (e.origin !== TASKIEM || e.source !== frame.contentWindow) return; // only the frame
    if (e.data.type === "taskiem:ready" || e.data.type === "taskiem:token-expiring" || e.data.type === "taskiem:token-expired") send();
  });
</script>
```

| Message | Direction | Meaning |
| --- | --- | --- |
| `{type: "taskiem:ready", app}` | frame → page | The frame has loaded and needs a token. Sent only to your page's origin when the browser reports it (`location.ancestorOrigins`) and it is one of the app's; otherwise to each of the app's origins, of which only yours receives it |
| `{type: "taskiem:token", token}` | page → frame | A token (the first, or the next one). Accepted only from the parent window, only from one of the app's allowed origins and, after the first, only from the origin that sent the first. Post it with the Taskiem origin as `targetOrigin`, never `"*"` |
| `{type: "taskiem:token-expiring", expiresAt, remaining}`, `{type: "taskiem:token-expired"}` | frame → page | Send a new token |
| `{type: "taskiem:loaded" \| "taskiem:published" \| "taskiem:run-started" \| "taskiem:run-completed" \| "taskiem:run-ended", …}` | frame → page | As the element's events |

After the first token the frame posts only to that page's origin. Its own API calls come from the Taskiem origin and name your page's origin in an `X-Taskiem-Embed-Parent` header; the API believes that header only from its own origin (where no one else's script runs) and checks it exactly as it checks a page's `Origin`, including a token's bound origin.

## 9. Theming

The app's `branding` tokens (validated when you register the app, and again by the builder) become CSS custom properties on the builder's root inside its shadow root, or in the frame page. Nothing else from them reaches the page: no stylesheet text, no markup, no arbitrary properties.

| Token | Custom property | Used for |
| --- | --- | --- |
| `colours.primary` | `--accent` | Primary buttons, selected steps, links |
| `colours.on_primary` | `--accent-text` | Text on primary buttons |
| `colours.background` | `--bg` | The builder's background |
| `colours.surface` | `--panel` | Panels, the canvas, cards, tables |
| `colours.text` | `--text` | Text |
| `colours.muted` | `--muted` | Hints and secondary text |
| `colours.border` | `--border` | Borders |
| `colours.accent` | `--info` | Running steps, notices |
| `colours.danger` | `--danger` | Errors, failed steps |
| `colours.success` | `--ok` | Completed steps |
| `font_family` | `--tk-font` | The builder's font |
| `radius` | `--tk-radius` | Corners of buttons, inputs, panels and steps |
| `mode` | — | `light` or `dark` fixes the palette the colours above override; `auto` (the default) follows the viewer's preference |
| `logo_url` | — | Shown at the top left (an `<img>`, no referrer) |
| `font_url` | — | An https stylesheet (Google Fonts, your CDN) added once to the page's `<head>`: browsers ignore fonts declared inside a shadow root |

## 10. Custom domains

Serve the builder from your own host name, for example `automations.wagely.example`. It needs the `custom_domains` capability on your plan (an operator sets it: `taskiem tenants partner <id> --capabilities custom_domains,white_label`).

1. Claim the domain for an app; the answer is the DNS record that proves you control it:

   ```http
   POST /v1/partner/embed-apps/{app}/domains
   {"domain": "automations.wagely.example"}
   → 201 {"domain": "automations.wagely.example", "record": "_taskiem-verify.automations.wagely.example", "txt_value": "taskiem-verify=…"}
   ```

2. Add the TXT record, and point the host at Taskiem (a CNAME to the address your Taskiem operator gives you). Ask the operator to add the host to the ingress (below) so it gets a certificate.
3. Verify: `POST /v1/partner/embed-apps/{app}/domains/{domain}/verify` (409 until the record is visible; DNS can take a while). `GET /v1/partner/embed-apps/{app}` lists the app's domains and their state; `DELETE /v1/partner/embed-apps/{app}/domains/{domain}` removes one at once.

Once verified, and while your plan keeps the capability and the app is active:

- `https://automations.wagely.example/embed/v1/taskiem.js` is the bundle, `…/embed/frame` the app's frame page (its app implied by the host), and `…/v1/embed/{app}/…` the app's embed API. Nothing else is served on that host: the console, sign-in and the rest of the API answer 404 there, so your domain never shows Taskiem's own pages.
- `https://automations.wagely.example` is one of the app's origins (CORS answers it).

A domain is claimed per partner; any number of partners may claim one, but only one can verify it, and the platform's own host and its subdomains cannot be claimed. An app may have up to 10 domains.

**Keep the TXT record.** The scheduler checks every verified domain's `_taskiem-verify` record again every six hours (`embed.DomainChecker`). A check that finds the record gone, or without the value, counts as a failure; a lookup that times out or cannot reach a resolver counts for nothing. After **four failures in a row spanning at least 24 hours** the domain is **unverified**: it stops serving the app (each replica within 30 seconds), the app's webhook receives `domain.unverified` (whatever events the app subscribes to, when it has a webhook URL), and the partner's audit chain records `embed_app.domain_unverified` by the system actor `domain-checker`. A passing check clears the failures. The app's `domains` show `checked_at`, `check_failures`, `last_check_error` and `unverified_at`; restore an unverified domain by putting the record back and verifying again.

**Hosts nobody verified.** Anyone can send any `Host`, so each API process bounds what looking hosts up costs. Hosts it has no answer for share 50 lookups a second (after 100 at once); past that such a request gets `503` with `Retry-After`. A verified domain is checked again from a budget of its own, and keeps its last answer for up to ten minutes while that too is spent, so a flood of made-up hosts neither turns a partner's domain away nor shows the platform's pages on it. At most 10,000 hosts are remembered, verified domains last to go. `/healthz` and `/readyz` are answered on any host without a lookup.

**Ingress and certificates (operators).** The application never issues certificates. Each verified host needs one at the ingress. With the Helm chart:

```yaml
ingress:
  enabled: true
  embedAnnotations:
    cert-manager.io/cluster-issuer: letsencrypt   # cert-manager issues one certificate per host (HTTP-01 works once the CNAME is in place)
  embedHosts:
    - host: automations.wagely.example              # TLS secret: automations-wagely-example-tls unless secretName is set
```

This adds an Ingress, `<release>-embed`, sending only `/embed/` and `/v1/embed/` on those hosts to the API. Without cert-manager, put a certificate in each `secretName` (or one wildcard certificate, if your partners' hosts share a parent domain you control). The API maps a host to its app only after verification, so an unverified host on the ingress serves nothing of an app. Set `TASKIEM_PUBLIC_URL`: the platform's own host is never treated as a custom domain. Where the platform is reached by other names too (an API name, an old name kept working), list them in `TASKIEM_PLATFORM_HOSTS`; the host of `TASKIEM_HOOKS_URL` is counted already. A name on that list is served at once, with no lookup. The API keeps every verified custom domain in memory (read from the database every half minute, up to 20,000), so a request for one never waits behind requests under made-up Host names; with every verified domain known, a made-up name costs no lookup at all. Past 20,000 verified domains, or while the list cannot be read, a host outside the list is looked up by itself, within a bound shared by all such hosts (50 a second), and gets `503` with `Retry-After` past it.

## 11. White-label

An app with `"white_label": true` leaves out the platform's branding. It needs the `white_label` capability on your plan (403 without it), and stops at once if the operator withdraws the capability.

- **The embedded builder**: no "Powered by Taskiem" (`GET /me` returns `white_label`).
- **Email** sent on a sub-tenant's behalf: alert emails lose the `[Taskiem]` subject prefix and test messages do not name the platform, when the sub-tenant's partner has the capability and an active white-label app.
- **WhatsApp**: templates are fixed text that Meta approves, and the platform's templates name Taskiem. White-label WhatsApp needs a set of partner templates without it, approved by Meta, and a decision on whose number sends them ([needs people](needs-people.md#phase-3), EM3). Until then, WhatsApp messages to a white-label sub-tenant's members keep the platform's templates.
- Protocol names stay: webhook headers (`Taskiem-Signature`), token prefixes and API paths.

## 12. The partner connector bridge

Your sub-tenants' end users can use your own product from their automations, already signed in, without ever seeing a credential (spec 13.4 step 4).

1. **Package your API as a connector.** Write a connector/v1 manifest and a WebAssembly module ([connector/v1](contracts/connector-v1.md), [WebAssembly connectors](contracts/connector-wasm-v1.md); the example in `examples/wasm-connector`) and upload it to your own tenant: `POST /v1/tenant-connectors` (a key with `connector.manage`). Its id starts with `x_`.
2. **Share it with your sub-tenants**: `PUT /v1/partner/connectors/{id}/share` (every enabled version, present and future). `GET /v1/partner/connectors` lists what you share; `DELETE /v1/partner/connectors/{id}/share` stops. Sub-tenants can use a shared connector but not read, change or disable it.
3. **Allow it** in the app: add its id to `allowed_connectors` (the app accepts shared ids like catalogue ones).
4. **Provision each sub-tenant's credentials** from your server:

   ```http
   POST /v1/partner/sub-tenants/{sub}/connections
   {"environment": "prod", "connector": "x_wagely@1", "name": "main", "credentials": {"api_key": "pk_live_customer_1042"}}
   → 201 {"id": "…", "environment": "prod", "connector": "x_wagely", "name": "main", "provisioned_by": "partner:<you>/key:<id>"}
   ```

   The credentials are written into that sub-tenant's vault, encrypted under its own key, in a transaction entered through `taskiem_partner_enter`: the access is in both audit chains (`partner.connection.create`), and the sub-tenant's chain also records `connection.create`. The connector must be available to the sub-tenant (the catalogue's or one you share) and allowed by at least one of your active apps.

| Endpoint | Permission | Does |
| --- | --- | --- |
| `GET /v1/partner/sub-tenants/{sub}/connections` | read | Its connections: id, environment, connector, name, status, who provisioned them. Never credentials |
| `POST /v1/partner/sub-tenants/{sub}/connections` | manage | Provision one (above) |
| `PUT /v1/partner/sub-tenants/{sub}/connections/{id}/credentials` | manage | Replace (rotate) the credentials of one you provisioned: `{"credentials": {...}}` |
| `DELETE /v1/partner/sub-tenants/{sub}/connections/{id}` | manage | Remove one you provisioned, and its credentials |

Credentials are write-only everywhere: no route returns them, to you, to the sub-tenant or to its end users (who have no connection routes at all). A run decrypts them only inside the sub-tenant that holds them, so one customer's credentials can never run in another's workflows. End users name the connection in a step (`"connection": "main"`) or, with one connection per connector and environment, leave it out.

**One provider account for all your customers.** If a provider gives you one client for every customer (iswallet: a payroll partner's one client holds every customer company's wallets), the key you provision into each sub-tenant reaches the other customers' accounts too. Provision it with the connector's allow-list (iswallet: `"shared_client": "true"` and that customer's `wallet_ids`, refused without them), so the connector refuses any other account before a request is sent ([iswallet](integrations/iswallet.md#one-client-shared-by-many-customers), [decision 0031](decisions/0031-shared-provider-clients.md)).

## 13. Routing provider events to sub-tenants

A provider that subscribes webhooks per client sends all your customers' events to one URL. Point it at **your own tenant**, and Taskiem delivers each event into the sub-tenants it is about.

1. In your own tenant, create the provider's connection, and optionally list your own accounts in it (`wallet_ids`: the funding wallet). iswallet's is subscribed by Taskiem when you connect it, nothing to register; for a provider you subscribe by hand, put the subscription's signing secret on the connection and register your tenant's URL with the provider (`/hooks/{your tenant}/connectors/<connector>/<trigger>?env=prod&connection=main`, one per trigger).
2. Provision each sub-tenant's connection with its accounts (above).
3. Each delivery is verified with your secret and processed in your tenant as usual (your own subscribed workflows run). Then, for a connector trigger that declares a `route` ([connector/v1](contracts/connector-v1.md), rule 7), it is delivered into **every one of your sub-tenants whose active connection that you provisioned (`POST /v1/partner/sub-tenants/{sub}/connections`) in that environment lists the event's key** (iswallet: the envelope's `wallet_id`), as if it had arrived at that sub-tenant's own URL: the same dedup key (iswallet: the envelope `id`), the same signal and correlation (`iswallet@1:outflow_event` on `outflow_id`), the sub-tenant's own subscribed workflows, its own ingest limits, and `423` while it is suspended (the provider retries).

| Case | What happens |
| --- | --- |
| The key is listed by one or more of your sub-tenants | Delivered into each. Recorded in your tenant (`partner_event_routes`) and audited as `partner.event.route` in your chain and in each sub-tenant's (actor `partner:<you>/ingest:<connector>/<trigger>`), once per event and sub-tenant |
| The same event again (a provider retry) | The sub-tenants recorded the first time, deduplicated there; nothing audited again |
| The key is listed by none, nor by your own connections | Delivered to you only, recorded as `unrouted`, audited (`partner.event.unrouted`) and alerted to your alert channels (`event_unrouted`, once a day per key) |
| The key is listed only by your own connection | Yours; nothing recorded |
| Any sub-tenant's delivery fails (database, its ceiling, suspended) | The whole delivery is refused (`503`, `429` or `423`), so the provider sends it again; what already happened is deduplicated |

`GET /v1/partner/event-routes` (`partner.read`; filters `status` = `routed` or `unrouted`, `sub_tenant`, `before`, `limit`) lists where events went: ids, the event type, the dedup key, the key, the sub-tenant and its connection. Never the event's body. The answer to the provider carries only counts (`"routed": 2`).

Routing never crosses partners: only the sub-tenants of the tenant the delivery was verified for are considered, through `taskiem_partner_route_event`, a definer function that refuses any scope but exactly one active partner. A connection a sub-tenant made itself (`POST /v1/connections`) may list `wallet_ids` to limit its own calls, but never brings it routed events: otherwise anyone with `connection.manage` in one customer could list another customer's wallet and receive its payments. Nor does a disabled or expired connection. An event the provider sends to a sub-tenant's own URL is still delivered there, and not routed. An event that arrived before its key was listed is not redelivered when you list it: the provider already had a 2xx.

## 14. People in a sub-tenant

A sub-tenant can have its own people: members with ordinary Taskiem accounts and roles, who sign in to the console (not the embedded builder) to decide approvals, set secrets and run their part of the automation. They are your customer's staff, not yours. You invite them from your server; each person accepts with their own passkey and becomes a member of that sub-tenant only. You never get their credentials, an invitation link, or a session.

```http
POST /v1/partner/sub-tenants/{sub}/invitations
{"email": "ada@company1042.ng", "name": "Ada Obi", "roles": ["owner"]}
→ 201 {"user_id": "…", "email": "ada@company1042.ng", "roles": ["owner"], "status": "pending", "delivery": "email"}
```

- **Someone new** gets an email with a link (`/accept-invitation#token=…`) that works once, for seven days. It opens a page where they create a passkey and join, signed in, in one step. The link goes only to their address.
- **Someone with a Taskiem account** gets an email asking them to sign in and accept (Account > Invitations); a link never adds a passkey to an account someone already uses.
- The answer is the same either way. `delivery` is `email`, or `none` when this deployment cannot send email (then nothing was sent, and someone new cannot set up an account; ask your operator to configure email).
- **Roles** are the built-in ones (`owner`, `admin`, `builder`, `operator`, `approver`, `auditor`, `viewer`, `gate`) and the sub-tenant's custom roles. A role nobody defined is refused: create it first (below).
- **Owner.** You may make a sub-tenant's first owner (its account holder), and only that one: once it has an owner, or one is invited, `owner` is refused with 409 and its owners make more. The owner runs the sub-tenant like any organisation: invites colleagues, sets secrets, changes governance.
- Inviting the same person again adds the roles to the pending invitation and sends a new link (the old one stops). An address gets at most five invitations in ten minutes (429 beyond, nothing changed). The email names the sub-tenant and you, unless a name reads as a link or an address, which Taskiem leaves out of its email.

| Endpoint | Permission | Does |
| --- | --- | --- |
| `POST /v1/partner/sub-tenants/{sub}/invitations` | manage | Invite (above) |
| `GET /v1/partner/sub-tenants/{sub}/invitations` | read | Your pending invitations there: user id, email, roles, when. Not those its own admins made |
| `DELETE /v1/partner/sub-tenants/{sub}/invitations/{user}` | manage | Withdraw one of yours; its link stops working |
| `GET /v1/partner/sub-tenants/{sub}/roles` | read | Its roles, built-in and custom, with how many members hold each |
| `PUT /v1/partner/sub-tenants/{sub}/roles/{name}` | manage | Create a custom role: `{"description": "…", "permissions": ["approval.decide", "run.read", "workflow.read"]}` |

**Custom roles.** A workflow's approval step names a role (`payroll_approver`); the people who hold it, and have `approval.decide`, decide. Create the role with the permissions it needs, any but `partner.*` (it needs the custom roles plan feature). You can change a role you created until someone holds it; after that, and for roles the sub-tenant's own people created, only its admins change what it allows (409).

Invitations, roles and withdrawals are audited in both chains, like every partner action: `partner.subtenant.invitation.create`, `.cancel`, `partner.subtenant.role.put` in yours and theirs, and `member.invite`, `member.invitation.accept`, `role.put` in the sub-tenant's. The sub-tenant's admins see your pending invitations in their own Members page, marked as from you.

## 15. Workflow packages

Build a workflow once in your own tenant and install it into each sub-tenant: the installed copy is the sub-tenant's own workflow, running with its own secrets, variables, connections and approvers.

1. **Share it**: `PUT /v1/partner/workflows/{wf}/share` (`DELETE` stops; `GET /v1/partner/workflows` lists). The workflow's id is the package id; its version numbers are the package versions.
2. **Install it** into a sub-tenant:

   ```http
   POST /v1/partner/sub-tenants/{sub}/workflows
   {
     "package": "0190f0d1-…", "version": 3,
     "environments": ["dev", "prod"],
     "variables": {"dev":  {"wagely_api_url": "https://sandbox-api.wagely.example"},
                   "prod": {"wagely_api_url": "https://api.wagely.example"}},
     "roles": [{"name": "payroll_approver", "description": "Releases payrolls", "permissions": ["approval.decide", "run.read", "workflow.read"]}]
   }
   → 201 {
     "workflow_id": "…", "package": "0190f0d1-…", "package_version": 3, "version": 1, "state": "published",
     "environments": ["dev", "prod"],
     "endpoints": [{"environment": "prod", "type": "webhook", "url": "/hooks/<sub>/wagely/payroll-approved?env=prod",
                    "auth": "hmac", "secret_name": "webhook_wf_wagelyPayroll", "deployed_version": 1}, …],
     "roles_created": ["payroll_approver"], "roles_kept": [],
     "variables_missing": [],
     "secrets": [{"environment": "prod", "name": "wagely_api_token", "set": false},
                 {"environment": "prod", "name": "webhook_wf_wagelyPayroll", "set": false}, …],
     "problems": []
   }
   ```

| Field | Rules |
| --- | --- |
| `package`, `version` | A workflow you share, and one of its versions (the latest when left out) |
| `environments` | Ungated environments to publish to on a first install (every ungated one when left out). A gated environment (one that takes promotions) is refused: the sub-tenant's people promote into it |
| `variables` | Per environment, values of the variables the definition reads (`env.<name>`); any other name is refused. Not secrets |
| `roles` | Custom roles the workflow needs. Missing ones are created; existing ones are kept as they are (`roles_kept`) |

**What you get back.** `endpoints`: each environment's webhook URL (relative to your Taskiem host) and how it is authenticated. `secrets`: the secrets the workflow reads and its webhook's signing secret, and whether each is set, never a value. `variables_missing`: variables still without a value. Nothing in the answer is secret.

**Governance.** The installed copy publishes as the sub-tenant's governance says. With four-eyes on, a first install opens a publish request in your key owner's name instead (`state: pending_approval`), which a second person decides: a member of the sub-tenant with `workflow.publish`, or another of your people with their own key ([end users and four-eyes](#end-users-and-four-eyes)); your key's owner cannot. An invalid definition in the sub-tenant (for example a connector it cannot use) answers 422 with `problems`, and nothing is installed.

**Upgrades.** Installing a newer version into a sub-tenant that has the package adds it as a **draft** of the same workflow (`state: draft`, `200`), with its `problems` if any: production keeps running the version it has until the sub-tenant's people publish the draft. Installing the version it has again changes nothing (`state: unchanged`). A copy the sub-tenant manages in Git refuses installs (409).

**Secrets stay with the sub-tenant's people.** You set configuration, never secrets. The sub-tenant's people:

- set the secrets the workflow reads (`wagely_api_token`) on their Secrets page;
- make the webhook's **signing secret** on the workflow's Endpoints page ("New signing secret", `POST /v1/workflows/{wf}/signing-secret`), which shows it once, and give it to whoever sends to the webhook (your product, through its own screens);
- add the hosts an `http` step calls to their egress allow-list (Secrets & settings > Egress). An `http` step reaches only those hosts, so no variable you set can send their secrets anywhere they have not allowed.

| Endpoint | Permission | Does |
| --- | --- | --- |
| `GET /v1/partner/workflows` | read | Workflows you share: id, name, latest version |
| `PUT /v1/partner/workflows/{wf}/share`, `DELETE …` | manage | Share or stop sharing. Unsharing stops new installs; installed copies stay, they are the sub-tenants' |
| `POST /v1/partner/sub-tenants/{sub}/workflows` | manage | Install or upgrade (above) |
| `GET /v1/partner/sub-tenants/{sub}/installs` | read | Packages installed there: its workflow, the package version last installed, its latest and published versions, and the webhook URLs each environment listens on now |

Installs are audited in both chains (`partner.subtenant.workflow.install`), and in the sub-tenant's as `workflow.create`, `workflow.publish` or `workflow.version.create`, `variable.write` and `role.put`. The installed workflow's runs show in `GET /v1/partner/sub-tenants/{sub}/runs`, redacted as always.

## Security model

- **Isolation.** A sub-tenant is a tenant: row-level security keeps its data from every other tenant. No membership puts a sub-tenant in a session's scope, including the partner's owners. The only way from a partner to a sub-tenant is `taskiem_partner_enter`, a reviewed `SECURITY DEFINER` function that checks the sub-tenant's `parent_id` against the partner the transaction is scoped to, writes the access to both audit chains, and narrows the transaction to that one sub-tenant. A tenant's parent can never change.
- **Dual audit trail.** Every partner access to a sub-tenant (reading its workflows, runs or usage, changing its limits or status, minting or revoking tokens) is written to the partner's chain (actor: the partner's key) and to the sub-tenant's chain (actor `partner:<partner>/key:<id>`), in the same transaction as the access. End users' own actions are in the sub-tenant's chain as `end_user:<app>/<id>`.
- **Own keys.** A sub-tenant's secrets are encrypted under its own key-encryption key, created when it first stores one; it never uses the partner's.
- **Tokens.** Opaque 256-bit random values (`tsk_eut_...`) stored only as SHA-256 hashes. They expire within an hour, are bound to one app and optionally one origin, work only on `/v1/embed/{app}`, and are refused once revoked, once the sub-tenant is suspended, once the app is disabled, and once the partner stops being a partner. Their permissions are checked on every request against the app's current allow-list and the platform's fixed ceiling.
- **CORS** only on embed routes, only for the app's exact origins, never with credentials. Preflights carry no token, so they are paced per address (a burst of 60, then 20 a second; 429 beyond) before the app's origins are looked up.
- **Framing.** Only the frame page may be framed, only by the app's origins; tokens reach it by origin-checked `postMessage`, never in a URL.
- **Custom domains** map to an app only after DNS verification, are exclusive once verified, and serve the embed surface alone.
- **Bridge credentials** are written into the sub-tenant's own vault through the audited partner path and are never readable through any API.
- **Routed events** cross from the partner to a sub-tenant only through `taskiem_partner_route_event`: the partner in scope, its own non-deleted sub-tenants, the key listed by an active connection the partner provisioned in the sub-tenant (never one the sub-tenant made itself), recorded and audited in both chains in the same transaction. The delivery itself then runs in the sub-tenant's own scope, as at its own URL. Shared provider keys are limited per sub-tenant by the connector's allow-list.
- **People** join a sub-tenant only by accepting an invitation with their own credentials, and become members of that sub-tenant alone. An invitation link goes by email to the invitee only, never to the partner, and works only for an account nobody has ever used (no way to sign in, no phone, chat, wallet or PIN, never signed in to); the partner makes the first owner and no other.
- **Packages** are copied into the sub-tenant and run with its secrets, variables, connections and egress allow-list, never the partner's. The partner sets variables, never secrets, and newer versions arrive as drafts.
- **Redaction.** The partner sees outcomes, not data: run statuses and error kinds, never inputs, outputs or messages, in the API and in webhooks.

The threat model's boundary B11 covers this ([threat model](security/threat-model.md)).

## What comes next

| Milestone | Status |
| --- | --- |
| C4: first embedded deployment | Onboarding API built ([people](#14-people-in-a-sub-tenant), [packages](#15-workflow-packages)); the deployment itself needs people ([needs people](needs-people.md#phase-3), EM1) |

Known gaps: an invited person with no account needs email to set one up (`delivery: none` otherwise); the partner cannot remove a member (the sub-tenant's admins do) or delete an installed workflow; a package is one workflow (no bundles of several, nor of connectors and policies); installing does not add hosts to the sub-tenant's egress allow-list, which its own people do; end users cannot hold `approval.decide` (decisions are recorded against platform users), and their publishes under four-eyes wait for a platform person; deleting a sub-tenant is an operator task; white-label WhatsApp needs partner templates approved by Meta (EM3); connector bridge credentials are fields the partner provisions (api keys, basic), not an OAuth flow the end user goes through.
