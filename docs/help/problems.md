# Problems found while listing the product

Faults and gaps in Taskiem found on 28 December 2026 while every feature was listed for the help manual. More are added as each page is written. A fault that is fixed is taken off the list. Ten were on 29 December 2026: who hears of a new order and what the bell says, a refund larger than what was paid, one place's staff seeing every place's orders, chat finishing the wrong order, a late price that never reached the customer, and pickup customers not told their order is ready. 47 more were later that day, among them cash left in the records after Undo, deliveries sent as free by mistake, quotes and questions that never closed, and orders nobody was told of. The list was gone through again later that day, after two days of other work on Taskiem came in: that work fixed none of them, and the ones tried again still happened. They were found by reading the code; one marked **tried** was also seen in the running app. **Checked** means a second reading confirmed it; the rest were found once.

When one is fixed, take it off this list and correct the help page it touches.

## People are told something that is not so

| Problem | Where | Checked |
| --- | --- | --- |
| Opening a wallet on the phone does not ask whose money it will hold, a choice made once on the web; the server picks one | `mobile/lib/chat/saved_accounts.dart:934`; `web/src/pages/ReceiveMoney.tsx:154`; `api/receive_money.go:296` | Yes |
| The Payments page says every payment is confirmed with a passkey; a PIN or a fingerprint also works | `web/src/pages/Payments.tsx:96`; `mobile/lib/chat/payments_page.dart:296` | No |
| The phone says customers' voice notes on Telegram are taken; they are taken on the business's own WhatsApp number and in the app | `mobile/lib/voice/voice_customers.dart:708`; `api/customer_chat.go:213` | No |
| A new API key ends after 90 days, and the form that makes it does not say so | `api/auth.go:1111`; `web/src/pages/Members.tsx:369` | Partly |
| Wallet messages on You say to change things "under Account"; You has no such page | `api/you_wallet.go:534`; `mobile/lib/chat/you_wallet.dart:699` | No |

## A person gets stuck

| Problem | Where | Checked |
| --- | --- | --- |
| A brother or sister of a student cannot be added by hand: the page it points to cannot do it, and the same guardian's phone is refused. Only a file works | `web/src/pages/Schools.tsx:309`; `engine/schools/families.go:142` | Yes |
| "Add a phone" for a family that could not be reached opens a page with nowhere to add one | `web/src/pages/SchoolResultsFamilies.tsx:78`; `mobile/lib/school/results_check.dart:1431` | Yes |
| Issuing one student's account number through Flutterwave fails on the phone, which never asks for the parent's BVN or NIN | `engine/schools/accounts.go:944`; `mobile/lib/school/students_page.dart:893` | Yes |
| A rider can say "Could not deliver" only with the chat's button | `api/link_deliveries.go` | No |
| The voice bell's link always opens Questions, and "Still in Payrolla?" does not open the person | `web/src/pages/Voice.tsx`; `web/src/pages/PayrollTeam.tsx:483` | No |
| People who may only prepare or approve payroll cannot open it on the phone | `mobile/lib/chat/payroll_page.dart:48`; `api/auth.go:77` | No |
| In the Bold and Editorial page designs, a school family's page has plain, unstyled boxes and links for the children, and in Bold the invoice's Part-paid label sits at the top corner of the page (seen on the page itself) | `engine/publicweb/static/theme-bold.css:77`; `engine/publicweb/static/theme-editorial.css`; `engine/publicweb/family.go:449` | Yes |

## Found while writing the Orders pages

On 29 December 2026 the 16 Orders pages were written by doing the steps on the web and in chat in a demo business. Phone steps were read in the code, not tried. **Tried** says which it was for each fault. "State by SQL" means the order was put in that state in the database first, then used as normal.

### Money, privacy and orders finished by mistake

| Problem | Where | Tried |
| --- | --- | --- |
| A customer can accept a quote when the business has no way to take money: their page stays on "We are preparing your payment" and the quote closes after 30 minutes. The owner is not told, before or after. The Forms page also has no payment choice for a quote, so a Paystack connection not called "main" cannot be chosen | `engine/storefront/bookings.go` (acceptPrices); `engine/storefront/paystack.go:24`; `web/src/lib/orders.ts:408` | Stuck page yes; the missing choice read |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| Closing a place moves its open orders to the main place. The box now warns that customers who chose to collect there are not told, but nothing tells them | `web/src/pages/OrderPlaces.tsx`; `api/order_places.go` | Yes |
| The question, call-back and quote workflows were corrected on 29 December 2026: a question turned down is closed, and a declined quote is told to its customer. A business that turned them on before keeps its old copy until it installs them again | `templates/library/storefront-enquiry.json`, `storefront-callback.json` | Read only |
| A customer who ordered to pay at once and did not pay is sent nothing when the order closes | `engine/storefront/orders.go` | Read only |
| Messages about a whole refund, and about changed prices, are always in English, whatever language is chosen for customers | `engine/storefront/refunds.go:110`; `engine/storefront/transfers.go:211`; `engine/storefront/orders.go:764` | Read only |
| **Only what needs me** is described as "Cancellations, failed payments, sold out, complaints". I found no message to staff for a customer's failed payment or a complaint. Those that exist (linked cancellations, low stock, money to send back) do not depend on the choice | `web/src/lib/orderDay.ts`; `mobile/lib/chat/order_notices.dart` | Read only |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| What a customer asked for in a quote is not on the quote's page on the web or the phone. It is only in `quotes` (first 160 letters) and the owner's message, and `quotes` drops it once the price is sent | `web/src/pages/StorefrontOrders.tsx`; `mobile/lib/chat/storefront_orders_page.dart`; `api/chat_fronts.go:1170` | Yes on the web, read on the phone |
| A price is sent the moment it is typed, with no "are you sure", and cannot be changed or taken back. The owner can only cancel the quote and ask for a new request | `api/chat_fronts.go:1143`; `web/src/pages/StorefrontOrders.tsx`; `mobile/lib/chat/storefront_orders_page.dart:950` | Yes on the web, read on the phone |
| Only the owner can read a question, or see the number and best time of a call-back, and only the owner is asked to mark them done. A cashier or shift manager sees that one came in and cannot help | `api/storefront_orders.go:199`; `engine/access/access.go`; the two templates (`approver_role` owner) | Yes as a shift manager; cashier and admin read |
| The deposit (50%) and how long a price stands (7 days) can be set by the server but on no screen and not in chat | `engine/storefront/actions.go:83`; `web/src/lib/orders.ts:408` | Read only |
| Neither slip can send a finished order to the customer to confirm the first time. Only New order on the phone can | `web/src/pages/CustomerOrders.tsx:395`; `mobile/lib/chat/customer_orders.dart` | Yes on the web, read on the phone |
| The phone's slip cannot show or change an item's choices | `mobile/lib/chat/customer_orders.dart` (`_line`) | Read only |
| An order a customer types in the Taskiem app is not read into a slip; only WhatsApp ones are | `api/customer_chat.go:337` | Yes |
| No place on either slip to write a note, and the customer's own words are shown as "Note to them" | `web/src/pages/CustomerOrders.tsx`; `mobile/lib/chat/customer_orders.dart` | Read only |
| The web hides **Edit** on replies sent on WhatsApp, while the server supports it (it sends a follow-up) and the phone offers it. | `web/src/lib/edits.ts:72`, `api/message_edits.go:1006`, `mobile/lib/chat/customer.dart:1127` | Read only |
| The web's page of a customer's sale has no **Send invoice**, **Remind them** or **Invoice this order**, though the server offers these actions and the phone has them. On the web you must go to the invoice's page, and I found no way there to invoice an order that has none. | `web/src/pages/Sales.tsx:394`, `mobile/lib/chat/sales.dart`, `api/sales.go` (actionsOf) | Yes (web), phone read |
| On the web, **See in chat** on a customer's sale opens the chat, not the message about the sale; the phone goes to the message. | `web/src/lib/sales.ts:133` | Yes (web), phone read |
| The list of orders that need a rider can be opened on the web only from the bar in the Taskiem chat, and only when nothing waits to be accepted | `web/src/pages/ChatOrderDay.tsx:85` | Yes |
| Typing `orders settings` in chat is answered "No front is called settings. Your fronts: ...", with no way to the page | `api/chat_fronts.go` | Yes |
| All customer orders shows only the newest 50 on the web and the phone, with no "more", no search and no dates | `api/storefront_orders.go:151`; `web/src/pages/StorefrontOrders.tsx:154` | Read only |
| On the Orders page, Enter after pressing a filter presses the filter again instead of opening the order, and after choosing a Place the arrow keys change the place | `web/src/pages/OrderQueue.tsx` | Partly yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| The words for a deposit received ("We have your payment of ... is left to pay.") are in the catalogue, but no ready-made flow sends them | `engine/lang/messages/en.json` (deposit_received) | Read only |
| A second price is answered "cannot be quoted: not allowed in the order's status: AD-ME57SV is price_changed; ..." (code words) | `api/chat_fronts.go:1153`; `engine/storefront/quotes.go:44` | Yes |
| In chat, `order` with a quote's, question's or call-back's number says "waiting for you to accept", though there is nothing to accept. A quote with a price sent shows "Total: ₦0" there. The message to someone who asks for a price says "by SMS" also when it goes by email | `api/whatsapp_storefront.go`; `engine/lang/messages/en.json` | Yes |
| The slip's message card keeps an old total after a change (₦9,000 beside ₦10,600), and a chosen extra is not visibly marked on the web | `web/src/pages/CustomerVoice.tsx`; `web/src/pages/CustomerOrders.tsx` | Yes |
| A failed send shows code words: "whatsapp 400 (code 131026): ...". Two refusals also do: "(pickup_place_id)" and "needs table.edit" | `api/order_drafts_places.go`; `engine/lang/messages/en.json` | The first yes, the refusals read |
| Two different lists are called **Waiting for the customer**. The one on the Orders page shows 0 while orders sent to confirm wait on All customer orders | `web/src/pages/WaitingOrders.tsx`; `web/src/pages/OrderQueue.tsx` | Yes |
| **Make the order**, **Confirm** and **Drop** on the web slip have no "are you sure". Confirm messages the customer and Drop cannot be undone | `web/src/pages/CustomerOrders.tsx` | Yes |
| The box that turns off Orders lists the same step names twice and calls them workflows | `web/src/pages/Areas.tsx` (TurnOff) | Yes |
| A wrong step in the page's address shows "stage is one of to_accept, awaiting, working..." | the Orders page's server answer | Yes |
| Removing the second step moves the unfinished orders in it to **Ready** with no warning | `engine/orderqueue/orderqueue.go:150`; `web/src/pages/OrderSettings.tsx` | Yes |
| **Put in order**: pressing Up on the place under the main one says "Lekki shop moved up. An area two places serve goes to the first.", but nothing moves: the main place is always listed first | `engine/orderqueue/orderqueue.go:539`; `web/src/pages/OrderPlaces.tsx` | Yes |
| A place's opening hours do nothing but show in the app. An order to collect at a place closed on every day was taken | `engine/db/migrations/01840_pickup_from.sql`; `api/order_places.go` | Yes |
| Two places can have the same name, so customers and staff cannot tell them apart | `api/order_places.go` | Yes |
| On All customer orders, an order from a linked business shows "—" for its total, "No online payment" when it is on credit (one paid as soon as it is accepted says so since 28 December 2026), and "No workflow is deployed for this form: set it up under Storefront." | `web/src/lib/orders.ts` (orderTotal); `engine/storefront/orders.go:1324` | Yes |
| The clip button in a customer's chat says "Send a photo, PDF or voice note", but nothing there records a voice note: the web can only attach a sound file, and the phone has only a photo and a PDF. | `web/src/pages/CustomerChat.tsx:1061` | Web yes, phone read |
| On the web, **Send again** on an invoice's page sends to the customer at once, with no question; the phone's **Remind them** asks first. | `web/src/pages/Invoices.tsx:1871` | Yes (web), phone read |
| The chat's top line "Owes ₦5,500.00 on 1 invoice" and the Sales page's **Still owed** ₦8,500 differ for the same customer: the first leaves out accepted orders with no invoice. An owner can read it as the whole debt. | `web/src/pages/CustomerChat.tsx`; `api/sales.go` | Yes |
| The web's **Archived** view shows "No archived chats." under an archived customer. | `web/src/pages/Links.tsx:931` | Yes |
| Minor: **Sales** in the web chat menu is a plain link among menu items, without the menu item role, so a screen reader does not count it. | `web/src/pages/Sales.tsx:86` | Yes |

## Found while writing the Invoices pages

On 29 December 2026 the web and chat steps on the 7 Invoices pages were tried in demo businesses, except where a page's writer could only read the code; phone steps were read in the code and its pictures. No payment company can be connected there, so paying online was read only. **Tried** says which. Ten of the rows first listed here, the seven worst among them, were fixed the same day: money counted twice, a stock sale taking an invoice's money, receipts too long to send, and customers not told that an invoice changed or was cancelled.

### Money counted twice, lost, or on the wrong person

| Problem | Where | Tried |
| --- | --- | --- |
| In chat, a list of items with a due date is misread. `invoice Zainab cake 5,000 and delivery 1,500 by Friday` offers an invoice to a customer called "Zainab cake 5,000 and delivery" for ₦1,500. | `api/whatsapp_invoices.go:130` | Yes |
| Voiding a part-paid invoice leaves the money on the void invoice. It is not offered as credit, for a refund or in To match, and nothing warns you first. "The customer's money" then says Credit: None. The person must know to press Undo on the payment. Typing "void INV-0010" in chat refuses for this reason, but **Cancel invoice** in the chat's Invoices tool does it with no warning. | `web/src/pages/Invoices.tsx` (void box), `web/src/pages/ChatMoney.tsx` (`cancel`), `mobile/lib/chat/money_sheets.dart`, `engine/invoicing/invoicing.go` (`Void`) | Yes (web), phone read |
| "It could be for INV-… (it takes part payments)" shows for almost any smaller payment and names whichever invoice comes first, whoever the customer is. It invites a match to the wrong customer, who then gets a receipt. | `engine/matching/unmatched.go` | Yes |
| Undoing, on the invoice's page, a payment recorded by hand for a customer loses whose money it was. It goes to **To match** with a reference such as "chat:ee18e634-…" and "It could be for INV-0006", another customer's invoice. | `engine/invoicing/invoicing.go:1511` | Yes |
| **Record payment** on a linked business counts on their invoice and puts a receipt in the shared chat. Taskiem's chat says "Their invoices on Taskiem are not changed: they pay those from their bills". The page and the chat also show different amounts for the same business (₦96,000 and ₦0). | `api/debtors.go:460`, `api/chat_debtors.go`, `api/who_search.go` | Yes |
| There is no way to remove or correct an account number given to a customer. | `engine/invoicing/customers.go:94`, `web/src/pages/Invoices.tsx` (`GiveAccount`) | Yes |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| A customer who presses **Pay by transfer** on an invoice's card in the Taskiem app, when the business has no payment company, is sent to the invoice's page, which cannot take it either. The business is never told. It is told only when the page or a WhatsApp or Telegram button was used. | `api/customer_invoice_transfer.go`, `engine/invoicing/accounts.go:755` | Yes |
| After **I didn't get it**, the web says "Told" and the customer's name even when the server answers that the message was not sent (`told: false`). | `web/src/pages/Invoices.tsx:2395`, `api/payment_claims.go:294` | Read only |
| The notice to the seller, and the buyer's form on the web, say a payment made outside Taskiem counts "when the money reaches you and is matched". It counts when the seller confirms it. A seller can wait for something that never happens. | `engine/lang/messages/en.json:9668`, `web/src/pages/Bills.tsx:362` | Yes |
| Recording a payment, or matching one, can send the customer a receipt. Undoing it tells them it was voided. The buttons and boxes do not say so first. | `web/src/pages/ChatOwing.tsx`, `web/src/pages/Invoices.tsx`, `api/receipts.go` | Yes |
| A payment larger than the invoice, matched in one press, is said to be matched in full on the web and the phone ("₦40,800 matched to INV-0015"). The chat says "It is now paid." Neither says that the rest is still waiting. | `web/src/lib/invoices.ts` (`matchedLine`), `api/chat_money_in_card.go:523` | Yes in chat; web and phone read only |
| A payment made for a customer who owes nothing becomes their credit, and the web does not say so. The message reads "Recorded ₦4,000 from" with no name. | `api/debtors.go` | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| An invoice whose number has a / in it cannot be opened. The settings allow / in the prefix ("Up to 12 letters, digits, -, _ or /."), but the invoice's page then says "not found", so it cannot be edited, amended or its payments undone. Only the short view in the Taskiem chat opens it, because it uses the invoice's id. Seen with AK/26-0100. | `engine/invoicing/invoicing.go:388` (`validPrefix`), `api/invoices.go:34` (the routes' `{id}`), `web/src/pages/Invoices.tsx:1756`; the phone builds the same path (read only) | Yes (web and server) |
| Money from a bank statement dated the same day the invoice was sent is never suggested, even with the exact amount and the invoice's number. A statement line has no time, so it counts as midnight, before the invoice. A ₦20,100 transfer with "INV-0017" in its reference showed "It could be for INV-0015 (it takes part payments)", another customer's invoice. | `engine/matching/matching.go:623` | Yes |
| A mistyped phone number cannot be corrected: the invoice counts as Sent though nothing went out, so it cannot be edited. It has to be voided and made again. | `engine/invoicing/invoicing.go:880` | Read only |
| Linked businesses cannot be reminded from **Debtors**: "the customer has no phone number or email to send to". | `engine/invoicing/customerlink.go:249` | Yes |
| When money is matched, explained or taken by a sale on the **To match** page, the card in the Taskiem chat goes on asking. Pressing it gives "this suggestion was closed" or "this suggestion was confirmed". | `api/chat_money_in_card.go` (only answers given in chat change the cards) | Yes |
| A suggestion stays after its invoice is paid by other money. Pressing **Match** then says "Nothing is due on invoice INV-0012; it takes no more." | `engine/matching/confirm.go` (only the payment's own suggestions are closed) | Yes |
| The web's list under **Match to another invoice or order…** looks only at the newest 50 invoices, paid ones too. An old invoice, the one most likely to be waiting for money, is not offered. The phone reads them all. | `web/src/pages/Invoices.tsx:262`, `engine/invoicing/invoicing.go:530` | Read only |
| The chat's list for matching leaves out debts written in the debt book. The web's list leaves out those never sent. Only the chat's **Money** tool offers them. | `api/chat_alerts.go:924`, `web/src/lib/invoices.ts:967` | Yes |
| In chat, only numbers that start with INV- can be voided by typing. A business that changed its prefix gets "Sorry, I did not understand that." for `void AK-0101`. | `api/invoice_words.go:33` | Yes |
| "void the last invoice for Femi" is not understood when Femi is saved as "Femi Ade" and has two open invoices: Taskiem lists what he owes and does not say that nothing was voided. | `api/invoice_words.go` | Yes |
| Saving any invoice setting sends the next number as it was when the page opened. If someone made an invoice since, ticking a box is refused with "The next number cannot go back below 104.", which seems to have nothing to do with it. | `web/src/pages/Invoices.tsx` (`SettingsEditor`), `engine/invoicing/invoicing.go` (`SaveSettings`) | Yes |
| On the web, a customer's "I paid another way" card in their chat is labelled "PRODUCT" and has no **Confirm received** or **I didn't get it**. The seller must open the invoice. | the web's customer chat cards | Yes |
| A customer on Taskiem's website has no **I paid another way** button. Only the phone app has it. | the web's customer chat cards; `mobile/lib/chat/door.dart:526` | Yes |
| The web lists only the newest 50 invoices, with no search and nothing to load more. | `web/src/pages/Invoices.tsx` | Read only |
| The invoice's link shows only just after sending. Later there is no way to copy it without sending the customer another message. | `web/src/pages/Invoices.tsx:1841`, `mobile/lib/chat/invoices_page.dart:723` | Yes (web), phone read |
| A bad phone number is refused only when the invoice is sent. By then a draft is already saved, and trying again can make a second one. | `web/src/pages/Invoices.tsx`, `engine/invoicing/invoicing.go` | Yes (draft saved), second one read |
| When chat asks for the customer's phone number or email, "no" and new commands are taken as a wrong number. Only `cancel` stops it. | `api/whatsapp_invoices.go` | Yes |
| **Merge** on the web's **Debtors** page says "You can undo it" but then shows no message and no **Undo**. On the chat card, **Undo** is gone once the page is opened again. There is no list of merges. | `web/src/pages/WhoOwes.tsx:115`, `web/src/pages/ChatOwing.tsx:365` | Yes |
| **Forget this payer** forgets at once, with no question and no undo. | `web/src/pages/Invoices.tsx:988` | Yes |
| A payer is never remembered from an uploaded bank statement, though the page says "Taskiem remembers the payer". The invoice's number in the bank's description is not read either, only in the reference. | `engine/matching/payers.go:126`, `engine/matching/matching.go:418` | Yes (payers), description read only |
| A payment recorded on the web's **Debtors** page has no **Undo** there. | `web/src/pages/WhoOwes.tsx` | Yes |
| Searching **Debtors** with a full phone number finds nobody. Only the last three or four digits work. | `web/src/lib/owing.ts` (`owedFilter`), `api/debtors.go:78`, `mobile/lib/chat/owing.dart` | Yes (web), phone read |
| The form for a new debt has no box for the day it is due. It can only be said in words. | the **Someone owes you** form | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| A cashier sees customers' full names in chat with `/invoices`, though the Invoices page hides them. | `api/chat_invoices_list.go:27` | Yes |
| Sending an invoice to a linked business says "Nothing was sent: the customer has no phone number or email we can use.", though it reached its Bills. | `web/src/lib/invoices.ts:428`, `mobile/lib/chat/invoices_page.dart:113` | Yes (web), phone read |
| When one person has had too many messages in an hour, **Send again** gives the same wrong reason: "the customer has no phone number or email we can use." | `web/src/lib/invoices.ts:428`, `engine/sender/sender.go` | Yes |
| When too many messages went out, chat says "They have paid since, or have no phone.", which is not the reason. The web says nothing went, without why. | `api/chat_everyday_answers.go`, `engine/lang/messages/en.json` (`wa.everyday.reminded_not`) | Yes |
| After sending, the page does not say when an invoice went by WhatsApp or Telegram. If only those were used, it says nothing was sent. | `web/src/lib/invoices.ts:428`, `mobile/lib/chat/invoices_page.dart:113` | Read only |
| The customer's note, such as "Paid at the shop to Musa", is not shown under **They say they paid** on the web. | `web/src/pages/Invoices.tsx:2358` | Yes |
| On a void invoice, the web still shows **Confirm received** for a payment the customer said they made. Pressing it is refused. | `web/src/pages/Invoices.tsx:2353` | Yes (list seen on the web, refusal from the server) |
| New invoice says "Once sent, it cannot be changed." A sent invoice can be changed with **Amend…**. | `web/src/pages/Invoices.tsx:1678`, `mobile/lib/chat/invoices_page.dart:2058` | Yes |
| An item's price over ₦1,000,000,000 is refused with "needs a quantity of at least 1 and a price of at least 1 kobo", which is not the reason. | `engine/invoicing/invoicing.go:627` | Yes |
| Right after voiding, "The customer's money" on the same page still lists the void invoice as owed, until the page is opened again. | `web/src/pages/Invoices.tsx` (`CustomerDetails`) | Yes |
| The chat's hint when you cancel an invoice ("Kept with the invoice. The customer can no longer pay it.") does not say it cannot be undone. The box takes 500 letters, and the server refuses a reason over 300. | `web/src/pages/ChatMoney.tsx:184`, `mobile/lib/chat/money_sheets.dart:436` | Yes (the hint); the length read only |
| Settling a query with an amount off takes a **Why** of 500 letters on the phone, but it is saved as an amendment's reason, which may have 300. | `mobile/lib/chat/invoices_page.dart:1409`, `api/bills.go:1299` | Read only |
| After setting credit terms in chat, answering "no" to "Apply them to the debts already recorded too" gets no answer at all. | `api/chat_debtors.go:1234` | Yes |
| The draft editor and the "Only a draft can be changed" note tell people to void a sent invoice and send a new one. They do not mention **Amend…**. | `web/src/pages/Invoices.tsx:1362` | Yes |
| After **Match these parts** with the rest explained, the web does not say that the rest was marked. The phone does. | `web/src/lib/invoices.ts:782` (`splitLine`) | Yes (web), phone read |
| Refusals in chat use words from the code, such as "(it takes invoice.manage)". | `api/chat_debtors.go` | Yes |
| Typing `undo` says debts are "in Customers", which is not where they are. | `engine/lang/messages/en.json` | Yes |
| "Last paid ₦5,000" shows after a payment of ₦6,000 that was shared over two debts. | `api/chat_debtors.go` (`waStatement`) | Yes |
| The chat's record of a match made on the web shows a long code in place of the invoice's number ("Matched a payment to invoice 9b204a29-…"). | `api/matching.go` | Yes |
| With no credit terms, chat says "Customers now have No fixed time (no reminders) to pay". | `api/chat_debtors.go` | Yes |

## Found while writing the Money pages

On 29 December 2026 the web and chat steps on the 18 Money pages were tried in demo businesses, with a stand-in for the wallet company; phone steps were read in the code. No payment company could be connected, so payouts and terminal sales were put in by SQL. **Tried** says which.

### Money counted wrong, lost, or sent without enough care

| Problem | Where | Tried |
| --- | --- | --- |
| Changing the bank account that withdrawals and automatic transfers go to asks for no PIN, passkey or code, and no other owner is told. Automatic transfers need no approval either | `api/receive_money.go:690`; `api/receive_money_sweep.go:298` | Yes |
| An order takes the whole of a payment that is bigger than it. ₦50,000 matched to a ₦9,500 order in one press leaves nothing to match: the extra ₦40,500 is not kept as credit, not left in To match and not mentioned. The chat's cards themselves offer the small order for the big payment. An invoice takes only what is due | `engine/matching/confirm.go` (`countPart`), `engine/storefront/matched.go`, `web/src/pages/ChatMoneyInCard.tsx` (`MayBeFor`) | Yes |
| When an order was paid in two parts and the first is undone, the order stays **Paid** (₦5,500 of ₦9,500), though the box says "The order goes back to unpaid". It then refuses the right money: "is already paid, and asks for nothing more". Every part must be undone first | `engine/storefront/matched.go` (`UndoPayment`, `from_status` is empty for a part) | Yes |
| A bank statement with DR/CR in a column of its own is read with every line as money in. Spending is added to income, with no warning, and the lines cannot be removed. | `engine/moneylog/statement.go` | Yes |
| Profit counts loans, the owner's own money, transfers from own accounts and money to send back as money in. A ₦12,000 payment marked as a loan left the profit unchanged, while Income on the Money page fell by ₦12,000. | `engine/moneyreport/spending.go (SpendingOf uses OwnInSettled, not IncomeKobo)`; `engine/moneyreport/moneyreport.go:456-460` | Yes, for a loan; read only for the others |
| Wages paid with Pay people are not in spending or profit, so profit is too high. Only expenses and payouts for a linked supplier's bill are counted. A ₦50,000 payout raised Money out, not costs. | `engine/moneyreport/spending.go:114-117` | Yes, with a payout made by SQL; payments code read only |
| The hint of **Cash in** suggests "the day's cash sales", but sales at the counter and cash orders are counted already, so the day's money is counted twice. No warning, and it cannot be taken out | `web/src/pages/Money.tsx` (`MoneyEntries`), `engine/moneyreport/moneyreport.go` | Yes |
| An expense written by hand and the same expense on an uploaded statement both count as money out. Nothing asks if they are the same. | `engine/moneylog/pairing.go` | Yes |
| An expense or cash written down by typing can never be changed or removed, on the page, the form or the chat. A slip of a zero stays in Money out for good. Only one said by voice can be undone | `engine/moneylog/undo.go` (`UndoEnteredTx`, used by no screen), `api/money.go` | Yes |
| Two real transfers with the same day, amount and words count as one. The only sign is "skipped", as if the second was already in the log. | `engine/moneylog/moneylog.go:107` | Yes |
| A line added from a statement can never be removed or moved to another account, and nothing says so before the upload. The same days uploaded under another account name count twice. | `engine/moneylog/undo.go`; `web/src/pages/Money.tsx:789` | Read only |
| **Same money** and **Different money** are final at one press, with no question and no undo. A wrong press leaves money counted twice, or not at all. | `web/src/pages/Money.tsx` (WaitingLines) | Yes |
| The email to the accountant says "Customers' names are left out.", but names stay in the words of bank lines ("NIP TRF FROM BOLA ADE", "FROM MUSA") in the statement PDF and the money log. The person who sends it is told something that is not so. | `api/money_accountant.go:221`; `engine/moneyreport/moneyreport.go:683` | Yes |
| Chat says more money came in than the Money page: "money in today" and "who paid today" said ₦2,639,700 where Money said ₦2,560,600. Chat adds payouts of sales already counted (₦59,100) and cash withdrawn at the POS (₦20,000). | `api/chat_everyday_answers.go:391-470 (movedIn, waMoneyIn, waWhoPaid)` | Yes, with the payout and withdrawal made by SQL |
| When a thing on Things we have is sold with a price, its money waits in To match and in chat as money not matched, with a reference such as "thing-sale:01a2c173-…", and the chat offers to match it to customers' invoices and orders | `engine/stock/purchases_things.go` | Yes |
| Cash in written down with no reason counts as sales, and then asks to be matched, with a code as its reference | `api/money_entries.go`, `engine/moneylog/statement.go` | Yes |
| The web Wallet page's Statement and Latest movements hold all the business's money, cash sales and bank statements too, though they read as the wallet's. The phone's hold only the wallet's | `web/src/pages/Wallet.tsx:312`, `:351` | Yes |
| The check page always says **Valid** for a credit note, also after the credit was used or given back: nothing can void one. The credit note's PDF says the page answers "Valid or Voided". | `engine/publicweb/receipt.go:109`; `engine/receipts/pdf.go` | Valid seen; the rest read only |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| A person given a leak to follow up is told nothing, in chat, by the bell or by message | `api/money.go` (assign a leak) | Yes |
| Merging two labels cannot be undone, and neither the web nor the phone says so before it is done. | `web/src/pages/MoneyLabels.tsx:216`; `mobile/lib/chat/labels_page.dart (Merge question)` | Yes on the web; phone read only |
| The bell says "Your run of Withdraw to my bank finished" also when the withdrawal failed or was rejected; only the WhatsApp, Telegram or email message says how it went, and only owners get that, not the operator who asked | `templates/library/withdraw-to-bank.json`; `engine/alerts/people.go:226` | Yes |
| The phone's All of it fills in the whole balance, but the bank's fee comes on top, so the withdrawal fails after the owner approved it | `mobile/lib/chat/withdraw.dart:231` | Read only |
| The wallet's fee on money in is told two ways: a school is told it is "added to what the payer sends", but a payment shows the fee taken out of what was sent | `engine/schools/accounts.go:90` | Read only |
| On the web, choosing Everything in Transactions hides Download with no reason given. | `web/src/pages/Transactions.tsx (tx-csv)` | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| With two owners, some withdrawals can never be approved. The owner who saved the bank account counts as the maker of the workflow, so may not approve any withdrawal; the one who asked may not either. If the other owner asks, both are refused, and neither may reject: it waits 48 hours or must be cancelled under Activity | `engine/runtime/approvals.go:248`; `api/receive_money.go:927` | Yes |
| "Two owners approve from" is allowed with two owners, but a withdrawal of that amount can then never be approved, for the same reason. It needs three owners; the check asks for two and its message says "invite a second owner first" | `api/receive_money.go:661`; `engine/runtime/approvals.go:248` | Yes |
| On the web a withdrawal cannot be confirmed with a PIN, though the words say "with your PIN, passkey or authenticator code"; someone with only a PIN is sent to Account | `web/src/stepup.tsx:66`; `api/receive_money.go:1060` | Read only |
| A closed leak can be opened again only from its chat card. The Leaks page has no Undo, and a leak past the first three of one look has no card, so a wrong close of it is for good | `web/src/pages/Money.tsx` (`LeakCard`), `mobile/lib/chat/money_page.dart`, `api/chat_leaks.go` | Yes |
| **Not a leak** on the chat's card about money that came in does not ask what the money was, as the Leaks page does, so the money still waits in To match | `web/src/pages/ChatLeakCard.tsx`, `mobile/lib/chat/leak_card.dart` | Yes |
| **From whom** on Things we have lists no suppliers for a shift manager, a cashier or a builder, who may change it: the list needs an owner or an admin. The phone shows an error | `api/server.go` (`/stock/suppliers`), `web/src/pages/Things.tsx`, `mobile/lib/chat/things_page.dart` | Yes, as a cashier on the web |
| The name, cost and day of a thing on Things we have cannot be corrected, and a thing added by mistake cannot be removed | `engine/stock/purchases_things.go` (`ThingChange`) | Yes |
| A category typed on Cash and expenses does not become a label. The expense is "Not labelled" in Spending, and cannot be given one afterwards | `api/money_entries.go`, `engine/spend/labels.go` | Yes |
| After a merge, the old name is refused for ever: "there is a label called Petrol already; merge the two instead". Petrol is not in the list, so the person cannot merge it. | `engine/spend/labels.go:262-266` | Yes |
| Searching Transactions by the name of who paid finds nothing, though the box says "Who, reference or amount" (phone: "Name, reference or amount"). | `engine/moneyreport/movements.go (later)`; `web/src/pages/Transactions.tsx`; `mobile/lib/chat/transactions_page.dart` | Yes on the web, with a payer added by SQL; phone read only |
| A fee cannot be removed, on the web or the phone, and a name that matches no account is saved without a word | `api/money.go:33`; `engine/leaks/leaks.go:665` | Read only |
| On the web a business cannot open a receipt it gave to a customer who has no chat. The invoice shows only the number, and the "Received … · RCT-…" line in the Taskiem chat is plain words. The phone opens it. | `web/src/pages/Invoices.tsx:2482` | Yes |
| In a customer's chat on the web, the receipt's card has no buttons for the business. The person must go to **Sales**. The phone has View receipt and Download PDF there. | `web/src/pages/CustomerChat.tsx` | Yes |
| An operator can say money was a sale with no invoice, but does not see **Record what was sold**, and nothing says why. The stock then stays too high. | `mobile/lib/chat/money_in.dart:473` | Read only |
| No choice under **Not for an invoice** fits a payment that was added by mistake. | `web/src/lib/moneyIn.ts` | Read only |
| A saved accountant can be replaced but not removed. | `api/money_accountant.go:95` | Yes |
| **Stop** on a payer's rule works at once on the web, with no question, and a stopped rule cannot be started again. The phone asks first. | `web/src/pages/MoneyInSettings.tsx` | Yes on the web, phone read |
| Once a statement line has confirmed a payment recorded by hand, undoing that payment is refused, so a wrong pair cannot be put right. | `engine/moneylog/undo.go` | Read only |
| On the web, Send, Withdraw and Airtime and bills show to staff who may not use them. Send opens a page that says "requires money.pay"; airtime is refused only after the form | `web/src/pages/Wallet.tsx:388` | Yes |
| Staff who may not see money get "requires invoice.read" on Payments and Wallet, and "Loading your payments settings…" that never ends | `web/src/pages/ReceiveMoney.tsx`; `api/auth.go:535` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| A refused approval reads "the maker of a run or workflow cannot approve it, nor can someone acting for them: not allowed", and Approve and Reject are shown to owners who may press neither | `engine/runtime/approvals.go:264`; `web/src/pages/Approvals.tsx` | Yes |
| The phone says two owners approve "over" an amount; the exact amount needs two as well | `mobile/lib/chat/withdraw.dart:463`; `api/receive_money.go:747` | Read only |
| Automatic transfers start at 17:00 on the web and 18:00 on the phone | `web/src/pages/ReceiveMoney.tsx:396`; `mobile/lib/chat/withdraw.dart:646` | Read only |
| In chat, asking for the balance or account number with no right to see it answers "You cannot record money in" the business | `api/receive_money.go:1153` | Yes |
| When the bank gives no account number, the page can show its raw code, such as "KYC_REQUIRED" | `web/src/pages/ReceiveMoney.tsx` | Yes, with the reason set by SQL |
| An order paid in part says **No online payment** and nowhere on its page how much is still to pay | `web/src/pages/StorefrontOrders.tsx` | Yes |
| The label filled in for a new thing is the most used one, whatever the thing is: "Petrol" for a generator | `engine/spend/labels.go`, `web/src/pages/Things.tsx` | Yes |
| The order's page shows a code in place of the person who matched the money: "Suggested, confirmed by 01a2c166-933f-…" | `web/src/pages/StorefrontOrders.tsx` (`OrderMoney`) | Yes |
| After **Match these parts** when some money is left, the form stays filled in and shows "The parts add up to ₦14,500, more than the ₦5,500 left", as if the match had failed | `web/src/pages/Invoices.tsx` | Yes |
| More can be written as recovered than the leak was (₦30,000 on a leak of ₦20,520), and it joins Recovered so far | `engine/leaks/leaks.go` (`Close`) | Yes |
| **See money in** on a sold thing opens the form for writing money down, not the money | `web/src/pages/Things.tsx` | Yes |
| The card that asks to save an expense, in the web and phone chat, does not take a typed "yes": "Sorry, I did not understand that." | `api/chat_expense.go` | Yes |
| The day of a thing, or of an expense, can be in the future | `api/money.go`, `engine/stock/purchases_things.go` | Things yes; expenses read only |
| After only part of a payment is marked, the web says "It has left To match", though the rest still waits there. The same when a sale is smaller than the payment. | `web/src/lib/moneyIn.ts:219` | Yes |
| A statement line with a date in the future is accepted. | `engine/moneylog/statement.go` | Yes |
| The chat's card "A payment of … is not matched yet" writes its time in UTC. A statement line shows a day early ("28 Dec, 23:00" for 29 December), and other money an hour early. | `api/chat_alerts.go:727` | Yes |
| A voided receipt's card in a linked business's chat on the web still says "Paid in full" and "You paid …", and never says why it was voided. | `web/src/pages/Conversation.tsx:1362` (PaperLinks); `web/src/lib/linkchat.ts` (receiptFacts) | Yes |
| On **To match**, an owner is offered **Always treat money from this payer as this** for money whose payer Taskiem does not know, and is refused after pressing Save. The payment's own page hides it. | `web/src/lib/moneyRecognise.ts:65` | Yes |
| The web offers **A payout of our sales** when there are no sales it could be, then refuses it. The phone hides it. | `web/src/pages/MoneyIn.tsx` | Yes |
| In **Not for an invoice** on the web, an old refusal stays after another choice is made, beside the new one. | `web/src/pages/MoneyIn.tsx` (ExplainSheet) | Yes |
| Every transfer into the Taskiem wallet shows the same **Reference**, the wallet's own number, so the reference cannot tell two payments apart. The bank's own number for the transfer is kept but not shown. | `engine/moneylog/moneylog.go:349-375`; `connectors/iswallet` | Yes, with the practice wallet |
| Asked for profit, chat says "I can't work out profit or tax yet", but Money shows a profit. | `engine/lang/messages/en.json:8358` | Yes |
| "my statement for this month" says it can be downloaded as a statement on the Money page. The PDF statement is only on Transactions; the Money page has CSV files. | `api/chat_everyday_answers.go:231`; `engine/lang/messages/en.json (wa.everyday.statement)` | Yes |
| "spent on diesel this week" is not understood in chat: it asks for an amount. "what did we spend on diesel this month" works. | `api/chat_everyday_answers.go:37`; `api/chat_spending.go` | Yes |
| The web's file is saved as "log-2026-12-01-to-2026-12-29.csv", where the page asks for "transactions-…". | `api/money_reports.go (moneyExportOf)`; `web/src/lib/transactions.ts (txExportName)` | Yes |
| A label's line repeats its amount on the web: "Rent ₦90,000" and under it "₦90,000 running costs". | `web/src/pages/MoneySpending.tsx`; `web/src/lib/things.ts (spendingLine)` | Yes |
| Accounts are named with raw words: "Moniepoint_pos (shop)", "Iswallet (taskiem)" on the expense card. | `web/src/lib/invoices.ts (channelWords)`; `web/src/pages/ChatExpenseCard.tsx` | Yes |
| Failed payments are counted in Movements on the Money page. | `engine/moneyreport/moneyreport.go` | Yes, with a failed payment made by SQL |

## Nowhere to do it

The server can do these, and no screen or chat offers them.

- Correct a student's name, admission number or date of birth, or move them to another family.
- Add, change or remove a guardian. Rename or remove a class.
- Remove a member's passkeys when they have lost them.
- Rename a price list. Change a supplier's phone number (the server cannot either).
- Change how you trade with a linked business when it was found with "Find a business" (always both ways).
- Give an order to another member of staff. Send a failed WhatsApp message again.
- Approve a colleague's change that came through Git. Turn AI repair on or off.

Only by typing in chat: price a quote, turn a workflow off, change a table's title, sign out everywhere.

## Technical words an owner sees

| Problem | Where | Checked |
| --- | --- | --- |
| The plan cards show `storefront_pay_on_order` and `receive_money` | `web/src/lib/billing.ts:166`; `web/src/pages/Billing.tsx:213` | Yes |
| The plan's limits show their code names | `web/src/pages/Settings.tsx:278` | No |

## On the web only, or the phone only

| Web only | Phone only |
| --- | --- |
| The bell's list of notifications (checked) | New order from the Orders page, and undoing an order's step |
| Most of the order desk: held, all, discount codes, agents, profit | See and report ratings |
| Editing the shop's page: look, forms, its own address | "I paid another way" on an invoice; pay an order by transfer in the chat |
| Changing a password, the authenticator app, removing a passkey, billing | The list of phones a person is signed in on |
| Say why an order is declined | Change a term's name and dates |
| Days of stock left; count the shelf with a file | Count with the barcode; correct "Made today" |
| Send a term's draft invoices | Products and services in Discover |
| Take someone's item out of a shared basket | Pay an account number written in a person's chat |

Accepting orders asks "are you sure?" on the phone and in chat. The web accepts at once, though it cannot be undone.

Invoicing a school term starts on "drafts" on the web and "Send now" on the phone, which is easy to send by mistake.

## One thing, two names

| Web | Phone |
| --- | --- |
| Staff | Team |
| Pay people | Payments |
| What staff may pay | What others may pay |
| Paid to your bank | Payouts |
| Fronts | Other pages |
| Reorder at | Low at |
| Orders to suppliers | Supplies |
| Can't deliver | Can't take it |
| Your addresses | Saved addresses |
| Who can find me by my number | By my number |
| Customers can start a chat with you | Take chats in the Taskiem app |
| Post a payment | Record a payment |
| Debtors | Debtors and reminders |
| Your PIN | PIN |
| Accept and Decline on Orders, but Approve and Reject on Approvals, for the same order | Accept and Decline |

## In the code, never shown

`AppSignUpScreen` (`mobile/lib/screens/app_sign_up.dart:19`), `ComingTab` (`mobile/lib/screens/home_tabs.dart:297`), and setting a PIN with a passkey on the phone (`mobile/lib/screens/you_pin.dart:378`).
