---
id: team/make-your-own-role
title: Make your own role
area: team
also_called: [custom role, custom roles, new role, create a role, own role, change permissions, permissions list, edit a role, delete a role, limit what staff can do, role for bursar, role for someone who pays, "does not include custom roles", "is a built-in role", "unknown permission", "a role needs at least one permission"]
for: [owner]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [the Enterprise & Regulated plan]
on: [web]
sources: [web/src/pages/Members.tsx, web/src/pages/Staff.tsx, web/src/pages/Areas.tsx, web/src/pages/Schools.tsx, mobile/lib/chat/team_pages.dart, api/roles.go, api/server.go, api/auth.go, api/schools.go, api/schools_results.go, api/desk.go, api/chat_invites.go, engine/access/access.go, engine/billing/plans.go, engine/billing/change.go, deploy/plans.yaml]
verified: 96f1c2666
---

# Make your own role

## What it is

When none of the roles that come with Taskiem fits a person's work, you can make your own. You give it a name and tick what it may do. Then you give it to people like any other role. You make roles on the web only, and only on the **Enterprise & Regulated** plan.

## When to use it

- You want somebody to pay riders for you, up to a limit you set.
- You want somebody to pack and send orders, and not see your money pages.
- You run a school and want a role for the fees office.
- You want a manager who may change the shop page but not the staff.
- You made a role before, and it allows too much or too little.

## Words you will see

- **Role**: what a person may do in your business.
- **Permission**: one thing a role may do. The list of roles says each one in words. Each also has a short code word, such as **order.handle**: this page says what each one means.
- **built-in**: a role that comes with Taskiem, such as **cashier**. It cannot be changed or deleted.
- **Custom roles**: the name for your own roles on the plans page.
- **Business role**: only a name that approvals can wait for. It has no permissions.

## Where to find it

- **Web:** in the menu, under Team, choose **Members & keys**. Go down to **Roles**. Press **New role**.
- **Phone:** you cannot make or change a role in the app. When you add staff there, you can choose a role you made.
- **Chat:** you cannot make or change a role in chat. You can add somebody with one, such as `add Ify 0803 123 4567 as payer`.

## Who can use it

An **owner** and an **admin** can make, change and delete roles. So can somebody with a role of your own that may manage roles and members.

- You can put in a role only what you may do yourself. For an admin, the other boxes are grey. So only an owner makes a role that pays people, sees payroll or decides approvals.
- Your plan must have it. On Starter Trader and Growing Business there is no **New role**: the page says "Your plan does not include roles of your own. An owner can move to one that does, under Billing." The free trial is Growing Business. Plans may not be on yet for every business.
- Anybody else who opens **Members & keys** reads "You do not have access to this. An owner can give it to you, under Team."

## How to

### Make a role

**On the web**

1. In the menu, under Team, choose **Members & keys**.
2. Go down to **Roles** and press **New role**.
3. Type a **Name** in small letters, with a line in place of a space, such as `order_packer`.
4. Type a **Description**, such as "Packs and sends orders". It shows in the list.
5. Under **Permissions**, tick what the role may do. Each line says what it allows, with its code word after it. The table on this page lists them too.
6. Press **Save**. It is grey until there is a name and at least one tick.

**What happens next:** the page says "Role saved". The role shows in the list with "0 members". Nobody has it until you give it.

**To undo it:** delete the role.

### Give your role to somebody

**On the web**

1. For a person who is already in the business: on **Members & keys**, press **Invite someone**. Type the email that shows under their name, untick **Viewer**, tick your role, and press **Send the invitation**. They keep the roles they had.
2. For a new person with a mobile number: in the menu, choose **Staff**, then **Add staff**, and choose your role under **What they do**.

**What happens next:** they may do what the role allows, at once. If they also have another role, they may do what either allows. To hold them to the new role, take the old one away with the × beside it.

**To undo it:** press the × on the role beside their name.

### Change a role

It changes for everybody who holds it, at once.

**On the web**

1. In the menu, under Team, choose **Members & keys**. Go down to **Roles**.
2. Press **Edit** beside the role.
3. Change the **Description** or the ticks. The name cannot be changed.
4. Press **Save**.

**What happens next:** the page says "Role saved". Nobody is told. People who hold the role see the change when they refresh the page.

**To undo it:** edit it again. The old ticks are kept in the audit log.

### Delete a role

Take it from everybody first. **Delete** is grey while somebody holds the role.

**On the web**

1. On **Members & keys**, press the × on the role beside each person who has it. Give them another role first, or they leave the business.
2. Go down to **Roles** and press **Delete** beside the role.
3. The page asks, such as "Delete payer?" Agree.

**What happens next:** the page says "Role deleted".

**To undo it:** it cannot be brought back. Make it again.

### Use a role that Taskiem offers to make

Taskiem makes some roles for you when you turn on a part. The Bursar and the Desk manager are made only on the Enterprise & Regulated plan. The three roles for school results are made on every plan, but on a smaller plan you cannot edit them.

**On the web**

1. When you turn on **Schools** in **Settings**, leave **Also add a Bursar role** ticked.
2. When you turn on **E-commerce** in **What your business uses**, leave **Add a Desk manager role** ticked.
3. In a school, the first time you save the set-up of **Results**, Taskiem adds **exam_officer**, **head_teacher** and **teacher** by itself.

| Role | What it may do |
| --- | --- |
| **bursar** | Students, families, classes, terms and invoices |
| **desk_manager** | Every order on the desk, and giving them out |
| **exam_officer** | Set up results and bring in scores for every class |
| **head_teacher** | Check, approve and publish results |
| **teacher** | Only the classes and subjects given to them. No fees or money |

**What happens next:** the role shows under **Roles**. Give it to somebody. The other two, and any role you made, need the Enterprise & Regulated plan: if you move to a smaller plan, Taskiem asks you to "delete the custom roles" first.

**To undo it:** delete the role.

## Every setting

### Name

- **What it does:** says what the role is called.
- **Choices:** 2 to 48 small letters, numbers or lines (_), starting with a letter. No spaces and no capital letters. Not the name of a built-in role.
- **Starts as:** empty.
- **When you change it:** you cannot change it after you save. Make a new role and move people to it.
- **Who can change it:** an owner or an admin.
- **Where:** web: Members & keys, **New role**.

### Description

- **What it does:** reminds you what the role is for.
- **Choices:** any words, or nothing.
- **Starts as:** empty.
- **When you change it:** the list shows it at once. It changes nothing a person may do.
- **Who can change it:** an owner or an admin.
- **Where:** web: Members & keys, **New role** or **Edit**.

### Permissions

- **What it does:** says what people with the role may do.
- **Choices:** the code words in the tables below. At least one.
- **Starts as:** nothing ticked.
- **When you change it:** at once, for everybody who holds the role.
- **Who can change it:** an owner or an admin, and only for what they may do themselves.
- **Where:** web: Members & keys, **New role** or **Edit**.

**Selling, orders and money**

| Code word | What it allows |
| --- | --- |
| **table.read** | See stock, sales and lists |
| **table.edit** | Record stock, counts and sales, and change lists |
| **order.handle** | See the shop's orders, accept or decline, move them on, give them to riders |
| **storefront.manage** | Change the shop page, prices, order settings and forms; give refunds |
| **invoice.read** | See invoices and the money figures |
| **invoice.manage** | Make and send invoices, write down money, give tasks |
| **money.pay** | Pay people from the wallet, up to the limit an owner sets |
| **saved.manage** | Add, change and remove the business's saved accounts and other saved things |
| **chat.trade** | Write to linked businesses |
| **link.manage** | Link with other businesses, accept, block and end links |

**People and settings**

| Code word | What it allows |
| --- | --- |
| **member.manage** | Add and remove people, give roles, make API keys (long passwords for other programs) |
| **role.manage** | Make and change roles |
| **audit.read** | Read the audit log and reports |
| **billing.manage** | Change or cancel your Taskiem plan and pay for it |
| **payroll.read** | See the payroll, with what each person earns |
| **payroll.prepare** | Prepare payroll |
| **payroll.approve** | Approve and pay the payroll |
| **pii.reveal** | See a private detail that is hidden. Each look is recorded |
| **pii.erase** | Erase a person's details |
| **page.edit** | Make and change your business's own pages, as drafts |
| **page.publish** | Show those pages to people |

**In a school**

| Code word | What it allows |
| --- | --- |
| **school.read** | See students, families, classes, fees, payments and who owes |
| **school.manage** | Add and change them |
| **school.approve** | Approve big cash payments and discounts, payment plans, and letting a child in who has not paid |
| **school.gate** | See only the gate screen |
| **school.results.manage** | Set up results and bring in scores |
| **school.results.approve** | Check, approve and publish results |

**In E-commerce**

| Code word | What it allows |
| --- | --- |
| **desk.work** | Answer the orders the desk gave them |
| **desk.manage** | See every order on the desk and give them out |

**Automatic work.** A workflow is work Taskiem does by itself. A run is one time it works.

| Code word | What it allows |
| --- | --- |
| **workflow.read**, **workflow.edit**, **workflow.publish** | See workflows, change drafts, put them to work |
| **run.read**, **run.start**, **run.cancel**, **run.resolve** | See runs, start them, stop them, settle a step that is in doubt |
| **approval.decide** | Say yes or no to approvals that name this role |
| **policy.manage** | Change the rules for approvals |
| **alert.manage** | Change who is warned when something fails |
| **connection.manage**, **connector.manage** | Connect other services, and add your own |
| **secret.manage** | Manage saved passwords and values that workflows use |
| **git.manage**, **scim.provision**, **key.manage**, **partner.read**, **partner.manage** | Technical parts for a developer: program files, a company's staff list, encryption keys, and businesses you manage for others |

## Messages it sends

None. Nobody is told when you make, change, give or delete a role. The audit log keeps each change.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **New role**, and "Your plan does not include roles of your own." Or, when you save a change, "the Growing Business plan does not include custom roles; upgrade on the Billing page" | Your plan has no roles of your own | An owner can move to Enterprise & Regulated on **Billing**, or give a built-in role |
| "Please match the requested format." or the like, on **Name** | The name has a space, a capital letter, or is one letter long | Use small letters and lines, such as `order_packer` |
| "there is a role called payer already: change that one, or choose another name" | You have a role with that name | Press **Edit** beside that role, or choose another name |
| "cashier is a built-in role" | You used the name of a role that comes with Taskiem | Choose another name |
| **Save** is grey | There is no name, or nothing is ticked | Fill in both |
| Some boxes are grey | You do not have that permission | Ask an owner to make the role |
| "you cannot make a role that can do what you may not:" and what it can do | You tried to make or change a role that does more than you may | Ask an owner |
| "you cannot give or take away the role payer: it can do what you may not:" and what it can do | You tried to give or take a role that does more than you may | Ask an owner |
| **Delete** is grey, or "1 member(s) hold payer; take it from them first" | Somebody still has the role | Take it from them first |
| "the Growing Business plan is smaller than what this tenant uses: delete the custom roles (the plan has no custom roles)" | You chose a plan that has no roles of your own, and some are in your list. The three school results roles do not count | Give the people who hold them a built-in role first, take these roles from them, delete the roles under **Roles**, and choose the plan again |
| The person still sees too much | They have another role too | Take the other role away |

## What it does not do

- You cannot change a built-in role, or copy one. Look at its code words in the list, and tick the same ones.
- A role cannot be for some products, some customers or some hours only.
- You cannot make or change roles on the phone or in chat.
- You cannot rename a role.

## Questions people ask

**How do I let my manager pay people?** On the web, an owner makes a role with **money.pay**, gives it to the manager, and sets its limit under **Pay people**, **What staff may pay**.

**Can I make a role that works orders but does not see my money?** Yes. Tick only **order.handle**. The person sees **Orders** in the menu, and no **Invoices** or **Transactions**.

**Can I make a role that sells but does not see my money figures?** Yes. Tick **table.read**, **table.edit** and **order.handle**, and not **invoice.read**. The person records sales and works orders, with no **Transactions** or **Invoices**.

**Can I remove one thing from the cashier role?** No. Built-in roles are fixed. Make your own role in its place.

**I dey on free trial. I fit make role?** No. The free trial is the Growing Business plan, and only Enterprise & Regulated has it.

**I need a store keeper who only counts stock.** You can make one that is close: tick **table.read** and **table.edit** only. The person counts and records stock, with no orders, invoices or **Transactions**. They can also record sales and change lists, because one tick covers all of these.

**What is the difference between this and a business role?** A role of your own opens parts of Taskiem. A business role is only a name that approvals wait for.

**If I change the role, must I give it to people again?** No. It changes for everybody who has it.

## Related

- What each role may do (`team/what-each-role-may-do`): see first if a built-in role fits.
- Members and roles (`team/members-and-roles`): give a role and take it away.
- What staff may pay (`paying/what-staff-may-pay`): the limit of a role that may pay people.
- Plans and limits (`settings/plans-and-limits`): which plan has your own roles.
- What your business uses (`settings/what-your-business-uses`): turn on Schools and E-commerce.
- Audit log (`team/audit-log`): what a role held before it was changed.
