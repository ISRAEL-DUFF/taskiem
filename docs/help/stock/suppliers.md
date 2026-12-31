---
id: stock/suppliers
title: Suppliers
area: stock
also_called: [my suppliers, who I buy from, vendors, distributors, add a supplier, add supplier, remove a supplier, delete a supplier, retire a supplier, supplier's phone number, send the link again, what I owe suppliers, what you buy, wholesaler, depot]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [stock]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontSuppliers.tsx, web/src/pages/TreatLine.tsx, web/src/pages/Storefront.tsx, web/src/lib/purchases.ts, web/src/lib/treat.ts, web/src/lib/tools.ts, mobile/lib/chat/purchases_page.dart, mobile/lib/chat/supplier_items.dart, mobile/lib/chat/stock_page.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, mobile/lib/api/transport.dart, api/server.go, api/stock_purchases.go, api/whatsapp_purchases.go, api/chat_actions.go, api/areas.go, engine/stock/purchases.go, engine/stock/purchases_lines.go, engine/stock/purchaselines.go, engine/publicweb/reach.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 983da2648
---

# Suppliers

## What it is

**Suppliers** is the list of everyone you buy from. For each one you see their phone number, how your orders reach them, how many orders are open, and what you owe them.

You add a supplier once. After that you can send them orders, record the goods that come, and record what you pay.

## When to use it

- You buy from a new depot, farm or market trader, and want to order from them through Taskiem.
- You want to know what you owe a supplier.
- You stopped buying from someone.
- A supplier says they never got the link.
- A supplier has joined Taskiem, and you want your orders to go straight to their business there.
- You want to change what happens to an item when it comes from a supplier.

## Words you will see

- **Your suppliers**: the people and businesses you buy from now. On the phone this is **Current**.
- **Retired suppliers**: those you stopped buying from. On the phone this is **Retired**.
- **Owed**, or **you owe**: for a supplier who is not on Taskiem, the value of the goods you recorded as received, less what you recorded as paid.
- **Gets orders by text message until they tap the link**: the supplier has not opened the link yet. On the phone it says **Orders by text till they link**.
- **Gets orders on WhatsApp** or **Gets orders on Telegram**: the supplier tapped the link, and your orders go there.
- **Linked on Taskiem**: the supplier has their own business on Taskiem and is linked with yours. Your orders go straight into their business.
- **What you buy**: the items you have ordered from this supplier, and what you said should happen to each when it comes.

## Where to find it

- **Web:** in the menu, under Selling, choose **Storefront**, then **Suppliers** at the top. Or, on the **Stock** page, press **Suppliers** beside **Orders to suppliers**.
- **Phone:** tap the **Orders** tab, tap the round **+**, then **Stock in**. The Stock page opens. Beside **Orders to suppliers** tap **Supplies**, then the people button at the top, **Suppliers**. Or, in your chat with Taskiem, open **Tools**, choose **Your orders**, then **Open suppliers**.
- **Chat:** type `suppliers`.

## Who can use it

An owner or an admin can see the list and change it.

A cashier, a shift manager and other staff can open the page, but it says "You do not have access to this. An owner can give it to you, under Team." In chat they are told that suppliers "are kept by its owners and admins".

The **Stock** part of Taskiem must be on for your business. An owner turns it on, on the web, in **Settings**, **What your business uses**.

Text messages must be set up on your Taskiem. If they are not, the page says "Suppliers need text messages", and you cannot add a supplier. Text messages, WhatsApp and Telegram may not be on yet for every business.

## How to

### Add a supplier

Adding a supplier sends them a text message with a link. You cannot call it back. No message goes if they already get messages from your business on WhatsApp or Telegram.

You need their mobile number. It cannot be changed later, so check it first.

**On the web**

1. Open **Suppliers** and press **Add a supplier**.
2. Type their **Name**, such as Mama Nkechi Foods. It can be up to 80 characters.
3. Type their **Mobile number**, like 0803 123 4567.
4. Under **What they supply**, tick the items you buy from them. This list shows only when you keep stock. "(now Dangote Depot)" beside an item means it has another supplier now. If you tick it, it moves to the new one.
5. Press **Add the supplier**. The button stays grey until there is a name and a full mobile number.

**On the phone**

1. Open **Suppliers** and tap **+** at the top.
2. Type their **Name**.
3. Type their **Mobile number**, or tap **Saved** to pick a number you have saved.
4. Under **What they supply**, tap the items you buy from them.
5. Tap **Add the supplier**.

**In chat**

1. Type `add supplier Mama Nkechi Foods 0803 123 4567`. To name what they supply, add it at the end, like `for rice, zobo`. Only things you count in stock can be named there.
2. Taskiem asks if you want to add them. Reply **Yes**.

**What happens next:** they are on your list. Your Taskiem says "added; the link is on its way by SMS". If your text messages for the month are used up, it says the link was not sent. Press **Send the link again** once you have more. The items you ticked now name them as the supplier, so **Order what is low** knows who to order from.

**To undo it:** retire the supplier. The text message has gone and cannot be taken back.

### See your suppliers and what you owe

**On the web**

1. Open **Suppliers**.
2. Read each row. It shows the phone number, how orders reach them, open orders, and what you owe.
3. On a wide screen, press a supplier's name. It opens beside the list, with your latest orders to them and what you buy from them. Press an order to open it.

**On the phone**

1. Open **Suppliers**. The top shows **You owe them**, for all your suppliers together.
2. Tap a supplier to see what you owe that one.

**In chat**

1. Type `suppliers`. Taskiem lists each one with open orders and what is owed.

For a supplier linked on Taskiem, what is owed is their bills you have not paid.

**What happens next:** nothing changes. You are only looking.

**To undo it:** there is nothing to undo.

### Change a supplier's name

**On the web**

1. Open **Suppliers** and press **Change** on the supplier. On a wide screen, press the supplier's name first: the buttons are beside the list.
2. Type the new **Name**.
3. Press **Save**.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **Change**.
3. Type the new **Name** and tap **Save**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** the items that name this supplier take the new name too. The supplier is not told.

**To undo it:** change the name back.

### Change a supplier's phone number

You cannot change the number on the web, on the phone or in chat. Retire the supplier, then add them again with the new number.

**On the web**

1. Open **Suppliers** and press **Retire** on the supplier. On a wide screen, press the supplier's name first: the buttons are beside the list. Press **OK**.
2. Press **Add a supplier** and add them with the new number.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **Retire**, then **Retire** again.
3. Tap **+** and add them with the new number.

**In chat**

You cannot retire a supplier by typing. Use the web or the phone.

**What happens next:** the new entry starts empty. Old orders, and anything you still owe on them, stay with the old one under the retired suppliers. What you said about each item you buy is not carried over, so the next orders ask again.

**To undo it:** a retired supplier cannot be brought back as they were. You can only add them again.

### Retire a supplier

Retiring takes the supplier off your list. It does not cancel their open orders, and it does not clear what you owe.

**On the web**

1. Open **Suppliers** and press **Retire** on the supplier. On a wide screen, press the supplier's name first: the buttons are beside the list.
2. You are asked "Their orders stay, and you can add them again. Items you buy from them need another supplier." Press **OK**.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **Retire**.
3. Tap **Retire** again. **Keep them** leaves things as they are.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** they move to your retired suppliers. They are not told. Items that name them keep the old name, and **Order what is low** then says those items have no supplier on your list. Give those items another supplier. If you add the same supplier again with the same name, the items are theirs again.

**To undo it:** add them again with the same name and number. It starts a new entry. Their old orders stay with the old one.

### See suppliers you retired

**On the web**

1. Open **Suppliers** and press **Show retired suppliers**.
2. Press **Show current suppliers** to go back.

**On the phone**

1. Open **Suppliers** and tap **Retired**.
2. Tap **Current** to go back.

**In chat**

The list in chat shows only the suppliers you buy from now. Use the web or the phone.

**What happens next:** you see their names and what is still owed. There are no buttons on them.

**To undo it:** there is nothing to undo.

### Send a supplier the link again

This sends another text message. You can do it once every 10 minutes for each supplier.

**On the web**

1. Open **Suppliers** and press **Send the link again** on the supplier. On a wide screen, press the supplier's name first: the buttons are beside the list.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **Send the link again**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** you see "Link sent to" and their name. The button shows only while the supplier gets orders by text message. Once they get orders on WhatsApp or Telegram, or are linked on Taskiem, it is not there.

**To undo it:** you cannot take the message back.

### Say a supplier is on Taskiem

Use this when the supplier has their own business on Taskiem and it is linked with yours as a supplier.

**On the web**

1. Open **Suppliers** and press **On Taskiem** on the supplier. On a wide screen, press the supplier's name first: the buttons are beside the list.
2. Under **Which business is it?**, choose their business.
3. Press **Save**.

If no linked business supplies you, the window says so and offers **Find them**.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **On Taskiem**.
3. Choose their business.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** new orders go straight into their business on Taskiem instead of by message. Their answers, delivery and invoice come back to you. **Prices** and **Statement** show on the supplier.

**To undo it:** do the same steps and choose **Not on Taskiem**. A supplier who was added from the link itself has no phone number here, so they cannot be unlinked.

### Change what happens to an item you buy

For each item you order from a supplier, Taskiem remembers whether to just record it, add it to stock, or keep track of it, and its label. You can change what it remembers.

**On the web**

1. Open **Suppliers** and press **What you buy** on the supplier. On a wide screen, press the supplier's name instead: **What you buy** is a list beside the others.
2. Press **Change** on the item.
3. Choose **Just record it**, **Add to stock** or **Keep track of it**, and a **Label** if you want one.
4. Press **Save** and the item's name.

**On the phone**

1. Open **Suppliers** and tap the supplier.
2. Tap **What you buy from them**.
3. Tap the item, choose, then tap **Save**.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** the change is for orders made after it. Orders already made keep what they had, and nothing already received moves.

**To undo it:** change it back the same way.

### Make Taskiem ask again about an item

**On the web**

1. Open **Suppliers** and press **What you buy** on the supplier. On a wide screen, press the supplier's name instead: **What you buy** is a list beside the others.
2. Press **Forget** on the item, then **OK**.

**On the phone**

1. Open **Suppliers**, tap the supplier, then tap **What you buy from them**.
2. Tap the item, tap **Forget**, then **Forget it**. **Keep it** leaves it.

**In chat**

You cannot do this by typing to Taskiem. Use the web or the phone.

**What happens next:** the item leaves the list. The next order of it from this supplier asks how to treat it.

**To undo it:** answer again on the next order. It is remembered again.

### If you are the supplier: get orders on WhatsApp or Telegram

You get a text message like this: "Ada's Kitchen added you as a supplier. Tap to get their orders on WhatsApp and confirm them with one tap:" and a link.

**On the web**

1. Open the link from the text message. A page with the business's name opens.
2. Press **Get updates on WhatsApp** or **Get updates on Telegram**. You see only the ones that business can use.
3. Send the message that is ready in the chat.

**On the phone**

1. Tap the link in the text message. A page with the business's name opens. You do not need the Taskiem app.
2. Tap **Get updates on WhatsApp** or **Get updates on Telegram**. You see only the ones that business can use.
3. Send the message that is ready in the chat.

**In chat**

It starts from the link, not from a word you type. If you lost the link, ask the business to send it again.

**What happens next:** their next orders come to you in that chat, with buttons to confirm or to ask for a change. If you never tap the link, orders come as text messages.

**To undo it:** send `stop` in that chat. Orders then come as text messages again. Send `start` to get them in the chat again.

## Every setting

There is nothing to set up about the list of suppliers itself. The Suppliers page also holds two settings for orders. **Approving orders** is explained in "Orders to suppliers". **Where linked suppliers deliver** is explained in "Orders to a linked supplier".

## Messages it sends

- **To a new supplier, by text message:** "Ada's Kitchen added you as a supplier. Tap to get their orders on WhatsApp and confirm them with one tap:" and the link, with your business's name. It goes when you add them and when you press **Send the link again**. You cannot turn it off or change the words.
- Changing a name, retiring a supplier or changing an item sends nothing to anyone.

If your text messages are used up, the link does not go, and Taskiem tells you so.

## If something goes wrong

| What you see | What it means and what to do |
| --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Only an owner or an admin sees suppliers. |
| "Suppliers and orders at Ada's Kitchen are kept by its owners and admins." (chat) | The same, in chat. Ask an owner or an admin to do it. |
| "Stock is not turned on for your business." | An owner turns it on, on the web, in **Settings**, **What your business uses**. |
| "Suppliers need text messages" | Text messages are not set up on your Taskiem, so suppliers cannot be used yet. |
| "Mama Nkechi Foods is already your supplier", or "that number is Mama Nkechi Foods's, who is already your supplier" | A supplier with that name or that number is on your list already. Use that one, or type another name. |
| "is not a mobile number Taskiem can reach (like 0803 123 4567)" | Check the number. It must be a Nigerian mobile number. |
| "a supplier's name is 1 to 80 characters" | Make the name shorter. |
| "another supplier is called Dangote Depot" | You are changing a name to one that is taken. Choose another. |
| "the link was not sent: your text messages for this month are used up" | Nothing went to the supplier. Call them, or press **Send the link again** once you have more text messages. |
| "wait a few minutes before sending it again" | The link went less than 10 minutes ago. Try again later. |
| "Bayo Rice Mills is that business already" | Another supplier on your list is already set as that business on Taskiem. Use that one. |
| "that is not one of your linked businesses" | The link with that business has ended, or it does not supply you. |
| "was added from your link with them and has no phone number" | This supplier came from a link, so they cannot be set to **Not on Taskiem**. |
| "Nothing in your catalogue is called eggs." (chat) | You do not count that item in stock. Leave it out after `for`, or add it to stock first. |
| "Write it like add supplier Dangote Depot 0803 123 4567 for rice, indomie." (chat) | The name or the number is missing, or the number is too short. |

**I can't see Suppliers.** Your role may not include it, or **Stock** is off for your business. In chat, `suppliers` then only gets "Sorry, I did not understand that."

**The supplier says no link came.** Check the number on their line. If it is wrong, retire them and add them with the right one. If it is right, press **Send the link again** after 10 minutes.

## What it does not do

- It cannot change a supplier's phone number.
- It cannot delete a supplier or bring a retired one back. It can only retire them and add them again.
- It cannot retire, rename or link a supplier in chat.
- It does not keep a supplier's address, email, bank account or a second phone number.
- It does not tell a supplier that you retired them.
- It does not bring in a list of suppliers from a file or from your phone's contacts.

## Questions people ask

**How do I add my rice supplier?** On the web or the phone, open **Suppliers** and choose **Add a supplier**. In chat, type `add supplier` with the name and mobile number.

**Must my supplier have Taskiem?** No. They get your orders by text message, or on WhatsApp or Telegram once they tap the link.

**Does the supplier pay for this, or need an app?** They need no Taskiem account. They only tap the link.

**My supplier changed their number. What do I do?** Retire them and add them again with the new number. Old orders stay with the old entry.

**I removed a supplier by mistake. Can I get them back?** Add them again with the same name and number. The old orders stay under your retired suppliers.

**If I retire a supplier, do I still owe them?** Yes. Retiring changes nothing about the money or the orders.

**Can my cashier see what we owe suppliers?** Not on this page. Only an owner or an admin can open it.

## Related

- Orders to suppliers (`stock/orders-to-suppliers`): order goods, record what came and what you paid.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): when the supplier has their own business on Taskiem.
- How to treat something you buy (`stock/treat-what-you-buy`): what Just record it, Add to stock and Keep track of it mean.
- Items you count (`stock/items`): give an item its supplier.
- Running out (`stock/running-out`): what is low, and when to order.
- Statements (`linked/statements`): what you and a linked supplier owe each other.
