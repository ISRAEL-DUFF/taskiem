---
id: schools/daily-close
title: The school's daily close
area: schools
also_called: [daily close, the day's close, close the day, end of day, reconcile, reconciles, does not reconcile, balance the books, yesterday's money, day report, send the proprietor a report, morning report, fix it, unmatched school money]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools]
on: [web, phone]
sources: [web/src/pages/SchoolOverview.tsx, web/src/lib/schoolOverview.ts, mobile/lib/school/close_page.dart, mobile/lib/school/school_tab.dart, api/schools_overview.go, engine/schools/close.go, engine/access/access.go, engine/whatsapp/templates.go, templates/library/school-daily-close.json, web/src/pages/Templates.tsx]
verified: b3899a269
---

# The school's daily close

## What it is

Each night, after midnight, Taskiem looks at the day's school money and writes a short report. The report says what came in, how it was matched to the children's fees, and anything that does not add up.

This is the daily close. It is taken once for each day and then never changes. It is there once **Schools** is turned on.

## When to use it

- You want to know in the morning if yesterday's money is right.
- You want to find money that came in and is on no child's invoice.
- You want to see what waits for a second person.
- You want the proprietor to get a report every morning.
- The overview says that the last close does not reconcile.

## Words you will see

- **Close**: the report of one whole day, from midnight to midnight, Nigerian time.
- **Reconciles**: every payment, invoice and receipt agree with each other.
- **Does not reconcile**: something does not agree. The number of problems is beside it.
- **Matched by itself**: Taskiem put the payment on the right invoice.
- **By a person**: somebody in your school did it.
- **Not matched**: the money came in and is on no invoice yet.
- **At the desk**: cash, card or a transfer that somebody recorded by hand.
- **Recorded late**: money recorded on that day for an earlier day.
- **Found by the look-back**: money that Taskiem found when it checked again, with no notice from the bank.
- **Fix it**: opens the page where you put the thing right.

## Where to find it

- **Web:** in the menu, open **Schools**, then **Overview**, and go down to **The daily close**. **Last close**, near the top, says how the last one went.
- **Phone:** the **School** tab, then under **This term**, tap the line for the day's close. It says **Reconciled** when all is well, and **The day’s close** when something does not add up.
- **Chat:** the daily close is not in chat. The proprietor can get it as a message each morning, once that is set up.

## Who can use it

An Owner, Admin, Operator, Auditor, Viewer, Bursar, Exam officer or Head teacher may read it.

Only an Owner, Admin, Operator or Bursar has the button **Close yesterday now**.

Messages by WhatsApp or Telegram may not be on for your business yet. The morning report then goes by email.

## How to

### Read yesterday's close

**On the web**

1. In the menu, open **Schools**, then **Overview**.
2. Go down to **The daily close**. The newest day is first.
3. Beside the day, read **Reconciles** or **Does not reconcile**.
4. Press **Open**. Press **Hide** to put it away.

**On the phone**

1. Tap the **School** tab.
2. Go down to **This term** and tap the line for the day's close.
3. Read the green part for what came in.
4. Read **To fix** for what needs you, then **How they were matched**.

**What happens next:** nothing changes and nobody is told. If all is well, the web says "Nothing waits and everything reconciles."

**To undo it:** there is nothing to undo.

### Put right what does not add up

**On the web**

1. In the menu, open **Schools**, then **Overview**, and go down to **The daily close**.
2. Press **Open** beside the day.
3. Find the line, and press **Fix it**.
4. Do what is needed on the page that opens. It is the page for matching money, for approvals, for the receipt or for the invoice.

**On the phone**

1. Tap the **School** tab, then the line for the day's close.
2. Under **To fix**, tap the line, or **Fix it**.
3. Do what is needed on the page that opens.

**What happens next:** the thing itself is put right. The close you read stays as it was, because a close never changes. The next day's close does not list it again.

**To undo it:** undo it on the page where you did it.

### Close yesterday without waiting

You need this only if the night's close has not been taken. **A day can be closed once. The close is never done again**, so record yesterday's cash first. A button that says **again** only shows you the same close.

**On the web**

1. In the menu, open **Schools**, then **Overview**.
2. Go down to **The daily close** and press **Close yesterday now**.

**On the phone**

1. Tap the **School** tab, then the line for the day's close.
2. At the foot, tap **Close yesterday now**. If a close is there already, the button says **Close yesterday again**, or names the day, such as **Close Tuesday again**.

**What happens next:** the close says who took it. The web says, for example, "30 Dec 2026 is closed: reconciles." The phone says "Yesterday is closed". If yesterday was closed already, you see that same close, and the phone says "Yesterday was already closed". Nobody is told.

**To undo it:** it cannot be undone or done again. Money you record later for that day is counted in the next close, as recorded late.

### Look back at an earlier day

**On the web**

1. In the menu, open **Schools**, then **Overview**.
2. Go down to **The daily close**. The last 31 closes are there.
3. Press **Open** beside the day.

**On the phone**

The phone shows the last close only. Use the web for an earlier day.

**What happens next:** the day's report opens under its line. It is as it was when it was taken.

**To undo it:** there is nothing to undo.

### Send the proprietor the close every morning

Taskiem tells nobody about the close until you set this up. **Once it is on, it sends a message every morning.** It goes to every owner of the business. A proprietor who is not an owner in Taskiem does not get it: give them the Owner role first, in **Members & keys**.

**On the web**

1. In the menu, under **Build**, open **Templates**.
2. Search for `daily close` and choose **Send the proprietor the daily close every morning**.
3. In **Time**, choose when it should go. It starts as 06:30.
4. Leave the other boxes empty, and press **Create draft**.
5. Press **Publish**.
6. To see it now, press **Start run**, then **Start**. This sends the message to the owners.

**On the phone**

Set this up on the web.

**What happens next:** the page says "Published". Each morning, every owner gets yesterday's close on the WhatsApp or Telegram they linked, or by email.

**To undo it:** on the web, under **Build**, open **Workflows** and the one you made from the template, then its **Settings** tab. Under **When it runs**, choose **When you start it**, then press **Publish**. It does not go by itself any more.

## Every setting

### Time

This is the only thing to set, and only if you send the close each morning.

- **What it does:** says when the owners get the close.
- **Choices:** any time of the day, Nigerian time.
- **Starts as:** 06:30.
- **When you change it:** it counts from the next morning, after you press **Publish**.
- **Who can change it:** somebody who may publish workflows, such as an owner.
- **Where:** web only, in the template or on its workflow.

You cannot change when Taskiem takes the close itself. It is soon after midnight.

## Messages it sends

- **Nobody is told by default.** The close waits on the page for you.
- **To the owners, every morning**, if you set it up from **Templates**. It goes to the WhatsApp or Telegram they linked, or by email. On WhatsApp it can be one short message with an **Open** button. For example: "[Greenfield Academy] Daily close, 23 Oct 2026: ₦450,000 in on students (12 payments); matched ₦450,000; not matched ₦0; everything reconciles. Tap Open for every item and where to fix it."
- **To parents:** never.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "Does not reconcile: 1 problem" | A payment, an invoice and a receipt do not agree. | Press **Open**, then **Fix it** on the line under **Does not reconcile**. |
| **A payment with no receipt** | Money is counted on an invoice, and no receipt was made. | Press **Fix it** to open the invoice and look at the payment. |
| **A receipt that should be voided** | A payment was undone or went back, and its receipt still stands. | Press **Fix it** to open the receipt. |
| **A payment with no money log entry** | An invoice says it was paid into the child's account, and the money itself is not in your records. | Press **Fix it** to open the invoice. Compare it with your bank statement. |
| **Not matched** | Money came in and is on no invoice. | Press **Fix it** and match it. |
| **Cash posting waiting for a second person** | Someone recorded cash that another person must approve. | A person who may approve opens it with **Fix it**. |
| **Discount waiting for a second person** | A discount must be approved. | A person who may approve opens it with **Fix it**. |
| **A family says it paid** | A parent said so on the family's page, and the money is not found yet. | Press **Fix it** and look for the money. |
| "No close taken yet." or "That day has not been closed yet." | The first close has not been taken. | Wait until after midnight, or press **Close yesterday now**. |
| "the day is not over yet: a close is of a whole day, Lagos time" | Today cannot be closed. | Wait until tomorrow. |
| "a close looks back at most a year" | The day is too old. | There is no close for it. Look at the payments instead. |
| "another day's close is being taken at this moment: try again" | Two closes were asked for at once. | Wait a minute and press it again. |
| "Open this on the web:" with an address | The phone has no page for that line. | Open the daily close on the web and press **Fix it** there. |
| I fixed it and the close still says **Does not reconcile**. | A close never changes after it is taken. | Look at the next day's close. |
| There is no **Close yesterday now**. | Your role may read the close but not take it. | Ask your bursar or an owner. The night's close comes by itself. |

## What it does not do

- It does not close today. Only a day that is over can be closed.
- It does not close the same day twice.
- It does not put anything right by itself. It says what is wrong and where.
- It does not stop anybody from recording money for a day that is closed.
- It does not cover money that is not for students, such as buying chalk or paying staff.
- It is not on the phone for earlier days.

## Questions people ask

**When is the close taken?** Soon after midnight, Nigerian time, by itself.

**I recorded yesterday's cash this morning. Is it lost?** No. It is in the next close, as money recorded for an earlier day.

**What does "Reconciles" mean?** That payments, invoices and receipts agree.

**It reconciles, but there is a list under it. Why?** Things that wait, such as cash for a second person, are not mistakes. They are there so that nobody forgets them.

**Does the proprietor get it by himself?** Not until you set up the morning message from **Templates**.

**Can I get it as a PDF?** No. It is on the page, and in the morning message.

## Related

- The school's overview (`schools/overview`): the whole term's figures.
- Payments (`schools/payments`): recording cash at the desk.
- Families say they paid (`schools/families-say-they-paid`): finding money a parent told you of.
- Receipts (`schools/receipts`): finding and voiding a receipt.
- A second person (`schools/second-person`): who approves cash and discounts.
- Matching money to invoices (`invoices/match-money-to-invoices`): where unmatched money is put right.
