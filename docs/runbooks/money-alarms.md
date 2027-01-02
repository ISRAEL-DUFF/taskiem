# Money alarms

For Finance: something is wrong with money that only a person can put right. (A job that moves or counts money and has stopped is an engineer's: [background jobs](background-jobs.md).) They are on **Money alarms** in the [operator console](../operator-console.md#money-alarms), and Home counts them.

**The rule: an alarm stays up until someone deals with it and says how.** Closing one moves no money. Do what is owed first, then close it.

## Who is told

- **On a single server**, the server's own check, every 5 minutes, sends an email or a webhook message to the alert address given at setup (`ALERT_EMAIL`, `ALERT_WEBHOOK`; [the single server](../vm.md)), once, when something new comes up. With neither set, nobody is told: run `taskiem-vps setup` and give one.
- **On Kubernetes**, Prometheus's rules raise `TaskiemBusinessChargedTwice`, `TaskiemMoneyNoOwner`, `TaskiemClosedAccountMoney`, `TaskiemRecordsDiffer`, `TaskiemAppPaymentUntold`, `TaskiemGroupMoneyBack` (tickets) ([alerts](../reliability.md#alerts)).

The messages say what happened and how many, never who or how much.

## Steps

1. **Money alarms** lists each open alarm with when, the amount and and what to look it up by. When the console cannot be reached, `taskiem alarms` lists them on the server: `sudo docker compose --project-directory /opt/taskiem exec taskiem /taskiem alarms`.
2. Deal with it, as below.
3. **Close it** with how it was dealt with: "Refunded on Paystack, 3 January, ticket 12". The note is kept in the platform's audit chain (`money.alarm.close`), with who closed it. Write what someone else could check later, without a person's name, account number or phone number.

The same payment heard again never raises a second alarm, open or closed. Test money raises none.

### A business is owed a payment back

A business's payment to Taskiem is not Taskiem's to keep. `why` says which: another payment had paid the invoice already (`already_paid`; `paid_reference` is the one that counted), it was cancelled (`cancelled`), the business is closed (`closed`), or the payment was of another amount than the invoice asks for (`wrong_amount`). It changed nothing on the business's plan.

1. **Open the payment** from the alarm. It says how much is owed back.
2. It brought more than the invoice asks for, and the business wants its plan: **Count it as paid**, and only the rest goes back.
3. Ask to **send it back**; someone else approves. Taskiem asks the payment company, tells the owners, and closes the alarm.

Two more come from a refund that was sent:

- `refund_failed`: the payment company did not take it, or gave it up. The payment says why in its words. "Insufficient balance": Taskiem's balance there is empty, so wait for the next payments or top it up. On Flutterwave, sending back a part must first be allowed on its dashboard (Settings, Business preferences, Security). Then ask to send it again. When it goes no other way, pay the business by a transfer and write it down as sent by hand.
- `refund_unknown`: its answer was lost, and it does not list the refund. **Never send another first.** Look for the refund on the company's dashboard by the payment's reference, then say on the payment's page whether it went.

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
- **Two amounts**: a fee Taskiem was not told of, or a plan paid with the wrong amount. For a plan, [send it back](#a-business-is-owed-a-payment-back).
- **Could not be looked at**: Look again. If it fails, an engineer reads the server's log for `checking records`.

Close the alarm once every payment is explained, saying how.

### A company that does not answer for a payment

A person paid in a company's [app](../contracts/app-v1.md#being-paid), and the company's system did not say for 24 hours that it has the payment. The money is in the company's own wallet; Taskiem holds none of it. The person was told to talk to the company, with their receipt; the company's people were told after 15 minutes.

1. Look at the app in **Business apps**: is it closed, or has its system not answered for days?
2. Reach the company with the payment's number (`pay_…`) and its own (`ref`). It does what was paid for and tells the person, or sends the money back (`POST /v1/app/payments/{payment}/refund`). Taskiem does not tell it again by itself.
3. It keeps happening, or nobody answers: **stop the app** in **Business apps**, so that nobody else pays it.
4. Close the alarm with what the company did.

### Money a group owes back

A bill a people's [group was paying together](../spec/pay-together.md) ended, or a payment came too late for it, and the money has not gone back to the person who paid. It is still in the group's own wallet. It goes to the wallet it came from and nowhere else: never to the group, and never to Taskiem. `why` says what stopped it.

1. **A limit, a hold, or too little there**: Taskiem goes on trying by itself, at least once an hour. Look at the hold ([payouts on hold](../operator-console.md#payouts-on-hold)) and lift it when it is over. Too little there: the wallet and the group's own records do not agree, so ask iswallet what left it.
2. **The wallet it came from is closed**: reach the person, and pay them out as for [a closed account holding money](#a-closed-account-holding-money).
3. **The bank never said whether it went**: **never send another first.** Ask iswallet about the transfer with the group's wallet, the amount and the day.
4. Close the alarm with what was done.

### A payment a group agreed to

A people's [group paid a bill together](../spec/pay-together.md), two of them agreed to send it, and it has not gone for a day and a half; or the bank took a larger fee than the bill held. `why` says which, and `bill` names the bill.

1. **It waits** (a limit, a hold, too little there): Taskiem goes on trying by itself, at least once an hour. Lift the hold when it is over ([payouts on hold](../operator-console.md#payouts-on-hold)).
2. **The bank does not say** whether it went or arrived: **never send another first.** Ask iswallet about the payment with the group's wallet, the amount and the day. Once it answers, Taskiem sees it by itself.
3. **The fee was more than the bill left for it**: who was paid has all of it, and the difference came out of other bills' money. Put that much from Taskiem's own wallet into the group's, then set `TASKIEM_ISWALLET_PAYOUT_FEE_KOBO` to what the bank really takes.

## What is not covered

- Deposits to a wallet nobody holds from before these alarms were counted by the day only: `SELECT * FROM app_event_drops WHERE connector IN ('iswallet@1', 'iswallet')`.
