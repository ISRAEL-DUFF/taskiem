---
id: schools/families-say-they-paid
title: Families say they paid
area: schools
also_called: [parent says they paid, I have paid some other way, family says it paid, payment claim, parent claim, proof of payment from parent, paid to the old school account, paid cash to teacher, find a parent's payment, dismiss a claim, teller number, tell the school I have paid]
for: [owner, staff, family]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, money and invoices]
on: [web, phone]
sources: [web/src/pages/SchoolFamily.tsx, web/src/lib/schoolFamily.ts, web/src/pages/Invoices.tsx, api/matching.go, mobile/lib/school/claims.dart, mobile/lib/school/students_page.dart, mobile/lib/chat/invoice_match.dart, api/schools_family.go, engine/schools/claims.go, engine/schools/receipts.go, engine/schools/inbox.go, engine/matching/claims.go, engine/publicweb/family.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Families say they paid

## What it is

Sometimes a parent pays school fees in a way Taskiem cannot see: cash at the school, a POS, or a transfer to another account of the school. On the family's page, the parent can tell the school: "I have paid some other way".

This is not a payment. The child's fees do not change. The school looks for the money, and counts it when it is found.

This is there once **Schools** is turned on.

## When to use it

- A parent says "I have paid", but the fees still show as owing.
- You want to see what parents have told the school, and find the money.
- You looked and there is no such payment.
- You are a parent, and you paid cash, by POS or into another account.

## Words you will see

- **I have paid some other way**: the part of the family's page where a parent tells the school.
- **Claim**: what a parent said they paid. It is a word, not money.
- **To find**: nobody has found the money yet.
- **Found and counted**: a payment of that amount was counted for the child.
- **Dismissed**: the school looked and did not find it. The parent sees "Not found by the school", with the reason.
- **To match**: the page for money that came in and is not counted on an invoice yet.
- **Maybe this**: money of the same amount, from about the same day, that somebody marked as something else.

## Where to find it

- **Web, all of them:** in the menu, choose **Invoices**, then **To match**. Go down to **Families say they paid**.
- **Web, one child:** open the student and go to **Payments the family says it made**.
- **Phone, all of them:** tap **Today**, then the **Money in today** amount, then **To match**. Go down to **Families say they paid**.
- **Phone, one child:** tap **School**, then **Students**, open the student and go to **The family says it paid**. Those found or dismissed are under **What they said they paid, answered**.
- **Parents:** on the family's page, from any link the school sent, under **I have paid some other way**.
- **Chat:** not in chat.

## Who can use it

**To see them on a student's page:** an owner, an admin, an operator, the bursar, an auditor, a viewer, an exam officer and a head teacher.

**To dismiss one:** an owner, an admin, an operator and the bursar. The others see the list with no buttons.

**To count the money:** whoever may post a payment or match money. The bursar can do both.

**To tell the school:** a parent with a link to the family's page that still works. They do not sign in.

**In To match:** only those who may see both the invoices and the school see this list there. A cashier and a shift manager do not. If they open Schools, they see "You do not have access to this. An owner can give it to you, under Team." An exam officer and a head teacher see it only on the student's page. The person at the gate sees only the gate.

Messages to families, and the family's page, may not be on yet for every school.

## How to

### For a parent: tell the school you have paid

You do not need this if you paid into your child's own account number. That is counted by itself.

**On the web**

1. Open the link the school sent you.
2. If you have more than one child, press the child's name.
3. Go down to **I have paid some other way**.
4. Type the **Amount paid**, such as 25000.
5. Choose the **Date paid**. It must be within the last year.
6. Under **How you paid**, choose **Bank transfer**, **Cash**, **POS** or **Another way**.
7. If you have the transfer's reference or the teller number, type it. In the **Note** you can say more, such as whom you gave the cash to.
8. Check it. You cannot change it after.
9. Press **Tell the school I have paid**.

**On the phone**

It is the same page. Open the link from the school's message.

**What happens next:** the page says "Thank you. The school will look for your payment…". After some seconds, open the page again. Under **Payments you told the school about** you see "The school is looking for it". The balance does not change until the school finds the money. Keep your teller or alert. If the school does not find the money, it sends you a message with the reason.

**To undo it:** you cannot take it back. If you made a mistake, tell the school, and send the right one.

### See what parents have told the school

**On the web**

1. In the menu, choose **Invoices**, then **To match**.
2. Go down to **Families say they paid**. Each line has the child, the amount, how and when they paid, the reference, and the parent's note.
3. Press the student's number to open their page. There you also see those already found or dismissed.

**On the phone**

1. Tap **Today**, then the **Money in today** amount, then **To match**.
2. Go down to **Families say they paid**.

**What happens next:** nothing changes by looking. When a parent tells the school, those who work with the fees get a notice in Taskiem, "A family says it paid". Press it to come here. Reminders about the fees can still go to the family while you look.

**To undo it:** there is nothing to undo.

### Find the money and count it

First make sure the school really has the money. A picture of a transfer is not money.

**On the web**

1. If it was cash, a POS, or a transfer to an account Taskiem does not see: open **Schools**, then **Payments**, and post it for the student.
2. If it is a transfer that waits in **To match**: press **Match** beside the child's invoice. If the invoice is not there, choose it under **Match to another invoice…**.

**On the phone**

1. For cash or another payment: open the student and tap **Record cash**.
2. For a transfer that waits: find it in **To match** and match it to the child's invoice.

**What happens next:** the fees go down and there is a receipt. What the parent said becomes **Found and counted** by itself, on your pages and on theirs. A payment that waits for a second person counts only when it is approved.

Check the amount. Only what the parent said with the same amount becomes found. If the amounts differ, it stays **To find**. When you have found all of that money, press **Dismiss** and write what you counted, such as "We counted ₦10,000, not ₦12,000". The family reads it, beside **Not found by the school**, so make it clear.

**To undo it:** undo the payment on the invoice. What the parent said is then **To find** again.

### Bring back money that was marked as something else

Sometimes the money did come in, but somebody marked it as something else, such as a loan. Then a line says **Maybe this**, with the amount, the day and who marked it.

**On the web**

1. In **Families say they paid**, or on the student's page, find the **Maybe this** line.
2. Check that it is the family's money. Press the line to see the payment.
3. Press **Undo** beside it.
4. Open **To match** and match the money to the child's invoice.

**On the phone**

1. Find the same line and tap **Undo**.
2. Match the money in **To match**.

**What happens next:** the money is back in **To match**. It is not counted on the fees until you match it.

**To undo it:** in **To match**, choose **Not for an invoice…** and say again what the money was.

### Dismiss it when there is no such payment

This cannot be undone. The family is sent your reason, and reads it on its page. Speak to them first, and write it for them to read.

**On the web**

1. Find it in **To match** or on the student's page.
2. Press **Dismiss**.
3. Type **Why it is dismissed**, up to 300 letters.
4. Press **Dismiss and tell the family**, or **Keep it** to stop.

**On the phone**

1. Find it and tap **Dismiss**.
2. Under **Why**, type the reason.
3. Tap **Dismiss it**, or **Keep it** to stop.

**What happens next:** it leaves the list, and your reason stays on the student's page. The family gets one message: what they said they paid, that the school did not count it, and your reason. Taskiem tells you if nobody could be reached.

**To undo it:** you cannot open it again. If the money is found later, post or match it as usual. The parent can also tell the school again.

## Every setting

There are no settings for this. How long a family's link works is set in **Schools**, then **Settings**. See The family's page.

## Messages it sends

**To those who work with the fees:** a notice in Taskiem, "A family says it paid", with the child's number, the class, the amount and the day. It goes to each owner, admin, operator and bursar, once for each payment a parent tells you.

**To the family:** when you dismiss one, a message with your reason, once. It goes on WhatsApp or Telegram if they get the school's updates there, and by SMS if not. When money is found and counted, a receipt may go to them, if your school has that turned on. See School receipts.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Type the amount in naira, such as 25000 or 25,000.50." | The amount is empty or not a number. | Type it again. The rest of what you typed is still there. |
| "Give the date you paid (within the last year)." | The date is empty, not come yet, or more than a year ago. | Choose the right day. For something older, speak to the school. |
| "Say how you paid." | Nothing is chosen under **How you paid**. | Choose one and send again. |
| "Too many were sent from this page in the last hour. Please try again later, or contact the school." | One family can send 5 in an hour and 20 in a day. | Wait, or call the school. |
| "This link has expired. Ask the school for a new one." | Links work for some days only. | Press **Send me a new link**, or ask the school. |
| The page said "Thank you", but nothing shows below | It takes some seconds. | Open the page again. If it is still not there, tell the school. |
| "the claim was resolved already" | Somebody else dismissed it, or a payment was counted. | Open the page again. |
| You posted money, but it still says **To find** | The amounts are not the same. | See "Find the money and count it". |

## What it does not do

- It does not count as a payment, and gives no receipt.
- It does not take a picture of a teller or an alert.
- It does not stop reminders about the fees.
- It is not for money paid into the child's own account number. That is counted by itself.

## Questions people ask

**The parent told us on the page. Why does the child still owe?** Saying so does not change the fees. Post the payment, or match the money.

**Can a parent do this on WhatsApp?** Not in words. They open the family's page from the school's link.

**Does the parent see why we dismissed it?** Yes. Your reason is sent to them and shows on their page.

**Can I correct the amount a parent typed?** No. Post the amount you really received.

**Can a parent say they paid for two children at once?** No. They choose each child and send one for each.

**Who can see the parent's note?** Everybody who may see students' pages, so a parent should not write private things there.

## Related

- The family's page (`schools/family-page`): where the parent tells you, and how to send the link.
- Record a payment at the desk (`schools/payments`): to post the cash or transfer you found.
- Match money to invoices (`invoices/match-money-to-invoices`): the rest of the To match page.
- When they say they paid (`invoices/they-say-they-paid`): the same for customers who are not school families.
- Debtors and reminders (`schools/debtors-and-reminders`): who still owes.
