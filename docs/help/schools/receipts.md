---
id: schools/receipts
title: School receipts
area: schools
also_called: [school fees receipt, fees receipt, receipt for parents, RCT number, print receipt, receipt PDF, check a receipt, verify receipt, QR code on receipt, voided receipt, find a receipt, send receipt to parents, parent wants receipt]
for: [owner, staff, family]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: []
needs: [schools, money and invoices]
on: [web, phone]
sources: [web/src/pages/SchoolReceipts.tsx, web/src/lib/schoolPayments.ts, web/src/pages/Schools.tsx, web/src/pages/Templates.tsx, mobile/lib/school/school_money.dart, mobile/lib/school/students_page.dart, mobile/lib/school/school_tab.dart, api/schools_cash.go, engine/schools/receipts.go, engine/schools/receiptpdf.go, engine/schools/cash.go, engine/publicweb/receipt.go, engine/publicweb/family.go, engine/whatsapp/templates.go, templates/library/school-receipt.json, engine/access/access.go]
verified: bdc756d52
---

# School receipts

## What it is

Every payment that counts towards a term's fees gets a receipt. Taskiem makes it by itself, whether the parent paid by transfer, cash or POS. Nobody writes it and nobody can edit it.

A receipt has a number, such as RCT-2026T1-0079. That means the first term of the 2026 session, receipt 79.

This is there once **Schools** is turned on.

## When to use it

- A parent asks for proof that they paid.
- You need to print a receipt.
- Somebody shows you a receipt and you want to know if it is real.
- A receipt says **Voided** and you want to know why.
- You want every family to get their receipt on their phone.

## Words you will see

- **Valid**: the receipt stands.
- **Voided**: it no longer stands. The payment was taken off, or the money went back to the payer.
- **Left after it** ("left" on the phone): what the child still owed on that invoice just after that payment.
- **Paid in full**: nothing was left on that invoice.
- **QR code**: the square of black and white dots on the paper. A phone's camera opens it.

## Where to find it

- **Web, all receipts:** in the menu, choose **Schools**, then the **Receipts** tab.
- **Web, one child:** open the student and go to **Receipts**.
- **Phone, all receipts:** tap the **School** tab, then **Receipts**.
- **Phone, one child:** open the student and tap **Receipts** at the top.
- **Parents:** on the family's page, from any link the school sent.
- **Chat:** not in chat. When a payment is recorded in chat, Taskiem says the receipt's number.

## Who can use it

**To see, find and open receipts:** an owner, an admin, an operator, the bursar, an auditor, a viewer, an exam officer and a head teacher. The list may show a child's name as **C•••**.

**To send a receipt to a family again:** an owner, an admin, an operator and the bursar.

**To send receipts to families by themselves:** an owner turns this on.

**To check one:** anyone who has the paper or the link. They do not sign in.

**Others**, such as a cashier, see "You do not have access to this. An owner can give it to you, under Team." The person at the gate sees only the gate.

Messages to families may not be on yet for every school.

## How to

### Find a receipt

**On the web**

1. In the menu, choose **Schools**, then **Receipts**. The newest are first.
2. For an older one, type its number in the box, such as RCT-2026T1-0079. Only the last figures, such as 79, work too. Each term has its own receipt 79, so you may see more than one.
3. Or type a child's whole admission number, such as GCA/001, for all of that child's receipts.
4. Press **Find**. Press **Show the latest** to go back.

**On the phone**

1. Tap **School**, then **Receipts**.
2. In **Receipt or admission number**, type the receipt's number, only its last figures, or the child's whole admission number.

For one child, open the student and tap **Receipts**.

**What happens next:** you see the child, the day, the amount, what was left, and **Valid** or **Voided**.

**To undo it:** there is nothing to undo.

### Print, save or share a receipt

The paper shows the school, the child's name and class, the amount, the day paid, the invoice, what is left, and a QR code. Give it only to the family.

**On the web**

1. Find the receipt.
2. Press **Open PDF**. It opens in a new tab.
3. Print it or save it from your browser.

**On the phone**

1. Find the receipt and tap it. If you see a choice, tap **Open its PDF**.
2. Your phone's share menu opens with the PDF. Choose WhatsApp, a printer, or where to save it.

**What happens next:** the family is told nothing until you send it. Taskiem keeps a record that you opened it, because it has the child's name.

**To undo it:** there is nothing to undo in Taskiem. A file you sent cannot be called back.

### Send a receipt to the family again

One family gets it: each guardian of that child who has a phone.

**On the web**

1. Find the receipt.
2. Press **Send the receipt again**.
3. Read whom it goes to and press **Send it**.

**On the phone**

1. Find the receipt and tap it.
2. Tap **Send the receipt again**.
3. Read whom it goes to and tap **Send it**.

**What happens next:** the web says how it went, such as "Sent by SMS to 1 guardian." If nobody got it, both the web and the phone say why. A **Voided** receipt cannot be sent.

**To undo it:** a message that has gone cannot be called back.

### Check if a receipt is real

**On the web**

1. Open **Schools**, then **Receipts**.
2. Type the number and press **Find**.
3. See that it says **Valid**, and that the child and the amount are the same as on the paper.

**On the phone**

1. Point your phone's camera at the QR code and open the link. This works for anybody, also without Taskiem.
2. Read the page. It says **Valid** or **Voided**, the school, the amount and the day.
3. If there is no QR code, open **Receipts** in the **School** tab and type the whole number.

**What happens next:** the page shows nothing about the child. Typing a receipt's number in the address opens nothing: only the code or the link works.

**To undo it:** there is nothing to undo.

### Send every family its receipt by itself

This is off until an owner turns it on. While it is off, **Payments** says "Families are not being sent receipts". After it is on, each payment sends the family a message.

**On the web**

1. In **Schools**, **Payments**, press **Turn receipts on: use this template and publish it**. Or in the menu, under **Build**, choose **Templates**.
2. Open **Send the family a receipt for every school fees payment**.
3. Press **Create draft**.
4. Press **Publish**.

**On the phone**

Do this on the web.

**What happens next:** from then on, each new payment sends its receipt once. Payments from before are not sent. One phone number gets at most 5 messages from Taskiem in an hour. A receipt that comes after that waits and is tried again in the next hours. If it still has not gone, press **Send the receipt again**.

**To undo it:** in chat, write "stop School fees receipt" to Taskiem, then press **Stop it** or answer yes. The workflow's own page has no way to turn it off.

### For a parent: see your receipts

**On the web**

1. Open the link the school sent you.
2. If you have more than one child, press the child's name.
3. Go to **Receipts**. You see each number, day and amount, and **Valid** or **Voided**.
4. Press **Valid** beside a receipt to open its check page. A receipt made after the link was sent has nothing to press: use a newer link.

**On the phone**

It is the same page. Open the link from the school's message.

If you need the paper with your child's name, ask the bursar for it.

**What happens next:** nothing changes. The school is not told.

**To undo it:** there is nothing to undo.

## Every setting

There are no settings for receipts, and you cannot add a stamp or a signature. The number, the words and the QR code are made by Taskiem. The school's name on it is the business's name.

## Messages it sends

**The receipt, to the family.** Only when the workflow above is on. It goes to each guardian with a phone: on WhatsApp or Telegram if they get the school's updates there, and by SMS if not. By SMS it reads like this: "Sunrise Nursery and Primary: Receipt RCT-2026T1-0001: NGN40,000 towards INV-0001. NGN25,000 is still left on it. Check it: … Fees page: …" On WhatsApp the message may have a button, **Check receipt**.

**A receipt that no longer counts, to the family.** Only to a family that was sent the receipt, once, when the payment is undone or the money goes back. It gives the receipt's number, why, and what is now left to pay.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No receipt has the number …, and no student with that admission number has one." | The number is wrong, or an admission number is not whole. A child's name finds nothing here. | Type the last figures of the receipt, or the whole admission number. |
| "No receipts yet. One is issued the moment a payment is counted towards a term invoice." | No payment has counted yet. | Record a payment, or wait for a transfer. |
| A payment has no receipt | It waits for a second person, or the child had no invoice so it was kept as credit. | Look at it under **Payments**. |
| **Voided**, "the payment was undone" | Somebody took the payment off the invoice. | Look at the invoice. If the money was put back, there is a new receipt. |
| **Voided**, "the money went back to the payer" | The bank sent the transfer back. | Ask the parent to pay again. |
| The check page says "Link not found" | The link is not whole. | Scan the code again, or copy the whole link. |
| The check page says **Voided** and the parent has the paper | The payment was taken off after the paper was printed. | Show the parent the child's balance, and look at the invoice's **Payments**. |
| The parent did not get the receipt | The workflow is off, there is no phone number, or they had too many messages in the hour. | Press **Send the receipt again**. It says why if nobody can be reached. |

## What it does not do

- It does not let you change, delete or number a receipt.
- It does not find a receipt by the child's name or the amount.
- It does not print many receipts at once.
- It does not make a receipt for money that waits for approval, or for money kept as credit.
- It does not take new payments. See Record a payment at the desk (`schools/payments`).
- The family's page does not have the receipt as a PDF.

## Questions people ask

**The parent paid in two parts. One receipt or two?** Two. Each payment has its own.

**One transfer paid two terms. How many receipts?** One for each invoice it paid.

**What does "Received by the school" mean?** The money was recorded by a person at the school. "Paid into the student's account" means a transfer into the child's own number.

**Can a parent ask for the receipt again?** Yes. Find it and press **Send the receipt again**, or share its PDF. The number is the same.

**Is the number enough to prove it?** No. Use the QR code, or look for the number under **Receipts**.

**Does it work for my shop's sales?** No. Those have their own receipts. See Receipts and credit notes.

## Related

- Record a payment at the desk (`schools/payments`): where many receipts start, and how to undo a payment.
- Students' account numbers (`schools/account-numbers`): transfers that make a receipt by themselves.
- The family's page (`schools/family-page`): where a parent sees receipts.
- Receipts and credit notes (`money/receipts`): for sales and other invoices.
