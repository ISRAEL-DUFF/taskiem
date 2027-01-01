---
id: desk/order-forms
title: Order forms on the desk
area: desk
also_called: [use the order desk, put a form on the desk, more on this form, extra product, upsell, order bump, add-on, tick box offer, commitment fee, confirmation fee, part payment before delivery, pay a little first, have a code, discount code box, promo code]
for: [owner, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce, an order form on your shop or a page]
on: [web]
sources: [web/src/pages/Desk.tsx, web/src/pages/DeskMore.tsx, web/src/lib/desk.ts, web/src/lib/deskMore.ts, web/src/lib/orders.ts, web/src/pages/StorefrontForms.tsx, api/desk.go, api/moderation.go, api/dispatch_turn_on.go, engine/desk/desk.go, engine/access/access.go, engine/storefront/actions.go, engine/storefront/orders.go, engine/publicweb/forms.go, engine/publicweb/packages.go, engine/publicweb/status.go, engine/publicweb/templates/shared/shop.html]
verified: 5be429cbd
---

# Order forms on the desk

## What it is

Here you choose which of your order forms send their orders to the order desk, so that a sales person calls each buyer first.

You can also add three things to an order form:

- **An extra product.** A tick box under the packages, such as "Add Parfait ₦1,500".
- **A box for a discount code.**
- **A commitment fee.** A buyer who chooses to pay on delivery pays a small part first.

This page does not show how to make an order form. That is on the page "Order forms", in the shop area.

## When to use it

- You turned on E-commerce, and no order comes to the desk yet.
- You want buyers of a flask to add a cup in the same order.
- You advertise a code, and buyers need a place to type it.
- Many buyers order and then refuse, and you want them to pay a little first.

## Words you will see

- **On the desk**: a sales person gets each order from this form.
- **Not on the desk**: orders from this form wait for you on **Orders**, as usual.
- **More on this form**: the extra, the code box and the commitment fee.
- **Your shop**: the order form of your shop's home page. Other forms have the name of their page.
- **Commitment fee**: money paid when ordering, by a buyer who pays the rest at the door.
- **Workflow**: the steps Taskiem follows when somebody sends the form.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Desk**. Go down to **Order forms**.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** it is not in chat.

## Who can use it

**An owner or an admin.** A desk manager does not see **Order forms**, unless their role also manages the shop. A sales person, a cashier and a shift manager do not see it.

E-commerce must be on. Public shop pages, and online card and transfer payment, may not be on yet for every business. A commitment fee also needs a verified business and, where Taskiem has plans, a plan that takes payment when customers order.

## How to

### Put an order form on the desk

There is no button to take a form off the desk again. Add a sales person first, or the orders wait for you.

**On the web**

1. Choose **Desk** and go down to **Order forms**.
2. Beside the form, press **Use the order desk**.
3. If the form uses steps you made yourself, you read "Replace this form's workflow?" Press **Use the order desk** to go on, or **Keep it** to stop. Your own steps are not deleted.

**What happens next:** the form says **On the desk**. The next order goes to a sales person. When they press **Confirmed**, the order is accepted, as when you press **Accept**. You no longer accept these orders on **Orders**. Orders that came before stay there. Buyers see no change on the form.

**To undo it:** you cannot take one form off the desk. To stop its orders, untick **Show this form on your page** for that form on your **Storefront**. If you want orders without calls, use another order form that is not on the desk.

### Offer an extra product

This works only on a form that sells in packages, such as "1 for ₦1,000, 2 for ₦1,800". On an ordinary form with a list of products, there is nothing to choose. You read "This is for a form that sells in packages, and this one has none, so buyers would never see it."

**On the web**

1. On **Desk**, under **Order forms**, press **More on this form**.
2. Under **The extra product**, choose a product.
3. Type **Its price with an order (₦)**, such as 1,500. It can be lower than its usual price.
4. If you like, type **The words buyers read (optional)**, such as "Add the carrying case".
5. Press **Save**.

**What happens next:** you read "Saved. Buyers see it on the form now." The tick box is under the packages. A buyer who ticks it gets one of the product, and its price is added to the total. The desk shows it with the order. Other changes you saved on your shop page but had not published go live too.

**To undo it:** open **More on this form**, choose **No extra**, and press **Save**. Orders already sent do not change.

### Ask buyers for a discount code

**On the web**

1. On **Desk**, under **Order forms**, press **More on this form**.
2. Tick **Ask buyers for a discount code**, and press **Save**.
3. If you have no code yet, go to **Discount codes** on the same page and add one.

**What happens next:** the form shows **Have a code?** Buyers may leave it empty.

**To undo it:** untick it and press **Save**.

### Ask for a commitment fee

Do step 1 first. If the form cannot take online payment, every buyer who chooses to pay on delivery has their order cancelled at once. They read "we cannot take payment online yet. Contact us directly to pay." Taskiem does not warn you when you save.

**On the web**

1. In the menu, under Selling, choose **Storefront**, then **Page**, and go down to **Forms**. For a form on another page, choose **Fronts**, then the page. Under **Payments connection**, choose an account that is connected. **main (not connected)** cannot take money.
2. In the same place, check that **Customers may pay at the door** is ticked. Without it there can be no fee.
3. On **Desk**, under **Order forms**, press **More on this form**.
4. Under **Paid when ordering, by buyers who pay on delivery (₦)**, type the amount, such as 1,000. Press **Save**.
5. Send yourself a test order, and see that it asks for the money.

**What happens next:** the form tells buyers "If you choose to pay on delivery, you pay ₦1,000 now to confirm your order and the rest when it arrives." The order comes to the desk only when the fee is paid. The rest is paid at the door. The fee is not asked for from a buyer who collects the order, who pays for all of it online, or whose whole order costs no more than the fee.

If you then cancel a paid order, the order says **Refund due**, and you must send the fee back. The message to the buyer names what they paid.

**To undo it:** clear the box and press **Save**.

### If you are a customer: take the extra, use a code or pay a fee

**On the web**

1. On the order form, choose your package. Tick the box under the packages if you want the extra product.
2. If you have a code, type it under **Have a code?**
3. If you want to pay on delivery, choose **When it arrives**. The form says if you must pay a part now.
4. Fill in your details and press **Send order**.
5. If there is a part to pay now, the page says how much, and until what time your order is held. Pay on that page. For a bank transfer, press **Pay by bank transfer** and send the exact amount to the account number shown.

**What happens next:** the business calls you. You pay the rest when it arrives. Never enter a password or card PIN on this page, and never give a code from your bank to anybody. If you do not pay the part in time, the order ends and you can order again.

**To undo it:** when the business calls, tell them you no longer want it.

## Every setting

### Use the order desk

- **What it does:** sends each order from the form to a sales person.
- **Choices:** on. It cannot be turned off for one form.
- **Starts as:** **Not on the desk**.
- **When you change it:** it counts for orders sent from then on.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Desk**, **Order forms**.

### The extra product

- **What it does:** offers one more product in a tick box under the packages.
- **Choices:** **No extra**, or one product that the page can sell.
- **Starts as:** **No extra**.
- **When you change it:** the form changes at once.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Desk**, **Order forms**, **More on this form**.

### Its price with an order (₦)

- **What it does:** what the buyer pays for the extra.
- **Choices:** from ₦1 to ₦100,000,000.
- **Starts as:** empty. You must type it.
- **When you change it:** new orders pay the new price.
- **Who can change it:** an owner or an admin.
- **Where:** web, in **More on this form**, after you choose a product.

### The words buyers read (optional)

- **What it does:** the words beside the tick box.
- **Choices:** up to 60 letters, with no link.
- **Starts as:** empty. The form then says "Add" and the product's name.
- **When you change it:** buyers read the new words at once.
- **Who can change it:** an owner or an admin.
- **Where:** web, in **More on this form**, after you choose a product.

### Ask buyers for a discount code

- **What it does:** shows **Have a code?** on the form. A code comes off the goods, never the delivery fee.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** the form changes at once.
- **Who can change it:** an owner or an admin.
- **Where:** web, in **More on this form**.

### Paid when ordering, by buyers who pay on delivery (₦)

- **What it does:** sets the commitment fee.
- **Choices:** empty for none, or an amount from ₦1.
- **Starts as:** empty.
- **When you change it:** new orders pay the new fee.
- **Who can change it:** an owner or an admin.
- **Where:** web, in **More on this form**, only for a form whose buyers may pay at the door.

## Messages it sends

Putting a form on the desk or changing these things tells nobody. A buyer whose order asks for a fee sees it on the order's page, where they pay. They are not sent the fee by message.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "You have no order form yet. Turn on orders for your shop or a page first." | Make an order form in **Storefront** first. |
| "Nobody works the desk yet. Add a member with the Sales person role, or orders wait here for you." | Add a sales person: in the menu, under Team, choose **Staff**. |
| "Enter what the extra costs, in naira." | Type the price. **Save** does not work without it. |
| "the extra shows under a form's packages, and this form has none, so buyers would not see it. Use it on a form that sells in packages" | Choose another form, or clear the extra with **No extra**. |
| "an extra's words are up to 60 letters, with no link" | Make the words shorter, and take out any link. |
| "Enter an amount in naira, or leave it empty for none." | Type only the amount, such as 1000. |
| "This is for a form whose buyers may pay at the door. Turn that on in the form's settings first." | In **Storefront**, under **Forms**, tick **Customers may pay at the door** and save. Then come back. |
| "taking payment when customers order needs a verified business: ask for payment after you accept instead, or ask Taskiem to verify the business" | Get your business verified first, or go without the fee. |
| "publishing needs a verified phone: link your WhatsApp or Telegram (Account), or have a field agent set the page up" | Link your WhatsApp on **Account**, then save again. |
| "with four-eyes publishing, add the Orders confirmed by your sales people template from Templates and have a second person publish it" | Your business needs two people for such a change. Follow what it says with a second person. |
| "that is not an order form of yours" | Load the page again. |
| The customer reads "… is not available right now. Please send your order without it." | The extra has finished. Choose another product, or put it back in stock. |
| The customer reads "Not enough Parfait in stock to add it. Please send your order without it." | The same. |
| The customer reads "Sorry, … cannot go ahead: we cannot take payment online yet. Contact us directly to pay." | Your form asks for the fee but cannot take money. Connect a way to be paid, or clear the fee. Ask the customer to order again. |

**Buyers do not see the extra.** The form does not sell in packages now. Make a form that does.

**Orders with a fee do not come to the desk.** They are not paid yet. See them on **Orders**. If the buyer does not pay in time, the order ends.

**I can't see Order forms.** You are a desk manager or a sales person, or E-commerce is off. Ask an owner.

## What it does not do

- It does not take a form off the desk.
- It does not offer more than one extra on a form.
- It does not let a buyer take two of the extra.
- It does not ask for a fee as a percentage, only an amount in naira.
- It does not give one product's orders to one sales person.

## Questions people ask

**Can I put only one of my forms on the desk?** Yes. Choose **Use the order desk** only beside that form.

**Will a commitment fee bring me more orders?** The page itself warns that it lowers how many people order. Try it on one form first.

**Does the sales person see that the fee was paid?** No. The desk does not say it. But an order with a fee comes to the desk only after it is paid. An owner can see the payment on **Orders**.

**Must the extra be cheaper than its usual price?** No. Any price from ₦1 is taken.

**Is a code needed to order?** No. A buyer can leave the box empty.

## Related

- The order desk (`desk/order-desk`): turning it on and adding sales people.
- Discount codes (`desk/discount-codes`): making codes and seeing how they did.
- Order forms (`shop/order-forms`): making a form, delivery areas and payment at the door.
- Selling in packages (`shop/selling-in-packages`): forms that can show the extra.
- Payment on a form (`shop/form-payments`): connecting a way to be paid.
- Orders from other tools (`desk/orders-from-other-tools`): sending orders to the desk from elsewhere.
- Cancelling and refunds (`orders/cancelling-and-refunds`): sending a fee back.
