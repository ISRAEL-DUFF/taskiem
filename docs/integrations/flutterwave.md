# Flutterwave integration

The connector is `connectors/flutterwave` (`flutterwave@1`), built on Flutterwave's API v3 from its public documentation at developer.flutterwave.com (read 6 October 2026). v3 is Flutterwave's stable version and is not deprecated; v4 is in public beta, and an account uses one version or the other. A v4 connector can follow when v4 is generally available.

## Connection

| Field | |
| --- | --- |
| `secret_key` | `FLWSECK_TEST-…` (test) or `FLWSECK-…` (live); the key selects the mode |
| `webhook_hash` | The secret hash set under Settings → Webhooks |

## Actions

| Action | Endpoint | Class | Notes |
| --- | --- | --- | --- |
| `get_balance` | `GET /balances/{currency}` | read | |
| `list_banks` | `GET /banks/{country}` | read | Also the connection test |
| `resolve_account` | `POST /accounts/resolve` | read | Run before paying a new account |
| `get_transfer_fee` | `GET /transfers/fee` | read | |
| `transfer` | `POST /transfers` | idempotent write | NGN payout to a bank account; returns `NEW` |
| `get_transfer` | `GET /transfers/{id}` | read | |
| `get_transfer_by_reference` | `GET /transfers?reference=` | read | |
| `verify_payment` | `GET /transactions/{id}/verify`, `/transactions/verify_by_reference` | read | Confirm a collection before giving value |
| `create_dynamic_account` | `POST /virtual-account-numbers` (`is_permanent: false`) | unsafe write | An account number for one payment, until `expires_at` (1 minute to about two months; an hour when no time is asked). Amounts are sent in naira. Less than the amount is returned to the payer; more is kept up to the amount and the excess returned. The payment arrives as `charge.completed` with `tx_ref`, the step's key. Flutterwave cannot look the account up by `tx_ref`, so an unknown outcome parks. The `collect_transfer` capability |
| `create_static_account` | `POST /virtual-account-numbers` (`is_permanent: true`) | unsafe write | A customer's permanent account number, which needs their email and BVN or NIN. Its `tx_ref` is `tva_` and the step's key; every transfer into it arrives as `charge.completed` with that `tx_ref` and is the `virtual_account.credited` event (not `payment.received`). No lookup of one account, so an unknown outcome parks. The `virtual_account` capability |
| `list_transactions` | `GET /transactions` (`from`, `to` as dates, `status=successful`) | read | Successful collections between two days, every page, in minor units. The `list_credits` capability keeps the `tva_` ones |

**Amounts.** Taskiem amounts are minor units; Flutterwave v3 uses major units (naira). Its payout `amount` is an integer, so payouts must be whole naira: the connector refuses an amount that is not a multiple of 100 kobo rather than round someone's pay. Fees, which Flutterwave quotes to fractions of a kobo (₦26.875), round up.

**Never twice.** The engine's key is the payout `reference`. Flutterwave refuses a repeated reference ("Payout with this ref already exists"); the connector then finds the payout by reference and reports it. Flutterwave answers a request that timed out on its side with 503 after about 28 seconds, so a 503 on a payout is treated as an unknown outcome (resent with the same reference, which is safe), not as a refusal. A `FAILED` payout fails the step with Flutterwave's `complete_message`. If the account requires payout approval, the output shows `requires_approval` until someone approves it in the dashboard.

## Webhooks

A Flutterwave account has one webhook URL for every event, so there is one trigger, `event`. Set that URL from the workflow's Endpoints tab (`/hooks/{tenant}/connectors/flutterwave@1/event?env=prod&connection=<name>`) and a secret hash in the Flutterwave dashboard, and put the hash in the connection. v3 sends the hash itself in `verif-hash`; Taskiem compares it in constant time. v3 events have no id, so repeats are dropped on event, transaction id and status. Turn on webhook retries in the dashboard (Flutterwave retries three times, 30 minutes apart).

The hash is a secret Flutterwave sends back, not a signature of the delivery, so it does not prove what the delivery says. Before anything is done with a `charge.completed` or `transfer.completed` delivery, Taskiem looks it up at Flutterwave with the connection's own key (`GET /transactions/{id}/verify`, `GET /transfers/{id}`). The id, reference, status, amount and currency must all match what Flutterwave answers. A delivery that does not match, or that Flutterwave does not know, is refused (401) and starts nothing: no run, no money log entry, no invoice or order paid. If Flutterwave cannot be reached the delivery is answered 503, so Flutterwave sends it again. Any other event name is refused. The provider's test deliveries are not looked up.

| Events | Correlation (signal steps wait for `flutterwave@1:event`) |
| --- | --- |
| `transfer.completed` (successful or failed: see `data.status`) | the payout's `reference` |
| `charge.completed` | your `tx_ref` |

Verify a charge with `verify_payment` before giving value, as Flutterwave advises.

## To confirm in the sandbox before go-live

1. That NGN payouts are in naira (every v3 example is in major units, but the field description does not say).
2. How long a reference stays unique.
3. Sandbox payouts stay `PENDING` unless the reference ends `_PMCK`; the engine's references do not, so test settlement with `event` deliveries or Flutterwave's dashboard.

## Customers' account numbers

`virtual_account` opens a static account for a customer (each student, for a school) and `virtual_account.credited` reports each transfer into it, with the payer's name, masked account and bank from the event's `meta_data`. Flutterwave does not document which of `amount` and `charged_amount` is what the payer sent, nor whether `app_fee` is taken from it, so only `amount` is mapped and no fee. The account's name is Flutterwave's to show (the name asked for is sent as `narration`). The facts and open questions are in [schools rail facts](../spec/schools-rail-facts.md#flutterwave).
