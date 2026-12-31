---
id: shop/form-payments
title: Payment on a form
area: shop
also_called: [pay before order, pay first, deposit, part payment, commitment, balance, payment before service, pay on my page, take card payments, booking fee, Paystack on my page, payment connection]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, orders]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontForms.tsx, web/src/pages/StorefrontOrders.tsx, web/src/lib/orders.ts, mobile/lib/chat/storefront_orders_page.dart, api/storefront_orders.go, api/moderation.go, api/chat_publish.go, api/chat_order_paid.go, api/you_pays.go, engine/billing/service.go, engine/storefront/actions.go, engine/storefront/orders.go, engine/storefront/matched.go, engine/storefront/refunds.go, engine/storefront/bookings.go, engine/publicweb/status.go, engine/publicweb/ordertransfer.go, engine/publicweb/bag.go, engine/publicweb/changes.go, engine/publicweb/joint.go, engine/db/migrations/00285_storefront_claims.sql, engine/lang/messages/en.json, templates/library/storefront-order.json, templates/library/storefront-booking.json]
verified: 983da2648
---

# Payment on a form

## What it is

The order form and the booking form on your shop page can ask customers to pay online. You choose when they pay: at once, after you accept, or not online at all. You also choose if they pay everything or a deposit first.

## When to use it

- Customers order or book and do not show up, so you want money first.
- You need part of the money to buy materials.
- You want to be sure you can fill an order before anyone pays.
- You take only cash or transfer and want no online payment.

## Words you will see

- **Form**: what customers fill in to order or to book.
- **Deposit**: the part of the price paid online first.
- **The rest**, or **balance**: what is still to pay after the deposit.
- **Paystack**: a payment company. Customers can pay it by card.
- **Taskiem wallet**: your business's account in Taskiem. Customers pay into it by bank transfer.
- **Payments connection**: which of these takes the money for this form.
- **Refund due**: the customer has paid and you must give the money back.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**. On **Page**, go down to **Forms**. Payment is on **Orders** and on **Bookings**. For another page of your shop, choose **Fronts**, open the page and go to **Forms**.
- **Phone:** the app cannot change this. It shows how each order is paid when you open the order.
- **Chat:** you cannot choose it by typing.

## Who can use it

An owner and an admin. Anyone else who opens **Storefront** sees "You do not have access to this. An owner can give it to you, under Team."

A shift manager and a cashier can see on the order if it is paid.

The **Online shop** and **Orders** parts must be on. An owner turns them on in **Settings**, under **What your business uses**, on the web.

Shop pages open to the public, card and transfer payments, the Taskiem wallet, WhatsApp, Telegram, text messages and email may not be on yet for every business.

## How to

### Choose when customers pay

Have a way to be paid first: your Taskiem wallet, or a Paystack account. See Open a Taskiem wallet to be paid into (`money/receive-money`).

**On the web**

1. Choose **Storefront**, then **Page**, and go down to **Forms**.
2. On **Orders** or **Bookings**, under **Payment**, choose one:

| For orders | For bookings | What it means |
| --- | --- | --- |
| **Customer pays after you accept (recommended)** | **Pay after I confirm** | You say yes first. Then the customer gets a link and has a day to pay. |
| **Customer pays when ordering** | **Pay when booking** | The customer pays first. The order comes to you once it is paid. |
| **No online payment** | **Pay at the appointment** | You take the money yourself, in cash or by transfer. |

3. If you take payment online, choose the account. See the next section.
4. Press **Save**.

**On the phone**

The app cannot do this. Open Taskiem in your phone's browser and follow the web steps.

**In chat**

You cannot do this by typing.

`turn on orders` turns on a form you set up before as it is: when customers pay, the account and the deposit do not change.

**What happens next:** you read "Saved; your page is updated." New orders and bookings follow it. Those you already have do not change. If you have no way to be paid yet, it is saved but you also read "Customers can't pay online yet."

**To undo it:** choose another one and press **Save**.

### Choose which account takes the money

**On the web**

1. On the form, choose any payment except the last one.
2. If you see **Paystack**, choose your Paystack account, or **Connect another…** to add one.
3. If you see **Payments connection**, choose from the list. **Your Taskiem wallet (bank transfer)** is your wallet.
4. Press **Save**.

The form starts on Paystack. If you have only a Taskiem wallet that receives money, it starts on your wallet.

**On the phone**

The app cannot do this. Use your phone's browser.

**In chat**

You can connect Paystack: type `connect paystack` and open the link Taskiem sends. Choosing the account for a form is on the web only.

**What happens next:** with Paystack, customers pay by card or bank transfer. With the Taskiem wallet, they pay by bank transfer only, into an account number made for that one order.

Refund paid card orders before you move a form away from Paystack. After that, Taskiem cannot send those refunds for you.

**To undo it:** choose the other account and press **Save**.

### Ask for a deposit

**On the web**

1. On **Orders** or **Bookings**, choose a payment online.
2. In **Deposit (per cent)**, type a number, such as 40 for 40 per cent.
3. Press **Save**.

**On the phone**

The app cannot do this. Use your phone's browser.

**In chat**

You cannot do this by typing.

**What happens next:** the booking form says "Pay ₦34,000 now to book, and the rest at the appointment." The order form shows the deposit and the rest.

**The rest of an order:** the order says how much is paid and how much is still to pay, such as "₦4,750 paid, ₦4,750 still to pay". When you mark it ready, Taskiem tells the customer what is left and gives them a link to pay it. If you have no way to take money online, it tells them to pay when they collect it or when it is delivered. If you give them the goods before the rest is paid, you must ask for it yourself.

**The rest of a booking:** you collect it at the appointment. Taskiem does not ask the customer for it.

**When you are paid the rest in cash:** in your chat with Taskiem, type `order AD-3HZ8YY paid cash` with the order's own number, and reply `yes`. When it comes by bank transfer, match it to the order in **Money**. See Match money to orders and invoices (`money/match-money-to-orders`).

**To undo it:** empty the box and press **Save**. Orders with a deposit asked already keep it.

### Keep the money when a customer cancels a booking

**On the web**

1. On **Bookings**, choose a payment online.
2. Tick **Keep the deposit when a customer cancels a paid booking (otherwise they are refunded in full)**.
3. Press **Save**.

You keep everything the customer paid, not only a deposit. If they paid the full price, you keep the full price. When they are about to cancel, the customer's page says that what they paid will not be refunded, and how much. It is fairer to tell them your rule before they pay too.

**On the phone**

The app cannot do this. Use your phone's browser.

**In chat**

You cannot do this by typing.

**What happens next:** when a customer cancels a paid booking, it shows **Cancelled**, not **Refund due**, and your notice says how much you keep. If you cancel it yourself, the money is always due back to them.

**To undo it:** take the tick away and press **Save**.

### If you are a customer: pay for an order or a booking

**On the web**

1. Open your order's page. It opens after you order. The link also comes in a message when the business accepts.
2. If you see a **Pay** button with the amount, press it to pay by card or transfer on the payment company's page.
3. If you see **Pay by bank transfer**, press it. An account number shows, with the bank, the name and the exact amount.
4. Transfer that amount from your bank app. The page changes by itself when the money comes, usually within a minute.

**On the phone**

Do the same in your phone's browser.

**In chat**

You cannot pay by typing. Open the link in the message.

**What happens next:** you see "Your payment has been received." If you sent less, the page shows how much came and how much is left. Press **Get a new account number**, or **Pay by bank transfer**, for the rest.

**To undo it:** you cannot take a payment back. Ask the business for a refund.

Pay before the time on the page. You have a day after the business accepts. When you pay first, you have 30 minutes for a booking. For an order you have 30 minutes, and an hour once you ask for an account number. Never give anyone your PIN or a one-time code.

## Every setting

### Payment

- **What it does:** says when customers pay on this form.
- **Choices:** orders: **Customer pays after you accept (recommended)**, **Customer pays when ordering**, **No online payment**. Bookings: **Pay after I confirm**, **Pay when booking**, **Pay at the appointment**.
- **Starts as:** after you accept, or after you confirm. If you turned orders on for the first time by typing `turn on orders` with no way to be paid online, no online payment.
- **When you change it:** new orders and bookings follow it. Paying when ordering or booking needs a business that Taskiem has verified, and a plan that includes it.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Storefront**, **Page**, **Forms**, on **Orders** and **Bookings**. An extra page that sells ordinary items has its own, under **Fronts**. Tickets, classes, hire and spaces have none: they use Paystack only. When a customer orders from more than one of your pages at once, your home page's choice counts.

### Paystack, or Payments connection

- **What it does:** says which account takes the money.
- **Choices:** a Paystack account, your Taskiem wallet, or another payment company you connected that makes account numbers.
- **Starts as:** the Paystack account named "main", or your Taskiem wallet if that is all you have.
- **When you change it:** payments asked for from then on go to the new account.
- **Who can change it:** an owner or an admin.
- **Where:** web, on the form, when payment is online. It is called **Payments connection** when you have more than Paystack, and **Paystack** when you do not.

### Deposit (per cent)

- **What it does:** asks for part of the price first.
- **Choices:** a whole number from 1 to 100. Empty or 100 is the full price.
- **Starts as:** empty.
- **When you change it:** new orders and bookings follow it. For an order, the deposit counts the delivery fee too. A deposit under ₦1 is not asked for.
- **Who can change it:** an owner or an admin.
- **Where:** web, on the form, when payment is online.

### Keep the deposit when a customer cancels a paid booking

- **What it does:** you keep what the customer paid when they cancel.
- **Choices:** on or off.
- **Starts as:** off. The money is then due back to the customer.
- **When you change it:** it counts for every booking cancelled from then on, also bookings made before.
- **Who can change it:** an owner or an admin.
- **Where:** web, on **Bookings**, when payment is online.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| "Your order {reference} is accepted. Pay {total} here within a day: {url}" | The customer | You accept an order that is paid after |
| "To keep your booking {reference}, pay {total} within a day: {url}" | The customer | You accept a booking that is paid after |
| "Payment received for {reference}. We will text you when it is ready to collect." or "We will deliver it soon." | The customer | An order you accepted is paid |
| "The payment link for {reference} has expired, so the order is cancelled." | The customer | They did not pay within a day. For a booking, also when they had to pay first |
| "Your order {reference} was not paid in full in time, so it is cancelled. The {paid} you paid will be sent back to you." | The customer | They paid only part and time ran out |
| "Send back {paid} for {reference}" | You, in Taskiem | The same. You must send the money back |
| "{left} is left to pay: {url}", after the words that the order is ready | The customer | You mark ready an order with only its deposit paid |
| "Your payment of {paid} for {reference} came after the order had closed. It will be sent back to you." | The customer | They paid too late |
| "{customer} paid {paid} for {reference} after it had closed. Send it back, then mark it refunded." | You, in Taskiem | The same |
| "Sorry, {reference} cannot go ahead: we cannot take payment online yet. Contact us directly to pay." | The customer | The account on the form stopped taking money |
| "Your payment of {total} will be refunded." | The customer | You decline an order they paid for |

Someone who must pay first for an order and does not pay in time gets no message. Their page says it expired.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Customers can't pay online yet. Connect Paystack, or set up your Taskiem wallet to receive money (Money), or take payment on delivery." | The account chosen on this form cannot take money. | Choose your wallet in **Payments connection**, or connect Paystack. |
| "Connect Paystack so customers can pay." | The form is on a Paystack account that is not connected. | Choose another account, or connect it. |
| "taking payment when customers order needs a verified business: ask for payment after you accept instead, or ask Taskiem to verify the business" | Taskiem has not verified your business. | Choose the first payment, or ask for verification. See Checks by Taskiem (`shop/checks-by-taskiem`). |
| "the … plan does not include payment when a customer orders; upgrade on the Billing page" | Your plan does not have it. | Ask for payment after you accept, or change your plan. |
| "The deposit is 1 to 100 per cent, or leave it empty for the full price." | The number is not allowed. | Type a whole number from 1 to 100. |
| "Your customer could not be sent a way to pay" on an order | You accepted, but there is no working account. | Take the money another way, or cancel the order. Then fix the account. |
| An order says **Part-paid** | Only the deposit came. | The rest is asked for when you mark the order ready. You can also collect it yourself and write it down. |
| "Your customer had no way to pay, so it was cancelled" on an order | The account on the form stopped taking money after you turned the form on. | Connect it again, or choose another account. Tell the customer to order again. |
| "{paid} came for {reference}, not counted" | Money came for an order that was paid already, or that had closed. | Look for it in **Money**. Send it back, or match it to what it was for. |

If you are a customer:

| What you see | Why | What to do |
| --- | --- | --- |
| "We are preparing your payment. This page will update in a moment." and it stays | The payment page could not be made. | Load the page again after a minute. If it stays, contact the business. |
| "The last account number has expired. If you already paid into it, this page will show your payment." | The time on the number passed. | If you have not paid, press **Get a new account number**. |
| "We could not get an account number just now. Please try again in a few minutes." | The bank did not give one. | Try again later. |
| "Too many account numbers were asked for this order. Please try again in an hour, or contact …" | You asked for many numbers. | Wait an hour, or contact the business. |
| "It was not paid for in time, so it was not sent to …" | You did not pay in time. | Order again. If you did send money, contact the business. |

## What it does not do

- It does not ask for the rest of a booking after its deposit. You collect it at the appointment. (For an order, a hire or a space it does.)
- It does not send bank transfer refunds. When you decline a paid order or booking, the money is due back. A card payment can be refunded through Paystack from Taskiem. A transfer you send back from your bank. See Cancelling and refunds (`orders/cancelling-and-refunds`).
- It does not take a fixed amount as deposit, only a percentage.
- It does not let you choose when customers pay on the hire, spaces, tickets, classes and quote forms. You choose only which account takes the money.
- It does not make linked businesses pay when they book in their chat with you.
- It does not set paying at the door. That tick is on the order form. See Order forms (`shop/order-forms`).

## Questions people ask

**Which is better, pay first or pay after I accept?**
After you accept is safer. You check that you can fill the order before money moves, so you give fewer refunds.

**Can customers pay by card?**
Only when the form uses Paystack. With the Taskiem wallet they pay by bank transfer.

**Is the item kept for the customer while they pay?**
Yes. The order or the time is held until the time on their page. If they do not pay, it is let go.

**The customer transferred late. Is the money lost?**
No. While the order is still open, it is counted even after the time on the account number passed. If the customer had to pay when ordering, the time ran out, and all the money comes within a day after that, the order goes ahead as if it was paid in time. In every other case, such as an order you accepted and they paid too late, or one you cancelled, the order shows **Refund due**: you and the customer are both told that the money must go back.

**What if I decline a booking that was paid for?**
The customer is told the payment will be refunded. The owner is asked "Refund the customer?" in **Approvals**. The total there is what they paid: only the deposit, if only the deposit was paid.

**What does Taskiem or Paystack charge for each payment?**
This page does not say. See Fees (`money/fees`).

## Related

- Order forms (`shop/order-forms`): every other choice on the forms.
- Open a Taskiem wallet to be paid into (`money/receive-money`): to open your wallet or connect a payment company.
- Cancelling and refunds (`orders/cancelling-and-refunds`): to give money back.
- Bookings (`shop/bookings`): to accept, move and cancel bookings.
- Events, classes, hire and spaces (`shop/events-classes-hire-and-spaces`): how those are paid for.
- Checks by Taskiem (`shop/checks-by-taskiem`): to have your business verified.
