---
id: team/what-each-role-may-do
title: What each role may do
area: team
also_called: [roles, permissions, access, what can a cashier do, what can my manager see, difference between admin and owner, shift manager, operator, builder, approver, auditor, viewer, gate, sales person, business role, which role should I give, "You do not have access to this", "Your role does not include this", why can't I see it, more than one role]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone, chat]
sources: [engine/access/access.go, api/auth.go, api/roles.go, api/server.go, api/desk.go, api/staff.go, api/chat_invites.go, web/src/App.tsx, web/src/lib/navGroups.ts, web/src/pages/Members.tsx, web/src/pages/Approvals.tsx, web/src/pages/Desk.tsx, api/chat_briefing.go, mobile/lib/main.dart, mobile/lib/chat/team_pages.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/orders_tab.dart, mobile/lib/screens/settings_more.dart, mobile/lib/school/school_clearance.dart, engine/lang/messages/en.json]
verified: bdc756d52
---

# What each role may do

## What it is

Every person in your business has a role, such as **Cashier** or **Admin**. The role decides what they see and what they can do, on the web, in the phone app and in chat. Taskiem comes with eleven roles. This page says what each one may do, so that you can choose the right one.

## When to use it

- You are adding somebody and do not know which role to give.
- You want to know if your cashier can see your money, or change your prices.
- Somebody says they cannot find a page, or reads "You do not have access to this."
- You want an accountant to look at everything and change nothing.
- You are staff, and you want to know what you can do.

## Words you will see

- **Role**: what a person is in the business. It carries what they may do.
- **built-in**: a role that comes with Taskiem. You cannot change it or delete it.
- **Business role**: a name you make up, such as **payroll_approver**. It only decides approvals that name it.
- **Approval**: something that waits for a yes or a no from the right person.
- **Workflow**: work that Taskiem does by itself, step by step.
- **Run**: one time that a workflow works.
- **Tables**: lists your business keeps, such as sales.

In some places roles show in small letters with a line, such as **shift_manager**. That is the same as **Shift manager**. **sales** is the sales person.

## Where to find it

- **Web, the list of roles:** in the menu, under Team, choose **Members & keys**. Go down to **Roles**. Each role shows how many people have it, and what it may do in short code words.
- **Web, your own role:** at the bottom of the menu, under your name.
- **Phone, your own role:** tap the **Chats** tab, then the three dots, then **Settings**. Your role is at the top, with the business's name. If you have more than one role, only the first shows.
- **Phone, a staff member's role:** tap the **Today** tab, then **Staff** under **Your team**. The role is under each name.
- **Chat:** there is no list of roles in chat.

## Who can use it

Everybody has a role. Only an **owner** and an **admin** can see the list of roles and give or take them. Anybody else who opens **Members & keys** by its address reads "You do not have access to this. An owner can give it to you, under Team."

A part of Taskiem that is turned off, such as Schools, shows to nobody, whatever their role. Only an owner turns parts on, under **What your business uses**.

## How to

### Choose the right role

Give the smallest role that lets the person do their work. You can add another later.

| The person | Give |
| --- | --- |
| Sells at the counter, counts stock, works the orders | **Cashier** |
| Runs the shop when you are away: also makes invoices, writes down money, gives tasks, writes to businesses you buy from | **Shift manager** |
| Runs almost everything for you, adds staff, sets prices, but does not pay people from the wallet | **Admin** |
| Works in the office: invoices, payments and school records, but not orders or stock | **Operator** |
| Only looks: a partner or a relative | **Viewer** |
| Only looks, and also checks who did what: an accountant | **Auditor** |
| Sets up automatic work and lists, and has no need of the money pages | **Builder** |
| Only says yes or no to approvals | **Approver** |
| In a school, stands at the gate | **Gate** |
| Calls buyers to confirm orders from your order forms | **Sales person** |
| Owns the business with you | **Owner** |

**On the web**

1. To add a person by mobile number, choose **Staff** under Team, then **Add staff**.
2. To add a person by email, choose **Members & keys** under Team, then **Invite someone**.
3. Choose the role there.

**On the phone**

1. Tap the **Today** tab, then **Staff** under **Your team**, then **Add staff**.
2. Choose the role under **What they do**.

**In chat**

1. Write the role at the end: `add Tunde 0803 123 4567 as cashier`. For the others, write `shift manager`, `admin`, `operator`, `viewer`, `auditor`, `builder`, `approver`, `gate`, `sales` or `owner`.

**What happens next:** the person joins with that role. An admin can give only roles that do no more than an admin does. So an admin cannot give **Owner**, **Approver** or **Gate**.

**To undo it:** take the role from them on **Members & keys**, on the web.

### See what a person's screen will show

Taskiem has no way to open the app as somebody else. This is what each role finds in the menu on the web, when the parts are on.

| Role | In the menu, besides Home, Chat, Tasks and Notifications |
| --- | --- |
| **Owner** | Everything |
| **Admin** | Everything except **Pay people**, **Payroll**, **Billing**, **Encryption keys** and **What your business uses** |
| **Shift manager** | Orders, Money, Invoices, Transactions, Bills, My pay, Activity, Tables, Pages, Templates, Dashboard, Payments |
| **Cashier** | Orders, Money, Invoices, Transactions, Bills, My pay, Tables, Pages, Templates, Payments |
| **Operator** | Money, Invoices, Transactions, Bills, My pay, Workflows, Forms, Activity, Tables, Dashboard and the pages for looking at automatic work; Desk; in a school, Schools |
| **Builder** | Things we have, My pay, Workflows, Forms, Activity, Tables, Dashboard and the pages for looking at automatic work |
| **Approver** | Approvals, My pay, Workflows, Forms, Activity, Dashboard and the pages for looking at automatic work |
| **Auditor** | As a viewer, with Audit log and Reports |
| **Viewer** | Money, Invoices, Transactions, Bills, My pay, Workflows, Forms, Activity, Tables, Dashboard and the pages for looking at automatic work; in a school, Schools |
| **Business role** and nothing else | Approvals, My pay, Pages, Templates |
| **Gate** | No menu. Only **Find the child** |
| **Sales person** | No menu. Only **Desk**, and **My pay** from there |

In chat, a gate keeper and a sales person can clock in and out, and see and finish their tasks. Taskiem tells them to use their own screen for the rest.

**On the web**

1. In the menu, under Team, choose **Members & keys**.
2. Go down to **Roles** to see what each role holds.

**On the phone**

The app has the same tabs for everybody in a shop: **Chats**, **Today**, **Wallet** and **Orders**. What is on them follows the role. For example, a builder's **Wallet** shows only the things you have, with "The money itself is for those who manage it." A builder's **Orders** tab says "No orders for you here". A gate worker and a sales person see only their one screen.

**In chat**

Taskiem answers only what the person's role allows. Else it says so, such as "Your role in Ada's Kitchen does not include this. Ask an owner or an admin."

**What happens next:** nothing changes when you look.

**To undo it:** there is nothing to undo.

### Find out why you cannot see or do something

**On the web**

1. Look under your name at the bottom of the menu. That is your role in the business that is open.
2. Check that the right business is open: its name is at the top of the menu. You can have a different role in each business.
3. Find your role under "What each role may do, one by one" on this page.
4. If you need more, ask an owner or an admin.

**On the phone**

1. Tap the **Chats** tab, then the three dots, then **Settings**. Your role and the business show at the top.
2. If you need more, ask an owner or an admin.

**In chat**

1. Send `switch` to see which business you are working in.
2. Ask an owner or an admin for the role you need.

**What happens next:** when you are given another role, refresh the page or open the app again. You do not lose the role you had.

**To undo it:** an owner or an admin takes the role back.

## Every setting

There is nothing to set on these roles: what each one may do is fixed. This part says what each holds. When a person has more than one role, they may do what any of them allows.

### What each role may do, one by one

- **What it does:** decides what a person sees and does.
- **Choices:** the roles in the table.
- **Starts as:** whoever makes the business is its **Owner**. **Invite someone** starts with **Viewer** ticked.
- **When you change it:** it works at once, on the web, the phone and in chat.
- **Who can change it:** an owner. An admin can give and take the roles that do no more than an admin does.
- **Where:** web: Members & keys. You can also choose a role in **Add staff** on the web and the phone, and in chat.

| Role | May | May not |
| --- | --- | --- |
| **Owner** | Do everything. The only role that has all of these: billing, paying people from the wallet, payroll, encryption keys, turning parts on, and adding or removing another owner | Leave the business with no owner |
| **Admin** | Run the shop, prices, orders, refunds, stock, suppliers, invoices and money; add and remove staff; make tasks; link with other businesses; publish automatic work; read the audit log; accept or decline shop orders on **Approvals** | Pay people from the wallet, see or approve payroll, change billing or encryption keys, turn parts on, touch an owner, decide other approvals |
| **Shift manager** | All a cashier does. Also make and send invoices, write down money in and out, sell on credit, match payments, give tasks, hand the shift over, write to linked businesses, ask in chat who is at work | Change prices, shop settings or staff; give money back; withdraw; order from suppliers |
| **Cashier** | Record sales, stock in and counts; add stock items; accept, decline and move orders on; see invoices, bills and all the money figures | Write down expenses, make invoices, sell on credit, change selling prices, give tasks |
| **Operator** | Make and send invoices, write down and match money, ask for a withdrawal, give tasks, write to linked businesses, start and stop automatic work. In a school: students, families, fees and results | Open shop orders, change stock or tables, change prices or staff |
| **Builder** | Make automatic work as a draft and start it; change stock, sales and tables | Publish automatic work, open the money pages, invoices or customers' orders, give tasks |
| **Approver** | Decide approvals that name **approver**, or that name nobody in particular; look at automatic work | See money, stock, orders or invoices |
| **Auditor** | See all a viewer sees, and the audit log and reports | Change anything |
| **Viewer** | See stock, tables, invoices, money and automatic work. In a school: students, families and fees | Change anything |
| **Gate** | Look up a child and see if they are cleared to come in | See any amount, or anything else in the app |
| **Sales person** | See the orders the desk gave them, call the buyer, and answer Confirmed, Not reached, Not now or Cancelled | See other people's orders, costs or profit |

Everybody, except on the gate and sales screens, can chat with Taskiem, do the tasks given to them, and see their own pay if your business pays through Payrolla. Everybody can clock in and out in chat.

### Business role

- **What it does:** gives a person a name that approvals can use. If an approval waits for **payroll_approver**, everybody with that role can decide it. It opens nothing else.
- **Choices:** any short name you type.
- **Starts as:** none.
- **When you change it:** at once. When you take it away, the person can no longer decide those approvals.
- **Who can change it:** an owner. An admin cannot give one, because it decides approvals.
- **Where:** web: Members & keys, **Invite someone**, **Business roles** or **A new business role**.

A person with a business role has **Approvals** in the menu on the web, on **Today** on the phone, and in chat by typing `approvals`.

## Messages it sends

Somebody given a role on **Members & keys** gets an email that names it, if email is on. Somebody added with **Add staff** gets an invitation on WhatsApp that names the role. Nothing is sent when a role is taken away.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Your role does not include that page or that button. Some buttons show to people who may not use them | Ask an owner or an admin for a role that includes it |
| "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." | The same, in chat | Ask an owner or an admin |
| "Your role in Ada's Kitchen can't change the stock. Ask an owner or an admin." | You tried to record a sale or stock in chat. An operator, an approver, an auditor and a viewer cannot | Ask for **Cashier** |
| "You cannot record money in Ada's Kitchen." | You typed an expense in chat. Only an owner, an admin, a shift manager and an operator can | Ask one of them to write it down |
| "You cannot see who owes Ada's Kitchen. Ask an owner or an admin." | You are a builder or an approver | Ask somebody who sees invoices |
| "Only those who run the business see who is in." | Only an owner, an admin, a shift manager and an operator can ask who is at work | Ask one of them |
| "You can't open Approvals in Ada's Kitchen. Ask the owner." | Only an owner, an approver and somebody with a business role can open approvals in chat | An admin opens **Approvals** on the web. Anybody else asks an owner |
| "You cannot start runs in Ada's Kitchen. An owner can give it to you, under Team." | You tried to start automatic work. An owner, an admin, a builder and an operator can | Ask one of them |
| "a business keeps at least one owner" | You tried to take **owner** from the only owner | Make somebody else an owner first |
| A page is missing from the menu for everybody | That part of Taskiem is off | An owner turns it on under **What your business uses** |
| You see everything of one business and little of another | You have a different role in each | Look at the business's name at the top of the menu |
| A cashier sees all the money figures | The Cashier role includes seeing invoices and money | No ready-made role sells and hides money. See "What it does not do" |

## What it does not do

- You cannot change what a built-in role may do. To make a different one, make a role of your own, on a plan that has it.
- No built-in role lets a person record sales and orders without seeing the money figures. A **Builder** has no money pages, but still sees the sales, cannot work orders, and can also make automatic work. On the Enterprise & Regulated plan you can make a role of your own that sells, works the orders and has no money pages.
- A role cannot be limited to certain hours or certain products. Orders can be limited to certain branches: see Places you sell from (`orders/places`).
- No ready-made role except **Owner** may pay people from the wallet.
- You cannot open Taskiem as somebody else to see what they see.
- The phone has no list of roles.

## Questions people ask

**What is the difference between an owner and an admin?** An admin runs the shop and the staff. An admin cannot pay people from the wallet, see payroll, change your Taskiem plan, turn parts on, or touch an owner.

**Can my cashier see how much money I make?** Yes. A cashier sees the money figures and the invoices of the whole business, but cannot change them.

**Can a cashier change prices?** No. Only an owner or an admin changes what a product sells for.

**Can a shift manager give a customer their money back?** No. An owner or an admin does it.

**Which role for my accountant?** **Auditor**, if they only look. They can also read the audit log. Give **Operator** if they must make invoices or match payments.

**I be cashier. Why I no fit write fuel money?** A cashier cannot write down expenses. Ask your shift manager, an operator, an admin or the owner.

**Can one person have two roles?** Yes. They may do what any of the roles allows.

**Can somebody be an owner here and a cashier in another business?** Yes. The role belongs to the business, not to the person.

**Can I have two owners?** Yes. Only an owner can make another owner.

**My daughter should only see the stock.** No ready-made role shows only stock. A **Viewer** sees the stock, but also the money and the invoices, and changes nothing.

## Related

- Members and roles (`team/members-and-roles`): give a role, or take it away.
- Add staff (`team/add-staff`): add a person with their mobile number.
- Make your own role (`team/make-your-own-role`): when no ready-made role fits.
- What staff may pay (`paying/what-staff-may-pay`): let somebody other than an owner pay people.
- What your business uses (`settings/what-your-business-uses`): turn parts of Taskiem on.
- Places you sell from (`orders/places`): keep staff to one branch's orders.
- Approvals (`building/approvals`): how to say yes or no to what waits.
- Audit log (`team/audit-log`): see who did what.
