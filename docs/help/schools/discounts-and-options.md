---
id: schools/discounts-and-options
title: Discounts and optional items
area: schools
also_called: [school fees discount, sibling discount, staff child, scholarship, bursary, hardship, reduce fees, fee waiver, half scholarship, optional items, school bus, lessons, boarding, who takes the bus, one student's fees, end a discount, remove discount]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, a student]
on: [web, phone]
sources: [web/src/pages/SchoolFees.tsx, web/src/pages/Schools.tsx, web/src/pages/SchoolPayments.tsx, web/src/lib/schoolFees.ts, web/src/lib/schoolPayments.ts, mobile/lib/school/students_page.dart, mobile/lib/school/school_tab.dart, api/schools_fees.go, engine/schools/fees.go, engine/schools/invoiceterm.go, engine/schools/cash.go, engine/invoicing/invoicing.go, engine/publicweb/family.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Discounts and optional items

## What it is

This is how one student pays more or less than the rest of the class. **Optional items** are extras the student takes, such as the school bus. **Discounts** take money off, such as for a second child or a scholarship.

It is there once **Schools** is turned on.

You set both on the student's own page. They go on the student's next term invoice. An invoice already sent does not change.

## When to use it

- A child starts or stops taking the bus, lessons or another extra.
- Two children of one family are in the school, and you give a sibling discount.
- A member of staff's child pays less.
- A child has a full or half scholarship.
- A family is in difficulty, and you agree to take something off.

## Words you will see

- **Optional item**: something only some students pay for. You make it on the term's fees.
- **Standing discount**: a discount that comes off every term's invoice until you end it.
- **The school's own fees**: everything on the invoice but money collected for others, such as WAEC. A discount never touches that money.
- **Draft**: an invoice that is made but not sent.
- **Amendment**: a change to an invoice that was already sent.
- **Second person**: somebody other than you who must approve a big discount.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Students**, and press the student. Go down to **Fees**. On a small screen, press **Menu** at the bottom first.
- **Phone:** tap the **School** tab, go down to **Go to**, tap **Students**, and tap the student. Go down to the term's fees. **Optional items** and **Discounts** are under the total.
- **Chat:** discounts and optional items cannot be set by typing.

## Who can use it

**An owner, an admin, an operator and a bursar** can tick optional items and give or end discounts.

**Big discounts need two people.** If the owner set an amount, a discount of that amount or more waits until a second person approves it. That is an owner, or somebody whose role may approve for the school. You cannot approve your own. See When a second person must approve.

**An auditor, a viewer, an exam officer and a head teacher** can see the fees and the discounts, but not change them.

**A teacher and the person at the gate** do not see fees.

**The family** sees every discount on its invoice and its fees page, with the reason you typed.

## How to

### Choose the optional items a student takes

You choose for the current term only. Next term, choose again.

**On the web**

1. In the menu, choose **Schools**, then **Students**, and press the student.
2. Go to **Fees**. Under **Optional items this term**, tick what the student takes. Remove the tick from what they do not take.
3. Press **Save optional items**.

**On the phone**

1. Tap the **School** tab, then **Students**, then the student.
2. Under the term's fees, tap **Optional items**.
3. Switch on what the student takes, and tap **Save**.

**What happens next:** the web says "Optional items saved." The list of fees and the **Total** change. If the student's invoice is a draft, it changes too. If it was sent, it stays the same: open the invoice, choose **Amend** and add the item. The family is not told.

**To undo it:** change the ticks and save again.

### Give a discount

Take care with the **Reason**. **The family reads it word for word**, on the invoice and on its fees page. Write "Second child in the school", not something private.

**On the web**

1. In the menu, choose **Schools**, then **Students**, and press the student.
2. Go to **Fees**, then **Standing discounts**.
3. Under **Kind**, choose **Sibling**, **Staff child**, **Scholarship**, **Hardship** or **Other**.
4. Under **As**, choose a percent of the school's own fees, or an amount in naira.
5. Type the **Percent** or the **Amount (₦)**, and the **Reason**.
6. Press **Give the discount**.

**On the phone**

1. Tap the **School** tab, then **Students**, then the student.
2. Under the term's fees, tap **Discounts**.
3. Under **Give a discount**, tap the kind, then **A percent** or **An amount**.
4. Fill in **Percent off** or **Amount off**, and the **Reason**.
5. Tap **Give the discount**.

**What happens next:**

- **If nobody else must approve**, the discount is given at once. It comes off the student's draft invoice, and every term's invoice from now on.
- **If a second person must approve**, nothing comes off yet. The web and the phone say "not given yet". Do not tell the family yet. Until it is approved, **Invoice the term** leaves this child out, unless you tick the child. The bell on the web tells you when it is approved or declined.
- **If the student's invoice was already sent**, it does not change. Open that invoice and choose **Amend** to give the discount there too. If the discount waited, the person who approves it is told this, and you are told too.
- The family gets no message about the discount.

**To undo it:** end the discount.

### End a discount

Taskiem asks first. An ended discount cannot be brought back. You would give a new one.

**On the web**

1. In the menu, choose **Schools**, then **Students**, and press the student.
2. Go to **Fees**, then **Standing discounts**. Press **End** beside the discount, then **End it**.

**On the phone**

1. Tap the **School** tab, then **Students**, then the student.
2. Under the term's fees, tap **Discounts**, then **End** beside the discount. Tap **End it**.

**What happens next:** the web says "Discount ended: invoices already sent keep it." A draft invoice goes back up. The next term is billed without the discount. The family is not told.

**To undo it:** give the same discount again.

### See what a student will pay

**On the web**

1. In the menu, choose **Schools**, then **Students**, and press the student.
2. Go to **Fees**. The table shows each item, each discount and the **Total**.
3. Under it, read **Invoiced for the term**, if there is an invoice. It says whether it was sent, and what is still due.

**On the phone**

1. Tap the **School** tab, then **Students**, then the student. What is still to pay is at the top.
2. Go down to the term's fees for each item and the **Total**.

**What happens next:** nothing changes. The table shows the fees as they are now. A sent invoice can be different, because it keeps the amounts it was sent with.

**To undo it:** there is nothing to undo.

## Every setting

### Optional items this term

- **What it does:** says which extras this student pays for in the current term.
- **Choices:** on or off, for each optional item of the student's class.
- **Starts as:** off. It is off again every new term.
- **When you change it:** it counts for a draft and for an invoice not made yet. A sent invoice keeps what it had.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, the student's page.

### Kind

- **What it does:** names the discount. The family sees it, such as "Sibling discount (10%)".
- **Choices:** **Sibling**, **Staff child**, **Scholarship**, **Hardship** or **Other**. The kind does not change the amount.
- **Starts as:** **Sibling**.
- **When you change it:** a discount that was given cannot be changed. End it and give a new one.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, the student's page.

### Percent or amount

- **What it does:** says how much comes off. On the web it is the box **As**.
- **Choices:** a whole number from 1 to 100 percent, or an amount of at least ₦1. A percent is worked out again each term, from that term's fees. An amount stays the same.
- **Starts as:** a percent.
- **When you change it:** a discount that was given cannot be changed. End it and give a new one.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, the student's page.

### Reason

- **What it does:** says why. It is needed. **The family reads it.**
- **Choices:** at most 200 characters.
- **Starts as:** empty.
- **When you change it:** a discount that was given cannot be changed. End it and give a new one.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, the student's page.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| People who may approve for the school | A card in the Taskiem chat, and WhatsApp or Telegram if they linked it | A discount waits for a second person | The kind, the amount, the student's admission number and class, the reason and who asked |
| The person who asked | The bell on the web | It is approved or declined | "Approved: a discount of ₦38,000 for SUN/006", or "Declined" with why |

The family gets no message when a discount is given, declined or ended.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "A percent is a whole number from 1 to 100." | Type 10, not 10.5 or 0. |
| "Give the amount, at least ₦1." | Type a number. |
| "Say why the discount is given." | Fill in the **Reason**. |
| "No term is current: the fees of the current term show here once one is started." | Start the term on **Classes and terms**. |
| "Their class has no fees for the current term yet." | Set the class's fees first. |

### The optional item is not in the list

It must be on the fees of the student's class for the current term, and marked **Optional**. If somebody took the item out and added it again, tick it again.

### I gave a discount and the invoice did not go down

The invoice was already sent, or the discount still waits for a second person. If it was sent, open the invoice and choose **Amend** to give the discount there.

### A child with a full scholarship still has something to pay

A discount never comes off money collected for others. A child with 100% off still pays the WAEC or NECO fee on the list. Check too that the discount is not still waiting for a second person, and that the invoice was not sent before you gave it.

## What it does not do

- It does not give a discount to a whole class or a whole family at once. You do it child by child.
- It does not give a sibling discount by itself when a second child joins.
- It does not end a discount on a date. You end it yourself.
- It does not change an invoice that was already sent, or give money back.
- It does not take a fee below nothing.
- Discounts cannot be given in chat, or by speaking to Taskiem.

## Questions people ask

**How is it worked out?** Ebube pays Tuition ₦60,000, Books ₦15,000 and the bus ₦20,000. That is ₦95,000 of the school's own fees. He also pays ₦8,000 collected for NECO. A 10% sibling discount takes off ₦9,500, a tenth of ₦95,000. He pays ₦93,500.

**Can a child have two discounts?** Yes. Each one shows on its own line. Each percent is worked out from the full own fees, not from what is left.

**Does the discount come back next term?** Yes, every term until you end it. Optional items do not: you tick them again each term.

**Will other parents see it?** No. Each family sees only its own children.

**Does an approved discount wait again next term?** No. Once a second person approved it, it comes off every term until you end it. A big discount given before the owner set a limit waits once, when you invoice the term.

## Related

- A term's fees (`schools/term-fees`): make an item optional.
- Invoice the term (`schools/invoice-the-term`): make the invoices these change.
- When a second person must approve (`schools/second-person`): big discounts.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): a discount on an invoice that was sent.
