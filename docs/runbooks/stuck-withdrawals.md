# Stuck withdrawals and payments on You

For Finance: a person says money they withdrew, sent or spent from their own wallet is "being checked" and stays so ([personal money](../spec/personal-money.md)). A business settles its own on its run's page; a person's wallet has no team, so we do it, on **Money alarms** in the [operator console](../operator-console.md#money-alarms).

**The rule: iswallet's records decide, not the person and not us.** Taskiem asks iswallet by the key the payment was sent under, and settles it with the answer. It never sends money, and never sends a payment again.

When the console cannot be reached, `taskiem payments` does the same on the server (run it alone for its usage).

## Steps

1. **Find it** under **Stuck on their way out of people's wallets**. Each shows what it is (a withdrawal, a payment, a purchase), the amount, the bank with the account's last four digits, since when, and why it is stuck:
   - *it may or may not have left*: iswallet's answer never reached us, and the payment waits;
   - *it left, and the bank never said how it ended*: iswallet took it, and no word came before its time ran out.

   Match the person's amount, bank and time to a row. One that is "something that is not a payment" cannot be settled this way: ask an engineer.
2. **Ask iswallet** says what iswallet has, and changes nothing.
3. **Ask to settle it**, with why: "Ticket 12: asked by the person". Someone else in Finance, or an Owner, approves it in Requests; for an Owner who is alone it waits a day instead. Then Taskiem asks iswallet again, and:

| iswallet says | What happens |
|---|---|
| It paid it | Settled as paid, and on the person's Transactions |
| It failed or came back | Settled as failed: the money is in the wallet |
| It has no record of it | Nothing left the wallet: settled as failed. Believed only 15 minutes after it was sent, and only when our key can read that wallet |
| It took it, and does not know the end | A payment that was waiting goes back to waiting for the bank. One whose time ran out is refused: step 4 |
| It cannot say (down, or an answer we do not trust) | Refused; nothing changes. Try later |

The person is told how it ended, on their phone and in the app. A failed one stops counting in the day's limit, and they may try again.

4. **Only when iswallet's own records do not say.** Write to iswallet with the payout's id (it is in iswallet's answer). When they answer, ask to settle it with what they told you, and say who told you and when:

   "Ada at iswallet, email of 3 January: returned by the bank"

   What they told us is refused if their records say something else. One settled as paid on their word has no line on Transactions until iswallet's own event comes.

## What is kept

Each settlement is in the person's audit chain and the platform's (`payment.settle`), before anything changes: the run, the amount, what iswallet said, the note, and who approved it (`cli:` and the machine's user name for one settled on the server). Write a note someone else could check later, without the person's account number or phone number.

## What not to do

- Do not settle one by editing the database, or with a business's resolve: neither writes the person's Transactions or tells them.
- Do not tell the person to try again before it is settled: the first may still arrive.
