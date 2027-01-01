---
id: schools/term-fees
title: A term's fees
area: schools
also_called: [school fees, set fees, class fees, fee structure, fee items, tuition, levy, PTA levy, WAEC fee, NECO fee, exam fee, bus fee, change the fees, new fees, copy fees, last term's fees, collected for, pass-through]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, at least one class and one term]
on: [web, phone]
sources: [web/src/pages/SchoolFees.tsx, web/src/pages/Schools.tsx, web/src/lib/schoolFees.ts, web/src/lib/schools.ts, web/src/App.tsx, mobile/lib/school/school_setup.dart, mobile/lib/school/school_tab.dart, mobile/lib/main.dart, api/schools_fees.go, api/schools.go, engine/schools/fees.go, engine/schools/invoiceterm.go, engine/invoicing/invoicing.go, engine/access/access.go, engine/db/migrations/00212_school_fees.sql]
verified: bdc756d52
---

# A term's fees

## What it is

Here you say what each class pays for a term: Tuition, books, a levy, the school bus. Some items are for every student. Others are only for the students who take them. Taskiem makes each student's invoice from this list.

It is there once **Schools** is turned on.

Setting fees tells nobody and asks nobody to pay. Families hear of them only when you invoice the term and send the invoices.

## When to use it

- A new term is coming, and you want to set its fees.
- The fees went up, and last term's list needs new amounts.
- One class pays something the others do not, such as an exam fee.
- You collect money for somebody else, such as WAEC, and want it kept apart from the school's own.

## Words you will see

- **Item**: one thing on the list, such as Tuition.
- **Required** (web) or **Every student** (phone): everybody in the class pays it.
- **Optional**: only the students you tick for it pay it, such as the school bus.
- **Collected for**: who gets this money, when it is not the school's own. For example WAEC, NECO or the PTA.
- **Every student pays**: all the required items added up.
- **Draft**: an invoice that is made but not sent.

## Where to find it

- **Web:** in the menu, choose **Schools**, then **Classes and terms**. Under the term, press **Fees**. On a small screen, press **Menu** at the bottom first.
- **Phone:** tap the **School** tab, go down to **Go to**, and tap **Classes, terms and fees**. For the current term, tap **Fees**. For another term, tap the term, then **Fees**.
- **Chat:** fees cannot be set by typing.

## Who can use it

**An owner, an admin, an operator and a bursar** can set and change fees.

**An auditor, a viewer, an exam officer and a head teacher** can look, but the boxes are locked and there is no **Save**.

**A teacher, the person at the gate, a cashier and other staff** do not see the school's fees. Parents never see this list. They see their own child's invoice.

## How to

### Set a class's fees

Do this for each class. The term can be one that has not started yet.

**On the web**

1. In the menu, choose **Schools**, then **Classes and terms**. Under the term, press **Fees**.
2. Under **Class**, choose the class.
3. In the first row, type the **Item**, such as Tuition, and the **Amount (₦)**, such as 60,000.
4. Under **Kind**, keep **Required**, or choose **Optional**.
5. Leave **Collected for** empty for the school's own money. For money you pass on, type who gets it, such as WAEC.
6. Press **Add an item** for the next one.
7. Check the line under the list. It says what every student pays.
8. Press **Save** and the class's name, such as **Save JSS 1's fees**.

Save before you choose another class. If you did not, Taskiem asks first. Press **Keep editing** to stay and save, or **Leave them** to lose the changes.

**On the phone**

1. Tap the **School** tab, then **Classes, terms and fees**, then **Fees**.
2. Tap the class at the top.
3. Tap **Add an item**. Type the **Item** and the **Amount**.
4. Under **Who pays it**, tap **Every student** or **Optional**.
5. For money you pass on, fill in **Collected for (optional)**. Tap **Add it**.
6. Do the same for each item, and check **Every student pays**.
7. Tap **Save** and the class's name at the foot. Nothing is saved before this.

If the list is empty, or holds only optional items, Taskiem asks before it saves. A class with no fees is not invoiced.

**What happens next:** the web says, for example, "Saved JSS 1's fees: ₦83,000 for every student." The phone says "JSS 1's fees saved". The class now shows its amount in the list of classes. No family is told.

**To undo it:** change the fees and save again.

### Change the fees

**On the web**

1. In the menu, choose **Schools**, then **Classes and terms**. Under the term, press **Fees** and choose the class.
2. Change the amount, the kind or who it is collected for. Press **Remove** to take an item out.
3. Press **Save** and the class's name.

**On the phone**

1. Tap the **School** tab, then **Classes, terms and fees**, then **Fees**, and tap the class.
2. Type a new amount in the box beside the item. To change more, tap the item's name, then **Done**. To take it out, tap **Remove this item**.
3. Tap **Save** and the class's name at the foot.

**What happens next:**

- **Invoices not made yet** use the new fees.
- **Drafts** of the class change with the fees. Taskiem says how many: "2 draft invoices follow the change" on the web, "2 drafts updated" on the phone.
- **Invoices already sent do not change.** To charge more or less on one, open that invoice and choose **Amend**.

If you change an item's **name**, the students who take it stay ticked. Take care when a required item becomes optional: nobody pays it until you tick them. If you take an optional item out and add it again, its ticks are lost.

**To undo it:** put the old amounts back and save. Ticks that were lost do not come back.

### Copy fees from last term or from another class

Copying **replaces** the whole list of the class you are on, and saves at once. It asks first only if you have changes you did not save.

**On the web**

1. In the menu, choose **Schools**, then **Classes and terms**. Under the new term, press **Fees** and choose the class that should get the fees.
2. To take this class's fees from the term before, press **Copy from** and that term's name, such as **Copy from First term 2026/2027**.
3. To take another class's fees of this term, choose the class under **Copy from class** and press **Copy**.
4. Change any amount that is different, and press **Save**.

**On the phone**

1. Tap the **School** tab, then **Classes, terms and fees**. Tap the new term, then **Fees**, and tap the class that should get the fees.
2. Under **Start from other fees**, tap **Copy** beside last term's name. Or tap **Copy** beside **Another class** and choose the class.
3. Change any amount that is different, and tap **Save**.

**What happens next:** the items, amounts, kinds and who they are collected for are copied. Which students take the optional items is not copied. You tick them again each term.

**To undo it:** there is no way back to the old list. Type it again, or copy it from a class or a term that has the same fees.

## Every setting

### Item

- **What it does:** names one thing the class pays for. The family sees this name on the invoice.
- **Choices:** any name of at most 80 characters. A class cannot have the same name twice. A class has at most 40 items.
- **Starts as:** empty.
- **When you change it:** drafts show the new name. Students ticked for an optional item stay ticked.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, a term's **Fees**.

### Amount

- **What it does:** says what the item costs one student for this term.
- **Choices:** from ₦1 to ₦1,000,000,000. You can type 60000 or 60,000.
- **Starts as:** empty.
- **When you change it:** it counts for drafts and for invoices not made yet. Sent invoices keep the old amount.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, a term's **Fees**.

### Kind

- **What it does:** says who pays the item. On the phone it is called **Who pays it**.
- **Choices:** **Required** (**Every student** on the phone) or **Optional**.
- **Starts as:** required.
- **When you change it:** an item that becomes required goes to every student of the class. An item that becomes optional goes to nobody until you tick students for it.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, a term's **Fees**.

### Collected for

- **What it does:** marks money the school only passes on. The invoice then says "Collected on behalf of WAEC". Discounts given as a percent leave this money out.
- **Choices:** empty for the school's own money, or a name of at most 60 characters.
- **Starts as:** empty.
- **When you change it:** it counts for drafts and for invoices not made yet.
- **Who can change it:** an owner, an admin, an operator or a bursar.
- **Where:** web and phone, a term's **Fees**.

## Messages it sends

None. Families are not told when you set, change or copy fees. They get a message when you send the term's invoices.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Add the school's classes first, on Classes and terms." | Add your classes, then come back. |
| "Item 2 needs a name, such as Tuition." | Name the item, or empty its amount to leave the row out. |
| "Books needs an amount, at least ₦1." or "Books needs an amount." | Type a number only, such as 15,000. |
| "The class has Tuition twice." | Give one of them another name, or remove it. |
| "A class has at most 40 fee items." | Put small items together. |
| "Tuition: who it is collected for is at most 60 characters." | Use a shorter name. |
| "Primary 3 has no fees in First term 2026/2027 to copy." | That class had no fees then. Copy from another class. |
| "There is no term before this one to copy from." | It is your first term. Type the fees, or copy from another class. |
| "First term 2025/2026 is past: its fees are read-only." | A past term cannot be changed. Set the fees of the new term. |
| "These fees are read-only here…" | The term is past, or your role may only look. |

### I changed the fees, but the family's invoice is still the old amount

That invoice was already sent. Open it and add a change, or leave it as it is.

### I can't see Schools

Schools is off, or your role may not see the school's records. An owner turns Schools on in the web's **Settings**, under **Schools**. If it is on already, ask an owner for the right role.

## What it does not do

- It does not send anything or make invoices. You do that with Invoice the term.
- It does not set one student's fees. For one student, use optional items and discounts.
- It does not copy a whole term at once. You copy class by class.
- It does not keep older versions of a list for you to go back to.
- Fees cannot be set in chat, or by speaking to Taskiem.

## Questions people ask

**Can each class pay a different amount?** Yes. Every class has its own list.

**Can I set next term's fees now?** Yes. The term only has to be added. It does not have to be started.

**Do parents get a message when I raise the fees?** No.

**The bus is only for some children. What do I do?** Make it **Optional**. Then tick it on the page of each child who takes it.

**Why put WAEC under Collected for?** So the money is kept apart from the school's own income, and a percent discount does not take anything off it.

**I removed an item by mistake.** If you have not saved, leave the page without saving. If you have, add the item again and save.

## Related

- Classes and terms (`schools/classes-and-terms`): add a class or a term first.
- Discounts and optional items (`schools/discounts-and-options`): what one student pays differently.
- Invoice the term (`schools/invoice-the-term`): make and send the invoices from these fees.
- Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`): change one that was already sent.
