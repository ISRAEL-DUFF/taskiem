---
id: shop/selling-at-the-counter
title: Selling at the counter
area: shop
also_called: [sell tool, till, cash register, point of sale, POS, walk-in customer, counter sale, shop sale, sale card, receipt, handover, hand over shift, end of shift, close till, cash count, sales today]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/ChatStaff.tsx, web/src/pages/ChatSaleCard.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatComposer.tsx, web/src/lib/staff.ts, web/src/lib/tools.ts, mobile/lib/chat/sell_sheet.dart, mobile/lib/chat/sale_card.dart, mobile/lib/chat/sale_page.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/products_page.dart, api/stock_sale_card.go, api/stock_sales.go, api/chat_briefing.go, api/chat_actions.go, api/staff_clock.go, engine/access/access.go]
verified: 498722b4b
---

# Selling at the counter

## What it is

The **Sell** tool is for customers who stand in front of you. You press what they are buying, say how they paid, and the sale is written down. Your stock goes down by itself.

At the end of a shift, you can hand over to the next person. Taskiem adds up what was sold since the last handover, you type the cash you counted, and the people who run the business are told.

## When to use it

- A customer walks in, picks things and pays.
- You want to give that customer a receipt.
- Your shift is over and somebody else is taking the till.
- You want to know how much was sold today or this week.

## Words you will see

- **Sell**: the tool for a sale at the counter.
- **POS**: the customer paid with a card on your machine.
- **Sale card**: the small card that stays in your chat with Taskiem after you use the **Sell** tool there.
- **Hand the shift over**: finish your shift and tell the business what happened.
- **Sold today**: all sales recorded for the business today, not only yours.
- **Cash counted**: the cash you counted, to compare with the cash sales.
- **As sold**, **short** and **over**: the cash is the same as the cash sales, less, or more.

## Where to find it

- **Web:** open **Chat** in the menu, then **Taskiem**. Type `/` and choose **Sell** or **Hand the shift over**. If you do not see **Hand the shift over**, type `menu`, press **Sales**, then **Hand over a shift**.
- **Phone:** on the **Orders** tab, tap **+**, then **Record a sale**. Or in your chat with Taskiem, open the tools and tap **Sell** or **Handover**. An owner types `menu`, taps **Sales**, then **Hand over a shift**.
- **Chat:** type a sale in words, such as `sold 3 bags of rice 45,000 cash`. For totals, type `how did we do today`.

## Who can use it

- An owner, an admin, a shift manager, a cashier or a builder can record sales and undo them.
- An owner, an admin or a shift manager can hand the shift over. A cashier is not offered it, and is told "Only the owner, an admin or a shift manager can hand a shift over".
- Anyone who can see your stock can see the day's totals.

The **Stock** part must be on. An owner turns it on, on the web, in **Settings**, **What your business uses**. Notifications on the phone, WhatsApp and Telegram may not be on yet for every business.

## How to

### Sell to a customer at the counter

**On the web**

1. Open **Chat**, then **Taskiem**, type `/` and choose **Sell**.
2. Press **+** beside each thing. Type in **Search what you sell** to find one fast.
3. If a product comes in sizes or colours, press **Choose**, pick one, then press **Done**.
4. Press **Next**.
5. Under **How was it paid?**, choose **Cash**, **Transfer** or **POS**.
6. Press **Record the sale**.

**On the phone**

1. On the **Orders** tab, tap **+**, then **Record a sale**.
2. Tap **+** beside each thing. If it comes in sizes or colours, tap **Choose** and pick one.
3. Tap **Next**.
4. Under **How was it paid?**, tap **Cash**, **Transfer** or **POS**.
5. Tap **Record the sale**.

**In chat**

1. Type `sold 2 parfait 5600 cash`: how many, what, the amount and how it was paid.
2. Taskiem repeats it: "Sold 2 plates Parfait for ₦5,600, in cash?" Reply `yes`, or `cancel`.

**What happens next:** the stock goes down. Cash is counted in your money at once. A transfer or a card payment is counted only when Taskiem sees that money come in. If you used the **Sell** tool in the chat, a sale card stays there. The customer is sent nothing.

**To undo it:** open the sale and undo it. See "Undo a sale" on this page.

### Send the customer a receipt

Only a sale made with the **Sell** tool in your chat with Taskiem has this button. Anyone who has the link can open the receipt, so send it only to the customer.

**On the web**

1. In your chat with Taskiem, find the card that says **Sale** and its number.
2. Press **Send receipt**.
3. Choose where to share it. If your computer has no sharing, the link is copied. Paste it in a message to the customer.

**On the phone**

1. In your chat with Taskiem, find the sale's card.
2. Tap **Send receipt**, then choose the app and the person.

**In chat**

You cannot ask for a receipt by typing. Use the button on the card.

**What happens next:** the customer opens a page with the items, the total and how they paid. The link works for 90 days after the sale.

**To undo it:** a link you sent cannot be taken back. If you undo the sale, the link stops working.

### See one sale

**On the web**

1. In your chat with Taskiem, press **See the sale** on its card.
2. You see the total, when, how it was paid, its number and the items.

**On the phone**

1. In your chat with Taskiem, tap **See the sale** on its card.
2. If the sale was said by voice, you also see **What was said**.

**In chat**

You cannot open one sale by typing. Type `how did we do today` for the total.

**What happens next:** nothing changes. You are only looking.

**To undo it:** there is nothing to undo.

### Undo a sale

Use this for a sale recorded by mistake. It cannot be reversed. Record the right sale after.

**On the web**

1. Press **See the sale** on its card.
2. Press **Undo this sale**, then **Undo the sale**.

**On the phone**

1. Tap **See the sale** on its card.
2. Tap **Recorded by mistake? Undo this sale**, then **Undo the sale**.

**In chat**

You cannot undo by typing. Use the card. A sale with no card, such as one from the phone's **Orders** tab, is undone on the Stock page: open it under **Sold today**, then undo it there.

**What happens next:** the items go back into your stock, and cash recorded for the sale comes out of your money. The customer is not told, and no money is sent back to them. Give it back yourself.

**To undo it:** you cannot. Record the sale again.

### Delete the recording of a sale you said by voice

This cannot be undone. The sale and its words stay.

**On the web**

1. Press the small tray beside **Say it** in the side menu. **Voice** opens.
2. Press **Everything**, then the sale.
3. Beside **Delete the recording**, press **Delete**, then **Delete** again.

**On the phone**

1. Open the sale. You can find it on the Stock page, under **Sold today**.
2. Tap **Delete the recording**, then **Delete recording**.

**In chat**

You cannot do this by typing. Do it on the web or the phone.

**What happens next:** nobody can play the voice again. The words are kept.

**To undo it:** you cannot.

### Hand the shift over

An owner, an admin or a shift manager can do this. The other people who run the business are told, so check your count first.

**On the web**

1. In your chat with Taskiem, type `/` and choose **Hand the shift over**. If it is not there, type `menu`, press **Sales**, then **Hand over a shift**.
2. Read the shift: what was sold since the last handover, how it was paid, orders still open, deliveries, and what is low.
3. Count the cash from sales since the last handover and type it in **Cash counted (₦)**. Take out the change you started with first. You see **As sold**, or how much is short or over.
4. If you want, type **A note for the next shift**, such as `Gas is finishing`.
5. Press **Hand over**.

**On the phone**

1. In your chat with Taskiem, open the tools and tap **Handover**. If it is not there, type `menu`, tap **Sales**, then **Hand over a shift**.
2. Read the shift.
3. Type the cash you counted in **Cash counted**.
4. Add a note if you want, then tap **Hand over**.

**In chat**

There are no words that do it. Type `/handover` or `menu` to open the form.

**What happens next:** owners, admins and shift managers get "Sam handed the shift over." with the totals, the cash counted, the open orders, what is low and your note. You do not get it yourself. If you had clocked in, you are clocked out. Your stock and your money do not change.

**To undo it:** it cannot be taken back. If the count was wrong, hand over again within 30 minutes with the right number. It takes the place of the first one.

### See how much you sold

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Type `how did we do today`. You can also type `yesterday`, `this week`, `last week` or `this month` in place of `today`.

**On the phone**

Open your chat with Taskiem and type the same.

**In chat**

Type `how did we do today`, or `how did we do this week`.

**What happens next:** you see the total, if it is up or down, and a bar for each day. It also counts orders you accepted and invoices you sent, so it can be more than what you sold at the counter.

**To undo it:** there is nothing to undo.

## Every setting

### How was it paid?

- **What it does:** says how this customer paid.
- **Choices:** **Cash**, **Transfer** or **POS**. To sell on credit, type the sale in chat.
- **Starts as:** **Cash**.
- **When you change it:** it is for this one sale.
- **Who can change it:** everyone who can record a sale.
- **Where:** the **Sell** tool, after **Next**.

### Cash counted

- **What it does:** compares the cash you counted with the cash sales since the last handover.
- **Choices:** an amount in naira, or empty.
- **Starts as:** empty.
- **When you change it:** you see if it is short or over before you send it.
- **Who can change it:** owner, admin, shift manager.
- **Where:** **Hand the shift over**, on the web and the phone.

### A note for the next shift

- **What it does:** sends a few words with the handover.
- **Choices:** up to 300 letters, or empty.
- **Starts as:** empty.
- **When you change it:** it goes with this handover only.
- **Who can change it:** owner, admin, shift manager.
- **Where:** **Hand the shift over**, on the web and the phone.

## Messages it sends

- **Customers:** nothing by itself. A receipt goes only when you send it.
- **Your team:** a handover goes to the other owners, admins and shift managers, in the bell, and on WhatsApp or Telegram if they linked one.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Nothing with a price yet" | No product has a price. | An owner or an admin gives your products a price. |
| "None left in your stock" or "Only 3 left in your stock" | You are selling more than was counted. | You can still record it. Count the item when you can. |
| The price is not what the customer paid | The **Sell** tool uses your usual prices only. | Type the sale in chat with the amount, or use the form on the Stock page. |
| A plate with extras shows the plain price | The **Sell** tool does not ask for them. A product with choices says so there. | Type the sale in chat with the full amount. |
| "This sale has no receipt to send." | No link could be made for it. | Write a receipt yourself. |
| "Only the owner, an admin or a shift manager can hand a shift over" | Your role cannot hand over. | Ask a shift manager, an admin or an owner to do it. |
| "the shift was handed over a moment ago" | You handed over several times in a few minutes. | Wait ten minutes, then try again. |
| The cash is over or short | A sale was not written down, was marked wrong, or the change you started with is in the count. | Check **Sold today** on the Stock page, then count again. |
| The tool says to turn on Stock in Settings | The **Stock** part is off. | An owner turns it on in **Settings**, **What your business uses**. |
| The tool says "Could not load" | The network is down. | Try again. |

## What it does not do

- It does not take the customer's money or work your card machine.
- It has no place for a special price, a discount or a note on a sale. The Stock page's form does.
- It does not show each person's own sales in the handover. The totals are for the whole business, since the last handover.
- It does not put cash into the bank or into your records when you hand over.
- It does not send a receipt by itself.

## Questions people ask

**Can I sell something that is not on my list?** Not in the **Sell** tool. In chat, type it with the amount, such as `sold a carton of water 3000 cash`. The money is recorded and no stock is counted.

**If I hand over by mistake, does it delete anything?** No. It only sends the summary, and clocks you out if you were clocked in.

**The customer paid by transfer. Is it in my money?** Only when Taskiem sees the transfer. Until then the sale waits.

**What if I pressed the wrong way of paying?** Undo the sale and record it again.

## Related

- Recording sales (`stock/recording-sales`): credit, special prices, receipts and undoing, in full.
- The Stock page (`stock/stock-page`): the day's sales and what is left.
- Choices and extras (`shop/choices-and-extras`): sizes and extras for customers who order online.
- New order (`orders/new-order`): write down an order you will prepare or deliver later.
