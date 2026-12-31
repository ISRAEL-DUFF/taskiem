# 0086: Two of the staff can send back money in a wallet nobody holds

Date: 2026-12-28 · Status: Accepted (agreed by the founder, in the admin platform plan) · Amends: [0027](0027-operator-console.md)

## Context

Money can reach a Taskiem wallet that no business or person holds any more, and an account closed by moderators can leave money behind. Taskiem raises an alarm for each. Until now the only way on was to write to iswallet and wait, and nothing said whether the money had really gone.

## Decision

1. **Taskiem sends it itself**, with its own key at iswallet, only out of a wallet nobody holds. A wallet someone holds is never paid from: what came in is recorded for its holder instead, which one person may do since no money moves.
2. **Staff do not choose where a payment goes back to.** iswallet's records say who paid: a bank account, or another Taskiem wallet.
3. **What a closed account leaves goes to its person only.** The bank says whose account it is, and at least two of the names on the wallet must be in it (the only one, when it has one). While other people's payments sit in the same wallet, those go first.
4. **Two people**; an Owner who is alone waits a day ([0082](0082-one-owner-acts-alone.md)).
5. **Once.** Each has one key at iswallet. After a lost answer iswallet is asked what became of it before it is sent again.
6. **Holds count** ([0085](0085-payments-out-on-hold.md)): everyone's, and one on the wallet's old holder.
7. **The account number is sealed** until the money arrives, then forgotten. Staff see the bank, the last four digits and the name the bank gives.

## Alternatives considered

- **Keep asking iswallet to do it.** Still the way when their records do not say who paid.
- **Let staff type any account.** Rejected: it would be a way to pay oneself.
- **Match one name only,** as a person's own withdrawals do. Rejected: a surname is shared by many, and here nobody signed in with a passkey to ask.

## Consequences

- The bank's fee comes out of what is sent.
- A name written very differently at the bank is refused, and iswallet pays that one.
