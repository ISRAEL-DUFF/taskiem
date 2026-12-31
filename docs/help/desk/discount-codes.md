---
id: desk/discount-codes
title: Discount codes
area: desk
also_called: [promo code, coupon, coupon code, voucher, voucher code, discount, percent off, price off, SAVE10, sales promo, "Have a code?", "That code cannot be used", code not working, stop a promo, limit how many people use a code, influencer code]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce, an online shop page with an order form]
on: [web]
sources: [web/src/pages/DeskMore.tsx, web/src/pages/Desk.tsx, web/src/lib/deskMore.ts, web/src/lib/profit.ts, api/desk_profit.go, api/desk.go, engine/desk/codes.go, engine/storefront/discount.go, engine/storefront/orders.go, engine/publicweb/packages.go, engine/publicweb/forms.go, engine/publicweb/templates/shared/shop.html, engine/access/access.go]
verified: 5be429cbd
---

# Discount codes

## What it is

A discount code is a word that buyers type on your order form to pay less. You choose the word, such as SAVE10, and what it takes off: a percent of the goods, or an amount. It comes off the goods only, never off the delivery fee.

Taskiem also shows how many orders each code brought, and how many of those were delivered.

## When to use it

- You are doing a promo and want ₦500 off for the first 50 orders.
- You want to give one marketer or one group a code of their own.
- An old promo is still working and you want to stop it.
- You are a buyer, and the code you were given is refused.

## Words you will see

- **On**: buyers can use the code.
- **Off**: you switched it off.
- **Ended**: its last day has passed.
- **Used up**: as many orders used it as you allowed.
- **Used 3 of 50**: how many orders used it. Orders that were cancelled, declined or refunded are not counted.
- **Takes codes**: shown beside an order form that asks buyers for a code.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Desk**. Go down to **Discount codes**.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser.
- **Chat:** you cannot make or stop a code in chat.
- **For a buyer:** on the order form, near the end, the box **Have a code?**

## Who can use it

Owners and admins, and a person with the **Desk manager** role. A sales person does not see the codes on their desk.

To make a form ask for codes, a person must also be allowed to change your online shop. Owners and admins are. A desk manager is not, unless you add it to their role.

It needs the **E-commerce** part, which an owner turns on in **Settings**, **What your business uses**. Buyers use codes on your online shop page, and shop pages may not be on yet for every business.

## How to

### Make a discount code

A code does nothing until one of your order forms asks for it. That is the second half of these steps.

**On the web**

1. Open **Desk** and go to **Discount codes**.
2. Press **Add a code**.
3. In **The code**, type the word: 3 to 20 letters and numbers, no spaces. Small letters become capitals.
4. In **What it takes off**, choose **A percent of the goods** or **An amount**.
5. Type the **Percent off**, or the **Amount off (₦)**.
6. If you want, fill in **Last day it works (optional)** and **How many orders may use it (optional)**.
7. Press **Add**. You see "Added. Turn on codes for a form under More on this form."
8. Find **Order forms** on the same page. Beside your form, press **More on this form**.
9. Tick **Ask buyers for a discount code** and press **Save**. The form changes for buyers at once.

You do steps 8 and 9 once for each form. After that the form says **Takes codes**, and every code you add works on it.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** the code shows as **On**. Buyers see the box **Have a code?** on the form. Nobody is told about the code, so send it to your buyers yourself.

**To undo it:** press **Switch off** beside the code.

### Use a code when you order (for the buyer)

**On the web**

1. Open the shop's order form and fill it in.
2. In **Have a code?**, type the code. Capital or small letters are the same.
3. Press **Send order**.

The total on the form does not change while you type. The lower total shows on your order's page after you send it.

**On the phone**

The steps are the same, in your phone's browser.

**In chat**

You cannot type a code in chat. Use the shop's order form.

**What happens next:** your order's page shows the new **Total**. It has no line that says what the code took off. If the code is refused, nothing was ordered yet, and what you typed is still on the form. If the last use went to somebody else as you sent it, your order's page asks you to accept the full price first.

**To undo it:** a code cannot be taken off an order you sent. Ask the shop.

### Stop a code, or start it again

**On the web**

1. Open **Desk** and go to **Discount codes**.
2. Beside the code, press **Switch off**. To start it again, press **Switch on**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Off. Buyers can no longer use it." or "On again." Orders that used it before keep their lower price. Switching on does not help a code that has **Ended** or is **Used up**.

**To undo it:** press the other button.

### Change a code

There is no button to change what a code takes off, its last day or its limit. Add the same word again instead. The new one takes the place of the old one as soon as you press **Add**, with no question.

**On the web**

1. Press **Add a code** and type the same word in **The code**.
2. Fill in everything again. What you leave empty is not kept from the old one: an empty last day means no last day.
3. Press **Add**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** the code works in the new way from now, and it is **On**, even if it was off before. Orders that used it are still counted, and keep the price they had.

**To undo it:** add it once more as it was.

### Remove a code

**On the web**

1. Open **Desk** and go to **Discount codes**.
2. Press **Remove** beside the code.
3. Say yes to "Remove SAVE10? Orders that used it keep what came off."

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Removed." Buyers who type it are refused. **Profit** still shows the orders it brought.

**To undo it:** add the same word again. The orders that used it are counted again.

### See what a code brought

**On the web**

1. Open **Desk** and go to **Discount codes**. Under each code you read, for example, "Last 30 days: 12 orders · ₦18,000 off · 75% delivered".
2. For the money each code made, open **Profit** and go to **By discount code**.

**On the phone**

The phone app does not have this.

**In chat**

You cannot see this in chat.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

## Every setting

### The code

- **What it does:** it is the word buyers type.
- **Choices:** 3 to 20 letters and numbers, with no spaces or signs.
- **Starts as:** empty.
- **When you change it:** a word cannot be changed. Add a new code, and remove the old one.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a code**.

### What it takes off

- **What it does:** says how much less the buyer pays for the goods.
- **Choices:** **A percent of the goods**, from above 0 to 100, or **An amount** in naira. An amount is never more than the goods cost, so a buyer still pays the delivery fee.
- **Starts as:** **A percent of the goods**, with no number.
- **When you change it:** add the same word again. It holds for new orders only.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a code**, then **Percent off** or **Amount off (₦)**.

### Last day it works

- **What it does:** stops the code by itself after that day. It works to the end of the day.
- **Choices:** a day, or empty for no end.
- **Starts as:** empty.
- **When you change it:** add the same word again with the new day.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a code**.

### How many orders may use it

- **What it does:** stops the code after that many orders. An order counts as soon as it is sent. If it is cancelled, declined or refunded, its use comes back.
- **Choices:** a whole number from 1, or empty for no limit. The limit is for all buyers together, not for each buyer.
- **Starts as:** empty.
- **When you change it:** add the same word again with the new number. Orders that used it before are counted.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a code**.

## Messages it sends

None. Nobody is told when you add, stop or remove a code, or when one is used up. The messages about an order go out as for any other order.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| A buyer says there is no box for the code | The form does not ask for codes. | Tick **Ask buyers for a discount code** under **More on this form**. |
| "That code cannot be used. Check it, or clear it to order without a code." (to the buyer) | The word is wrong, or the code is off, ended, used up or removed. The buyer is not told which. | The buyer checks the spelling, or clears the box and sends the order. You look at the code on **Desk**. |
| "Your code could not be checked just now. Please send again." (to the buyer) | Something failed for a moment. | Press **Send order** again. |
| The code says **Used up**, but few orders were delivered | Orders count when they are sent, also those nobody has called yet. | Call the waiting orders and record the answers. Those you cancel give their use back. |
| "A code is 3 to 20 letters and numbers, with no spaces." | The word is too short or too long, or has a space or a sign. | Type a word such as RICE500. |
| "A percent is 100 at most." or "Enter a percent, as 10." | The percent is too big, or not a number. | Correct it. |
| "Enter an amount in naira." | The amount is empty or not a number. | Type a number, such as 500. |
| "Enter a whole number, or leave it empty for no limit." | The number of orders is 0 or not a number. | Type 1 or more, or clear it. |
| "a business keeps up to 200 codes" | You have 200. | Remove old ones. |
| The total of an order is less than its lines | A code came off. The order's page has no line for it. | Look at the code's line on **Desk**, or ask the buyer if they used a code. |
| There is no **Discount codes** on your desk | Your role does not manage the desk. | Ask an owner. |

## What it does not do

- It does not take anything off the delivery fee.
- It does not limit how often one buyer may use a code.
- It does not send a code to your customers. You send it.
- Only one code can be used on an order.
- You cannot choose on the page that a code is for some products only. It is for everything on the form.
- It does not work at the counter, on invoices, or on orders from another tool or a file.
- It is not in the phone app.

## Questions people ask

**Is it 10% off the whole amount?**
No, off the goods. For goods of ₦3,500 with ₦1,000 delivery, 10% takes off ₦350, and the buyer pays ₦4,150.

**Can I make a code of 100%?**
Yes. The goods are then free, and the buyer pays only for delivery. Set a limit on it.

**Will the buyer see that my code ended?**
No. They read only that it cannot be used.

**Does my sales person see that a buyer used a code?**
No. They see the lower total. Tell them about a promo before it starts.

**What does a sales person earn on an order with a code?**
If they earn a percent, it is of what the buyer paid, after the code.

## Related

- Order forms on the desk (`desk/order-forms`): **More on this form**, where a form is told to ask for codes.
- Profit from the desk (`desk/profit`): what each code made.
- Adverts and marketers (`desk/adverts-and-marketers`): a link for each marketer, in place of a code.
- The order desk (`desk/order-desk`): where the orders arrive.
- What customers are told (`orders/what-customers-are-told`): the messages about an order, and saying yes to a changed price.
