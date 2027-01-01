---
id: desk/agents
title: Agents who hold your stock
area: desk
also_called: [delivery agent, stock with riders, send goods to a rider, waybill, rider has my goods, goods with dispatch, stock in another city, stock in Abuja, park waybill, GIG waybill, goods did not arrive, goods lost by rider, count rider stock, collect goods back from rider, take back stock, It arrived, Not all came]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce]
on: [web, chat]
sources: [web/src/pages/DeskAgents.tsx, web/src/lib/agents.ts, web/src/lib/daysleft.ts, web/src/App.tsx, web/src/lib/navGroups.ts, api/desk_agents.go, api/desk.go, api/dispatch.go, engine/riderstock/riderstock.go, engine/riderstock/days.go, engine/dispatch/dispatch.go, engine/riders/riders.go, engine/notices/notices.go, engine/access/access.go, engine/lang/messages/en.json, engine/db/migrations/00446_push_everywhere.sql]
verified: bdc756d52
---

# Agents who hold your stock

## What it is

An agent is one of your riders who keeps some of your goods and delivers from them. You send the goods once, in bulk. Then each order in the agent's area goes to them, and they deliver it the same day.

The **Agents** page says what each rider holds, what is on the way to them, what was lost, and how well they deliver. It is also where you see the cash each rider owes you, which has a page of its own.

## When to use it

- You sell in Abuja from a shop in Lagos, and a rider there keeps 40 of your goods.
- You waybilled goods to a rider and want to know if they came.
- The rider says fewer came than you sent.
- You want to check what a rider really has, or collect it back.

## Words you will see

- **Agent**: a rider who holds your stock. There is no separate list: any rider becomes an agent when you send them goods.
- **On the way**: you sent it, and nobody has said it arrived.
- **With them**: the rider has it.
- **On your shelf**: what you can still send. It is your stock count, less what is with riders and less what is on the way.
- **Lost**: goods that did not arrive, or were missing when you counted.
- **Waybill number**: the number the transport company wrote on its paper.
- **7 days left at their pace**: how long the goods will last if the rider goes on delivering as in the last days.
- **On leave**: you set this rider as away, under **Riders**. They keep the goods, but you cannot send them more.
- **Retired**: a rider who no longer rides for you, and whose goods or cash are not settled yet.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Agents**.
- **Phone:** the phone app does not have this page.
- **Chat:** you cannot open it in chat. The rider answers in their own chat, on WhatsApp or Telegram.

## Who can use it

Owners and admins. A person with the **Desk manager** role can use it too. Roles of your own are only on some plans.

Everybody else, sales people included, has no **Agents** in the menu. If they open its address, they read "You do not have access to this. An owner can give it to you, under Team."

What lost goods cost you shows only to people who may see the business's money. A desk manager sees how many were lost, not the naira.

It needs the **E-commerce** part, which an owner turns on in **Settings**, **What your business uses**. WhatsApp and Telegram may not be on yet for every business.

Before you start, you need a rider, and an item whose stock you count.

## How to

### Send stock to a rider

**On the web**

1. Open **Agents** and press **Send stock**.
2. Choose the **Rider**. A rider on leave is not in the list.
3. Under **What**, choose the item. The page says how many are on your shelf.
4. Type **How many**.
5. If a transport company carries it, fill in **Sent by (optional)** and **Waybill number (optional)**. Fill in both: with one empty, the rider's message has a gap.
6. Press **Send**.

**On the phone**

You cannot do this in the phone app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Sent. It is on the way until they say it arrived." The goods leave your shelf and show under **On the way**. Your total stock count does not change, because the goods are still yours. The rider gets a message in WhatsApp or Telegram: "Ada's Kitchen has sent you 12 × Jollof rice to hold and deliver from. Tap It arrived when it is all with you."

A rider who has not tapped their joining link gets no message. You then see "Sent. Musa Bello is on no chat app yet, so nothing was sent to them. Tell them yourself, and press It all arrived when it does."

**To undo it:** there is no button to cancel a sending. Press **It all arrived**, then **Take back** the same number from the rider. If you press **Not all came** and record 0, they are counted as lost.

### Say that the stock arrived (for the rider)

You are the rider, and a business sent you goods to keep. Count them before you tap.

**On the web**

There is no web page for a rider. You answer in your chat.

**On the phone**

You answer in WhatsApp or Telegram on your phone, as in the chat steps here.

**In chat**

1. Open the message from Taskiem that says what was sent to you.
2. If all of it is with you, tap **It arrived**.
3. If some is missing, tap **Not all came**. Then tell the business how many you have.

**What happens next:** after **It arrived**, you read "Thank you. 12 × Jollof rice are with you now." The business's orders for your area that need these goods can now come to you. After **Not all came**, you read "Thank you. Ada's Kitchen will check how many came." The business gets a notice, and writes down the number.

**To undo it:** you cannot take back **It arrived**. Call the business, and they correct it with a count. If you tapped **Not all came** and the rest came later, tap **It arrived** on the same message, as long as the business has not written a number yet.

### Say it arrived yourself

Use this when the rider told you by phone, or cannot answer in chat.

**On the web**

1. Open **Agents** and go to **On the way**.
2. Find the goods and press **It all arrived**.

**On the phone**

You cannot do this in the phone app.

**In chat**

Only the rider can answer in chat, with **It arrived**.

**What happens next:** you see "Arrived. It is with them now." The goods move from **On the way** to the rider's line. The rider is sent nothing.

**To undo it:** it cannot be put back on the way. If the number was wrong, press **Count** on the rider's line and type what they really have.

### Record that some did not arrive

What you say did not arrive comes off your stock as lost, and no button puts it back. Check with the rider and the transport company first.

**On the web**

1. Open **Agents** and go to **On the way**.
2. Press **Not all came**. If the rider said so already, the button is **Record how many came**.
3. In **How many arrived?**, type the number that came. Type 0 if none did.
4. Press **Record**. If some are missing, the page asks first, such as "Record 2 × Jollof rice as lost with Musa Bello? They are told, and it cannot be undone here."

**On the phone**

You cannot do this in the phone app.

**In chat**

The rider can tap **Not all came**. The number is written on the web, by you.

**What happens next:** you see how many were lost, such as "Recorded. 2 lost on the way." The rest are with the rider. Your stock count goes down by the 2. The rider is told how many were recorded as lost, and how many they hold now.

**To undo it:** you cannot. If the missing goods turn up later, bring them into your stock as goods that came in, then send them again.

### Count what a rider has

A count can only go down. If the rider has less than the page says, the rest is recorded as lost and comes off your stock.

**On the web**

1. Open **Agents** and find the rider under **Your riders**.
2. Beside the item, press **Count**.
3. Type **How many they have**. The page says how many will be recorded as lost.
4. Press **Record the count**. If some are missing, the page asks first.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Counted. 13 lost." or "Counted. Nothing is missing." The line shows the new number and what was lost. When some are lost, the rider is told how many, and how many they hold now. Taskiem takes no money from them for it. What they pay for lost goods is between you and them.

**To undo it:** you cannot count upwards. If the lost goods are found, bring them into your stock again and send them to the rider.

### Take stock back

Record this when the goods are in your hands. If the rider is leaving, do it first: a rider who still has your goods cannot be retired.

**On the web**

1. Open **Agents** and find the rider under **Your riders**.
2. Beside the item, press **Take back**.
3. Type **How many to take back**.
4. Press **Take back**.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Taken back." The goods are on your shelf again, and your total does not change. The rider is not told by Taskiem, so call them first.

**To undo it:** send the goods to the rider again.

### See how well a rider delivers

**On the web**

1. Open **Agents** and go to **Your riders**.
2. Read the lines under the rider's name:
   - "Delivered 9 of 11 (82%) · Refused 2 of 11 (18%)": their last 30 days.
   - "Delivers in 55m from taking it": the middle time, from accepting the order to handing it over.
   - "Most often not delivered": the reason they gave most.
   - "Stock lost in the last 30 days": how many were lost on the way, and how many were missing when you counted.

**On the phone**

The phone app does not show this.

**In chat**

The morning summary has a line about riders. It does not show each rider's stock.

**What happens next:** nothing changes, and the rider is not told that you looked.

**To undo it:** there is nothing to undo.

## Every setting

These are what you choose when you press **Send stock**. Each one is for that sending only.

### Rider

- **What it does:** says who gets the goods.
- **Choices:** any of your riders who is not on leave.
- **Starts as:** the first rider in the list. Check it.
- **When you change it:** the stock on the page and the message go to the rider you choose. After you press **Send**, it cannot be changed.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Agents**, **Send stock**.

### What, and How many

- **What it does:** says which goods go, and the number.
- **Choices:** an item you keep a stock count for, and a whole number from 1 up to what is on your shelf. One sending can be at most 1,000,000.
- **Starts as:** the first item in the list, and no number.
- **When you change it:** the page says how many of that item are on your shelf. After you press **Send**, neither can be changed.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Agents**, **Send stock**.

### Sent by, and Waybill number

- **What it does:** says who carries the goods, and the number on their paper, so the rider can ask for them at the park.
- **Choices:** up to 80 letters each. You may leave them empty.
- **Starts as:** empty.
- **When you change it:** the rider reads both in the message, and you see them under **On the way**. After you press **Send**, they cannot be changed.
- **Who can change it:** owners, admins and a desk manager.
- **Where:** web, **Agents**, **Send stock**.

## Messages it sends

| Message | Who gets it | When | Can it be turned off |
| --- | --- | --- | --- |
| "Ada's Kitchen has sent you 12 × Jollof rice to hold and deliver from", with **It arrived** and **Not all came** | The rider, on WhatsApp or Telegram, if they tapped their joining link | You press **Send** | No |
| "Not all the stock you sent arrived. Your rider says not all of 12 × Jollof rice came. Record how many arrived." | Owners, admins and desk managers, in the bell on the web, and in the chat each one linked | The rider taps **Not all came** | In chat, under **Notifications** |
| "2 × Jollof rice was recorded as lost from the stock with you. The record says you hold 10 now. If that is wrong, tell the business today." | The rider, on WhatsApp or Telegram | You record a loss, by a count or when some did not arrive | No |

Taking stock back, and a count that finds nothing missing, send nothing to anybody. The **Audit log** keeps each one.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **Agents** in the menu | The **E-commerce** part is off, or your role does not include it. | Ask an owner. |
| "An agent is one of your riders who holds your stock. Add a rider first, then send them stock from here." | You have no riders. | Press **Add a rider**. |
| "You count no stock yet. Start counting an item, then send some to a rider." | No item has a stock count. | Start counting on the **Stock** page. |
| The rider is not in the list | They are on leave, or you retired them. | Under **Riders**, take them off leave or add them again. |
| "You have 34 of Jollof rice on your shelf." or "you have 34 of Jollof rice on your shelf" | You typed more than you can send. The rest is with riders or on the way. | Send less, or take some back from another rider. |
| "How many is a whole number, 1 or more." | The number is empty, 0, or has a point. | Type a whole number. |
| "the carrier and the waybill number are 80 characters at most" | One of them is too long. | Shorten it. |
| The rider got no message | They have not tapped their joining link. | Send them their link again under **Riders**, and call them about these goods. |
| "how many arrived is from 0 to 12" | You typed more than you sent. | Type what came out of this sending. |
| "that sending was answered already" | Somebody recorded it before you, or the rider did. | Load the page again. Use **Count** if the number is wrong. |
| "That stock was answered already." (to the rider) | You, or the rider, said so before. | Nothing. Call the business if the number is wrong. |
| "That button no longer works." (to the rider) | The message is not for this number. | Call the business. |
| "your records say they hold 12, and a count cannot add to it. If you gave them more, record it with Send stock; if you counted wrong, count again" or "they hold 12" | A count or a taking back is for more than the rider has. | Type the real number. To give them more, press **Send stock**. |
| An order waits, and says "Musa Bello: free, holds some of the goods but not enough: send them stock" | The rider has some of the order's goods, but not all of it. | Send the rest and say it arrived. Then open the order and press **Offer to a free rider**: the order does not go by itself. The notice you got says this too. |
| "they still have your stock with them or on its way: 12 in all. Take it back, or count it, under Desk, Agents, then retire them" | You tried to retire a rider who has your goods. | Press **Take back**, or **Count** what is gone, then retire them. |
| A line says **Retired** | You retired this rider while your goods or cash were with them. | Press **Take back** and record the cash. The line then leaves the page. |

## What it does not do

- It does not move money. The rider's cash is under **Money** on the same page.
- It does not charge the rider for what was lost.
- It does not cancel a sending, count upwards, or bring lost goods back.
- It does not send to somebody who is not one of your riders.
- It is not in the phone app.
- An order that came from another tool, or from a file, does not lower what the rider holds. Count those goods after the delivery.

## Questions people ask

**Which orders go to an agent?**
Orders in the areas they cover, for goods they hold. If a rider in that area has all the goods, the order goes to that rider and not to one with none. If no rider there has any, the goods come from your shelf, and your riders are asked in turn.

**When does the rider's number go down?**
When they deliver an order. If the buyer refuses it, nothing goes down, because the goods are still with the rider.

**Does sending stock lower my stock count?**
No. The goods are still yours. Only a delivery or a loss lowers the count.

**Can two riders hold the same item?**
Yes. Each has a line of their own.

**Can the rider see how much they should have?**
Not on a page. They have the messages of what was sent.

**How do I know when a rider is about to finish the goods?**
The item says "7 days left at their pace", or "Runs out today at their pace". The morning summary also says what is running out.

**My rider has not joined on WhatsApp or Telegram. Can they hold stock?**
Yes. Press **It all arrived** for them after they call you. They must join before they can accept a delivery.

## Related

- Riders (`desk/riders`): adding a rider, their areas, leave and joining link.
- Cash with riders (`desk/cash-with-riders`): the money each rider owes you, on the same page.
- Giving orders to riders (`desk/giving-orders-to-riders`): how an order is offered, and choosing the rider yourself.
- For riders (`desk/for-riders`): everything a rider does in their chat.
- Running out (`stock/running-out`): being told before goods finish.
- Goods in and corrections (`stock/goods-in-and-corrections`): putting found goods back into your count.
- Profit (`desk/profit`): what each rider's deliveries made.
