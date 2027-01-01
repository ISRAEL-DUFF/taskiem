---
id: chat/search
title: Search
area: chat
also_called: [find, find something, look for, search everything, magnifying glass, search messages, find an old message, find a chat, find an invoice, find an order, find a customer, go to a date, search by date, find a business]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
needs: []
on: [web, phone]
sources: [web/src/pages/SearchEverywhere.tsx, web/src/pages/ChatSearch.tsx, web/src/pages/DayPicker.tsx, web/src/pages/Links.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/Conversation.tsx, web/src/pages/Home.tsx, web/src/lib/mentions.ts, web/src/lib/found.ts, web/src/lib/refs.ts, mobile/lib/chat/search_everywhere.dart, mobile/lib/chat/search.dart, mobile/lib/chat/chats.dart, mobile/lib/chat/contact.dart, mobile/lib/chat/products_page.dart, api/chat_refs.go, api/chat_refs_search.go, api/chat_refs_saved.go, api/link_chat.go, api/customer_chat.go, api/links.go, engine/links/messages.go, engine/access/access.go]
verified: 32c4c5d3b
---

# Search

## What it is

There are three places to search, and each finds different things.

| Search | What it finds |
| --- | --- |
| **Search everything** (at the top of the page, or a magnifying glass) | Things to do, chats, products, services, invoices and bills, orders, customers, saved things, and the wallet and money pages. Not the words inside messages. |
| The box in the list of chats | Chats, words inside messages, and businesses on Taskiem to link with. |
| The magnifying glass inside a chat with a linked business | Words inside that one chat, or the messages of a day. |

## When to use it

- You know a name or a number, such as INV-0002, but not where it is.
- You want to do something, such as add a rider, and do not know the menu.
- You remember words somebody wrote, but not who.
- You want to see what was agreed on a certain day.

## Words you will see

- **Kinds**: the row under **Search everything**: **All**, **Actions**, **Chats**, **Products**, **Services**, **Invoices**, **Orders**, **Customers**, **Saved**.
- **Actions**: things Taskiem can do for you, such as "Add a rider".
- **Pages**: the **Wallet**, **Money** and **Transactions** pages.
- **Invoices and bills**: what you sent to be paid, and what others sent you to pay.
- **Saved**: account numbers, notes and other things you keep in Taskiem.
- **Businesses on Taskiem**: businesses that chose to be found. You may not be linked with them yet.

## Where to find it

**Search everything**

- **Web:** on a computer, press **Search everything** at the top of the page, or hold **Ctrl** and press **K** (**Command** and **K** on a Mac). It is on every page but **Chat** and the workflow builder. In **Chat**, press the magnifying glass at the top of the list. On a small screen, there is also one at the top of **Home**.
- **Phone:** tap the magnifying glass at the top of the **Chats** tab or the **Today** tab.

**The box in the list of chats**

- **Web:** in the menu, choose **Chat**. The box says "Search chats, messages, businesses". It shows when **Linked businesses** is on, or when you have customers' chats.
- **Phone:** tap the **Chats** tab. The box says "Search".

**In one chat**

- **Web and phone:** open a chat with a linked business and press the magnifying glass at the top. On the phone it is also in the chat's Contact info, as **Search**.

**Chat:** you cannot search by writing to Taskiem. Use the boxes.

## Who can use it

Everyone on the team can search, except a person with only the **Gate** or **Sales person** role. You find only what your role may see. What you may not see is left out, with no message.

| What | Who finds it |
| --- | --- |
| **Actions** | Everyone. Each person finds only what they may do. |
| **Chats** and messages with linked businesses | Everyone, when **Linked businesses** is on |
| **Products**, and orders you placed with suppliers | Everyone except an approver |
| **Services** | Owner and admin |
| **Invoices** | Owner, admin, shift manager, cashier, operator, auditor and viewer |
| Orders placed with you, **Customers**, and customers' messages | Owner, admin, shift manager and cashier |
| **Saved** | Everyone: their own, and the business's. Only the name and the kind show, never the account number. |
| **Pages** | The same people as **Invoices** |

A customer's name is hidden in the results for invoices and orders, as "L•••". You can still find them by typing the name.

## How to

### Find anything by its name or number

**On the web**

1. Press **Search everything** at the top of the page. In **Chat**, or on a small screen's **Home**, press the magnifying glass.
2. Type a name, a number or a state, such as `INV-0002`, `rice` or `overdue`.
3. Press what you want. In the search at the top of the page, **Enter** opens the first one, and the down key goes through the others.

**On the phone**

1. Tap the magnifying glass at the top of the **Chats** tab or the **Today** tab.
2. Type a name, a number or a state, such as `INV-0002`, `rice` or `overdue`.
3. Tap what you want.

**What happens next:** the results come as you type, in groups, up to three in each. Press **Show more** to see more of that group. An invoice, a bill, an order or a chat opens itself. A product opens your products, a service opens your bookings, and a saved thing opens your saved things.

**To undo it:** go back. Searching changes nothing.

### Search only one kind

**On the web**

1. Press **Search everything** at the top of the page. In **Chat**, or on a small screen's **Home**, press the magnifying glass.
2. Under the box, press a kind, such as **Orders**.
3. Type your words.

**On the phone**

1. Tap the magnifying glass at the top of the **Chats** tab or the **Today** tab.
2. Under the box, tap a kind, such as **Orders**. Slide the row to see all of them.
3. Type your words.

**What happens next:** only that kind shows, eight at first. **Show more** brings more.

**To undo it:** choose **All**.

### Do something from search

**On the web**

1. Press **Search everything** at the top of the page. In **Chat**, or on a small screen's **Home**, press the magnifying glass.
2. Type what you want to do, such as `add rider`, `sell` or `today`.
3. Under **Actions**, press the line, such as **Add a rider** or **Today's sales**.
4. If a form opens, fill it in and press its button.

**On the phone**

1. Tap the magnifying glass at the top of the **Chats** tab or the **Today** tab.
2. Type what you want to do, such as `add rider`, `sell` or `today`.
3. Under **Actions**, tap the line.
4. If a form or a page opens, fill it in and tap its button.

**What happens next:** the answer opens over the page. For example, "Sales today: ₦330,500, up 5% on last Wednesday". An action with no form is done as soon as you press it.

**To undo it:** it depends on what you did. Nothing is done if you close the form before its button.

### Open the wallet, money or transactions from search

**On the web**

1. Press **Search everything** at the top of the page. In **Chat**, or on a small screen's **Home**, press the magnifying glass.
2. Type `wallet`, `money` or `transactions`.
3. Under **Pages**, press the page.

**On the phone**

1. Tap the magnifying glass at the top of the **Chats** tab or the **Today** tab.
2. Type `wallet`, `money` or `transactions`.
3. Under **Pages**, tap the page.

**What happens next:** the page opens.

**To undo it:** go back.

### Find a chat, or words somebody wrote

**On the web**

1. In the menu, choose **Chat**.
2. Type at least two letters in the box above the list.
3. Look under **Chats**, **Messages**, **Customers** or **In customers' messages**. Press a result.

**On the phone**

1. Tap the **Chats** tab.
2. Type at least two letters in the box at the top.
3. Look under **Chats**, **Messages**, **Customers** or **In customers' messages**. Tap a result.

**What happens next:** under **Messages**, the chat opens at that message. Under **In customers' messages**, the chat opens, but not at the message. Under **Messages** you see the newest 20 that match. For customers, Taskiem looks in your business's last 1,000 messages. You can also find a customer by four or more digits of their phone number.

**To undo it:** empty the box.

### Find a business that is not linked with you

**On the web**

1. In the menu, choose **Chat**.
2. Type the business's name, or its whole phone number, in the box above the list.
3. Look under **Businesses on Taskiem**. An owner or an admin can press **Request link** or **Send request**.

**On the phone**

1. Tap the **Chats** tab.
2. Type the business's name, or its whole phone number, in the box at the top.
3. Look under **Businesses on Taskiem**. An owner or an admin can tap **Request link** or **Send request**.

**What happens next:** a form asks how you trade with them, and the business gets your request when you send it. For a phone number, Taskiem does not tell you whether a business uses it. It says "If a business on Taskiem uses this number, it gets your request."

**To undo it:** cancel the request before they answer.

### Search messages in one chat

This works in a chat with a linked business.

**On the web**

1. In the menu, choose **Chat** and open the chat.
2. Press the magnifying glass at the top of the chat.
3. Type at least two letters.
4. Press a message.

**On the phone**

1. Tap the **Chats** tab and open the chat.
2. Tap the magnifying glass at the top of the chat.
3. Type at least two letters.
4. Tap a message.

**What happens next:** the chat moves to that message. You see up to 50, the newest first. Words of a message, and the number or the note on an invoice or order card, are searched.

**To undo it:** close the search, or go back.

### Go to a day in a chat

This works in a chat with a linked business.

**On the web**

1. In the menu, choose **Chat** and open the chat.
2. Press the magnifying glass at the top of the chat.
3. Press the calendar beside the box and choose a day.

**On the phone**

1. Tap the **Chats** tab and open the chat.
2. Tap the magnifying glass at the top of the chat.
3. Tap **Go to a day** and choose a day.

**What happens next:** the chat moves to the first message of that day. If there was none that day, it moves to the next one after it. You cannot choose a day that has not come.

**To undo it:** go to the bottom of the chat to see the newest messages.

## Every setting

### Kinds

- **What it does:** shows only one kind of result in **Search everything**.
- **Choices:** **All**, **Actions**, **Chats**, **Products**, **Services**, **Invoices**, **Orders**, **Customers** or **Saved**.
- **Starts as:** **All**, each time you open the search.
- **When you change it:** the results change at once.
- **Who can change it:** each person, for themselves.
- **Where:** web and phone, under the box of **Search everything**.

## Messages it sends

Nothing. Nobody is told what you search for. Two things you can press in the results do tell someone: a link request goes to the business, and an action does what it says.

## If something goes wrong

| What you see | Why, and what to do |
| --- | --- |
| "Nothing found for “…”." | Nothing you may see has those words. Try fewer letters or another word. If you know it exists, your role may not see it. |
| "Invoices, orders, customers, services and saved things could not be searched. Check your connection." | There is no network. Actions, chats and products already read can still be found. |
| "No messages say that." | No message in this chat has those words. The words must be spelt as they were written. |
| "No messages on or after that day." | Nothing was written on that day or later. Choose an earlier day. |
| "No business found for “…”. Only businesses that chose to be found are listed." | The business is not on Taskiem, or did not choose to be found. Ask them for their phone number and search with it. |
| "You’re offline. Try again when you’re back online." on the phone | Searching inside messages needs the network. |
| An invoice does not come when you type `invoice bayo` | It may be a bill, which is what a supplier sent you. Type only the name, or `bill bayo`. |

## What it does not do

- **Search everything** does not look inside messages. Use the box in the list of chats.
- There is no search inside a customer's chat, or inside your chat with Taskiem.
- It does not find words inside photos, PDFs or voice notes.
- It does not correct spelling.
- It does not find settings pages.
- It does not search your You side: your chats with friends and groups have their own search.

## Questions people ask

**How I go find one old message wey my supplier send?** Open the **Chats** tab and type two or more letters of it in the box. Tap the message to open the chat there.

**Can I search by phone number?** Yes, in the box in the list of chats. Digits of a customer's number find the customer. A business's whole number lets an owner or an admin send it a link request.

**Why does my staff find fewer things than me?** Each person finds only what their role may see.

**Can I find all invoices that are not paid?** Yes. In **Search everything**, choose **Invoices** and type `unpaid`.

**Does it find very old orders?** Yes. The search looks at your newest records first. If you have thousands, press **Show more** in one kind to go further back.

**Can somebody see an account number by searching?** No. A saved account shows by its name and kind only.

## Related

- Your chats (`chat/your-chats`): the list, unread and starred.
- Home and Today (`chat/home-and-today`): where the magnifying glass is.
- Menus (`chat/menus`): everything Taskiem can do, in a list.
- Chatting with a linked business (`linked/chatting-with-a-business`): what is in the chat.
- Linking with a business (`linked/linking-with-a-business`): what a link request does, and cancelling one.
- Finding businesses (`linked/finding-businesses`): looking for businesses by what they sell.
