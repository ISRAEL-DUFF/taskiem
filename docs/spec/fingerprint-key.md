# Paying by fingerprint: a key on this phone

Status: built (25 November 2026). The founder's decision 3 of that day: the
fingerprint is its own way to approve a payment, separate from the passkey
and the PIN.

## What it is

A person turns it on in the phone app, in Settings, or from the Pay sheet.
The app makes a key pair in the phone's secure hardware (the Android
Keystore, StrongBox where the phone has it; the iPhone's Secure Enclave),
which can be used only after the phone's own fingerprint or face check. The
private key never leaves the phone. Its public key is sent to Taskiem and
kept for that person and that phone. When a fingerprint or face is added to
or removed from the phone, the phone throws the key away, and the person
turns it on again.

To pay with it, Taskiem gives the phone words that name one payment (its id,
its amount and a one-time number), good once for two minutes. The phone asks
for the fingerprint, signs the words with the key, and Taskiem checks the
signature with the public key it kept.

The web has no fingerprint: it pays with a passkey or the PIN. It lists the
phones the fingerprint is on for, and removes them.

## What it pays

| | PIN | Fingerprint | Passkey |
| --- | --- | --- | --- |
| One payment | ₦100,000 | ₦500,000 | the role's limit |
| A day, every business together | ₦200,000 | ₦1,000,000 | the role's limit |

The limits are fixed in the server, beside the PIN's
(`api/payments_fingerprint.go`), as the PIN's are: they are the person's,
across every business they pay for, not a business's setting. The role's
own limits apply too; over them the owner's OK is asked, and the
fingerprint never leads to that.

Like the PIN, it never pays:

- a payment to an account changed since it was last paid;
- anything that would wait for the owner's OK;
- a row of a list (a batch).

Those take the passkey.

## Turning it on

**Since 11 December 2026 turning it on needs a passkey, and nothing
else.** The fingerprint key pays five times what the PIN pays. So nothing
weaker than a passkey may make one: not the PIN, not a code to the phone,
not an authenticator code (the security audit of 11 December 2026, PAY-6).
A person with no passkey adds one first. Someone signed in by a code on a
new phone proves that phone first, as for every other way in. Turning it
off needs nothing.

Before that date it took what setting the PIN took: a passkey, an
authenticator code, the PIN, or a code to the phone. Keys turned on that
way cannot be told apart, so migration `01522` removes every key; people
turn it on again.

The founder's decision allows one more way: a key the person already has
on another phone. It is not built. A key lives in one phone and cannot
sign for another phone's new key without a flow in the app that does not
exist yet.

**Attestation (MOB-11).** A phone may send what its secure hardware says
of the key with the request (`attestation`): on Android the key's
certificate chain (`android-key`), on an iPhone the App Attest object
(`apple-appattest`). It is kept beside the key and named in the audit. No
database function reads it back: the functions' role may write it and not
read it (migration 01600). An
Android chain must be of the very key sent, or the request is refused. It
is recorded, not yet required: the chain is not checked up to Google's
root, and the app does not send one yet.

## As built

Server:

- Migration `00740_pay_fingerprint.sql`: `pay_keys` (person, phone, phone's
  name and platform, the ECDSA P-256 public key, when turned on and last
  used; one key a phone) and `pay_key_challenges` (the hash of the words,
  the key, the payment, two minutes), both reached only through their
  functions; `payments.confirmed_with` may be `fingerprint`, and
  `taskiem_fingerprint_paid_today` counts the fingerprint's own day; the
  phone codes' purposes gain `pay_key` (added to whatever list is there).
- `GET /v1/me/fingerprint`: the phones, the limits, what is left today,
  and the ways to prove turning it on (`passkey`, or none). `POST
  /v1/me/fingerprint` turns it on for a phone (`public_key`, `device`,
  `passkey`, and `attestation` when the phone has one). `POST
  /v1/me/fingerprint/code` is gone since 11 December 2026;
  `DELETE /v1/me/fingerprint/{id}` removes a phone (`api/fingerprint_me.go`).
- `POST /v1/payments/{id}/fingerprint` gives the words to sign (refused
  `fingerprint_limit`, `fingerprint_passkey_only` or `no_fingerprint`);
  `POST /v1/payments/{id}/fingerprint/confirm` checks the signature and
  sends the payment as the passkey's confirm does, the payer's own OK given
  with step-up `fingerprint` (refused `fingerprint_expired` for words used,
  old, or for another payment or key; `fingerprint_wrong` for a signature
  that does not check) (`api/payments_fingerprint.go`). These are routes of
  their own: the passkey's and the PIN's confirm are unchanged.
- Audited: `fingerprint.add` (how it was proved), `fingerprint.remove`,
  `fingerprint.pin.fail`, `payment.fingerprint.fail`, and `payment.confirm`
  with `step_up: fingerprint` and the key.

The phone app:

- `lib/app/pay_key.dart`: the key, through the `biometric_signature`
  plugin (MIT; ECDSA P-256, signatures over SHA-256; its own R8 rules ship
  with it; the app's `MainActivity` is already a `FlutterFragmentActivity`).
  The key is invalidated when the phone's fingerprints or faces change, and
  cannot be used with the phone's screen-lock PIN instead.
- Settings › Fingerprint (`lib/screens/you_fingerprint.dart`, from You's
  Settings and the business's Settings): this phone on or off, what it
  pays and what is left today, and every phone it is on for, each with
  Remove.
- The Pay sheet, and every other place the app confirms a payment
  (`lib/chat/pay_confirm.dart`): **the fingerprint first, then the PIN,
  then the passkey** (2 December 2026; [chat-pay-people.md, How a payment
  is confirmed in the app](chat-pay-people.md#how-a-payment-is-confirmed-in-the-app-2-december-2026)).
  With a key on this phone, Pay uses the fingerprint for a payment within
  ₦500,000 that is not to a changed account or a row of a list ("Pays with
  your fingerprint", with "Use PIN instead" and "Use passkey instead" where
  they can pay it). When the server refuses (its day's limit, the owner's
  OK), the sheet goes on to the PIN pad, or to the passkey with one line
  why. With no key, and a phone with a fingerprint or face set up, "Pay by
  fingerprint from now on" turns it on there and then. The web keeps the
  passkey first.

The web: Account › Fingerprint on your phones lists the phones and removes
them (`web/src/pages/PayFingerprint.tsx`).

## Not done

- Attestation is kept when sent but not required. Still to do: the app
  sending it, checking an Android chain up to Google's root (and that the
  key needs the fingerprint each time), and checking App Attest.
- Turning it on with a key on another phone.
- WhatsApp has no fingerprint: its form stays the PIN's.
