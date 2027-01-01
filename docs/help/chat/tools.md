---
id: chat/tools
title: Tools
area: chat
also_called: [tools button, four small squares, grid button, slash commands, slash, chat tools, open tools, sell tool, shortcuts in chat, briefing, today's numbers, tables in chat, low stock filter]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, builder, operator, approver, auditor, viewer, cashier]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [web/src/pages/ChatTools.tsx, web/src/pages/ChatToolForms.tsx, web/src/pages/ChatComposer.tsx, web/src/pages/TaskiemChat.tsx, web/src/pages/Conversation.tsx, web/src/pages/TableViewer.tsx, web/src/pages/Settings.tsx, web/src/lib/tools.ts, web/src/lib/useChatTools.ts, mobile/lib/chat/tools.dart, mobile/lib/chat/tools_tray.dart, mobile/lib/chat/tools_panel.dart, mobile/lib/chat/tool_in_box.dart, mobile/lib/chat/tool_sheet.dart, mobile/lib/chat/table_tool.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/conversation.dart, mobile/lib/chat/composer.dart, mobile/lib/screens/settings_more.dart, api/chat_tools.go, api/chat_tool_requests.go, engine/access/access.go]
verified: 32c4c5d3b
---

# Tools

## What it is

Tools are small screens that open over a chat, so you can work without leaving it. **Sell** records a sale. **Stock** shows what is left. **Orders**, **Bills** and **Invoices** show what is waiting.

You open them with the button of four small squares beside the message box, or by typing `/` and the tool's name, such as `/stock`. Each person sees the tools for their role.

The tools show your real records. A sale you record in the Sell tool is the same sale as one recorded anywhere else in Taskiem.

## When to use it

- You are at the counter with the chat open and want to record a sale quickly.
- You want to check how many are left while you talk to a supplier.
- You want to see only what is low, or only invoices that are late.
- You want to see today's numbers again after you closed the card.

## Words you will see

- **Tools**: the panel or tray with every tool.
- **Open tools**, **Close tools**: the button of four small squares.
- **Recent**: on the web, the last two tools you opened.
- **Your tools** or **Yours**: tools and pages your own business made.
- **Ask Taskiem** (phone) or **What would you like to do?** (web): the topics' menu, in the same place.
- **Chat tools**: the switch in Settings that turns the tools on for the whole business.
- A small number or words on a tool, such as "5 low" or "1 new": how many things need a look.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem** or a business. Press the four small squares left of the message box.
- **Phone:** tap the **Chats** tab, then **Taskiem** or a business. Tap the four small squares beside the message box. Swipe sideways for more tools.
- **Chat:** on WhatsApp, Telegram or Slack, send `tools`. You get links that open them on the web.

## Who can use it

Everybody in the business, once **Chat tools** is on. An owner or an admin turns it on. It starts off for a new business.

While it is off there is no tools button and `/stock` opens no tool. If your business has made tools or pages of its own, the button is there for those alone.

Which tools you see depends on your role:

- A **cashier** sees Sell, Stock and Orders.
- A **shift manager** sees Handover, Sell, Stock, Orders and Bills.
- **Anybody else** sees every tool their role allows. Somebody who is a cashier and also has another role, such as operator, is one of these.

Besides these, everybody has Tasks, and the table under How to says who has Briefing, Customers, Clock in and Clock out.

In a chat with a customer there is no tools button of this kind. The button there is **Send a card**.

WhatsApp, Telegram and Slack may not be on yet for every business.

## How to

### Open a tool

| Tool | Type | What it does | Who sees it | More about it |
|---|---|---|---|---|
| **Sell** | `/sell` | Records a sale | Owners, admins, shift managers, cashiers, builders | Recording sales |
| **Handover** | `/handover` | Counts the cash and hands the shift over | Shift managers | Hand a shift over |
| **Availability** | `/availability` | Says if you can take deliveries now. Only for a business that delivers for others | Owners, admins | For riders |
| **Products** | `/products` | Your products. Add one, change one, hide one | Everybody except approvers, shift managers and cashiers | Products |
| **Services** | `/services` | Your services. Add or change one | Owners, admins | Services |
| **Stock** | `/stock` | What is left of each item. Add something to count | Everybody except approvers | Items you count |
| **Price lists** | `/price` | The price lists you share | Owners, admins | Price lists |
| **Orders** | `/orders` | Orders from linked businesses. Accept them and move them on | Owners, admins, shift managers, cashiers | Orders from linked businesses |
| **Tables** | `/tables` | Your business's lists, row by row | Everybody except approvers, shift managers and cashiers | Tables |
| **Your orders** | `/your` | What you ordered from suppliers | Everybody except approvers, shift managers and cashiers | Orders to suppliers |
| **Bills** | `/bills` | What you owe linked suppliers | Everybody except builders, approvers and cashiers | Bills from linked suppliers |
| **Invoices** | `/invoices` | What customers owe you. **New invoice** makes one | Owners, admins, operators, auditors, viewers | Sending an invoice |
| **Money** | `/money` | The latest money in and out. **Add cash or expense** | Owners, admins, operators, auditors, viewers | Money |
| **Briefing** | `/briefing` | Today's numbers again | Owners, admins, shift managers, operators | Cards that need you |
| **Tasks** | `/tasks` | Tasks for you, and those you gave | Everybody | Do and follow tasks |
| **Customers** | `/customers` | Your chat link, and an offer to customers | Owners, admins, shift managers, cashiers | Customer chats settings |
| **Clock in**, **Clock out** | `/clock` | Starts or ends your shift | Everybody except owners and admins | Clock in and out |
| **Add a tool** (phone only) | No word | Opens ready-made workflows, some of which are tools | Owners, admins, builders | Ready-made templates |

In a school, the phone also shows **Students**, **Record a payment**, **Debtors** and **Clearance** first, to people who may see the school.

**On the web**

1. In the chat, press the four small squares, **Open tools**.
2. Press the tool.
3. Or type `/` and the first letters of its name in the message box, such as `/st`. Only tools that match stay. Press Enter to go to the first one, then Enter again to open it.

**On the phone**

1. In the chat, tap the four small squares, **Open tools**. The tray takes the keyboard's place.
2. Swipe sideways to find the tool and tap it.
3. A tool with a list, such as **Stock**, sits in the message box first. Type to find a thing in it, or tap **See all** to open the tool. Tap the ✕ beside its name to put it away.
4. Or type `/` and the first letters of its name. The tools that match show over the box.

**In chat**

1. On WhatsApp, Telegram or Slack, send `tools`, or `/` and a name, such as `/stock`.
2. Tap the link. The tool opens on the web, where you must be signed in.

**What happens next:** the tool opens over the chat. Your chat stays where it is. The tools you opened last come first the next time: under **Recent** on the web, and at the front of the tray on the phone.

**To undo it:** close it with ✕, or press Esc on a computer. Opening a tool changes nothing.

### Search inside a tool

**On the web**

1. Open the tool, such as **Stock**.
2. Type in the box at its top, such as **Search stock**.

**On the phone**

1. Open the tool. With a list tool in the message box, just type what you look for.
2. To see the whole list, tap **See all** and type in the box at the top.

**In chat**

You can search inside a tool only in the app and on the web. For one item's count, send `stock rice`.

**What happens next:** the list gets shorter as you type. Things whose name fits come first, then things that fit in another way, such as the category. If nothing fits you see "Nothing matches".

**To undo it:** clear the search box.

### Show only what is low, new or owed

**On the web**

1. Open the tool.
2. Press one of the small buttons under the search box, such as **Low stock · 5**. The number says how many there are.

**On the phone**

1. Open the tool and tap **See all**.
2. Tap a small button under the search box.

**In chat**

You can do this only in the app and on the web. In chat, `stock` lists what is low.

The buttons are:

| Tool | Buttons |
|---|---|
| Products | **Low stock**, **Hidden**, and your categories |
| Stock | **Low stock** |
| Orders | **New** |
| Your orders | **Open**, **Quotes** |
| Bills | **To pay** |
| Invoices | **Owed**, **Overdue**, **Drafts** |
| Money | **In**, **Out**, **To match** |

**What happens next:** the list shows only those. A search looks only among them.

**To undo it:** press **All**.

### Change or add something in a tool

**On the web**

1. Open the tool and press a line to open its form.
2. To add a new one, press the button at the bottom, such as **Add product** or **New invoice**.
3. In a form, a line with a switch turns something on or off. For example, **Show on your storefront** in a product's form shows the product to customers or hides it.
4. Save.

**On the phone**

1. Open the tool and tap **See all**.
2. Tap a line, or the button at the bottom.
3. Fill in the form and save.

**In chat**

Send the words for it instead, such as `price parfait 2600`. See the page of the thing you are changing.

**What happens next:** it is saved for your whole business at once. From another business's chat you see "Saved. The change is in your Taskiem chat." The other business does not see it.

**To undo it:** open the line again and change it back. For things that cannot be changed back, such as a sale, see that thing's own page.

### Look in your tables, and add a row

The Tables tool shows the lists your business keeps. Some are kept by Taskiem, such as **Money log**, **Stock items** and **Stock movements**. You can look at these but not change them.

**On the web**

1. Open the chat with Taskiem and press the four small squares, then **Tables**. Or type `/tables`.
2. Press a table. Type in **Search** to find a row. Choose a column beside it to look only there. Press a column's name to sort by it.
3. Press a row to change it, then **Save**. To add one, press **Add a row**, fill it in and press **Add the row**.

**On the phone**

1. Tap the four small squares, then **Tables**, then the table.
2. Type to search. Tap **Search in** to choose a column and **Sort** to change the order.
3. Tap a row to change it. To add one, tap **Add a row**, fill it in and tap **Add the row**.

**In chat**

- Send `tables` to see their names.
- Send `find services party` to look in the Services table.
- Send `add to` and the table's name to add a row.

**What happens next:** the row is saved for your whole business. If the table is the one your shop sells from, customers see the change on your page. People who may only look, such as an auditor, see the rows but have no **Add a row**.

**To undo it:** open the row and change it back. On the phone you can also tap **Remove this row**. It asks first, and a removed row cannot be brought back. On the web, remove a row on the **Data tables** page, not in the tool.

### See today's numbers again

The card with yesterday's sales, what is owed and what is low goes away when you press **Got it**. This brings it back.

**On the web**

Open the chat with Taskiem, press the four small squares, then **Briefing**. Or type `briefing`.

**On the phone**

Open the chat with Taskiem, tap the four small squares, then **Briefing**. Or type `briefing`.

**In chat**

You can do this only in the app and on the web.

**What happens next:** the card shows at the bottom of the chat with the numbers as they are now. If it cannot be read, the phone says "The briefing didn't load. Try again."

**To undo it:** press **Got it** on the card.

### Use tools in a chat with a business

**On the web**

1. Open the chat with the business and press the four small squares.
2. Choose a tool.

**On the phone**

1. Open the chat with the business and tap the four small squares.
2. Choose **Buying** for what you get from them, **Selling** for what they get from you, or **Ask Taskiem**. The line over the tools says what is owed. Tap it to see the statement.

**In chat**

You can do this only in the app and on the web.

**What happens next:** you see only what is between the two of you: **Their shop**, **Book** if they offer services, **Orders**, **Your orders**, **Bills**, **Invoices** and **Price lists**. **Make an offer**, **Invoice them** and **Statement** are there too, if your role allows. The page Chatting with a linked business explains these.

**To undo it:** close the tool with ✕. For an order or an invoice you sent, see its own page.

## Every setting

### Chat tools

- **What it does:** turns the tools button on in chats, for everybody in the business. It also lets a message that names a linked business go straight to that business. Write `@Taskiem` to ask Taskiem instead.
- **Choices:** on or off. The switch is called **Name a business to message it**.
- **Starts as:** off for a new business. A delivery business starts with it on.
- **When you change it:** the button shows or goes for everybody the next time they open the chat. Nothing you recorded is lost.
- **Who can change it:** owners and admins.
- **Where:** on the web, **Settings**, **Secrets & settings**, under **Chat tools**. On the phone, **Chats**, the three dots, **Settings**, **For everyone here**, **Chat tools**. Not in chat.

## Messages it sends

Opening a tool, searching in it or choosing what it shows sends nothing to anybody. What you do inside a tool may message a customer or a business, as it would from its own page: a new invoice is sent to the customer, and an accepted order is told to the business that ordered.

A change you make in a tool shows as a line in your chat with Taskiem. Only your side sees it.

## If something goes wrong

| What you see | Why | What to do |
|---|---|---|
| There is no button of four small squares | Chat tools is off. | Ask an owner or an admin to turn it on in **Settings**. Under **Chat tools**, the switch is called **Name a business to message it**. |
| A tool you need is missing | Your role does not include it. | Ask an owner to change your role. |
| "No tool called “sale”. Enter sends it as a message." | No tool's name starts like that. | Try the name on the tool, such as `/sell`. |
| "Could not load" on a tool | The connection dropped, or an owner turned off that part of Taskiem, such as Stock. | Try again. If it stays, ask an owner to look in **What your business uses** in Settings. |
| "Your stock could not be loaded" | The connection dropped. | Press **Try again**. |
| "Nothing matches" | No thing in the list fits your words, or the button you chose hides it. | Press **All** and try fewer letters. |
| "This table is kept by Taskiem: rows are added by Taskiem and cannot be changed or deleted. Corrections are new rows." | You tried to change a table that Taskiem keeps, such as Stock items. | Change the thing where it belongs: a count in Stock, money in Money. |
| A tool opens but has no button to add or save | Your role may look but not change. | Ask an owner or an admin. |
| "An owner or an admin changes what things sell for." | You opened a product and your role may not change its price. | Ask an owner or an admin. |
| On WhatsApp the tool did not open, only a link came | Tools open on the web, not inside WhatsApp. | Tap the link and sign in. |
| `/handover` answers with a link, or says it is not something you can do here | You sent the word in place of pressing **Handover**, or your role may not hand over. | Open the link, or ask the shift manager. |

## What it does not do

- Tools do not open inside WhatsApp, Telegram or Slack. You get a link.
- You cannot hide a tool or change the order of the tools.
- The Tables tool does not make a new table or a new column. Do that on the web, on the **Data tables** page.
- The tools are not in a chat with a customer. There you press **Send a card**.
- The Money tool shows the latest lines, not everything. Press **Open money** for the rest.

## Questions people ask

**Can a cashier see how much money we made in the tools?** No. A cashier has Sell, Stock and Orders, not Money, Invoices or Briefing.

**Is it safe to press a tool to see what it is?** Yes. Opening one changes nothing.

**Does the business I am chatting with see the tools I open?** No. Only what you send them, such as an order or an invoice.

**Must I type the whole name after `/`?** No. The first letters are enough: `/st` finds Stock. Capital letters make no difference.

**What if I type `/` and a word that is no tool?** Pressing Enter sends it to Taskiem as a message.

**Can we add our own tool?** Yes. An owner, an admin or a builder can make one from a workflow. See Your own tools.

**Where do the tools I made show?** On the web under **Your tools**, after Taskiem's own. On the phone under **Yours**.

## Related

- Menus (`chat/menus`): the topics and buttons in the chat with Taskiem.
- Your own tools (`chat/your-own-tools`): make a tool for your business.
- Cards that need you (`chat/cards-that-need-you`): the briefing and other cards.
- Words that work (`chat/words-that-work`): short words to type in chat.
- Chatting with a linked business (`linked/chatting-with-a-business`): Their shop, offers, invoices and statements in a chat.
- Chatting with customers (`orders/chatting-with-customers`): the button for a customer's chat.
- Recording sales (`stock/recording-sales`): the Sell tool in full.
- Items you count (`stock/items`), Orders to suppliers (`stock/orders-to-suppliers`) and Price lists (`stock/price-lists`): those tools in full.
- Products (`shop/products`) and Services (`shop/services`): those tools in full.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): the Orders tool in full.
- Bills from linked suppliers (`paying/supplier-bills`), Sending an invoice (`invoices/send-an-invoice`) and Money (`money/money`): those tools in full.
- Hand a shift over (`team/hand-a-shift-over`), Clock in and out (`team/clock-in-and-out`) and Do and follow tasks (`team/do-and-follow-tasks`): for staff.
- Customer chats settings (`orders/customer-chats`): the Customers tool in full.
- Tables (`building/tables`) and Rows of a table (`building/table-rows`): make tables and work with rows.
- Ready-made templates (`building/templates`): what Add a tool opens.
- For riders (`desk/for-riders`): the Availability tool.
