---
id: building/ask-in-the-middle
title: Ask in the middle
area: building
also_called: [ask someone to fill in a form, form step, ask a customer in a workflow, ask my staff a question, ask for details later, wait for an answer, remind them to answer, send a form link, ask the person who started it, choose a saved place, question during a job]
for: [owner, staff]
who_can_see: [owner, admin, operator, builder, approver, auditor, viewer]
who_can_change: [owner, admin, builder]
needs: []
on: [web, chat]
sources: [web/src/canvas/FormEditor.tsx, web/src/canvas/PlainPickers.tsx, web/src/forms/RolePicker.tsx, web/src/builder/StepWindow.tsx, web/src/lib/forms.ts, engine/forms/delivery.go, engine/forms/service.go, engine/publicweb/hostedforms.go, engine/wd/form.go, engine/wd/devicefields.go, api/forms_chat.go, api/forms_starter.go, api/readiness.go, engine/access/access.go]
verified: 98fa5d1ab
---

# Ask in the middle

## What it is

A **workflow** is a job Taskiem does by itself. Sometimes it needs an answer from a person before it can go on. The step **Ask someone to fill in a form** asks that person, waits, and then the job goes on with the answer.

Example: a customer fills in the form of Ada's Kitchen and pays a ₦50,000 deposit. The workflow sends her a text message: "Choose your menu. Please fill it in here:" and a link. She chooses jollof rice and chicken. Then the workflow tells the cook. If she does not answer in one day, Taskiem reminds her once.

You can ask a customer, somebody on your staff, or the person who started the job.

## When to use it

- You need more details from a customer after the first form.
- Somebody on your staff must give a number, a place or a photo before the job goes on.
- You start a job from chat, and Taskiem should ask you one thing, such as which branch.

To ask for a yes or no from somebody who decides, use **Ask for approval** instead: see "An approval in a workflow" (`building/approval-steps`).

## Words you will see

- **Step**: one thing a workflow does.
- **Run**: one time the workflow does its job.
- **Role**: what a person is in your business, such as Shift manager.
- **To fill in**: the place where your staff find what a workflow asks them.
- **Reminder**: the same message again, if they have not answered.
- **Publish**: make your change live.
- **The technical parts**: extra boxes for people who write formulas. Most people leave them off.

## Where to find it

- **Web:** choose **Build**, then **Workflows**, and press the workflow. On the **Build** tab press **Add a step**, then **People**, then **Ask someone to fill in a form**.
- **Phone:** you cannot build a workflow in the app. Use your phone's browser. Your staff answer in the app.
- **Chat:** when you describe a job with `build`, say who must be asked and what.

## Who can use it

**An owner, an admin or a builder** adds and changes the step. **An owner or an admin** publishes it. An operator, approver, auditor or viewer can only look. A cashier, a shift manager and a sales person do not see workflows, but they can be asked.

The person who is asked by phone or email needs no Taskiem account.

Text messages, email, WhatsApp, Telegram and the form pages may not be on yet for every business. If none of them is on, a customer gets no link, and the job waits until the time is up. Staff can still answer under **To fill in**.

## How to

### Ask a customer for something

**On the web**

1. Open the workflow. On **Build**, press **Add a step** where the question belongs.
2. Choose **People**, then **Ask someone to fill in a form**.
3. Under **Title**, type what they must do, such as `Choose your menu`. The message starts with these words, so make them clear.
4. Under **Description**, say why you ask. They see it on the page.
5. Under **Send to**, choose **A phone number** or **An email address**. Then, under **Whose phone** or **Whose email**, choose the fact from before the step, such as "What was filled in: Phone number". The list also has facts that are not phone numbers. Choose the right one.
6. Under **Questions**, change "Your answer" to your question. Press **+ Add a question** for more.
7. Under **Wait for**, choose how long. Under **Reminders after**, choose a shorter time.
8. Press **Done**, then **Save draft**, then **Publish**.

**On the phone**

You cannot do this in the app. The steps are the same in your phone's browser.

**In chat**

Say it in the job you describe, such as `build when someone fills in the wedding form, ask them to choose the menu`. It is a draft. Look at it on the web before you publish it.

**What happens next:** each time the job comes to this step, the person gets the link. The run shows **Waiting** until they press **Send**. Then the next steps can use the answer. The link works once.

**To undo it:** press the step, then **Delete this step**, and publish. For a person who was already asked, open the run and press **Cancel run**. If they open the link, they read "This request is no longer needed. You do not need to do anything."

### Ask your staff

**On the web**

1. Add the step **Ask someone to fill in a form**, and type the **Title**.
2. Under **Send to**, choose **Members with a role**.
3. Under **Role**, choose the role. The list has all the roles of your business, with how many people hold each. "nobody yet" means that nobody would be asked, except your owners. If the role is not in the list, first give it to somebody under **Members & keys**. Then it is there.
4. Add the questions, choose the time, and press **Done**.
5. Press **Save draft**, then **Publish**.

**On the phone**

You cannot do this in the app. The steps are the same in your phone's browser.

**In chat**

Say it in the job you describe, such as `build every Friday ask the shift manager how many plates are left`. Look at the draft on the web before you publish it.

**What happens next:** everybody with the role finds it under **To fill in**, and gets a notice. Those who linked WhatsApp or Telegram are told there too. **The first answer counts.** After it, the others no longer see it. Your owners see it as well and can answer it.

**To undo it:** press the step, then **Delete this step**, and publish. Press **Cancel run** on a run that is waiting.

### Ask the person who started the job

This works only for a workflow that a person starts by hand. If it starts by itself, on a day or from a form, there is nobody to ask, and the step waits until the time is up.

**On the web**

1. Add the step **Ask someone to fill in a form**. Under **Title**, type a few words, such as `Delivery place`. They see it under **To fill in**.
2. Under **Send to**, choose **The person who started it**.
3. Keep one question, and type it in full, such as `Where should we deliver?`. In chat they read the title, and then this question. Make it a **Choice**, and type the choices. Or keep it a **Short text** and tick **Offer "Our saved places" as the answers**.
4. Press **Done**, **Save draft**, then **Publish**.

**On the phone**

You cannot do this in the app. The steps are the same in your phone's browser.

**In chat**

Say it in the job you describe with `build`. Look at the draft on the web before you publish it.

**What happens next:** if they started it in WhatsApp, Telegram or Slack, they are asked there. With 3 choices or fewer they press a button. With more, they reply with one of the words. With another kind of question, or more than one, they get a link. If they started it on the web or in the app, they find it under **To fill in**.

**To undo it:** press the step, then **Delete this step**, and publish.

### Try it before you publish

**On the web**

1. In the step's window, press **Test this step**. Or press **Test workflow** at the top.
2. Read what came out. The answers in a test are made up.

**On the phone**

You cannot do this in the app. Use your phone's browser.

**In chat**

You cannot do this by typing. Use the web.

**What happens next:** nothing is sent to anybody. To see the real message, publish the workflow and use your own phone number.

**To undo it:** there is nothing to undo.

### See what they answered

**On the web**

1. Choose **Build**, then **Activity**, and press the run.
2. Press **Ask someone to fill in a form**, then **output**. The answers are there, between other words that Taskiem keeps with them.

Phone numbers and other personal answers are hidden. An owner can press **Reveal personal data**.

**On the phone**

The app does not show them. Use your phone's browser.

**In chat**

You cannot see them by typing. Use the web.

**What happens next:** nothing changes. If you want to read answers easily, add a step after it that sends them to you or puts them in a table.

**To undo it:** there is nothing to undo.

## Every setting

These are in the step's window, on the web. They count for new runs after you publish. People who were already asked keep the old question and the old time. **Name** and **Run only when** are the same for all steps: see "A step's window" (`building/step-window`).

### Title

- **What it does:** says what the person must do. It is in the message, on the page and under **To fill in**.
- **Choices:** any short words. It cannot be empty.
- **Starts as:** "Tell us more".
- **When you change it:** new messages use the new words.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

### Description

- **What it does:** one or two sentences under the title, on the page.
- **Choices:** any words, or empty. It is not in the text message.
- **Starts as:** empty.
- **When you change it:** new requests show it.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

### Send to

- **What it does:** says who is asked.
- **Choices:** the table below.
- **Starts as:** **A phone number**, with nobody chosen yet.
- **When you change it:** the boxes under it change.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

| Choice | Who is asked | How they are asked |
| --- | --- | --- |
| **A phone number** | The person whose number you choose under **Whose phone** | A link by text message |
| **An email address** | The person whose email you choose under **Whose email** | A link by email |
| **Members with a role** | Everybody in your business with the **Role** you choose | **To fill in**, a notice, and WhatsApp or Telegram if they linked it |
| **The person who started it** | The person who started this run by hand | In the chat they used, or under **To fill in** |

### Send the link by

- **What it does:** says how the link goes out.
- **Choices:** **SMS**, **Email**, or both. With both, Taskiem uses the first one that it has an address for. If this month's text messages are used up, it tries the email.
- **Starts as:** both ticked.
- **When you change it:** with only **Email** ticked, a person with only a phone number gets nothing.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, only for a phone number or an email address.

### Ask for a code sent to them before they answer

- **What it does:** the person must type a 6-digit code that goes to the same phone or email. So somebody who only got the link passed on cannot answer.
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** the next people who are asked need a code.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, only for a phone number or an email address. Your staff sign in, so they need none.

### Questions

- **What it does:** what you ask.
- **Choices:** the same kinds of question as on a form: see "Form questions" (`building/form-questions`). At least one.
- **Starts as:** one **Short text** called "Your answer", which people may leave empty. Tick **Required** if you need it.
- **When you change it:** steps after this one that used an old question need to be chosen again.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

You cannot add a question for a place, a photo, a scanned code or a signature here. Some ready-made workflows have one. It shows by its own name, **Place**, **Photo**, **Scan** or **Signature**, and it stays as it is when you change the other questions.

Do not use a **File** question for your staff: they cannot send files under **To fill in**. Taskiem tells you so before you publish.

### Offer "Our saved places" as the answers

- **What it does:** the person chooses one of the places your business saved, such as "Yaba branch".
- **Choices:** ticked or not.
- **Starts as:** not ticked.
- **When you change it:** new requests offer the places, up to 20.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, only for **The person who started it**, with exactly one **Short text** question.

### Fill in answers from the run

- **What it does:** puts an answer you already have in the box. The person can change it.
- **Choices:** for each question, a fact from before the step, or nothing.
- **Starts as:** nothing.
- **When you change it:** new requests come with the answer in the box.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window. Press **Fill in answers from the run** to open it.

### Wait for

- **What it does:** how long the step waits for the answer.
- **Choices:** 15 minutes, 30 minutes, 1 hour, 2 hours, 6 hours, 12 hours, 1 day, 2 days, 3 days or 1 week.
- **Starts as:** **One week**.
- **When you change it:** people see the new time as "open until".
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

### Reminders after

- **What it does:** asks one more time if they have not answered. A customer gets the link again. Your staff get another notice.
- **Choices:** the same times. It must be shorter than **Wait for**.
- **Starts as:** **No reminder**.
- **When you change it:** new requests use it.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

### If nobody answers in time

- **What it does:** says what happens when the time is up.
- **Choices:** **Fail the step**: the job stops there and shows as failed. **Carry on without the answers**: the next steps go on, and the answers are empty.
- **Starts as:** **Fail the step**.
- **When you change it:** new runs use it.
- **Who can change it:** an owner, an admin or a builder.
- **Where:** web, in the step's window.

**With the technical parts on.** If you do not know what a formula is, you do not need this part. An owner or an admin turns it on in **Settings**, **Secrets & settings**, **Advanced**, **Show the technical parts**.

| Box | What changes |
| --- | --- |
| **Phone (expression)**, **Email (expression)** | You type a formula, such as `=trigger.body.phone` |
| **Wait for** | You type a time, such as `36h` or `7d` |
| **Reminders after** | You type more than one time, with commas, such as `24h, 60h` |
| **Carry on (output timed_out: true)** | The next steps can read whether the time was up |
| **Edit the configuration as JSON** | All of it as code. This is where a question for a place, photo, scan or signature is added |

## Messages it sends

- **To a phone:** the business's name, then "Choose your menu. Please fill it in here:" and the link.
- **To an email:** the same words, with the title as the subject.
- **As a reminder:** "Reminder: Choose your menu. Please fill it in here:" and the link.
- **If you ask for a code:** the 6 digits, when they press **Send code**.
- **To your staff:** a notice "To fill in:" and the title, and the same in the WhatsApp or Telegram they linked. A reminder is a notice "Reminder, to fill in:" and the title.
- **To the owners, if the link could not be sent:** a notice "Nobody was asked:" and the title, with the reason. It comes once a day at most for each step.
- **After they answer:** nothing. They read "Your answers have been sent to" your business, on the page.

Each text message counts in your plan's messages for the month.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "to is exactly one of phone, email, role, member, link or starter" | You have not chosen who is asked | Choose under **Whose phone**, **Whose email** or **Role**, or choose **The person who started it** under **Send to** |
| "a form step needs a title" | **Title** is empty | Type it |
| "a form step needs questions: a schema with properties" | There is no question | Press **+ Add a question** |
| "a reminder is a duration shorter than the timeout" | The reminder is not shorter than the wait | Choose a shorter one |
| "asks for a location: say why in one sentence" | A question for a place, photo, scan or signature has no reason | Add the reason, in the code of the step |
| The run says **Waiting** for a long time | They have not answered yet | Call the person, or press **Cancel run** |
| "The link could not be sent: the phone number is not one Taskiem can send a text to.", on the run | The number is wrong, or it is not a Nigerian mobile | Press **Cancel run** and start again with the right number |
| "The link could not be sent: this month's text messages are used up.", on the run | Your plan has no more texts this month. Taskiem goes on trying until the time is up | Choose a bigger plan, or call the person |
| The customer says no message came | Texts are not on, or the phone was off | Open the run. If the link could not be sent, it says why |
| No staff member sees the question | Nobody has the role | Look at your team's roles, then choose the role again |
| The run failed after some days | Nobody answered in time | Start it again, or choose **Carry on without the answers** |

What the person who opens the link may see:

| What they see | What it means |
| --- | --- |
| "Thank you. This has been answered already." | The answer was sent. One answer is taken |
| "This request is no longer needed. You do not need to do anything." | The job was cancelled |
| "This request has expired. If you still need to answer it, please contact" the business | The time is up |

## What it does not do

- It does not tell you when a phone was off and the text did not arrive.
- It does not let you send the question again by hand. Use a reminder.
- It does not take more than one answer.
- It does not send the link on WhatsApp to a customer. It goes by text message or email.
- The phone app has no place to add the step.

## Questions people ask

**What happens to the rest of the job while it waits?** The steps after it wait. Steps on another line go on.

**Can the customer change the answer after sending?** No. They must tell you.

**Can I ask two people?** Add two steps, one for each person. Or choose a role: then the first person who answers is enough.

**How many questions can I ask?** Ask only what you need, because people stop when it is long. In chat, only one question with choices can be answered.

**Does my staff member pay for the message?** No.

**Is this the same as an approval?** No. This one collects answers. An approval asks for a yes or no, and it keeps who decided.

## Related

- To fill in (`building/to-fill-in`): what the person who is asked sees and does.
- Form questions (`building/form-questions`): every kind of question.
- An approval in a workflow (`building/approval-steps`): asking for a yes or no.
- Every kind of step (`building/steps`): the other steps.
- A step's window (`building/step-window`): **Name**, **Run only when** and testing.
- One-time form links (`building/one-time-form-links`): links you make and send yourself.
- Saved things (`paying/saved-things`): saving your places.
