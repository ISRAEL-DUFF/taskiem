# Governance: approval policies, delegation, step-up, four-eyes

Approvals are a step type (spec 9.1). An approval step either names a role and a count, or names a **policy**: a reusable, versioned object that decides who approves from the data being approved.

## Approval policies

```json
{
  "rules": [
    { "when": "=subject.amount_kobo < 50000000", "levels": [{ "role": "credit_officer" }] },
    { "when": "=subject.amount_kobo >= 50000000",
      "levels": [{ "role": "credit_officer" }, { "role": "head_of_credit", "count": 2 }],
      "step_up": "totp" }
  ],
  "constraints": { "forbid_self_approval": true, "distinct_approvers": true },
  "timeout": "24h",
  "on_timeout": "escalate:head_of_operations"
}
```

| Field | Meaning |
| --- | --- |
| `rules` | Tried in order; the first whose `when` (CEL over the approval step's `subject`) holds applies. A rule without `when` always applies. If none applies, the approval step fails with kind `policy`: nobody can approve what the policy does not cover |
| `levels` | Approved in order: level 2 opens when level 1 has `count` approvals (default 1). Any rejection rejects the step |
| `step_up` | The weakest second factor a vote under the rule needs: `passkey`; `totp` (a fresh authenticator code, or a passkey); or `whatsapp_pin` (the approver's WhatsApp PIN entered in a WhatsApp form bound to that decision, or an authenticator code, or a passkey; [WhatsApp](whatsapp.md#approval-pin)) |
| `constraints` | `forbid_self_approval`: whoever started the run, or wrote or published the workflow version, cannot approve, nor can anyone acting for them. `distinct_approvers`: one person approves one level at most. Both default to true. `allow_sole_approver` (default true): see [one-person businesses](#one-person-businesses); false holds four-eyes even then |
| `timeout`, `on_timeout` | Used when the step sets none: `reject` (default), `fail`, or `escalate:<role>` (once, to a single approver with that role) |

The step names it: `{"type": "approval", "config": {"policy": "high_value", "subject": {"amount_kobo": "=trigger.body.amount"}}}`.

**Versions.** Saving a policy creates a new version (`PUT /v1/policies/{name}`, or Approval policies in the web app; `policy.manage`). Each run keeps the versions that were active when it started, recorded in its history, so a policy edit never changes an approval already under way, and replays and audits see exactly what governed each decision. A workflow naming a policy with no active version cannot be published. In a Git-led repository, policies live in `policies/<name>.policy.json` and are activated by the sync, with Git review in place of four-eyes.

**Workflow tests** supply policies in the test file (`"policies": {"high_value": {...}}`); `taskiem test` also reads `policies/*.policy.json`.

## Delegation

A member can hand approval roles they hold to a colleague for up to 90 days, with a reason (`POST /v1/delegations`, or Approvals → Delegations). The colleague sees those approvals in their inbox marked "covering for …". A vote under a delegation records both people; maker-checker applies to both, and the person delegating cannot also vote on the same level. The delegator or a member admin can revoke it. A delegation counts only while the delegator still holds the role: taking the role from them (`DELETE /v1/members/{id}/roles/{role}`) ends their delegations of it, and a role removed any other way (SCIM) stops them counting at once. Every delegation, revocation and decision is audited.

## Step-up with an authenticator app

Each member enrols an authenticator under **Account** (`POST /v1/me/totp`, then `/v1/me/totp/confirm` with a code). The secret is an encrypted tenant secret. A code works once: the time step it used is recorded, so it cannot be replayed. An approval that needs step-up returns `403 {"step_up": "totp"}` without a valid code. Eligibility (role, maker-checker, levels) is checked first, so nobody is asked for a code to cast a vote that would be refused. A code or passkey response sent with a vote that is refused is not used up.

Five wrong codes within fifteen minutes lock a member's codes out for fifteen minutes (`429`), right or wrong; each wrong code is audited (`mfa.totp.fail`), and so is the lock (`mfa.totp.locked`). A right code resets the count.

An enrolled authenticator is not replaced: it is removed first, with a current code (`DELETE /v1/me/totp`), then set up again.

## Passkeys

Members add passkeys under **Account** (WebAuthn: the device's fingerprint, face or PIN; synced passkeys work). A passkey signs in without a password (**Sign in with a passkey**) and answers step-up: an approval whose policy asks for `passkey` needs one, and a passkey also satisfies `totp`, being the stronger factor (`POST /v1/me/step-up/options`, then the vote with `passkey`). Challenges are single-use, last five minutes, and are bound to their purpose and person, so a sign-in assertion cannot pass step-up. A step-up challenge is also bound to what it confirms: the options request names an `operation` and its `target`, and the assertion passes only that. A vote asks for `approval.decide` and `<run>/<step>/<decision>`, so an assertion made to approve one payout cannot approve another or be spent on anything else; key changes ask for `key.*` and the organisation ([BYOK](byok.md#bringing-your-key)); factor changes for `account.reauth` (below). A signature counter that does not advance is refused as a possible copied authenticator.

**Who must sign in with a passkey** ([optional passkeys](spec/optional-passkeys.md)). No one, unless one of these holds:
- **The person chose it:** **Only sign in with my passkey** (Account). It needs a passkey to turn on, and the passkey to turn on or off; removing the last passkey, or a reset, turns it off.
- **The business requires it:** **Require passkeys for administrators** (Settings > Security). Only owners change it, confirmed as a factor change is, and turning it on needs a passkey of their own.
- **The deployment requires it:** `TASKIEM_REQUIRE_ADMIN_PASSKEYS=true`, off by default.

An administrator is anyone holding `member.manage`, `role.manage`, `secret.manage`, `policy.manage`, `git.manage`, `connector.manage`, `pii.reveal` or `pii.erase`.

**Someone held:**
- **Without a passkey,** they can only add one, when they signed in with a password or their chat. Someone who signed in by single sign-on is not confined this way: single sign-on is the business's own proof of them, and it cannot add a passkey to the person's account (see [what a single sign-on session reaches](#what-a-single-sign-on-session-reaches)).
- **With one,** their password and chat no longer sign them in to that business, and a password or chat session already open there is refused.

**Lost passkeys:**
- A member who loses their passkeys is reset by someone able to grant all their roles (Members, `DELETE /v1/members/{id}/passkeys`), which also ends their sessions. The reset is a factor change, so whoever resets gives a fresh proof of their own, as for adding a passkey (`account.reauth`, target `passkey.reset/<user id>`; `403 {"reauth": [...]}` without it). It is made by a person, not an API key, and never for one's own id: one's own passkeys are removed under Account, each behind its proof. This removes passkeys only for someone who belongs to the business alone (see below).
- When no such person can, an operator runs `taskiem passkeys reset --email …`.
- Every addition, removal, reset and change of these settings is audited.

**Changing factors needs more than a session**, so a stolen session cannot enrol its own passkey or authenticator and pass step-up. Adding or removing a passkey (`POST /v1/me/passkeys/options`, `DELETE /v1/me/passkeys/{id}`) and setting up an authenticator (`POST /v1/me/totp`) take a proof in the body: with a passkey or an authenticator enrolled, a fresh `passkey` assertion (for a challenge from `POST /v1/me/step-up/options` with operation `account.reauth` and the change as target: `passkey.add`, `passkey.remove/<id>`, `totp.setup`, `password.change`, `whatsapp.link` or `whatsapp.pin`) or a current `totp` code; with neither, the `password`, once the person's email is confirmed (where the deployment sends email): a password on an unconfirmed email may be one whoever added the person chose, so until the person follows the confirmation link (`POST /v1/me/email/verify`, a new one from `POST /v1/me/email/verify/resend`) the answer is `403 {"reauth": ["verify_email"]}`. Without a proof the answer is `403 {"reauth": [...]}` naming what will do. A person with none of these must have signed in themselves within the last ten minutes (a code to their phone or chat). "None of these" counts every business of theirs: an authenticator app is kept per business, so a person whose only factor is an authenticator in another business is not let through on a recent sign-in. They get `403 {"reauth": ["totp"], "totp_elsewhere": true}` and do the change from that business, with its code. Otherwise whoever holds their number could sign in by a code, start a workspace and add a passkey from it. A sign-in by single sign-on never counts here: it is the business's word, not the person's, so a single sign-on session of someone with no factor adds none (`403 {"reauth": ["sign_in"]}`). An administrator held to passkeys enrols their first one with their password; their enrol-only session may also confirm their email. `GET /v1/me` shows `factors`. Giving up one's own role in a business (`DELETE /v1/members/{user}/roles/{role}` on oneself) asks the same proof, for action `member.leave/{role}`; taking someone else's does not. An authenticator counts as the person's factor in every business of theirs, and for 180 days after they leave the business where it was kept.

**The chat of a signed-in session changes none of this.** On WhatsApp and Telegram the chat's commands for the account (`sign in`, `password`, `sign out everywhere`, `email`, `pin`) are for whoever holds the chat's phone. The web and app chat proves no phone: it is only a session. There these commands do nothing but point to the Account page, where each change asks its proof. The same holds for a session made by single sign-on. So `email someone@example.com` typed into the web chat sends no link, and no mailbox is attached without the proof `POST /v1/me/email` asks.

A tenant resets the passkeys only of people who belong to it alone: passkeys are the person's, in every tenant they belong to and on their own side. Someone "belongs elsewhere" when they are in another business, have a money space (their own wallet), or have an account by phone of their own. For such a person the reset removes nothing and ends no session. It answers `200` and lifts only the business's own hold: for seven days the business's "passkeys for administrators" rule lets them sign in to it another way (`passkey.hold.lift` in the audit log). Their own "only sign in with my passkey" setting and the deployment's switch are not the business's to lift. They remove their own passkeys, or an operator resets them (`taskiem passkeys reset`).

The personal setting applies to the person, in every tenant. The business setting applies to that tenant alone: an administrator held by one business signs in with a password to another that does not require passkeys.

## Requiring a second way to sign in

A second way to sign in is a passkey or an authenticator app. It is **optional by default** (the founder's decision of 11 December 2026, after the security review's finding AUTH-4). Where it is not required, a member who signs in with a code to their phone alone is only as safe as their number: whoever comes to hold the number can act as them.

An owner can require it, under **Settings → Security → Require a second way to sign in** (`PUT /v1/settings/security` with `require_second_way`):

| Value | Who must have a second way |
| --- | --- |
| `off` | Nobody (the default) |
| `privileged` | People who can pay, approve, publish or manage members |
| `everyone` | Every member |

- **Only an owner sets it**, and only with a second way of their own. The owner confirms with a fresh passkey or authenticator code (`account.reauth`, target `business.require_second_way`). An API key cannot set it.
- **Seven days of grace.** The grace runs from when the switch is turned on, and again from when it is widened to `everyone`. During it nothing is held back. `GET /v1/me` tells a member the switch covers (`second_way`: `scope`, `has`, `due_at`, `held`), so the apps can ask them to add one.
- **After the grace**, a member the switch covers who has neither a passkey nor an authenticator loses the affected powers in that business until they add one. Under `privileged` these are: paying (`money.pay`, `payroll.approve`), approving (`approval.decide`, `school.approve`, `school.results.approve`, and approvals that name a role of the business's own), publishing (`workflow.publish`, `page.publish`) and managing members (`member.manage`, `role.manage`). Under `everyone` it is everything in that business. Such a request answers `403` with `second_way_required`. An owner is held as anyone is, and under either setting a held owner passes no owner-only check either: the four-eyes settings, turning parts of Taskiem on or off, the Schools area and its wallet, receiving money and where withdrawals go, connecting Payrolla, single sign-on's set-up, pay limits and the rest. These ask for the owner role and no permission, so one check (`Principal.IsOwner`) answers for all of them, and it is false while the owner is held. Adding a passkey or an authenticator asks for no owner, and lifts it.
- **It holds everywhere the member acts**: their sessions, their API keys and their chat. Adding a passkey or an authenticator needs no permission, so a held member can always add one. The powers return at once.
- **Single sign-on.** A session made by the business's single sign-on is not held: the identity provider vouches for the person.
- `privileged` covers a member through their permissions, or through holding a role of the business's own (such a role decides the approvals that name it).
- `GET /v1/settings/security` shows the setting, when the grace ends and how many members it covers have no second way yet.

Not built yet: asking the owner at setup and at the first payment whether to turn it on; a notice to each member when the switch is turned on; the phone app's screen for it.

The switch lives in `api/second_way.go` (migration 01582). Test: `api/second_way_test.go`.

## Single sign-on

An owner connects an OpenID Connect or SAML 2.0 identity provider under **Members → Single sign-on** (`POST /v1/sso`), and adds and verifies its domains. A provider signs in whoever it says is on those domains, owners included, so setting one up or pointing it at a domain is the owner's alone (`403` for anyone else, and for API keys); admins see the connections and change their roles, enforcement and JIT (`PUT /v1/sso/{id}`). A connection signs in someone who holds owner only once an owner has set it up or approved it (`owner_approved`): one an administrator added before setup was the owner's alone still signs other members in, but owners use their password or passkey until an owner approves it under **Members → Single sign-on** (`PUT /v1/sso/{id}` with `"owner_approved": true`, owners only; `false` withdraws it). Connections whose creator is an owner now counted as approved when this rule came in. It needs `TASKIEM_PUBLIC_URL`, which the provider's settings name: the OIDC redirect URI is `<public URL>/v1/auth/sso/oidc/callback`; for SAML, Taskiem publishes its metadata (entity id, ACS URL) at the address the page shows.

- **Domains.** A connection serves email domains the tenant has proven with a DNS TXT record (`_taskiem-verify.<domain>`). An unverified domain routes nobody, and a provider can only sign in people whose email is on its verified domains: a tenant cannot claim another's people. Several tenants may claim a domain, but only one can verify it, so a claim left unverified does not keep the domain's owner out. A domain hangs only off a connection of the same tenant. The sign-in page offers single sign-on once the email's domain is verified.
- **Members and roles.** With JIT on, the first sign-in creates the member. When an account already exists under the address and nobody has proved its email (someone may have signed up with an address that is not theirs), the provider speaks for the address: before the account is joined its password, passkeys, authenticators and API keys are cleared, its sessions end, its phone, linked chats, remembered devices, PIN and pay keys are removed, and the email counts as confirmed (`auth.sso.claim` in the audit log). Businesses and a wallet the account holds elsewhere stay with it. An account whose email is proved is joined as it is. Everyone gets the connection's default roles, plus the roles mapped to their groups (OIDC groups claim, SAML groups attribute). At each sign-in, roles single sign-on granted follow the groups; roles granted by hand stay. No one can map a group to a role they could not grant themselves, or take one they could not grant out of the mapping. A save (`PUT /v1/sso/{id}`) leaves what it does not name as it is. Whether a connection is on (`disabled`), required (`enforce`) or adds people who are not members yet (`jit`) is an owner's to change, in either direction, as setting one up is: an administrator's save cannot turn back on a connection an owner turned off, or drop enforcement.
- **Enforcement.** With enforce on, members whose email is on the connection's domains cannot sign in with a password or a passkey. Owners are exempt, so a broken provider cannot lock the tenant out ("Owner? Use your password" on the sign-in page).
- **Checks.** OIDC: authorization code with PKCE, state and nonce single-use within ten minutes; ID tokens are RS256, PS256 or ES256 only, checked for issuer, audience, expiry and nonce; the email must be verified by the provider. SAML: SP-initiated only; the signed assertion must answer our request, for our audience and ACS URL, within its validity window. Provider calls go through the egress guard to the hosts found when the connection was saved. A sign-in finishes only in the browser that started it: starting sets a short-lived `taskiem_sso` cookie whose hash the request keeps, and the callback must present it, so no one can send their own sign-in to someone else's browser. The cookie is `SameSite=Lax` for OIDC (the callback is a top-level GET) and `SameSite=None; Secure` for SAML (the ACS receives a cross-site POST, which carries no Lax cookie), so SAML needs HTTPS (or `localhost`). In production the cookie is host-locked as the session cookie is: it is named `__Host-taskiem_sso`, with `Path=/` and no `Domain`, and the plain name is not read, so another host under the same domain cannot plant one. The cookies that bind linking a connection (`taskiem_oauth`), adding Taskiem to Slack (`taskiem_slack_install`) and an operator's single sign-on (`taskiem_ops_sso`) are named and read the same way. The return address after sign-in must be a path on Taskiem. Every sign-in is audited with the groups seen and the roles granted or removed.

### What a single sign-on session reaches

A session made by single sign-on is a business session only. The identity provider belongs to the business, so what it vouches for stops at that business.

- It reaches that business, as the person's roles there allow.
- It reaches nothing of the person's own side. Every route under `/v1/me` and `/v1/auth` answers `403 {"sso_session": true}`, apart from a short list. That covers their wallet, payments, chats with businesses and people, saved things, phone number, PIN (at either address), phones, passkey list, linked WhatsApp, Telegram and Slack, invitations, email, password and the code sign-in switch. A route added later is shut until it is put on the list (`ssoAllowed`; `TestSSOPersonRoutesAreListed`). A field agent's own work is the person's too: every route under `/v1/agent`, and any request that names an agent session (`X-Taskiem-Agent-Session`), answers the same `403`, so one business's identity provider is never carried into a business that invited the agent.
- The list is what a business session needs. It may read `GET /v1/me` and `GET /v1/me/businesses`, answer the terms, and sign out. It may read and set how the person hears from this business (`/v1/me/notification-settings`). It may ask a step-up challenge (`POST /v1/me/step-up/options`), add a passkey (`POST /v1/me/passkeys/options`, `POST /v1/me/passkeys`) and set up or remove this business's authenticator (`/v1/me/totp`), because a business may require a second way; each of these still asks a proof of the person's own. It may confirm the person's email from its link (`POST /v1/me/email/verify`) and ask for that link again (`POST /v1/me/email/verify/resend`).
- It does not switch: not to another business, and not to the person's own side (`409 {"sign_in": true}`).
- It is no proof for adding or changing how the person signs in. Someone with a passkey, authenticator or password of their own gives that proof as usual.

To use their own side, the person signs in themselves.

### Accounts nobody has proved

An account is unproved when it has a real email that nobody has confirmed, and no password chosen from a link that reached that mailbox. It may have been made for the person by a business, or by someone who signed up under an address that is not theirs. Where the deployment sends email, an unproved account:

- accepts no invitation (`403 {"verify_email": true}`);
- is not moved to another mailbox (`POST /v1/me/email` answers the same);
- is not joined to a business just because its email is on that business's verified domain, when someone can sign in to it with a password: it is invited instead.

A password link sent to the mailbox claims it.

Adding an email to an account that has none (`POST /v1/me/email`) needs more than a session: a passkey or authenticator code, else the password, else a sign-in of the person's own within the last ten minutes.

## Provisioning (SCIM 2.0)

An identity provider (Okta, Microsoft Entra ID, others) keeps members in step with the directory over SCIM 2.0 (RFC 7643, RFC 7644) at `<public URL>/scim/v2`. It authenticates with an API key holding `scim.provision` (**Members → Provisioning → Create SCIM token**); sessions are refused there, and so are keys without that permission.

- **Users.** `POST /Users` creates a member, or links an existing person with the same email when they already belong to the tenant or their email is on one of its verified SSO domains; anyone else is invited (see Members) and holds nothing, whatever SCIM says, until they accept. That includes an address off the tenant's verified domains that has no account yet: an account is made for it with no password and no way in, and it joins only when the person claims it (a password link to the mailbox) and accepts. The sign-in email is the primary email (else the user name, when it is an email) and stays as provisioned: one tenant's provider cannot rename someone. Filters: `userName`, `externalId`, `emails.value` with `eq`. `PATCH` takes the usual operations, with or without a path, including `active` sent as a string.
- **Roles.** An administrator decides the roles: default roles for everyone provisioned (`viewer` until changed) and roles per group, by group name (`PUT /v1/scim`, held to the no-escalation rule; `owner` cannot be provisioned). The key only moves people between groups, and only as far as the person who created it could by hand: every role a sync gives or takes needs that person's current standing (the no-escalation rule, and `approval.decide` for business roles), so a key an admin made cannot take a role carrying `billing.manage` from someone or put anyone, the admin included, into a group mapped to one; such a request is refused with `403` and changes nothing. An invited person's group roles are checked when they are put in the group, before they accept. SCIM manages only the roles it granted; roles given by hand stay while the person is active. Changing the mapping, or renaming a group, re-applies it to everyone provisioned.
- **Deprovisioning.** `active: false` or `DELETE` removes all the person's roles in the tenant, including those given by hand, and signs them out; single sign-on will not let a deactivated person back in. Reactivated, they get only what SCIM grants. **Owners are never deprovisioned by SCIM**: an owner removes an owner.
- Every change is audited with the roles granted and removed. Not supported: bulk operations, sorting, ETags, password changes.

## Members and invitations

`POST /v1/members` grants roles by email. Someone new is made an account with no password: a business never chooses how a person signs in, and a `password` in the request is refused (`400`). Where the deployment sends email, the person is sent a link, good once for seven days, to choose their own password; using it also confirms their email. **Forgot password** sends a new link to an account nobody has claimed yet. Until then nobody can sign in to the account (single sign-on to that business aside). Someone who already has a Taskiem account belongs to themselves, not to the tenant: unless they are already a member or their email is on one of the tenant's verified SSO domains, they are **invited**. An invitation grants nothing and is not a membership; the person sees it under **Account** (`GET /v1/me/invitations`) and accepts it (`POST /v1/me/invitations/{tenant}/accept`), which grants the roles offered. The answer to `POST /v1/members` is the same whether or not the email had an account.

- **Pending invitations.** Admins (`member.manage`) see them under **Members & keys → Pending invitations** (`GET /v1/invitations`: email, name, roles offered, who invited and when, and whether SCIM did) and withdraw one (`DELETE /v1/invitations/{user}`). A withdrawn invitation can no longer be accepted.
- **From a partner.** In a partner's sub-tenant, the partner can invite people too (marked as from the partner in the list). Someone with no account gets an emailed link that works once, for seven days, to create a passkey and join in one step ([embedding](embedding.md#14-people-in-a-sub-tenant), [decision 0030](decisions/0030-partner-onboarding.md)).
- **An invitation stands on its writer.** It is a grant that waits, so accepting checks again: whoever wrote it must still be a member who manages members and could give each role as it is now. If they were removed, lost that standing, or the role has grown past them, the invitation has lapsed: accepting answers `410`, the invitation is removed, and `member.invitation.lapsed` is audited. Each role is its own writer's grant. When a second person invites someone who already has an invitation, the roles are added and each keeps who wrote it (`member_invitations.role_writers`); the later writer does not take the earlier writer's roles as their own. So a role whose writer was removed gives nothing, whichever invitation came last: it is dropped when another invitation is added, and again when the invitation is accepted, and the roles that still stand are taken up. The check reads no source: it runs the same for an invitation marked as SCIM's or a partner's. A partner's own roles stand, and SCIM's are given by its provisioning. Only an invitation with no role left answers `410`. The same holds for joining from a chat invitation. Ask to be invited again by someone who can. A role that a pending invitation carries counts as held: widening it needs `member.manage`, and it cannot be deleted until the invitation is withdrawn. An API key's invitation stands on the key as it is now: a key revoked or expired since gives nothing, and it is judged on what the key itself may grant, not on all its owner may do. Invitations written before each role kept its own writer were given their writers from the audit log (migration 01614). A form step put to a role is held back from a member the second-way switch holds, as an approval naming the role is; one put to them by name is not.
- **Declining.** The invitee declines under **Account** (`POST /v1/me/invitations/{tenant}/decline`); the tenant no longer lists it.
- **People with no organisation.** Someone whose account belongs to no active tenant (they left their last one, or it was suspended) but who is invited by one signs in as usual, by password or passkey, to an **invitee session**: a person's session, not a tenant's, kept in its own table behind database functions. It reaches `GET /v1/me` (`invitations_only: true`, no tenant, no permissions), their invitations, accept, decline and sign-out; every other route answers 403 with `invitations_only`. Accepting turns it into an ordinary session in that tenant (a tenant that requires single sign-on asks them to sign in again). Without an invitation, sign-in is refused as before. Single sign-on never opens an invitee session.

Invitations, acceptances, declines and withdrawals are audited in the inviting tenant's chain (`member.invite`, `member.invitation.accept`, `member.invitation.decline`, `member.invitation.cancel`, `member.invitation.lapsed`).

Sessions and API keys stop working while their tenant is [suspended](#suspended-tenants), and sessions while their user is disabled. Sign-in (`/v1/auth/login`, `/v1/auth/passkey`) takes only `application/json`, and attempts are limited per address and per account: ten tries, then one every six seconds. These limits are [kept in the database for every server](#limits-every-server-shares). A password sign-in also has a lock of its own, kept in the database too: four wrong passwords in a row for an email are free, and from the fifth each one makes the next try wait (`429` with `Retry-After`), 30 seconds doubling to 15 minutes. The right password waits too while the lock runs; a passkey does not. A right password, or a day without a wrong one, clears the count. The lock is kept by the email typed, account or none, so it tells nobody who has one. Wrong codes while confirming a new authenticator are limited as codes of an enrolled one are (five, then one every three minutes), counted for every server; SSO discovery and start are limited per address, by each server. An address, for every per-address limit, is an IPv4 address or an IPv6 /64, which one subscriber holds whole. A sign-in answers with the session as an `HttpOnly` cookie, which the page's scripts cannot read, and no token in the body. In production the cookie is named `__Host-taskiem_session`: the `__Host-` prefix makes browsers take it only from this host over https, so another host under the same domain cannot plant a session of its choosing. The plain name `taskiem_session` is used only over plain http, in development, and is not read in production. A client that is not a browser (a script, the CLI) sends `"bearer": true` and gets `token` in the body instead, and no cookie; signup (`POST /v1/signup`) works the same way.

### Limits every server shares

A limit that someone gains by multiplying is counted once, in the database, for every server (`attempt_limits`, migration 01620). Adding a server gives nobody more tries, and a restart gives nobody a fresh allowance. Each limit is a bucket: so many at once, then one every so often.

These limits are shared:

- **Guesses.** Sign-in by password, passkey, phone code or chat code, per address and per account or number. Proving yourself again before a sensitive change. The second proof at sign-in. The code of an authenticator being set up. Links to reset a password, confirm an email, accept an invitation, open a chat link or connect an app, per address and per link. The operator sign-in and the status page's operator token.
- **Messages that cost money or reach someone else.** Sign-in and sign-up codes, per address and per number. Codes to link WhatsApp. Reset, confirmation, sign-in and invitation emails. Welcome emails to new members. Task reminders. Test alerts. A day's money sent to an accountant. A field agent's sign-ups and codes.
- **Money.** Asking for a bank account to pay a bill or an invoice by transfer. Tries to open a personal wallet, by the hour and the day. Checkouts to pay for a plan, started from chat. Bank account names looked up in a day.
- **Looking people up.** Looking a person up by number, and matching contacts, per person and per address. Accounts made by phone, per address.

If the count cannot be read, the attempt is refused: a guess is never let through uncounted. A message that would have been sent is not sent.

The status page's operator token is refused before it is compared once an address is past its tries. For that to hold at every server, the try is taken from the shared count before the token is looked at, and given back when the token is right (migration 01660), so only wrong tries are kept.

The table keeps a digest of each key, never the address, email or number itself, and a row is removed once its bucket is full again.

Limits that only smooth load stay in each server's memory, so each server gives its own allowance: chat messages per number, searches, page views, typing marks, uploads, calls to AI models (the plan's AI budget is the real bound), webhook intake, and the public host's per-address limits (codes sent from public forms are counted in the database as well). With several servers these are looser by the number of servers, which costs nothing but load.

**Codes sent to phones have a ceiling over all.** Each address and each number has its own limit on codes. Over them there is one ceiling for every server: 2,000 sign-in and sign-up codes an hour, of which at most 100 to numbers outside Nigeria. Past either, no code is sent, the person is asked to try again shortly, and an error is logged for the operator. Per-address limits key an IPv6 address by its /64.

## Passwords

Passwords are Argon2id hashes of at least 12 characters. A password belongs to the person, not to a tenant: changing or resetting it applies wherever they belong.

**Forgot password.** The sign-in page links to **Forgot password?** (`POST /v1/auth/password/forgot {"email"}`). The answer is always `202` with the same body, whoever the email belongs to, and the work happens after answering, so neither the answer nor its timing tells whether an account exists. A link goes only to someone who:

- has an active account **with a password**. People who sign in only with passkeys or single sign-on are not given a password this way;
- could use a password somewhere: they belong to at least one active tenant that does not hold them to single sign-on. SSO enforcement exempts owners (the break-glass), so an owner's password can always be recovered, and a member held to SSO in every tenant gets nothing.

The link is `<TASKIEM_PUBLIC_URL>/reset-password#token=…`. The token is in the fragment, which browsers send to no server, so it stays out of access logs and `Referer` headers; the page drops it from the address bar once read. The token is a 128-bit selector and a 256-bit secret; only the secret's SHA-256 is stored. A link works **once**, for **30 minutes**; asking again replaces any unused link; **five wrong secrets** for a link lock it. Requests are limited per address (refused with `429`) and per email (five links, then one every ten minutes; past that the answer is the same `202` and nothing is sent). Without `TASKIEM_SMTP_URL`, `TASKIEM_ALERT_FROM` and `TASKIEM_PUBLIC_URL`, the endpoint still answers `202`, sends nothing, and logs a warning (never the token).

**Reset.** `POST /v1/auth/password/reset {"token", "password"}` (JSON only, limited per address and per link) sets the new password, uses the link, ends **every session** of the person in every tenant, records `auth.password.reset` in the audit log of each tenant they belong to, and emails them that their password changed. It **does not sign in**: the person signs in as usual, so nothing about a reset gets round a second factor. An administrator held to passkeys who has one still cannot sign in with the new password; one who has none gets only the enrol-a-passkey session; SSO enforcement applies as at any sign-in. Passkeys and authenticators are left as they are. The person's **API keys are ended** in every tenant (`auth.api_keys_ended` in each audit log): a reset says the account may have been in other hands, and a key made in that time would outlive the sessions. They make new keys after signing in. The exception is an account whose email was never confirmed: someone else made it for the person (`POST /v1/members` with a password they chose), so the first reset by a link that was emailed, which proves the mailbox, also removes every passkey and authenticator on it, takes the email as confirmed, and records `auth.factors.clear` in each tenant.

**Change.** Under **Account**, `POST /v1/me/password {"current_password", "new_password"}` changes the password and ends the person's other sessions (`auth.password.change`, audited in each tenant; the person is emailed). Someone without a password who has a passkey or authenticator can set a first one, proving themselves with a `passkey` assertion or `totp` code as when changing factors. Someone who signs in by single sign-on only has nothing to prove themselves with and gets no password this way (`403`). An administrator's enrol-only session cannot change the password: they add a passkey first. API keys are refused.

## Custom roles

Besides the built-in roles, owners and admins define roles as named sets of permissions (Members → Roles, `PUT /v1/roles/{name}`). No one can create, widen, grant or take away a role carrying a permission they do not hold; this also applies to built-in roles. Changing a role changes it for everyone who holds it, so it takes the standing to grant the role as it stands: an admin cannot narrow, or even re-describe, a role carrying `billing.manage`. Widening a role members hold grants them the new permissions, so it also needs `member.manage`. A role someone holds cannot be deleted. Narrowing a role takes effect on its members' next request.

**Business roles decide who approves.** A role with no permissions of its own (`credit_officer`, say), or a custom role that an approval step or policy names, decides who can approve money. Granting or taking one away (by hand, by SSO group mapping or by SCIM mapping) also needs `approval.decide`, so an admin without it cannot make themselves or a friend a credit officer. Turning a name members already hold into a custom role (`PUT /v1/roles/{name}`) gives them its permissions, so it needs `member.manage` and the standing to grant that role.

**Owners.** A tenant keeps at least one owner; two owners revoking each other at the same moment leave one. Every way of taking roles away shares one check (`mayTakeRoles`): revoking a role, removing someone from Staff (`POST /v1/staff/{user}/remove`, which takes every role and so needs the standing to take each), SCIM, and a single sign-on mapping that no longer gives a role.

## API keys

An API key belongs to the person who made it (`POST /v1/api-keys`). Making one needs a fresh proof that it is the person, as changing a passkey does: a passkey or an authenticator code when they have either (`account.reauth`, target `api_key.create`), otherwise their password; someone with none of these must have signed in within the last ten minutes. A session alone is not enough (`403` with `reauth`), and a key cannot make a key. A password reset, and "sign out everywhere" said in chat, end every key the person made, in every tenant (`auth.api_keys_ended`). So does an administrator's reset of the person's passkeys. So does a phone change proved by a code to the old number: that person has no factor, so whoever held the old number could have made a key on a sign-in by its code alone. A phone change proved with a passkey, an authenticator or a password leaves the keys, since each was made with that proof. It acts with its own permissions **and** within its owner's current ones: when the owner loses a permission the key loses it at once, and when the owner leaves the tenant or their account is disabled, the key stops working. For four-eyes and maker-checker a key *is* its owner: a policy or version written, a run started, or a version published or deployed with a key counts as the owner's, and API keys never approve (publishing, policies, Git-led connections, approvals).

A key limited to one environment (`environment` when created) works only there: secrets, variables and connections of other environments are neither listed nor changed, and actions that reach every environment are refused (`403`): publishing, creating environments or changing gates, Git connections and syncs, policies, members and roles, API key revocation, passkey resets, single sign-on, SCIM settings and SCIM provisioning, the Advanced switch, erasure, audit and reports, and writes to what every environment shares: the business's own connectors and connector drift, data tables and their rows, alert channels and rules, and deciding a policy version. It may list its own environment's [secret reads](compliance.md#secret-use) (`GET /v1/secrets/reads`, with `audit.read`).

Runs outside `dev` use the version deployed in their environment; pinning another (`version` on `POST /v1/workflows/{id}/runs`) needs `workflow.publish`.

## Suspended tenants

A tenant is suspended by its partner (a sub-tenant: `POST /v1/partner/sub-tenants/{sub}/suspend`) or by a Taskiem operator, any tenant, from the operator console (`POST /v1/ops/tenants/{id}/suspend` and `/resume`, with a reason and a passkey for that tenant, recorded in the platform's audit chain and the tenant's). The tenant records which of them suspended it (`tenants.suspended_by`: `partner` or `operator`). An operator's suspension holds against the partner: only an operator resumes it, and meanwhile the partner may read the sub-tenant and revoke its end users' tokens but not write into it (403). An operator may take over a suspension the partner made; the database refuses any other change to an operator's hold (migration 00322). While suspended it does no new work:

- **Sign-in, sessions, API keys and end-user tokens** stop working (its sessions and end-user tokens are also revoked).
- **Schedules** are not claimed, so they do not fire.
- **Webhook and connector deliveries** are answered `423 Locked` (`"code": "suspended"`) once they verify and before anything is stored, and counted per day and kind (`ingest_refusals`; `refused_while_suspended` in `GET /v1/limits`). Providers that retry deliver them again after the resume. An edge replica notices the suspension within a minute; until then the engine refuses the start, with the same answer. A request that does not verify is answered as it would be for any business (404 or 401) and learns nothing of the suspension.
- **Runs**: the engine refuses to start any (`runtime.ErrTenantSuspended`, 423 from the API), whatever the path: webhooks, schedules, WhatsApp, USSD, resumes. Runs it queued (behind its rate or a workflow's concurrency) are not admitted. Runs already running carry on to their end; waits and timers keep their place.
- **Repair jobs** wait.

Resuming (`…/resume`) re-enables all of it. Queued runs are admitted at the tenant's rate, and deliveries are taken again. **Schedules continue from the resume and do not catch up**: a fire that fell due while the tenant was suspended is skipped (logged, `taskiem_ingest_deliveries_total{kind="schedule",result="skipped_suspended"}`) and the schedule moves to its next time after now, so a long suspension never ends in a storm of missed runs. The time of each change is kept (`tenants.suspended_at`, `resumed_at`).

## One-person businesses

Maker-checker would leave a business with one person unable to approve anything it made: a trader who turns storefront orders on publishes the order workflow, and could then never accept an order. So when the person approving made the run or workflow but is the **only active person who can decide the approval**, they may approve it:

- nobody else who is active holds the step's role or `owner` (an owner counts for every role in approvals), and nobody else has the role delegated to them now; for a step naming no role, nobody else holds `owner`, `approver` or a role with `approval.decide`;
- the vote is recorded as self-approved: `self_approved` on the decision, on the run's `ApprovalDecided` event and in the `approval.decide` audit entry;
- the request says so: "You are the only person who can approve this" in the web inbox (`sole_approver` in `GET /v1/approvals`) and in WhatsApp and Telegram.

The exception never applies to a version that Git deployed when Taskiem cannot tell who made it: its runs need two different approvers ([Git](git.md#who-made-a-git-led-version)).

Once a second person can decide (a partner joins as owner, or someone is given the role), four-eyes applies again. A policy with `"constraints": {"allow_sole_approver": false}` never allows it. Someone voting under a delegation is never treated as the only approver.

## Four-eyes on change

Owners turn these on under **Secrets & settings → Four-eyes** (`PUT /v1/governance`); every change is audited with its before and after.

**One owner alone can turn four-eyes off, and lift or move the gate on an environment** (`PUT /v1/governance`, `PUT /v1/environments/{name}`). These settings are not themselves under four-eyes: no second person is asked. Only an owner can change them; an admin cannot. Each such change is written to the audit log with who made it and the setting before and after, so it can be seen afterwards, but it is not stopped. A business that needs a second person for this too has more than one owner read the audit log, or keeps a single owner account that two people must be present to use.

| Setting | Effect |
| --- | --- |
| Publishing needs a second publisher, in every environment (`four_eyes_publish`) | Publish returns `202 pending_approval` and opens a publish request. Another member with `workflow.publish`, who neither asked nor wrote the version, publishes or rejects it (Approvals → Publishing to review). The authors of a version are whoever wrote it, the members behind its Git commits, whoever accepted the repair it came from ([AI](ai.md)), and the same for the business's own workflows it runs as a step: someone who wrote a step's workflow is no second person for the version that runs it. For such a workflow every version counts since the one the environment's version kept, up to the one kept now (all of them where the environment kept none): a later small edit by someone else does not make an earlier change theirs. Promoting needs a second person too ([environments](environments.md)) |
| Or only in these environments (`four_eyes_publish_environments`) | The same, for the environments ticked: a publish that would deploy to one of them waits as a whole, and promoting into one needs a second person. The usual set-up ticks `prod` and lets prod take versions only by promotion from `staging`: publishing to dev and staging then goes through at once, and prod needs its second person when a version is promoted to it. The second person wrote none of what the promotion brings: not the version, nor any version since the one the environment runs, nor any version of a workflow it runs as a step since the one the environment's version kept |
| A new policy version needs a second person | A saved policy version is `pending` until someone other than its author approves it; the previous version stays active meanwhile |

The second person is a person, not an API key, and not the one behind the key that wrote the change. In a sub-tenant, an embed app's end user may ask to publish; a member of the sub-tenant or the partner (as its key's owner) decides ([embedding](embedding.md#end-users-and-four-eyes)).

Git-led environments publish from merged commits: the repository's branch protection and review are the second pair of eyes there. Because of that, with either setting on (or for a gated environment), **connecting a repository in Git-led mode, switching to it, or pointing a Git-led connection at another provider, host, repository, branch or path needs a second person too** (see [Git](git.md)).

## Workflows that pay

A step **sends money out** when it pays a bank account, a wallet, a phone, a bill or a list, refunds a payment, or is a payments connector's own action that writes (one Taskiem cannot place counts as paying). Three more kinds of step may be a payment by another name, and count as sending money out too:

- an `http` step that writes (any method but `GET` and `HEAD`) with a secret or a connection, to a **payment provider**. Where the address cannot be read when the version is published (an expression, an address kept in a secret), the version is published as one that sends a key outward, and the run decides: see below;
- a `container` step let out (`network: "egress"`) to a payment provider: by the `hosts` it names, or by the environment's allowed hosts if it names none;
- an action that writes of a **connector Taskiem did not make** (your own `x_…`, or one from the catalogue, `p_…`), whatever category its manifest names, until an owner marks the connector as moving no money ([below](#connectors-taskiem-did-not-make)).

The payment providers are the ones Taskiem's own payments connectors call, and the others a business is likely to hold a key for (Paystack, Flutterwave, Moniepoint, Monnify, Lenco, Breet, Kora, Squad, Interswitch, OPay, PalmPay, Stripe, Wise, and more): each provider's domain and every host under it. An address written as a number (an IP address) on the open internet is held as a payment provider's too, since whose it is cannot be read; one on a private network is not. A `GET` or `HEAD` that carries a body, or whose `class` says it writes, counts as a write. The rules below hold for every step that sends money out. The worker checks them at the step, just before anything is sent, so they hold however the run was started: the app, the run API, an API key, a chat, a schedule, a webhook, another workflow.

**Taskiem's own workflows.** Pay one person, Buy a bill, Pay bills from linked suppliers, Pay riders, Withdraw to my bank and Send my money to my bank are made and kept by Taskiem for the business. They pay as their own screens confirm (a passkey, a PIN or a fingerprint, within the payer's limit). Nobody edits them: saving a version, publishing, promoting, undeploying and Git sync are refused, and so is starting one by hand or from another workflow. Before each start Taskiem compares the deployed version with the one it wrote; if they differ it makes the workflow again from its template, or refuses.

**A workflow of your own that pays** follows these rules.

| Rule | What it means |
| --- | --- |
| An owner publishes it, with a passkey | `POST /v1/workflows/{id}/versions/{v}/publish` answers `403` with `code: owner_publishes`. For an owner it also carries `step_up: required`, `operation: workflow.publish` and a `target`; ask for a passkey challenge for that operation and target (`POST /v1/me/step-up/options`) and send the publish again with `passkey`. The target names the version and its digest, so the passkey confirms that definition only. An authenticator code is not enough. An API key cannot publish it. Anyone who may edit can still save it as a draft. With four-eyes, anyone who may publish can ask; the owner who approves the request gives the passkey. Publishing from a chat, from Git, from a partner's package or by accepting an AI repair is refused for such a version |
| An approval comes before the paying step | The step needs an approval step (in its `needs`, or in the `needs` of a step it needs, or around it). Publishing answers `422` with a problem on the step when there is none |
| The approval shows what is paid | The approval's `subject` carries the amount and where the money goes, as the step sends them: for `pay_bank` the amount, the bank code and the account number; for `pay_wallet` the amount and the wallet; for `pay_mobile_money` the amount and the phone; for `pay_bill` the amount, the biller and the customer; for `refund` the payment (and the amount, when part is refunded); for a list, each row's. An amount in kobo may be shown in naira. For a connector's own paying action, every value the run gives the step is shown; for an `http` step, every value the run gives its request (never a secret). If the approvers were not shown one of them, the step fails and nothing is sent |
| It is approved with a passkey | Every approval a paying step waits behind takes a passkey, whatever its policy says |
| By an owner, or someone who may pay that much | The approver is an owner, or holds `money.pay` with a limit for one payment (Payments → Limits) at or above the amount. Where Taskiem cannot read the amount (a connector's own action, an `http` or `container` step, a list), only an owner's approval counts |
| Not from the Taskiem wallet | Only Taskiem's own workflows pay from the business's Taskiem wallet. Pay from an account of your own, or use Pay |

A paying step that is refused fails with the reason in the run, and nothing is sent. A schedule or a webhook can start such a workflow; the run then waits at its approval.

**In the run, the address is read again.** An `http` step's address is checked as it is called, once its expressions and secrets are worked out. If it is a payment provider's, the step is sent only behind an approval, as above; a request another host sends on to a payment provider is not followed there. So a version published before these rules, or an address known only in the run, is held to them all the same: an approval that stands before a step whose address only the run knows is voted with a passkey. An address that turns out to be no payment provider's is called without an approval.

### Steps that send a key outward

A step **sends a key outward** when it carries one of the business's secrets or connections to an outside service that is not a payment provider, and writes there:

- an `http` step that writes with a secret or a connection, anywhere in the request (its headers, its address, its body);
- a `container` step given a secret, or let out to any outside host;
- an action that writes of a connector Taskiem did not make that an owner marked as moving no money.

**An owner publishes it, with a passkey**, exactly as a workflow that pays is published (the first row above; the refusal carries `why: key_out`, where a workflow that pays carries `why: money_out`). It needs no approval step, and runs with no approval. An `http` step that only reads, or one that writes with no secret, is anyone's to publish who may publish; so are the actions of Taskiem's own connectors that are not payments.

A version published before this rule stays published. It is asked for an owner's passkey the next time a version of the workflow is published.

### Connectors Taskiem did not make

What a connector Taskiem did not make does when it writes is its author's to say, so each of its writes waits for an approval as a payment does. An owner who knows the connector moves no money says so under **Connections → Your connectors → Moves no money** (`PUT /v1/connectors/{id}/no-money` with `{"marked": true}`), with a passkey: without one the answer is `403` with `code: owner_marks`, `step_up: required`, `operation: connector.no_money` and the `target` to ask a passkey challenge for. Taking the mark off takes a passkey too. Both are in the audit log (`connector.no_money.mark`, `connector.no_money.unmark`).

The mark is for the connector as it was: the hosts it may reach and its actions that write. A new version with another host or another write is not the one marked (`holds: false` in `GET /v1/connectors/{id}/no-money`), and its writes wait for an approval again until an owner marks it again. A connector that may reach a payment provider, or any host a connection names, is never marked (`409`, `code: reaches_payment`).

**Starting by hand.** `POST /v1/workflows/{id}/runs` and a chat's `run` start a workflow whose trigger is `manual` or `schedule`. One that starts on a webhook, an event, a form or a message is not started with a body written by hand (`403`). An owner may still try it, and so may someone who may publish, in `dev` only. A [tool](tools.md) that asks before it runs is started as the tool, where a person answers, not on the run API.

**The rules Taskiem keeps.** The approval policies named `taskiem_...` (who approves a payment, a withdrawal) are written by Payments and Receive money only. `PUT /v1/policies/taskiem_...` answers `403`, and Git sync leaves them alone.

**Withdrawals** are asked for by a person with their PIN, passkey or authenticator code. An API key gets `403` (`code: person_only`).

## AI steps

Owners decide whether the business's workflows may ask the AI model at run time ([AI steps](ai.md#ai-steps), decision 0050), under **Secrets & settings → AI steps** (`ai_steps` in `PUT /v1/governance`; on unless turned off; a request that leaves it out keeps it). Turned off, saving a workflow with an ai step is refused and a published one fails when the step starts. The same section shows the model and what the provider keeps of what it is sent. Publishing a version whose ai steps let personal data through (`personal_data`) writes `ai.personal_data.allow` to the audit log. Every change of the switch is audited with its before and after.

## School requests

Where the [Schools](schools.md) area is on, a cash or transfer posting at or above the school's cash threshold, and a discount at or above its discount threshold, are a third kind of thing waiting under **Approvals**, beside runs' approval steps and publish requests ([the second person](schools.md#the-second-person)). They are decided by people holding `school.approve` (owners, and custom roles given it), in the web app or by the Approve and Decline buttons on their linked WhatsApp or Telegram, through `POST /v1/schools/approvals/{id}`. They are not approval steps: no policy, level or step-up applies, and **the one-person-business exception does not either**: the person who asked never decides their own, whoever else there is. API keys never decide them. Each request and decision is audited (`school.approval.request`, `school.approval.decide`).
