# 0014 — The AI model layer and the builder's safety boundary

Date: 2026-10-07 · Status: Accepted

## Context

Phase 3 (milestone B1) adds an AI workflow builder (spec 12). It must work with a hosted frontier model by default and with self-hosted open models for tenants with strict residency (12.3), and it must never be able to publish, approve, read secrets or write to a real provider (gate G3). Prompts carry tenant context, so personal data and secrets are the main data risks; the model's output is untrusted.

## Decision

1. **A small provider interface in `engine/ai`.** `Complete(ctx, Request) (*Response, error)` with system blocks (each optionally a cache breakpoint), messages, an optional JSON Schema for structured output, max tokens and effort; the response carries text, parsed JSON, usage, stop reason and the model that answered. Three implementations: Anthropic (default), an OpenAI-compatible client for self-hosted models, and a deterministic fake for tests and offline evaluation. Vendor SDK types stay inside the provider.
2. **Claude through the official Go SDK**, `claude-opus-5-5` by default, configurable per deployment. Thinking left to the model (Opus 5.5 cannot disable it) and depth set with `output_config.effort`; the stable system prompt and the connector catalogue are cached prefixes; requests above 16k max tokens stream; server-side refusal fallbacks (`fallbacks: "default"`) are on, and `stop_reason: refusal` is checked before content is read. The API key comes from `ANTHROPIC_API_KEY` only.
3. **Structured output constrains an envelope, not wd/v1.** The wd/v1 schema is recursive, uses `if`/`then` per step type and has open objects (step inputs), none of which strict structured outputs accept. The model returns `{summary, assumptions, workflow (a JSON string), tests}`, the full wd/v1 schema is in the system prompt, and the definition is validated afterwards by the publishing checks, with failures fed back for up to three corrections.
4. **Redaction is structural.** `ai.Redacted` applies the PII redactor to every system block and message; the builder wraps whatever provider it is given, so no call path skips it.
5. **The safety boundary is the import graph.** `engine/ai` and `engine/ai/builder` may not import the vault, the runtime, the database, the audit chain, ingest, the sandboxes, `wdcheck`, the API or any connector package; a test asserts it. The builder receives the publishing check as a function, connectors as manifests with their handlers stripped, and tenant context as plain structs that cannot hold a credential, secret or variable value. It runs with no principal. Saving a proposal is an API call by a person with `workflow.edit`, creates a `draft` version authored by that person, and records the build as co-author; publishing is unchanged.
6. **Budgets are a plan limit.** `ai_monthly_tokens` joins `tenant_limits` (platform default 2,000,000 tokens), counted from the insert-only `ai_interactions` log. Hitting it refuses AI building only.
7. **Retrieval is keyword scoring**, not embeddings: manifests are few and well named, and scoring is deterministic and explainable. Revisit when tenant connectors or workflows number in the thousands.

## Consequences

- Swapping or adding a provider touches one file; the pipeline, logs and tests are unchanged.
- The model can be wrong, injected or refused without consequence beyond a bad proposal: every proposal passes the checks a human's work does and is reviewed by a person.
- Recording each interaction before acting on it means a database outage stops AI building (not runs).
- A JSON-in-a-string definition costs some output tokens in escaping and loses token-level schema enforcement for the definition itself; correction rounds make up for it. If structured outputs gain recursive schemas, the envelope's `workflow` can become a typed object.
- Token budgets do not price cache reads lower than fresh input; a currency budget can replace them once plans are priced (AI3).

## Amendment, 2026-12-22: what customers' words may spend

The budget above is one sum for the month, and every model call draws on it. One kind of call is made on the word of a person with no account: a customer's message read for an order. Anyone who can write to the business's number could have spent the whole month there, and so stopped the business's own AI, or on a plan with overage run up its bill.

Calls made on a customer's word are now bounded apart ([AI](../ai.md#what-customers-may-spend)):

- no message over 2,000 characters is sent to the model;
- the model reads at most 15 of one conversation's messages per UTC day;
- a business's customers together spend at most `customer_ai_daily_tokens` per UTC day, a plan limit, 50,000 by default and a fortieth of the month's budget on the plans;
- the counts are in the database, not in a server's memory.

Past a bound the message is read without the model, and nothing else changes. The business's own people's AI is held to the month's budget alone, as before. The numbers are first values, for the founder to confirm.

## Amendment, 2026-12-22: runs that people outside the business start

The bounds above covered one kind of call made on a stranger's word, a customer's message read for an order. An AI step is another when the run was started by someone who is not one of the business's people and proved nothing: a customers' tool, a public form, a storefront action, a webhook that asks for no proof. Those steps drew on the month alone.

1. **A run records how it was started** (`runs.from_public`, migration 01671), worked out where every run starts from who started it and the workflow's trigger. A subflow step's child and a fork take their parent's.
2. **Its AI steps draw on the customers' day** as well as the month (`runtime.ReservePublicRunAI`). Past the ceiling the step fails with a plain message, which `on_error` can catch. A members' form, a signed webhook, a schedule, a member and an API key are unchanged.
3. **Zero is the default.** Migration 01640 said a ceiling of 0 or unset is the platform default; the server read 0 as no limit. The server now reads it as the default, so no value takes the ceiling away.

Inbound email and USSD also start runs on a stranger's word. They are left as they were, for the founder to decide: reading an inbound email with an AI step is what many such workflows are for, and the day's default would hold them to a few calls.

## Amendment, 2026-12-22: more ways in from outside

Four more starts are made by someone who is not one of the business's people, and are now recorded as from the public (`runtime.PublicStart`, `StartRequest.Public`), so their AI steps draw on the customers' day:

1. **An embed app's end user** (`end_user:`): the partner's customer, with no account of the business's.
2. **A webhook with `auth: jwt` that web pages may call** (`cors` origins set): the token is in the browser of whoever uses the page. A `jwt` webhook with no `cors` is a server's, and is unchanged.
3. **What a linked business does**: the link trigger's `bill.received`, `order.received`, `order.delivered` and `thread.message`. `bill.paid` is the business's own payment and `link.accepted` takes both sides, once; both are unchanged.
4. **An invoice paid by its customer's transfer** that Taskiem counted by itself (the payment is by `system:<channel>`). A payment a member recorded or confirmed is unchanged.

A connector's event is unchanged. Some carry a stranger's message (an inbound chat message to a bot or a number) and some are the provider's own, and a manifest does not say which, so they cannot be told apart without guessing. Inbound email and USSD stay as they were, for the founder.
