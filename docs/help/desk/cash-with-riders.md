---
id: desk/cash-with-riders
title: Cash with riders
area: desk
also_called: [rider owes me, dispatch cash, cash on delivery, COD, pay on delivery money, rider has my money, rider is holding my cash, record cash from rider, rider sent me transfer, remittance, rider statement, rider account, how much is with my riders, keep delivery fee]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [ecommerce, storefront]
on: [web, phone, chat]
sources: [web/src/pages/DeskAgents.tsx, web/src/lib/agents.ts, web/src/pages/Dispatch.tsx, mobile/lib/chat/riders_page.dart, api/desk_agents.go, api/dispatch.go, api/server.go, engine/dispatch/cash.go, engine/dispatch/door.go, engine/dispatch/statement.go, engine/dispatch/dispatch.go, engine/leaks/leaks.go, engine/lang/messages/en.json, engine/access/access.go]
verified: bdc756d52
---

# Cash with riders

## What it is

When a customer pays a rider cash at the door, that money is yours but it is in the rider's hand. Taskiem counts it, order by order, until the rider gives it to you.

You see how much is still with each rider and how long they have held it. You record it when it comes back.

Example: Musa collects ₦11,000 for one order and ₦10,500 for another. He owes you ₦21,500. He brings ₦11,000, you record it, and he owes ₦10,500.

## When to use it

- Your riders collect cash, and you want to know who has it.
- A rider brings you cash or sends a transfer.
- A rider has held your money too long.
- You and a rider do not agree on what is left.

## Words you will see

- **Back today**: cash handed in and transfers counted today.
- **Still with riders**: all the cash you are waiting for.
- **Owes you**: what one rider still has.
- **Held past your 2 days**: the rider has held cash longer than you allow.
- **Set against their pay**: fees you owed the rider, taken off the cash they held.
- **Kept as their fees**: delivery fees the rider kept from the cash, because you allowed it.
- **Sent back**: cash and transfers you got from the rider.
- **Agents**: the page for riders who hold your stock. The cash of all your riders is there too.

## Where to find it

- **Web:** in the menu, under **E-commerce**, choose **Agents**. Look at **Cash with riders**. For one rider, press **Money** beside the name.
- **Web, without E-commerce:** choose **Storefront**, **Riders**, then **Pay riders**. Look at **Cash riders owe**.
- **Phone:** in your chat with Taskiem, tap **Deliveries** in the morning summary, then **Pay riders**. Look at **Cash they owe you**. The phone app has no **Agents** page.
- **Chat:** you cannot open it in chat. With E-commerce, the morning summary on WhatsApp or Telegram has a line about riders.

## Who can use it

- **Owners and admins** see and change everything here.
- **Shift managers and cashiers** see "You do not have access to this. An owner can give it to you, under Team."
- **Sales people** see only the order desk.
- **Riders** cannot open it. You can send a rider their own statement.

The **Agents** page needs the **E-commerce** part. **Pay riders** needs only the **Online shop** part. WhatsApp and Telegram may not be on yet for every business.

## How to

### See who has your cash

**On the web**

1. Choose **Agents** under **E-commerce**.
2. Under **Cash with riders**, read **Back today** and **Still with riders**.
3. Under each rider, read what they owe and for how long, such as "₦6,500 under a day · ₦13,000 for 1 to 3 days".

**On the phone**

1. Open **Pay riders** and read **Cash they owe you**: the amount, the number of deliveries, and since when.

**In chat**

You cannot ask for this in chat. Use the web or the phone app.

**What happens next:** nothing changes, and no rider is told.

**To undo it:** there is nothing to undo.

### Record cash a rider gave you

Count the money first. This cannot be undone.

**On the web**

1. On **Agents**, press **Money** beside the rider.
2. Type the amount in **Cash they handed in (₦)**.
3. Press **Record cash**. It asks "Record that Musa Bello handed in ₦11,000 in cash? It cannot be undone here." Agree if it is right.

You can also do it on **Pay riders**: press **Record cash handed in**, check the amount, and press **Record it**. It asks once more.

**On the phone**

1. Open **Pay riders** and tap **Handed in** under the rider.
2. Check the amount. It starts with all they owe.
3. Tap **Record it**.

**In chat**

You cannot do this in chat. Use the web or the phone app.

**What happens next:** the rider owes less, starting with the oldest order. The rider is not told. The cash shows on your Money page too, but **Money in** does not go up: it was counted when the rider took it.

**To undo it:** you cannot. Check the amount before you press.

### Count a transfer a rider sent you

If the rider writes the order number in the transfer, such as "cash for TK-A1B2C3", Taskiem counts it by itself, in a minute or so. You do this only when they did not.

**On the web**

1. On **Agents**, press **Money** beside the rider.
2. Under **Did they send one of these?**, look for their transfer. **Just what they owe** shows when the amount is the same.
3. Be sure it is from this rider and not from a customer. Then press **Count this transfer**, and agree when it asks.

**On the phone**

You cannot do this on the phone app. Use the web.

**In chat**

You cannot do this in chat. Use the web.

**What happens next:** it clears the orders it covers, oldest first. The rider is not told.

**To undo it:** you cannot.

If the transfer is not in the list, it is older than 14 days, more than the rider owes, already counted for something, or not in your Taskiem records.

### See one rider's money

**On the web**

1. On **Agents**, press **Money** beside the rider.
2. Choose the **Period**: **Last 7 days**, **Last 30 days** or **Last 90 days**.
3. Read what they delivered, the cash collected, what they sent back, and what they still owe.

**On the phone**

You cannot see this statement on the phone app. **Pay riders** shows only what each rider owes now.

**In chat**

You cannot see it in chat.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

### Send a rider their statement

**On the web**

1. On **Agents**, press **Money** beside the rider and choose the **Period**.
2. Press **Send to their chat**. It sends at once.

**On the phone**

You cannot do this on the phone app. Use the web.

**In chat**

You cannot do this in chat. Use the web.

**What happens next:** the rider gets, for example: "Your last 30 days: Delivered 3. Cash you collected: ₦21,500. Sent back: ₦15,500. Still to send back: ₦3,000. Orders: 1."

**To undo it:** a message that went cannot be taken back.

### Let a rider keep their fee from the cash

**On the web**

1. On **Agents**, press **Money** beside the rider.
2. Tick **Keeps their delivery fee from the cash**. It saves at once.

**On the phone**

You cannot do this on the phone app. Use the web.

**In chat**

You cannot do this in chat. Use the web.

**What happens next:** from the next cash delivery, the rider owes you the cash less their fee, and you do not pay that fee again. For ₦10,500 collected and a fee of ₦1,000, they owe ₦9,500. The rider is not told, so tell them.

**To undo it:** take the tick off. Deliveries already made stay as they were.

## Every setting

### Days a rider may hold cash

- **What it does:** says after how many days owners are told about cash still with a rider.
- **Choices:** 1 to 30 days.
- **Starts as:** 2 days.
- **When you change it:** it counts at once, for cash riders already hold too.
- **Who can change it:** owners and admins.
- **Where:** web, **Agents**, **Cash with riders**, **Change when you are told**. Type the days and press **Save**.

### Keeps their delivery fee from the cash

- **What it does:** lets one rider keep their fee and send back the rest.
- **Choices:** on or off, for each rider.
- **Starts as:** off. The rider sends back all the cash, and you pay the fee.
- **When you change it:** it counts for deliveries after that.
- **Who can change it:** owners and admins.
- **Where:** web, **Agents**, **Money** beside the rider.

## Messages it sends

| Who gets it | When | What it says | Where |
|---|---|---|---|
| Owners | A rider holds cash longer than your days | "Musa Bello has held ₦9,500 of your cash for 4 days", and to ask for it | The bell on the web, and WhatsApp or Telegram if you have that on |
| Owners | A rider owes more than your limit, ₦20,000 to start | A leak called **Cash a rider owes** | **Leaks**, under **Money** |
| Owners with E-commerce | In the morning summary | How riders did, cash they still hold, and who has held it too long | WhatsApp or Telegram |
| The rider | You press **Send to their chat** | Their deliveries, cash and what is left | Their WhatsApp or Telegram |

You are told once each time a rider passes your days, not every day. The phone app has no bell.

Riders are not told by themselves that they owe you.

## If something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "That is more than they owe (₦18,500)." | The amount is too big. | Type what they owe or less. |
| "They owe ₦18,500, less than that." | The same, on **Pay riders**. | Type what they owe or less. |
| "Enter the amount, like 6500." | The box is empty or has letters. | Type only the number. |
| "that money is counted for something else already" | The transfer was used for an order, an invoice or a sale. | Check where it was counted. |
| "Enter a whole number of days, 1 to 30." | The number of days is not allowed. | Type 1 to 30. |
| "Bala Yusuf is on no chat app yet, so nothing was sent." | The rider has not opened their link. | Send the link again from **Riders**. |
| A rider paid you but still owes | You did not record it. | Record the cash, or count the transfer. |
| A rider owes less than you expect | Their fees were taken off, or they keep their fee. | Press **Money** and read **Set against their pay** and **Kept as their fees**. |
| You do not see **Agents** | **E-commerce** is off, or you are not an owner or admin. | Use **Pay riders**, or ask an owner. |

## What it does not do

- It does not take money from a rider.
- It does not know about cash until the rider taps **Cash received** or says it in a voice note.
- It does not count money the customer paid by transfer. That came to you directly.
- It does not take back cash you recorded by mistake.

## Questions people ask

**How long can a rider hold my cash before I am told?**
2 days, unless you change it.

**Can I pay a rider's fee from the cash they hold?**
Yes. When you pay riders with weekly pay or **Pay riders now**, Taskiem takes off what they hold. Or let the rider keep their fee.

**The rider brought only part of the money. What do I do?**
Record what they brought. The rest stays as owed, on the newest orders.

**Can I stop giving orders to a rider who owes me?**
Taskiem does not stop it by itself. Put the rider **On leave** on the **Riders** page.

**Will the customer see any of this?**
No.

## Related

- Paying riders (`desk/paying-riders`): pay fees, less the cash they hold.
- Agents (`desk/agents`): riders who hold your stock.
- Riders (`desk/riders`): put a rider on leave or send the link again.
- For riders (`desk/for-riders`): how a rider says the customer paid cash.
- Leaks (`money/leaks`): change how much cash a rider may owe. **How orders are offered**, under **Deliveries**, has the same limit.
- Money (`money/money`): your money in and out.
