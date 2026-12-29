# Problems found while listing the product

Faults and gaps in Taskiem found on 28 December 2026 while every feature was listed for the help manual. More are added as each page is written. Nothing here has been fixed. They were found by reading the code; one marked **tried** was also seen in the running app. **Checked** means a second reading confirmed it; the rest were found once.

When one is fixed, take it off this list and correct the help page it touches.

## People are told something that is not so

| Problem | Where | Checked |
| --- | --- | --- |
| "Only you see your photo", on the web and the phone. A person's contacts see it unless they change it | `web/src/pages/YouAccount.tsx:65`, `:283`; `mobile/lib/screens/you_account.dart:134`, `:407`; `engine/db/migrations/00475_people_finding.sql:82` | Yes |
| Opening a wallet on the phone does not ask whose money it will hold, a choice made once on the web; the server picks one | `mobile/lib/chat/saved_accounts.dart:934`; `web/src/pages/ReceiveMoney.tsx:154`; `api/receive_money.go:296` | Yes |
| The Payments page says every payment is confirmed with a passkey; a PIN or a fingerprint also works | `web/src/pages/Payments.tsx:96`; `mobile/lib/chat/payments_page.dart:296` | No |
| The phone says customers' voice notes on Telegram are taken; they are taken on the business's own WhatsApp number and in the app | `mobile/lib/voice/voice_customers.dart:708`; `api/customer_chat.go:213` | No |
| A new API key ends after 90 days, and the form that makes it does not say so | `api/auth.go:1111`; `web/src/pages/Members.tsx:369` | Partly |
| Wallet messages on You say to change things "under Account"; You has no such page | `api/you_wallet.go:534`; `mobile/lib/chat/you_wallet.dart:699` | No |
| Declining on the web asks "Why (if you want to say)" and says "Sent with each order declined." A customer never gets the reason; only a linked business does (tried on 29 December 2026) | `web/src/pages/OrderQueue.tsx:562`; `api/order_batch.go` | Yes |
| Orders' pages say to accept in Approvals; the Orders page does it | `web/src/pages/StorefrontOrders.tsx:146`; `mobile/lib/chat/storefront_orders_page.dart:101` | No |
| The phone says "Decide it in Approvals"; it has no Approvals screen | `mobile/lib/chat/approval_card.dart:105` | No |
| The builder points to "Web addresses"; the section is called "Where it starts" | `web/src/pages/Editor.tsx:943` | No |
| The gate page says "Members & keys"; the page is called Members | `web/src/pages/SchoolClearance.tsx:567` | No |

## A person gets stuck

| Problem | Where | Checked |
| --- | --- | --- |
| A brother or sister of a student cannot be added by hand: the page it points to cannot do it, and the same guardian's phone is refused. Only a file works | `web/src/pages/Schools.tsx:309`; `engine/schools/families.go:142` | Yes |
| "Add a phone" for a family that could not be reached opens a page with nowhere to add one | `web/src/pages/SchoolResultsFamilies.tsx:78`; `mobile/lib/school/results_check.dart:1431` | Yes |
| Issuing one student's account number through Flutterwave fails on the phone, which never asks for the parent's BVN or NIN | `engine/schools/accounts.go:944`; `mobile/lib/school/students_page.dart:893` | Yes |
| "Save theirs under Saved", on a staff member's page, opens an address that does not exist | `web/src/pages/StaffPerson.tsx:365` | Yes |
| An order whose request broke before it was answered stays in To accept for good. It cannot be accepted or declined ("It has no request to accept; open it.") or cancelled ("This order is still to accept: decline it instead."), and its page has no button for it (tried on 29 December 2026) | `api/order_batch.go`; `web/src/pages/StorefrontOrders.tsx:478` | Yes |
| A rider can say "Could not deliver" only with the chat's button | `api/link_deliveries.go` | No |
| The voice bell's link always opens Questions, and "Still in Payrolla?" does not open the person | `web/src/pages/Voice.tsx`; `web/src/pages/PayrollTeam.tsx:483` | No |
| People who may only prepare or approve payroll cannot open it on the phone | `mobile/lib/chat/payroll_page.dart:48`; `api/auth.go:77` | No |
| In the Bold and Editorial page designs, a school family's page has plain, unstyled boxes and links for the children, and in Bold the invoice's Part-paid label sits at the top corner of the page (seen on the page itself) | `engine/publicweb/static/theme-bold.css:77`; `engine/publicweb/static/theme-editorial.css`; `engine/publicweb/family.go:449` | Yes |

## Found while writing the Orders pages

On 29 December 2026 the 16 Orders pages were written by doing the steps on the web and in chat in a demo business. Phone steps were read in the code, not tried. **Tried** says which it was for each fault. "State by SQL" means the order was put in that state in the database first, then used as normal.

### Money, privacy and orders finished by mistake

| Problem | Where | Tried |
| --- | --- | --- |
| An order that closed after only part was paid shows the whole total as due back, on its page and in **Refund through Paystack** and **Mark refunded**. With ₦3,000 paid of ₦10,500 the page said ₦10,500; the chat said ₦3,000. Someone could send back too much. The page also does not take off money already returned for removed items (this last part read only) | `web/src/pages/StorefrontOrders.tsx:489`, `:498`, `:535`, `:558`; `mobile/lib/chat/storefront_orders_page.dart` | Web yes, state by SQL; phone read |
| **Undo the match** on an order marked paid in cash in chat leaves the cash as real money in. It is then offered as "the ₦9,500 transfer that came in" and shown as "A payment of ₦9,500 is not matched yet" | `api/chat_order_paid.go`; `engine/storefront/matched.go`; `api/matching.go` | Yes |
| **A cashier limited to one place still gets every place's open orders by typing `orders` in chat.** The page and `orders today` respect the limit. Tunde, limited to Lekki shop with no orders, was shown 10 of Main's | `api/whatsapp_storefront.go:1463` (shopListOrders never calls `myPlacesTx`) | Yes |
| **`order AD-... delivered` in chat, then yes, completes an order nobody accepted.** The customer was told it was collected and the accept step was skipped. The Orders page refuses with "Accept it first." | `api/whatsapp_storefront.go:1998` (shopComplete) | Yes (AD-MN4PER) |
| **While chat waits for a yes, a new order command is answered only "Reply yes to go ahead, or cancel."** It does not name the order it waits on. A yes then finished the older order, not the one just typed, many minutes later | chat's pending question, `api/whatsapp_storefront.go` | Yes (AD-226YKZ finished, AD-Y3Z3DZ meant) |
| A customer can accept a quote when the business has no way to take money: their page stays on "We are preparing your payment" and the quote closes after 30 minutes. The owner is not told, before or after. The Forms page also has no payment choice for a quote, so a Paystack connection not called "main" cannot be chosen | `engine/storefront/bookings.go` (acceptPrices); `engine/storefront/paystack.go:24`; `web/src/lib/orders.ts:408` | Stuck page yes; the missing choice read |
| A price sent more than 14 days after the request is never sent to the customer, though Taskiem answers "Sent ...": the workflow has already failed waiting for the price | `templates/library/storefront-quote.json` (`wait_quote`, 336h, fails on timeout); `engine/storefront/quotes.go:29` | Yes (the wait was ended early by SQL) |
| On the web slip, an address or fee typed but not saved is ignored by **Confirm**: the order goes out with the old address and no warning. The phone saves it first | `web/src/pages/CustomerOrders.tsx` | Yes on the web, read on the phone |
| When no delivery area matches the address, the fee is ₦0 and the customer is told "Delivery to ... free", with nobody asked | `api/order_drafts.go` | Yes |
| New order on the phone puts an area's fee back to ₦0: the server fills in ₦1,000, then the empty fee box is sent as 0 | `mobile/lib/chat/new_order.dart` (`_next`); `mobile/lib/chat/stock_page.dart:121` | Yes by the same server calls; the phone read |
| `undo cash` with an order made by New order is answered "has moved on, or the cash was taken back already", though neither is true. The phone's own **Undo** is there for about 3 seconds; after that only **Undo the match** is left, which keeps the cash in the records | `mobile/lib/kit/notice.dart:21`; `api/order_drafts.go` | The chat answer yes, the 3 seconds read |
| The phone sends an offer to every customer with no "are you sure?"; the web asks "Send this offer?" first. | `mobile/lib/chat/chat_link_page.dart:400` (SendOffer) | Web yes, phone read |
| Turning on auto-accept accepts every order already waiting and tells those customers, which cannot be undone. Neither the web nor the phone says so before | `api/order_auto_accept.go:102`; `web/src/pages/OrderSettings.tsx:119`; `mobile/lib/chat/orders_settings.dart:390` | Yes on the web, read on the phone |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| **Admins, shift managers and cashiers are never told of a new customer order, or of one to finish.** The code picks them as people to tell (its comment says "a cashier"), then drops each as "may not decide", because the step is for the owner. All three can accept on the Orders page. Only the owner's bell got it | `api/whatsapp_approvals.go:195` picks them, `mayDecide` (`api/auth.go:184`) drops them; `orderVoteRoles` (`api/approvals.go:392`) has the right rule | Yes (admin: role set by SQL) |
| **Only what needs me** hides new orders even from the owner who is the only one told. The web says beside it "What only you can answer comes at once, whatever you choose." An unanswered order is declined after 24 hours | `api/order_days.go` (heldOrderRequestsTx); `web/src/pages/NotificationSettings.tsx` | Yes (AD-2YB9ZG: no bell) |
| With **Preparing** not used, an accepted order is shown under **Ready** at once, though nobody finished it, and its one-press step on the Orders page is Delivered/Collected. The customer who will collect was promised "We will text you when it is ready to collect", and is never told it is ready unless someone opens the order and presses "It's ready" | `engine/orderqueue/orderqueue.go:150` (Shown), `api/order_batch.go:717` (tellMoved) | Yes |
| With **Ready** not used, a customer who will collect is never told their order is ready, though accepting it promised a text. Orders settings gives no warning | `engine/orderqueue/orderqueue.go:175`; `api/order_finish.go:260`; `engine/lang/messages/en.json:453` | Yes |
| Cancelling a paid order in chat answers only "Order AD-... is cancelled.", with no word that the customer's money is due back | `engine/lang/messages/en.json:14662`; `api/chat_order_steps.go` | Yes, state by SQL |
| Closing a place moves its open orders to the main place without telling the customers who chose to collect there, and the box does not warn of it | `web/src/pages/OrderPlaces.tsx`; `api/order_places.go` | Yes |
| Rejecting **Mark the question answered** (or **Mark the call made**) leaves the request **New** for good: there is no Cancel or Decline on its page, cancelling it is refused ("This order is still to accept: decline it instead"), and typing `decline` with its number is not understood. The same is left when nobody approves within 72 hours | `templates/library/storefront-enquiry.json`, `templates/library/storefront-callback.json` (`complete` runs only on approved); `engine/storefront/orders.go` | Rejecting yes on a question; the call-back and the 72 hours read |
| A quote the customer declines, or does not accept in 7 days, closes with no message to them then: the workflow goes on waiting for a payment for up to 61 days before it can say "Your quote has closed". Nothing tells the owner either | `engine/storefront/bookings.go:554` (no signal for a quote); `templates/library/storefront-quote.json` (`wait_pay`, 1464h) | Yes that it still waits (the 7 days were ended by SQL); the late message read |
| The confirmation sent to the customer leaves out their choices ("2 × Jollof rice", not "(Large, Beef)"), though the message asking them to confirm has them | `api/order_drafts.go` (tellChatOrder) | Yes |
| The customer's order page never says a pickup order is ready. After **It's ready** it still says the shop is preparing it | `engine/publicweb/status.go` (statusWords) | Yes |
| After a refund, or when the customer did not come, the customer's order page says only that the shop "will be in touch by SMS" | `engine/publicweb/status.go` (default words) | Yes, state by SQL |
| The customer's order page always says "by SMS", also to those who are told by email or in a chat | `engine/publicweb/status.go` | Read only |
| A customer who ordered to pay at once and did not pay is sent nothing when the order closes | `engine/storefront/orders.go` | Read only |
| Messages about a whole refund, and about changed prices, are always in English, whatever language is chosen for customers | `engine/storefront/refunds.go:110`; `engine/storefront/transfers.go:211`; `engine/storefront/orders.go:764` | Read only |
| **Only what needs me** is described as "Cancellations, failed payments, sold out, complaints". I found no message to staff for a customer's failed payment or a complaint. Those that exist (linked cancellations, low stock, money to send back) do not depend on the choice | `web/src/lib/orderDay.ts`; `mobile/lib/chat/order_notices.dart` | Read only |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| What a customer asked for in a quote is not on the quote's page on the web or the phone. It is only in `quotes` (first 160 letters) and the owner's message, and `quotes` drops it once the price is sent | `web/src/pages/StorefrontOrders.tsx`; `mobile/lib/chat/storefront_orders_page.dart`; `api/chat_fronts.go:1170` | Yes on the web, read on the phone |
| A price is sent the moment it is typed, with no "are you sure", and cannot be changed or taken back. **Cancel order** is offered on the quote but refused: "This order can't be cancelled now: it is price_changed." (a code word) | `api/chat_fronts.go:1143`; `web/src/pages/StorefrontOrders.tsx`; `mobile/lib/chat/storefront_orders_page.dart:950` | Yes on the web, read on the phone |
| Only the owner can read a question, or see the number and best time of a call-back, and only the owner is asked to mark them done. A cashier or shift manager sees that one came in and cannot help | `api/storefront_orders.go:199`; `engine/access/access.go`; the two templates (`approver_role` owner) | Yes as a shift manager; cashier and admin read |
| The deposit (50%) and how long a price stands (7 days) can be set by the server but on no screen and not in chat | `engine/storefront/actions.go:83`; `web/src/lib/orders.ts:408` | Read only |
| Neither slip can send a finished order to the customer to confirm the first time. Only New order on the phone can | `web/src/pages/CustomerOrders.tsx:395`; `mobile/lib/chat/customer_orders.dart` | Yes on the web, read on the phone |
| The phone's slip cannot show or change an item's choices | `mobile/lib/chat/customer_orders.dart` (`_line`) | Read only |
| An order a customer types in the Taskiem app is not read into a slip; only WhatsApp ones are | `api/customer_chat.go:337` | Yes |
| No place on either slip to write a note, and the customer's own words are shown as "Note to them" | `web/src/pages/CustomerOrders.tsx`; `mobile/lib/chat/customer_orders.dart` | Read only |
| Searching customers by a local phone number finds nobody: `08035550101` gives no result, `8035550101` or the +234 form does. The typed digits are compared with the stored +234 number as they are. The phone app asks the same server. | `api/customer_chat.go:1625` | Yes (web) |
| The web hides **Edit** on replies sent on WhatsApp, while the server supports it (it sends a follow-up) and the phone offers it. | `web/src/lib/edits.ts:72`, `api/message_edits.go:1006`, `mobile/lib/chat/customer.dart:1127` | Read only |
| The web's page of a customer's sale has no **Send invoice**, **Remind them** or **Invoice this order**, though the server offers these actions and the phone has them. On the web you must go to the invoice's page, and I found no way there to invoice an order that has none. | `web/src/pages/Sales.tsx:394`, `mobile/lib/chat/sales.dart`, `api/sales.go` (actionsOf) | Yes (web), phone read |
| On the web, **See in chat** on a customer's sale opens the chat, not the message about the sale; the phone goes to the message. | `web/src/lib/sales.ts:133` | Yes (web), phone read |
| An order whose prices changed shows **Cancel order**, but it is refused: "This order can't be cancelled now: it is price_changed." | `api/storefront_bookings.go:338`; `engine/storefront/orders.go:1748` | Yes, state by SQL |
| The web shows **Refund through Paystack** and **Mark refunded** to a cashier. Pressing either is refused with "requires storefront.manage". The phone hides them | `web/src/pages/StorefrontOrders.tsx:485`; `api/server.go:782` | Web yes; phone read |
| After **ready** on a delivery, chat says to reply "delivered" once the customer has it. That is refused, because the order has not gone out | `api/whatsapp_storefront.go:1980` | Yes |
| The list of orders that need a rider can be opened on the web only from the bar in the Taskiem chat, and only when nothing waits to be accepted | `web/src/pages/ChatOrderDay.tsx:85` | Yes |
| Typing `orders settings` in chat is answered "No front is called settings. Your fronts: ...", with no way to the page | `api/chat_fronts.go` | Yes |
| On a place's page, "Your shop has no delivery areas yet. Add them in Delivery areas." links to **What your business uses** (`/settings/areas`), which has no delivery areas. They are in the order form | `web/src/pages/OrderPlaces.tsx:368` | Yes |
| All customer orders reads the newest 50 orders and only then takes out those of other places, so staff limited to a quiet place can see few or none of their own older orders | `api/storefront_orders.go:167` to `176` | Read only |
| All customer orders shows only the newest 50 on the web and the phone, with no "more", no search and no dates | `api/storefront_orders.go:151`; `web/src/pages/StorefrontOrders.tsx:154` | Read only |
| On the Orders page, Enter after pressing a filter presses the filter again instead of opening the order, and after choosing a Place the arrow keys change the place | `web/src/pages/OrderQueue.tsx` | Partly yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| An order paid in cash says "They paid by bank transfer, so send it back from your bank" when its money is due back | `web/src/lib/orders.ts:699` | Yes |
| An order marked paid in cash still says "No online payment", with nothing to say it is paid | `web/src/lib/orders.ts:692`; `mobile/lib/chat/storefront_orders_page.dart:240` | Web yes; phone read |
| The yes button for a refund in chat reads "Yes, save draft" | `api/whatsapp_bookings.go:214` | Yes |
| Refusing an order refund in chat says "Changing bookings needs the storefront permission (storefront.manage)." | `api/whatsapp_bookings.go` | Yes |
| **Pay it back** says "Then mark the order refunded", but a payment that goes through marks it refunded itself | `web/src/pages/StorefrontOrders.tsx` (refund-pay-lead); `api/payments.go:1960` | Words yes; the rest read |
| The order's page says "Decided ... by workflow:" and a long code | `web/src/pages/StorefrontOrders.tsx:685` | Yes |
| **See where the workflow is** is shown to a cashier, who then gets "requires run.read" | `web/src/pages/StorefrontOrders.tsx:693` | Yes |
| The words for a deposit received ("We have your payment of ... is left to pay.") are in the catalogue, but no ready-made flow sends them | `engine/lang/messages/en.json` (deposit_received) | Read only |
| A second price is answered "cannot be quoted: not allowed in the order's status: AD-ME57SV is price_changed; ..." (code words) | `api/chat_fronts.go:1153`; `engine/storefront/quotes.go:44` | Yes |
| A quote, question or call-back says "You accept or decline each one in the approval request Taskiem sends you", and in chat `order` with its number says "waiting for you to accept", though there is nothing to accept. A quote with a price sent shows "Total: ₦0" there | `web/src/pages/StorefrontOrders.tsx` (DecideWhere); `api/whatsapp_storefront.go` | Yes |
| The slip's message card keeps an old total after a change (₦9,000 beside ₦10,600), and a chosen extra is not visibly marked on the web | `web/src/pages/CustomerVoice.tsx`; `web/src/pages/CustomerOrders.tsx` | Yes |
| A failed send shows code words: "whatsapp 400 (code 131026): ...". Two refusals also do: "(pickup_place_id)" and "needs table.edit" | `api/order_drafts_places.go`; `engine/lang/messages/en.json` | The first yes, the refusals read |
| Two different lists are called **Waiting for the customer**. The one on the Orders page shows 0 while orders sent to confirm wait on All customer orders | `web/src/pages/WaitingOrders.tsx`; `web/src/pages/OrderQueue.tsx` | Yes |
| **Make the order**, **Confirm** and **Drop** on the web slip have no "are you sure". Confirm messages the customer and Drop cannot be undone | `web/src/pages/CustomerOrders.tsx` | Yes |
| The bell for a new customer order says "Approval waiting: Orders. Open it to approve or decline.", with no order number, amount or items, and opens Approvals, not the order | `api/whatsapp_approvals.go:390` | Yes |
| `order AD-... ready` in chat says "marked ready" when someone else is on it, though the order stays in Preparing | `api/whatsapp_storefront.go:1980` | Yes |
| `order AD-... on the way` for an order someone else is on says "is accepted and cannot go out now", not who is on it | `api/whatsapp_storefront.go` | Yes |
| Without the right, chat names an internal right, "(storefront.manage)", though looking after orders is enough | `engine/lang/messages/en.json` (`wa.shop.denied`) | Read only |
| The box that turns off Orders lists the same step names twice and calls them workflows | `web/src/pages/Areas.tsx` (TurnOff) | Yes |
| A wrong step in the page's address shows "stage is one of to_accept, awaiting, working..." | the Orders page's server answer | Yes |
| With **Preparing** not used, a customer's order card in the Taskiem app still says "Preparing" (or its new name), a step that is not among the steps listed on the same card, while the business sees Ready | `api/order_card.go:220` uses `set.Name(x.stage)`, not `set.Shown` | Yes |
| Removing the second step moves the unfinished orders in it to **Ready** with no warning | `engine/orderqueue/orderqueue.go:150`; `web/src/pages/OrderSettings.tsx` | Yes |
| **Put in order**: pressing Up on the place under the main one says "Lekki shop moved up. An area two places serve goes to the first.", but nothing moves: the main place is always listed first | `engine/orderqueue/orderqueue.go:539`; `web/src/pages/OrderPlaces.tsx` | Yes |
| A place's opening hours do nothing but show in the app. An order to collect at a place closed on every day was taken | `engine/db/migrations/01840_pickup_from.sql`; `api/order_places.go` | Yes |
| Two places can have the same name, so customers and staff cannot tell them apart | `api/order_places.go` | Yes |
| On All customer orders, an order from a linked business shows "—" for its total, "No online payment" though it is on credit, and "No workflow is deployed for this form: set it up under Storefront." | `web/src/lib/orders.ts` (orderTotal); `engine/storefront/orders.go:1324` | Yes |
| A cashier who types `orders for Snacks` is told "does not include managing the storefront (storefront.manage)", an internal word, though they may see the same orders | `api/chat_fronts.go:87`; `engine/lang/messages/en.json:5962` | Yes |
| The clip button in a customer's chat says "Send a photo, PDF or voice note", but nothing there records a voice note: the web can only attach a sound file, and the phone has only a photo and a PDF. | `web/src/pages/CustomerChat.tsx:1061` | Web yes, phone read |
| On the web, **Send again** on an invoice's page sends to the customer at once, with no question; the phone's **Remind them** asks first. | `web/src/pages/Invoices.tsx:1871` | Yes (web), phone read |
| The chat's top line "Owes ₦5,500.00 on 1 invoice" and the Sales page's **Still owed** ₦8,500 differ for the same customer: the first leaves out accepted orders with no invoice. An owner can read it as the whole debt. | `web/src/pages/CustomerChat.tsx`; `api/sales.go` | Yes |
| The web's **Archived** view shows "No archived chats." under an archived customer. | `web/src/pages/Links.tsx:931` | Yes |
| Minor: **Sales** in the web chat menu is a plain link among menu items, without the menu item role, so a screen reader does not count it. | `web/src/pages/Sales.tsx:86` | Yes |
| The web's hint for the closed answer says "9:00", the message sent says "09:00". | `web/src/pages/CustomerChatSettings.tsx` | Yes |

## The box takes more than the server does

What is typed is refused when it is sent.

| Box | Box allows | Server allows | Where | Checked |
| --- | --- | --- | --- | --- |
| A school's reminder wording, on the phone | 1,000 | 600 | `mobile/lib/school/school_setup.dart:1794`; `engine/schools/chasing.go:121` | Yes |
| The note when a shift is handed over | 500 | 300 | `web/src/pages/ChatStaff.tsx:461`; `mobile/lib/chat/sell_sheet.dart:671`; `api/chat_briefing.go:562` | Yes |
| The reply customers get when you are closed, on the web | 500 | 300 | `web/src/pages/CustomerChatSettings.tsx:234`; `api/customer_app.go:1325` | Yes |
| Why an invoice is void | 500 | 300 | `mobile/lib/chat/invoices_page.dart:129`; `web/src/lib/invoices.ts:187`; `engine/invoicing/invoicing.go:824` | Yes |
| A place's name, when it is changed. It is answered "Something went wrong on our side" (tried) | 80 | 60 | `web/src/pages/OrderPlaces.tsx`; `api/order_places.go` | Yes |
| A subject's name, on the phone | 80 | 60 | `mobile/lib/school/results_setup.dart:787`; `engine/schools/results.go:334` | No |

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
