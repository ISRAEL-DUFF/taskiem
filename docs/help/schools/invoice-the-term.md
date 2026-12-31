---
id: schools/invoice-the-term
title: Invoice the term
area: schools
also_called: [school fees invoice, bill parents, send school bills, invoice all students, bill the whole school, fees bill, send fees to parents, term invoices, drafts, student left out, no guardian to send to, who has not been billed]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, a current term with fees, students with a guardian]
on: [web, phone]
sources: [web/src/pages/SchoolFees.tsx, web/src/pages/Schools.tsx, web/src/lib/schoolFees.ts, web/src/lib/invoices.ts, mobile/lib/school/school_setup.dart, mobile/lib/school/school_tab.dart, api/schools_fees.go, engine/schools/invoiceterm.go, engine/schools/fees.go, engine/schools/cash.go, engine/invoicing/invoicing.go, engine/schools/family.go, engine/publicweb/family.go, engine/access/access.go]
verified: b3899a269
---

# Invoice the term

## What it is

This makes one invoice for every student of the current term, all at once. Each invoice has the fees of the student's class, the optional items they take and their discounts. You keep the invoices to check first, or send them to the families at once.

It is there once **Schools** is turned on.

## When to use it

- The term has started, its fees are set, and you want to bill every family.
- New students joined after you invoiced. Do it again: only they are invoiced.
- You want to see who has an invoice, and what each still owes.
- You kept the invoices as drafts, and now want to send them.

## Words you will see

- **Current term**: the term that was started. Only this one can be invoiced.
- **Draft**: an invoice that is made but not sent. The family does not know of it.
- **Guardian**: the parent or other person the school writes to.
- **Collected for others**: money the school passes on, such as WAEC fees.
- **Credit**: money a family paid before, that is not used yet.
- **Not in this** (phone): the students who are left out, and why.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Classes and terms**. Under the current term, press **Invoices**. On a small screen, press **Menu** at the bottom first.
- **Phone, to invoice:** tap the **School** tab, go down to **Go to**, tap **Classes, terms and fees**, and tap the current term's name. Then tap **Invoice the term**.
- **Phone, to see the invoices:** on the same pages, tap **Invoices**.
- **Chat:** a term cannot be invoiced by typing.

## Who can use it

**An owner, an admin, an operator and a bursar** can invoice the term and send the invoices.

**An auditor, a viewer, an exam officer and a head teacher** can see the list of invoices, but have no buttons to make or send them.

**A teacher and the person at the gate** do not see it.

On the web, children show by admission number with their names hidden. On the phone, people who may see names see them, and the others see them hidden.

Messages by SMS may not be on yet for every business, and your plan has a number of messages. Look at one invoice after you send, to see that it went out.

## How to

### Invoice the term

**A child whose discount still waits for a second person is left out.** Get the discount answered, then invoice again. You can tick the child to invoice now, but then the invoice is for the full amount, and it does not change when the discount is approved later.

Checking the plan changes nothing. The last button makes the invoices. If you choose to send, **every family gets a message, and it cannot be called back.**

**On the web**

1. In the menu, choose **Schools**, then **Classes and terms**. Under the current term, press **Invoices**.
2. Press **Check what invoicing the term will do**.
3. Read what it says: how many students, how much in all, how much for each class, and how many are left out and why.
4. Press a line such as **No guardian to send to** to see which children are left out. If one should not be, press **Cancel**, put it right, and check again.
5. Under **A discount waits for a second person** and **Their invoice for the term was voided**, tick a child only if you want an invoice for them now.
6. Under **When they are made**, keep **Keep them as drafts, to check and send later**, or choose **Send them now, by SMS and email**.
7. Press the button. It says what it will do, such as **Invoice 40 as drafts** or **Invoice and send 40**.

**On the phone**

1. Tap the **School** tab, then **Classes, terms and fees**, then the current term's name, then **Invoice the term**.
2. Read **To invoice**. Tap **Keep as drafts** if you want to check first. The phone starts on **Send now**.
3. Read the classes and **Not in this**. Tap a line there to see which children.
4. Under **A discount waits** and **Their invoice was voided**, tick a child only if you want an invoice for them now.
5. Tap the button, such as **Invoice and send 40** or **Invoice 40 as drafts**.

**What happens next:**

- **As drafts:** nobody is told. The web says "40 invoices made as drafts: check them, then send them from here."
- **Sent now:** each family gets a message with a link to its fees page. A family's credit is counted first, so it owes less, or nothing. The web says "40 invoices made; 40 sent."
- If a message could reach nobody, the web and the phone give that invoice's number. Check the guardian's phone, open the invoice and send it again.
- The term's other drafts, those you kept from before, stay drafts. The page says how many there are.
- The fees are due on the term's fees day. A term whose fees day is past makes invoices that are already overdue.
- **A child whose discount is as big as the school's limit** is left out, and the invoice waits for a second person. Taskiem asks them when you invoice the others. The web and the phone say how many were asked for. When they approve, the invoice is made, and sent if you chose to send. A discount that was approved before does not wait again.

**To undo it:** a draft or a sent invoice can be voided on its own page. If it was sent, the family is told. To make a new one, invoice the term again and tick the student under **Their invoice for the term was voided**. On the phone it is **Their invoice was voided**. Money that was paid on the voided invoice stays on it.

### Send the drafts

Each family gets a message, and it cannot be called back.

**On the web**

1. In the menu, choose **Schools**, then **Classes and terms**. Under the current term, press **Invoices**.
2. Look at the invoices in the list. Press a number to open one.
3. Press **Check what invoicing the term will do**. It says that every student who can be invoiced has their invoice.
4. Press **Send the 40 drafts**. The number is yours.

The button is there once nobody else can be invoiced. Children who are left out, such as one with no guardian, do not keep it away.

**On the phone**

1. Tap the **School** tab, then **Classes, terms and fees**, then the current term's name, then **Invoice the term**.
2. When nobody else is left to invoice, the button is **Send the 40 drafts**. Tap it.

To send one draft only, open the student, tap the invoice's number at the top of their page, and send it from there.

**What happens next:** the web says "Nobody new to invoice; 40 drafts sent." The phone says "40 drafts sent". The invoices change from **Draft** to **Sent**.

**To undo it:** a sent invoice cannot be called back. You can change it or void it on its own page. The family is told.

### See the term's invoices

**On the web**

1. In the menu, choose **Schools**, then **Classes and terms**. Under a term, press **Invoices**.
2. Choose a **Class** or a **Status** to see only those.
3. Read the line with the totals: how much was billed, how much was paid, and what is still due.

**On the phone**

1. Tap the **School** tab, then **Classes, terms and fees**, then **Invoices**.
2. Tap **All**, **Draft**, **Sent**, **Part-paid**, **Overdue** or **Paid**.
3. Tap a student to open their page.

**What happens next:** nothing changes, and nobody is told.

**To undo it:** there is nothing to undo.

## Every setting

### Keep as drafts, or send now

- **What it does:** says if families get their invoice at once.
- **Choices:** on the web, **Keep them as drafts, to check and send later** or **Send them now, by SMS and email**. On the phone, **Keep as drafts** or **Send now**.
- **Starts as:** drafts on the web. **Send now on the phone.**
- **When you change it:** the button changes, so read it before you press.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web, **Invoices** of the term. Phone, **Invoice the term**.

### Class

- **What it does:** shows the invoices of one class only.
- **Choices:** **All classes**, or one class.
- **Starts as:** **All classes**.
- **When you change it:** only the list and its totals change.
- **Who can change it:** everybody who sees the page.
- **Where:** web, **Invoices** of the term. Not on the phone.

### Status

- **What it does:** shows the invoices in one state only.
- **Choices:** **Any**, **Draft**, **Sent**, **Part-paid**, **Overdue**, **Paid** or **Void**. The phone has no **Void**.
- **Starts as:** **Any** on the web, **All** on the phone.
- **When you change it:** only the list changes.
- **Who can change it:** everybody who sees the page.
- **Where:** web and phone, **Invoices** of the term.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| The family's first guardian | SMS, and email if there is one. WhatsApp or Telegram if they asked your school for updates there | The invoice is sent | "Sunrise Nursery and Primary: Fees invoice INV-0001 for Ebube Nwosu: ₦89,400 due 28 Sep 2026. See the fees, payments and how to pay:" and a link to the family's fees page |
| The same guardian | The same | The family's credit paid all of it | That it was paid from money paid before, and nothing is due |
| People who may approve for the school | A card in the Taskiem chat, and WhatsApp or Telegram if they linked it | A child's invoice has a big discount | The amount, the child's admission number and class, and who asked |

If the family has two or more guardians, only the first one added gets the invoice. If that guardian's details were erased, the next one gets it. Drafts send nothing.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Start the term on Classes and terms first: invoicing it invoices the students enrolled in it." | Start the term, then invoice it. |
| "No guardian to send it to (add one on the Families page)." | Add a guardian with a phone number, then check again. |
| "Their class has no fees for the term." | Set the class's fees, then check again. |
| "Nothing to pay after discounts." | The child has a full scholarship. No invoice is needed. |
| "Their discount needs a second person first; their invoice is made once it is approved." | The second person is asked when you invoice the others. If nobody else is left, press **Ask a second person about 1**. |
| "A discount waits for a second person." | Somebody asked for a discount for the child. Wait for the answer, then invoice again. |
| "Their invoice for the term was voided." | Tick the child to make a new one. |
| "Nobody can be invoiced yet." | Read the lines under it. They say why. |
| "The plan changed since it was shown (students, fees or discounts): check it again." | Somebody changed something. Press the check again. |

### A child is left out and I do not know why

Press or tap the lines under the number of students. Each reason lists its children, and each child opens their page.

### A family says it got nothing

Open the child's invoice and see how it was sent. Check the guardian's phone number. A family can also open its fees page from any message of the school.

## What it does not do

- It does not invoice a term that has not started, or a past term.
- It does not invoice one class only. It invoices everybody who has no invoice yet.
- It does not invoice a student twice for one term.
- It does not make a new invoice for a voided one unless you tick the student.
- It does not change sent invoices when the fees change later.
- It cannot be done in chat, or by speaking to Taskiem.

## Questions people ask

**A new student joined in week three. What do I do?** Add the student with a guardian. Then invoice the term again. Only the new student gets an invoice.

**Can I change a draft?** Yes. Change the class's fees, or the student's optional items or discounts, and the draft follows. Do not type on the draft itself: the next change to the fees writes over it.

**Two children, one mother. How many messages?** One for each child's invoice. Each message names its child.

**Does the parent need Taskiem?** No. The message has a link that opens in any phone's browser.

**Which number is on the invoice?** The next number of your business's own invoices, such as INV-0001.

## Related

- A term's fees (`schools/term-fees`): set these first.
- Discounts and optional items (`schools/discounts-and-options`): what one student pays differently.
- Families (`schools/families`): add a guardian.
- When a second person must approve (`schools/second-person`): invoices with big discounts.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): put one right.
- Debtors and reminders (`schools/debtors-and-reminders`): remind families who have not paid.
