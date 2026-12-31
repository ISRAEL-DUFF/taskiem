---
id: orders/chatting-with-customers
title: Chatting with customers
area: orders
also_called: [reply to a customer, answer a customer, message a customer, customer messages, customer inbox, WhatsApp customers, DM, block a customer, stop messages, STOP and START, chat with a business]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone]
sources: [web/src/pages/CustomerChat.tsx, web/src/pages/CustomerCards.tsx, web/src/pages/Links.tsx, web/src/pages/StorefrontOrders.tsx, web/src/pages/ChatLinkPage.tsx, web/src/pages/PersonChats.tsx, web/src/lib/customerchat.ts, web/src/lib/customerlines.ts, web/src/lib/customerlinks.ts, web/src/lib/personchat.ts, web/src/lib/edits.ts, web/src/lib/push.ts, mobile/lib/chat/chats.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/customer_app.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/edits.dart, mobile/lib/chat/composer.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/screens/chat_link.dart, api/areas.go, api/customer_chat.go, api/customer_app.go, api/customer_lines.go, api/customer_door.go, api/customer_links.go, api/message_edits.go, api/orders_link.go, api/order_drafts.go, api/reach.go, engine/chatlinks/answered.go, engine/push/push.go, engine/access/access.go, engine/lang/messages/en.json, engine/db/migrations/00411_customer_conversations.sql]
verified: 983da2648
---

# Chatting with customers

## What it is

Customers can write to your business in the Taskiem app, in their web browser, or on your business's own WhatsApp number. Their messages come to your **Chats**, under **Customers**, and you answer them there.

Everyone in your business who looks after orders sees the same customer chats. Any of them can answer. Your team's names are shown on their replies.

This page also tells customers how to start a chat with a business, and how to stop its messages.

## When to use it

- A customer asks a price, asks where their order is, or wants to order.
- You want to send a customer their order, an invoice, a way to pay, or a photo.
- A customer said yes to offers and you want to send them one.
- Someone keeps sending you rubbish and you want to block them.
- You are a customer and you want to write to a business, or stop its messages.

## Words you will see

- **Customers**: the part of your Chats list with customers in it. "2 waiting" means two customers have messages nobody has read.
- **in the app**: the customer writes from the Taskiem app or their web browser.
- **Customer on WhatsApp**: the customer writes to your business's own WhatsApp number.
- **On WhatsApp and in the app**: the same customer uses both. Both are in one chat.
- **Card**: a small box in the chat with an order, a way to pay, a delivery, an invoice, a booking or a product in it.
- **Offer**: a message to sell something, such as a discount. Only customers who said yes to offers get one.
- **Orders link**: a customer's own page with their orders, invoices and receipts from you.
- **STOP** and **START**: words a customer sends on WhatsApp to stop messages and to start them again.
- **Answered at once**: Taskiem answered the customer's question by itself, from your records.
- **Edited**: the words were changed after the message was sent.
- One tick means sent. Two ticks mean it reached the customer. Two blue ticks mean the customer has read it. A clock means it is still going. "!" and "Not delivered" mean it did not reach them.

## Where to find it

- **Web:** in the menu, choose **Chat**. Look under **Customers** and choose the customer.
- **Phone:** tap the **Chats** tab. Look under **Customers** and tap the customer.
- **Chat with Taskiem:** you cannot read or answer customers by typing to Taskiem. Open the customer's own chat.
- **If you are a customer:** open the business's chat link, or open the business in your list of chats in the Taskiem app.

## Who can use it

An owner, an admin, a shift manager and a cashier can read and answer customers. So can anyone given a role of your own making that includes looking after orders or managing the shop. Someone who works at only certain places still sees all the customer chats.

Some buttons need more:

- **Orders link**, under the three dots at the top of the chat, is for an owner, an admin and a shift manager. A cashier does not see it.
- **Sales**, in the same place, is for people who may see invoices. An owner, an admin, a shift manager and a cashier may.

The **Orders** part of Taskiem must be on for your business. An owner turns it on in Settings, under **What your business uses**.

Customers can write to you on WhatsApp only if your business has connected its own WhatsApp number. WhatsApp, text messages, voice notes and notifications on the phone may not be on yet for every business.

## How to

### Find a customer's chat

**On the web**

1. In the menu, choose **Chat**.
2. Look under **Customers**. The latest chats are first. Press **Unread** to see only chats with new messages.
3. To search, type at least two letters in **Search chats, messages, businesses**. You can type a name, words from a message, or part of a phone number (at least four digits).
4. Results are under **Customers** and **In customers' messages**. Press one to open it.

**On the phone**

1. Tap the **Chats** tab.
2. Look under **Customers**, or tap **Unread**.
3. To search, tap **Search** and type a name, words from a message, or part of a phone number.
4. Tap the customer.

**What happens next:** the chat opens and its messages count as read. A customer in the app can see that you read them.

**To undo it:** there is nothing to undo. You cannot mark the messages unread again.

You can type a phone number the way you dial it, such as `08035550101`, or only part of it.

### Reply to a customer

Your message goes to the customer at once and it cannot be taken back. You can change its words for 30 minutes.

**On the web**

1. Open the customer's chat.
2. Type in the box that says **Reply**.
3. If the customer is on both WhatsApp and the app, look at **Your reply goes** and choose **on WhatsApp** or **in the app**.
4. Press **Enter**, or press the green **Send** arrow. Hold **Shift** and press **Enter** for a new line.

**On the phone**

1. Open the customer's chat.
2. Tap the box that says **Reply** and type.
3. If the customer is on both, tap **On WhatsApp** or **In the app** above the box.
4. Tap the green **Send** arrow.

**What happens next:** the message shows in the chat with your name on it, and the ticks show how far it got. A customer in the app or browser may get a notification or a text message that you answered. If a customer on WhatsApp last wrote more than a day ago, your words go inside a message that asks them to answer to carry on, and can be at most 900 characters.

**To undo it:** a message cannot be deleted. You can edit it within 30 minutes.

### Write first to a customer who ordered

This works for an order the customer made in the Taskiem app, not for one made on your shop page.

**On the web**

1. Open the order.
2. Under **Chat with them**, press **Write to them in the app**. Their chat opens.
3. Type your message and press **Enter**.

**On the phone**

1. Open the order.
2. Tap **Write to them in the app**. Their chat opens.
3. Type your message and tap **Send**.

**What happens next:** the customer sees your message in their chat with your business. If there was no chat, one is made.

**To undo it:** a message cannot be deleted. You can edit it within 30 minutes.

### Edit a message you sent

You can edit only your own words, within 30 minutes of sending them.

**On the web**

1. Open the customer's chat.
2. Press the arrow on your message, then **Edit**. If your last message is the one, press the up arrow key in the empty box.
3. Change the words.
4. Press **Enter**. To leave it as it was, press the X beside **Editing message**.

A message that went on WhatsApp can be edited too. WhatsApp cannot change it, so the customer gets your new words as a message.

**On the phone**

1. Open the customer's chat.
2. Press and hold your message, then tap **Edit**.
3. Change the words and tap the green arrow.

**What happens next:** in the app the message changes and says **Edited**. On WhatsApp the first message stays, and the customer gets a second message with the new words, starting "Edited".

**To undo it:** edit it again while the 30 minutes last.

### Send a photo or a file

This works only for a customer in the app. It goes at once, without asking, and cannot be taken back.

**On the web**

1. Open the customer's chat.
2. Press the paper clip, **Send a photo, PDF or sound file**.
3. Choose the file. It is sent as soon as you choose it. You can send photos, PDFs, Word and Excel files and sound files.

**On the phone**

1. Open the customer's chat.
2. Tap **+** beside the box.
3. Tap **A photo** to choose one from your gallery, or **A document** to choose a file: PDF, Word, Excel, PowerPoint or text. It is sent as soon as you choose it.

**What happens next:** the customer sees the photo or file in the chat.

**To undo it:** a file you sent cannot be taken back.

### Send a card: an order, a pay link, a delivery, an invoice, a booking or a product

This works only for a customer in the app. The card goes as soon as you choose it. It cannot be taken back.

**On the web**

1. Open the customer's chat.
2. Press the button with four small squares, **Send a card**.
3. Choose **Order**, **Pay link**, **Delivery**, **Invoice**, **Booking** or **Product**.
4. For an order, a pay link or a delivery, press the order, or type its number and press **Send**. For an invoice, type its number, such as INV-0001, and press **Send**. For a booking or a product, press the one you want.

**On the phone**

1. Open the customer's chat.
2. Tap **+** beside the box.
3. Tap **An order**, **A pay link**, **An invoice**, **A delivery**, **A booking offer** or **A product**.
4. Tap the one you want, or type the order number and tap **Send**.

**What happens next:** the customer sees the card. They can pay from a pay link or an unpaid invoice, book from a booking, and order from a product.

**To undo it:** a card cannot be edited or taken back.

### Send a message as an offer

An offer is for selling, such as "10% off party trays this week". It goes only to a customer in the app who said yes to your offers. Each customer gets at most two offers from you in seven days. An offer cannot be edited or taken back.

**On the web**

1. Open the customer's chat.
2. Type the offer.
3. Tick **Send as an offer (they said yes to offers; two a week at most)**. You see this only if the customer said yes.
4. Press **Enter**.

**On the phone**

1. Open the customer's chat.
2. Type the offer in the box. Do not send it yet.
3. Tap **+**, then **Send as an offer**. It goes at once. You see this only if the customer said yes.

**What happens next:** the message shows with **Offer** on it. Under it the customer can press **Stop offers from** your business.

**To undo it:** it cannot be taken back.

To send one offer to all your customers at once, use the Customer chats settings page.

### Archive a chat, or bring it back

Archiving takes a chat out of your list. Nothing is deleted and the customer is not told. It is archived for everyone in your business.

**On the web**

1. Open the customer's chat.
2. Press the three dots at the top, then **Archive**. You see "Archived".
3. To bring it back, press **Archived** above the list, open the chat, press the three dots, then **Unarchive**. You see "Brought back to the chats".

**On the phone**

1. Open the customer's chat.
2. Tap the three dots at the top, then **Archive**.
3. To bring it back, tap **Archived** above the list, open the chat, tap the three dots, then **Unarchive**.

**What happens next:** the chat moves to **Archived**. If the customer writes again, the chat comes back by itself.

**To undo it:** choose **Unarchive**.

### Mute a customer

Muting stops the bell and phone notifications about this one customer. It is muted for everyone in your business, not only for you.

**On the web**

1. Open the customer's chat.
2. Press the three dots at the top, then **Mute notifications**. You see "Muted".

**On the phone**

1. Open the customer's chat.
2. Tap the three dots at the top, then **Mute notifications**.

**What happens next:** their messages still arrive in the chat, but nobody is notified. The customer is not told.

**To undo it:** open the same menu and choose **Unmute notifications**.

### Block a customer

This works for a customer in the Taskiem app. A customer who writes only on WhatsApp cannot be blocked here.

**On the web**

1. Open the customer's chat.
2. Press the three dots at the top, then **Block this customer**. If they use WhatsApp too, it says **Block this customer in the app**.
3. A box asks you to be sure. Press **Block**. You see "Blocked".

**On the phone**

1. Open the customer's chat.
2. Tap the three dots at the top, then **Block this customer**.
3. The phone asks "Block this customer?" Tap **Block**.

**What happens next:** they cannot write to you in the app and you cannot write to them there. Nothing is deleted. They can still write to you on WhatsApp.

**To undo it:** open the same menu and choose **Unblock this customer**. You see "Unblocked".

### Turn a customer's orders link off or on

The orders link opens a customer's own page of orders, invoices and receipts from you. You see this choice only for a customer who writes on WhatsApp. Turning it off stops the link they already have.

**On the web**

1. Open the customer's chat.
2. Press the three dots at the top, then **Orders link: On**.
3. A box says their page stops opening. Press **Turn off**. You see "Orders link off".
4. To turn it on again, press **Orders link: Off** in the same menu. You see "Orders link on: a new link".

**On the phone**

1. Open the customer's chat.
2. Tap the three dots at the top, then **Orders link**.
3. Tap **Turn off link**. If you changed your mind, tap **Keep it on**.
4. To turn it on again, tap **Orders link** in the same menu.

**What happens next:** while it is off, the page does not open and your messages do not carry the link.

**To undo it:** turn it on again. The customer gets a new link. The old one never works again.

### Delete the recording of a customer's voice note

The words stay. Only the sound is deleted, and it cannot be brought back.

**On the web**

1. Open the customer's chat.
2. Press the arrow on the voice note, then **Delete the recording**.
3. A box asks "Delete this recording?" Press **Delete the recording**. You see "Recording deleted".

**On the phone**

1. Open the customer's chat.
2. Press and hold the voice note, then tap **Delete the recording**.
3. Tap **Delete recording**. If you changed your mind, tap **Keep it**.

**What happens next:** nobody can play it again. You can still read what the customer said.

**To undo it:** it cannot be undone.

### Save something a customer sent

Use this to keep an address, an account number or a photo among your saved things.

**On the web**

1. Open the customer's chat.
2. Press the arrow on the message, then **Save as…**. If a photo has words with it, choose **Save the words as…** or **Save the file as…**.
3. Give it a name and save it.

**On the phone**

1. Open the customer's chat.
2. Press and hold the message, then tap **Save as…**.
3. Give it a name and save it.

**What happens next:** it is in your saved things, and you can use it by its name. The customer is not told.

**To undo it:** delete it from your saved things. The message stays in the chat.

### If you are a customer: start a chat with a business

You need a phone number. The business will see your name and phone number, for your orders and deliveries.

**On the web**

1. Open the business's chat link, or scan its QR code with your phone's camera. The page shows the business's name and its opening hours.
2. Press **Chat here in your browser**. If the business also uses WhatsApp, the button says **Chat on Taskiem**, and there is another button, **Chat on WhatsApp**.
3. If you are not signed in, type your phone number and press **Continue**. Taskiem sends you a code. Type the code.
4. The chat opens. Type your message and press **Enter**.

**On the phone**

1. Open the business's chat link on your phone. If you have the Taskiem app, the link can open there.
2. Tap **Chat with** and the business's name. If the business also uses WhatsApp, tap **Chat on Taskiem** or **Chat on WhatsApp**.
3. If you are asked for your phone number, add it.
4. Type your message and send it.

You can also start a chat from the **Chat with us** button on a business's shop page.

**What happens next:** the business sees your message with your name. When they answer, you see it in the chat. The line under the box says how you will be told: on this device, or by text message. Taskiem may ask "Get offers from" the business? You can answer **Yes**, **No** or **Not now**. Messages about your orders come whatever you answer.

**To undo it:** a chat cannot be deleted. You can archive it, mute it or block the business.

### If you are a customer: stop a business's messages in the app

**On the web**

1. Open your chat with the business.
2. Press the three dots at the top.
3. To stop only offers, choose **Stop offers from** the business. To stop everything, choose **Block** and the business's name, then press **Block**.

**On the phone**

1. Open your chat with the business.
2. Tap the three dots at the top.
3. To stop only offers, tap **Stop offers from** the business. To stop everything, tap **Block** and the business's name, then tap **Block**.

**What happens next:** after you stop offers, messages about your orders still come. After you block, neither of you can write to the other. Nothing is deleted, and the business keeps its copy of the chat.

**To undo it:** open the same menu and choose **Get offers from** the business, or **Unblock** and the business's name.

To tell Taskiem about a bad business, choose **Report** in the same menu, say what is wrong, and send it. The last 20 messages of the chat go with your report.

### If you are a customer: stop a business's messages on WhatsApp, and start them again

If you send STOP to the business's own WhatsApp number, what you wrote to them is deleted from the business's chat. It cannot be brought back. Orders you already confirmed stay.

**On the web**

You cannot do this in your browser's chat with the business. Do it in WhatsApp.

**On the phone**

1. Open WhatsApp and open the chat with the business.
2. Send the one word `STOP`. `UNSUBSCRIBE` also works.
3. You get a message that you will no longer get messages from the business.
4. To start again, send the one word `START` in the same chat. You get a message that you can write to them again and they can reply.

**What happens next:** the business cannot write to you on WhatsApp until you send `START`. Sending anything else does not start the messages again.

**To undo it:** send `START`. The old messages do not come back.

If the messages came from Taskiem's own WhatsApp number or on Telegram, `STOP` stops the business that wrote to you last. `START` starts it again.

## Every setting

### Orders link

- **What it does:** decides whether this customer's own page of orders, invoices and receipts opens.
- **Choices:** On or Off.
- **Starts as:** On.
- **When you change it:** off stops the page at once. On again makes a new link, and the old one never works again.
- **Who can change it:** an owner, an admin and a shift manager.
- **Where:** the customer's chat, the three dots, **Orders link**.

### Mute notifications

- **What it does:** stops the bell and phone notifications when this customer writes.
- **Choices:** muted or not muted.
- **Starts as:** not muted.
- **When you change it:** it changes at once, for everyone in the business.
- **Who can change it:** anyone who can answer customers.
- **Where:** the customer's chat, the three dots, **Mute notifications**.

The chat link, the chat button on your shop page and the answer when you are closed are on the Customer chats settings page. Answering customers' questions at once is in Voice settings, under **Customers' voice notes**.

## Messages it sends

**To your team**

- When a customer writes, the bell says "A customer wrote", or how many messages they wrote. It goes to everyone who looks after orders. If nobody does, it goes to the owner. People who turned on notifications for **Customers** get one on their phone.
- "A customer confirmed their order", with the order number and total, when a customer says yes to an order you sent in the chat.
- "A customer said yes to an order changed since you sent it" means you changed the order after sending it. Look at it in their chat, and send it again.
- "A customer said yes to an order that cannot be placed now" means something on it ran out or changed. Look at it in their chat.

A muted customer does not cause "A customer wrote".

**To the customer**

- Your reply, in the app or on WhatsApp.
- In the app or browser, a notification on their device. If none of their devices can get one, they get a text message, "Ada's Kitchen answered you on Taskiem", with a link. At most one text goes in an hour for one chat, and it counts in your plan's text messages. Offers are never sent by text.
- On WhatsApp, more than a day after they last wrote, your words come inside a message that ends "Answer here to carry on."
- When they send STOP or START, one message that says it is done.

## If something goes wrong

### I can't see Customers in my chats

- Nobody has written yet. **Customers** shows only when a customer has a chat with you.
- Your role does not include orders. Ask an owner to change it.
- The **Orders** part of Taskiem is off. An owner turns it on in Settings, under **What your business uses**.
- The chat is archived. Press **Archived** above the list.

### I searched the phone number and found nobody

Leave out the first 0. Type `8035550101`, or only the last few digits, at least four.

### I can't write to this customer

| What it says | What it means and what to do |
| --- | --- |
| "They asked not to get messages (they sent STOP). Nothing can be sent until they send START." | The customer stopped your WhatsApp messages. Only they can start them again. |
| "This customer has stopped messages" | The customer blocked your business in the app. Only they can unblock it. |
| "You blocked this customer. Unblock them to write to them." | Someone in your business blocked them. Open the menu and choose **Unblock this customer**. |
| "This customer left Taskiem" | They closed their account. Call them instead. |
| "This customer's details were erased." | Your business erased their details. The chat is closed. |
| "the business has no WhatsApp number of its own connected now; connect it in Settings to reply" | Your WhatsApp number was disconnected. Ask an owner or an admin to connect it again. |
| "this customer already has a conversation with the business's new WhatsApp number; answer them there" | Your business changed its WhatsApp number. Open the customer's newer chat. |
| "This customer does not write to your WhatsApp number from the phone on their Taskiem account." | You can only answer this customer in the app. |

### My message was not sent

| What it says | What it means and what to do |
| --- | --- |
| "the reply is required (up to 2000 characters)" | The message is empty or longer than 2,000 characters. Shorten it, or send it in two parts. |
| "Too long to send now: after a day, a reply can be up to 900 characters." | The customer last wrote on WhatsApp more than a day ago. Shorten your message, or send it in parts. |
| "WhatsApp has not yet approved the message that reaches them after that" | You cannot write until the customer writes again. Call them if it is urgent. |
| "WhatsApp did not take the message: this number is not on WhatsApp, or cannot get messages now." | Call the customer instead. |
| "WhatsApp did not take the message: too many went in a short time." | Wait a few minutes, then send it again. |
| "WhatsApp did not take the message." | Send it again in a few minutes. |
| "too many replies at once; try again in a moment" | Wait a moment, then send it again. |
| "Not delivered" and a reason, with "!" | The message did not reach them. Send it again, or call them. |

On the phone, a message that never left your phone shows **Retry** and **Delete**. Only such a message can be deleted.

### My photo or file was not sent

- "cards, offers and files go to customers who chat in the Taskiem app; this customer writes on WhatsApp": you cannot send files to this customer from Taskiem.
- A photo can be at most 10 MB, a file 25 MB, and a voice note 5 minutes. Choose a smaller one.
- "This file did not pass the safety check, so it was not sent.": do not send that file. Choose another one.

### My card was not sent

| What it says | What it means and what to do |
| --- | --- |
| "No order has that reference." | The order number is wrong. Check it. |
| "That order is another customer's." or "That invoice is another customer's." | You can send a customer only their own orders and invoices. |
| "Nothing is due on this order." | It is paid, or there is nothing to pay. No pay link is needed. |
| "This order has no page to pay on: your shop page is needed for pay links." | Publish your shop page first. |
| "No rider has this order yet." | Give the order to a rider first. |
| "No invoice is numbered" and the number | Check the invoice number. |
| "Send the invoice first: a draft or a voided invoice is not sent to customers." | Send the invoice from Invoices, then send its card. |
| "Your catalogue has no such item." or "You have no such service to book." | It was removed from your shop. Choose another. |

### My offer was not sent

- "This customer has not agreed to get offers from you. Messages about their orders and bookings can still go.": they said no, or stopped your offers.
- "This customer has had 2 offers from you this week. Try again next week.": wait until seven days have passed since the earlier one.

### I can't edit my message

- "This message can no longer be edited: messages can be edited for 30 minutes after they are sent.": send a new message instead.
- "Only the person who sent a message can edit it.": a colleague wrote it.
- "Cards cannot be edited.": this is for cards and offers.
- "A voice note cannot be edited.": send a new message instead.
- "Taskiem acted on this message, so its words are kept as they were.": send a new message instead.
- "This message was changed on another device. Its newer words are shown.": read it again, then edit it if you still need to.

### I can't find Block in the menu

The customer writes only on WhatsApp. A customer on WhatsApp stops messages by sending STOP. You can mute or archive the chat.

### If you are a customer and you can't start a chat

- "This link no longer works": the business made a new link. Ask them for it.
- "This is not a chat link": the link is wrong. Check it, or ask the business for it.
- The business "is not taking chats in Taskiem right now.": the business turned chats off. Visit their shop page or call them.
- "Add your phone number first: businesses need it for your orders and deliveries.": add your phone number, then try again.
- "You have started many new chats today. Try again later.": wait until tomorrow.
- "This business is not taking messages from you." or a line that the business "is not taking messages from you": they blocked you.

## What it does not do

- It cannot delete or take back a message you sent.
- It cannot answer a customer by typing to Taskiem. Open the customer's chat.
- It cannot send photos, files, cards or offers to a customer who writes only on WhatsApp.
- It cannot block a customer on WhatsApp.
- It cannot record a voice note to a customer. The web can send a sound file you already have.
- It cannot write first to a customer on WhatsApp. The customer writes first.
- It does not keep messages for ever. A message is deleted a year after it was sent.
- Search looks only in the latest 1,000 messages, and the list shows the latest 200 customers.

## Questions people ask

**Can my cashier answer customers?** Yes. Owners, admins, shift managers and cashiers can.

**Will the customer see who answered?** Yes. Your name is on your message.

**Can the customer see that I read the message?** In the app, yes.

**If I mute a customer, will my staff still be notified?** No. Muting is for the whole business.

**A customer sent STOP by mistake. Can I turn them on again?** No. Ask them to send START to the same WhatsApp number.

**Why did the customer's old messages disappear?** They sent STOP on WhatsApp. That deletes what was in the chat.

**Can I send an offer to all my customers?** Yes, to those in the app who said yes to offers. Use **Send an offer** on the Customer chats settings page.

**Can I send a voice note?** You cannot record one in a customer's chat. On the web you can send a sound file.

**I am a customer. Will the business see my number?** Yes, your name and phone number.

**I am a customer. Does blocking a business cancel my order?** No. Blocking only stops the messages.

## Related

- Customer chats (`orders/customer-chats`): your chat link, the answer when you are closed, and offers to everyone.
- Taking an order in a chat (`orders/taking-an-order-in-a-chat`): **Start an order**, and the order Taskiem reads from a customer's message.
- What a customer has bought (`orders/what-a-customer-has-bought`): **Sales** in the customer's menu.
- What customers are told (`orders/what-customers-are-told`): messages about orders that go by themselves.
- Customers' voice notes (`voice/customers-voice-notes`): playing them, making an order from one, and answering at once.
- Saved things (`paying/saved-things`): what you kept with **Save as…**.
- Discover (`shop/discover`): letting customers find your business in the Taskiem app.
- Chat with a business (`you/chat-with-a-business`): everything a customer can do in their own chat with a business.
