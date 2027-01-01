---
id: linked/credit-and-settings
title: Letting a business pay later
area: linked
also_called: [credit, sell on credit, credit limit, pay later, who can pay later, terms, days to pay, buy now pay later, customer credit, give credit, raise the invoice, no limit, over their limit, past their credit limit, accept their orders by themselves]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [links, orders]
on: [web, phone, chat]
sources: [api/link_pay_later.go, api/link_credit.go, api/link_orders.go, api/link_accept.go, engine/links/paylater.go, engine/links/credit.go, engine/links/accept.go, engine/links/orders.go, engine/stock/pay_how.go, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/PayLater.tsx, web/src/lib/paylater.ts, web/src/lib/orderpay.ts, web/src/lib/statements.ts, web/src/pages/TradeOrders.tsx, mobile/lib/chat/pay_later_page.dart, mobile/lib/chat/orders_settings.dart, mobile/lib/chat/trade_orders_page.dart, mobile/lib/chat/order_pay_words.dart]
verified: 498722b4b
---

# Letting a business pay later

## What it is

A linked business that orders from you pays as soon as you accept the order. You can choose to let one you trust pay later instead. It gets the goods first, then your invoice, and pays within the days you give.

You choose how much each business may owe you: a limit, or no limit.

This is only for businesses you are linked with. For other customers, see Who owes you.

## When to use it

- A business that buys from you often asks for time to pay.
- You want to change how much a business may owe you, or how many days it has.
- You want a business to pay at once again.
- An order says it is over their limit and you must decide.

## Words you will see

- **Can pay later**: they get the goods first and pay after.
- **Pay now**: they pay as soon as you accept the order.
- **Limit**: the most they may owe you.
- **left**: how much of the limit they can still use.
- **Set a limit** or **Need a limit**: you let them pay later but chose no limit yet. Their orders wait for you.
- **Raise the invoice**: when Taskiem makes the invoice for their order.

**What they owe** here is every invoice they have not fully paid, plus every order you accepted for them to pay later and have not invoiced yet.

## Where to find it

- **Web:** in the menu, under Selling, choose **Orders**, then **Settings** at the top. Find **Who can pay later**.
- **Phone:** tap the **Orders** tab, then the gear at the top, then **Who can pay later**.
- **Chat:** you cannot do this by typing to Taskiem.

The same settings are on the page of any order from that business, under its name and "orders", such as **Rivers Foods Ltd's orders**.

## Who can use it

**To see and change it:** an owner or an admin.

**Others:** on the web they see "Only an owner or an admin can choose who pays later." On the phone it does not show. A shift manager and an operator are not enough. Staff who work the orders still see on an order that it is over the business's limit, and can accept it.

**The other business** sees its days to pay, its limit and what is left on its own statement with you.

**Linked businesses** and **Orders** must both be on under **Settings**, **What your business uses**.

## How to

### Let a business pay later

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Who can pay later**, press **Let a business pay later**. If some can already, it says **Let another business pay later**.
3. Choose the business. **Can pay later** is already on.
4. Under **Up to how much**, choose **A limit** and type it, or choose **No limit**.
5. Type the **Days to pay** if you want, from 0 to 365.
6. Press **Save**.

**On the phone**

1. Tap the **Orders** tab, then the gear at the top.
2. Tap **Who can pay later**, then **Let a business pay later**, or **Let another business pay later**.
3. Tap the business.
4. Under **Up to how much**, tap **A limit** and type it, or tap **No limit**.
5. Type the **Days to pay** if you want.
6. Tap **Save**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** a line goes into the chat between you, such as "Ada's Kitchen lets you pay later: up to ₦100,000, 14 days to pay". When they next order from you, they can choose to pay later. Orders of theirs that are waiting are looked at again.

**To undo it:** turn **Can pay later** off.

### Change the limit or the days

**On the web**

1. In the menu, choose **Orders**, then **Settings**.
2. Under **Who can pay later**, press the business.
3. Change the limit or the days, then press **Save**. Under the limit you see what they owe now and what would be left.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Who can pay later**.
2. Tap the business, change the limit or the days, then tap **Save**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** a line in the chat tells them the new terms. Invoices already sent keep their due date. If you raise the limit, an order that was over it stops being over.

**To undo it:** type the old numbers and save again.

### Make a business pay at once again

**On the web**

1. In the menu, choose **Orders**, then **Settings**, then the business under **Who can pay later**.
2. Turn off **Can pay later**.
3. Read the question. It says how much they still owe you. Press **Stop it**.

**On the phone**

1. Tap the **Orders** tab, then the gear, then **Who can pay later**, then the business.
2. Turn off **Can pay later**, then tap **Stop it**. To leave it, tap **Keep it**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** new orders are paid as soon as you accept them. What they owe already stays owed, on the same due dates. The days you gave them no longer count: an invoice you write to them without a due date takes your usual one. A line in the chat tells them.

**To undo it:** turn it on again, choose a limit and save.

### Answer an order that is over their limit

The order says, for example, "This order is ₦14,000 over Rivers Foods Ltd's limit, so it waits for you."

**On the web**

1. Open the order from the bell or from **Orders**.
2. Press **Accept** if you agree to be owed more than the limit. Press **Change** or **Decline** if not.

**On the phone**

1. Open the order.
2. Tap **Accept**, **Change** or **Decline**.

**In chat**

Press **Accept** or **Decline** on the order's card in your chat with the business. You cannot do it by typing, and you cannot change the order there.

**What happens next:** if you accept, they pay later as agreed, though they are over the limit. If you do nothing, the order goes on waiting. When they pay enough of their bills, it stops being over the limit. Taskiem looks about once an hour. If you accept every order by itself, it is then accepted. If not, you still have to accept it.

**To undo it:** cancel the order. See Cancelling and refunds.

## Every setting

### Can pay later

- **What it does:** says whether this business pays before or after it gets the goods.
- **Choices:** on: they get the goods first, then pay. Off: they pay as soon as you accept.
- **Starts as:** off, for every business.
- **When you change it:** turned on, it counts only after you choose a limit and press **Save**. Turned off, it stops at once after you press **Stop it**.
- **Who can change it:** an owner or an admin.
- **Where:** **Orders**, **Settings**, **Who can pay later**, the business. Or any of its orders.

### Up to how much

- **What it does:** says the most this business may owe you.
- **Choices:** **A limit**, any amount above ₦0, or **No limit**.
- **Starts as:** nothing chosen. You must choose one before you can save.
- **When you change it:** new orders are checked against it, and waiting ones again. An order that takes them past it is never accepted by itself. You can still accept it.
- **Who can change it:** an owner or an admin.
- **Where:** the business's page, after **Can pay later** is on.

### Days to pay

- **What it does:** sets the due date of each invoice to this business, counted from the day of the invoice.
- **Choices:** 0 to 365 days. 0 means the same day.
- **Starts as:** empty, which means your usual due date for invoices.
- **When you change it:** new invoices follow it. It also counts for an invoice you write to them yourself without a due date, while they can pay later. Invoices already sent do not change.
- **Who can change it:** an owner or an admin.
- **Where:** the business's page, after **Can pay later** is on.

### Raise the invoice

- **What it does:** says when Taskiem makes the invoice for an order they pay later.
- **Choices:** **Once the delivery is received**, or **When I accept an order**.
- **Starts as:** **Once the delivery is received**.
- **When you change it:** it is saved at once, without **Save**.
- **Who can change it:** an owner or an admin.
- **Where:** the business's page, after **Can pay later** is on.

### Accept their orders by themselves

- **What it does:** an older switch that accepted this one business's orders without you. One switch in Orders settings now does it for every business.
- **Choices:** you can only turn it off.
- **Starts as:** you see it only if it was on before, with the day it ends.
- **When you change it:** once off, it cannot be turned on again here. After the day shown, it stops for good. Use **Auto-accept** in Orders settings.
- **Who can change it:** an owner or an admin.
- **Where:** the business's page, under **Can pay later**.

## Messages it sends

These show in the bell. They also come on WhatsApp, Telegram or Slack to those who linked one. These may not be on yet for every business.

- **To your staff who work the orders:** "Rivers Foods Ltd's order P-UBTGQT is over their limit", with your limit and what they owe.
- **To the business that ordered**, to those who may manage its invoices: "Order P-UBTGQT waits: over your credit limit". It says to pay their bills or ask you to accept.
- **To the business that ordered:** "Order P-UBTGQT is within your credit limit", when it is no longer over. If you do not accept every order by itself, it says that you still have to accept it.
- **To you:** "One switch for every order", if you still use the older switch for one business. It is also a card in your chat with Taskiem, with **Open Orders settings**.
- **In the chat between you:** a line each time you let them pay later, change the limit or the days, or stop it.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Choose a limit or No limit to save." | Choose **A limit** and type it, or choose **No limit**. |
| "A limit in naira, like 500,000." | Type an amount above 0, in numbers. |
| "From 0 to 365 days." | Type a whole number from 0 to 365, or leave it empty. |
| "No business that buys from you is linked yet." | Link with the business first, as **They buy from us** or **Both**. |
| "Every business linked to you can pay later already." | Open the business in the list to change it. |
| "This business is not linked to you any more." | Link with it again. |
| "Only an owner or an admin can choose who pays later." | Ask an owner or an admin. |
| "No limit set. Their orders wait for you." | Open the business and choose a limit or **No limit**. |
| "There is no page at this address." after **Linked businesses** in the list | Open **Chat**, the three dots, then **Linked businesses**. |
| I can't see the business in the list | It is not linked, or you linked it as **They supply us** and it has not ordered from you. |

## What it does not do

- It does not let customers who are not linked businesses pay later. Write those debts down under Who owes you.
- It does not lend you money or pay you for them. You carry the debt until they pay.
- It does not add a charge for paying late.
- It does not send reminders about late invoices by itself. That needs an automation your business sets up.
- It does not stop you from accepting an order over the limit.

## Questions people ask

**What should the limit be?** Taskiem cannot tell you. Choose what you can afford to wait for.

**They paid part of a bill. Does it help?** Yes. What they owe goes down, so more of the limit is left.

**Why is less left than the invoices show?** Orders you accepted and have not invoiced yet count too.

**Does the business know its limit?** Yes. A line in the chat tells it, and it is on their statement with you.

**Can I give one business 7 days and another 30?** Yes. Each business has its own.

**Does ending the link clear what they owe?** No. Settle it with them directly.

## Related

- Statements (`linked/statements`): what you owe each other now.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): working their orders.
- Orders settings (`orders/orders-settings`): accepting every order by itself.
- Accepting and declining (`orders/accepting-and-declining`): answering an order.
- Who owes you (`invoices/who-owes-you`): credit for other customers.
- Linking with a business (`linked/linking-with-a-business`): linking first.
