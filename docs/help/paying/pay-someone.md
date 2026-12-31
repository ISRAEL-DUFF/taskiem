---
id: paying/pay-someone
title: Pay someone
area: paying
also_called: [send money, transfer money, pay an account number, pay a supplier, pay a rider, bank transfer, confirm a payment, pay with PIN, pay with fingerprint, pay with passkey, payment failed, money came back, payment receipt, try again, sent to the wrong account, pay by typing, narration, beneficiary, First payment to this account]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: [a Taskiem wallet that is open, or another payments account you connected]
on: [web, phone, chat]
sources: [engine/alerts/payments.go, api/payments.go, api/payments_pin.go, api/payments_fingerprint.go, api/payments_after.go, api/payments_receipt.go, api/payments_chat.go, api/payments_chat_result.go, api/payments_who.go, api/payments_banks.go, api/payments_smart.go, api/payments_add_to.go, api/payments_read.go, api/voice_pay.go, api/pay_ask.go, api/chat_actions.go, api/areas.go, engine/access/access.go, engine/lang/messages/en.json, web/src/App.tsx, web/src/stepup.tsx, web/src/pages/Payments.tsx, web/src/pages/PaySheet.tsx, web/src/pages/SmartPay.tsx, web/src/pages/PhotoRead.tsx, web/src/pages/Account.tsx, web/src/lib/payments.ts, web/src/lib/smartPay.ts, web/src/lib/pin.ts, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/pay_confirm.dart, mobile/lib/chat/pin_pad.dart, mobile/lib/chat/pay_save.dart, mobile/lib/chat/payments_page.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/taskiem.dart, mobile/lib/chat/saved_smart.dart, mobile/lib/chat/step_up.dart]
verified: 7c1926a2e
---

# Pay someone

## What it is

You send money from your business's Taskiem wallet to one person's bank account. It can be a person you saved, like @chidi, or a new account number.

Taskiem first asks the bank whose account it is and shows you the name. You check it, then you confirm that it is you. No money leaves before you confirm.

## When to use it

- You want to pay a supplier, a rider, a landlord or a worker.
- Someone sent you an account number and wants the money now.
- You want to pay by typing, such as `pay @chidi 45k for delivery`.
- A payment failed or came back, and you want to send it again.
- The person says "I have not seen it", and you want to see how the payment went.
- You need a receipt to send them.

## Words you will see

- **Pay people** (web) or **Payments** (phone): the page that lists every payment, the newest first.
- **Check and pay** (web) or **Confirm** (phone): the last look before the money goes.
- **The bank's name for this account**: the name the bank gave for that account number.
- **Balance after**: what is left in the wallet after this payment.
- **What is it for?** (web) or **Label** (phone): a bill, wages, a delivery, a refund, stock bought or other.
- **A few words for their bank statement** (web) or **Narration** (phone): words the other person can read on their own bank statement.
- **Passkey**: your fingerprint, face or screen lock on your own phone or computer, saved with Taskiem.
- **PIN**: your own 4 digits, for smaller payments.

How a payment stands:

| On the web | On the phone | What it means |
| --- | --- | --- |
| **To confirm** | **Not sent yet** | It is ready, but nobody has confirmed it. Nothing is paid. |
| **Waiting for the owner's OK** | **Waiting for an OK** | A staff member confirmed it. An owner must approve it. Nothing is paid. |
| **Sending** | **Sending** | It has gone to the bank. |
| **Sent, waiting for the bank** | **Sent, waiting for the bank** | It was sent, and the bank has not said yet if it arrived. Taskiem keeps asking. |
| **Paid** | **Paid** | The bank received it. |
| **Not paid** | **Not paid** | It failed. The money is in your balance. |
| **Came back** | **Came back** | The bank sent it back. The money is in your balance again. |
| **Refused** | **Refused** | An owner said no. Nothing was paid. |
| **Cancelled** | **Cancelled** | Somebody cancelled it before it was sent. |
| **Ran out** | **Ran out** | You said it by voice and did not confirm it within 1 hour. Nothing was paid. |

## Where to find it

- **Web:** in the menu, under Money, choose **Pay people**. To pay someone from any page, press **New** at the top, then **Payment**.
- **Phone, to pay:** tap the **Wallet** tab, then **Send**. You can also open the **Chats** tab, then **Taskiem**, tap **Attach**, then **Send money**.
- **Phone, to see your payments:** open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**.
- **Chat:** type what you want to pay, such as `pay @chidi 45k for delivery`. Or type `menu`, choose **Pay**, then **Pay someone** or **Pay an account number**.

## Who can use it

**An owner** can pay anybody: a saved person or a new account number.

**Staff** can pay only when an owner gave them a role that may pay people. They pay the business's saved accounts, or a rider to the bank account kept on the rider's page. They never pay a new account number. Some of their payments wait for an owner first. See What staff may pay (`paying/what-staff-may-pay`).

An admin, a shift manager, an operator, a cashier, an auditor and a viewer cannot pay. On the web they do not see **Pay people** in the menu. On the phone, **Send** on the Wallet is grey.

You need a Taskiem wallet that is open and has money in it, or another payments account your business connected. The Taskiem wallet may not be on yet for every business. Paying does not depend on any part under **What your business uses**.

You also need a passkey, or a PIN for smaller payments.

## How to

### Pay someone you saved

Money that has been sent cannot be called back in Taskiem. Check the name and the amount before you confirm.

**On the web**

1. In the menu, under Money, choose **Pay people**.
2. Press **Pay someone**. Your balance shows at the top.
3. Under **Who are you paying?**, press the name, such as **@chidi**, or type it.
4. Under **How much?**, type the amount, such as 45,000 or 45k.
5. If you like, choose **What is it for?** and type **A few words for their bank statement**.
6. Press **Check and pay** and the amount. Nothing is paid yet.
7. Check the bank's name, the amount, the fee and **Balance after**.
8. Press **Pay** and the amount, then use your passkey.

**On the phone**

1. Tap the **Wallet** tab, then **Send**.
2. Tap **Saved person** and choose who. If that is the only way open to you, it opens at once.
3. Type the amount. Add a **Narration** and a **Label** if you like.
4. Tap **Continue**. Nothing is paid yet.
5. Check the name, the amount and the fee on **Confirm**.
6. Tap **Pay** and the amount. Then use your fingerprint, PIN or passkey.

**In chat**

1. In your chat with Taskiem, type for example `pay @chidi 45k for delivery`. On the web and in the app, a list of names opens after @. Choose one.
2. Taskiem answers **Ready to pay**, with the bank's name, the fee and the balance after. Nothing is paid yet.
3. On the web or in the app, press **Check and pay**. On WhatsApp, Telegram or Slack, open the link.
4. Check it, then confirm.

**What happens next:** the web says **Sending**, then **Paid** when the bank has it. The phone says **Transfer successful** as soon as the money is sent, even if the bank has not answered yet. A line such as "Paid Chidi Okoro ₦45,000 (delivery)" goes into your own chat with Taskiem and changes when the bank answers. The payment is counted as money out. The person paid is not told, unless they are your staff or your rider and you paid them from their own page.

**To undo it:** go back before you confirm, and nothing is paid. After that, you can only ask the person to send the money back.

### Pay an account number

Only an owner can do this. Money sent to a wrong account cannot be called back in Taskiem, so read the name the bank gives.

**On the web**

1. In the menu, under Money, choose **Pay people**, then **Pay an account number**.
2. Type the 10 digits under **Account number**.
3. Choose the bank. The banks the number could belong to come first. Press **All banks** if theirs is not there.
4. If you are not sure of the bank, press **Check the likely banks for me**. Taskiem asks up to three banks for the name on that account. Nothing is paid. Pick the right one.
5. Type the amount, and choose **What is it for?** if you like.
6. Press **Check and pay** and the amount.
7. Check **The bank's name for this account**. If it is not the person you mean, press **Change**.
8. Press **Pay** and the amount, then use your passkey.

**On the phone**

1. Tap the **Wallet** tab, then **Send**, then **Bank account**.
2. Type the account number.
3. Tap **Choose the bank**. The likely banks come first, with the name each one has for the number. You can also use **Search banks**.
4. Type the amount. Add a **Narration** and a **Label** if you like.
5. Tap **Continue** and check the name on **Confirm**.
6. Tap **Pay** and the amount, then confirm that it is you.

**In chat**

1. Type for example `send 45k to 0123456789 gtbank for stock bought`.
2. If the bank or the number is missing or wrong, Taskiem asks for it. Answer it.
3. When it says **Ready to pay**, press **Check and pay**, or open the link.
4. Check the name, then confirm.

**What happens next:** the money goes to the bank. If the number belongs to another business's Taskiem wallet, it arrives at once with no fee. The account is also saved for next time if **Save as a beneficiary** was ticked.

**To undo it:** go back before you confirm. After that, you can only ask the person to send it back.

### Check a payment before you confirm it

**On the web**

On **Check and pay**, look at these:

1. **The bank's name for this account**. Is it the person you want to pay?
2. **Amount**, **Fee** and **Balance after**. The fee may show only after paying.
3. Any warning in a coloured box.
4. If something is wrong, press **Change** and correct it.

**On the phone**

On **Confirm**, look at the name, the bank, the amount, the fee and **Balance after**. Read any warning. To correct something, go back.

**In chat**

The answer **Ready to pay** has the same facts and warnings. To leave it, do nothing.

**What happens next:** the warnings mean this:

- "First payment to this account.": your business never paid it before. Ask the person to read the number to you.
- "Not the account you paid" before, or "This account changed since it was last paid": the saved number is not the one you paid last time. Call the person on the number you know, and ask. If you are an owner, your own passkey is the owner's OK it speaks of. If you are staff, it waits for an owner.
- "You paid" the person the same amount "in the last day": it may be paid already. When you go on, the button becomes **Pay ₦45,000 again** on the web and **Pay again ₦45,000** on the phone.
- The message or photo says one name and the bank says another: ask them before you pay.

**To undo it:** nothing has been paid, so there is nothing to undo.

### Confirm with your passkey

A passkey confirms any amount. Taskiem never needs you to tell anybody your PIN, password or code. Do not give them to anyone, not even someone who says they are from Taskiem.

**On the web**

1. On **Check and pay**, press **Pay** and the amount.
2. Your computer or phone asks for your fingerprint, face or screen lock. Give it.

On a payment you opened from the list or from chat, the button says **Pay ₦45,000 with your passkey**.

**On the phone**

1. On **Confirm**, tap **Use passkey instead** if the phone is set to use another way.
2. Tap **Pay** and the amount, and follow your phone.

**In chat**

You cannot confirm with a passkey inside WhatsApp, Telegram or Slack. Open the link in Taskiem's answer. It opens the payment, and you confirm there.

**What happens next:** the money goes. For a staff member, the payment may wait for an owner instead.

**To undo it:** you cannot, once it is confirmed.

### Confirm with your PIN

Your PIN pays up to ₦100,000 at a time and ₦200,000 a day, counting all your businesses. For more, use your passkey. Type your PIN only in Taskiem's own box for it, never in a message.

**On the web**

1. On **Check and pay**, press **Pay** and the amount. Your browser asks for the passkey first.
2. Close the passkey question, or skip this if you have none. A box named **Your PIN** shows.
3. Type your PIN and press **Pay with my PIN**.

**On the phone**

1. On **Confirm**, tap **Use PIN instead** if the phone is set to use another way.
2. Tap **Pay** and the amount.
3. Type your 4 digits. The payment goes when you type the last one.

If you forgot it, tap **Forgot PIN?** to set a new one. On the web, set a new one under **Your PIN** on your **Account** page.

**In chat**

On WhatsApp, Taskiem may show a private PIN form with the payment. Open it within 10 minutes and type your PIN there. The form may not be on yet for every business. On Telegram and Slack, open the link.

**What happens next:** the money goes. WhatsApp says "Sent:" with the name and the amount.

**To undo it:** you cannot, once it is confirmed.

### Confirm with your fingerprint or face

This is only in the Taskiem phone app, on a phone where you turned it on. It pays up to ₦500,000 at a time and ₦1,000,000 a day, counting all your businesses.

**On the web**

There is no payment by phone fingerprint on the web. Use your passkey or PIN.

**On the phone**

1. On **Confirm**, look for **Pays with your fingerprint**. If you see another way, tap **Use fingerprint instead**.
2. Tap **Pay** and the amount, then touch the sensor or look at the phone.

To turn it on, tap **Pay by fingerprint from now on** on **Confirm** and prove it is you. You can also do it in Settings, **Fingerprint**.

**In chat**

You cannot do this in WhatsApp, Telegram or Slack.

**What happens next:** the money goes.

**To undo it:** you cannot call the payment back. To stop paying this way, remove the phone in Settings, **Fingerprint**.

### Pay somebody you have not saved, by typing their name

**On the web**

Open **Chat**, then **Taskiem**, and follow the steps under In chat. The **Pay people** page needs a saved name or an account number.

**On the phone**

Open the **Chats** tab, then **Taskiem**, and follow the steps under In chat.

**In chat**

1. Type for example `pay Bola 5k`.
2. Taskiem asks "Who is Bola?". Send the account number and bank, like `0123456789 GTBank`, or press one of your saved accounts.
3. Check **Ready to pay**, then press **Check and pay** or open the link.

**What happens next:** the payment is ready for you to confirm. Staff can only choose a saved account here.

**To undo it:** type `cancel` while Taskiem is still asking. Nothing is prepared.

### Choose which of a person's accounts to pay

Use this when you grouped several accounts under one name, such as @ade with a GTBank and an OPay account.

**On the web**

1. Choose the person. If Taskiem asks **Which account for @ade?**, press the one you want.
2. To pay another one, press **Change** beside the account on **Check and pay**.

**On the phone**

1. Choose the person, then the account, if it asks.
2. To pay another one, tap **Change** beside the account on **Confirm**.

**In chat**

Name the account, such as `pay @ade gtb 5k`.

**What happens next:** the payment is prepared again for the account you chose, and the bank's name is shown again.

**To undo it:** press **Change** again. After you confirm, the account cannot be changed.

### Fill the form from a photo of the account details

**On the web**

1. On **Pay someone** or **Pay an account number**, press **From a photo**.
2. Choose the photo. Your own computer or phone reads it first.
3. Check every digit, then go on.

**On the phone**

1. On the pay form, tap the camera at the top, **Fill from a photo**.
2. Take the photo, or choose one.
3. Check every digit, then tap **Continue**.

**In chat**

A photo with account details in a chat is on another page: Pay from a message (`paying/pay-from-messages`).

**What happens next:** the form is filled with what could be read. Nothing is paid. If your own device cannot read the photo, Taskiem's AI may read it. The photo is not kept. Reading by AI may not be on yet for every business.

**To undo it:** type over what was filled.

### See your payments, and how one went

**On the web**

1. In the menu, under Money, choose **Pay people**.
2. To see fewer, use **Show**: **All**, **To confirm**, **Waiting for an OK**, **Paid** or **Not paid**.
3. Press a payment to see who, how much, the fee, when it was confirmed and how it went. It opens beside the list, or on its own page on a smaller screen.

**On the phone**

1. Open the **Chats** tab, then **Taskiem**. Type `menu`, tap **Pay**, then **Your payments**.
2. Tap a word at the top to see fewer, such as **Not sent yet** or **Paid**. Tap **Show more** for older ones.
3. Tap a payment to open it.

**In chat**

Type `menu`, choose **Pay**, then **Your payments**. The page opens.

**What happens next:** nothing changes. Everyone who may pay sees the business's payments. A payment an owner made to their own account is seen by owners only.

**To undo it:** there is nothing to undo.

### Send the person a receipt

A receipt is only for a payment the bank has received. It shows your business, the person, their bank, the last 4 digits, the amount, what for, the day and a reference. It never shows your balance or the fee.

**On the web**

1. In the menu, under Money, choose **Pay people** and open the payment.
2. Press **Send them the receipt**. Choose where to send it. Or, if it says the link is copied, paste it in your chat with them.
3. For a file, press **Receipt (PDF)**.
4. To keep it in your own chat with Taskiem, press **Put it in the chat**.

**On the phone**

1. Open the payment, from **Your payments** or the line in your Taskiem chat.
2. Tap **Share receipt** and choose where to send it.
3. To keep it in your own chat with Taskiem, tap **Put it in the chat**.

**In chat**

You cannot ask for a receipt by typing. Use the web or the phone.

**What happens next:** anyone with the link can open the receipt, for 90 days after the payment. A payment an owner made to their own account has no link, only the PDF.

**To undo it:** a link you sent cannot be taken back.

### Cancel a payment that is not sent yet

**On the web**

1. In the menu, under Money, choose **Pay people**.
2. Under **Show**, choose **To confirm**, and open the payment.
3. Press **Cancel the payment**.

**On the phone**

1. Open the payment from **Your payments**, under **Not sent yet**.
2. Tap **Cancel this payment**.

**In chat**

You cannot cancel a prepared payment by typing. If you leave it, nothing is paid.

**What happens next:** it says **Cancelled**. Nothing is paid, and nobody is told. The person who prepared it can cancel it, and so can an owner.

**To undo it:** pay the person again from the start.

### Try again when a payment failed, came back or ran out

First check that it really says **Not paid**, **Came back** or **Ran out**. If it says **Sent, waiting for the bank**, wait. It may still arrive.

**On the web**

1. In the menu, under Money, choose **Pay people** and open the payment.
2. Press **Try again**. For one that ran out, press **Prepare it again**.
3. Check the name and amount, then confirm.

**On the phone**

1. Open the payment from **Your payments**, or tap **Try again** on its line in your Taskiem chat.
2. Tap **Try again**, or **Prepare it again** for one that ran out.
3. Check it, then confirm.

**In chat**

On the web and in the app, press **Try again** on the line in your Taskiem chat. On WhatsApp, Telegram or Slack, send the payment again by typing it.

**What happens next:** a new payment is made, and the old one stays in the list as it was. Nothing is paid until you confirm the new one. The person who prepared the first one can do this, and so can an owner.

**To undo it:** cancel the new payment before you confirm it.

### Add an account you just paid to a person you saved

After you pay a new account whose bank name is the same as one saved person's, Taskiem asks "Add this account to @adeyemi?".

**On the web**

1. Open the payment.
2. Press **Add it** or **No**.

**On the phone**

1. Open the payment.
2. Tap **Add it** or **No**.

**In chat**

If you started the payment by typing on WhatsApp, Telegram or Slack, the question comes with the result. Press **Yes** or **No**.

**What happens next:** with yes, @adeyemi holds both accounts, each with its own name. With no, Taskiem does not ask again for that account.

**To undo it:** change the saved person in Saved things.

## Every setting

These are choices on each payment. They are not kept for the next one, except the fingerprint.

### What is it for? or Label

- **What it does:** says what the money was for. It shows in your records and in Spending by label.
- **Choices:** a bill, wages, a delivery, a refund, stock bought, or other. With other, you can add your own words, up to 80 characters.
- **Starts as:** nothing chosen, which is kept as other. When you pay a staff member from their own page, it starts as wages.
- **When you change it:** it changes this payment only, and only before **Check and pay** or **Continue**.
- **Who can change it:** whoever makes the payment.
- **Where:** web, **What is it for?**. Phone, **Label (optional)**. In chat, add words such as `for delivery`.

### A few words for their bank statement, or Narration

- **What it does:** adds your words to the transfer. The person can read them on their bank statement.
- **Choices:** up to 100 characters. The bank gets "Taskiem:", what it is for and your words, 100 characters in all, so long words are cut.
- **Starts as:** empty.
- **When you change it:** it changes this payment only.
- **Who can change it:** whoever makes the payment.
- **Where:** web, on **Pay someone**. Phone, **Narration (optional)**. The web's **Pay an account number** does not have it on the **Pay people** page.

### Tell them in the chat

- **What it does:** tells the person that you paid them, when the bank has the money.
- **Choices:** on or off.
- **Starts as:** on. It shows only when you pay a rider from the riders' pages, or a staff member from their own page. It does not show when the payment is for wages or a refund. A staff member's payment starts as wages, so choose something else under **What is it for?** if it is not wages.
- **When you change it:** off means they are not told about this payment.
- **Who can change it:** whoever makes the payment.
- **Where:** **After paying**, on **Check and pay** on the web and **Confirm** on the phone.

### Send them a receipt

- **What it does:** when the payment is paid, Taskiem reminds you to send the receipt. It does not send anything to the person by itself.
- **Choices:** on or off.
- **Starts as:** off.
- **When you change it:** when the bank has confirmed the payment, your bell says "Paid" and asks you to send the receipt. Open the payment from there and press **Send them the receipt** or **Share receipt**. If you started the payment by typing on WhatsApp, Telegram or Slack, the result there has the receipt's link.
- **Who can change it:** whoever makes the payment.
- **Where:** **After paying**, on **Check and pay** on the web and **Confirm** on the phone. It does not show for a person who can be told in the chat.

### Save as a beneficiary, and Call them

- **What it does:** saves the new account under a short name, so that next time you pay @chidi.
- **Choices:** on or off. In **Call them**, type the short name.
- **Starts as:** on, with a name taken from the bank's name.
- **When you change it:** off means the account is not saved. If the name is taken already, Taskiem offers to group the two accounts under it, or you choose another name.
- **Who can change it:** an owner, when paying a new account number.
- **Where:** **After paying**, on **Check and pay** on the web and **Confirm** on the phone.

### Pay by fingerprint from now on

- **What it does:** lets this phone confirm payments with its fingerprint or face check.
- **Choices:** on or off.
- **Starts as:** off, on every phone.
- **When you change it:** Taskiem asks you to prove it is you. After that this phone offers your fingerprint first, on smaller payments.
- **Who can change it:** each person, for their own phone.
- **Where:** phone only, on **Confirm** or in Settings, **Fingerprint**.

## Messages it sends

- **To you, in your chat with Taskiem:** a line for each payment you confirm. It changes to say **Received**, **Failed: refunded to your balance**, **Came back: refunded to your balance**, **Waiting for the owner's OK** or **Refused: nothing was paid**.
- **To you, in the bell:** when the payment ends: "Paid", "Not paid" with the reason, or "Refused, not paid" with who refused it and what they wrote. A list is told once, when everybody on it is done.
- **To you, on WhatsApp, Telegram or Slack:** the result, only for a payment you started by typing in chat. It goes to one app you linked: WhatsApp first, then Telegram, then Slack. It says "Paid" with the name and amount, or "Not paid" with the reason.
- **To a staff member or a rider, when you paid them from their own page:** "Ada's Kitchen paid you ₦8,000 for a delivery on 30 Dec 2026, to your account ending 6789." If it comes back later, they are told that too. A staff member sees it in their own chat with Taskiem and on the chat app they linked. A rider gets it on their chat app. It is not sent for wages or a refund. To stop it, turn off **Tell them in the chat** before you pay.
- **To anybody else you pay:** nothing. Their bank tells them. Send them the receipt if they ask.

Messages on WhatsApp, Telegram and Slack may not be on yet for every business.

## If something goes wrong

### I can't see Pay people, or Send is grey

Your role may not pay people. Ask an owner. If you open the page by its address, it says "You do not have access to this. An owner can give it to you, under Team." On the phone, "Sending money is not set up for you. Ask an owner." means the same.

### I sent money to the wrong account

Taskiem cannot call it back. Call the person and ask them to return it. Tell your own bank too, and give them the receipt's reference and the time. Next time, read **The bank's name for this account** before you confirm.

### The person says they have not seen the money

Open the payment. **Paid** means their bank received it. Send them the receipt, and ask them to show it to their bank. **Sending** or **Sent, waiting for the bank** means wait: do not pay again. **Not paid** or **Came back** means the money is in your balance, and you can try again.

On the phone, the first screen says **Transfer successful** when the money is sent. Open the payment again later to see if it says **Paid**.

### It asks me to confirm again

"Nothing was paid yet: your OK did not reach this payment. Confirm it again." Open the payment on the web and press **Confirm again with your passkey**. The phone has no button for this on a single payment.

On the phone, "It may have gone. Taskiem is asked again; it is never sent twice." means the answer was lost on the way. Open the payment and look at it before you do anything else.

### There is not enough money in the wallet

It says "Your balance is ₦343,000: ₦557,000 short of ₦900,000. Add money first." On the web, press **Add money** on the pay form to see your wallet's bank and account number. On the phone, tap **Wallet**, then **Add money**. Transfer to that account, then try again.

### It was refused before I could confirm

| What it says | What to do |
| --- | --- |
| "There is no saved account by that name." | Check the spelling, or save the account first. |
| "Who is Bola?" in chat | Send the account number and bank, or press a saved account. |
| "@bola has no bank account saved." or "@bola is not a bank account." | That name is saved without a bank account. Add one, or pay the account number. |
| "Staff pay the business's saved accounts: ask an owner to save this one first." | You are not an owner. Ask an owner to save the account. |
| "Only an owner pays their own saved account from the business." | It is an owner's private saved account. An owner must pay it. |
| "Only an owner checks an account number's name: staff pay saved accounts." | Ask an owner. |
| "An account number is 10 digits." or "That is 6 digits. Account numbers have 10. What is the number?" | Type all 10 digits. |
| "No account ••1234 at GTBank.", or a number is "not a number of" a bank | A digit or the bank is wrong. Ask the person again. |
| "Choose the bank: none fits that number." | Choose the bank yourself under **All banks**. |
| "does not pay to" a bank "by that name: choose the bank again" | Choose the bank from the list. For a saved account, change it in Saved things. |
| "The bank did not say the account's name just now: try again in a moment." | Wait a little and try again. |
| "Too many checks: wait a minute." or "Too many accounts to check at once: add it again in a minute." | Wait a minute. |
| "There is no such rider." or the rider "has no bank account kept: add it on their page under Riders > Pay." | Add the rider's bank account first. See Pay riders (`desk/paying-riders`). |
| "Say who to pay: one of your saved accounts, like @bayo." | Choose the person first. |
| "Pay at least ₦1." or "That is more than one payment may be." | Change the amount. |
| "The note is too long." | Use fewer words. |
| "Connect a payments account first: people are paid from it." | An owner opens the Taskiem wallet first: on the web, under Money, choose **Money**, then **Wallet**, then **Turn it on**. The steps are in Receive money (`money/receive-money`). |
| "You have no rider called 45k." in chat | Taskiem thought you were sending an order. Start with the word pay: `pay @chidi 45k for delivery`. |
| "There is nothing to pay on this Taskiem." in chat | You typed only `pay`. Type `menu` and choose **Pay**, or type who and how much. |

### It was refused when I confirmed

| What it says | What to do |
| --- | --- |
| "Paying needs a passkey: add one under Account first." | Press **Go to Account** and add a passkey, or set a PIN for smaller payments. |
| "This browser cannot use your passkey here." | Use the device your passkey is on, or your PIN. |
| "This phone can't use your passkey." | Pay it from the web. |
| "Paying is confirmed with a passkey, not an authenticator code." | A code from an authenticator app does not pay. Use your passkey or PIN. |
| "You have no PIN set: confirm with your passkey." | Use your passkey, or set a PIN. |
| "That PIN is not right. 4 tries left." | Type it again with care. |
| "Too many wrong PINs: your PIN is locked for 15 minutes, until 14:35. Use your passkey instead." | Five wrong PINs in 15 minutes lock it. Wait, or use your passkey. Setting a new PIN also opens it at once. |
| "Over your PIN's limit of ₦100,000 a payment", or "of ₦200,000 a day" | Use your passkey. For the fingerprint it is ₦500,000 and ₦1,000,000. |
| "The account changed since it was last paid: confirm this one with your passkey." | A PIN or a fingerprint cannot pay an account that changed. |
| "This one needs the owner's OK: confirm it with your passkey." | You are staff. Use your passkey, and it goes to an owner. |
| "Paying by fingerprint is not on for this phone any more" | Turn it on again in Settings, or use your passkey or PIN. |
| "Your phone's fingerprint check did not match" | Try again, or use another way. |
| "You paid" the person the same amount "in the last day. Pay again?" | Look at your payments first. Press **Pay again** only if you mean it. |
| "The account changed since this was prepared: prepare it again." | Somebody changed the saved account. That payment is cancelled. Ask who changed it, then start again. |
| "Your payments account changed since this was prepared: prepare it again." | That payment is cancelled. Start again. |
| "This payment was" sent, paid or cancelled "already." | Nothing more to do. Open it to see how it went. |
| "This payment ran out: one you say waits 1 hour. Prepare it again to pay it." | Press **Prepare it again**. |
| "Staff pay the business's saved accounts: an owner confirms this one." | An owner prepared it for a new account. An owner must confirm it. |
| "An owner's own payment is theirs to confirm." | That owner confirms it. |
| "Paying people waits for a second person to approve publishing it." | Your business asks for a second person on changes. Ask somebody else to approve it under **Approvals**. |

### It was refused when I tried to cancel, try again or get the receipt

| What it says | What to do |
| --- | --- |
| "Only who prepared this payment, or an owner, cancels it." | Ask that person or an owner. |
| "Only a payment not sent yet is cancelled; one waiting for the owner's OK is refused in Approvals." | It is too late to cancel, or an owner must decline it. |
| "Only a payment that did not reach them is tried again." | It is paid or still on its way. |
| "Only who prepared this payment, or an owner, tries it again." | Ask that person or an owner. |
| "A receipt is for a payment the bank received" | Wait until it says **Paid**. |
| "Only a payment not sent yet goes to another account." | It was confirmed. It cannot be moved. |

## What it does not do

- It does not call money back after it is sent.
- It does not pay on a later date or every month by itself. For a list you pay often, see Pay several people (`paying/pay-several-people`).
- It does not pay with a code from an authenticator app.
- It does not tell the person paid, unless they are your staff or your rider and you paid them from their own page.
- It does not run your payroll. You can choose wages as what a payment is for, but payslips and salaries go through Payroll.
- It is not the place to refund an order. Use **Pay it back** on the order, so that the order is marked refunded. See Cancelling and refunds (`orders/cancelling-and-refunds`).
- It does not pay by phone fingerprint on the web. A computer's own fingerprint can work as a passkey.

## Questions people ask

**Can I pay without opening the web or the app?** Only on WhatsApp, for a smaller payment, when the PIN form shows. Otherwise the link opens the payment for you to confirm.

**What is the fee?** **Check and pay** or **Confirm** shows it when the payments account can say it before. If not, "The fee shows after paying", and you see it on the payment. A payment to another business's Taskiem wallet has no fee.

**Does the person see my balance?** No. The receipt and the message to them never show your balance or the fee.

**Can I send 45k by typing 45k?** Yes. 45k and 45,000 are the same.

**I closed the page before I confirmed. Was it paid?** No. Nothing is paid until you confirm.

**Why does it say First payment to this account?** Your business never paid that account before. It is only a reminder to check it.

**Can I use my PIN for ₦150,000?** No. A PIN pays up to ₦100,000 at a time. Use your passkey.

**Someone from Taskiem is asking for my PIN. Should I give it?** No. Never give it to anybody.

**Where are the people I saved?** On the web, in **Settings**, **Secrets & settings**, **Saved accounts**. On the phone, in Settings, under Saved. In chat, type `menu`, choose **Pay**, then **Your payees**.

## Related

- What staff may pay (`paying/what-staff-may-pay`): letting staff pay, their limits, and payments that wait for you.
- Pay several people (`paying/pay-several-people`): one list, confirmed once.
- Pay from a message (`paying/pay-from-messages`): an account number somebody sent you in a chat.
- Airtime, data, electricity and TV (`paying/airtime-data-electricity-tv`): buying from the same wallet.
- Saved things (`paying/saved-things`): saving, changing and removing the accounts you pay.
- Smartos (`paying/smartos`): several accounts under one person's name.
- Your Taskiem wallet (`money/your-wallet`): the balance, and adding money.
- PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): setting them, and removing a phone.
- Passkeys and codes (`settings/passkeys-and-codes`): adding a passkey.
