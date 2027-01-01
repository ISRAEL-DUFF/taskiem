# Problems found while listing the product

Faults and gaps in Taskiem found on 28 December 2026 while every feature was listed for the help manual. More are added as each page is written. A fault that is fixed is taken off the list. Ten were on 29 December 2026: who hears of a new order and what the bell says, a refund larger than what was paid, one place's staff seeing every place's orders, chat finishing the wrong order, a late price that never reached the customer, and pickup customers not told their order is ready. 47 more were later that day, among them cash left in the records after Undo, deliveries sent as free by mistake, quotes and questions that never closed, and orders nobody was told of. The list was gone through again later that day, after two days of other work on Taskiem came in: that work fixed none of them, and the ones tried again still happened. They were found by reading the code; one marked **tried** was also seen in the running app. **Checked** means a second reading confirmed it; the rest were found once.

When one is fixed, take it off this list and correct the help page it touches.

## Found while writing the Orders pages

On 29 December 2026 the 16 Orders pages were written by doing the steps on the web and in chat in a demo business. On 31 December 2026 the list was gone over again: what is below is what is left. **Tried** says whether each fault was seen happening or read in the code.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| Who besides the owner may read a question a customer sends, and see the number and best time of a call-back? Today a cashier, a shift manager or an admin sees that one came in and cannot help (`api/storefront_orders.go`; `engine/access/access.go`; the two workflows ask only the owner) | 1. Only the owner, as now. 2. The owner and admins. 3. Everyone who looks after orders, for these two only | 3: the customer wrote so that someone answers. Each look is recorded |
| May a business set the deposit on a quote, and how long its price stands? The server takes both; no screen or chat command sets them, so every quote is 50% and 7 days (`engine/storefront/actions.go`) | 1. Leave both fixed. 2. Two boxes on the quote form's settings. 3. Asked with each price | 2 |
| Should a place's opening hours stop orders? Today they are only shown in the app, and an order to collect at a place closed every day is taken (`api/order_places.go`) | 1. Only shown, as now. 2. Taken, and the customer is told when it opens. 3. Refused while closed | 2: no sale is lost, and nobody travels for nothing |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| A business that turned on questions, call-backs or quotes before 29 December 2026 keeps its old workflow until it installs it again: a question turned down may stay **New**, and a declined quote is not told to its customer. Left: changing workflows a business already has needs a way to offer it the newer one, which is a new feature | `templates/library/storefront-enquiry.json`, `storefront-callback.json`, `storefront-quote.json` | Read only |
| A price sent for a quote cannot be changed or taken back. Taskiem now asks before it is sent. Left: sending a second price, and closing the first one safely if the customer is paying it, is a new feature. The owner cancels the quote and asks for a new request | `engine/storefront/quotes.go` | Yes |
| All customer orders has no search and no dates. **Show more** now gives up to 200. Left: search and dates are a new part of the page | `api/storefront_orders.go`; `web/src/pages/StorefrontOrders.tsx`; `mobile/lib/chat/storefront_orders_page.dart` | Read only |
| An order a customer types in the Taskiem app is not read into a slip; only WhatsApp ones are. Left on purpose: the app has its own shop to order from (`docs/spec/voice.md`) | `api/customer_chat.go` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| New, found while fixing: two messages to customers are always in English, whatever language is chosen for them: an order that cannot go ahead ("Sorry, ... cannot go ahead: ..."), and a booking whose payment link ran out | `engine/storefront/orders.go` (carryOn, checkTenant) | Read only |
| The chat's top line "Owes ₦5,500.00 on 1 invoice" and the Sales page's **Still owed** ₦8,500 differ for the same customer: the first counts only invoices, and says so. Left: counting accepted orders there would also call an order that is paid on delivery a debt. The help page explains it | `web/src/pages/CustomerChat.tsx`; `api/sales.go` | Yes |
| The words for a deposit received ("We have your payment of ... is left to pay.") are written, but no ready-made workflow sends them. The customer is told their payment is in, and is asked for the rest when the work is ready. Left: sending both would tell them twice | `engine/lang/messages/en.json` (deposit_received) | Read only |

## Found while writing the Invoices pages

On 29 December 2026 the web and chat steps on the 7 Invoices pages were tried in demo businesses, except where a page's writer could only read the code; phone steps were read in the code and its pictures. No payment company can be connected there, so paying online was read only. **Tried** says which. The list was gone over again on 31 December 2026 and most of it was mended; what is here is what is left, and why.

### Money counted twice, lost, or on the wrong person

| Problem | Where | Tried |
| --- | --- | --- |
| Voiding a part-paid invoice leaves the money on the void invoice. It is not the customer's credit, not for a refund and not in To match. Every void box now says so first, and what to do instead; what should happen to the money is for the user to decide (below). | `engine/invoicing/invoicing.go` (`Void`) | Yes (web), phone read |
| **Record payment** on a linked business counts on their invoice and puts a receipt in the shared chat, while Taskiem's chat says "Their invoices on Taskiem are not changed: they pay those from their bills". The page and the chat also show different amounts for the same business (₦96,000 and ₦0). For the user to decide (below). | `api/debtors.go`, `api/chat_debtors.go`, `api/who_search.go` | Yes |
| There is no way to remove or correct an account number given to a customer. Needs a new feature: money may still come to the old number. | `engine/invoicing/customers.go` (`GiveAccount`), `web/src/pages/Invoices.tsx` (`GiveAccount`) | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| A mistyped phone number, one that looks right but is another person's, cannot be corrected once the invoice is sent. It has to be voided and made again. Needs a new feature: correcting who a sent invoice is for. | `engine/invoicing/invoicing.go` | Read only |
| The list of invoices has no search, on the web or the phone. **Show more** now brings the older ones on both. Needs a new feature. | `web/src/pages/Invoices.tsx`, `mobile/lib/chat/invoices_page.dart` | Read only |
| The invoice's link shows only just after sending. Later there is no way to copy it without sending the customer another message. Needs a new route: the link is not kept where the page can read it. | `web/src/pages/Invoices.tsx`, `mobile/lib/chat/invoices_page.dart` | Yes (web), phone read |
| There is no list of merges, so a merge can be undone only until the page or the chat is left. Needs a new screen. | `web/src/pages/WhoOwes.tsx`, `web/src/pages/ChatOwing.tsx` | Yes |
| A payer is never remembered from an uploaded bank statement: the statement does not say who paid in a way Taskiem can trust. The invoice's number in the bank's description is now read. | `engine/matching/payers.go` | Yes |
| The form for a new debt has no box for the day it is due. On purpose: the day is taken when the words say it, and never asked for. | `api/chat_actions.go` (`owe.add`) | Yes |

### For the user to decide

1. **When an invoice that was partly paid is voided, what should happen to the money?**
   - It stays on the void invoice, with the warning shown now.
   - Taskiem refuses, until the payment is undone.
   - It becomes the customer's credit, to use on their next invoice or to give back.

   I would choose the third. The money is the customer's, and it is then seen in one place.
2. **May a seller record a payment by hand on the invoice of a linked business?**
   - Yes, everywhere, and the chat then says the same.
   - No, nowhere: the buyer says "I paid another way" and the seller confirms it.

   I would choose the first. Linked businesses also pay cash, and the buyer sees the receipt.

## Found while writing the Money pages

On 29 December 2026 the web and chat steps on the 18 Money pages were tried in demo businesses, with a stand-in for the wallet company; phone steps were read in the code. The faults found then were put right the same day, on the web, the phone and in chat, and the pages say what happens now. None is left open.

## Found while writing the Stock pages

On 29 December 2026 the web and chat steps on the 13 Stock pages were tried in four demo businesses. Phone steps were read in the code, not tried. **Tried** says which it was for each fault.

The list was gone over again on 31 December 2026 and most of it was put right, on the web, the phone and in chat. The ones below are still open. Each says why.

### People are told something that is not so, or nobody is told

| Problem | Where | Tried |
| --- | --- | --- |
| Things used, such as flour, count in the month's losses as if they were lost. Left: Taskiem keeps no reason of its own for things used, so it needs a new one, on the web, the phone and in chat | `engine/stock/counts.go` (ShrinkTx) | Yes |

### Stuck, or harder than it should be

| Problem | Where | Tried |
| --- | --- | --- |
| A part received order can never be closed when the rest will not come. Left: needs a new step | `engine/stock/purchases.go` (CancelTx) | Yes |
| The items, numbers and prices of a draft cannot be changed, and a supplier's asked change must be done as a new order. Left: needs a new screen | `engine/stock/purchases.go` | Read only |
| An item cannot be deleted or put away. A product removed from the catalogue stays on the Stock page as **Not sold** for ever. Left: needs a new step, and a place to see what was put away | `engine/stock/items.go` (RetireItemTx is used only for sizes) | Yes |
| A sale recorded in the Stock page's form, from the phone's **+**, or in words has no **Send receipt**. Only one made with the Sell tool in the Taskiem chat has. Left: needs a new button on two screens and a new way to ask for the link | `api/stock_sale_card.go`; `mobile/lib/chat/sale_page.dart` | Yes on the web, read on the phone |
| The 3 days before "has not come" cannot be set. Left: needs a new setting | `engine/stock/watch.go` | Read only |
| When New order on the web fails, a new label typed on it is made all the same. Trying again uses the same label. Left: the label is made before the order, so the server must learn to make both at once | `web/src/pages/StockPurchases.tsx` | Yes |

## Found while writing the Shop pages

On 29 December 2026 the web and chat steps were tried in demo businesses, and the public pages too. Phone steps were read in the code, not tried. The list was gone over again on 31 December 2026: what was fixed or no longer true is taken out, and each row left says why. The worst are first.

| Problem | Where | Tried |
| --- | --- | --- |
| Moving a form from Paystack to another account stops Taskiem refunding card orders paid before: the refund looks at the form's account now, not the order's. Left: an order does not keep which account it was paid to, so it needs a new column in the database | `engine/storefront/refunds.go` (Refund) | Read only |
| The Sell tool sells a product with extras at its plain price and never asks for the size or extras, so a large plate sold at the counter is recorded for less than was paid. It now says "without its choices" beside the price. Left: needs a new step in the tool, on the web and the phone | `web/src/pages/ChatStaff.tsx` (SellSheet); `mobile/lib/chat/sell_sheet.dart` | Yes on the web |
| The item form for events, classes and hire never asks how many, the date or the place. A new event has 1 ticket and no date. They are set in **Tables**, where the date can now be typed like 2027-02-14 18:00. Left: needs new fields in the form, on the web and the phone | `web/src/pages/FrontItems.tsx`; `api/storefront_front_items.go:200` | Yes |
| The deposit, late fee, instalments, most per order, and a space's hours or booking by the hour can be set by the server but on no screen for some kinds of form. Left: needs a new screen | `engine/storefront/actions.go`; `engine/storefront/kinds/*.json` | Read only |
| The packages of a page for one product cannot be changed. The only way is a new form with the old one turned off, and chat and the Forms page now say so. Left: needs a new screen | `api/storefront_quotes.go:140` has no screen | Yes |
| In the app, follow-ups cannot be turned on for the first time by a button: the page opens only from a card, and the card comes only when follow-ups are on. Typing `follow ups on` works. Left: needs a new place in the app | `mobile/lib/chat/alerts.dart`, `mobile/lib/chat/left_page.dart` | Read only |
| The business is not told when a new rating comes in. Left: a message the moment it comes could give away who gave stars without a name, so it needs a daily summary, which is new | `api/ratings.go` | Yes |
| A booking sits under **Preparing** on the Orders page once accepted. Its row now says the service and the time. Left: needs a step of its own for bookings | `api/order_batch.go`; `web/src/pages/OrderQueue.tsx` | Yes |
| "No links" lets through an address written without www, such as ada.com, in the tagline, About and the other lines of the card. The closed message refuses it now. Left: a page that has one already would be refused at its next save | `engine/storefront/model.go:246` | Yes |

### For the user to decide

- **A customer cancels a paid booking, "keep the deposit" is on, but no deposit was set, so they paid the full price. What do you keep?** Today the business keeps the full price, and the customer's page now says so before they cancel. (a) Keep the full price. (b) Give the full price back. (c) Do not let the setting be turned on without a deposit. I would choose (b): the setting speaks of a deposit, and there is none.
- **Who may accept bookings, hires and spaces, and say that hired things are back?** Today only the owner is asked. (a) Only the owner. (b) The owner and admins. (c) Everybody who may accept orders. I would choose (c), so that it is the same as for orders.
- **Who may check tickets in at the door?** Today only an owner or an admin. (a) As now. (b) Also everybody who works on orders, such as a cashier. I would choose (b): the person at the gate is seldom the owner. They would only check in, not cancel or refund.
- **What should a shop's extra pages be called?** The web says "front", the phone says "Other pages", and chat says both. (a) "Page" everywhere. (b) "Front" everywhere. I would choose (a): people know the word.
- **When reports hide a listing in Discover, should the business be told?** Today nothing is sent; it is told only when Taskiem itself takes the listing out or puts it back. (a) Tell nobody, as now. (b) Tell the owner that it is hidden while Taskiem looks, without saying who reported it. I would choose (b).

## Found while writing the Linked businesses pages

On 29 December 2026 the web and chat steps were tried in demo businesses, and the public pages too. Phone steps were read in the code, not tried. On 31 December 2026 the list was gone over again: what is below is what is left. **Tried** says which.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| After a link ends, may the buyer still pay an open bill from Taskiem? Today the bill still has **Pay**, while the line in the chat says to settle with the seller directly (`api/bills.go`; `engine/links/ended.go`) | 1. Yes, and the chat's line says so. 2. No: **Pay** goes when the link ends. 3. By transfer only, never from the wallet | 1: the debt is real, and paying it is what the seller wants |
| Opening a business chat, even as a viewer, marks it read for the whole business and shows read ticks to the other side. Whose reading should count? (`api/link_chat.go`) | 1. Anyone's, as now. 2. Only that of people who may answer there. 3. Each person has their own unread count, and the ticks show when anyone who may answer has read it | 2: a message nobody can answer is not read yet. 3 is better but a bigger change |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| After a link ends, the buyer's bill still shows **Pay ₦96,000**, while the line in the chat says to settle with the seller directly. Left: see the question above | The bill's page; `engine/links/ended.go` | Button seen; paying not tried |
| How you trade ("They supply us") cannot be changed after asking. One wrong tap means ending the link and asking again, and a business linked as a supplier cannot be sent a price list. **Connect** in Find a business never asks. Left: changing it needs the other side's yes, which is a new feature | `web/src/pages/Links.tsx`; `web/src/pages/Explore.tsx`; `mobile/lib/chat/explore.dart` | Yes on the web; phone read only |
| A business whose link ended stays in Linked businesses for good, as there is no button to take it off the list. It can now be blocked there. Left: hiding one is a new feature. A business you are linked with is blocked by ending the link first, on purpose | `web/src/pages/Links.tsx` (LinkActions); `mobile/lib/chat/links_screen.dart` | Yes on the web; phone read only |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| Opening a business chat, even as a viewer, marks it read for the whole business and shows read ticks to the other side. Left: see the question above | `api/link_chat.go` | Read only |
| Three orders sent by one buyer within a second: two were held up about a minute by a clash in the database, then went through. Left: nothing is lost, and nobody does it by hand | The worker that carries linked orders; `engine/links/orders.go` | Yes, by script |

## Found while writing the Paying pages

On 30 December 2026 the web and chat steps on the 11 Paying pages were tried in demo businesses, with a stand-in for the wallet company. Phone steps were read in the code and in the app's test pictures. On 31 December 2026 the list was gone over again: what is below is what is left. The phone saying **Transfer successful** as soon as a transfer is sent, before the bank answers, stays: the founder decided it on 7 December 2026 and again on 30 December 2026. **Tried** says which.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| May a business take back a query it sent on a bill by mistake? Today only the supplier can settle it, and until then the bill cannot be paid from Taskiem (`web/src/pages/Bills.tsx`; `api/bills.go`) | 1. No, as now: write to the supplier. 2. Yes, any time before the supplier answers, and the supplier is told. 3. Yes, for an hour only | 2: it is their own word, and the bill can be paid again at once |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| A query sent by mistake cannot be taken back. Left: it needs a new step on the server and a new notice to the supplier (see the question above) | `web/src/pages/Bills.tsx` (BillActions); `api/bills.go` | Yes |
| The phone has no way to group things saved already from the **Saved things** page. The web has **Save something**, **A Smarto**. Left: picking several things is a new sheet. On the phone, type `group @a and @b as @name`, or save a second thing under the same name | `mobile/lib/chat/saved_one.dart` (pickSavedKind) | Read only |
| An 11-digit number with a provider (a meter) shows as "[nin]" in the chat with Taskiem, so it cannot be read there. Left on purpose: a number that long is hidden in chat in case it is somebody's NIN. The Saved page shows it | Chat with Taskiem, `engine/pii/detect.go` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| The web and the phone still have a box to confirm a payment with an authenticator code, which the server always refuses. It never shows. Left: nobody sees it, and taking it out changes the confirm sheet and its tests for nothing | `web/src/pages/PaySheet.tsx`; `mobile/lib/chat/pay_confirm.dart`; `api/payments.go` | Read only |

## Found while writing the Chat pages

On 30 December 2026 the web and chat steps on the 14 Chat pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures, and WhatsApp, Telegram and Slack in the code. On 31 December 2026 the list was gone over again: what is below is what is left. **Tried** says whether each fault was seen happening or read in the code.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| Should `ok`, typed, count as Yes for a sale, cash or a payment by words? Today it asks again; `yes`, `yes please` and `yeah` work. `ok` already counts for tasks, reminders and expenses (`api/chat_everyday_answers.go`) | 1. As now: only a clear yes. 2. `ok` counts for a sale and cash, never where money is sent. 3. `ok` counts everywhere | 2: people type `ok` to agree, and a sale can be undone |
| **Add a rider** acts and sends the rider an SMS when the form is saved; the form now says so beside the phone number. Should it also ask "are you sure"? | 1. No: Save is the yes, as for every form of the menu. 2. Ask once more, only when a message goes to someone outside | 1 |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| A misspelt `how much is jolof rice` starts a question of its own. A menu's form, a workflow's questions, a shop being set up and a stock count keep every message as an answer until `cancel`; for the menu's form the question does not always say so. Left on purpose: a message is let go only when it is clearly something new, so that an answer is never lost | `api/chat_let_go.go`; `api/chat_menus.go` | Yes |
| `Tomorrow morning`, typed and not tapped, is not understood. Left: the buttons are drawn from words that are not kept with the question, so there is nothing to match the typed ones to | `api/whatsapp_chat.go` | Yes |
| The questions a tool asks cannot be written in plain words: only as technical text in **Inputs schema**, seen after **Advanced** is turned on. A tool's buttons, and the phrases that find it, have no screen at all. Left: a new screen | `web/src/pages/Editor.tsx`; `web/src/pages/UseFromChat.tsx` | Yes |
| The phone cannot save a photo from a chat, and **Save** on a PDF opens the share list. Left: needs a new part in the app and the phone's leave to write photos | `mobile/lib/chat/attachments.dart` (`_PhotoView`); `mobile/lib/chat/file_card.dart` (saveToPhone) | Read only |
| The phone cannot open a PDF that has a password: there is nowhere to type it. Left: a new screen | `mobile/lib/chat/file_card.dart` (pdfPages) | Read only |
| Home counts orders, waiting ones and the money of paid ones from the newest 200 only, so a very busy shop's older waiting orders are left out without a word. Left: the server has to count them, for each role | `web/src/pages/Home.tsx`; `mobile/lib/chat/today_tab.dart` | Read only |
| Pressing a result under **In customers' messages** opens the customer's chat at its end, not at the message found. A linked business's result opens at the message. Left: a customer's chat is read from its end only; opening it in the middle is new work on the server, the web and the phone | `web/src/pages/CustomerChat.tsx` (`CustomerSearch`) | Read only |
| A workflow offered after a scan that needs more than the code can only be started on the web, though the phone can show forms. The row cannot be pressed. Left: a new form on the phone for a workflow's own questions | `mobile/lib/chat/scan_start.dart` | Read only |

## Found while writing the Settings pages

On 30 December 2026 the web and chat steps on the 26 Settings pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures. On 31 December 2026 the list was gone over again: what is below is what is left. **Tried** says which.

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| Muting a chat holds for the whole business: one person who mutes it stops everybody being told that a customer or a linked business wrote, and nobody is told so. Left: muting for one person needs its own record for each person; see the question below | `api/customer_chat.go` (tellCustomerMessageTx); `api/link_chat.go:786` | Read only |
| A WhatsApp message that failed for good can be sent again only through the API; no screen lists failed messages, so nobody learns that one did not go. Left: needs a new screen | `api/server.go` (WhatsApp messages) | Read only |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| Somebody who uses Taskiem only for themselves (no business) cannot add an email, a password or a passkey. If they lose their number, they lose the account, with its wallet, and no screen offers a way back. Left: the person's own side needs these addresses and its own sign-in rules, with care | `api/personal.go:29` (`/v1/me/email`, `/v1/me/password`, `/v1/me/passkeys` missing); `web/src/pages/You.tsx` (YouSettings) | Yes: 403 "this is your own side: switch to a business for this" |
| The web has no list of the phones and computers signed in, and no button to sign one out or all of them. The phone lists only phones, never browsers, and not while on You (403). Somebody who lost their phone and has only a computer must know to type `sign out everywhere` in chat. Left: needs a new address and a new part of Account | `web/src/pages/Account.tsx`; `api/devices.go`; `api/personal.go:29` | Yes on the web and the server; phone read only |
| **Remove passkeys** under Members & keys is refused for a person who is in another business too, because passkeys are the person's and not one business's. They must ask Taskiem. Left on purpose: one business may not change how a person enters another | `api/passkeys.go` (resetPasskeys) | Read only |
| The phone app shows passkeys but cannot remove one, and cannot change a password, set up or remove an authenticator, turn on passkey-only, or turn off signing in by chat. Left: several new screens | `mobile/lib/screens/signed_in.dart` (PasskeysPage); `mobile/lib/screens/settings_more.dart` | Read only |
| Nobody can change their own name, on the web, the phone or in chat. A misspelt name at sign-up stays, and businesses and staff see it. Left: needs a new address and a box on the web and the phone | `web/src/pages/You.tsx` (YouSettings shows it only); no route in `api/` | Yes |
| A sign-in provider's address and secret cannot be corrected after it is added, and there is no delete. Its roles and groups can now be changed. A wrong one can only be disabled. Left: changing where sign-in goes needs its own checks and a new form | `web/src/pages/Members.tsx` (SingleSignOn); `api/sso.go` | Yes |
| The app cannot be updated from **Update Taskiem**: the screen has no button to the store. Left: needs the app's address in each store | `mobile/lib/main.dart` | Read only |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| A person whose business is signed out at once by the 12-hour limit in the middle of work on the web is given no warning before it. Left: the page is not told when the sign-in ends; that has to be sent to it first | `api/auth.go:269` | Read only |
| Telegram accounts with no username show as "your Telegram account", so after changing to another account the page looks the same as before and the person cannot tell which is linked. Left: Telegram's own name for them has to be kept first, which needs a database change | `web/src/pages/Account.tsx:485`; `settings_more.dart` | Yes on the web |
| Messages on linked chat about bills, tasks and approvals cannot be turned off anywhere. Left: needs a new setting on the web and the phone | `api/bills.go:597`; `api/staff_tasks.go` (tellAboutIn) | Read only |
| No quiet hours for messages on chat or notifications. Left: needs a new setting | `engine/push/push.go`; `api/notifications.go` | Read only |
| The six notification choices for a business cannot be seen or changed in the phone app; the page there now says they are on the web. Left: needs a new screen | `mobile/lib/screens/signed_in.dart` (NotificationsPage) | Read only |
| A key cannot be renewed, and its permissions cannot be changed; a new one must be made and put in the system. Left: needs a new feature | `api/auth.go` | Read only |
| Somebody whose number is not linked, who writes more than twice in some minutes, gets no answer at all. On purpose: the limit keeps strangers and other robots from costing money and answering each other for ever | `api/whatsapp_chat.go:899` (wa-unbound limiter) | Yes |
| In chat, the words of a part that is off (`stock rice`, `owed`) answer "Sorry, I did not understand that.", not that the part is off and who can turn it on. On purpose: a part that is off has no words in the chat | `api/chat_actions.go` | Yes |
| Pay people and **Payroll** stay in the menu under Money when Money and invoices is off. On purpose: What your business uses says these two are always there | `web/src/App.tsx:620` | Yes |
| The app's email sign-up offers "Just workflows"; the web's does not. Left: the web has it under Start something. The other names are the same now | `mobile/lib/screens/sign_up.dart` | Read only |

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| Somebody who lost the phone with their authenticator app can never take it off: a current code from it is asked for, and no owner can help (`api/governance.go`, removeTOTP). Who may take it off? | 1. Nobody, as now. 2. The person, with their passkey. 3. The person with a passkey, or an owner of the business, and the person is told | 3: a passkey is as strong as the code, and an owner can already remove lost passkeys |
| Somebody whose only other way in is a confirmed email, and who loses their number, cannot get back in. The pages now say that an email alone is not enough. May **Forgot password** let them choose a first password from that email? (`api/password.go`, sendPasswordReset) | 1. No, as now. 2. Yes. 3. Yes, after a wait of 24 hours in which their other devices and chats are told | 3: nobody is shut out for good, and somebody who took over a mailbox is seen in time |
| A confirmed email can never be changed. The chat now says so and no longer sends people to the web. May it be changed? (`api/chat_doors.go`, addEmail) | 1. No, as now. 2. Yes, with a passkey, password or authenticator code, a link to the new address, and a word to the old one. 3. Only by asking Taskiem | 2 |
| An owner alone in their business cannot delete their account, because nothing closes a business. The pages say to make somebody else the owner (`api/person_account.go`; `web/src/lib/youaccount.ts`) | 1. Leave it. 2. They ask Taskiem, and staff close it. 3. A **Close this business** button, with a check for money and open orders, and some days to change their mind | 3, with 2 until it is built |
| An owner who signed up inside WhatsApp and does not write for 90 days is shut out: the chat is their only way in, and signing in with the same number starts a second, empty account. They are now told a week before (`api/chat_dormant.go`; `api/phone_signin.go`) | 1. Only the warning, as now. 2. A chat that is the person's only way in never rests. 3. A code to the resting number lets them in, but only after a second proof | 1 for now, and ask for an email and a password at sign-up: a number can pass to somebody else, which is why chats rest |
| One person who mutes a chat stops everybody in the business hearing of it (`api/customer_chat.go`; `api/link_chat.go`). Whose choice should it be? | 1. The whole business, as now, but the page says so first. 2. Each person for themselves. 3. Each for themselves, and an owner may mute for all | 2 |
| Should signing up with an email or in a chat also ask if the person is 18 or over? Signing up with a phone number asks, and refuses without it. | (a) Ask in all three. (b) Ask in none, and let the terms say it. (c) Leave it. | I would choose (a). |
| How many data tables should Enterprise & Regulated have? The plan names no number, so it gets 20, fewer than Growing Business (50), and a business with more than 20 cannot move up to it. | (a) 200. (b) No limit. (c) 50, as Growing Business. | I would choose (a). It is one line in `deploy/plans.yaml`. |
| Should a business pay for the days it was paused? A bill paid on day 20 covers the month from the day it was made. The Billing page now says so before paying. | (a) Keep it. (b) Start the paid month on the day of payment. (c) Take the paused days off the next bill. | I would choose (b). |
| Should an owner or admin see the phone number of a member who joined by phone? Members now says "Joined by phone or chat, no email yet" in place of a made-up email. | (a) Show no number. (b) Show the last four digits. (c) Show the whole number. | I would choose (b). |

## Found while writing the Team pages

On 30 December 2026 the web and chat steps on the 12 Team pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures. The list was gone over again on 31 December 2026: what a small, sure change could mend was mended, and only what is left is here. **Tried** says which were seen.

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| Nobody is told when an invitation runs out. (It stays on **Staff** for two weeks and says so, with **Send again**.) Left: the job that would tell cannot see invitations, so it needs a database change | `api/chat_invites.go` (inviteAnswer) | Yes |
| Whoever gives a task on to someone else is not told when it is done; only the first giver is. Left: nothing keeps who gave it on, so it needs a database change | `api/staff_tasks.go` (passTask) | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| Somebody who joined by accident, or has left the job, cannot leave a business: no button on the web, on the phone or in chat. They must ask an owner or an admin. Left: needs a new button on all three, with its own question | no route in `api/server.go`; `web/src/pages/You.tsx`; `mobile/lib/screens/you.dart` | Yes: looked for |
| Nobody can change their own name, or somebody else's, anywhere. A person who joined with no name stays "No name yet" until they are removed and added again. Left: needs a new form | `api/server.go` (no route) | Yes: looked for |
| A shift can be corrected on the web only, and a day somebody never clocked in cannot be added. Left: needs a new screen on the phone, and a new form for a missed day | `web/src/pages/Staff.tsx` (CorrectShift); `mobile/lib/chat/team_pages.dart`; `api/staff_clock.go` (correctClock) | Yes |
| Where somebody clocked in shows on the web only. Left: needs a new place on the phone | `mobile/lib/chat/team_pages.dart` | Read only |
| A task's words and photo cannot be changed once it is given; a repeating one can only be stopped. (Its time can now be changed when it is given to someone else.) Left: needs a new form on the web and the phone | `api/staff_tasks.go`; no edit route | Yes |
| Audit log: no list of actions, no filter by person or day, and its action words are code (`member.grant`). (Older entries now open with **Show older entries**.) Left: needs new filters, and words for every action | `web/src/pages/Audit.tsx`; `api/admin.go` | Yes |

### For the user to decide

1. **How long should the page of somebody you removed stay readable?** It holds their hours, usual pay and your note, and now closes at once, just when the last wages are worked out.
   - a) 60 days, for owners and admins only, to read and not to change (what I would choose)
   - b) Always
   - c) As now: closed at once. **Remove** warns of it
2. **When yesterday's repeating task is still open, what should happen to it when today's comes?**
   - a) Yesterday's closes as "not done", so that only today's is open, and its giver sees that (what I would choose)
   - b) Both stay open, as now, and they pile up
   - c) Today's does not come until yesterday's is done
3. **At handover, should cash paid for invoices and orders, and cash taken out, count in the figure the cash is set against?** The form now says they do not.
   - a) Yes, both, each on its own line (what I would choose)
   - b) Only the cash paid in
   - c) No, as now
4. **Who should get "A note for the next shift"?** Now owners, admins, shift managers and operators. A cashier who takes the next shift does not.
   - a) Also whoever clocks in next, the note only and no figures (what I would choose)
   - b) All cashiers, the note only
   - c) As now
5. **May an owner or a manager finish a task for somebody else?** Now they can only call it off or give it to themselves.
   - a) Yes, owners, admins and shift managers, and the person is told who did it (what I would choose)
   - b) Owners only
   - c) No, as now

## Found while writing the Desk pages

On 30 and 31 December 2026 the web and chat steps on the 15 Desk pages were tried in demo businesses. Phone steps were read in the code and in the app's test pictures. On 31 December 2026 the list was gone over again: what is below is what is left. **Tried** says whether each fault was seen happening or read in the code.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| Who earns when an owner or a manager presses **Confirmed** on a sales person's order? Today it is whoever pressed it: Profit says the owner "earned" the ₦500, and the sales person who holds the order earns nothing (`engine/desk/profit.go`, who := answeredBy) | 1. Whoever pressed it, as now. 2. The sales person who holds the order. 3. Nobody, when a manager pressed it | 2: the sales person did the work, and an owner does not earn commission from their own business |
| Should a new rule for what sales people earn change days that are past? Today every old period is worked out with today's rule, so a person paid last month sees another figure for the same days (`engine/desk/profit.go`, one set of rules for all days) | 1. Change the past too, as now. 2. Keep the old rule for orders delivered before the change. 3. Ask from which day it starts | 2: what was paid stays as it was |
| May an order form be taken off the desk? Today **Use the order desk** has nothing to undo it, so a business that stops calling buyers must turn off all of E-commerce (`web/src/pages/Desk.tsx` DeskForms; `api/desk.go`) | 1. No, as now. 2. Yes: new orders wait on **Orders**, and those on the desk are finished there. 3. Yes, and the desk's open orders move to **Orders** at once | 2 |
| What is the Operator role for on the Desk? It has **Desk** in its menu, but no order is ever given to an operator, so the desk is always empty (`engine/desk/desk.go` peopleSQL; `engine/access/access.go`) | 1. Take **Desk** out of their menu. 2. Give them orders in turn, as a sales person. 3. Leave it | 1: an operator is not somebody who calls buyers, and fewer people then see buyers' numbers |

### Money or goods are at risk

| Problem | Where | Tried |
| --- | --- | --- |
| What riders are paid from the wallet shows as "Money out" but not as a cost, so the profit on the Money page is too high by what riders were paid. Left: the wallet's payment does not say which riders' payout it was, so a link between the two must be stored first | `engine/moneyreport/spending.go`; `engine/dispatch/payouts.go` | Yes |
| Orders from other tools and from a file take nothing off the stock and nothing off what the rider holds, so on Profit their goods cost ₦0. (The page warns of it.) Left: matching another tool's goods to yours is a new feature | `engine/storefront/outside.go`; `engine/desk/profit.go` (no_cost) | Yes |
| Nothing takes back cash recorded for a rider, a transfer counted for them, or stock recorded as lost. (Each now asks first.) Left: putting them back is a new feature | `web/src/pages/DeskAgents.tsx`; `engine/dispatch/cash.go`; `engine/riderstock/riderstock.go` | Yes |
| A rider who uses Taskiem on the web or the phone app does not see the account number the customer was given for a transfer at the door, and has no **New number**. Left: it would show the shop's account number to another business, so the server must first say when that is allowed | `web/src/pages/RiderDeliveries.tsx`; `mobile/lib/chat/deliveries_tab.dart`; `api/link_deliveries.go` | Yes (web) |

### Someone who should be told is not

| Problem | Where | Tried |
| --- | --- | --- |
| A sales person with no WhatsApp or Telegram linked is told of nothing. Their screen has no bell, and the phone app gives them no notifications. (They can now link a chat from the phone too, and the phone's desk refreshes itself.) Left: a bell for a person who sees only the desk is a new part of both apps | `api/desk.go` (salesRoutes); `api/desk_work.go` (deskTell) | Yes (web); phone read only |
| The buyer is told nothing when an order comes in from another tool or a file. (The desk now shows the shop's own number for it.) Left: most shops send their own message, so this needs a choice for each link | `engine/storefront/outside.go` | Yes |
| The buyer is told nothing at the moment a delivery fails. (They are now told the new day, that it is on its way again, and when it is closed.) Left on purpose: the sales person calls first | `api/desk_work.go` (DeskCouldNot) | Yes |
| A WooCommerce order cancelled on the website stays on the desk here until somebody cancels it. Left on purpose: a rider may be out with it. Managers are told in the bell and in their chat | `api/desk_inbound.go` | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| Orders sent while **E-commerce** is off never reach the desk, even after it is on again; they must be accepted on **Orders**. Left: moving them back safely is a new feature. The page that turns it off says what stops | `api/desk.go`; `engine/desk` | Yes |
| A business that rides for others but did not tick **I deliver for other businesses** has no **Availability** on the web, and the phone shows it **Orders** in place of **Deliveries**. Nothing says why. Left: the tick is also what lists them for others to find, so it cannot be set for them | `api/auth.go`; `mobile/lib/main.dart`; `web/src/lib/tools.ts` | Yes (web) |
| On the phone, Riders, Deliveries and Pay riders are on no tab or menu. They open only from the **Deliveries** tile of the morning summary, from **Add a rider** while giving an order, or from a spoken answer. Left: where they belong is part of the app's layout | `mobile/lib/main.dart`; `mobile/lib/chat/taskiem.dart` | Read only |
| Weekly pay cannot be turned off on **Pay riders**; only the day and time change. (Nothing is paid without the owner's yes.) Left: the server has no way to stop it from there | `web/src/pages/Dispatch.tsx` (PaySetupModal); `mobile/lib/chat/riders_page.dart` | Yes (web) |
| Turning on deliveries has no way back on the page. Left: orders with a rider would need finishing first | `web/src/pages/Dispatch.tsx` (StorefrontDeliveries) | Read only |
| An order that waits because a rider holds too little of the goods is not offered by itself when the rest arrives. (The notice now says to press **Offer to a free rider**.) Left: offering again by itself is a new step | `engine/dispatch/dispatch.go`; `engine/riderstock/riderstock.go` | Yes |
| A code with a limit is counted when the order is sent, not when it is delivered, so orders nobody has called yet can use it up. Left on purpose: else more buyers than the limit could use it. The page now says so | `engine/storefront/discount.go`; `engine/desk/codes.go` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| Orders from other tools are now named "WooCommerce", "Another website or tool" or "A file", but not by the name the owner gave the link ("My website"), so two WooCommerce shops are one line on Profit. Left: the order does not keep which link brought it in a form Profit reads | `engine/desk/desk.go` (OutsideSources); `engine/storefront/outside.go` | Yes |

## Found while writing the Payroll pages

Gone over again on 31 December 2026, in the code, with tests against the stand-in for Payrolla. Only what is left is here.

### Money can go wrong

| Problem | Where | Tried |
| --- | --- | --- |
| A payment the bank returned can't be sent again from Taskiem, so the payroll stays **Partly paid**. Left: Payrolla has no way to send a returned payment again. The page and the message now say so, and what to do: check the account under Team and ask Payrolla. | `api/payroll_payment.go`, `connectors/payrolla` | Yes |

### A page or an answer says something wrong, or leaves you stuck

| Problem | Where | Tried |
| --- | --- | --- |
| Somebody without a right reads "An owner can give it to you, under Team". The menu has **Members & keys** and **Staff** under Team, and neither is named. Left: it is one sentence shared by every page and quoted in about 70 help pages of all areas, so it must be changed everywhere at once. | `web/src/ui.tsx:51`; `mobile/lib/api/transport.dart` | Yes |
| Whoever asked for a new salary account with only payroll.prepare cannot take it back, and an employee cannot withdraw their own from My pay. Left: Payrolla takes a rejection only from a linked approver. A newer request takes the place of the older one. | `api/payroll_team.go` (reject needs payroll.approve) | Yes |
| **Reject** on an account change takes the whole note before it says "Link your Payrolla account first". A payroll's Reject now says it first; this one does not yet. Found on 31 December. | `web/src/pages/PayrollTeam.tsx` RejectSheet; `mobile/lib/chat/payroll_team.dart` PayrollRejectSheet | Read only |

### For the user to decide

| Question | Where | Tried |
| --- | --- | --- |
| Staff whose only role is the gate role cannot see My pay, because the gate's phone is shared. How should they see their pay? 1. As now: the employer gives them the payslip as a PDF or a link. 2. In their own WhatsApp chat with Taskiem, when they type `my payslip`, with a link that opens for them alone. 3. On the gate's phone, behind a PIN of their own. I would choose 2: nothing shows on the shared phone, and nobody must ask. | `api/desk.go` (ownPayAllowed), `api/schools.go` (gateAllowed) | Yes |

## Found while writing the Voice pages

On 30 and 31 December 2026 the web and chat steps on the 12 Voice pages were tried in demo businesses, with a stand-in for the speech company. Phone steps were read in the code and in the app's test pictures. On 31 December 2026 the list was gone over again: what is below is what is left. **Tried** says whether each fault was seen happening or read in the code.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| Where should cash that is short be written down? Taskiem refuses to record the full amount after "short" and the business is told, but an order is either paid or not: the ₦9,000 the rider holds is on nobody's record until the business records the order as paid, and then it is all of it (`engine/dispatch/dispatch.go` Cash, `engine/storefront`) | 1. Nowhere, as now: the business settles it with the rider. 2. Record what the rider holds against the rider, and leave the order not paid. 3. Let an order be part paid, with the rest still owed by the customer | 2 first: it is the smaller work, and the money is on somebody's record the same minute |
| Should a payment that was only heard go into the books, and tell the customer, at once? "Femi paid me 1,000 cash" sends Femi an SMS receipt at once, and Undo sends a second one. A school payment is recorded at once with a receipt and has no Undo at all. A name or an amount heard wrong reaches the wrong person before anybody can look (`api/voice_commands.go` owe.paid, `api/voice_undo.go`) | 1. At once, as now: the first-time note warns of it. 2. Always wait for a tap when it tells a customer or makes a school receipt. 3. Record at once, but hold the message for 10 minutes, so that Undo tells nobody | 2: one tap, and no wrong receipt goes out |
| May the voice change the amount of a payment that waits ("no, 2,400")? It now says that it cannot, and what to do (`api/voice_follow.go`) | 1. No, as now. 2. Yes: a new payment takes the old one's place, and the old one is cancelled. It still needs the PIN | 2: nothing is paid without the PIN, and only one is left to pay |

### Something said is lost, or nobody is told

| Problem | Where | Tried |
| --- | --- | --- |
| Goods said to come from a saved supplier, with no open order to them, go into the stock only: "received 3 bags of onions from Mama Risi at 30,000" does not write down that Mama Risi is owed. (The name of the goods and the price of each are right now.) Left: needs a way to keep goods bought without an order. | the goods words, `api/whatsapp_purchases.go` | Yes |
| "Kemi's order is on the way" is quietly kept as a note. Nothing asks whether to move the order. Left: needs a new command for the business's side of a delivery. | `api/voice_named.go` | Yes |
| An order said in a voice note in the Taskiem app ("I want 2 jollof rice, I will pick it up") makes no card for staff, though the same words on WhatsApp do. The settings page now says that this is only on WhatsApp. Left: needs a new part, orders read from app chats. | `api/voice_customers.go` (`doorVoice` reads no order) | Yes |
| A parent who asked in the school's WhatsApp chat is told of their recorded promise by SMS, not in the chat, and with the admission number in place of the child's name. Left: on purpose, a text shows no child's name (decision 0039). | `engine/schools` (`PlanDecidedAfter`) | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| "did I send 5k to Bayo?" is not understood. Left: needs a new answer about one person's payments. | the payment words | Yes |
| A school reminder's message can't be changed before it goes, only the words that were said. The button now says so: **Change what I heard**. Left: needs a new screen for the message. | `web/src/pages/Voice.tsx`, `mobile/lib/voice/voice_school.dart` | Yes (web); read (phone) |
| On the web's payment box, the button says only **Pay ₦700**; a person with no passkey and no PIN learns it after pressing: "Paying needs a passkey: add one under Account first." Left: the server must first say how this person can confirm. | `web/src/pages/VoicePay.tsx` | Yes |
| **Change** is on a purchase (airtime, light) on the phone but not on the web. On the phone it opens an empty form: the number and amount heard are not carried over. Left: needs a form that opens filled in, on both. | `web/src/pages/VoicePay.tsx:263`, `mobile/lib/voice/voice_pay.dart:396` | Web yes, phone read only |
| An invoice's "Notes about …" link shows only for some customers (a linked business; not for an ordinary customer or a debt), and it says "Notes about the customer" with no name. Left: the invoice must first say which customer it is, without showing a number that is hidden from this person. | `web/src/pages/Invoices.tsx:1826`; `mobile/lib/chat/invoices_page.dart:919` | Yes (web) |
| A customer who types `DELETE` with no voice note kept gets no answer; the word goes to the business as a message. Left: on purpose, it can be a word for the business. | `api/voice_customers.go:1448` | Yes |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| After **Send** on "remind everyone who owes me", saying it again the next minute offers the same people again and does not say they were just reminded. Left: needs a record of who was reminded and when. | the debtors' reminder words | Yes (offered; not sent a second time) |
| Names I listen for shows staff first names to a cashier as none, only riders, with a count that is not the business's (3 of 8), so it does not show what is really sent. Left: a cashier may not see the team, so the page must first be able to give the number without the names. | `api/voice_v2.go` voiceNames | Yes |

## Found while writing the People pages

On 30 and 31 December 2026 the web steps on the 14 People pages were tried in demo accounts. Phone steps were read in the code and in the app's test pictures. The list was gone over again on 31 December 2026: what a small, sure change could mend was mended, and only what is left is here. **Tried** says which were seen.

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| **Contact info** for somebody you chat with but did not add has no way to add them, on web or phone. Left: the server needs a new way to add a person from a chat, and adding lets them see more of you | `api/people.go` addContact; `web/src/pages/PeopleChat.tsx` InfoSheet; `mobile/lib/chat/people_chat.dart` PersonInfoScreen | Web yes, phone read only |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| A share marked **Paid** and then set back to **Not paid yet** does not say who set it back. (In a group, the name of whoever marked it paid now shows.) Left: nothing is kept of it, so it needs a database change | `api/people_cards.go` splitPaidTx | Read only |

### For the user to decide

1. **Who should be able to find a person by their number, before that person chooses?** **Who can find me by my number** starts as **My contacts**, which means people they already added on Taskiem. So two people who have each other's number do not find each other, and **From your contacts** finds nobody until both change it. The words say so.
   - a) People who have your number in their phone's contacts, and whose number is in yours (what I would choose; a stranger who tries numbers still learns nothing)
   - b) Everybody who types the number
   - c) As now, and people share their link
2. **May somebody whose only role is Sales person or the gate, and who signs in with an email, open You, their own side?** Now the server refuses them, so they cannot chat with people. Signing in with a phone number works.
   - a) Yes, their own side only; the business stays as closed to them as now (what I would choose)
   - b) No, as now
3. **After Clear chat, where should a group you are still in be?** Now it leaves your chats until somebody writes, and no list shows it. Hiding it was meant, and both questions say so.
   - a) It stays hidden in your chats, but a list "Your groups" shows it (what I would choose)
   - b) It stays in your chats, empty
   - c) As now

## Found while writing the You pages

Gone over again on 31 December 2026: what was mended is out. What is left is here, the worst first, each with why it was left. **Tried** says what was seen working and what was only read.

### For the user to decide

| Question | Choices | What I would choose |
| --- | --- | --- |
| May a person with no business add a passkey and an email on **You**? Today they cannot. So a payment to a saved account that changed can never be confirmed by them, and they cannot see or correct a saved account's number | 1. Yes, both, in Settings on You. 2. Only a passkey. 3. No: let their PIN and a code to their phone confirm these instead | 1. It is the same check as in a business |
| May a person change their own name? When the bank says the BVN has another name, only Taskiem's support can correct it, and no wallet opens until then | 1. Yes, until the wallet is open. 2. Yes, always, with a proof and a note to their businesses. 3. No, support only | 1 |
| "We found 1 order made with your number. Is it yours?" has no **Not mine**. Somebody with a second-hand number sees it for good | 1. Add **Not mine**, and hide those orders from them for good. 2. Add **Not now**, asked again after 30 days. 3. Leave it | 1 |
| A business or workflows started by mistake cannot be taken away, and stops its owner from deleting their account | 1. The owner may remove one with no orders, money or other people in it. 2. Support removes it when asked. 3. Leave it | 1 |
| After a business erases somebody, their chat is closed for good, on purpose. May they ever start again? | 1. No, as now. 2. Yes, as a new customer, if the person asks for it | 1 for now |
| A person who reports a business in Discover never sees its products again, also if the moderators find nothing wrong. They are now told why | 1. For good, as now. 2. Until the moderators close the report. 3. Ask in the report: "Hide this business from me too?" | 2 |
| "Your own WhatsApp number is switched off" does not tell the owner why. The reason staff write is kept from the owner and from Support on purpose: a test holds it so. | 1. As now: the owner writes to support to ask. 2. Staff write a second line, meant for the owner. 3. Show the owner the staff's own reason | 2. Staff's own words may name somebody who complained |
| Only ten new accounts may be made by phone from one internet address in an hour. The phone networks put very many phones behind one address, so on a busy day real people may be told "Too many accounts were made from this internet connection" (`api/phone_signin.go`, `phoneCreate`). Seen when the whole set of browser tests ran in one go, not with real people | 1. A much higher limit per address (200), since each account already needs its own phone number proved by a code. 2. As now. 3. No limit per address | 1, with their developer looking at how many people share an address |

### Money, a private word or a check is not where it should be

| Problem | Where | Tried |
| --- | --- | --- |
| A share card paid from the wallet says "Marked paid by you", not that Taskiem saw the money. Either of them can press **Not paid yet** on it. Left: whether it was paid by the wallet is not kept with the card, so it needs a new place in the database and a change on the web and the phone | `web/src/pages/PeopleChat.tsx` (split card), `api/you_pays.go` (settleYouShare) | Yes |
| When a business erases somebody, their order disappears from **Orders** on You, also one the business has not finished. They are now told of the erasure. Left: the order is found by their number, and the number is what was erased | `web/src/pages/YouOrders.tsx`, `api/admin.go` | Yes |

### Someone gets stuck, or has to go somewhere else

| Problem | Where | Tried |
| --- | --- | --- |
| You shows no list of the phones and computers signed in. A person with no business who loses one phone can only type *sign out everywhere*, which signs out all of them. Left: a new page | `web/src/pages/You.tsx`; `mobile/lib/screens/you.dart` | Yes |
| WhatsApp tells a person whose number is on Taskiem, but whose chat is not linked, to open the page `/account` to link it. A person in no business has no such page. Left: linking a chat from You needs a new step | `api/chat_signup.go` (`signup.number_taken`), `web/src/App.tsx` | Read only |
| A booking made in the chat can be moved or cancelled only from the link in "Booked: …", and not at all before the business accepts. Left: new buttons on the card and the order's page | `web/src/pages/YouOrders.tsx`, `mobile/lib/chat/your_orders.dart` | Yes (web); phone read only |
| On the phone, You has no list of payments sent. The notice that one ended opens the Wallet, not the payment, and `menu` in the chat on You does not offer **Your payments**. Left: a new page on the phone | `api/you_money_push.go` (Link "/you/wallet"); `mobile/lib/chat/payments_page.dart` | Web yes, phone read only |
| A person cannot close a question to Taskiem that is no longer needed. With 5 open they cannot ask about something new. Left: a new step on the web, the phone and in chat | `web/src/pages/Help.tsx`, `engine/db/migrations/02030_support_cases.sql` | Yes |
| On the phone, Your bank account has no button to fill it from a saved account where the bank names accounts. The web has it. Left: the form asks the bank first and needs a new step there | `mobile/lib/chat/people_cards.dart` (`!_byBank`) | Read only |
| On the phone, booking a service from Discover sends the booking at one tap on **Book**: no page to check it, and no place for a note. Left: a new page | `mobile/lib/chat/discover.dart` | Read only |
| The likely banks for a Taskiem wallet's own number (88...) do not include Wema Bank, where it is. Left: nothing in Taskiem says in one place that 88... numbers are Wema's | `api/payments_banks.go` | Yes |
| An order whose people each pay their own share says to pay "from the basket in your chat or group", with no link to it. Left: the order does not know its basket's chat | `api/person_orders.go` payHowShares | Read only |
| The phone app's own screens have no Appeal for a suspended page. The bell now says to write APPEAL in the chat with Taskiem. Left: a new button | `mobile/lib/screens` | Read only |
| Asking for help takes words only: no photo or screenshot. Left: a new feature | `api/support.go`, `web/src/pages/Help.tsx`, `mobile/lib/chat/help.dart` | Yes on web |

### Something said or shown is wrong, or hard to understand

| Problem | Where | Tried |
| --- | --- | --- |
| The limits shown do not agree. The Pay sheet says a PIN "Pays up to ₦100,000 now", but a new wallet moves at most ₦50,000 at a time. Left: the PIN's limit is the same in every business and the wallet's is not. Over it, the wallet says its own limit | `mobile/lib/screens/you_pin.dart`; `web/src/pages/PaySheet.tsx`; `api/you_wallet.go` | Yes |
| A person's own saved accounts show "Name not checked yet" until one is paid. Left: true as it stands; checking each one costs a call to the bank | `api/saved_check.go` | Yes |
| A business's own withdrawals are still called "Withdrawal wd-..." in Transactions. Left: the account each went to is kept nowhere a list can read | `api/receive_money.go` (withdraw); `engine/moneyreport/payees.go` | Read only |
| A friend's **Your share** card shows a scam warning to somebody who has not added that friend as a contact, though they chat. Left on purpose: a stranger who asks for money is what it is for | `web/src/pages/PeopleChat.tsx` | Yes |

## Found while writing the Schools pages

On 31 December 2026 the web and chat steps on the 33 Schools pages were tried in five demo schools, with stand-ins for the banks. Phone steps were read in the code and in the app's test pictures. **Tried** says which. Gone over again on 31 December 2026, in the code, with tests: what could be put right was. Only what is left is here.

### For the user to decide

| Problem | Where | Tried |
| --- | --- | --- |
| **Who may read a child's name, and search by it?** On the web and the phone only an owner can; a Bursar, Operator or Admin works from admission numbers, even for a child they added a minute before, and no ready-made role can be given the right. But the same people read the names in the Taskiem chat (nothing is written in the Audit log), on the gate's screen, in a receipt's PDF and on published results. Choices: (1) give the Bursar names everywhere, written in the Audit log; (2) hide them in the chat and the receipt's PDF too; (3) leave it. I would choose 1: the fees office cannot work without names. | `engine/access/access.go`; `api/schools.go` (bursarRole); `api/chat_school_said.go`; `api/chat_school_words.go`; `api/schools_cash.go` (getSchoolReceiptPDF) | Yes |
| **May a term that was skipped or started by mistake be put back?** Today it never can, even when nothing was invoiced in it. Both screens name the skipped term and ask first. Choices: (1) an owner may put it back while the new term has no invoice and no score; (2) leave it as it is. I would choose 1. The database refuses it on purpose now, so its rule must change too. | `engine/schools/terms.go` (StartTerm); `engine/db/migrations/00211` and `00913` (taskiem_school_term_guard) | Yes (new school) |
| **Who may end an approved payment plan, and is the family told?** Nobody can end one now: only a new plan replaces it. Choices: (1) whoever may approve it may end it, with a reason the family is sent; (2) the same, and the family is not told; (3) leave it. I would choose 1. | `engine/schools/claims.go`, `web/src/pages/SchoolFamily.tsx`, `mobile/lib/school/school_chasing.dart` | Read only |
| **Should a family be able to open a receipt as a PDF from its page?** It shows the number and the check page only. The PDF has the child's full name, and the page opens for anybody who has the link. Choices: (1) yes, while the link works; (2) yes, but with the admission number in place of the name; (3) no. I would choose 2. | `engine/publicweb/family.go` | Yes |
| **Should the web have a button to turn off a workflow that messages every parent?** Today only typing "stop" and its name in chat does it. Choices: (1) a **Turn off** button on the workflow's page, for who may publish it; (2) leave it in chat. I would choose 1. | `web/src/pages` (workflow page), `api/chat_office_do.go` | Yes |
| **Should the gate find a child by admission number?** Two children with one name can only be told apart by class, and the number finds nobody, on purpose. Choices: (1) yes, by the whole number only; (2) no. I would choose 1: it shows nothing that a name does not show. | `engine/schools/clearance.go` (GateSearch) | Yes |

### Somebody gets stuck, or must go round

| Problem | Where | Tried |
| --- | --- | --- |
| A parent paid a different amount from what they told the school (₦10,000, not ₦12,000): the claim stays open after the payment is counted, and the only way to close it is **Dismiss** with words that say what was counted. Needs a new button, "this payment answers it", and a choice of payment. | `engine/schools/claims.go` (claimsCounted) | Read only |
| The family page shows no way to take back or correct a claim typed wrongly (₦120,000 for ₦12,000), and a dismissed claim cannot be opened again. Needs a new button on the public page. | `engine/publicweb/family.go`, `engine/schools/claims.go` | Yes |
| Money already paid on a term invoice that was voided is not moved to the new one. The page says so before the tick. Waits for the answer on voided invoices that were partly paid (Invoices). | `engine/schools/invoiceterm.go` | Read only |
| An invoice goes to another guardian only when the first one was erased. If the first guardian's phone is wrong or their messages are off, the page names the invoice nobody was sent, and the phone must be corrected. On purpose: another parent is not sent a bill without somebody choosing it. | `engine/schools/invoiceterm.go` (familyContacts) | Read only |
| A family with no children can be removed on the web only. Needs a new screen on the phone: a list of families. | `mobile/lib/school/students_page.dart` | Read only |
| On the phone an assessment cannot be moved up or down the list: the names must be typed again. The web has **Move up**. | `mobile/lib/school/results_setup.dart` | Read only |
| On the web, leaving comments or fees not saved asks first when a link is pressed or the tab is closed, but not on the browser's **Back** button. It is the same on every page that asks, so it is one change for all of them. | `web/src/lib/leave.ts` | Read only |

### What a page or message says, or who is told

| Problem | Where | Tried |
| --- | --- | --- |
| The WhatsApp message with an account number still says "a receipt follows", also when the school does not send receipts. Needs a new approval from Meta. | `engine/whatsapp/templates.go` (taskiem_account_number) | Read only |
| If an earlier term is sent back for changes after the last term was published, the last term's cards keep that term's old figures until it is approved again. Nothing on the last term's class says so. Needs a new notice on the class. | `engine/schools/results_view.go` (laterCards runs on publishing and on a correction) | Read only |
| A family with two children gets one message for each child's receipt, each with a different link to the same family page. Needs messages that join. | `engine/schools/family.go` | Yes |
| On the phone, the notice that families are not being sent receipts can only send the person to the web: templates are not on the phone. Needs a new screen. | `mobile/lib/school/school_money.dart` | Read only |
| Promotions made before 31 December 2026 kept no list of who moved, and daily closes stored before then keep the inside numbers they were written with. The pages say the list was not kept. It cannot be mended: the records were never made. | `engine/schools/promotion.go`; `engine/schools/close.go` | Read only |

### Smaller things

| Problem | Where | Tried |
| --- | --- | --- |
| A scheduled reminder run sends a family one message for a rung a day, so a second child found by a later run the same day waits for the next. Left: it is a day at most, and a send by hand covers both. | `engine/schools/chasing.go` | Read only |
| The automation `invoice_term` with `send` sends all the term's drafts, not only those it made. On purpose: `docs/schools.md` says so. | `engine/schools/invoiceterm.go` (InvoiceTermOnce) | Read only |
| The receipt's text message writes "NGN40,000" where every screen says ₦40,000. On purpose: the naira sign makes a text message cost more. | `engine/schools/receipts.go` (ReceiptShort) | Yes |
| Clearance and the chat say "Partly paid", but results and invoices say "Part-paid". On purpose: it is clearance's own word in `docs/spec/schools.md`. | `web/src/lib/schoolClearance.ts`, `web/src/lib/invoices.ts` | Yes |

## Found while writing the Building pages

Gone over again on 31 December 2026: each fault recorded while the 54 Building pages were tried was looked at once more in the code. What was small and sure is put right and no longer listed. What is left needs a new feature, a new screen or a decision; each row says why. **Tried** says whether it was seen in a demo business or only read in the code.

### For the user to decide

| Question | Choices | I would choose |
| --- | --- | --- |
| Should Taskiem tell owners whose workflow still goes on after a "no"? Those made before **If the answer is no**, and those from "Order from your suppliers when stock is low", carry on by design (`engine/ai/builder/ignored_no.go`) | One message to each such owner; say it only when they open the workflow, as now; make them all stop after a no | One message to each |
| A page made before amounts could be marked as naira, over a table that holds naira still reads it as kobo. Should its owner be told? (`engine/pages/money.go`) | A note on the page's editor and one message; leave it | A note and one message |
| A Builder cannot publish, but can start any live workflow, also one that pays, and cannot stop it. Is that right? (`engine/access/access.go`) | As now; may start only workflows that do not pay or message; may also cancel what they started | Only those that do not pay or message |
| A Git-led connection made for one environment goes live in every environment that takes versions when published. The page says so first (`api/environments.go`) | As now; only its own environment | Only its own environment, for new connections |
| Every alert channel also gets all that Taskiem tells the owners by itself (`engine/alerts/alerts.go`) | As now; a tick on each channel, on to start with | A tick on each channel |
| A workflow's name cannot be changed for good: pages, chat and saved buttons find it by its first name (`api/workflows.go`) | As now; a second name for people to read; a real rename that changes the buttons too | A second name to read |
| The same message sent twice within 30 days starts one run, so a shop sending {"low":"rice"} each morning is heard once (`engine/ingest/hooks.go`) | As now; a shorter time, such as an hour, for new addresses; ask on the trigger | A shorter time for new addresses |
| A workflow whose form was deleted stays in the list for good and counts in the plan's number (`api/limits.go`) | As now; do not count it once its form is deleted; let owners delete a workflow | Do not count it |

### Somebody gets stuck, or must go round

| Problem | Where | Tried |
| --- | --- | --- |
| Two real messages with the same body within 30 days start one run, and the second answers "202 … duplicate" as if all is well. A shop that sends {"low":"rice"} each morning is heard once. Without the technical parts nothing says so. **Left:** two sends of one message look the same as two real ones; for the user to decide, above | `engine/ingest/hooks.go` (bodyHash); `engine/runtime/store.go:107` | Yes |
| USSD can only be set up by writing JSON: there is no way to choose it, or edit a menu, on the screen. **Left:** needs a menu builder, a new screen | `web/src/pages/USSDChannels.tsx`, `docs/ussd.md` | Yes |
| An approval policy can be written only as code (JSON), with rules in CEL. An owner who wants "above ₦500,000 ask me too" cannot do it alone. **Left:** needs a rules builder, a new screen | `web/src/pages/Policies.tsx` | Yes |
| After a form sells, its own questions cannot be changed anywhere: the workflow has no form any more, and Fronts shows no place for them. The window and the form's page now say so. **Left:** needs a new place to edit them | `api/forms_sell.go`; `web/src/pages/StorefrontForms.tsx` | Looked on both pages |
| A member cannot be limited to one answer: the choice **Member** did nothing, so it is no longer offered, and a form that has it says so before publishing. Making it work is still to do. **Left:** forms already saved with it would start to refuse people | `api/forms.go` (`submitMemberForm`) | Yes |
| A member cannot send a file in a form or under To fill in. The owner is warned before publishing, but the form can still be published with a required file that nobody can give. **Left:** uploading by a member is a new feature | `web/src/pages/FormFill.tsx`; `api/readiness_forms.go` | Yes |
| Staff have no list of the forms they may fill in, and the phone app has no page for them. A form for members is found only by its link, which someone must send them. **Left:** a new page on the web and the phone | `web/src/App.tsx`; `api/forms.go` (`memberForm`) | Yes |
| Deleting a form, also one never published, leaves its workflow in **Workflows** for good, and it still counts among the 10 workflows of the smallest plan. There is no way to delete a workflow. **Left:** for the user to decide, above | `api/forms.go` (`deleteForm`); `api/limits.go:57` | Yes (the workflow stays) |
| A gate in **Environments** now asks first, but an admin who sets a wrong one still cannot put it back: "only an owner lifts or moves the gate on prod". **Left:** only an owner lifts a gate, on purpose | `api/environments.go` | Yes |
| An upgrade of an installed connector cannot be taken back: no way to return to the version before. **Left:** a new feature | `web/src/pages/Catalogue.tsx`, `api/catalogue.go` | Yes |
| A variable and an environment still cannot be deleted. The pages now say so. **Left:** workflows may still read them; a new feature with its own checks | `api/server.go` | Yes |
| A policy cannot be removed (its older and rejected versions can now be read). **Left:** approval steps name it, so taking it away needs its own checks | `web/src/pages/Policies.tsx` | Yes |
| For Prembly the address shows `{callback_token}` in place of its token, as the token is shown only once, when Prembly is connected. If it was not kept, Prembly must be connected again. **Left:** the token is never shown again, on purpose | `api/connection_webhooks.go` (triggerAddress) | Read only |
| After a **Must fill in** column the web chat still asks "Enter Name", but any stray message is taken as the value; there is no way to put the question aside there except `cancel`. **Left:** the chat cannot tell a stray message from a value; `cancel` is offered | `api/chat_tables_rows.go` | Yes |
| A step that calls an address made by a formula, or from **Run code**, is not named before publishing when its host is not on the list: only a run shows it. **Left:** the address is known only when it runs | `api/readiness.go` (`writtenHost` reads only a host written out) | Yes (test) |
| The editor another company puts in its own site (the embed) still publishes a workflow that pays with nobody asked first, and does not say so. The second person's screen now does. **Left:** the embed has no way to read it, and a new one opens more of the business to another company's site | `web/src/embed/EmbedApp.tsx`; `api/embed.go` | Read only |
| Two tables of one name from before (or made through the API, which still lets two share a name): in chat only `find` and `add to` can be answered with a number, so `rename` and `add column` cannot name the second. The web can rename it. **Left:** rare, and the web can do it | `api/chat_tables_make.go`, `api/datatables.go` | Read only |
| A table's name and description can be changed on the web, and the name in chat, but not on the phone's table page. **Left:** a new sheet on the phone; typing the rename in chat works there | `mobile/lib/chat/table_tool.dart` | Yes |
| On a phone with no page yet, Your pages is not on Today, so the way to Add a page from a starter is only by typing "open pages". **Left:** Today shows only what a business has | `mobile/lib/chat/today_tab.dart:461` | Read only |

### What a page or message says, or who is told

| Problem | Where | Tried |
| --- | --- | --- |
| **A payment comes in** made before the card heard both ways still starts on card and link payments only, by rule. Its Settings tab offers **Start on both**; nothing tells an owner who does not open it. **Left:** kept as saved, on purpose | `web/src/pages/Editor.tsx` | Read only |
| When another system is refused (wrong secret, plan unpaid, too many), nobody in the business is told or can see it on the workflow. **Left:** a new message to owners | `engine/ingest/hooks.go` (webhook) | Read only |
| After **Get a new address** or a publish, nothing tells the people who used the old address; the page only warns in the question before it. **Left:** Taskiem does not know who uses the address | `web/src/canvas/EmailTrigger.tsx` | Read only |
| The report **Failed and reconciled effects** still loses its first two kinds of rows with the run's history. The page now says so and after how many days; the CSV does not. **Left:** a note inside the file would break the systems that read it | `api/reports.go` (effectsReport reads run_events) | Read only |
| A role that nobody has is warned about in the editor and in the Publish box, not refused by the server: a role of the business exists only once somebody holds it, so the server cannot tell a new role from a wrong spelling. **Left:** the server cannot tell; the page warns | `web/src/pages/PageEditor.tsx` (WhoMayOpen) | Yes |
| A button that tells a run something is grey for a person who may not start workflows. For one whose role the workflow leaves out, the refusal still comes after pressing: the run's own version decides, and the page does not read it when it is drawn. The same for a button that opens an approval. **Left:** the page would have to read every run as it is drawn; the press is still refused | `api/pages_actions.go` (markActions) | Read only |
| The answers a person gives in the middle of a job are not under **Form answers** on the run's page, only inside the step's **output**, as code. **Left:** a new part on the run's page | `web/src/pages/Run.tsx` | Yes |

### Smaller things

| Problem | Where | Tried |
| --- | --- | --- |
| **A linked business does something** counts for every linked business, with no way to name one. **Left:** a new choice in the workflow contract | `web/src/pages/Editor.tsx`; `engine/links/events.go` | Read only |
| A monthly schedule can only be on days 1 to 28; there is no "last day of the month", which is when many people are paid. **Left:** the clock Taskiem runs on has no last day of the month | `web/src/canvas/PlainPickers.tsx:58` | Yes |
| The bank is typed as a code in **Bank code**. The box now says what it is, but there is no list of banks to pick from. **Left:** each payment service has its own list, read only once connected | `web/src/canvas/StepPanel.tsx`, `web/src/lib/capwords.ts` | Yes |
| **Look something up from the chat** still starts with the customer's phone and email, which are always hidden. The setting and the answer now say why, but the tool shows nothing useful until other columns are chosen. **Left:** Taskiem cannot know which other columns the table has; the tool's settings ask | `templates/library/tool-look-up.json` | Yes |
| The browser's Back button leaves the page editor without asking (links, closing and reloading do ask). It is so on every screen that uses the house's warning. **Left:** every screen would need another way of moving between pages | `web/src/lib/leave.ts` | Read only |
| M-Pesa and MTN MoMo still label many optional boxes in program words ("PartyA", "Ocp-Apim-Subscription-Key", "initiator_password"), and give no place to find them: the repository's own papers do not say where. **Left:** nobody here can say where the services show them | `connectors/{mpesa,mtnmomo}/manifest.yaml` | Read only |
| Payrolla payouts are not named when a connection is disconnected. **Left:** not looked into: it needs a real Payrolla account to see which payouts are meant | `api/oauthconnections.go` | Read only |

Gone over again on 31 December 2026. What was seen in the code to be on a screen now is taken out. Not every item left was looked up again. What is left needs a new screen, or a decision.

### For the user to decide

| Question | Choices | I would choose |
| --- | --- | --- |
| The phone and the chat ask "are you sure?" before an order is accepted, and the web accepts at once, though it cannot be undone. Should the web ask too? | Ask on the web; leave it at once; accept at once with Undo for some seconds | Ask on the web |
| The same thing has two names on the web and the phone (the table below). Which name should both use? | The phone's names; the web's names; choose line by line | The phone's, except **Fronts**, which needs a name of its own |

## Nowhere to do it

The server can do these, and no screen or chat offers them. **Left:** each needs a new screen or form.

- Rename a price list. Change a supplier's phone number (the server cannot either).
- Change how you trade with a linked business when it was found with "Find a business" (always both ways).
- Give an order to another member of staff. Send a failed WhatsApp message again.
- Approve a colleague's change that came through Git.

Only by typing in chat: price a quote, turn a workflow off, sign out everywhere.

## On the web only, or the phone only

**Left:** each is a new screen on the other side.

| Web only | Phone only |
| --- | --- |
| The bell's list of notifications (checked) | New order from the Orders page, and undoing an order's step |
| Most of the order desk: held, all, discount codes, agents, profit | See and report ratings |
| Editing the shop's page: look, forms, its own address | Pay an order by transfer in the chat |
| Changing a password, the authenticator app, removing a passkey, billing | The list of phones a person is signed in on |
| Say why an order is declined |  |
| Days of stock left; count the shelf with a file | Count with the barcode; correct "Made today" |
| Send a term's draft invoices | Products and services in Discover |
| Take someone's item out of a shared basket | Pay an account number written in a person's chat |

Accepting orders asks "are you sure?" on the phone and in chat. The web accepts at once, though it cannot be undone. **Left:** for the user to decide, above.

Invoicing a school term starts on "drafts" on the web and "Send now" on the phone (the phone shows who is charged, and the button says "Invoice and send 38", but it does not ask again). **Left:** each side says plainly what it will do.

## One thing, two names

**Left:** for the user to decide, above. Tests, help pages and pictures on both sides use these names.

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

`AppSignUpScreen` (`mobile/lib/screens/app_sign_up.dart:19`) and setting a PIN with a passkey on the phone (`mobile/lib/screens/you_pin.dart:378`). **Left:** nobody meets them, and their own tests still use them.
