---
id: chat/menus
title: Menus
area: chat
also_called: [menu, topics, help menu, what can Taskiem do, what can I do here, list of commands, commands, words to type, all topics, what would you like to do, options, main menu, numbered menu, buttons in chat]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
who_can_change: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
needs: []
on: [web, phone, chat]
sources: [api/chat_actions.go, api/chat_menus.go, api/chat_tool_requests.go, api/chat_understand.go, api/chat_engine.go, api/chat_school_words.go, api/chat_history.go, api/whatsapp_chat.go, api/areas.go, engine/access/access.go, engine/areas/areas.go, engine/lang/messages/en.json, web/src/pages/ChatMenu.tsx, web/src/pages/ChatTools.tsx, web/src/pages/ChatToolForms.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/Home.tsx, web/src/lib/tools.ts, mobile/lib/chat/menu_card.dart, mobile/lib/chat/tools_tray.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/products_page.dart]
verified: 983da2648
---

# Menus

## What it is

The menu shows what you can ask Taskiem to do, as buttons. Type `menu` in the chat with Taskiem and it shows topics, such as Sales, Stock and Orders. Choose a topic and it shows what you can do in it, such as **Record a sale** or **See what's low**.

You do not have to remember any words. But almost every button also has words you can type in its place, which is quicker once you know them. This page lists every topic, every button and its words.

The menu shows only what your role allows, and only the parts of Taskiem your business uses. So two people in one business can see different menus.

## When to use it

- You are new and want to see what Taskiem can do.
- You forgot the words for something, such as closing the shop.
- You want to do something without leaving the chat.
- You use Taskiem on WhatsApp, Telegram or Slack and want to pick from a list.

## Words you will see

- **Topic**: a group of things you can do, such as Stock or Riders.
- **What would you like to do?**: the heading over the topics.
- **All topics**: goes back to every topic.
- **All 6 for Riders**: shows every button of a topic that has more than five.
- **Close this menu**: the ✕ on the menu.
- **Not used**, **You chose**: what a menu says after it has folded to one line.

## Where to find it

- **Web:** in the menu at the side, choose **Chat**, then **Taskiem**. Type `menu`. Or press the four small squares beside the message box (**Open tools**), then **What would you like to do?**. **Home** also shows topics, under its top part.
- **Phone:** tap the **Chats** tab, then **Taskiem**. Type `menu`. Or tap the four small squares beside the message box, then **Ask Taskiem**. **Today** also shows a few topics, with **More** for the rest.
- **Chat:** on WhatsApp, Telegram or Slack, send `menu`.

The rest of this section lists every topic and every button. Put your own names, amounts and order numbers in the words. Words that begin with `/`, such as `/bills`, open that tool. They need **Chat tools** on, and cashiers and shift managers have fewer of them: a cashier has only `/sell`, `/stock` and `/orders`, and a shift manager also has `/handover` and `/bills`. For the rest they press the button. The last column names the page of this manual that explains the thing in full.

### Buttons under Sales

Open it with `help sales`, `sell` or `selling`.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **Record a sale** | Opens the Sell form | `sold 3 bags of rice 45,000 cash` | Owners, admins, shift managers, cashiers, builders | Recording sales |
| **Today's sales** | Says what you sold today | `how did we do today` | Everybody except approvers | Recording sales |
| **How we did this week** | Says your sales, and money in and out | `how did we do this week` | Everybody except approvers | Recording sales |
| **Hand over a shift** | Opens the form to count the cash and close the shift. Only an owner, an admin, a shift manager or an operator can send it | No words | Everybody except approvers | Hand a shift over |

**Record a sale** and **Hand over a shift** need the Stock part.

### Buttons under Stock

Open it with `help stock` or `inventory`. The word `stock` alone tells you what is low, then shows the topic.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **See what's low** | Lists items about to run out | `stock` | Everybody except approvers | Running out |
| **Add stock that came in** | In the app and on the web, opens your list of stock: choose the item, then say how many came | `add 50 cartons of Indomie at 8,500` | Owners, admins, shift managers, cashiers, builders | Goods in and corrections |
| **Add something to count** | Starts counting a new item, sold or only used | `add 20 yards of ankara fabric` | Owners, admins, shift managers, cashiers, builders | Items you count |
| **Correct a count** | Adds or takes away, and keeps the reason: spoilt, missing or counted wrong | `adjust rice -2 spoilt` | Owners, admins, shift managers, cashiers, builders | Goods in and corrections |
| **How many of an item** | Says how many are left | `stock rice` | Everybody except approvers | The Stock page |
| **Count the shelf** | Asks for each item one by one | `count` | Owners, admins, shift managers, cashiers, builders | Counting the shelf |

When more of something you already count comes in, choose it under **Add stock that came in**, or type the words, such as `add 50 cartons of Indomie at 8,500`. For something you do not count yet, use **Add something to count**.

### Buttons under Products

Open it with `products` or `services`. Only owners and admins see it.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Add a product** | Name, price, photo, sizes | `add product Jollof rice 2000` | Products |
| **Change a price** | Changes one product's price | `price jollof rice 2500` | Products |
| **Hide or show a product** | Takes it off your page, or puts it back | `hide jollof rice` or `show jollof rice` | Products |
| **Add a service** | A service with its minutes and price | `add service Haircut 30 2000` | Services |
| **Price lists** | Shows your price lists | `/prices` | Price lists |

### Buttons under Your page

Open it with `page` or `shop`. Only owners and admins see it. It needs the Online shop part.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **See your page** | Gives its address, and says if it is public | `my page` | Set up your shop page |
| **Opening hours** | Changes when you open | `hours mon-sat 8-6` | Set up your shop page |
| **Close or open the shop** | Stops or starts orders on your page | `close shop`, `close shop today` or `open shop` | Set up your shop page |
| **Other pages** | Your other pages, and how to add one | `fronts` | More pages |

### Buttons under Orders

Open it with `help orders`. The word `orders` alone lists your open orders, then shows the topic. It needs the Orders part. An order's number looks like `TK-A1B2C3`.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **Open orders** | Lists orders not finished | `orders` | Owners, admins, shift managers, cashiers | The Orders page |
| **One order** | Shows what was ordered, the total and the step it is at | `order TK-A1B2C3` | Owners, admins, shift managers, cashiers | One order |
| **Mark ready or delivered** | Moves the order on. The order must be accepted or paid first | `order TK-A1B2C3 ready` or `order TK-A1B2C3 delivered` | Owners, admins, shift managers, cashiers | Moving an order on |
| **Mark an order paid** | Writes the cash or transfer you received | `order TK-A1B2C3 paid cash` | Owners, admins, shift managers, cashiers | One order |
| **Refund an order** | Gives the customer's money back | `refund TK-A1B2C3` | Owners, admins | Cancelling and refunds |

The form asks **Which order?** and shows your open orders to press. **Mark ready or delivered** also asks **Ready, or delivered?**. **Mark an order paid** also asks **Cash, or transfer?**. If you leave that empty, Taskiem asks for it in the chat.

### Buttons under Riders

Open it with `help riders`, `rider` or `dispatch`. The words `riders` and `deliveries` answer first, then show the topic. It needs the Online shop part.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **Your riders, and who's free** | Lists riders and their areas | `riders` | Owners, admins | Riders |
| **Add a rider** | Adds a rider and sends them a link by SMS | `add rider Musa 0803 123 4567 Ikeja` | Owners, admins | Riders |
| **Give an order to a rider** | You pick the order, then the rider | `order TK-A1B2C3 to Musa` | Owners, admins, shift managers, cashiers | Giving orders to riders |
| **Today's deliveries** | Out, done and waiting | `deliveries` | Owners, admins, shift managers, cashiers | Giving orders to riders |
| **Take an order back** | Takes it from a rider who can't go | `release TK-A1B2C3` | Owners, admins, shift managers, cashiers | Giving orders to riders |
| **Offer every order to riders** | Each confirmed delivery is offered to your riders in turn | `turn on deliveries` | Owners, admins | Giving orders to riders |

The areas offered for a rider are your own delivery areas. One you type must be one of them.

### Buttons under Bookings

Open it with `help bookings`. The word `bookings` alone lists the next 7 days, then shows the topic. Only owners and admins see it. It needs the Online shop part.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Today's bookings** | Lists who is coming | `bookings` | Bookings |
| **Move a booking** | Gives it another day or time | `move TK-A1B2C3 to Sat 11:00` | Bookings |
| **Cancel a booking** | Cancels it. The customer is told | `booking TK-A1B2C3 cancel` | Bookings |
| **Take a day off** | Offers no times that day. Bookings already on it stay | `off 25 Dec` | Booking settings |

### Buttons under Suppliers

Open it with `help suppliers`, `supplier` or `buying`. The word `suppliers` alone lists them, then shows the topic. Only owners and admins see it, except **Your bills**.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Your suppliers** | Lists who you buy from | `suppliers` | Suppliers |
| **Order from a supplier** | Orders what is low from them | `order from Dangote` | Orders to suppliers |
| **Goods received** | Adds what came to your stock | `received 50 cartons of indomie` | Orders to suppliers |
| **Pay a supplier** | Writes down that you paid. It does not send money | `paid Dangote 425,000 transfer` | Suppliers |
| **Add a supplier** | They get a link by SMS | `add supplier Dangote Depot 0803 123 4567` | Suppliers |
| **Deliver to a saved place** | Tells the supplier where to bring an order | `deliver P-7QX4KD to @warehouse` | Orders to suppliers |
| **Your bills** | Opens what you owe suppliers. Everybody sees it except builders and approvers | `/bills` | Bills from linked suppliers |

### Buttons under Money

Open it with `money` or `expenses`. It needs the Money and invoices part.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **Record money spent** | Writes down an expense | `spent 12,000 on diesel` | Owners, admins, shift managers, operators | Cash and expenses |
| **Send an invoice** | Makes an invoice for a customer | `invoice Ada 25,000 for 5 bags of rice` | Owners, admins, shift managers, operators | Sending an invoice |
| **Cash in or out** | Writes cash put in the till or taken out | `cash in 20,000 till` | Owners, admins, shift managers, operators | Money |
| **Your money** | Opens the Money page | `/money` | Everybody except builders and approvers | Money |
| **Your invoices** | Lists invoices not paid | `/invoices` | Everybody except builders and approvers | Debtors (who owes you) |

### Buttons under Pay

Open it with `help pay`, `payments` or `transfers`. Paying may not be on yet for every business. These buttons lead to sending real money. Only the owner sees them, unless a role was given the right to pay. You always check the details and confirm with your passkey before money goes. Never type a PIN, a password or a code in the chat, not even to Taskiem.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Pay someone** | Pays a saved account, or one you scan | `send 45k to @chidi for a delivery` | Pay someone |
| **Pay an account number** | Pays an account you type. Owners only | `send 45k to 0123456789 gtbank for stock bought` | Pay someone |
| **Airtime, data and bills** (phone only) | Buys airtime, data, electricity and TV | No words | Airtime, data, electricity and TV |
| **Your payments** | Opens the Payments page | No words | Pay someone |
| **Payroll** | Opens the Payroll page. Seen by those who may see salaries | No words | The Payroll page |
| **Your payees** | Opens your saved accounts | No words | Saved things |

### Buttons under Debtors

Open it with `debts` or `credit`. Owners, admins, shift managers and operators see it. It needs the Money and invoices part.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Debtors** | Says who owes you and how much | `who owes me` | Debtors (who owes you) |
| **Someone owes you** | Writes a debt. Press **Save debt** | `Ada owes 5,000` | Debtors (who owes you) |
| **Someone paid** | Writes what they paid. Press **Record payment** | `Ada paid 2,000 cash` | Debtors (who owes you) |
| **Send a customer their balance** | Sends them what they owe. Press **Send** | `send Ada her balance` | Debtors (who owes you) |

### Buttons under Staff and tasks

Open it with `staff` or `team`. The word `tasks` alone lists your open tasks.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **Your tasks** | Lists what is waiting for you | `my tasks` | Everybody | Do and follow tasks |
| **Give someone a task** | Asks who, what and by when | `@Tunde count the float by 7am` | Owners, admins, shift managers, operators | Give a task |
| **Waiting for your approval** | Lists what needs your yes | `approvals` | Owners, approvers | Approvals |

### Buttons under Your lists

Open it with `lists` or `help tables`. The word `tables` alone lists them, then shows the topic. A list is a table your business keeps, such as customers.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **Your lists** | Names them, with how many rows | `tables` | Everybody except approvers | Tables |
| **Look something up** | Finds a row by a word in it | `find customers Ada` | Everybody except approvers | Rows of a table |
| **Add to a list** | Asks for the row, then adds it | `add to customers` | Owners, admins, shift managers, cashiers, builders | Rows of a table |
| **Make a new list** | Asks what you want to keep | `new table` | Owners, admins, shift managers, cashiers, builders | Tables |

### Buttons under Automations

Open it with `automations`. An automation is work Taskiem does for you by itself, such as a reminder every Friday.

| Button | What it does | Type instead | Who sees it | More about it |
|---|---|---|---|---|
| **What ran today** | Says what Taskiem did for you today | `status` | Everybody. A cashier is refused | Activity |
| **Automate something new** | You say what you want and Taskiem builds it. It shows only where Taskiem's AI is on | `build every Friday text my customers who owe me` | Owners, admins, builders | Build with AI |
| **Run an automation** | Starts one now | `run Salary reminders` | Owners, admins, builders, operators | Start a workflow |

### Buttons under Smarto

Open it with `help smarto`. The word `smarto` alone shows your Smartos. A Smarto is one name that holds everything about a person or business. Everybody sees these.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Your Smartos** | Lists them | `my smartos` | Smartos |
| **New Smarto** | Opens the form to make one | `new smarto` | Smartos |
| **Open a Smarto** | Shows one | `smarto ade` | Smartos |

### Buttons under Saved things

Open it with `saved`. Everybody sees these, except **Import from a file**.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Your saved things** | Opens the page | No words | Saved things |
| **Save something** | Keeps an account, a phone or a place under a short name | `save mum: GTBank 0123456789` | Saved things |
| **Ask about a saved thing** | Tells you one fact about it | `what's @mum's phone?` | Saved things |
| **Remind me of a date** | Tells you when a date on it comes | `remind me when @car insurance is due` | Reminders for saved dates |
| **Your reminders** | Lists them | `my reminders` | Reminders for saved dates |
| **Share a saved thing** | Sends it to a linked business or a customer | `share @our-account with Ada's Kitchen` | Saved things |
| **Import from a file** | Opens the page to bring in many. Owners and admins only | No words | Import saved things |

### Buttons under School

In a school: open it with `school`, `students` or `fees`. It shows only when the Schools part is on. Owners, admins, operators, bursars, auditors and viewers see it, except the two marked.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Students** | Opens the students page | No words | Students |
| **Who owes, by how late** | Opens the debtors page | No words | Debtors and reminders |
| **A student's balance** | Says what one student owes | `balance Ada Obi` | School in chat |
| **Today's collections** | Says the school fees that came in today | `today's collections` | School in chat |
| **Remind about fees** | Reminds a family, a student or a class. Owners, admins, operators and bursars only | `remind the Okafors` | School in chat |
| **Record a payment** | Opens the payments page. Owners, admins, operators and bursars only | No words | Payments |
| **Clearance** | Opens who may sit exams | No words | Clearance |

The words work only with the name of one of your students, families or classes.

### Buttons under Your account

Open it with `account` or `settings`. Everybody sees these.

| Button | What it does | Type instead | More about it |
|---|---|---|---|
| **Switch business** | Works in another one. It shows only if you belong to more than one business | `switch` | Switching between businesses |
| **Language** | Changes the language Taskiem answers in. It shows only when more than one language is on | `language` | Languages |
| **Sign in on the web** | Gives a link for your computer. It works once, for 10 minutes. Keep it to yourself | `sign in` | Signing in |
| **Your plan** | Says what you pay for Taskiem | `plan` | Billing |

## Who can use it

Everybody in the business. Each person sees only the buttons their role allows. The tables under Where to find it say who sees each one. If a role you made yourself is given the right to do something, people in it see its button too.

Buttons also go away when the business turns off a part of Taskiem. An owner turns parts on and off on the web, in **Settings**, **What your business uses**. Riders, Bookings and Your page need the Online shop part. Stock needs the Stock part. Money and Debtors need the Money and invoices part.

WhatsApp, Telegram and Slack may not be on yet for every business.

## How to

### See everything you can do

**On the web**

1. Open the chat with Taskiem.
2. Type `menu` and press Enter. `help` and `topics` do the same.
3. Press a topic, such as **Stock**.
4. If the topic has more than five buttons, press **All 6 for Stock** to see them all.
5. Press **All topics** to go back.

**On the phone**

1. Open the chat with Taskiem.
2. Type `menu` and send it.
3. Tap a topic. Tap **All 6 for Stock** for every button, and **Show fewer** to fold them again.
4. Tap **All topics** to go back.

**In chat**

1. Send `menu` on WhatsApp, Telegram or Slack.
2. Tap a topic, or reply with its number.
3. On WhatsApp the list holds ten lines; **More…** shows the other topics. On Slack five show at a time, then **More…**. On Telegram **All 6** shows the rest of a topic.

**What happens next:** the topics and buttons you used most in the last 30 days come first, so the order changes as you work. Nothing in your business has changed by looking.

**To undo it:** there is nothing to undo. Close the menu with ✕.

### Go straight to one topic

**On the web**

Type `help` and the topic's name in the chat with Taskiem, such as `help riders` or `help stock`, and press Enter.

**On the phone**

Type `help riders` in the chat with Taskiem and send it.

**In chat**

Send `help riders`.

**What happens next:** that topic's buttons show. Capital letters make no difference. For some topics the word alone is enough, such as `products` or `money`. But some words answer you at once instead: `sales` gives your sales of the last 7 days, and `pay` talks about your Taskiem plan while there is something to pay for it. `help` and the name always gives the menu.

**To undo it:** there is nothing to undo. Close the menu with ✕.

### Do something from the menu

**On the web**

1. Open the topic and press the button, such as **Add a rider**.
2. If a form opens, fill it in. Boxes marked "(optional)" can stay empty. Where names show as small buttons, press one instead of typing.
3. Press the button at the bottom. It has the same name as the one you chose, such as **Add a rider**.
4. If Taskiem asks "go ahead?", press **Yes** or **Cancel**.

**On the phone**

1. Tap the topic, then the button.
2. Fill in the slip that takes the menu's place, and tap its button. For orders, bookings and products, the app often opens its own page instead, where you pick from a list.
3. If Taskiem asks "go ahead?", tap **Yes** or **Cancel**.

**In chat**

1. Tap the button, or reply with its number.
2. Taskiem asks one question at a time. Answer each. Send `skip` for one that is optional.
3. Taskiem reads back what it will do. Choose **Yes**, **Change** or **No**.

**What happens next:** the answer comes in the chat with Taskiem. If you started from **Home**, **Today** or another chat, the answer shows in a small window and is kept in the chat with Taskiem too. Most buttons that change something ask Yes first.

These do it as soon as you press the button of the form in the app or on the web, without asking again:

- **Add a rider**: the rider is added and gets a link by SMS.
- **Give an order to a rider** and **Take an order back**.
- **Hand over a shift**, **Record a sale**, **Add a product** and **Add a service**.

**To undo it:** before the last button, press **Cancel** or ✕. After it, it depends on what you did. The page named beside the button, under Where to find it, says how.

### Leave a menu or a question

**On the web**

Press ✕ (**Close this menu**) on the menu. If Taskiem is waiting for an answer, type `cancel`.

**On the phone**

Tap ✕ on the menu. On a slip you are filling in, tap **Cancel**. If Taskiem is waiting for an answer, send `cancel`.

**In chat**

Send `cancel`. You do not have to close a menu: send your next message and it is read as new.

**What happens next:** the menu folds to one line, such as "Riders · Closed, nothing done". A menu also folds by itself when you press a button, type something else or open a newer menu. Taskiem answers "Cancelled." when it was waiting for you, or "Nothing to cancel."

**To undo it:** a folded menu does not open again. Type `menu` for a new one.

### Use the menu while you chat with another business

**On the web**

1. Open the chat with the business.
2. Press the four small squares beside the message box, then **What would you like to do?**.
3. Choose a topic and a button.

**On the phone**

1. Open the chat with the business.
2. Tap the four small squares, then **Ask Taskiem**.
3. Choose a topic and a button.

**In chat**

You can do this only in the app and on the web. On WhatsApp, Telegram and Slack you talk to Taskiem alone.

**What happens next:** Taskiem's answer shows as a note in that chat. Only your side sees it. The other business does not.

**To undo it:** there is nothing to undo in the chat. For what you did, the page named beside the button, under Where to find it, says how.

## Every setting

There are no settings here. What shows depends on your role and on the parts of Taskiem your business uses. The order follows what you use most, by itself.

## Messages it sends

Opening a menu sends nothing to anybody. What a button does may message someone: **Add a rider** and **Add a supplier** send them a link by SMS, **Cancel a booking** tells the customer, and **Send a customer their balance** messages the customer. SMS may not be on yet for every business.

Inside a menu you may see:

- "Next time you can type: add rider Musa 0803 123 4567 Ikeja". It shows when you asked in your own words and Taskiem opened the right topic for you. The words are an example: put your own names and numbers.
- "Anything else?". It shows over a topic after a word such as `orders` was answered.

## If something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "That isn't something you can do here. Send help to see what you can." | Your role does not allow it any more, or the part of Taskiem it belongs to was turned off. | Type `menu` to see your buttons now. Ask an owner if you need it. |
| "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." | You typed words your role may not use. | Ask an owner or an admin to do it, or to change your role. |
| A topic is missing | None of its buttons is for your role, or that part is off. | Ask an owner. |
| "Sorry, I did not understand that." and the topics | Taskiem did not know the words. | Choose a topic, or type the words as they are on this page. |
| "The menu could not be loaded." | The connection dropped. | Press **Try again**. |
| "Fill in: What's their phone number?" | A box that must be filled is empty or wrong. | Open the form again and fill it in. |
| "That doesn't look like a phone number. Try one like 0803 123 4567." | The number is too short or too long. | Type all the digits. |
| "Send an amount, like 12,000 or 12k." | The answer was not an amount. | Type figures. |
| "That isn't an order's number. It looks like TK-A1B2C3." | The order's number is not right. | Copy it from the order. |
| "Choose one of: ready, delivered." | Your answer was not one of the choices. | Type or press one of them. |
| "I need an answer to go on. Send cancel to stop." | The answer was empty. | Answer, or send `cancel`. |
| "Let's leave it for now." | On WhatsApp, Telegram or Slack, three answers in a row did not fit. Nothing was done. | Start again from the menu. |
| "Which one?" and a list of numbers comes back | Taskiem is waiting for one of the list. | Reply with the number, or type `no` or `cancel`. |
| "an item named Chapman is there already: record goods received on it instead" | You added a new item with a name you already count. | Choose it under **Add stock that came in**, or type `add 5 glasses of Chapman`. |
| "Only the owner, an admin or a shift manager can hand a shift over" | Your role may not do it. | Ask a shift manager, an admin or the owner. |
| "slow down: a moment between messages" | You pressed or typed too fast. | Wait a moment and try again. |

## What it does not do

- You cannot add your own buttons to it, take one away or change the order. To add something of your own to the chat, make a tool of your own.
- It does not show what your role may not do, and does not say what is missing.
- A folded menu does not open again.
- It is not the menu at the side of the web page, and not a food menu for customers.

## Questions people ask

**Why does my cashier see fewer buttons than me?** The menu follows each person's role. A cashier does not see Products, Your page, Bookings, Pay or Debtors.

**Do I have to use the menu?** No. You can type the words this page lists, or say what you want in your own words.

**The words have an example name. Must I type that?** No. Put your own. In `price jollof rice 2500`, type your product and your price.

**Why did my menu change its order?** What you used most in the last 30 days comes first.

**Where is the list of all the words?** Type `help all`.

**I pressed the wrong button. What now?** Press **Cancel** or ✕ before the last button of the form. If Taskiem is asking, type `cancel`.

**Is it the same on WhatsApp?** The topics and buttons are the same. There you answer with a number or a tap, and Taskiem asks its questions one at a time.

## Related

- Talking to Taskiem (`chat/talking-to-taskiem`): asking in your own words.
- Words that work (`chat/words-that-work`): yes, no, cancel and other short words.
- Tools (`chat/tools`): Sell, Stock, Orders and the rest, one press away.
- Your own tools (`chat/your-own-tools`): add something your business does to the chat.
- Home and Today (`chat/home-and-today`): the first page, where topics show too.
- What each role may do (`team/what-each-role-may-do`): who may do what.
- What your business uses (`settings/what-your-business-uses`): turn parts of Taskiem on and off.
- Recording sales (`stock/recording-sales`), Goods in and corrections (`stock/goods-in-and-corrections`) and Counting the shelf (`stock/counting-the-shelf`): Sales and Stock in full.
- Products (`shop/products`), Services (`shop/services`), Set up your shop page (`shop/set-up-your-shop`) and Bookings (`shop/bookings`): the shop in full.
- One order (`orders/one-order`), Moving an order on (`orders/moving-an-order-on`) and Giving orders to riders (`desk/giving-orders-to-riders`): orders in full.
- Suppliers (`stock/suppliers`) and Bills from linked suppliers (`paying/supplier-bills`): buying in full.
- Debtors (who owes you) (`invoices/who-owes-you`), Sending an invoice (`invoices/send-an-invoice`), Cash and expenses (`money/expenses`) and Pay someone (`paying/pay-someone`): money in full.
- Saved things (`paying/saved-things`), Reminders for saved dates (`paying/reminders`) and Smartos (`paying/smartos`): names you keep.
- School in chat (`schools/school-in-chat`): for a school.
