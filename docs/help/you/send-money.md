---
id: you/send-money
title: Send money and buy airtime from your own wallet
area: you
also_called: [transfer, send cash, pay someone, pay my friend, pay an account number, buy airtime, recharge card, buy data, pay light bill, NEPA, buy token, DStv, GOtv, wrong transfer, transfer failed, "I sent money to the wrong account", "Check and pay", "Ready to pay", "To confirm", "Not paid", "Sent, waiting for the bank", "Came back"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [your own Taskiem wallet with money in it, a PIN or a passkey]
on: [web, phone, chat]
sources: [web/src/pages/Payments.tsx, web/src/pages/PaySheet.tsx, web/src/pages/BillBuy.tsx, web/src/pages/You.tsx, web/src/pages/Wallet.tsx, web/src/lib/payments.ts, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/pay_confirm.dart, mobile/lib/chat/bills.dart, mobile/lib/chat/you_wallet.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/people_chat.dart, mobile/lib/chat/you_taskiem.dart, mobile/lib/chat/pay_diary.dart, api/you_pay.go, api/you_chat.go, api/you_wallet.go, api/you_money_push.go, api/payments.go, api/payments_banks.go, api/payments_pin.go, api/payments_receipt.go, api/payments_add_to.go, api/bills_buy.go]
verified: 081b02417
---

# Send money and buy airtime from your own wallet

## What it is

Send money pays a person from your own Taskiem wallet: somebody you saved, or any bank account number. **Airtime and bills** buys airtime, data, electricity and TV from the same wallet. Both are on **You**, your own side of Taskiem. Paying from a business's wallet is on Pay someone (`paying/pay-someone`).

Money you sent, and airtime or a token you bought, cannot be called back in Taskiem.

## When to use it

- You owe a friend, or you want to send money home.
- You want to recharge your phone, or your mother's.
- You want to buy light for your meter, or renew DStv.

To move money to your own bank, use Withdraw (`you/withdraw`). To pay for an order, an invoice or your share, use Pay from my wallet (`you/pay-from-my-wallet`).

## Words you will see

- **Check and pay**: the step where you look before you pay. Nothing has been paid yet.
- **The bank's name for this account**: whose account the bank says it is.
- **To confirm** (web) or **Not sent yet** (phone): prepared, not paid.
- **Sending**, or **Sent, waiting for the bank**: it went, and the bank has not said it arrived.
- **Paid** or **Received**: the bank took it for the person.
- **Not paid**: it did not go. The money is in your wallet.
- **Came back**: the bank sent it back to your wallet.
- **Ran out**: a payment you said by voice and did not confirm within 1 hour.
- **Token**: the number you type into a prepaid meter to load light.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Press **Wallet**. Then press **Send**, or **Airtime and bills**. **Send** also opens the list of what you paid.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Tap **Wallet**, then **Send** or **Bills**. In a chat with a person, **Attach** also has **Send money**.
- **Chat:** on **You**, open **Chats**, then **Taskiem**, and type what you want.

## Who can use it

Anybody with their own Taskiem wallet, for their own money. No one else has to agree. You need money in the wallet, and a PIN, a passkey or your fingerprint on the phone to confirm with.

Wallets may not be on yet for everybody. Then **Wallet** says so. Airtime and bills may not be on yet either.

## How to

### Send money to somebody you saved

Look at the name, the bank and the last four digits before you confirm. For an account you saved yourself, Taskiem asks the bank for its name first. If the bank's name is not like the one you saved, you are warned before you pay.

**On the web**

1. On **You**, press **Wallet**, then **Send**, then **Pay someone**.
2. Under **Who are you paying?**, choose or type the name, such as `@bola`.
3. Type **How much?**, such as 2,500. If you like, choose **What is it for?** and add a few words for their bank statement.
4. Press **Check and pay ₦2,500**. If the person has more than one account, choose one.
5. Look at the name, the bank, the amount and **Balance after**. No money has moved.
6. Press **Pay ₦2,500**. Type your PIN and press **Pay with my PIN**, or use your passkey. This sends the money.

**On the phone**

1. On **You**, tap **Wallet**, **Send**, then **Saved person**. Choose who.
2. Type the amount. **Narration** and **Label** are optional. Tap **Continue**.
3. On **Confirm**, check the name, the bank and the amount. No money has moved.
4. Tap **Pay ₦2,500** and confirm that it is you. This sends the money.

**In chat**

1. In your **Taskiem** chat on **You**, type `send 5k to @bola`.
2. If Taskiem asks which account, reply with its number in the list, or the bank.
3. Read **Ready to pay**, then press **Check and pay**.
4. Check it again and confirm.

**What happens next:** the money goes. The page says **Sending**, then **Received** when the bank has it. Your Taskiem chat says how it ended, such as "Paid ADA OBI STORES ₦1,000. Received." A bank account's owner hears nothing from Taskiem. A Taskiem wallet shows the money in, with your name.

**To undo it:** before you confirm, press **Change** or close it. After that you cannot. Ask the person to send it back.

### Send money to an account number

The bank gives the name on the account. Read it before you pay.

**On the web**

1. On **You**, press **Wallet**, then **Send**, then **Pay an account number**.
2. Type the 10 digits under **Account number**.
3. Choose the bank. If it is not shown, press **All banks**. If you are not sure, press **Check the likely banks for me**: up to three banks are asked for the name, and nothing is paid.
4. Type **How much?** and press **Check and pay**.
5. Read **The bank's name for this account**. If it is not the person, press **Change**.
6. To keep the account for next time, tick **Save as a beneficiary**.
7. Press **Pay** and the amount, then confirm with your PIN or passkey. This sends the money.

**On the phone**

1. On **You**, tap **Wallet**, **Send**, then **Bank account**.
2. Type the account number, then tap **Choose the bank**.
3. Type the amount and tap **Continue**.
4. Read the name on **Confirm**. **Save as a beneficiary** keeps the account.
5. Tap **Pay** and the amount, then confirm that it is you. This sends the money.

**In chat**

Type `transfer 5k to 0123456789 gtbank`. Read the name in **Ready to pay**, press **Check and pay**, then confirm.

**What happens next:** the money goes to that account. If it is another person's Taskiem wallet, it says "Taskiem wallet · arrives at once, no fee". The bank for a Taskiem wallet's number is on that person's **Wallet** page.

**To undo it:** before you confirm, press **Change**. After that you cannot.

### Fill the payment from a photo or a message

**On the web**

1. On **Pay someone** or **Pay an account number**, press **From a photo** and choose the picture.
2. Check every digit, then go on.

**On the phone**

1. On the pay form, tap the camera, **Fill from a photo**.
2. Check every digit, then tap **Continue**.

**In chat**

1. Copy the message with the account details and send it to **Taskiem**.
2. Taskiem says whose account it is, such as "That is ADA OBI STORES's account (Access Bank ••6784). To pay, send how much, like 5k."
3. Send the amount, such as `4500`. Then press **Check and pay**.

**What happens next:** nothing is paid until you confirm. If your device cannot read the photo, Taskiem's AI may read it, where that is on. The photo is not kept.

**To undo it:** type over what was filled, or close it.

### Buy airtime or data

Check the number. Airtime sent to a wrong number does not come back.

**On the web**

1. On **You**, press **Wallet**, then **Airtime and bills**, then **Airtime** or **Data**.
2. Type the **Phone number**, or press **My number**.
3. Check **Which network?**. It is chosen from the number. If the person kept their number but moved network, choose the right one.
4. For airtime, type the amount. For data, choose a plan.
5. Press **Continue**. Look at **Check and buy**.
6. Press **Pay** and the amount, then confirm. This buys it.

**On the phone**

1. On **You**, tap **Wallet**, **Bills**, then **Airtime** or **Data**.
2. Fill in the number, the network, and the amount or plan. Tap **Continue**.
3. Check it, tap **Pay** and the amount, and confirm. This buys it.

**In chat**

1. Type `recharge 500 MTN airtime to 08031234567`. A saved name works if it has a phone number: `recharge 500 MTN airtime to @mum`.
2. When it says **Ready to buy**, press **Check and pay**, then confirm.

**What happens next:** it says **Bought**. The airtime or data goes straight to the phone. Taskiem does not message that person.

**To undo it:** before you confirm, press **Change** or close it. After that you cannot.

### Buy electricity or pay for TV

**On the web**

1. On **You**, press **Wallet**, then **Airtime and bills**, then **Electricity** or **TV**.
2. Choose the company. For light, choose **Prepaid** or **Postpaid**.
3. Type the **Meter number** or **Smartcard number**. The customer's name shows, such as **The name on the meter**. If it is not the right name, stop.
4. Type the amount for light. For TV, press **Renew** or choose another bouquet.
5. Press **Continue** and look at **Check and buy**.
6. Press **Pay** and the amount, then confirm. This buys it.
7. For a prepaid meter, press **Copy** beside the token and type it into the meter.

**On the phone**

1. On **You**, tap **Wallet**, **Bills**, then **Electricity** or **TV**.
2. Choose the company, type the number and check the name.
3. Choose or type the amount, or the bouquet. Tap **Continue**.
4. Check it, tap **Pay** and the amount, and confirm. This buys it.

**In chat**

Type `pay 5k electricity for meter 45012345678`, or `renew DStv for 7027123456`. Taskiem asks which company or which bouquet. Check the customer's name, press **Check and pay**, then confirm.

**What happens next:** it says **Bought**. A prepaid token shows on the payment and in your Taskiem chat. It is not in the notification. The receipt has the token too, and anybody holding it can load it on that meter.

**To undo it:** before you confirm, press **Change** or close it. After that you cannot.

### Confirm that it is you

**On the web**

1. Press **Pay** and the amount.
2. Type **Your PIN** and press **Pay with my PIN**. If you have a passkey, your browser asks for it first.

**On the phone**

1. Tap **Pay** and the amount.
2. If fingerprint payment is on for this phone, touch the sensor or look at the phone.
3. If not, type your PIN. The payment goes at the fourth digit. You can tap **Use passkey** if you have one.

**In chat**

You cannot confirm by typing. **Check and pay** opens the page where you confirm. Never type your PIN in a chat.

**What happens next:** the money leaves. What each way can pay is on Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`).

**To undo it:** you cannot, once it is confirmed.

### Pay a different account of the same person

This is for a person you saved with more than one account.

**On the web**

1. On **Check and pay**, press **Change**. You are back on the form, and nothing was paid.
2. Press **Check and pay** again and choose the other account under **Which account for @bola?**.

**On the phone**

1. On **Confirm**, tap **Change** beside the account.
2. Choose the other one.

**In chat**

Type the account's own name, such as `send 5k to @bola-access`.

**What happens next:** the payment is prepared again for that account.

**To undo it:** press **Change** again before you confirm.

### Cancel a payment you have not confirmed

**On the web**

1. Closing **Check and pay** cancels it.
2. One you started in chat stays. Press **Wallet**, then **Send**. Under **Show**, choose **To confirm** and open it.
3. Press **Cancel the payment** or **Cancel the purchase**.

**On the phone**

1. While you are filling the form, go back.
2. For one you started in chat, tap **Check and pay** on its card, then **Cancel this payment** or **Cancel this purchase**.

**In chat**

You cannot cancel it by typing. If you leave it, nothing is paid.

**What happens next:** it says "Cancelled before it was sent. Nothing was paid." Nobody is told.

**To undo it:** start the payment again.

### See how a payment went

**On the web**

1. On **You**, press **Wallet**, then **Send**.
2. Use **Show** to see fewer, such as **Paid** or **Not paid**.
3. Press a payment. You see who, how much, the fee, the time and how it ended.

**On the phone**

1. On **You**, open **Chats**, then **Taskiem**.
2. Find the payment's line and tap it.

**In chat**

Look for the message that says how it ended, such as "Paid ADA OBI STORES ₦1,000. Received."

**What happens next:** nothing changes. Looking is free.

**To undo it:** nothing to undo.

### Send the person a receipt

Only a payment that says **Paid** has one. It shows your name, their name and bank, the last four digits, the amount, what it is for and the day. It does not show your balance.

**On the web**

1. Open the payment and press **Send them the receipt**.
2. If it says "The receipt's link is copied: paste it in their chat.", paste it to them.
3. For a file, press **Receipt (PDF)**. For your own chat with Taskiem, press **Put it in the chat**.

**On the phone**

1. On **You**, open **Chats**, then **Taskiem**. Find the payment's line and tap it.
2. Tap **Share receipt** and choose where to send it. This one has the link. **Share receipt** on a line of **Wallet** sends words only.

**In chat**

You cannot ask for a receipt by typing.

**What happens next:** anybody with the link can open the receipt, for 90 days.

**To undo it:** a link you sent cannot be taken back.

### Try again when it did not go

First read what it says. Try again only for **Not paid**, **Came back** or **Ran out**. If it says **Sending** or **Sent, waiting for the bank**, wait.

**On the web**

1. Open the payment and press **Try again**, or **Prepare it again** for one that ran out.
2. Check it, press **Pay** and the amount, and confirm. This sends the money.

**On the phone**

1. In your **Taskiem** chat on **You**, tap **Try again** on the payment's line.
2. Check it, tap **Pay** and the amount, and confirm. This sends the money.

**In chat**

Press **Try again** on the payment's line, or type the payment again.

**What happens next:** a new payment is prepared. The old one stays in the list as it was. Nothing goes until you confirm the new one.

**To undo it:** cancel the new one before you confirm.

### Keep an account you just paid with a person you saved

Taskiem offers this when the bank's name on the account matches somebody you saved.

**On the web**

1. Open the payment. Look for "Add this account to @ada?".
2. Press **Add it**, or **No**.

**On the phone**

After paying, or on the payment, tap **Add it**, or **No**.

**In chat**

Press **Add it** on the payment's line in your **Taskiem** chat.

**What happens next:** the account is saved beside the person's others. Next time, Taskiem asks which account to pay. The person is not told.

**To undo it:** remove it in **Settings**, **Your saved things**. See Saved things (`paying/saved-things`).

## Every setting

There is nothing to set on this page. Your PIN and fingerprint are on Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`). The most you let leave in a day is on Your daily limit (`you/daily-limit`).

## Messages it sends

| When | Who | What it says |
| --- | --- | --- |
| A payment or purchase ended | You, in your Taskiem chat on You | "Paid ADA OBI STORES ₦1,000. Received.", or "Not paid:" with why |
| The same | You, as a notification titled "Payment" | The same words, without a meter's token |
| The bank has not said yet | You, in the chat and as a notification | "We cannot yet say whether ₦5,000 reached" the person. "Taskiem is checking with the bank; it counts in today's limits until then." |

Notifications may not be on for you. The chat always has the message. On the phone, tapping the notification opens your wallet, not the payment. If you turned off **Money coming in**, you are not notified when a payment arrives, but you still are when it fails, comes back or is not known yet: see Your notifications (`you/your-notifications`).

## If something goes wrong

### I sent money to the wrong account

Taskiem cannot call it back. Ask the person to return it. If you do not know them, open the payment and press **Receipt (PDF)**, so that you have the name, the bank, the day and the reference. Then ask a person at Taskiem: on **You**, open **Settings**, go to **Help**, then **Ask a person at Taskiem**. Nobody can promise that the money will come back.

### The person has not received it

Open the payment and read what it says.

| What it says | Where the money is | What to do |
| --- | --- | --- |
| **Paid**, "Received." | Their bank took it | Send them the receipt to show their bank. |
| **Sending**, or "Sent to the bank. This page shows when it is received." | On its way | Wait. Do not pay again. |
| **Sent, waiting for the bank**, "The bank has not said yet whether it arrived; Taskiem keeps asking." | Not known yet | Wait. Do not pay again. If it stays so, ask a person at Taskiem. |
| **Not paid** | In your wallet | Read why, then **Try again**. |
| **Came back**, "It is in your balance again." | In your wallet | Check the account with the person first. |

### The network went after I pressed Pay

The money may have gone. The web says "We could not hear back. It may have gone: look at the payment before you try again."

1. Wait for your network, then press **Look at the payment**.
2. If it says **Paid** or **Sending**, it went. Do not start another one.
3. If it says **To confirm**, it did not go. Confirm it there.

**Try again** on the same page is safe. Taskiem looks at the payment first, and never pays it twice. Starting a new payment does pay again.

On the phone it says "It may have gone. Taskiem is asked again; it is never sent twice." Wait on that page until it knows.

### It says Not paid. Is my money back?

Yes. A payment that says **Not paid** left nothing out of your wallet, or the money was returned to it. It does not count in the day's limits.

| Why, in its words | What to do |
| --- | --- |
| "Your wallet does not hold enough for it and the bank's fee: nothing left your wallet." | Add money, or send a little less. |
| "Your wallet's limit for today is reached: nothing left your wallet." | Try tomorrow. |
| "Their Taskiem wallet could not be paid just now: nothing left your wallet. Try again." | Press **Try again** later. |

### It was refused before I paid

| What it says | What to do |
| --- | --- |
| "Open your Taskiem wallet first", or **Send money** shows only **Open my wallet** | You have no wallet yet. Press **Open my wallet**. See Your own Taskiem wallet (`you/your-wallet`). |
| "Your balance is ₦1,000: ₦4,000 short of ₦5,000. Add money first." | Add money to your wallet. |
| "Your wallet moves at most ₦50,000 at a time for now." | Send ₦50,000 or less. Taskiem has no button to raise it, and this page does not know whether a person at Taskiem can. |
| "Your wallet moves at most ₦50,000 a day for now", with what is left | Send what is left, or wait until midnight, Lagos time. |
| "Over your own limit of" an amount "a day" | You set that limit. Change it on Your daily limit (`you/daily-limit`). |
| "Access Bank has no account ••0000. Check the number and the bank." | A digit or the bank is wrong. Ask the person. |
| "The bank did not say the account's name just now: try again in a moment." | Wait a little and try again. |
| "Too many checks: wait a minute." | Wait a minute. |
| "There is no saved account by that name." | Check the spelling, or pay the account number. |
| "@bola has no bank account saved." or "@bola has no phone number saved." | Type the number yourself. |
| "Pay at least ₦1." | Type a bigger amount. |
| "We couldn't find that number with DStv. Check it and type it again." | Check the smartcard or meter number, and the company. |
| "That is not a phone number: one has 11 digits, like 0803 123 4567." | Type all 11 digits. |
| "That biller is unavailable right now. Choose another, or try again later." | Nothing was bought. Try later. |

### It will not let me confirm

| What it says | What to do |
| --- | --- |
| "Set a PIN first" | Press **Set a PIN** and set one. Then pay again. |
| "That PIN is not right. 4 tries left." | Type it again with care. |
| "Too many wrong PINs: your PIN is locked for 15 minutes, until" a time | Wait until then, or press **Change your PIN** and set a new one with a code to your phone. |
| "You saved this as Bola; the bank says ADA OBI STORES. Check it is the right person before you pay." | The account may not be Bola's. Call Bola and check the number. Pay only if it is right. |
| "The bank could not name this account. Check the number with them." | The bank gave no name. Read the number back to the person before you pay. |
| "You paid Bola ₦2,500 in the last day. Pay again?" | If you mean to pay twice, press **Pay ₦2,500 again**. If not, close it. |
| "The account changed since it was last paid: confirm this one with your passkey." | Call the person first, on a number you know. Then confirm with your passkey. A PIN cannot confirm this one. |
| "Nothing was paid yet: your OK did not reach this payment. Confirm it again." | On the web, open the payment and press **Confirm again**. |
| "This payment ran out: one you say waits 1 hour. Prepare it again to pay it." | Press **Prepare it again**. |

### The chat did not understand me

- "Sorry, I did not understand that." for airtime: add the phone number, as in `recharge 500 MTN to 08031234567`.
- It asks who somebody is: type their saved name with the @, or the account number and bank.
- "Open your Taskiem wallet first: Wallet, on You.": open your wallet, then type it again.
- "Your Taskiem wallet is on hold: nothing can be paid or bought from it for now. Write to Taskiem's support to know why.": ask a person at Taskiem.

### I bought light and lost the token

On the web, press **Wallet**, then **Send**, and open the purchase. On the phone, open your **Taskiem** chat on **You** and find the message about it.

## What it does not do

- It does not call back money that went.
- It does not send to several people at once from your own wallet. A business can.
- It does not send on a date you choose.
- It does not send money abroad: it pays Nigerian account numbers, in naira.
- It does not take PINs, passwords or codes in a chat. Do not give yours to anybody, Taskiem included.

## Questions people ask

**What does it cost?**
Money to another Taskiem wallet has no fee. For a bank account, the page says "The fee shows after paying". Open the payment afterwards to see it. This page does not know the amount. Airtime and data say **No fee**.

**Can I send to a phone number?**
Only airtime and data. To send money you need an account number, or somebody you saved with one.

**In a chat with a friend, does Send money pay that friend?**
No. It opens **Send money** at your saved people, and you choose who to pay.

**Can my business or my boss see what I send?**
No. Your own wallet's payments are not in any business's list.

**Do I lose the payment if I close the page after I confirm?**
No. It goes on, and your Taskiem chat tells you how it ended.

**What does "First payment to this account." mean?**
You never paid that account from here. Read the number again.

## Related

- Your own Taskiem wallet (`you/your-wallet`): opening it and adding money.
- Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): setting them, and what each can pay.
- Your daily limit (`you/daily-limit`): the most that may leave in a day.
- Withdraw to your bank from your own wallet (`you/withdraw`): money to your own bank.
- Pay from my wallet (`you/pay-from-my-wallet`): an order, an invoice or your share.
- Saved things (`paying/saved-things`): keeping people's accounts, phones and meters.
- Taskiem's chat on You (`chat/taskiem-on-you`): more words you can type.
- Talk to a person at Taskiem (`you/talk-to-a-person`): when you are stuck.
