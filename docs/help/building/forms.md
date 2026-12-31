---
id: building/forms
title: Forms
area: building
also_called: [make a form, google form, online form, registration form, sign up form, waiting list, survey, questionnaire, application form, feedback form, form link, form answers, responses, submissions, who filled my form, close my form, stop taking answers, embed a form, pause a form, delete a form, bring back a form]
for: [owner, staff]
who_can_see: [owner, admin, operator, builder, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/pages/Forms.tsx, web/src/pages/FormPage.tsx, web/src/pages/SellForm.tsx, web/src/pages/Editor.tsx, web/src/lib/formList.ts, web/src/lib/newform.ts, web/src/App.tsx, web/src/lib/navGroups.ts, api/forms.go, api/server.go, api/git.go, api/limits.go, engine/forms/delivery.go, engine/forms/service.go, engine/publicweb/hostedforms.go, engine/publicweb/publicweb.go, engine/publicnames/publicnames.go, engine/runtime/store.go, engine/runtime/limits.go, engine/access/access.go, engine/db/migrations/00380_form_data_retention_erasure.sql, connectors/notify/manifest.yaml, connectors/notify/teller.go]
verified: 593a35549
---

# Forms

## What it is

A form is a page with your own questions. You send its link to people, they answer, and the answers come to you in Taskiem.

Example: Ada's Kitchen wants to know who will order small chops for Christmas. Ada makes a form called "Christmas small chops" that asks for a name and a phone number. She puts the link on her WhatsApp status. Each time somebody fills it in, Taskiem tells her on WhatsApp, and she calls them to agree a ₦45,000 tray.

Behind each form is a **workflow**: a job Taskiem does by itself. The answers start it. In a new form the job is only "tell me", or nothing at all.

This page is about making a form, sharing it, opening and closing it, and reading the answers. Orders, bookings and questions on your shop page use other forms, which are ready-made.

## When to use it

- You want names for a waiting list, a class or an event.
- You want your staff to ask for leave, or report a problem, always in the same way.
- You want customers to tell you what they need before you call them.
- You want to stop a form, or stop it by itself on a date or after 50 answers.
- You want to read what people sent.

## Words you will see

- **Form**: your page of questions.
- **Answers**: what one person sent, once. Each has a **reference**, such as F-69WYCL4H.
- **Publish**: make the form live. Before that it is a draft that only your team sees.
- **Not published**: a draft. It has no link yet.
- **Taking answers**: people can fill it in now.
- **Paused** and **Closed**: nobody can fill it in until you open it again.
- **Full**: it has all the answers you allowed.
- **Opens** and **Ended**, with a date: it opens later, or its closing time is past.
- **Suspended**: Taskiem stopped it.
- **Workflow**: the job Taskiem does with each answer.
- **Run**: one time Taskiem did that job. Usually one answer is one run.
- **Masked**: a name or a phone number shows as ••• until somebody who may see it asks.

## Where to find it

- **Web:** in the menu, under **Build**, choose **Forms**. If you do not see it, press **Build** to open that part of the menu. Press a form's name to open its page.
- **Phone:** the list of forms is not in the app. Open Taskiem in your phone's browser. Forms sent to you to answer are in the app, under **Needs you**.
- **Chat:** you cannot make a form or read its answers by typing. Taskiem can tell you there when somebody fills it in.

## Who can use it

| Who | What they can do |
| --- | --- |
| **Owner** | Everything, and see names and phone numbers in the answers |
| **Admin** | Make, publish, pause, close, delete and bring back a form. Names and phone numbers stay masked |
| **Builder** | Make a form and change its questions, and read masked answers. There is no **Publish** button: an owner or admin must publish it |
| **Operator, Approver, Auditor, Viewer** | See the forms and read masked answers |
| **Cashier, Shift manager, Sales person** | No **Forms** in the menu. A cashier or shift manager who opens its address reads "You do not have access to this. An owner can give it to you, under Team." |

Every plan has forms. Each form is one of the workflows your plan counts, even after you delete it.

Public form pages, WhatsApp, Telegram and email may not be on yet for every business. If form pages are not on, you can still make a form, but publishing it is refused.

## How to

### Make a form and get its link

**On the web**

1. In the menu, choose **Forms**, then press **New form**.
2. Under **What the form is called**, type its name, such as `Christmas small chops`. People see it at the top of the form. It takes up to 80 letters.
3. Under **When someone fills it in**, choose **Tell me on WhatsApp (or by email)** or **Just keep the answers here**. Under it you see how many days answers are kept.
4. Press **Make the form**. The form opens where you change its questions. It starts with two: **Full name**, which must be answered, and **Phone number**.
5. Change the questions if you want.
6. Press **Publish** at the top. You see "Version 1 is published; new runs use it."
7. In the menu, choose **Forms** and press the form's name. Its link is under **Share it**. Press **Copy** and send it.

**On the phone**, and **in chat**, you cannot make a form. Use the web, or your phone's browser.

**What happens next:** the form says **Taking answers**, and anybody with the link can fill it in without a Taskiem account. Nobody is told that the form is live: you send the link yourself.

**To undo it:** press **Pause**, **Close** or **Delete** on the form's page.

### Change a form that is already live

**On the web**

1. Choose **Forms**, then press **Edit** beside the form, or **Edit the form** on its page.
2. Change the questions or the words. "Unsaved changes" shows at the top.
3. Press **Save draft** to keep the change for later. People still see the old form.
4. Press **Publish** when it is ready. Only this step changes what people see.

**On the phone**, and **in chat**, you cannot change a form. Use the web, or your phone's browser.

**What happens next:** the link stays the same, and answers you already have stay as they were sent. If a saved change is not published, the form's page says "You have changes to this form that are not published, so people do not see them yet."

**To undo it:** change it back and publish again.

### See your form as people see it

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **What it asks**, press **See it as people do**. Close it with **Done**.
3. To see the real page, press **Open it** under **Share it**.

**On the phone**, and **in chat**: open the form's own link in any browser.

**What happens next:** in **See it as people do**, nothing you type is sent. On the real page, if you press **Send**, it counts as a real answer.

**To undo it:** there is nothing to undo. An answer you sent yourself cannot be deleted from the list.

### Put a form on your website

Prove first that the website is yours. Until then this part says "First prove your website is yours."

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **On your website**, press **Copy**.
3. Paste the code into the page of your website where the form should show, or give it to the person who looks after your website.

**On the phone**, and **in chat**, you cannot copy this code. Use the web, or your phone's browser.

**What happens next:** visitors fill in the form without leaving your website. Another website that copies the code shows a note, not your form. Only a form for **Anyone with the link** has this code.

**To undo it:** take the code out of your website.

### Pause, close or open a form again

**Pause** and **Close** do the same thing to people who open the link. **Close** asks you first and says **Closed**. Use **Pause** for a short stop.

**On the web**

1. Choose **Forms** and press the form's name.
2. Press **Pause**. Or press **Close**, then agree to "People see its closed message until it is reopened."
3. To open it again, press **Resume** on a paused form, or **Reopen** on a closed one.

**Pause** and **Resume** are also beside each form in the list.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** within about half a minute, the link says the form "is not taking answers right now", with your closed message. Answers you have stay. Work already started by an answer goes on. Nobody is told.

**To undo it:** press **Resume** or **Reopen**.

### Open and close a form by itself, or stop it after a number of answers

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **When it is open**, press **Change times and limit**.
3. Fill in **Opens at**, **Closes at** or **At most this many answers**. Leave empty what you do not need. It must close after it opens.
4. Under **Closed message**, say what people should do, such as `We open on Monday 5 January at 9am.` The page does not tell them the opening time by itself.
5. Press **Save**.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** the form opens and closes by itself. The list says **Opens** or **Ended** with the time, or **Full**. You are not told when it closes or fills up. You do not need to publish again.

**To undo it:** empty the boxes and press **Save**.

### Read the answers

**On the web**

1. Choose **Forms** and press **Answers** beside the form. Or open the form and press **See all** beside **Latest answers**.
2. You see the last 100, newest first. Press one, or **See the answers**, to read it.
3. Press **Open the run** to see what Taskiem did with it.
4. If names and phone numbers show as •••, an owner can tick **Reveal personal data**. Taskiem records who looked.
5. To open a file somebody sent, press **Download** beside it. Only somebody who may reveal personal data can, and this is recorded too.

Each answer is under your question's own words. If you removed the question since then, you see its short name instead.

**On the phone**, and **in chat**, you cannot read the answers. Use the web, or your phone's browser.

**What happens next:** nothing is sent to the person who answered.

**Answers are not kept for ever.** The top of the page says for how many days. They go, with their files, when the history of their run goes: after 90 days, or sooner if your plan keeps history for less, such as 7 days on Starter Trader and 30 on Growing Business. To keep them longer, let the workflow save each answer in a table.

**To undo it:** there is nothing to undo. You cannot change or delete one answer here.

### Delete a form, or bring it back

**On the web**

1. Choose **Forms** and press the form's name. On a computer, **Delete** is also beside the form in the list.
2. Press **Delete**, read what stops, and agree.
3. To bring it back, choose **Deleted** in the list beside **Search forms**, then press **Bring it back**.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** the link and the form on your website stop working, and nothing more starts from it. The answers stay as long as they would have, and the question you agree to says how many days. Nobody is told. After **Bring it back** the form works again at the same link, with the same times and limit.

**To undo it:** press **Bring it back**. A form that was never published does not show under **Deleted**. Find it in **Workflows**, open it, and publish it there.

## Every setting

### What the form is called

- **What it does:** names the form. People see it at the top.
- **Choices:** up to 80 letters. Not the name of a bank, a payment company or a government office, and no link or email address.
- **Starts as:** empty. You must type it.
- **When you change it:** later you change it under **Form title**, then publish. The link stays the same.
- **Who can change it:** an owner, an admin or a builder. An owner or admin publishes it.
- **Where:** web, **Forms**, **New form**. Afterwards, **Edit the form**, **Form title**.

### When someone fills it in

- **What it does:** says what Taskiem does with each answer.
- **Choices:** **Tell me on WhatsApp (or by email)** sends every owner a message with the name of the person. It goes to the WhatsApp or Telegram you linked, or to your email if you linked neither. **Just keep the answers here** sends nothing.
- **Starts as:** **Tell me on WhatsApp (or by email)**.
- **When you change it:** you choose it only once. Later you change the steps of the form's workflow, then publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, **Forms**, **New form**.

### Opens at

- **What it does:** the form takes no answers before this time.
- **Choices:** a date and time, or empty for now.
- **Starts as:** empty.
- **When you change it:** it counts within about half a minute.
- **Who can change it:** an owner or an admin.
- **Where:** web, the form's page, **Change times and limit**.

### Closes at

- **What it does:** the form takes no answers from this time.
- **Choices:** a date and time, or empty for no end.
- **Starts as:** empty.
- **When you change it:** it counts within about half a minute.
- **Who can change it:** an owner or an admin.
- **Where:** web, the form's page, **Change times and limit**.

### At most this many answers

- **What it does:** closes the form when it has this many answers in all. Answers from before you set it count too.
- **Choices:** a whole number from 1, or empty for no limit.
- **Starts as:** empty.
- **When you change it:** a higher number opens a **Full** form again. **Still takes** on the form's page says how many are left.
- **Who can change it:** an owner or an admin.
- **Where:** web, the form's page, **Change times and limit**.

### Closed message

- **What it does:** what people read when the form takes no answers, after "is not taking answers right now."
- **Choices:** up to 300 letters, with no links.
- **Starts as:** empty.
- **When you change it:** people see the new words within about half a minute.
- **Who can change it:** an owner or an admin.
- **Where:** web, the form's page, **Change times and limit**.

### Search forms and Which forms to show

- **What it does:** finds a form by its name, or shows only some.
- **Choices:** **All forms**, **Taking answers**, **Not taking answers**, **Not published**, or **Deleted**.
- **Starts as:** **All forms**.
- **When you change it:** only your own screen changes.
- **Who can change it:** everybody who sees **Forms**.
- **Where:** web, above the list. It shows when you have more than five forms, or a deleted one.

With the technical parts on (**Advanced**, in Settings), a published form can show twice: **Live**, and a copy for trying it out.

## Messages it sends

- **To every owner, for each answer:** "New answer to Christmas small chops" and "Ngozi Eze filled in the form." This is only for a form made with **Tell me on WhatsApp (or by email)**. It names the person only. Read the rest in **Answers**.
- **To the owners, in the bell, when a form gets more than 500 answers in an hour:** "Your form Christmas small chops is getting too many answers". For the next hour each person must type a code sent to their phone before the form opens, and answers over the limit are turned away. If you expected so many, do nothing. If not, close the form for now.
- **To the person who answered:** no message. They see "Thank you" and a reference on the page.
- **When you publish, pause, close, delete or bring back a form:** nobody is told.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| No **Forms** in the menu | **Build** is folded, or your role does not see forms | Press **Build** in the menu. If it is still not there, ask an owner for a role that sees workflows |
| No **Publish** button | Your role may make a form but not publish it | Ask an owner or an admin to open it and press **Publish** |
| "the form's title has" a number "letters. Make it 80 or fewer" | The name is too long | Shorten **Form title**, then publish |
| "the form's title has" a name "in it, a name only its owner may use. Choose another title" | The title has the name of a bank, a payment company or a government office | Use a title without it |
| "the form's title has a link or an email address in it. Take it out" | There is a link or an email address in the title | Take it out |
| "confirm the organisation's email before putting a public form live" | No owner has confirmed their email yet | Open the email Taskiem sent the owner and confirm it, then publish |
| "forms are not set up on this Taskiem yet. Ask whoever runs it to turn them on" | Form pages are not on yet | Nothing you can change. Contact Taskiem support |
| "this form asks for files, and this Taskiem has nothing to check them for viruses yet." | Taking files is not on yet | Remove the question of type **File**, then publish |
| "Its link shows here once this Taskiem has an address for forms." | Form pages are not on yet | Contact Taskiem support |
| "this plan allows at most" a number of workflows | You have as many workflows as your plan allows. Deleted forms count | An owner moves to a bigger plan, or you change an old form into the new one |
| "The limit is a whole number, at least 1." | You typed 0 or something else | Type 1 or more, or leave it empty |
| "a closed message is up to 300 characters, with no links" | It is too long, or has a link | Shorten it and take out the link |
| **Opens** a date, but you want it open now | **Opens at** is later than now | Empty **Opens at** |
| "The form would close before it opens. Choose a closing time after the opening time." | **Closes at** is not after **Opens at** | Change one of the times |
| "You have no forms now. You deleted one, and can bring it back." | The only form you had was deleted | Press **See the forms you deleted**, then **Bring it back** |
| "this form was suspended by Taskiem's operators", or "Taskiem stopped this form" | Taskiem stopped it. The reason shows if one was given | Contact Taskiem support |
| "this form was deleted: bring it back first" | Somebody deleted it while you had it open | Press **Bring it back** |
| "this form sells on your page now: turn its order form on or off under Fronts" | The form takes orders on your shop page | Turn it on or off in **Storefront**, **Fronts** |
| "this form sells on your page now: turn its order form off under Fronts, then delete it" | The same | Turn it off there first |
| "this form's workflow no longer starts from a form: open the workflow to change that" | Its workflow was changed to start another way | Open the workflow and choose **Someone fills in a form** |
| "with four-eyes publishing, a second person approves: open the form, save it and ask for it to be published" | Your business asks a second person to approve each publish | Do what it says |
| "this workflow is managed in Git: change" and a name | Your technical people keep it in Git | Ask them |
| "This form is not here. It may belong to another business." | The address is wrong, or you are in another of your businesses | Switch to the right business |
| "Downloading needs permission to reveal personal data." | Your role may not open files people sent | Ask an owner |
| An answer says **Received**, with "Not started: your Taskiem plan is unpaid." | Taskiem kept the answer but did not do the job | Pay the plan, and act on this answer yourself |
| An answer says **Received**, with "Not started: the plan's limit" and a name | You used up something your plan allows, such as runs | See your plan's limits, and act on this answer yourself |
| An answer says **Refused** | It came too late, or something in it could not be taken. The note says what | Ask the person to send it again if you need it |
| An old answer is gone | The history of its run is no longer kept | It cannot be brought back. Save new answers in a table |

## What it does not do

- The list of forms and their answers are not in the phone app or in chat.
- It does not send the link to your customers. You send it.
- It does not tell you when a form closes, ends or fills up.
- You cannot delete or change one answer.
- It shows only the last 100 answers of a form, and there is no button to download them all.
- A deleted form's workflow stays in **Workflows**, and you cannot delete it.
- It does not take money. For that, sell with the form, or send an invoice.

## Questions people ask

**Do people need Taskiem to fill in my form?** No. Anybody with the link can, unless you choose otherwise.

**Is this like Google Forms?** Yes, and Taskiem can also do something with each answer, such as tell you on WhatsApp.

**I changed my form but people still see the old one. Why?** You saved it but did not publish. Open it and press **Publish**.

**What is the difference between Pause and Close?** Only the word on your screen, and that **Close** asks you first. People see the same page.

**Will my link change if I edit, close or delete the form?** No. It is the same link when you open it again or bring it back.

**Can I use the form for only 50 people?** Yes. Put 50 in **At most this many answers**.

**Why do I see ••• and not the phone number?** Your role may not see personal details. An owner can tick **Reveal personal data**.

**Can I put the form on my website?** Yes, after you prove the website is yours.

**Where are the names and numbers of everybody who answered, in one list?** Not on this page. Let the form's workflow save each answer in a table.

## Related

- Form questions (`building/form-questions`): adding questions, their types and pages.
- Who can fill in a form (`building/who-can-fill-in-a-form`): codes, members only, and the thank-you message.
- One-time form links (`building/one-time-form-links`): a link for each person, used once.
- Sell with a form (`building/sell-with-a-form`): take orders with the form.
- To fill in (`building/to-fill-in`): answering a form that was sent to you.
- Tables (`building/tables`): keeping answers in a list.
- Publish a workflow (`building/publish-a-workflow`): what publishing does.
- Order forms (`shop/order-forms`): the ready-made forms of your shop.
- Your page on your website (`shop/your-page-on-your-website`): proving a website is yours.
- Plans and limits (`settings/plans-and-limits`): how many workflows, and how long history is kept.
- Link your WhatsApp (`settings/link-whatsapp`): so that Taskiem can tell you there.
