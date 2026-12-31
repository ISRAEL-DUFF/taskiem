---
id: stock/recording-sales
title: Recording sales
area: stock
also_called: [counter sale, shop sale, walk-in sale, sell, sales book, daily sales, sold today, cash sale, POS sale, terminal sale, till, sell on credit, record what I sold, sales receipt]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontStock.tsx, web/src/pages/ChatStaff.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatSaleCard.tsx, web/src/lib/stock.ts, web/src/lib/staff.ts, web/src/App.tsx, mobile/lib/chat/stock_page.dart, mobile/lib/chat/sell_sheet.dart, mobile/lib/chat/sale_page.dart, mobile/lib/chat/sale_card.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/tool_sheet.dart, api/stock_sales.go, api/stock_sale_card.go, api/stock.go, api/whatsapp_stock.go, api/stock_words.go, api/chat_briefing.go, api/chat_everyday_answers.go, api/chat_debtors.go, api/money_sale.go, api/voice_undo.go, api/stock_undo.go, engine/stock/sales.go, engine/stock/salewords.go, engine/stock/undo.go, engine/stock/evening.go, engine/stock/mirror.go, engine/moneydigest/moneydigest.go, engine/invoicing/match.go, engine/leaks/leaks.go, api/chat_leaks.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 498722b4b
---

# Recording sales

## What it is

When a customer buys from you directly, at the shop or by phone, you write the sale down in Taskiem. The items come off your stock, and the sale is added to **Today's sales**.

Cash is also written in your money at once. A transfer or a card payment is not: the sale waits until Taskiem sees that money come in.

Orders that customers make on Taskiem are not written here. They have their own pages.

## When to use it

- A customer walks in, pays and goes.
- Somebody takes goods now and will pay later.
- Your terminal reported a payment, but nobody said what was sold.
- You want to give a customer a receipt for what they bought.
- You want to see what was sold today.

## Words you will see

- **Today's sales**: the total of the sales recorded in Stock today, with how much was cash, transfer, terminal and credit.
- **Terminal**, or **POS**: the customer paid with a card on your machine. The Stock page says **Terminal**. The **Sell** tool says **POS**. They are the same.
- **waiting for money**: the sale is written down, but Taskiem has not yet seen its transfer or card payment.
- **money came in**: Taskiem found the transfer or card payment for this sale.
- **On credit**: the customer took the goods and owes you.
- **more Rice sold than counted**: you sold more than the number Taskiem had, so your count was wrong before the sale.
- **S-7QX4KD**: a sale's number. Every sale has one.
- **Sale card**: the small card that stays in your chat with Taskiem after you use the **Sell** tool.

## Where to find it

- **Web, owner or admin:** in the menu, under Selling, choose **Storefront**, then **Stock** at the top. **Record a sale** is under **Today's sales**.
- **Web, everyone else:** there is no Stock in your menu. Open **Chat**, then **Taskiem**, press **Open tools** and choose **Sell**. To open the Stock page, for a special price, today's sales or terminal sales with no items, type `/` in that chat, choose **Stock**, then **Open stock**. An owner whose **Online shop** part is off uses this way too.
- **Phone:** on the **Orders** tab, tap **+**, then **Record a sale**. To see the day's sales, tap **+**, then **Stock in**, which opens the Stock page.
- **Chat:** in your chat with Taskiem, type `/sell` to open the **Sell** tool, or type the sale in words, such as `sold 3 bags of rice 45,000 cash`.

## Who can use it

- **Owner, admin, shift manager, cashier and builder** can see sales and record them.
- **Selling on credit** is for an owner, an admin and a shift manager only. A cashier who tries is told "You cannot record debts or payments in Ada's Kitchen (it takes invoice.manage)."
- **Operator, auditor and viewer** can see sales but not record them. On the web they still see **Record a sale**, but it ends with "You do not have access to this. An owner can give it to you, under Team."

The **Stock** part of Taskiem must be on. WhatsApp and Telegram may not be on yet for every business. Your chat with Taskiem inside the app answers the same words.

## How to

### Record a sale

**On the web**

1. Open the Stock page and press **Record a sale**. Or, on a computer, press **New** at the top of any page but **Chat**, then **Sale**.
2. Under **What was sold**, choose the item. The number beside it is how many you have left.
3. Under **How many**, type how many. It starts at 1.
4. For a special price, type it under **Price for one (₦)**. Leave it empty for the usual price.
5. For another item, press **Add another item**. To remove one, press **Take this item off**.
6. Under **How it was paid**, choose **Cash**, **Transfer** or **Terminal**.
7. If you took a different amount in all, type it under **Amount taken (₦)**.
8. Add a **Note** if you want, then press **Record the sale**. You see "Sale recorded".

From the chat, use the **Sell** tool: press **+** beside each item, press **Next**, choose **Cash**, **Transfer** or **POS**, then press **Record the sale**. The **Sell** tool uses your usual prices. It has no place for a special price or a note.

**On the phone**

1. On the **Orders** tab, tap **+**, then **Record a sale**.
2. Tap **+** beside each thing sold. Use **Search what you sell** to find one. If a product comes in sizes or colours, tap **Choose**.
3. Tap **Next**.
4. Under **How was it paid?**, tap **Cash**, **Transfer** or **POS**.
5. Tap **Record the sale**.

For a special price, a different total or a note, use the longer form: open the Stock page and tap **Record a sale** there. Tap the price of an item to open **Price for one**, or tap **Change** beside **Amount taken**.

**In chat**

1. Type `sold`, how many, the item, the amount and how it was paid: `sold 3 bags of rice 45,000 cash`. End with `cash`, `transfer` or `pos`. If you do not say, Taskiem takes it as cash.
2. Leave the amount out to use your usual price: `sold 2 jollof rice cash`.
3. For several items, use commas or "and", with one amount for all, or a price for every one. A price for every one: `sold 2 parfait 5k and 3 jollof rice 9k transfer`. One amount for all: put it at the end, with "for": `sold 2 parfait and 3 jollof rice for 14,000 transfer`.
4. For a sale of another day, add the day: `sold 2 jollof rice yesterday 7000 cash`. Taskiem says the day in its question. Only chat can do this.
5. Taskiem repeats it, such as "Sold 2 plates Jollof rice for ₦7,000, in cash?" Reply `yes`, or `cancel`.

Read what Taskiem repeats. If the item, the amount or how it was paid is wrong, reply `cancel` and send it again.

**What happens next:**

- **Stock:** each item goes down by what you sold. If you sold more than Taskiem counted, the count goes to 0 and the sale is still kept.
- **Cash:** the money is written in **Transactions** at once, as "Sale:" and what was sold.
- **Transfer or terminal:** the sale waits. If a bank account or terminal connected to Taskiem reports money of the same amount, within 12 hours before or after the sale, the two are joined and the sale says "money came in". Until then no money is counted for it.
- **The customer:** nothing is sent to them.

**To undo it:** see "Undo a wrong sale" on this page.

### Sell on credit

Use this when the customer takes the goods now and pays later. It is done by typing.

**On the web**

There is no button for it, and the sale form has no credit choice. Open **Chat**, then **Taskiem**, and type it.

**On the phone**

There is no button for it. Open your chat with Taskiem and type it.

**In chat**

1. Type `sold 3 bags of rice on credit to Femi Ade`. To give a price, add it after the item: `sold 3 bags of rice 45,000 on credit to Femi Ade`.
2. If they paid a part in cash, add it: `sold 5 moi moi on credit to Femi Ade, paid 1000 cash`. If they paid the whole price, it is written as a paid sale and nobody owes. If you type more than the price, nothing is written, and Taskiem tells you what to send.
3. If the name is close to one or more customers you have, Taskiem asks which of them it is, or if it is someone new. Reply with the number.
4. Check the name in the answer, such as "Femi Ade will owe ₦5,000 in all."
5. Reply `yes` if the name and the amount are right. If not, reply `cancel`.

**What happens next:** the stock goes down, and the amount becomes a debt with its own number, such as INV-0004. You see it on your **Debtors** page. If they paid a part in cash, the debt goes down by it and a receipt is made. If you say they paid a part by transfer, the debt stays whole. When the money is in your account, type `Femi Ade paid 1000 transfer`.

**To undo it:** undo the sale, as in "Undo a wrong sale" on this page. The goods go back into your stock and the debt is taken off. If they paid some of the debt after, undo that payment first.

### Say what was sold in a card payment

If your terminal is connected to Taskiem, it reports each card payment. When no sale was recorded for one, it waits under **Terminal sales with no items**.

**On the web**

1. Open the Stock page and find **Terminal sales with no items**.
2. Press **Say what was sold** beside the payment.
3. Choose the item and how many. Press **Add another item** if there was more than one.
4. Press **Record the sale**.

**On the phone**

1. Open the Stock page and find **Terminal sales with no items**.
2. Tap **Say** beside the payment.
3. Choose the items and how many, then tap the button to record.

**In chat**

Type the sale with the same amount, ending with `pos`: `sold 3 parfait 7,500 pos`. Reply `yes`. If the amount is the same as the payment, Taskiem says "Matched to the money that came in."

**What happens next:** the items come off your stock, and the payment leaves the list. The amount stays what the terminal reported. No new money is written, because the payment is in your money already.

**To undo it:** open the payment in **Transactions** and choose **Undo** beside the sale. The payment goes back to **Terminal sales with no items**, the sale is undone and its stock comes back. Then say again what was sold.

### Give a customer a receipt

You can send a receipt only from a sale card. A sale card is made only when you use the **Sell** tool from your chat with Taskiem. A sale typed in words, or recorded on the Stock page or with **+** on the phone, has no receipt to send.

**On the web**

1. In your chat with Taskiem, find the card that says **Sale** and its number.
2. Press **Send receipt**.
3. Choose where to share it. If your computer has no sharing, the link is copied and you see "Receipt link copied". Paste it in a message to the customer.

**On the phone**

1. In your chat with Taskiem, find the sale card.
2. Tap **Send receipt**.
3. Choose the app and the person to send it to.

**In chat**

You cannot ask for a receipt by typing. Use the button on the card.

**What happens next:** the customer opens a page with your business name, the items, the total, how they paid, and **Save as PDF**. They do not need a Taskiem account. The link works for 90 days after the sale. Anyone who has the link can open it.

**To undo it:** a link you sent cannot be taken back.

### See what was sold today

**On the web**

1. Open the Stock page. The total is at the top.
2. Go down to **Sold today**. Each line has the items, the amount, the time, how it was paid and the sale's number.
3. For another day's sales, change **Day**.
4. If a sale says "by voice", press **What was said** to see the words.

**On the phone**

1. Open the Stock page. The total is at the top, with a bar for each hour.
2. Go down to **Sold today** and tap a sale to see its items and how it was paid. For a sale recorded by voice, it also shows **What was said**.
3. For another day's sales, tap **Another day** and choose it.

**In chat**

- `how did we do today` gives the total. You can also ask for yesterday, this week, last week or this month.
- `what sold today` lists what sold most.
- `who sold the most today` lists sales by the person who recorded them.
- **See the sale** on a sale card shows that one sale.

**What happens next:** nothing changes. The total in chat can be bigger than the one on the Stock page. Chat also adds orders you accepted and invoices you sent.

**To undo it:** nothing to undo when you look.

### Undo a wrong sale

Use this for a sale recorded by mistake. You cannot take the undo back, but you can record the right sale after. An owner, an admin, a shift manager, a cashier or a builder can do it. A sale on credit needs an owner, an admin or a shift manager.

**On the web**

1. On the Stock page, find the sale under **Sold today** and press **Undo** beside it. For a sale of another day, change **Day** first.
2. Read what it says, then press **Undo the sale**. **Keep it** leaves it.
3. If the right sale is still missing, record it.

If the sale has a card in your chat with Taskiem, you can also press **See the sale** on it, then **Undo this sale**.

**On the phone**

1. On the Stock page, find the sale under **Sold today** and tap it. For a sale of another day, tap **Another day** first and choose the day.
2. Tap **Recorded by mistake? Undo this sale**.
3. Tap **Undo the sale**.

**In chat**

You cannot undo by typing. Taskiem answers "I can't undo by typing." and says where to do it.

**What happens next:** what was sold goes back into your stock. Cash you recorded for it comes out of your money, and a debt made for it is taken off. The sale stays in your records, marked undone, and counts in no figure. The customer is not told.

If its money has come in and is matched to it, undo the match first: open that money in **Transactions**. If the item was counted on the shelf after the sale, the sale cannot be undone. Your count is right already, so correct only the money.

**To undo it:** you cannot. Record the sale again.

## Every setting

These are the choices on the sale form. They are for that one sale only.

### How it was paid

- **What it does:** says how the customer paid, and so when the money is counted.
- **Choices:** **Cash**, **Transfer** or **Terminal** (**POS** in the Sell tool). Credit is only by typing in chat.
- **Starts as:** **Cash** on the Stock page's form and when you type a sale without saying.
- **When you change it:** cash is written in your money at once. The others wait for their money.
- **Who can change it:** everyone who can record a sale.
- **Where:** **Record a sale** on the Stock page, the **Sell** tool, or the last word of what you type.

### Price for one

- **What it does:** changes the price of one item for this sale. Your product's price stays the same.
- **Choices:** an amount in naira, or empty.
- **Starts as:** empty, which is the item's usual price.
- **When you change it:** the sale's total is worked out from it.
- **Who can change it:** everyone who can record a sale.
- **Where:** **Record a sale** on the Stock page, on the web and the phone. In chat, type `at 3000 each`. The **Sell** tool does not have it.

### Amount taken

- **What it does:** sets what the customer paid in all, such as after a discount.
- **Choices:** an amount in naira, or empty. It cannot be 0. Goods you gave away are not a sale: take them off with **Record stock**.
- **Starts as:** empty, which is the items' prices added up.
- **When you change it:** the sale is recorded for this amount.
- **Who can change it:** everyone who can record a sale.
- **Where:** **Record a sale** on the Stock page. In chat it is the amount you type. The **Sell** tool does not have it. For a card payment the terminal reported, the amount cannot be changed.

### Note

- **What it does:** keeps a few words with the sale.
- **Choices:** up to 200 letters, or empty.
- **Starts as:** empty.
- **When you change it:** the words show beside the sale in **Sold today** on the web.
- **Who can change it:** everyone who can record a sale.
- **Where:** **Record a sale** on the Stock page, on the web and the phone. Not in the **Sell** tool or in chat.

## Messages it sends

Customers are sent nothing when you record a sale.

**The day's sales, in the evening.** On WhatsApp or Telegram, whichever you linked. If you linked both, it goes to WhatsApp. It comes when your shop closes, by the opening hours of your storefront. If there are no hours for that day, it comes at 9pm.

- It says the total and number of sales, how they were paid, what sold most, which sales are still waiting for their money, how many card payments have no items, and what is low.
- It goes to people who get the **Daily money summary**. Owners get it unless they turned it off. Others who can see money get it if they turned it on. Each person chooses on the web, in Settings, **Notifications**, under **Money summaries**.
- A day with no sales and no card payments sends nothing.

**The next morning.** The daily money message also has a line with the sales you recorded the day before.

**When you sold more than was counted.** Taskiem shows it as a leak called **Sold more than the stock**, under **Money**, **Leaks**, and as a card in the chat with Taskiem of everyone who can see leaks. It usually means the count was wrong. Count the item, then close the leak.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| **Record a sale** cannot be pressed on the web | You have no item that is sold. | Add an item you sell, or a price to one you count. |
| "Nothing with a price yet. Give your products a price to sell them here." | The Sell tool shows only products with a price. | An owner or an admin gives them a price. |
| "Choose an item", but the item you want is not in the list | On the web, things you only count and do not sell are not in the list. | Use **Record stock** to take them off, or set how the item is sold. |
| "Takeaway packs is only counted, not sold: count it out with an adjustment" | On the phone you chose a thing you only use. | Take it off the sale. Use **Record stock** for it. |
| "Jollof rice has no price: give its price or the amount taken." | The item has no usual price. | Type a price or the amount taken. |
| "The sale comes to ₦0." | A sale must have an amount. | Type what you were paid. For a gift, use **Record stock**. |
| In chat: "Not in your products yet: chapman. The money is recorded; no stock is counted for it." | Taskiem does not know that item as something you sell. | Check the spelling and reply `cancel`, or reply `yes` to record only the money. |
| In chat: "More than one item matches" | Several items have that word in their name. | Send the sale again with the name in full. |
| In chat: "Jollof rice is counted in plates. How many plates is 1 carton?" | You sold it in another unit. | Answer as it shows, such as `1 carton of Jollof rice is 40 plates`, then send the sale again. |
| In chat: "Write it like *sold 3 bags of rice 45,000 cash*" | Taskiem could not read the sale. Often only some of the items had a price. | Give one amount for all, or a price for every item. |
| In chat: "That is more Moi moi than Taskiem counts on your shelf: the count goes to 0, and the sale is kept." | You sold more than was counted. | The sale is fine. Count that item on the shelf when you can. |
| In chat: "Not recorded: ₦5,000 is more than the ₦2,500 for 1 plate Parfait." | You typed a part paid that is more than the sale. | Send the sale again with the right amount. Record what they pay toward an older debt apart: `Femi Ade paid 2500 cash`. |
| In chat: "Which day was it?" | The words name no one day, such as "last week". | Send it again with `yesterday` or `on Monday`, or with no day for today. |
| "its money has come in and is matched to it" | You are undoing a sale whose transfer or card payment came. | Open that money in **Transactions** and undo the match, then undo the sale. |
| "was counted after this sale, so putting it back would make the count wrong" | Somebody counted that item after the sale. | Leave the sale. Correct only the money. |
| "the debt for it was paid or changed since" | The customer has paid some of the debt. | Undo that payment first, then undo the sale. |
| "On credit to whom?" | You did not say who owes. | Send the whole sale again, ending with `on credit to` and the name. |
| The sale still says "waiting for the transfer" or "waiting for the terminal's report" | The money has not been reported, the amount is different, or your bank or terminal is not connected. | See if the money is in **To match**. If the sale is offered there, an owner, an admin or a shift manager presses **This is it**. |
| "that terminal sale counts for something else already, or is not of that amount" | Somebody already said what that card payment was. | Load the page again. |
| "a sale has 1 to 50 items" | There are too many different items. | Record it as two sales. |
| "This sale has no receipt to send" | No link could be made for this sale. | Write the customer a receipt yourself. |

## What it does not do

- It does not change a sale. Undo it and record the right one.
- It does not remove an undone sale from your records.
- It does not take the customer's money. You take it, then write the sale down.
- It does not keep the customer's name, except for a sale on credit.
- It does not ask for the day a customer will pay a sale on credit.
- The forms and the **Sell** tool record a sale for now. Only in chat can you say another day, such as "yesterday" or "on Monday".
- It does not send receipts by itself.
- One sale holds at most 50 different items, and at most 1,000,000 of each.

## Questions people ask

**Does a transfer sale count as money before it comes?** It counts in **Today's sales**. It does not count in your money until Taskiem sees the transfer.

**My terminal is not connected. Can I still choose Terminal?** Yes. The stock goes down, but the sale stays "waiting for the terminal's report", because nothing reports the money.

**Can I undo a sale from last week?** Yes. On the Stock page, under **Sold today**, choose the day (**Day** on the web, **Another day** on the phone). Then undo it.

**Can I record a sale if I do not keep stock?** Yes, in chat. The money is recorded and no stock is counted.

**Can my cashier change the price?** For one sale, yes: on the Stock page's form or by typing the amount in chat. The Sell tool does not allow it. Your product's own price is changed only by an owner or an admin.

**Does Taskiem stop me selling what is finished?** No. It warns you and keeps the sale.

## Related

- The Stock page (`stock/stock-page`): see what is left and why a count changed.
- Goods in and corrections (`stock/goods-in-and-corrections`): put stock back or take it off.
- Counting the shelf (`stock/counting-the-shelf`): put a count right after selling more than was counted.
- Leaks (`money/leaks`): what to do when you sold more than the stock had.
- Running out (`stock/running-out`): what you are told when an item is low.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): record a sale from money that already came in.
- Match money to invoices (`invoices/match-money-to-invoices`): join a transfer to the sale it paid for.
- Debtors (who owes you) (`invoices/who-owes-you`): the debts from sales on credit, and their payments.
- Transactions (`money/transactions`): see the cash from a sale.
- Cash and expenses (`money/expenses`): write down cash you gave back.
