---
id: schools/overview
title: The school's overview
area: schools
also_called: [school dashboard, fees collected, how much came in, how much is owed, term summary, collections, today's collections, aging, top debtors, how parents paid, still owed, expected fees, School tab, percentage paid]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: []
needs: [schools, a term that has started]
on: [web, phone, chat]
sources: [web/src/pages/SchoolOverview.tsx, web/src/lib/schoolOverview.ts, mobile/lib/school/school_tab.dart, mobile/lib/school/school_words.dart, mobile/lib/voice/voice_school.dart, api/schools_overview.go, api/schools.go, api/schools_chasing.go, api/chat_school_words.go, api/chat_actions.go, engine/schools/close.go, engine/access/access.go]
verified: b3899a269
---

# The school's overview

## What it is

The overview shows how a term's fees stand on one page: what you invoiced, what came in, how parents paid, what is still owed and who owes the most.

It only shows. You change nothing here. It is there once **Schools** is turned on.

## When to use it

- You want to know how much of the term's fees has come in.
- You want to know how much parents still owe, and how late they are.
- You want to know who owes the most.
- You want to know how many parents paid cash and how many paid by transfer.
- You want to know what came in today.
- You are getting ready for a meeting with the proprietor.

## Words you will see

- **Collected this term** (**Collected** on the phone): what parents have paid on this term's invoices.
- **Expected**: the total of the term's invoices that were sent and not cancelled. A student with no invoice is not in it.
- **Still owed**: expected, less collected.
- **Due by today**: the part of the term's invoices whose due day has come.
- **Outstanding**: on the web, the same amount as Still owed, with how much of it is past its due day under it.
- **Matched by itself**: the share of the payments that Taskiem put on the right child without anybody's help.
- **Collected for others**: money the school collects and passes on, such as NECO or WAEC fees.
- **Cleared**: students who have paid enough, or who were allowed. **No fees yet** is there when no class has fees set for the term.
- **Aging** (**Owing, by how late** on the phone): what is owed, sorted by how many days late it is.
- **Last close**: the last daily close, and whether it was right.

## Where to find it

- **Web:** in the menu, open **Schools**, then the **Overview** tab.
- **Phone:** tap the **School** tab at the bottom. It opens on the overview.
- **Chat:** type `today's collections` for today, or `school` for the school's menu. The term's whole overview is not in chat.

## Who can use it

An Owner, Admin, Operator, Auditor, Viewer, Bursar, Exam officer or Head teacher sees it. A Teacher, a Cashier and the person at the gate do not.

Children's names are hidden. You see the admission number, and only the first letter of the name. An owner can show the names.

Nobody changes anything here.

## How to

### See how the term's fees stand

**On the web**

1. In the menu, open **Schools**, then **Overview**.
2. Read **Collected this term**. It says how much came in, out of how much, the percentage, and how many students have an invoice. For example: "₦3,596,250 of ₦5,487,250 collected (65%) · 40 of 40 students invoiced".
3. Read **Still owed** and **Due by today** beside it.
4. Go down for **How parents paid**, **Aging** and **Top debtors**.

**On the phone**

1. Tap the **School** tab.
2. Read the green part at the top: **Collected**, **Still owed** and **This week**.
3. Go down for **Owing, by how late**, **Owing the most**, **How parents paid** and **This term**.
4. Pull the page down to bring in the newest figures.

**In chat**

The term's figures are not in chat. Open the overview on the web or the phone.

**What happens next:** nothing changes and nobody is told. On the web, tap a figure's link, such as **Debtors**, to see the people behind it. On the phone, tap **Still owed** to open the debtors.

**To undo it:** there is nothing to undo.

### Look at another term

**On the web**

1. In the menu, open **Schools**, then **Overview**.
2. In **Term**, choose the term.

**On the phone**

The phone shows the term that is running now. Use the web for another term.

**In chat**

This is not in chat. Use the web.

**What happens next:** the term's own figures change to the term you chose. **Aging** and **Top debtors** do not change: they count unpaid invoices of every term. The daily close does not change either.

**To undo it:** choose **The current term**.

### Show children's names

Only an owner can do this. Showing names is written in the Audit log.

**On the web**

1. In the menu, open **Schools**, then **Overview**.
2. Press **Show names**.

**On the phone**

There is nothing to press. An owner sees the names.

**In chat**

There is no button for this in chat.

**What happens next:** names show under **Top debtors** in place of the first letter.

**To undo it:** open the page again. The names are hidden again.

### See what came in today

**On the web**

The web's overview has this week's money and this term's, not today's. For one finished day, open the daily close at the foot of the page.

**On the phone**

The phone's overview has this week's money, not today's. Ask in chat.

**In chat**

1. Open the Taskiem chat, or your linked WhatsApp or Telegram.
2. Type `today's collections`. You can also type `school`, then choose **Today's collections**.

**What happens next:** Taskiem answers with the total and how it was paid. For example: "School fees today: ₦3,596,250 (31 paid)." Under it are **Into their account**, **Card**, **Cash** and **Transfer**. If some cash waits for a second person, it says so: "₦120,000 more waits for a second person to approve."

**To undo it:** there is nothing to undo.

### See what needs you

**On the web**

The web's overview has no list like this. What waits for a second person is in **Approvals**, and in the daily close.

**On the phone**

1. Tap the **School** tab.
2. Read **Needs you**. It shows cash you recorded that waits for a second person, and reminders you said by voice and have not sent.
3. Tap a line to open it.

**In chat**

This is not in chat.

**What happens next:** the line goes when the work is done. If nothing waits, **Needs you** is not on the page.

**To undo it:** there is nothing to undo.

## Every setting

### Term

- **What it does:** chooses the term whose figures you see.
- **Choices:** **The current term**, or any term you have added.
- **Starts as:** the current term.
- **When you change it:** the term's figures change at once, for you only. Aging and Top debtors stay as they are.
- **Who can change it:** everybody who can see the page.
- **Where:** web only.

### Show names

- **What it does:** shows children's names under **Top debtors**.
- **Choices:** press it, or leave names hidden.
- **Starts as:** hidden.
- **When you change it:** it works at once, for you only, until you leave the page. It is written in the Audit log.
- **Who can change it:** an owner. Others do not see the button.
- **Where:** web. On the phone an owner sees names without pressing anything.

### What each figure counts

This is a list to read, not a setting to change.

- **What it does:** says what is behind each figure.
- **Choices:** none.
- **Starts as:** zero for a new term. It grows as invoices are sent and paid.
- **When you change it:** the figures change by themselves as invoices are sent, money comes in and payments are undone.
- **Who can change it:** nobody by hand.
- **Where:** web and phone.

| Figure | What it counts |
| --- | --- |
| **Collected this term** | Payments counted on the term's invoices. A parent who paid too much is counted only up to the invoice's total. |
| **This week** | Payments counted since Monday |
| **Outstanding** (web) | The same as **Still owed**. Under it is how much is past its due day, or "None past due". The phone says "overdue" under **Still owed**. |
| **Cleared** | How many students are cleared, out of those in the term. Students of a class with no fees set are not counted as cleared: they are said apart, as "with no fees set yet". |
| **Collected for others** | What came in for items the school passes on, by whom it is for |
| **Owed by debtors** (phone) | What all debtors owe, on unpaid invoices of every term. It shows only when it is not the same as **Still owed**. |
| **How parents paid** | **Account number**, **Card or POS**, **Cash**, **Transfer to the school's account**, and **Other** |
| **Aging** | **Not yet due**, **0 to 7**, **7 to 14**, **14 to 30** and **Over 30 days** late, in every term |
| **Top debtors** | The five students who owe the most |

## Messages it sends

None. The overview tells nobody anything. A message with the daily close can be set up for the proprietor. That is part of the daily close.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "No term is running yet." | No term has started yet. | On the web, press **Add a session and its terms** if you have none yet, or **Start a term** if they are there. Both open **Classes and terms**. On the phone, tap **Set up the terms**. |
| **No fees yet** in place of **Cleared** | No fees are set for the term. | Set the fees of each class. |
| "0 of 0 students invoiced", and everything is ₦0 | No invoice has been sent for this term. | Set the fees, then invoice the term. |
| The percentage is high, but many parents have not paid. | Students without an invoice are not counted. Look at "of" in "35 of 40 students invoiced". | Send the invoices that are missing. |
| I recorded cash and the total did not go up. | It may be waiting for a second person. | Look in **Approvals** on the web, or **Needs you** on the phone. |
| "No close taken yet: the first is taken after midnight." | The school has no daily close yet. | Look again tomorrow. |
| "The Schools area is off for this business. An owner turns it on in Settings > Schools." | Schools is off. | Ask an owner to turn it on. |
| I see "A•••" and not the child's name. | Names are hidden from you. | Use the admission number, or ask an owner. |
| I cannot see **Schools** or the **School** tab. | Your role does not show the school. | Ask an owner to change your role. |

## What it does not do

- It does not count students who have no invoice.
- It does not show another term on the phone.
- It does not show today's total on the page. Ask in chat.
- It has no button to print it or save it as a file.
- It does not show money the school spent. That is in **Money**.

## Questions people ask

**How much have we collected this term?** Read **Collected this term** at the top of the overview.

**What is the difference between Still owed and Outstanding?** None. They are the same amount. **Outstanding** also says how much of it is past its due day.

**Why are there debtors from last term on this term's page?** Aging and Top debtors count every unpaid invoice, whichever term it is from.

**What is a good number for Matched by itself?** Higher means less work for the bursar. Parents who pay into their child's own account number are matched without help.

**When does the week start?** On Monday, Nigerian time.

**Can a teacher see this page?** No.

**Who can see how much a parent owes?** Everybody who can see the overview.

## Related

- The daily close (`schools/daily-close`): one day's money, and whether it is right.
- Who owes, and reminding them (`schools/debtors-and-reminders`): the full list of debtors.
- Clearance (`schools/clearance`): who is cleared and why.
- Payments (`schools/payments`): recording cash and seeing each payment.
- Invoicing a term (`schools/invoice-the-term`): what makes the expected total.
- Classes, sessions and terms (`schools/classes-and-terms`): starting the term this page needs.
