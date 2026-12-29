# Problems found while listing the product

Faults and gaps in Taskiem found on 28 December 2026 while every feature was listed for the help manual. More are added as each page is written. A fault that is fixed is taken off the list. Ten were on 29 December 2026: who hears of a new order and what the bell says, a refund larger than what was paid, one place's staff seeing every place's orders, chat finishing the wrong order, a late price that never reached the customer, and pickup customers not told their order is ready. 47 more were later that day, among them cash left in the records after Undo, deliveries sent as free by mistake, quotes and questions that never closed, and orders nobody was told of. They were found by reading the code; one marked **tried** was also seen in the running app. **Checked** means a second reading confirmed it; the rest were found once.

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
| On All customer orders, an order from a linked business shows "—" for its total, "No online payment" though it is on credit, and "No workflow is deployed for this form: set it up under Storefront." | `web/src/lib/orders.ts` (orderTotal); `engine/storefront/orders.go:1324` | Yes |
| The clip button in a customer's chat says "Send a photo, PDF or voice note", but nothing there records a voice note: the web can only attach a sound file, and the phone has only a photo and a PDF. | `web/src/pages/CustomerChat.tsx:1061` | Web yes, phone read |
| On the web, **Send again** on an invoice's page sends to the customer at once, with no question; the phone's **Remind them** asks first. | `web/src/pages/Invoices.tsx:1871` | Yes (web), phone read |
| The chat's top line "Owes ₦5,500.00 on 1 invoice" and the Sales page's **Still owed** ₦8,500 differ for the same customer: the first leaves out accepted orders with no invoice. An owner can read it as the whole debt. | `web/src/pages/CustomerChat.tsx`; `api/sales.go` | Yes |
| The web's **Archived** view shows "No archived chats." under an archived customer. | `web/src/pages/Links.tsx:931` | Yes |
| Minor: **Sales** in the web chat menu is a plain link among menu items, without the menu item role, so a screen reader does not count it. | `web/src/pages/Sales.tsx:86` | Yes |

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
