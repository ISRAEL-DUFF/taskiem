---
id: building/one-time-form-links
title: One-time form links
area: building
also_called: [one time link, single use link, private form link, invite link, link for each customer, make links, form link that expires, "This form opens from the link you were sent", "This link has been used already", link used, expired link, personal link]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/Forms.tsx, web/src/pages/FormPage.tsx, web/src/canvas/FormEditor.tsx, web/src/lib/forms.ts, api/forms.go, api/server.go, engine/publicweb/hostedforms.go, engine/access/access.go]
verified: bdc756d52
---

# One-time form links

## What it is

A one-time link opens your form for one person, one time. When they send their answers, the link stops working.

Example: Ada's Kitchen will cook for 20 weddings in December. Ada wants only the 20 couples who paid a ₦50,000 deposit to choose their menu. She makes 20 links and sends one to each couple. Nobody else can fill in the form, and no couple can answer twice.

Taskiem makes the links. **You send them yourself**, for example on WhatsApp.

## When to use it

- Only people you chose should answer.
- Each person should answer once.
- The form should stop opening for people after some days.
- You are a customer, and your link says it was used or is not valid.

If anybody may answer, use a public link instead. It is simpler.

## Words you will see

- **Open link**: a one-time link that works for whoever holds it.
- **Link for each person**: a one-time link tied to one phone number or email. It also asks for a code.
- **Code**: 6 digits sent to that phone or email, to prove it is theirs.
- **Expire**: stop working because the time is over.
- **CSV**: a file with a list, which opens in Excel or Google Sheets.
- **Publish**: make your change to the form live.

## Where to find it

- **Web:** in the menu, under **Build**, choose **Forms**. Press the form's name, then look under **Share it**. **Make links** is there only when the form takes one-time links.
- **Phone:** not in the app. Use your phone's browser.
- **Chat:** you cannot make links by typing.

## Who can use it

**An owner or an admin** makes the links. An operator, builder, approver, auditor or viewer can open the form's page, but does not see **Make links**. A cashier, a shift manager and a sales person do not see **Forms** in the menu.

The person who gets a link needs no Taskiem account.

Public form pages, text messages and email may not be on yet for every business. If form pages are not on, the links do not open. If text messages or email are not on, the code does not come: make open links instead.

## How to

### Let the form take one-time links only

**On the web**

1. Choose **Forms** and press **Edit** beside the form.
2. On **Settings**, under **Who can fill it in**, choose **Only people you send a one-time link**.
3. Press **Publish**.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** the form's page shows "Each person gets a link of their own, used once." The old public link no longer opens the questions. People who press it read "This form opens from the link you were sent. Please use that link."

**To undo it:** choose **Anyone with the link** and press **Publish**.

### Make open links to hand out

Use this when you do not have everybody's number, or when you will give the links out by hand. Whoever holds the link can use it, also somebody it was passed to.

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **Share it**, press **Make links**.
3. Keep **A number of open links, to hand out**.
4. Under **How many**, type the number. Under **Days until they expire**, type 1 to 30.
5. Press **Make links**.
6. Copy them now. Press **Copy every link**, or **Download CSV**. After you press **Done**, Taskiem cannot show the links themselves again.
7. Send one link to each person yourself.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** you see "20 links, each used once, until" and the date. Nothing was sent to anybody. Each link works until somebody sends the form with it, or until the date.

**To undo it:** under **Links you made**, press **Stop** beside those links, and press **OK**. All of them that nobody has used stop together, as Taskiem cannot tell one open link from another.

### Make a link for each person

Use this when the right person must be the one who answers. The link asks for a code first, so another person who gets the link cannot use it.

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **Share it**, press **Make links**.
3. Choose **One for each person: the link also asks for a code sent to them**.
4. Paste their Nigerian phone numbers or emails under **Phone numbers or email addresses**, one on each line. Under the box you see how many were found, and which lines are not a phone number or email address.
5. Choose the days, and press **Make links**.
6. Copy the links now, with **Copy every link** or **Download CSV**.
7. Send each person their own link.

The list, and the file you download, show each number or email as you typed it beside its link. You see them only this one time.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** nothing is sent yet. When a person opens their link and presses **Send code**, the code goes to that phone or email.

**To undo it:** see "See who has not used their link, or stop a link", below.

### See who has not used their link, or stop a link

**On the web**

1. Choose **Forms** and press the form's name.
2. Under **Share it**, look at **Links you made**. Each person is there by the end of their number or email, with "Not used yet", "Used" or "Does not work any more". Open links made at one time are one line, with how many were used.
3. To stop one, press **Stop** beside it and press **OK**.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** the link opens the form no more. The person reads that it was used already or has expired. Nobody is told.

**To undo it:** you cannot start a stopped link again. Make a new one.

### If you are a customer: use your link

**On the web**

1. Open the link the business sent you.
2. If it says "First, we will send a 6-digit code to" and the end of your number or email, press **Send code**. Type the code and press **Continue**.
3. Answer the questions and press **Send**.

**On the phone**: the link opens in your phone's browser, and the steps are the same.

**In chat**, you cannot answer. Press the link in the message to open it.

**What happens next:** you see "Thank you" and a reference. Your link is now used, and does not open the form again. If you only looked and did not press **Send**, it still works.

**To undo it:** you cannot take back your answers. Write to the business and give the reference.

## Every setting

These are in the window that opens when you press **Make links**. They count for the links you make then. They do not change links you made before.

### Links

- **What it does:** chooses the kind of link.
- **Choices:** **A number of open links, to hand out**, or **One for each person: the link also asks for a code sent to them**.
- **Starts as:** **A number of open links, to hand out**.
- **When you change it:** the box under it changes to **How many**, or to the list of people.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Make links**.

### How many

- **What it does:** the number of open links to make.
- **Choices:** 1 to 500 at a time. For more, make links again.
- **Starts as:** 10.
- **When you change it:** you get that number of links.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Make links**, for open links.

### Phone numbers or email addresses

- **What it does:** the people who each get a link.
- **Choices:** Nigerian phone numbers and emails, one on each line, up to 500 people at a time. A number of another country is refused: use the person's email.
- **Starts as:** empty.
- **When you change it:** the count changes, and lines that cannot be used are shown.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Make links**, for a link for each person.

### Days until they expire

- **What it does:** how long an unused link works.
- **Choices:** 1 to 30 days.
- **Starts as:** 7 days.
- **When you change it:** the date after "until" is that many days from now, at the same time of day.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Make links**.

## Messages it sends

- **When you make links:** nothing is sent. You send the links yourself.
- **When a person presses Send code:** the business's name, "Your code is", the 6 digits, and "It expires in 10 minutes. Never share it with anyone." It goes only to the phone or email you made the link for.
- **When a link expires:** nobody is told.

## If something goes wrong

What you may see:

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **Make links** | The form is not for one-time links, the change is not published, or you are not an owner or admin | Choose **Only people you send a one-time link** and publish, or ask an owner |
| "Links last 1 to 30 days." | The days are 0, or more than 30 | Type 1 to 30 |
| "Make 1 to 500 links at a time." | The number is too big or too small | Make 500, then make more |
| "Up to 500 people at a time." | The list is too long | Paste 500, then do the others |
| "Paste at least one phone number or email address." | The box is empty | Paste the numbers |
| "These are not phone numbers or email addresses:" and a list | Those lines are not Nigerian numbers or emails | Correct them or take them out. No link was made yet |
| You closed the window before you copied | The links are shown once | Make new links. The old ones expire by themselves |

What the person may see:

| What they see | Why | What to do |
| --- | --- | --- |
| "This form opens from the link you were sent. Please use that link." | They opened the form's own page, not a one-time link | Open the link the business sent |
| "This link has been used already, or it has expired. Please ask for a new one." | It was used, or its days are over | Ask the business for a new link |
| "This link is not valid. Please check you have the whole link." | A part of the link is missing | Open it again from the message, or copy all of it |
| The form "is not taking answers right now." | The business paused or closed the form | Ask the business. The link works again if the form opens before the link expires |
| The code goes to a phone that is not theirs | They have another person's link | Ask the business for their own link |

## What it does not do

- It does not send the links. You do.
- It does not show the address of a link again. You see only whom it was for and whether it was used.
- It cannot stop one open link alone: those made at one time stop together.
- It does not remind people who have not used theirs. You do.
- It does not work with **Embed on your website**.

## Questions people ask

**I sent a link to the wrong person. What can I do?** If it is a link for each person, the code goes to the right phone, so the wrong person cannot use it. Or press **Stop** beside it under **Links you made**. If it is an open link, they can use it once, unless you stop it. That stops all the unused links you made with it.

**Can my customer open the link twice?** Yes, until they press **Send**. After that it is used.

**Can a husband and wife use one link?** Only one of them can send it. Make two links.

**My customer lives in London. Can I make a link for the number?** Not for a phone number from another country. Use an email, or an open link.

**Does it cost anything to make links?** No. Each code by phone is a text message from your business.

**Can I see who used a link?** Open the form's **Answers**. Each answer says it came by "A one-time link". Ask for the person's name in the form, so that you know who it is.

## Related

- Forms (`building/forms`): making, pausing and closing a form, and its answers.
- Who can fill in a form, and what they see after (`building/who-can-fill-in-a-form`): public forms, staff forms and codes.
- Form questions (`building/form-questions`): asking for the person's name.
- To fill in (`building/to-fill-in`): a question a workflow sends to one person by itself.
