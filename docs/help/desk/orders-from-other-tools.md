---
id: desk/orders-from-other-tools
title: Orders from other tools
area: desk
also_called: [WooCommerce, WordPress shop, my website orders, connect my website, webhook, integration, API, Shopify, Google Sheets, Excel orders, import orders, upload orders, CSV, bring in a file, spreadsheet of orders, secret, "Your link is ready", signature does not match, orders not coming from my website]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce, an order form on the desk]
on: [web]
sources: [web/src/pages/DeskMore.tsx, web/src/pages/Desk.tsx, web/src/lib/deskMore.ts, web/src/lib/desk.ts, api/desk_inbound.go, api/server.go, engine/storefront/outside.go, engine/desk/profit.go, engine/access/access.go]
verified: 5be429cbd
---

# Orders from other tools

## What it is

If you sell on a WooCommerce shop, on another website, or keep orders in a sheet, you can send those orders to your Taskiem desk. They are then called, confirmed and given to a rider like any other order.

There are two ways:

- **A link for a tool.** You give a link and a secret to the person who runs your website. New orders then come by themselves.
- **A file.** You bring in a sheet of orders by hand, when you want.

Taskiem keeps the items and prices as the other tool has them. It does not check them against your products, and it takes nothing off your stock.

## When to use it

- Your website has a WooCommerce shop, and you want your sales people to call its buyers from Taskiem.
- Orders come to a Google Form or an Excel sheet, and you want them on the desk.
- Orders stopped coming from your website.
- Somebody asks you for a "webhook" for your website. This is it.

## Words you will see

- **WooCommerce**: a shop that people add to a WordPress website.
- **Link**: a web address that takes orders in. Your website sends to it. Nobody opens it in a browser.
- **Secret**: a long word that proves an order really came from your tool. It is shown once.
- **CSV**: a plain kind of sheet file. Excel and Google Sheets can both save one.
- **ref**: the other tool's own number for the order. Taskiem uses it to know an order it has already.
- **Last heard from**: when an order last came through the link.
- **Webhook**: the WooCommerce word for sending each order to a link by itself.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Desk**. Go down to **Orders from other tools**.
- **Phone:** the phone app does not have this. Open Taskiem in your phone's browser.
- **Chat:** you cannot do this in chat.

## Who can use it

Owners and admins, and a person with the **Desk manager** role. A sales person does not see this part of the desk. They see the orders that came, with "From WooCommerce", "From A file" or "From Another website or tool", and the shop's own number for the order.

It needs the **E-commerce** part, which an owner turns on in **Settings**, **What your business uses**. When that part is off, the links take no orders.

The orders join one of your order forms. If that form is not on the desk, they go to **Orders** and not to the desk.

## How to

### Connect a WooCommerce shop

You make the link in Taskiem, then paste it in WooCommerce. If somebody else runs your website, send them the link, the secret and the second list of steps. Send the secret only to that person: whoever has both can put orders on your desk.

**On the web**

In Taskiem:

1. Open **Desk** and go to **Orders from other tools**.
2. Press **Add a link for a tool**.
3. Type a **Name**, such as My website. Leave **WooCommerce** under **What sends the orders**.
4. If you have more than one order form, choose **The form its orders join**.
5. Press **Add**. **Your link is ready** opens.
6. Copy the **Link** and the **Secret** and keep them safe. The secret is not shown again.
7. Press **I have copied it**.

In WooCommerce, on the website:

1. Open **WooCommerce**, then **Settings**, then **Advanced**, then **Webhooks**.
2. Add a webhook. Set its status to active, and its topic to **Order created**.
3. Paste the link as the **Delivery URL** and the secret as the **Secret**, and save.
4. Add a second webhook with the topic **Order updated**, and the same link and secret.

Both are needed. An order that waits for an online payment is left at first. It comes with **Order updated** when it is paid.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** make a test order on your website. In a moment it is on the desk, and the link says "1 order" and when it was last heard from. If nothing comes, see "If something goes wrong" on this page.

Taskiem sends the buyer nothing when the order comes in. When a sales person presses **Confirmed**, the buyer gets the same message as for any other order.

**To undo it:** press **Remove** beside the link. Ask the person who runs the website to delete the two webhooks too.

### Connect another website or tool

You need somebody who writes code for that website. You make the link, and they do the rest.

**On the web**

1. Open **Desk** and go to **Orders from other tools**.
2. Press **Add a link for a tool** and type a **Name**.
3. Under **What sends the orders**, choose **Another tool**, and press **Add**.
4. Copy the **Link**, the **Secret** and what is under **How to send an order**, and press **I have copied it**.
5. Send all three to that person. The part of this page called "For the person who writes the code" says more.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** each order they send is on your desk in a moment. The link shows how many came. Taskiem sends the buyer nothing until the order is confirmed.

**To undo it:** press **Remove** beside the link.

#### For the person who writes the code

This part is technical. It is for **Another tool**.

- Send each order as a `POST` to the link, with a JSON body.
- `ref`, `name`, `phone` and at least one line are needed. Each line needs `name`, `quantity` and `price_kobo`.
- Amounts are in kobo: ₦3,500 is 350000.
- Make the HMAC-SHA256 of the exact body you send, with the secret as the key. Put it as small-letter hex in the header `X-Taskiem-Signature`, after `sha256=`.
- Keep the secret on your server. Never put it in a page that a visitor's browser opens.
- An order has at most 50 lines, and the body at most 256 KB. A `ref` has at most 120 characters.

```json
{"ref": "W-1001", "name": "Hauwa Musa", "phone": "08035554031",
 "address": "9 Bode Thomas Street", "area": "Surulere", "note": "Ring the bell",
 "paid": false, "delivery_kobo": 150000,
 "lines": [{"name": "Jollof rice", "quantity": 2, "price_kobo": 350000}]}
```

| Answer | What it means | What to do |
| --- | --- | --- |
| 200, `"taken": true, "new": true` | The order is in. `reference` is its number in Taskiem. | Keep the reference. |
| 200, `"taken": true, "new": false` | Taskiem had an order with this `ref`. Nothing was changed. | Nothing. |
| 400 | Something in the order is wrong. The answer says what. | Correct it and send it again. |
| 401 | The signature does not match. | Sign the exact bytes you send, with this link's secret. |
| 404 | The link was removed, or the business turned off **E-commerce**. | Ask the owner. |
| 503 | The order was kept, but did not start. | Send it again with the same `ref`. |

### Bring in orders from a file

Check the file well first. Orders that came in cannot be taken out together. Each one must be cancelled by itself.

**On the web**

1. In your sheet, make the first row the names of the columns. These five are needed: `name`, `phone`, `item`, `quantity`, `price`. You may add `address`, `area`, `delivery`, `paid`, `ref` and `note`.
2. Put one item on each row. For an order of several items, write one row for each item, with the same `ref` and `phone` on all of them. See "What to put in each column" on this page.
3. Save the sheet as a **CSV** file.
4. Open **Desk** and go to **Orders from other tools**.
5. Press **Bring in a file** and choose the file. It comes in at once, with no question.
6. Read what it says, such as "2 orders brought in · 1 already here · 1 could not be read". Each row that failed is listed with the reason. Row 2 is the first order.
7. Correct those rows in your sheet and bring the file in again. The orders that came in before are not brought in twice.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** the good rows go to the desk, shared among your sales people. The others are left out. The buyers are told nothing yet.

**To undo it:** open each order on the desk and press **Cancelled**. There is no button to take back a whole file.

#### What to put in each column

| Column | Needed | What to put |
| --- | --- | --- |
| `name` | Yes | The buyer's name |
| `phone` | Yes | A Nigerian mobile number, such as 08035554041. If Excel dropped the first 0, that is fine |
| `item` | Yes | What they want |
| `quantity` | Yes | A whole number, such as 2 |
| `price` | Yes | The price of one, in naira, such as 3500 |
| `address` | No | Where to deliver. With no address, the order is a pickup |
| `area` | No | The delivery area, spelled as your riders' areas are, such as Yaba |
| `delivery` | No | The delivery fee, in naira |
| `paid` | No | `yes` if the buyer has paid. Anything else means they pay when it arrives |
| `ref` | No | Your own number for the order. The rows of one order have the same one |
| `note` | No | What the buyer asked for |

Do not use the same `ref` for two orders of one buyer, even in another file. Taskiem takes the second one as an order it has already, and leaves it out. If one row of an order cannot be read, the whole order is left out. With no `ref`, a row that is exactly the same as one before is left out.

### Stop a link

**On the web**

1. Open **Desk** and go to **Orders from other tools**.
2. Beside the link, press **Remove**.
3. Say yes to "Remove My website? Its link stops taking orders. Orders it brought stay."

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Removed." New orders from that tool are refused, and nobody in your business is told. Orders that came before go on as they were.

**To undo it:** a removed link cannot come back. Add a new one, and put the new link and secret in the other tool.

If you lost the secret, or the wrong person saw it, do the same: remove the link and add a new one.

## Every setting

### Name of a link

- **What it does:** lets you tell your links apart.
- **Choices:** up to 80 letters.
- **Starts as:** empty.
- **When you change it:** it cannot be changed. Remove the link and add another.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a link for a tool**.

### What sends the orders

- **What it does:** tells Taskiem how the orders will be written.
- **Choices:** **WooCommerce** or **Another tool**.
- **Starts as:** **WooCommerce**.
- **When you change it:** it cannot be changed. Remove the link and add another.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a link for a tool**.

### The form its orders join

- **What it does:** the orders are treated as if they came from this order form. If the form is on the desk, they go to the desk.
- **Choices:** any of your order forms. It shows only when you have more than one.
- **Starts as:** your first form.
- **When you change it:** it cannot be changed. Remove the link and add another.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Desk**, **Add a link for a tool**. Orders from a file always join the order form of your home page.

## Messages it sends

Taskiem sends no message to the buyer when an order comes in. After that:

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| The order given to them, in their chat | The sales person, if they linked WhatsApp or Telegram | The order reaches the desk | As for any other order |
| "Ada's Kitchen: Your order AD-UEAQ6S is confirmed. We will deliver it soon." | The buyer | A sales person presses **Confirmed** | As for any other order |

The number in the buyer's message is Taskiem's own, not your website's. The order on the desk shows yours too, as "The shop's number: 1045". Tell your sales people to say your shop's name and that number when they call.

Owners, admins and desk managers are told when an order from a link could not come in, and why. They are also told when a WooCommerce order that is here was cancelled, refunded or failed there. It comes in the bell, and in the chat each one linked. Nobody is told when a link stops working. Look at **Last heard from** beside the link now and then.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| The link says "No order yet" | The other tool is not sending, or has the wrong link or secret. | In WooCommerce, check that both webhooks are active, with the right link and secret. If you lost the secret, add a new link. |
| One WooCommerce order did not come, and others did | It is not yet paid, or was cancelled, refunded or already completed. Or the phone is not a Nigerian mobile number, or there is no name. You are told about the last two, in the bell and in the chat you linked. | Look at the order in WooCommerce. If the phone is wrong, get the right number and bring the order in with a file of one row. |
| The order was cancelled on your website, but it is still on the desk | Taskiem does not cancel it by itself, because a rider may be on the way. You are told, in the bell and in the chat you linked. | Open it on the desk and press **Cancelled** too. |
| The orders came, but not to the desk | The form they join is not on the desk. | Turn the form on under **Order forms** on **Desk**. The ones that came before are in **Orders**. |
| "the order's signature does not match the secret of this link" (to the other tool) | The secret there is wrong, or belongs to another link. | Put the right secret. If you do not have it, add a new link. |
| "the file is not a CSV with a first row of column names and at least one order" | It is an Excel file, or it is empty. | Save the sheet as CSV and choose that file. |
| "the file has no column named phone" (or item, quantity, price) | The first row does not have that word. | Name the column so. Capital or small letters are the same. |
| "the file is too large (1 MB at most)" or "a file brings in up to 500 orders" | The file is too big. | Make two files. |
| "Row 4: The buyer's phone is not a Nigerian mobile number." | A digit is missing, or it is not a mobile number. | Correct it and bring the file in again. |
| "Row 5: The quantity is not a whole number above nothing." | It is empty, a word, or has a point such as 1.0. | Type a whole number. |
| "Row 6: The price is not an amount in naira." or "The delivery fee is not an amount in naira." | There are letters in it. | Type the number only. |
| "Row 7: The order has no buyer's name." | The name is empty. | Type it. |
| "already here", but the order is new | Its `ref` was used before, for the same phone number. | Give it a `ref` of its own and bring it in again. |
| "Another row of this order could not be read, so none of it was brought in." | An order of several rows has a wrong one. | Correct that row and bring the file in again. |
| "a business keeps up to 10 links for orders; remove one first" | You have 10 links. | Remove one you no longer use. |
| No rider is offered the order | No rider covers the area as it is written, such as Surulere. | Open the order and press **Choose the rider**. |
| There is no **Orders from other tools** on your desk | Your role does not manage the desk. | Ask an owner. |

## What it does not do

- It does not take the goods off your stock, or off what a rider holds. Count them yourself.
- On **Profit**, the goods of these orders cost ₦0, so the page shows more made than you made.
- It does not send anything back to the other tool. When an order is delivered here, mark it there too.
- It does not send the buyer a page to follow the order.
- It does not bring in old orders of a WooCommerce shop. Use a file for those.
- It does not read a Google Sheet by itself. Save it as a CSV and bring it in.
- It is not in the phone app.

## Questions people ask

**Does it work with Shopify, or with a form on my website?**
Not by itself. Somebody must write code that sends each order in the way this page says. Or save the orders as a CSV and bring them in.

**Will an order come twice if WooCommerce sends it twice?**
No. One link takes the same order once.

**I have two WooCommerce shops. Can both send?**
Yes. Add a link for each. Both may have an order 1234.

**Are the prices checked?**
No. They are the prices of the other tool, with its delivery fee, tax and discount.

**Is it safe to give out the link?**
The link alone does nothing, because each order must be signed with the secret. Give the secret only to the person who sets it up. Taskiem never asks you for it.

**How do I see how much my website brings?**
Open **Profit** and go to **By source**. The orders are under "WooCommerce", "Another website or tool" or "A file". Orders from two WooCommerce shops are counted together.

## Related

- The order desk (`desk/order-desk`): where the orders go, and who gets each one.
- Answering an order after you call (`desk/answering-orders`): what a sales person does with them.
- Order forms on the desk (`desk/order-forms`): putting a form on the desk.
- Giving orders to riders (`desk/giving-orders-to-riders`): choosing the rider yourself.
- Riders (`desk/riders`): the areas each rider covers.
- Profit from the desk (`desk/profit`): what the orders made.
- Your page on your website (`shop/your-page-on-your-website`): putting Taskiem's own order form on your website instead.
