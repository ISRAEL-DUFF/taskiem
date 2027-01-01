---
id: desk/order-desk
title: The order desk
area: desk
also_called: [desk, e-commerce, ecommerce, call centre, sales desk, confirm orders by phone, pay on delivery orders, sales person, sales people, sales rep, closer, orders to call, call buyers, share orders among staff, order card on WhatsApp, morning summary]
for: [owner, staff]
who_can_see: [owner, admin, desk manager, sales person, operator]
who_can_change: [owner, admin, desk manager, sales person]
needs: [ecommerce, an order form on the desk, a sales person on your team]
on: [web, phone, chat]
sources: [web/src/pages/Desk.tsx, web/src/pages/Areas.tsx, web/src/pages/Staff.tsx, web/src/pages/Members.tsx, web/src/App.tsx, web/src/lib/desk.ts, web/src/lib/areas.ts, web/src/lib/team.ts, web/src/lib/navGroups.ts, mobile/lib/app/sales_desk.dart, mobile/lib/main.dart, mobile/lib/chat/team_pages.dart, api/desk.go, api/desk_work.go, api/desk_briefing.go, api/money_digest.go, api/areas.go, api/auth.go, api/chat_confined.go, api/order_batch.go, engine/desk/desk.go, engine/desk/hours.go, engine/desk/briefing.go, engine/access/access.go, engine/areas/areas.go, engine/moneydigest/moneydigest.go, engine/notices/notices.go, engine/push/push.go]
verified: bdc756d52
---

# The order desk

## What it is

The order desk is for a business that calls each buyer before it sends the goods. Each order from an order form you choose is given to one of your sales people. They call the buyer, then say what happened: **Confirmed**, **Not reached**, **Not now** or **Cancelled**. Only a confirmed order goes on to be delivered or collected.

In Taskiem this part is called **E-commerce**.

### How orders are shared out

You do not set this up. It works like this for every business.

- An order goes to the sales person with the fewest orders waiting for an answer. If two have the same, it goes to the one who has waited longest for one.
- Orders are given to people with the **Sales person** role, or with a role you made that works the desk but does not manage it.
- **Clocking in counts.** If nobody on the desk clocks in, everybody gets orders. Once anyone on the desk has clocked in, for the next 14 days only those who are clocked in get new orders. So either all of them clock in and out, or none. A line above the orders tells managers who is clocked out and gets none.
- When nobody can take an order, it waits on the desk as **Given to nobody yet**. It is given by itself once somebody can take it. A manager can also call the buyer and answer it.
- When the sales person does not open an order in 30 minutes, it passes to the next person, between 8am and 8pm. It goes round once. Then it stays, and a manager must give it out.
- When a person may no longer work the desk, their unanswered orders are given to others.
- When a buyer sends the same order again within a day, it goes to the person who has the first one.

## When to use it

- You sell by adverts, buyers pay on delivery, and many orders are not serious.
- You have one or more people whose work is to call buyers.
- You want each order to have one person who answers for it.
- You are a sales person, and you want to know what your page shows.

## Words you will see

- **Desk**: the page with the orders.
- **Sales person**: a role. This person sees only the orders given to them.
- **Desk manager**: a role for somebody who sees every order on the desk and gives them out. In this page, "manager" means an owner, an admin or a desk manager.
- **To call**: orders waiting for a first call.
- **To call back** (web) or **Call back** (phone): orders put aside until a time.
- **Could not deliver** (web) or **Not delivered** (phone): orders a rider brought back.
- **Held**: orders waiting for a manager, because the buyer's number is on your blocked list.
- **From**: the word in the link the buyer came through, such as "From ig-ad1".

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Desk**. A sales person has no menu. The Desk is their whole page.
- **Phone:** a sales person's app opens on **Desk**. Owners and managers have no Desk page on the phone. They open it on the web.
- **Chat:** a sales person who linked WhatsApp or Telegram gets each order there as a card with buttons.

## Who can use it

| Who | What they see |
| --- | --- |
| **Owner, admin** | Every order on the desk, who has it, and all that is below the list: order forms, discount codes and blocked numbers |
| **Desk manager** | Every order, who has it, discount codes and blocked numbers. Not **Order forms** |
| **Sales person** | Only the orders given to them, and their own pay on **My pay**, beside **Sign out**. No menu, no money pages, no other people's orders |
| **Operator** | The Desk is in their menu, but orders are never given to them, so it stays empty |
| **Cashier, shift manager and others** | No Desk in the menu. If they open its address, they read "You do not have access to this. An owner can give it to you, under Team." |

A person who is a sales person and something else too, such as a cashier, keeps the ordinary menu, with **Desk** in it.

Only an owner turns E-commerce on. The **Desk manager** role is ready to use only on a plan that lets you make your own roles. Public shop pages, WhatsApp, Telegram, Slack, text messages, email and phone notifications may not be on yet for every business.

## How to

### Turn the order desk on

You do this once. Do these steps in this order.

**On the web**

1. In the menu, open **Settings**, then **What your business uses**. Turn on the switch beside **E-commerce**.
2. You read "Turn on E-commerce?" Leave **Add a Desk manager role, for someone who sees every order on the desk and gives them out** ticked if you want that role. Press **Turn on**.
3. Add a sales person. See "Add a sales person" on this page.
4. In the menu, choose **Desk**. Go down to **Order forms** and press **Use the order desk** beside the form.

**On the phone**

You cannot turn it on in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this by typing.

**What happens next:** **Desk**, **Agents** and **Profit** show in the menu. Online shop, Orders, Stock, and Money and invoices come on too, because the desk needs them. New orders from the form go to the desk. Orders made before that do not.

**To undo it:** turn the same switch off. Taskiem names what will stop, and asks again before it does. Nothing is deleted. But orders that come while it is off reach nobody on the desk, and they do not come to the desk when you turn it on again. You must accept those yourself on **Orders**.

### Add a sales person

**On the web**

1. In the menu, under Team, choose **Staff**, and press **Add staff**.
2. Type their name and phone number.
3. Under **What they do**, choose **Sales person**. Press **Send the invitation**. It goes at once, so check the number first.

**On the phone**

1. Tap the **Today** tab, then **Your team**, then **Staff**, then **Add staff**.
2. Type their name and phone number, and choose **Sales person**. Tap **Send the invitation**.

**In chat**

Type `add Bisi 0803 777 1201 as sales`, with your person's name and number. Taskiem asks "Invite Bisi (+2348037771201) to Ada's Kitchen as sales?" Tap **Yes**. "as sales person" works too.

**What happens next:** they get a WhatsApp message and join from it. Once they have joined, new orders come to them by themselves.

**To undo it:** take them off your team, or take the role from them. Orders they have not answered go to the next person, and managers are told, in the bell and in their chat.

### Open an order and call the buyer

**On the web**

1. In the menu, choose **Desk**. Stay on **To call**.
2. Press the order. It opens beside the list. On a smaller screen, press **Open and call** on it, and it opens over the list.
3. Read what they ordered, the total, and the delivery area. Under **Buyer** are the name, **Phone**, **Address** and **Email**, if they gave one.
4. Press the number to call from a phone, or dial it yourself.
5. Press the answer the buyer gave you.

The list refreshes by itself.

**On the phone**

1. Open the app. It opens on **Desk**, on **To call**.
2. New orders show by themselves, within half a minute. You can also tap **Refresh**.
3. Tap the order. Tap the number, where it says **Tap to call**.
4. Tap the answer the buyer gave you.

**In chat**

The buyer's name and number are on the card, with a link to write to them on WhatsApp. Call, then tap **Confirmed**, **Not reached** or **More**.

**What happens next:** opening the order shows that you have seen it, so it stays with you. Taskiem keeps a record of who opened a buyer's details. The buyer is not told that you opened it.

**To undo it:** there is nothing to undo in opening an order.

### Get your orders in WhatsApp or Telegram

This is for a sales person who does not get the cards yet. If you joined the business from a WhatsApp message, that number is linked already.

**On the web**

1. Sign in. On your Desk page, open **Get your orders in your chat**.
2. For WhatsApp, type **Your WhatsApp number** and **Your password**. Press **Send a code**.
3. Type the code that comes to your WhatsApp, and press **Link**. The code works for 10 minutes. Never give a code or your password to anybody, not even somebody who says they are from Taskiem.
4. For Telegram, type your password and press **Link Telegram**, then follow the link.

**On the phone**

1. On **Desk**, go down to **Get your orders in your chat**, and tap **WhatsApp** or **Telegram**.
2. For WhatsApp, type **Your WhatsApp number** and **Your password**, and tap **Send a code**. Then type the code that comes.
3. For Telegram, type your password and tap **Link Telegram**, then follow the link.

**In chat**

You cannot start it by typing.

**What happens next:** each new order given to you comes there within a minute. Orders you already had are not sent again. They are on your Desk.

**To undo it:** open **Get your orders in your chat** again and unlink the number there. The orders still show on your Desk.

### Stop or start your morning summary

This is for a person who is only a sales person. Everybody else has the switch in **Settings**, **Notifications**.

**On the web**

1. On your Desk page, open **Get your orders in your chat**.
2. Take the tick off **Send me the morning summary**. It saves at once.

**On the phone**

1. On **Desk**, go down to **Get your orders in your chat**.
2. Turn off **Morning summary**.

**In chat**

You cannot do this by typing.

**What happens next:** the summary no longer comes. Your orders still come to your chat.

**To undo it:** turn it on again in the same place.

### See how the desk is doing

**On the web**

1. In the menu, choose **Desk**.
2. Read the lines above the orders. A manager sees "Last 7 days: 67% of the orders answered were confirmed (2 of 3)", and how long the first call took, counting only 8am to 8pm.
3. A sales person sees their own: "Your last 30 days: 2 orders · 1 confirmed · 1 delivered", and their commission if they earned any.
4. Press **To call**, **To call back**, **Confirmed**, **Cancelled**, **Could not deliver**, **Held** or **All** to see those orders. Only managers have **Held**.

**On the phone**

A sales person has three lists: **To call**, **Call back** and **Not delivered**. The figures, and orders already answered, are only on the web.

**In chat**

You cannot ask for them by typing. They come in the morning summary.

**What happens next:** nothing changes. You are only looking. A list shows 100 orders at most.

**To undo it:** there is nothing to undo.

## Every setting

### E-commerce

- **What it does:** turns the order desk, agents and profit on for your business.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** the pages show or go at once. Nothing is deleted.
- **Who can change it:** an owner.
- **Where:** web, **Settings**, **What your business uses**.

### Add a Desk manager role

- **What it does:** adds a role for somebody who sees every order on the desk and gives them out. You still give the role to a person yourself.
- **Choices:** ticked or not.
- **Starts as:** ticked. On a plan without your own roles, nothing is added, and Taskiem does not say so.
- **When you change it:** it is read only when you press **Turn on**.
- **Who can change it:** an owner.
- **Where:** web, in the box that asks "Turn on E-commerce?"

### The Sales person role

- **What it does:** lets a person work the orders given to them, and see their own pay on **My pay**. They see nothing else.
- **Choices:** a person has it or not. They may have another role too.
- **Starts as:** nobody has it.
- **When you change it:** new orders start or stop coming to them.
- **Who can change it:** those who may add staff or change members' roles.
- **Where:** web, **Staff** or **Members & keys**. Phone, **Add staff**, for a new person.

## Messages it sends

- **A new order**, to its sales person: "New order AD-AV4BME" in the bell. On WhatsApp, Telegram or Slack, if they linked it, a card with what was ordered, the total, the buyer's name and number, and the buttons **Confirmed**, **Not reached** and **More**. A person with another role too, and no such chat, gets the card in their chat with Taskiem. A person who is only a sales person has no bell, so without a linked chat they get no message at all. They must look at their Desk.
- **Order passed on**, to managers: "Tunde did not open it in 30 minutes. It is now with Sade." It is in the bell and in the chat each manager linked, and on their phone if notifications for alerts are on.
- **Order given on**, to managers: a person may no longer work the desk, and who has the order now. It is in the bell in the same way.
- **The morning summary**, from 7:00, on WhatsApp or Telegram, to owners, desk managers and sales people who linked one. For managers it has orders to call, the slowest first call, yesterday's orders, adverts, cash with riders and what is running out. A sales person's says how many orders they were given, how many were confirmed and delivered, and their commission. On Mondays it is about the week. Money lines go only to those who may see money, and what is running out only to those who manage stock. To stop it, turn off **Daily money summary** in **Settings**, **Notifications**. A person who is only a sales person turns it off on their Desk, under **Get your orders in your chat**.

- **Order AD-AV4BME has nobody to call the buyer**, to managers: no sales person can take it now. Answer it yourself, or give it to somebody.
- **Order AD-AV4BME is held**, to managers: it came from a number on your blocked list.
- **An order was cancelled because nobody answered it, or closed after two failed deliveries**, to managers and to the person who had it. The buyer is told too.

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "Nobody works the desk yet. Add a member with the Sales person role, or orders wait here for you." | Add a sales person: in the menu, under Team, choose **Staff**. The link in this line opens **Members & keys**, where you can add one too. |
| "You have no order form yet. Turn on orders for your shop or a page first." | Make an order form first, then come back to **Desk**. |
| "E-commerce is not turned on for your business." | An owner presses **Turn it on**. |
| "E-commerce is not turned on for this business. An owner turns it on in Settings." | You are a sales person, and the owner turned the desk off. Ask them. |
| "Only an owner turns parts on or off." | Ask an owner. |
| "You do not have access to this. An owner can give it to you, under Team." | You have no role for the desk. Ask an owner. |
| "a sales person sees the order desk only" | This is right for your role. Ask an owner if you need more. |
| "requires desk.work" or "requires desk.manage" | Your role may not do this. Ask a manager to do it. |
| "Your role in Ada's Kitchen works on the order desk in Taskiem on the web or the phone. An order from the desk comes here with its buttons." | You wrote something in chat that your role cannot do there. Use the buttons on the order, or your Desk. |
| "It is on the Desk with Bisi, who calls the customer. Answer it there." on **Orders** | The order is with a sales person. A manager can answer it on **Desk** instead. |

**A sales person gets no orders.** Look at **Give it to** on any order. If it says "clocked out" beside their name, others clock in and they do not. Ask them to clock in. Then check that the form says **On the desk** under **Order forms**.

**All orders say "Given to nobody yet".** Everybody is clocked out, or nobody has the Sales person role.

**I can't see the Desk in the menu.** E-commerce is off, or your role does not open it. On the phone, only a sales person has it.

**An order is not on the desk.** It came before the form was put on the desk, or while E-commerce was off, or it is not paid yet and the form asks for money first. Look on **Orders**.

## What it does not do

- It does not make the call for you, or record calls.
- It does not let you choose who gets more orders, or give each product to one person. A manager can move an order by hand.
- It does not change the 30 minutes, the three days or the hours. They are the same for every business.
- An order nobody answers ends by itself after three days, and the buyer is told "Your order is cancelled". An order put aside with **Not now** or **Not reached** waits 14 days at most.
- It does not show owners the desk in the phone app.

## Questions people ask

**Can I use the desk alone, with no sales person?** Yes. Orders wait there, and you call and answer them yourself on the web. The bell tells you when one waits with nobody to call the buyer.

**Can a sales person see my profit or my other customers?** No. They see only the orders given to them.

**Must sales people clock in?** No. But if one does, all must.

**Does every order go to the desk?** Only orders from a form that says **On the desk**.

**What happens to an order that was with someone who left?** It goes to the next person, and managers are told.

**Does the buyer know who has their order?** No. They hear from you when you call, and get a message when you answer.

## Related

- Answering an order after you call (`desk/answering-orders`): what each answer does and what the buyer is told.
- When a delivery fails (`desk/failed-deliveries`): sending an order out again, or closing it.
- Blocked numbers (`desk/blocked-numbers`): orders that are held or marked.
- Order forms on the desk (`desk/order-forms`): putting a form on the desk, and what else it can offer.
- Riders (`desk/riders`): the people who carry confirmed orders.
- What your business uses (`settings/what-your-business-uses`): every part you can turn on or off.
- Add staff (`team/add-staff`): adding a person in full.
- Clock in and out (`team/clock-in-and-out`): how staff clock in.
- Notifications (`settings/notifications`): the morning summary and alerts on the phone.
