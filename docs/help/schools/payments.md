---
id: schools/payments
title: Record a payment at the desk
area: schools
also_called: [post a payment, payments and cash, record cash, cash at the desk, cash posting, school fees in cash, POS payment for fees, transfer to the school account, bursar records payment, parent paid cash, payment waiting for a second person, declined payment, wrong payment recorded]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, money and invoices]
on: [web, phone, chat]
sources: [web/src/pages/SchoolPayments.tsx, web/src/lib/schoolPayments.ts, web/src/pages/SchoolReceipts.tsx, web/src/pages/Approvals.tsx, web/src/pages/Invoices.tsx, mobile/lib/school/school_money.dart, mobile/lib/school/students_page.dart, mobile/lib/school/school_words.dart, mobile/lib/school/school_tab.dart, api/schools_cash.go, api/chat_school_words.go, api/chat_actions.go, api/whatsapp_school_approvals.go, engine/schools/cash.go, engine/moneylog/undo.go, engine/lang/messages/en.json, engine/access/access.go]
verified: bdc756d52
---

# Record a payment at the desk

## What it is

A parent pays fees in cash, by POS, or by transfer to the school's own bank account. You record it here for the child. Taskiem takes it off what the child owes, the oldest invoice first, and makes a receipt.

Money paid into the child's own account number is counted by itself. Do not record it again.

This is there once **Schools** is turned on.

## When to use it

- A parent hands cash to the bursar.
- A parent pays on the school's POS machine.
- A parent sent a transfer to the school's main account, and you have seen it arrive.
- You want to see what was recorded, what still waits, and what was declined.

## Words you will see

- **Posting**: one payment you recorded.
- **Waiting for a second person**: a big payment. It does not count until somebody else approves it.
- **Posted**: it counts on the child's fees.
- **Declined**: the second person said no. It does not count.
- **Credit**: what is left when the payment is more than the child owes. It pays the next invoice.
- **Admission number**: the child's number at your school, such as GCA/001.

## Where to find it

- **Web:** in the menu, choose **Schools**, then the **Payments** tab. Or open a student, go to **Receipts** and press **Post a payment**.
- **Phone, to record:** tap the **School** tab, then **Students**, then the student, then **Record cash**.
- **Phone, to see them:** tap **School**, then **Payments and cash**.
- **Chat:** write it to Taskiem. Or in the menu, choose **School**, then **Record a payment**, which opens the page on the web.

## Who can use it

**To record a payment:** an owner, an admin, an operator and the bursar.

**To see the payments:** those four, and an auditor, a viewer, an exam officer and a head teacher. They see no form to record one.

**To approve or decline one that waits:** an owner, or someone with a role of your own that may approve for the school. Nobody can approve a payment they recorded themselves.

**Others:** a cashier sees "You do not have access to this. An owner can give it to you, under Team." In chat, a person who may not record is told "You can't record school fees or send reminders" and to ask the owner. The person at the gate sees only the gate.

Names may be hidden, as **C•••**, for people who may not see personal details.

## How to

### Record a payment

Count the money, or see that the transfer arrived, before you record it. Check the child and the amount too.

**On the web**

1. In the menu, choose **Schools**, then **Payments**.
2. Under **Post a payment**, type the child's **Student (admission number)**. After two letters or figures, the children who match show under the box: choose one. An owner can type a name here too. Below the form you see whose number it is, with the class. The name is hidden, as **C•••**, if you may not see names.
3. Type the **Amount (₦)**.
4. Choose **How it was paid**: **Cash**, **Transfer to the school's account**, **POS** or **Another way**.
5. If it was not today, choose the **Date paid**.
6. If you like, write a **Note**, such as "Paid by her uncle".
7. Press **Post the payment**.

**On the phone**

1. Tap **School**, then **Students**, then the child.
2. Tap **Record cash**. The sheet says how much is still to pay.
3. Type the amount under **How much?**
4. Choose **Cash**, **Transfer**, **POS** or **Other**.
5. Under **Paid**, choose **Today** or **Yesterday**. For an older day, use the web.
6. Tap **Post the payment**.

**In chat**

1. Write who paid, how much and how. For example: "Ada Obi paid 20k cash for school fees". The admission number works too: "GCA/001 paid 20k transfer".
2. If two children share the name, Taskiem lists them. Reply with the number.
3. If you did not say how, Taskiem asks "Cash, transfer or POS?"
4. Read what Taskiem says back: the amount, the child, the class and what they owe now.
5. Reply **yes** or tap **Yes**. Reply **no** to stop: nothing is recorded, and you can write it again as it was.

**What happens next:** a small payment counts at once. The web says, for example, "₦20,000 posted: ₦20,000 towards INV-0002 (receipt RCT-2026T1-0002)." If the payment is more than the child owes, the page says how much is kept as credit. In a school where brothers and sisters share, the rest first pays what they owe.

A big payment waits. You see that it "waits for a second person to approve it". Nothing counts and there is no receipt until they do.

**To undo it:** see "Undo a payment recorded by mistake".

### Approve or decline a payment that waits

The person who recorded it cannot decide. Ask to see the cash, the POS slip or the bank alert first.

**On the web**

1. In the menu, choose **Approvals**.
2. Go to **School postings and discounts** and read the payment.
3. Press **Approve**. Or press **Decline**, write why, and press **Decline it**.

**On the phone**

1. Tap **School**, then **Payments and cash**, then **Waiting**.
2. Tap the payment.
3. Tap **Approve** with the amount. Or tap **Decline**, write why, and tap **Decline it**.

**In chat**

1. Write "approvals" to Taskiem. If you linked WhatsApp or Telegram, the request also comes to you there.
2. Tap **Approve** or **Reject** under the payment. Chat does not ask for a reason: tell the person yourself why you rejected it.

**What happens next:** approved, it counts on the child's fees and gets its receipt. Declined, nothing changes on the fees. The person who recorded it gets a notification, with your reason.

**To undo it:** a decision cannot be changed. An approved payment can be undone on the invoice. A declined one can be recorded again.

### See what was recorded

**On the web**

1. Choose **Schools**, then **Payments**.
2. Go to **Postings**. Beside **Show**, choose **All**, **Waiting**, **Posted** or **Declined**.
3. Read the row: the amount, the day, the child, how it was paid, the receipt, and who approved or declined it.

**On the phone**

1. Tap **School**, then **Payments and cash**.
2. Tap **All**, **Waiting**, **Posted** or **Declined**.
3. Tap a payment to see its invoice, its receipt, who recorded it, who decided and why. **Open the student's page** is at the bottom.

**In chat**

Write "today's collections". Taskiem says what came in for school fees today, how it was paid, and how much waits for a second person.

**What happens next:** nothing changes. The list also shows discounts that wait or were decided.

**To undo it:** there is nothing to undo.

### Undo a payment recorded by mistake

You take the payment off the child's invoice. Its receipt is then **Voided**.

**On the web**

1. Open the student, and press the invoice's number.
2. Go to **Payments** and press **Undo** beside the payment.
3. Read the question and press **Undo payment**.
4. If the money never came in, take it out too: open **Schools**, then **Payments**, and under the payment press **Open the money**. Press **Added by mistake? Take it out**, then **Take it out**.

**On the phone**

1. Open the student, then the invoice.
2. Under **Payments**, tap **Undo** beside the payment, then **Undo payment**.
3. If the money never came in, take it out too: open **Transactions** from the **Today** tab and tap the payment. Tap **Added by mistake? Take it out**, then **Take it out**.

**In chat**

You cannot do this in chat.

**What happens next:** the child owes that money again. If the family was sent the receipt, they get one message that it no longer counts, and what is left to pay. The money itself goes to **To match**. If it was for another child, match it to that child's invoice there (`invoices/match-money-to-invoices`). If it was typed twice, or the amount was wrong, take it out, then record the right payment. It stays in **Transactions** as **Reversed**, and the school's payments say **Undone**.

**To undo it:** match the money to the invoice again. It gets a new receipt. Money that was taken out cannot be brought back: record it again.

## Every setting

### How it was paid

- **What it does:** says how the parent gave the money.
- **Choices:** **Cash**, **Transfer to the school's account** (the phone says **Transfer**), **POS**, or **Another way** (the phone says **Other**).
- **Starts as:** **Cash**.
- **When you change it:** the payment shows that way in the list, and in how parents paid.
- **Who can change it:** whoever records the payment. It cannot be changed after.
- **Where:** on the web, on the phone, and in the words you write in chat.

### Date paid

- **What it does:** says the day the parent paid. It is the day on the receipt.
- **Choices:** on the web, any day up to today. On the phone, **Today** or **Yesterday**. In chat, always today.
- **Starts as:** today.
- **When you change it:** the receipt has that day.
- **Who can change it:** whoever records the payment.
- **Where:** on the web and the phone.

### Note

- **What it does:** keeps a few words with the payment, for the school. The second person sees it.
- **Choices:** at most 200 characters.
- **Starts as:** empty. In chat, if you say that a parent paid for the child, the note says who paid.
- **When you change it:** it cannot be changed after the payment is recorded.
- **Who can change it:** whoever records the payment.
- **Where:** on the web and the phone.

An owner sets the amount at which a payment waits for a second person. See When a second person must approve (`schools/second-person`).

## Messages it sends

**To the second person:** a big payment waits for them in **Approvals**. If they linked WhatsApp or Telegram, they also get it there with **Approve** and **Reject**.

**To the person who recorded it:** a notification in Taskiem, such as "Approved: a cash posting of ₦120,000 for DEMO/025", or "Declined", with the reason.

**To the family:** recording a payment sends nothing by itself. The receipt goes out only if the school turned on the ready-made workflow for receipts. If it did not, **Payments** says "Families are not being sent receipts", with the way to turn it on. See School receipts (`schools/receipts`).

When a payment is undone, a family that was sent its receipt is told once. The payment always shows on the family's page.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Say which student paid (their admission number)." | The student is empty. | Type the admission number. |
| "No student has the admission number …" | No child has that number. | Check the number under **Students**. |
| "The amount is in naira, at least ₦1." | The amount is empty or has letters. | Type figures, such as 25,000. |
| "The date is in the future." | The day has not come yet. | Choose today or an earlier day. |
| "The note is up to 200 characters." | The note is too long. | Make it shorter. |
| "this payment was already recorded as … look at the school's payments before you post another" | Your network failed and you pressed again with a different amount or child. The first one was recorded. | Look at the list before you do anything. |
| "waits for a second person to approve it" | The amount is at or above what the owner set. Smaller payments for the same child since the term started count towards it too. | Ask the second person to look at **Approvals**. |
| "the person who asked cannot decide their own request: a second person approves or declines it" | You recorded it. | Ask somebody else who may approve. |
| "the request was decided already" | Somebody approved or declined it before you. | Look at **Payments**. |
| "say why it is declined" | No reason was given. | Write a reason, at most 300 characters. |
| In chat, "I can't find a student called …" | The name is not on the list. | Use the admission number. |
| In chat, "That payment names more than one child, so nothing was recorded." | You named two children. | Write one payment for each child. |
| "This money was already sent back, so it cannot be undone." | The payment was already reversed. | Nothing more to do. |

## What it does not do

- It does not take money, and it does not read your POS machine. It only records what you already received.
- It does not check with your bank that a transfer arrived.
- It does not search by a name that is hidden from you. Type the admission number, or start from the student's page.
- It does not let you change a recorded payment.
- It does not send the receipt to the parent by itself.
- It is not for shop sales or other income.

## Questions people ask

**The parent paid into the child's own account number. Do I record it?** No. It counts by itself. If you record it too, it counts twice.

**Can one payment be for two children?** Record one for each child, or let an owner turn on sharing between brothers and sisters (`schools/account-numbers`).

**The child has no invoice yet. Can I record money?** Yes. It is kept as credit and pays the next invoice.

**How do I know a payment waits?** It says **Waiting for a second person** in the list.

**How long can it wait?** Until somebody decides. The buttons in a chat message stop working after about a day. The person can write "approvals" to get new ones.

**Can I say it with my voice?** Yes. Say who paid, how much and how. When the child and the amount are clear, Taskiem records it at once without asking first. So say it clearly and read what it recorded.

**Where do I print the receipt?** Under **Schools**, **Receipts**.

## Related

- When a second person must approve (`schools/second-person`): the amounts, and who decides.
- School receipts (`schools/receipts`): find, print and check a receipt.
- Students' account numbers (`schools/account-numbers`): payments that count by themselves.
- Families say they paid (`schools/families-say-they-paid`): when a parent tells you on the family's page.
- Match money to invoices (`invoices/match-money-to-invoices`): after you undo a payment.
- School in chat (`schools/school-in-chat`): more you can write.
