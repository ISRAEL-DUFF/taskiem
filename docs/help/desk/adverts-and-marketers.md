---
id: desk/adverts-and-marketers
title: Adverts and marketers
area: desk
also_called: [where buyers come from, add a source, source, advert link, tracking link, which advert is working, facebook ads, instagram ads, tiktok ads, boost post, influencer, affiliate, marketer link, referral link, ad spend, cost per order, enter spending, how much each advert brought, "?src="]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce, an online shop page that is published]
on: [web]
sources: [web/src/pages/DeskProfit.tsx, web/src/lib/profit.ts, web/src/lib/desk.ts, web/src/App.tsx, api/desk_profit.go, engine/desk/profit.go, engine/publicweb/forms.go, engine/publicweb/oneproduct.go, engine/publicweb/storefront.go, engine/storefront/inbox.go, engine/access/access.go]
verified: bdc756d52
---

# Adverts and marketers

## What it is

Give each advert, and each person who brings you buyers, a link of its own. When a buyer orders through that link, the order is counted under it. You enter what you spent on it, and Taskiem shows what each order cost you and if the advert made or lost money.

Each one is called a source. A source is an advert such as "Facebook December", or a marketer such as "Tunde".

## When to use it

- You pay for adverts on Facebook, Instagram or TikTok and want to know which one sells.
- Two marketers send you buyers, and you want to know how many each one brought.
- An advert brings many orders, but few are delivered.
- You want to know what one delivered order cost you in adverts.

## Words you will see

- **Source**: where an order came from.
- **Word**: the short name Taskiem makes from the source's name, such as `facebook-december`. It is the part of the link that marks the order.
- **Marketer**: a person who brings you buyers. It is only a label.
- **Spent**: what you paid for the source, on a day or for a month.
- **No source**: orders that came without a source's link.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Profit**. Go down to **Where buyers come from**. What each source brought is higher on the same page, under **By source**.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser.
- **Chat:** you cannot do this in chat. The morning summary has a line for adverts.

## Who can use it

Owners and admins. A person with the **Desk manager** role can see the sources, copy a link and add a source. To enter spending, see it, or remove a source, a person must also be allowed to see the business's money.

Sales people and everybody else have no **Profit** in the menu. On the desk, a sales person sees where an order came from, but not what you spent.

It needs the **E-commerce** part, which an owner turns on in **Settings**, **What your business uses**. The links open your online shop page, and shop pages may not be on yet for every business.

## How to

### Make a link for an advert or a marketer

**On the web**

1. Open **Profit** and go to **Where buyers come from**.
2. Press **Add a source**.
3. Type a **Name**, such as Facebook December.
4. If it is a person, tick **This is a marketer**.
5. Press **Add**.
6. Find the name in the list. There is a link for each of your pages that is on, with the page's name above it.
7. Press **Copy link** beside the page you want to advertise.
8. Put that link in the advert, or send it to the marketer.

Which link you use matters:

| Link | Are its orders counted? |
| --- | --- |
| A **One product** page, which has the order form on it | Yes |
| **Your home page** | Yes, also when the buyer fills a bag and presses **Checkout** |
| The address of your order form, with `?src=` and the word at the end | Yes |

To make the last kind, open your order form as a buyer does and copy its address. If anything follows a `?` in it, delete that part, with the `?`. Then add `?src=` and the word, as in `https://adas-kitchen.example/a/order?src=facebook-december`.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Added. Copy its link and use it in the advert." Each order that keeps the word shows "From Facebook December" on the desk, and is counted under it on **Profit**. The buyer is not told. The marketer is not told either, so send them the link yourself.

Test it once before you pay for the advert. Open the link and look at **From visit to delivered**, **By source**: your visit should show.

**To undo it:** press **Remove** under the source. Old adverts with the link go on opening your page.

### Enter what you spent

**On the web**

1. Open **Profit** and go to **Where buyers come from**.
2. Under the source, press **Enter spending**.
3. Choose the **Day**.
4. If you paid for the whole month at once, tick **This is for the whole month**. Then any day in that month will do.
5. Type the **Amount spent (₦)**.
6. Press **Enter**.

If you entered an amount for that day already, the window says so: "₦3,000 is entered already for this day." Press **Add to it** when you paid more, so ₦3,000 and ₦5,000 make ₦8,000. Press **Replace it** when the first amount was wrong.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Entered." The amount shows under the source, such as "Spent ₦3,000 on 31 Dec 2026". It is taken off what the source made, and off **Made** at the top of **Profit**. An amount for a month is spread over its days, so a period of 7 days has 7 days of it. No money moves, and it does not go into your expenses.

**To undo it:** press **Remove** beside the amount.

### Take back an amount you entered

**On the web**

1. Open **Profit** and go to **Where buyers come from**.
2. Under the source, find the amount and press **Remove** beside it. It goes at once, with no question.

The list has the last 90 days. An older amount cannot be removed here.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Removed." **Profit** is worked out again without it.

**To undo it:** enter the amount again with the same day.

### See which advert is worth it

**On the web**

1. Open **Profit** and choose the **Period**.
2. Go to **By source** and find the advert.
3. Read "Adverts: ₦1,000 an order · ₦1,500 a delivered order". That is what each order cost you in adverts.
4. Read "Each ₦1 of adverts: ₦3.88 of sales, ₦0.40 made". If it says lost, the advert cost more than it brought.
5. Look at the share delivered. An advert whose buyers refuse the goods costs you riders as well.

**On the phone**

The phone app does not have this.

**In chat**

The morning summary says what was spent, and names a source that lost money.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

### Change a source's name

**On the web**

1. Open **Profit** and go to **Where buyers come from**.
2. Under the source, press **Rename**.
3. Type the new **Name**, tick or clear **This is a marketer**, and press **Save**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Renamed. Its link and its orders are the same." Adverts that are out go on working, and old orders show the new name.

**To undo it:** press **Rename** again and put the old name back.

### Remove a source

What you entered as spent on the source goes too, for every period, so **Profit** will show more made than before. It cannot be brought back. If you may want to look at it again, leave it in the list.

**On the web**

1. Open **Profit** and go to **Where buyers come from**.
2. Press **Remove** at the end of the source.
3. Say yes to "Remove Facebook December? What you entered as spent on it goes too. Orders keep its word."

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Removed." Its orders are still counted, now under the word, such as `facebook-december`. New orders from the old link are counted there too.

**To undo it:** add a source with the same name. It gets the same word, and its orders come under the name again. You must enter the spending again.

## Every setting

### Name of a source

- **What it does:** names the advert or person, and makes the word in the link.
- **Choices:** up to 80 letters, with at least one plain letter or number in it. A letter with a mark under or over it is left out of the word.
- **Starts as:** empty.
- **When you change it:** press **Rename**. The word and the links stay as they were. Two names that would give the same word get two words: the second ends in `-2`.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Profit**, **Add a source**.

### This is a marketer

- **What it does:** shows "A marketer" beside the source. Nothing else changes: a marketer earns nothing in Taskiem.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** press **Rename** on the source, and tick or clear it.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Profit**, **Add a source**.

### This is for the whole month

- **What it does:** spreads the amount over the days of the month, in place of putting it all on one day.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** it is for that amount only. To change one you entered, remove it and enter it again.
- **Who can change it:** owners and admins, or a desk manager who may see the business's money.
- **Where:** web, **Profit**, **Enter spending**.

## Messages it sends

None. Nobody is told when you add a source, enter spending or remove one. The morning summary has the adverts of yesterday when there was spending.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| The advert brings buyers, but they show under **No source** | The advert has a link without the source's word, or the buyers came back another way. | Copy the link again from **Where buyers come from**, and look for `?src=` and the word in it. |
| "Publish your page, then its link shows here. Until then, add ?src=facebook-december to the end of a form's address." | Your page is not published. | Publish it. |
| The link opens "Page not found" | The page or the form was turned off. | Turn it on under **Storefront**, or put another link in the advert. |
| A word you do not know is under **By source** | Somebody used a link with a word you never added, or typed one by hand. Orders that came from other tools and files are not adverts: they show as "WooCommerce", "Another website or tool" and "A file". | Add a source with that same word as its name, if it is yours. |
| "a source's word is small letters, numbers and dashes, up to 40" | The name has no plain letter or number. | Use a name such as Radio 1. |
| "a source needs a name of up to 80 letters" | The name is empty or too long. | Shorten it. |
| "a business keeps up to 200 sources" | You have 200. | Remove those you no longer look at. Their spending goes too. |
| You cannot choose a day | It is in the future. | Enter it when the day comes. |
| "that day is not one spending can be entered for" | The day is more than two years ago. | Choose a later day. |
| "Enter an amount in naira." | The amount is empty, 0 or has letters. | Type a number. |
| There is no **Enter spending** | Your role does not see the business's money. | Ask an owner. |

## What it does not do

- It does not pay a marketer, and does not work out what you owe them. Look at how many orders each one brought, and pay them yourself.
- It does not read your spending from Facebook or any other company. You type it.
- It does not place an advert.
- A marketer cannot open Taskiem to see their own orders.
- It does not record the spending as an expense of the business.
- It is not in the phone app.

## Questions people ask

**Can I use one link for all my adverts?**
You can, but then you cannot tell them apart. Make one for each.

**Does the buyer see that they came from an advert?**
They can see the word in the link. Use a name you do not mind them reading.

**The buyer opened the advert, closed it, and ordered the next day from my page. Is it counted?**
Only if they ordered through the advert's link. If they came back another way, it is under **No source**.

**Do sales people see the source?**
Yes. The order on the desk says "From Facebook December".

**I put the spending under the wrong advert. What do I do?**
Press **Remove** beside the amount, and enter it under the right one.

**Is what I spent on adverts in my expenses?**
No. Record it there too if you want it in your money records.

## Related

- Profit from the desk (`desk/profit`): everything else on the same page.
- Order forms on the desk (`desk/order-forms`): the form buyers fill.
- More pages (`shop/more-pages`): making a **One product** page for an advert.
- Discount codes (`desk/discount-codes`): a code for one advert or person.
- The order desk (`desk/order-desk`): where the orders arrive.
