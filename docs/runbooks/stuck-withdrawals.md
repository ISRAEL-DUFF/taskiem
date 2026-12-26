# Stuck withdrawals and payments on You

For an engineer: a person says money they withdrew, sent or spent from their own wallet is "being checked" and stays so ([personal money](../spec/personal-money.md)). A business settles its own on its run's page; a person's wallet has no team, so we do it, with `taskiem payments`. Until the operator console has a page for this, support passes these to an engineer.

**The rule: iswallet's records decide, not the person and not us.** The command asks iswallet by the key the payment was sent under, and settles it with the answer. It never sends money, and never sends a payment again.

It needs what the server needs: run it where the server runs, with its environment (its database, its secrets and Taskiem's own iswallet keys).

## Steps

1. **List them.** `taskiem payments stuck` shows each one's run, what it is (a withdrawal, a payment, a purchase), the amount, the bank with the account's last four digits, since when, and why it is stuck:
   - *it may or may not have left*: iswallet's answer never reached us, and the payment waits;
   - *it left, and the bank never said how it ended*: iswallet took it, and no word came before its time ran out.

   Match the person's amount, bank and time to a row. An `other` row stopped at something that is not a payment: the command does not settle it.
2. **Ask iswallet.** `taskiem payments check RUN` says what iswallet has, and changes nothing.
3. **Settle it.** `taskiem payments settle RUN --note "Ticket 12: asked by the person"`. It asks again, then:

| iswallet says | What happens |
|---|---|
| It paid it | Settled as paid, and on the person's Transactions |
| It failed or came back | Settled as failed: the money is in the wallet |
| It has no record of it | Nothing left the wallet: settled as failed. Believed only 15 minutes after it was sent, and only when our key can read that wallet |
| It took it, and does not know the end | A payment that was waiting goes back to waiting for the bank. One whose time ran out is refused: step 4 |
| It cannot say (down, or an answer we do not trust) | Refused; nothing changes. Try later |

The person is told how it ended, on their phone and in the app. A failed one stops counting in the day's limit, and they may try again.

4. **Only when iswallet's own records do not say.** Write to iswallet with the payout's id (`check` prints it). When they answer, settle it with their word, and put who said it and when in the note:

   `taskiem payments settle RUN --iswallet-told-us not-paid --note "Ada at iswallet, email of 3 January: returned by the bank"`

   What they told us is refused if their records say something else. One settled as paid on their word has no line on Transactions until iswallet's own event comes.

## What is kept

Each settlement is in the person's audit chain and the platform's (`payment.settle`), before anything changes: the run, the amount, what iswallet said, the note, and who ran it (`cli:` and the machine's user name). Write a note someone else could check later, without the person's account number or phone number.

## What not to do

- Do not settle one by editing the database, or with a business's resolve: neither writes the person's Transactions or tells them.
- Do not tell the person to try again before it is settled: the first may still arrive.
