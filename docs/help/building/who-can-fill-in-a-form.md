---
id: building/who-can-fill-in-a-form
title: Who can fill in a form, and what they see after
area: building
also_called: [public form, private form, staff form, form for my team only, members only form, form with a code, verify phone number, OTP on a form, one person one answer, stop people filling twice, thank you page, thank you message, redirect after form, status link, reference number, "is not taking answers right now", get updates on WhatsApp]
for: [owner, staff, customer]
who_can_see: [owner, admin, operator, builder, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/canvas/FormEditor.tsx, web/src/lib/forms.ts, web/src/pages/FormFill.tsx, web/src/pages/FormPage.tsx, web/src/pages/Forms.tsx, api/forms.go, api/server.go, engine/publicweb/hostedforms.go, engine/publicweb/formfields.go, engine/publicweb/formmessage.go, engine/publicweb/reach.go, engine/publicweb/report.go, engine/publicweb/publicweb.go, engine/publicweb/templates/clean/hostedform.html, engine/forms/service.go, engine/forms/delivery.go, engine/wd/form.go, engine/httpsec/httpsec.go, engine/access/access.go, connectors/form/manifest.yaml, connectors/notify/manifest.yaml]
verified: bdc756d52
---

# Who can fill in a form, and what they see after

## What it is

You decide who may answer your form: anybody with the link, only people you send a link of their own, or only your staff. You can also check a person's phone or email with a code, and choose what they see when they finish.

Example: Ada's Kitchen gives a free tasting worth ₦5,000 to people who fill in a form. Ada wants one answer from each person. She asks for a code by text message, and allows one answer for each phone number. After sending, people read "Thank you. Ada will call you before 20 December."

These choices are part of the form's **workflow**, the job Taskiem does by itself with each answer.

## When to use it

- The form is only for your staff, such as asking for leave.
- You want to be sure a phone number is really theirs.
- One person must not answer twice.
- You want people to read your own words after they send it, or follow what happens.
- You are a customer or staff member, and the form will not open for you.

## Words you will see

- **Anyone with the link**: a public form. No account is needed.
- **One-time link**: a link for one person, which works once.
- **Members of your organisation**: people who sign in to Taskiem in your business.
- **Role**: what a person is in the business, such as Cashier.
- **Code**: 6 digits sent to a phone or an email, to prove it is theirs.
- **Reference**: the number of one answer, such as F-UQ2NK7XL.
- **Status link**: a page where a person sees what happened to their answers.
- **Publish**: make your change live. Until then people see the old form.

## Where to find it

- **Web, to set it:** in the menu, under **Build**, choose **Forms**, then press **Edit** beside the form. On **Settings**, go down to **Who can fill it in**.
- **Web, to fill it in:** open the link you were sent.
- **Phone:** you cannot set this in the app. A form's link opens in your phone's browser.
- **Chat:** you cannot set this by typing.

## Who can use it

**An owner, an admin or a builder** can change these choices. **An owner or an admin** publishes them. An operator, approver, auditor or viewer can only look. A cashier, a shift manager and a sales person do not see **Forms** in the menu.

**To fill in a public form**, nobody needs an account. **To fill in a form for members**, a person signs in to Taskiem. A sales person, or somebody at a school gate, cannot open one: they see only their own page.

Public form pages, text messages, email, WhatsApp and Telegram may not be on yet for every business. If text messages are not on, do not ask for a code by phone: people would wait for a code that does not come.

## How to

### Choose who can fill it in

**On the web**

1. Choose **Forms** and press **Edit** beside the form.
2. Under **Who can fill it in**, choose one: **Anyone with the link**, **Only people you send a one-time link**, or **Members of your organisation**.
3. For members, you may tick roles under **Only these roles**. Tick none for all your staff.
4. Press **Publish**.

**On the phone**, and **in chat**, you cannot change this. Use the web, or your phone's browser.

**What happens next:** the form's page shows how to share it. A public form and a members form have a link to copy. For one-time links there is **Make links**. If the form was public before, the old public link stops working for people outside. Nobody is told.

**To undo it:** choose the one before and press **Publish**.

### Give your staff a form

**On the web**

1. Make the form for **Members of your organisation**, and publish it.
2. Choose **Forms** and press the form's name. Under **Share it**, press **Copy**. Copy it here, on this page, and nowhere else.
3. Send the link to your staff, for example in your staff group.

Your staff have no list of these forms in Taskiem, so ask them to keep the link. Do not put a **File** question in a members form: it cannot be answered. Taskiem tells you so before you publish.

**On the phone**, and **in chat**, you cannot copy the link from the app. Use the web, or your phone's browser.

**What happens next:** a staff member opens the link, signs in, and fills it in. You see their email with the answer. They can send it more than once.

**To undo it:** press **Pause** or **Close** on the form's page.

### Check a person's phone or email with a code

**On the web**

1. Choose **Forms** and press **Edit** beside the form.
2. Under **Check who they are**, choose **A code to their phone** or **A code to their email**.
3. To allow one answer for each person, choose **Phone number** or **Email address** under **One answer per**. You see only the one that goes with your code.
4. Press **Publish**. Each code by phone is a text message from you.

**On the phone**, and **in chat**, you cannot change this. Use the web, or your phone's browser.

**What happens next:** the person types their number or email and the code before they see your questions. A second try reads "You have already sent this form. Thank you."

**To undo it:** choose **No code**, then press **Publish**. The limit goes away with the code.

### Choose what people see after they send it

**On the web**

1. Choose **Forms** and press **Edit** beside the form. Go to **After they send it**.
2. Under **They see**, keep **A thank-you message**, and type your words under **Thank-you message**.
3. To add a link to your own website, type it like this: `See [our menu](https://adaskitchen.ng/menu).` The link works only for a website you proved is yours.
4. If people should be able to follow what happens, tick **Give them a status link**.
5. Press **Publish**, then send the form once yourself to see it.

**On the phone**, and **in chat**, you cannot change this. Use the web, or your phone's browser.

**What happens next:** the person sees your message and a reference. With the status link they also see **See what happens next**.

**To undo it:** empty the box, take the tick off, and press **Publish**. People then read "Thank you. We have your answers."

### If you are a customer: fill in a form that asks for a code

**On the web**

1. Open the link. Under "Your phone number" or "Your email address", type yours.
2. Press **Send code** and wait. It can take some seconds.
3. Type the 6 digits under **The 6-digit code** and press **Continue**. The code works for 10 minutes. If it does not come, press **Send another code**.
4. Answer the questions and press **Send**.

Type the code only on the form you opened yourself. The message says "Never share it with anyone." Nobody who calls you needs it.

**On the phone**: the link opens in your phone's browser, and the steps are the same.

**In chat**, you cannot do this.

**What happens next:** you see "Thank you" and a reference. If there is **See what happens next**, press it and keep that page: it shows how your answers are getting on.

**To undo it:** you cannot take back your answers. Write to the business and give the reference.

### If you are a customer: get updates about your answers

Some forms offer this after you press **Send**, under "Get updates on your phone".

**On the web**

1. Press **Get updates on WhatsApp** or **Get updates on Telegram**.
2. On WhatsApp, send the message that is already typed for you. On Telegram, press **Start**.

**On the phone**: the same, in your phone's browser.

**In chat**

Taskiem answers "You'll get updates from" the business "here. Send STOP to stop them."

**What happens next:** the business's updates come there. If you do nothing, they come by text message.

**To undo it:** send `STOP` in that chat.

### If you are staff: fill in a form for members

**On the web**

1. Open the link you were given, and sign in.
2. Your name or email may be filled in already. You cannot change those.
3. Answer the questions and press **Send**.

**On the phone**: open the link in your phone's browser and sign in there. The form does not open inside the app.

**In chat**, you cannot do this.

**What happens next:** you see "Sent" and a reference. The business sees that it came from you. Press **Fill it in again** to send another.

**To undo it:** you cannot take it back. Tell whoever gave you the form.

## Every setting

All of these are on the web, on the form's **Settings** tab, and count after you publish.

### Who can fill it in

- **What it does:** says who may open the form.
- **Choices:** **Anyone with the link** (also on your proven websites); **Only people you send a one-time link**; **Members of your organisation** (signed in to Taskiem).
- **Starts as:** **Anyone with the link**.
- **When you change it:** the link you share changes too. Send people the new one.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, **Who can fill it in**.

### Only these roles

- **What it does:** lets only staff with one of these roles fill in a members form. An owner can always open it.
- **Choices:** tick one or more of your roles, by their names, also the ones you made.
- **Starts as:** none ticked, for every member.
- **When you change it:** other staff read "This form is not open to you, or it no longer exists."
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, under **Who can fill it in**, only for **Members of your organisation**.

### Check who they are

- **What it does:** asks for a 6-digit code before the questions.
- **Choices:** **No code**, **A code to their phone** (a Nigerian number) or **A code to their email**.
- **Starts as:** **No code**.
- **When you change it:** the next person who opens the form is asked.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web. A members form does not have it, because staff sign in.

### One answer per

- **What it does:** refuses a second answer from the same phone number or email.
- **Choices:** **No limit**, and the one that works with your code: **Phone number** with **A code to their phone**, **Email address** with **A code to their email**. A form for one-time links offers both. A members form has no limit for each person, so you do not see this there.
- **Starts as:** **No limit**.
- **When you change it:** it counts for answers sent after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, beside **Check who they are**, after you choose a code. An older form may have a choice that does nothing. It then says "This does nothing here: the same person can answer again."

### They see

- **What it does:** what a person sees after **Send**.
- **Choices:** the table below.
- **Starts as:** **A thank-you message**.
- **When you change it:** people see the new page after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, **After they send it**.

| Choice | What the person sees | Good to know |
| --- | --- | --- |
| **A thank-you message** | "Thank you", your words and a reference | The simplest, and it always works |
| **One of your web pages** | "Your answers have been sent to" your business. "Taking you to their website…" Then your own page opens. Type it under **Web page** | It must start with https:// and be on a website you proved is yours. If it is not, they stay on the thank-you page, and Taskiem tells you before you publish |
| **The workflow's answer** | "Just a moment while we check your answers…", then what your workflow says | It needs a step called **Tell the respondent** in the workflow. Without it, Taskiem warns you before you publish. They wait 30 seconds at most, then see the thank-you message |

### Thank-you message

- **What it does:** your own words after **Send**.
- **Choices:** up to 2,000 letters, with `**bold**`, and links to your proven websites.
- **Starts as:** empty. People read "Thank you. We have your answers."
- **When you change it:** people see the new words after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, **After they send it**. Not with **One of your web pages**.

### Give them a status link

- **What it does:** adds **See what happens next**, a page that shows how the answers are getting on. Anybody who has that link can see it. It shows no answers.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** it counts for the next people who send the form.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, **After they send it**.

## Messages it sends

- **To the person, only if you ask for a code:** "Ada's Kitchen: Your code is" 6 digits. "It expires in 10 minutes. Never share it with anyone." It goes by text message or by email.
- **To the person, after they send the form:** no message. They read it on the page.
- **Updates later:** only if a step of your workflow messages them, such as "Your tray is ready." It goes to the WhatsApp or Telegram they asked for, or by text message.
- **When you change who can fill it in:** nobody is told.

## If something goes wrong

What you may see while you change the form:

| What you see | Why | What to do |
| --- | --- | --- |
| "People who send the form will stay on the thank-you page, because" and your address "is not proved to be yours yet." | You chose **One of your web pages**, and that website is not proved | Prove the website, or choose the thank-you message |
| "the form would close before it opens. Choose a closing time after the opening time" | The closing time is not after the opening time | Choose **Forms**, press the form's name, press **Change times and limit**, and correct one of the times |
| "the page to open after must start with https:// and be on a website of yours that Taskiem has checked" | **Web page** is empty, or does not start with https:// | Type the whole address |
| "a code goes to a phone or an email: choose one, or none. A form for members needs none, as they are signed in" | A members form cannot ask for a code | Choose **No code** first, then members |
| People answer more than once | There is no code, or **One answer per** says **No limit** | Choose **A code to their phone**, then **Phone number** |

What people who open the form may see:

| What they see | Why | What to do |
| --- | --- | --- |
| The form "is not taking answers right now." | It is paused, closed, full, or not open yet | Read the message under it, or ask the business |
| "This form opens from the link you were sent. Please use that link." | It takes one-time links only | Open your own link, or ask for one |
| The form "is for members of" the business. "It opens in the Taskiem app, where you sign in." | It is for staff | If you are staff, press **Open in the Taskiem app** and sign in. On a phone too, this opens in your browser |
| "This form is not open to you, or it no longer exists." | Your role may not fill it in, or the link is wrong | Ask whoever sent it |
| "this form is not taking answers now" | A members form is paused, closed or full | Ask whoever sent it |
| "That code is not right, or it has expired. Please check it, or ask for a new one." | A digit is wrong, or 10 minutes passed | Type it again, or press **Send another code** |
| "The code is the 6 digits we sent you." | You typed something else | Type only the 6 digits |
| "Too many codes have been sent to this phone number today. Please try again tomorrow." | Too many codes were asked for | Try tomorrow |
| "Too many codes have been asked for from this connection. Please wait a few minutes and try again.", or "This form is busy. Please wait 10 minutes and ask for a code again." | Many people asked at once | Wait, then try again |
| "You have already sent this form. Thank you." | The form takes one answer for each phone or email | Nothing. Your first answer was taken |
| "Please enter a Nigerian mobile number, like 0803 123 4567." | The number is not a Nigerian mobile | Type a Nigerian mobile number |
| "Please confirm your phone number first." or "Please confirm your email address first." | The code step was missed | Type the code first |
| "This form is busy. Please wait a few minutes and send again.", or "Too many forms have been sent from this connection. Please wait a few minutes and send again." | Many answers came at once | Wait, then press **Send** again |
| "This page was open for a long time. Please fill it in again." | The page was too old | Fill it in again |
| "Files cannot be sent from the app yet: send them through the form's link." | It is a members form with a **File** question | Tell the owner to take the **File** question out |
| "This form is no longer available." | It was deleted or taken down | Ask the business |

## What it does not do

- It does not stop somebody who uses two phone numbers.
- It does not stop a staff member from answering again.
- It does not show staff a list of the forms they may fill in.
- It does not let people outside your business change what they sent.
- You cannot change these choices in the phone app or in chat.

At the foot of a public form there is **Report this form**, for a form that asks for something wrong. Press it once. You then read "Thank you. Your report was sent to Taskiem."

## Questions people ask

**Must my customers download Taskiem?** No. A public form opens in any browser.

**How do I stop one person from filling it ten times?** Ask for **A code to their phone**, and choose **Phone number** under **One answer per**.

**Does the code cost the customer anything?** No. It is a text message from you.

**My staff say the form is not open to them. Why?** Look at **Only these roles**. Their role must be ticked, or none at all.

**Can I send people to my own website after the form?** Yes. Choose **One of your web pages** and type the address. First prove the website is yours.

**What is the reference for?** To find one answer quickly. The person tells you the reference, and you see the same one in **Answers**.

**Someone called and asked for the code I got. Is that right?** No. Never tell anybody a code. Type it only on the form you opened.

## Related

- Forms (`building/forms`): making, sharing and closing a form.
- Form questions (`building/form-questions`): what the form asks.
- One-time form links (`building/one-time-form-links`): making a link for each person.
- To fill in (`building/to-fill-in`): a form a workflow sends to one person.
- Your page on your website (`shop/your-page-on-your-website`): proving a website is yours.
- What each role may do (`team/what-each-role-may-do`): the roles.
- People you message (`chat/people-you-message`): how people get your updates on WhatsApp and Telegram.
