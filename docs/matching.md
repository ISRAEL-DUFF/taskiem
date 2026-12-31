# Matching payments to invoices and orders

Matching decides which invoice or [storefront order](storefronts.md#payments-and-matching) a payment is for. Taskiem looks at every payment the [money log](money-log.md) records as money in and settled, once, and either matches it, suggests where it may belong, or leaves it for a person. It follows [decision 0045](decisions/0045-tally-in-taskiem.md) and the [build plan](spec/invoices-and-money-log.md) (§8, T5); customers' own account numbers, split payments, payer memory and counting what the payer sent follow [decision 0046](decisions/0046-balans-in-taskiem.md) (points 5 to 7) and the [schools plan](spec/schools.md) (§7, B1), and work for every business.

A match is a payment counted towards an invoice or an order, listed on it with how it was matched and why. **Nothing else marks an invoice paid**, and an order is marked paid along the same path whether its own payment check or matching hears of the money first. Money a [counter sale](stock.md#sales) took (its cash takings, or a transfer or terminal sale matched to it) counts for that sale: it is never suggested or matched for an invoice or order. A sale never takes, by its amount alone, money whose reference or words name an invoice or an order; and a sale's money can be taken back from it (**Undo** on the transaction, `POST /v1/money/sales/{id}/undo`, `invoice.manage`): the money is to match again, the sale waits again, and the two are not put together by themselves a second time. The same holds for a transfer counted towards cash a [rider owed](dispatch.md).

## Naira only

Invoices, orders and every total are in naira. Money a service reports in another currency (a card charged in dollars on Paystack) is recorded in the [money log](money-log.md) under its currency and is **never counted as naira**: it is not matched exactly, not suggested, not matched automatically, and a match by hand is refused in plain words (the database refuses a payment part of such an entry too). It waits in **To match** with its currency shown ("USD 50.00", and why it is held), and the Money page says how many such payments are outside its totals. Taskiem does not convert.

## Exact matches

A payment into an account number or payment link Taskiem gave for an invoice ([paying an invoice](invoices.md#paying-from-the-page)) is matched to that invoice at once, with no one asked. Taskiem matches it when the payment service tells it about the payment, or when its own check every 30 seconds finds it, whichever comes first. A second transfer into the same account number, on a payment service that takes one (iswallet's one-time numbers), is its own money log entry and is matched the same way, to the same invoice. Money paid in after the invoice was voided is not counted towards it: it is left for a person in **To match**, and the account is no longer checked.

### More than is due

An invoice counts no more than its total, however the money is matched: a payment of more than is due counts for what is due, and a payment for an invoice with nothing due counts nothing towards it. Taskiem reads what is due under a lock on the invoice, so two payments arriving at once cannot both count in full, and the database refuses a payment that would take an invoice past its total, whoever writes it.

What the invoice did not take stays with the payment:

- **Paid into the account number or link Taskiem gave for the invoice** (a customer who paid twice, paid too much, or sent a second or late transfer into a one-time number): it is the invoice's customer's [credit](#customers-own-account-numbers), shown on their invoices and counted towards the next invoice sent to them. It is also listed under [leaks](leaks.md) as overpaid while any of it is unused, so the owner sees it and can refund it at the payment service instead.
- **Matched by hand, confirmed from a suggestion or matched automatically:** it waits in **To match** with what is left, unless the person left the rest as the customer's credit ([split payments](#split-payments)). Matching to an invoice with nothing due is refused with the reason.

An order takes no more than it has left to pay either, however a person matches the money or it is matched from a suggestion: ₦50,000 matched to an order of ₦9,500 counts ₦9,500 and leaves ₦40,500 in **To match**, and the chat says so. (A deposit order takes up to its whole cost, so a customer who pays it all at once is counted in full.) Money through the order's own checkout page or account number is counted as it came: those ask for the exact amount.

Undoing one of the payments that paid an order together sends the order back to unpaid when what is left is less than it asked for, whichever of them it was; one that leaves enough changes nothing else.

Invoices that counted more than their total before this rule are not changed: they are listed under leaks as overpaid, and are put right by undoing a payment.

A payment through a storefront order's Paystack checkout page (its reference is the one Taskiem gave the page) is matched to that order the same way: when the Paystack event reaches the money log, or when the order's own payment check finds it, whichever comes first. Both write the same money log entry, its match, and the order's move to paid together, under the money's lock and the order's, so the order is matched and marked paid once, and its workflow is started or told once. An order cancelled or expired before its money came, or already paid by other money, is left for a person.

## Customers' own account numbers

A customer can have a permanent account number of their own: a `virtual_account` issued for them on one of the business's connections (for a school, a student's account). Registering it links the connection, the account number and the account's reference to the customer (`POST /v1/customer-accounts`, `invoice.manage`; `invoicing.Invoices.RegisterAccount` in the engine, which issuing students' accounts calls). The same account for the same customer again is the same registration; an account already another customer's, or registered with another number or reference, is refused.

**Giving a customer one.** From any of a customer's invoices, **Give this customer an account number** on **The customer's money** ([invoices](invoices.md#matching)) issues one on a connection that can (`GET /v1/customer-accounts/issuers` lists them with what each needs) or registers one the business already has, with no details typed again (`POST /v1/invoices/{id}/customer-accounts`). In a workflow, `invoices@1` `register_account` does the same for a customer named by key, phone or email ([in a workflow](invoices.md#in-a-workflow)), so "give each customer their own account number" is one step per customer. Every account number is issued on one path (`invoicing.IssueOnRail`: the customer, the name asked for, the wallet, the rail's key derived from the customer and the connection), whether for a customer or a school's student, and is registered as above; issuing again for the same customer and connection answers the account already issued, and the rail is not asked twice. The name asked for is the business's and the customer's, in capitals, shortened from the business's end to the rail's limit, where the rail lets the business name it.

**Who a customer is.** Invoices carry the customer inline, so matching knows a customer by the business's own key for them when the invoice gives one (`customer.key`, such as `student:42`), else by their phone number, else their email, as the pseudonym of their personal data (never the number itself). Invoices with the same key, or without a key and the same phone, are one customer's. Siblings invoiced under their parent's phone are one customer unless each has a key.

Money paid into a registered account is matched **exactly**, with no one asked, when its connection, its account number and its reference all agree with the registration (a payment service that does not say which account number was paid into, as Flutterwave's and Moniepoint's notices do not, is taken at the reference it issued for the account): to the customer's oldest open invoice (sent, part-paid or overdue, by due date, then when sent), as much as is due, then the next, until the money runs out. Each invoice's part says "paid into the customer's own account number" and "the customer's oldest open invoice" (or "what was left after the customer's older open invoices"); reasons never name anyone.

For a customer that is a linked business on Taskiem (customer key `link:<its id>`, [business links](spec/business-links.md#63-one-transfer-matched-on-both-sides)), the money goes first to the open invoice it **names**: an invoice number in what the rail passed on of the payer's note (the credit's description in the money log, taken from the event's `narration` where the rail gives one: Paystack, Flutterwave and iswallet do), or, when the rail dropped the note, the invoice of the buyer's one unpaired payout of that amount from Taskiem to **this** business, sent in the last three days (its pairing token, which `taskiem_link_payout_token` answers: nothing for a payout still waiting to be approved, nothing when two payouts of that amount are in the window, nothing of a payout to another supplier; each question is audited in the buyer's business). The part says "the invoice the payment named", and the buyer's payout is marked paired, only when the token named an open invoice that was paid. What is left goes oldest first as above, passing over invoices the buyer queried (`disputed`); money that names a queried invoice still pays it.

For a school's students, where the school shares family credit (**Schools > Settings**, off by default; [schools](schools.md#brothers-and-sisters)), what is left after the student's own open invoices then counts towards their brothers' and sisters' open invoices (the other students of their family, by admission number), each one's oldest first: "for a sibling (the school shares family credit)". Each part is counted once, however often the money is looked at.

What is left is the customer's **credit**. It is shown on each of their invoices (**The customer's money**, and `GET /v1/invoices/{id}/customer`), and counted towards the next invoice sent to them: when an invoice is sent, the customer's credit pays it first, oldest money first, each part a match of the money it came from ("the customer's credit from an earlier payment"), and then, where the school shares family credit, a brother's or sister's ("a sibling's credit from an earlier payment"); the message sent says what is left to pay, or that nothing is. Undoing a part of a customer's money makes it their credit again, rather than money to match.

A credit naming a registered account by its reference but paid into another account number, paid into a registered account number with another account's reference, or naming the account by its reference without saying which account number it was paid into, is **held** for a person: it waits under **No invoice suggested** in To match with the reason, and nothing is counted. A credit into an account Taskiem does not know is suggested as any other money. Another business's accounts are never looked at.

Issuing students' account numbers registers each one ([schools](schools.md#account-numbers)); credits that never arrive as a webhook are read back from the rail every 15 minutes ([the look-back](schools.md#the-look-back)) and matched the same way.

## Customers' payment links

Money paid through an account number or card link issued from a customer's payment link ([invoices](invoices.md#a-customers-payment-link)) is that customer's, as money into their own account number is: matched **exactly**, with no one asked, to their oldest open invoice or debt, then the next, until it runs out, each part saying "paid through the customer's own payment link"; what is left is their credit. It is counted when the payment service tells Taskiem, or when Taskiem's check every 30 seconds finds it, whichever comes first, and once (the money log has one entry for it either way, and what is counted comes off that entry).

## Split payments

One payment can count towards several invoices and storefront orders (two children's fees, two terms), each part a match of its own, listed on its invoice and undone on its own; undoing one part leaves the others. The parts never add up to more than the payment counts for: the database refuses a part that would, under the lock every writer takes on the payment, so two people splitting it at once cannot count it twice. A further part of the same payment towards an invoice it already counts towards **adds to the first** (a second row, undone on its own; the invoice's paid amount is the sum of its parts not undone), so a person who split too little can give the invoice more without undoing anything. An order takes one payment, so a further part towards the same order is refused as any second payment is. The same match asked for again when nothing is left of the payment changes nothing.

Whenever the customer has more than one open invoice, or the payment is more than is due on the suggested one, To match offers **Split across the customer's invoices…**: the suggested invoice first with as much as is due, then the customer's other open invoices oldest first, each with what is left of the payment while it lasts and the rest with nothing yet, every amount editable. For a school's student whose school shares family credit ([schools](schools.md#brothers-and-sisters), off by default), their brothers' and sisters' open invoices follow, marked as a sibling's; a part for one says "part of one payment split across the family's open invoices, for a sibling (the school shares family credit)". What the parts leave over is kept as the customer's credit (the default; with a sibling's part, the student's), or waits in To match to be matched by hand (left_kobo says how much). In chat the question offers the split only when the payment is more than is due on the suggested invoice, oldest first as before ("It is more than that, so it would be split across the customer's open invoices, oldest first: INV-0101 ₦20,000, INV-0104 ₦30,000, ₦10,000 left as the customer's credit"), the siblings' invoices among them where the school shares family credit, and **Yes, match** matches each part.

**Splitting by hand.** Under **Match to another invoice or order…**, **Split by hand across several…** lists every invoice sent and not yet fully paid and every order waiting for money: tick the ones the payment is for and give each its part; the form shows what is left to match afterwards and refuses parts adding up to more than is left of the payment, as the database does. The rest waits in To match.

Over the API, `POST /v1/money/suggestions/{id}/confirm` and `POST /v1/money/entries/{id}/match` take `{"parts": [{"invoice": "INV-0101", "amount_kobo": 2000000}, {"order": "AK-7QX4KD", "amount_kobo": 300000}], "credit_rest": true}` (credit_rest only when every part is one customer's invoices, or their siblings' where the school shares family credit), and confirm takes `{"split": true}` to split as chat offers it (oldest first); each suggestion of an invoice lists its offered `split` (`parts` suggested first, each with `number`, `due_kobo`, `amount_kobo` and `sibling` where it is one's; `credit_kobo`; `over`, whether the payment is more than is due on the suggested invoice). Without parts, what is left of the payment counts towards the one invoice or order, an invoice taking no [more than is due](#more-than-is-due) on it. A part of more than is due on its invoice counts for what is due, and each answer's `parts` say what was counted.

## Payer memory

When a person confirms a suggestion or matches money by hand to a customer's invoice or storefront order, Taskiem remembers the payer for that customer: their name as the rail sent it and, where the rail gives it, the paying account. An order's customer is known by the pseudonym of their phone, as an invoice's without a key is, so a payer remembered from an order is remembered for that phone's invoices too, and the other way round. Payers are personal data: what the rail sent is kept sealed, and the payer is found again by a pseudonym derived from their name (its words, in any order and case) or account (its digits) with the business's own key. Each business's payers are its own.

The next payment from a remembered payer suggests that customer's open invoices and orders waiting for money with "this payer paid for this customer before" (or "this paying account paid for this customer before"), a strong reason: with the business's **automatic matching** on, a remembered payer's payment made within 3 days of the invoice being sent (or the order placed) is matched on its own when it is the clear best. **Forget this payer** on an invoice's customer (`DELETE /v1/money/payers/{id}`, `invoice.manage`) forgets them, payers remembered from orders included; their next payment is suggested as anyone's. Remembered payers are listed masked unless someone with `pii.reveal` shows them, which is audited; they are listed on the customer's invoices only, so a payer remembered for a customer with orders and no invoice is forgotten over the API.

## What the payer sent

Money counts towards invoices for what the payer sent. Credits are recorded with what the payer sent as their amount (the rails' mappings add the fee back where a rail settles net); an entry recorded as what landed with the fee already taken (`net`) counts for its amount plus its fee (`moneylog.CountableKobo`, and the database's `taskiem_money_entry_countable`). The fee is a cost to the business: the journal posts what landed to the bank, the fee to fees, and the whole amount to what the payment counts towards.

## Suggestions

Any other money in gets up to three suggestions among the business's open invoices (sent, part-paid or overdue) and the storefront orders waiting for money (waiting for their checkout payment, or taken with no online payment and not yet paid, cancelled, expired or decided against). Each suggestion has a score from 0 to 100 and its reasons:

| Reason | Adds |
| --- | --- |
| Same amount as what is due (for an order, what is paid online: the deposit, or the total) | 50 |
| Part of what is due, on an invoice that takes part payments (orders take none) | 15 |
| The payment's reference, or a statement line's description, names the invoice or order ("INV-0104", "inv0104", "AK-7QX4KD") | 40 |
| The payer's name matches the customer's (every word of it, in any order) | 35 |
| The payer shares a name with the customer | 20 |
| The paying account paid for this customer before ([payer memory](#payer-memory)) | 75 |
| The payer (by name) paid for this customer before | 70 |
| Paid within 3 days of the invoice being sent, or the order placed | 15 |
| Within 14 days | 10 |
| Within 60 days | 5 |

The score is the sum of the reasons, at most 100. A remembered payer alone with a payment within 3 days scores 85 (70 + 15), enough to be matched automatically when it is clear; with the same amount it scores 100. A remembered paying account within 14 days scores 85. Invoices and orders scoring under 40 are not suggested. A payment made before an invoice was sent, or an order placed, is never suggested for it. A bank statement's line with a day and no time counts as the end of that day, so money that came on the day the invoice went out is suggested; one suggested only for that, or for a number in the bank's description, waits for a person and is never matched by itself. A suggestion shows only while its invoice or order still takes money. Only the business's own invoices and orders are ever suggested.

Reasons say what matched, never anyone's name: "the payer's name matches the customer's".

## Confirming, rejecting and matching by hand

People with `invoice.manage` work through the suggestions:

- **Confirm** a suggestion: the payment counts towards that invoice or order, and the payment's other suggestions close.
- **Reject** a suggestion: it is not offered again.
- **Match by hand** to any open invoice, or any order waiting for money, when no suggestion fits. An order takes one payment, of at least what is due.

**A school's cash threshold.** Where the business runs [Schools](schools.md#the-second-person) with a cash threshold, money a person entered on Money (cash, or a line of a statement they uploaded) that is at or above it does not count towards an invoice when it is confirmed or matched by hand, or when, with such money already counting towards the same student's invoices without a second person within the current term (and at least the last 24 hours), it reaches the threshold: the match is recorded for a second person with `school.approve` (202, `code: needs_approval`; in chat "Not matched yet: … waits for a second person"), and made when they approve it. Automatic matching leaves such money for a person, and it is never matched exactly to an invoice's account number. Money a payment service reported is never held.

People with `invoice.read` can see the suggestions, orders' included; customers' names are masked (the first letter), unless someone with `pii.reveal` asks to see them, which is audited.

In the web app this is **Invoices > To match**: one card per payment with the invoices and orders it may be for ("Order AK-7QX4KD", with what is due and the customer masked), and below them, under **No invoice suggested**, money that had nothing to suggest or whose suggestions were all turned down. **Match to another invoice or order…** lists both while the business has orders waiting for money.

In chat, an order is asked about as one: "Is this for storefront order AK-7QX4KD, ₦3,000 to pay?", and **Yes, match** answers "Matched to order AK-7QX4KD. It is now paid."

Over the API: `GET /v1/money/suggestions` (each with `target_kind`, `target` such as `order:AK-7QX4KD`, `number`, `due_kobo` and `customer`), `GET /v1/money/unmatched` (the payments left for a person, and the `orders` they can be matched to), `POST /v1/money/suggestions/{id}/confirm` and `/reject`, and `POST /v1/money/entries/{id}/match` with `{"invoice": "INV-0104"}` or `{"order": "AK-7QX4KD"}`; `?reveal=true` with `pii.reveal` on the two lists. Confirming or matching to an order answers with the order and its payments.

A school's families can also say on [their page](schools.md#the-family-page) that they paid some other way: **To match** lists those claims ("Families say they paid", `claims` in `GET /v1/money/unmatched`) beside the money, so the bursar can find the payment they describe and match or post it. A claim never counts as a payment; one the school cannot find is dismissed with a reason.

## Automatic matching

Under **Invoices > Settings**, **Match strong suggestions automatically** is off by default. When on, a suggestion scoring 85 or more is matched without asking, provided the next suggestion for the same payment scores at least 15 less, whether it is for an invoice or an order. Two invoices or orders of the same amount with nothing else to tell them apart are left for a person. An automatic match is listed as matched automatically, with its reasons, and can be undone like any other.

## Undoing a match

**Undo** on an invoice's payment takes the payment out of the invoice: the invoice moves back (to sent, part-paid or overdue), and both the payment and its undoing stay in the invoice's history. The money goes back to be matched. The suggestion that led to the wrong match is not offered again, and the payment's other suggestions are offered again.

**Undo the match** on a storefront order's page (Storefront > Orders, under **Money matched**; `POST /v1/money/order-payments/{id}/undo`, `invoice.manage`) does the same for an order, and the order goes back to unpaid (`received`, or `accepted`). It is refused, with the reason, once the order went on with the payment: when the payment completed the order's checkout (its workflow was started or told it was paid), or when the order has been decided since (accepted, completed, declined, refund due). Cancel or [refund](storefronts.md#refunds) the order instead.

A payment's parts are undone one by one; to move money elsewhere, undo its part first.

## Money that went back

Money can go back to the payer after it counted: the rail returns or reverses a payment (`payment.returned`, a POS sale reversed), or the business refunds it (a refund that settled, `refund.processed`, naming the payment by its reference, or a credit into a customer's account by the rail's own id for it; whether or not the refund was first heard as pending or failed). A transfer into a one-time number that the rail takes back is found by the rail's id for that transfer, so the right one of two is undone. Taskiem takes each such movement once, against the payment it takes back (decided in the [schools plan](spec/schools.md#18-risks-and-open-questions), for every business):

- **its matches are undone**, newest first, each invoice back to sent, part-paid or overdue, with the payment and its undoing kept in the invoice's history ("system:reversal");
- the payment now counts for what it was **less what went back**, in the database too, so nothing can count it again, and it is never anyone's credit: refunded all, it leaves To match ("the money went back to the payer"); refunded in part, what is left is matched again by the permanent-account rule when it was paid into a customer's account (oldest open invoice first), otherwise it waits in To match with the reason "part of this payment went back to the payer; match what is left";
- **the owners are told** (in their notifications, on their linked chat, and on the business's alert channels), and so are the people who match money (those with `invoice.manage`, such as the Bursar), naming the invoices now open again, never anyone's name; once per movement;
- a school's [receipts](schools.md#receipts) for the undone parts are voided, never deleted (the matcher's `Reversed` hook);
- a payment heard to have gone back before it was ever looked at is never offered for matching.

Parts of the payment counted towards storefront orders are left: an order has its own [refunds](storefronts.md#refunds).

Money that went back and names a payment the money log does not have (a refund heard before its payment, or of a payment made before the connection) changes nothing yet: Taskiem looks for the payment again every 15 minutes for 7 days and takes it back when it is found. After that it stops looking and tells the owners once a day per connection ("A refund of ₦1,000 could not be matched to a payment"), so that a payment counted some other way can be undone by hand.

## The money_matches table

Every match, and every undoing of one, is copied to a [kept table](data-tables.md#kept-tables) named `money_matches`, alongside `money_log`:

| Column | Holds |
| --- | --- |
| `match_id` | The match's id |
| `entry_id` | The money log entry it counts |
| `target` | What it counts towards, such as `invoice:INV-0104` or `order:AK-7QX4KD` |
| `amount_kobo` | The amount: for a split, this part's |
| `how` | `exact`, `suggested`, `suggested_auto` or `manual` |
| `by` | Who matched it (a person, or the system for exact and automatic matches) |
| `reasons` | Why, joined with "; " |
| `undoes` | For an undoing, the match it undoes |
| `matched_at` | When |

What money in was said to be when it was not for an invoice ([the spec](spec/money-in-not-for-an-invoice.md)) is a row too, its target `reason:<reason>` (`owner_money`, `loan`, `own_transfer`, `settlement`, `sale`, `not_ours`, `other`; Other's words and the note in `reasons`), its undoing a row naming it, and money to send back, sent back, a row of its own (`sent_back:<the payout's entry>`, or `sent_back:by hand`).

An invoice's paid amount is the sum of its matches that are not undone; an order is paid by one match that is not undone (or by its own payment check, when the money log does not have the payment).

## Money that is not for an invoice

**A payout of our sales** (`settlement`, December 2026) is money a POS or payment company sent for sales already counted when customers paid. It is never income.

- It is offered, and taken, only when there are sales it could be of: settled payments on other connections up to the next day, less the payouts already said. With none the answer is 409 `no_sales`; more than there are, 409 `more_than_sales`. So a shop whose terminal is not connected keeps its payouts as money in.
- *POS settlement* typed as Other, on the page or in chat, is taken as this reason when there are such sales, with the words kept as the note.
- A statement line that names Paystack, Flutterwave or Monnify with a payout word is recognised as one. One that names OPay or Moniepoint is only suggested: people also send ordinary transfers from those.
- Money said to be Other before this existed, in words that read as a payout, is listed once on To match as **counted twice?** (`counted_twice` in `GET /v1/money/unmatched`). Nothing changes until someone answers (`POST /v1/money/settlements/review`, audited).

Money in that was not for an invoice, an order or a sale can be said to be the owner's money, a loan, from our own account, a sale with no invoice, not ours (to send back), or Other in the business's own words, for all that is left of it or a part, by anyone who may match money (`POST /v1/money/entries/{id}/explain`). It counts like a match: it leaves To match, closes its suggestions, is never a leak, and can be undone (the money comes back as it was). A split may end with **the rest is not for an invoice** (`rest` on match and confirm), under the same lock: matches and explanations never add up to more than the payment. Money that went back undoes explanations with matches. To match says of each payment whether it **could be owed** and why, and lists money **to send back** until it is sent back. See [the spec](spec/money-in-not-for-an-invoice.md#as-built-phase-1).

## Not yet

- An order paid after acceptance is not suggested until its payment link is made: its workflow sends the link and waits for that payment.
- Money matched to an order by bank transfer has no Paystack payment to refund: an order declined after it is refunded by the business itself.
- Seeing and confirming orders' suggestions uses the invoice permissions (`invoice.read`, `invoice.manage`), not `storefront.manage`.
- A customer's credit can be used only by the next invoice sent to them (or a sibling's, where the school shares family credit), or matched by hand; it cannot yet be refunded from Taskiem.
- Two partial refunds of one payment are one movement in the money log (a refund is known by the payment it refunds), so only the first one's amount is taken back.
- Payers remembered for a customer who has orders but no invoice have no page to be listed or forgotten on (the API forgets them).
- Leaks, statements, cash and expenses come in the next milestone (T6).
