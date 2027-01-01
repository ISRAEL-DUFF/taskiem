---
id: building/form-questions
title: Form questions
area: building
also_called: [add a question, change the questions, question types, form fields, required question, optional question, drop down, tick box, multiple choice, upload a file, attach a file, consent box, form pages, sections, skip questions, show a question only if, help text, placeholder, prefill, personal data in a form]
for: [owner, staff]
who_can_see: [owner, admin, operator, builder, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web]
sources: [web/src/canvas/FormEditor.tsx, web/src/canvas/PlainPickers.tsx, web/src/lib/forms.ts, web/src/lib/plaincanvas.ts, web/src/lib/newform.ts, web/src/forms/FormView.tsx, web/src/pages/Editor.tsx, web/src/pages/Forms.tsx, web/src/pages/FormPage.tsx, engine/wd/form.go, engine/publicweb/hostedforms.go, engine/publicweb/formfields.go, engine/forms/service.go, api/forms.go, engine/access/access.go]
verified: bdc756d52
---

# Form questions

## What it is

This is where you write what your form asks. You choose each question, how people answer it, and whether they must.

Example: Ada's Kitchen makes a form called "Catering request". It asks for a name, a phone number, a budget such as ₦450,000, and the event: Wedding, Birthday or Office. Only somebody who chooses Wedding sees a second page that asks how many days it will last.

A form is the start of a **workflow**, a job Taskiem does by itself. That is why you change its questions in the workflow, on its **Settings** tab.

## When to use it

- You made a form, and it asks only for a name and a phone number.
- You want people to pick from a list, so that you get clear answers.
- You want a photo, a CV or a receipt.
- The form is long, and you want to split it into pages.
- You want some people to skip questions that are not for them.

## Words you will see

- **Question**: the words people read.
- **Name**: the question's short name inside Taskiem, such as `full_name`. People do not see it. Steps of the workflow use it.
- **Type**: how people answer, such as **Short text** or **Choice**.
- **Required**: people cannot send the form without an answer.
- **Personal data**: an answer about a person, such as a phone number. Taskiem hides it from staff who may not see it.
- **Consent**: a box people tick to agree to something.
- **Hidden**: a question people never see. Its answer comes in the link.
- **Preview**: your form as it will look, beside the questions.
- **Save draft** and **Publish**: a draft is only for you. **Publish** shows the change to people.

## Where to find it

- **Web:** in the menu, under **Build**, choose **Forms**, then press **Edit** beside the form, or **Finish it** on one not published yet. The form opens on **Settings**. Go down to **Questions**.
- **Phone:** not in the app. Open Taskiem in your phone's browser. A computer is easier.
- **Chat:** you cannot change questions by typing.

## Who can use it

**An owner, an admin or a builder** can add and change questions. **An owner or an admin** publishes them. An operator, approver, auditor or viewer can look, and has no **Save draft**. A cashier, a shift manager and a sales person do not see forms.

Public form pages may not be on yet for every business. Taking files may not be on either: a form with a **File** question then cannot be published.

## How to

### Add a question

**On the web**

1. Choose **Forms**, press **Edit** beside the form, and go down to **Questions**.
2. Press **+ Add a question**. It opens at the bottom of the list, as **Short text**.
3. Under **Question**, type what to ask, such as `How many guests?`
4. Under **Type**, choose how people answer, such as **Number**.
5. Tick **Required** if they must answer.
6. For **Choice** or **Several choices**, type your choices under **Choices**, one on each line. Take out "Option 1" and "Option 2".
7. Look at **Preview** to see it. What you type there is not sent.
8. Press **Publish**. Or press **Save draft** and publish later.

**On the phone**, and **in chat**, you cannot add a question. Use the web, or your phone's browser.

**What happens next:** people see the new question when you publish, at the same link. Nobody is told. Answers from before do not have it.

**To undo it:** press **Remove** on the question, and publish again.

### Change, move or remove a question

**On the web**

1. Choose **Forms**, press **Edit** beside the form, and go down to **Questions**.
2. Press the question to open it, and change it.
3. To move it, press **↑** or **↓**.
4. To take it out, press **Remove**. It does not ask you first.
5. Press **Publish**.

If a step of the workflow uses the answer, change that step too. For example, the message "Tell me about the answer" uses `full_name`. If you remove that question or change its **Name**, change the message.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** people see the change when you publish. Answers you already have stay as they were sent.

**To undo it:** before you publish or save, leave the page without saving. After that, add the question again and publish.

### Split the form into pages

**On the web**

1. On the form's **Settings** tab, go to **Pages**, under the questions. Press **Split into pages**. All your questions go on page 1.
2. Press **+ Add a page**. Type a title for it if you like.
3. Open each question that belongs there, and choose its **Page**. A new question goes on the last page by itself.
4. Look at **Preview**, then press **Publish**. A page with no question cannot be published, and Taskiem tells you which one.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** people press **Next** and **Back** between pages, and **Send** on the last one. Nothing comes to you until they press **Send**.

**To undo it:** press **Remove** beside a page's title. Its questions go to the page before it.

### Show a page only to some people

**On the web**

1. Split the form into pages first. Page 1 is always shown.
2. On a later page, under **Show only when**, press **Add a rule**.
3. Choose an answer from an earlier page, then how to compare it, then what: `The answer to "Event"`, **is**, `Wedding`.
4. Add another rule if you need it, and choose **All of these** or **Any one of these**.
5. Try it in **Preview**, then press **Publish**.

Type the choice exactly as it is in your list. You cannot hide one question alone: put it on a page of its own.

**On the phone**, and **in chat**, you cannot do this. Use the web, or your phone's browser.

**What happens next:** a person who does not match goes past that page, even if it has required questions.

**To undo it:** press **Remove** beside the rule. The page is then always shown.

### Fill in an answer from the link

This is useful to know where a person came from. Everybody who gets the link can read and change what is in it, so never put anything private there.

**On the web**

1. Open the question and tick **Can be filled in from the link**. Beside it you see what to add to the link, such as `?source=…`. The word before = is the short name of your own question, so copy it from there.
2. If people should not see the question, choose the type **Hidden**.
3. Press **Publish**.
4. Add it to the end of the form's link: `?source=instagram`. For a second one use `&`, such as `?source=instagram&guests=40`.

**On the phone**, and **in chat**, you cannot set this up. Use the web, or your phone's browser.

**What happens next:** the answer is already filled in. If the question is not hidden, the person can change it.

**To undo it:** take the tick off and publish.

### If you are filling in a form: answer the questions

**On the web**

1. Open the link you were sent. You do not need an account.
2. Answer the questions. One with **\*** must be answered. "(optional)" means you may leave it.
3. For a file, press the button and choose it. Your photo or document must not be bigger than the form allows.
4. Press **Next** if there are more pages, and **Send** at the end.

Never type a password, a card PIN or a code from your bank in a form.

**On the phone**: the link opens in your phone's browser, and the steps are the same.

**In chat**, you cannot answer a form you got by link.

**What happens next:** you see "Thank you" and a reference, such as F-69RG3ML6. Keep it if you need to ask about your answers. If something is wrong, the page says what, and what you typed is still there.

**To undo it:** you cannot take back what you sent. Write to the business and give them the reference.

## Every setting

All of these are on the web, on the form's **Settings** tab. An owner, an admin or a builder changes them. People see a change only after an owner or admin publishes it.

### Form title and Form description

- **What it does:** the title is at the top of the form. The description, under it, says what the form is for.
- **Choices:** a title of up to 80 letters, and not the name of a bank, a payment company or a government office. The description takes up to 1,000 letters and may be empty.
- **Starts as:** the title you gave under **New form**, and no description.
- **When you change it:** people see it after you publish. Under the questions, the form also says "Your answers go to Ada's Kitchen", with the description.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, the top of the **Form** box.

### Type

- **What it does:** says how people answer, and what Taskiem checks.
- **Choices:** the table below.
- **Starts as:** **Short text**.
- **When you change it:** answers from before stay as they are.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question.

| Type | What people see | What is checked |
| --- | --- | --- |
| **Short text** | One line | Up to 5,000 letters |
| **Long text** | A bigger box | Up to 5,000 letters |
| **Number** | A number box | A number |
| **Money (naira)** | A box with ₦. They may type 450,000 | An amount |
| **Email** | One line | That it looks like an email address |
| **Phone (Nigeria)** | One line | A Nigerian mobile number, such as 0803 123 4567 |
| **Web address** | One line | That it starts with https:// |
| **Date** | A calendar | A date |
| **Time** | A clock | A time |
| **Date and time** | Both | Both |
| **Choice** | Buttons to pick one. With more than six choices, a list | One of your choices |
| **Several choices** | Boxes to tick | Any of your choices |
| **Yes or no** | One box to tick, where not ticked counts as No. When **Required** is on: Yes and No, and they must pick one | When **Required** is on, that one was picked |
| **Consent** | A box with the words they agree to | It must be ticked, even if **Required** is off |
| **File** | A button to choose a file | The kind and the size. At most 10 files in one form |
| **Hidden** | Nothing | |

### Name

- **What it does:** the short name of the answer inside Taskiem.
- **Choices:** letters, digits and `_`, starting with a letter. Two questions cannot have the same one.
- **Starts as:** made from your question. "Date of the event" becomes `date_of_the_event`.
- **When you change it:** steps that use the old name must be changed too.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question.

### Required

- **What it does:** people cannot send the form without this answer.
- **Choices:** ticked or not.
- **Starts as:** not ticked. In a new form, **Full name** is required.
- **When you change it:** people see **\*** beside a required question, and "(optional)" beside others.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question. **Hidden** does not have it.

### Help text and Placeholder

- **What it does:** **Help text** is a line under the question. **Placeholder** is a pale example inside an empty box, which goes when they type.
- **Choices:** any words, or empty.
- **Starts as:** empty.
- **When you change it:** people see the new words after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question. **Placeholder** shows only for types where people type.

### Whole naira only, or Whole numbers only

- **What it does:** refuses kobo, or a part of a number.
- **Choices:** ticked or not.
- **Starts as:** ticked for **Money (naira)**, not ticked for **Number**.
- **When you change it:** new answers are checked the new way.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in an open **Money (naira)** or **Number** question.

### Choices

- **What it does:** what people may pick.
- **Choices:** one on each line, at least one.
- **Starts as:** "Option 1" and "Option 2".
- **When you change it:** a page rule that uses an old choice must be changed too.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in an open **Choice** or **Several choices** question.

### What they agree to

- **What it does:** the words beside the box, such as "Ada may call me about my event."
- **Choices:** any words. Say plainly what you will do.
- **Starts as:** empty.
- **When you change it:** people see the new words after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in an open **Consent** question.

### Files taken and Largest file (MB)

- **What it does:** which files people may send, and how big one may be.
- **Choices:** **PDF**, **Any image**, **JPEG** and **PNG**. The size is from 1 to 25 MB.
- **Starts as:** PDF and any image, up to 10 MB.
- **When you change it:** new files are checked the new way.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in an open **File** question.

Files on pages before the last one can be 10 MB in all. Put big files on the last page.

### Can be filled in from the link

- **What it does:** lets the form's link carry this answer.
- **Choices:** ticked or not.
- **Starts as:** not ticked. A link that carries an answer you did not allow is ignored.
- **When you change it:** links you already sent work the new way after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question. Not on a form for members, and it does nothing for a file.

### From the member's account

- **What it does:** fills in the name or email of the staff member, who cannot change it.
- **Choices:** **No**, **Their name** or **Their email**.
- **Starts as:** **No**.
- **When you change it:** staff see it filled in after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question, only when the form is for **Members of your organisation**.

### Personal data

- **What it does:** says the answer is about a person. Taskiem keeps it sealed, and shows ••• to staff who may not see it.
- **Choices:** **Not personal**, **Name**, **Phone number**, **Email address**, **Address**, **Date of birth**, **BVN**, **NIN**, **Bank account number**, **Passport number** or **Driver's licence**.
- **Starts as:** what the question's name says, else **Not personal**. If you see "Looks like phone number", press **Mark it**.
- **When you change it:** new answers are kept the new way. An answer marked **Phone number** must be a Nigerian number, even in a **Short text** question.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the open question.

A BVN, a NIN, a bank account number, a passport or a driver's licence may be asked only on a form for members, a form with one-time links, or a public form that checks who people are with a code. Ask for one only if you really need it.

### Page, page title and Show only when

- **What it does:** says which page a question is on, the title of the page, and who sees it.
- **Choices:** up to 20 pages, each with a title of up to 120 letters. The rule compares an earlier answer: **is**, **is not**, **more than**, **less than**, **at least**, **at most** or **contains**.
- **Starts as:** one page, with no title and no rule.
- **When you change it:** people see the new pages after you publish.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, **Pages** under the questions, and **Page** in the open question.

With the technical parts on (**Advanced**, in Settings), **Show only when** is typed as an expression, and you can also press **Edit the questions as JSON (the inputs schema)**. If you do not know what these are, you do not need them.

## Messages it sends

Changing questions sends nothing to anybody. People who have your link are not told that the form changed.

## If something goes wrong

What you may see while you change the form. Until you put it right, the top of the page says that something "needs fixing before it can be published".

| What you see | Why | What to do |
| --- | --- | --- |
| "a form needs a title" | **Form title** is empty | Type one |
| "a form needs at least one question: add one" | The form has no question | Add one |
| "a form never asks for passwords, PINs, card details or one-time codes" | The question's name is like one of those | Remove the question. A form may not ask for them |
| "looks like a private number: choose which under Personal data, so it is locked away" | It asks for something like a BVN or an account number | Choose the kind under **Personal data** |
| "may be asked only on a link or members form, or a public form with verify on" | Anybody could open the form and be asked for a BVN, a NIN or something like it | Remove the question. Or choose a code under **Check who they are**, or another choice under **Who can fill it in** |
| "Letters, digits and _, starting with a letter." | The **Name** has a space or a sign | Change it |
| "Another question has that name." | Two questions have the same **Name** | Change one |
| "needs at least one choice" | **Choices** is empty | Type one on each line |
| "a file is at most 25 MB" | **Largest file (MB)** is too big, or less than 1 | Type 1 to 25 |
| "is on no page (put it on one, or hide it)" | The question has **On no page** | Open it and choose its **Page** |
| "page 2 has no question: put one on it, or remove the page" | That page is empty | Put a question on it, or remove the page |
| "the first page is always shown" | Page 1 has a rule | Remove the rule |
| "the condition reads" a name "which is not on an earlier page" | The rule uses a question that comes later | Move the question to an earlier page |
| "This step has a rule set up by hand. Turn on Advanced in Settings to change it." | Somebody typed the rule as an expression | Ask them, or turn on **Advanced** |
| "nested fields and lists are not in forms yet; use plain fields or a list of choices" | The question was made in JSON | Do not change it in the list. Ask the person who made it |
| "this form asks for files, and this Taskiem has nothing to check them for viruses yet." | Taking files is not on yet | Remove the **File** question |
| A new question does not show to people | You saved but did not publish | Press **Publish** |

What a person who fills in the form may see:

| What they see | What to do |
| --- | --- |
| "Please fill in" or "Please choose an answer for" and the question | Answer it. It is required |
| "Please enter a Nigerian mobile number for" the question "like 0803 123 4567." | Type a Nigerian mobile number |
| "Please check the email address for" the question | Correct the address |
| "Please enter a number for", "a whole number for", "a date for" or "a time for" the question | Type only that |
| "Please choose from the list for", or "Please choose at least one for" the question | Pick from the choices on the page |
| "Please check" the question "it is too long or holds characters a form does not take." | Write less, and take out strange signs |
| "Please enter a web address for" the question "starting https://." | Put https:// in front |
| "Please do not put card numbers, BVNs or NINs in" the question | Take the number out |
| "Please tick the box to agree:" and the words | Tick it if you agree. You cannot send the form without it |
| "Please attach" and the question | Choose a file |
| A file "is larger than" a number "MB. Please send a smaller file." | Choose a smaller one, or take the photo again at a smaller size |
| The file "is not a kind this question takes." and which kinds it takes | Send one of those kinds |
| "A form takes at most 10 files." | Send fewer |
| "Files before the last page can be at most 10 MB together. Please send a smaller file." | Send smaller files |
| "Your answers are too long. Please shorten them and send again." | Write less |
| "This page was open for a long time. Please fill it in again." | Open the link again |

## What it does not do

- You cannot copy a question or a whole form.
- You cannot hide one question alone. Only a whole page can have a rule.
- You cannot set the smallest or largest number people may type, except in JSON.
- You cannot ask for a place on the map, a photo from the camera, a barcode or a signature in these questions. A step in the middle of a workflow can ask for those.
- A form does not take payment.
- You cannot change questions in the phone app or in chat.

## Questions people ask

**How do I make a drop-down list?** Choose the type **Choice** and type more than six choices. With six or fewer, people see buttons.

**Can a person type ₦ and commas?** Yes, in **Money (naira)**.

**Can I ask for a CV?** Yes, with a **File** question that takes PDF, if taking files is on for your business.

**What is Name for? Must I change it?** No. Taskiem makes it from your question.

**Can I ask for a BVN?** Not on a form that anybody can open without a code. And ask only if you must.

**I removed a question. Did I lose the old answers?** No. Answers already sent stay with your other answers.

**Can people save a form half filled and finish later?** No. They must press **Send** to give you anything.

## Related

- Forms (`building/forms`): making a form, its link, and reading answers.
- Who can fill in a form (`building/who-can-fill-in-a-form`): codes, members, and the thank-you message.
- Ask in the middle (`building/ask-in-the-middle`): questions for one person during a job, with a photo, place or signature.
- To fill in (`building/to-fill-in`): answering a form sent to you.
- Publish a workflow (`building/publish-a-workflow`): what publishing does.
- Settings for the whole business (`settings/business-settings`): turning on **Advanced**.
