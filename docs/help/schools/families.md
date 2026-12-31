---
id: schools/families
title: Families
area: schools
also_called: [families, parents, guardians, guardian, parent phone, brothers and sisters, siblings, family link, fees page link, send a link to a parent, parent did not get the link, change a parent's number, remove a guardian, link expired]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, students with a guardian]
on: [web, phone]
sources: [web/src/pages/Schools.tsx, web/src/pages/SchoolFamily.tsx, web/src/lib/schoolFamily.ts, mobile/lib/school/students_page.dart, mobile/lib/school/school_setup.dart, api/schools.go, api/schools_family.go, engine/schools/families.go, engine/schools/family.go, engine/schools/importcsv.go, engine/access/access.go, engine/whatsapp/templates.go]
verified: b3899a269
---

# Families

## What it is

A **family** is one or more students, and the guardians who pay for them. Brothers and sisters are in one family, so their parents get one message and one page for all of them.

Taskiem makes families from the guardians' phone numbers. Each phone number is in one family only. The page is there once **Schools** is turned on.

## When to use it

- You want to see which children belong together.
- A parent asks for the link to their fees page.
- A parent says that the link has ended.
- You want links to work for more days, or for fewer.
- You want to know which phone numbers get the messages about a child.

## Words you will see

- **Guardian**: a parent, or whoever looks after the child.
- **Family page**: a page for the parents. It shows each child's fees, payments, receipts and account number. They open it from a link and need no account.
- **Send a link**: sends the family a new link to that page.
- **Days a link works** (**Their page link lasts** on the phone): how long a link opens the page.

## Where to find it

- **Web:** in the menu, open **Schools**, then **Families**. One child's family is also on the child's own page, under **Family**.
- **Phone:** the **School** tab, then **Students**, then a student. Go down to **Family**. The phone has no list of all the families.
- **Phone, for how long links last:** the **School** tab, then **School settings**, then **Families**.
- **Chat:** families are not in chat.

## Who can use it

An Owner, Admin, Operator, Auditor, Viewer, Bursar, Exam officer or Head teacher sees the families.

Only an Owner, Admin, Operator or Bursar sends a link. Only an owner chooses how many days links work.

Names, phones and emails are hidden. You see the first letter of a name and the last four figures of a phone. Only an owner can show them, and that is written in the Audit log.

The families' page, and messages by WhatsApp, Telegram or text, may not be on for your business yet.

## How to

### See a family

**On the web**

1. In the menu, open **Schools**, then **Families**. The newest family is first.
2. Read **Guardians** and **Students** in each box.
3. An owner can tick **Show names and phones**.

**On the phone**

1. Open the **School** tab, then **Students**, and open one of the children.
2. Go down to **Family**. It shows the guardians, and the brothers and sisters.
3. Tap a brother or sister to open their page.

**What happens next:** nothing changes, and nobody is told. If an owner shows the names, that is written in the Audit log.

**To undo it:** there is nothing to undo.

### Send a family the link to its page

**This sends a message to every guardian of the family.** Anyone who has the link can open the page until it ends, so check first that the phone numbers are right. A link cannot be stopped once it is sent.

**On the web**

1. In the menu, open **Schools**, then **Families**. Or open the student, and go to **Family**.
2. Find the family, and press **Send a link**.

**On the phone**

1. Open the **School** tab, then **Students**, and open one of the children.
2. Go down to **Family**.
3. Beside **Send the family page link**, tap **Send**.

**What happens next:** the web says, for example, "Sent by SMS to 2 guardians. The link works until 3 Jan 2027." It also shows **Open the family page**, with the link for you to pass on by hand. The phone says "The family page link is sent". A link that you sent before goes on working until its own day.

**To undo it:** it cannot be undone.

### Choose how long links work

**On the web**

1. In the menu, open **Schools**, then the **Settings** tab. Only an owner has it.
2. Go to **Family page links**.
3. In **Days a link works**, type a number from 1 to 30.
4. Press **Save the link life**.

**On the phone**

1. Open the **School** tab, then **School settings**.
2. Under **Families**, tap **Their page link lasts**.
3. Type a number from 1 to 30, and save it.

**What happens next:** the web says "Link life saved". The phone says "Saved". New links use the new number of days. Links already sent keep their old day.

**To undo it:** put the old number back.

### Put a child in a family, or add a guardian

No page has a button for this. A file does it.

**On the web**

1. For a new brother or sister, make a file with one line for the child. Use the family's phone number.
2. For another guardian, make a file with one line. Use the child's own admission number, name and class, and the new guardian's name and phone.
3. Open **Schools**, press **Import students**, and bring the file in.

**On the phone**

1. Make the same file.
2. Open the **School** tab, then **Students**, and tap the arrow at the top to bring it in.

**What happens next:** the child or the guardian is in the family. Every guardian then gets the family's messages.

**To undo it:** no page takes a guardian off a family. A child can be put back with another file, using the phone of their old family.

## Every setting

### Days a link works

On the phone this is **Their page link lasts**.

- **What it does:** says for how many days a link opens the family's page. Every message to a family about fees carries a new link.
- **Choices:** a whole number from 1 to 30.
- **Starts as:** 3 days.
- **When you change it:** it counts for links sent from then on.
- **Who can change it:** an owner only.
- **Where:** web, in the school's **Settings** tab, and phone, in **School settings**.

### Show names and phones

- **What it does:** shows guardians' and children's names, with the full phones and emails.
- **Choices:** ticked or not.
- **Starts as:** not ticked, each time you open the page.
- **When you change it:** it works at once, for you only. It is written in the Audit log.
- **Who can change it:** an owner. Others do not see it.
- **Where:** web only. On the phone an owner sees them on the child's page.

## Messages it sends

**The link to the family's page**, when you press **Send a link**.

- **To whom:** every guardian of the family who has a phone number.
- **How:** on WhatsApp or Telegram if that guardian gets your messages there. If not, by text message.
- **What it says:** the school's name, then "your family's school fees page, with each child's fees, payments and account number:" and the link.
- **To turn it off:** there is nothing to turn off. It goes only when you press the button.

Text messages count in the texts of your plan.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "Nobody could be reached (no phone on file, or too many messages this hour). Copy the link below to pass it on." | The family has no phone number, or got many messages in the last hour, or your month's texts are used up. | Copy the link under it and send it yourself. Or try again in an hour. |
| "No guardian could be reached" (phone) | The same. | Send it from the web, where the link is shown for you to copy. |
| "Links work for 1 to 30 days." | The number is not a whole number from 1 to 30. | Type one that is. |
| "family pages are not served on this server (no public form host)" | Families' pages are not on yet. | Write to Taskiem support. |
| "No families yet. Importing students groups them into families by their guardians' phones." | No student has a guardian yet. | Bring in students with their guardians. |
| "No family yet: add one on the Families page." (on a student's page) | This child has no guardian. The Families page has no button for it. | Bring in a file with the child's line and the guardian's phone. |
| "the guardian with the phone •••1234 is in another family already: a guardian belongs to one family" | The phone is in a family already. | Check the phone. For a brother or sister, use a file. |
| A child is in the wrong family. | A wrong phone was typed or was in the file. | Bring in a file with the child's line and the phone of the right family. |
| A parent says that the link does not open. | Its days are over. | Press **Send a link** again. The parent can also ask for a new one on the page itself. |
| There is no **Send a link**. | Your role may only look. | Ask the bursar or an owner. |

## What it does not do

- It does not take a guardian off a family.
- It does not change a guardian's phone number. A file adds the new one and leaves the old one.
- It does not join two families into one.
- It does not remove a family that has no children left.
- It does not search. Find the child on **Students** instead.
- It does not give a guardian an account in Taskiem.
- It does not end a link before its day.

## Questions people ask

**How does Taskiem know that two children are brothers?** They have the same guardian's phone number.

**A father and a mother have two phones. Are they two families?** No. In a file, put the child on two lines, one for each parent.

**Can a guardian be in two families?** No. A phone number is in one family only.

**A parent changed their number. What do I do?** Add the new number with a file. The old number stays, and goes on getting the messages. No page can take it off.

**Can two parents who live apart have separate pages?** Not for the same child. All the guardians of a child are in one family and see the same page.

**How many days does a link work?** Three, unless your owner chose another number.

**Does sending a new link stop the old one?** No.

## Related

- What a family sees (`schools/family-page`): the page the link opens.
- Bringing in students from a file (`schools/import-students`): how families are made.
- Students (`schools/students`): each child's own page.
- Families say they paid (`schools/families-say-they-paid`): what a parent tells you from the page.
- Who owes, and reminding them (`schools/debtors-and-reminders`): fee reminders to families.
