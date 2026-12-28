# Money alarms

For Finance, and an engineer for the jobs: something is wrong with money that only a person can put right, or a job that moves or counts money has stopped. They are on **Money alarms** in the [operator console](../operator-console.md#money-alarms), and Home counts them.

**The rule: an alarm stays up until someone deals with it and says how.** Closing one moves no money. Do what is owed first, then close it.

## Who is told

- **On a single server**, the server's own check, every 5 minutes, sends an email or a webhook message to the alert address given at setup (`ALERT_EMAIL`, `ALERT_WEBHOOK`; [the single server](../vm.md)), once, when something new comes up. With neither set, nobody is told: run `taskiem-vps setup` and give one.
- **On Kubernetes**, Prometheus's rules raise `TaskiemBusinessChargedTwice`, `TaskiemMoneyNoOwner`, `TaskiemClosedAccountMoney` (tickets) and `TaskiemMoneyJobStopped` (a page) ([alerts](../reliability.md#alerts)).

The messages say what happened and how many, never who or how much.

## Steps

1. **Money alarms** lists each open alarm with when, the amount and what to look it up by, and for an engineer the money jobs. When the console cannot be reached, `taskiem alarms` lists them on the server: `sudo docker compose --project-directory /opt/taskiem exec taskiem /taskiem alarms`.
2. Deal with it, as below.
3. **Close it** with how it was dealt with: "Refunded on Paystack, 3 January, ticket 12". The note is kept in the platform's audit chain (`money.alarm.close`), with who closed it. Write what someone else could check later, without a person's name, account number or phone number.

The same payment heard again never raises a second alarm, open or closed. Test money raises none.

### A business was charged twice

A business paid Taskiem for an invoice that another payment had already paid (`why already_paid`), or that was cancelled (`why cancelled`). The payment changed nothing on its plan.

1. Find the payment by its `ref` on the payment company's dashboard and check that it succeeded. For `already_paid`, `paid_reference` is the one that counted: keep that one.
2. Refund the payment of `ref`, in full, on the dashboard.
3. Tell the business's owner: which invoice, how much, and when the bank should have it.

### Money with no owner

Money reached a wallet under Taskiem's iswallet client that no business or person on Taskiem holds. Taskiem did not record it for anyone.

1. Look for the wallet: `SELECT tenant_id, mode FROM receive_money WHERE wallet_id = '...'` as the admin role. A tenant named "Closed personal wallet" is a person who deleted their account, or whose account was closed. A business there has lost its connection: [iswallet's runbook](iswallet-platform.md#events-for-a-wallet-no-business-holds).
2. Not there: ask iswallet whose wallet it is, by its `owner_ref`.
3. A business's: put its connection back. The look-back then records the money by itself if it is less than 48 hours old; if older, [read its wallet back](../operator-console.md#wallets) from its wallet page.
4. Nobody's any more: ask iswallet to send it back to who paid it. A `transfer:` one came from another Taskiem wallet, `from_tenant`.

### A closed account holding money

Moderators closed a person's account and its wallet was not empty. `why` says what we knew at that moment: `wallet_money` (it held the amount shown), `wallet_sending` (a withdrawal was on its way) or `wallet_unknown` (iswallet did not answer). The money is still the person's.

1. Ask iswallet what the wallet holds now. Nothing: close the alarm and say so.
2. Otherwise iswallet pays it to a bank account in the person's own name, once we agree how with the person. If the account was closed for fraud, ask the founder before anything is paid.

### A money job that stopped

It has not finished a round for 15 minutes to an hour, by the job. The alarm goes by itself when a round finishes: there is nothing to close.

1. Money alarms marks it Stopped, and says why it could not finish when the job said.
2. With an error: fix what it names (most often the database).
3. With none: the job is stuck, or its process is not running. Check that the process is up, then restart it; every job carries on from where it was.
4. `iswallet`: Taskiem's own key at iswallet got no answer for 20 minutes. An error with 401 or 403 means the key was refused: ask iswallet, and put the new one in ([its runbook](iswallet-platform.md)). Anything else: iswallet is down; ask them, and open an incident on the status page if it lasts.
5. Many at once: a process is down. `billing`, `poller` and `schedules` run in the scheduler; the others in the API.
6. A job this installation no longer runs on purpose: `DELETE FROM money_jobs WHERE job = '...'` as the admin role. It is watched again if it ever starts.

One business's work failing does not raise this: the job goes on for the others, logs it, and tells that business where it can.

## What is not covered

- A job that goes round while every business's work in it fails, such as when a payment company refuses all of Taskiem's calls, raises nothing here: the job has not stopped. The server's log has each failure.
- A payment to Taskiem of the wrong amount (`mismatch`) raises no alarm yet: [billing](../billing.md).
- Deposits to a wallet nobody holds from before these alarms were counted by the day only: `SELECT * FROM app_event_drops WHERE connector IN ('iswallet@1', 'iswallet')`.
