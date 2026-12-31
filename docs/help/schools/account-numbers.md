---
id: schools/account-numbers
title: Students' account numbers
area: schools
also_called: [student account number, virtual account for students, each child their own account, school fees account number, issue account numbers, issuing connection, school wallet, director's BVN, parent's BVN, send account number to parents, siblings share credit, "Not issued", "Check with the rail", "Cannot be issued yet", "Waiting on the bank", KYC_REQUIRED]
for: [owner, staff, family]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam officer, head teacher]
who_can_change: [owner, admin, operator, bursar]
needs: [schools, money and invoices, a Taskiem wallet or a payments account that can make account numbers]
on: [web, phone]
sources: [web/src/pages/SchoolAccounts.tsx, web/src/pages/SchoolAccountParts.tsx, web/src/pages/Schools.tsx, web/src/lib/schoolAccounts.ts, web/src/lib/schoolFamily.ts, web/src/lib/schools.ts, web/src/lib/settingsMenu.ts, mobile/lib/school/school_setup.dart, mobile/lib/school/students_page.dart, mobile/lib/school/school_tab.dart, mobile/lib/school/school_words.dart, mobile/lib/main.dart, api/schools.go, api/schools_accounts.go, api/schools_wallet.go, api/receive_money.go, engine/schools/accounts.go, engine/schools/family.go, engine/schools/naming.go, engine/invoicing/naming.go, engine/whatsapp/templates.go, engine/access/access.go]
verified: 9e61d4cf4
---

# Students' account numbers

## What it is

Each student can have a bank account number of their own. Parents pay school fees into it by ordinary transfer, from any bank. Taskiem knows which child the money is for, and counts it on that child's fees by itself, the oldest term first.

The number stays the same every term. It belongs to the school, so it is safe to give to parents.

This is there once **Schools** is turned on.

## When to use it

- Parents pay into one school account, and you cannot tell which child each payment is for.
- A new student has no account number yet.
- A parent asks for their child's account number.
- A student's page says **Not issued** or **Check with the rail**.
- A child may be overpaid one day, and you want the rest to go to their brother or sister.

## Words you will see

- **Issue**: to make an account number for a student.
- **Issuing connection**: the payment service that makes the numbers. The phone calls it **Issued by**. It can be **Taskiem (your wallet with Taskiem)**, or your own account with iswallet, Paystack, Flutterwave or Moniepoint.
- **The rail**: that payment service. The phone says "the bank".
- **Batch**: many account numbers made in one go.
- **BVN**: Bank Verification Number, 11 digits. **NIN**: National Identification Number, 11 digits.
- **Credit**: money paid that is more than the fees owed.

## Where to find it

- **Web, all students:** in the menu, choose **Schools**, then the **Account numbers** tab.
- **Web, one student:** **Schools**, then **Students**, open the student, and go to **Account number**.
- **Web, who makes the numbers:** **Schools**, then the **Settings** tab, and go to **Students' account numbers**. Only an owner has this tab.
- **Phone, all students:** tap the **School** tab, then **School settings**, then **Issued by**.
- **Phone, one student:** tap **School**, then **Students**, then the student. The number is under the green part.
- **Chat:** not in chat.

## Who can use it

**To choose who makes the numbers, or open the school's wallet:** only an owner.

**To issue numbers and send them to families:** an owner, an admin, an operator and the bursar.

**To see the numbers:** those four, and an auditor, a viewer, an exam officer and a head teacher. They see no buttons to issue or send.

**On the phone**, those who only look see how the last issuing went under **Account numbers**, in the **School** tab, and each number on the student's page.

**The name on the account** has the child's name in it, so it is hidden as **G•••**. Only an owner, or someone with a role of your own that may show personal details, can show it.

**Other staff**, such as a cashier, see "You do not have access to this. An owner can give it to you, under Team." The person at the gate sees only the gate.

The Taskiem wallet may not be on yet for every school. Until it is, connect a payments account of the school's own.

## How to

### Choose who makes the account numbers

Do this once, before you issue the first number. If the school has no payments account, turn on Schools first and then open a Taskiem wallet (`money/receive-money`). Your wallet is then chosen here by itself, and you can go straight to issuing.

To use the school's own iswallet, Paystack, Flutterwave or Moniepoint account, connect it first (`money/receive-money`, "Use a payment company you already have instead").

**On the web**

1. In the menu, choose **Schools**, then **Settings**.
2. Go to **Students' account numbers**. Under **What each can do**, read what each service needs and charges.
3. Choose one under **Issuing connection**.
4. For **Taskiem (your wallet with Taskiem)** there is no wallet to type. For your own iswallet account, a box called **Wallet the numbers pay into** opens. Type the wallet's id, or make a wallet with the steps in "Create the school's wallet with iswallet".
5. Press **Save**.

**On the phone**

The phone only shows which service is chosen, under **Issued by**. Choose it on the web.

**What happens next:** you see "Account number settings saved". No number is made yet, and nobody is told.

**To undo it:** choose another service and save. Numbers already made stay on their students and still take money. On each student's page you can then also issue a new number from the new service.

### Create the school's wallet with iswallet

This is only for a school with its own iswallet account and no wallet there. With **Taskiem (your wallet with Taskiem)** there is nothing to do here. You need the school's business email and the BVN of a director.

What the wallet holds cannot easily be changed later. If you are unsure, ask iswallet first.

**On the web**

1. In **Schools**, **Settings**, choose your iswallet account under **Issuing connection**.
2. Press **Create the school's wallet**. It does not show if a wallet of this account is already saved.
3. Choose what it holds:
   - **It holds parents' fees**: the money is kept in the school's own account at iswallet's bank. This is chosen for you.
   - **It holds only the school's own money**: the money is kept with iswallet's and counted as the school's.
4. Type **The school's business email** and **The director's BVN**.
5. Press **Create the wallet**.

**On the phone**

This cannot be done on the phone. The phone says "The school's wallet is set up once, on the web".

**What happens next:** you see "The school's wallet is ready: students' numbers will pay into it". It is saved as the issuing connection. The BVN and email are sent to iswallet once, and Taskiem does not keep the BVN.

**To undo it:** a wallet cannot be removed from Taskiem. You can choose another service.

### Issue account numbers to every student who has none

This makes real account numbers. A number cannot be taken away again in Taskiem. Families are not told: you send each number afterwards.

**On the web**

1. In the menu, choose **Schools**, then **Account numbers**.
2. Press **Check who gets one**. Nothing is made yet. You read how many will be issued, how many have one already, and what the service charges.
3. Read **Cannot be issued yet** and **Waiting**, if they show. Each student is listed with the reason.
4. Press the button that says how many, such as **Issue 40 account numbers**.

**On the phone**

1. Tap **School**, **School settings**, then **Issued by**. It checks by itself.
2. Look at **To issue now**, **Waiting on the bank** and **Cannot yet**. Tap a student under **Cannot yet** to open their page.
3. Tap the button that says how many, such as **Issue 14 account numbers**.

**What happens next:** the page counts them as they are made. You can leave it: the work goes on. At the end you see "Done: 40 accounts issued of 40." Any student who did not get one is under **Not issued**, with the service's reason. One batch makes at most 500, and one batch works at a time. For more, check and issue again when it ends. A student never gets two numbers from the same service this way.

**To undo it:** it cannot be undone.

### Issue one student's number, or try again

**On the web**

1. Open the student: **Schools**, **Students**, then the student.
2. Go to **Account number** and press **Issue the account number**. After a failure the button is **Try again**.
3. With Flutterwave, first type **Parent's BVN** or the **NIN**. It is sent to Flutterwave for this account and never kept.

**On the phone**

1. Tap **School**, **Students**, then the student.
2. Beside **Their account number**, tap **Issue**, or **Try again**.

With Flutterwave, a sheet asks for **A parent's BVN or NIN** first. Type one of them, 11 digits, and tap **Issue the account number**. It is sent once and never kept.

**What happens next:** you see "Account number issued", and the number shows with its bank. The family is not told until you send it.

**To undo it:** it cannot be undone.

### Finish a number that says "Check with the rail"

This shows when the answer of the payment service was lost. A number may have been made already, so Taskiem does not ask again by itself.

**On the web**

1. Sign in to the payment service's own website and look for an account in the child's name.
2. If there is none, open the student's page in Taskiem and press **I checked: issue it again**.

**On the phone**

1. Look on the payment service's own website first.
2. On the student's page, under **Check with the bank**, tap **I checked: issue it again**.

**What happens next:** the number is made and shows on the page.

**To undo it:** it cannot be undone.

### Copy a student's account number

**On the web**

1. Open the student's page and go to **Account number**.
2. Press **Copy** beside the number. To read the name on the account, press **Show the account's name**.

**On the phone**

1. Open the student's page.
2. Tap **Copy** beside **Their account number**. The bank and the name are under it.

**What happens next:** the number is copied, to paste where you like. Nobody is told.

**To undo it:** there is nothing to undo.

### Send the account number to the family

This sends a message to every guardian of the child who has a phone number in Taskiem. It goes at once.

**On the web**

1. Open the student's page and go to **Account number**.
2. Press **Send the account number to the family**.

**On the phone**

1. Open the student's page.
2. Under the number, tap **Send to the family**.

**What happens next:** the web says how it went, such as "Sent by SMS to 1 guardian." The phone says "Sent to the family". If nobody got it, both say why. Press it again to send it again. There is no button to send all the students' numbers at once.

**To undo it:** a message that has gone cannot be called back.

### For a parent: pay into your child's account number

You do not need a Taskiem account.

**On the web**

1. Open the link the school sent you. Your child's account number is on the page, with its bank and its name.
2. In your bank's website or app, make a transfer to that number.
3. Before you send, check the name your bank shows. It should be the name in the school's message.

**On the phone**

1. Find the school's message, or open its link.
2. Use your bank's app or USSD code to transfer to the number.
3. Check the name before you send.

**What happens next:** the money is counted on that child's fees. Your receipt shows on the school's page for your family. The school may also send it to you. If you have more than one child, use each child's own number.

**To undo it:** a transfer cannot be undone in Taskiem. Ask the school's bursar if you paid into the wrong child's number.

## Every setting

**What each service needs and charges**, as the screen says under **What each can do**. No service lists a charge for making a number. Each takes its part from every payment.

| Service | What it needs | What it takes from each payment |
| --- | --- | --- |
| Taskiem's wallet, or your own iswallet | The wallet, with its email and the director's BVN | 1.4%, at most ₦2,000 |
| Paystack | A guardian's email for each child, one no brother or sister uses. A registered business that has gone live. At most 1,000 numbers unless Paystack raises it | 1%, at most ₦300 |
| Flutterwave | A guardian's email, and a parent's BVN or NIN for each child, typed on the student's page | 2%, plus VAT |
| Moniepoint | A guardian's email for each child | Not stated |

### Issuing connection

- **What it does:** says which payment service makes the students' numbers.
- **Choices:** **None chosen**, **Taskiem (your wallet with Taskiem)**, or a connected iswallet, Paystack, Flutterwave or Moniepoint account.
- **Starts as:** **None chosen**. Opening a Taskiem wallet while Schools is on chooses that wallet.
- **When you change it:** new numbers come from the new service. Numbers already made keep working.
- **Who can change it:** an owner.
- **Where:** on the web. The phone only shows it.

### Wallet the numbers pay into

- **What it does:** says which iswallet wallet receives the fees.
- **Choices:** the wallet's id, at most 200 characters. Only for the school's own iswallet account.
- **Starts as:** empty, and it must be filled in.
- **When you change it:** numbers made after that pay into the new wallet.
- **Who can change it:** an owner.
- **Where:** on the web.

### Count the rest towards brothers' and sisters' fees

The web calls it "When a student's account takes more than their own fees, count the rest towards their brothers' and sisters' fees, oldest first". The phone calls it **Siblings share credit**.

- **What it does:** when a child's account is paid more than that child owes, the rest pays what a brother or sister in the same family owes.
- **Choices:** on or off.
- **Starts as:** off. The rest stays the child's own credit and pays their next invoice.
- **When you change it:** it is used for payments counted from then on. A credit a child has already stays theirs, for their next invoice.
- **Who can change it:** an owner.
- **Where:** on the web, in **Schools**, **Settings**, then **Save**. On the phone, in **School settings** under **Families**.

## Messages it sends

**The account number, to the family.** Only when someone presses send. It goes to each guardian with a phone number: on WhatsApp or Telegram if they get the school's updates there, and by SMS if not. It gives the child's name, the number, the bank, the name on the account, and a link to the family's page. By SMS it reads like this: "Sunrise Nursery and Primary: Ada Obi's own account number for school fees: 8820959002, Wema Bank, name SUNRISE NURSERY AND / ADA OBI. Pay the fees by transfer to it. Fees page: …"

Issuing a number sends nothing.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No connection here can issue account numbers yet." | The school has no wallet and no payments account that can make numbers. | Open a Taskiem wallet, or connect a payments account. |
| "Choose the connection that issues students' account numbers first, in Schools > Settings (only an owner can)." | No issuing connection is chosen. | Ask an owner to choose one, on the web. |
| "iswallet needs the wallet the numbers pay into." and **Save** is grey | Your own iswallet is chosen and no wallet is given. | Type the wallet's id or create one. |
| "… is no longer active in prod: reconnect it, or choose another in Schools > Settings." | The payments account was disconnected. | Connect it again, or choose another. |
| "… is not an active connection in prod that can issue account numbers: connect it first, or choose another" | The service you chose was disconnected while you were on the page. | Choose another. |
| "… needs an email for each account: add one to a guardian of the student's family" | The service needs a guardian's email. | Under **Schools**, **Families**, press **Change** beside the guardian and write the email (`schools/families`). |
| "… needs an email for each account, and the student has no family yet: add their guardians on Families" | The child is in no family. | Add a guardian with an email on the student's page (`schools/families`). |
| "Paystack opens one account per email, and this student's guardian email is a brother's or sister's already: give a guardian another email" | Two children of one family share an email. | Use another service, or give the guardian another email before each child's number is made. |
| "Flutterwave needs a parent's BVN or NIN for each account: issue it on the student's page" | Flutterwave numbers are made one by one. | Issue it on the student's page. |
| "A BVN or NIN has 11 digits." | A digit is missing or extra. | Type all 11. |
| "Only active students are issued account numbers" | The student is withdrawn or graduated. | Set the student to **Active** first, if they are back. |
| "the student's details were erased" | The child's personal details were removed. | No number can be made. |
| **Not issued**, "iswallet KYC_REQUIRED: the director's BVN is missing" | The payment service refused, in its own words. | Do what it says, then **Try again**, or check and issue again. |
| **Check with the rail**, or "the answer from … was lost" | The service did not answer in time. | See "Finish a number that says Check with the rail". |
| "The student's account is being issued now" | It is being made at this moment. | Wait two minutes. |
| "A batch is still issuing accounts: wait for it to finish" | Only one batch works at a time. | Wait, then check again. |
| "The plan changed since it was shown (students, guardians or accounts): check it again" | Somebody changed a student or family after you checked. | Press **Check again**. |
| "There is nobody to issue an account to" | Everybody who can have a number has one. | Nothing to do. |
| "The school's name was shortened to fit the rail's limit; the child's name is whole." | The name on an account has at most 31 characters. | Tell parents the name they will see. |
| "The child's name alone was too long for the rail and was cut: check what parents see." | The child's name is longer than 31 characters. | Tell the family the name they will see. |
| "Paystack names the account itself" | Paystack chooses the name, not Taskiem. | Tell parents the name they will see. |
| "Nobody could be reached (no phone on file, or too many messages this hour)". The phone says "Nobody could be reached: no guardian has a phone on file." | No guardian has a phone number. | Add a phone on the student's page, under **Family**. |
| "Nothing was sent: the student has no family yet. …" | The child is in no family. | Add a guardian on the student's page, then send it. |
| "Nothing was sent: their phone had as many messages this hour as one may get. …" | One number gets at most 5 messages in an hour. | Send it again after the hour. |
| "Student … has no account number yet" | You tried to send a number that is not made. | Issue it first. |

For a parent:

- **Your bank says the account does not exist:** check each digit against the school's message. If it is right, call the school.
- **You paid and the fees still show:** give it some time. If the money left your bank and your fees page has not changed, open the school's link and press **I have paid some other way**, or call the bursar.

## What it does not do

- It does not take back or close a number.
- It does not send all the families their numbers in one go.
- The phone cannot choose the service or open the school's wallet.
- Nothing here can be done in chat.
- It does not say how to pay into the school's main account. That number is under **Wallet**.

## Questions people ask

**Must every child have a number?** No. Fees can also be paid in cash, by a transfer to the school, or on the invoice's page. A child without a number still gets invoices.

**Will the number change next term?** No. It stays the same.

**Where does the money go?** Into the school's wallet or payments account that you chose.

**Can two brothers share one number?** No. Each child has their own. Siblings can share what is left over, if an owner turns it on.

**We changed from Paystack to our Taskiem wallet. Do old numbers still work?** The student keeps the old number too, and money paid into it still counts, as long as that Paystack account stays connected.

**Which bank will the numbers be at?** The payment service decides, and you cannot choose a bank. The bank's name shows beside each number once it is made.

**Why do I see S••• in place of the name?** The name on the account shows the child's name, and you may not see it. Ask an owner.

**The parent wants to use POS or cash.** Record it by hand. See Record a payment at the desk (`schools/payments`).

## Related

- Open a Taskiem wallet to be paid into (`money/receive-money`): the school's wallet.
- Families (`schools/families`): the guardians and their phones.
- Import students (`schools/import-students`): guardians' emails for many children at once.
- Record a payment at the desk (`schools/payments`): cash, transfer or POS.
- Receipts (`schools/receipts`): what the family gets after paying.
- The family's page (`schools/family-page`): where a parent finds the number.
- Match money to invoices (`invoices/match-money-to-invoices`): when a payment was not counted by itself.
