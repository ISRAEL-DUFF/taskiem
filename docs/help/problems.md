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
| Issuing one student's account number through Flutterwave fails on the phone, which never asks for the parent's BVN or NIN | `engine/schools/accounts.go:944`; `mobile/lib/school/students_page.dart:893` | Yes |
| The voice bell's link always opens Questions | `web/src/pages/Voice.tsx` | No |

## Found while writing the Orders pages

On 29 December 2026 the 16 Orders pages were written by doing the steps on the web and in chat in a demo business. Phone steps were read in the code, not tried. **Tried** says which it was for each fault. "State by SQL" means the order was put in that state in the database first, then used as normal.

### Money, privacy and orders finished by mistake

| Problem | Where | Tried |
| --- | --- | --- |
| A customer can accept a quote when the business has no way to take money: their page stays on "We are preparing your payment" and the quote closes after 30 minutes. The owner is not told, before or after. | `engine/storefront/bookings.go` (acceptPrices); `engine/storefront/paystack.go:24`; `web/src/lib/orders.ts:408` | Stuck page yes; the missing choice read |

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

On 29 December 2026 the web and chat steps on the 18 Money pages were tried in demo businesses, with a stand-in for the wallet company; phone steps were read in the code. The faults found then were put right the same day, on the web, the phone and in chat, and the pages say what happens now. None is left open.

## Found while writing the Stock pages

On 29 December 2026 the web and chat steps on the 13 Stock pages were tried in four demo businesses. Phone steps were read in the code, not tried. **Tried** says which it was for each fault.

The faults that made money or goods come out wrong were put right the same day, on the web, the phone and in chat, and the pages say what happens now. The ones below are still open.

### People are told something that is not so, or nobody is told

| Problem | Where | Tried |
| --- | --- | --- |
| **We're out for today** on a product with sizes or colours says "No order waiting has it." though orders have it (AD-HJZXC8 had a size 41). Those orders cannot be taken off or declined from there, and the person thinks no customer is waiting. | `api/order_made_daily.go:189-192` (`itemOrdersAtTx` looks for the product's id, the order has the size's) | Yes |
| With more than one place, the shop page reads **Most a day** and "out for today" from the main place only, so it can show an item on sale and then refuse the order. | `engine/db/migrations/01521_places_fixes.sql` (`taskiem_product_left`) against `engine/storefront/made_daily.go` (`OverDailyTx`) | Read only |
| In chat, `suppliers` says you owe a linked supplier ₦0 when the web page shows ₦1,270,000 | `api/whatsapp_purchases.go` (waSuppliers) | Yes |
| Cancelling an order already sent to a supplier not on Taskiem tells them nothing. The phone says "is told" before you cancel | `mobile/lib/chat/purchases_page.dart:598`; `engine/stock/purchases.go` (CancelTx) | Yes on the server; phone words read only |
| After the supplier's count is taken by itself a day after delivery, the supplier is told "Ada's Kitchen says all of order … came", though Ada's Kitchen said nothing, and Ada's Kitchen is not told. | `engine/lang/messages/en.json` (`order.link.received`), `engine/links/orders.go:1487` | Yes (day passed by SQL) |
| When the buyer cancels an order that was accepted and still to be paid, the order's page says the supplier cancelled it, with the supplier's older note after it ("Bayo Rice Mills cancelled it. “Only 4 bags left”"). | `web/src/lib/tradeorders.ts` (`sellerLine`), `mobile/lib/chat/purchases_page.dart:86` | Yes |
| An order above the limit waits for a second person, but no owner or admin is told | `engine/stock/purchases.go:1232` | Yes |
| Taking off more than there is (a typing mistake, 500 for 5) opens a leak that says "Sold 5 more salt than the stock held", though nothing was sold. It stays after the count is put right | `engine/leaks/leaks.go` (stock_short takes any reason); `engine/stock/stock.go` | Yes; that it stays is read only |
| Correcting a mistake does not take it off the month's losses. 77 bottles taken off and added back still count as lost at cost. Things used, such as flour, are called lost too | `engine/stock/counts.go` (ShrinkTx) | Yes |
| On the web, emptying **Cost price**, **Selling price**, **Reorder at** or **Order up to** and pressing **Save** says "Saved" and keeps the old number. The phone clears the cost and the two levels | `web/src/lib/stock.ts` (changeRequest) | Yes, for cost and the two levels; price read only |

### Stuck, or harder than it should be

| Problem | Where | Tried |
| --- | --- | --- |
| On the web, a cashier, a shift manager, and an owner whose **Online shop** is off have no way to Stock in the menu. They must go through the chat's Stock tool or Search | `web/src/App.tsx`; `web/src/pages/Storefront.tsx` | Yes |
| Neither **Every change** nor **History** says who made a change, though the server sends it. The **Stock movements** table shows only a long code under By | `web/src/lib/stock.ts`; `mobile/lib/chat/stock_page.dart`; `engine/stock/mirror.go` | Yes on the web; phone read only |
| When the Stock part is off, typing `stock` answers a shift manager "Your role in Ada's Kitchen does not include this", which is not the reason. `add 5 bags of salt` answers "No data table matches..." | `api/whatsapp_stock.go`; `api/chat_actions.go` | Yes |
| `stock rice 12` is refused to a cashier, and does not find things you only use, while `count rice 12` does both. Chat itself tells people to send "stock Peak milk 12" | `api/whatsapp_storefront.go`; `engine/lang/messages/en.json` | Yes |
| An item sold under another name cannot be found in chat by the name on the Stock page. "Pepper soup" is listed as low there, and `stock pepper soup` says "Nothing in your catalogue is called pepper soup." | `api/whatsapp_stock.go` (matchStock) | Yes |
| An item cannot be deleted or put away. A product removed from the catalogue stays on the Stock page as **Not sold** for ever | `engine/stock/items.go` (RetireItemTx is used only for sizes) | Yes |
| A barcode cannot be changed or cleared on any screen, but the refusal says "Clear it there first" | `mobile/lib/chat/stock_page.dart`; `api/stock.go` | Read only |
| **Change** lets an item take a name another item has. Adding one refuses it | `api/stock.go` | Yes |
| The Stock page shows an auditor and a viewer **Add something to count**, **Record stock** and **Change**. They fill in the form and are refused at the end | `web/src/pages/StorefrontStock.tsx` | Yes |
| On the phone, **Choose** beside Supplier fails for a cashier or shift manager, because only an owner or admin may read suppliers | `mobile/lib/chat/stock_items.dart`; `api/server.go` | Read only |
| Pressing **History** on the web changes a list at the far end of the page and does not go there, so nothing seems to happen. The phone moves to it | `web/src/pages/StorefrontStock.tsx` | Yes |
| `stock milo` after 2 were taken off says "Last: adjusted by 2 cartons". It does not say up or down | `api/whatsapp_stock.go`; `engine/lang/messages/en.json` | Yes |
| `lost 1 carton of milo` is understood, and `lost 1 glass of chapman` is not, though the item is counted in glasses | `engine/stock/words.go` | Yes |
| With one item, chat says "Count of 1 items" and "1 items changed" | `engine/lang/messages/en.json` | Yes |
| In the bell, all items running out are one line that names only the last one: "Ibrahim's Zobo runs out in 1 day (6 times)" hid "Coke (50cl) has run out" and "Jollof rice runs out in 4 days". An owner who has not linked a chat app is never told which | `engine/alerts/people.go:90`; `engine/notices/notices.go:105` | Yes (deliveries made by SQL) |
| The low stock card says "5 items are running low" when 8 were. It holds five of a kind and counts only those | `api/chat_alerts.go` (`perKind`); `web/src/lib/lowstock.ts` | Yes |
| In a count, a name that fits several items is answered "Nothing in your catalogue is called rice." though there are two kinds of rice. A sale says "More than one item matches" | `api/stock_counts.go` (`countFrom`) | Yes |
| A count's file leaves out rows whose number is not whole ("Chapman,two") without a word; only unknown names are listed | `web/src/lib/stock.ts:560` | Yes |
| Notices that stock runs out in some days are sent with **E-commerce** off, but the only place to see the days or change the number shows only with it on | `engine/dispatch/dispatch.go:1438`; `web/src/pages/StorefrontStock.tsx:232` | Yes |
| "has been low for a week" goes only to the bell, not to WhatsApp or Telegram as the other stock notices do, so an owner who uses only the phone is not told | `engine/stock/watch.go` (`alerts.Notify`) | Read only |
| The phone's **Record a sale** form offers things that are only counted, not sold. The server then refuses the whole sale | `mobile/lib/chat/stock_page.dart` (`_sale`) | Read only |
| A sale recorded in the Stock page's form, from the phone's **+**, or in words has no **Send receipt**. Only one made with the Sell tool in the Taskiem chat has | `api/stock_sale_card.go`; `mobile/lib/chat/sale_page.dart` | Yes on the web, read on the phone |
| Chat refusals use inner names: "it takes invoice.manage", "needs table.edit" | `engine/lang/messages/en.json` (`wa.debt.denied`, `wa.stock.denied`) | Yes |
| The same choice is **Terminal** on the Stock page and **POS** in the Sell tool | `web/src/pages/StorefrontStock.tsx`; `web/src/pages/ChatStaff.tsx` | Yes |
| The web list shows only the newest 20 orders and an order's own page has no send, goods, pay or cancel buttons for a supplier not on Taskiem. An older open order cannot be finished on the web | `web/src/pages/StockPurchases.tsx:81` | Yes |
| In chat, Cancel on an order just written says "Cancelled." but leaves it as a draft on the list. Low items on it are then not ordered again by "Order what is low" | `api/supplier_lines.go:197` | Yes |
| A cashier and a shift manager see Approve and send, Cancel, Record a payment and New order, and are refused. Their New order form has an empty supplier list | `web/src/pages/StockPurchases.tsx` | Yes |
| A draft to a supplier not on Taskiem shows "Delivered to … Change". It is always refused, and the words point to a message to the supplier that no screen has | `web/src/pages/TradeOrders.tsx:1215` | Yes |
| "Just record it" says "What it cost goes into your spending", as if the other two do not. All three go into spending, and only when a payment is recorded | `web/src/lib/treat.ts`; `mobile/lib/chat/treat_line.dart:640` | Yes |
| A part received order can never be closed when the rest will not come | `engine/stock/purchases.go` (CancelTx) | Yes |
| The items, numbers and prices of a draft cannot be changed, and a supplier's asked change must be done as a new order | `engine/stock/purchases.go` | Read only |
| In chat, adding a supplier who is there already is refused only after the Yes, and the refusal hides the number: "Dangote Depot ([phone]) is already your supplier." | `api/whatsapp_purchases.go` | Yes |
| When New order on the web fails, a new label typed on it is made all the same | `web/src/pages/StockPurchases.tsx:535` | Yes |
| Items still name a supplier you retired, so "Order what is low" says they have no supplier Taskiem knows | `engine/stock/purchases.go` | Yes |
| The 3 days before "has not come" cannot be set | `engine/stock/watch.go` | Read only |
| **Decline all** for something finished asks "Each customer is told it is sold out today", but an ordinary customer's message is only "Sorry, we cannot take your order …". The reason is not in it. | `web/src/pages/MadeDaily.tsx` (OutDialog), `api/storefront_bookings.go:372`, `api/order_batch.go:729` | Web dialog seen; the message read only |
| Choosing **Made daily**, **Made to order** or **Not limited** does not turn off a stock count: a product whose old count is 0 stays sold out in the shop, while its page says "On sale". | `engine/db/migrations/01521_places_fixes.sql` (`taskiem_product_left`), `web/src/pages/MadeDaily.tsx` (Today) | Yes |
| An order delivered short by the supplier (9 of 10) and answered with **All came** still shows **All came** and **Not all came**. Pressing again says "you said what came of … already". | `web/src/pages/TradeOrders.tsx` (BuyerActions), `web/src/lib/purchases.ts` (`answersDelivery`) | Yes |
| **Phone at the door** says "Optional. The number a rider calls.", but a delivery with no phone is refused with " is not a mobile number Taskiem can reach (like 0803 123 4567)", which begins with a blank where the number should be. The same blank message shows when **Where linked suppliers deliver** is saved with no number. | `web/src/pages/ChatBuyer.tsx`, `api/link_checkout.go:128-131` | Yes |
| The note "Waiting: this order takes you past the … credit" stays on the order after the supplier accepts it, and is read out again in the message that it was delivered. | `engine/lang/messages/en.json` (`order.link.over_limit_note`) | Yes |
| A draft to a linked supplier has no Send and no Cancel on its own page; both are only in **Orders to suppliers** on the Stock page. | `web/src/pages/TradeOrders.tsx` | Yes |
| **Items** of a price list on the web and the phone offers things that are only used (packaging, raw materials). Ticking one makes the whole save fail. | `web/src/pages/PriceLists.tsx:267`, `mobile/lib/chat/price_lists_page.dart:357` | Yes |
| **Share** lists businesses that only supply you. Ticking one fails: "… does not buy from you on Taskiem". | `web/src/pages/PriceLists.tsx` (ShareModal) | Yes |
| A cashier, shift manager or builder is shown the buttons to put a photo on a colour, but is refused after choosing the photo. | `web/src/pages/SizesForms.tsx` (ColourPhotos), `api/server.go:815` | Yes |
| Typing `order 20 bags of rice from Bayo Rice Mills` when several items fit answers "More than one supplier matches bags of rice: Rice, 50kg bag, …", which lists items, not suppliers. | `api/price_lists_chat.go` (`wa.order.which`) | Yes |
| **To make today** on the web leaves out things that are **Not limited**, though they were ordered today; the phone shows them. A size that was once a product of its own shows as "An item". | `web/src/lib/madeDaily.ts:307` (`toMakeSections`) | Yes on the web |
| The money-to-send-back and how-it-is-sold pages tell staff "Only an owner or a manager can …", but a shift manager cannot; it is an owner or an admin. | `web/src/pages/MadeDaily.tsx` | Yes |
| On the order's own page the messages say "They is preparing order P-…". | `web/src/pages/TradeOrders.tsx` (DocThread) | Yes |
| The message to a seller for a new linked order has two full stops: "They pay once you accept.. Accept, change or decline it in Taskiem." | `engine/lang/messages/en.json` | Yes |

## Found while writing the Shop pages

On 29 December 2026 the web and chat steps were tried in demo businesses, and the public pages too. Phone steps were read in the code, not tried. The worst are first. The seven worst were fixed on 30 December 2026 and are not in this list any more.

| Problem | Where | Tried |
| --- | --- | --- |
| Changes saved with **Save draft** on a live page leave no sign that they wait to be published: the status says Live, and the hint goes away once they are saved. A later `hours`, or turning another page on or off, publishes them without asking | `web/src/pages/Storefront.tsx:365`; `api/storefront_fronts.go` (patchFront) | Yes (the last part read only) |
| `turn off orders` in chat, then **Stop it**, stops only the steps behind the form. The form stays **On** and customers can still order, but the owner is no longer asked to accept. After that **Set up** and `turn on orders` fail, and `publish Orders` says it works but changes nothing. Only changing and publishing the workflow on the web mended it. | `api/chat_office_find.go`, `api/chat_publish.go`, `api/storefront_orders.go` | Yes |
| With "keep the deposit" on, a customer who cancels a paid booking is told "Your payment will be refunded." Nothing is refunded, the owner's notice does not mention money, and the whole price is kept when no deposit was set (option and paid state set by SQL) | `engine/publicweb/changes.go`; `engine/db/migrations/00285_storefront_claims.sql:134` | Yes |
| **Offering a class place while the class is still full** takes the approval, then fails. The request is gone, the person stays on the waiting list for good, and nobody is told except "failed" in the bell | `templates/library/storefront-classes.json` (w_offer); `engine/storefront/classes.go` | Yes |
| Typing `cancel a booking` in chat asks "Stop Storefront bookings? It will not run again until you publish it again." Saying yes stops all handling of bookings | `api/chat_said.go:80` | Yes (up to the question) |
| **Accept** and **Decline** on the **Orders** page never work for a booking, a hire or a space: "It is still being set up. Try again in a minute." The order page and the phone still tell people to accept there | `api/order_batch.go:523-527`, `:712` (looks for a step named "decide"; these are named "ask") | Yes for a booking; Read only for hire and space |
| **Check now** on a domain makes it live, and the main address, as soon as the TXT record is found, even when the records that point it at Taskiem are missing. The free Taskiem address then sends every customer to a domain that does not open | `web/src/pages/StorefrontDomains.tsx:49`; `api/storefront_domains.go` (verifyStorefrontDomain); `engine/publicweb/publicweb.go` | Partly: the redirect was seen with the domain set live by SQL; the check itself was read |
| A cashier can put a new product with a price on the live shop: adding an item with a price checks only that they may change stock, not that they may set prices | `api/stock.go:542`; Stock, "Add something to count" | Yes |
| **Add product** starts **In stock now** at 0 and sends it, so a new product shows "Sold out" to customers at once, with no warning | `web/src/pages/ChatToolForms.tsx` (ProductAdd); `mobile/lib/chat/product_form.dart:1369` | Yes on the web |
| Hiding a product does not hide it: chat says "It is off your page now." and the setting says "No hides the item", but customers still see its name and price, marked Unavailable | `engine/lang/messages/en.json`; `web/src/pages/Storefront.tsx`; `engine/publicweb/templates/kitchen/storefront.html` | Yes |
| The web's list of orders and the answer to `order` in chat leave out the size and extras a customer picked: staff see "1 × Jollof rice" for a Large with plantain, and may prepare the wrong thing. The order's own page shows them | `web/src/pages/StorefrontOrders.tsx`; `engine/storefront/orders.go:1458` | Yes |
| The link in a follow-up message brings back only the first item, one of it. The message and its page say "what you chose is kept". The link is used up by then, so a customer may send a smaller order without noticing. | `engine/publicweb/back.go` (restoreURL) | Yes, with a link of my own put in by SQL |
| Discover tells people "Only businesses that chose to be found are here", but a business is listed by default when it publishes its shop page, without choosing. It is told once, afterwards. | `web/src/pages/Discover.tsx`, `web/src/lib/discover.ts`, `mobile/lib/chat/discover.dart`, `engine/discover/discover.go` | Yes |
| When Taskiem accepts the appeal of a page turned down before it ever went live, nothing changes and the owner is not told: only a suspended page is restored | `api/trust.go:540` | Read only |
| `make my page` asks for "a photo or your logo for the top of the page" and says "(with your photo at the top)", but the page shows the initials. The photo is kept only for link previews, and only if it is 800 or more wide. The page uses the logo from **Look** | `api/whatsapp_storefront.go:986`; `engine/publicweb/look.go:109`; `engine/publicweb/storefront.go:620` | Yes |
| On a phone, the buttons on a public shop page run over their edges when there are four (Order now's row: **WhatsApp** and **Directions** are wider than their buttons at 360 and 393 wide) | `engine/publicweb/static/theme-clean.css:50` | Yes, measured |
| The logo and cover photo chosen on **Look** are never the picture shown when the shop's link is shared | `engine/publicweb/storefront.go:620` | Read only |
| While a page is with Taskiem for its first check, `hours …` answers "It is on your page now.", though nobody can see the page | `api/whatsapp_storefront.go:1322`, `:1939` | Yes |
| A closed shop's page still says **Open now** inside its opening hours | `engine/publicweb/templates/clean/storefront.html:13` and the other themes | Yes |
| An item's own page in a closed shop does not show the owner's message, and tells the customer to order on WhatsApp | `engine/publicweb/item.go` | Yes |
| `my page` with no page starts the questions, so typing `make my page` next becomes the business's name and its address | `api/whatsapp_storefront.go:171` | Yes |
| While the page is in its check, `close shop` asks to confirm, then says "Your page is not published yet. Reply publish to put it online." | `api/whatsapp_storefront.go:1396` | Yes |
| The web lets two fronts have the same name, and chat then cannot tell them apart (`front Snacks on`). Chat itself refuses a second one | `engine/storefront/fronts.go`; `api/chat_fronts.go` | Yes (the switch read only) |
| On the **Grocery** theme the cover photo is never shown on a phone, where most customers are, and nothing says so on **Look**. On **Kitchen**, **Fashion** and **Salon** the logo is not shown when there is a cover or a product photo | `engine/publicweb/static/theme-grocery.css:55`; `engine/publicweb/templates/shared/shop.html:180` | Yes |
| "No links" lets through an address written without www, such as ada.com, in the closed message and the card | `engine/storefront/model.go:240` | Yes |
| Refusals are in code words: "the name: invalid display name: length 0", "invalid domain: needs at least two labels", "invalid domain: public suffix only", "SMS cannot go to …'s country" for a page's phone, and a file that is not there answers "could not be fetched: Get "https://…": resolve …: not_sent" | `engine/publicnames/publicnames.go`; `engine/sender/sender.go`; `engine/embedsites/embedsites.go:211` | Yes |
| In chat a refused publish begins "verification needed: publishing needs …" | `api/moderation.go:33`, `:189` | Yes |
| With only **Area** filled there is no Directions button, though the hint on **Map search** says the name and address are used | `engine/storefront/model.go:344`; `web/src/pages/Storefront.tsx:463` | Read only |
| The web says "front", the phone says "Other pages", and chat says both | `web/src/pages/StorefrontFronts.tsx`; `mobile/lib/chat/front_items_page.dart:164`; `api/chat_actions.go` | Yes |
| The server's words say a page address is 3 to 40 long; the limit is 30 | `engine/publicnames/publicnames.go:33` | Read only |
| A refused publish leaves "Draft saved." beside the error | `web/src/pages/Storefront.tsx` | Yes |
| A product whose words are not allowed is added by typing with "It is on your page now."; the only word that it needs a look is one line far down under Trust (tried with a medicine's name) | `api/whatsapp_storefront.go`; `web/src/pages/StorefrontTrust.tsx` | Yes |
| A refused publish sends owners to "docs/moderation.md", a file they cannot open, and tells them to "publish without them and appeal", which is then refused: there is nothing to appeal | `api/moderation.go:155`; `web/src/lib/trust.ts:210` | Yes |
| A publish refused for no linked phone also offers "ask Taskiem to verify your business below", which does not unlock publishing | `web/src/lib/trust.ts:209` | Yes |
| A new page for one product starts with "Pay on delivery nationwide" at the top, whatever areas the business delivers to: a customer elsewhere reads it and then cannot choose their area | `engine/storefront/kinds/one-product.json`; `api/chat_oneproduct.go` | Yes |
| Making a page for one product by typing publishes the shop page again with every saved change, and does not say so, as adding a product or a service does | `api/chat_oneproduct.go:377` | Read only |
| Chat and the Forms page say to change a page's packages "under Fronts"; nothing there can change them. The only way is a new form with the old one turned off | `engine/lang/messages/en.json` (`wa.page.made`); `web/src/pages/Forms.tsx:241`; `api/storefront_quotes.go:140` has no screen | Yes |
| The Sell tool says "the money is written in your money log" whichever way was chosen; a transfer or a card payment is not written until the money is seen | `web/src/pages/ChatStaff.tsx` (SellSheet); `mobile/lib/chat/sell_sheet.dart` | Yes on the web |
| The three packages Taskiem fills in are rounded to ₦500, so for a cheap product a package is dearer than single ones (₦700 each, 2 for ₦1,500) | `web/src/lib/sell.ts` (startingRows) | Yes |
| **Remove this front** says "is turned off instead"; it is refused and stays on, and every one product page made in chat can never be removed | `web/src/pages/StorefrontFronts.tsx:422` | Yes |
| The Sell tool sells a product with choices at its plain price and never asks for the size or extras, so a large plate sold at the counter is recorded for less than was paid | `web/src/pages/ChatStaff.tsx` (SellSheet) | Yes |
| Removing a photo of a product asks nothing first and cannot be undone | `web/src/pages/ProductPhotos.tsx`; `mobile/lib/chat/product_form.dart:720` | Yes on the web |
| Emptying the price of a service and saving says "saved" but keeps the old price | `web/src/pages/ChatToolForms.tsx:1077`; `mobile/lib/chat/service_form.dart:30` | Yes on the web |
| Photos chosen in **Add product** show as broken pictures before saving: the app's own security rules do not allow the preview | `web/src/pages/ProductPhotos.tsx:243`; `engine/httpsec/httpsec.go:11` | Yes |
| With the Stock or Online shop part off, the Sell, Products, Services, Stock and Price lists tools stay on show and say only "Could not load", never which part to turn on | `web/src/lib/tools.ts:586` | Yes |
| The catalogue settings say products show "by name" when there is no Sort column; they show in the order they were added | `engine/storefront/store.go:779`; `web/src/pages/Storefront.tsx` | Yes |
| The catalogue and services settings use technical words (integer, boolean, text) | `web/src/pages/Storefront.tsx`; `web/src/pages/StorefrontBookings.tsx` | Yes |
| A cashier is offered **Hand over a shift** under `menu`, Sales, can fill it all in, and is refused only at the end, in lower case: "handing a shift over is a shift manager's" | `api/chat_actions.go:268` | Yes |
| The handover form counts the change a till started with as money over: it has no place for a starting float, and does not say so | `web/src/pages/ChatStaff.tsx` (HandoverSheet) | Yes |
| With orders paused, the shop page still shows **Order now** and prices; the customer learns only after pressing it | `engine/publicweb/templates/kitchen/storefront.html` | Yes |
| On a suspended page, `publish` in chat first asks to go ahead and gives the address, then refuses | `api/chat_publish.go` | Yes |
| "your plan shows up to N products and services …: hide some, or change plan": hiding does not lower the number, as a hidden product still counts and still shows | `api/moderation.go` (publishGated); `engine/storefront/store.go` (Catalogue) | Read only |
| A listing taken out of Discover or put back is told on WhatsApp and Telegram only. A business with neither connected is told nothing. When a listing is hidden because of reports, nothing is sent at all. | `api/discover.go`, `api/trust.go` (tellOwnersAt) | Read only |
| Paying at the door, ticked together with **No online payment**, is dropped although the page says it is saved. | `engine/storefront/actions.go` (SaveAction), `web/src/pages/StorefrontForms.tsx` | Yes |
| With a Taskiem wallet but no Paystack, turning a form on in chat sets **No online payment**, though customers could pay by bank transfer. | `api/chat_publish.go:488`, `api/chat_fronts.go` | Read only |
| After a customer accepts a quote, the order page goes back to "Your request was sent" and says a price will come, for up to about half a minute, and does not refresh by itself. | `engine/publicweb/status.go` | Yes |
| `turn on questions for` with the home page's name offers to turn on orders instead. | `api/chat_fronts.go:945` | Yes |
| **Set up** on question, call-back, quote, hire and class forms describes the wrong thing: "asks you to accept each order". | `web/src/pages/StorefrontForms.tsx` (showSetup) | Yes |
| When two order forms have the same button name, `follow ups off` asks "Which order form: Order now, Order now?" and does not give the page names, which are what tells them apart. | `api/chat_followups.go` | Read only |
| In the app, follow-ups cannot be turned on for the first time: the page opens only from a card, and the card comes only when follow-ups are on. | `mobile/lib/chat/alerts.dart`, `mobile/lib/chat/left_page.dart` | Read only |
| The list of people who left shows only "Your order form, to Yaba" on a basket form, although the page says it shows what they chose. | `engine/forms/left.go`, `web/src/lib/left.ts` | Yes |
| The app says of Discover's default "on while you're found in Explore". It is also on while the shop page is published. | `mobile/lib/chat/discover_settings.dart` | Read only |
| If the browser refuses to share the place, the business's Discover settings say "You can still search by area", which is meant for customers. | `web/src/pages/DiscoverSettings.tsx`, `web/src/lib/discover.ts` (placeProblem) | Yes |
| "held until 20:01" on the order page gives no day when an item is held up to a day. | `engine/publicweb/ordertransfer.go` (heldLine) | Yes, with the state set by SQL |
| "Refund the customer?" for a declined booking shows the full price as the total (₦85,000) when only a deposit (₦34,000) was paid, so an owner may send back too much | `templates/library/storefront-booking.json` (ask_refund, total) | Yes |
| A form's account starts on Paystack even when the business has only a Taskiem wallet. It saves with a warning, but customers can't pay until the owner finds **Payments connection** | `web/src/pages/StorefrontForms.tsx`; `api/storefront_orders.go` | Yes |
| Moving a form from Paystack to another account stops Taskiem refunding card orders paid before: the refund looks at the form's account now, not the order's | `engine/storefront/refunds.go` (Refund) | Read only |
| Moving a booking that is not yet accepted says the customer is told, but no message goes until it is accepted | `api/storefront_bookings.go`; `engine/storefront/bookings.go` | Yes |
| Only an owner or an admin can check tickets in at the door. There is no way for a cashier or gate helper | `api/chat_fronts.go` (one permission for all these words) | Yes |
| The item form for events, classes and hire never asks how many, the date or the place. A new event has 1 ticket and no date. They are set in **Tables**, where the date must be typed like 2027-02-14T18:00:00+01:00, and any other way is refused with "takes a time as RFC 3339" | `web/src/pages/FrontItems.tsx`; `api/storefront_front_items.go:200` | Yes |
| Someone who bought tickets still reads "Order received ... will send you a message to confirm" beside their codes. Someone on a waiting list is not told on the page that it is a waiting list | `engine/publicweb/status.go` | Yes |
| The card "Accept or decline the booking" in the owner's chat does not say which booking it is until it is pressed | `web/src/pages/ChatAlerts.tsx`; `mobile/lib/chat/alerts.dart` | Yes on the web; Read only on the phone |
| Only the owner role is asked to accept bookings, hires and spaces, and to say things are back. An admin can't answer | `templates/library/storefront-booking.json`; `api/approvals.go:205` | Read only |
| Saving booking settings on the web drops the "Comes to you" and "Travels to" columns of a services table Taskiem made | `web/src/lib/bookings.ts` (cleanServiceColumns) | Yes |
| A customer is asked "How was your booking?" on the web, but a booking can't be rated there, and a rating can't be changed there. The card "How was your order?" has no stars and no button on the web | `web/src/pages/PersonChats.tsx:911` | Yes for an order; Read only for a booking |
| The business is not told when a new rating comes in | `api/ratings.go` | Yes |
| The deposit, late fee, instalments, most per order, and a space's hours or booking by the hour can be set by the server but on no screen. A late hire's message says a late fee of ₦0 is added | `engine/storefront/actions.go`; `engine/storefront/kinds/*.json` | Read only |
| `add item ... to Events` starts an eight-question table form when the page has the same name as its table (Events, Classes, Spaces) | `api/chat_fronts.go`; `api/whatsapp_tables.go` | Yes |
| A hire's or space's order page multiplies the number by the days: "40 × Plastic chair" for 20 chairs over 2 days | `web/src/pages/StorefrontOrders.tsx`; `engine/storefront/orders.go` (summary) | Yes |
| A class, hire or space cannot be cancelled in chat ("it can't be cancelled here") though the web can | `api/chat_order_steps.go` | Yes for a class and a space |
| On the phone's Bookings page **Call** and **Text** never show, because the server hides the number | `api/storefront_bookings.go` (maskCustomer); `mobile/lib/chat/bookings_page.dart` | Read only |
| A refunded booking's customer page has no words about the refund | `engine/publicweb/status.go` (bookingWords) | Yes |
| Cancelling a paid booking on the web says to refund it in Paystack, also when it was paid by transfer | `web/src/pages/StorefrontBookings.tsx` (CancelDialog) | Yes (paid by SQL) |
| A cashier sees **Move** and **Cancel** on a booking, then gets "Requires storefront.manage" | `web/src/pages/StorefrontBookings.tsx` | Yes |
| A customer's texts when the business cancels, or never answers a booking, are always in English | `engine/storefront/bookings.go:391` | Read only |
| Cancelling a booking on the web has no place for a reason, though the phone and the server do | `web/src/pages/StorefrontBookings.tsx` | Yes |
| The deposit's hint always says "Paid online when ordering", also when payment is after you accept | `web/src/pages/StorefrontForms.tsx:408` | Yes |
| Two periods that overlap on one day, and the same service twice, are saved without a word | `api/storefront_bookings.go`; `api/whatsapp_storefront.go` | Yes |
| A booking shows "Items" empty on its order page and sits under **Preparing** on the Orders page | `web/src/pages/StorefrontOrders.tsx` | Yes |
| Marking a second no-show in chat answers with broken words ("is did not come") | `api/whatsapp_bookings.go` | Yes |
| The wallet is named "taskiem (iswallet: bank transfer)" in **Payments connection**, which an owner will not know as their wallet | `web/src/lib/orders.ts:785` | Yes |

## Found while writing the Linked businesses pages

On 29 December 2026 the web and chat steps were tried in demo businesses, and the public pages too. Phone steps were read in the code, not tried. The worst are first. The four worst were fixed on 30 December 2026 and are not in this list any more.

| Problem | Where | Tried |
| --- | --- | --- |
| A business that keeps no stock cannot order in chat from a shop it is not connected with: "keeps no stock in Taskiem yet. Send add 50 cartons…". The web and the phone take the same order | `api/whatsapp_stock.go:251` | Yes |
| **Block** under a request in chat (`links`) also declines and cancels the open orders of a business that already buys from you, without saying so or asking. The web and the phone say it first | `api/chat_links.go:415` | Read only |
| An order over the credit limit that fits again tells the buyer "Order … no longer waits", but where the seller does not accept every order by itself it still waits for the seller | `engine/lang/messages/en.json` (`order.link.within_limit`); `api/link_credit.go` (`creditTold`) | Yes |
| After a link ends, the buyer's bill still shows **Pay ₦96,000**, while the line in the chat says to settle with the seller directly | the bill's page; not traced to a line | Button seen; paying not tried |
| After **Can pay later** is turned off, an invoice you write to that business without a due date still falls due after the old number of days | `engine/links/credit.go` (`TermsDueOn` does not look at `pay_later`) | Yes |
| After an offer lapses, the order's page still says to accept it and shows **Accept**, which is refused. The reverse on the buyer's side: a lapsed price from the seller can still be accepted, though the card's words for it are "nothing to answer" | `web/src/pages/TradeOrders.tsx`; `engine/links/orders.go:1766` | Yes, state by SQL |
| Cancelling an order repeats the seller's word from an earlier change as if it were the reason ("Only 30 pieces of chicken left"). There is no box for a reason when cancelling | `engine/links/orders.go` (StepCancel); `api/link_orders.go` (orderNote) | Yes |
| After a link ends, searching the business in the Chat search box offers no **Request link**, only its old chat. It can be asked again only from Find a business or its own link | `web/src/pages/Links.tsx`; `mobile/lib/chat/chats.dart` | Yes on the web; phone read only |
| A business whose link ended stays in Linked businesses for good: no button to take it off the list or to block it. A business you are linked with cannot be blocked either | `web/src/pages/Links.tsx` (LinkActions); `mobile/lib/chat/links_screen.dart` | Yes on the web; phone read only |
| How you trade ("They supply us") cannot be changed after asking. One wrong tap means ending the link and asking again, and a business linked as a supplier cannot be sent a price list. **Connect** in Find a business never asks | `web/src/pages/Links.tsx`; `web/src/pages/Explore.tsx`; `mobile/lib/chat/explore.dart` | Yes on the web; phone read only |
| On the phone, a statement with nothing open does not show the credit limit or what is left, which the web does. A buyer who has paid everything cannot see its limit | `mobile/lib/chat/statement_page.dart` (`_side`, `_quiet`) | Read only |
| "Ada's Kitchen ended the link (2 times)" in the bell when it ended once: it is counted with an earlier unread message about the same link | `api/links.go:530` (the group `link:`); `engine/notices/notices.go:98` | Yes |
| The bell's words about a link and about credit show stars round the names: "*Ada's Kitchen* asks to link…" | `api/links.go:530`; `api/link_credit.go` | Yes, in the stored words |
| Esc in **Filters** of Find a business closes the whole of Find a business, not only the filters | `web/src/pages/Explore.tsx` (the focus trap looks for `.modal, .shop`) | Yes |
| The web and the phone say someone with your "page address can always ask", but neither search takes a page address; only chat does | `web/src/pages/Links.tsx`; `api/links.go:130` | Yes on the web; phone read only |
| "Only an owner or a manager can choose who pays later": there is no role called manager. It is an admin | `web/src/pages/PayLater.tsx:101` | Yes |
| Three orders sent by one buyer within a second: two were held up about a minute by a clash in the database, then went through. Unlikely by hand | the worker that carries linked orders; `engine/links/orders.go` | Yes, by script |
| One order's page gives two amounts over the limit: "This order is ₦22,000 over" at the top and "it is ₦18,400 over their limit" on its card lower down, after the buyer's debt changed | `web/src/pages/TradeOrders.tsx:302`; `web/src/lib/orderpay.ts:293` | Yes |
| "Nothing is open between you and Eko Events Co.." has two full stops | `web/src/pages/Statement.tsx` | Yes |
| **Accept**, **Decline** and **Block** under a request in the web's Taskiem chat answer "That button is not valid any more." where the server has no key to sign buttons, that is, with none of WhatsApp, Telegram and Slack set up. This world has none, so it may never happen to a real business; the tests press them on WhatsApp and they work. The buttons should not be shown when they cannot work | `api/channel.go:59` (`chatSigner`); `api/whatsapp_approvals.go:842`; `cmd/taskiem/serve.go:1905` | Yes, in this world only |
| Drafting an order for a linked business: your own item with no price is refused with "give Zobo a price", and the form has no box for one. The way round is **Another, named here** | `web/src/pages/TradeOrders.tsx` (DraftOrder); `mobile/lib/chat/trade_orders_page.dart:1502` | Yes on the web, read on the phone |
| The owner is told "Accept or decline it in the Taskiem chat." about a price under the lowest, but the card there has only **Agree** and **Later**. To decline, they must find the chat with the business | `engine/lang/messages/en.json` (deal.owner_body); `web/src/pages/ChatAlerts.tsx:432`; `mobile/lib/chat/alerts.dart:801` | Yes on the web, read on the phone |
| The web shows **Draft an order for them** to staff, who are refused "requires storefront.manage" | `web/src/pages/TradeOrders.tsx` | Yes |
| Opening a business chat, even as a viewer, marks it read for the whole business and shows read ticks to the other side | `api/link_chat.go:884` | Read only |
| The **Chat tools** switch says it is for naming a business, but it also decides whether the tools button, Their shop, Book and Make an offer are in business chats. Settings does not say so | `web/src/pages/Settings.tsx:56` | Yes |
| An order to be paid now says "Invoiced: When received", though its invoice is made on accepting. | `web/src/pages/TradeOrders.tsx` | Yes |
| In the chat's **Orders** tool, an order waiting to be paid is labelled "awaiting_payment" (code word) | `web/src/pages/ChatToolForms.tsx` | Yes |
| "Messages about it" on an order says "You wrote order P-8H8JPH for They" | `web/src/pages/TradeOrders.tsx` | Yes |
| The bell keeps the old words of a chat message after it is edited | `api/link_chat.go` | Yes |
| Refusals in business chats and orders use code words: "send the file as a multipart form with a file field", "cancel needs storefront.manage" | `api/link_orders.go:194`; `api/link_chat.go` | Read only |

## Found while writing the Paying pages

On 30 December 2026 the web and chat steps on the 11 Paying pages were tried in demo businesses, with a stand-in for the wallet company. Phone steps were read in the code and in the app's test pictures. The worst were fixed the same day and are not in this list any more. The phone saying **Transfer successful** as soon as a transfer is sent, before the bank answers, stays: the founder decided it on 7 December 2026 and again on 30 December 2026. **Tried** says which.

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| When staff check a payment that will wait for the owner (over the limit, first payment), Check and pay does not say so before they confirm; for the limit there is no warning at all. | `web/src/pages/PaySheet.tsx`; `api/payments.go:1290` | Yes |
| Removing a saved thing deletes everybody's reminders on it without saying so: "Its name is free to use again." | `web/src/pages/Saved.tsx` (remove) | Yes |
| A payment the supplier has not counted after three days must be confirmed with **It was for this bill**, which is only on WhatsApp, Telegram and Slack. The bell tells people on the web and the phone, where there is no button. | `api/bills.go:271`; `web/src/pages/Bills.tsx` | Read only |
| The approval of a payment on the web's Approvals page shows raw words ("Confirm the payment", "Needs ok Yes", "Why limit", "Amount naira") and does not name who asked. The notice says "Approval waiting: Pay one person", with no name or amount. | `web/src/pages/Approvals.tsx`; `api/payments.go:1553` | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| Typing `send 45k to @chidi for delivery` answers "You have no rider called 45k. Send riders to see them." and prepares no payment. `send 5k` and `send 2k` do the same. It works with `pay @chidi 45k for delivery`, with `transfer`, and with the amount as 45,000. | `api/chat_named_find.go:400`; `api/payments_chat.go` | Yes |
| Typing `pay` in the Taskiem chat answers "There is nothing to pay on this Taskiem.", though the phone's empty Payments page tells people to say "pay". The Pay choices open only from `menu`. | `mobile/lib/chat/payments_page.dart:308`; `engine/lang/messages/en.json` (`door.plan_off`) | Yes (typed on the web; the phone's words read) |
| Account details with an amount but without the word "pay" (`0912345678 GTBank Sade Bello 3k`) get "Sorry, I did not understand that.", while the same without the amount works | `api/payments_pasted.go` | Yes |
| Typing `group @a and @b as @new` and pressing Enter on the web changes the new name to one in the suggestion list ("as @tb" became "as @tunde-bello-gtb"). The same happens to any message that ends in an @name: Enter picks from the list and does not send. | `web/src/pages/Mentions.tsx:356` | Yes |
| To let a role pay, an owner must tick **money.pay** in a list of about 46 code names. "What staff may pay" says only "allow it to pay people under Members". | `web/src/pages/Members.tsx:263`; `web/src/pages/Payments.tsx:183` | Yes |
| A shift manager and a cashier have no menu way to Saved on the web, though every member may see the list. They need the address of the page or the chat menu. | Web menu, `web/src/App.tsx` (Secrets & settings) | Yes |
| A photo or document kept in a field of one's own kind cannot be opened on the web: the row shows a long code in place of its name. Chat shows the code too. | Saved, web, `web/src/pages/Saved.tsx` (saved-values); chat `@name` | Yes |
| An 11-digit number with a provider (a meter) shows as "[nin]" in the chat with Taskiem, so it cannot be read there. | Chat with Taskiem, `engine/pii/detect.go` | Yes |
| "save shop: Ikeja Electric 45012345678" is kept as a plain text and not as an account with a provider, so it is not under Bills. | Chat with Taskiem, `engine/saved` (Read) | Yes |
| Staff who cannot change saved things cannot read a saved text's words or a full address on the Saved page, on the web or the phone. They must type its name in chat. | Saved; web tried, phone read only | Yes |
| A single payment whose OK did not reach it ("Confirm it again") has no button for that on the phone; only the web has one. | `mobile/lib/chat/pay_sheet.dart`; `mobile/lib/chat/pay_confirm.dart:750`; `web/src/pages/Payments.tsx:379` | Read only |
| Staff see **Pay an account number** and can fill it in. They are refused only after **Check and pay**. | `web/src/pages/Payments.tsx`; `api/payments.go` | Yes |
| The web's **Pay an account number** on Pay people has no box for words on the person's bank statement. The same form opened from the chat's Pay choices, and the phone's, have it. | `web/src/pages/Payments.tsx` | Yes on Pay people; the others read only |
| The wallet sheet shows "After paying -₦5,000" and still lets you type your PIN and press **Pay**. It is refused after. | `web/src/pages/BillPayNow.tsx` | Yes |
| An admin, a shift manager and an operator can press the **Paying bills** settings on the web and are refused. The phone greys them. | `web/src/pages/Bills.tsx:90` (PayingBills) | Yes |
| A role that may pay people but not manage the shop sees **Add riders**, and gets "requires storefront.manage" | `web/src/pages/PayBatch.tsx` (PickRiders); `GET /v1/riders/pay` | Yes (the server's answer) |
| **Paste a list** on the web does not read a line with an `@` name, and "for wages" on a line becomes part of the person's name. `pay these` in chat reads both | `web/src/pages/PayBatch.tsx` (PasteList); `api/payment_batches.go` | Yes |
| When a pasted line has no account number, its amount is lost too (Musa 5000 comes in with an empty amount) | `POST /v1/payment-batches/read` | Yes |
| **Add to the list** does not keep what the message says the money is for ("for delivery"): **What for** is empty, and it is paid as Other | `web/src/lib/paycollect.ts` (addBody) | Yes |
| A query sent by mistake cannot be taken back, and "Paid outside Taskiem" can be sent again and again, each time adding to what you said you paid. | `web/src/pages/Bills.tsx` (BillActions); `api/bills.go` (declare) | Query: Yes; adding up: read only |
| "remind me when @chidi birthday is due just once" is always refused, because the birthday is the day of birth: "was 15 Jan 1990, which has passed". | `api/saved_reminders.go` (nextOccurrence) | Yes |
| A shift manager who types `make @x main` on the business's Smarto is told "I could not find all of those among your saved things", though it is there and they may see it. | `api/saved_smart_chat.go` (smartOwners) | Yes |
| The phone has no way to group things saved already from the **Saved things** page. The web has **Save something**, **A Smarto**. | `mobile/lib/chat/saved_one.dart:211` (pickSavedKind) | Read only |
| Reminders show nowhere on a saved thing's own page, so nobody can see there that one is set. | `web/src/pages/Saved.tsx`; `mobile/lib/chat/saved_accounts.dart` | Yes (web), phone read |
| The web's Saved page has no search and no Copy, and a manager must press Change to read all of a thing. The phone has all three. | Saved, web | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| The phone's **What others may pay** lists every role, with limits to set, even roles that may not pay anybody. A limit set there does nothing. | `mobile/lib/chat/payments_page.dart:239` | Read only |
| An owner paying an account that changed is told "The owner's OK is asked", though their own passkey is that OK and nothing waits. | `web/src/lib/payments.ts:368`; `mobile/lib/chat/pay_sheet.dart:1443` | Read only |
| A staff member paid for "other" reads "Ada's Kitchen paid you ₦8,000 for other". | `api/payments_after.go`; `api/payments.go:1790` | Yes |
| A web page and the phone still have a box to confirm a payment with an authenticator code, which the server refuses always. It never shows. | `web/src/pages/PaySheet.tsx`; `mobile/lib/chat/pay_confirm.dart`; `api/payments.go` | Read only |
| After another number was typed in **Airtime**, **Check and buy** still says "You paid ••4567 ₦500 in the last day. Pay again?" and the button says **Pay … again**, about the number before | `web/src/pages/PaySheet.tsx`; `web/src/pages/BillBuy.tsx` | Yes |
| Buying airtime on a network the number does not look like is warned about in chat and on the purchase's own page, but not on the web form's **Check and buy** | `web/src/pages/BillBuy.tsx`; `web/src/lib/billbuy.ts:235` | Yes |
| After **Give the OK for all**, the list says it waits for the owner's OK for some seconds more | `web/src/pages/PayBatch.tsx` | Yes |
| A Smarto's page on the web and the phone says it takes "the main one of its kind when you don't say which", and **Make main** says "Used when no other account is said". Taskiem never does this for a payment: it asks every time. | `web/src/pages/SavedSmart.tsx` (SmartSheet); `mobile/lib/chat/saved_smart.dart:308,425`; `engine/saved/smart.go` (PickFor) | Yes (web, chat), phone read |
| With paying bills turned off, the page says "Bills offer Pay by transfer only", even for a bill that offers only the supplier's own page. | `web/src/pages/Bills.tsx` (PayingBills) | Yes |
| Some refusals give money in kobo: "pay up to what is left, 500000 kobo". | `engine/links/bills.go:503,507` | Read only |
| The words are clumsy: "I'll remind you … that @car's Insurance due is due", "@chidi's Birthday is due". | `engine/lang/messages/en.json` (`wa.remind.set`) | Yes |
| The result of an import says "Check names on the Saved page.", but there is no such button there: names are checked by themselves when an owner or admin opens it. | `web/src/pages/SavedImport.tsx`, `mobile/lib/chat/saved_import.dart` | Yes |
| The web's file picker for a saved photo or document also takes a plain text file if it is chosen by force. | Save a photo or document, web | Yes |
| "Runs that read it" does not show for a bank account on the web. The phone shows it. | `web/src/pages/Saved.tsx` (AccountSheet) | Read only |
| Save this and Save as… do not show the bank's name for the account before it is saved. | `web/src/pages/SaveAs.tsx`, `web/src/pages/SavedCard.tsx` | Read only |
| "Someone changed this account just now" is said for a person, a place or a text too. | `api/saved.go` | Read only |
| Filling a date from something saved offers a date marked Never share on the web; the phone leaves it out. | `web/src/pages/SavedFill.tsx` | Read only |

## Found while writing the Chat pages

On 30 December 2026 the web and chat steps on the 14 Chat pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures, and WhatsApp, Telegram and Slack in the code. **Tried** says which. The seven worst were fixed on 30 December.

### Private words, money or stock go to the wrong place

| Problem | Where | Tried |
| --- | --- | --- |
| **Add a rider** acts and sends the rider an SMS as soon as the form is saved, with no "are you sure"; other rows of the menu ask for Yes | `api/chat_menus.go:722`, `:867` | Yes |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| The "Get updates from" page tells customers they will get updates "about your orders". News of a shop order never goes there: only invoices, receipts, workflow messages, supplier orders and rider jobs do. | `engine/publicweb/templates/*/reach.html`; `engine/invoicing/chat.go:48`; `connectors/notify/teller.go:211` | Page: yes, with WhatsApp and Telegram switched on by SQL. The rest read only |
| The card "New order", **Review order**, and the card "needs a rider", **Assign rider**, are never shown to anyone who works on orders: the switch that keeps them is set only in tests. Rows 241 and 242 of the coverage `chat.md` are wrong; no finished page names these cards. People see only the bar "1 order today · 1 needs you". | `api/chat_alerts.go:196,951` (`PageOrderCards`) | New order: yes. Rider: read only |
| The number on **Unread** leaves out customers, though pressing it lists them. An owner reading "Unread" with no number can miss customers who wait. The count on the tab includes them. | `web/src/pages/Links.tsx` (`unreadCount`); `mobile/lib/chat/chats.dart:545` | Read only |
| When no WhatsApp, Telegram or Slack is set up on the server, a tool typed in the chat with Taskiem on the web ("yes", or "Starting Open tickets.") never says its answer: the part that sends it stops at once. The runs finished, and all six answers were still unsent. Where one of those is set up, the code sends it; not tried | `api/whatsapp_approvals.go:50` (RunWhatsApp), `api/channel.go:42` | Yes |
| A photo and its caption sent to Taskiem are lost if sending fails; they are not put back in the box. | `web/src/pages/TaskiemChat.tsx` (sendFile); `mobile/lib/chat/taskiem.dart` (sendFile) | Read only |
| On You with no wallet open, asking for airtime, data or electricity says "aren't available on Taskiem yet", though they work once the person opens a wallet. The person is not told to open one | `api/you_chat.go` (waAirtimeCommand, waBuyBillCommand) | Yes |
| On You with no wallet, sending only an account number says "Connect a payments account first", which is a business's step | `api/you_chat.go` (waPayPastedAccount) | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| A misspelt `how much is jolof rice` starts a question of its own. A menu's form, a workflow's questions, a shop being set up and a stock count keep every message as an answer until `cancel`; for the menu's form the question does not always say so | `api/chat_let_go.go`; `api/chat_menus.go` | Yes |
| **Scan a code** is put on Taskiem's icon for everyone in the business, though only those who can start runs (owner, admin, builder, operator) may use it. A cashier scans, and then is told "You do not have access to this. An owner can give it to you, under Team." The server's refusal was seen as a cashier. | `mobile/lib/main.dart` (`_putShortcuts`), `mobile/lib/app/shortcuts.dart`; `api/server.go` (`/scan/offers`) | Server only |
| On the phone, the card "... is waiting for an answer" has only **Later**. There is no button to open the customer's chat. | `mobile/lib/chat/alerts.dart` (`_step` has no `customer_waiting`) | Read only |
| **Add stock that came in** on the web opens the form for a new item. For an item already counted it ends in "an item named Chapman is there already: record goods received on it instead" | `api/chat_actions.go:274`; `web/src/pages/ChatTools.tsx:708` | Yes |
| A shift manager who may not change prices sees the web's price offer over the box. Pressing it empties the box and opens nothing, with no reason | `web/src/pages/RequestChip.tsx` | Yes |
| With **Linked businesses** turned off, the web's chat list still shows "Link with the businesses you trade with" and **Find a business**. Pressing it opens Find a business on an error: "Linked businesses is not turned on for this business. An owner turns it on in Settings." The three dots also still offer **Linked businesses**. The phone hides the card. | `web/src/pages/Links.tsx` (`GetStarted`, shown when `!searching` without asking `linksOn`) | Yes |
| The empty chat on You suggests "recharge N500 MTN", which is answered "Sorry, I did not understand that." It needs a phone number: `recharge 500 MTN to 08031234567`. `buy airtime` alone is not understood either | `web/src/pages/TaskiemChat.tsx:785`; `api/you_chat.go` | Yes |
| **Search everything** tells people to try "sell", and typing it finds nothing: "Nothing found for “sell”." The action is called **Record a sale**, and its words do not include sell. Seen as the owner. | `web/src/pages/SearchEverywhere.tsx` (hint); `mobile/lib/chat/search_everywhere.dart`; the action's title in the catalogue | Yes, on the web |
| `find stock items chapman` says nothing matches, though it is there: it looks in the item's hidden number first. `find stock items name:chapman` works | `api/chat_tables_rows.go:70` | Yes |
| With two tables of the same name ("Products"), `find products …` asks "Which one? 1. Products 2. Products" and to send the full name, which can never choose one | `api/whatsapp_tables.go:588` | Yes |
| `orders` lists orders numbered P-… and says "Reply order and a reference for one", but `order P-…` only opens the Orders menu | `api/whatsapp_storefront.go` | Yes |
| `ok`, `yeah` and `yes please` repeat the question for a sale or cash, though they are accepted for tasks, reminders and expenses. `Tomorrow morning`, typed and not tapped, is not understood | `api/whatsapp_chat.go` | Yes |
| `cancel` while an expense card waits says "Nothing to cancel.", and the card still waits. Only `no` stops it | `api/whatsapp_chat.go` | Yes |
| Adding a rider in chat offers the areas Victoria Island, Ikoyi, Lekki and Surulere, then refuses "Lekki is not one of your delivery areas (Yaba)" | `api/chat_menus.go` | Yes |
| `invoice Chidi 0803 123 4567 25,000 for…` takes the phone number as part of the name, then asks for the number | `api/whatsapp_invoices.go` | Yes |
| `send @mum 5k` is not understood; `pay @mum 5k` is. `send 5k to mum` asks who mum is although `@mum` is saved | `api/you_chat.go` | Yes |
| `sold two jollof rice cash`, with the number in words, is not understood. `price of jollof rice` looks for a linked business | `api/chat_said.go` | Yes |
| `my reminders` on You suggests "remind me when @car insurance is due". If nothing is saved as `@car`, that is answered "Sorry, I did not understand that.", which does not say what is missing | `api/saved_reminders.go` | Yes |
| A file too big for the chat sends the person to "Import on the Tables page", which takes only CSV files, not Excel | `web/src/pages/Tables.tsx:540`, `:703` | Read only |
| The questions a tool asks cannot be written in plain words: only as technical text in **Inputs schema**, seen after **Advanced** is turned on. So an owner can only use ready-made tools as they come. A tool's buttons, and the phrases that find it, have no screen at all | `web/src/pages/Editor.tsx:999`; `web/src/pages/UseFromChat.tsx` | Yes |
| `/handover` typed by an owner or a cashier answers "Sorry, I did not understand that", though the menu shows them **Hand over a shift** with that word | `web/src/lib/tools.ts:234`; `api/chat_actions.go:269` | Yes |
| The menu's own example, `add supplier Dangote Depot 0803 123 4567 for rice`, answers "Nothing in your catalogue is called rice." when rice is not counted | `engine/lang/messages/en.json:7513` | Yes |
| The Tables tool offers **Add a row** and Save on tables Taskiem keeps itself, and refuses only at the end. Amounts there are asked in "(kobo)" | `web/src/pages/ChatToolForms.tsx:1819` | Yes |
| A tool started with a needed answer left empty says "Some answers do not fit: /: missing property 'proof'.", not the question's name | `web/src/lib/toolanswer.ts:218` | Yes |
| A voice note may be recorded for 10 minutes, but a chat refuses one over 5, after it was recorded. | `web/src/pages/VoiceNote.tsx:9`; `mobile/lib/chat/composer.dart` (`_maxVoice`); `engine/media/chatfile.go:141` | Read only |
| A photo of 10 to 25 MB is let into the box in a business's chat, uploaded, then refused: "Not sent. not a usable image: a photo larger than 10 MB". | `web/src/pages/ChatComposer.tsx:92`; `engine/media/chatfile.go:155` | Yes |
| The phone cannot save a photo from a chat, and **Save** on a PDF opens the share list. | `mobile/lib/chat/attachments.dart` (`_PhotoView`); `mobile/lib/chat/file_card.dart` (saveToPhone) | Read only |
| The phone cannot open a PDF that has a password: there is nowhere to type it. | `mobile/lib/chat/file_card.dart` (pdfPages) | Read only |
| **Finish setting up** shows every member of staff the business's own steps (Make your page, Pick a template, Publish it), which a cashier cannot do; the links lead to pages without access. | `api/onboarding.go:560`; `web/src/pages/Home.tsx:267` | Yes (a shift manager was offered "Run it once") |
| Home counts orders, waiting ones and the money of paid ones from the newest 200 only, so a very busy shop's older waiting orders are left out without a word. | `web/src/pages/Home.tsx:41`; `mobile/lib/chat/today_tab.dart:394` | Read only |
| Search on the web does not list the **Wallet**, **Money** and **Transactions** pages. The phone does. Typing `wallet` on the web says "Nothing found for “wallet”." | `web/src/pages/SearchEverywhere.tsx` | Yes |
| Pressing a result under **In customers' messages** opens the customer's chat at its end, not at the message found. A linked business's result opens at the message. | `web/src/pages/CustomerChat.tsx` (`CustomerSearch`) | Read only |
| A workflow offered after a scan that needs more than the code can only be started on the web, though the phone can show forms. The row cannot be pressed. | `mobile/lib/chat/scan_start.dart` | Read only |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| On the web's Home, a shift manager and a cashier see the panel **Running for you** with nothing in it, and its **All** link leads to "You do not have access to this." | `web/src/pages/Home.tsx:300` | Yes |
| On Home, a payment to approve can say its amount twice: "Pay Bayo Rice Mills ₦450,000 ₦450,000". | `web/src/pages/Home.tsx:336` | Yes |
| A business with customers' chats but no linked business sees "Link with the businesses you trade with" under **Starred** on the web, and no words saying that messages from customers cannot be starred. | `web/src/pages/Links.tsx` | Read only |
| The number of an invoice can be the same for one you sent and one you received (two "INV-0002" show). Only the name beside it tells them apart, and a customer's name is hidden, as "L•••". | `web/src/pages/SearchEverywhere.tsx` | Yes |
| `email` told a shift manager who has a login email to add one (cause not found; the demo email is not confirmed) | `api/whatsapp_chat.go` | Yes |
| Code words shown to people: "(it takes run.read)" (a cashier who types `status`), "needs 1 input(s)", "(it takes invoice.manage)", "1 approval(s)", "4 session(s)", "organisation's data tables", "1 open orders" | `engine/lang/messages/en.json`; `api/whatsapp_chat.go` | Yes |
| Voice notes: the web says **Delete** and the phone **Delete recording** for the same step | `web/src/lib/taskiemvoice.ts:34`; `mobile/lib/chat/voice_note_card.dart:69` | Read only |
| A tool or workflow in chat speaks in technical words: "needs 1 input(s)", "Start Fuel note (version 3) in prod with: what: diesel" (its inside name, not "What for"), "it takes run.start" | `engine/lang/messages/en.json:6002`, `:6008`, `:6122` | Yes |
| `pay` in chat answers "There is nothing to pay on this Taskiem.", though Pay is a topic of the menu | `engine/lang/messages/en.json:3048` | Yes |
| The same payment not matched can show twice at once: the card "came in" and the card "is not matched yet". | `api/chat_money_in_card.go`; `api/chat_alerts.go` | Yes |
| The briefing says "Low stock 5 items" while the card under it says 4: the card leaves out an item already on order. | `api/chat_briefing.go`; `api/chat_alerts.go` | Yes |
| When a new file is refused on the web, the file chosen before it stays waiting beside the error, and looks like the refused one. | `web/src/pages/ChatComposer.tsx` | Yes |
| The hint on People you message speaks of "workflows" and a "chat ID", words a shop owner does not know. | `web/src/pages/PeopleYouMessage.tsx:45-54` | Yes |

## Found while writing the Settings pages

On 30 December 2026 the web and chat steps on the 26 Settings pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures. **Tried** says which.

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| While new work is paused for an unpaid bill, a customer's shop order still comes in ("We have your order"), but nobody in the business is told, and **Accept** says "It is still being set up. Try again in a minute." for the first 2 minutes. After paying, that order does not start by itself: somebody must find it on Orders and accept it by hand. Its page says "Not started: the plan's limit billing was reached." and "Accept or decline on Orders, on the Approvals page, or in the request Taskiem sends you", and has no Accept button | `engine/storefront/orders.go:1488`; `api/order_batch.go:714` | Yes |
| The phone app shows nothing about the plan: no bar when the trial ends or a payment is overdue, no Billing page, no notification. The bar is only on the web, and the emails go only to owners with an email address. An owner who uses only the phone finds out when paying somebody is refused | `mobile/lib` (nothing calls `/v1/billing`); `engine/billing/job.go:322` (notify) | Read only |
| Taskiem sends no message when a plan is paid, renewed or changed, and none when a new bill is made while the card works; only the page shows it | `engine/billing/job.go` (notify kinds) | Yes |
| A task or a delivery given to a staff member does not reach their phone: it counts as **Alerts**, which starts off for everyone but owners and admins. A rider or cashier with notifications on and no chat linked is not told | `engine/push/push.go:207`; `engine/db/migrations/00446_push_everywhere.sql:75` (taskiem_push_kind) | Yes for how it is sorted (asked the database); the rest read only |
| Muting a chat holds for the whole business: one person who mutes it stops everybody being told that a customer or a linked business wrote, and nobody is told so | `api/customer_chat.go` (tellCustomerMessageTx); `api/link_chat.go:786` | Read only |
| Someone who only reads Taskiem's messages on WhatsApp or Telegram, and never writes back, stops getting them after 90 days, and is not told. New orders, approvals and daily summaries just stop. After another 90 days the chat is unlinked, also without a word. They learn it only if they write there or open the page | `api/chat_dormant.go:265` (dormantSweep); `engine/db/migrations/00272_chat_review_fixes.sql` | Read only (resting itself was tried, made by SQL) |
| When your own key stops working nobody is told unless an alert was made by hand; the page does not mention the alert | `web/src/pages/Keys.tsx`; `docs/byok.md` ("Health checks and alerts") | Read only |
| An API key stops without a word when its 90 days end, or when the person who made it leaves. The business's website or accounts stop working, and nobody is told unless an alert was set up. The list does not say whose key it is | `api/auth.go:380` (resolve), `api/auth.go:1155` (listKeys); `engine/alerts/alerts.go:525`; `web/src/pages/Members.tsx` | Read only |
| The page shows "Connected" even when no message from Meta has ever arrived, so an owner with a wrong address or verify token loses customers' messages without knowing | `web/src/pages/WhatsAppNumber.tsx`; `api/whatsapp_numbers.go` | Read only |
| A WhatsApp message that failed for good can be sent again only through the API; no screen lists failed messages, so nobody learns that one did not go | `api/server.go:649` | Read only |
| A worker added by the company's list (SCIM) gets no email or message, and has no password; if single sign-on is not set up they have no idea they were added or how to get in | `api/scim.go` | Yes: no email was sent |
| When Taskiem must check a new page first, an agent's **Publish** sends the owner nothing, and the agent's time goes on until 24 hours are over | `api/storefront.go:184` | Read only |
| Failed runs shows its boxes to every role, but only owners are ever sent it. A cashier who ticks them hears nothing | `web/src/pages/NotificationSettings.tsx`; `engine/alerts/people.go:258` | Boxes seen as a cashier; sending read only |
| Signing in with a code on WhatsApp or Telegram: when the chat was linked less than 24 hours ago, or the person may sign in only with a passkey, or their company signs in its own way, no code is sent, but the page says "we have sent a code to it" and shows the box for it. Nothing anywhere says why it never comes. The chat itself is not told either | `api/chat_signin.go` (chatSigninSend) | Yes (24 hours); the others read only |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| In the phone app the same person gets no such page. The session is held, so the business's screens open but the server refuses them, and nothing says that a passkey must be added on the web | `mobile/lib/app/auth.dart` (a 403 is kept as signed in); nothing in `mobile/lib` reads `enrol_passkey` | Read only |
| Somebody who uses Taskiem only for themselves (no business) cannot add an email, a password or a passkey. If they lose their number, they lose the account, with its wallet, and no screen offers a way back. The screen says "You can add one once you start or join a business." (also met while writing the Forgot password page) | `api/personal.go:29` (`/v1/me/email`, `/v1/me/password`, `/v1/me/passkeys` missing); `web/src/pages/You.tsx` (YouSettings) | Yes: 403 "this is your own side: switch to a business for this" |
| Somebody whose only other way is an email (no password, no passkey) and who loses their number cannot get back in at all. The page asks them to add "an email, a password or a passkey" as if one is enough, but the email only proves a new device after a code to the number. **Forgot password** now tells them by email that there is no password to reset, and nothing more | `api/password.go` (sendPasswordReset); `web/src/pages/SignInWay.tsx`; `mobile/lib/screens/sign_in_way.dart` | Yes |
| Somebody who turned on **Only sign in with my passkey** and lost their only passkey is locked out of their businesses for good. An owner's reset exists on the server but no screen has it, and only for a person in no other business | `api/passkeys.go` (resetPasskeys); `api/server.go:659`; `web/src/pages/Members.tsx` | Yes that the businesses stay shut; the reset read only |
| Somebody who lost the phone with their authenticator app can never remove it: removing asks for a current code from it, a passkey is not taken, and no owner or admin can take it off | `api/governance.go:692` (removeTOTP) | Read only |
| In the phone app an email typed wrongly at sign-up and never confirmed cannot be put right. The web's Account now takes the right one | `mobile/lib/screens/signed_in.dart` | Read only |
| A confirmed email can never be changed, on the web, the phone or in chat. A person who loses the mailbox stays with it. The chat's answer says "To change it, use your profile on the web", where nothing changes it | `api/chat_doors.go` (addEmail, `door.email_is`) | Yes: 409 "your account's email is confirmed already" |
| An owner alone in their business can never delete their account by themselves. The phone and the server say "Close it", but no screen, chat word or address closes a business; the only way is to make somebody else the owner | `mobile/lib/screens/you_account.dart` (deleteProblem); `api/person_account.go`; `web/src/lib/youaccount.ts` (deleteBlocked) | Yes on the web (blocked); phone words read only |
| The web has no list of the phones and computers signed in, and no button to sign one out or all of them. The phone lists only phones, never browsers, and not while on You (403). Somebody who lost their phone and has only a computer must know to type `sign out everywhere` in chat | `web/src/pages/Account.tsx`; `api/devices.go`; `api/personal.go:29` | Yes on the web and the server; phone read only |
| An owner who signed up inside WhatsApp and is quiet for 90 days is locked out of their business. Their chat is their only way in. It answers only "Sign in, open … and link it again", but signing in on the web with that same number says "This number is new to Taskiem. Tell us your name to finish." and makes them a second, empty account. The way back is a PIN set before, where Taskiem's PIN form is on, or an email or phone added before. Nothing tells them to add one, except the word `pin` at sign-up, which here answered "The chat PIN cannot be set from here yet" | `api/chat_dormant.go:62`; `engine/db/migrations/00448_personal_accounts.sql:215` (a resting number is not looked up); `api/phone_signin.go:289` | Yes: signed up on WhatsApp, made quiet by SQL, then tried to sign in |
| An owner cannot finish connecting the business's own WhatsApp number from the page. After **Connect** it gives two endings of addresses, `/channels/whatsapp/n/…` and `/channels/whatsapp/flows/…`, "on Taskiem's channel address", and never says what that address is. Without it Meta has nowhere to send customers' messages, though the page says "Connected" | `web/src/pages/WhatsAppNumber.tsx:52`; `api/whatsapp_numbers.go:33` (paths only) | Yes |
| A sign-in provider cannot be corrected after it is added. Its roles, group list, address and secret have no edit on the page, and there is no delete. A provider added by mistake stays for ever | `web/src/pages/Members.tsx:455` (SingleSignOn) | Yes |
| Linking another number to WhatsApp under **WhatsApp** (not by changing the account's own number) also removes the PIN the person pays with, and nothing says so before | `api/whatsapp.go:232` (taskiem_wa_pin_remove) | Read only |
| `pay` in chat during the free trial always bills the trial's plan, Growing Business by the month (₦48,375 with VAT), and never says other plans exist, nor that paying now ends the free days that are left | `api/chat_doors.go:702`; `engine/billing/change.go:120` | Yes |
| The saved card cannot be removed or changed anywhere. Another card is saved only by paying a bill with it on the payment page, and with a saved card an upgrade never opens that page | `web/src/pages/Billing.tsx:176` | Yes |
| Signing up with an email in the phone app: the confirmation link opens in the browser, where the person is not signed in and must sign in first. The app has no Get started page and no "send it again", though the refusals say "ask for a new one from Get started" | `mobile/lib/screens/sign_up.dart`; `api/onboarding.go:48` | Read only |
| On the phone a business's **Languages** can be reached only from the microphone's menu, which shows only where voice is on. **Voice** on You's Settings is for You, not the business | `mobile/lib/main.dart:926`; `mobile/lib/screens/you.dart:1006` | Read only |
| A builder sees **Create and publish** in the guide, but only an owner or an admin may publish. The workflow is made, then refused | `web/src/pages/Start.tsx` (CreateAndPublish); `api/server.go:698` | Read only |
| Hide this on **Get started** takes the page out of the menu for the whole business at once, with no question, and there is no button to bring it back | `web/src/pages/Start.tsx:44`; `api/onboarding.go` (dismissOnboarding) | Yes |
| The app cannot be updated from **Update Taskiem**: the screen has no button to the store | `mobile/lib/main.dart:461` | Read only |
| The phone app shows passkeys but cannot remove one, and cannot change a password, set up or remove an authenticator, turn on passkey-only, or turn off signing in by chat | `mobile/lib/screens/signed_in.dart:680` (PasskeysPage); `mobile/lib/screens/settings_more.dart` | Read only |
| Nobody can change their own name, on the web, the phone or in chat. A misspelt name at sign-up stays, and businesses and staff see it | `web/src/pages/You.tsx` (YouSettings shows it only); no route in `api/` | Yes |
| On the phone, a person with a passkey and no authenticator app cannot link WhatsApp, Telegram or Slack: "This needs your passkey. Do it on the web, where Taskiem asks for it." | `mobile/lib/screens/settings_more.dart:142` | Read only |
| A role typed wrong in **Default roles** or **Group mapping** (`cashierx`, `kichen`) is saved without a word, in both parts, though the business has no such role. People then come in with no rights | `api/roles.go:248` (canGrant lets an unknown name through); `api/sso.go:196`, `api/scim.go:1395` | Yes |
| Ticking **Enforce** asks nothing and warns of nothing, though it shuts every member of staff out of the phone app for this business | `web/src/pages/Members.tsx:498`; `mobile/lib/screens/switcher.dart:31` | Yes on the web, phone read |
| Create SCIM token makes a year-long key at one press, with no question and no word of when it ends; pressing it twice leaves two | `web/src/pages/Members.tsx:597` | Yes |
| Turning on **E-commerce** with "Add a Desk manager role" ticked adds no role on Starter Trader or Growing Business, and says nothing: the owner looks for the role in vain. The Bursar role under Schools is the same | `api/areas.go:340` (deskManagerOffered); `api/schools.go:283` | Yes (E-commerce, Growing Business) |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| Beside **From a photo** and **From a photo of a list**, the words "What this device can't read, Taskiem's AI may" are always there, also when an owner has turned that off and where Taskiem has no AI. An owner who turned it off will think photos still go | `web/src/lib/photoText.ts:113` (readOnDevice), `web/src/pages/PhotoRead.tsx`; `mobile/lib/chat/photo_text.dart:153,232` | Yes on the web |
| In the guide, a first run says "Test input: what the trigger would send", and it is a real run: messages go out for real, with no word of it | `web/src/pages/Start.tsx` (TestRun) | Yes |
| Somebody whose code is wrong five times, or who asks for five codes, is told "Too many tries. Wait an hour and try again." with no other way offered there, though **Sign in with email** is on the page before. The server's better words ("We have sent this number several codes. Wait an hour, then ask again.") are not shown. The same words are used for every limit, also ones that end in seconds, such as signing in with a password in the app | `web/src/lib/phone.ts` (codeProblem); `mobile/lib/app/phone.dart`; `mobile/lib/screens/sign_in.dart` (words) | Yes (web) |
| Asking for a fourth sign-in link in an hour by chat is answered "You are sending messages too quickly. Wait a minute, then try again." Waiting a minute does not help: the limit is 3 in an hour | `api/chat_signin.go:590` | Yes |
| Single sign-on does not exist in the app, and its sign-in page does not say so. A person whose company requires it types the right password and is told "This organisation signs in with single sign-on", with no button and no word that it is only on the web | `mobile/lib/screens/sign_in.dart` | Read only |
| After somebody has chosen English, writing in Pidgin, or asking for Yoruba in Yoruba ("èdè yoruba"), gets "Sorry, I did not understand that.", with no word that the language can be changed | `api/languages.go` (chooseLang, Match) | Yes |
| A language chosen on WhatsApp is not used in the web and app chat, or on Telegram, and Taskiem does not say so when the person chooses | `api/languages.go` (waLanguage, setNumberLang) | Read only |
| Everything about the language Taskiem writes in, and the language customers are told in, is under **Settings**, **Voice**, **Hearing**, **Languages**. Somebody who does not use voice will not look there | `web/src/pages/Voice.tsx:1783`; `mobile/lib/voice/voice_settings.dart:179` | Yes on the web |
| After asking for an SMS, **Send a new code** on the web sends the next one by WhatsApp again, without saying so; the app repeats the SMS | `web/src/pages/WayIn.tsx` (CodeField, onResend) | Read only |
| Signing up in chat, a number from another country is first offered **Start my business**, and only when they press it told "Signing up from chat is not open in your country yet." | `api/chat_signup.go` (the offer is sent before the country is checked) | Yes |
| Taskiem's own code words are shown to people signing up: "the organisation name needs 2 to 80 characters" (the box says Business name), "agree to the terms and privacy notice to sign up (accept_terms)", all starting with small letters | `api/onboarding.go:240` and around | Yes |
| Signing up with an email or in chat never asks if the person is 18 or over; signing up with a phone number does, and refuses without it | `api/onboarding.go`; `api/chat_signup.go` | Yes |
| Signing up with a phone number accepts a web address or an email address as the person's name; the other two ways refuse it | `api/phone_signin.go:385` | Read only |
| The kinds of business are named differently: "I bill customers for a service" on the web, "I bill for a service" in the app. The app's email sign-up offers "Just workflows"; the web's does not | `web/src/pages/StartSomething.tsx:16`; `mobile/lib/screens/sign_up.dart` | Read only |
| The Members page shows "person+fdd0d50058a0f044@phone.taskiem.invalid" for an owner who joined by phone, not their number | `web/src/pages/Members.tsx` | Yes |
| The sign-in link page shows the stars of WhatsApp's bold: "Send *sign in* to Taskiem in your chat for a new one." | `web/src/pages/SignInLink.tsx`; `api/chat_signin.go` | Yes |
| Pressing **Sign in with a passkey** where it cannot work shows the browser's own technical words: "Resident credentials or empty 'allowCredentials' lists are not supported at this time." | `web/src/passkeys.ts`; `web/src/pages/Login.tsx` | Yes |
| A person whose business is signed out at once by the 12-hour limit in the middle of work on the web is given no warning before it | `api/auth.go:269` | Read only |
| The email about a changed password tells every owner to "tell your Taskiem administrator". A small trader has none | `api/password.go:360` | Yes |
| Choose a new password says "administrators still sign in with their passkey" to everybody, also people with no passkey and no administrator | `web/src/pages/Password.tsx` | Yes |
| In chat, `switch halima` with "Halima Cakes" and "Halima Sani's workflows" answers "Which organisation? Yours are:" with no buttons or numbers to choose, so the whole name must be typed | `api/whatsapp_chat.go` (switch) | Yes |
| Chat, refusals and pages mix three words for the same thing: business, organisation and workspace ("Which organisation?", "Your organisations", "businesses and workspaces") | `engine/lang/messages/en.json` (wa.switch.*); `api/start.go` | Yes |
| Published is shown twice beside each other after **Create and publish** ("Published Published. Open it in the editor") | `web/src/pages/Start.tsx` (CreateAndPublish) | Yes |
| The web's **Languages** row says "What I hear and answer in, and voice notes on WhatsApp", but that page has nothing about voice notes | `web/src/pages/Voice.tsx:1789` | Yes |
| In a chat set to Igbo, the help menu's heading is still "What would you like to do?" in English, with the line under it in Igbo | Taskiem's chat on the web, `help` | Yes |
| The same language is "Naija" in chat and "Pidgin" on the settings page | `engine/lang/lang.go:54`; `web/src/pages/Voice.tsx` (LANGUAGE_NAMES) | Yes |
| From a photo of a list with one person's name, number and bank on three lines makes three wrong lines ("No account number of 10 digits on this line.", "Which bank? None is named on this line."), not one person | `web/src/pages/PayBatch.tsx` (fromPhoto) | Yes |
| The page that refuses for want of a proof says "Sign in on your old phone and add a way there". The usual reason is a passkey this browser cannot use, and the phone app cannot set a password once a way exists, so the advice does not work in the app | `mobile/lib/screens/second_proof.dart:33`; `web/src/pages/Switch.tsx` (ProofStep) | Read only |
| Turning on **Only sign in with my passkey** signs the person out at once (they had signed in with a password), with no warning and no word after. They land on the first page, which asks for a phone number | `api/passkey_rule.go` (setPasskeyOnly); `web/src/pages/Account.tsx:1118` | Yes |
| Turning on **Require passkeys for administrators** signs out the owner who did it with a password, and the page still says "off" as they are thrown out | `web/src/pages/Settings.tsx:106`; `api/passkey_rule.go` | Yes |
| Sign out beside another phone in **Your phones** signs it out at the first tap, with no question | `mobile/lib/screens/signed_in.dart` (_PhonesPage) | Read only |
| The web's Account page does not say whose account it is: no name in the page, no email, no role. A person in a business cannot see there which email they sign in with; they must go to You, Settings | `web/src/pages/Account.tsx` | Yes |
| "Your account was made in a chat, so Taskiem cannot email you yet" is said to people who signed up on the web with their number | `web/src/pages/Account.tsx` (AddEmail); `mobile/lib/screens/settings_more.dart:249` | Yes on the web |
| The email that proves a new device says "Consider changing your phone number in Settings". In a business on the web it is in Account | `api/second_proof.go` | Yes |
| In chat, `email` from somebody whose email is there but not confirmed says "Add your email", as if there were none | `api/chat_doors.go` (waEmail) | Yes |
| The chat says to set a PIN "under Settings › PIN" on the web app; in a business on the web it is in Account | `engine/lang/messages/en.json` (chatpin.web, chatpin.set_already) | Read only |
| The phone's PIN page says "Until then, confirm with your passkey" when the PIN is locked, though nothing on that page takes a passkey | `mobile/lib/screens/you_pin.dart` | Read only |
| Account uses words an owner does not know: "cannot be phished", "It also answers step-up on approvals", "synced", "An authenticator is enrolled" | `web/src/pages/Account.tsx` | Yes |
| `sign out everywhere` answers "Signed out of the web everywhere: 12 session(s) ended", though phones are signed out too | `engine/lang/messages/en.json` (chat.signout.done) | Yes |
| Messages on linked chat about bills, tasks and approvals cannot be turned off anywhere | `api/bills.go:597`; `api/staff_tasks.go` (tellAboutIn) | Read only |
| No quiet hours for messages on chat or notifications | `engine/push/push.go`; `api/notifications.go` | Read only |
| The six notification choices for a business cannot be seen or changed in the phone app, and nothing there says they are on the web | `mobile/lib/screens/signed_in.dart` (NotificationsPage) | Read only |
| The page says "a domain, a connection, your data tables", "run", "published" and "workflow" to a shop owner | `web/src/lib/notifications.ts` | Yes |
| The API key form lists 50 codes such as `run.resolve` with no words, though the server has words for each | `web/src/pages/Members.tsx:369`; `engine/access/access.go:134` | Yes |
| The API key list does not say which environment a key is for | `api/auth.go:1155`; `web/src/pages/Members.tsx` | Yes |
| Members & keys opened by somebody who may not see it shows **Add member** and the same refusal twice | `web/src/pages/Members.tsx` | Yes |
| A key cannot be renewed, and its permissions cannot be changed; a new one must be made and put in the system | `api/auth.go` | Read only |
| Others see only 8 of the 12 photos a business may add to its profile. Nothing on the page says so, on the web or the phone; the counter says "11 of 12 photos" | `engine/db/migrations/00401_link_explore.sql:27` (`LIMIT 8`), `engine/discover/discover.go:88`; `web/src/pages/BusinessProfile.tsx` | Yes |
| More than 20 areas under **Areas you deliver to** are cut off without a word: the page says "Saved" and still shows all 22, and only 20 were kept | `web/src/lib/businessProfile.ts` (splitAreas), `mobile/lib/chat/profile_screen.dart:41` | Yes |
| Choosing more photos than there is room for adds as many as fit and drops the rest without saying which | `web/src/pages/BusinessProfile.tsx` (addPhotos) | Yes |
| Remove logo and removing a photo happen at once, with no question and no way back. On the web the small x sits on the photo itself | `web/src/pages/BusinessProfile.tsx`; `mobile/lib/chat/profile_screen.dart` | Yes on the web, phone read |
| Leaving Your business in Explore with words not saved loses them without a warning, on both | the same two files | Read only |
| A photo from a new phone camera (over 25 million pixels) is refused on the web with "not a usable image: 6000 by 5000 pixels is more than 25 million", and another kind of file with "a text/plain; charset=utf-8 file". Neither says what to do in plain words; an iPhone's HEIC photo is refused too | `engine/media/image.go:53,60` | Yes (HEIC read) |
| With Linked businesses off, the chats' three dots still offer **Linked businesses** and **Your business in Explore**, which open "not turned on" | `web/src/pages/Links.tsx:595`; `mobile/lib/chat/chats.dart:977` | Web yes, phone read |
| `find us` typed by someone who may not says "Only an owner or admin of Ada's Kitchen can link with other businesses.", which is not what they asked | `api/chat_links.go:147` | Yes |
| Linking WhatsApp, Telegram or Slack with an email not confirmed yet says "confirm your email first, with the link we sent you (or ask for a new one), then try again", but these three cards have no button to ask for a new one. It is on Get started, and under Passkeys after a refusal there | `web/src/pages/Account.tsx` (WhatsApp, Telegram, Slack lack `ConfirmEmailFirst`); `mobile/lib/screens/settings_more.dart` | Yes on the web, phone read |
| The email "A chat was linked to your Taskiem account" says to unlink it "under Account, Linked chats". There is no Linked chats on Account: there are cards called WhatsApp, Telegram and Slack, and on the phone Settings, Chats you work from | `api/chat_doors.go:343` | Yes |
| On the phone, **Link it again** for a resting number opens an empty number box to type into; the web fills the number in | `mobile/lib/screens/settings_more.dart` (WhatsAppPage) | Read only |
| `link again` typed in the chat, the words the page uses, answers a cashier "Only an owner or admin of Ada's Kitchen can link with other businesses." | `api/chat_links.go` | Yes |
| Somebody whose number is not linked, who writes more than twice in some minutes, gets no answer at all | `api/whatsapp_chat.go:899` (wa-unbound limiter) | Yes |
| The **Slack** card shows in every business, also where no owner has connected Slack. The person proves who they are first and only then reads "connect Slack first (one Slack connection in production)", which a member of staff cannot act on or understand | `web/src/pages/Account.tsx` (Slack), `api/slack.go:225,298` (enabled says only that Taskiem has an app) | Read only |
| A Telegram link opened by an account that is on another Taskiem account is used up by the refusal: after unlinking there, the same link says "expired or was already used" | `engine/telegram/platform.go` (Redeem) | Yes |
| Telegram accounts with no username show as "your Telegram account", so after changing to another account the page looks the same as before and the person cannot tell which is linked | `web/src/pages/Account.tsx:485`; `settings_more.dart` | Yes on the web |
| An admin sees the whole connecting form and fills five boxes before reading "only an owner can connect a number on your own Meta app" | `web/src/pages/WhatsAppNumber.tsx`; `api/whatsapp_numbers.go:107` | Read only |
| The 26 templates are submitted one by one, 26 presses; the list shows names such as `taskiem_stepup_link` and texts with `{{2}}` and `notify@1` | `web/src/pages/WhatsAppNumber.tsx` (Templates); `engine/whatsapp/templates.go` (Purpose) | Yes |
| Refusals on the WhatsApp number form use the code's own names: "phone_number_id is the number's id…", "waba_id…", "the Graph API refused the token" | `api/whatsapp_numbers.go:114-160` | Yes |
| A wrong Issuer URL shows raw machine words: "discovery at … failed: Get "https://…": resolve …: lookup … no such host: not_sent" | `api/sso.go:162` | Yes |
| Encryption keys is written for engineers: "wrapped", "re-wrapped", "tenant key", "KMS", "egress IPs". It is in every owner's menu, a small shop's too | `web/src/pages/Keys.tsx`; `web/src/App.tsx` | Yes |
| A key service that cannot be reached shows raw machine words: "vault_transit: cannot reach …: Post … lookup … no such host: not_sent: customer key unavailable" | `api/keys.go:228` | Yes |
| Rotate tenant key asks "are you sure" before it says that a passkey is needed; an owner without one is sent away after saying yes | `web/src/pages/Keys.tsx:60` | Yes |
| The Billing page speaks of "WhatsApp templates" and "AI tokens", and Plan limits of "runs": a trader cannot tell what they are | `web/src/pages/Billing.tsx`; `web/src/pages/Settings.tsx` (PlanLimits) | Yes |
| `plan` in chat, after the subscription was cancelled during the trial, still says "After that it is ₦45,000.00 a month" and offers **Pay**; for a cancelled or granted plan it says "It renews on" a date; for a yearly plan it gives the monthly price | `api/chat_doors.go:651-664` | Yes (trial, granted); the rest read only |
| `pay` in chat for a business on a granted plan answers "Paying could not start: conflict: the subscription is comped; change plans with POST /v1/billing/plan"; the same words come for a paid plan | `api/chat_doors.go:705`; `engine/billing/change.go:157` | Yes |
| Cancel subscription and **Keep my subscription** say "Subscription cancelled" and "Subscription resumed", though nothing has ended yet | `web/src/pages/Billing.tsx:160,238` | Yes |
| Enterprise & Regulated allows only 20 data tables, fewer than Growing Business (50): the plan names no number, so Taskiem's starting number is used. A business with more than 20 cannot move up to it | `deploy/plans.yaml` (enterprise); `engine/runtime/limits.go:235` | Yes (read from the limits of a business put on it) |
| Plan limits, on Secrets & settings, shows code names (`max_running_runs`, `ingest_ceiling_burst`) and words for engineers ("worker", "429", "deliveries/s"), and marks the plan's own numbers "(default)" | `web/src/pages/Settings.tsx:278`; `engine/runtime/limits.go:181` | Yes |
| Nothing on Billing, in the emails about bills or in chat says how to reach a person at Taskiem. Somebody charged twice, or who wants a card removed or a bill corrected, has nowhere to ask | `web/src/pages/Billing.tsx`; `engine/billing/job.go` | Yes (looked for one) |
| The days a business was paused are charged: a bill paid on day 20 covers the month from the day it was made, so 13 days without paying people or automatic work are paid for. Only when the whole month has passed does a new one start on the day of payment. Nothing says so before paying | `engine/billing/subscription.go:152` | Read only |
| With **Orders** off, the shop's public page still has **Chat with us**, which opens "is not taking chats in Taskiem right now." | `api/areas.go:361` (republishForChat) | Yes |
| In chat, the words of a part that is off (`stock rice`, `owed`) answer "Sorry, I did not understand that.", not that the part is off and who can turn it on | `api/chat_actions.go` | Yes |
| Set up Schools on What your business uses opens Secrets & settings at the top, and the Schools box must be looked for further down | `web/src/pages/Areas.tsx:113` | Yes |
| Pay people and **Payroll** stay in the menu under Money when Money and invoices is off | `web/src/App.tsx:620` | Yes |
| After the agent's code has run out the owner reads "No business is waiting for your agreement. Ask the agent to start again.", also when the message came from another number than the one the agent wrote. It does not say which of the two | `api/agents.go` (consentReplies) | Yes |

## Found while writing the Team pages

On 30 December 2026 the web and chat steps on the 12 Team pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures. 45 faults were fixed the same day and are not here: among them people added by email who could never sign in, forgotten shifts nobody could correct, a new role that took the place of an old one, tasks said by name that marked an order delivered, and a school that could not pay for its plan. **Tried** says which of the rest were seen.

### Money, hours or private records are at risk

| Problem | Where | Tried |
| --- | --- | --- |
| Change in the drawer, cash taken out during the shift, and cash paid for invoices and orders are not in the figure the cash counted is set against, and nothing on the form says so. (Counting from the last handover, not from midnight, was settled and fixed on 30 December 2026) | `api/chat_briefing.go` shiftSoldTx; `engine/stock/sales.go` ShiftTx | Read only |
| Removing somebody closes their page for good: their hours, usual pay and note can no longer be read by anybody, just when the last wages are worked out. The question before **Remove** now warns of it, but the page should stay readable for a while | `api/staff.go` (removeStaff); `api/staff_figures.go` (member check); `web/src/pages/Staff.tsx` | Yes |
| If yesterday's repeating task is still open, today's is added beside it, so a daily task nobody ticks piles up as many late ones | `api/staff_tasks.go:985` | Read only |
| After joining a second business the chat moves to it, so the next "in" clocks the person in there and not where they work today. The answer names the business, but nothing warns them | `api/chat_invites.go`; `api/staff_clock.go` | Yes |
| Adding a number that is already waiting sends the WhatsApp message again at once, however often: the 5 minutes hold only on **Send again** | `api/staff.go` (inviteStaff, staffInviteTx) | Yes |
| A number that is not a mobile (01 333 4444) is taken and shown as "Invitation sent", though nothing can arrive | `engine/whatsapp/mask.go:27`; `api/staff.go` | Yes |
| A task taken, done or sent back in chat leaves no line in the audit log; the same thing pressed on the web or the phone does | `api/staff_tasks.go:1150` waTaskPress, `:1298`, `:1357` (no `waAudit`) | Read only |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| Nobody is told when a person accepts or declines an invitation made by email. (For **Add staff** everybody who can add staff is told.) The owner must keep looking at Members | `api/auth.go:1043`; `api/invitations.go:93` | Yes for declining and accepting; the bell read in code |
| When an order is finished or an invoice is paid or cancelled, a task about it closes by itself. Neither the person doing it nor the giver is told, and a photo that was asked for is never sent | `api/staff_tasks.go:1011` | Yes for cancelled; done read only |
| When another manager reminds somebody, or gives the task to someone else, the message says the first giver did it ("Ada Obi reminds you", when Sam pressed it). The first giver is not told it was given to someone else or called off, and only the first giver hears that it is done | `api/staff_tasks.go:424` tellNewTask; `:830` passTask | Yes |
| A task given to somebody else keeps its old time and there is no way to change it. If it was already late, or its reminder has gone, the new person gets no reminder and the giver is not told again that it is late | `api/staff_tasks.go:830`; the `staff_notices` keys are per task | Read only for the reminder; time Yes |
| "A note for the next shift" does not reach the next shift if a cashier takes it. Only an owner, an admin, a shift manager and an operator get it, and it is kept nowhere but in that message | `api/chat_briefing.go:616` | Yes |
| When one cashier takes a role's task, the others are not told, and neither is the person who gave it | `api/staff_tasks.go:732` | Yes |
| The web and the phone take a day that has passed, and the task starts late with nobody told that it is late | `api/staff_tasks.go:196` check; `:287` | Yes on the web |
| Nobody is told when an invitation runs out. (A no is told now, and one that ran out stays on **Staff** for two weeks) | `api/chat_invites.go:352` (inviteAnswer) | Yes |
| An owner or admin who removes somebody is not told that repeating tasks of that person have stopped | `api/staff_tasks.go:931` | Read only |
| A shift that starts after 23:45 is never told late: 15 minutes later it is the next day | `api/staff_clock.go` (staffNowTx looks only at today's hours) | Read only |
| The message to a role does not say that a photo is wanted. The person learns it only after **I'll do it** | `api/staff_tasks.go:437` tellNewTask | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| Somebody who joins by accident, or has left the job, cannot leave the business: there is no way on the web, the phone or in chat | no route in `api/server.go` | Yes (looked for) |
| A member of staff has no way to leave a business: no button on the web, on the phone or in chat. Somebody who joined the wrong one must ask an owner or an admin | `api/roles.go` (revokeRole needs member.manage); `web/src/pages/You.tsx`; `mobile/lib/screens/you.dart` | Read only |
| Nobody can change their own name, or somebody else's, anywhere. A person who joined with no name stays "No name yet" until they are removed and added again | `api/server.go` (no route) | Yes: looked for |
| A shift can be corrected on the web only, and a day somebody never clocked in cannot be added: only a shift that is there can be put right | `web/src/pages/Staff.tsx` (CorrectShift); `mobile/lib/chat/team_pages.dart`; `api/staff_clock.go` (correctClock) | Yes |
| An invitation in Slack is not listed on **Staff**, and cannot be cancelled | `api/staff.go` (listStaff) | Read only |
| An admin has **Approvals** in the menu and on Home for the shop's orders, but typing `approvals` in chat answers "You can't open Approvals in Ada's Kitchen. Ask the owner." | `api/chat_office_find.go` (waNamed) | Read only |
| When somebody is removed from the business while on orders, those orders are not let go, as they are when they clock out | `api/staff.go` (leaveTx) | Read only |
| Somebody more than 3 hours late is no longer "Not in yet" anywhere. The phone then shows them as **Off**, "off today", as if they were not due. So it does before they are due | `api/staff_clock.go` (staffLateUntil); `mobile/lib/chat/team_pages.dart` (state) | The list: read; the phone: Read only |
| Taskiem's own answer to "how do I add staff" says type "add Kemi as cashier" with their number; typed as shown it answers `No data table matches "Kemi as cashier"` and never asks for the number. "add 0803... Kemi as my cashier" answers "There is no role called my_cashier" | `api/whatsapp_chat.go:1719`; `api/chat_invites.go:43` | Yes |
| Refusals on Staff show code words an admin cannot read: "you cannot grant approver: it carries approval.decide, which you do not hold". The same words, "grant", come when an admin tries to remove an approver | `api/roles.go:263,268` | Yes |
| **What they do** offers an admin roles they may not give (Approver, Gate), refused only at the end; and it offers **Gate** to a business that is not a school | `web/src/pages/Staff.tsx`; `mobile/lib/chat/team_pages.dart` | Yes on the web, phone read |
| "I'm at work", "clock me in" and "is Kemi at the shop" typed are not understood; said by voice they are | `api/chat_office_find.go:355` | Yes, typed |
| Where somebody clocked in shows on the web only; the phone does not have it | `mobile/lib/chat/team_pages.dart` | Read only |
| In the Taskiem chat on the web, only the newest message's buttons work, and only for 30 minutes. **Done**, **Can't**, **I'll do it** and **Remind** on earlier messages look the same but do nothing when pressed. Staff with no WhatsApp who get two tasks can press only the last one | `api/chat_history.go:1103`, `:1156`; `web/src/pages/TaskiemChat.tsx:1228` | Yes |
| On WhatsApp, outside 24 hours of the person's last message, a role's new task comes with no **I'll do it** button and no word of how to take it. `DONE` and the number is the only way in words, and that says it is finished | `api/staff_tasks.go:437`; template `taskiem_link_message` | Yes |
| On the phone, a shift manager or operator who has no task of their own finds no way to Tasks on **Today** (**Your team** shows only for those who manage members, or who have an open task). While **Chat tools** is off, the Tasks tool is not there either, so they cannot open Tasks to give one or follow one | `mobile/lib/chat/today_tab.dart:1012`; `mobile/lib/chat/taskiem.dart:1251` | Read only |
| Tapping **Can't** in chat sends the task back at once with "No reason given." It never asks why, says "Say why next time, so they know.", and a reason cannot be added after | `api/staff_tasks.go:1393` waTaskCant | Yes |
| A photo sent before `DONE` is not kept for the task. A cashier is told "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." | `api/whatsapp_chat.go:757` | Yes on WhatsApp |
| "Hand over the shift to Sam" in chat answers "To hand over to Sam, open the page and count the cash. Then choose them there." There is nobody to choose on the form, and Sam is not named to anyone | `api/chat_office_find.go:201`; `web/src/pages/ChatStaff.tsx:332` | Yes on Telegram |
| A cashier, a builder, an auditor and a viewer are given the handover link and the whole form with the day's sales. Only after counting and pressing **Hand over** are they told "handing a shift over is a shift manager's" | `api/chat_actions.go:268`; `api/chat_briefing.go:573` | Yes |
| "my tasks" does not say which tasks want a photo or who gave them, and the numbers move as tasks are finished, so `DONE 2` sent twice closes two different tasks | `api/staff_tasks.go:1267` waMyTasks | Yes |
| On the phone a task's photo can only be taken with the camera, never chosen from the gallery. With no camera the phone says "Choose a photo from your phone instead.", which it does not offer | `mobile/lib/chat/team_pages.dart:1305`; `mobile/lib/chat/pick_problem.dart` | Read only |
| Nobody can finish a task for somebody else: an owner who sees it done, or whose staff have no phone that day, can only call it off or give it to themself | `api/staff_tasks.go:203` mayDo | Yes |
| A task's words, person, time and photo cannot be changed once it is given; a repeating one can only be stopped | `api/staff_tasks.go`; no edit route | Yes |
| An owner or an operator who may hand over has no **Handover** tool, and `/handover` answers "Sorry, I did not understand that." They must find it under `menu`, **Sales** | `web/src/lib/tools.ts:593` | Yes |
| Audit log: there is no list of actions, no filter by person or day, and nothing older than the newest 200 entries can be opened except by **Export** | `web/src/pages/Audit.tsx:21`; `api/admin.go:530` | Yes |
| **New role** opens and takes a whole form on a plan without roles of your own. Only **Save** says "the Growing Business plan does not include custom roles; upgrade on the Billing page" | `web/src/pages/Members.tsx:148`; `api/server.go:1069` | Yes |
| An admin sees the × on roles they may not take (owner, approver, gate, a business role) and may tick a business role for a new member. Both end in a refusal in code words. Taking a role away says "you cannot grant owner: it carries approval.decide, which you do not hold" | `web/src/pages/Members.tsx`; `api/roles.go:248` | Yes |
| The Approvals page offers **Delegate** to people who may not delegate; it ends in a refusal | `web/src/pages/Approvals.tsx`; `api/server.go:1090` | Seen; the refusal by the server's answer |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| A photo over 10 MB on the web is refused with "add the photo (up to 10 MB)", as if none was sent; in chat with "The photo did not come through. Send it again.", which will fail again | `api/staff_tasks.go:745`; `:1434` | Yes |
| A reminder made with `@Ada call the landlord by 11:45pm` is answered "I will remind you call the landlord, by 23:45" | `api/staff_tasks.go:1732`; `wa.office.remind_set` | Yes |
| `@Tunde sweep the shop by 2` keeps "by 2" in the task's words and gives no time, without saying so | `api/staff_tasks.go` parseTaskWords | Yes |
| A task you give yourself on the web or the phone tells you at once that "Ada Obi asked you: …". In chat it does not | `api/staff_tasks.go:690` giveTask | Yes on the web |
| On the web, a minus sign in **Cash counted** is taken ("₦39,000 short") and refused only after **Hand over**; letters only make the button dead, with no word why | `web/src/pages/ChatStaff.tsx:349` | Yes |
| The answer in the web Taskiem chat to "hand over my shift" links to the chat itself, without opening the form. The link on WhatsApp opens it | `api/chat_office_find.go:199` | Yes |
| The **New role** form's limits, the audit log's action words and the roles' names in the list are code words (`order.handle`, `member.grant`, `shift_manager`) that a shop owner cannot read | `web/src/pages/Members.tsx`; `web/src/pages/Audit.tsx` | Yes |

## Found while writing the Desk pages

On 30 and 31 December 2026 the web and chat steps on the 15 Desk pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures. 45 faults were fixed and are not here: among them a rider's cash counted twice as money in, orders cancelled while a rider was carrying them, buyers told they would be refunded the whole price when they paid only a fee, buyers who paid on their own website and were asked to pay again, orders from other tools lost with nobody told, and riders on the web and phone who could not record cash. **Tried** says which of the rest were seen.

### Money or goods are at risk

| Problem | Where | Tried |
| --- | --- | --- |
| Profit gives the order, its money and what it earns to whoever pressed **Confirmed**, not to the sales person who holds it. When an owner or a manager confirms a sales person's order, the page says the owner "earned" the ₦500 of **All sales people**, counts it as a cost, and the sales person who holds the order earns nothing. The sales person's own line on the desk says the same. **The user must decide** who earns it | `engine/desk/profit.go:984` (who := answeredBy), `:767` | Yes |
| A change to what sales people earn rewrites the past: every old period is worked out with today's rule. A person paid last month by the old rule sees another figure for the same days. **The user must decide** | `engine/desk/profit.go:735` (one set of rules for all days) | Yes |
| Orders from other tools and from a file take nothing off the stock and nothing off what the rider holds, so on Profit their goods cost ₦0. (The page now warns that goods with no cost are in the sum) | `engine/storefront/outside.go:117` (lines carry no stock item); `engine/desk/profit.go` (no_cost) | Yes |
| Nothing takes back cash recorded for a rider, or a transfer counted for them. **Count this transfer** and **Record cash** act at one press, with no question | `web/src/pages/DeskAgents.tsx` (RiderMoney) | Yes |
| What riders are paid from the wallet shows as "Money out" but not as a cost, so the profit on the Money page is too high by what riders were paid | `web/src/pages/Money.tsx` ("costs ₦0" after a ₦2,000 payout) | Yes |
| Retiring a rider who still holds your stock makes the stock disappear from Agents with no warning ("They are offered no more deliveries, and keep the ones they made"). It stays off your shelf, so you cannot send or take it back; the only way is to add the rider again with the same number | `web/src/pages/StorefrontRiders.tsx:150`; `engine/riders/riders.go:613`; `api/desk_agents.go:116` (retired riders left out) | Yes |
| A count or stock taken back cannot be put right: a wrong count is recorded as a loss at once, with no question asked, and "more" is refused with "send the rest to them rather than count it in" | `engine/riderstock/riderstock.go:352`; `web/src/pages/DeskAgents.tsx:420` | Yes |
| Entering spending twice for one day replaces the first amount with no word, so a person who tops up an advert in the evening loses the morning's amount and the advert looks cheaper than it was | `engine/desk/profit.go:640` (ON CONFLICT DO UPDATE); `web/src/pages/DeskProfit.tsx:607` | Yes |
| The link that Profit gives for an advert or marketer to **Your home page** (`https://shop?src=word`) does not count the orders it brings. The buyer opens the shop, fills the bag and presses Checkout, and the word is dropped on the way to the order form. The order shows under "No source", so an advert that sells looks like it brought nothing. For most shops this is the only link offered. A link to the order form itself (`/a/order?src=word`) and to a page that sells one product keep the word | `engine/publicweb/storefront.go:331` (OrderHref has no src); `api/desk_profit.go:283` (deskLinksTx gives the home page); only `forms.go:555` and `oneproduct.go:202` read the word | Yes |
| A rider who uses Taskiem on the web or the phone app does not see the account number the customer was given for a transfer at the door, and has no **New number**. (**Cash received** and **Could not deliver** are there now) | `web/src/pages/RiderDeliveries.tsx`, `mobile/lib/chat/deliveries_tab.dart`; `api/link_deliveries.go` | Yes (web) |
| A rider is never told that stock was recorded as lost against them, by a count or when some did not arrive, nor how many they are now held to have | `api/desk_agents.go:244-320` | Yes |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| The buyer is told nothing when a delivery fails, or that it will be tried again on another day. (They are told now when the order closes) | `api/desk_work.go` DeskCouldNot | Yes |
| A sales person whose first failed delivery nobody answers: there is no time limit and no reminder. Managers are told at once only when nobody has the order; otherwise not until the second failure | `api/desk_work.go` DeskCouldNot; `engine/desk/desk.go` CloseStaleTx, GiveLeftTx (only new orders) | Read only |
| A sales person with no WhatsApp or Telegram linked is told of nothing: not a new order, not a failed delivery. Their screen has no bell, the notice written for them is refused to their session, and the phone app gives them no notifications. They must keep looking at the desk. | `api/desk.go:43` salesRoutes; `api/desk_work.go` deskTell, deskSend | Yes (no bell on the web); phone read only |
| Once one sales person clocks in, the others who never clock in are given no orders for the next 14 days, and nobody is told why. If all are out, new orders wait with nobody. | `engine/desk/desk.go` peopleSQL | Yes |
| Notices to managers (an order passed on, given on, or failed twice) come only in the bell. A manager who works on WhatsApp or Telegram never sees them. | `api/desk_work.go` deskTickTenant, DeskCouldNot | Yes |
| A rider is told nothing when their fee is paid by weekly pay, **Pay riders now** or **Confirm, pay the fee**, unless they have a linked business on Taskiem. Only a payment from **Pay** tells them in their chat | `engine/dispatch/confirm.go:146`; `engine/dispatch/payouts.go` | Yes (no message after a ₦2,000 payout) |
| When an order goes out a second time, after Could not deliver or after you took it back, the customer is not told it is on its way again, or who the new rider is: "on its way" is sent once for an order | `engine/dispatch/dispatch.go` (tellCustomer, key `step:on_the_way`) | Yes |
| Stock sent to a rider who is on no chat app tells them nothing, and the page says only "Sent. It is on the way until they say it arrived." They cannot say it: only the business can record it, and nothing tells the business so | `api/desk_agents.go:328`; `web/src/pages/DeskAgents.tsx:362` | Yes |
| "Not all the stock you sent arrived" reaches managers in the bell only. Nothing is sent to their WhatsApp or Telegram, so a manager who works in chat does not know (coverage `desk.md` row 133 said it did) | `api/desk_agents.go:431` (notices.AddTx, not alerts) | Yes |
| Taskiem sends the buyer nothing when an order comes in from another tool or a file, and the buyer has no page for the order. The first word from Taskiem is "Your order AD-… is confirmed", with a number that is not the shop's own; nothing on the desk shows the shop's own number for it either | `engine/storefront/outside.go:166`; `web/src/pages/Desk.tsx` | Yes |
| **Confirmed** says "Confirmed. The customer is told." even when nothing was sent. For an order to be paid after it is accepted, with no way to take the payment set up, the buyer heard nothing. | `web/src/pages/Desk.tsx:170`; `templates/library/ecommerce-order.json` (link) | Yes |
| A WooCommerce order cancelled on the website stays on the desk here, and somebody must cancel it by hand. (The bell tells them now) | `api/desk_inbound.go` | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| When **E-commerce** is off, a sales person's page still shows the lists, and one line: "E-commerce is not turned on for this business. An owner turns it on in Settings." Orders sent while it is off never reach the desk, even after it is on again. | `api/desk.go`; `engine/desk` | Yes for both (the order had to be accepted under Orders) |
| A buyer who really wants both orders cannot have both. Confirming one cancels the one marked **The same order again**, and no screen lets a manager say they are separate, though the server can (release). The buyer must order again. | `web/src/pages/Desk.tsx:234` (Let it through shows for blocked only); `engine/desk/desk.go` ReleaseTx | Yes |
| There is no way to take an order form off the desk. **Order forms** has **Use the order desk** and nothing to undo it, and the form's own page has no **Set up** while it has its steps. A business that stops calling buyers must turn all of E-commerce off, and then its orders are handled by nothing. **The user must decide** if a form can be taken off | `web/src/pages/Desk.tsx` DeskForms; `api/desk.go:449` | Yes |
| **The extra product** can be saved on a form that does not sell in packages, and the row then says "Offers an extra for ₦1,500", but buyers never see it: the tick box shows only on a form with packages. | `web/src/pages/DeskMore.tsx`; `engine/publicweb/forms.go:647` | Yes |
| **Not reached** can be pressed four times in a row in a few seconds. The fourth ends the order and tells the buyer you cannot take it, with no warning before it. | `engine/desk/desk.go` LaterTx; `web/src/pages/Desk.tsx` | Yes |
| A sales person cannot link WhatsApp or Telegram in the phone app; they must find the web page in a browser. | `mobile/lib/app/sales_desk.dart` | Read only |
| A person who is only a sales person gets the morning summary on WhatsApp or Telegram and cannot stop it: the switch is in **Settings**, **Notifications**, which they cannot open. | `web/src/App.tsx` (desk alone); `engine/moneydigest/moneydigest.go` BriefingRecipients | Read only |
| In chat, `add Bisi 0803 777 1201 as sales person` is refused: "There is no role called sales_person", though every screen calls the role Sales person. `as sales` works. | `api/chat_invites.go` | Yes |
| The Operator role has **Desk** in the menu, but no order is ever given to an operator: they are left out of the turns and out of **Give it to**. Their desk is always empty. | `engine/desk/desk.go` peopleSQL; `engine/access/access.go:206` | Yes |
| A rider who has not tapped the link shows **Free**, and can be chosen for an order, but cannot accept it: the offer always runs out. By turn they are never offered anything, and nothing on the order says why | `engine/dispatch/dispatch.go:690`; `web/src/pages/Dispatch.tsx` (ChooseRider) | Yes (chosen: he gets an SMS with the joining link only) |
| A business that rides for others but did not tick **I deliver for other businesses** in its Explore card has no **Availability** tool on the web, and the phone shows it **Orders** in place of the **Deliveries** tab. Nothing says why: a business added as a rider is not told to turn it on | `api/auth.go:731`; `mobile/lib/main.dart:901`; `web/src/lib/tools.ts:240` | Yes (web) |
| On the phone, Riders, Deliveries and Pay riders are on no tab or menu. They open only from the **Deliveries** tile of the morning summary, from **Add a rider** while giving an order to a rider, or from a spoken answer about riders. An owner with no order waiting and the summary put away cannot find them | `mobile/lib/main.dart:949`, `mobile/lib/chat/taskiem.dart:1483`, `mobile/lib/chat/order_pickers.dart:647` | Read only |
| Removing a payout still waiting for approval as **Mark not paid** is refused "the payout is still running and may yet pay; wait for it to finish, or stop its run first". An owner cannot tell what "stop its run" is: the way is to press **Reject** in Approvals | `engine/dispatch/payout.go`; `web/src/pages/Dispatch.tsx` | Yes |
| Weekly pay cannot be turned off on **Pay riders**; only the day and time can be changed | `web/src/pages/Dispatch.tsx` (PaySetupModal); `mobile/lib/chat/riders_page.dart` (_PaySetup) | Yes (web) |
| Turning on deliveries has no way back on the page: once on, the card is gone | `web/src/pages/Dispatch.tsx` (StorefrontDeliveries) | Read only |
| A rider with nothing on who sends `my deliveries` or `jobs` in WhatsApp is not told "you have no delivery now". They get "This chat sends you updates from Ada's Kitchen. Send STOP to stop the latest one." or "To chat with Ada's Kitchen, open …", or no answer. STOP would end their deliveries | `api/dispatch.go` (the rider's words answer only while a delivery is open) | Yes |
| When an order waits because a rider holds too little of the goods, sending them the rest and their "It arrived" does not offer the order to them. It goes on waiting until somebody presses **Offer to a free rider** on the order, and nothing says so | `engine/dispatch/dispatch.go:530`; `engine/riderstock/riderstock.go:177` | Yes |
| A code has no **Change**. Typing the same word again under **Add a code** replaces the old one at once, with no warning: its limit and last day are lost and a code that was off is on again | `web/src/pages/DeskMore.tsx:232`; `engine/desk/codes.go:62` (ON CONFLICT DO UPDATE) | Yes |
| The window that gives the link and the secret says "with the E-commerce guide, which says how an order is sent", with no link to it. An owner cannot find that guide from the app | `web/src/pages/DeskMore.tsx` (AddHook) | Yes |
| A source's name cannot be changed, and two long names that begin alike give one word: the second takes the place of the first with no warning | `engine/desk/profit.go:537-609` | Read only |
| A code with a limit is counted when the order is sent, not when it is delivered, so orders that nobody has called yet can use a code up. It comes back when they are cancelled, but the page says **Used up** meanwhile | `engine/storefront/discount.go:73`; `engine/desk/codes.go:45` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| When a buyer sent the same order twice and one is confirmed, they get "Your order AD-… is confirmed" and, in the same minute, "Sorry, we cannot take your order AD-…" for the other, with no word that it is the duplicate. | `engine/desk/desk.go` ClosePairTx; `templates/library/ecommerce-order.json` | Yes |
| A buyer paying a commitment fee reads "The rest, ₦9,500 of ₦10,500, is paid when it is ready." and, on the next line, "You pay the rest, ₦9,500, when it is delivered." The two do not agree. | `engine/publicweb/status.go:694` | Yes |
| **Add a member with the Sales person role**, shown when nobody works the desk, opens Secrets & settings, where nobody can be added. The right pages are Staff, and Members & keys. | `web/src/pages/Desk.tsx:421` (`/settings`) | Yes |
| The Desk on the phone does not refresh itself, unlike the web. A sales person who leaves it open sees no new order until they tap **Refresh**. | `mobile/lib/app/sales_desk.dart` | Read only |
| After **Block this number** on an order, the **Blocked numbers** list on the same page does not show the new entry until the page is loaded again. | `web/src/pages/Desk.tsx` DeskBlockedList | Yes |
| The blocked list cannot tell its entries apart. A number typed in shows only "Blocked by its number" and the time. The server takes a note, but the page has no box for one. | `web/src/pages/Desk.tsx` DeskBlockedList; `api/desk.go` blockDeskPhone | Yes |
| Blocking a number that is on the list already says "Blocked", and nothing new shows. | `engine/desk/desk.go` BlockHashTx | Yes |
| Turning **E-commerce** off lists the same workflow twice in the warning: "Orders from the desk (Give the order to a sales person)". | `engine/areas` Affected; `web/src/pages/Areas.tsx` | Yes |
| The row's button still says **Open and call** on an order put aside until another day. | `web/src/pages/Desk.tsx` | Yes |
| The approval of a riders' payout shows raw rows ("Accounts 1", "Riders 1", "NGN 2000") and does not say how much cash was taken off | `web/src/pages/Approvals.tsx` | Yes |
| A cashier and a shift manager see **Confirm, pay the fee** and **Paid in cash** on a delivered order; pressing either is refused with "You do not have access to this." | `web/src/pages/Dispatch.tsx` (OrderDelivery) | Yes |
| A cashier and a shift manager who open Riders see **Add a rider**, **Change**, **Send the link again**, **Retire** and **Pay riders**, all of which are refused only after pressing | `web/src/pages/StorefrontRiders.tsx` | Yes |
| A shift manager and a cashier see **How orders are offered** on the web's Deliveries page; it is refused only after they open it (the phone hides it) | `web/src/pages/Dispatch.tsx` (StorefrontDeliveries) | Yes (the button, and the server's 403) |
| An order the business marked paid in cash reads "Delivered, paid by transfer at the door" on its page | `web/src/lib/dispatch.ts` (delivery steps); `engine/dispatch/dispatch.go` | Yes |
| A buyer who uses a code never sees what it took off. The form still says "Total: ₦7,000" when they press **Send order**, and the order's page then says Subtotal ₦6,000, Delivery ₦1,000, Total ₦6,400, with no line for the code. The sum looks wrong to the buyer and to the sales person | `engine/publicweb/templates/shared/shop.html:208`; the order's page (`/o/`) | Yes |
| An order that was closed as "the same order again" is counted among the cancelled ones and lowers the confirmed and delivered rates, though the buyer took the goods | `engine/desk/profit.go:890` | Yes |
| When an order cannot go to a rider who is short of goods, the notice is titled "No rider took AD-… to Yaba", though no rider was asked | `engine/dispatch/dispatch.go:725` | Yes |
| After a file is refused, the red message stays on the page when the next file is brought in well: "3 orders brought in" shows together with "the file is not a CSV…" | `web/src/pages/DeskMore.tsx` (DeskInbound) | Yes |
| Orders with no name for their source show the plain words `file`, `plain` and `woocommerce` to the owner ("From plain"), in place of the name the owner gave the link ("My website form") | `api/desk_inbound.go:44-45`; `web/src/lib/desk.ts:193` | Yes |
| The card of a delivery in a rider's conversation shows **Delivered** at the door of an order that is not paid, and pressing it is refused with "take the payment first". The delivery's own page has **Cash received** | `mobile/lib/chat/order_view.dart`; `web/src/components/ChatToolForms.tsx` | Read only |

## Found while writing the Payroll pages

On 31 December 2026 the web and chat steps on the 15 Payroll pages were tried in demo businesses, joined to a stand-in for Payrolla. Phone steps, Telegram, Slack and the morning warnings were read in the code. 32 faults were fixed and are not here: among them a payroll that nobody was asked to approve again after it was sent back, a pay change that wiped the split and turned pension on, a wrong year prepared at once, a bonus given to the first person by mistake, an admin who could disconnect Payrolla with nobody told, and a sales person who could not see their own pay.

### Money can go wrong

| Problem | Where | Tried |
| --- | --- | --- |
| A payment the bank returned can't be sent again anywhere in Taskiem, and nothing on the page says what to do next. The person's line says only "Returned by the bank", and the payroll stays **Partly paid** for ever. The message about it also comes as "1 not paid", with nothing to press. | `api/payroll_payment.go`, `web/src/pages/PayrollRun.tsx`, `mobile/lib/chat/payroll_run.dart` | Yes |
| A deduction is taken off before tax, so an advance of ₦20,000 paid back takes less than ₦20,000 from the person's pay (₦18,600 with the stand-in Payrolla). The sheet does not say so | `web/src/pages/PayrollRun.tsx`, `mobile/lib/chat/payroll_run.dart` | Yes |
| The wallet warning on a payroll counts only that payroll. With others approved or locked and still to be paid from the same Payrolla wallet, each page can say there is enough. The morning warning adds them together. | `api/payroll_runs.go:424` | Read only |
| The chat promises "The bank's name for the account shows before you save" (and the card says "checked with the bank before you save"). When Taskiem can't look names up itself (no Taskiem wallet), the form shows the name only after the person is already added, and a first account is not held for approval. So a wrong account is seen only once it is live | `engine/lang/messages/en.json` payroll.staff.add_form; `web/src/pages/PayrollTeam.tsx` AddSheet | Yes |
| A business with more than 500 employees in Payrolla cannot link the rest: only the first 500 are read, and nothing on **Staff in Payrolla** says so | `api/payroll.go:336` (payrollaEmployees) | Read only |
| **Staff not in Payrolla** lists everybody not linked, also those who are already on the payroll. **Add to payroll** beside them invites a second entry, and is stopped only by the same phone number | `api/payroll_team.go` staff list; `web/src/pages/PayrollTeam.tsx:558` | Yes (Tunde, Sade, Dayo listed); double entry read only |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| Nobody is told when a payroll is approved in Taskiem, only when it is approved in Payrolla. Where one person approves and another is to lock it, the second hears nothing, and an approved payroll that is not locked pays nobody. No warning is sent as pay day comes near for a payroll that is still waiting for approval or not locked. | `api/payroll_runs_chat.go` (`payrollaRunHeard`), `api/payroll_payment_chat.go` (`payrollFundsFor`) | Yes (no message on approving); Read only (pay day) |
| When every payment of a payroll fails (**Failed**), nobody seems to be told: the messages after paying are only for "paid" and "partly paid". (**Pay the failed ones again** is offered now) | `api/payroll_payment_chat.go` | Read only |
| The reason typed when a new salary account is rejected is not shown to the employee, or to whoever asked in Taskiem. The employee is told "Ask your employer why." | `api/payroll_team_heard.go` | Read only |
| When none of the approvers has linked their Payrolla account in Taskiem, nobody is told in Taskiem that an account change waits | `api/payroll_team_heard.go:134` | Read only |
| When an approver is unlinked by the owner, that person is not told. They find out when they next try to approve | `api/payroll_connect.go` (payrollApproverUnlink) | Yes |
| **Disconnect** on Payroll settings always forces it, so automations of the business that use Payrolla stop with no warning, where **Connections** warns | `web/src/pages/PayrollSettings.tsx:177` (`?force=true`) | Read only |

### A page or an answer says something wrong, or leaves you stuck

| Problem | Where | Tried |
| --- | --- | --- |
| **Link my Payrolla account** is offered beside every free person in Payrolla's list, not only the one who looks like you. One who cannot approve (an Admin) can be linked: it works, says nothing, and then the person can approve nothing in Taskiem and must unlink to put it right | `web/src/pages/PayrollSettings.tsx:300` (mayLink); `api/payroll_connect.go:473` | Yes |
| Somebody whose role has only "Prepare payroll" is shown **Payroll settings** at the bottom of Payroll on the web, but it answers "You do not have access to this." They can still get the setup by typing `payroll settings` | `api/server.go:1091`; `web/src/pages/Payroll.tsx` (the rows); `web/src/pages/PayrollSettings.tsx` | Yes |
| Tax and pension says "Payroll isn't connected right now. The owner has been told." to staff of a business that never connected Payrolla: nobody was told anything | `web/src/pages/PayrollSchedules.tsx:38`; `api/payroll_reports.go` | Yes (state made by SQL) |
| Payrolla's first refusal, for a business connected in one step, says "Payrolla no longer accepts the key: make a new one in Payrolla, Settings → Connected apps, and reconnect it in Taskiem." There is no key to make. Opened again, the page says it is not connected | `api/payroll.go` (the refused-key words) | Yes |
| On the phone, Payrolla cannot be disconnected at all, and nothing says it is done on the web | `mobile/lib/chat/payroll_settings.dart` | Read only |
| Payroll settings has no **Disconnect Payrolla** when Payrolla was connected with a key, or when the connection has ended: only **Reconnect Payrolla**. The owner must know to go to Build, Connections | `web/src/pages/PayrollSettings.tsx:112` (ConnectionSection) | Yes |
| Somebody with no passkey who presses **Show PINs** reads "you have no passkey; add one under Account", with no button to it | `web/src/pages/PayrollSchedules.tsx`; `web/src/lib/` (stepUpAssert) | Yes |
| Somebody who may see payroll but is not the owner gets a **Connect Payrolla** button on the Payroll page (web and phone), which leads only to "Ask the owner to connect Payrolla." | `web/src/pages/Payroll.tsx:84`; `mobile/lib/chat/payroll_page.dart:267` | Read only |
| After connecting, or after saying no in Payrolla, the notice stays on Payroll settings each time the page is reloaded, because the address keeps it | `web/src/pages/PayrollSettings.tsx` (`linked`, `error` in the address) | Read only |
| Payroll settings does not say **Test** for a practice Payrolla that was connected with a key; only the Payroll page does | `web/src/pages/PayrollSettings.tsx:140` (state key) | Read only |
| Somebody with no payroll right who types `payroll settings` in the Taskiem chat reads "Sorry, I did not understand that." instead of being told it is not theirs to see | `api/payroll_reports_chat.go` | Yes |
| When only the setup fails to load, Payroll settings says "Payrolla didn't take that. Try again in a minute.", words for something the person sent, though they only opened a page | `api/payroll_connect.go` (payrollaSays) | Yes |
| On the web, **Staff in Payrolla** never says that employees in Payrolla are linked to nobody, or how many staff are linked; the phone does | `web/src/pages/Payroll.tsx` (staff page) | Yes |
| `pension schedule for blah` in chat answers "Say which month, for example: prepare december payroll", the words of another task. `tax and pension`, the page's own name, is not understood at all | `api/payroll_reports_chat.go` | Yes |
| **Show PINs** is offered, and asks for a passkey, when nobody in the pension schedule has a PIN on file. After it the page looks the same | `web/src/pages/PayrollSchedules.tsx` (reveal) | Yes |
| The web's **Tax and pension** never adds up what is still to pay; the phone does | `web/src/pages/PayrollSchedules.tsx` | Yes |
| **Reject** opens its sheet and takes the whole note before saying "Link your Payrolla account first". | `web/src/pages/PayrollRun.tsx` | Yes |
| Once an owner takes payroll away from somebody, the web tells them "An owner can give it to you, under Team". The menu has **Members & keys** and **Staff** under Team, and neither is named. | `web/src/pages/Payroll.tsx` | Yes |
| Whoever asked for a new salary account with only payroll.prepare cannot take it back, and an employee cannot withdraw their own from My pay | `api/payroll_team.go` (reject needs payroll.approve); `web/src/pages/PayrollTeam.tsx` | Yes (no button for either) |
| A role with only payroll.approve is shown **Team** at the bottom of Payroll on the web, but the page says "You do not have access to this". In chat the same person gets everybody's names from "payroll team", with a link that does not open | `web/src/pages/Payroll.tsx`; `api/chat_office_find.go:70`, `:1189`; `api/payroll_team.go` | Yes |
| A monthly pay over ₦100,000,000 is refused with "Give their monthly pay.", as if nothing was typed | `api/payroll_team.go` teamPayIn.clean | Yes |
| Monthly pay on the payroll forms does not take "80k" ("Give their monthly pay."), though Pay people and the chat do | `web/src/lib/payrollteam.ts` addBody | Yes |
| A first or last name, the basic, housing and transport parts and the pension choice can be changed on the web but not on the phone, and the phone does not say so | `mobile/lib/chat/payroll_team.dart` PayrollChangeSheet | Read only |
| The phone's staff page has no **Add to payroll**; the web's has | `mobile/lib/chat/team_pages.dart:923` | Read only |
| WhatsApp and web chat do not understand "my pay" alone, though the menu item is called My pay; only "open my pay" works | `api/chat_office_find.go:71` | Yes |
| Somebody whose only role is the gate role cannot see My pay anywhere: the gate's phone is shared by whoever is at the gate, so their pay is kept off it on purpose. They need another way to see it. **The user must decide** | `api/desk.go` (ownPayAllowed), `api/schools.go` (gateAllowed) | Yes |

## Found while writing the Voice pages

On 30 and 31 December 2026 the web and chat steps on the 12 Voice pages were tried in demo businesses, with a stand-in for the speech company. Phone steps were read in the code and in the app's test pictures. **Tried** says which. The worst were put right first and are not listed.

### Money, a private word or a recording is not where it should be

| Problem | Where | Tried |
| --- | --- | --- |
| **Money, needs a decision.** Cash that is short cannot be written down as what it was. Taskiem now refuses to record the full amount after "short" and the business is told, but an order is either paid or not: the ₦9,000 the rider holds is on nobody's record until the business records the order as paid, and then it is all of it. | `engine/dispatch/dispatch.go` (Cash), `engine/storefront` | Yes |
| A PIN said in a voice note in the Taskiem chat itself is left out of the words, but the recording stays on that note until its keeping time. (In Voice, and on WhatsApp and Telegram, the recording is deleted or never kept.) | `api/whatsapp_voice.go`, `api/chat_voice_note.go` | Read only |
| Say "Femi paid me 1,000 cash" and the customer gets an SMS receipt at once ("Ada's Kitchen: We received N1,000 for invoice INV-0004…"). Undo sends a second SMS ("Receipt RCT-2026-0002 was voided: the payment was undone."). The first-time note now warns of it. A name or an amount heard wrong reaches the wrong customer before anybody can look. | `api/voice_commands.go` (owe.paid is done at once), `web/src/voice.tsx` VoiceIntro, `mobile/lib/voice/voice_mic.dart` showVoiceIntro | Yes |
| A school payment said by voice is recorded at once with a receipt ("Cash ₦5,000 from Tunde Bello (JSS 1 A) recorded… Receipt RCT-2026T1-0003.") and has no Undo at all. The first-time note now says so. | `api/voice_undo.go` | Yes |
| With voice off, the settings page shows **Answer their own questions at once** as off ("Off while voice is off for the business") and it cannot be moved, but a customer who types "where is my order" on WhatsApp is still answered at once. An owner who thinks it is off is wrong, and must turn voice on to turn it off. | `api/voice_customers.go:424` (`set.on` is not looked at), `mobile/lib/voice/voice_customers.dart:693`, `web/src/pages/Voice.tsx` | Yes |
| On WhatsApp the question about cash has no **Type it** or other amount, only "all of it" and the amount said as short. | `api/voice_riders.go` (`riderWords`) | Yes |

### Something said is lost, or nobody is told

| Problem | Where | Tried |
| --- | --- | --- |
| Goods from a saved supplier lose the supplier: "received 3 bags of onions from Mama Risi at 30,000" says "I did not follow "Mama Risi"", then only adds to the stock. "what am I owing Mama Risi" then answers "You owe Mama Risi nothing that I know of." With "for 90,000" in place of "at 30,000" it offers a new product called "onions from Mama Risi". | the goods words, `api/voice_commands.go` | Yes |
| A voice note saying "note …" in the Taskiem chat on the web is not kept as a note. "note the plate supplier go come on Saturday" was answered "About Suppliers. What would you like to do?". The microphone keeps the same words | `api/whatsapp_voice.go`, `api/chat_voice_note.go` | Yes |
| "Tell someone to call the caterer" asks "Who is it for?"; the answer "Sam" is then kept as a note, "@Sam call the caterer", and no task is made | `api/voice_ask.go` (the answer is joined to the words) | Yes, before the fixes |
| "Coke remain 30 bottles" and "Kemi's order is on the way" are quietly kept as notes. Nothing asks whether to count the stock or move the order. | `api/voice_everyday.go` | Yes |
| An order said in a voice note in the Taskiem app ("I want 2 jollof rice, I will pick it up") makes no card for staff, though the same words on WhatsApp do. The settings page says "An order or a promise to pay waits for your tap", and does not say that this is only on WhatsApp. The customer sees "Not a question about your orders or invoices". | `api/voice_customers.go:1251` (`doorVoice` reads no order) | Yes |
| An order and a question in one voice note: "is my order ready? I want 2 jollof rice" is answered about the old order and no order card is made (with no AI reader here), so the new order can be missed. | `api/voice_customers.go:478` | Yes |
| "Emeka is not picking his phone", "the customer refused it" and "could not deliver, customer has no money" are kept as notes or not understood. A rider cannot say that a delivery failed. | `api/voice_riders.go:109` | Yes |
| "AD-T7HDWF delivered, ₦10,500 cash recorded · Tola told", but no "is delivered" message went to Tola's number. She had had five messages that day for two orders. Two other customers got theirs. The rider and the business are told that she was told. | `engine/dispatch/dispatch.go:1644` (a refused message is only written in the log) | Yes; the reason is read only |
| A rider on WhatsApp may send about 10 voice notes, then one every 30 seconds. After that each is answered "You have sent several voice notes just now. Please type your message.", and the step said is lost. A rider with three deliveries can reach it. | `api/voice_riders.go:1150` | Yes |
| The business's order shows the whole of what was read again after an answer: "delivered tola's, ad-t7hdwf AD-T7HDWF collected 9000 short", which the rider never said. | `api/voice_riders.go` (`voiceRiderAnswered`) | Yes |
| A parent who asked in the school's WhatsApp chat is told of their recorded promise by SMS, not in the chat, and with the admission number in place of the child's name. | `engine/schools` (`PlanDecidedAfter`) | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| A first debt said for a new customer can never be finished with the buttons. "Chidi Okafor owes 20,000": press Someone new, it asks how long customers get to pay; press 14 days, and it answers "That is not a phone number I can use" and asks who Chidi is again, round and round (a business that has not yet set how long customers get to pay) | `api/voice_ask.go` voiceAnswer (the pay-time answer is given to the phone question) | Yes |
| "invoice Femi 2 cakes at 5,000 and delivery 1,500", with Femi new, asks "How much?" though both amounts were said. What Taskiem lacks is Femi's phone number, and only the smaller words say so. | `api/voice_ask.go` | Yes |
| "run Orders", with an automation called Orders, answers about another one: "Orders from the desk needs inputs that cannot be entered here yet." | `api/chat_office_find.go` | Yes |
| Two customers called Kunle: "accept Kunle's order" asks "Which order do you mean?" with four answers that read "AD-78HN2Q · Kunle · 1 × Parfait", "AD-SU94NK · Kunle · 1 × Parfait"… Nothing tells them apart: no family name, time or amount. | `api/voice_named.go` | Yes |
| "remove 2 crates of coke" is not understood, typed or said ("used", "lost" and "spoilt" are). Nothing is changed. | `api/stock_words.go` | Yes |
| A payment's amount cannot be changed by voice ("no, 2,400"). It now says so and what to do. Whether a new payment should take the old one's place needs a decision. | `api/voice_follow.go` | Yes |
| "give Bayo 5k", "send 15 hundred to Mum" and "did I send 5k to Bayo?" are not understood. | the payment words | Yes |
| The bank offered for an account number can be one the wallet does not pay to: "Signature Bank" was the only likely bank for 0123456783, and choosing it is answered "your Taskiem wallet does not pay to Signature Bank by that name: choose the bank from its list." | `api/pay_ask.go` (`payLikelyBanks`) | Yes, with the demo's short list of banks |
| On WhatsApp and Telegram a question shows two answers at most, and nothing says there are more: airtime shows ₦100 and ₦200, of five amounts. | `api/voice_chat.go` (`voiceChatWordsOf`) | Yes |
| "pay Bayo 5k and Mum 2k" is asked "Who is bayo?", though Bayo is saved. Two whole sentences ("send 5k to Bayo and send 2k to Chidi") work. | the payment words | Yes |
| "transfer 5000 to Bayo's account" asks "Who is Bayo's account?", though Bayo is saved. | the payment words | Yes |
| "Which DStv bouquet?" answered in words ("compact") is refused: "tap one of the choices". WhatsApp tells people to answer in words or a voice note, and shows only two of the bouquets. | `api/voice_commands.go` (`voiceAnswer`) | Yes, from the app; WhatsApp's words seen for other questions |
| A rider's question that was never answered ("Which one did you deliver?") stays on top of Deliveries and of every single delivery, also for orders delivered since. After an hour of work there were seven. | `web/src/pages/RiderDeliveries.tsx`, `mobile/lib/chat/deliveries_tab.dart:263` | Yes on the web |
| On Telegram "Which one did you pick up?" lists the deliveries with no buttons and does not say how to answer. The rider must say or type the whole thing again with the number. | `api/voice_riders_buttons.go:109` | Yes |
| After accepting, a rider on WhatsApp can say "I can't take it" and give the delivery back. The same words in the app are refused with "Not now: the offer for AD-8XT9GF has passed", which is not the reason, and nothing says to call the business. | `api/voice_riders.go`, `engine/dispatch/linked.go` | Yes |
| Questions in people's own words miss and give a menu: "what is low in stock", "who is free among my riders", "what did you record last". | the everyday words, `api/voice_everyday.go` | Yes |
| "open voice" on WhatsApp replies "Here is Voice." with no link or button. | the chat's reply for a voice "open" | Yes |
| **Change it** on a school reminder looks as if it changes the message, but opens the words that were said ("remind the Ezes"). The message itself can't be changed. Putting "remind Ebube Eze" there, a child on the roll, gave "Nobody owes in Ebube Eze, so there's no one to remind.", with the held reminder gone. | `web/src/pages/Voice.tsx` (reminder), `mobile/lib/voice/voice_school.dart` | Yes (web); read (phone) |
| An invoice's "Notes about …" link shows only for some customers (a linked business; not for an ordinary customer or a debt), and it says "Notes about the customer" with no name | `web/src/pages/Invoices.tsx:1826`; `mobile/lib/chat/invoices_page.dart:919` | Yes (web) |
| The phone does not offer About or Join on something kept with nothing to do; the web does | `mobile/lib/voice/voice_command.dart` | Read only |
| A business with no wallet that says "buy 500 MTN airtime …" is told "Airtime and data aren't available on Taskiem yet: nothing was bought." It is available, once they turn on Receive money with Taskiem. | `api/bills_buy.go:901` | Yes |
| On the web's payment box, the button says only **Pay ₦700**; a person with no passkey and no PIN learns it after pressing: "Paying needs a passkey: add one under Account first." | `web/src/pages/VoicePay.tsx` | Yes |
| **Change** is on a purchase (airtime, light) on the phone but not on the web. On the phone it opens an empty form: the number and amount heard are not carried over. | `web/src/pages/VoicePay.tsx:263`, `mobile/lib/voice/voice_pay.dart:396` | Web yes, phone read only |
| A customer who types `DELETE` with no voice note kept gets no answer; the word goes to the business as a message. | `api/voice_customers.go:1448` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| "open orders" by voice shows a big figure ₦9,500: the first order's price, taken from the list, not a total. A person may read it as all the open orders. | `api/voice_v2.go` voiceAnswerFrom | Yes |
| A sale said by voice links to the whole Stock page under **See what it recorded**, not to that sale. | `web/src/pages/Voice.tsx` | Yes |
| A run is asked about as a message: the web's title is **Message to check**, with "Send this?" and "Will be made when you send" over **Run** and "Nothing runs until you tap Run." It also says "Reply yes to start it or cancel." and "in prod". The phone has the title **Run to check**. | `web/src/pages/Voice.tsx`, the line in `api/automation_words.go` | Yes |
| After **Send** on "remind everyone who owes me", saying it again the next minute offers the same people again and does not say they were just reminded. | the debtors' reminder words | Yes (offered; not sent a second time) |
| Refusals typed in chat about tables and products still show words from inside the program: "it takes table.edit", "needs table.edit". Those met by voice for stock and debts are reworded. | `engine/lang/messages/en.json` (`wa.tables.*`, `wa.shop.*`) | Read only |
| The switch Remind me in the evening is worded for one person ("me") but turns the reminder on or off for everybody in the business | `web/src/pages/Voice.tsx` voice settings; `mobile/lib/voice/voice_settings.dart` | Read only |
| Names I listen for shows staff first names to a cashier as none, only riders, with a count that is not the business's (3 of 8), so it does not show what is really sent | `api/voice_v2.go` voiceNames | Yes |
| Voice settings says "Use your voice … for everyone in the business", but a sales person who works only the order desk has no microphone and no Voice page | `web/src/pages/Voice.tsx` voice settings; `api/areas.go` | Yes |
| Languages says of Pidgin "Beta: more waits for you to check", but a sale said in Pidgin is recorded at once like English | `web/src/pages/Voice.tsx` languages page; `mobile/lib/voice/voice_settings.dart:622` | Yes |
| A sale said in Yoruba, Hausa or Igbo with "moi moi" is read right, then asks "I took that as “sold 2 moi for ₦3,000 cash”. I don't know the word “moi”." over the right item, which makes a person doubt it | `api/voice_tongues.go`; `engine/understanding/tongues` | Yes |
| Somebody who may not see customers (a viewer) is offered Join it, A customer, and only told "Nothing found." for everyone, not that their role cannot | `web/src/pages/Voice.tsx:1412` JoinModal | Yes |
| Typing by voice: "full stop new line please…" said without a pause writes the words "New line please…". The hint under the box says only to say “new line”, not to pause | `engine/voice/marks.go`; hint in `web/src/voiceType.tsx` | Yes (with words given by the demo, not a real voice) |
| What is made from a note by typing says "The recording is no longer kept.", though it never had one and the note's own recording is still there | `web/src/pages/Voice.tsx` player | Yes |
| A weekday said together with a date ("remind me on Friday 1 January to…") still gives a reminder with the date left inside its words | the chat's reader of reminders | Yes, before the fixes |
| Voice off, said in chat to an owner: "Turn it on in Settings › Voice, on the web". The phone has it now too: Settings, Voice, Talking to Taskiem | `api/voice_commands.go` voiceOffFor | Read only |
| After **Nothing to do** cancels a payment said, its voice note still reads "Ready to pay ₦1,100 to Bayo" under What I did. | `web/src/pages/Voice.tsx`, `mobile/lib/voice/voice_command.dart` | Yes on the web |
| The rider sees two numbers for one delivery: AD-GXHMD7-D on the web's pages, AD-GXHMD7 in what Taskiem answers. | `engine/links/deliveries.go:129` | Yes |
| The line under an answered voice note repeats the whole answer, with the customer's private tracking link in full, though the answer is the next message in the chat. | `web/src/lib/customervoice.ts:149` | Yes |
| Asking staff to choose a shop is worded in two ways: **Pick up from** on the web, "Where will they pick it up?" on the phone. The coverage row said the phone has no such choice; it has. | `mobile/lib/chat/customer.dart:1211` | Read only |
| Deleting a recording is worded in two ways: "Delete this recording?" and **Delete the recording** on the web, "Delete the recording?" and **Delete recording** on the phone. | `web/src/lib/customervoice.ts:222`, `mobile/lib/chat/customer.dart:1099` | Read only |

## Found while writing the People pages

On 30 and 31 December 2026 the web steps on the 14 People pages were tried in demo accounts. Phone steps were read in the code and in the app's test pictures. **Tried** says which. The worst were put right first and are not listed.

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| People who have each other's number still cannot find each other by it: **Who can find me by my number** starts as **My contacts**, which means people the other person already added on Taskiem. The words are now true and say to ask for the link; whether the setting should start as something else is a decision. | `engine/people/people.go` Defaults | Yes on the web; phone read only |
| A person whose only role is **Sales person** (or the gate) and who signs in with an email cannot get to **You** at all, so cannot chat with people, although it is their own account. The desk has no switch, and the server answers "a sales person sees the order desk only". Signing in with a phone number works. | `api/desk.go` confined; `web/src/App.tsx:457`; `mobile/lib/main.dart:913` | Yes on the web; phone read only |
| **From your contacts** asks for all a person's numbers, then finds nobody for the same reason: it needs both **Find me from contacts** and **Who can find me by my number**, and the second starts closed. The words now say why. | SQL function `taskiem_people_match`; `mobile/lib/chat/people_contacts.dart` | Read only |
| **Contact info** for somebody you chat with but did not add has no way to add them, on web or phone. The server has none: `POST /v1/me/contacts` needs an `add_token` that only a search by number, a link or contact matching gives, and **Accept** is the only thing that adds a chat partner. It could send an `add_token` with an accepted chat; that is a new way to add, so it was left. | `api/people.go` addContact; `web/src/pages/PeopleChat.tsx` InfoSheet; `mobile/lib/chat/people_chat.dart` PersonInfoScreen | Web yes, phone read only |
| After **Clear chat** (**Delete this group** on the phone) the group leaves your chats, and no list shows it until somebody writes. An admin who clears it cannot be the first to write, or reach **Group info**, unless they still have its link or address. Hiding is meant (`docs/spec/people-chatting.md`, `TestGroupsHistoryLeaveAndRemove`), so only the words were mended: both questions now say it, and to archive the group instead. Needs a decision: keep a cleared group in the list, or list it somewhere | `api/people_groups.go` (deleteGroupForMe); `web/src/lib/groups.ts` CLEAR_GROUP_WORDS; `mobile/lib/chat/group_info.dart` (deleteGroupFlow) | Yes on the web, before the new words |
| After you block a member in **Group info** on the web, nothing beside them says so: the row still offers **Block**, and no **Unblock**. You must look in **Blocked people** | `web/src/pages/Groups.tsx` (MemberRow) | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| A share marked **Paid** and then set back to **Not paid yet** does not say who set it back: nothing is kept of it. In a group, a member sees "Marked paid by someone else", not the name: the server sends only `paid_by_me`. | `api/people_cards.go` splitPaidTx; `api/people_group_messages.go:268` | Read only |
| With a device's preview turned off, the new notifications (added, let in, someone waiting) read as a new message in a group, which they are not | the push's preview-off words for kind `group` | Read only |

## Found while writing the You pages

On 31 December 2026 the web and chat steps on the 24 You pages were tried in demo accounts, with stand-ins for the banks. Phone steps were read in the code and in the app's test pictures. **Tried** says which. The worst were put right first and are not listed.

### Money, a private word or a check is not where it should be

| Problem | Where | Tried |
| --- | --- | --- |
| Removing a PIN, or a phone that pays by fingerprint, asks for no proof and tells nobody. Anybody holding the open phone or computer can do it. | `api/whatsapp_pin.go` (removeWhatsAppPin); `api/fingerprint_me.go` (removeMeFingerprint) | PIN on the web yes, the rest read only |
| **Privacy.** Opening **Discover** on the phone asks for the person's location before Taskiem says why. The iPhone's own question now names Discover; Android's says nothing | `mobile/lib/chat/market.dart` (MarketPlace), `mobile/lib/chat/discover.dart` (`_loadHome`) | Read only |
| The notice that somebody asked for a copy of your data goes only to a device with notifications on and to a checked email. A person with neither, which is most who signed up by phone, is told nothing | `api/data_copy.go:131-137` | Yes: as Kemi, nothing was sent |
| **Businesses that have your number** counts only orders and chats in the app. A business that has your number from WhatsApp or an invoice is not there, and the page does not say so | `api/person_account.go:886-912` | Read only |
| After the erasure, **Privacy** still says "1 business has your number" and names the business | `api/person_account.go:908` (counts any chat) | Yes |
| A share card paid from the wallet says "Marked paid by you", not that Taskiem saw the money. Either of them can press **Not paid yet** on it | `web/src/pages/PeopleChat.tsx` (split card), `api/you_pays.go` (settleYouShare) | Yes |
| A first chat opened from a business's card that a friend shared, or from a link to `/you/chats/new?business=…`, still starts at once with no question. Only Discover asks | `web/src/pages/PersonChats.tsx`, `mobile/lib/chat/people_cards.dart` | Read only |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| A person whose details a business erased gets no message about it (the chat now says so when it is opened), and their order disappears from **Orders** on You, also one the business has not finished | `api/admin.go:619` (erase), `web/src/pages/YouOrders.tsx` | Yes: AD-6XNRDF, not yet accepted |
| "Your own WhatsApp number is switched off" does not say why, although staff must write a reason. Every other message of this kind says why | `api/ops_channels.go:215` | Read only |
| Under the box the web says "Notifications are blocked in this browser, so we'll text you when they answer." That text is not always sent: only for a staff answer, at most once an hour, and only while the business has texts left | `web/src/pages/PersonChats.tsx` (TellMe) | Read only |

### Needs your decision

| Problem | Where | Tried |
| --- | --- | --- |
| **Needs a decision.** A person with no business cannot add a passkey or an email on **You**. So a payment to a saved account that changed since it was last paid can never be confirmed: only a passkey can, and they have none. The phone now says so. | `api/payments.go` (changed account); `web/src/pages/You.tsx`; `mobile/lib/screens/you.dart` | Read only |
| **Needs a decision.** When the bank refuses to open a wallet because the BVN has another name, the person must ask Taskiem's support to correct their name: nobody can change their own name anywhere. A person whose name was typed short or wrong at sign-up cannot open a wallet until support does it. | `api/you_wallet.go` (openYouWallet, wallet name refusals); `web/src/pages/You.tsx:394` (the name has no button); `mobile/lib/screens/you.dart` (no way to change it) | Read only (the stand-in bank refuses nobody; the missing button was seen) |
| "We found 1 order made with your number … Is it yours?" has only a yes. Somebody who got a second-hand number has no "Not mine", and the question stays on Orders for good. Not mended: remembering "Not mine" needs a new place in the database | `web/src/pages/YouOrders.tsx`, `mobile/lib/chat/your_orders.dart` | Yes (web); phone read only |
| After a business erases somebody, their chat in Taskiem stays closed for good, on purpose (`docs/spec/taskiem-for-everyone.md`, An erased customer). Starting them afresh is not a small change: orders, ratings and sales are tied to the person, not only to the chat. Both sides are now told the truth | `api/customer_app.go` (appThreadTx), `api/customer_door_review_test.go` | Yes (test) |
| A business or workflows started by mistake cannot be taken away. It then stops its owner from deleting their account | `api/start.go`, `api/person_account.go` | Read only |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| You shows no list of the phones and computers signed in. A person with no business who loses one phone can only type *sign out everywhere* in the Taskiem chat on You, which signs out all of them. | `web/src/pages/You.tsx`; `mobile/lib/screens/you.dart` | Yes |
| Filling Your bank account from a saved account needs a passkey: "Add a passkey to use a saved account here." A person with no business cannot add one, so the button never works for them. It fills the bank and leaves the number empty. | `web/src/pages/SavedFill.tsx:98` | Yes |
| A person with no business cannot change the bank or number of an account they saved: "Add a passkey first: changing a saved account, or seeing its number in full, needs one." They cannot add a passkey on You, so they must remove it and save it again. | `api/saved.go:1080`; `web/src/pages/You.tsx` | Yes |
| On the phone, You has no list of payments sent. A payment can be opened again only from its line in the Taskiem chat on You, and the notice that it ended opens the Wallet, not the payment. The web has the list, on **Send money**, but `menu` in the chat on You does not offer **Your payments** as a business's does. | `api/you_money_push.go:455` (Link "/you/wallet"); `mobile/lib/chat/payments_page.dart`; chat menu on You | Web yes, phone read only |
| On the phone, Your bank account has no button to fill it from a saved account where the bank names accounts (everywhere the wallet works). The web has it. The person must type their own saved account again. | `mobile/lib/chat/people_cards.dart` (the button is only on the typed bank, `!_byBank`) | Read only |
| The likely banks for a Taskiem wallet's own number (88...) do not include Wema Bank, where it is. A person paying a friend's Taskiem wallet must know to press **All banks**. Left: nothing in Taskiem says in one place that 88... numbers are Wema's. | `api/payments_banks.go`; seen for 8803920002 (offered Access Bank only) | Yes |
| A booking made in the chat can be moved or cancelled only from the link in the message "Booked: …". The booking's card and its page under Orders on You have no way to change or cancel it, and before the business accepts there is no link at all | `web/src/pages/YouOrders.tsx` YouOrder, `mobile/lib/chat/your_orders.dart` | Yes (web); phone read only |
| The limit on a business's tools (3, then one every 20 minutes) is said only after the form is filled in and yes is pressed, and not how long to wait | `api/tools_customers_door.go` doorToolConfirm | Yes |
| A customer tells a business the 8-character reference of a tool's answer, but the business cannot search for it: it has to open the run and read the end of its number. Activity's box finds only an order or payment reference | `web/src/pages/Runs.tsx`, `api/runs.go` listRuns | Read only |
| An order whose people each pay their own share says to pay "from the basket in your chat or group", with no link to that basket | `api/person_orders.go` payHowShares, `web/src/pages/YouOrders.tsx`, `mobile/lib/chat/your_orders.dart` | Read only |
| When the business has no way to be paid in the app, **Pay for the order** in the basket still opens a page. The page says the business "will send you a way to pay here, or contact you about paying" | `api/people_baskets_place.go` (payBasketShare), the order's page | Yes: AD-G6YUC9 |
| After a person reports a business in Discover, its products and services disappear for them for good, also if the moderators find nothing wrong. A product somebody shares with them then says "This business is not in Discover any more.", though the business still shows in the same Discover. Nothing tells them why | `api/discover_item.go` (discoverLookFail), `engine/db/migrations/01493_discover_item_page.sql` (p_reporter, no end) | Yes (server's answers), phone read |
| On the phone, booking a service from Discover sends the booking at one tap on **Book**: no page to check it, and no place to write a note. The same booking from the business's chat has a note | `mobile/lib/chat/discover.dart` | Read only |
| In Discover on the phone, a location that was refused once is not asked for again until the app is closed, not even after allowing it in the phone's settings. It is now said ("Taskiem can't tell where you are, so these are the best matches.") | `mobile/lib/chat/market.dart` (`MarketPlace._gaveUp`) | Read only |
| In Pidgin, "abeg pay order P3ZTYL" is not understood: Taskiem answers with a menu about paying. "pay order P3ZTYL" works | `engine/lang/intents/pcm.json` (pay_order) | Yes |
| On the phone the one who holds a basket cannot take out somebody else's item. The web can | `mobile/lib/chat/basket.dart` | Read only |
| WhatsApp tells a person whose number is on Taskiem, but whose chat is not linked, to open the page `/account` to link it. A person in no business has no such page, so they cannot finish | `api/chat_signup.go` (`signup.number_taken`), `web/src/App.tsx` | Read only |
| A person cannot close a question to Taskiem that is no longer needed. With 5 open they cannot ask about something new, and the refusal tells them to write it inside an unrelated question | `web/src/pages/Help.tsx`, `engine/db/migrations/02030_support_cases.sql:138` | Yes |
| An owner of two businesses who opens the "asks to look inside" notification or link while in the other business sees "Nobody at Taskiem has asked", and must know to switch first | `web/src/pages/SupportAccess.tsx:42`, `api/ops_inside.go:241` | Read only |
| A business told by its bell that its page is suspended is asked to "reply APPEAL": there is nothing to reply to in the bell, and no Appeal on the phone app's screens | `api/trust.go:280`, `:568`, `:900` | Read only |
| Asking for help takes words only: no photo or screenshot can be added, on the web, the phone or in chat | `api/support.go`, `web/src/pages/Help.tsx`, `mobile/lib/chat/help.dart` | Yes on web |
| On the phone, a person in no business has no Appearance on You: they cannot choose light or dark in the app | `mobile/lib/screens/you.dart`, `mobile/lib/screens/signed_in.dart` | Read only |
| Typing `pin` or `change my pin` in the Taskiem chat on You answers "Sorry, I did not understand that." In a business's chat `pin` says where to set it. | `api/you_chat.go` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| When an owner answers on WhatsApp, the answer starts with the name of the business the chat is on, not the one that was asked about: "[Business] Done. Ngozi can look until..." for a request about Ada's Kitchen | `api/support_access.go` (`waAccess`) | Yes |
| Workflows left without a name all get the same name. Five of them show as five rows called "Chioma Eze's workflows" | `api/start.go` | Yes |
| The refusals on Start something start with a small letter and use Taskiem's own words: "the business name needs 2 to 80 characters...", "you have started the most businesses and workspaces for one day: try again tomorrow" | `api/start.go` | Yes |
| Settings on You on the phone puts Notifications under the heading "Businesses", though it also holds people, groups and the wallet | `mobile/lib/screens/you.dart` | Read only |
| The same choices have different names: "Order and booking news" on the web is "Updates" on the phone | `web/src/lib/youaccount.ts:28`, `mobile/lib/screens/you_account.dart:307` | Read only |
| The phone's Delete your account always offers "Use my passkey" and "Use my password", even to somebody who has neither | `mobile/lib/screens/you_account.dart:678` | Read only |
| The refusals in Help start with a small letter: "you have 5 questions open with us already: write in one of them" | `engine/db/migrations/02030_support_cases.sql:138`, `:375` | Yes |
| A used "Take your account back" link opens as if it still works, and only says that it was used after the button is pressed. It then offers no hint that the account is already back | `web/src/pages/Reissued.tsx` (`AccountBack`) | Yes |
| A person's own saved accounts show "Name not checked yet" until one is paid: they are not checked with the bank when they are saved. | `api/saved_check.go`; You, Settings, Your saved things | Yes |
| The limits shown do not agree. The PIN page says a PIN pays up to ₦100,000 a payment and a fingerprint ₦500,000, and the Pay sheet says "Pays up to ₦100,000 now", but a new wallet moves at most ₦50,000 at a time and ₦50,000 a day. | `mobile/lib/screens/you_pin.dart`; `web/src/pages/PaySheet.tsx`; `api/you_wallet.go:757` | Yes |
| The CSV of a person's wallet still has the inner words of a withdrawal ("Withdrawal wd-...") and does not say who sent money in. The PDF does both. | `engine/moneyreport/moneyreport.go` (ExportLogOf) | Read only |
| A business's own withdrawals are still called "Withdrawal wd-..." or a long code in Transactions: which bank account each went to is kept nowhere a list can read. | `api/receive_money.go` (withdraw); `engine/moneyreport/payees.go` | Read only |
| On a phone the same button has two names: **Pay from my wallet** on an order, an invoice or a share, and **Pay from wallet** on some of the business's cards in the chat | `mobile/lib/chat/cards.dart:856`, `mobile/lib/chat/door.dart:371` | Read only |
| The web's **Ask in the chat** opens an empty message. The phone's **Ask to erase** writes the request for you | `web/src/pages/YouAccount.tsx` (YouPrivacyPage), `mobile/lib/screens/you_account.dart:343` | Yes on the web, read only on the phone |
| In the copy, a chat with a business is listed by a code and not by its name: "Your chats with businesses: 01a2cb1c-1ed1-79bf-aaa5-6d2a9d272afe" | `api/data_copy.go` (chats called with "business", which is the id) | Yes |
| In the copy, money is written in kobo with no naira sign ("Amount kobo 700000" for ₦7,000), with programmers' words such as "Settled", "Movement" and "iswallet/taskiem" | `api/data_copy.go` (copyHTML) | Yes |
| A friend's **Your share** card shows a scam warning to somebody who has not added that friend as a contact, though they chat together | `web/src/pages/PeopleChat.tsx` | Yes |

## Found while writing the Schools pages

On 31 December 2026 the web and chat steps on the 33 Schools pages were tried in five demo schools, with stand-ins for the banks. Phone steps were read in the code and in the app's test pictures. **Tried** says which. Sixty and more were put right the same day and are not listed: among them real report cards that the public check called forged, a students' file that could move a child to another family, a parent's payment marked as counted by somebody else's money, blank cells that wiped comments, a class called ready with only one test in, and held results let go to every family without asking first.

### For the user to decide

| Problem | Where | Tried |
| --- | --- | --- |
| **Who may read a child's name.** On the web and the phone the names are hidden as C••• from everybody but an owner, and nobody else can be given the right in a ready-made role. But the same bursar, viewer or auditor reads them in full in the Taskiem chat (with the guardian's name and what is owed, and nothing is written in the Audit log), on the gate's screen (written in the Audit log), in a receipt's PDF (written), and on a published class's results and report cards. The places do not agree. **The user must decide** | `api/chat_school_said.go` (schoolCount), `api/chat_school_words.go` (schoolBalance, schoolOwes); `api/schools_clearance.go` (gateOrRead); `api/schools_cash.go` (getSchoolReceiptPDF); `api/schools_results.go` | Yes |
| A Bursar, Operator or Admin can never read a child's or guardian's name on the web or the phone, nor search by name: only an owner may, and no ready-made role can be given it. The person who runs the fees office works from admission numbers alone, even for a student they typed in a minute before. Whether a Bursar may read and search by children's names: **The user must decide** | `engine/access/access.go:205`; `api/schools.go:47` (bursarRole) | Yes (bursar) |
| A term skipped by mistake can still never be started, and a term started by mistake cannot be taken back, even when nothing was invoiced in it. Both screens now name the skipped term and ask first. The database holds a past term read-only on purpose (a trigger and its tests say so), so this was left. **The user must decide** | `engine/schools/terms.go` (StartTerm); `engine/db/migrations/00211` and `00913` (taskiem_school_term_guard) | Yes (new school) |
| There is still no way for the school to end an approved payment plan: only a new plan replaces it. A plan paid up no longer protects the child, so it matters only while a plan runs. It needs a decision (who may end it, what the family is told). | `engine/schools/claims.go`, `web/src/pages/SchoolFamily.tsx`, `mobile/lib/school/school_chasing.dart` | Read only |
| The family's page has no PDF of a fees receipt, only its number and the check page. The message no longer promises it. A link to a PDF with the child's name on a public page is not small and needs a decision | `engine/publicweb/family.go` | Yes |
| A workflow that sends messages to every parent (receipts, reminders) can be turned off only by typing "stop" and its name in chat. Its own page on the web has no way to turn it off | `web/src/pages` (workflow page), `api/chat_office_do.go` | Yes |

### Somebody gets stuck, or must go round

| Problem | Where | Tried |
| --- | --- | --- |
| A Bursar who types a child's name in **Search** on Students reads "No students match.", as if the child were not in the school. Nothing says that only an owner may search by name. | `web/src/pages/Schools.tsx:222` | Yes (bursar) |
| A student's name and date of birth can be corrected only by bringing in a file with the same admission number: no page has a button for it, though the server can. A term that has not started cannot be removed on any page. | `web/src/pages/Schools.tsx`; `mobile/lib/school/students_page.dart`; `api/schools.go` | Read only |
| A family with no children can be removed on the web only: the phone has no list of families, so such a family cannot be reached there. | `mobile/lib/school/students_page.dart` | Read only |
| A parent paid a different amount from what they told the school (₦10,000, not ₦12,000): the claim stays open after the payment is counted, and the only way to close it is **Dismiss** with words that say what was counted. There is no "this payment answers it" | `engine/schools/claims.go` (claimsCounted) | Read only |
| The family page shows no way to take back or correct a claim typed wrongly (₦120,000 for ₦12,000): it can only be sent again, and the wrong one stays until the school dismisses it. A dismissed claim cannot be opened again | `engine/publicweb/family.go`, `engine/schools/claims.go` | Yes |
| `tools` and `/tools` in chat answer "Sorry, I did not understand that." when the chat's tools are not on for the business, though the help and the school's list of pages say to type it. A school then has no way to get its links from the chat | `api/chat_tool_requests.go:136` | Yes |
| An invoice goes to another guardian only when the first one was erased. If the first guardian's phone is merely wrong or their messages are off, it does not: the page names the invoice nobody was sent, and the phone must be corrected. | `engine/schools/invoiceterm.go` (familyContacts) | Read only |
| Money already paid on a term invoice that was voided is not moved to the new one. The page says so before the tick. | `engine/schools/invoiceterm.go` | Read only |
| Schools › Payments on the web has no student search: the whole admission number must be typed. The page now shows whose it is, but a bursar sees the class and C•••, not the name | `web/src/pages/SchoolPayments.tsx` (PostPayment) | Yes |
| Schools › Receipts finds a receipt only by its whole number: 0002, the child, the day or the amount finds nothing | `web/src/pages/SchoolReceipts.tsx`, `engine/schools/receipts.go` | Yes |
| The gate finds nobody by the student's number, and shows no picture, so two children with the same name can only be told apart by class | `engine/schools/clearance.go` (GateSearch) | Yes |
| An assessment cannot be moved up or down the list. A new one goes before the exam, so only a school that wants another order must type the names again. | `web/src/pages/SchoolResultsSetup.tsx`; `mobile/lib/school/results_setup.dart` | Read only |
| Fees of a class: choosing another class, or pressing Copy, throws away what was typed and not saved, with no question. The phone asks first. | `web/src/pages/SchoolFees.tsx:124` (Class select), `:283` (Copy) | Yes |
| A class can be saved with no fee items at all (₦0 for every student) without a question. | `web/src/pages/SchoolFees.tsx` (FeesEditor), `engine/schools/fees.go` | Yes |
| In a small window with one **Why** box, the first press on **Cancel** does nothing: the microphone hint goes away as you press, the buttons jump up and the press misses. A second press works. Any box with voice typing may do it. | `web/src/voiceType.tsx:542` (the hint under the box); seen at **Decline the correction?** in `web/src/pages/SchoolResultsCheck.tsx` | Yes |
| On the web, leaving comments not saved asks first when a link is pressed or the tab is closed, but not on the browser's **Back** button. It is the same on every page that asks. | `web/src/lib/leave.ts` | Read only |

### What a page or message says, or who is told

| Problem | Where | Tried |
| --- | --- | --- |
| "Close Tuesday again" and "Close yesterday now" on a day already closed do nothing: a day is closed once and the stored close is shown. The button on the phone promises a new one. | `mobile/lib/school/close_page.dart:130` (label), `engine/schools/close.go:461` | Yes (web); phone read only |
| After a plan is answered and nobody could be reached, the card says "Copy the link below to pass it on", but there is no link on a plan's card. | `web/src/lib/schoolFamily.ts` (sentLine), `web/src/pages/SchoolFamily.tsx:238` | Read only |
| Payment plan grace says a plan in arrears "puts the student back on Debtors". The student never left Debtors: they are listed all along, marked "Plan in good standing". | `web/src/pages/SchoolDebtors.tsx:557` | Yes |
| The WhatsApp message with an account number still says "a receipt follows", also when the school does not send receipts. Its words are fixed with Meta, so changing them needs a new approval. The SMS and Telegram words are put right | `engine/whatsapp/templates.go` (taskiem_account_number) | Read only |
| On the phone, the notice that families are not being sent receipts can only send the person to the web: templates are not on the phone | `mobile/lib/school/school_money.dart` | Read only |
| Checking who gets a number through Flutterwave says "Every student who can have an account number on Flutterwave has one or is waiting", when no student has one | `web/src/lib/schoolAccounts.ts` (planSummary) | Yes |
| A family with two children gets one message for each child's receipt, each with a different link to the same family page | `engine/schools/family.go` | Yes |
| The clearance list for teachers carries every child's balance, and no list without amounts can be downloaded, though a list without amounts is written for workflows | `api/schools_clearance.go` (CSV), `engine/schools/clearance.go` (Summarise) | Yes |
| On the web the bursar's own gate screen has the school's whole menu around it; handing that phone to somebody at the gate gives them everything | `web/src/pages/SchoolClearance.tsx` (SchoolGatePage) | Yes |
| Those told "ready to check" are not told otherwise when a reading is undone after it. The class itself goes back to **Collecting** and cannot be approved. | `api/schools_readings.go` (undo) | Read only |
| A person taken off a class or subject is not told; only the one newly named is. | `engine/schools/results_again.go` (tellNamed) | Read only |
| If an earlier term is sent back for changes after the last term was published, the last term's cards keep that term's old figures until it is approved again. Nothing on the last term's class says so. | `engine/schools/results_view.go` (laterCards runs on publishing and on a correction) | Read only |
| A correction that changes a child's average a great deal keeps the head's comment on the new card, though it may no longer fit ("Excellent" beside a low average). Only sending back before publishing works it out again. | `engine/schools/approval.go` (a correction never touches the head's comment) | Read only |
| Promotions made before 31 December 2026 kept no list of who moved, and daily closes stored before then keep the inside numbers they were written with. The pages say the list was not kept. | `engine/schools/promotion.go`; `engine/schools/close.go` | Read only |

### Smaller things

| Problem | Where | Tried |
| --- | --- | --- |
| On the Fees part of a student's page the boxes Kind, As and Percent are too narrow at 1280 pixels: "A percent of the school's own fees" shows as "A percer". On a term's Fees, "Required" is cut the same way. | `web/src/pages/SchoolFees.tsx:672` | Yes |
| On the phone a fee item can be added with ₦0; only the server refuses it, when the whole list is saved. | `mobile/lib/school/school_setup.dart` | Read only |
| The automation `invoice_term` with `send` still sends all the term's drafts, not only those it made. `docs/schools.md` says so on purpose, so it was left. | `engine/schools/invoiceterm.go` (InvoiceTermOnce) | Read only |
| A scheduled reminder run still sends a family one message for a rung a day, so a second child found by a later run the same day waits for the next. Only a send by hand covers the second child the same day. | `engine/schools/chasing.go` | Read only |
| A long school name is cut into a half sentence in the name parents see at their bank: "SUNRISE NURSERY AND / ADA OBI" | `engine/schools/naming.go` | Yes |
| The receipt's text message writes "NGN40,000" where every screen says ₦40,000. The naira sign makes a text message cost more, so it was left; the invoice's text message to the same parent uses ₦ | `engine/schools/receipts.go` (ReceiptShort) | Yes |
| Clearance and the chat say "Partly paid", but results and invoices say "Part-paid" | `web/src/lib/schoolClearance.ts`, `web/src/lib/invoices.ts` | Yes |

## Found while writing the Building pages

On 31 December 2026 the web and chat steps on the 54 Building pages were tried in seven demo businesses, with stand-ins for the AI, the banks, the mail and the other services. Phone steps were read in the code and in the app's test pictures. **Tried** says which. About two hundred were put right the same day and are not listed: among them an order that still went to the supplier after a "no", a payment into the business's own account number that started nothing, a stopped workflow that looked live again after Publish but did nothing, and a page that showed naira as kobo.

### For the user to decide

| Problem | Where | Tried |
| --- | --- | --- |
| **Workflows that still go on after a "no".** An approval made before **If the answer is no** existed carries on after a no, on purpose, so that nothing live changes by itself. The same holds for workflows made from the template "Order from your suppliers when stock is low": the order still goes out after a no. The owner is told only when they open or publish the workflow. Taskiem could send each of those owners one message. **The user must decide** | `engine/ai/builder/ignored_no.go`; `workflow_versions.template_id` (reorder-from-supplier); `engine/alerts` (TellOwners) | Read only |
| A page made before this fix, over a table that holds naira, still reads it as kobo (its meaning was kept on purpose). Nothing tells its owner; they must open the part and choose Naira | `engine/pages/money.go` | Yes |
| A Builder cannot publish, but can start any live workflow for real, also one that pays or messages people, and cannot stop it again (no **Cancel run**). The role's name suggests only making | `engine/access/access.go` | Yes |
| AI repair of failed runs can be turned off only by a call from a program. No screen has the switch | `api/repair.go` PUT /v1/repairs/settings | Yes |
| A **Git-led** connection made for one environment still deploys to every environment that takes versions when published. The page now says so, by name, before connecting; the rule itself is as before | `api/environments.go` (deployTargets); `docs/git.md` ("Not yet") | Read only |
| Every alert channel also gets everything Taskiem tells the owners by itself, with no rule for it. The page now says so; there is no choice to leave it out | `engine/alerts/alerts.go` (Notify); `web/src/pages/Alerts.tsx` | Read only |
| A workflow cannot be renamed for good. Its **Name** can be changed and published, but the list, Activity, chat and the top of its page go on with the first name. Left as it is: pages, chat (`run`, `stop`, `publish`) and saved buttons find a workflow by that name, so changing it would break them. The words under the box now say so | `api/workflows.go`; `api/pages_actions.go:158` | Yes |

### Somebody gets stuck, or must go round

| Problem | Where | Tried |
| --- | --- | --- |
| A condition on Taskiem's own amounts compares in kobo and does not say so: "Total is more than 5000" on Orders means more than ₦50 | `web/src/pages/PageEditor.tsx` (Conditions); `engine/pages/records.go` | Read only |
| A workflow made with the card **An order comes in** gives its steps nothing to use: no customer, no items, no total, not even after **Test workflow**. Only the one made from Storefront's **Set up** or a template has them. The same for a new form-less start such as **When you start it** until questions are added | `web/src/builder/triggers.ts:24` (no inputs added); `engine/ai/builder/dryrun.go` (no sample for an order) | Yes |
| Two real messages with the same body within 30 days start one run, and the second answers "202 … duplicate" as if all is well. A shop that sends {"low":"rice"} each morning is heard once. Without the technical parts nothing says so | `engine/ingest/hooks.go` (bodyHash); `engine/runtime/store.go:107` | Yes |
| USSD can only be set up by writing JSON: there is no way to choose it, or edit a menu, on the screen | `web/src/pages/USSDChannels.tsx`, `docs/ussd.md` | Yes |
| An approval policy can be written only as code (JSON), with rules in CEL. An owner who wants "above ₦500,000 ask me too" cannot do it alone | `web/src/pages/Policies.tsx` | Yes |
| After a form sells, its own questions cannot be changed anywhere: the workflow has no form any more, and Fronts shows no place for them. The window and the form's page now say so | `api/forms_sell.go`; `web/src/pages/StorefrontForms.tsx` | Looked on both pages |
| One-time links cannot be seen again, counted or cancelled. A link sent to the wrong person works until it is used or expires; only pausing or closing the whole form stops it | `web/src/pages/FormPage.tsx`; `api/forms.go` (no list or delete of `form_links`) | Yes |
| A member cannot be limited to one answer: the choice **Member** did nothing, so it is no longer offered, and a form that has it says so before publishing. Making it work is still to do | `api/forms.go` (`submitMemberForm`) | Yes |
| A member cannot send a file in a form or under To fill in. The owner is warned before publishing, but the form can still be published with a required file that nobody can give | `web/src/pages/FormFill.tsx`; `api/readiness_forms.go` | Yes |
| Staff have no list of the forms they may fill in, and the phone app has no page for them. A form for members is found only by its link, which someone must send them | `web/src/App.tsx`; `api/forms.go` (`memberForm`) | Yes |
| Deleting a form, also one never published, leaves its workflow in **Workflows** for good, and it still counts among the 10 workflows of the smallest plan. There is no way to delete a workflow | `api/forms.go` (`deleteForm`); `api/limits.go:57` | Yes (the workflow stays) |
| Someone who only approves for a business role (such as finance) sees **Open run** on every request, but the run answers "You do not have access to this. An owner can give it to you, under Team." So they cannot look closer before they say yes | `web/src/pages/Approvals.tsx`; `engine/access/access.go` (a business role has no run.read) | Yes |
| A gate in **Environments** now asks first, but an admin who sets a wrong one still cannot put it back: "only an owner lifts or moves the gate on prod" | `api/environments.go` | Yes |
| With the technical parts off, a gate still shows **Promote** and the names of all environments on the workflow, but **Environments** itself is hidden, so an owner cannot see or lift the gate that holds a version back | `web/src/pages/Editor.tsx` (Deployments); `web/src/pages/Settings.tsx:203` | Read only |
| A **Platform-led** environment with a gate shows "from Git" and loses its **Promote** button and its **Takes versions** choice, though the server would still promote | `api/environments.go:151` (git is true for both modes); `web/src/pages/Editor.tsx:1160` | Read only |
| A pull request that could not be opened can be tried again only by API | `web/src/pages/Editor.tsx`; `api/server.go:1148` | Read only |
| An upgrade of an installed connector cannot be taken back: no way to return to the version before | `web/src/pages/Catalogue.tsx`, `api/catalogue.go` | Yes |
| A variable and an environment still cannot be deleted. The pages now say so | `api/server.go` | Yes |
| Older and rejected versions of a policy cannot be seen on the web, and a policy cannot be removed | `web/src/pages/Policies.tsx`; `api/server.go` (GET /v1/policies/{name} has them) | Yes |
| **Start run** is offered on the Orders workflow, with boxes such as "Total kobo" and "Kind"; a person can start an order that does not exist | `web/src/pages/Editor.tsx` (StartRun) | Yes |
| A required **Yes or no** on a public form can be sent without touching it, and counts as No | `engine/publicweb/formfields.go` (`parse`) | Yes |
| For Prembly the address shows `{callback_token}` in place of its token, as the token is shown only once, when Prembly is connected. If it was not kept, Prembly must be connected again | `api/connection_webhooks.go` (triggerAddress) | Read only |
| Deleting a channel now asks and names its rules, but a rule left with no channel stays **On** and is then refused: "choose at least one channel". No rule can be edited on the page, only deleted | `web/src/pages/Alerts.tsx`; `api/alerts.go` | Yes |
| On the first screen of a USSD menu, "0. Language" is gone once the caller types a wrong choice or comes back with 00 | `api/ussd.go` (`opening` only with an empty path) | Yes |
| After a **Must fill in** column the web chat still asks "Enter Name", but any stray message is taken as the value; there is no way to put the question aside there except `cancel` | `api/chat_tables_rows.go` | Yes |
| A step that calls an address made by a formula, or from **Run code**, is not named before publishing when its host is not on the list: only a run shows it. | `api/readiness.go` (`writtenHost` reads only a host written out) | Yes (test) |
| Two places still publish a workflow that pays with nobody asked first without saying so: Publish in the editor another company puts in its own site (the embed), and the second person's screen that approves a publish | `web/src/embed/EmbedApp.tsx`, the publish request's review | Read only |
| `/add-sale 2 bags of rice 45000`, the template's own example, puts all of it in **What** and leaves **Amount** empty, so the row is saved with no amount unless the person corrects the form | the chat's form fill; `templates/library/tool-add-a-record.json` | Yes |
| Two tables of one name from before (or made through the API, which still lets two share a name): in chat only `find` and `add to` can be answered with a number, so `rename` and `add column` cannot name the second. The web can rename it | `api/chat_tables_make.go`, `api/datatables.go` | Read only |
| A table's name and description can be changed on the web, and the name in chat, but not on the phone's table page | `mobile/lib/chat/table_tool.dart` | Yes |
| The phone has no way to work a tool's part out again. Pulling down only reads the page, so an answer under a minute old stays. The call exists and is never used | `mobile/lib/api/api.g.dart`; `mobile/lib/chat/pages_page.dart` | Read only |
| On a phone with no page yet, Your pages is not on Today, so the way to Add a page from a starter is only by typing "open pages" | `mobile/lib/chat/today_tab.dart:461` | Read only |

### What a page or message says, or who is told

| Problem | Where | Tried |
| --- | --- | --- |
| **A payment comes in** made before the card heard both ways still starts on card and link payments only, by rule. Its Settings tab offers **Start on both**; nothing tells an owner who does not open it | `web/src/pages/Editor.tsx` | Read only |
| When another system is refused (wrong secret, plan unpaid, too many), nobody in the business is told or can see it on the workflow | `engine/ingest/hooks.go` (webhook) | Read only |
| After **Get a new address** or a publish, nothing tells the people who used the old address; the page only warns in the question before it | `web/src/canvas/EmailTrigger.tsx` | Read only |
| **A run takes longer than** also counts runs that only wait for a person's approval, so an ordinary waiting approval is reported as slow | `engine/alerts/alerts.go:491` | Read only |
| **Failing steps** says "5 failed" for one step where one run failed: each try counts, and so does a person's own answer on **Resolve** | `api/dashboard.go` failures | Yes |
| The report **Failed and reconciled effects** still loses its first two kinds of rows with the run's history. The page now says so and after how many days; the CSV does not | `api/reports.go` (effectsReport reads run_events) | Read only |
| A role that nobody has is warned about in the editor and in the Publish box, not refused by the server: a role of the business exists only once somebody holds it, so the server cannot tell a new role from a wrong spelling | `web/src/pages/PageEditor.tsx` (WhoMayOpen) | Yes |
| A button that tells a run something is grey for a person who may not start workflows. For one whose role the workflow leaves out, the refusal still comes after pressing: the run's own version decides, and the page does not read it when it is drawn. The same for a button that opens an approval | `api/pages_actions.go` (markActions) | Read only |
| The answers a person gives in the middle of a job are not under **Form answers** on the run's page, only inside the step's **output**, as code | `web/src/pages/Run.tsx` | Yes |

### Smaller things

| Problem | Where | Tried |
| --- | --- | --- |
| **What happens** shows inside names ("b2c result", "outflow", "event") though the manifests have plain titles for many, and **Only these events** must be typed in code words instead of ticked | `web/src/pages/Editor.tsx:978` | Yes |
| A workflow that starts on every payment counted towards an invoice shows as "An invoice is paid" on its Settings tab, and that start cannot be chosen there: only by a template or the technical parts | `web/src/pages/Editor.tsx` (TRIGGERS) | Yes |
| **A linked business does something** counts for every linked business, with no way to name one | `web/src/pages/Editor.tsx`; `engine/links/events.go` | Read only |
| In a step, the customer of a paid invoice, and the sender of an email, are offered only as one piece ("Customer, 3 fields", "From, 2 fields"). The name alone cannot be chosen | `web/src/builder/sources.ts` (withStarted lists the top fields only) | Yes |
| "Waiting for your first email…" stops watching after the first one: later emails show only after the page is opened again | `web/src/canvas/EmailTrigger.tsx` (EmailAddressCard) | Read only |
| A monthly schedule can only be on days 1 to 28; there is no "last day of the month", which is when many people are paid | `web/src/canvas/PlainPickers.tsx:58` | Yes |
| The bars under **Last 14 days** show no number when you point at them; only a screen reader is told "7 runs in the last 14 days" | `web/src/pages/Workflows.tsx:173` | Read only |
| **Resolve conflicting edits** shows each side as raw JSON even with the technical parts off, so a person who built the workflow by pictures has to read code to choose. | `web/src/pages/MergeDialog.tsx` | Yes |
| **At most at once** on a For each shows 1 when nothing is set but a new step starts at 5, and the label does not say so. | `web/src/builder/ContainerSettings.tsx` (`max_concurrency ?? 1`), `web/src/lib/graph.ts` (`newStep`) | Read only |
| **Allow host** accepts addresses that are always refused later (the hint under it says so), so the list can show a host that never works. | `api/admin.go:495` (`hostRe`) | Yes |
| The bank is typed as a code in **Bank code**. The box now says what it is, but there is no list of banks to pick from | `web/src/canvas/StepPanel.tsx`, `web/src/lib/capwords.ts` | Yes |
| **Look something up from the chat** still starts with the customer's phone and email, which are always hidden. The setting and the answer now say why, but the tool shows nothing useful until other columns are chosen | `templates/library/tool-look-up.json` | Yes |
| New tables in the AI's review refuse a column typed as a person would ("Phone No"): "must be lower-case letters, digits and underscores", and the type list shows integer, boolean, json | `web/src/pages/AIBuild.tsx` TablesReview | Yes |
| **A daily report with a button to the list** counts a day from 1am in Nigeria: a row added between midnight and 1am is not in that day's list or total. The total has no naira sign ("2 today, 6500 in all.") | `templates/library/tool-daily-report.json` (created_at from run.started_at in UTC) | Message yes; the hour read only |
| "open dashboard" in the chat opens Home. There is a **Dashboard** in the Build menu that the chat cannot open | `api/chat_office_find.go:50` | Yes |
| After **Draft it** on Workflows, the person must press **Draft it** a second time in the window, with the same words in it | `web/src/pages/Workflows.tsx`, `AIBuild.tsx` | Yes |
| What a payment step gives back is still listed by its field's name ("payout id", "fee kobo") where a later step picks it | `web/src/builder/sources.ts`, `schemas/capabilities-v1.json` outputs | Read only |
| The service that keeps the business's own tables is still called **Xenibase** in the list of services in a step's window | `connectors/xenibase/manifest.yaml`, `web/src/canvas/StepPanel.tsx` | Yes |
| `channels` in a policy is accepted and does nothing | `engine/policy/policy.go:38` | Read only |
| **Secrets** speaks to programmers with no word on who needs it ("Values are write-only. Steps read them as secrets.<name>; webhook triggers use webhook_<workflow id>."), and shows with the technical parts off | `web/src/pages/Settings.tsx` (Secrets) | Yes |
| In the phone app, a date or a time asked under To fill in is typed (`2026-12-20`), with no calendar | `mobile/lib/chat/form_request.dart` | Read only |
| Some words an owner meets while changing questions are for programmers: "The answer's key: trigger.body.<name>", "mark it with its x-pii category", "a redirect needs an https URL", "verify is phone or email" | `web/src/canvas/FormEditor.tsx`; `web/src/lib/forms.ts`; `engine/wd/form.go` | Yes |
| Two tables with the same title cannot be told apart in "What should it show?" and "From which table?" | `web/src/pages/Pages.tsx` (NewPage); `web/src/pages/PageEditor.tsx` (AddPart) | Yes |
| The browser's Back button leaves the page editor without asking (links, closing and reloading do ask). It is so on every screen that uses the house's warning | `web/src/lib/leave.ts` | Read only |
| The cards describe services in program words ("NIP and book transfers", "STK push and query, C2B notifications", "Read, append, update and clear ranges"), and Paystack and every built-in part have no description at all | `connectors/*/manifest.yaml` (`description`) | Yes |
| M-Pesa and MTN MoMo still label many optional boxes in program words ("PartyA", "Ocp-Apim-Subscription-Key", "initiator_password"), and give no place to find them: the repository's own papers do not say where | `connectors/{mpesa,mtnmomo}/manifest.yaml` | Read only |
| Payrolla payouts are not named when a connection is disconnected | `api/oauthconnections.go` | Read only |

## Nowhere to do it

The server can do these, and no screen or chat offers them.

- Correct a student's name or date of birth, one at a time (a file can).
- Remove a school term that has not started.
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
| Say why an order is declined |  |
| Days of stock left; count the shelf with a file | Count with the barcode; correct "Made today" |
| Send a term's draft invoices | Products and services in Discover |
| Take someone's item out of a shared basket | Pay an account number written in a person's chat |

Accepting orders asks "are you sure?" on the phone and in chat. The web accepts at once, though it cannot be undone.

Invoicing a school term starts on "drafts" on the web and "Send now" on the phone (the phone shows who is charged, and the button says "Invoice and send 38", but it does not ask again).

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
