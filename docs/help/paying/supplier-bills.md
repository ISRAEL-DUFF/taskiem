---
id: paying/supplier-bills
title: Bills from linked suppliers
area: paying
also_called: [bills, supplier bill, supplier invoice, invoice I have to pay, what I owe, what do i owe, pay supplier, pay a bill, pay from wallet, ask to pay, account number for a bill, query a bill, paid outside Taskiem, wetin i dey owe, accounts payable]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [engine/alerts/payments.go, api/bills.go, api/bill_pay_now.go, api/bill_pay_on.go, api/bill_transfer.go, api/bill_wallet.go, api/link_credit.go, api/invoice_changes.go, api/chat_shop_find.go, api/chat_shop_said.go, api/chat_actions.go, api/payments_pin.go, api/payments_fingerprint.go, engine/links/bills.go, engine/access/access.go, engine/areas/areas.go, engine/lang/messages/en.json, engine/invoicing/accounts.go, templates/library/pay-linked-bill.json, web/src/pages/Bills.tsx, web/src/pages/BillPayNow.tsx, web/src/pages/PayByTransfer.tsx, web/src/pages/ChatBuyer.tsx, web/src/pages/Conversation.tsx, web/src/lib/bills.ts, web/src/lib/billPayNow.ts, web/src/lib/paybytransfer.ts, web/src/App.tsx, mobile/lib/chat/bills_page.dart, mobile/lib/chat/bill_pay_now.dart, mobile/lib/chat/pay_transfer.dart, mobile/lib/chat/money_sheets.dart, mobile/lib/chat/money_page.dart]
verified: 7c1926a2e
---

# Bills from linked suppliers

## What it is

A bill is an invoice that a business you buy from sent you through Taskiem. You are linked with that business, so the invoice comes straight into your **Bills**. Nobody types it in.

A bill shows who sent it, how much is left to pay, when it is due and what it is for. You can pay it by bank transfer, from your Taskiem wallet, or on the supplier's own page. You can also say you paid it some other way, or say something is wrong with it.

The supplier's invoice is the record. If they change it, your bill changes too.

This page is not about airtime, data, electricity or TV. The phone calls those "Bills" too, inside your wallet.

## When to use it

- A supplier says they sent you an invoice.
- You want to know what you owe, and what is due this week.
- You want to pay a supplier and have it counted by itself.
- You paid the supplier in cash and want them to know.
- The bill is wrong: a price, a quantity, or goods that never came.
- You work in the shop and want the owner to approve a payment.
- You want to choose who may pay bills from the wallet.

## Words you will see

- **Left to pay**: everything you still owe on these bills.
- **To pay**: nothing is paid yet, or some is left.
- **Part-paid**: some of it is paid.
- **Being paid**: a payment from Taskiem is waiting for approval or on its way.
- **Queried**: you told the supplier something is wrong. It cannot be paid from Taskiem until they settle it.
- **Paid, not confirmed**: you sent the money from Taskiem and the supplier's Taskiem has not counted it yet.
- **Paid**: nothing is left.
- **Cancelled**: the supplier cancelled it. You do not need to pay.
- **Overdue** and **Due soon**: on the phone only. Its day has passed, or it is due within 2 days.
- **Pay by transfer**: you get an account number made for this one bill.
- **Pay from wallet**: money goes from your Taskiem wallet at once.
- **Ask to pay from wallet**: somebody else must approve it first.
- **Pay on their checkout**: the supplier's own payment page.
- **Taken off** and **Money back**: money for goods in an order that did not come.
- **pay by 02:38 tomorrow**: the bill is for an order you must pay now. If you do not, the order cancels itself.

## Where to find it

- **Web:** in the menu, under Money, choose **Bills**. Press a bill to open it. It opens beside the list, or on its own page on a smaller screen.
- **Phone:** tap the **Today** tab, then the **Money in today** amount. Under **Go to**, tap **Bills**. Tap a bill to open it.
- **In your chat with Taskiem:** open **Tools**, then **Bills**. Or type `bills`.
- **In your chat with the supplier:** each bill is a card.

You must be linked with the supplier, and they must send the invoice through Taskiem. A paper invoice, or one from a business that is not on Taskiem, does not come here.

## Who can use it

**To see bills:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. The part **Money and invoices** must be on.

**To ask for an account number, ask to pay from the wallet, say you paid, or query a bill:** an owner, an admin, a shift manager and an operator. A person who is only a cashier, an auditor or a viewer sees the bill without these buttons. They may still see a link to the supplier's own payment page.

**To pay from the wallet at once:** by default only an owner. Another person can do it when an owner has allowed their role to pay people, and they also hold the role chosen under **Who approves**. Everybody else who manages bills sees **Ask to pay from wallet** in its place.

**To change the settings under Paying bills:** an owner, and anyone in a role an owner has allowed to pay people. On the web an admin, a shift manager and an operator can see the settings but are refused when they change them. On the phone the settings are grey for them.

## How to

### See what you owe

**On the web**

1. In the menu, under Money, choose **Bills**.
2. Read **Left to pay** at the top. Bills for orders you must pay now are counted apart, after "more for orders to pay now".
3. Look down the list. It shows the supplier, the amount, the bill's number and when it is due. Bills already paid are at the bottom under **Paid**.
4. Press a bill. **What it is for** lists every line.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Bills**.
2. The bars at the top show what is due today and on each of the next six days. Late bills are counted under Today.
3. Under them is the next bill, with **Pay**.
4. Tap a bill under **To pay** or **Paid** to open it.

**In chat**

Type any of these to Taskiem:

- `bills`: every bill to pay, with the total.
- `what do i owe`: what you owe each supplier.
- `what do i owe Bayo`: only that supplier.
- `what bills are due this week`: what is due, and late bills.
- `bill INV-0042`: one bill. If two suppliers used the same number, add the name: `bill Bayo INV-0042`.

**What happens next:** nothing changes. You are only looking.

**To undo it:** there is nothing to undo.

### Pay by transfer

Taskiem gets an account number made for this one bill. You send the money from any bank app, and it is counted by itself. It shows only when the supplier's payment company can give such numbers, which may not be on yet for every business.

Send exactly the amount shown, and only while the number is still good. If you do send less, it is counted and the rest stays on the bill.

**On the web**

1. In the menu, under Money, choose **Bills** and open the bill.
2. Press **Pay by transfer**. If you do not see it, press **Other ways to pay** first.
3. Wait while it says "Getting an account number…".
4. Copy the **Account number**. Check the **Bank** and the **Account name**.
5. Send the money from your bank app before the time under it runs out.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Bills**, and open the bill.
2. Tap **Pay ₦…**, then **Pay by transfer**. The bill's card in your chat with the supplier has **Pay by transfer** too.
3. Copy the **Account number** and check the name.
4. Send the money from your bank app before the time runs out.

**In chat**

Type `pay INV-0042`. Taskiem answers "Getting an account number for INV-0042: it comes here in a moment." Then it sends the amount, the number, the bank and the name.

**What happens next:** the bill is marked paid by itself when the money lands. You and the supplier both see it in your chat, and you get a receipt. If you have another bill from the same supplier, **Pay the next one** opens it.

**To undo it:** if you have not sent money, do nothing. The number expires. If you have sent money, Taskiem cannot call it back. Write to the supplier.

### Get more time, or a new account number

The number is good for about 60 minutes. The screen counts down, "Good for 59:55".

**On the web**

1. Open **Bills** and open the bill.
2. If you need more time, press **I need longer**. You get a different number that lasts longer. Use the new one. The button shows only when the supplier's payment company allows it, and only once.
3. If it says "This number has expired. Don't send to it", press **Get a new number**.

**On the phone**

1. Open **Bills** and open the bill.
2. Tap **I need longer**, or **Get a new number** if the old one has expired.

**In chat**

Type `pay INV-0042` again after the old number has expired.

**What happens next:** the new number replaces the old one on the bill. You can only ask for a few numbers for one bill in an hour. After that, wait, or pay another way.

**To undo it:** there is nothing to undo. No money moved.

### Pay part of a bill

Some suppliers take a bill in parts and some want it all at once. The supplier decides, on their invoice.

**On the web**

1. Open **Bills** and open the bill.
2. Press **Other ways to pay**, then **Pay on their checkout**. When it is the only way, press **Pay ₦…**.
3. On the supplier's page, type the part under **Amount to pay (₦, optional)**. You see this box only when they take parts.
4. Pay as the page says.

**On the phone**

1. Open **Bills** and open the bill.
2. Tap **Pay ₦…**, then **Pay on their checkout**. Type the part on the page that opens.

**In chat**

You cannot choose a part by typing. `pay INV-0042` asks for all that is left.

**What happens next:** the bill turns **Part-paid** and shows what is left. If you sent less than the amount to a transfer number, the card says "Received ₦4,000 of ₦9,000. ₦5,000 left" and shows **Pay the rest**. Press it for a new number for the rest.

**To undo it:** Taskiem cannot call a payment back. Write to the supplier.

### Pay from your Taskiem wallet

This pays all that is left on the bill, at once. You need a Taskiem wallet with enough money in it. The Taskiem wallet may not be on yet for every business.

Check the supplier and the amount first. **You cannot call this money back.**

**On the web**

1. In the menu, under Money, choose **Bills** and open the bill.
2. Press **Pay from wallet**.
3. Check the amount, the fee, **Wallet now** and **After paying**. If it says "Not enough in your wallet", add the amount it names, then come back.
4. Type your 4-digit **Your PIN**, or press **Use passkey** to use this device's lock in its place. Never give your PIN to anybody. Taskiem never asks for it in a message.
5. Press **Pay ₦…**.

**On the phone**

1. Tap the **Today** tab, then the **Money in today** amount, then **Bills**, and open the bill.
2. Tap **Pay ₦…**, then **Pay from Taskiem**. On the bill's card in the supplier's chat, tap **Pay from wallet**.
3. Check the amount and the fee. If the wallet holds too little, the phone says how much to add.
4. Confirm with your PIN, your fingerprint or your passkey.

**In chat**

You cannot do this by typing. In your chat with the supplier, on the web or the phone, the bill's card has **Pay from wallet**.

**What happens next:** you see "Paid ₦5,000 to Bayo Rice Mills". If the supplier has a Taskiem wallet, the money arrives at once and it is free. If they do not, it goes by bank transfer: a small bank fee is taken, and it says "Paying Bayo Rice Mills. The bill turns Paid when it lands." For a moment the bill may say **Paid, not confirmed**.

**To undo it:** you cannot. Ask the supplier to send it back.

### Ask to pay from the wallet

You see this when you manage bills but may not pay from the wallet yourself.

**On the web**

1. In the menu, under Money, choose **Bills** and open the bill.
2. Press **Ask to pay from wallet**. It is sent at once: nothing more is asked.

**On the phone**

1. Open **Bills** and open the bill.
2. Tap **Pay ₦…**, then **Ask to pay from wallet**. The bill's card in the supplier's chat has the same button.

**In chat**

You cannot do this by typing. If your WhatsApp, Telegram or Slack is linked, a supplier's reminder about a bill comes with a **Pay** button. Pressing it asks for approval in the same way. Those apps may not be on yet for every business.

**What happens next:** you see "Sent to Ada to approve", with the name of the person who can approve. The bill says **Being paid**. No money has moved. If nobody approves within 48 hours, nothing is paid and the bill goes back to **To pay**.

**To undo it:** you cannot take it back from the bill. Ask the person to reject it.

### Approve or reject a bill payment

Read the supplier and the amount first. Once you approve, the money leaves and you cannot call it back.

**On the web**

1. Open **Approvals** from the menu or from the bell.
2. Find **Pay bills from linked suppliers**. It shows the amount, the bill's number and the supplier.
3. Press **Approve** or **Reject**. You can write a comment.
4. Press **Confirm**.

**On the phone**

1. Open **Today** or your chat with Taskiem. The request is a card that says it needs your OK.
2. Tap **Approve** and check it, or tap **Decline**.

**In chat**

On the web, open your chat with Taskiem. The request is a card there with **Decline** and **Approve**. If you linked WhatsApp or Telegram, type `approvals` there.

**What happens next:** approved, the money goes from the wallet to the supplier. Rejected, nothing is paid and the bill can be paid again. If the wallet did not hold enough when you approved, nothing leaves and the bill goes back to **To pay**. The person who asked is told in the bell how it ended: "Paid", "Refused, not paid" with your comment, or "Not paid" with what to do.

**To undo it:** a rejected payment can be asked for again. An approved one cannot be called back.

### Pay on the supplier's own page

**On the web**

1. Open **Bills** and open the bill.
2. Press **Other ways to pay**, then **Pay on their checkout**. If it is the only way, the button is **Pay ₦…**. A new tab opens.
3. Pay there, by card or bank, as the page offers.

**On the phone**

1. Open **Bills** and open the bill.
2. Tap **Pay ₦…**, then **Pay on their checkout**.

**In chat**

Type `bill INV-0042`. The answer has the link to the page when the supplier has one.

**What happens next:** the bill changes by itself when the supplier's payment company says the money came. Card payments may not be on yet for every business.

**To undo it:** Taskiem cannot call the payment back. Write to the supplier.

### Pay into the account the supplier gave you

Some suppliers give your business an account number of its own, to use every time. When they have, the bill shows it.

**On the web**

1. Open **Bills** and open the bill.
2. Under **How to pay**, read the account number and the bank.
3. Send the money from your bank app. Put the bill's number, such as INV-0042, in the transfer's note.

**On the phone**

1. Open **Bills** and open the bill.
2. Under **Or pay them yourself**, tap **Copy** beside the number.
3. Send the money from your bank app, with the bill's number in the note.

**In chat**

Type `bill INV-0042`. The answer names the account number when there is one.

**What happens next:** the money is counted by itself. With the bill's number in the note it counts towards this bill. Without it, it counts towards your oldest invoice from them first.

**To undo it:** Taskiem cannot call the money back. Write to the supplier.

### Say you paid outside Taskiem

Use this when you paid in cash, or into an account Taskiem does not know. The supplier is told. **You cannot take it back**, so check the amount.

**On the web**

1. Open **Bills** and open the bill.
2. Under **Something else**, press **Paid outside Taskiem**.
3. Type the **Amount (₦)** and choose **How**: **By transfer**, **In cash** or **Another way**.
4. Press **Record it**.

**On the phone**

1. Open **Bills** and open the bill.
2. Tap **Paid outside Taskiem**.
3. Type the amount, choose how you paid, and tap **Record it**.

**In chat**

You cannot do this by typing. In your chat with Taskiem, open **Tools**, then **Bills**, and open the bill. Press **I paid outside Taskiem**, fill it in, and press **Tell Bayo Rice Mills** (it shows your supplier's name).

**What happens next:** you see "Recorded, and the supplier is told". The bill says "You said you paid ₦10,000 outside Taskiem." The amount left to pay does not change until the supplier confirms they have the money. If you say it a second time, the new amount is added to the first: the form tells you what you said already.

**To undo it:** you cannot. Write to the supplier in your chat with them. Do not record it again: the amounts add up.

### Query a bill that is wrong

The supplier is told, and the bill cannot be paid from Taskiem until they settle it. **You cannot take a query back yourself.**

**On the web**

1. Open **Bills** and open the bill.
2. Under **Something else**, press **Query this bill**.
3. Under **What is wrong**, write it in up to 500 letters.
4. Press **Send the query**.

**On the phone**

1. Open **Bills** and open the bill.
2. Tap **Query this bill**.
3. Write what is wrong and tap **Send the query**.

**In chat**

You cannot do this by typing. In your chat with Taskiem, open **Tools**, then **Bills**, and open the bill. Press **Question it**, write it, and press **Send the question**.

**What happens next:** the bill says **Queried**. The supplier either lets the invoice stand or takes some money off. You are told "Bayo Rice Mills settled your query on INV-0004", with what they took off. Then you can pay it.

**To undo it:** ask the supplier to settle it. Only they can.

## Every setting

These are under **Paying bills**, on the **Bills** page. They are one set for the whole business. On the web they are beside the list while no bill is open, or above the list on a smaller screen.

### Pay bills from Taskiem

- **What it does:** lets your people pay bills from your Taskiem wallet, or ask to.
- **Choices:** on or off.
- **Starts as:** on when your business has a Taskiem wallet, off when it does not.
- **When you change it:** off takes away **Pay from wallet** and **Ask to pay from wallet**. The other ways to pay stay.
- **Who can change it:** an owner, and anyone in a role allowed to pay people.
- **Where:** web: Money, **Bills**, **Paying bills**. Phone: **Today**, **Money in today**, **Bills**, **Paying bills** at the bottom.

### Pay from

- **What it does:** says which money bills are paid from.
- **Choices:** your Taskiem wallet ("Free to suppliers on Taskiem"), or another payments account you connected to Taskiem ("A bank fee on each payment").
- **Starts as:** your Taskiem wallet, when you have one.
- **When you change it:** the next payment uses it. Payments already made stay as they are.
- **Who can change it:** an owner, and anyone in a role allowed to pay people.
- **Where:** web: Money, **Bills**, **Paying bills**. Phone: **Today**, **Money in today**, **Bills**, **Paying bills** at the bottom.

### Who approves

- **What it does:** says whose role may pay a bill at once and approve payments other people ask for.
- **Choices:** the owner, the built-in role **Approver**, or a role your business made itself that may decide approvals. Shift manager and Cashier are not in the list.
- **Starts as:** **The owner**.
- **When you change it:** new requests go to people in that role. An owner can still pay at once.
- **Who can change it:** an owner, and anyone in a role allowed to pay people.
- **Where:** web: Money, **Bills**, **Paying bills**. Phone: **Today**, **Money in today**, **Bills**, **Paying bills** at the bottom.

### Limits on one payment from the wallet

- **What it does:** says what you must confirm with, by how big the payment is.
- **Choices:** a PIN pays up to ₦100,000 at a time and ₦200,000 a day. A fingerprint on the phone pays up to ₦500,000 at a time and ₦1,000,000 a day. A passkey pays any amount.
- **Starts as:** these limits.
- **When you change it:** you cannot change them. For more, use a passkey. You add one on the web under **Account**.
- **Who can change it:** nobody.
- **Where:** on the sheet where you confirm the payment.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| "A bill from Bayo Rice Mills" | Owners and admins | A supplier sends an invoice. Not for an order you must pay now. |
| "Bayo Rice Mills changed bill INV-0042" or "cancelled bill INV-0042" | Owners, admins, shift managers and operators | The supplier changes or cancels it. |
| "Bayo Rice Mills: a reminder about INV-0042" | Owners, admins, shift managers and operators | The supplier's reminder about a late bill. |
| "Bayo Rice Mills settled your query on INV-0042" | Owners and admins | They let it stand or take money off. |
| "Approval waiting: Pay bills from linked suppliers" | People who may approve | Somebody asks to pay from the wallet. |
| "Paid Bayo Rice Mills ₦5,000 (INV-0042)", or "Not paid" or "Refused, not paid" | The person who asked to pay it | The payment from the wallet ended. It says why when it was not paid. |
| "Payment of INV-0042: look at it" | Owners and admins | A payment went out but Taskiem does not know how it ended. |
| "INV-0042: the money reached Bayo Rice Mills, no bill paired" | Owners and admins | Three days after, the supplier has not counted it on this bill. |

They come in the bell. They also come on WhatsApp, Telegram or Slack to people who linked one, which may not be on yet for every business.

**The supplier is told** when you say you paid outside Taskiem, and when you query a bill. When you pay by transfer or from the wallet, both of you see it in your chat.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Your wallet does not hold enough for this: add money, or pay by transfer instead. Nothing left your wallet." | Add money to the wallet, or use another way. |
| "Your wallet can't send this much at once; pay by transfer instead. Nothing left your wallet." | Use **Pay by transfer** or the supplier's page. |
| **Pay from wallet** does not show on a bill | The supplier has no Taskiem wallet and has given you no account number, so the wallet has nowhere to send the money. Pay on the supplier's page if the bill offers it. |
| "There is no way to pay Bayo Rice Mills from Taskiem yet: they have given no account number or payment page." | Pay them another way, then say so on the bill. |
| "Bayo Rice Mills has not given your business an account number to pay into; pay on the invoice's page instead" | The supplier has no Taskiem wallet and has given you no number. Nothing was paid. Pay on their page. |
| "That PIN is not right. 4 tries left." | Type it again. After five wrong tries it locks for 15 minutes. |
| "Too many wrong PINs: your PIN is locked for 15 minutes, until 14:35. Use your passkey instead." | Wait 15 minutes, or use your passkey. |
| "A PIN pays up to ₦100,000 at a time: confirm this one with your fingerprint or passkey." | Confirm with one of those. |
| "Over ₦500,000: confirm with your passkey." | Use a passkey. |
| "You send this for approval: Ask to pay from wallet." | You may not pay at once. Use **Ask to pay from wallet**. |
| "paying bills from your wallet is turned off. Turn it on in Money › Bills, or pay by transfer" | Somebody who may pay money turns on **Pay bills from Taskiem**. |
| "only someone who may pay money changes how bills are paid" | Ask an owner to change the setting. |
| "a payment of this bill is already under way" | Wait for it to end. Do not pay twice. |
| A message that you sent money "for this bill that the supplier has not counted yet" | You paid from Taskiem already. Write to the supplier. Do not pay again. |
| "This bill is queried: pay once the query is settled." | Ask the supplier to settle your query. |
| "Nothing is left to pay on this bill." | It is paid already. |
| "the supplier takes this bill paid in full" | They do not take parts. Pay all of it. |
| "Bayo Rice Mills can't give an account number for one payment: pay on their checkout or from Taskiem." | Use one of the other ways on the bill. |
| "Their bank did not answer. Try again, or pay another way." | Try again in a few minutes. |
| "Too many numbers asked for this bill. Try again in an hour, or pay on their checkout." | Wait, or use the supplier's page. |
| "This number has expired. Don't send to it" | Press **Get a new number**. |
| "an amount, and how: transfer, cash or other" | On **Paid outside Taskiem**, type the amount and choose how. |
| "the bill is queried already" | The supplier has your query. Write to them in the chat. |

**You sent the money and the bill does not change.** Check that you used the number on the bill and that your bank app says it went. If you sent it to another account of the supplier, press **Paid outside Taskiem** so they can confirm it.

**You sent money to a number that had expired.** Write to the supplier. Depending on their payment company, it is counted anyway, kept, or sent back by the bank.

**"the money reached Bayo Rice Mills, no bill paired".** Your payment arrived but the supplier has not counted it on this bill. They may have counted it on an older one. Press **It was for this bill** and they are told. The button is on the bill, on the web and the phone, and on the message if it came on WhatsApp, Telegram or Slack.

**"Not known yet: it may have been paid."** Open the bill and check before you pay again.

**The first payment asks for a second person.** In some businesses a second person must agree before bills can be paid from the wallet at all. You see "Waiting for … to approve paying bills from your wallet". Nothing is paid yet. When they have agreed, pay again.

## What it does not do

- It does not bring in invoices from businesses you are not linked with, or paper invoices.
- It does not pay a bill by itself on its due date.
- It does not pay several bills in one go.
- It has no box to pay part of a bill from the wallet. Use the supplier's page if they take parts.
- It cannot call money back.
- It does not let you change a bill. Only the supplier can.
- It cannot take back a query, or something you said you paid.
- It does not list cancelled bills. You can still open one from your chat with the supplier or from the message.

## Questions people ask

**Where are my bills?** On the web: Money, then **Bills**. On the phone: the **Today** tab, the **Money in today** amount, then **Bills**. In chat, type `bills`.

**Wetin I dey owe?** Type `what do i owe` to Taskiem. It lists every supplier and every bill.

**Which way to pay is free?** From your Taskiem wallet to a supplier who also has a Taskiem wallet. To other suppliers a small bank fee is shown before you pay. For a transfer from your own bank app, your bank decides.

**Why do I see "Ask to pay from wallet" and not "Pay from wallet"?** You are not in the role that pays at once. Send it, and the person named approves it.

**Can my shift manager pay bills?** They can pay by transfer or on the supplier's page. From the wallet they can only ask. For more, an owner makes a new role that may pay people and decide approvals, gives it to them, and chooses it under **Who approves**.

**Do I use the same account number next time?** No. The number under **Pay by transfer** is for one bill and it expires. Only a number under **How to pay** (on the phone, **Or pay them yourself**) is yours to keep using.

**I sent less than the amount. Is it lost?** No. The bill shows what came and what is left. Press **Pay the rest**.

**I said I paid cash and it still says To pay. Why?** The supplier has not confirmed it yet. Write to them in the chat.

**The goods did not all come. Do I pay everything?** Press **Query this bill** and say what is missing. The supplier can take money off. For an order made on Taskiem, say what came on the order itself first: open the order and press **Not all came**. See Orders to a linked supplier (`stock/orders-to-a-linked-supplier`).

**Why can't I see the wallet buttons?** There may be no Taskiem wallet, **Pay bills from Taskiem** may be off, the bill may be queried, or an account number may be open on it.

**Will anyone from Taskiem ask for my PIN?** No. Never give it to anybody.

## Related

- When they say they paid (`invoices/they-say-they-paid`): what the supplier does when you say you paid.
- Statements (`linked/statements`): all that you and one linked business owe each other.
- Orders to a linked supplier (`stock/orders-to-a-linked-supplier`): the orders these bills come from.
- Your wallet (`money/your-wallet`): turning it on and adding money.
- What staff may pay (`paying/what-staff-may-pay`): letting a role pay people.
- Pay someone (`paying/pay-someone`): paying a person or a business that did not send a bill.
- Airtime, data, electricity and TV (`paying/airtime-data-electricity-tv`): the other kind of bills.
