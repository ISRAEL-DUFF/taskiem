# Invoices: everything in it

Asking customers for money: making and sending invoices, matching what comes in, the book of who owes you, and statements.

## Send an invoice

How to make an invoice, save it as a draft or send it, and what the customer gets.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Invoices: everything you asked customers to pay, newest first | Screen | Money, Invoices | Money, Invoices | Type "/invoices" | `invoices/send-an-invoice.md` | To do | `route:/invoices` `web:pages/Invoices#Invoices` `phone:chat/invoices_page#InvoicesPage` `chat:money.invoices` |
| Your unpaid invoices in the chat, the late ones first | Screen | The Taskiem chat | The Taskiem chat | Type "/invoices" or "unpaid invoices" | `invoices/send-an-invoice.md` | To do | `chat:money.invoices` |
| Show only invoices with one status (sent, part-paid, overdue, paid, draft, recorded, notebook debts, void) | Action | Invoices, Show | Invoices, Show | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#Invoices` `phone:chat/invoices_page#InvoicesPage` |
| See how much is still due, not due yet and overdue | Screen | No | Invoices, Still due | Type "/invoices" for the total | `invoices/send-an-invoice.md` | To do | `phone:chat/invoices_page#InvoicesPage` |
| Make a new invoice | Action | Invoices, New invoice | Invoices, the plus (New invoice) | Type "invoice Ada 25,000 for 5 bags of rice" | `invoices/send-an-invoice.md` | To do | `route:/invoices/new` `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `phone:chat/invoices_page#_InvoiceEditorPageOpen` `api:POST /v1/invoices` `chat:money.invoice` |
| Make a quick invoice from the chat's Invoices tool: who, what for, how much | Action | The Taskiem chat, Invoices, New invoice | The Taskiem chat, Invoices, New invoice | The Taskiem chat, Invoices, New invoice | `invoices/send-an-invoice.md` | To do | `web:pages/ChatMoney#InvoiceAdd` `phone:chat/money_sheets#InvoiceAdd` `api:POST /v1/invoices` |
| Invoice a business you are chatting with | Action | The business's chat, Invoice them | The business's chat, Invoice them | Type "invoice" and the business's name | `invoices/send-an-invoice.md` | To do | `web:pages/ChatMoney#InvoiceAdd` `phone:chat/money_sheets#InvoiceAdd` |
| Choose who it is for: a linked business, or someone else | Action | New invoice, Who is it for? | New invoice, Customer | Name them; Taskiem asks which when more than one fits | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Fill the customer from someone you saved | Action | New invoice, the saved button | New invoice, the saved button | Type "invoice @acme 25k" | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Pick the customer from your phone's contacts | Action | No | New invoice, Name, Pick from your contacts | No | `invoices/send-an-invoice.md` | To do | `phone:chat/invoices_page#InvoiceEditorPage` |
| Phone number or email, or both: where the invoice goes | Setting | New invoice, Phone number, Email | New invoice, Phone number, Email | Taskiem asks for one | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| One amount, or a list of items | Setting | New invoice, What it is for | New invoice, What it is for | Name the items in the message | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `web:pages/Invoices#ItemsEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Add or remove an item, with its quantity and price each | Action | New invoice, Add an item, Remove | New invoice, Add an item, Remove | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#ItemsEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Due date, and a time it is due by | Setting | New invoice, Due date, then Due by (Lagos time) | New invoice, When is it due? | Add "by Friday 5pm" to the message | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `chat:money.invoice` |
| Note for the customer | Setting | New invoice, Note for the customer | New invoice, Note for the customer | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Payments connection, for this invoice only | Setting | New invoice, More payment options | New invoice, More payment options | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Who pays the transfer fee, for this invoice only | Setting | New invoice, More payment options | New invoice, More payment options | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| The customer may pay part of it, for this invoice only | Setting | New invoice, More payment options | New invoice, More payment options | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` |
| Save it as a draft | Action | New invoice, Save draft | New invoice, Save draft | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `api:POST /v1/invoices` |
| Send it | Action | New invoice, Save and send; or the invoice, Send | New invoice, Save and send; or the invoice, Send | Reply yes when Taskiem shows it | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoiceEditorPage` `phone:chat/invoices_page#InvoicePage` `api:POST /v1/invoices/{id}/send` `chat:money.invoice` |
| Make an invoice from a shop order | Action | No | The order, Invoice this order | No | `invoices/send-an-invoice.md` | To do | `api:POST /v1/storefront/orders/{reference}/invoice` `mobile/lib/chat/sales.dart` |
| Send an invoice as a card to a customer you are chatting with | Action | The customer's chat, Send a card, Invoice | The customer's chat, Send, An invoice | No | `invoices/send-an-invoice.md` | To do | `web:pages/CustomerCards#InvoicePick` `mobile/lib/chat/customer_app.dart` |
| The customer gets the invoice by SMS and email, with a link to its page | Message | After Send, "Sent by SMS and email" | After Send, "Sent by SMS and email" | Taskiem says "Sent" with its number | `invoices/send-an-invoice.md` | To do | `api:POST /v1/invoices/{id}/send` `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| The customer gets the invoice on WhatsApp or Telegram, when they asked for your updates there | Message | No | No | WhatsApp and Telegram, with Pay by transfer and Open invoice | `invoices/send-an-invoice.md` | To do | `whatsapp:taskiem_invoice` `api/invoice_chat.go` |
| A linked business gets the invoice in its bills, with no SMS | Message | Their Bills page and chat | Their Bills page and chat | Taskiem says it went to their bills | `invoices/send-an-invoice.md` | To do | `api:POST /v1/invoices/{id}/send` `web:pages/Invoices#InvoiceEditor` |
| An invoice needs a name of up to 120 characters, and a phone number or an email | Limit | New invoice | New invoice | Taskiem asks for what is missing | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `engine/invoicing/invoicing.go` |
| At most 50 items on an invoice | Limit | New invoice, A list of items | New invoice, A list of items | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#ItemsEditor` `engine/invoicing/invoicing.go` |
| A description is at most 200 characters, and the note 500 | Limit | New invoice | New invoice | No | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `engine/invoicing/invoicing.go` |
| The chat lists at most 8 unpaid invoices and counts the rest | Limit | The Taskiem chat | The Taskiem chat | Type "/invoices" | `invoices/send-an-invoice.md` | To do | `api/chat_invoices_list.go` |
| Only someone who manages invoices can make or send one; others can look | Limit | New invoice | New invoice | Taskiem says you cannot | `invoices/send-an-invoice.md` | To do | `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `chat:money.invoice` |

## Follow, change or cancel an invoice

One invoice's page: what is due, what was paid, sending it again, and putting it right after it was sent.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| One invoice: what is due, what it is for, its details, customer and payments | Screen | Invoices, tap one | Invoices, tap one | No | `invoices/change-or-cancel-an-invoice.md` | To do | `route:/invoices/:id` `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` `phone:chat/invoices_page#_InvoicePageOpen` |
| A quick look at one invoice from the chat | Screen | The Taskiem chat, Invoices, tap one | The Taskiem chat, Invoices, tap one | The Taskiem chat, Invoices, tap one | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/ChatMoney#InvoiceView` `phone:chat/money_sheets#InvoiceView` |
| Change a draft | Action | The invoice, Edit | The invoice, Edit | No | `invoices/change-or-cancel-an-invoice.md` | To do | `route:/invoices/:id/edit` `web:pages/Invoices#InvoiceEditor` `phone:chat/invoices_page#InvoiceEditorPage` `api:PUT /v1/invoices/{id}` |
| Send it again, as a reminder | Action | The invoice, Send again; or in the chat, Send a reminder | The invoice, Send again; or in the chat, Send a reminder | Tap Send reminder on Taskiem's overdue card | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` `web:pages/ChatMoney#InvoiceView` `phone:chat/money_sheets#InvoiceView` `api:POST /v1/invoices/{id}/send` |
| Share or open the page the customer sees | Action | The invoice, "Its page" just after sending | The invoice, Share its page or Open its page | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Open the PDF, to print or attach | Action | The invoice, Open the PDF | The invoice, Open the PDF | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Show the customer's details in full | Action | The invoice, Show customer details | The invoice, Show details | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Call or email the customer | Action | The invoice, tap their number or email | The invoice, Call or Email | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Notes about the customer | Action | The invoice, Notes about them | The invoice, Notes | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Record what they paid, in cash or by transfer | Action | The Taskiem chat, Invoices, tap one, Record a payment | The Taskiem chat, Invoices, tap one, Record a payment | Type "Ada paid 2,000 cash" | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/ChatMoney#InvoiceView` `phone:chat/money_sheets#InvoiceView` |
| See each payment and how it was matched | Screen | The invoice, Payments | The invoice, Payments | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Undo a payment matched to the wrong invoice | Action | The invoice, Payments, Undo | The invoice, Payments, Undo | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` `api:POST /v1/invoices/{id}/payments/{payment}/undo` |
| Open a school receipt for a payment | Action | The invoice, Payments, the receipt's PDF | The invoice, Payments, PDF | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Amend a sent invoice, with a reason | Action | The invoice, Amend… | The invoice, Amend this invoice | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` `api:POST /v1/invoices/{id}/amendments` |
| Add a line to a sent invoice | Action | Amend…, Add a line | Amend this invoice, Add a line | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` |
| Give a discount on a sent invoice | Action | Amend…, Give a discount | Amend this invoice, Give a discount | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` |
| Take a line out of a sent invoice | Action | Amend…, Take a line out | Amend this invoice, Take a line out | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` |
| Collected on behalf of (optional) | Setting | Amend…, Add a line | Amend this invoice, Add a line | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` |
| Cancel an invoice (void it), with the reason | Action | The invoice, Void; or in the chat, Cancel invoice | The invoice, Void; or in the chat, Cancel the invoice | Type "void INV-0042" | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#_VoidSheet` `web:pages/ChatMoney#InvoiceView` `phone:chat/money_sheets#InvoiceView` `api:POST /v1/invoices/{id}/void` `api/invoice_words.go` |
| Settle a query a linked business raised: it stands, or take an amount off | Action | The invoice, Queried by the customer | The invoice, Queried by the customer | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#SettleQuery` `phone:chat/invoices_page#_SettleQuery` `api:POST /v1/invoices/{id}/settle-query` |
| The conversation about an invoice with a linked business | Screen | The invoice, their messages | The invoice, their messages | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| Invoice statuses: draft, recorded, sent, part-paid, paid, overdue, void | Screen | The invoice, Status | The invoice, Status | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` |
| A reason to amend is at most 300 characters | Limit | Amend…, Reason | Amend this invoice, Reason | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` `engine/invoicing/amendments.go` |
| A reason to void is at most 300 characters | Limit | Void, Reason | Void, Reason | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#_VoidSheet` `engine/invoicing/invoicing.go` |
| At most 100 lines on an invoice with its amendments | Limit | Amend… | Amend this invoice | No | `invoices/change-or-cancel-an-invoice.md` | To do | `engine/invoicing/amendments.go` |
| An amendment never brings the total below what was paid, and a paid invoice cannot be voided | Limit | The invoice | The invoice | Taskiem says so | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` `engine/invoicing/invoicing.go` |
| A school's big discount on a sent invoice waits for a second person | Limit | Amend… | Amend this invoice | No | `invoices/change-or-cancel-an-invoice.md` | To do | `web:pages/Invoices#Amend` `phone:chat/invoices_page#_AmendSheet` |

## They say they paid

What to do when a customer says they paid an invoice outside Taskiem.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| They say they paid: payments a customer says they made, waiting for your word | Screen | The invoice, They say they paid; or the invoice's card in their chat | The invoice, They say they paid; or the invoice's card in their chat | No | `invoices/they-say-they-paid.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` `api:POST /v1/invoices/{id}/claims/{claim}/confirm` |
| Say the money came after all, after saying you didn't get it | Action | They say they paid, "It came after all: confirm" | They say they paid, "It came after all: confirm" | No | `invoices/they-say-they-paid.md` | To do | `web:pages/Invoices#InvoicePage` `phone:chat/invoices_page#InvoicePage` `api:POST /v1/invoices/{id}/claims/{claim}/confirm` |
| The customer is told in the chat that you have not received it | Message | Their chat with you | Their chat with you | No | `invoices/they-say-they-paid.md` | To do | `api:POST /v1/invoices/{id}/claims/{claim}/decline` |
| The words you send are at most 1,000 characters | Limit | No | I didn't get it, What they get | No | `invoices/they-say-they-paid.md` | To do | `api:POST /v1/invoices/{id}/claims/{claim}/decline` |

## Match money to invoices

Money that came in without naming its invoice, and how to say what it was for.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| To match: payments that may be for an invoice or order | Screen | Invoices, To match | Invoices, the payments to match, Match | No | `invoices/match-money-to-invoices.md` | To do | `route:/invoices/match` `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` |
| How many payments wait to be matched | Screen | Invoices, the number on To match | Invoices, "payments to match" | No | `invoices/match-money-to-invoices.md` | To do | `route:/invoices/match` `phone:chat/invoices_page#InvoicesPage` |
| Match a payment to the invoice suggested | Action | To match, Match | To match, Match | Tap the invoice on Taskiem's card, or "Yes, match" on WhatsApp | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` `api:POST /v1/money/suggestions/{id}/confirm` |
| Turn a suggestion down | Action | To match, Not this one | To match, Not this one | Tap No on WhatsApp | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` `api:POST /v1/money/suggestions/{id}/reject` |
| How sure a suggestion is (Strong, Likely, Possible) and why | Screen | To match, on each suggestion | To match, on each suggestion | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` |
| Say yes or no to what Taskiem recognised the money as | Action | To match, Yes or No | To match, Yes or No | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` |
| Match a payment to the sale it may be for | Action | To match, "This is it" | To match, "This is it" | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` |
| Match to another invoice or order | Action | To match, Match to another invoice or order | To match, Another invoice or order | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#_OtherMatch` `api:POST /v1/money/entries/{id}/match` |
| Match a payment from its card in the Taskiem chat: search by number, amount or name | Action | The Taskiem chat, the payment's card, Match it | The Taskiem chat, the payment's card, Match it | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/ChatAlerts#MatchSheet` `phone:chat/invoice_match#MatchSheet` |
| Match an entry of the money log to an invoice | Action | The Taskiem chat, Money, an entry, Match to an invoice | The Taskiem chat, Money, an entry, Match to an invoice | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/ChatMoney#MoneyEntryView` `phone:chat/money_sheets#MoneyEntryView` |
| Split a payment across the same customer's invoices | Action | To match, Split across the customer's invoices | To match, Split it | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#SplitForm` `phone:chat/invoice_match#_SplitForm` |
| Keep the rest as the customer's credit, for their next invoice | Setting | Split across the customer's invoices | Split across the customer's invoices | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#SplitForm` `phone:chat/invoice_match#_SplitForm` |
| Split a payment by hand across several invoices and orders | Action | To match, Split by hand across several | To match, Split by hand across several | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#HandSplit` `phone:chat/invoice_match#_HandSplit` |
| The rest is not for an invoice: say what it was | Setting | Split by hand across several | Split by hand across several | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#RestRow` `phone:chat/invoice_match#_HandSplit` |
| Not for an invoice: say what the money was | Action | To match, Not for an invoice… | To match, Not for an invoice | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` |
| Could be owed, and Not explained yet: money with no sure suggestion | Screen | To match, further down | To match, further down | No | `invoices/match-money-to-invoices.md` | To do | `route:/invoices/match` `phone:chat/invoice_match#InvoiceMatchPage` |
| To send back: money that was not yours | Screen | To match, To send back | To match, To send back | No | `invoices/match-money-to-invoices.md` | To do | `route:/invoices/match` `phone:chat/invoice_match#InvoiceMatchPage` |
| Say you sent it back, or undo "not ours" | Action | To send back, Sent back or Undo | To send back, Sent back or Undo | No | `invoices/match-money-to-invoices.md` | To do | `route:/invoices/match` `phone:chat/invoice_match#InvoiceMatchPage` |
| The customer's money: what they owe, their credit, account numbers and payers | Screen | The invoice, The customer's money | The invoice, The customer's money | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#InvoicePage` `mobile/lib/chat/invoice_match.dart` |
| Give this customer an account number of their own | Action | The invoice, Give this customer an account number | The invoice, Give this customer an account number | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#GiveAccount` `phone:chat/invoice_match#_GiveAccount` `api:POST /v1/invoices/{id}/customer-accounts` `api:POST /v1/customer-accounts` |
| Where from: which payment company issues the account number, or enter one by hand | Setting | Give this customer an account number, Where from | Give this customer an account number, Where from | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#GiveAccount` `phone:chat/invoice_match#_GiveAccount` |
| A split has at most 20 parts, and never more than what is left of the payment | Limit | Split by hand across several | Split by hand across several | No | `invoices/match-money-to-invoices.md` | To do | `engine/matching/confirm.go` `web:pages/Invoices#HandSplit` `phone:chat/invoice_match#_HandSplit` |
| Only someone who manages invoices can match money; others can look | Limit | To match | To match | No | `invoices/match-money-to-invoices.md` | To do | `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#InvoiceMatchPage` |
| A school's big payment entered by hand waits for a second person before it is matched | Limit | To match | To match | No | `invoices/match-money-to-invoices.md` | To do | `engine/matching/approval.go` `web:pages/Invoices#WaitingCard` `phone:chat/invoice_match#MatchSheet` |

## Invoice settings

How new invoices are numbered, how customers pay them, and how long they have.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Invoice settings | Screen | Invoices, Settings | Invoices, the gear (Invoice settings) | No | `invoices/invoice-settings.md` | To do | `route:/invoices/settings` `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` `phone:chat/invoices_page#_InvoiceSettingsPageOpen` `api:PUT /v1/invoice-settings` |
| Number prefix | Setting | Invoice settings | Invoice settings | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Next number | Setting | Invoice settings | Invoice settings | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Payments connection | Setting | Invoice settings | Invoice settings, Getting paid | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Who pays the transfer fee | Setting | Invoice settings | Invoice settings, Getting paid | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Customers may pay part of an invoice | Setting | Invoice settings | Invoice settings | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Match strong suggestions automatically | Setting | Invoice settings | Invoice settings | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Your bank account, shown on invoices for customers to pay into (owners only) | Setting | Invoice settings, Getting paid, Set it or Change | Invoice settings, Getting paid, Your bank account | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#GettingPaid` `web:pages/Invoices#BankAccountSheet` `phone:chat/invoice_bank#BankAccountSheet` `api:PUT /v1/invoice-settings/bank-account` |
| Take your bank account off your invoices | Action | Invoice settings, Getting paid, Take it off | Your bank account, Take it off | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#GettingPaid` `phone:chat/invoice_bank#BankAccountSheet` `api:DELETE /v1/invoice-settings/bank-account` |
| Owners are told when the bank account on invoices is changed or taken off | Message | The bell | The bell | The chats they linked | `invoices/invoice-settings.md` | To do | `api:PUT /v1/invoice-settings/bank-account` `api:DELETE /v1/invoice-settings/bank-account` `api/invoice_bank.go` |
| Credit terms: how long customers have to pay a debt you write down | Setting | Invoice settings, Credit terms, Customers have | Invoice settings, Credit terms, Customers have | Type "credit terms 14 days" | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#CreditTerms` `phone:chat/invoices_page#InvoiceSettingsPage` `api:PUT /v1/invoice-settings/credit-terms` `api/chat_debtors.go` |
| Due by: the end of the day, or a time | Setting | Credit terms, Due by | Credit terms, Due by | Type "credit terms 1 day by 5pm" | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#CreditTerms` `phone:chat/invoices_page#InvoiceSettingsPage` `api/chat_debtors.go` |
| Change open debts too, to the new terms | Setting | Credit terms, "Change open debts too" | Credit terms, "Also date the open debts by these terms" | Taskiem asks after you set the terms | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#CreditTerms` `phone:chat/invoices_page#InvoiceSettingsPage` `api:PUT /v1/invoice-settings/credit-terms` |
| A prefix is at most 12 letters, digits, -, _ or / | Limit | Number prefix | Number prefix | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` `engine/invoicing/invoicing.go` |
| The next number only moves forward, never back | Limit | Next number | Next number | No | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#SettingsEditor` `phone:chat/invoices_page#InvoiceSettingsPage` |
| Credit terms run from the same day to 365 days | Limit | Credit terms | Credit terms | Taskiem says so | `invoices/invoice-settings.md` | To do | `web:pages/Invoices#CreditTerms` `phone:chat/invoices_page#InvoiceSettingsPage` `api/chat_debtors.go` |

## Who owes you

The book of debts: writing down who owes you, recording what they pay, and reminding them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who owes you: everyone who owes, and how much in all | Screen | Money, Who owes you | The Who owes you card in the Taskiem chat, See all | Type "who owes me" | `invoices/who-owes-you.md` | To do | `route:/money/owed` `phone:chat/owing#WhoOwesPage` `phone:chat/owing#_WhoOwesPageOpen` `chat:owe.list` |
| The Who owes you card in the Taskiem chat, to fold away or open again | Screen | The Taskiem chat | The Taskiem chat | Type "who owes me" | `invoices/who-owes-you.md` | To do | `web/src/pages/ChatOwing.tsx` `mobile/lib/chat/owing.dart` `chat:owe.list` |
| Search a name or number; show the late, those due soon, or the biggest first | Action | Who owes you, Search and Show | Who owes you, Search and Show | No | `invoices/who-owes-you.md` | To do | `route:/money/owed` `phone:chat/owing#WhoOwesPage` |
| Write down that someone owes you | Action | The Taskiem chat, Someone owes you | The Taskiem chat, Someone owes you | Type "Ada owes 5,000" | `invoices/who-owes-you.md` | To do | `chat:owe.add` `api:POST /v1/debtors/debts` `phone:chat/owing#CustomerPickField` |
| Say when that debt is due | Setting | Someone owes you, When is it due? | Someone owes you, When is it due? | Type "Ada owes 5,000 by 5pm today" | `invoices/who-owes-you.md` | To do | `chat:owe.add` `api:POST /v1/debtors/debts` |
| Choose the customer, or add a new one, with "Did you mean" for a close name | Action | The customer box | The customer box | Taskiem asks which one | `invoices/who-owes-you.md` | To do | `web/src/pages/ChatOwing.tsx` `phone:chat/owing#CustomerPickField` |
| Give a customer's phone number, so reminders can reach them | Action | No | No | Type "Ada's number is 0803 123 4567" | `invoices/who-owes-you.md` | To do | `api/chat_debtors.go` |
| Record that someone paid | Action | Who owes you, Record payment | Who owes you, Record payment | Type "Ada paid 2,000 cash" | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#SomeonePaidSheet` `phone:chat/owing#SomeonePaidSheet` `api:POST /v1/debtors/payments` `chat:owe.paid` |
| Say how they paid, and into which account for a transfer | Setting | Someone paid, How did they pay? | Someone paid, How did they pay? | Taskiem asks cash or transfer, then which account | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#SomeonePaidSheet` `phone:chat/owing#SomeonePaidSheet` |
| See which debts it pays, and choose which it pays first | Action | Someone paid, Pay first | Someone paid, Choose | No | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#SomeonePaidSheet` `phone:chat/owing#SomeonePaidSheet` `api:POST /v1/debtors/payment-plan` |
| What they paid over is kept as their credit | Screen | Someone paid | Someone paid | Taskiem says so before you confirm | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#SomeonePaidSheet` `phone:chat/owing#SomeonePaidSheet` |
| Payment recorded: the card, with its receipt | Screen | The Taskiem chat | The Taskiem chat, Receipt | After you record it | `invoices/who-owes-you.md` | To do | `web/src/pages/ChatOwing.tsx` `phone:chat/owing#DebtPaidChatCard` |
| Undo a payment you recorded | Action | The Payment recorded card, Undo | The Payment recorded card, Undo | No | `invoices/who-owes-you.md` | To do | `web/src/pages/ChatOwing.tsx` `phone:chat/owing#DebtPaidChatCard` `api:POST /v1/debtors/payments/{entry}/undo` |
| One customer: what they owe, each debt, and their credit | Screen | Who owes you, tap them | Who owes you, tap them | Type "balance Ada" | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#CustomerOwingSheet` `phone:chat/owing#CustomerOwingSheet` `api/chat_debtors.go` |
| Send one customer a reminder | Action | The customer, Send a reminder | The customer, Send a reminder | Type "send Ada her balance" | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#CustomerOwingSheet` `phone:chat/owing#CustomerOwingSheet` `api:POST /v1/debtors/remind` `chat:owe.send` |
| Remind everyone who owes you | Action | Who owes you, Remind all | Who owes you, Remind all | No | `invoices/who-owes-you.md` | To do | `web/src/pages/ChatOwing.tsx` `phone:chat/owing#remindAllDebtors` `api:POST /v1/debtors/remind` |
| The customer gets what they owe and a way to pay, by SMS and email | Message | After Send a reminder | After Send a reminder | Taskiem says how it went | `invoices/who-owes-you.md` | To do | `api:POST /v1/debtors/remind` `chat:owe.send` |
| The customer gets their balance on WhatsApp or Telegram, when they asked for your updates there | Message | No | No | WhatsApp and Telegram, with Pay now | `invoices/who-owes-you.md` | To do | `whatsapp:taskiem_balance` `api/invoice_chat.go` |
| Make two records of one customer one (owners only) | Action | The customer, Merge; or the card, Merge | The customer, Merge with another customer; or the card, Merge | No | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#MergeSheet` `web:pages/ChatOwing#CustomerOwingSheet` `phone:chat/owing#mergeTwo` `phone:chat/owing#CustomerOwingSheet` `api:POST /v1/debtors/merges` |
| Keep which name? when two customers become one | Setting | The merge, Keep which name? | The merge, Keep which name? | No | `invoices/who-owes-you.md` | To do | `web:pages/ChatOwing#MergeSheet` `phone:chat/owing#mergeTwo` |
| Undo a merge | Action | The card, Undo | Undo, in the line that shows after | No | `invoices/who-owes-you.md` | To do | `web/src/pages/ChatOwing.tsx` `phone:chat/owing#mergeTwo` `api:POST /v1/debtors/merges/{id}/undo` |
| Taskiem tells you an invoice is overdue, with Send reminder | Message | The card in the Taskiem chat | The card in the Taskiem chat | No | `invoices/who-owes-you.md` | To do | `api/chat_alerts.go` `mobile/lib/chat/alerts.dart` |
| Due soon means due within 3 days | Limit | Who owes you, Due soon | Who owes you, Due soon | No | `invoices/who-owes-you.md` | To do | `engine/invoicing/owing.go` |
| A reminder needs a phone number or an email, and stops after too many messages in an hour | Limit | Send a reminder | Send a reminder | Taskiem says so | `invoices/who-owes-you.md` | To do | `api:POST /v1/debtors/remind` `api/chat_debtors.go` |
| Only someone who manages invoices can record debts, payments or reminders | Limit | Who owes you | Who owes you | Taskiem says you cannot | `invoices/who-owes-you.md` | To do | `route:/money/owed` `chat:owe.add` |

## How a customer pays your invoice

What your customer sees when they open an invoice, and the ways they can pay it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The invoice's page, opened from its link | Screen | The link in the SMS or email | The link in the SMS or email | WhatsApp and Telegram, Open invoice | `invoices/how-customers-pay.md` | To do | `public:invoice` |
| Pay by bank transfer, to an account number made for that invoice | Action | The invoice's page, Pay by bank transfer; or its card in their chat | The invoice's page; or its card in their chat | WhatsApp and Telegram, Pay by transfer | `invoices/how-customers-pay.md` | To do | `public:invoice` `web:pages/PayByTransfer#CustomerInvoiceCard` `api/invoice_chat.go` |
| Get a new account number when the first has expired | Action | The invoice's page, Get a new account number | The invoice's page, Get a new account number | WhatsApp and Telegram, New account number | `invoices/how-customers-pay.md` | To do | `public:invoice` `api/invoice_chat.go` |
| Pay by card | Action | The invoice's page, Pay by card | The invoice's page, Pay by card | No | `invoices/how-customers-pay.md` | To do | `public:invoice` |
| Pay part of it | Action | The invoice's page, Amount to pay | The invoice's page, Amount to pay | No | `invoices/how-customers-pay.md` | To do | `public:invoice` |
| Pay into your bank account, when nothing else is set up | Action | The invoice's page, Pay by bank transfer | The invoice's page, Pay by bank transfer | No | `invoices/how-customers-pay.md` | To do | `public:invoice` `web:pages/Invoices#GettingPaid` |
| Pay what you owe: one page for all a customer's invoices and debts | Screen | The link in a reminder | The link in a reminder | WhatsApp, Pay now | `invoices/how-customers-pay.md` | To do | `engine/publicweb/customer.go` `whatsapp:taskiem_balance` |
| Link their business with yours from the invoice's page | Action | The invoice's page, "Is your business on Taskiem too?" | The invoice's page, "Is your business on Taskiem too?" | No | `invoices/how-customers-pay.md` | To do | `public:invoice` |
| You are told when a customer could not pay online | Message | The bell | The bell | The chats you linked | `invoices/how-customers-pay.md` | To do | `api/pay_unavailable.go` |
| A part payment is at least ₦1,000, or the balance when it is less | Limit | The invoice's page, Amount to pay | The invoice's page, Amount to pay | No | `invoices/how-customers-pay.md` | To do | `public:invoice` |
| At most 5 new account numbers an hour and 20 in all for an invoice | Limit | The invoice's page | The invoice's page | WhatsApp and Telegram, New account number | `invoices/how-customers-pay.md` | To do | `engine/invoicing/accounts.go` `public:invoice` |

## Statement with a linked business

What is open between your business and one you are linked with.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Statement with a linked business: what they owe you, what you owe them | Screen | Their chat or their orders, the statement | Their chat, orders or purchases, the statement | No | `linked/statements.md` | To do | `route:/links/:id/statement` `phone:chat/statement_page#StatementPage` |
| Credit limit, and how much of it is left to use | Screen | The statement, Credit limit and Left to use | The statement, Credit | No | `linked/statements.md` | To do | `route:/links/:id/statement` `phone:chat/statement_page#StatementPage` |

## Add a bank statement

Putting in the money from a bank account Taskiem is not connected to.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Upload a statement: a bank's file added to your money | Screen | Money, Upload statement | Money, Bank statement | No | `money/add-a-bank-statement.md` | To do | `route:/money/statements` `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` `api:POST /v1/money/statements` |
| Account: which bank account it is | Setting | Upload a statement, Account | Upload a statement, Account | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` |
| Choose the statement file (CSV) | Action | Upload a statement, Statement file (CSV) | Upload a statement, Choose the file | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` |
| Match columns myself | Action | Upload a statement, Match columns myself | Upload a statement, Match columns myself | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` |
| Amounts in one column, or two for in and out | Setting | Match the file's columns, Amounts | Match the columns, The amounts are | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` |
| Transfers to confirm: say a line is the same money you already recorded, or different money | Action | Upload a statement, Same money or Different money | Upload a statement, Same money or Different money | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` `api:POST /v1/money/statement-waiting/{id}` |
| The lines that cannot be read, and why | Screen | Upload a statement, after Upload | Upload a statement, after Upload | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` |
| Lines already added are skipped, so the same days can be uploaded again | Limit | Upload a statement | Upload a statement | No | `money/add-a-bank-statement.md` | To do | `api:POST /v1/money/statements` |
| A file is at most 5 MB and 5,000 lines | Limit | Upload a statement | Upload a statement | No | `money/add-a-bank-statement.md` | To do | `web:pages/Money#MoneyStatements` `phone:chat/money_page#MoneyStatementsPage` `engine/moneylog/statement.go` |

## Belonging to other pages

Parts found beside invoices whose help is on another area's page.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The proprietor gets the daily close on WhatsApp | Message | No | No | WhatsApp | `schools/daily-close.md` | To do | `whatsapp:taskiem_daily_close` |
| How far ahead (days) customers may book | Setting | The shop's bookings, Booking rules | Bookings, How you take bookings, How far ahead | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#WindowEditor` `mobile/lib/chat/bookings_page.dart` |
| How soon a booking may start | Setting | The shop's bookings, Booking rules, How soon | Bookings, Soonest a booking can start | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#WindowEditor` `mobile/lib/chat/bookings_page.dart` |
| Change cut-off: how long before the start customers may still move or cancel | Setting | The shop's bookings, Booking rules, Change cut-off | Bookings, Change or cancel | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#WindowEditor` `mobile/lib/chat/bookings_page.dart` |
| Confirm bookings automatically | Setting | The shop's bookings, Booking rules | Bookings, Confirm by themselves | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#WindowEditor` `mobile/lib/chat/bookings_page.dart` |
| Bookings can open at most 180 days ahead | Limit | The shop's bookings, Booking rules | Bookings, How far ahead | No | `shop/booking-settings.md` | To do | `web:pages/StorefrontBookings#WindowEditor` |
