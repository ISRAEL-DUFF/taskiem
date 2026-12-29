# Money: everything in it

The Money pages: what comes in and goes out, the business wallet, labels, leaks, receiving money, payouts, things you own and receipts, with their settings, messages and limits.

## Your money at a glance

The Money page: what came in and went out in a period, where it came from, and what needs a look.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Money: in, out and what is left for a period | Screen | Money, Overview | Wallet, Money | Type "/money" | `money/money.md` | To do | `route:/money` `web:pages/Money#MoneyOverview` `phone:chat/money_page#MoneyPage` `phone:chat/money_page#_Money` `chat:money.week` `area:money` |
| Choose the period: today, this week, this month, yesterday, last month, or your own dates | Action | Money, Period | Money, Period | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| A period is at most 400 days | Limit | Money, Period, your own dates | Money, Pick dates | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money still on its way in or out | Screen | Money, Overview | Money, under the total | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money in and out day by day, with See the figures | Screen | Money, Overview, the bars | Money, the bars | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money in by kind: each opens its transactions | Screen | Money, Overview | No | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` |
| Where the money came from: each payment company, bank and cash | Screen | Money, Overview, Where it came from | Money, Where it came from | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Moved, not money in: payouts of your sales, and cash given out at your POS | Screen | Money, Overview, Moved, not money in | Money, Moved, not money in | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `mobile/lib/chat/settlements.dart` |
| Needs a look: leaks, money to match, and money that may be counted twice | Screen | Money, Overview, To look at | Money, Needs a look | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Fees taken and invoices paid in the period | Screen | Money, Overview | Money, In this period | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Sales on each POS terminal | Screen | Money, Overview, By terminal | Money, By terminal | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `mobile/lib/chat/settlements.dart` |
| Name a POS terminal, like "Counter 1" | Action | By terminal, Name or Rename | By terminal, tap the terminal | No | `money/money.md` | To do | `web:pages/MoneyParts#NameTerminal` `phone:chat/settlements#_NameTerminalSheet` `api:PUT /v1/money/terminals` |
| A terminal's name is at most 60 characters | Limit | Name this terminal | Name this terminal | No | `money/money.md` | To do | `web:pages/MoneyParts#NameTerminal` `phone:chat/settlements#_NameTerminalSheet` |
| Cash your riders hold | Screen | Money, Overview, Riders | Money, Riders | No | `money/money.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Only someone who may see invoices can see money | Limit | Money | Money | Taskiem says you cannot see it | `money/money.md` | To do | `route:/money` `phone:chat/money_page#MoneyPage` `chat:money.week` |
| Yesterday's money, each morning from 8:00 (7:00 if you sell online) | Message | No | No | WhatsApp or Telegram | `money/money.md` | To do | `whatsapp:taskiem_daily_summary` `api/money_digest.go` `engine/moneydigest` |
| No morning message for a day when no money moved | Limit | No | No | WhatsApp or Telegram | `money/money.md` | To do | `engine/moneydigest` |
| Last month's money, by email on the 1st | Message | By email, with a link to Money | By email, with a link to Money | No | `money/money.md` | To do | `engine/moneydigest` |
| Last week's money on a card each Monday, from 8:00 | Message | The Taskiem chat | The Taskiem chat | The Taskiem chat | `money/money.md` | To do | `api/chat_money_week.go` `phone:chat/money_week_card#AccountantSheet` |
| Get the week's statement (PDF) from its card | Action | The card on Monday, Get the statement (PDF) | The card on Monday, Statement (PDF) | No | `money/money.md` | To do | `web/src/pages/ChatMoneyWeekCard.tsx` `mobile/lib/chat/money_week_card.dart` |
| Money went back to the payer, so an invoice is open again | Message | The bell | The bell | The chat you linked, for owners | `money/money.md` | To do | `bell:engine/matching/reversals#tellReversed` |
| Money went back, and Taskiem could not find the payment it was for | Message | The bell, for owners | The bell, for owners | The chat you linked, for owners | `money/money.md` | To do | `engine/matching/reversals.go` |
| Is this payment for this invoice? Yes, match or No | Message | No | No | WhatsApp and Telegram, to those who match money | `invoices/match-money-to-invoices.md` | Written | `whatsapp:taskiem_match_question` |

## Transactions

Every payment in and out: find one, see what it was, and take a list away.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Transactions: every payment in and out, newest first | Screen | Money, Transactions | Money, Recent, All transactions | No | `money/transactions.md` | To do | `route:/money/transactions` `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| Search by name, reference or amount | Action | Transactions, the search box | Transactions, the search box | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| Show a period, or your own dates | Action | Transactions, Period | Transactions, Filter, Date | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show money in only, or money out only | Action | Transactions, In or out | Transactions, Filter, Type | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show by status: successful, pending, failed or reversed | Action | Transactions, Status | Transactions, Filter, Status | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show one account only | Action | Transactions, Where | Transactions, Filter, Account | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show what is matched, not matched, or not for an invoice | Action | Transactions, Matched | Transactions, Filter, Matched to an invoice or order | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show one reason of money not for an invoice | Action | Transactions, Reason | Transactions, Filter, what it was | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show sales only | Action | Transactions, Sales | Transactions, Filter, Sales only | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Money in, money out and the net of what is shown | Screen | Transactions, at the top | Transactions, the strip | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| Download the transactions shown: a PDF statement or a CSV | Action | Transactions, Download | Transactions, the download button | No | `money/transactions.md` | To do | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxExportSheet` |
| One transaction: its amount, fee, reference and account | Screen | Transactions, tap one | Transactions, tap one | No | `money/transactions.md` | To do | `route:/money/transactions/:id` `phone:chat/transactions_page#MoneyTransactionPage` `phone:chat/transactions_page#_Transaction` |
| What a payment paid for, and what happened to it | Screen | The transaction, What it paid for | The transaction, What it paid for | No | `money/transactions.md` | To do | `route:/money/transactions/:id` `phone:chat/transactions_page#_Transaction` |
| Match a payment from its own page | Action | The transaction, Match it to an invoice | The transaction, Match | No | `money/transactions.md` | To do | `route:/money/transactions/:id` `phone:chat/transactions_page#_Transaction` |
| Show who paid: the look is recorded | Action | The transaction, Show who paid | The transaction, From, Show | No | `money/transactions.md` | To do | `route:/money/transactions/:id` `phone:chat/transactions_page#_Transaction` |
| Copy a transaction's reference | Action | No | The transaction, Copy | No | `money/transactions.md` | To do | `phone:chat/transactions_page#_Transaction` |
| Share a transaction as a receipt | Action | No | The transaction, Share receipt | No | `money/transactions.md` | To do | `phone:chat/transactions_page#_Transaction` |
| Download a period's money log, invoices or accounting journal as a CSV | Action | Money, Overview, Exports | Money, More, Download as a spreadsheet | No | `money/transactions.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Exports` |
| Invoices with customers' names, in the download: the look is recorded | Setting | Money, Overview, Exports | Download, Customers' names in Invoices | No | `money/transactions.md` | To do | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Exports` |

## Money that is not for an invoice

Saying what money was when no invoice or order was waiting for it: a loan, your own money, a sale, a mistake.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Not for an invoice: say what money in was | Action | To match, Not for an invoice…; or the transaction's page | To match, Not for an invoice; or the transaction's page | Tap the answer on Taskiem's question | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainSheet` `phone:chat/money_in#ExplainFields` `api:POST /v1/money/entries/{id}/explain` |
| What it was: owner's money, a loan, from our own account, a sale with no invoice, not ours, or other | Setting | Not for an invoice, What was this money? | Not for an invoice, What it was | Tap the answer on Taskiem's question | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ReasonPicker` `phone:chat/money_in#ExplainFields` |
| Other: your own words for it | Setting | Not for an invoice, Other | Not for an invoice, In your own words | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ReasonPicker` `phone:chat/money_in#ExplainFields` |
| Note (optional), about the money | Setting | Not for an invoice, Note (optional) | Not for an invoice, Note | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainFields` |
| Amount: say what only part of the money was | Setting | Not for an invoice, Amount (₦) | Not for an invoice, Amount | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainFields` |
| Always treat money from this payer as this (owners only) | Setting | Not for an invoice, the Always tick | Not for an invoice, "Always treat money from this payer as this" | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainSheet` |
| Record what was sold, so your stock goes down | Action | Not for an invoice, A sale with no invoice, What was sold | Not for an invoice, Record what was sold | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#SaleLines` `phone:chat/money_in#ExplainSheet` `api:POST /v1/money/entries/{id}/sale` |
| See what money was said to be, by whom and when | Screen | The transaction's page, What it was | The transaction's page, What it was | No | `money/money-not-for-an-invoice.md` | To do | `web/src/pages/MoneyIn.tsx` `mobile/lib/chat/money_in.dart` |
| Undo what money was said to be | Action | The transaction's page, What it was, Undo | The transaction's page, What it was, Undo | No | `money/money-not-for-an-invoice.md` | To do | `web/src/pages/MoneyIn.tsx` `phone:chat/money_in#undoExplanation` `api:POST /v1/money/explanations/{id}/undo` |
| Stop treating a payer's money the same way, asked after an Undo | Action | After Undo, Stop it or Keep it | After Undo, Stop the rule or Keep it | No | `money/money-not-for-an-invoice.md` | To do | `web/src/pages/MoneyIn.tsx` `phone:chat/money_in#offerStopRule` `api:DELETE /v1/money/in-rules/{id}` |
| Say how money that was not yours was sent back | Action | To match, Sent back… | To match, Sent back | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#SentBackSheet` `phone:chat/money_in#SentBackSheet` `api:POST /v1/money/explanations/{id}/sent-back` |
| Counted twice: say whether money was a payout of sales already counted | Action | To match, "Yes, count it once" or "No, it is other income" | To match, the counted twice card | No | `money/money-not-for-an-invoice.md` | To do | `web/src/pages/MoneyIn.tsx` `api:POST /v1/money/settlements/review` `phone:chat/invoice_match#InvoiceMatchPage` |
| What it was is at most 60 characters, and a note 120 | Limit | Not for an invoice | Not for an invoice | No | `money/money-not-for-an-invoice.md` | To do | `web:pages/MoneyIn#ReasonPicker` `phone:chat/money_in#ExplainFields` `engine/matching/explain.go` |

## Money settings

What Taskiem recognises by itself, what shows in the chat, and who your accountant is.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Settings: money that is not for an invoice, and your accountant | Screen | Money, Settings | Money, under Settings | No | `money/money-settings.md` | To do | `route:/money/settings` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Recognise my own money (owners only) | Setting | Money, Settings, Recognise my own money | Money not for an invoice | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#RecogniseSwitch` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:PUT /v1/money/settings` |
| Show money that matched by itself from: the smallest amount that shows in the chat (owners only) | Setting | Money, Settings, Money in the chat | Money not for an invoice, Matched by itself | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#MoneyInChat` `phone:chat/money_in_settings#_ShowFromSheet` `api:PUT /v1/money/settings` |
| This is our account: say which saved bank accounts are yours (owners only) | Setting | Money, Settings, Our accounts, This is our account | Money not for an invoice, Our accounts | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#OurAccounts` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:PUT /v1/money/own-accounts/{id}` |
| Payers we always treat the same way | Screen | Money, Settings | Money not for an invoice | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#PayerRules` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Stop treating a payer's money the same way (owners only) | Action | Payers we always treat the same way, Stop | Payers we always treat the same way, Stop | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#PayerRules` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:DELETE /v1/money/in-rules/{id}` |
| Show stopped: see the payers you stopped too | Action | Payers we always treat the same way, Show stopped | Payers we always treat the same way, Show stopped | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#PayerRules` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Show payers' names in full | Action | Payers we always treat the same way, Show payers' names | No | No | `money/money-settings.md` | To do | `web:pages/MoneyInSettings#PayerRules` |
| Your own words: hide one, or offer it again | Setting | Money, Settings, Your own words, Hide or Show | Money not for an invoice, Your own words | No | `money/money-settings.md` | To do | `web/src/pages/MoneyInSettings.tsx` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:PUT /v1/money/words` |
| Your accountant: their name, email and the files they get | Setting | Money, Settings, Your accountant | Money, under Settings, Your accountant | No | `money/money-settings.md` | To do | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` `api:PUT /v1/money/accountant` |

## Record cash and expenses

Writing down money no bank or payment company tells Taskiem about.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cash and expenses: add one to your money | Screen | Money, Cash and expenses | Money, Cash and expenses | Type "spent 12,000 on diesel" | `money/expenses.md` | To do | `route:/money/entries` `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` `api:POST /v1/money/entries` `chat:money.spent` |
| Record money spent | Action | Cash and expenses, Expense; or the Taskiem chat, Money, Add cash or expense | Cash and expenses, Expense; or the Taskiem chat, Money, Add cash or expense | Type "spent 12,000 on diesel" | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `web:pages/ChatMoney#MoneyAdd` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` `api:POST /v1/money/entries` `chat:money.spent` |
| Record cash in | Action | Cash and expenses, Cash in | Cash and expenses, Cash in | Type "cash in 20,000 till" | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `web:pages/ChatMoney#MoneyAdd` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` `phone:chat/money_sheets#choiceBox` `chat:money.cash` |
| Record cash out | Action | Cash and expenses, Cash out | Cash and expenses, Cash out | Type "cash out" and how much | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `web:pages/ChatMoney#MoneyAdd` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` `chat:money.cash` |
| Date: when it happened | Setting | Cash and expenses, Date | Cash and expenses, Date | No | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| Who was paid, for an expense | Setting | Cash and expenses, Vendor (optional) | Cash and expenses, Vendor (optional) | Name them in the message | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` |
| Kind of spending, for an expense | Setting | Cash and expenses, Category (optional) | Cash and expenses, Category (optional) | Change on the card, Label | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| Account the money moved in, or cash | Setting | Cash and expenses, Account (optional) | Cash and expenses, Account (optional) | Change on the card, Paid from | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| The expense's card, to check before it is saved | Screen | The Taskiem chat | The Taskiem chat | After "spent 12,000 on diesel" | `money/expenses.md` | To do | `web/src/pages/ChatExpenseCard.tsx` `mobile/lib/chat/expense_card.dart` |
| Change the expense: its label, where it was paid from, and when | Action | The expense's card, Change | The expense's card, Change | No | `money/expenses.md` | To do | `web:pages/ChatExpenseCard#ChangeSheet` `phone:chat/expense_card#ExpenseChangeSheet` |
| One entry of your money, seen from the chat | Screen | The Taskiem chat, Money, tap one | The Taskiem chat, Money, tap one | No | `money/expenses.md` | To do | `web:pages/ChatMoney#MoneyEntryView` `phone:chat/money_sheets#MoneyEntryView` |
| A description is at most 300 characters, a vendor 120 and a category 60 | Limit | Cash and expenses | Cash and expenses | No | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `phone:chat/money_sheets#MoneyAdd` |
| Only someone who manages invoices can add cash and expenses | Limit | Cash and expenses | Cash and expenses | Taskiem says you cannot | `money/expenses.md` | To do | `web:pages/Money#MoneyEntries` `chat:money.spent` |

## What you spent

Your spending under your own labels, and the profit left after it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Spending by label for the period, with the profit left | Screen | Money, Overview, Spending by label | Money, Spending by label | Type "what did I spend this month?" | `money/spending.md` | To do | `web/src/pages/MoneySpending.tsx` `phone:chat/spending#SpendingPage` |
| Spending by label, month by month, with profit or loss | Screen | No | Money, Spending by label, See all | No | `money/spending.md` | To do | `phone:chat/spending#SpendingPage` |
| Choose the month | Action | No | Spending by label, Month | No | `money/spending.md` | To do | `phone:chat/spending#SpendingPage` |
| Running costs, Bought to sell or make with, and Bought to keep | Screen | Money, Overview, the spending card | Spending by label | No | `money/spending.md` | To do | `web/src/pages/MoneySpending.tsx` `phone:chat/spending#SpendingPage` |
| What is bought to keep is left out of profit | Limit | Money, Overview, Spending by label | Spending by label | No | `money/spending.md` | To do | `web/src/pages/MoneySpending.tsx` `phone:chat/spending#SpendingPage` |
| What you spent today, yesterday, this or last week, or this or last month | Screen | The Taskiem chat, the spending card | The Taskiem chat, the spending card | Type "what did I spend this month?" | `money/spending.md` | To do | `web/src/pages/ChatExpenseCard.tsx` `mobile/lib/chat/expense_card.dart` |

## Labels for spending

Your own names for what you spend on, and keeping them tidy.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Labels: what you spend under, the most used first | Screen | Money, Labels | Money, Labels | No | `money/labels.md` | To do | `route:/money/labels` `web:pages/MoneyLabels#RenameModal` `phone:chat/labels_page#LabelsPage` |
| Make a new label | Action | Type it when you buy or record an expense | Type it when you buy or record an expense | Name it in the message, like "on diesel" | `money/labels.md` | To do | `api:POST /v1/money/labels` `phone:chat/labels_page#LabelsPage` |
| Rename a label | Action | Labels, Rename | Labels, tap one, Rename | No | `money/labels.md` | To do | `web:pages/MoneyLabels#RenameModal` `phone:chat/labels_page#_RenameSheet` `api:PATCH /v1/money/labels/{id}` |
| Merge two labels that mean the same | Action | Labels, Merge | Labels, tap one, Merge into another label | No | `money/labels.md` | To do | `web:pages/MoneyLabels#MergeModal` `phone:chat/labels_page#LabelsPage` `api:POST /v1/money/labels/{id}/merge` |
| A label is at most 60 characters | Limit | Labels, Rename | Labels, Rename | No | `money/labels.md` | To do | `web:pages/MoneyLabels#RenameModal` `phone:chat/labels_page#_RenameSheet` |
| Only someone who manages money can rename or merge labels | Limit | Labels | Labels | No | `money/labels.md` | To do | `route:/money/labels` `phone:chat/labels_page#LabelsPage` |

## Find and close leaks

Money you may be losing, found by Taskiem, and what to do about each.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Leaks: what Taskiem found, and how much in all | Screen | Money, Leaks | Money, Leaks | No | `money/leaks.md` | To do | `route:/money/leaks` `web:pages/Money#MoneyLeaks` `web:pages/Money#LeakCard` `phone:chat/money_page#MoneyLeaksPage` `phone:chat/money_page#_LeakRow` |
| Show open leaks, or those closed | Action | Leaks, Show | Leaks, Show | No | `money/leaks.md` | To do | `web:pages/Money#MoneyLeaks` `phone:chat/money_page#MoneyLeaksPage` |
| A leak's card in the Taskiem chat, when one is found | Message | The Taskiem chat | The Taskiem chat | No | `money/leaks.md` | To do | `web/src/pages/ChatLeakCard.tsx` `phone:chat/leak_card#LeakChatCard` `api/chat_leaks.go` |
| See the invoice a leak is about | Action | The leak, See the invoice | The leak, tap it | No | `money/leaks.md` | To do | `web:pages/Money#LeakCard` `phone:chat/money_page#_LeakRow` |
| Give a leak to someone to follow up | Action | The leak, Assign to | The leak, Assign to | No | `money/leaks.md` | To do | `web:pages/Money#LeakCard` `web:pages/ChatLeakCard#AssignSheet` `phone:chat/leak_card#LeakChatCard` `phone:chat/money_page#_LeakRow` `api:POST /v1/money/leaks/{id}/assign` |
| Close a leak as recovered, with how much came back | Action | The leak, Close leak; or its card, Recovered | The leak, close it; or its card, Recovered | No | `money/leaks.md` | To do | `web:pages/Money#LeakCard` `web:pages/ChatLeakCard#RecoveredSheet` `phone:chat/leak_card#LeakRecoveredSheet` `phone:chat/money_page#_CloseLeak` `api:POST /v1/money/leaks/{id}/close` |
| Close a leak as not a leak, saying what the money was | Action | The leak, Close leak; or its card, Not a leak | The leak, close it; or its card, Not a leak | No | `money/leaks.md` | To do | `web:pages/Money#LeakCard` `phone:chat/money_page#_CloseLeak` `phone:chat/leak_card#LeakChatCard` `api:POST /v1/money/leaks/{id}/close` |
| Close a leak as written off | Action | The leak, Close leak; or its card, Written off | The leak, close it; or its card, Written off | No | `money/leaks.md` | To do | `web:pages/Money#LeakCard` `phone:chat/money_page#_CloseLeak` `phone:chat/leak_card#LeakChatCard` `api:POST /v1/money/leaks/{id}/close` |
| Open a closed leak again | Action | The leak's card in the chat, Undo | The leak's card in the chat, Undo | No | `money/leaks.md` | To do | `web/src/pages/ChatLeakCard.tsx` `phone:chat/leak_card#LeakChatCard` `api:POST /v1/money/leaks/{id}/reopen` |
| A leak closes by itself when its cause goes away | Screen | Leaks, among the closed | Leaks, among the closed | No | `money/leaks.md` | To do | `web:pages/Money#MoneyLeaks` `phone:chat/leak_card#LeakChatCard` |
| Undo on a closed leak's card works for 24 hours | Limit | The leak's card in the chat | The leak's card in the chat | No | `money/leaks.md` | To do | `phone:chat/leak_card#LeakChatCard` `web/src/pages/ChatLeakCard.tsx` |
| Taskiem looks for leaks every 15 minutes | Limit | Leaks | Leaks | No | `money/leaks.md` | To do | `web:pages/Money#MoneyLeaks` |
| A note on a closed leak is at most 500 characters | Limit | Close leak, Note | Recovered, Note | No | `money/leaks.md` | To do | `web:pages/Money#LeakCard` `phone:chat/leak_card#LeakRecoveredSheet` |
| Only someone who manages invoices can assign and close leaks; others can look | Limit | Leaks | Leaks | No | `money/leaks.md` | To do | `web:pages/Money#MoneyLeaks` `phone:chat/money_page#MoneyLeaksPage` |

## Fees payment companies take

The fee you agreed with each payment company, so Taskiem can spot when more is taken.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fees: what you agreed with each connection | Screen | Money, Fees | Money, Fees | No | `money/fees.md` | To do | `route:/money/fees` `web:pages/Money#MoneyFees` `phone:chat/money_page#MoneyFeesPage` |
| Add or change a fee | Action | Fees, Add a fee, or Change | Fees, add one, or tap one | No | `money/fees.md` | To do | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` `api:PUT /v1/money/fee-rates` |
| Connection the fee is for | Setting | Add a fee, Connection | Add a fee, Connection | No | `money/fees.md` | To do | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Percent of the amount | Setting | Add a fee, Percent of the amount | Add a fee, Percent of the amount | No | `money/fees.md` | To do | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Flat fee | Setting | Add a fee, Flat fee (₦) | Add a fee, Flat fee | No | `money/fees.md` | To do | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Cap: the most one payment's fee can be | Setting | Add a fee, Cap (₦, optional) | Add a fee, Cap (optional) | No | `money/fees.md` | To do | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Only someone who manages invoices can add or change fees | Limit | Fees | Fees | No | `money/fees.md` | To do | `web:pages/Money#MoneyFees` `phone:chat/money_page#MoneyFeesPage` |

## Money paid to your bank

What each payment company paid you, and saying so when it did not arrive.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say a payout did not arrive: "I didn't get this" | Action | The payout, I didn't get this | The payout, I didn't get this | No | `money/paid-to-your-bank.md` | To do | `web:pages/MoneyPayouts#MoneyPayout` `phone:chat/payouts_page#PayoutPage` `api:POST /v1/money/settlements/{id}/missing` |
| Say a payout has arrived after all | Action | The payout, It has arrived | The payout, It has arrived | No | `money/paid-to-your-bank.md` | To do | `web:pages/MoneyPayouts#MoneyPayout` `phone:chat/payouts_page#PayoutPage` `api:POST /v1/money/settlements/{id}/missing` |
| Not paid out yet: what each company still holds | Screen | Paid to your bank, Not paid out yet | Payouts | No | `money/paid-to-your-bank.md` | To do | `web/src/pages/MoneyPayouts.tsx` `phone:chat/payouts_page#PayoutsPage` |
| A day of terminal sales: sales, cash you gave out, and charges | Screen | Paid to your bank, tap a day | Payouts, tap a day | No | `money/paid-to-your-bank.md` | To do | `web/src/pages/MoneyTerminals.tsx` `phone:chat/terminals_page#TerminalDayPage` |
| Say a sale on a terminal did not reach you | Action | The sale, I didn't get this | The sale, I didn't get this | No | `money/paid-to-your-bank.md` | To do | `web:pages/MoneyTerminals#MoneyTerminalSale` `phone:chat/terminals_page#TerminalSalePage` `api:POST /v1/money/terminal-sales/{entry}/missing` |
| Say a sale on a terminal has arrived after all | Action | The sale, It has arrived | The sale, It has arrived | No | `money/paid-to-your-bank.md` | To do | `web:pages/MoneyTerminals#MoneyTerminalSale` `phone:chat/terminals_page#TerminalSalePage` `api:POST /v1/money/terminal-sales/{entry}/missing` |
| What you did not get stays under Leaks until it arrives | Screen | Money, Leaks | Money, Leaks | No | `money/paid-to-your-bank.md` | To do | `web:pages/MoneyPayouts#MoneyPayout` `phone:chat/terminals_page#TerminalSalePage` |
| A payment company that stopped answering, so what shows may be old | Screen | Paid to your bank, Check the connection | Payouts | No | `money/paid-to-your-bank.md` | To do | `web/src/pages/MoneyPayouts.tsx` `phone:chat/payouts_page#PayoutsPage` |

## Receive money with Taskiem

Getting an account number of your own that customers pay into.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Open a Taskiem wallet: Turn it on (owners only) | Action | Settings, Payments, Turn it on | Wallet, Open a wallet | No | `money/receive-money.md` | To do | `web:pages/ReceiveMoney#TurnOn` `phone:chat/saved_accounts#OpenWalletSheet` `api:POST /v1/settings/receive-money` |
| Whose money will it hold?: your own, or other people's too | Setting | Settings, Payments, before you turn it on | No | No | `money/receive-money.md` | To do | `web:pages/ReceiveMoney#TurnOn` |
| Whose money it holds is chosen once: to change it, ask Taskiem | Limit | Settings, Payments | No | No | `money/receive-money.md` | To do | `web:pages/ReceiveMoney#TurnOn` |
| Your business email, and the director's 11-digit BVN, asked once | Setting | Settings, Payments | Open a Taskiem wallet | No | `money/receive-money.md` | To do | `web:pages/ReceiveMoney#TurnOn` `phone:chat/saved_accounts#OpenWalletSheet` |
| Your account number: copy it to share | Action | Settings, Payments, or Money, Overview | Wallet, Add money, Copy | Type "my account number" | `money/receive-money.md` | To do | `web/src/pages/ReceiveMoney.tsx` `phone:chat/wallet_page#_AddMoney` `api/receive_money.go` |
| Ask for the number again when the bank did not give one | Action | Settings, Payments, Ask for the number again | No | No | `money/receive-money.md` | To do | `web/src/pages/ReceiveMoney.tsx` |
| Use a payment company you already have instead | Action | Settings, Payments, or Start | Wallet, I have an account (opens the web) | No | `money/receive-money.md` | To do | `web:pages/ReceiveMoney#TurnOn` `mobile/lib/chat/wallet_page.dart` |

## Your business wallet

The business's own Taskiem wallet: what it holds, adding money, sending it, and its statement.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Wallet: the balance and the account number | Screen | Money, Wallet | Wallet | Type "balance" | `money/your-wallet.md` | To do | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` `api/receive_money.go` |
| Hide or show the balance on this phone | Action | No | Wallet, on the card | No | `money/your-wallet.md` | To do | `mobile/lib/chat/wallet_page.dart` |
| Add money: copy or share the account number | Action | Wallet, Add money | Wallet, Add money | Type "my account number" | `money/your-wallet.md` | To do | `route:/money/wallet` `phone:chat/wallet_page#_AddMoney` |
| Send money from the wallet | Action | Wallet, Send | Wallet, Send | Type "send 45k to @chidi" | `money/your-wallet.md` | To do | `route:/money/wallet` `phone:chat/wallet_page#openWalletSend` |
| Send to: a bank account, a saved person, or several people | Action | Pay people | Wallet, Send, Send money | No | `money/your-wallet.md` | To do | `route:/payments` `phone:chat/wallet_page#openWalletSend` |
| Buy airtime and pay bills from the wallet | Action | Wallet, Airtime and bills | Wallet, Bills | Say what you want to buy | `money/your-wallet.md` | To do | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` |
| The latest money in and out of the wallet | Screen | Wallet, Latest movements | Wallet, Recent transactions | No | `money/your-wallet.md` | To do | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` |
| Wallet statement between two days: a PDF or a CSV | Action | Wallet, Statement | Wallet, Statement | No | `money/your-wallet.md` | To do | `web:pages/Wallet#StatementCard` `phone:chat/wallet_page#WalletPage` `phone:chat/transactions_page#TxExportSheet` |
| Only those who may pay people can send or buy from the wallet | Limit | Wallet | Wallet | No | `money/your-wallet.md` | To do | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` |

## Withdraw to your bank

Moving money from the business wallet to your bank, by hand or by itself.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Withdraw to your bank | Action | Settings, Payments, Withdraw to your bank | Wallet, Withdraw | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#Withdraw` `phone:chat/withdraw#WithdrawPage` `phone:chat/withdraw#_WithdrawPage` `api:POST /v1/receive-money/withdraw` |
| All of it: withdraw the whole balance | Action | No | Withdraw, All of it | No | `money/withdraw.md` | To do | `phone:chat/withdraw#_WithdrawPage` |
| Check a withdrawal and confirm it | Action | No | Withdraw, Continue, Confirm | No | `money/withdraw.md` | To do | `phone:chat/withdraw#WithdrawConfirmPage` `phone:chat/withdraw#_WithdrawConfirmPage` |
| Confirm a withdrawal with your PIN or a passkey | Action | Withdraw to your bank, the box that opens | Withdraw, the PIN sheet | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#Withdraw` `phone:chat/withdraw#_WithdrawConfirmPage` `api:POST /v1/receive-money/withdraw` |
| A withdrawal is at least ₦1 | Limit | Withdraw to your bank | Withdraw | No | `money/withdraw.md` | To do | `api:POST /v1/receive-money/withdraw` `phone:chat/withdraw#_WithdrawPage` |
| An owner approves each withdrawal before it goes | Limit | Withdraw to your bank, then Approvals | Confirm, then the approval | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#Withdraw` `phone:chat/withdraw#_WithdrawConfirmPage` |
| Bank account withdrawals go to (owners only) | Setting | Settings, Payments, Your bank and Your account number | Wallet, Withdrawal account | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#WithdrawTo` `phone:chat/withdraw#WithdrawalAccountPage` `phone:chat/withdraw#_WithdrawalAccountPage` `api:PUT /v1/settings/receive-money/withdrawals` |
| Two owners approve withdrawals over an amount you set | Setting | Settings, Payments, Two owners approve from (₦, optional) | Withdrawal account, Two owners approve withdrawals over | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#WithdrawTo` `phone:chat/withdraw#_WithdrawalAccountPage` `api:PUT /v1/settings/receive-money/withdrawals` |
| A business with one owner cannot ask for two owners' approval | Limit | Settings, Payments | Withdrawal account | No | `money/withdraw.md` | To do | `api:PUT /v1/settings/receive-money/withdrawals` `api/receive_money.go` |
| Send money to your bank automatically: off, every week, or above an amount (owners only) | Setting | Settings, Payments, Send money to your bank automatically | Wallet, Automatic transfers | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#AutoTransfersPage` `phone:chat/withdraw#_AutoTransfersPage` `api:PUT /v1/settings/receive-money/sweep` |
| Day and time of the weekly transfer (Lagos time) | Setting | Send money to your bank automatically, Day and Time (Lagos) | Automatic transfers, Day and Time | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| When my wallet holds more than: the amount that starts a transfer | Setting | Send money to your bank automatically | Automatic transfers, When it holds more than | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| Keep in my wallet: what an automatic transfer leaves behind | Setting | Send money to your bank automatically | Automatic transfers, Keep in the wallet | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| An automatic transfer starts from ₦1,000, and is checked every hour | Limit | Send money to your bank automatically | Automatic transfers | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` `api/receive_money_sweep.go` |
| Automatic transfers go only to your saved bank account, with no approval | Limit | Send money to your bank automatically | Automatic transfers | No | `money/withdraw.md` | To do | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| The owner is told each time money is sent automatically, or could not be | Message | The bell | The bell | The chat you linked | `money/withdraw.md` | To do | `api/receive_money_sweep.json` `web:pages/ReceiveMoney#SweepToBank` |

## Receipts and credit notes

The receipt a customer gets for a payment, and the credit note when they paid too much.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A receipt: who paid, how, what for and what is left | Screen | The customer's chat, the receipt | The customer's chat, View receipt | No | `money/receipts.md` | To do | `phone:chat/receipts#ReceiptPage` `web/src/lib/linkchat.ts` |
| A credit note: money kept as the customer's credit | Screen | The customer's chat, the credit note | The customer's chat, View credit note | No | `money/receipts.md` | To do | `phone:chat/receipts#CreditNotePage` |
| Download or share a receipt or credit note as a PDF | Action | The receipt's card in the chat | The receipt, Download or Share | No | `money/receipts.md` | To do | `phone:chat/receipts#_docFoot` |
| Check that a receipt or credit note is real | Action | The check link on it | The receipt, Check this receipt | The Check receipt button on WhatsApp | `money/receipts.md` | To do | `phone:chat/receipts#ReceiptPage` `phone:chat/receipts#CreditNotePage` `whatsapp:taskiem_receipt` |
| A receipt for each payment, to the customer | Message | The chat between you | The chat between you | WhatsApp | `money/receipts.md` | To do | `whatsapp:taskiem_receipt` |
| A voided receipt, and why | Screen | The receipt's card in the chat | The receipt | No | `money/receipts.md` | To do | `phone:chat/receipts#ReceiptPage` |

## Things we have

What the business bought to keep, one row each: machines, furniture, phones.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Things we have: what you own and what it cost | Screen | Money, Things we have | Money, Things we have | No | `money/things-we-have.md` | To do | `route:/money/things` `web:pages/Things#ThingsPage` `phone:chat/things_page#ThingsPage` |
| Search by name, label, supplier or serial number | Action | Things we have, the search box | Things we have, the search box | No | `money/things-we-have.md` | To do | `web:pages/Things#ThingsPage` `phone:chat/things_page#ThingsPage` |
| Show newest first, or by label | Action | No | Things we have, Show | No | `money/things-we-have.md` | To do | `phone:chat/things_page#ThingsPage` |
| Show those no longer had | Action | Things we have, Show those no longer had | Things we have, Show those no longer had | No | `money/things-we-have.md` | To do | `web:pages/Things#ThingsPage` `phone:chat/things_page#ThingsPage` |
| Add something we have | Action | Things we have, Add something we have | Things we have, Add something we have | No | `money/things-we-have.md` | To do | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` `api:POST /v1/things` |
| Its cost and the day it came | Setting | Add something we have, What it cost and When it came | Add something we have, What it cost and When it came | No | `money/things-we-have.md` | To do | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` |
| Its label | Setting | Add something we have | Add something we have, Label; or the thing, Label | No | `money/things-we-have.md` | To do | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` `phone:chat/things_page#_ThingPageOpen` |
| Its serial number, warranty and note | Setting | The thing, Change the details | The thing, Details | No | `money/things-we-have.md` | To do | `web:pages/Things#DetailsModal` `phone:chat/things_page#_TextSheet` `phone:chat/things_page#_ThingPageOpen` `api:PATCH /v1/things/{id}` |
| One thing: its cost, its status and the order it came on | Screen | Things we have, tap one | Things we have, tap one | No | `money/things-we-have.md` | To do | `route:/money/things/:id` `phone:chat/things_page#ThingPage` `phone:chat/things_page#_ThingPageOpen` |
| Say what happened to it: sold, broken, given away or gone | Action | The thing, What happened to it | The thing, Status | No | `money/things-we-have.md` | To do | `web:pages/Things#StatusCard` `phone:chat/things_page#_ThingPageOpen` `api:PATCH /v1/things/{id}` |
| What it sold for, in cash or by transfer: it counts as money in | Setting | The thing, Sold | The thing, Sold for | No | `money/things-we-have.md` | To do | `web:pages/Things#StatusCard` `phone:chat/things_page#SoldSheet` `api:PATCH /v1/things/{id}` |
| Once its price is recorded, it stays sold | Limit | The thing | The thing | No | `money/things-we-have.md` | To do | `web:pages/Things#StatusCard` `phone:chat/things_page#_ThingPageOpen` |
| Only someone who manages money can record what it sold for | Limit | The thing, Sold | The thing, Sold | No | `money/things-we-have.md` | To do | `web:pages/Things#StatusCard` `phone:chat/things_page#SoldSheet` |
| A name is at most 200 characters, a serial number 100 and a note 500 | Limit | Add something we have | Add something we have | No | `money/things-we-have.md` | To do | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` |

## Your accountant

Saving your accountant once, and emailing them your money in a tap.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Save your accountant: their name, email and which files they get | Setting | Money, Settings, Your accountant | Money, Your accountant | No | `money/your-accountant.md` | To do | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` `api:PUT /v1/money/accountant` |
| Email the week's money to your accountant | Action | The card on Monday, Send to my accountant | The card on Monday, Send to accountant | No | `money/your-accountant.md` | To do | `web:pages/MoneyAccountant#AccountantSheet` `phone:chat/money_week_card#AccountantSheet` `api:POST /v1/money/accountant/send` |
| Files to choose from: Statement (PDF), Money log, Invoices and Accounting journal | Setting | Your accountant, Files | Your accountant, Files | No | `money/your-accountant.md` | To do | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` |
| Your money, by email from Taskiem in your business's name | Message | Email, to your accountant | Email, to your accountant | No | `money/your-accountant.md` | To do | `api:POST /v1/money/accountant/send` `api/money_accountant.go` |
| At most 10 emails to your accountant in a day | Limit | Send to your accountant | Send to your accountant | No | `money/your-accountant.md` | To do | `api/money_accountant.go` |
| Only someone who manages money can save the accountant | Limit | Money, Settings, Your accountant | Money, Your accountant | No | `money/your-accountant.md` | To do | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` |

## Belongs on other pages

Shared parts found with the money screens; each row names the page it goes on.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A bill from a supplier, opened from the Taskiem chat: pay, query, or say you paid outside Taskiem | Screen | The Taskiem chat, Tools, Bills, a bill | The Taskiem chat, Tools, Bills, a bill | No | `paying/supplier-bills.md` | To do | `phone:chat/money_sheets#BillView` `phone:chat/money_sheets#choiceBox` `web/src/pages/ChatMoney.tsx` |
| A price in naira on a product or service, from the chat's form | Setting | The Taskiem chat, Tools, Products, a product, Price | The Taskiem chat, Tools, Products, a product | No | `shop/products.md` | To do | `web:pages/ChatToolForms#Money` `mobile/lib/chat/tool_forms.dart` |
| How you get it: Pickup or Delivery, the place, and the delivery area | Setting | Check your order, or the basket | Check your order, or the basket | No | `you/order-in-a-chat.md` | To do | `web:pages/CheckoutWays#WaySwitch` `web:pages/CheckoutWays#TickRows` `web:pages/CheckoutWays#CheckoutWays` |
