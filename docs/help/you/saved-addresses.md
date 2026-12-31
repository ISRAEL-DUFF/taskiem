---
id: you/saved-addresses
title: Saved addresses
area: you
also_called: [your addresses, my addresses, delivery address, home address, work address, change my address, default address, address book, rider phone number, landmark, save this address, where them go deliver, remove my address]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/YouOrders.tsx, web/src/lib/youorders.ts, web/src/pages/PersonTools.tsx, mobile/lib/chat/addresses.dart, mobile/lib/chat/my_chat_tools.dart, mobile/lib/screens/you.dart, api/person_addresses.go]
verified: 081b02417
---

# Saved addresses

## What it is

You can keep the places where you want things delivered, such as Home and Work. When you order from a business, you pick one and do not type it again.

This is on **You**, your own side of Taskiem. On the web it is called **Your addresses**. On the phone it is called **Saved addresses**.

Example: Tolu keeps "Home", 12 Akoka Road, Yaba, near First Bank. When Tolu orders jollof rice for ₦3,500, Home is already chosen.

## When to use it

- You order for delivery often.
- You moved house, or your landmark changed.
- The rider should call somebody else, such as your sister.
- You want another address to be chosen first.

## Words you will see

- **Default**: the address that is already chosen when you order for delivery.
- **Area**: the part of town, such as Yaba.
- **Landmark**: something the rider can look for, such as "opposite the filling station".
- **Phone for the rider** (web), or **Phone for delivery** (phone): the number the rider should call, when it is not yours.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu, and under **Switch to** press **You**. Press **Settings** and go to **Your addresses**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Tap **Chats**, the three dots, **Settings**, then **Saved addresses**, under **Ordering**.
- **Chat:** no.

You can also save an address while you order, with **Save this address**.

## Who can use it

Everybody with a Taskiem account. Only you see your list. A business you order from sees the one address you chose, on that order only. If you own a business or work in one, nobody there sees your list.

This is not where your business sets its own address.

## How to

### Add an address

**On the web**

1. On **You**, press **Settings**. Under **Your addresses**, press **Add an address**.
2. **Name it**, such as Home or Work. Write the **Street and number**.
3. If you want, fill in **Area**, **Landmark** and **Phone for the rider**.
4. Turn on **Make this my default address** if it should be chosen first.
5. Press **Save address**.

**On the phone**

1. On **You**, tap **Chats**, the three dots, **Settings**, then **Saved addresses**.
2. Tap **Add an address**. Write the **Name** and the **Street and number**.
3. If you want, fill in **Area**, **Phone for delivery** and **Landmark**.
4. Turn on **Make this my default** if it should be chosen first.
5. Tap **Save**.

**What happens next:** it is on your list, and you can choose it when you order for delivery. Your first address becomes the default by itself.

**To undo it:** delete it.

### Change an address

**On the web**

1. On **You**, press **Settings**. Under **Your addresses**, press **Change** on the address.
2. Change what you want and press **Save address**.

**On the phone**

1. On **You**, tap **Chats**, the three dots, **Settings**, then **Saved addresses**.
2. Tap the address. Change what you want and tap **Save**.

**What happens next:** your next orders use the new one. Orders you already placed keep the old address. For those, write to the business.

**To undo it:** change it back.

### Choose which address comes first

**On the web**

1. On **You**, press **Settings**. Under **Your addresses**, press **Make default** on the address.

**On the phone**

1. Open **Settings**, **Saved addresses**, and tap the address.
2. Turn on **Make this my default** and tap **Save**.

**What happens next:** it shows **Default** and is chosen first when you order. The other one stops being the default.

**To undo it:** make another address the default.

### Delete an address

You cannot get a deleted address back. You would type it again.

**On the web**

1. On **You**, press **Settings**. Under **Your addresses**, press **Delete** on the address.
2. Read the question and press **Delete**.

**On the phone**

1. Open **Settings**, **Saved addresses**, and tap the address.
2. Tap **Delete**, then **Delete address**. **Keep it** leaves it.

**What happens next:** it leaves your list. Orders you placed with it keep their copy. If it was the default, the newest address left becomes the default.

**To undo it:** you cannot. Add it again.

### Use a saved address when you order

**On the web**

1. In a business's shop, press **Check out** and choose delivery.
2. Your default address is chosen. To use a different one, press **Change** and choose it, or choose another address and type it.
3. Check the delivery area and the fee, then place the order.

**On the phone**

1. In a business's shop, go to check out and choose delivery.
2. Your default address is chosen. To use a different one, pick it, or type a new one.
3. Check the delivery area and the fee, then place the order.

**What happens next:** the business sees that address on your order. If you gave a phone for the rider, it goes on the order too.

**To undo it:** once the order is placed, write to the business at once to change the address.

## Every setting

### Make this my default address

- **What it does:** this address is already chosen when you order for delivery. On the phone it is called **Make this my default**.
- **Choices:** on or off.
- **Starts as:** on for your first address, off for the others.
- **When you change it:** the next order uses it. Orders already placed do not change. You cannot turn it off on the default: make another one the default.
- **Who can change it:** only you.
- **Where:** in the form of the address. On the web, also **Make default** beside the address.

## Messages it sends

None. On the web you see a short line, such as "Address saved", "Work is your default address" or "Address deleted".

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "Please fill out this field." (web, in your browser's words) | The name or the street is empty. |
| "Give the address a name (Home, Work) and its street and number." (phone) | The name or the street is empty. |
| "That phone number does not look right. Check it, starting with 0 or +234." | Check the phone for the rider, or leave it empty. |
| "The name is at most 40 letters." | Make the name shorter. |
| "The street is at most 200 letters." | Make it shorter. Put directions in **Landmark**. |
| "You can keep up to 20 addresses. Delete one you no longer use first." | You have 20, the most you can keep. The button to add another is gone until you delete one. |
| "That saved address is gone. Choose another, or type the address." | You deleted it on another phone or computer while you were ordering. |
| "Your address was not saved." | You ordered with **Save this address**, and the order went but the address was not kept. Add it in **Settings**. |

**The rider went to the old place.** The order kept the address it was placed with. Call the business.

**The business does not deliver to my area.** Saving an address does not change where a business delivers. Ask it in the chat.

## What it does not do

- It does not change orders you already placed.
- It does not find your place on a map or check that the street is right.
- It does not work out the delivery fee. You choose the business's delivery area when you order.
- It keeps 20 addresses at most.
- It does not fill in your address on a business's web page where you are not signed in.

## Questions people ask

**Can businesses see all my addresses?** No. A business sees only the one on your order with it.

**Why is Home also in "Your saved things"?** It is the same address. There you can call it by its name, such as @home.

**Where is the default button on my phone?** Tap the address. The switch **Make this my default** is in the form. If it is not there, this one is already the default.

**Can I send food to my mother?** Yes. Save her address, and put her number as the phone for the rider.

**I want to change my shop's address. Is it here?** No. This list is only for what you buy. Your business's address is in the business, on its shop page: **Storefront**, **Business card**, **Address**. An owner or an admin changes it. See Set up your shop (`shop/set-up-your-shop`).

**Where can I get help?** On **You**, open **Settings**, go to **Help**, and ask a person at Taskiem. For an order already placed, write to the business.

## Related

- Order in a chat (`you/order-in-a-chat`): order for delivery.
- Your orders (`you/your-orders`): see the address on an order.
- Saved things (`paying/saved-things`): other things you keep, such as @mum.
- Your account (`you/your-account`): your own name and phone number.
