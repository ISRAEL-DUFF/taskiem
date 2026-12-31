# Money: everything in it

The Money pages: what comes in and goes out, the business wallet, labels, leaks, receiving money, payouts, things you own and receipts, with their settings, messages and limits.

## Your money at a glance

The Money page: what came in and went out in a period, where it came from, and what needs a look.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Money: in, out and what is left for a period | Screen | Money, Overview | Today, Money in today; or Wallet, Money | Type "open money" | `money/money.md` | Written | `route:/money` `web:pages/Money#MoneyOverview` `phone:chat/money_page#MoneyPage` `phone:chat/money_page#_Money` `chat:money.week` `area:money` |
| Choose the period: today, this week, this month, yesterday, last month, or your own dates | Setting | Money, at the top | Money, at the top | Say it in the question | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| A period is at most 400 days | Limit | Money, Choose dates | Money, Pick dates | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money still on its way in or out | Screen | Money, Overview | Money, under the total | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money in and out hour by hour or day by day, with See the figures; no bars for more than 92 days | Screen | Money, Overview, the bars | Money, the bars | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money in by kind, with Income: each opens its transactions | Screen | Money, Overview, Money in by kind | Money, Money in by kind | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `mobile/lib/chat/money_in.dart` |
| Where the money came from: each payment company, bank and cash | Screen | Money, Overview, Where it came from | Money, Where it came from | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Moved, not money in: payouts of your sales, and cash given out at your POS | Screen | Money, Overview, Moved, not money in | Money, Moved, not money in | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `mobile/lib/chat/settlements.dart` |
| Needs a look: leaks, money to match, money to send back, and money that may be counted twice | Screen | Money, Overview, To look at | Money, Needs a look | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Fees taken and invoices paid in the period | Screen | Money, Overview, To look at | Money, In this period | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Sales on each POS terminal | Screen | Money, Overview, By terminal | Money, By terminal | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `mobile/lib/chat/settlements.dart` |
| Name a POS terminal, like "Counter 1" | Action | By terminal, Name or Rename | By terminal, tap the terminal | No | `money/money.md` | Written | `web:pages/MoneyParts#NameTerminal` `phone:chat/settlements#_NameTerminalSheet` `api:PUT /v1/money/terminals` |
| A terminal's name is at most 60 characters | Limit | Name this terminal | Name this terminal | No | `money/money.md` | Written | `web:pages/MoneyParts#NameTerminal` `phone:chat/settlements#_NameTerminalSheet` |
| Cash your riders hold | Screen | Money, Overview, Riders | Money, Riders | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Only someone who may see invoices can see money | Limit | Money | Money | Taskiem says you cannot see it | `money/money.md` | Written | `route:/money` `phone:chat/money_page#MoneyPage` `chat:money.week` |
| Yesterday's money, each morning from 8:00 (7:00 with E-commerce on) | Message | No | No | WhatsApp or Telegram | `money/money.md` | Written | `whatsapp:taskiem_daily_summary` `api/money_digest.go` `engine/moneydigest` |
| No morning message for a day when nothing happened, unless a supplier's bill is due or there is order desk news | Limit | No | No | WhatsApp or Telegram | `money/money.md` | Written | `engine/moneydigest` |
| Last month's money, by email on the 1st | Message | By email, with a link to Money | By email, with a link to Money | No | `money/money.md` | Written | `engine/moneydigest` |
| Last week's money on a card each Monday, from 8:00 | Message | The Taskiem chat | The Taskiem chat | No | `money/money.md` | Written | `api/chat_money_week.go` `phone:chat/money_week_card#AccountantSheet` |
| Get the week's statement (PDF) from its card | Action | The card on Monday, Get the statement (PDF) | The card on Monday, Statement (PDF) | No | `money/money.md` | Written | `web/src/pages/ChatMoneyWeekCard.tsx` `mobile/lib/chat/money_week_card.dart` |
| Money went back to the payer, so an invoice is open again | Message | The bell | The bell | The chat you linked, for owners | `money/money.md` | Written | `bell:engine/matching/reversals#tellReversed` |
| Money went back, and Taskiem could not find the payment it was for | Message | The bell, for owners | The bell, for owners | The chat you linked, for owners | `money/money.md` | Written | `engine/matching/reversals.go` |
| With no wallet and no connected payments account, the Wallet tab has no Money button | Limit | No | Wallet | No | `money/money.md` | Written | `mobile/lib/chat/wallet_page.dart` |
| How the net compares with an earlier period | Screen | No | Money, under the total | No | `money/money.md` | Written | `phone:chat/money_page#_Money` |
| By channel: each account's money in, pending, out, fees and movements | Screen | Money, Overview, By channel | Money, Where it came from | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Money that is not naira is left out of the totals | Limit | Money, Overview, To look at | No | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `engine/moneyreport/moneyreport.go` |
| Collected for others, in a school, and what is the school's own | Screen | Money, Overview, To look at | Money, In this period | No | `money/money.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Money` |
| Is this payment for this invoice? Yes, match or No | Message | No | No | WhatsApp and Telegram, to those who match money | `invoices/match-money-to-invoices.md` | Written | `whatsapp:taskiem_match_question` |

## Transactions

Every payment in and out: find one, see what it was, and take a list away.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Transactions: every payment in and out, newest first | Screen | Money, Transactions | Today, Transactions; or Money, Recent, All transactions | Type "open transactions" | `money/transactions.md` | Written | `route:/money/transactions/:id?` `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| Search by words, reference or amount (not by the name of who paid) | Action | Transactions, the search box | Transactions, the search box | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| Show a period, or your own dates | Action | Transactions, Period | Transactions, Filter, Date | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show money in only, or money out only | Action | Transactions, In or out | Transactions, at the top; or Filter, Type | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show by status: successful, pending, failed or reversed | Action | Transactions, Status | Transactions, Filter, Status | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show one account only | Action | Transactions, Where | Transactions, Filter, Account | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show what is matched, not matched, or not for an invoice | Action | Transactions, Matched | Transactions, Filter, Matched to an invoice or order | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show one reason of money not for an invoice | Action | Transactions, Reason | Transactions, Filter, what it was | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Show sales only | Action | Transactions, Sales | Transactions, Filter, Sales only | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxFilterSheet` |
| Money in, money out and the net of what is shown | Screen | Transactions, at the top | Transactions, at the top | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#MoneyTransactionsPage` |
| Download the transactions shown: a PDF statement or a CSV | Action | Transactions, Download | Transactions, the download button | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxExportSheet` |
| One transaction: its amount, fee, reference and account | Screen | Transactions, tap one | Transactions, tap one | No | `money/transactions.md` | Written | `route:/money/transactions/:id?` `phone:chat/transactions_page#MoneyTransactionPage` `phone:chat/transactions_page#_Transaction` |
| What a payment paid for, and what happened to it | Screen | The transaction, What it paid for | The transaction, What it paid for | No | `money/transactions.md` | Written | `route:/money/transactions/:id?` `phone:chat/transactions_page#_Transaction` |
| Match a payment from its own page, or say it is not for an invoice | Action | The transaction, Match it to an invoice | The transaction, Match | No | `money/transactions.md` | Written | `route:/money/transactions/:id?` `phone:chat/transactions_page#_Transaction` |
| Show who paid, for an owner: the look is recorded | Action | The transaction, Show who paid | The transaction, From, Show | No | `money/transactions.md` | Written | `route:/money/transactions/:id?` `phone:chat/transactions_page#_Transaction` |
| Copy a transaction's reference | Action | No | The transaction, Copy | No | `money/transactions.md` | Written | `phone:chat/transactions_page#_Transaction` |
| Share a transaction as a receipt | Action | No | The transaction, Share receipt | No | `money/transactions.md` | Written | `phone:chat/transactions_page#_Transaction` |
| Download a period's money log, invoices or accounting journal as a CSV | Action | Money, Overview, Exports | Money, the three dots, Download as a spreadsheet | No | `money/transactions.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Exports` |
| Invoices with customers' names, in the download, for an owner: the look is recorded | Setting | Money, Overview, Exports | Download, Customers' names in Invoices | No | `money/transactions.md` | Written | `web:pages/Money#MoneyOverview` `phone:chat/money_page#_Exports` |
| The web starts on this month, the phone on all time; Everything cannot be downloaded | Limit | Transactions, Period | Transactions, Filter, Date | No | `money/transactions.md` | Written | `web:pages/Transactions#MoneyTransactions` `phone:chat/transactions_page#TxExportSheet` |
| A PDF statement holds at most 2,000 payments, and a period is at most 400 days | Limit | Transactions, Download | Transactions, the download button | No | `money/transactions.md` | Written | `api/money_statement.go` `api/money_reports.go` |
| Who your business paid is named for an owner; others see what it was for | Limit | The transaction, To | The transaction, To | No | `money/transactions.md` | Written | `engine/moneyreport/payees.go` |
| Only someone who may see invoices can see transactions | Limit | Transactions | Transactions | No | `money/transactions.md` | Written | `api/money.go` |
| A payment recorded by voice says who said it | Screen | The transaction, By voice | No | No | `money/transactions.md` | Written | `web/src/pages/Voice.tsx` |
| Ask for a statement: chat sends a link to Money | Screen | Chat with Taskiem | Chat with Taskiem | Type "my statement for this month" | `money/transactions.md` | Written | `api/chat_everyday_answers.go` |

## Money that is not for an invoice

Saying what money was when no invoice or order was waiting for it: a loan, your own money, a sale, a mistake.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Not for an invoice: say what money in was | Action | To match, Not for an invoice…; or the transaction's page | To match, Not for an invoice; or the transaction's page | Not for an invoice, under the message about the payment | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainSheet` `phone:chat/money_in#ExplainFields` `api:POST /v1/money/entries/{id}/explain` `api/chat_alerts.go` `api/chat_money_in.go` |
| What it was: owner's money, a loan, from our own account, a payout of our sales, a sale with no invoice, not ours, or other | Setting | Not for an invoice, What was this money? | Not for an invoice, What it was | Tap the answer on Taskiem's question | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ReasonPicker` `phone:chat/money_in#ExplainFields` |
| Other: your own words for it | Setting | Not for an invoice, Other | Not for an invoice, In your own words | Tap Other…, then type it | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ReasonPicker` `phone:chat/money_in#ExplainFields` |
| Note (optional), about the money | Setting | Not for an invoice, Note (optional) | Not for an invoice, Note | No | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainFields` |
| Amount: say what only part of the money was | Setting | Not for an invoice, Amount (₦) | Not for an invoice, Amount | No | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainFields` |
| Always treat money from this payer as this (owners only) | Setting | Not for an invoice, the Always tick | Not for an invoice, "Always treat money from this payer as this" | No | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ExplainSheet` `phone:chat/money_in#ExplainSheet` |
| Record what was sold, so your stock goes down | Action | Not for an invoice, A sale with no invoice, What was sold | Not for an invoice, Record what was sold | No | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#SaleLines` `phone:chat/money_in#ExplainSheet` `api:POST /v1/money/entries/{id}/sale` |
| See what money was said to be, by whom and when | Screen | The transaction's page, What it was | The transaction's page, What it was | No | `money/money-not-for-an-invoice.md` | Written | `web/src/pages/MoneyIn.tsx` `mobile/lib/chat/money_in.dart` |
| Undo what money was said to be | Action | The transaction's page, What it was, Undo | The transaction's page, What it was, Undo | No | `money/money-not-for-an-invoice.md` | Written | `web/src/pages/MoneyIn.tsx` `phone:chat/money_in#undoExplanation` `api:POST /v1/money/explanations/{id}/undo` |
| Stop treating a payer's money the same way, asked after an Undo | Action | After Undo, Stop it or Keep it | After Undo, Stop the rule or Keep it | No | `money/money-not-for-an-invoice.md` | Written | `web/src/pages/MoneyIn.tsx` `phone:chat/money_in#offerStopRule` `api:DELETE /v1/money/in-rules/{id}` |
| Say how money that was not yours was sent back | Action | To match, Sent back… | To match, Sent back | No | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#SentBackSheet` `phone:chat/money_in#SentBackSheet` `api:POST /v1/money/explanations/{id}/sent-back` |
| Counted twice: say whether money was a payout of sales already counted | Action | To match, "Yes, count it once" or "No, it is other income" | To match, the counted twice card | No | `money/money-not-for-an-invoice.md` | Written | `web/src/pages/MoneyIn.tsx` `api:POST /v1/money/settlements/review` `phone:chat/invoice_match#InvoiceMatchPage` |
| What it was is at most 60 characters, and a note 120 | Limit | Not for an invoice | Not for an invoice | No | `money/money-not-for-an-invoice.md` | Written | `web:pages/MoneyIn#ReasonPicker` `phone:chat/money_in#ExplainFields` `engine/matching/explain.go` |
| Reply to a money-in message with what it was ("loan", "that was my money") | Action | No | No | Reply in WhatsApp or Telegram, then yes | `money/money-not-for-an-invoice.md` | Written | `api/chat_money_in.go` `engine/lang/intents.go` |
| Record cash that came in and what it was, in one message | Action | No | No | cash in 50,000 loan from Ade | `money/money-not-for-an-invoice.md` | Written | `api/whatsapp_money.go` |
| Taskiem asks what it was: words of at most 60 characters | Limit | Not for an invoice, Other | Not for an invoice, Other | What was it?, up to 60 characters | `money/money-not-for-an-invoice.md` | Written | `api/chat_money_in.go` |
| To send back: money that is not ours, waiting to go back | Screen | To match, To send back | To match, To send back | No | `money/money-not-for-an-invoice.md` | Written | `web/src/pages/MoneyIn.tsx` `phone:chat/invoice_match#InvoiceMatchPage` |
| What others said money was, and money not explained yet, in the owner's morning summary | Message | No | No | In yesterday's money, each morning | `money/money-not-for-an-invoice.md` | Written | `api/money_digest.go` `api/chat_money_in.go` |
| Refused as a payout of our sales: no sales heard of, all counted, or only a part | Message | Not for an invoice, after Save | Not for an invoice, after Save | In the answer | `money/money-not-for-an-invoice.md` | Written | `engine/matching/settlement.go` |

## Money settings

What Taskiem recognises by itself, what shows in the chat, and who your accountant is.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Settings: money that is not for an invoice, and your accountant | Screen | Money, Settings | Money, under Settings, Money that is not for an invoice | No | `money/money-settings.md` | Written | `route:/money/settings` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Recognise my own money (owners only) | Setting | Money, Settings, Recognise my own money | Money not for an invoice | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#RecogniseSwitch` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:PUT /v1/money/settings` |
| Show money that matched by itself from: the smallest amount that shows in the chat (owners only) | Setting | Money, Settings, Money in the chat | Money not for an invoice, Matched by itself | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#MoneyInChat` `phone:chat/money_in_settings#_ShowFromSheet` `api:PUT /v1/money/settings` |
| This is our account: say which saved bank accounts are yours (owners only) | Setting | Money, Settings, Our accounts, This is our account | Money not for an invoice, Our accounts | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#OurAccounts` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:PUT /v1/money/own-accounts/{id}` |
| Payers we always treat the same way | Screen | Money, Settings | Money not for an invoice | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#PayerRules` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Stop treating a payer's money the same way (owners only) | Action | Payers we always treat the same way, Stop | Payers we always treat the same way, Stop | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#PayerRules` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:DELETE /v1/money/in-rules/{id}` |
| Show stopped: see the payers you stopped too | Action | Payers we always treat the same way, Show stopped | Payers we always treat the same way, Show stopped | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#PayerRules` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Show payers' names in full | Action | Payers we always treat the same way, Show payers' names | No | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#PayerRules` |
| Your own words: hide one, or offer it again | Setting | Money, Settings, Your own words, Hide or Show | Money not for an invoice, Your own words | No | `money/money-settings.md` | Written | `web/src/pages/MoneyInSettings.tsx` `phone:chat/money_in_settings#MoneyInSettingsPage` `api:PUT /v1/money/words` |
| Your accountant: their name, email and the files they get | Setting | Money, Settings, Your accountant | Money, under Settings, Your accountant | No | `money/money-settings.md` | Written | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` `api:PUT /v1/money/accountant` |
| The amount to show matched money from is ₦0 to ₦1,000,000,000 | Limit | Money, Settings, Money in the chat | Money not for an invoice, Matched by itself | No | `money/money-settings.md` | Written | `api/money_recognise.go` |
| Save another bank account, from Our accounts | Action | Money, Settings, Our accounts, Save another bank account | Money not for an invoice, Our accounts, Save another bank account | No | `money/money-settings.md` | Written | `web:pages/MoneyInSettings#OurAccounts` `phone:chat/money_in_settings#MoneyInSettingsPage` |
| Only an owner changes what Taskiem recognises; others look | Limit | Money, Settings, top of the page | Money not for an invoice, top of the page | No | `money/money-settings.md` | Written | `api/money_recognise.go` `web/src/lib/moneyRecognise.ts` |

## Record cash and expenses

Writing down money no bank or payment company tells Taskiem about.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Cash and expenses: write down money no bank or payment company tells Taskiem about | Screen | Money, Cash and expenses | Money, Go to, Cash and expenses | Type "spent 12,000 on diesel" | `money/expenses.md` | Written | `route:/money/entries` `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` `api:POST /v1/money/entries` `chat:money.spent` |
| Record money spent | Action | Cash and expenses, Expense; or the Taskiem chat, tools, Money, Add cash or expense | Cash and expenses, Expense; or the Taskiem chat, tools, Money, Add cash or expense | Type "spent 12,000 on diesel" | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `web:pages/ChatMoney#MoneyAdd` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` `api:POST /v1/money/entries` `chat:money.spent` |
| Take out money added by mistake, and write it again, put right | Action | Transactions, open it, Added by mistake? Take it out | Transactions, open it, Added by mistake? Take it out | No | `money/expenses.md` | Written | `web/src/pages/Transactions.tsx` `mobile/lib/chat/transactions_page.dart` `api:POST /v1/money/entries/{id}/remove` |
| Record cash in | Action | Cash and expenses, Cash in | Cash and expenses, Cash in | Type "cash in 20,000 till" | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `web:pages/ChatMoney#MoneyAdd` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` `phone:chat/money_sheets#choiceBox` `chat:money.cash` |
| Record cash out | Action | Cash and expenses, Cash out | Cash and expenses, Cash out | Type "cash out 3,000 float" | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `web:pages/ChatMoney#MoneyAdd` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` `chat:money.cash` |
| Date: when it happened | Setting | Cash and expenses, Date | Cash and expenses, Date | Say "yesterday" or the day; the card's Change, When | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| Who was paid, for an expense | Setting | Cash and expenses, Vendor (optional) | Cash and expenses, Vendor (optional) | Name them in the message, after "at" | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` `phone:chat/money_sheets#MoneyAdd` |
| An expense's label | Setting | Cash and expenses, Label | Cash and expenses, Label (optional) | The expense's card, Change | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| What was the cash? (cash in: what it was) | Setting | Cash and expenses, Cash in | Cash and expenses, Cash in | Said with it, as `cash in 50,000 loan` | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| Give a saved expense a label, or change it | Action | Transactions, the expense, Give it a label | Transactions, the expense, Give it a label | No | `money/expenses.md` | Written | `web:pages/Transactions#LabelModal` `phone:chat/transactions_page#MoneyTransactionPage` `api:PUT /v1/money/entries/{id}/label` |
| Account the money moved in, or cash | Setting | Cash and expenses, Account (optional) | Cash and expenses, Account (optional) | Change on the card, Paid from | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `phone:chat/money_page#MoneyEntriesPage` |
| The expense's card, to check before it is saved | Screen | The Taskiem chat | The Taskiem chat | After "spent 12,000 on diesel"; WhatsApp and Telegram ask yes or no | `money/expenses.md` | Written | `web/src/pages/ChatExpenseCard.tsx` `mobile/lib/chat/expense_card.dart` |
| Change the expense before it is saved: its label, where it was paid from, and when | Action | The expense's card, Change | The expense's card, Change | No | `money/expenses.md` | Written | `web:pages/ChatExpenseCard#ChangeSheet` `phone:chat/expense_card#ExpenseChangeSheet` |
| One entry of your money, seen from the chat | Screen | The Taskiem chat, tools, Money, press one | The Taskiem chat, tools, Money, tap one | No | `money/expenses.md` | Written | `web:pages/ChatMoney#MoneyEntryView` `phone:chat/money_sheets#MoneyEntryView` |
| A description is at most 300 characters, a vendor 120 and a label 60 | Limit | Cash and expenses | Cash and expenses | No | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `phone:chat/money_sheets#MoneyAdd` |
| Only someone who manages invoices can add cash and expenses | Limit | Cash and expenses | Cash and expenses | Taskiem says you cannot | `money/expenses.md` | Written | `web:pages/Money#MoneyEntries` `chat:money.spent` |
| Say what cash in was as you record it: a loan, the owner's money, a sale or your own words | Action | No | No | Type "cash in 50,000 loan from Ade" | `money/expenses.md` | Written | `api/whatsapp_money.go` `chat:money.cash` |
| Cash in with no reason given counts as sales and waits in To match | Screen | To match; the card "came in" | To match; the card "came in" | The card "came in" | `money/expenses.md` | Written | `engine/moneyreport/moneyreport.go` `api/chat_money_in_card.go` |
| One entry is at most ₦1,000,000,000 | Limit | Cash and expenses | Cash and expenses | Yes | `money/expenses.md` | Written | `engine/moneylog/moneylog.go` |
| Take out an expense or cash after it is saved, and write it again | Action | Transactions, Added by mistake? Take it out | Transactions, Added by mistake? Take it out | No (only one said by voice has Undo) | `money/expenses.md` | Written | `engine/moneylog/undo.go` `api/voice_undo.go` |
| Words that name a supplier you owe ask to pay the order instead | Action | The Taskiem chat | The Taskiem chat | "spent 20,000 on Bayo Rice Mills" | `money/expenses.md` | Written | `api/whatsapp_money.go` |

## What you spent

Your spending under your own labels, and the profit left after it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Spending by label for the period, with the profit left | Screen | Money, Overview, Spending by label | Money, Spending by label | Type "what did I spend this month?" (no profit in chat) | `money/spending.md` | Written | `web/src/pages/MoneySpending.tsx` `phone:chat/spending#SpendingPage` |
| Spending by label, month by month, with profit or loss | Screen | No | Money, Spending by label, See all | No | `money/spending.md` | Written | `phone:chat/spending#SpendingPage` |
| Choose the month: this month or one of the five before | Action | Money, Other…, Choose dates | Spending by label, Month | No | `money/spending.md` | Written | `phone:chat/spending#SpendingPage` |
| Running costs, Bought to sell or make with, and Bought to keep | Screen | Money, Overview, the spending card | Spending by label | The spending card | `money/spending.md` | Written | `web/src/pages/MoneySpending.tsx` `phone:chat/spending#SpendingPage` |
| What is bought to keep is left out of profit | Limit | Money, Overview, Spending by label | Spending by label | No | `money/spending.md` | Written | `web/src/pages/MoneySpending.tsx` `phone:chat/spending#SpendingPage` |
| What you spent today, yesterday, this or last week, or this or last month | Screen | The Taskiem chat, the spending card | The Taskiem chat, the spending card | Type "what did I spend this month?" | `money/spending.md` | Written | `web/src/pages/ChatExpenseCard.tsx` `mobile/lib/chat/expense_card.dart` |
| Profit counts what Pay people paid, and leaves out loans, the owner's money, transfers from own accounts and money to send back | Limit | Money, Overview, Spending by label | Spending by label | No | `money/spending.md` | Written | `engine/moneyreport/spending.go` |
| What you spent on one thing, by the word | Screen | Chat with Taskiem | Chat with Taskiem | Type "what did we spend on diesel this month" | `money/spending.md` | Written | `api/chat_everyday_answers.go` |
| Only someone who may see invoices can see spending | Limit | Money, Overview | Money | Taskiem says you cannot see it | `money/spending.md` | Written | `api/money_reports.go` `api/chat_spending.go` |

## Labels for spending

Your own names for what you spend on, and keeping them tidy.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Labels: what you spend under, the most used first | Screen | Money, Labels | Money, Settings, Labels | No | `money/labels.md` | Written | `route:/money/labels` `web:pages/MoneyLabels#RenameModal` `phone:chat/labels_page#LabelsPage` |
| Make a new label | Action | Type it when you say how something you buy is treated | Type it when you say how something you buy is treated | Type an expense, like "I spent 3000 on packaging nylon", then Save | `money/labels.md` | Written | `api:POST /v1/money/labels` `phone:chat/labels_page#LabelsPage` |
| Rename a label | Action | Labels, Rename | Labels, tap one, Rename | No | `money/labels.md` | Written | `web:pages/MoneyLabels#RenameModal` `phone:chat/labels_page#_RenameSheet` `api:PATCH /v1/money/labels/{id}` |
| Merge two labels that mean the same: it cannot be undone | Action | Labels, Merge | Labels, tap one, Merge into another label | No | `money/labels.md` | Written | `web:pages/MoneyLabels#MergeModal` `phone:chat/labels_page#LabelsPage` `api:POST /v1/money/labels/{id}/merge` |
| A label is at most 60 characters | Limit | Labels, Rename | Labels, Rename | No | `money/labels.md` | Written | `web:pages/MoneyLabels#RenameModal` `phone:chat/labels_page#_RenameSheet` |
| Only someone who manages money can rename or merge labels | Limit | Labels | Labels | No | `money/labels.md` | Written | `route:/money/labels` `phone:chat/labels_page#LabelsPage` |
| A label cannot be deleted, and a merged label's name cannot be used again | Limit | Labels | Labels | No | `money/labels.md` | Written | `engine/spend/labels.go` |

## Find and close leaks

Money you may be losing, found by Taskiem, and what to do about each.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Leaks: what Taskiem found, and how much in all | Screen | Money, Leaks | Money, Leaks | No | `money/leaks.md` | Written | `route:/money/leaks` `web:pages/Money#MoneyLeaks` `web:pages/Money#LeakCard` `phone:chat/money_page#MoneyLeaksPage` `phone:chat/money_page#_LeakRow` |
| Show open leaks, or those closed | Action | Leaks, Show | Leaks, Show | No | `money/leaks.md` | Written | `web:pages/Money#MoneyLeaks` `phone:chat/money_page#MoneyLeaksPage` |
| A leak's card in the Taskiem chat, when one is found | Message | The Taskiem chat | The Taskiem chat | A card in the Taskiem chat | `money/leaks.md` | Written | `web/src/pages/ChatLeakCard.tsx` `phone:chat/leak_card#LeakChatCard` `api/chat_leaks.go` |
| See the invoice a leak is about | Action | The leak, See the invoice | The leak, See the invoice | No | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `phone:chat/money_page#_LeakRow` |
| Give a leak to someone to follow up | Action | The leak, Assign to; or its card, Assign to | The leak, Assign; or its card, Assign to | The leak's card, Assign to | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `web:pages/ChatLeakCard#AssignSheet` `phone:chat/leak_card#LeakChatCard` `phone:chat/money_page#_LeakRow` `api:POST /v1/money/leaks/{id}/assign` |
| Close a leak as recovered, with how much came back | Action | The leak, Close…, Recovered; or its card, Recovered | The leak, Close, Recovered; or its card, Recovered | The leak's card, Recovered | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `web:pages/ChatLeakCard#RecoveredSheet` `phone:chat/leak_card#LeakRecoveredSheet` `phone:chat/money_page#_CloseLeak` `api:POST /v1/money/leaks/{id}/close` |
| Close a leak as not a leak, saying what the money was | Action | The leak, Close…, Not a leak; its card closes it without asking what the money was | The leak, Close, Not a leak; its card closes it without asking what the money was | The leak's card, Not a leak | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `phone:chat/money_page#_CloseLeak` `phone:chat/leak_card#LeakChatCard` `api:POST /v1/money/leaks/{id}/close` |
| Close a leak as written off | Action | The leak, Close…, Written off; or its card, Written off | The leak, Close, Written off; or its card, Written off | The leak's card, Written off | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `phone:chat/money_page#_CloseLeak` `phone:chat/leak_card#LeakChatCard` `api:POST /v1/money/leaks/{id}/close` |
| Open a closed leak again | Action | Leaks, Closed, Undo: open it again; or its card, Undo | Leaks, Closed, Undo: open it again; or its card, Undo | The leak's card, Undo | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `web/src/pages/ChatLeakCard.tsx` `phone:chat/leak_card#LeakChatCard` `api:POST /v1/money/leaks/{id}/reopen` |
| Say what the money was, when it was not a leak | Action | The leak's card, Not a leak | The leak's card, Not a leak | The leak's card, Not a leak | `money/leaks.md` | Written | `web:pages/ChatLeakCard#WhatSheet` `phone:chat/leak_card#LeakWhatSheet` |
| "A leak for you to follow up", told to who it is given to | Message | The bell | The bell | WhatsApp or Telegram, if linked | `money/leaks.md` | Written | `api/money.go` |
| A leak closes by itself when its cause goes away | Screen | Leaks, among the closed | Leaks, among the closed | No | `money/leaks.md` | Written | `web:pages/Money#MoneyLeaks` `phone:chat/leak_card#LeakChatCard` |
| A closed leak can be opened again for 24 hours | Limit | Leaks, and the leak's card | Leaks, and the leak's card | The leak's card | `money/leaks.md` | Written | `phone:chat/leak_card#LeakChatCard` `web/src/pages/ChatLeakCard.tsx` |
| Taskiem looks for leaks every 15 minutes | Limit | Leaks | Leaks | No | `money/leaks.md` | Written | `web:pages/Money#MoneyLeaks` |
| A note on a closed leak is at most 500 characters | Limit | Close…, Note (optional) | Close, Note (optional); Recovered, Note | The leak's card, Recovered, Note | `money/leaks.md` | Written | `web:pages/Money#LeakCard` `phone:chat/leak_card#LeakRecoveredSheet` |
| Only someone who manages invoices can assign and close leaks; others can look | Limit | Leaks | Leaks | No | `money/leaks.md` | Written | `web:pages/Money#MoneyLeaks` `phone:chat/money_page#MoneyLeaksPage` |
| Money leaks, when more than three are found at once: one card for the rest, See the leaks | Message | The Taskiem chat, See the leaks | The Taskiem chat, See the leaks | A card in the Taskiem chat | `money/leaks.md` | Written | `web/src/pages/ChatLeakCard.tsx` `phone:chat/leak_card#LeakChatCard` `api/chat_leaks.go` |
| Open leaks, Open in naira and Recovered so far | Screen | Leaks, at the top | Leaks, at the top | No | `money/leaks.md` | Written | `web:pages/Money#MoneyLeaks` `phone:chat/money_page#MoneyLeaksPage` |
| A person given a leak is not told | Limit | Leaks | Leaks | No | `money/leaks.md` | Written | `api/money.go` `web:pages/Money#LeakCard` |
| Only an owner and an admin can give a leak to anyone; others only to themselves or no one | Limit | The leak, Assign to | The leak, Assign | The leak's card, Assign to | `money/leaks.md` | Written | `web:pages/Money#MoneyLeaks` `phone:chat/money_page#MoneyLeaksPage` |
| Leaks shows the newest 200 | Limit | Leaks | Leaks | No | `money/leaks.md` | Written | `api/money.go` `engine/leaks/leaks.go` |

## Fees payment companies take

The fee you agreed with each payment company, so Taskiem can spot when more is taken.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fees: what you agreed with each connection | Screen | Money, Fees | Money, Fees | No | `money/fees.md` | Written | `route:/money/fees` `web:pages/Money#MoneyFees` `phone:chat/money_page#MoneyFeesPage` |
| Add or change a fee | Action | Fees, Add a fee, or Change | Fees, add one, or tap one | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` `api:PUT /v1/money/fee-rates` |
| Connection the fee is for | Setting | Add a fee, Connection | Add a fee, Connection | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Percent of the amount | Setting | Add a fee, Percent of the amount | Add a fee, Percent of the amount | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Flat fee | Setting | Add a fee, Flat fee (₦) | Add a fee, Flat fee | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Cap: the most one payment's fee can be | Setting | Add a fee, Cap (₦, optional) | Add a fee, Cap (optional) | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` |
| Only someone who manages invoices can add or change fees | Limit | Fees | Fees | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#MoneyFeesPage` |
| A fee above the agreed rate becomes a leak, on older payments too | Message | Money, Leaks | Money, Leaks | A card in the chat | `money/fees.md` | Written | `engine/leaks/leaks.go` `api/chat_leaks.go` |
| Remove a fee | Action | Fees, Remove | Fees, the fee, Remove this fee | No | `money/fees.md` | Written | `web:pages/Money#MoneyFees` `phone:chat/money_page#_FeeSheet` `api:DELETE /v1/money/fee-rates` |

## Money paid to your bank

What each payment company paid you, and saying so when it did not arrive.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Say a payout did not arrive: "I didn't get this" | Action | The payout, I didn't get this | The payout, I didn't get this | No | `money/paid-to-your-bank.md` | Written | `web:pages/MoneyPayouts#MoneyPayout` `phone:chat/payouts_page#PayoutPage` `api:POST /v1/money/settlements/{id}/missing` |
| Say a payout has arrived after all | Action | The payout, It has arrived | The payout, It has arrived | No | `money/paid-to-your-bank.md` | Written | `web:pages/MoneyPayouts#MoneyPayout` `phone:chat/payouts_page#PayoutPage` `api:POST /v1/money/settlements/{id}/missing` |
| Not paid out yet: what each company still holds | Screen | Paid to your bank, Not paid out yet | Payouts | No | `money/paid-to-your-bank.md` | Written | `web/src/pages/MoneyPayouts.tsx` `phone:chat/payouts_page#PayoutsPage` |
| A day of terminal sales: sales, cash you gave out, and charges | Screen | Paid to your bank, tap a day | Payouts, tap a day | No | `money/paid-to-your-bank.md` | Written | `web/src/pages/MoneyTerminals.tsx` `phone:chat/terminals_page#TerminalDayPage` |
| Say a sale on a terminal did not reach you | Action | The sale, I didn't get this | The sale, I didn't get this | No | `money/paid-to-your-bank.md` | Written | `web:pages/MoneyTerminals#MoneyTerminalSale` `phone:chat/terminals_page#TerminalSalePage` `api:POST /v1/money/terminal-sales/{entry}/missing` |
| Say a sale on a terminal has arrived after all | Action | The sale, It has arrived | The sale, It has arrived | No | `money/paid-to-your-bank.md` | Written | `web:pages/MoneyTerminals#MoneyTerminalSale` `phone:chat/terminals_page#TerminalSalePage` `api:POST /v1/money/terminal-sales/{entry}/missing` |
| What you did not get stays under Leaks until it arrives | Screen | Money, Leaks | Money, Leaks | No | `money/paid-to-your-bank.md` | Written | `web:pages/MoneyPayouts#MoneyPayout` `phone:chat/terminals_page#TerminalSalePage` |
| A payment company that stopped answering, so what shows may be old | Screen | Paid to your bank, Check the connection | Payouts | No | `money/paid-to-your-bank.md` | Written | `web/src/pages/MoneyPayouts.tsx` `phone:chat/payouts_page#PayoutsPage` |
| How a payout stands: On its way, Paid, Late, Failed, Sent again, You didn't get it, Not known yet | Screen | Paid to your bank | Payouts | No | `money/paid-to-your-bank.md` | Written | `web/src/lib/payouts.ts` `phone:chat/payouts_page#PayoutsPage` |
| A payment company that is not connected now, so newer payouts are not shown | Screen | Paid to your bank, Connect it again | Payouts | No | `money/paid-to-your-bank.md` | Written | `web/src/pages/MoneyPayouts.tsx` `phone:chat/payouts_page#PayoutsPage` |
| A sale left out of the payouts shows under Leaks | Screen | Money, Leaks | Money, Leaks | A card in the chat | `money/paid-to-your-bank.md` | Written | `engine/leaks/leaks.go` |

## Receive money with Taskiem

Getting an account number of your own that customers pay into.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Open a Taskiem wallet: Turn it on (owners only) | Action | Settings, Payments, Turn it on | Wallet, Open a wallet | No | `money/receive-money.md` | Written | `web:pages/ReceiveMoney#TurnOn` `phone:chat/saved_accounts#OpenWalletSheet` `api:POST /v1/settings/receive-money` |
| Whose money will it hold?: your own, or other people's too | Setting | Settings, Payments, before you turn it on | No | No | `money/receive-money.md` | Written | `web:pages/ReceiveMoney#TurnOn` |
| Whose money it holds is chosen once: to change it, ask Taskiem | Limit | Settings, Payments | No | No | `money/receive-money.md` | Written | `web:pages/ReceiveMoney#TurnOn` |
| Your business email, and the director's 11-digit BVN, asked once | Setting | Settings, Payments | Open a Taskiem wallet | No | `money/receive-money.md` | Written | `web:pages/ReceiveMoney#TurnOn` `phone:chat/saved_accounts#OpenWalletSheet` |
| Your account number: copy it to share | Action | Settings, Payments, or Money, Overview | Wallet, Add money, Copy | Type "my account number" | `money/receive-money.md` | Written | `web/src/pages/ReceiveMoney.tsx` `phone:chat/wallet_page#_AddMoney` `api/receive_money.go` |
| Ask for the number again when the bank did not give one | Action | Settings, Payments, Ask for the number again | No | No | `money/receive-money.md` | Written | `web/src/pages/ReceiveMoney.tsx` |
| Use a payment company you already have instead | Action | Settings, Payments, or Start | Wallet, I have an account (opens the web) | No | `money/receive-money.md` | Written | `web:pages/ReceiveMoney#TurnOn` `mobile/lib/chat/wallet_page.dart` |
| Only owners open the wallet; others are told to ask one | Limit | Settings, Payments | Wallet, No wallet yet | A link to the page | `money/receive-money.md` | Written | `web/src/lib/receiveMoney.ts` `mobile/lib/chat/wallet_page.dart` `api/receive_money.go` |
| Who sees the account number and the balance: everyone who can see invoices, cashiers too | Limit | Settings, Payments | Wallet | "You cannot record money in" and the business's name | `money/receive-money.md` | Written | `api/receive_money.go` `engine/access/access.go` |
| Held: in your own account, or with others and counted as yours | Screen | Settings, Payments | No | No | `money/receive-money.md` | Written | `web/src/pages/ReceiveMoney.tsx` |
| Live or Practice: real money or not | Screen | Settings, Payments | No | No | `money/receive-money.md` | Written | `web/src/pages/ReceiveMoney.tsx` |
| A wallet cannot be closed or turned off | Limit | No | No | No | `money/receive-money.md` | Written | `api/receive_money.go` |

## Your business wallet

The business's own Taskiem wallet: what it holds, adding money, sending it, and its statement.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Wallet: the balance and the account number | Screen | Money, Wallet | Wallet | Type "balance" or "open wallet" | `money/your-wallet.md` | Written | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` `api/receive_money.go` |
| Hide or show the balance on this phone | Action | No | Wallet, on the card | No | `money/your-wallet.md` | Written | `mobile/lib/chat/wallet_page.dart` |
| Add money: copy or share the account number | Action | Wallet, Add money | Wallet, Add money | Type "my account number" | `money/your-wallet.md` | Written | `route:/money/wallet` `phone:chat/wallet_page#_AddMoney` |
| Send money from the wallet | Action | Wallet, Send | Wallet, Send | Type "send 45k to @chidi" | `money/your-wallet.md` | Written | `route:/money/wallet` `phone:chat/wallet_page#openWalletSend` |
| Send to: a bank account, a saved person, or several people | Action | Pay people | Wallet, Send, Send money | No | `money/your-wallet.md` | Written | `route:/payments/:id?` `phone:chat/wallet_page#openWalletSend` |
| Buy airtime and pay bills from the wallet | Action | Wallet, Airtime and bills | Wallet, Bills | Say what you want to buy | `money/your-wallet.md` | Written | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` |
| The latest money in and out: all the business's money on the web, the wallet's only on the phone | Screen | Wallet, Latest movements | Wallet, Recent transactions | No | `money/your-wallet.md` | Written | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` |
| Wallet statement: a PDF or a CSV, of all the business's money on the web, of the wallet only on the phone | Action | Wallet, Statement | Wallet, Statement | No | `money/your-wallet.md` | Written | `web:pages/Wallet#StatementCard` `phone:chat/wallet_page#WalletPage` `phone:chat/transactions_page#TxExportSheet` |
| Only those who may pay people can send or buy from the wallet | Limit | Wallet | Wallet | No | `money/your-wallet.md` | Written | `route:/money/wallet` `phone:chat/wallet_page#WalletPage` |
| Available and ledger balance | Screen | No | Wallet, on the card, when they differ | No | `money/your-wallet.md` | Written | `mobile/lib/chat/wallet_page.dart` |
| A PDF statement holds at most 2,000 transactions, and a period 400 days | Limit | Wallet, Statement; Transactions, Download | Wallet, Statement | No | `money/your-wallet.md` | Written | `api/money_statement.go` `api/money_reports.go` |

## Withdraw to your bank

Moving money from the business wallet to your bank, by hand or by itself.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Withdraw to your bank | Action | Settings, Payments, Withdraw to your bank | Wallet, Withdraw | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#Withdraw` `phone:chat/withdraw#WithdrawPage` `phone:chat/withdraw#_WithdrawPage` `api:POST /v1/receive-money/withdraw` |
| All of it: withdraw the whole balance | Action | No | Withdraw, All of it | No | `money/withdraw.md` | Written | `phone:chat/withdraw#_WithdrawPage` |
| Check a withdrawal and confirm it | Action | No | Withdraw, Continue, Confirm | No | `money/withdraw.md` | Written | `phone:chat/withdraw#WithdrawConfirmPage` `phone:chat/withdraw#_WithdrawConfirmPage` |
| Confirm a withdrawal: your PIN, your passkey or a code from your authenticator app on the web, your PIN or a passkey on the phone | Action | Withdraw to your bank, the box that opens | Withdraw, the PIN sheet | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#Withdraw` `phone:chat/withdraw#_WithdrawConfirmPage` `api:POST /v1/receive-money/withdraw` |
| A withdrawal is at least ₦1 | Limit | Withdraw to your bank | Withdraw | No | `money/withdraw.md` | Written | `api:POST /v1/receive-money/withdraw` `phone:chat/withdraw#_WithdrawPage` |
| An owner approves each withdrawal before it goes | Limit | Withdraw to your bank, then Approvals | Confirm, then the approval | A card in the Taskiem chat, or type "approvals" | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#Withdraw` `phone:chat/withdraw#_WithdrawConfirmPage` |
| Bank account withdrawals go to (owners only, confirmed with a PIN, passkey or code; every owner is told) | Setting | Settings, Payments, Your bank and Your account number | Wallet, Withdrawal account | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#WithdrawTo` `phone:chat/withdraw#WithdrawalAccountPage` `phone:chat/withdraw#_WithdrawalAccountPage` `api:PUT /v1/settings/receive-money/withdrawals` |
| Two owners approve withdrawals from an amount you set, that amount too | Setting | Settings, Payments, Two owners approve from (₦, optional) | Withdrawal account, Two owners approve from | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#WithdrawTo` `phone:chat/withdraw#_WithdrawalAccountPage` `api:PUT /v1/settings/receive-money/withdrawals` |
| A business with one owner cannot ask for two owners' approval | Limit | Settings, Payments | Withdrawal account | No | `money/withdraw.md` | Written | `api:PUT /v1/settings/receive-money/withdrawals` `api/receive_money.go` |
| Send money to your bank automatically: off, every week, or above an amount (owners only) | Setting | Settings, Payments, Send money to your bank automatically | Wallet, Automatic transfers | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#AutoTransfersPage` `phone:chat/withdraw#_AutoTransfersPage` `api:PUT /v1/settings/receive-money/sweep` |
| Day and time of the weekly transfer (Lagos time) | Setting | Send money to your bank automatically, Day and Time (Lagos) | Automatic transfers, Day and Time | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| When my wallet holds more than: the amount that starts a transfer | Setting | Send money to your bank automatically | Automatic transfers, When it holds more than | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| Keep in my wallet: what an automatic transfer leaves behind | Setting | Send money to your bank automatically | Automatic transfers, Keep in the wallet | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| An automatic transfer starts from ₦1,000, and is checked every hour | Limit | Send money to your bank automatically | Automatic transfers | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` `api/receive_money_sweep.go` |
| Automatic transfers go only to your saved bank account, with no approval | Limit | Send money to your bank automatically | Automatic transfers | No | `money/withdraw.md` | Written | `web:pages/ReceiveMoney#SweepToBank` `phone:chat/withdraw#_AutoTransfersPage` |
| The owner is told each time money is sent automatically, or could not be | Message | No | No | The WhatsApp or Telegram you linked, or an email | `money/withdraw.md` | Written | `api/receive_money_sweep.json` `web:pages/ReceiveMoney#SweepToBank` |
| Approve or reject a withdrawal | Action | Approvals, Withdraw to my bank | Today, the card that needs your OK | The card, or type "approvals" | `money/withdraw.md` | Written | `web/src/pages/Approvals.tsx` `api/approvals.go` `engine/runtime/approvals.go` |
| Who asked cannot approve, unless the business has one owner, or two owners must approve and there are only two | Limit | Approvals | The card | The card | `money/withdraw.md` | Written | `engine/runtime/approvals.go` `api/receive_money.go` |
| A withdrawal nobody approves in 48 hours is rejected | Limit | Approvals | The card | No | `money/withdraw.md` | Written | `api/receive_money.go` |
| Cancel a withdrawal that waits | Action | Follow the withdrawal, or Activity, then Cancel run | No | No | `money/withdraw.md` | Written | `web/src/pages/ReceiveMoney.tsx` `engine/access/access.go` |
| The owners are told that a withdrawal was paid, failed or was not approved | Message | No | No | The WhatsApp or Telegram you linked, or an email | `money/withdraw.md` | Written | `templates/library/withdraw-to-bank.json` `connectors/notify/manifest.yaml` |
| With the rule that a second person agrees, a new bank account or automatic transfer waits | Limit | Settings, Payments | Withdrawal account, Automatic transfers | No | `money/withdraw.md` | Written | `api/receive_money.go` `api/receive_money_sweep.go` |

## Receipts and credit notes

The receipt a customer gets for a payment, and the credit note when they paid too much.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A receipt: who paid, how, what for and what was left after that payment | Screen | A linked business's chat, View receipt; a customer's chat, Sales, the sale | The customer's chat, View receipt | No | `money/receipts.md` | Written | `phone:chat/receipts#ReceiptPage` `web/src/lib/linkchat.ts` |
| A credit note: extra money kept as the customer's credit | Screen | A linked business's chat, View credit note; a customer's chat, Sales, the sale | The customer's chat, View credit note | No | `money/receipts.md` | Written | `phone:chat/receipts#CreditNotePage` |
| Download or share a receipt or credit note as a PDF | Action | Download PDF on the card, or View receipt on the sale | The receipt, Download or Share | No | `money/receipts.md` | Written | `phone:chat/receipts#_docFoot` |
| Check that a receipt or credit note is real | Action | The check link on it | The receipt, Check this receipt | The Check receipt button on WhatsApp | `money/receipts.md` | Written | `phone:chat/receipts#ReceiptPage` `phone:chat/receipts#CreditNotePage` `whatsapp:taskiem_receipt` |
| A receipt for each payment, to the customer | Message | The chat between you | The chat between you | WhatsApp | `money/receipts.md` | Written | `whatsapp:taskiem_receipt` |
| A voided receipt, and why | Screen | The receipt's card in the chat | The receipt | No | `money/receipts.md` | Written | `phone:chat/receipts#ReceiptPage` |
| The receipt's number on the invoice | Screen | The invoice, Payments | The invoice, Payments | No | `money/receipts.md` | Written | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Open a receipt from the line in the chat with Taskiem | Action | No: the line is only words | The chat with Taskiem, tap the line | No | `money/receipts.md` | Written | `mobile/lib/chat/receipts.dart` |
| Undo a payment, which voids its receipt | Action | The invoice, Payments, Undo | The invoice, Payments, Undo | `undo cash` and the order's number | `money/receipts.md` | Written | `api:POST /v1/invoices/{id}/payments/{payment}/undo` |
| A receipt was voided | Message | The chat between you | The chat between you | WhatsApp and Telegram, or by SMS or email | `money/receipts.md` | Written | `api/receipts.go` |
| Extra money kept as credit, with its credit note | Message | The chat between you | The chat between you | WhatsApp and Telegram, or by SMS or email | `money/receipts.md` | Written | `api/receipts.go` |
| Received, from whom, and the receipt's number | Message | The chat with Taskiem | The chat with Taskiem | No | `money/receipts.md` | Written | `api/receipts.go` |
| A customer's own receipt, in their chat with the business | Screen | You, the chat, View receipt or Download PDF | You, the chat, View receipt | `my orders` gives their page | `money/receipts.md` | Written | `web/src/pages/PersonChats.tsx` `phone:chat/receipts#ReceiptPage` `api/orders_link.go` |

## Things we have

What the business bought to keep, one row each: machines, furniture, phones.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Things we have: what you own and what it cost | Screen | Money, Things we have | Money, Things we have | No | `money/things-we-have.md` | Written | `route:/money/things` `web:pages/Things#ThingsPage` `phone:chat/things_page#ThingsPage` |
| Search by name, label, supplier or serial number | Action | Things we have, the search box | Things we have, the search box | No | `money/things-we-have.md` | Written | `web:pages/Things#ThingsPage` `phone:chat/things_page#ThingsPage` |
| Show newest first, or by label | Action | No | Things we have, Show | No | `money/things-we-have.md` | Written | `phone:chat/things_page#ThingsPage` |
| Show those no longer had | Action | Things we have, Show those no longer had | Things we have, Show those no longer had | No | `money/things-we-have.md` | Written | `web:pages/Things#ThingsPage` `phone:chat/things_page#ThingsPage` |
| Add something we have | Action | Things we have, Add something we have | Things we have, Add something we have | No | `money/things-we-have.md` | Written | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` `api:POST /v1/things` |
| Its cost and the day it came | Setting | Add something we have, What it cost and When it came | Add something we have, What it cost and When it came | No | `money/things-we-have.md` | Written | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` |
| Its label | Setting | Add something we have, Label; or the thing, Change the details | Add something we have, Label; or the thing, Label | No | `money/things-we-have.md` | Written | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` `phone:chat/things_page#_ThingPageOpen` |
| Its serial number, warranty and note | Setting | The thing, Change the details | The thing, Details | No | `money/things-we-have.md` | Written | `web:pages/Things#DetailsModal` `phone:chat/things_page#_TextSheet` `phone:chat/things_page#_ThingPageOpen` `api:PATCH /v1/things/{id}` |
| One thing: its cost, its status and the order it came on | Screen | Things we have, press one | Things we have, tap one | No | `money/things-we-have.md` | Written | `route:/money/things/:id` `phone:chat/things_page#ThingPage` `phone:chat/things_page#_ThingPageOpen` |
| Say what happened to it: sold, broken, given away or gone | Action | The thing, What happened to it | The thing, Status | No | `money/things-we-have.md` | Written | `web:pages/Things#StatusCard` `phone:chat/things_page#_ThingPageOpen` `api:PATCH /v1/things/{id}` |
| What it sold for, in cash or by transfer: it counts as money in | Setting | The thing, Sold, What it sold for (optional) and Paid | The thing, Sold, Sold for | No | `money/things-we-have.md` | Written | `web:pages/Things#StatusCard` `phone:chat/things_page#SoldSheet` `api:PATCH /v1/things/{id}` |
| Once its price is recorded, it stays sold | Limit | The thing | The thing | No | `money/things-we-have.md` | Written | `web:pages/Things#StatusCard` `phone:chat/things_page#_ThingPageOpen` |
| Only someone who manages money can record what it sold for | Limit | The thing, Sold | The thing, Sold | No | `money/things-we-have.md` | Written | `web:pages/Things#StatusCard` `phone:chat/things_page#SoldSheet` |
| A name is at most 200 characters, a serial number 100 and a note 500 | Limit | Add something we have | Add something we have | No | `money/things-we-have.md` | Written | `web:pages/Things#AddThingModal` `phone:chat/things_page#AddThingSheet` |
| Add the price of a thing marked sold before without one | Action | The thing, What it sold for (optional) | The thing, Add what it sold for | No | `money/things-we-have.md` | Written | `web:pages/Things#StatusCard` `phone:chat/things_page#_ThingPageOpen` `api:PATCH /v1/things/{id}` |
| Change its name, what it cost and when it came | Action | The thing, Change the details | The thing, Change | No | `money/things-we-have.md` | Written | `phone:chat/things_page#_CostSheet` `web/src/pages/Things.tsx` `api:PATCH /v1/things/{id}` |
| Take off a thing added by mistake | Action | The thing, Added by mistake? Take it off | The thing, Added by mistake? Take it off | No | `money/things-we-have.md` | Written | `api:DELETE /v1/things/{id}` |
| What it cost is from ₦0 to ₦100,000,000 | Limit | Add something we have | Add something we have | No | `money/things-we-have.md` | Written | `api:POST /v1/things` |
| Only the rows that came on one order | Screen | The order, its line, On Things we have | The order, On Things we have | No | `money/things-we-have.md` | Written | `web:pages/Things#ThingsPage` `phone:chat/purchases_page#PurchasePage` |
| Which roles can see the list, and which can add and change | Limit | Things we have | Things we have | No | `money/things-we-have.md` | Written | `api:POST /v1/things` |

## Your accountant

Saving your accountant once, and emailing them your money in a tap.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Save your accountant: their name, email and which files they get | Setting | Money, Settings, Your accountant | Money, under Settings, Your accountant | No | `money/your-accountant.md` | Written | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` `api:PUT /v1/money/accountant` |
| Email the week's money to your accountant | Action | The card on Monday, Send to my accountant | The card on Monday, Send to accountant | No | `money/your-accountant.md` | Written | `web:pages/MoneyAccountant#AccountantSheet` `phone:chat/money_week_card#AccountantSheet` `api:POST /v1/money/accountant/send` |
| Files to choose from: Statement (PDF), Money log, Invoices and Accounting journal | Setting | Your accountant, Files | Your accountant, Files | No | `money/your-accountant.md` | Written | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` |
| Your money, by email from Taskiem in your business's name | Message | Email, to your accountant | Email, to your accountant | No | `money/your-accountant.md` | Written | `api:POST /v1/money/accountant/send` `api/money_accountant.go` |
| At most 10 emails to your accountant in a day | Limit | Send to your accountant | Send to your accountant | No | `money/your-accountant.md` | Written | `api/money_accountant.go` |
| Only someone who manages money can save the accountant | Limit | Money, Settings, Your accountant | Money, under Settings, Your accountant | No | `money/your-accountant.md` | Written | `web:pages/MoneyAccountant#AccountantFields` `phone:chat/money_week_card#AccountantSheet` |
| Get last week's statement as a PDF, from Monday's card | Action | The card on Monday, Get the statement (PDF) | The card on Monday, Statement (PDF) | No | `money/your-accountant.md` | Written | `web/src/pages/ChatMoneyWeekCard.tsx` `mobile/lib/chat/money_week_card.dart` |
| "Sent the week's money to" and the accountant's name, in the sender's chat | Message | The chat with Taskiem | The chat with Taskiem | No | `money/your-accountant.md` | Written | `api/money_accountant.go` |
| Remove your accountant | Action | Money, Settings, Your accountant, Remove | Money, under Settings, Your accountant, Remove your accountant | No | `money/your-accountant.md` | Written | `api:DELETE /v1/money/accountant` |

## Belongs on other pages

Shared parts found with the money screens; each row names the page it goes on.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A bill from a supplier, opened from the Taskiem chat: pay, query, or say you paid outside Taskiem | Screen | The Taskiem chat, Tools, Bills, a bill | The Taskiem chat, Tools, Bills, a bill | No | `paying/supplier-bills.md` | Written | `phone:chat/money_sheets#BillView` `phone:chat/money_sheets#choiceBox` `web/src/pages/ChatMoney.tsx` |
| A price in naira on a product or service, from the chat's form | Setting | The Taskiem chat, Tools, Products, a product, Price | The Taskiem chat, Tools, Products, a product | Type `price jollof rice 2500` | `shop/products.md` | Written | `web:pages/ChatToolForms#Money` `mobile/lib/chat/tool_forms.dart` |
| How you get it: Pickup or Delivery, the place, and the delivery area | Setting | Check your order, or the basket | Check your order, or the basket | No | `you/order-in-a-chat.md` | Written | `web:pages/CheckoutWays#WaySwitch` `web:pages/CheckoutWays#TickRows` `web:pages/CheckoutWays#CheckoutWays` |
