---
id: schools/family-page
title: The family's page
area: schools
also_called: [parent page, parents portal, school fees page, fees link, family link, link the school sent, fees and results page, see my child's fees, pay my child's fees, my child's balance, ask for payment plan, link has expired, send me a new link, open report card, parent login]
for: [owner, staff, family]
who_can_see: [anyone with the link the school sent]
who_can_change: []
needs: [schools, money and invoices]
on: [web, phone]
sources: [engine/publicweb/family.go, engine/publicweb/familyvoice.go, engine/publicweb/templates/clean/family.html, engine/schools/family.go, engine/schools/familyask.go, engine/schools/resultsfamily.go, engine/schools/inbox.go, engine/schools/claims.go, api/schools_family.go, web/src/pages/SchoolFamily.tsx, web/src/pages/Schools.tsx, mobile/lib/school/students_page.dart, engine/db/migrations/00216_school_family_page.sql]
verified: 9e61d4cf4
---

# The family's page

## What it is

The family's page shows a parent what they owe the school for each of their children, and how to pay. It also shows receipts, and results when the school has published them.

A parent opens it from a link the school sends. There is no password and nothing to install.

This is there once **Schools** is turned on at the school.

## When to use it

- You are a parent and want to know what is left to pay, or where to pay it.
- You want to see your child's result or a receipt.
- You paid cash and want to tell the school.
- You cannot pay all at once and want to ask for a plan.
- You work at the school, and a parent asks what they will see.

## Words you will see

- **Balance**: what is left to pay for the child now.
- **Family credit**: money paid that no invoice counts yet. It counts towards the next one.
- **Account number**: a bank account for one child's fees only.
- **Still due**: what is left on one term's invoice.
- **Valid** and **Voided**: whether a receipt still stands.
- **Payment plan**: paying in parts, on days the school agreed to.

## Where to find it

- **Parents, on any phone or computer:** press the link in a message from the school. It comes on WhatsApp, Telegram or SMS. Every message about fees or results has a new link.
- **School staff, web:** in the menu, choose **Schools**, then **Families**, and press **Send a link**. Then press **Open the family page**. Take care: **Send a link** also sends the guardians a message. There is no way to look without sending one.
- **School staff, phone:** you send the link from the student's page. You do not see the page itself there.
- **Chat:** a parent cannot open it by typing. The link is in the school's message.

## Who can use it

**To open it:** anyone who has the link, until it ends. It shows children's names, fees and results, so do not send it to other people.

**To send a link:** an owner, an admin, an operator and the bursar.

A family sees only its own children.

The page, messages to families, and **Ask by voice** may not be on yet for every school.

## How to

### For a parent: see what you owe

**On the web**

1. Open the link from the school's message.
2. If you have more than one child, press the child's name at the top.
3. Look at **Balance**.
4. Go down to see each term: what the fees are for, what is paid and what is **Still due**. Receipts are below.

**On the phone**

It is the same page. Press the link in the message and it opens in your browser.

**What happens next:** nothing changes by looking. Open the same link again until its last day. The day is at the top of the page.

**To undo it:** there is nothing to undo.

### For a parent: pay the fees

**On the web**

1. Press the child's name. Each child has their own account number.
2. Under the child's **account number**, press **Copy**.
3. In your bank app, send the money to that number.
4. Before you confirm, check that the name your bank shows is the same as on the page.

If the child has no account number, press **Pay this invoice by transfer or card** under the term. A new page opens where you pay.

**On the phone**

Do the same on the page in your phone's browser.

**What happens next:** the money counts on that child's fees by itself, the oldest term first. Open the page again to see the new balance and the receipt. You can pay a part.

**To undo it:** the page cannot take a payment back. If you sent too much or to the wrong child, speak to the bursar.

### For a parent: ask a question

The page can answer how much you owe, when the fees are due, and if a result is out.

**On the web**

1. Under **Ask a question**, type it, such as "How much do I still owe?" You can write in Pidgin.
2. Press **Ask**.
3. If you see **Ask by voice**, you can press it, ask, and press **Stop and ask**. One minute at most.

**On the phone**

It is the same page.

**What happens next:** the answer shows at once, with the account number to pay into. The school is not told what you asked.

**To undo it:** there is nothing to undo.

### For a parent: tell the school you paid another way

Do this only if you paid cash, by POS, or into another account.

**On the web**

1. Press the child's name.
2. Go to **I have paid some other way** and fill in the amount, the day and how you paid.
3. Press **Tell the school I have paid**.

**On the phone**

It is the same page.

**What happens next:** the school looks for the money. The balance does not change until it is found. The page then says "Found and counted", or "Not found by the school" with the school's reason. In that case you also get a message. See Families say they paid.

**To undo it:** you cannot take it back. Tell the school if you made a mistake.

### For a parent: ask to pay in parts

**On the web**

1. Press the child's name and go to **Ask for a payment plan**.
2. For each part, type the amount and the last day you will pay it. You can give up to six, the earliest day first.
3. If you like, write **A short message**.
4. Press **Ask for this plan**.

**On the phone**

It is the same page.

**What happens next:** the page shows "Waiting for the school". The school can agree, change the parts, or say no. It then sends you a message, and the answer is on the page. Until then, the fees are due as before.

**To undo it:** you cannot take it back, and you cannot send another for that child until the school decides. Speak to the school.

### For a parent: see a result

**On the web**

1. Press the child's name and go to **Results**.
2. Press **Open the report card** to see it, save it or print it.
3. Older terms are under **Earlier terms**.

**On the phone**

It is the same page.

**What happens next:** if it says "Please see the bursar to collect it", the school is holding the result until the fees are cleared. When they are, it is sent to you by itself in a new message.

**To undo it:** there is nothing to undo.

### For a parent: get a new link

**On the web**

1. Open the old link. The page says "This link has expired".
2. Press **Send me a new link**.

**On the phone**

It is the same page.

**What happens next:** the page says "If your number is on file, a new link is on its way to it." It goes only to the phone number the school has for you. If nothing comes, call the school.

**To undo it:** there is nothing to undo.

### For the school: send a family the link

This sends a message to every guardian of the family who has a phone number.

**On the web**

1. In the menu, choose **Schools**, then **Families**.
2. Find the family and press **Send a link**.
3. If you want to pass it on yourself, press **Open the family page** and copy its address.

**On the phone**

1. Tap **School**, then **Students**, and open the student.
2. Go to **Family**. Beside **Send the family page link**, tap **Send**.

**What happens next:** you see how it went, such as "Sent by SMS to 1 guardian. The link works until 3 Jan 2027."

**To undo it:** a link cannot be called back. It stops by itself on its last day.

## Every setting

There are no settings on this page. How many days a link works is **Days a link works**: on the web, **Schools**, then **Settings**; on the phone, **School settings**. It starts as 3 days, and an owner can choose 1 to 30. See Families (`schools/families`).

## Messages it sends

- **When the school presses Send a link:** the school's name, then "your family's school fees page, with each child's fees, payments and account number:" and the link.
- **When a parent presses Send me a new link:** the school's name, then "here is a new link to your family's fees page." and the link.
- **When the school decides on a plan:** the answer, with a new link.

They go on WhatsApp or Telegram if the parent gets the school's updates there, and by SMS if not. One phone number gets at most 5 messages from Taskiem in an hour.

When a parent tells the school they paid, or asks for a plan, those who work with the fees get a notice in Taskiem.

If the school does not find a payment you told it about, or a receipt you were sent no longer counts, you get a message.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "This link has expired: … Ask the school for a new link …" | Its days are over. | Press **Send me a new link**. |
| "This link no longer works." | The link is not whole. | Press it in the message again, or ask the school. |
| No new link came | The school has no number for you, or you asked too often. It is at most 3 in an hour and 10 in a day. | Call the school. |
| "No student is in this family yet." | The school has not put a child in the family. | Ask the school to check. |
| "No fees have been sent for … yet." | There is no invoice for the child. | Wait for the school's message. |
| "Give one to six instalments, each an amount and a date from today on, in date order." | A part has no amount or day, the day is past, or the days are not in order. | Put that part right. What you typed is still there. |
| "The school has not decided your last request yet." | You asked for a plan already. | Wait, or speak to the school. |
| "Too many were sent from this page in the last hour. Please try again later, or contact the school." | At most 5 payments told and 3 plans in an hour. | Try later. |
| "That is the 20 questions this link takes today. Ask the school, or try again tomorrow." | At most 20 questions in a day. | Read the answer on the page, or call the school. |
| "I can answer about Ada and Chidi. For anything else, ask the school." | You asked about a child who is not yours on this page. | Ask the school. |
| The school sent a result, but the page does not show it | You opened an older link. | Open the link in the newest message. |
| Staff see "Nobody could be reached (no phone on file, or too many messages this hour). Copy the link below to pass it on." | No message went out. | Press **Open the family page** and pass on its address yourself. |
| Staff see "Nothing was sent: their phone had as many messages this hour as one may get. …" | One number gets at most 5 in an hour. | Send it again after the hour. |

## What it does not do

- It does not need a password, and it is not an account.
- It does not let a parent change a name, a class or a phone number.
- It has no PDF of a fees receipt. Ask the bursar for that.
- It does not let you write freely to the school.
- It does not tell the time school closes, homework or attendance each day.
- It does not show another family's child.

## Questions people ask

**Do I need the Taskiem app?** No. The link opens in any browser.

**Why is there a new link each time?** Each link works only for some days, so that an old message does not show your child's details for ever.

**Can both parents open it?** Yes. Each guardian with a phone number at the school gets the messages.

**I have two children. Which number do I pay to?** Each child has their own. Press the child's name first.

**Is my card PIN needed?** Never type a password or a card PIN on this page.

**Can school staff see what I ask on the page?** The school is not told. They do see payments you tell them about and plans you ask for.

**The page says I owe, but I paid this morning.** Open it again a little later. If you paid cash or into another account, tell the school on the page.

## Related

- Families (`schools/families`): sending links, and how long they work.
- Families say they paid (`schools/families-say-they-paid`): what happens after a parent says they paid.
- Payment plans (`schools/payment-plans`): how the school decides.
- Results sent to families (`schools/results-to-families`): when results go out or are held.
- Students' account numbers (`schools/account-numbers`): where the numbers come from.
- School receipts (`schools/receipts`): checking that a receipt is real.
