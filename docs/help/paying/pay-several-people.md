---
id: paying/pay-several-people
title: Pay several people
area: paying
also_called: [pay many people, bulk payment, bulk transfer, pay a list, paste a list of accounts, pay all riders, pay workers together, pay these, one passkey for everybody, Friday pay, pay plenty people, same as last time, lists paid before]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: [a Taskiem wallet that is open, a passkey]
on: [web, phone, chat]
sources: [engine/dispatch/paid_directly.go, engine/alerts/payments.go, web/src/pages/PayBatch.tsx, web/src/pages/Payments.tsx, web/src/pages/PhotoRead.tsx, web/src/pages/Dispatch.tsx, web/src/lib/batches.ts, web/src/lib/payments.ts, web/src/lib/team.ts, web/src/App.tsx, mobile/lib/chat/pay_many.dart, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/pay_confirm.dart, mobile/lib/chat/payments_page.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/riders_page.dart, mobile/lib/chat/photo_text.dart, api/payment_batches.go, api/payments.go, api/payments_after.go, api/payments_chat_list.go, api/payments_chat_result.go, api/chat_tools.go, api/chat_actions.go, api/areas.go, engine/dispatch/payouts.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Pay several people

## What it is

You put many people on one list, with how much each one gets. Taskiem checks every account with its bank and shows you the names. Then you pay all of them at once, with one passkey.

The money leaves your business's Taskiem wallet. Each person is still a separate payment, so one can fail while the others are paid.

## When to use it

- It is Friday and you pay six workers.
- You owe several riders for their deliveries.
- You have a list of names and account numbers in a message, in a notebook or in a file.
- You pay the same people every week.

To pay only one person, use Pay someone (`paying/pay-someone`).

## Words you will see

- **Passkey**: confirming with your fingerprint, your face or your phone's lock.
- **Check the list** (web) or **Check** (phone): Taskiem asks each bank for the account's name. Nothing is paid yet.
- **Held out**: people who will not be paid with this list, each with the reason.
- **To confirm**: the list is checked and waits for your passkey.
- **Sending**: the payments are on their way.
- **Waiting for an OK**: a staff member paid, and an owner must agree first.
- **Some not paid**: some went and some did not.
- **Refused**: that person was not paid, for the reason beside it.
- **First payment to this account.**: your business has never paid it before. Check the name well.
- **Lists paid before** (web) or **Paid together** (phone): your old lists.

## Where to find it

- **Web:** in the menu, under Money, choose **Pay people**, then **Pay several people**.
- **Phone:** tap the **Wallet** tab, tap **Send**, then **Several people**.
- **Chat:** type `pay these` to Taskiem, with the list under it.

Your old lists are on **Pay people** on the web, below the payments, under **Lists paid before**. On the phone, type `payments` in your chat with Taskiem, tap **Your payments**, and look under **Paid together**.

## Who can use it

An owner can pay any account on a list. No other role can pay people at first.

An owner can let a role pay people, and set its limit (`paying/what-staff-may-pay`). Somebody with that role:

- can pay only accounts your business has saved, and riders and staff
- needs an owner's OK for a payment over the limit, and for the first payment to an account or to a changed one.

Staff who may not pay do not see **Pay people** in the web's menu. On the phone, **Send** is grey: "Sending money is not set up for you. Ask an owner." In chat, Taskiem does not understand `pay these` from them.

You need a passkey. A PIN, a fingerprint alone or a code from an app is not enough for a list. Your passkey is yours. Never give a PIN, a password or a code to anybody, Taskiem included.

The Taskiem wallet, reading photos with AI, and WhatsApp and Telegram may not be on yet for every business.

## How to

### Put people on a list and check it

Nothing is paid in these steps.

**On the web**

1. In the menu, under Money, choose **Pay people**, then **Pay several people**.
2. Add people. You can use more than one way on the same list:
   - **Add saved accounts**: tick people your business has saved, then press **Add** and the number of people. **All of them** ticks everybody.
   - **Add riders**: riders you owe for deliveries. The amount due is filled in.
   - **Add staff**: staff with an account linked to them.
   - **Paste a list**: see Paste a list or use a photo, on this page.
   - **From your list**: people you collected from messages. It shows only when that list has somebody.
3. Type a name under **Name this list (optional)** if you like, such as "Friday pay".
4. For each person, fill **How much (₦)** and choose **What for**. You can type `45,000` or `45k`.
5. Take a person off with **Remove**.
6. Press **Check the list**.

**On the phone**

1. Tap the **Wallet** tab, tap **Send**, then **Several people**.
2. Choose **Saved accounts**, **Riders**, **Staff**, **Paste a list** or **From a photo of a list**. Tap the people, then tap **Add**. All riders are chosen to start with: tap one to leave it out. An owner also sees their own saved accounts there, marked **Yours**. Staff do not see payments made to those.
3. Type how much beside each person.
4. Tap **Say what for** under a name and choose. To choose once for all, use **What it is for, for everyone**.
5. If a **bank** is missing, tap it and choose the bank.
6. Tap **Add more** for more people, or the cross to take one off.
7. Tap **Check**.

**In chat**

1. Type `pay these`, or `pay these for wages`.
2. Go to a new line for each person. On the web, hold **Shift** and press **Enter** for a new line. **Enter** alone sends the message.
3. Write each person as name, account number, bank and amount: `Chidi 0123456789 GTBank 45k`. For somebody you saved, write `@chidi 45k`, or `@chidi 45k for rice`.
4. Send it.

A line can have an `@` name of something you saved, such as `@bayo 45k for rice`. Your list stays with Taskiem, even when a linked business's name starts the same way.

**What happens next:** Taskiem checks every account with its bank and opens the list. The phone calls it **Check before you pay**. In chat it answers "2 people, ₦17,000. Nothing is sent yet: open to check and pay with your passkey", with a link, and names anybody held out and any line it could not read.

**To undo it:** nothing is paid, so you can leave it. On the web press **Cancel the list**. On the phone, close it.

### Paste a list or use a photo

**On the web**

1. On **Pay several people**, press **Paste a list**. For a photo, press **From a photo of a list** and choose it. The first time takes longer.
2. Paste the lines, one person a line: name, account number, bank and amount, such as `Chidi 0123456789 GTBank 45k for wages`. For somebody you saved, `@chidi 45k` is enough.
3. Press **Read the list**.
4. A line Taskiem could not read is still added, with its amount and the reason. Fill what is missing, or press **Remove**.
5. Choose **What for** for anybody whose line does not say it.
6. Check every number and amount against your own list.

**On the phone**

1. Under **Several people**, choose **Paste a list**, or **From a photo of a list**.
2. Paste the lines and tap **Read the list**. Lines that could not be read stay in the box, with the reason. Fix them there and tap **Read the list** again.
3. Choose what it is for, and check every number and amount.

**In chat**

Type `pay these` with the lines under it. A photo of a list cannot be read this way.

**What happens next:** the people are on your list. If an account is one you saved, its `@` name shows. Nothing is paid.

**To undo it:** remove the person from the list.

A line with an `@` name, such as `@chidi 45k`, works only in chat. On the web and the phone, use the button for saved accounts instead.

### Pay the list

Money that is sent cannot be called back. Read each name the bank gave before you confirm.

**On the web**

1. Look at **Each person, as the bank named them**. Check the names, the amounts and the last four digits.
2. Look at **Held out**. These people are not paid.
3. Look at **Balance after**.
4. Press **Pay 3 people ₦17,500 with your passkey**, with your own figures, and confirm.

**On the phone**

1. On **Check before you pay**, read **Each person** and **Held out**.
2. Tap **Pay 3 people**, with your own number, and use your passkey.

If it says **Pay this list from the web**, this phone cannot use a passkey. Do it on the web, or pay each person alone.

**In chat**

You cannot pay by typing. Open the link in Taskiem's answer and confirm with your passkey.

**What happens next:** each person changes to **Sending**, then **Paid**. If staff paid and an owner must agree, it shows **Waiting for the owner's OK**. Your chat with Taskiem gets one line, such as "Paid 3 people ₦17,500 (Friday pay)". The payments count as costs, by what each was for. A refund is taken off the money in instead. Do not write them again as expenses, or they count twice.

**To undo it:** you cannot. If you paid the wrong person, ask them to send the money back.

### Pay all your riders

**On the web**

1. Open **Pay riders** from your riders' page, and press **Pay all riders**. The list opens with each rider who has a bank account and what they are due.
2. Check it, then pay it like any list.

You can also press **Add riders** on **Pay several people**.

**On the phone**

Open **Riders** and tap **Pay all riders**. Or choose **Riders** under **Several people**.

**In chat**

You cannot do this by typing.

**What happens next:** the riders are paid. Their deliveries stop showing as due in **Pay riders**, so nobody pays them twice. If a payment fails or comes back, those deliveries are due again.

**To undo it:** a payment that went cannot be called back.

### Change or cancel a list before you pay

**On the web**

- **Change the list** takes you back to the people and amounts, with the reason beside anybody held out. It shows only when you came from filling the list.
- **Cancel the list** stops it. It asks "Cancel this list? Nobody on it is paid."

**On the phone**

- **Back** takes you to the people and amounts.
- **Cancel it** stops the list. Closing a new list without paying also cancels it.
- If some people were already sent and some were not, **Let the rest go** stops the others.

**In chat**

You cannot do this by typing. Open the link, or leave the list unpaid.

**What happens next:** the list shows **Cancelled**. Nobody on it is paid or told.

**To undo it:** on the web, press **Same as last time** on the same page. A cancelled list is not kept under **Lists paid before**. On the phone, make the list again.

### Give the OK for a list staff paid (owners)

The money goes as soon as you give the OK.

**On the web**

1. Open the list from **Lists paid before**. It shows **Waiting for an OK**.
2. Check each name and amount.
3. Press **Give the OK for all** and use your passkey.

To agree to only some of them, open **Approvals** and press **Approve** or **Reject** on each.

**On the phone**

Open the list under **Paid together**, tap **Give the OK for all** and use your passkey.

**In chat**

You cannot give one OK for a whole list by typing.

**What happens next:** the payments are sent. This can take a few seconds to show. A payment to an account that changed since it was last paid is not included: approve it alone in **Approvals**.

**To undo it:** you cannot, once the money has gone.

### Pay the ones that failed again

First find out why it failed. Often the wallet did not have enough money.

**On the web**

Open the list and press **Pay the failed ones again**.

**On the phone**

Open the list and tap **Pay the failed ones again**.

**In chat**

You cannot do this by typing.

**What happens next:** a new list opens with the people whose payment failed, and those who were **Refused** because you paid them the same in the last day. Check it and confirm with your passkey. People already paid are not on it. People an owner refused are not on it either.

**To undo it:** cancel the new list before you pay it.

### Pay the same people again

**On the web**

1. In the menu, under Money, choose **Pay people** and find the list under **Lists paid before**.
2. Press **Same as last time**.

**On the phone**

Open the list under **Paid together** and tap **Same as last time**.

**In chat**

You cannot do this by typing.

**What happens next:** a new list opens with the same people and the same amounts, ready to check. You cannot change an amount on it. To change something, cancel it and make a new list.

**To undo it:** cancel the new list before you pay it.

If you paid somebody the same amount in the last day, the new list says so on their line. They are left out unless you choose **Pay again** beside them.

## Every setting

### Name this list (optional)

- **What it does:** helps you find the list later.
- **Choices:** your own words, up to 80 letters.
- **Starts as:** empty. The list is then called "A list of people". **Pay all riders** starts as "Riders' pay".
- **When you change it:** only this list's name changes. The people you pay do not see it.
- **Who can change it:** whoever makes the list, before it is checked.
- **Where:** web only.

### How much

- **What it does:** what that person gets.
- **Choices:** ₦1 or more, such as `45,000` or `45k`.
- **Starts as:** empty. For a rider, it is what is due to them.
- **When you change it:** only that person's payment changes.
- **Who can change it:** whoever makes the list, before it is checked.
- **Where:** each person on the list, web and phone. In chat, on each line.

### What for

- **What it does:** says what kind of cost the payment is, for your money reports.
- **Choices:** a bill, wages, a delivery, a refund, stock bought, or other.
- **Starts as:** a delivery for riders, wages for staff, what the line says on a pasted list, and nothing for the others, so you must choose. In chat, and on a list you collected from messages, it is **Other** if you do not say.
- **When you change it:** the payment is counted under that kind.
- **Who can change it:** whoever makes the list, before it is checked.
- **Where:** each person on the list. The phone can set all at once with **What it is for, for everyone**. In chat, write `pay these for wages`.

## Messages it sends

- **To a rider**, on the chat app they use with you: "Ada's Kitchen paid you ₦1,500 for a delivery on 30 Dec 2026, to your account ending 2345."
- **To a staff member**, in their chat with Taskiem and the chat app they linked: the same kind of message.
- **Nothing** is sent to a rider or a staff member for wages or a refund.
- **To anybody else you pay:** Taskiem sends nothing. Their bank may tell them.
- **To you**, in the bell: one notice when everybody on the list is done, such as "Your list Friday pay: 2 of 3 paid, ₦12,500", with who was not paid and why.
- **To you**, when you started the list from chat and you linked WhatsApp, Telegram or Slack: one message when the last person is done, such as "Paid all 3 people, ₦17,500." or "Paid 2 of 3 people, ₦12,500." with who was not paid and why.

You cannot turn off the message to a rider from the list.

## If something goes wrong

### I can't see it, or the button does nothing

- **Pay people** is not in the web's menu, or **Send** is grey on the phone: you may not pay people. Ask an owner.
- **Add riders** says "Online shop is not turned on for this business. An owner turns it on in Settings.": an owner opens **Settings**, **What your business uses** on the web. Paying people itself needs no part turned on.
- A staff member cannot be ticked, with "No account linked": an owner links an account on that person's page under **Staff**.
- A rider is not there, or cannot be ticked: nothing is due to them, or "No bank account kept: add one under Riders > Pay".

### Somebody shows Refused

"You paid Chidi Okeke ₦4,000 in the last day. Pay again?" means they got the same amount less than a day ago. They were not paid now. If you really mean to pay them again, press **Pay the failed ones again**, then choose **Pay again** beside them on the new list.

Before you confirm, such a person shows **Paid the same in the last day**. So does somebody who is on the list twice. They are left out until you choose **Pay again** beside them.

If an owner refused the payment, the line gives their reason if they wrote one.

### Somebody shows Not paid

The person's line says why, such as not enough money in the wallet. Put that right first. Then press **Pay the failed ones again**.

### It was refused, or somebody is held out

| What it says | What to do |
| --- | --- |
| "Your balance is ₦15,000: ₦3,000 short for all 3 people. The first 2 fit: take some out, or add money first." | Add money to the wallet, or change the list. |
| "Paying a list takes a passkey: add one under Account first." | On the web, open **Account** and add a passkey. |
| "add a passkey under Account first: paying needs one" | The same: add a passkey. |
| "This browser cannot use your passkey here." | Use the browser or phone where your passkey is. |
| "Guaranty Trust Bank has no account ••0000. Check the number and the bank." | Correct the number or the bank. |
| "your Taskiem wallet does not pay to UBA by that name: choose the bank again on the account in Saved." | Open the account in **Saved** and choose the bank from the list. |
| "Staff pay the business's saved accounts: ask an owner to save this one first." | You are not an owner. An owner saves the account, then you add it. |
| "There is no saved account by that name." | Check the `@` name. |
| "No account number of 10 digits on this line." | An account number has 10 digits. Correct the line. |
| "Which bank? None is named on this line." | Add the bank's name. |
| "How much? No amount on this line (like 45k)." | Add the amount. |
| "The bank did not say the account's name just now: try again in a moment." | Check the list again later. |
| "Up to 100 people a list." | Make a second list for the others. |
| "Pay at least ₦1." | Type a bigger amount. |
| "The batch changed since it was shown: look at it again." | Open the list again and check it. |
| "The account changed since it was last paid: call them on a number you know, then approve it in Approvals." | Call the person before you agree. |
| "You confirmed this one: another owner gives its OK." | Ask another owner. |
| "Nothing was paid to them yet: your OK did not reach this payment. Confirm it again on its own in a moment." | On the web, open that payment and confirm it. On the phone, tap **Confirm again** beside the person. |
| I can't see **Add riders**, or **Riders** on the phone | Your role may pay people but may not see what riders are due. Ask an owner to add them. |
| "Connect a payments account first: people are paid from it." | An owner turns on **Receive money with Taskiem**. |
| "Too many lists read just now: wait a minute." | Wait, then try again. |

### The phone says "Not known yet"

"Not known yet: they may have gone. Taskiem is asked again; nobody is paid twice." Your phone lost its connection. Wait on the page until it shows how each payment went. Do not make a new list.

## What it does not do

- It does not pay more than 100 people on one list.
- It does not pay by itself on a day you choose. Somebody must confirm each time.
- It does not work out salaries, tax or payslips. That is Payrolla.
- It does not read a file such as Excel. Copy the lines and paste them.

## Questions people ask

**Can I pay with my PIN?** Not a list. A list needs a passkey. One person alone can be paid with a PIN on the phone.

**If one person's account is wrong, are the others still paid?** Yes. The wrong one is held out, and you pay the others.

**What does it cost?** The page says "The fees show after paying". Open a payment after it is paid to see its fee.

**Can my manager make the list and I pay it?** Yes, if you let that role pay people. The payments over the limit then wait for your OK.

**Will the workers know it came from my business?** Taskiem tells riders, and staff you pay for something other than wages. For the others, look at what their bank shows.

**Did I pay somebody twice?** Open **Lists paid before** and the payments above it. Each one shows its day, amount and account.

## Related

- Pay someone (`paying/pay-someone`): paying one person, with a PIN too.
- What staff may pay (`paying/what-staff-may-pay`): letting a role pay, and its limits.
- Pay from messages (`paying/pay-from-messages`): collecting people from chats onto a list.
- Saved things (`paying/saved-things`): keeping people's accounts.
- Your Taskiem wallet (`money/your-wallet`): the balance, and adding money.
- Spending by label and profit (`money/spending`): where these payments are counted.
- Paying riders (`desk/paying-riders`): what riders are due, and their weekly pay.
- Passkeys and codes (`settings/passkeys-and-codes`): adding a passkey.
