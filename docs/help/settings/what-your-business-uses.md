---
id: settings/what-your-business-uses
title: What your business uses
area: settings
also_called: [turn parts on and off, areas, business areas, what you use, hide what I do not need, Orders is not turned on for your business, Schools is not on, turn on Schools, turn on E-commerce, order desk, my menu is missing something, too many things in the menu]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, builder, operator, cashier, approver, auditor, viewer]
who_can_change: [owner]
needs: []
on: [web]
sources: [web/src/pages/Areas.tsx, web/src/lib/areas.ts, web/src/App.tsx, web/src/pages/Schools.tsx, web/src/pages/Settings.tsx, api/areas.go, api/schools.go, api/start.go, api/money_sale.go, api/chat_actions.go, engine/areas/areas.go, engine/links/links.go, engine/storefront/store.go, engine/runtime/worker.go, mobile/lib/chat/orders_tab.dart, mobile/lib/chat/chats.dart, mobile/lib/chat/shop.dart]
verified: aa743961c
---

# What your business uses

## What it is

Taskiem has seven parts, such as **Stock** and **Schools**. This page turns each one on or off for your whole business.

A part that is off is hidden from everybody in the business. Nothing in it is deleted. Turn it on again and it is all back.

## When to use it

- Your menu has things you never use.
- A page says that a part "is not turned on for your business".
- You start something new, such as selling online, or running a school.
- You want an order desk for sales people who call buyers.

## Words you will see

- **Part**: one piece of Taskiem that can be on or off.
- **Needs**: a part that must be on for another to work. Taskiem looks after this for you.
- **Workflow**: a job Taskiem does by itself, step by step, such as taking a shop order.
- **Desk**: a page where sales people take turns to call buyers and confirm their orders.

## Where to find it

- **Web:** in the menu, open **Settings**, then **What your business uses**. If every part is off, it is called **What you use**.
- **Phone:** the app has no page for this. Open Taskiem in a browser.
- **Chat:** you cannot turn a part on or off in chat.

## Who can use it

**Only an owner** can turn a part on or off, and only an owner has this in the menu.

**Everybody else in the business** can see the list if they open it, but not change it. They read "Only an owner turns parts on or off."

It does not change what you pay. Every plan has all seven parts.

## How to

### Turn a part on

**On the web**

1. In the menu, open **Settings**, then **What your business uses**.
2. Turn on the switch beside the part.

For **Schools** and **E-commerce**, see their own steps on this page.

**What happens next:** the part is in the menu at once, for everybody whose role may use it. If it needs another part, that one comes on too, and Taskiem says so: "Orders turned on too, because Online shop needs it." What you had in the part before is there again.

**To undo it:** turn the switch off.

### Turn a part off

**Before you turn off Online shop or Orders, finish the orders that are open.** Your customers cannot order while the shop is off, and Taskiem does not tell them why.

**On the web**

1. In the menu, open **Settings**, then **What your business uses**.
2. Turn off the switch beside the part. If the switch does not move, another part needs it. The words under it say which, such as "Online shop needs it." Turn that one off first.
3. Read the question, such as "Turn off Stock?" Press **Turn off**, or **Keep it on**.
4. Sometimes you read "These workflows of yours use it, and will stop at that step:", with a list. If you agree, press **Turn off anyway**. The same line may show more than once in the list.

**What happens next:** the part goes from the menu for everybody. A page of it that somebody opens says "is not turned on for your business." Nobody gets a message. What was in it is kept.

**To undo it:** turn the switch on again.

### Turn on Schools

**On the web**

1. In the menu, open **Settings**, then **What your business uses**.
2. Beside **Schools**, press **Set up Schools**. It opens **Secrets & settings**.
3. Go down to the box called **Schools**.
4. If you want a role for the person who runs the fees office, leave **Also add a Bursar role** ticked. Making roles is only on the Enterprise & Regulated plan. On another plan Schools comes on without the role, and nothing says so.
5. Tick **Turn on Schools**.

**What happens next:** you read "Schools turned on". **Schools** is in the menu for people who may see the school's record. **Money and invoices** comes on too if it was off.

**To undo it:** untick **Turn on Schools**. Students, families and fees are kept.

### Turn on E-commerce, the order desk

**On the web**

1. In the menu, open **Settings**, then **What your business uses**.
2. Turn on the switch beside **E-commerce**. You read "Turn on E-commerce?"
3. Leave **Add a Desk manager role** ticked if you want a role for the person who gives orders out. This too is only on the Enterprise & Regulated plan. On another plan no role is made, and nothing says so.
4. Press **Turn on**, or **Not now**.

**What happens next:** **Desk**, **Agents** and **Profit** are in the menu. Online shop, Orders, Stock, and Money and invoices come on too. Your order forms stay as they are until you put one on the desk.

**To undo it:** turn the switch off. The other parts stay on.

## Every setting

Each part has the same six facts, except for what it holds. That is in the table after them.

### Each part, on or off

- **What it does:** shows or hides one part of Taskiem, for everybody in the business.
- **Choices:** on or off.
- **Starts as:** what you chose when you signed up, in the second table. If you chose nothing, all are on but Schools and E-commerce.
- **When you change it:** off hides it and keeps everything in it. On brings it all back.
- **Who can change it:** an owner only.
- **Where:** on the web only: Settings, What your business uses. Schools is changed in Settings, Secrets & settings.

| Part | What it holds | Needs | What stops while it is off |
| --- | --- | --- | --- |
| **Online shop** | Your shop page and its look, your other pages, bookings, riders and deliveries | Orders | Within a minute or two your public page shows no products and says "This shop is not taking orders at the moment." It opens again when you turn the part on, if turning it off is what closed it. |
| **Orders** | Orders from your shop, refunds and quotes, chats with customers, and orders to and from linked businesses | | Nobody can order from you. A customer who opens your chat link reads that you are "not taking chats in Taskiem right now." |
| **Stock** | What you have in stock, sales at the counter, your suppliers and price lists | | Sales do not take anything off your stock. If Linked businesses is on, you can still buy from linked suppliers. |
| **Money and invoices** | Invoices, money received, bills you owe, expenses and money reports | | You cannot make or see invoices. The weekly and daily money messages stop. Customers can still open an invoice you sent before. |
| **Linked businesses** | Finding, chatting with and buying from other businesses on Taskiem | | A linked business that writes to you is told "that business does not use Linked businesses on Taskiem". You stay linked. |
| **Schools** | Students, families, classes, terms and school fees | Money and invoices | The school's pages are hidden. |
| **E-commerce** | An order desk for sales people, delivery agents, and what each product made | Online shop, Orders, Stock, Money and invoices | The desk is hidden. |

| What you said your business does | Parts that start on |
| --- | --- |
| **I sell things** | Online shop, Orders, Stock, Money and invoices, Linked businesses |
| **I bill customers for a service** | Money and invoices, Linked businesses |
| **I deliver for businesses** | Orders, Linked businesses |
| **I run a school** | Schools, Money and invoices |

**These are always there, whatever is off:** Home, Chat, Tasks, Approvals, Staff, Members & keys, Pay people, workflows, forms, tables, saved things and settings.

## Messages it sends

None. Turning a part on or off tells nobody: not your staff, your customers or linked businesses. Tell your staff yourself if they use the part. **Audit log** keeps who did it.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "Orders is not turned on for your business.", or the name of another part | The part is off. | An owner presses **Turn it on** there, and turns on the switch. Others read "Ask an owner to turn it on." |
| "Stock is not turned on for this business. An owner turns it on in Settings." | The same, in the phone app. | An owner turns it on in a browser. |
| "Stock is not turned on for this business, so a sale cannot be recorded. Say it was a sale with no invoice instead." | Money came in, and you said it was a sale from your stock. | Choose a sale with no invoice, or turn on **Stock**. |
| "Schools needs Money and invoices: turn Schools off first, or keep Money and invoices on" | Another part needs the one you are turning off. | Turn that one off first. |
| "only an owner turns parts of Taskiem on or off" | You are not an owner. | Ask an owner. |
| "that business does not use Linked businesses on Taskiem" | The other business has that part off. | Call them. |
| "This part of Taskiem is not turned on for this business." | What you opened belongs to a part that is off. | Ask an owner to turn it on. |

**Something is gone from my menu.** An owner may have turned its part off. Or your role may not have it: other people still see it. Ask an owner.

**Chat says "Sorry, I did not understand that." to words that used to work.** Chat hides the words of a part that is off. For example, `stock rice` does nothing while **Stock** is off.

**I can't see "What your business uses".** Only an owner has it in the menu, and only on the web.

**A step of a workflow failed with "Orders is not turned on for this business. An owner turns it on in Settings."** The workflow needs a part that is off. Turn it on, or change the workflow.

## What it does not do

- It does not hide a part from one person only. A person's role does that.
- It does not delete anything, and does not make your plan cheaper.
- It does not tell customers when your shop will be back.
- It cannot be done in the phone app or in chat.

## Questions people ask

**Will I lose my stock count if I turn Stock off?** No. The items and counts are kept. Sales made while it is off are not taken off, so count the shelf when you turn it on again.

**I sell only at a counter. What do I need?** Stock, and Money and invoices. You can turn off Online shop, Orders, Linked businesses, Schools and E-commerce.

**I only want to close the shop for a week. Must I turn it off?** No. Use **Close for now** on **Storefront**. Your menu stays as it is.

**We are a school. Can we hide the shop?** Yes. In a school, turn off Online shop, Orders and Stock. Keep Schools, and Money and invoices.

**What if I turn everything off?** You still have chat, tasks, staff, forms, tables and workflows. The page is then called **What you use**, and you can turn a part on again there.

**Can a manager do this for me?** No, not even an admin. Only an owner.

## Related

- Get started (`settings/get-started`): choosing what your business does at the start.
- Set up your shop (`shop/set-up-your-shop`): closing your page for now.
- Turning Schools on (`schools/turning-schools-on`): the first steps for a school.
- Order desk (`desk/order-desk`): how the desk works.
- Members and roles (`team/members-and-roles`): what one person may see.
- Plans and limits (`settings/plans-and-limits`): which plan lets you make roles.
