# Chat push: a notification when the app is closed

Status: **spec; all three steps built. Not yet tried on a real phone or with a real push service: §15 is the checklist for that.** Written 2026-11-07, after the profile, logo,
Explore and Contact info work of [business links](business-links.md) (§16.9 and §16.10 there, and §5.5 for
the conversation).

## 1. Summary

A message from a linked business should reach the person who answers it on
their phone or computer **when the Taskiem tab or app is closed**, the way a
WhatsApp message does: a notification with the business's name and a line of
the message, that opens that conversation when tapped, and an unread count on
the app's icon where the device allows it.

Today a message reaches a person in four ways: the page, when it is open
(the live stream, and a browser notification while the tab is hidden); the
**bell** (a notice, in the app); and a message on **WhatsApp, Telegram or
Slack** for people who linked one. The first needs the tab to be open and
the last three need the person to have set up a chat app. This adds a fifth,
**Web Push**, which a browser delivers to a closed tab through its maker's
push service. It is one more channel of the function that already tells a
business's people (`tellHoldersSent`), not a new system.

## 2. What exists, and what it leaves out

| Where a person hears of a message | How | Needs |
| --- | --- | --- |
| The page | the live stream (`GET /v1/chat/stream`) and `lib/chatNotify.ts`: a browser notification and a sound while the tab is hidden, never for a muted chat or the one in front of the person | the tab open |
| The bell | a notice (`notices.AddTx`) for each member whose role holds `chat.trade` | the app open |
| WhatsApp, Telegram, Slack | `tellHoldersSent` sends "[Dangote Stores] Musa: …" to each member with a linked address | a linked chat app |
| **Push (this)** | a message to each browser the member allowed | nothing open |

What the first three have in common, and push keeps: **who** (members whose
role holds `chat.trade`), **when** (a message from the other side, in an
active link, not muted by the receiving business: `links.MutedTx`), **what it
says** (the `words` function of `tellLinkMessage`: the sender's business, the
member's name, the text or what the file is, "about INV-0001" for a reply to a
document) and **where it goes** (`/chat?with=<link>`).

What none of them has: a notification for a person whose browser is closed
and who has no chat app linked. On a phone that is most of the day.

## 3. Decisions

Settled with the owner on 2026-11-07 (the owner answered "your suggestions"
to nine questions):

| # | Question | Decision |
| --- | --- | --- |
| 1 | Who gets a push | Members whose role holds `chat.trade` **and** who allowed it on a device. Allowing is per business (§5.1) |
| 2 | Where the keys go | `TASKIEM_VAPID_PRIVATE_KEY`, `TASKIEM_VAPID_PUBLIC_KEY` and `TASKIEM_VAPID_SUBJECT`; `taskiem push keys` makes a pair. With no keys the feature is off and the app says nothing about it |
| 3 | Preview | The same words as the WhatsApp message by default (sender's business, member, the line), with a switch **per device** for "New message" only |
| 4 | Taskiem's own chat | Not in the first version |
| 5 | iPhone | Web Push works only for an app added to the Home Screen: the settings page says so, in plain words, and asks for permission only there |
| 6 | Grouping | One notification per conversation, replaced by the next (the `tag`), not stacked; the push service is told the same (`Topic`) so a phone that was off gets one |
| 7 | Badge on the icon | In the first build (§6.5), where the device has the Badging API |
| 8 | Quiet hours, reply from the notification | Not in the first version |
| 9 | Where it is written | This file, before any code |

## 4. Corrections to the earlier plan

Two things I said when I first described this were wrong, and the design
here does not rely on them:

- **The server does not know which conversation a person has open.** The live
  stream polls per business and is told nothing about the page's focus or its
  open chat, and a phone that froze a tab leaves its connection looking open
  for minutes. So the server cannot "skip a person who has the chat open".
  Instead it **always** sends (subject to §5.2), and the **service worker**
  decides on the device (§6.2).
- **A push does not need its own queue or trigger.** `tellLinkMessage`
  already runs after the message commits, in the background, and already finds
  the members and the mute. Push is one more thing `tellHoldersSent` does for
  each member.

## 5. Design

### 5.1 Who allows what

A browser subscribes with its push service (Google's, Mozilla's, Apple's,
Microsoft's) and gets an **endpoint** and two keys. Taskiem keeps them for the
person who allowed it, **in the business they were in** (a person in two
businesses allows each separately: each has its own chats, its own muting and
its own `chat.trade`).

- Allowing is a **switch on this device** in Notifications settings and the
  "ask once" banner the chat page already has (`ChatLiveProvider`). The
  browser asks for permission only when the person turns it on.
- A **device list** under the switch names each browser (a label made from
  the browser and system, which the person may rename) with when it was last
  used and **Remove**. Signing out of a browser removes its subscription.
- Each device has its own **"Show what the message says"** switch (on), and a
  short plain note that the words pass through the browser maker's servers
  (§8).

### 5.2 When a push is sent

For a message from the other side that `tellLinkMessage` tells, to each member
who holds `chat.trade`, has a subscription in this business and is not the
sender:

1. The receiving business has not **muted** the conversation (the same
   `links.MutedTx` check as the phone messages).
2. The link is **active** (never a message of an ended link).
3. The subscription is not marked **gone** (§5.4).
4. The words are the `words` function's, except that a device with the preview
   off is sent "New message" under the sender's business name.
5. A document card says only what it is, as `lib/chatNotify.ts` does today: no
   references, amounts or names ("Dangote Stores sent an invoice").

What is **not** a condition: the member's page being open (§4). The service
worker and the same `tag` as the page's own notification make a second one
replace the first, not repeat it.

### 5.3 The data

One migration:

```sql
CREATE TABLE push_subscriptions (
  id           uuid PRIMARY KEY,
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  user_id      uuid NOT NULL,
  endpoint     text NOT NULL,
  endpoint_hash bytea NOT NULL,       -- sha256(endpoint): finds a device without a scan
  p256dh       text NOT NULL,
  auth         text NOT NULL,
  label        text NOT NULL,
  preview      boolean NOT NULL DEFAULT true,
  created_at   timestamptz NOT NULL DEFAULT now(),
  last_sent_at timestamptz,
  last_ok_at   timestamptz,
  failed_since timestamptz,           -- the first failure of the run in progress
  UNIQUE (tenant_id, user_id, endpoint_hash)
);
```

Row-level security by `tenant_id`, as every tenant table; the application role
reads and writes only its own business's rows, and a person reads only their
own (`user_id` of the session) through the API. `endpoint`, `p256dh` and
`auth` are **never returned** by any endpoint (write-only), are deleted with
the member, and are listed in the data map for the threat model.

At most **10 devices per person per business**: an eleventh replaces the
oldest.

### 5.4 The API

All under `/v1/me/push`, for the signed-in person, in the business they are in;
none needs a permission beyond being a member, and a sender must still hold
`chat.trade` at send time (§5.2).

| | |
| --- | --- |
| `GET /v1/me/push/key` | the public key, or 404 when the feature is off (no keys set) |
| `GET /v1/me/push` | this person's devices: id, label, preview, created, last sent, last ok (no keys, no endpoint) |
| `PUT /v1/me/push` | `{endpoint, keys: {p256dh, auth}, label, preview}`: adds this browser, or updates its label and preview. **The endpoint must be `https` and on a push service's host** (§8) |
| `PATCH /v1/me/push/{id}` | rename a device, switch its preview |
| `DELETE /v1/me/push/{id}` | remove a device |
| `DELETE /v1/me/push` | `{endpoint}`: this browser took itself off (sign-out, the switch) |

A device is dropped when the push service answers **404 or 410** (gone), and
marked **failed** by any other lasting error; a run of failures for three days
drops it. Each change is audited (`push.add`, `push.remove`), without the
endpoint.

### 5.5 Sending

- **Library:** a small, maintained Web Push library (RFC 8030, 8188 and 8291
  for the encryption, 8292 for VAPID). The candidate is
  `github.com/SherClockHolmes/webpush-go` (MIT, on the allow-list of
  `tools/licencecheck/policy.json`); the build must show its tree passes the
  licence gate and `govulncheck`, and a design that resembles an existing
  product is recorded in `docs/decisions/` (Web Push is an open standard, so
  the record is short). If the library is not acceptable, the encryption is
  about 300 lines of standard library and is written here instead.
- **VAPID:** the private key signs each request; `TASKIEM_VAPID_SUBJECT` is a
  `mailto:` or `https:` address for the push service to reach us.
- **Egress:** each send goes through the egress guard (`engine/egress`), with
  the purpose `webpush` and the host of the subscription's endpoint, so it is
  allow-listed, logged and bounded in time (10 s) like every outbound call.
- **Payload:** JSON, at most 2 KB (the limit is 4 KB), encrypted for the
  device: `{title, body, link, tag, v}`. `title` is the other business's name,
  `body` the line, `link` `/chat?with=<link>`, `tag` the link id, `v` the
  payload version. No message id, no reference, no amount.
- **Headers:** `TTL: 43200` (12 hours: after that the message is stale
  anyway), `Urgency: high`, and `Topic` the first 32 characters of the
  base64url SHA-256 of the link id, so an undelivered push is replaced at the
  push service by the next one for the same conversation.
- **Timing and failure:** in the background after the commit, like the phone
  messages (`s.background`), each device on its own, one retry after 5 s for a
  network error or a 429/5xx, then the failure is recorded (§5.3). There is
  **no durable queue in the first version**: a push lost to a server restart in
  the second after a message is not retried (the bell and the page still have
  it). This is the same promise the WhatsApp channel makes today.
- **Metrics:** `taskiem_push_total{result=sent|gone|failed}` and the latency of
  the push service's answer.

## 6. On the device

### 6.1 The service worker

One file, `/sw.js`, served from the root with `Service-Worker-Allowed: /`,
`Cache-Control: no-cache` and `Content-Type: text/javascript`; the app's
content policy (`default-src 'self'`, with no `script-src`) already covers a
worker, so it is not changed; `api/static_test.go` pins how `/sw.js` is
served. It was first registered only when the person turned push on, with
no fetch handler; [offline](offline.md) now registers it for everyone and
gives it a fetch handler for one case only, a page of the app opened with no
network. It still keeps no cache.

### 6.2 `push`

1. Parse the payload; an unknown `v` or a bad one shows a generic "New
   message".
2. **If a window of the app is visible and focused**, and the browser lets a
   push be silent when one is (Chromium does; Firefox only within a quota, so it is
   shown), show nothing: the page has the message. **Otherwise show it, always:** Safari and
   iOS end a subscription that shows nothing.
3. `showNotification(title, {body, tag, renotify: false, icon, badge,
   data: {link}})`. The `tag` is the link id: the page's own notification
   (`lib/chatNotify.ts`) already uses `tag: m.link`, so a hidden tab and a push
   for the same message are one notification, not two.
4. `icon`: the app's own icon (`/brand/relay/icon-192.png`) in the first
   build. **The business's logo** (`/v1/links/{business}/logo`) needs the
   browser to fetch it with the person's cookie, which not every browser does
   for a notification's icon; it is tried in the build and used only if it
   works in Chrome, Firefox and Safari.

### 6.3 `notificationclick`

Close the notification; focus an open window of the app and send it a message
to go to `link`; if none, `clients.openWindow(link)`. A person in two
businesses is taken to the address and the app's own switch of business
applies (to be checked in the build: §10).

### 6.4 `pushsubscriptionchange`

A browser may replace its subscription (its keys expired): the worker
subscribes again with the public key and `PUT`s the new one, `DELETE`s the old
by endpoint.

### 6.5 The badge

The unread count, on the app's icon where the device has the Badging API
(`navigator.setAppBadge`: installed apps on Chrome, Edge and Safari). The page
sets it from the unread count it already has (the tab title carries it today);
the push payload carries `unread` (the number of conversations with something
unread, as the Chat tab's badge counts them) so the worker sets it too while
no page is open, and a page clears or corrects it when it opens. Where the API
is missing nothing changes.

### 6.6 The words in the app

Plain words on an owner's screen (no "endpoint", "subscription", "service
worker" or "VAPID"), tested by `lib/plainwords.test.ts`:

- The switch: **Notify me on this device when a business writes**.
- Under it: a line saying what it does, "You get a notification here even when
  Taskiem is closed. Turn it off any time."
- iPhone, in Safari and not installed: "To get notifications on an iPhone, add
  Taskiem to your Home Screen first: tap Share, then Add to Home Screen." The
  switch is not offered until it is installed.
- The preview switch: **Show what the message says** with "Off: the
  notification says only that a business wrote."
- A blocked permission: "Notifications are blocked for Taskiem in this
  browser. Allow them in the browser's settings for this site."
- The device list: "This device", other devices by their label, with **Remove**.

## 7. Configuration and deployment

- Three settings (§3, 2) and `taskiem push keys`, which prints a pair to put
  in the operator's secrets. A pair is made once for a deployment: **changing
  it invalidates every subscription**, which then fail and are dropped (§5.4)
  until each person turns the switch on again; the docs say so.
- With no keys: `GET /v1/me/push/key` is 404, the switch and the device list
  are not drawn, nothing is sent. The other channels are untouched.
- `/sw.js` and the CSP change ship with the web build, not behind the keys, so
  turning the keys on needs no web deploy.
- `docs/operations.md` gets a section: the keys, the subject, the push services'
  hosts the server must reach (§8) and the note about changing a pair.

## 8. Privacy and security

| Concern | Control |
| --- | --- |
| A subscription's endpoint used to make the server call anywhere (**SSRF**) | `PUT` accepts only an `https` URL whose host is on a short list of the push services (`fcm.googleapis.com`, `*.push.services.mozilla.com`, `*.push.apple.com`, `*.notify.windows.com`) with no user information, no non-default port and no redirect followed; the send goes through the egress guard with the endpoint's own host as the only host allowed. A new service is added by a change to the list, not by a setting |
| The words of a message read by the browser makers' servers | The body is **encrypted** to the device (RFC 8291): the push service carries it but cannot read it. It does see that a push was sent, to which device, when, and how big. The device preview switch (§5.1) keeps even the words off the screen of a locked phone |
| Message text on a locked phone's screen | The per-device preview switch; documents say only what they are (§5.2). The same exposure already exists for a member who linked WhatsApp, which the person chose |
| One business receiving another's messages | A push is sent only to subscriptions of the **receiving** business's members, found by `tenant_id`; the subscription table is row-level secured, and no endpoint returns another person's device |
| A stolen subscription (endpoint and keys) used to push to a browser | A push needs the VAPID private key as well: the push service rejects one not signed by the key the browser subscribed with. The keys stay in the operator's secrets |
| A member who loses `chat.trade` or is removed still gets pushes | The role is read **at send time** (§5.2), and a removed member's rows are deleted with them |
| A shared computer | Signing out removes that browser's subscription; the device list shows and removes any |
| Replaying or forging a click's target | `link` is a path inside the app, opened by the app's own router; the app checks the conversation belongs to the business that is signed in, as any `/chat?with=` does |
| Abuse: a business flooding another with messages becoming a flood of pushes | The send limits on the messages themselves (per day, per burst) bound the pushes; one notification per conversation is shown (the tag) |

Data map: `push_subscriptions` holds an address of a browser and keys that
let anyone with the VAPID key send to it: personal data, kept only while the
person has the switch on, deleted with the member, never in logs (the audit
entry and the metrics carry no endpoint).

## 9. Tests

- **Go**: the endpoint allow-list (an `http` address, a foreign host, a
  user-info address, a redirect: each refused); one device added twice is one;
  the eleventh replaces the oldest; a person reads and removes only their own;
  a viewer without `chat.trade` is not sent; a muted conversation, an ended
  link, the sender and a preview-off device (the words) each as §5.2; a 410
  drops the device and a run of failures drops it after three days; the
  payload is under 2 KB and holds no reference or amount; the `Topic` is
  stable per link; a fake push service (like the fake storage the media tests
  use) checks the encryption headers and the VAPID signature; row-level
  security (a member of another business reads nothing); with no keys nothing
  is sent and the key endpoint is 404. The definers allow-list and the
  dispatch-columns test pass unchanged (no new definer is planned).
- **vitest**: the plain words, the device label, the badge count, the
  decision of the worker's `push` (visible and focused: nothing; else show),
  the payload parser.
- **Playwright**: the switch and the device list against the real server with
  a stand-in for the browser's push API (`PushManager` in the test browser
  needs a fake endpoint: the test registers the worker, subscribes to a local
  push endpoint it controls and sends one), the iPhone note (a user agent),
  the blocked-permission words, a phone width and the accessibility check in
  both themes. **The real delivery to a locked phone cannot be tested from the
  build machine**: the build ends with a short list for the owner to try on
  Android and iPhone.

## 10. Risks and open questions

- **A person in two businesses.** The click opens `/chat?with=<link>` in
  whichever business the app has active; if the link belongs to the other one,
  the app must switch or say so. To be checked in the build; if it does not
  today, the notification carries the business and the app switches first.
- **The business logo as the icon** may not load with the cookie (§6.2.4): the
  fallback is the app's icon.
- **iPhone behaviour** (a silent push ends the subscription) is why §6.2.2
  always shows on Apple devices; this needs a real device to confirm.
- **No durable queue** (§5.5): a restart in the wrong second loses a push. If
  that matters, the answer is the same queue the phone messages would get
  (`sender.Queue`), for both, in one change.
- **Quotas.** Push services throttle a sender that pushes too much to a
  device; one notification per conversation and the message limits keep us far
  from it, and a 429 is retried once and then recorded.
- **Other kinds of notice.** Bills, orders and reminders also use
  `tellHolders`. They are not pushed in the first version (only a chat
  message is); adding one is a call from the same function with its own words.

## 11. Build order

Three changes, each with its tests, in this order:

1. **Server**: the migration, the endpoints, the sender with the allow-list
   and the egress guard, the call from `tellLinkMessage`, the keys command,
   the config, the metrics, `openapi`, the threat model row and this file's
   "As built". Nothing visible yet: no worker subscribes.
2. **The device**: `/sw.js` and the CSP, the switch, the ask-once banner, the
   device list, the iPhone note and the plain words, the `push` and
   `notificationclick` handlers.
3. **Polish**: the badge, the business logo as the icon if it works, the
   "As built" and the owner's device checklist.

## 12. As built (step 1, the server)

The server half: nothing is visible to a person yet, because no browser
subscribes until step 2. Migration 00423 (00402 when written; renumbered as main took the numbers between).

- **The package** `engine/push`: `Config` (the keys; with none the feature is
  off), `ValidEndpoint` (the allow-list of §8: `https`, the host a push
  service's, no user information, no other port, no fragment), `Subscription`
  and the database functions (`AddTx`, `ListTx`, `UpdateTx`, `RemoveTx`,
  `RemoveEndpointTx`, `TargetsTx`, `RecordTx`, `DropOrphansTx`), `Payload`
  (JSON, at most 2 KB; a browser with the preview off is sent "New message"),
  `Topic`, and `Sender`. The sender uses `github.com/SherClockHolmes/webpush-go`
  (MIT; the licence gate passes with it, 81 dependencies, none failing) with
  the egress guard's client (purpose `webpush`, the endpoint's own host the only
  one allowed, no redirect followed), TTL 12 hours, `Urgency: high`, a `Topic`
  per conversation, one retry after a network error, a 429 or a 5xx, and 404
  and 410 as gone. The VAPID subject goes to the library without its `mailto:`
  (it adds it).
- **The table** `push_subscriptions` as §5.3, row-level secured by business;
  `endpoint`, `p256dh` and `auth` are never returned. A browser that answers
  404 or 410 is deleted; one that fails is marked (`failed_since`) and dropped
  after 72 hours of failing. A person's last role in the business ending
  (revoking a role, SCIM, single sign-on) deletes their browsers there.
- **The API** `/v1/me/push` as §5.4 (`GET /key`, `GET`, `PUT`, `PATCH /{id}`,
  `DELETE /{id}`, `DELETE` by address), for a person and not an API key; 404
  for all of it when the server has no keys. The address is checked with
  `Sender.Check` before it is kept; each change is audited (`push.add`,
  `push.remove`) without the address.
- **Sending:** `tellLinkMessage` (after the message commits, in the
  background) calls `pushMessage` first and the phone messages after.
  `pushMessage` finds the members whose role holds `chat.trade`, their
  browsers, and the number of conversations with something unread, sends to up
  to eight browsers at once, and records each outcome. The body is the line the
  phone messages carry **without the "about INV-0001" prefix** (a push carries
  no document reference, §5.2.5), and a document card is "Sent you a
  document". The mute is the one `tellLinkMessage` already checks. (A link
  that has ended cannot receive a message, so the "active link" rule of §5.2.2
  holds by what the message API already refuses.)
- **Settings and command:** `TASKIEM_VAPID_PUBLIC_KEY`,
  `TASKIEM_VAPID_PRIVATE_KEY`, `TASKIEM_VAPID_SUBJECT` (both keys or neither;
  the subject with them), `taskiem push keys`; metrics `taskiem_push_total`
  and `taskiem_push_seconds`; the rows in [operations](../operations.md).
- **Tests:** `engine/push` (the allow-list, the payload and its cut at a
  letter's edge, the topic, the configuration, and a fake push service that
  checks the headers, the encryption and the VAPID signature, each outcome and
  that a redirect is not followed), `TestChatPush` (no keys: 404; the
  allow-list at the API; one browser once; each person sees and changes only
  their own; a message pushed to the member who writes and not to the viewer,
  **decrypted as a browser does** and not readable by another's keys; the
  preview off; mute; failure kept, 410 dropped; ten at most; a browser taking
  itself off; a role ending), `cmd/taskiem` (the settings and `push keys`).
- **Not yet:** the service worker, the switch and the device list (step 2),
  the badge (step 3). No real push service was reached: a real delivery needs
  the keys on a deployment and a real browser, and is on the owner's checklist
  at the end of step 3.

## 13. As built (step 2, the device)

Nothing was changed on the server for this beyond `PUT /v1/me/push` telling the
browser which device it is (`added`) and `/sw.js` being served with
`Cache-Control: no-cache` and `Service-Worker-Allowed: /`
(`api/static.go`, `api/static_test.go`). Everything else is in the web app.

- **The worker** `web/public/sw.js` is a plain script, copied to `/sw.js` by
  the build, registered only when a person turns notifications on (for
  everyone since [offline](offline.md)). Its logic is
  four functions run by a test without a browser: `safeLink` (a notification
  opens only `/chat` or `/chat?with=<link>`), `parsePayload` (anything
  unreadable is "New message"), `notificationOf` (one notification per
  conversation, the page's own tag, not stacked) and `staysSilent` (a visible,
  focused window of the app, **in Chromium**: told by `navigator.userAgentData`'s
  brands, the user agent being the fallback; Apple's browsers and Firefox always
  show). The events: `push`, `notificationclick` (focus a window of the app and
  tell it where to go, else open one) and `pushsubscriptionchange` (subscribe
  again with the same key and tell the server). The page listens for the
  worker's message (`ChatLiveProvider`).
- **`lib/push.ts`**: what this browser can do (`pushSupport`: yes, no, or
  install first on an iPhone or iPad, an iPad that calls itself a Mac
  included), `deviceLabel` ("Chrome on Android"), `enablePush` (the permission,
  the worker, the browser's subscription with the server's key, `PUT`), and
  `disablePush` (`DELETE` by address, then the browser forgets it). The device
  id the server gave is kept in this browser (`taskiem-push-device`) so the list
  says "This device".
- **The screen** (`pages/ChatPush.tsx`, on Notifications settings under "Chat on
  this computer"): shown only where the server has the keys and only to a member
  who writes in conversations. The switch **Notify me on this device when a
  business writes**; with it on, **Show what the message says** (its own switch
  and what off means); the line about the message being scrambled; **Your other
  devices** with Remove; the iPhone note in place of the switch until the app is
  on the Home Screen; the blocked words with the switch waiting. The "ask once"
  banner's yes also turns it on where it can. **Signing out takes this browser
  off first** (`auth.logout`, while the session still lets it).
- **Tests:** `lib/push.test.ts` (labels, support, the key bytes, and the
  worker's four functions, run from the file), `e2e/chat-push.spec.ts` (the
  switch on and off, the words, kept after a reload, another device listed and
  removed, signing out, the iPhone note and the Home Screen case, the blocked
  words on a phone, accessibility in both themes, and **the real worker** given
  pushes by the browser's own tools: nothing while the app is in front, one
  notification a conversation, a link outside the app opening the chat page).
  The e2e server now has a key pair (`web/e2e/serve.sh`), and `PushManager` is a
  stand-in that hands out an address on a push service's host, so the server's
  rules are the real ones; no push service is reached.
- **Found in the build:** the test browser's user agent says "HeadlessChrome"
  and a worker does not see a test's user-agent override, which is why
  Chromium is told by its brands. A browser that replaces its subscription
  (`pushsubscriptionchange`) comes back as a new device with the default words
  and label ("A browser"): the person's choice for the old one is lost.
- **A person in two businesses:** the app has **no switcher**; a session is
  signed in to one business. A notification for a conversation of the other one
  opens the chat page, where that conversation is not found. Closing this
  properly needs the push to say which of their businesses it is for; it is
  left out of the first version (§10).
- **Not yet:** the badge and the logo (step 3, §14).

## 14. As built (step 3, the badge and the logo)

- **The business as the chat shows it.** The push's title is the sender's
  **profile name** when it has one (as the chat list shows it), else its
  registered name, and `icon` is the address of its logo
  (`/v1/links/<business>/logo?size=320`) when it has one: both come from
  `links.ShownTx`, the same read the chat list uses, so an ended link or a
  refused logo gives neither (`api/push.go`, `engine/push` `Payload.Icon`).
- **The icon in the notification.** The worker fetches that logo **itself, with
  the person's own session**, and gives the notification a data address: a
  browser's own fetch of a notification's icon does not always send cookies. At
  most 3 seconds and 200 KB; a picture (png, jpeg, webp) and nothing else; any
  failure (a 404, a signed-out session, a slow server) is **the app's own icon**,
  so a notification is never held for a logo. It fetches only a path of the
  form `/v1/links/<id>/logo[?size=320|800|2000]` (`safeIcon`): a push that names
  anything else has no icon of its own.
- **The badge.** The page sets the app icon's count from the number it already
  shows in the tab's title (conversations with something unread, plus Taskiem's
  own), through `lib/badge.ts` (`navigator.setAppBadge`, where the device has it:
  installed apps on Chrome, Edge and Safari); it clears at none and on sign-out.
  A push sets it too while no page is open, from `unread` in the payload (the
  receiving business's conversations with something unread, this message
  included); a push that does not say leaves it alone, and the page corrects it
  the next time it opens. Nothing is set when a window of the app was in front
  (the page has it).
- **Tests:** `lib/push.test.ts` (`safeIcon`, `iconFor` with a fake fetch: the
  data address, the session, a 404, a page that is not a picture, nothing, too
  big, offline, and a big logo that is not too big), `lib/badge.test.ts`,
  `TestChatPush` (the profile name and the logo's address in the decrypted
  payload, none before a profile), `e2e/chat-push.spec.ts` (the real worker's
  icon is the app's own for a logo the server does not have and for an address
  outside the app; the page's badge goes to 1 when a message comes and clears
  when it is read).
- **Not tried:** the logo as the icon with a real logo on a real device (the
  tests give the worker a stand-in `fetch`), and the badge on a real home
  screen. §15 lists both.

## 15. Trying it on real devices (the owner's checklist)

Nothing here can be done from a build machine: it needs the keys on a
deployment, a real browser and a real push service.

**Set up once.**

1. `taskiem push keys --subject mailto:you@your-domain` and put the three lines
   in the deployment's settings (`TASKIEM_VAPID_PUBLIC_KEY`,
   `TASKIEM_VAPID_PRIVATE_KEY`, `TASKIEM_VAPID_SUBJECT`), then restart. Make
   **one** pair: changing it later ends everyone's notifications.
2. Two businesses that are linked and can chat (one of them yours), the sender
   with a **profile name and a logo** (Chat, ⋮, Your business in Explore), and
   you signed in as someone who writes in chats on the other.
3. Settings, Notifications, **Chat when Taskiem is closed** should show. If it
   does not, the server has no keys (the section is hidden then).

**Try, on each of: Android Chrome, iPhone Safari (added to the Home Screen and
opened from it), desktop Chrome or Edge, desktop Firefox, desktop Safari.**

| Do | Expect |
| --- | --- |
| Turn the switch on, say yes to the browser | the switch stays on after a reload, and the device is in the list |
| Close the app or the tab (lock the phone), and have the other business send a message | a notification with the business's name (its **profile** name) and, on Chrome and Edge, its logo; the line of the message |
| Send two more in the same chat | still one notification for the chat, the latest words |
| A message in another chat | its own notification |
| Tap the notification | Taskiem opens on that chat (an open window comes to the front) |
| With the app **in front** (Chrome, Edge) | no notification (the page has the message); in Firefox and Safari one is shown, by design |
| Mute the chat in Contact info, send | nothing |
| Turn off **Show what the message says**, send | "New message" under the business's name |
| On an installed app: leave one chat unread | the number on the app's icon; it goes when you read it |
| Sign out of that browser, send | nothing; sign in again and the switch is off |
| Turn off the switch, send | nothing |

**What to tell me if it is wrong:** a notification that does not come (and on
which device and browser), one that comes twice, one that opens the wrong
place, a logo that does not show on Chrome (the app's icon shows instead: this
is the case to look at), a badge that stays after reading, and anything in the
server's logs that says `push: not sent` (its status, never the address or the
words) or in the metrics: `taskiem_push_total{result="failed"}` rising.

## A person's own side (2026-11-17)

A person's devices can also be registered with no business, from a personal session or with `?side=you` from a business session, on the same `/v1/me/push` routes. They take one kind, `you` (a business's message in the person's chat with it on You, and its order updates there), open `/you/chats/{id}`, carry no `business` in the payload, and stay whatever businesses the person is in. While a person has such a live device, the browser chat's "answered you" SMS does not go. See [Taskiem for everyone, §9 and its review fixes](taskiem-for-everyone.md#as-built-stage-2-review-fixes-links-billing-push) (migration 00460).

## Chat marks taken off (2026-12-31)

The words of a push are often the ones a chat app is sent too, with WhatsApp's marks (`*bold*`, `_italic_`, `~struck~`, `` `code` ``), and a phone showed the marks as they are ("\*Rivers Foods\* ordered…"). They are taken off where every push is built (`drainPushOf`) and where the bell is read (`notices.ListTx`), so an item kept before this is clean too; the browser's own notification from an open page does the same (`unmarked` in `web/src/lib/chatNotify.ts`). The rule is `plain.Unmarked`: only a pair around words goes, so `2*3*4`, `my_file_name` and `****1234` stay. Chat apps and Taskiem's own chat still get the marks.

## What a phone shows (2026-12-31)

As drawn and agreed with the founder (five boards: a lock screen, chats, iPhone, words hidden, money and security).

**The words.** An order says who and how much, then what ("New order from Rivers Foods", "₦84,000 · 3 Basket of tomatoes, 2 Bag of onions"); a bill its amount and day; an approval its amount, what and who asked. Money says the amount first ("₦45,000 received", "From Chidi Okafor"; "₦12,500 sent"; "₦8,000 was not sent … The money is still in your wallet."). A message says what came with it ("📷 Photo"). Made in `api/push_words.go` and `api/money_words.go`.

**What travels with them** (`engine/push/look.go`, `Look`, kept in `push_outbox.look` and `notifications.look`, migration 02420): whose face it shows, the line icon when it is nobody's, and buttons. Buttons only open a page: nothing is paid, approved or accepted from a notification. What is sealed (a customer's name and words, a payer's name, a person's messages) is never kept there; it is opened as the push is sent (`drawChatTx`, `depositPayers`).

**Android draws it itself** (`mobile/android/.../Notes.kt`). A phone that can says so when it registers (`draws: 1`); it is then sent data only, and `TaskiemMessaging` draws it unless the app is in front. A phone with an older app, every iPhone and every browser get a title and words as before.
- A chat is one notification: its unread messages (six at most), who wrote each in a group, the person's photo or the business's logo (else initials in the app's own colours), **Reply** and **Mark as read**.
- Android's own rule: only a conversation (Android 11 and later) puts the round picture first with Taskiem's mark on it. For money, orders, bills, approvals and sign-ins Taskiem's mark is at the left and the picture at the right.
- Reply and Mark as read go to `POST /v1/push/act` with a token signed for that conversation, person and phone, good for a week. Each use checks again what the page would: still a member, still allowed, the phone still signed in. On Android 12 and later the phone must be unlocked. A reply that did not go is never lost: a notification keeps its words, with Try again when trying can help.
- A picture is read from `GET /v1/push/face/{token}`, good for a day.
- Opening a chat, or coming back to it, clears its notification; signing out clears them all, with the chats' names Android kept.
- Two more channels: "Your money" and "Sign-ins and security".

**Money coming into a business's wallet** (`tellDeposit`) is told to whoever may see its invoices, once a deposit; more the same day, before the first is read, are one notice that adds them up ("6 payments received", "₦214,000 in all since 8:00"). A payment for an order between businesses is told as the order's, not here too.

**A new sign-in** (`tellNewSignin`): when someone already signed in elsewhere signs in from a phone or browser not seen before, their other devices are told, with **It was me** and **Not me**. Not me opens `/you/settings/secure` (Secure your account), where `POST /v1/me/sign-out-others` signs every other session out.

**What a person chooses** (You › Settings › Notifications): Money coming in, and **Show my balance**, off until turned on. Payments that did not go and new sign-ins are always told. Words hidden on a device: the same words as before ("A customer wrote").

**Not built yet: iPhone.** The same words come as plain notifications. Faces, Reply and Mark as read there need a notification service extension and categories, built and tried on a Mac.

**To try on a real Android phone** (nothing here can): a chat with two unread messages on a locked phone; Reply from it, and with no connection; Mark as read; a deposit; a payment that fails; a sign-in from another browser, then Not me.

### Ten more (2026-12-31)

As drawn and agreed (eight boards). Each is in the bell too, which pushes it (`taskiem_push_from_notice`), but for the account's own changes, being removed from a business and the daily summary, which are pushes alone. Emails and chat messages of the same news go as before.

| What | Who is told | When | Switch |
| --- | --- | --- | --- |
| A password, PIN, passkey, authenticator app, phone number, or linked WhatsApp number or Telegram changed (`tellAccount`, `api/account_told.go`) | The person | At once | Always |
| A role changed, or no longer in a business (`tellWork`) | The person, unless they did it themselves | At once | Always |
| Money a business sent: a payment, a bill, a list, a withdrawal (`TellMoneyOut`, `MoneyRunEnded`, `api/money_out_told.go`) | Whoever may see its invoices, and who asked for it (an owner's own account: owners) | Within seconds; the day's not read yet are one notice that adds them up; a list paid together is told once, when its last one ended | Orders and money; one that did not go, or is not confirmed: always |
| A payment not approved | Who asked for it | At once | Always |
| A bill due tomorrow; a bill late (`api/due_told.go`) | Who may pay or manage bills | 09:00 in Lagos (until noon), each once for its due day | Orders and money |
| An invoice not paid | Who manages invoices | 09:00 the day after it was due, once | Orders and money |
| A booking confirmed by itself (`api/shop_told.go`) | Who handles orders | At once | Orders and money |
| A rating | Who handles orders | At once; more before the first is read are one notice with their average | Customers |
| A payslip | The employee | When it is sent | Orders and money |
| The Taskiem plan not paid, paused, ended, or new orders about to stop (`engine/billing/told.go`) | Owners | With the email; cleared once the business is on a plan again, however it came to be (`saveSub`) | Alerts |
| The daily money summary (`engine/moneydigest/push.go`) | Whoever may read the money, on a device where it is on | 08:00 in Lagos (until 10:00); nothing on a quiet day | Daily money summary (`summary`), off until turned on |

- **Always** (`Look.Always`): it goes to every device of theirs in that business, whatever kinds each takes. **Every device** (`Look.Ended`, the account's changes and being removed): the person's own devices, the ones only a business notifies (`taskiem_push_elsewhere`), each once, and a phone the change itself signed out in the last five minutes.
- **The last word.** Someone whose phone or browser only that business tells has it taken off as they are removed (`push.DropOrphansTx`), so it is told straight away, not from the queue.
- **Two businesses.** A notification that is no chat's carries its business in its tag (`payloadOf`): the same news of two businesses is two notifications.
- **Private.** A payslip never says its amount. A rating given as stars alone says "5 stars from a customer", never who or for which order: a business is never told that anywhere. An invoice's customer is named only when one customer owes, and only in the sealed way names are read.
- **Buttons** open a page and do nothing else: **Pay**, **Remind them**, **See receipt**, **Not me**. A page the app does not have (`/settings/billing`) opens in the phone's browser sheet.
- **Once.** `business_payment_ends` is written by a trigger in the transaction that ended the payment; `due_told` keeps what was told, by its due day; `money_digests` (`daily_push`) keeps the summary's day (migration 02430).
- **Ratings on the web** have a page now, `/ratings` (Settings › Customers › Ratings), as on the phone: their notification opens it.
- **Android** shows the account's and work's in the channel "Your account and security", and the summary in "Daily money summary".

**To try on a real Android phone:** change your PIN and see it on another phone; a payment that fails with Orders and money off; two payments sent close together; a bill due tomorrow at 9; the summary at 8.

Tests: `TestToldMoneyOut`, `TestToldWithdrawal`, `TestToldDue`, `TestToldAccountAndWork`, `TestToldRatings`, `TestPushWords`, `TestAnUnpaidPlanIsInTheBell`, `TestMoreNotificationsMigration`; `web/src/lib/push.test.ts`, `ratings.test.ts`; `mobile/test/notify_test.dart`, `home_open_test.dart`.

Tests of the first five boards: `TestPushDrawn`, `TestPushDeposits`, `TestPushNewSignin`, `TestOrderPushWords`, `TestBillPushWords`, `TestMoneyPushWords`; `mobile/test/notify_test.dart`, `applinks_test.dart`, `you_last_pages_test.dart`.
