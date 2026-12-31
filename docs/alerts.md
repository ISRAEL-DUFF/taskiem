# Alerts

Under **Alerts** (`alert.manage`), a tenant chooses where alerts go (channels) and what to watch (rules). The scheduler role checks rules every 30 seconds, records each finding once, and delivers it to the rule's channels.

## Notifications, with nothing set up

People hear about what concerns them without any rule (no-technical-steps N12). The **bell** in the web app lists each person's own notifications, and **Waiting for you** shows the approvals they may decide.

| What happened | Who is told |
| --- | --- |
| A run failed, or waits for a person (an unknown outcome to reconcile) | The owners, the member who started it, and whoever published its workflow |
| A run a member started finished; or an approver refused it, or nobody answered in time (said so, with who refused and why, as a warning) | That member |
| An owner alert: a domain no longer verified, a forwarding confirmation, a data tables token not renewed, a catalogue connector revoked | The owners |
| A rule found something | The members its channels name (email, WhatsApp and Telegram channels), else the owners, besides the channels |

Repeats of one thing are one notification while it is unread, with a count ("Payroll failed 3 times"). Opening it marks it read; notifications are kept 90 days.

**Beyond the app.** Owners also hear of failures and setup problems on the WhatsApp or Telegram they linked, at most once per workflow and hour, else by email (`TASKIEM_SMTP_URL`). Each person chooses under **Notifications** (`GET`, `PUT /v1/me/notification-settings`): chat and email for failed runs, setup problems, and their own runs that finish (off by default). The app always shows everything.

People who can read invoices (`invoice.read`) also have a **Money summaries** row (group `money`): **Daily money summary (chat)** is its chat choice and **Monthly money email** its email choice, on by default for owners and off for everyone else, who may turn them on. People without `invoice.read` do not see it, cannot set it (`403`) and never get the summaries ([money reports](money-reports.md#who-gets-them)). The choices are per business. More groups may be added; the web app shows a group it does not know with plain labels, and API clients should accept or skip one too.

Rules stay for everything else: other channels (Slack, a webhook, a shared inbox), thresholds (a slow run, an approval waiting a day), and watching one workflow or environment.

**API:** `GET /v1/notifications` (`?unread=true`, `?before=` to page), `GET /v1/notifications/count` (unread, and approvals waiting), `POST /v1/notifications/read` (`{"ids": [...]}` or `{"all": true}`). A person's own only: an API key has none.

## Channels

| Kind | Setup | What arrives |
| --- | --- | --- |
| Email | Recipients (up to 20). The deployment sets `TASKIEM_SMTP_URL` and `TASKIEM_ALERT_FROM` | A plain-text message: subject `[Taskiem] <title>`, the details, and a link to the run |
| Slack | A channel of the business's Slack connection (`connection` and `channel`, its id), posted by its bot with nothing pasted ([Slack](integrations/slack.md#add-to-slack-one-click)); or an [incoming webhook](https://api.slack.com/messaging/webhooks) URL (`https://hooks.slack.com/services/…`), a credential kept encrypted in the vault and never shown again | The title in bold, the details and the link |
| WhatsApp | Members, by email (up to 20). The deployment sets up the platform number ([WhatsApp](whatsapp.md)); each member links their own number under Account | To each member with a linked number: the title, details (personal data masked) and link as text if they wrote to Taskiem in the last 24 hours, otherwise the approved template for the rule's kind. Fails with a reason when no member has a number. Otherwise the delivery is done once queued in the [WhatsApp outbox](whatsapp.md#delivery-and-retries), which retries each member's message on its own (dead letters under `GET /v1/whatsapp/outbox`) |
| Webhook | An HTTPS URL. Taskiem creates a signing key and shows it once | `POST` of the alert as JSON (`id`, `kind`, `rule`, `title`, `body`, `link`, `detail`, `created_at`) |

**Send test** delivers a test message straight away and reports the error if it fails; an organisation sends at most 10 test messages at once, then one every 6 minutes (`429` with `Retry-After`). Email channels need a confirmed email in an organisation that signed itself up ([onboarding](onboarding.md#confirming-the-email)). Calls to Slack and webhooks go through the egress guard: private and metadata addresses are refused.

**Verifying a webhook.** The `Taskiem-Signature` header is `t=<unix seconds>,v1=<hex>`, where `v1` is HMAC-SHA256 with the signing key over `<t>.<raw body>`. Compare in constant time and refuse a `t` more than five minutes old. `Taskiem-Alert-Id` is the same on every retry of one alert, so use it to drop duplicates. Answer within 15 seconds: a post with no answer by then is cut off and retried with backoff (one minute, then 4, 16, 64, up to six hours, eight attempts), and an organisation's deliveries get 30 seconds per pass of the scheduler, so a slow endpoint delays only its own organisation's alerts.

## Rules

| When | Default threshold | Sent once per |
| --- | --- | --- |
| A run fails | — | run |
| A run takes longer than | 1h | run |
| An approval waits longer than | 24h | approval step |
| A step needs reconciliation | — | run |
| A provider changes its responses ([contract drift](connector-sdk.md)) | — | drift finding |
| A connection or API key expires within | 7 days (`168h`) | credential and expiry date |
| The audit log is anchored | — | anchor |
| A plan limit is reached (run quota, full backlog, ingest rate, running runs, steps per run...) | — | limit and day; at most one alert per limit per day ([plan limits](operations.md#plan-limits)) |
| A fix is proposed for a failed run (`repair_proposed`, [AI repair](ai.md#repairing-failed-runs)), or a person must act on one | — | proposal; masked: workflow, environment, class and a link, never the explanation or diff |
| Your own encryption key is unavailable, or works again (`key_health`, [BYOK](byok.md#when-the-key-is-unavailable)) | — | outage and recovery. Use an email or WhatsApp channel: Slack and webhook channels need their own secret, which is unreadable while the key is |

Some alerts need no rule. **`domain_unverified`**: the business's own domain, or a website that embeds its page, stopped proving it is theirs and is no longer served ([storefronts](storefronts.md#your-own-domain), [embed sites](embed-sites.md)). It goes to every enabled channel (also one made for a rule: the Alerts page says so) and to each owner on the chat they linked (WhatsApp, else Telegram), saying which record or file to check.

Run, approval and repair rules can be limited to one environment or workflow. A rule watches from when it was created (or switched back on), so it does not replay history. What stands as it is counts from the start: approvals, slow runs and runs needing a person that were already waiting when the rule was made (or switched back on) come as one message naming them, then one message for each new one. Thresholds are lengths of time such as `30m`, `4h` or `7d`. Times in the messages are Nigerian time.

## Emailed audit anchors

An **audit anchor** rule sends each signed head of the audit chain (made daily by the scheduler, see [compliance](compliance.md)) to the rule's channels: point it at an email address outside your organisation's Taskiem administrators, such as the compliance team's mailbox. The message holds the anchor as one JSON line; saved to a file, it checks an export later: `taskiem audit verify --anchors anchors.jsonl export.jsonl`. An anchor someone else holds shows whether the log was rewritten after it was made, even by someone with access to the database.

## Delivery

A delivery that fails is retried after 1, 4, 16 and 64 minutes, then every few hours, up to eight attempts, after which it is marked failed. **Recent alerts** shows each delivery's status and last error. Creating, changing and deleting channels and rules is audited; alert bodies name workflows, environments and run ids, never run data.
