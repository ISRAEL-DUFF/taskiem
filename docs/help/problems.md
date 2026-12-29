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

On 29 December 2026 the web and chat steps on the 18 Money pages were tried in demo businesses, with a stand-in for the wallet company; phone steps were read in the code. The faults found then were put right the same day, on the web, the phone and in chat, and the pages say what happens now. None is left open.

## Found while writing the Stock pages

On 29 December 2026 the web and chat steps on the 13 Stock pages were tried in four demo businesses. Phone steps were read in the code, not tried. **Tried** says which it was for each fault.

### Money or goods come out wrong

| Problem | Where | Tried |
| --- | --- | --- |
| A sale on credit typed with a payment equal to or more than the price loses the payment. "sold 1 parfait on credit to Femi Ade, paid 5000 cash" (price ₦2,500) records a debt of ₦2,500 and says nothing about the ₦5,000. The cash is not recorded and the customer is shown as owing | `api/whatsapp_stock.go:1429` | Yes |
| A sale on credit can be written against the wrong customer. "on credit to Bisi" was read as "Lagos Business Hub canteen", the only near match ("Bisi" is one letter from the start of "business"), and the full name "Bisi Adewale" was too. The answer names them, but does not ask or offer a new customer, as writing a debt does ("Which Bisi Adewale? 1. … 2. Someone new"). Replying yes put ₦10,500 on that customer's debt | `api/whatsapp_stock.go:1160`; `engine/invoicing/match.go:108` | Yes |
| "sold 1 jollof rice 3000 transfer to Musa" is read as paid in cash. If the seller says yes, cash is recorded that never came, and the transfer waits in To match | `api/whatsapp_stock.go` (`saleBuyerRe`); `engine/stock/salewords.go` | Yes |
| **Record a payment** shows on the Stock page for an order to a linked supplier that is billed on Taskiem. Recording it writes an expense, but the supplier's bill stays open in full in **Bills**. Paying the bill as well counts the money twice. | `web/src/pages/StockPurchases.tsx` (`can.pay`), `web/src/lib/purchases.ts`, `mobile/lib/chat/purchases_page.dart:128` | Yes |
| A payment to a supplier recorded wrongly can never be taken out or corrected, on any surface. The order and the money record stay wrong | `engine/moneylog/undo.go:147` | Yes |
| A sale typed or recorded on a form cannot be undone, changed or deleted on any surface. Only one said by voice can. The chat answers "Open the record and undo or change it there: sales in Stock", but Stock has no undo, so today's total stays wrong for good | `engine/stock/undo.go:66`; `api/voice_undo.go:213`; `web/src/pages/StorefrontStock.tsx`; `mobile/lib/chat/sale_page.dart` | Yes on the web and in chat, read on the phone |
| Undoing the match of a card payment that was explained with **Say what was sold** puts the payment back under **Terminal sales with no items**, but the sale stays and its stock does not come back. Saying again what was sold takes the stock off twice and counts the sale twice in the day's total | `api/money_sale.go:190`; `engine/stock/sales_explained.go` | Yes for the undo; the second sale read only |
| New order on the web never works: "Draft the order" is always refused, on the Stock page and on a linked supplier's prices page, with "Idempotency-Key is 1 to 255 letters, digits, dashes and underscores". So a thing not counted in stock cannot be ordered at all from a supplier not on Taskiem | `web/src/pages/StockPurchases.tsx:535`; `api/datatables_rows.go:57` | Yes |
| When text messages are used up, an order or invitation to a supplier is not sent, but the screen says "Sent" or "on its way by SMS". Nobody is told | `engine/stock/purchases.go:1321` | Read only |
| In the Taskiem chat, an order with a comma in the item's name (`order 5 ofada rice, 25kg from Bayo`) or with two items (`order 10 jasmine rice and 5 brown rice from Bayo`) is not ordered. The words "Buy … from Bayo Rice Mills" are sent to the supplier as a chat message, and Taskiem answers "✓ Sent to Bayo Rice Mills", so the person thinks the order went. | `api/chat_shop_find.go:615-617` | Yes |
| An item with no cost price is ordered at ₦0. The goods come in, nothing is owed, and a payment is refused with "paid in full already". No price on an order can be changed | `engine/stock/purchases.go:1198` | Yes |
| A product removed for good stays on the price lists, and a linked business can still order it. Nobody is told. The chat's **Price lists** tool then cannot save any price on that list: "\"3\" is not one of your items". Opening **Items** on the Price lists page and saving drops it without a word. | `engine/links/prices.go`, `api/price_lists.go:196` | Yes |
| A product hidden with **Show on your storefront** off (the switch says "And on price lists you share") stays **Available** on every price list, and linked businesses go on ordering it. | `engine/links/prices.go:257` (list items never follow the product), `web/src/pages/ChatToolForms.tsx:569` | Yes |
| A price kept for a business for 7, 14 or 30 days becomes a price for good when anyone saves **Their prices** for that business, even for another product. The box shows it with nothing about its end. | `engine/links/prices.go` (`SetOverridesTx`), `web/src/pages/PriceLists.tsx` (LinkPricesModal) | Yes |
| Saving a price in the **Price lists** tool in the web chat removes every "Lower price for more" on that list, with nothing said. (The phone keeps them.) | `web/src/pages/ChatToolForms.tsx:1147-1160` | Yes |
| A size and colour whose box was left empty (not sold) when the sizes were first set up shows 0 the next time someone opens the form. Saving any other change puts it on sale. | `web/src/pages/SizesForms.tsx:131-138` (`countOf`), `mobile/lib/chat/sizes_forms.dart:504` | Yes on the web |
| After **Stop selling it in sizes and colours**, the product stays on the shop page with no count, so customers can order what is finished. Nothing says so. Prices of their own are also lost if the sizes are set up again. | `api/stock_variants.go` (`applySizesWith`), `web/src/pages/SizesForms.tsx` (StopSizes) | Yes |
| A cashier can change a selling price with **Change** on the Stock page, and the shop shows it. Chat refuses the same person: "Your role in Ada's Kitchen does not include this." Nothing tells the owner | `api/stock.go` (PATCH `/v1/stock/items/{id}` needs only table.edit); `web/src/pages/StorefrontStock.tsx` | Yes |
| A product added without a selling price stays "Unavailable" on the shop page after the price is set, so customers cannot buy it. Chat answers the price with "Done: *milo* is updated. It is on your page now.", and adding it says "It shows on your page once it has a price". The same happens when the price is added with **Change** on the web. Only `show milo` or **Show on your storefront** puts it on | `api/whatsapp_storefront.go`; `api/whatsapp_stock.go`; `api/stock.go`; `engine/lang/messages/en.json` | Yes |
| "sold jollof rice 2, moi moi 1" is read as a sale of one of each for ₦3 | `engine/stock/salewords.go` | Yes |
| "sold 2 jollof rice yesterday 7000 cash" is read as an item called "jollof rice yesterday": the money is recorded for today and no stock goes down | `engine/stock/salewords.go` | Yes |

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
| **Their prices** on the web shows "(list: ₦3,000)" where ₦3,000 is the business's own price, not the list's. (The phone is right.) | `web/src/pages/PriceLists.tsx` (LinkPricesModal) | Yes |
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
