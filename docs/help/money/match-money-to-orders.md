---
id: money/match-money-to-orders
title: Match money to orders
area: money
also_called: [match a payment to an order, order paid by transfer, customer paid for an order, which order is this money for, payment not matched, order still unpaid, part payment on an order, undo a match on an order, order paid but not showing]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money, orders]
on: [web, phone, chat]
sources: [web/src/pages/Invoices.tsx, web/src/lib/invoices.ts, web/src/lib/moneyincard.ts, web/src/pages/ChatAlerts.tsx, web/src/pages/ChatMoneyInCard.tsx, web/src/pages/StorefrontOrders.tsx, mobile/lib/chat/invoice_match.dart, mobile/lib/chat/money_in_card.dart, mobile/lib/chat/storefront_orders_page.dart, api/matching.go, api/money_unmatched.go, api/chat_money_in_card.go, api/chat_alerts.go, api/chat_order_paid.go, api/whatsapp_matching.go, engine/matching/matching.go, engine/matching/confirm.go, engine/matching/unmatched.go, engine/storefront/matched.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Match money to orders

## What it is

A customer may pay for an order by transfer to your bank, not through your page. The money comes in, but the order still looks unpaid. To match is to tell Taskiem "this money is for that order". The order then shows as paid.

When Taskiem thinks it knows the order, it asks you. You can also choose the order yourself. This page is about orders. Matching to invoices is on Match money to invoices (`invoices/match-money-to-invoices`).

### When Taskiem matches by itself

- Money paid through your page for an order, or into an account number made for that order, is matched to it. You do nothing.
- For other money, Taskiem looks at the amount, the order's number in the payment's reference, the payer's name if it knows it, and the day.
- It asks you, unless your business lets it match clear payments by itself. That choice is on Invoice settings (`invoices/invoice-settings`), and it covers orders too.

## When to use it

- A customer sent a transfer for an order, and the order is still not paid.
- Taskiem asks "Is this for order AD-3HZ8YY?"
- A customer paid part of an order, and then the rest.
- One transfer pays for an order and an invoice.
- Money was matched to the wrong order.

For cash the customer gave you for an order, use One order (`orders/one-order`) instead.

## Words you will see

- **To match**: money that came in and is not yet counted for anything.
- **May be for**: the invoice or order Taskiem thinks the money is for.
- **to pay**: what the order still asks for.
- **Same amount**: this order asks for exactly this money.
- **Money matched** (on the phone, **Money**): on an order, the payments counted for it.
- **Undo the match**: take a payment off the order.

## Where to find it

- **Web:** in the menu, under Money, choose **Invoices**, then **To match** at the top. The order's side is on the order's own page, under **Money matched**.
- **Phone:** tap the **Today** tab, then the **Money in today** amount, then **To match**. The order's side is on the order's own page, under **Money**.
- **Chat:** cards in your chat with Taskiem ask about money that came in. You can also type `order AD-3HZ8YY paid transfer` with your order's number.

## Who can use it

An owner, an admin, a shift manager and an operator can match money to an order and undo a match.

An operator cannot open orders. So an operator can match on **To match** and in chat, but can undo only with **Undo** in the chat, right on "Matched to order".

A cashier, an auditor and a viewer can look at **To match**, without buttons. A cashier who types `order AD-3HZ8YY paid transfer` is told "Only someone who manages" your business's "money can match a transfer to an order. You can mark it paid in cash."

The **Money and invoices** and **Orders** parts of Taskiem must be on for your business. An owner turns them on, on the web, in **Settings**, **What your business uses**.

Taskiem must know the money came in: from a payment company you connected, from a bank statement you added, or because someone wrote it down. Payment companies, WhatsApp and Telegram may not be on yet for every business.

## How to

### Match a payment to an order

An order takes only what it still asks for. If the payment is more, the rest stays in **To match**, and Taskiem tells you how much.

**On the web**

1. In the menu, under Money, choose **Invoices**, then **To match**.
2. Find the payment by its amount, day and reference.
3. If the right order is under **May be for**, press **Match** beside it.
4. If not, press **Match to another invoice or order…**. Under **Invoice or order**, choose the order, such as "Order AD-3HZ8YY · ₦9,500 to pay". Press **Match to this one**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **To match**.
2. Find the payment.
3. If the right order is under **May be for**, tap **Match**.
4. If not, tap **Another invoice or order**, choose the order, and tap **Match to this one**.

**In chat**

1. Find the card about the money in your chat with Taskiem.
2. If it asks "Is this for order AD-3HZ8YY" (on the phone, "Is it for this?"), tap **Yes, AD-3HZ8YY**.
3. If it shows orders under **May be for**, press **Match** beside the right one. On the phone, tap the order.
4. If the order is not there, tap **Which is it for?** or **Another invoice**. A list asks "What does it pay?" Search by the order's number or its amount, and tap the order.

You can also type `order AD-3HZ8YY paid transfer`. Taskiem looks for a transfer of exactly that amount and asks you before it uses it.

**What happens next:** the page says, for example, "₦9,500 matched to order AD-3HZ8YY. If that is wrong, undo it on the order." The chat says "Matched to order AD-3HZ8YY. It is now paid." The order shows **Paid**, and the payment leaves **To match** when nothing of it is left. A customer who ordered in a WhatsApp chat or in the Taskiem app is sent a receipt.

**To undo it:** open the order and use **Undo the match**. If you matched from a card in chat, tap **Undo** beside "Matched to order".

### Say that the money is not for that order

**On the web**

1. Open **Invoices**, then **To match**, and find the payment.
2. Press **Not this one** beside the order.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Not this one**.

**In chat**

Tap **No** on the card that asks about the payment.

**What happens next:** Taskiem says "Order AD-3HZ8YY will not be suggested for this payment again." In chat it says "Not for order AD-3HZ8YY. It waits in To match." The money stays in **To match**. The page may still say it could be for that order. The customer is not told.

**To undo it:** the suggestion does not come back. If it was right after all, choose the order yourself.

### Match a part payment to an order

Use this when a customer sends less than the order asks, and the rest later.

**On the web**

1. Open **Invoices**, then **To match**, and find the first payment.
2. Press **Match to another invoice or order…**, choose the order, and press **Match to this one**.
3. When the rest comes, do the same with that payment.

**On the phone**

1. Open **To match** and find the first payment.
2. Tap **Another invoice or order**, choose the order, and tap **Match to this one**.
3. When the rest comes, do the same with that payment.

**In chat**

On the payment's card, tap the order, or find it with **Which is it for?** or **Another invoice**. Do the same with the rest. If you type `order AD-3HZ8YY paid transfer`, only a payment of exactly what the order still asks is found.

**What happens next:** the order waits for the rest. In the list of orders to match, it now asks for less, such as "₦5,500 to pay". The order's own page says, for example, "₦5,000 paid, ₦5,500 still to pay", and lists the part under **Money matched** with the name of who matched it. It turns to **Paid** when the parts add up to the whole.

**To undo it:** open the order and use **Undo the match** on each part. If the order was **Paid** and what is left on it is not enough, it goes back to unpaid and asks for the rest.

### Match a payment that is more than the order

Use this when one transfer pays for an order and something else, or when a customer sent too much.

The quick way is to match the payment to the order as usual. The order takes what it asks, such as ₦9,500 of ₦50,000. The other ₦40,500 stays in **To match** for you to match again or to say what it was. Use the steps below when you want to share the money out yourself, in one go.

**On the web**

1. Open **Invoices**, then **To match**, and find the payment.
2. Press **Match to another invoice or order…**, then **Split by hand across several…**.
3. Tick the order. In the box that opens, type only what the order asks, such as 9500.
4. Tick any other invoice or order the money is for, and type its part.
5. Read the line below. It says how much is left to match afterwards.
6. Press **Match these parts**.

**On the phone**

1. Open **To match** and find the payment.
2. Tap **Another invoice or order**, then **Split by hand across several…**.
3. Tick the order and type only what it asks. Do the same for anything else the money is for.
4. Tap **Match these parts**.

**In chat**

You cannot type the parts in chat. But you can tap the order on the card: it takes what it asks, and Taskiem says how much is left to match.

**What happens next:** Taskiem says, for example, "Matched in parts: INV-0003 ₦5,000, order AD-3HZ8YY ₦9,500. ₦5,500 is left to match." What is left waits in **To match**. Taskiem does not send money back to the customer.

**To undo it:** open the order and use **Undo the match**. Undo an invoice's part on the invoice.

### Undo a match on an order

No money is sent to anyone. The money goes back to **To match**.

**On the web**

1. In the menu, choose **Orders**, then press the order's number.
2. Under **Money matched**, press **Undo the match** beside the payment.
3. A box asks if you are sure. Press **OK**.

**On the phone**

1. Tap the **Orders** tab, then tap the order.
2. Under **Money**, tap **Undo the match**.
3. Tap **Undo the match** again, or **Keep it** to stop.

**In chat**

If you matched it from a card, find "Matched to order" and tap **Undo**. It is undone at once, with no question, however long ago it was. If you typed `paid transfer`, there is no **Undo** in the chat. Open the order.

**What happens next:** you see "Match undone". The payment stays on the order, marked **Undone**. The order goes back to unpaid when the money still on it does not cover it. A customer who was sent a receipt is told it was voided.

**To undo it:** match the money to the order again.

## Every setting

This page has no settings of its own. Whether Taskiem matches clear payments by itself is on Invoice settings (`invoices/invoice-settings`).

## Messages it sends

- **To people who can match money:** cards in their chat with Taskiem, such as "₦9,500 came in" and "A payment of ₦9,500 is not matched yet". In WhatsApp or Telegram, if linked: "Is this for storefront order AD-3HZ8YY", with **Yes, match** and **No**.
- **To the customer:** a receipt when money is matched, and a message that it was voided when you undo. Both go only to a customer who ordered in a WhatsApp chat or in the Taskiem app. Saying that money is not for an order sends nothing.

## If something goes wrong

### The match was refused

| Taskiem says | What to do |
| --- | --- |
| "AD-3HZ8YY is already paid, and asks for nothing more" | Open the order and look at **Money matched**. If the wrong money is on it, undo that first. |
| "AD-3HZ8YY is not waiting for a payment", and its status | The order was cancelled, declined or refunded, or must be accepted first. |
| "Choose the invoice or order this payment is for." | Choose one in the list. |
| "The parts add up to ₦14,500, more than the ₦5,500 left of this payment." | Make the parts smaller. |
| "only money received and settled, with its amount, can be matched to an invoice or order" | The money has not arrived yet, or it failed. |
| "No transfer of ₦9,500 has come in yet for AD-3HZ8YY. When it comes, it is matched to the order." | In chat, only the exact amount is found. For another amount, use **To match**. Taskiem does not mark the order by itself later unless the business lets it match clear payments: look again when the money comes. |

### The order is not in the list

- It is paid, cancelled, declined, expired or refunded.
- The customer pays online after you accept, and you have not accepted it yet.
- It is an order between businesses that is waiting for payment. It is paid through its invoice.
- The money is in another currency. Only naira can be matched.

### Undo the match was refused, or is not there

| Taskiem says | What to do |
| --- | --- |
| The order "went on with this payment" | Work on the order has started because it was paid. Cancel or refund the order instead. |
| The order "was waiting for its checkout payment, which this payment completed" | Cancel or refund the order instead. |
| The order "has moved on" and "cannot go back to unpaid" | It is too late. Cancel or refund the order instead. |

If the button is not there, it is too late, or your role cannot undo a match.

### The order took more money than it cost

This can be so for an order matched before 29 December 2026, or when the customer paid too much on your page itself. For a match you made, undo it and match the money again: the order then takes only what it asks.

### I took off a part and the order still says Paid

The money that is left on it covers the whole order. Look under **Money matched** on the order.

### The money came but there is nothing in To match

Taskiem has not heard of it. Add your bank statement, or check that your payment company is connected. It may also be matched already: look for it in **Money**, **Transactions**.

### Taskiem did not suggest the order

- The amount is different, and the order's number is not in the reference.
- The money is on a bank statement with the same day as the order. A statement has no time, so Taskiem thinks the money came before the order. Match it yourself.
- You pressed **Not this one** before.

### Taskiem does not explain what you see

Ask a person at Taskiem: open **Help** in the web menu or in the app's Settings, or type `talk to a person` in your chat with Taskiem. Give the order's number and the amount.

## What it does not do

- It does not send extra money back to a customer.
- You cannot type how much of a payment goes to an order in chat.
- It does not match money in another currency.

## Questions people ask

**A customer says they paid for an order. How do I check?** Look in **To match** for the amount. If it is not there, Taskiem has not seen it. Check your bank.

**Can I mark the order paid without the money?** Only for cash, in chat. A transfer must have come in first.

**The customer paid ₦20,000 for an order of ₦9,500. What do I do?** Match it to the order. The order takes ₦9,500, and ₦10,500 waits in **To match**.

**Two customers paid the same amount for two orders. Which is which?** Taskiem may suggest both orders. Check your bank for who paid, then choose.

**Can my cashier do this?** No. A cashier can only mark an order paid in cash.

## Related

- Match money to invoices (`invoices/match-money-to-invoices`): the same for invoices, and everything else on **To match**.
- One order (`orders/one-order`): the order's own page, and marking it paid in cash.
- Cancelling and refunds (`orders/cancelling-and-refunds`): when it is too late to undo a match.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): money that is for no order and no invoice.
- Leaks (`money/leaks`): money nobody matched for more than a day.
