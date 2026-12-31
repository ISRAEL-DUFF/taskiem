---
id: orders/customer-chats
title: Customer chats settings
area: orders
also_called: [chat link, chat QR code, share my chat link, chat button on my shop, turn off customer chats, auto reply when closed, away message, broadcast to customers, send an offer to all customers, promo message]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [orders]
on: [web, phone]
sources: [web/src/pages/CustomerChatSettings.tsx, web/src/pages/Settings.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/Links.tsx, web/src/pages/ChatLinkPage.tsx, web/src/lib/customerlinks.ts, mobile/lib/chat/chat_link_page.dart, mobile/lib/chat/chats.dart, mobile/lib/chat/tools.dart, mobile/lib/chat/tool_sheet.dart, mobile/lib/screens/signed_in.dart, mobile/lib/screens/chat_link.dart, api/areas.go, api/customer_links.go, api/customer_app.go, api/customer_door.go, engine/chatlinks/settings.go, engine/storefront/store.go, engine/publicweb/publicweb.go, engine/publicweb/templates/shared/shop.html, engine/access/access.go]
verified: 498722b4b
---

# Customer chats settings

## What it is

This page has your **chat link**: a web address, with a QR code, that customers open to start a chat with your business in the Taskiem app or in their browser.

It also decides whether you take chats, what the chat button on your shop page does, and what happens when a customer writes and nobody answers. From here you can send one offer to every customer who said yes to offers.

## When to use it

- You want customers to message you, and you need a link for Instagram, a flyer, a receipt or your shop window.
- You are too busy and want to stop new chats for now.
- You want customers to get an answer when your shop is closed.
- You want to know when a customer has waited too long.
- You want to tell your customers about a discount.

## Words you will see

- **Your chat link**: the address customers open to chat with you.
- **QR code**: a square picture customers scan with their phone's camera to open the link.
- **Words to paste**: a ready sentence with your link in it, such as "Chat with Ada's Kitchen on Taskiem:" and the link.
- **Taking chats** (web) or **Chats in the app** (phone): whether customers can start a chat, and where they are offered it.
- **When nobody answers**: what Taskiem does while a customer waits.
- **Needs you**: the list of things waiting for you, in your chat with Taskiem.
- **Offer**: a message to sell something. It goes only to customers who said yes to offers from you.
- **Your own number**: a WhatsApp number that belongs to your business and is connected to Taskiem.
- **Taskiem's WhatsApp number**: the shared number Taskiem uses to send updates for businesses that have no number of their own.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
- **Phone:** open **Settings**, then under **Customers** tap **Customer chats**.
- **A quicker way to the link and offers:** in your chat with Taskiem, open the tools and choose **Customers**. On the web press **Open settings** there for the full page. On the phone tap **QR code and settings**.
- **The customers themselves** are in your **Chats** list, under **Customers**, not on this page.
- **Chat with Taskiem:** you cannot change these settings by typing.

## Who can use it

An owner, an admin, a shift manager and a cashier can open the page, copy the link, download the QR code and send an offer.

Only an owner and an admin can make a new link and change the settings. So can anyone given a role of your own making that includes managing the shop. Others see the switches greyed out. On the phone they see "The owner, or someone who manages your shop, changes these."

The **Orders** part of Taskiem must be on for customers to start chats. An owner turns it on in Settings, under **What your business uses**.

WhatsApp and the public shop page may not be on yet for every business.

## How to

### Share your chat link

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
2. Under **Your chat link**, press **Copy the link** to copy only the address, or **Copy the words** to copy the sentence with the link in it.
3. Paste it where your customers will see it, such as your Instagram page or a WhatsApp status.

**On the phone**

1. Open **Settings**, then tap **Customer chats**.
2. Tap **Share** to send it with another app, or **Copy link** to copy the address. To copy the sentence, tap **Copy** beside **Words to paste**.

**What happens next:** a customer who opens the link sees your business name, your opening hours and a button to start a chat.

**To undo it:** you cannot take back a link you shared. Make a new link, and the old one stops working.

### Print your QR code

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
2. Press **Download the QR code**. A picture is saved on your computer.
3. Print it, or put it on a flyer or a receipt.

**On the phone**

The phone shows the QR code at the top of **Customer chats**. A customer can scan it from your screen. To save it as a picture for printing, use the web.

**What happens next:** a customer who scans it opens your chat link.

**To undo it:** make a new link. The printed code then stops working.

### Make a new link

Do this if the old link is in the wrong hands. The old link and every printed QR code stop working, and the old link cannot be brought back.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
2. Press **Make a new link**. A box asks "Make a new link?"
3. Press **Make a new link**. You see "Your new link is ready".
4. Change the link and the QR code everywhere you put the old ones.

**On the phone**

1. Open **Settings**, then tap **Customer chats**.
2. Tap **New link**. The phone asks "Make a new link?"
3. Tap **Make a new link**. You see "Your new link is ready".
4. Change the link and the QR code everywhere you put the old ones.

**What happens next:** for 30 days the old link says "This link no longer works" and tells people to ask you for the new one. After that it says it is not a chat link. Your shop page gets the new link by itself. Chats already open go on.

**To undo it:** it cannot be undone.

### Stop or start taking new chats

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
2. Under **Taking chats**, untick **Customers can start a chat with you** to stop, or tick it to start. You see "Saved".

**On the phone**

1. Open **Settings**, then tap **Customer chats**.
2. Under **Chats in the app**, turn **Take chats in the Taskiem app** off or on. You see "Saved".

**What happens next:** while it is off, your chat link says you are not taking chats in Taskiem right now, and **Chat with us** goes from your shop page in about a minute. Customers who already have a chat with you can still write.

**To undo it:** turn it on again. Your link is the same.

### Write your own answer for when you are closed

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
2. Under **When nobody answers**, tick **Answer when you are closed**.
3. Type your words under **Your words**, for example "We are closed. Please order before 6pm tomorrow." Use at most 300 letters and no links.
4. Press **Save the words**. You see "Saved".

**On the phone**

1. Open **Settings**, then tap **Customer chats**.
2. Under **When nobody answers**, turn on **Answer when you're closed**.
3. Type your words under **Your words**. Use at most 300 letters and no links.
4. Tap **Save the words**. You see "Saved".

**What happens next:** a customer in the app who writes while your shop is closed gets your words at once, in your business's name. Each customer gets it once a day at most.

**To undo it:** empty the box and press **Save the words** to go back to Taskiem's own words. Turn the switch off to send nothing.

### Send an offer to all your customers

This messages many people and cannot be taken back. Each customer can get only two offers from you in seven days, so do not waste one.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, then **Customer chats**.
2. Under **Send an offer**, type your offer under **Your offer**, for example "10% off party trays this weekend". Use at most 1,000 letters.
3. Press **Send to customers**. A box asks "Send this offer?" and shows your words.
4. Press **Send**.

**On the phone**

1. Open **Settings**, then tap **Customer chats**.
2. Under **Send an offer**, type your offer under **Your offer**.
3. Tap **Send the offer**. The phone asks "Send this offer?"
4. Tap **Send offer**. It goes at once.

**What happens next:** it goes to customers in the Taskiem app who said yes to offers from you, in their chat with you, marked **Offer**. You see how many got it, for example "Sent to 12 customers", and how many were skipped because they had two offers this week or stopped messages. It does not go on WhatsApp.

**To undo it:** it cannot be undone.

## Every setting

Every switch saves as soon as you change it. Only **Your words** needs **Save the words**.

### Customers can start a chat with you

On the phone this is **Take chats in the Taskiem app**.

- **What it does:** lets people start a new chat with you from your link, your shop page and Taskiem.
- **Choices:** on or off.
- **Starts as:** on. It stays off while the **Orders** part of Taskiem is off.
- **When you change it:** off, your link says you are not taking chats in Taskiem. If your own WhatsApp number is offered on your link, the link shows only **Chat on WhatsApp**. Chats already open go on.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **Taking chats** (web) or **Chats in the app** (phone).

### On your shop's page

On the phone this is **Your shop's chat button**.

- **What it does:** chooses the chat buttons on your public shop page.
- **Choices:** **Both: Chat with us and Chat on WhatsApp**; **Chat with us (in Taskiem) only**; **Chat on WhatsApp only**. On the phone: **Both**, **In Taskiem**, **WhatsApp**.
- **Starts as:** both.
- **When you change it:** your published shop page changes in about a minute. Other changes you have not published stay unpublished. The WhatsApp button shows only if your shop page has a WhatsApp number on it.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **Taking chats** (web) or **Chats in the app** (phone).

### End updates to customers on Taskiem's WhatsApp number with your chat link

On the phone this is **Your link at the end of updates**.

- **What it does:** adds "Reply in the Taskiem app:" and your chat link to the end of updates sent to your customers from Taskiem's WhatsApp number, so they can answer you.
- **Choices:** on or off.
- **Starts as:** on if you have no WhatsApp number of your own. Off if you have one.
- **When you change it:** it applies to the next updates. Updates already sent do not change.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **Taking chats** (web) or **Chats in the app** (phone).

### Offer WhatsApp on your chat link

You see this only if your business has connected its own WhatsApp number.

- **What it does:** puts **Chat on WhatsApp** on your chat link's page, beside **Chat on Taskiem**.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, your link offers only the chat in Taskiem. A customer who uses both is one chat in your list.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **Taking chats** (web) or **Chats in the app** (phone).

### Answer when you are closed

- **What it does:** answers a customer in the app who writes while you are closed.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, a customer who writes while you are closed gets no answer until one of you replies. On, it works only if your shop page is published and has opening hours.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **When nobody answers**.

### Your words

- **What it does:** what the answer for closed hours says.
- **Choices:** your own words, at most 300 letters with no links, or empty.
- **Starts as:** empty. Then Taskiem says when you open, for example "We're closed now. We open at 09:00 and will answer then."
- **When you change it:** the next customer who writes while you are closed gets the new words. Your own words do not add your opening time, so write it in if you want it.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **When nobody answers**, when **Answer when you are closed** is on.

### Put a customer waiting 30 minutes on Needs you

On the phone this is **Needs you**.

- **What it does:** shows "Grace Udo is waiting for an answer" among the things that need you, in your chat with Taskiem, for everyone who looks after orders. Press **Answer them** to open the chat.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, waiting customers no longer show there. Their chats still show in **Chats**.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **When nobody answers**.

Only the time your shop is open counts. If your shop page has no opening hours, all the time counts. It is for customers in the app, not customers on WhatsApp, and not for chats you archived.

### Tell the owner when a customer waits 2 hours

On the phone this is **Tell the owner**.

- **What it does:** tells the owner when a customer in the app has waited two open hours for an answer.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, the owner is not told.
- **Who can change it:** an owner, an admin, or a role of your own that manages the shop.
- **Where:** Customer chats, under **When nobody answers**.

The wait ends when one of your team answers. The answer for closed hours, news about an order and an offer do not end it.

## Messages it sends

**To a customer**

- When they write in the app while you are closed: your words, or "We're closed now. We open at 09:00 and will answer then." It goes in their chat, once a day at most. Turn it off with **Answer when you are closed**.
- Your offer, in their chat, marked **Offer**.
- "Reply in the Taskiem app:" and your link, at the end of updates from Taskiem's WhatsApp number.

**To the owner**

- "A customer has waited 2 hours for an answer", in the bell. It comes once for each wait, and it opens the chat. Turn it off with **Tell the owner when a customer waits 2 hours**.

## If something goes wrong

### I can't see Customer chats in Settings

Your role does not include orders or the shop. Ask an owner to change it.

### I can open the page but I can't change the switches

You see "The owner, or someone who manages your shop, changes these.", or the switches are grey, or **Taking chats** is missing. Only an owner or an admin can change them. A shift manager and a cashier can copy the link and send an offer.

### The switch for taking chats is grey for me, the owner

The **Orders** part of Taskiem is off, so customers cannot start chats. The phone says "Your Orders area is off". Turn it on in Settings, under **What your business uses**.

### A customer says my link does not work

- "This link no longer works": you made a new link. Send them the new one.
- "This is not a chat link": they typed it wrongly, or it is a link you replaced more than 30 days ago. Send it again.
- "is not taking chats in Taskiem right now.": **Customers can start a chat with you** is off. Turn it on.

### There is no chat button on my shop page

- Wait a minute and open the page again. The change takes a short time to show.
- Check that your shop page is published.
- Check that **Customers can start a chat with you** is on.
- For the WhatsApp button, check that your shop page has a WhatsApp number.

### My words for when we are closed were not saved

- "the closed reply is up to 300 characters": shorten your words.
- "the closed reply cannot hold links": take the web address out.

### The customer got no answer while we were closed

- **Answer when you are closed** is off.
- Your shop page is not published, or it has no opening hours. Taskiem then does not know when you are closed.
- The customer already got it in the last day.
- The customer wrote on WhatsApp. The answer goes only to customers in the app.

### My offer went to nobody, or to only a few

- "No customer has said yes to your offers yet." (web) or "No customer has said yes to offers yet." (phone): customers choose offers themselves, in their chat with you. You cannot choose for them.
- "Sent to 0 customers" and some skipped: those customers already had two offers from you in the last seven days, or they stopped your messages. Try next week.

### "Could not copy. Select the words and copy them."

Your browser did not let Taskiem copy. Select the words yourself and copy them.

## What it does not do

- It cannot send an offer to customers on WhatsApp, or to customers who did not say yes.
- It cannot choose which customers get an offer. It goes to everyone who said yes. To send one customer an offer, do it from their chat.
- It cannot send an offer at a later time.
- It does not answer customers on WhatsApp when you are closed.
- You cannot change the 30 minutes or the 2 hours.
- You cannot choose the letters in your chat link.
- The phone cannot save the QR code as a picture.
- It has no list of your customers. They are in **Chats**, under **Customers**.

## Questions people ask

**If I stop taking chats, do I lose my old chats?** No. They stay, and those customers can still write.

**Does a new link delete my chats?** No. Only the old link stops working.

**Can my cashier send an offer to all customers?** Yes. Anyone who looks after orders can.

**How many offers can I send?** Each customer gets at most two from you in seven days.

**Is an offer sent as a text message?** No. It goes inside the customer's chat with you in the Taskiem app or browser.

**Where do I set my opening hours?** On your shop page, not here.

**Will customers know the closed answer is automatic?** It goes in your business's name. If you want them to know, say so in your words.

**Does a waiting customer on WhatsApp show in Needs you?** No. Only customers in the app do.

**Can customers without the Taskiem app use my link?** Yes. They can chat in their phone's browser.

## Related

- Chatting with customers (`orders/chatting-with-customers`): reading and answering the chats, and one customer's offers.
- Orders settings (`orders/orders-settings`): other settings for your orders.
- What customers are told (`orders/what-customers-are-told`): the updates your chat link can go at the end of.
- Customers' voice notes (`voice/customers-voice-notes`): answering customers' questions at once.
- Discover (`shop/discover`): letting people find your business in the Taskiem app.
