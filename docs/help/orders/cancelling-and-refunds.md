---
id: orders/cancelling-and-refunds
title: Cancelling and refunds
area: orders
also_called: [cancel an order, stop an order, give money back, return payment, refund a customer, reverse a payment, refund due, mark refunded, pay a customer back, money back]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontOrders.tsx, web/src/pages/ChatPageOrderCard.tsx, web/src/pages/PaySheet.tsx, web/src/lib/orders.ts, web/src/pages/Approvals.tsx, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/page_order_card.dart, mobile/lib/chat/order_pickers.dart, api/server.go, api/auth.go, api/storefront_bookings.go, api/whatsapp_bookings.go, api/chat_order_steps.go, api/chat_actions.go, api/order_refund_due.go, api/payments.go, connectors/storefront/storefront.go, engine/storefront/refunds.go, engine/storefront/transfers.go, engine/storefront/refund_payment.go, engine/storefront/orders.go, engine/lang/messages/en.json, templates/library/storefront-order.json]
verified: fe8e1865f
---

# Cancelling and refunds

## What it is

Cancelling stops an order you had accepted. The customer is told. If they had paid, you owe them their money, and the order says **Refund due** until it is sent back.

Cancelling never sends the money back by itself. How the money goes back depends on how the customer paid:

| The customer paid | What Taskiem does | What you must do |
| --- | --- | --- |
| By card, through your Paystack page | Sends the money back through Paystack when you ask it to, and tells the customer | Press **Refund through Paystack** and confirm. Have enough money in your Paystack balance |
| By bank transfer | Records it and tells the customer, after you say it is sent. It cannot take the transfer back | Send the money from your bank, then press **Mark refunded** |
| In cash | Records it and tells the customer, after you say it is given back | Give the cash back, then press **Mark refunded** |

## When to use it

- You accepted an order and can no longer make or deliver it.
- The customer has changed their mind and asks you to stop the order.
- An accepted order is waiting for a payment that will not come.
- You declined an order that was already paid, and the money must go back.
- An order says **Refund due** and you want to finish it.

## Words you will see

- **Cancel order**: stop an order you had accepted.
- **Cancelled**: the order is stopped and no money is owed back.
- **Refund due**: the order is stopped and you owe the customer their money.
- **Refund through Paystack**: send a card payment back to the customer's card.
- **Paystack balance**: the money you have in Paystack that has not yet been paid to your bank. Refunds come out of it.
- **Pay it back**: pay the customer's bank account from Taskiem, for an order that was not paid by card.
- **Mark refunded**: tell Taskiem you have already sent the money back yourself.
- **Refunded**: the money was sent back, or someone said it was.
- **Refund the customer?**: a request on the **Approvals** page after a paid order is declined.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders** and press the order's number. To see every order whose money is due back, press **All customer orders** and choose **Refund due** under **Show**.
- **Phone:** tap the **Orders** tab and tap the order. To see every order whose money is due back, open your chat with Taskiem, type `menu`, tap **Orders**, then **Refund an order**.
- **Chat:** in your chat with Taskiem, type `cancel order`, `refund` or `refunded` and the order number.

## Who can use it

| To do this | Who can |
| --- | --- |
| Cancel an order | An owner, an admin, a shift manager and a cashier, for orders of the places they work at |
| Refund a card payment through Paystack | An owner or an admin |
| Mark an order refunded | An owner or an admin |
| Pay the customer's bank account with **Pay it back** | An owner who may make payments |
| Answer **Refund the customer?** on the Approvals page | The people your business chose to accept orders: the owner, unless that was changed |

A role of your own making can also cancel if it includes looking after orders, and can refund if it includes managing your shop.

On the web, a cashier or a shift manager sees **Refund through Paystack** and **Mark refunded**, but pressing them only shows "requires storefront.manage". Ask an owner or an admin.

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**. Paying by card, your shop page, WhatsApp, text messages and email may not be on yet for every business.

## How to

### Cancel an order

Cancelling cannot be undone, and the customer is told at once. You can cancel an order that is accepted, waiting for payment or paid. A new order is declined instead. A finished order cannot be cancelled.

**On the web**

1. In the menu, choose **Orders** and press the order's number.
2. If a rider has the order, press **Take it back** first. **Cancel order** does not show while a rider has it.
3. Press **Cancel order**. A box asks you to be sure.
4. Press **OK**. You see "Cancelled. The customer is told." If you changed your mind, press **Cancel** in the box.

**On the phone**

1. Tap the **Orders** tab and tap the order.
2. If a rider has the order, tap the three dots at the top and take it back first.
3. At the bottom of the page, tap **Cancel order**.
4. The phone asks you to be sure. Tap **Cancel order**, or **Keep it** if you changed your mind. You see "Cancelled. The customer is told".

You can also cancel from the order's card in the chat with Taskiem: tap the three dots on the card, then **Cancel order**.

**In chat**

1. In your chat with Taskiem, type `cancel order` and the number, for example `cancel order AD-3HZ8YY`.
2. Taskiem repeats the items and the total and asks you to confirm. Tap **Yes**, or **Cancel** to stop. You see "Order AD-3HZ8YY is cancelled."

Chat says "is cancelled" even when money is due back. If the customer had paid, open the order and look for **Refund due**. If the order was not accepted yet, Taskiem asks to decline it instead.

**What happens next:** the customer is told you cannot take the order. If they had paid, they are also told that their payment will be refunded, and the order says **Refund due**. If nothing was paid, it says **Cancelled**. If you count stock, the items go back on your stock.

**To undo it:** you cannot bring a cancelled order back. Ask the customer to order again, or make a new order for them on the phone.

### Refund a card payment

Taskiem sends back, through Paystack, all the money you still owe the customer for this order. It comes out of your Paystack balance. It cannot be undone, and the customer is told. If you already gave some back for an item you took off the order, only the rest is sent, even though the page still shows the first amount.

**On the web**

1. Open the order. It says **Refund due** and how much.
2. Press **Refund through Paystack**. A box shows the amount.
3. Press **OK**. You see "Refunded".

**On the phone**

1. Open the order.
2. Tap **Refund through Paystack**. The phone shows the amount.
3. Tap **Refund now**, or **Not now** to stop. You see "Refunded".

You can also start from the chat: type `menu`, tap **Orders**, then **Refund an order**, then the order. The button shows the amount.

**In chat**

1. In your chat with Taskiem, type `refund` and the number, for example `refund AD-3HZ8YY`.
2. Taskiem shows the amount and asks you to confirm. The button that says yes is called **Yes, save draft**. It is the right one, and it sends the money, not a draft.
3. Tap it. You see "The refund of ₦9,500 for AD-3HZ8YY has been started. The customer will be told."

**What happens next:** the order says **Refunded**. The customer is told the refund has started and reaches them in about 5 to 10 working days. You do not need to press **Mark refunded**.

**To undo it:** it cannot be undone. If you refunded by mistake, ask the customer to pay again.

If you prefer, you can refund the customer inside Paystack yourself. Then come back and press **Mark refunded**. Do not do both.

### Give back a bank transfer

Taskiem cannot pull a bank transfer back. You send the money from your own bank, then tell Taskiem. Marking it refunded cannot be undone, and the customer is told, so send the money first.

**On the web**

1. Open the order. It says **Refund due** and how much.
2. Ask the customer which bank account to send it to. Send the money from your bank.
3. Press **Mark refunded**. A box reminds you to do this only once you have sent the money.
4. Press **OK**. You see "Marked refunded".

**On the phone**

1. Open the order and see how much is owed.
2. Send the money from your bank.
3. Tap **Mark refunded**. The phone asks if you have sent it. Tap **Mark refunded**, or **Not yet**.

You can also type `menu` in the chat with Taskiem, tap **Orders**, then **Refund an order**, then the order. There you can say how you sent it, under **How did you send it?**: **Bank transfer**, **Cash** or **Other**.

**In chat**

1. Send the money from your bank.
2. In your chat with Taskiem, type `refunded` and the number, for example `refunded AD-3HZ8YY`.
3. Taskiem asks you to confirm. The button that says yes is called **Yes, save draft**. Tap it. You see "AD-3HZ8YY is marked refunded (₦9,500). The customer is told."

**What happens next:** the order says **Refunded**. The customer is told the money has been sent back, and to contact you if it has not reached them. Taskiem does not check your bank. It takes your word.

**To undo it:** it cannot be undone. If you marked it too early, send the money now.

### Give back cash

Taskiem cannot give cash back. You do that, then tell Taskiem. Marking it refunded cannot be undone, and the customer is told, so give the cash first.

The order's page may say "They paid by bank transfer, so send it back from your bank" even when the customer paid cash. It is the same amount. Give it back in the way you agree with the customer.

**On the web**

1. Open the order. It says **Refund due** and how much.
2. Give the customer their cash, or send it to their bank account.
3. Press **Mark refunded**, then **OK**. You see "Marked refunded".

**On the phone**

1. Open the order and see how much is owed.
2. Give the customer their cash.
3. Tap **Mark refunded**, then **Mark refunded** again to confirm.

**In chat**

1. Give the customer their cash.
2. Type `refunded` and the number, for example `refunded AD-3HZ8YY`.
3. Tap **Yes, save draft**. That is the yes button here.

**What happens next:** the order says **Refunded**, and the customer is told the money has been sent back to them.

**To undo it:** it cannot be undone.

### Pay a customer back from Taskiem

**Pay it back** sends real money from your business to the customer's bank account. It shows only to an owner who may make payments, and only when the order was not paid by card. Your business must have a way to pay from Taskiem. A payment that has gone cannot be called back.

**On the web**

1. Open the order that says **Refund due**.
2. Press **Pay it back**. A box called "Pay back" and the order number opens with the amount filled in.
3. Check the amount.
4. Type the customer's account number and choose their bank. Check that the name shown is your customer's.
5. Follow the steps to confirm, as for any payment.

**On the phone**

1. Open the order that says **Refund due**.
2. Tap **Pay it back**. The amount is filled in. Check it.
3. Type the customer's account number and choose their bank. Check the name.
4. Follow the steps to confirm.

**In chat**

You cannot start this from chat. Open the order on the web or the phone.

**What happens next:** when the payment has gone through, Taskiem marks the order **Refunded** and tells the customer. The box says "Then mark the order refunded." Look at the order first. If it already says **Refunded**, there is nothing more to do.

**To undo it:** a payment that has gone cannot be undone.

### Answer "Refund the customer?"

When a customer's order was already paid and you decline it, a request called **Refund the customer?** waits for 72 hours. It does not come when you cancel an order you had accepted.

**On the web**

1. In the menu, choose **Approvals**.
2. Find the card that says **Refund the customer?**
3. Press **Approve** to refund a card payment now. Press **Reject** if you will refund the customer yourself.
4. Press **Confirm**.

**On the phone**

The phone has no Approvals page. Open the order and refund it there.

**In chat**

In WhatsApp or Telegram, type `approvals`. The request comes with **Approve** and **Reject**. These buttons do not ask again.

**What happens next:** for a card payment, approving sends the money back through Paystack and the customer is told. For a bank transfer or cash, approving sends no money. The order stays **Refund due** with a note telling you to send the money and then mark it refunded. If you reject, or nobody answers in 72 hours, the order stays **Refund due**.

**To undo it:** a card refund cannot be undone. If you rejected, you can still refund from the order.

## Every setting

There is nothing to set up for cancelling and refunds. To refund card payments from Taskiem, your business must take card payments through Paystack.

## Messages it sends

**To the customer**

| When | What they are told |
| --- | --- |
| You cancel an order that was not paid | "Sorry, we cannot take your order AD-3HZ8YY." |
| You cancel an order that was paid | "Sorry, we cannot take your order AD-3HZ8YY. Your payment of ₦9,500 will be refunded." |
| You refund a card payment through Taskiem | "Your refund of ₦9,500 for AD-3HZ8YY has been started. It reaches you in about 5 to 10 working days." |
| You mark an order refunded, or **Pay it back** goes through | "Your payment of ₦9,500 for AD-3HZ8YY has been sent back to you. Contact us if it has not reached you." |

You cannot turn these off. The customer is not told why you cancelled, so call or write if they should know.

**To your business**

If a customer paid only part of an order and it closed before the rest came, the people who manage your shop get a notification: "Send back ₦3,000 for AD-3HZ8YY". They get one too if a share of the money comes after the order has closed.

## If something goes wrong

### I can't see the button

- No **Cancel order**: the order may still be new (decline it instead), finished, or with a rider (take it back first).
- No refund buttons on the phone: your role cannot refund. Ask an owner or an admin.
- No **Pay it back**: only an owner who may make payments sees it, and only when the order was not paid by card.
- No refund buttons at all: the order is not **Refund due**. A finished order has no refund in Taskiem. Send the money back yourself.

### Cancelling was refused

| What it says | What to do |
| --- | --- |
| "This order is still to accept: decline it instead." | Decline it from **To accept**. |
| "This order is" and "already.", such as "This order is cancelled already." | It is finished. Nothing to cancel. |
| "This order can't be cancelled now: it is price_changed." | The order is waiting for the customer to agree new prices. The button shows but does not work yet at this step. Wait for the customer's answer, or call them. |
| "A booking is cancelled from Bookings." | Open **Bookings** and cancel it there. |
| "A linked business's order is cancelled from the order itself." | Press **Open the linked order** and cancel it there. |
| "Order AD-3HZ8YY is completed: it can't be cancelled here." (in chat) | It has moved past cancelling. |

### The refund was refused

| What it says | What to do |
| --- | --- |
| "requires storefront.manage" or "Changing bookings needs the storefront permission (storefront.manage)." | Your role cannot refund. Ask an owner or an admin. |
| "Paystack did not refund AD-3HZ8YY" and a reason, or a note on the order "The refund could not be made" | The money has not gone and is still due. Check your Paystack balance, then try again, or refund it inside Paystack and press **Mark refunded**. |
| "AD-3HZ8YY was paid by bank transfer, so Taskiem cannot send it back." | Send it from your bank, then type `refunded` and the number. |
| "AD-3HZ8YY was not paid by card, so Taskiem cannot send it back." | Give the money back yourself, then type `refunded` and the number. |
| "There is no payment to refund for AD-3HZ8YY." | The order is not **Refund due**. It may be refunded already. |
| The order "owes its customer ₦9,500 back: pay no more than that." | You typed more than is owed in **Pay it back**. Type the amount it names. |
| The order's "refund is already on its way, or paid." | Someone has already paid it from Taskiem. Do not send it again. |
| "Something went wrong on our side." and a reference | Open the order again before you try again. If it says **Refunded**, stop. If it still says **Refund due**, try again later. |

### The customer paid only part, and the page shows the whole total

The order's page can show the whole total as due back, and offer **Refund through Paystack**, when only part was paid. Send back only what was paid. To see the right amount, type `refund` and the order number in your chat with Taskiem. It answers with what is owed. An order paid in more than one part cannot be refunded through Paystack from Taskiem, so send each part back to the person who paid it, then press **Mark refunded**.

### The customer says the refund has not come

- Card: it takes about 5 to 10 working days. After that, check the refund in Paystack.
- Bank transfer: check in your bank that it left your account, and which account it went to.
- If someone pressed **Mark refunded** before sending the money, the money is still with you. Send it.

### If you are a customer: my money has not come back

1. Read the last message about your order. If you paid by card, a refund goes back to the card you paid with. It takes about 5 to 10 working days from when you are told it has started.
2. If you paid by bank transfer or in cash, the business sends the money back itself. It may ask you which bank account to use.
3. If you were told the money was sent and it has not reached you, contact the business you ordered from and give your order number. The business holds the money, not Taskiem.

There is no button for you to cancel an order on the business's page. Contact the business and ask.

## What it does not do

- Cancelling does not send any money back.
- Taskiem does not take back a bank transfer or cash.
- It does not check that you really sent money you marked as refunded.
- You cannot refund only part of a card payment from here. The whole of what is left is sent.
- There is no refund button on a finished order.
- The screens have no place to write why you cancelled, and the customer is not told why.
- You cannot undo a cancel, a refund or **Mark refunded**.

## Questions people ask

**Does cancelling refund the customer?** No. It marks the money as due back. You then refund it.

**Can my cashier cancel an order?** Yes. But a cashier cannot refund it or mark it refunded. An owner or an admin does that.

**How long does a card refund take?** About 5 to 10 working days after you start it.

**Where does the refund money come from?** For a card payment, from your Paystack balance. For a transfer or cash, from you.

**I pressed Mark refunded by mistake. What do I do?** It cannot be undone, and the customer was told. Send the money now.

**What is the difference between Refund through Paystack and Mark refunded?** The first sends the money. The second sends nothing. It only records that you have sent it.

**The chat button says "Yes, save draft". Is that right?** Yes. It is the yes button for refunds in chat, and it does the refund.

**Can I refund an order the customer already received?** Not in Taskiem. Send the money back yourself.

**Can the customer cancel by themselves?** Not on your page. They ask you.

## Related

- One order (`orders/one-order`): opening an order and undoing a wrong match.
- Accepting and declining orders (`orders/accepting-and-declining`): saying no to a new order.
- Moving an order on (`orders/moving-an-order-on`): what to do with an order you can make.
- What customers are told (`orders/what-customers-are-told`): every message a customer gets.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): cancelling an order from a linked business.
