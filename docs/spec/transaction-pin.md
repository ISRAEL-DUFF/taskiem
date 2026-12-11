# The transaction PIN: four digits, at once after a code

The founder's decisions of 25 November 2026, numbers 1 and 2. They change
the PIN of [paying people](chat-pay-people.md) (Settled row 3) and of
[approvals on WhatsApp](../whatsapp.md#approval-pin).

**The PIN is for paying and approving only.** Later the same day the
founder decided it is no longer a second proof when signing in on a new
device: it is set with a code to the same phone, so it proves no more than
that code. The proofs are a passkey, a link to the email, or the password
([taskiem-for-everyone.md §5.4](taskiem-for-everyone.md), "As built:
signing in without the PIN").

## What was decided

1. **Four digits, one PIN.** The one PIN a person has (`whatsapp_pins`)
   approves on WhatsApp and pays within its limits. It was six digits; it is
   now **four**, everywhere: the server, the web, the app and WhatsApp's PIN
   form. Kept as they were: the weak-PIN rule (one digit repeated, or a run
   up or down such as 1234 or 9876), five wrong tries locking it for 15
   minutes, and its money limits (₦100,000 a payment, ₦200,000 a day; never
   a changed account, anything waiting for the owner's OK, or a list).
2. **It pays at once, after a code.** Setting or changing the PIN sends a
   one-time code to the person's verified phone; once the code is typed the
   PIN is saved and **pays immediately**. A passkey, or an authenticator
   code, still works in place of the code. The 24-hour hold is gone.
   Removing the PIN needs no code. Wherever a screen told the person they
   needed a passkey to set a PIN, it now offers the code.

## As built

**On the server** (`api/pin_me.go`, migration `00730_pin_four_digits.sql`):

- `POST /v1/me/pin/code` (`{via?}`: `whatsapp` or `sms`) sends a six-digit
  code to the account's own phone (`user_phones`), by WhatsApp from
  Taskiem's number, else by SMS. It is a phone code of its own kind
  (`phone_codes.purpose = 'pin'`): a sign-in code, a code to delete the
  account or to change the number never sets a PIN, and a PIN code does
  nothing else. It lasts 10 minutes and works once; the usual limits apply
  (five codes an hour to a number, five wrong codes lock the number for an
  hour). An account with no phone gets 409 `no_phone`.
- `PUT /v1/me/pin {pin, code | passkey | totp}`: four digits, not weak; then
  one of the code, a passkey asked for `account.reauth` / `pin.set`, or an
  authenticator code (in a business). It is saved paying at once
  (`pays_from` = now) and audited `pin.set` with `via` (`code`, `passkey`
  or `totp`). With none of them: 403 `proof_needed`, `reauth` listing the
  ways there are. A wrong or used code: 401 `code_wrong`. A session made by
  a code on a new device, of someone with a passkey or an authenticator,
  still proves itself first (`second_proof_required`).
- `GET /v1/me/pin` says `set`, `set_at`, `locked_until`, `digits` (4),
  `ways` (what can confirm a change now: `code`, `passkey`, `totp`),
  `code_to` (the phone, masked) and `renew` (below). The old fields
  `pays_from`, `change_without` and `change_without_until` are gone.
- Paying by PIN no longer refuses `pin_new`. The sign-in moments ago, the
  "first PIN" and the remembered removal no longer change what setting a
  PIN takes.
- `PUT /v1/me/whatsapp/pin` (the older route, behind a passkey or an
  authenticator) takes four digits and pays at once, as before.

**The six-digit PINs.** No pad takes six digits any more, so migration
00730 removes every PIN set before it. Each removal is remembered
(`pin_removals.why = 'four_digits'`, nothing of the PIN), and the person's
PIN settings say so (`renew`): *PINs are now 4 digits. Your old PIN was
removed. Set a new one.* Until they do, approvals that would take the PIN
send the web link, and payments take the passkey. The Down migration does
not bring the old PINs back.

**WhatsApp.** The PIN form (`taskiem_pin`) asks for four digits, labelled
*Your PIN*, *The 4-digit PIN you set in Taskiem*
(`docs/whatsapp-flows/taskiem_pin.json`: **the operator publishes the new
version of the Flow on Meta**, or the form keeps asking for six). The chat
PIN of a person whose chat is their only credential (send *pin*) is set in
that form when none is set, and pays at once: the form reached the
chat's own number, as a code would. Changing it is done in the app or on
the web, with a code to that number. Its words (`chatpin.web`,
`chatpin.set_already`, `chatpin.form`, `signup.pin_hint`) say so in
English, with drafts in Hausa, Igbo, Pidgin and Yoruba to be reviewed.

**The web** (`web/src/pages/Account.tsx`, `web/src/lib/pin.ts`): Account ›
Your PIN takes the PIN twice (four digits, weak and mismatched ones said
before anything is sent), then **Send me a code**; the code's box says
where it went; **Set PIN** saves it. With a passkey in the browser the
button is **Set PIN with my passkey**, and **Use a code to my phone
instead** is offered; with an authenticator only, its code. With no phone
and no passkey: *To set a PIN, add your phone number above*. The **Pay
sheet** (`PaySheet.tsx`) now takes the PIN as well: when the server offers
it (no passkey in this browser, or the passkey put away), a PIN field says
what it may pay now; a wrong PIN is typed again; a refusal the PIN cannot
get past (locked, over its limit, a changed account) is said, and paying
again asks for the passkey.

**The app** (`mobile/lib/screens/you_pin.dart`): the sign-up step **Set
your PIN** and Settings › PIN share one form: four boxes twice, then the
way to confirm: **Send me a code** (then six boxes for it, *Sent to
+234••••••0000 on WhatsApp*, **Send the code again**), or **Confirm with
your passkey and save** where this phone has the passkey (with **Use a
code to my phone instead**), or an authenticator code. A phone with no
passkey now sets and changes the PIN with the code; before, it could not.
With no phone and no passkey: *Add your phone first*. The PIN page shows
`••••`, when it was set, *Up to ₦100,000 a payment*, and a lock; the old
PIN's removal is said. The Pay sheet's pad has four boxes.

**The app's order (2 December 2026).** On the phone, a payment is confirmed
with the fingerprint first, then the PIN, and only then the passkey
([chat-pay-people.md](chat-pay-people.md#how-a-payment-is-confirmed-in-the-app-2-december-2026)):
the Pay page asks the server with no proof as it opens, and when `pin` is
offered the PIN is the way, whether or not the phone has a passkey; its pad
slides in on its own sheet when Pay is tapped (the founder, 2 December
2026), never before. **Withdrawals take the PIN too** (2 December 2026):
`POST /v1/receive-money/withdraw` takes `pin` (or a passkey or code for
`receive_money.withdraw`), and wrong ones count with every other PIN try.
A PIN that cannot pay (`no_pin`, `pin_locked`, over its limit, a changed
account, the owner's OK) is said in one line before the passkey is asked
for: the server's no-proof answer now carries `pin_why` and `pin_words`.
The web keeps the passkey first.

**Tests.** Go with the database: `TestMePin` (no way to prove, a code
asked for and typed, a wrong one, one from sign-in refused, used once, a
passkey, the audit's `via`, removal, `renew`), `TestPayByPin` and its
WhatsApp form (four digits, a PIN set a minute ago offered at once, a
locked one), the chat PIN, approvals by PIN and the second proof with
four digits; the migration up and down. Web: vitest (`pin.test.ts`),
Playwright `pin.spec.ts` (a code by the fake WhatsApp, at 390 and 360 px,
axe in both themes) and the Pay sheet's PIN in `payments.spec.ts`. App:
`pin_test.dart`, `pay_test.dart`, `settings_test.dart`, the pictures
`pin-step` and `pin-settings` drawn again, large text and targets.

## After the security audit (11 December 2026)

The audit found four things wrong with a four-digit PIN as it stood
(AUTH-5, PAY-7, DATA-9, SQLB-2). The founder kept four digits and chose a
stronger lock. This section replaces what is said above about the lock,
the hold and how the PIN is kept.

**The lock lengthens, then the PIN is switched off.** Wrong tries are
counted from the last right PIN, across every place the PIN is typed (the
Pay sheet, withdrawals, the wallet, WhatsApp's form).

| Wrong tries | What happens |
| --- | --- |
| 5 | Locked for 15 minutes |
| 10 | Locked for 1 hour |
| 15 | Locked for 1 day |
| 20 | The PIN is switched off |

While it is locked or off, the right PIN opens nothing and nothing is
counted. A PIN that is off stays off until the person sets a new one
(`PUT /v1/me/pin`) with a passkey, an authenticator code, or a code to
their phone. A right PIN starts the count again.

**The person is told.** At the first lock (the fifth wrong try) and when
the PIN is switched off, the person gets a message on their chat apps, an
email and a push to their phones. It goes to the account's own channels,
not only to the place the tries came from. Each is recorded in every
business the person belongs to (`pin.locked`, `pin.off`). The words are in
English only for now.

**A PIN set after only a code waits 24 hours.** A PIN set or changed
behind a passkey or an authenticator code pays at once. A PIN set after
only a code to the phone, or from the chat itself, pays and approves
nothing for 24 hours. `GET /v1/me/pin` says when in `pays_from`. A try
inside the wait is refused `pin_held` and is not counted. Waking a
sleeping chat with the PIN is not held: it moves no money. This brings
back the hold that decision 2 above removed. A reset after the PIN was
switched off follows the same rule.

**How the PIN is kept.** The database no longer holds a hash of the PIN.
Four digits are only 10,000 values, so anyone with a copy of the table
could try them all. The server now keys the PIN with a secret of its own
(`TASKIEM_PIN_KEY`, 32 bytes; [operations](../operations.md)) and stores
only that keyed value (HMAC-SHA-256 of the person and the PIN). The key is
in the server's configuration, never in the database. Without the key no
PIN can be set or checked (503 `pin_unavailable`): nothing falls back to
an unkeyed value. If the key is lost or changed, every PIN must be set
again.

**The check is the database's.** One function (`taskiem_pin_try`) compares
the keyed value and counts the try under the PIN's row lock. Nothing the
application can call returns the kept value. Each PIN function also
refuses a call for a person other than the one the session is scoped to.

**Old PINs.** Migration `01521_pin_keyed_lock.sql` removes every PIN set
before it, because nothing of the PIN was kept to key. People set a new
one.

**New answers.** `GET /v1/me/pin` adds `pays_from` and `switched_off`.
PIN refusals add `pin_off` and `pin_held` beside `pin_wrong`, `pin_locked`
and `no_pin`; the no-proof answer's `pin_why` can be either.

**What stays.** Four digits; the weak-PIN rule; ₦100,000 a payment and
₦200,000 a day; passkey only for a changed account, the owner's OK and
lists.

**What this does not stop.** A right PIN resets the count. Someone who
holds a session and guesses slowly, four tries between each time the
owner types their own PIN, is not locked out. The person is still told at
the first lock. Someone with a stolen session can also lock or switch off
the owner's PIN on purpose; the owner sets it again. Both were accepted.

**Tests.** `TestPinLockLengthensAndThenThePinIsOff`,
`TestPinSetByAPhoneCodeWaitsADayToPay`,
`TestPinAndPayKeyFunctionsCheckTheCaller` (`api/pin_guard_test.go`), and
`TestMePin` and `TestPayByPin` changed to match.

## Safety

Since 11 December 2026 a PIN set with a code waits 24 hours, and the lock
lengthens (the section above). What follows is as it was decided on 25
November 2026.

The PIN now stands on the phone number: whoever can read a code sent to it
can set a PIN and pay up to ₦100,000 at once (₦200,000 a day). That was
the founder's choice for people with no passkey. What still holds: a code
is good for the PIN only, once, for 10 minutes, and five wrong codes lock
the number for an hour; a session started on a new device by a code, for
someone with a passkey or an authenticator, proves itself before it can
ask for one; a changed account, the owner's OK and lists stay passkey
only; every PIN set is audited with how it was confirmed.
