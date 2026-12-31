---
id: orders/quotes-and-questions
title: Quotes, questions and call-backs
area: orders
also_called: [quote, quotation, estimate, price request, request a quote, how much for, customer question, ask a question, enquiry, inquiry, call back, callback, call me back]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [orders, storefront]
on: [web, phone, chat]
sources: [api/chat_fronts.go, api/storefront_orders.go, api/chat_alerts.go, api/server.go, engine/storefront/quotes.go, engine/storefront/orders.go, engine/storefront/bookings.go, engine/storefront/answers.go, engine/storefront/matched.go, engine/storefront/paystack.go, engine/publicweb/changes.go, engine/publicweb/status.go, engine/access/access.go, engine/lang/messages/en.json, templates/library/storefront-quote.json, templates/library/storefront-enquiry.json, templates/library/storefront-callback.json, web/src/pages/StorefrontOrders.tsx, web/src/pages/StorefrontForms.tsx, web/src/lib/orders.ts, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/alerts.dart, mobile/lib/chat/approve.dart]
verified: 498722b4b
---

# Quotes, questions and call-backs

## What it is

Customers can send you three kinds of request from your shop page that are not orders yet:

- **A quote**: they say what they need and ask for your price. You send one price. They accept it and pay, or decline it.
- **A question**: they ask you something. You answer them yourself.
- **A call-back**: they ask you to phone them, and may say the best time. You call them yourself.

Example: Zainab asks for small chops for 80 guests. You type `quote AD-ME57SV 45000` and answer `yes`. She sees ₦45,000 on her page, with ₦22,500 to pay now.

## When to use it

- Your price depends on the job, as in catering, tailoring, printing, furniture or repairs.
- A customer asked for a price and is waiting for you.
- Someone asked a question on your shop page and you want to read it.
- Someone wants a call and you need their number and the best time.

## Words you will see

- **Quote**: a request for your price.
- **Question**: something a customer asked on your page.
- **Call-back**: someone who wants you to phone them.
- **Reference**: the request's number, such as AD-ME57SV. You need it to send a price.
- **needed by**: the date the customer needs it, if they gave one.
- **New**: it waits for you.
- **New prices to confirm** or **Waiting for the customer to confirm new prices**: you sent your price, and the customer has not answered.
- **Waiting for payment**: the customer accepted your price and has not paid yet.
- **Completed**: you answered, you called, or the work was marked ready.
- **Expired**: time ran out before the customer accepted, or before they paid.
- **Mark the question answered** and **Mark the call made**: what Taskiem asks you to approve once you have done it.
- **Is the work ready?**: what Taskiem asks you to approve when a paid quote is done.
- **Deposit**: the part the customer pays on accepting. For a quote it is half the price.

## Where to find it

- **Web:** in the menu, choose **Orders**, then **All customer orders**. The rows say **Quote**, **Question** or **Call-back**. To send a price, open **Chat**, then **Taskiem**.
- **Phone:** the **Orders** tab, **Older orders**, **From customers**. To send a price, open **Chats**, then **Taskiem**.
- **Chat:** type `quotes` in your chat with Taskiem to see the requests waiting for a price. Questions and call-backs come as a card there.

## Who can use it

| What | Who |
| --- | --- |
| See the requests in the list | Owner, admin, shift manager, cashier |
| See requests waiting for a price in chat, and send a price | Owner and admin |
| Read the customer's message, full phone number and best time | Owner |
| Approve **Mark the question answered**, **Mark the call made** and **Is the work ready?** | Owner |

A role of your own making can be given these too, except the approvals, which go to the owner. A cashier, shift manager or admin sees that a question came in, but not what it says. The owner must read it or pass it on.

You need a shop page with the form turned on. Shop pages, text messages, WhatsApp and Telegram may not be on yet for every business.

Before you send a price, make sure you can take money online: connect Paystack, on the web in **Connections**, **New connection**, or set up your Taskiem wallet to receive money. Without a way to pay, Taskiem does not send the price, and tells you why.

## How to

### See the requests waiting for a price

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Type `quotes` and send it.
3. Read what each customer needs, and by when.

**All customer orders** also shows each one as a **Quote**. Press one to read all of it, under **What they need** and **Needed by**, also after you have sent the price. An owner or admin sees these. A cashier or shift manager does not.

**On the phone**

1. Open **Chats**, then **Taskiem**.
2. Type `quotes` and send it.
3. Read what each customer needs, and by when.

**From customers** also lists them. Tap one to read all of it, under **What they need** and **Needed by**. An owner or admin sees these.

**In chat**

Type `quotes`. You see up to 20 requests, the oldest first, with the first 160 letters of each. If there are none, the answer is "No quote request is waiting for a price."

**What happens next:** nothing changes. A request stays in this list until you send its price.

**To undo it:** nothing to undo. You only looked.

### Send a customer your price

Check the price first. Taskiem asks before it sends, but a price is sent only once, and you cannot change it afterwards. Sending it messages the customer.

**On the web**

1. Open **Chat**, then **Taskiem**.
2. Type `quote`, the reference and the price, such as `quote AD-ME57SV 45000`, and send it.
3. Read the price and what the customer pays to accept it, then answer `yes`. To send nothing, answer `no`.

There is no button for this on the quote's own page, but the page shows what to type.

**On the phone**

1. Open **Chats**, then **Taskiem**.
2. Type `quote`, the reference and the price, such as `quote AD-ME57SV 45000`, and send it.
3. Read the price and what the customer pays to accept it, then answer `yes`. To send nothing, answer `no`.

**In chat**

Type `quote AD-ME57SV 45000`. You can write `350k` for ₦350,000. Write only the price after the reference, no other words. Taskiem shows the price and what the customer pays to accept it. Answer `yes` to send it, or `no` to leave it.

**What happens next:** after your `yes`, Taskiem answers, for example, "Sent AD-ME57SV: ₦45,000, with ₦22,500 to pay on accepting. It stands until Tue 5 Jan." The customer is sent the price with a link to accept it. Their price stands for 7 days.

**To undo it:** a price cannot be changed. If it was wrong, open the quote and press **Cancel order** before the customer accepts. The customer is told you cannot take it. Call them, and ask them to send a new request.

### Read a question a customer sent

Only the owner can read it. Showing the details is recorded in your business's audit log.

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**.
2. Press the row that says **Question**.
3. Press **Show customer's details**.
4. Read the **Message**, and their name and phone number.

**On the phone**

1. Open the **Orders** tab, **Older orders**, then **From customers**.
2. Tap the question. It has a chat icon, and so does a quote. The page you open is headed **Question** and the reference.
3. Tap **Show**, beside "Details hidden".
4. Read the message.

**In chat**

The card **Mark the question answered** tells you a question came in, but not what it says. Open the question on the web or the phone to read it.

**What happens next:** nothing is sent to the customer. Answer them yourself, by phone, text or WhatsApp.

**To undo it:** nothing to undo. The record that you looked stays in the audit log.

### Mark a question as answered

Answer the customer first. Taskiem does not send your answer for you.

If you will not answer it, press **Reject** (on the web) or **Decline** instead. The question is closed as **Declined**. The customer gets no message, but their page says "Your question was closed" and to contact you directly.

**On the web**

1. Open **Approvals**.
2. Find **Mark the question answered**. The reference shows which one.
3. Press **Approve**, then **Confirm**.

**On the phone**

1. Open **Chats**, then **Taskiem**.
2. Find the card **Mark the question answered**.
3. Tap **Approve**, then **Approve** again.

**In chat**

The card is in your chat with Taskiem. Press **Approve** on it, then **Approve** again.

**What happens next:** the question becomes **Completed**. The customer gets no new message, but their page says "Your question was answered".

**To undo it:** you cannot, on the web, on the phone or in chat. You can still call the customer.

### Call back a customer who asked

Only the owner can see the number and the best time. Showing the details is recorded in your business's audit log.

**On the web**

1. In the menu, choose **Orders**, then **All customer orders**, and press the row that says **Call-back**.
2. Press **Show customer's details**.
3. Look at **Best time**, if they gave one, and call the **Phone** number.
4. Open **Approvals**, find **Mark the call made**, press **Approve**, then **Confirm**.

**On the phone**

1. Open the **Orders** tab, **Older orders**, then **From customers**.
2. Tap the call-back. It has a phone icon.
3. Tap **Show**, look at the best time, then tap **Call**.
4. Open **Chats**, then **Taskiem**. On **Mark the call made**, tap **Approve**, then **Approve** again.

**In chat**

The card **Mark the call made** is in your chat with Taskiem. Get the number on the web or the phone, make the call, then press **Approve** on the card and **Approve** again. If you will not call, press **Decline**: the request is closed as **Declined**, and the customer's page says so.

**What happens next:** the request becomes **Completed**. The customer's page says that you have called them back.

**To undo it:** you cannot, on the web, on the phone or in chat. You can call them again at any time.

### Say the work for a quote is ready

Do this only when the work is done and the customer has already paid the deposit. If money is left to pay, approving sends the customer a message asking for it. Do not press **Reject** or **Decline** because the work is not ready yet: leave it until it is.

**On the web**

1. Open **Approvals**.
2. Find **Is the work ready?** with the quote's reference.
3. Press **Approve**, then **Confirm**.

**On the phone**

1. Open **Chats**, then **Taskiem**.
2. Find the card **Is the work ready?**
3. Tap **Approve**, then **Approve** again.

**In chat**

Press **Approve** on the card in your chat with Taskiem, then **Approve** again.

**What happens next:** the customer is sent a link to pay the rest, and the quote becomes **Completed**. It says **Completed** even before the rest is paid, so check that the money came.

**To undo it:** you cannot, on the web, on the phone or in chat. If you approved too early, call the customer.

### For customers: ask a business for a price

You do not need a Taskiem account.

**On the web**

1. Open the business's page and press **Request a quote**. The business may have given the button another name.
2. Write your name and phone number. Email is optional.
3. Under **What do you need?**, say what you want, how many, the size and the place.
4. Choose a date under **When do you need it?** if you have one.
5. Press **Send**.

**On the phone**

Open the business's page in your phone's browser. The steps are the same as on a computer.

**In chat**

You cannot send this form in a chat. If the business is on WhatsApp, you can write to them there.

**What happens next:** the page says "Your request was sent" and gives a reference. Keep that page. The business sends you a price by text message with a link, or by email if you gave one.

**To undo it:** there is no button to take a request back. Wait for the price and press **Decline**, or call the business.

### For customers: accept or decline a price

Look at the price and the amount to pay now before you press **Accept the quote**. The date in the message is the last day to accept. After you accept, you have 30 minutes to pay.

**On the web**

1. Open the link the business sent you. The page says **Your quote is ready**.
2. Read the price, and what you pay now.
3. Press **Accept the quote** and pay, or press **Decline**.

**On the phone**

Tap the link in the text message or email. The page opens in your browser, with the same two buttons.

**In chat**

You cannot accept in a chat. Use the link.

**What happens next:** if you accept, the page takes you on to payment. If you decline, it says "Your request was closed".

**To undo it:** you cannot change your answer on the page. If you declined, or did not pay in time, contact the business or send a new request.

### For customers: ask a question or ask for a call

**On the web**

1. Open the business's page and press **Ask a question** or **Request a call back**. The business may have given the button another name.
2. Write your name and phone number.
3. Write your question, or the best time to call.
4. Press **Send**.

**On the phone**

Open the business's page in your phone's browser. The steps are the same as on a computer.

**In chat**

You cannot send these forms in a chat. If the business is on WhatsApp, you can write to them there.

**What happens next:** the page says "Your question was sent" or "We'll call you back". The business contacts you on the number you gave.

**To undo it:** there is no button to take it back. Tell the business when they contact you.

## Every setting

| Setting | What it is | Can you change it? |
| --- | --- | --- |
| The form is on or off | Whether customers see the button on your page | Yes, in your shop's forms on the web. See "Order forms" |
| The form's name | The words on the button, up to 40 letters | Yes, in your shop's forms on the web |
| How long a price stands | 7 days | No, not on any screen |
| Deposit on a quote | 50% of the price | No, not on any screen |
| Time to pay after accepting | 30 minutes | No |
| Lowest and highest price | ₦1 to ₦100,000,000 | No |
| Time to send a price | No limit. The customer is told, however late you send it | No |

## Messages it sends

To the customer, by email if they gave one, or else by text message where it is on:

| When | What it says |
| --- | --- |
| They ask for a price | "We have your request AD-ME57SV. We will send you the price, with a link to accept it." |
| You send the price | "Your quote AD-ME57SV is ready: ₦45,000. Pay ₦22,500 to go ahead, by Tue 5 Jan:" and a link |
| They accept and pay | "Thank you: AD-ME57SV is accepted and your payment is in. We will tell you when it is ready." |
| They decline your price, do not accept it in 7 days, or accept and do not pay in time | "Your quote AD-ME57SV has closed. Contact us if you still want it." |
| You say the work is ready and money is left | "AD-ME57SV is ready. Pay the balance, ₦22,500, here:" and a link |
| They ask a question | "We have your question" with the reference, "and will reply soon." |
| They ask for a call | "Thank you. We will call you back soon" with the reference |

To the owner:

| When | How |
| --- | --- |
| A request for a price | A message headed "Quote request" and the reference, with what they need. It comes on the WhatsApp or Telegram you linked, or by email if you linked neither |
| The customer declines your price, or does not answer in 7 days | A message that says so, in the same place |
| A question or a call-back | "Approval waiting" under the bell, and a card in your chat with Taskiem |

## If something goes wrong

### "Your role in Ada's Kitchen does not include this"

You typed `quotes` or `quote` and your role cannot send prices. Ask an owner or admin to send it.

### "Say the price for AD-ME57SV in naira"

The price was not clear. Write only the reference and the number, such as `quote AD-ME57SV 45000`, with no words after it.

### "No quote request has the reference"

The reference is wrong. Type `quotes` and copy it from there.

### "No price was sent for AD-ME57SV"

The words after it say why:

- "its price was sent already, and the customer has not answered yet": a price is sent once. See "I sent the wrong price".
- "it is no longer waiting for a price": the customer answered already, or the request is closed.
- "the customer could not pay it online": you have no way to take money yet. Connect Paystack, or set up your Taskiem wallet to receive money, then send the price.
- "a quote is ₦1 to ₦100,000,000": use a price between those.
- "is not a quote request": the reference belongs to an order, a question or a call-back.

### I sent the wrong price

Open the quote and press **Cancel order**, on the web or the phone. The customer is told you cannot take it. Then call them and ask them to send a new request, so that you can send the right price.

### The customer says they never got my price

Check the phone number or email on their request, because the message goes there. Then call them. Their own page for the request shows the price and the buttons, if they kept it.

### The customer accepted but cannot pay

Your business had a way to take money when you sent the price, and has none now. The quote closes, and the customer and you are both told. Connect Paystack, or set up your Taskiem wallet to receive money, then ask the customer to send a new request.

### The message says •••

The customer's details are hidden. If you are the owner, press **Show customer's details** on the web or **Show** on the phone. If you see "Someone who may see personal data can show them", ask the owner.

### A question stays New though I dealt with it

It waits for the owner to answer **Mark the question answered**. Approve it if you answered, or reject it to close it.

If your page took questions before 30 December 2026, one that was rejected, or left for 3 days, may stay **New** for good.

## What it does not do

- It does not send your answer to a question. You reply yourself.
- It cannot change or take back a price you sent.
- It cannot send a price with several lines or items. You send one total.
- The phone and the web have no button to send a price. You type it.

## Questions people ask

**How do I send a customer a price?** Type `quote`, the reference and the price to Taskiem, such as `quote AD-ME57SV 45000`, then answer `yes`.

**Where do I read what the customer asked for?** On the quote's own page, under **What they need**, or by typing `quotes` before you send the price.

**Can I change a price after sending it?** No. It is sent once.

**How much does the customer pay first?** Half. You ask for the rest when the work is ready.

**Can I ask for full payment instead of half?** Not on any screen today.

**How long does the customer have to accept?** 7 days, then 30 minutes to pay after accepting.

**Can my cashier send a price?** No. An owner or admin can.

**Why can't my admin read the question?** The message is part of the customer's hidden details, and only the owner can show them.

**Where do I type my answer to a question?** Not in this page. Call, text or write to the customer yourself, then mark the question answered.

**Can I say no to a request for a price?** There is no button for it. Call the customer to tell them.

**Does the customer need Taskiem?** No. They use your shop page in any browser.

## Related

- All customer orders (`orders/all-customer-orders`): the list where every request is kept.
- One order (`orders/one-order`): what each part of an order's page means.
- Chatting with customers (`orders/chatting-with-customers`): writing to a customer on WhatsApp.
- What customers are told (`orders/what-customers-are-told`): the other messages customers get.
- Order forms (`shop/order-forms`): turning on quotes, questions and call-backs, and naming them.
- Connecting a service (`building/connect-each-service`): connecting Paystack.
- More pages for your shop (`shop/more-pages`): making a page only for quotes.
