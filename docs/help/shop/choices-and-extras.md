---
id: shop/choices-and-extras
title: Choices and extras
area: shop
also_called: [options, add-ons, toppings, extras, size, small and large, plate size, extra meat, add plantain, sauces, modifiers, variations, group of choices]
for: [owner, staff, customer]
who_can_see: [owner, admin, builder, operator, auditor, viewer]
who_can_change: [owner, admin]
needs: [storefront, stock]
on: [web, phone, chat]
sources: [web/src/pages/OptionsEditor.tsx, web/src/pages/ChatToolForms.tsx, web/src/pages/FrontItems.tsx, web/src/pages/ChatStaff.tsx, web/src/lib/fronts.ts, web/src/lib/orders.ts, web/src/lib/tools.ts, mobile/lib/chat/option_groups.dart, mobile/lib/chat/product_form.dart, mobile/lib/chat/products_page.dart, api/stock.go, engine/storefront/options.go, engine/publicweb/bag.go, engine/publicweb/forms.go, engine/publicweb/templates/shared/shop.html, engine/access/access.go]
verified: 21ea06e43
---

# Choices and extras

## What it is

Choices let a customer say how they want a product. They pick a size, such as Regular or Large. They add extras, such as plantain or an egg. Each choice can add to the price. Taskiem adds it all up, so you do not have to work it out in a chat.

## When to use it

- You sell a plate in two sizes at two prices.
- Customers can add meat, plantain or sauce to their food.
- You offer gift wrap or candles with a cake.
- You want the customer to say which flavour or which spice level.

If you count each size on its own, such as sandals in size 41 and 42, do not use this. Use sizes and colours, which keeps a count for each one.

## Words you will see

- **Choices**: everything a customer can pick on one product.
- **Group**: one question for the customer, such as Size or Extras. A product can have several.
- **Customers choose**: how many a customer may pick from the group.
- **One of them**: the customer takes exactly one.
- **Any number, or none**: the customer takes as many as they like, or nothing.
- **Up to a number, or none**: the customer takes nothing, or as many as you allow.
- **Adds**: what the choice adds to the price, in naira.

## Where to find it

- **Web:** open **Chat** in the menu, then **Taskiem**. Type `/`, choose **Products** and press the product. **Choices** is near the bottom.
- **Phone:** on the **Today** tab, tap **Products**, then **Your products**, and tap the product. **Choices** is at the bottom.
- **Chat:** you cannot set choices by typing. Type `/products` to open the **Products** tool.

## Who can use it

An owner or an admin sets the choices. On the phone, others who can open the product can read its choices but not change them. On the web, they do not see them there.

A cashier or a shift manager can still pick choices for a customer when they add a product to an order.

The **Online shop** and **Stock** parts must be on. An owner turns them on, on the web, in **Settings**, **What your business uses**. A shop page open to the public may not be on yet for every business.

## How to

Pressing **Save draft** on the **Storefront** page turns choices off for the whole shop, for now. After you use it, look at your shop page. If choices have gone, see "If something goes wrong" on this page.

### Let customers choose a size

Use this when a customer must pick one, such as Regular or Large.

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Beside **Choices**, press **Add choices**.
3. In **Group 1**, type what they choose, such as `Size`.
4. Under **Customers choose**, leave **One of them**.
5. In **Choice 1**, type the usual size, such as `Regular`. Leave **Adds** empty.
6. Press **Add a choice**. Type `Large`, and in **Adds** type `1000`.
7. Press **Save changes**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Under **Choices**, tap **Add choices**.
3. Under **What they choose**, type `Size`.
4. Under **Customers choose**, tap **One of them**.
5. Fill in **Choice 1**, then tap **Add a choice** and fill in the next one with what it **Adds**.
6. Tap **Done**, then **Save**.

**In chat**

You cannot do this by typing. Type `/products` and do it in the tool.

**What happens next:** within about a minute, your shop page shows the group with the first choice already picked. Put the usual one first. If Jollof rice is ₦3,500 and Large adds ₦1,000, a large plate is ₦4,500. Customers are not told.

**To undo it:** remove the group and save.

### Let customers add extras

Use this when a customer may take nothing, one, or several.

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Beside **Choices**, press **Add choices**. If there is a group already, press **Add** beside **Another group of choices**.
3. Type the name of the group, such as `Extras`.
4. Under **Customers choose**, choose **Any number, or none**. To set a limit, choose **Up to a number, or none** and type it in **Up to**.
5. Fill in each choice and what it adds, such as `Plantain` and `500`. Press **Add a choice** for the next.
6. Press **Save changes**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Under **Choices**, tap **Add choices**, or **Add another group**.
3. Under **What they choose**, type `Extras`.
4. Fill in each choice and what it **Adds**.
5. Tap **Any number, or none**. To set a limit, tap **Up to a number, or none** and set **Up to**. That limit shows only once there are two choices or more.
6. Tap **Done**, then **Save**.

**In chat**

You cannot do this by typing. Type `/products` and do it in the tool.

**What happens next:** the extras show on the product's page with what each one adds. Nothing is picked until the customer picks it.

**To undo it:** remove the group and save.

### Change a choice or its price

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Go to **Choices**. Change the words, or the number under **Adds**.
3. Press **Save changes**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Beside the group, tap **Change**.
3. Make the change, tap **Done**, then **Save**.

**In chat**

You cannot do this by typing. Type `/products` and do it in the tool.

**What happens next:** new orders use the new words and price. Orders you already have keep what the customer picked and what it cost.

**To undo it:** change it back and save.

### Remove a choice, or a whole group

**On the web**

1. Open the **Products** tool in your chat with Taskiem and press the product.
2. Beside the choice, press **Remove**. For the whole group, press **Remove** with the group's name, such as **Remove Extras**.
3. Press **Save changes**.

**On the phone**

1. Open **Today**, **Products**, then **Your products**, and tap the product.
2. Beside the group, tap **Change**.
3. Tap the **x** beside the choice. For the whole group, tap **Remove this group**.
4. Tap **Done** if you see it, then **Save**.

**In chat**

You cannot do this by typing. Type `/products` and do it in the tool.

**What happens next:** it leaves your shop page. A customer who had it in their bag reads "The choices for Jollof rice have changed. Please choose again."

**To undo it:** before you save, close the product without saving. After you save, type the choice in again.

### See what a customer picked

**On the web**

1. Open **Orders** in the menu.
2. Press the order. The choices are in brackets after the name: "1 × Jollof rice (Large, Plantain)".

The list of orders shows only "1 × Jollof rice". Open the order before you prepare it.

**On the phone**

1. Open the **Orders** tab and tap the order.
2. Read the choices after the name of the product.

**In chat**

Read the message that asks you to accept the order: the choices are in it. Typing `order` and its number shows the product and the total, but not the choices. Open the order on the web or the phone to be sure.

**What happens next:** nothing changes. You are only reading.

**To undo it:** there is nothing to undo.

### Choose a size or extras when you order (for customers)

You do not need a Taskiem account.

**On the web**

1. Open the shop's page and press the product, or press **Choose** beside it.
2. Pick a size if the shop asks. One is already picked for you, so check it.
3. Tick any extras. The words beside the name say how many you may take, such as "Choose up to 2".
4. Check the price on the button, then press the button to add it to your bag.

**On the phone**

Open the shop's link in your phone's browser and do the same.

**In chat**

If you order by writing to the shop, tell them the size and extras you want.

**What happens next:** your bag shows what you picked under the name, and the price includes it.

**To undo it:** before you send the order, remove the item from your bag and add it again. After that, write to the shop.

## Every setting

### Group name

- **What it does:** asks the customer the question, such as Size or Extras. On the phone the box is called **What they choose**.
- **Choices:** 1 to 40 letters, with no links. Two groups on one product cannot have the same name.
- **Starts as:** empty.
- **When you change it:** the page shows the new name within about a minute.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the product, under **Choices**.

### Customers choose

- **What it does:** says how many a customer may pick from the group.
- **Choices:** **One of them**, **Any number, or none**, **Up to a number, or none**.
- **Starts as:** **One of them**.
- **When you change it:** the next customer who opens the product sees it. With **One of them**, the first choice is picked for them.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the product, under **Choices**.

### Up to

- **What it does:** the most a customer may pick when you chose **Up to a number, or none**.
- **Choices:** from 1 to one less than the number of choices. With 3 sauces, up to 1 or 2.
- **Starts as:** empty on the web, 1 on the phone.
- **When you change it:** new customers can pick up to the new number.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the product, under **Choices**.

### Adds

- **What it does:** what this choice adds to the price of one.
- **Choices:** ₦0 to ₦10,000,000. It can only add. It cannot take money off.
- **Starts as:** empty, which adds nothing.
- **When you change it:** new orders use the new amount. Orders you already have do not change.
- **Who can change it:** owner, admin.
- **Where:** web and phone, in the product, under **Choices**, beside each choice.

## Messages it sends

None of its own. What the customer picked is part of their order.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Give each group of choices a name, such as Size or Extras." | The group has no name. | Type one. You cannot save until you do. |
| "Add a choice to Size." | The group is empty. | Add a choice, or remove the group. |
| "Give each choice of Size a name." | A choice box is empty. | Type a name, or remove that choice. |
| "Large is in Size twice." | Two choices have the same name. | Change one. |
| "Type what Large adds in naira, such as 500." | What you typed under **Adds** is not an amount. | Type numbers only. |
| "Say how many of Extras a customer may choose: 1 to 2." | **Up to** is empty, or as big as the number of choices. | Type a smaller number, or choose **Any number, or none**. |
| "A group's name is up to 40 characters." or "A choice's name is up to 40 characters." | The name is too long. | Shorten it. |
| "an item has up to 5 groups of choices" | It has 5 already. | Join two groups, or remove one. |
| "Size has 1 to 10 choices" | The group has more than 10. | Split it into two groups. |
| "a group's name is 1 to 40 characters, with no links" or "each choice of Size is 1 to 40 characters, once, with no links" | A name has a web address in it, is used twice, or is too long. | Use plain words. |
| "two groups of choices are named Size; give each its own name" | Two groups have one name. | Rename one. |
| "a choice adds ₦0 to ₦10,000,000" | The amount is too big or below 0. | Type an amount in between. |
| "a size or colour has its product's choices: change them on the product" | You opened one size of a product. | Open the product itself. |
| "Your products table has as many columns as your plan allows: remove one you do not use on the Tables page, then add the choices again." | Your table is full. | Remove a column you do not use on the **Tables** page. |
| Choices have gone from every product on your shop page | Somebody pressed **Save draft** on the **Storefront** page. For now, that turns choices off for the whole shop. | Open a product that never had choices, add a group to it and save. The choices on the other products come back. Then remove that group and save. |
| **Choices** is not in the product on the web | Only an owner or an admin sees it there. | Ask one of them. |
| "The choices for Jollof rice have changed. Please choose again." (a customer sees this) | The shop changed the choices while the item was in the bag. | The customer picks again. |

## What it does not do

- It does not count choices. It cannot stop customers taking plantain when plantain is finished. Remove the choice until it is back.
- It does not ask about choices in the **Sell** tool at the counter. That tool records the plain price only.
- It cannot take money off. To sell a small size for less, make the small price the product's price, and let the bigger size add to it.
- It holds up to 5 groups on a product and 10 choices in a group.
- It does not copy choices from one product to another. Type them again.
- It cannot be set by typing in chat.

## Questions people ask

**What is the difference between this and sizes and colours?** Sizes and colours keep a count for each size, so size 42 can sell out alone. Choices keep no count. Use choices for food and extras.

**Can I make the customer take at least one extra?** Only one, not more: choose **One of them**. To let them say no, add a choice called None.

**Which choice is picked first?** With **One of them**, the first in your list. Put the one most people buy there.

**Can one choice be free?** Yes. Leave **Adds** empty.

**Will the kitchen see it?** Yes, when they open the order on the web or the phone. The list of orders on the web, and the answer to `order` in chat, leave the choices out.

## Related

- Products (`shop/products`): add what you sell, with prices and photos.
- Sizes and colours (`stock/sizes-and-colours`): sizes you count one by one.
- More pages (`shop/more-pages`): a second page with its own items and choices.
- New order (`orders/new-order`): pick choices for a customer yourself.
- One order (`orders/one-order`): read what the customer picked.
