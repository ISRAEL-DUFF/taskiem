---
id: desk/profit
title: Profit from the desk
area: desk
also_called: [did I make money, how much did I make, gain, loss, profit report, sales report, delivery rate, confirmation rate, best sales person, which product sells, commission, sales commission, pay sales people per order, percent for sales girl, cost of goods, repeat buyers, conversion, visits to my form, "Costs and what was made show to people who may see your business's money"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce, an order form on the desk]
on: [web]
sources: [web/src/pages/DeskProfit.tsx, web/src/pages/Desk.tsx, web/src/lib/profit.ts, web/src/App.tsx, api/desk_profit.go, engine/desk/profit.go, engine/desk/funnel.go, engine/desk/hours.go, engine/desk/briefing.go, engine/storefront/outside.go, engine/access/access.go]
verified: 5be429cbd
---

# Profit from the desk

## What it is

**Profit** shows what your order desk made in the last 7, 30 or 90 days. It takes what buyers paid for the orders that were delivered, by a rider or by you, and those they collected. It takes away the cost of the goods, the riders' fees, the adverts, and what your sales people earn. What is left is what you made.

It also shows where orders are lost: how many were confirmed, how many were delivered, and why the others were not. You can see it by product, sales person, area, rider, source and discount code.

It counts only orders that came to the desk. Sales at your counter are not here.

## When to use it

- You sell a lot and still do not know if you are making money.
- You want to know which product, area or advert loses money.
- You want to know which sales person confirms the most.
- Many orders come, and few are delivered.
- You pay sales people for each order, and want Taskiem to add it up.

## Words you will see

- **Confirmed**: the buyer said yes when they were called. The share is of the orders that were answered.
- **Delivered**: the buyer has the order. A rider or you brought it, or they collected it. The share is of the confirmed orders.
- **Delivered of all**: delivered orders, out of every order that came.
- **Refused**: of the orders a rider took out, those the buyer refused, and those you closed after a failed delivery.
- **First call**: the usual time from an order coming to it being opened for a call. Only 8am to 8pm is counted.
- **Confirmed in**: the usual time from an order coming to the buyer saying yes, 8am to 8pm.
- **Average order**: the sales, shared over the orders delivered.
- **Repeat buyers**: delivered orders from a phone number that had one delivered before.
- **Sales**: what buyers paid, delivery included, after any discount.
- **Goods**: what the goods cost you.
- **Delivery**: the fee of the rider, not what the buyer paid for delivery.
- **Adverts**: what you entered as spent on each source.
- **Sales people**: what your sales people earned.
- **Made**, or **Lost**: sales, less the other four.
- **Source**: the advert, person or tool an order came from.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Profit**.
- **Phone:** the phone app does not have this page. Open Taskiem in your phone's browser.
- **Chat:** you cannot open it in chat. The main figures of yesterday are in the morning summary.

## Who can use it

| Who | What they see |
| --- | --- |
| Owner, admin | Everything, and they set what sales people earn |
| Desk manager | The counts, shares and sales. In place of the costs they read "Costs and what was made show to people who may see your business's money." They do not see what sales people earn |
| Sales person | Only their own line, at the top of their desk on the web: "Your last 30 days: 8 orders · 3 confirmed · 2 delivered · You earned ₦1,000" |
| Everybody else | Nothing. **Profit** is not in their menu |

Somebody without access who opens the page's address reads "You do not have access to this. An owner can give it to you, under Team."

It needs the **E-commerce** part, which an owner turns on in **Settings**, **What your business uses**.

## How to

### See what you made

**On the web**

1. Open **Profit**.
2. Under **Period**, choose **Last 7 days**, **Last 30 days** or **Last 90 days**. Today is one of the days.
3. Under **In all**, read the counts and the shares first, then the money.
4. The last line says **Made**, or **Lost** if you spent more than came in.

This is how the money is worked out for a week with four delivered orders:

| Line | Amount | What it is |
| --- | --- | --- |
| **Sales** | ₦26,650 | What the four buyers paid, with their delivery fees |
| **Goods** | ₦11,880 | The cost price of what was in the orders |
| **Delivery** | ₦4,000 | Four riders' fees of ₦1,000 |
| **Adverts** | ₦3,000 | What was entered as spent in these days |
| **Sales people** | ₦1,700 | What the sales people earned |
| **Made** | ₦6,070 | ₦26,650, less the other four |

**On the phone**

The phone app does not have this page.

**In chat**

You cannot choose a period in chat.

**What happens next:** nothing changes, and nobody is told that you looked. The figures are worked out each time you open the page, so an order delivered a minute ago is in them.

**To undo it:** there is nothing to undo.

### Find where you lose orders

**On the web**

1. Open **Profit** and choose the **Period**.
2. Read **Why orders were cancelled**. It gives each reason and its share.
3. Read **Why deliveries failed**.
4. Go down to **By product**, **By sales person**, **By area**, **By rider**, **By source** and **By discount code**. Each line has its own counts and shares, and what it made.

Some examples of what the lines tell you:

- An area with a low share delivered: the riders there may be the trouble, or the buyers.
- A sales person with a long **First call**: buyers wait too long and change their minds.
- **By rider** and **By area** say "Most often not delivered", with the reason.

**By product** shows sales and goods only. Riders' fees, adverts and sales people belong to a whole order, not to one product.

**On the phone**

The phone app does not have this page.

**In chat**

You cannot see these lists in chat.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

### See how many who opened your form ordered

**On the web**

1. Open **Profit** and go down to **From visit to delivered**.
2. Read the four bars: **Visits**, **Ordered**, **Confirmed**, **Delivered**.
3. Press **By form** or **By source** to see each one apart.

**On the phone**

The phone app does not have this page.

**In chat**

You cannot see this in chat.

**What happens next:** nothing changes. A person who opens the form twice is two visits. Taskiem keeps only the total, and nothing about the person.

**To undo it:** there is nothing to undo.

### Set what sales people earn

A new rule changes the past too: every period you open is worked out with the rules of today. If you pay by these figures, write down or print what is due before you change a rule.

**On the web**

1. Open **Profit** and go to **What sales people earn**.
2. Press **Change what they earn**.
3. Under **All sales people**, in **How each sales person earns**, choose **Nothing**, **An amount for each order** or **A percent of what the buyer paid**.
4. Type the amount or the percent.
5. For somebody who earns differently, find their name and choose for them. Their own rule takes the place of the one for all.
6. Press **Save**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Saved." The page is worked out again. Each sales person sees what they earned at the top of their desk. No message is sent to them. Taskiem pays nobody: you pay them yourself.

**To undo it:** press **Change what they earn** again and put the old rule back. The figures return to what they were.

## Every setting

### What all sales people earn

- **What it does:** says what a sales person earns for each order that was delivered and paid for. It goes to the person who recorded the buyer's answer. If an owner presses **Confirmed**, the owner is shown as the one who earned it.
- **Choices:** **Nothing**, **An amount for each order** (up to ₦1,000,000), or **A percent of what the buyer paid** (up to 100, such as 5 or 2.5). A percent is of the whole amount, delivery included.
- **Starts as:** **Nothing**.
- **When you change it:** it holds at once, for orders of the past as well.
- **Who can change it:** owners and admins. Somebody else needs a role that both manages the desk and sees the business's money.
- **Where:** web, **Profit**, **Change what they earn**.

### What one sales person earns

- **What it does:** gives one person a rule of their own, in place of the one for all.
- **Choices:** **The same as all sales people**, **An amount for each order**, or **A percent of what the buyer paid**.
- **Starts as:** **The same as all sales people**.
- **When you change it:** it holds at once, for that person's past orders as well.
- **Who can change it:** owners and admins. Somebody else needs a role that both manages the desk and sees the business's money.
- **Where:** web, **Profit**, **Change what they earn**, under the person's name.

## Messages it sends

This page sends nothing. The morning summary has yesterday's orders, sales and what was made. On Mondays it has the week, with the best and the lowest sales person and source. It is turned on and off under **Notifications**.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **Profit** in the menu | The **E-commerce** part is off, or your role does not include it. | Ask an owner. |
| "No order reached your desk in this period." | No order came, or your form is not on the desk. | Choose a longer period. Look under **Order forms** on **Desk**. |
| "3 delivered orders took goods with no cost here, so those goods count as nothing" | The goods have no cost price in **Stock**, or the product is not counted there, or the order came from another tool or a file. The page shows more than you made. | Count each product under **Stock** and give the item its cost price. For orders from another tool or a file, take the cost off yourself. |
| The confirmed or delivered share looks too low | An order you closed as the same order again counts as cancelled. Orders of today are in the count before they can be delivered. | Read a period of 30 days. |
| A delivered order has no money in **Sales** | It was not recorded as paid. | Open the order and see how it was paid. |
| "Costs and what was made show to people who may see your business's money." | Your role does not see the business's money. | Ask an owner. |
| "More orders than visits counted, so there is no share of visits." | Some buyers ordered without a counted visit. | Nothing is wrong with your orders. |
| "too many orders for one page, choose a shorter period" | There are more than 20,000 orders in the period. | Choose 7 or 30 days. |
| "A percent is 100 at most.", "Enter a percent, as 5 or 2.5." | The percent is too big, or is not a number. | Correct it. |
| "Enter an amount in naira.", "That is more than a rule can pay." | The amount is not a number, or is over ₦1,000,000. | Correct it. |
| A sales person says they earned nothing | The order is not delivered, not paid, or somebody else pressed **Confirmed**. | Look at who confirmed it. Let sales people record their own answers. |

## What it does not do

- It does not count sales at your counter, rent, salaries or other costs. It is not the profit of the whole business.
- It does not pay sales people, and does not say who was paid.
- You cannot choose your own dates, only 7, 30 or 90 days.
- It cannot be saved as a file.
- It does not count robots or the small preview that a chat app makes of a link.
- It is not in the phone app. The desk on a sales person's phone does not show what they earned either.

## Questions people ask

**Why is Delivery not what the buyers paid me for delivery?**
What buyers paid for delivery is part of **Sales**. **Delivery** is what you owe the rider.

**When does an order come into the money?**
On the day it is delivered, if it is paid. The counts and shares are by the day the order came. So an order of last week, delivered today, is in the sales of today.

**Is an advert paid for the whole month taken off at once?**
No. It is spread over the days of the month. In a period of 7 days, 7 days of it are taken off.

**A buyer refused the order. Does it cost me here?**
The goods cost nothing, because they came back. The advert still does. No rider's fee is taken off here for that trip.

**Can my sales people see how much I make?**
No. They see only their own orders and what they earned.

**Who gets the money of an order two people worked on?**
The person who recorded the answer, such as **Confirmed**.

**What do "No source" and "No area" mean?**
The order came without that detail. An order without a source did not come through an advert's link, or the link lost its word on the way.

## Related

- The order desk (`desk/order-desk`): the orders these figures are made of.
- Adverts and marketers (`desk/adverts-and-marketers`): a link for each advert, and what you spent on it. It is on the same page.
- Discount codes (`desk/discount-codes`): making and stopping codes.
- Agents who hold your stock (`desk/agents`): how each rider delivers, and stock they lost.
- Paying riders (`desk/paying-riders`): the fees that count as **Delivery**.
- Items you count (`stock/items`): giving an item its cost price.
- Home and Today (`chat/home-and-today`): the morning summary.
- Orders from other tools (`desk/orders-from-other-tools`): WooCommerce and files.
