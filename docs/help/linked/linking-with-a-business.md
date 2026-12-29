---
id: linked/linking-with-a-business
title: Linking with a business
area: linked
also_called: [link with a business, connect with a business, link request, linked businesses, add a supplier on Taskiem, business QR code, link with us, accept link, decline link, block a business, unblock, end link, unlink, disconnect, withdraw request, cancel request, asks to link]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin]
needs: [links]
on: [web, phone, chat]
sources: [api/links.go, api/chat_links.go, api/whatsapp_approvals.go, api/areas.go, engine/links/links.go, engine/links/ended.go, engine/links/orders.go, engine/links/prices.go, engine/areas/areas.go, engine/access/access.go, engine/lang/messages/en.json, web/src/pages/Links.tsx, web/src/lib/links.ts, web/src/pages/Explore.tsx, web/src/pages/ContactInfo.tsx, web/src/pages/Invoices.tsx, web/src/App.tsx, mobile/lib/chat/links_screen.dart, mobile/lib/chat/chats.dart, mobile/lib/chat/contact.dart, mobile/lib/chat/explore.dart, mobile/lib/main.dart, mobile/lib/app/route.dart]
verified: 21ea06e43
---

# Linking with a business

## What it is

Two businesses that both use Taskiem can link. One asks, the other accepts. After that they have one chat together, and the orders, invoices and payments between them reach both sides without anyone typing them twice.

Nothing is shared until the other business accepts.

Some buttons say **Connect** where others say **Request link**. Both ask for the same thing.

## When to use it

- Your supplier uses Taskiem and you want your orders to go straight to it.
- A business that buys from you uses Taskiem and you want it to get your invoices and price lists there.
- Another business asked to link with you and you must answer.
- You sent a request and want to take it back.
- You have stopped trading with a business.

## Words you will see

- **Linked**: you are both connected.
- **Asks to link**: they asked you. It waits for your answer.
- **Asked**: you asked them. They have not answered.
- **Not accepted**: you asked, and 30 days passed with no yes.
- **Request sent**: you asked a phone number or a page address, not a business you picked from a list.
- **Blocked**: you blocked them. Their requests do not reach you.
- **Link ended**: you were linked, and one of you ended it.
- **They supply you**, **They buy from you**, **They supply you and buy from you**: how you trade.

## Where to find it

- **Web:** in the menu, choose **Chat**. At the top of the list, press the three dots, then **Linked businesses**. Owners and admins also find it under **Settings**, **Linked businesses**.
- **Phone:** tap the **Chats** tab, then the three dots at the top, then **Linked businesses**.
- **Chat:** type `links` to Taskiem.

Requests from others are also at the top of your list of chats, in a row that says **Asks to link**.

## Who can use it

**To ask, accept, decline, block or end a link:** an owner or an admin.

**To look:** everyone else in the business can see the list, and the business's own link and QR code. They have no buttons to ask or answer. On a request they see "An owner or admin answers this."

**Linked businesses** must be on for your business. An owner turns it on under **Settings**, **What your business uses**, on the web. When it is off, the chats with businesses are hidden and other businesses cannot find you. Nothing is deleted: turn it on again and it is all back.

## How to

### Ask a business you can search for

A business shows in a search only if it chose to be found.

**On the web**

1. In the menu, choose **Chat**.
2. Type the business's name in the search box.
3. Under **Businesses on Taskiem**, press **Request link** beside it.
4. Under **How do you trade with them?** choose **They supply us**, **They buy from us** or **Both**. Choose with care: this cannot be changed later.
5. Press **Send request**.

You can also press **Find a business** and then **Connect**. That sends the request at once, as **Both**, with no question.

**On the phone**

1. Tap the **Chats** tab and type the name in the search box.
2. Tap **Request link** beside the business.
3. Choose **They supply us**, **They buy from us** or **Both**. This cannot be changed later.
4. Tap **Send request**.

You can also tap **+** at the top of Chats, find the business and tap **Connect**. That sends the request at once, as **Both**.

**In chat**

1. Type `link Dangote`, with the name of your business in place of Dangote.
2. Reply with its number in the list.
3. Tap **They supply us**, **They buy from us** or **Both**.

**What happens next:** the other business's owners and admins are told. You see **Asked** until they answer. You are told only if they accept.

**To undo it:** take the request back. See "Take back a request".

### Ask a business when you have its phone number

This works only if the number is the one its owner uses on Taskiem, or the business's own WhatsApp number on Taskiem.

**On the web**

1. In the menu, choose **Chat**.
2. Type the phone number in the search box.
3. Press **Send request**.
4. Choose how you trade, then press **Send request**.

**On the phone**

1. Tap the **Chats** tab and type the phone number in the search box.
2. Tap **Send request**.
3. Choose how you trade, then tap **Send request**.

**In chat**

Type `link 0803 123 4567` with their number, then tap how you trade.

**What happens next:** you see "Request sent". Taskiem does not tell you whether any business uses that number. If one does, its owners and admins get your request, and you hear only if they accept.

**To undo it:** in **Linked businesses**, choose **Take off the list**. That only clears your own list. If the request reached a business, it can still accept.

### Ask a business when you have its page address

If its page is `ada-kitchen` on Taskiem, you can ask it by that word.

**On the web**

Not possible in the search box. Use the chat.

**On the phone**

Not possible in the search box. Use the chat.

**In chat**

Type `link ada-kitchen` with their address, then tap how you trade.

**What happens next:** the same words show whether or not a business has that address. You hear only if one accepts.

**To undo it:** in **Linked businesses**, choose **Take off the list**. If the request reached a business, it can still accept.

### Give a business your own link or QR code

Anyone who opens your link can ask to link with you, even if you do not let businesses find you by search. You still decide whether to accept.

**On the web**

1. Open **Linked businesses**.
2. Find **Link with us on Taskiem**.
3. Press **Copy the link**, or **Download the QR code** to print it.

**On the phone**

1. Open **Linked businesses**.
2. Tap the QR code button at the top.
3. Tap **Copy the link**, **Share the link** or **Share the QR code**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** the other person opens the link in a browser, signs in to their business and presses **Request link**. The request then waits for your answer. If they have no business on Taskiem, the page offers to start one.

**To undo it:** a link you have given out cannot be changed or switched off. Decline the requests you do not want.

### Accept a business

**On the web**

1. In the menu, choose **Chat**, then **Asks to link**. You can also open **Linked businesses**.
2. Press **Accept**.

**On the phone**

1. Tap the **Chats** tab, then **Asks to link**.
2. Tap **Accept**.

**In chat**

Type `links`. Each request comes with its own buttons. Tap **Accept**.

**What happens next:** you are linked. A chat with the business opens in your list, and its owners and admins are told you accepted. Each side can see the other's shop and message the other.

**To undo it:** end the link.

### Decline a business

**On the web**

1. In the menu, choose **Chat**, then **Asks to link**.
2. Press **Decline**.

**On the phone**

1. Tap the **Chats** tab, then **Asks to link**.
2. Tap **Decline**.

**In chat**

Type `links`, then tap **Decline** under the request.

**What happens next:** the request goes from your list. They are not told. They go on seeing **Asked**, and after 30 days **Not accepted**.

**To undo it:** you cannot take back a decline. Ask to link with them yourself.

### Block a business that asks to link

**On the web**

1. In the menu, choose **Chat**, then **Asks to link**.
2. Press **Block**, read the question, and press **Block** again.

**On the phone**

1. Tap the **Chats** tab, then **Asks to link**.
2. Tap the three dots, then **Block** and the business's name.
3. Read the question and tap **Block**.

**In chat**

Type `links`, then tap **Block** under the request. It does not ask again.

**What happens next:** their requests no longer reach you, and they are not told. The business stays in **Linked businesses** as **Blocked**.

**To undo it:** open **Linked businesses** and choose **Unblock**. On the phone, tap the business first. Unblocking does not link you.

### Take back a request

**On the web**

1. Open **Linked businesses**.
2. Beside the business, press **Withdraw request**.

**On the phone**

1. Open **Linked businesses**.
2. Tap the business, then **Withdraw request**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** the request goes from both lists. The other business is not told.

**To undo it:** ask again.

### Take an old request off your list

This is for a request marked **Not accepted**, or one sent to a number or a page address.

**On the web**

Open **Linked businesses** and press **Take off the list** beside it.

**On the phone**

Open **Linked businesses**, tap the request, then tap **Take off the list**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** it goes from your list. The other business is not told.

**To undo it:** ask again.

### End a link

Look first at what is still open with them: orders not finished and invoices not paid. Ending the link does not cancel an order or an invoice, but they get no more updates in the chat. You then settle them with the business yourself.

**On the web**

1. Open the chat with the business and press its name at the top.
2. Press **End link with** and the business's name.
3. Read the question and press **End link**.

You can also press **End link** beside it in **Linked businesses**.

**On the phone**

1. Open the chat with the business and tap its name at the top.
2. Tap **End link with** and the business's name.
3. Tap **End link**. To stop, tap **Keep it**.

**In chat**

Not possible. Use the web or the phone.

**What happens next:** the other business's owners and admins are told. Both sides keep the chat and can read it, but it says "This link has ended. The conversation stays." If orders or invoices were open, one line in both chats names them, up to four of each. Money already counted stays counted.

**To undo it:** ask to link again. They must accept again. The same chat then goes on.

## Every setting

### How you trade with them

- **What it does:** says who sells to whom. It decides who you can send a price list to, who you can place an order for, and who shows first as a customer on a new invoice.
- **Choices:** **They supply us**, **They buy from us**, **Both**.
- **Starts as:** **They supply us** when you are asked. A request sent with **Connect** from Find a business is always **Both**.
- **When you change it:** it cannot be changed once the request is sent. While they have not answered, take the request back and ask again. If you are linked already, end the link and ask again with the right choice; the other business must accept again.
- **Who can change it:** an owner or an admin, when asking.
- **Where:** the question **How do you trade with them?** when you send a request.

### Linked businesses, on or off

- **What it does:** turns this whole part of Taskiem on or off for your business.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off hides the linked businesses and their chats, and nobody can find you by search. Nothing is deleted.
- **Who can change it:** an owner.
- **Where:** on the web, **Settings**, **What your business uses**, **Linked businesses**. Not on the phone.

## Messages it sends

All of these go to owners and admins only. They show in the bell. They also come on WhatsApp, Telegram or Slack to those who linked one. These may not be on yet for every business.

- **"Ada's Kitchen asks to link"**: when a business asks you. In a chat app it has **Accept**, **Decline** and **Block**.
- **"Ada's Kitchen accepted your link"**: when they say yes to you.
- **"Ada's Kitchen ended the link"**: when they end it.

Nobody is told when a request is declined, blocked, taken back, or passes 30 days.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Linked businesses is not turned on for your business." | An owner turns it on under **Settings**, **What your business uses**, on the web. |
| "No business found for" and the name | They may not let others find them, or you spelt the name another way. Ask for their link or QR code, or use their phone number. If you ended a link with them before, look in **Find a business**. |
| "that is enough link requests for today; try again tomorrow" | You sent 20 requests today. Requests to numbers and page addresses are counted apart from the others. Try tomorrow. |
| "the link cannot be answered that way now" | Someone answered it already, or it was taken back. Load the page again. |
| "This link does not open a business you can link with. It may be your own, or mistyped." | Ask the business to send its link again. |
| "They asked you already: answer under Chat." | Open **Chat**, then **Asks to link**, and press **Accept**. |
| "An owner or admin can link with this business." | Ask an owner or an admin of your business to open the link. |
| "Only an owner or admin of Ada's Kitchen can link with other businesses." | Ask an owner or an admin to do it. |
| "That request is no longer waiting." | It was answered, or its 30 days passed. Type `links` to see what waits now. |
| "That button is not valid any more. Send approvals for what is waiting for you." | The button is old or cannot be used there. Answer in **Asks to link**, under **Chat**. |
| "There is no page at this address." after pressing a link request in the bell | Open **Chat**, then **Asks to link**. |
| I asked and heard nothing | They have not said yes. Taskiem does not say more than that. Call them. |
| I can't see the chat with a business | Check in **Linked businesses** that it says **Linked**, and that you are in the right business. |

## What it does not do

- It does not say that a request was declined or blocked.
- It does not tell you whether a phone number belongs to a business on Taskiem.
- It does not let you change how you trade after you ask.
- It does not cancel orders or invoices when a link ends.
- It does not take a business marked **Link ended** off your list.
- It does not let you block a business while you are linked with it. End the link first. **Block** shows only on a request, so you can block it if it asks again.
- It does not let you withdraw a request, unblock, end a link or get your QR code by typing in chat.

## Questions people ask

**Does it cost anything to ask?** Sending a request takes no money from you.

**Can I link with a business that is not on Taskiem?** No. Both must have a business on Taskiem. Send them your link: the page lets them start one.

**What can they see once we link?** Your shop and its prices, what you send in the chat, and the orders and invoices between you. They do not see your other customers.

**They asked twice after I declined. Why was I not told?** For 30 days after you decline, asking again does not reach you.

**Can I order from a business without linking?** From some, yes. See "Buying without connecting".

**Can my cashier accept a request?** No. Only an owner or an admin.

## Related

- Finding businesses (`linked/finding-businesses`): how to search, and how others find you.
- Chatting with a business (`linked/chatting-with-a-business`): what you can do once linked.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): when they order from you.
- Buying without connecting (`linked/buying-without-connecting`): ordering before you link.
- Credit and settings (`linked/credit-and-settings`): letting a business pay later.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): ordering from one that supplies you.
- Price lists (`stock/price-lists`): sending your prices.
