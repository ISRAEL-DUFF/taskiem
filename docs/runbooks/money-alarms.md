# Money alarms

For Finance, and an engineer for the jobs: something is wrong with money that only a person can put right, or a job that moves or counts money has stopped. They are on **Money alarms** in the [operator console](../operator-console.md#money-alarms), and Home counts them.

**The rule: an alarm stays up until someone deals with it and says how.** Closing one moves no money. Do what is owed first, then close it.

## Who is told

- **On a single server**, the server's own check, every 5 minutes, sends an email or a webhook message to the alert address given at setup (`ALERT_EMAIL`, `ALERT_WEBHOOK`; [the single server](../vm.md)), once, when something new comes up. With neither set, nobody is told: run `taskiem-vps setup` and give one.
- **On Kubernetes**, Prometheus's rules raise `TaskiemBusinessChargedTwice`, `TaskiemMoneyNoOwner`, `TaskiemClosedAccountMoney`, `TaskiemRecordsDiffer` (tickets) and `TaskiemMoneyJobStopped` (a page) ([alerts](../reliability.md#alerts)).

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

1. **Look it up**, on the alarm. It says whose wallet it is and what can be done ([the console](../operator-console.md#money-to-send-back)).
2. Someone holds it: **Record it**. If that says iswallet does not have it, the business may have lost its connection: an Engineer puts it back ([iswallet's runbook](iswallet-platform.md#events-for-a-wallet-no-business-holds)), then record it again.
3. Nobody holds it: ask to **send it back** to who paid it, and someone else approves.
4. iswallet does not say who paid: write to them with the reference and the wallet's id, and close the alarm with what they did.

### A closed account holding money

Moderators closed a person's account and its wallet was not empty. `why` says what we knew at that moment: `wallet_money` (it held the amount shown), `wallet_sending` (a withdrawal was on its way) or `wallet_unknown` (iswallet did not answer). The money is still the person's.

1. Read why it was closed, on the person's page. For fraud, or when a lawful request asks about them, ask the founder before anything is paid.
2. **Look it up**, on the alarm. Nothing in it: close the alarm and say so.
3. Ask the person for a bank account in their own name, make sure it is them, and ask to **send it** there. Someone else approves.
4. The bank gives another name, or Taskiem no longer knows the wallet's: iswallet pays it out. Write to them, and close the alarm with what they did.

### A day of records that does not agree

The [records check](../operator-console.md#records-check) compared a day with iswallet or Paystack, looked twice, and something still differs. **Records check** in the console lists each payment with the company's id for it.

- **In, and Taskiem does not have it**: **Look again**, which reads the wallet's missed payments back first. If it still differs, ask iswallet about the reference.
- **Out, and Taskiem does not have it**: look in the stuck payments first. If it is not there, Taskiem did not ask for it: ask iswallet at once who did, and [stop payouts](../operator-console.md#payouts-on-hold) of that wallet until they answer.
- **Taskiem has it and the company does not**: ask the company about the reference. The business's list says something that may not have happened.
- **Two amounts**: a fee Taskiem was not told of, or a plan paid with the wrong amount. For a plan, refund it on Paystack and tell the owner.
- **Could not be looked at**: Look again. If it fails, an engineer reads the server's log for `checking records`.

Close the alarm once every payment is explained, saying how.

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
- A payment to Taskiem of the wrong amount (`mismatch`) raises no alarm at once: the [records check](../operator-console.md#records-check) finds it the next morning, on Paystack only ([billing](../billing.md)).
- Deposits to a wallet nobody holds from before these alarms were counted by the day only: `SELECT * FROM app_event_drops WHERE connector IN ('iswallet@1', 'iswallet')`.
