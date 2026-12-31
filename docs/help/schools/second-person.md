---
id: schools/second-person
title: When a second person must approve
area: schools
also_called: [second person, approve cash, cash approval, cash threshold, discount threshold, two people, maker checker, waiting for approval, pending payment, school postings and discounts, decline a cash posting, who can approve, payment is waiting]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner]
needs: [schools, two people who may act]
on: [web, phone, chat]
sources: [web/src/pages/Approvals.tsx, web/src/pages/SchoolPayments.tsx, web/src/pages/Schools.tsx, web/src/pages/SchoolFees.tsx, web/src/lib/schoolPayments.ts, web/src/lib/schoolFees.ts, web/src/Bell.tsx, mobile/lib/school/school_money.dart, mobile/lib/school/school_setup.dart, mobile/lib/chat/alerts.dart, api/schools_cash.go, api/chat_alerts.go, api/whatsapp_school_approvals.go, engine/schools/cash.go, engine/schools/invoiceterm.go, engine/schools/fees.go, engine/access/access.go]
verified: 9e61d4cf4
---

# When a second person must approve

## What it is

One person records something about school money, and another person must agree before it counts. An owner chooses the amounts. For example, all cash of ₦50,000 or more waits for a second person.

It is there once **Schools** is turned on. No second person is needed until an owner sets an amount.

## When to use it

- You do not want one person alone to post a big cash payment.
- You do not want one person alone to give a big discount.
- A payment, a discount or an invoice says that it waits, and you want to know why.
- You were asked to approve something, and must answer.

## Words you will see

- **Cash threshold**: the amount from which money taken at the desk needs a second person.
- **Discount threshold**: the amount from which a discount needs a second person. On the phone it is **Discounts at or above**.
- **Posting**: a payment that somebody recorded by hand.
- **School postings and discounts**: the list of what waits, on **Approvals**.
- **Waiting**: recorded, but not counted yet.
- **Posted** or **Applied**: approved, and it counts now.
- **Declined**: a second person said no. Nothing changed.

## Where to find it

- **Web, to answer:** in the menu, choose **Approvals**. Look under **School postings and discounts**. On a small screen, press **Menu** at the bottom first.
- **Web, to follow a request:** choose **Schools**, then **Payments**, and go to **Postings**. Under **Show**, choose **Waiting**.
- **Web, to choose the amounts:** choose **Schools**, then **Settings**.
- **Phone, to answer or follow:** tap the **School** tab, go down to **Go to**, tap **Payments and cash**, and tap **Waiting**.
- **Phone, to choose the amounts:** tap the **School** tab, then **School settings**. Look under **A second person**.
- **Chat:** the request comes to you with buttons. In WhatsApp or Telegram, type `approvals` to see what waits.

## Who can use it

**An owner** answers requests. So can somebody whose role the owner made with **school.approve** in it. **Nobody can answer their own request**, not even an owner.

**Only an owner** chooses the amounts. Others who open the settings can look, but not change them.

**An admin, an operator and a bursar** can ask: they record payments and give discounts. They see their request on **Payments**, but have no buttons to answer it.

**An auditor, a viewer, an exam officer and a head teacher** see the list on **Payments**, and nothing more.

**A teacher and the person at the gate** do not see it.

**If your school has only one owner**, nobody can approve what that owner records. Give a second person the right first: make a role with **school.approve** in it, under **Settings**, then **Team**, and give it to somebody you trust (see `team/make-your-own-role`). That person can then answer what waits already, too.

WhatsApp and Telegram may not be on yet for every business, and each person must link their own number. If they are off, use the web or the phone app.

## How to

### Approve or decline a request

When you approve, it counts at once. There is no button to take it back.

**On the web**

1. In the menu, choose **Approvals**.
2. Under **School postings and discounts**, read what is asked, for which student, by whom, and the note.
3. Press **Approve**. Taskiem does not ask again.
4. To say no, press **Decline**. Fill in **Why**, and press **Decline it**.

**On the phone**

1. Tap the **School** tab, then **Payments and cash**, then **Waiting**.
2. Tap the request. It says "You are the second person".
3. Tap **Approve** with the amount on it.
4. To say no, tap **Decline**. Write why, and tap **Decline it**.

**In chat**

1. In the Taskiem app, a card shows the request. Tap **Approve** or **Decline**. On the web's chat, press **Open the request** instead.
2. In WhatsApp or Telegram, you get "Approval needed" with what is asked. Tap **Approve** or **Reject**.
3. The buttons work for 24 hours. The request itself stays. Type `approvals` to get new buttons.

**What happens next:**

- **Cash or another payment at the desk** counts towards the student's fees, and a receipt is made.
- **Money matched by hand** counts towards the invoice.
- **A discount** is given, and comes off the student's draft and next invoices. If the term's invoice was sent already, it does not change. The request says so before you approve, with the invoice's number. To take the discount off that invoice too, open the invoice and choose **Amend**.
- **A discount on a sent invoice** changes that invoice. The family is told of the change.
- **A term invoice with a big discount** is made. It is sent to the family if the person who asked chose to send.
- **Declined**: nothing counts and nothing changes.
- The person who asked sees the answer in the bell on the web. If you declined on the web or the phone, they see why. **Reject** in WhatsApp or Telegram asks no reason. They see that none was given and that they should ask you, so tell them yourself.

**To undo it:** an answer cannot be changed. If you approved by mistake, put right the payment, the discount or the invoice itself. If you declined by mistake, the person asks again.

### Follow something you asked for

**On the web**

1. In the menu, choose **Schools**, then **Payments**. Go to **Postings**.
2. Under **Show**, choose **Waiting**, **Posted** or **Declined**. Each row says who answered, and why it was declined.

**On the phone**

1. Tap the **School** tab, then **Payments and cash**.
2. Tap **Waiting**, **Posted** or **Declined**, and tap the row.

**In chat**

You cannot follow your request by typing.

**What happens next:** nothing changes. While it waits, the money is not on the child's fees, and the family is not told. Do not record it again, or there will be two.

**To undo it:** you cannot take back your own request. Ask the second person to decline it.

### Choose when cash needs a second person

**On the web**

1. In the menu, choose **Schools**, then **Settings**. Go to **Cash threshold**.
2. Choose **A second person at or above an amount**.
3. Type the **Cash threshold (₦)**, such as 50000. Take care with 0: here it means **every** posting waits. (For discounts, 0 means none waits.)
4. Press **Save the cash threshold**.

**On the phone**

1. Tap the **School** tab, then **School settings**.
2. Under **A second person**, tap **Cash at or above**.
3. Type the amount and save. Leave it empty for never. If you type 0, every posting waits.

**In chat**

You cannot choose it by typing.

**What happens next:** it counts for the next payment that is recorded. What waits already still needs an answer. Nobody is told.

**To undo it:** choose **No second person needed for cash postings** and save.

### Choose when a discount needs a second person

**On the web**

1. In the menu, choose **Schools**, then **Settings**. Go to **Discount threshold**.
2. Type the **Threshold (₦)**, such as 20000. Type 0 for none.
3. Press **Save the threshold**.

**On the phone**

1. Tap the **School** tab, then **School settings**.
2. Under **A second person**, tap **Discounts at or above**.
3. Type the amount and save. Type 0 for never. The row then shows **Never needed**.

**In chat**

You cannot choose it by typing.

**What happens next:** it counts for the next discount. What waits already still needs an answer. It also counts for a discount you gave before: if that discount is as big as the amount, the child's next term invoice waits for a second person. A discount that a second person approved does not wait again. Nobody is told.

**To undo it:** set it to 0 and save.

## Every setting

### Cash threshold

- **What it does:** money taken at the desk of this amount or more waits for a second person. It is the same for cash, a transfer, a card machine and any other way recorded by hand. It also counts for money entered by hand and matched to a school invoice.
- **Choices:** none, or any whole number of naira. 0 makes every posting wait.
- **Starts as:** no second person needed.
- **When you change it:** it counts from the next payment. Smaller amounts recorded for one student are added together, so a few small ones can wait too.
- **Who can change it:** an owner.
- **Where:** web, **Schools**, **Settings**. Phone, **School settings**, **Cash at or above**.

### Discount threshold

- **What it does:** a discount worth this much or more waits for a second person. A percent is counted in naira first, from the student's fees for the current term.
- **Choices:** none, or a whole number of naira. 0 means none.
- **Starts as:** none.
- **When you change it:** it counts from the next discount and the next term invoice.
- **Who can change it:** an owner.
- **Where:** web, **Schools**, **Settings**. Phone, **School settings**, **Discounts at or above**.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| Everybody who may approve, but not the person who asked | A card in the Taskiem chat, and WhatsApp or Telegram if they linked it | Something waits | "Approval needed: a cash posting · ₦60,000", with the student's admission number and class, and who asked |
| The person who asked | The bell on the web | It is approved | "Approved: a cash posting of ₦60,000 for SUN/007" |
| The person who asked | The bell on the web | It is declined | "Declined: a discount of ₦25,000 for SUN/001", with why |

The family is not told that something waits, or that it was declined.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Cash posting of ₦60,000 for SUN/007 (Primary 2) is recorded and waits for a second person to approve it. It is not on the child's fees until then." | Nothing went wrong. Do not record it again. Ask an owner to answer. |
| "You asked for this, so a second person decides it." | You recorded it, so another person must answer. |
| "The person who asked cannot decide their own request: a second person approves or declines it." | The same. |
| "The request was decided already (posted)" or "(declined)" | Somebody else answered first. |
| "That request was already answered from this chat." | You answered it before. |
| "That button is not valid any more. Send approvals for what is waiting for you." | The button is old. Type `approvals`. |
| "Say why it is declined." | Write a reason. |
| "First Term 2026/2027 is no longer the current term." | The term changed while the invoice waited. Decline it, and invoice the student in the new term. |
| "The student has no guardian to send the invoice to." | Add a guardian with a phone number, then approve. |
| "The threshold is a whole number of naira." | Type 50000, not 50,000.50. |

### Nobody gets the WhatsApp message

The person who approves must link their own number to Taskiem. They can always answer on the web or in the phone app.

### The bursar's Approvals page shows no school part

That is right. Only people who may approve for the school see it. The bursar follows requests on **Schools**, **Payments**.

## What it does not do

- It does not hold money that comes in by itself, such as a transfer to a student's account number.
- It does not hold payment plans, clearance or results. Those have their own rules.
- It does not need more than one second person.
- It does not run out. A request waits until somebody answers it.
- It does not remind the second person again by itself.

## Questions people ask

**I set ₦50,000. Does exactly ₦50,000 wait?** Yes. That amount or more.

**Can two owners approve each other?** Yes. One asks and the other answers.

**The parent wants a receipt now, but the cash waits.** The receipt is made when a second person approves. Ask them to do it now, on their phone or in WhatsApp.

**Does the second person need to be in the school?** No. They can answer from anywhere.

**Is this the same as approving payments the business makes?** No. That is for money that goes out. This is for school money that comes in, and for discounts. Both are on the **Approvals** page.

## Related

- Record a payment at the desk (`schools/payments`): record cash at the desk.
- Discounts and optional items (`schools/discounts-and-options`): give a discount.
- Invoice the term (`schools/invoice-the-term`): invoices with big discounts.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): a discount on an invoice that was sent.
- Cards that need you (`chat/cards-that-need-you`): the cards in the chat.
