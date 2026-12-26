# A business's own bank account on its invoices

Settled with the founder on 18 December 2026 (drawing "Invoice bank account
fallback"). A business with no Taskiem wallet and no payments connection
taking its invoices had no way to be paid on its invoices: its page offered
nothing that worked, and a customer's Pay from wallet was refused ("They
have no Taskiem wallet or account number to pay into from your wallet").
Now it can give its own bank account, and customers pay into that.

## The account

- Set in Invoice settings › Getting paid › Your bank account (`PUT
  /v1/invoice-settings/bank-account`): the bank, the 10-digit account
  number, and the name on it. One per business (`business_bank_accounts`,
  migration 01524).
- Only an owner sets, changes or takes it off, and only by confirming with
  a passkey or an authenticator code: it is where customers' money goes.
  Every owner is told of a change ("Your bank account for payments
  changed: customers now pay into GTBank ••6789").
- The name is the bank's where the business's payments connection can ask
  it (`name_checked`); without a connection the owner types it, and each
  wallet payment into it is still checked by the payer's bank before it
  goes (the confirm sheet shows the bank's name).
- It is used only while nothing else takes the invoice's payment: a
  Taskiem wallet (paid wallet to wallet) or a payments connection (a
  one-time account number) always comes first. A connection that failed
  just now is no reason to send money elsewhere: the account is used only
  when the business has no connection for its invoices.

## Where customers see it

- The invoice's page: "Pay by bank transfer" with the bank, account name,
  account number and the amount due, asking them to put the invoice's
  number in the transfer's description (`taskiem_public_invoice_bank_account`).
- The invoice's PDF: the same, under the total.
- The invoice's card in the customer's chat: `ways_to_pay` has `bank` (in
  place of `transfer`) and `bank_account` the account.

## Paid from a Taskiem wallet

Pay from wallet on such an invoice is a bank transfer from the customer's
wallet into the business's account (`you_pays.to_own_bank`), with the
usual name check, fee and PIN. Taskiem sees it leave the wallet, so once
the transfer goes through the business's money gets a line ("Paid from
Tolu's Taskiem wallet into GTBank ••6789", channel `taskiem/wallet_to_bank`)
and it is counted towards the invoice exactly, as a wallet-to-wallet
payment is: the invoice is paid, the receipt goes to the customer. Counted
once, however often the sweep runs. A transfer the bank sends back
afterwards undoes the count and marks the line sent back.

## Paid another way

Money a customer sends from another bank into the account is not seen by
Taskiem. The customer can say they paid ("I paid another way", the
existing claim), and the business confirms it, or matching counts it where
the business's bank statement comes in.
