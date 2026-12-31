---
id: linked/statements
title: Statements
area: linked
also_called: [statement, statement of account, what we owe each other, account with a supplier, balance with a business, how much do I owe my supplier, how much do they owe me, left to use, credit used, reconcile, reminder from a supplier]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: []
needs: [links]
on: [web, phone, chat]
sources: [web/src/pages/Statement.tsx, web/src/lib/statements.ts, web/src/pages/Conversation.tsx, web/src/pages/StorefrontSuppliers.tsx, web/src/pages/TradeOrders.tsx, web/src/pages/PayLater.tsx, mobile/lib/chat/statement_page.dart, mobile/lib/chat/conversation.dart, mobile/lib/chat/trade_orders_page.dart, mobile/lib/chat/pay_later_page.dart, mobile/lib/chat/purchases_page.dart, api/link_credit.go, api/link_orders.go, engine/links/credit.go, engine/stock/pay_how.go, engine/invoicing/invoicing.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/chase-overdue-invoices.json]
verified: 498722b4b
---

# Statements

## What it is

A statement shows what you and one linked business owe each other now. One part is what they owe you: your invoices to them that are not fully paid. The other is what you owe them: their bills to you that are not fully paid.

The other business has the same statement with you, with the same amounts.

It is not a bank statement, and it does not list what is paid already.

## When to use it

- You want to agree with a supplier or a buyer on what is still open.
- You want to know which invoice is late.
- You want to see how much credit is left before the next order.
- A supplier reminded you about a bill.

## Words you will see

- **Owes you**: what they have not paid on your invoices. On the phone: **They owe you**.
- **You owe**: what you have not paid on their bills. On the phone: **You owe them**.
- **Overdue**: the part that is past its due date.
- **Oldest due**: the earliest due date among the open invoices.
- **Terms**: how many days the buyer has to pay.
- **Credit limit**: the most the buyer may owe.
- **Left to use**: how much of the limit is left for new orders.
- **Over the limit**: more is owed than the limit allows.
- **queried**: the buyer asked a question about that bill, and it is not settled.

## Where to find it

- **Web:** in the menu, choose **Chat** and open the business. Press **Open tools** beside the box, then **Statement**. This needs Chat tools to be on. You can also press **Statement** beside a linked supplier on the **Suppliers** page, or **Their statement** where you let a business pay later, or on an order that is over their limit.
- **Phone:** tap the **Chats** tab and open the business. Tap **Attach**, then **Statement**. You can also tap **Statement** on a linked supplier, or **Their statement** where you let a business pay later.
- **Chat:** you cannot see a statement by typing to Taskiem.

## Who can use it

**To see it:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. In short, anyone who may see invoices.

**Others**, such as a delivery rider or a sales person, do not have it.

Nobody changes anything on the statement itself. It changes when an invoice is sent, paid, amended or cancelled.

The two businesses must be linked, and **Linked businesses** must be on under **Settings**, **What your business uses**. There is no statement with a business you trade with but are not linked with.

## How to

### Look at the statement with a business

**On the web**

1. In the menu, choose **Chat** and open the business.
2. Press **Open tools** beside the box.
3. Press **Statement**.
4. To open an invoice or a bill, press its number.

**On the phone**

1. Tap the **Chats** tab and open the business.
2. Tap **Attach**, then **Statement**.
3. To open an invoice or a bill, tap it.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** looking tells nobody. The other business does not know you opened it.

**To undo it:** there is nothing to undo.

### See the statement with a supplier

**On the web**

1. Open the **Suppliers** page.
2. Press the supplier's name if you do not see the buttons, then press **Statement**. It shows only for a linked supplier.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **Statement**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** you see what you owe them, bill by bill, oldest due first.

**To undo it:** there is nothing to undo.

### See how much credit is left

**On the web**

Open the statement. **Credit limit** and **Left to use** are under the amount. They show only when the seller gave a limit.

**On the phone**

Open the statement. A bar shows how much of the credit is used, and **Credit** shows **Credit limit** and **Left to use**. When nothing is open, the phone does not show them. Use the web then.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** you know whether the next order fits. **Left to use** can be less than the limit minus what is owed. Orders that were accepted and not invoiced yet are taken off it too.

**To undo it:** there is nothing to undo.

### Pay a bill after a reminder

A linked supplier may have an automation that reminds buyers about late invoices. You then get a message about that bill.

**On the web**

1. Press the message in the bell. The bill opens.
2. Pay it from there.

**On the phone**

1. Tap the message in the bell. The bill opens.
2. Pay it from there.

**In chat**

If you use WhatsApp, Telegram or Slack with Taskiem, press **Pay** under the reminder. This starts a payment from your business. It goes once it is approved, as your business's rules say.

**What happens next:** when the payment is done, the bill leaves both statements.

**To undo it:** a payment that has gone cannot be called back here. Ask the supplier.

## Every setting

The statement has no settings of its own. The terms and the limit are chosen by the business that sells, under **Who can pay later**.

## Messages it sends

Looking at a statement sends nothing.

A reminder about one bill reaches the buyer in two places: as a card in the chat between you, and in the bell as "Bayo Rice Mills: a reminder about INV-0002". It goes to those who may manage invoices. It also comes on WhatsApp, Telegram or Slack to those who linked one, which may not be on yet for every business. A bill you queried is not reminded until the query is settled.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Nothing is open between you and" the business | Neither of you has an unpaid invoice with the other. |
| "None open." | No invoice is open on that side. |
| "not found" | You are signed in to another business, or you were never linked with this one. |
| "Over the limit" | More is owed than the limit. The buyer pays some bills, or the seller raises the limit. |
| I can't see **Statement** in the chat, on the web | Chat tools may be off, so there is no **Open tools** button. If you buy from them, open it from the **Suppliers** page. If you let them pay later, an owner or an admin can press **Their statement** there. |
| I can't see **Statement** at all | You may not see invoices, or you are not linked with the business. Ask an owner. |
| The amount is not the one on the **Suppliers** page | See "Why does the Suppliers page show another amount?" |

## What it does not do

- It does not list paid invoices or past payments.
- It does not show an order that must be paid at once and is not paid yet.
- It does not take what they owe you away from what you owe them. The two amounts stay apart.
- It does not take money or payments. You open the invoice or the bill for that.
- It does not make a file to download, print or send.
- It does not cover customers who are not linked businesses.

## Questions people ask

**Does the other business see the same thing?** Yes, the same invoices and amounts from its own side.

**Why does the Suppliers page show another amount?** It also counts bills for orders you must pay at once. The statement leaves those out.

**I paid outside Taskiem. Why is it still there?** The seller must confirm the money first. See When they say they paid.

**Can I download it for my accountant?** No. Open each invoice for its PDF.

**Who sets the credit limit?** The business that sells.

**Who is right if we disagree about an amount?** This manual cannot say. Open the invoice together and look at its lines and payments.

## Related

- Letting a business pay later (`linked/credit-and-settings`): the terms and the limit.
- Suppliers (`stock/suppliers`): the businesses you buy from.
- Who owes you (`invoices/who-owes-you`): all your customers' debts.
- When they say they paid (`invoices/they-say-they-paid`): money paid outside Taskiem.
- Chatting with a business (`linked/chatting-with-a-business`): Chat tools and the chat itself.
