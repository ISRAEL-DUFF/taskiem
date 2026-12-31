# Stuck payments

For Finance: money that left a person's wallet or a business's account, or may have, and nobody knows how it ended. The person sees "being checked" ([personal money](../spec/personal-money.md)); the business sees a run that waits for someone, or a payment whose outcome is unknown. We settle both, on **Money alarms** in the [operator console](../operator-console.md#money-alarms).

**The rule: the payment company's records decide, not them and not us.** Taskiem asks it (iswallet for a Taskiem wallet; Paystack or another for a business's own account) by the key the payment was sent under, and settles it with the answer. It never sends money, and never sends a payment again.

When the console cannot be reached, `taskiem payments` does the same on the server (run it alone for its usage).

## Steps

1. **Find it** under **Stuck payments**. Each shows what it is (a withdrawal, a payment, a purchase, a supplier's bill, a workflow's payment), whose it is if a business's, the amount, the bank with the account's last four digits, since when, and why it is stuck:
   - *it may or may not have left*: the answer never reached us, and the payment waits. A business can settle this one too, on its run's page;
   - *it left, and the bank never said how it ended*: the company took it, and no word came before its time ran out.

   Match their amount, bank and time to a row. One that is "something that is not a payment" cannot be settled this way: ask an engineer.
2. **Ask** says what the company's records have, and changes nothing.
3. **Ask to settle it**, with why: "Ticket 12: they asked". Someone else in Finance, or an Owner, approves it in Requests; for an Owner who is alone it waits a day instead. Then Taskiem asks again, and:

| The company says | What happens |
|---|---|
| It paid it | Settled as paid, and in their Transactions or money log |
| It failed or came back | Settled as failed: the money is back where it left |
| It has no record of it | Nothing was sent: settled as failed. Believed only 15 minutes after it was sent, and only when our key can read that wallet |
| It took it, and does not know the end | A payment that was waiting goes back to waiting for the bank. One whose time ran out is refused: step 4 |
| It cannot say (down, or an answer we do not trust) | Refused; nothing changes. Try later |

The person, or the business's owners, are told how it ended. A person's failed one stops counting in the day's limit, and they may try again.

4. **Only for money out of a Taskiem wallet, when iswallet's own records do not say.** (A business's own Paystack or other account is between it and them: ask the business to write to them, and settle it once the records say.) Write to iswallet with the payout's id (it is in iswallet's answer). When they answer, ask to settle it with what they told you, and say who told you and when:

   "Ada at iswallet, email of 3 January: returned by the bank"

   What they told us is refused if their records say something else. A person's settled as paid on their word has no line on Transactions until iswallet's own event comes.

## What is kept

Each settlement is in the audit chain of the person or the business and the platform's (`payment.settle`), before anything changes: the run, the amount, the company and what it said, the note, and who approved it (`cli:` and the machine's user name for one settled on the server). Write a note someone else could check later, without an account number or phone number.

## What not to do

- Do not settle one by editing the database: it writes no line of the money, and tells nobody.
- Do not look for a payment here that a business's own workflow ended by itself after the bank stayed silent: only withdrawals, sweeps, payments to people, bills and purchases are followed past the end of their run.
- Do not tell them to try again before it is settled: the first may still arrive.
