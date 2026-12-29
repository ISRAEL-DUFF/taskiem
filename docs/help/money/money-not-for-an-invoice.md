---
id: money/money-not-for-an-invoice
title: Money that is not for an invoice
area: money
also_called: [not for an invoice, owner's money, my own money, capital, loan, transfer from my other account, sale with no invoice, money sent by mistake, wrong transfer, send back money, other income, what was this money, explain money, always treat money from this payer, POS settlement, counted twice, undo loan]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [api/money_explain.go, api/money_sale.go, api/money_settlements.go, api/money_recognise.go, api/chat_money_in.go, api/chat_alerts.go, api/whatsapp_money.go, api/whatsapp_matching.go, engine/matching/explain.go, engine/matching/settlement.go, engine/matching/recognise.go, engine/stock/sales_explained.go, engine/lang/intents.go, engine/lang/messages/en.json, engine/access/access.go, web/src/pages/MoneyIn.tsx, web/src/pages/Invoices.tsx, web/src/pages/Transactions.tsx, web/src/pages/ChatAlerts.tsx, web/src/lib/moneyIn.ts, web/src/lib/moneyRecognise.ts, mobile/lib/chat/money_in.dart, mobile/lib/chat/invoice_match.dart, mobile/lib/chat/transactions_page.dart, mobile/lib/chat/settlements.dart, mobile/lib/chat/alerts.dart]
verified: d0eac6019
---

# Money that is not for an invoice

## What it is

Not all money that comes in pays an invoice or an order. It can be your own money, a loan, a sale you did not invoice, or a transfer sent to you by mistake. Taskiem keeps such money in **To match** until somebody says what it was.

You say it with **Not for an invoice**. This matters for your figures. Until you say what the money was, Taskiem counts it as income.

## When to use it

- You put your own money into the business account.
- Somebody lent the business money.
- You moved money from another account of the business.
- A customer paid for something and nobody made an invoice.
- A stranger sent you money by mistake.
- Your POS company sent you sales that Taskiem already counted.

If the money does pay an invoice or an order, do not use this. Match it.

## Words you will see

- **To match**: the list of money in that is not matched or explained yet.
- **Income**: money in, without the kinds that are not earnings.
- **Payer**: the person or business the money came from.
- **To send back**: money that is not yours, which you have not returned yet.
- **What it was**: the part of a payment's page that shows what people said the money was.
- **Recognised by Taskiem**: Taskiem said what the money was by itself, not a person.

What each choice means, and whether it counts as income:

| Choice | Use it when | Income? |
| --- | --- | --- |
| **Owner's money** | The owner or a partner put in their own money. | No |
| **A loan** | The money was borrowed and will be paid back. | No |
| **From our own account** | It came from another account of the business. | No |
| **A payout of our sales** | Your POS or payment company sent you sales Taskiem already counted. | Not again |
| **A sale with no invoice** | A customer paid for something you did not invoice. | Yes |
| **Not ours: to send back** | It was sent to you by mistake. | No |
| **Other…** | Anything else, in your own words. | Yes, as other income |

## Where to find it

- **Web:** in the menu, choose **Invoices**, then **To match**. Find the payment and press **Not for an invoice…**. The same button is on the payment's page in **Money**, **Transactions**.
- **Phone:** tap the **Today** tab, then the **Money in today** amount, then **To match**. Find the payment and tap **Not for an invoice**. On the payment's page in **Transactions** it is **Not for an invoice…**.
- **Chat:** **Not for an invoice** is under the message about a payment that is not matched. In the Taskiem chat on the web and the phone, the button shows only where your Taskiem works with WhatsApp or Telegram, which may not be on yet for every business.

## Who can use it

**To say what money was, undo it, or say it was sent back:** an owner, an admin, a shift manager and an operator.

**To tick Always treat money from this payer as this:** an owner only. Others do not see the tick.

**To record what was sold:** a person who may do the first line and may also change tables. That is an owner, an admin and a shift manager. An operator can still say it was a sale, but sees "Someone who may change your stock can also record what was sold, so the stock goes down." in place of **Record what was sold**.

**To look:** a cashier, an auditor and a viewer see the money and what it was said to be. They have no **Not for an invoice** button.

The **Money and invoices** part of Taskiem must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**.

## How to

### Say what the money was

**On the web**

1. Choose **Invoices**, then **To match**, and find the payment.
2. Press **Not for an invoice…**.
3. Under **What was this money?**, choose what it was. For **Other…**, type it in your own words.
4. Add a note if you want, such as "Loan from Mama Bisi".
5. If only a part of the money was this, make **Amount (₦)** smaller.
6. Press **Save**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **To match**, and find the payment.
2. Tap **Not for an invoice**.
3. Under **What it was**, tap your choice. Your own words are under **In your own words**.
4. Fill **Note** if you want, and make **Amount** smaller if only a part was this.
5. Tap **Save**.

**In chat**

1. Under the message about the payment, tap **Not for an invoice**.
2. Tap what it was. It is saved at once, for all that is left of the payment.
3. For something else, tap **Other…** and type a few words, such as "Government grant".

In WhatsApp or Telegram you can also reply to the message about the money, with "loan" or "that was my money". Taskiem shows it to you first. Answer yes to save it.

In any of these chats, for cash, type it all in one message, such as `cash in 50,000 loan from Ade`. Taskiem asks "Record ₦50,000 cash in: loan from Ade, as a loan?" Tap **Yes**.

**What happens next:** Taskiem says, for example, "₦30,000 marked as Owner's money: Ada topped up." If you marked only a part, it adds "The other ₦20,000 stays in To match." The person who paid is not told.

**To undo it:** open the payment in **Transactions** (on the web under **Money**, on the phone on the **Today** tab) and press **Undo** under **What it was**.

### Record what was sold

Use this when a customer paid for goods with no invoice, and you want your stock to go down. It shows only if the business uses **Stock** and has items to sell.

**On the web**

1. Open the payment's **Not for an invoice…** and choose **A sale with no invoice**.
2. Tick **Record what was sold**.
3. Choose the **Item** and type **How many**. Leave **Price for one (₦)** empty to use the item's own price.
4. For more items, press **Add another item**. To remove one, press **Take this item off**.
5. Leave **Amount of this money the sale was (₦)** empty to use the items' prices, or type the amount.
6. Press **Record the sale**.

**On the phone**

1. Open the payment's **Not for an invoice** and tap **A sale with no invoice**.
2. Under **The sale**, tap **Record what was sold**. The other choice, **Just say it was a sale**, leaves your stock as it is.
3. Tap **Add what was sold** and choose the item. Fill **How many** and **Price each**.
4. For more, tap **Add another item**. To take one off, tap **Remove**.
5. Check **Amount**, then tap **Record the sale**.

**In chat**

You can say it was a sale with no invoice, but you cannot say which items. Record them on the web or the phone.

**What happens next:** the stock goes down and the sale gets a number. Taskiem says, for example, "₦3,500 recorded as sale S-A4F5Q8 (1 plate Jollof rice): the stock went down." If the money was more than the sale, the rest stays in **To match**.

**To undo it:** open the payment and press **Undo** under **What it was**. On the phone it is **Undo the sale**, and Taskiem asks you first. The stock comes back.

### Always treat a payer's money the same way

Only an owner can do this. Use it for a person whose money is always the same kind, such as a partner who only puts in capital. Do not use it for a customer.

**On the web**

1. Open the payment's **Not for an invoice…** and choose what it was.
2. Tick **Always treat money from this payer as this**.
3. Press **Save**.

**On the phone**

1. Open the payment's **Not for an invoice** and tap what it was.
2. Tap **Always treat money from this payer as this**.
3. Tap **Save**.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem marks this payer's next money the same way by itself, if that money could not be for an invoice or order. Money already in Taskiem does not change. The payment's page says **Recognised by Taskiem**.

**To undo it:** open **Money**, **Settings**, find the payer under **Payers we always treat the same way**, and press **Stop**. Payments already marked stay marked. Undo each one on its own page.

### See or undo what the money was said to be

**On the web**

1. In the menu, under Money, choose **Money**, then **Transactions**. Open the payment.
2. Under **What it was**, read what it was, who said it and when.
3. To take it back, press **Undo**. It is undone at once.
4. If Taskiem marked it because an owner ticked Always, an owner is asked "Stop treating money from this payer this way?" Press **Stop it** or **Keep it**.

**On the phone**

1. Tap the **Today** tab, then **Transactions**. Open the payment.
2. Read **What it was**.
3. To take it back, tap **Undo**.
4. If an owner is asked about the payer, tap **Stop the rule** or **Keep it**.

**In chat**

You cannot undo it in chat. Open the payment on the web or the phone.

**What happens next:** the money goes back to **To match**. The page still shows the old answer, with who undid it and when. Taskiem does not mark that payment by itself again.

**To undo it:** press **Not for an invoice…** again and say what it was.

### Send back money that was not yours

Taskiem does not send this money. You send it from your bank, then tell Taskiem.

**On the web**

1. Mark the payment as **Not ours: to send back**. It moves to **To send back**, lower on the **To match** page.
2. Send the money back from your bank.
3. Under **To send back**, press **Sent back…**.
4. If Taskiem found the money you sent out, choose it. If not, choose **Sent from my bank** and write in **Note** how you sent it.
5. Press **Save**. **After this you cannot undo it.**

**On the phone**

1. Mark the payment as **Not ours: to send back**.
2. Send the money back from your bank.
3. Under **To send back**, tap **Sent back**.
4. Tap **The payout Taskiem found**, or **Sent from my bank**.
5. Tap **Mark as sent back**. **After this you cannot undo it.**

**In chat**

You can mark money as **Not ours: send back**. Say that it was sent on the web or the phone.

**What happens next:** Taskiem says, for example, "₦3,500 marked as sent back." The payment leaves **To send back**. The person is not told by Taskiem.

**To undo it:** before you say it was sent back, press **Undo** beside it. After that, you cannot.

### Answer "may be counted twice"

This shows on **To match** when somebody typed words such as "POS settlement" under **Other…**, and Taskiem had already counted the sales when customers paid.

**On the web**

1. Read the words and the amount.
2. Press **Yes, count it once** if your POS or payment company was sending you those sales. Press **No, it is other income** if it was something else.

**On the phone**

1. Read the words and the amount under **Counted twice?**.
2. Tap **Yes, count it once** or **No, other income**.

**In chat**

You cannot answer this in chat.

**What happens next:** with yes, the payments change to **A payout of our sales** and are no longer counted as income a second time. With no, they stay as other income. You are not asked about those payments again.

**To undo it:** after yes, open each payment and press **Undo** under **What it was**. After no, open the payment, press **Undo**, then say it was **A payout of our sales**.

## Every setting

### What it was

- **What it does:** says what kind of money came in, so your figures are right.
- **Choices:** **Owner's money**, **A loan**, **From our own account**, **A payout of our sales**, **A sale with no invoice**, **Not ours: to send back**, words you used before, and **Other…**. **A payout of our sales** shows only when Taskiem has sales from a POS terminal or a payment company that the payment could be.
- **Starts as:** nothing. You must choose.
- **When you change it:** the money moves out of **To match**, and in or out of **Income**. To change an answer, undo it and say it again.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **What was this money?** on the web, **What it was** on the phone, or the buttons in chat.

### Other: your own words

- **What it does:** says what the money was when no choice fits, such as "Government grant".
- **Choices:** up to 60 characters.
- **Starts as:** empty.
- **When you change it:** the money counts as other income. The words are offered as a quick choice next time. Words such as "POS settlement" can be saved as **A payout of our sales** when Taskiem has those sales.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Other…**, under **Your own words** on the web and **In your own words** on the phone. In chat, tap **Other…**.

### Note

- **What it does:** keeps a few words about the money, such as who lent it.
- **Choices:** up to 120 characters, or nothing.
- **Starts as:** empty.
- **When you change it:** it shows on the payment's page. To change a note, undo and say it again.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Note (optional)** on the web, **Note** on the phone.

### Amount

- **What it does:** says how much of the payment was this kind of money.
- **Choices:** any amount up to what is left of the payment.
- **Starts as:** all that is left.
- **When you change it:** the rest stays in **To match**, and you can match it or say what it was.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** **Amount (₦)** on the web, **Amount** on the phone. In chat it is always all that is left.

### Always treat money from this payer as this

- **What it does:** lets Taskiem mark this payer's next money the same way by itself.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** it works for new money only. A new choice for the same payer replaces the old one. It works only while **Recognise my own money** is on in the Money settings.
- **Who can change it:** an owner only.
- **Where:** in **Not for an invoice**, on the web and the phone. It is not there for cash, or together with **Record what was sold**.

### Record what was sold

- **What it does:** writes down the items, so your stock goes down.
- **Choices:** ticked or not. If ticked, the items, how many, and the price of each.
- **Starts as:** not ticked. How many starts as 1, and the price starts as the item's price.
- **When you change it:** the stock goes down when you save, and comes back if you undo.
- **Who can change it:** an owner, an admin and a shift manager.
- **Where:** in **Not for an invoice**, after you choose **A sale with no invoice**.

## Messages it sends

**To the person who paid:** nothing.

**To the owner:** the morning summary on WhatsApp or Telegram lists what other people said money was. It also says how much is not explained yet. WhatsApp and Telegram may not be on yet for every business.

## If something goes wrong

### I can't see Not for an invoice

Your role can look at money but not change it. A cashier, an auditor and a viewer have no button. Ask an owner, an admin, a shift manager or an operator.

If you are allowed and it is not there, all of the payment is already matched or explained.

### I can't see Always

Only an owner sees it. It is also missing when Taskiem does not know who paid, and for cash.

### It was refused

| What it says | What to do |
| --- | --- |
| "Choose what the money was." | Choose one of the kinds. |
| "Say in a few words what it was, like Money back from a supplier." | Type the words under **Other…**. |
| "That is more than the ₦50,000 left of this payment." | Type a smaller amount. |
| "Taskiem was not told who paid this, so it cannot know their money next time. Untick Always and save it for this payment only." | Untick Always, then save. |
| "Taskiem has no sales from a POS terminal or payment company that this could be a payout of…" | If the money is from your sales, choose **A sale with no invoice**, so it is counted. If not, choose what it was. |
| "Taskiem heard of only ₦3,000 of sales this could be a payout of…" | Mark that much as a payout. Then say what the rest was. |
| "Choose the item sold on each line." | Choose an item, or untick **Record what was sold**. |

### I pressed the wrong kind

Open the payment in **Transactions**, press **Undo** under **What it was**, and say it again. If you already said the money was sent back, it cannot be undone.

### My income looks too high

Look at **Money in by kind** on **Money**, **Overview**. Money under **Not explained yet** counts as income until you say what it was.

## What it does not do

- It does not send money back to anyone.
- It does not remember when a loan must be repaid, or how much you still owe on it.
- It does not take a payment out of the **Money in** total. It changes only **Income**.
- It is not for money that was added by mistake. Open that payment in **Transactions** and use **Added by mistake? Take it out**.
- It is not for money out. Spending has labels.

## Questions people ask

**I put ₦50,000 of my own money in. Is it a sale?** No. Choose **Owner's money**, so it does not count as income.

**₦50,000 came in. ₦30,000 is mine and ₦20,000 is a loan. What do I do?** Choose **Owner's money** and change the amount to 30,000. Then open the payment again and mark the rest as **A loan**.

**Will the person who paid know what I wrote?** No.

**Can my cashier do this?** No. An owner, an admin, a shift manager or an operator can.

**My customer paid ₦7,000 for rice and I made no invoice. What do I choose?** **A sale with no invoice**. Record what was sold if you want the stock to go down.

**A stranger sent me ₦15,000. Will Taskiem return it?** No. Mark it **Not ours: to send back**, send it from your bank, then press **Sent back…**.

## Related

- Match money to invoices (`invoices/match-money-to-invoices`): when the money does pay an invoice or order.
- Money settings (`money/money-settings`): what Taskiem marks by itself, and stopping a payer's rule.
- Transactions (`money/transactions`): finding a payment again.
- Money (`money/money`): income, money in and money in by kind.
- Money paid to your bank (`money/paid-to-your-bank`): what a POS or payment company sent you.
- Labels (`money/labels`): saying what spending was for.
