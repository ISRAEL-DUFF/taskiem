---
id: settings/get-started
title: Get started
area: settings
also_called: [getting started, set up my business, setup, first steps, checklist, 0 of 8 done, Finish setting up, onboarding, what do I do first, first workflow, guided workflow, new business setup, Hide this, Run a school]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager, cashier]
who_can_change: [owner, admin, builder]
needs: []
on: [web, phone]
sources: [web/src/pages/Start.tsx, web/src/lib/onboarding.ts, web/src/onboarding.tsx, web/src/pages/Home.tsx, web/src/pages/ReceiveMoney.tsx, web/src/pages/StorefrontStock.tsx, web/src/pages/Readiness.tsx, web/src/App.tsx, mobile/lib/chat/today_tab.dart, api/onboarding.go, api/areas.go, engine/access/access.go]
verified: bdc756d52
---

# Get started

## What it is

**Get started** is a page for a new business. It has a list of first steps and ticks each one when you have done it. It also walks you through your first **workflow**: work Taskiem does for you by itself, such as a reminder every evening.

You do not have to finish the list. You can sell, send invoices and use the rest of Taskiem from the first day.

The page is about the business, but two steps are about you: **Confirm your email** and **Link WhatsApp or Telegram**. Each person sees their own tick for those two.

## When to use it

- You just made your business and do not know what to do first.
- You want Taskiem to do its first job for you by itself.
- You run a school and want its pages.
- You need the "Confirm your email" email again.

## Words you will see

- **Your setup**: how many steps are done, such as "2 of 8 done", and the next one.
- **Template**: a workflow that is ready. You only fill in your own details.
- **Draft**: a workflow that is made but does nothing yet.
- **Publish**: turn a draft on, so that it works by itself.
- **Run**: one time that a workflow does its work.
- **Connect**: give Taskiem your account with another company, such as Paystack or Termii, so a workflow can use it.

## Where to find it

- **Web:** in the menu, press **Get started**, near the top. It shows the count, such as "Get started (2/8)". On **Home**, the card about your setup has **See every step**.
- **Phone:** tap the **Today** tab, then **Finish setting up**. It opens the next step in your phone's browser. The app has no page of its own for this.
- **Chat:** not in chat.

It is in the menu only when the owner signed up with an email, or had an email on their account when they started the business. It stays until every step is done or somebody presses **Hide this**. If the owner signed up with a phone number or in a chat, the page opens once, when the business is made on the web, and is not in the menu after that. To open it again, type Taskiem's web address with `/start` at the end.

## Who can use it

- **Everybody in the business** can open the page and see what is done.
- **An owner, an admin and a builder** also see **Your first workflow** and **Hide this**. A builder can make a workflow, but an owner or an admin must publish it.
- **An operator, an approver, an auditor, a viewer, a shift manager and a cashier** see the list. A button for something they may not do opens a page that says so, or shows less.
- **Turn Schools on** is only for an owner.

A step about a part the business has turned off is not in the list. With **Storefront** off, **Make your page** is not there and the count is 7.

## How to

### Do the first steps

**On the web**

1. In the menu, press **Get started**.
2. Look at **Next** under **Your setup**, or choose any step you want. The order does not matter.
3. Press the button beside the step. It opens the page where the work is done:

| Step | Button | It is ticked when |
| --- | --- | --- |
| **Confirm your email** | **Send the link again** | You opened the link in the email |
| **Add your email**, instead of the step above, if you never gave one | **Add it** | You opened the link in the email |
| **Link WhatsApp or Telegram** | **Link it** | Your own chat is linked to your account |
| **Make your page** | **Make your page** | Your shop page is published |
| **Pick a template or describe what you want** | **Pick a template** | The business has one workflow |
| **Connect what it needs** | **Connect what your workflow needs** | One service is connected, or one workflow is published |
| **Publish it** | **Open your workflows** | One workflow is published |
| **Run it once** | **Start a run** | One run finished well |
| **Invite a teammate** | **Invite someone** | A second person is in the business, or was invited |

**On the phone**

1. Tap the **Today** tab, then **Finish setting up**. It says how many are done and what is next.
2. The next step opens in your phone's browser. Sign in there if it asks.

**What happens next:** the step is ticked when you come back to the page. When all are done, the page says **All done** and leaves the menu.

**To undo it:** a tick is not something you set. It follows what the business has.

### Set up your first workflow

This makes work that goes on by itself after you publish it. Read what it will do first. Some templates send messages or pay people. Those that move money ask for an approval each time.

**On the web**

1. In the menu, press **Get started** and go down to **Your first workflow**.
2. Press one of the cards. To see the rest, press **Show all** with the number of templates. **Remind me every day** is a good first one: it needs nothing connected.
3. Under **Fill in the details**, answer each question. For the reminder, that is what to remind you of and the time.
4. Under **Connect**, press **Connect** and the name of each service it asks for, and follow the box that opens. If it says "Nothing to connect.", go on.
5. If it asks for a payments account, choose one. Where your business can have it, press **Open a Taskiem wallet**.
6. If boxes with **Save** show, fill in each and press **Save**. These are settings the workflow reads, such as your phone number.
7. Under **Create and publish**, press **Create and publish**.
8. Under **Run it once**, look at the example it starts with. Change it if you like, and press **Run it now**. This is a real run: a message it sends is really sent.

**On the phone**

This guide is only on the web. In the app, open Taskiem in your phone's browser.

**What happens next:** you see "Published", and after the run "It worked. Your workflow is live: it runs on its own from now on." Press **See every step** to look at what it did. **Get started** then also says how long after signing up your first run came.

**To undo it:** open the workflow in **Workflows** and turn it off. What it already sent or paid does not come back.

### Go to getting paid

**On the web**

1. On **Get started**, find **Get paid and see your money**.
2. Press **Make an invoice** to bill a customer, or **Open Money** to see what came in.
3. If **Receive money from today** is there, press **Turn it on** to get an account number for your business. Only an owner can turn it on.
4. If **Keep my stock** is there, press it to let Taskiem count what is on your shelf.

You see only the ones your role allows, and only while **Money** is on for your business.

**On the phone**

Get started is not in the app. For an invoice or your money, use the **Today** tab.

**What happens next:** the page you chose opens. Nothing is sent or turned on until you finish there.

**To undo it:** nothing to undo.

### Turn on the school's pages

In a school only.

**On the web**

1. On **Get started**, find **Run a school?**.
2. Press **Turn Schools on**. The page about schools opens in **Settings**. Turn it on there.

If you chose **I run a school** when you signed up, it is on already. The page then shows **Your school**, with the ways to **Overview**, **Students**, **classes and terms**, **account numbers**, **debtors** and **clearance**, and ready workflows for a school.

**On the phone**

Turn Schools on in the web first.

**What happens next:** the school's pages show in the menu for the people whose role allows them.

**To undo it:** an owner turns it off in **Settings**, **What your business uses**.

### Hide the list

This takes **Get started** out of the menu for everybody in the business.

**On the web**

1. On **Get started**, press **Hide this** at the top.
2. Taskiem says it goes from the menu for everybody, and how to open it again. Press OK.

**On the phone**

You cannot hide it in the app. When it is hidden on the web, **Finish setting up** goes from **Today** too.

**What happens next:** **Home** opens and **Get started** is gone from the menu.

**To undo it:** no button brings it back to the menu. The page itself still opens at Taskiem's web address with `/start` at the end.

## Every setting

### Advanced: enter JSON

- **What it does:** changes how you type the example for **Run it once**. JSON is a way of writing for programmers. If you do not know it, leave this off.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** the boxes become one box of text. Nothing is saved.
- **Who can change it:** anybody who is using the guide.
- **Where:** in the guide, under **Run it once**. It shows only when the workflow asks for something to start with.

## Messages it sends

The page sends only one message: "Confirm your email for Taskiem", to your own email, when you press **Send the link again**. A workflow you run sends its own messages.

## If something goes wrong

| What you see | What it means, and what to do |
| --- | --- |
| **Get started** is not in the menu, or **Finish setting up** is not on **Today** | Every step is done, or somebody hid it. Open Taskiem's web address with `/start` at the end. |
| **Confirm your email** never gets its tick | The email may be spelt wrongly. Press your name at the bottom of the menu, type the right one under **Your email is not confirmed**, and open the link that comes. |
| "a link was sent a moment ago: check your inbox and spam folder, or try again in a while" | You asked several times. Wait about 20 minutes. |
| **Send the link again** is not there | Email is not on, so there is nothing to send. Go on with the other steps. |
| **Create and publish** cannot be pressed | Something above it is still missing: a service to connect, or a box to save. |
| "You have more than one payments account that can do this: choose one under Fill in the details." | Go up to **Fill in the details** and choose the account. |
| After **Create and publish** you see a list of what is missing | The workflow was made but is not on. Fix each line there and press **Create and publish** again. |
| "The run did not complete. Open it to see which step stopped and why." | Press **See every step**. The step that stopped says why. |
| The reminder ran but nothing came to WhatsApp or Telegram | You have not linked a chat yet. It went to your email, if you have one. Do the step **Link WhatsApp or Telegram**. |
| "Only an owner can turn this on." | Ask the owner of the business. |
| "Schools" or another part "is not turned on for your business." | Ask an owner to turn it on in **Settings**, **What your business uses**. |

## What it does not do

- It does not stop you from working. A step not done blocks nothing, but without a confirmed email you cannot invite people.
- It does not add your products, customers or old records for you.
- It does not make the business for you. That is done when you sign up or start one.
- The app cannot show the whole list or the guide.

## Questions people ask

**What should I do first if I only want to sell?** Make your page, or add your products and stock. You can leave the workflow steps for later.

**Must I do all 8?** No. Many businesses never make a workflow.

**My cashier sees Get started too. Can they spoil something?** They only see what is done. A cashier cannot make a workflow or hide the page.

**I pressed Hide this by mistake.** Nothing was lost. Open the web address with `/start` at the end.

**How do I start a second business?** Press the name at the top of the menu, then **Start something**. The new business gets its own Get started.

## Related

- Making your account (`settings/signing-up`): signing up, and confirming your email.
- Starting a business from You (`you/starting-a-business`): a second business.
- Link your WhatsApp (`settings/link-whatsapp`): the second step.
- Link your Telegram (`settings/link-telegram`): the same on Telegram.
- What your business uses (`settings/what-your-business-uses`): turning parts on and off, Schools too.
- Ready-made templates (`building/templates`): all the ready workflows.
- Connections (`building/connections`): connecting a service.
- Publishing a workflow (`building/publish-a-workflow`): turning one on and off.
- Members and roles (`team/members-and-roles`): inviting somebody.
