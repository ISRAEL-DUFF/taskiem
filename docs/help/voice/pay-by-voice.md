---
id: voice/pay-by-voice
title: Pay by voice
area: voice
also_called: [send money by voice, pay with my voice, say a payment, transfer by talking, voice transfer, buy airtime by voice, recharge by voice, "send 5k to Bayo", Heard, Which bank, A digit is missing, Check the number, This payment ran out, Prepare it again, Save this account, Which account, Much more than you usually send, heard the wrong amount, wrong account by voice, voice note payment]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: [voice turned on, a Taskiem wallet that is open or another payments account you connected]
on: [web, phone, chat]
sources: [api/voice_pay.go, api/pay_ask.go, api/voice_commands.go, api/voice_v2.go, api/voice_follow.go, api/voice_undo.go, api/voice_chat.go, api/payments.go, api/payments_pin.go, api/bills_buy.go, api/airtime_chat.go, engine/understanding/bankmeant.go, engine/access/access.go, engine/lang/messages/en.json, web/src/voice.tsx, web/src/lib/voice.ts, web/src/lib/payments.ts, web/src/lib/billbuy.ts, web/src/pages/Voice.tsx, web/src/pages/VoicePay.tsx, web/src/pages/VoicePayAsk.tsx, web/src/pages/Payments.tsx, web/src/pages/PaySheet.tsx, mobile/lib/main.dart, mobile/lib/voice/voice_pay.dart, mobile/lib/voice/voice_pay_ask.dart, mobile/lib/voice/voice_queue.dart, mobile/lib/voice/voice_news.dart, mobile/lib/voice/voice_list.dart, mobile/lib/voice/voice_command.dart, mobile/lib/voice/voice_mic.dart]
verified: 7906bc8cd
---

# Pay by voice

## What it is

Say "send 5k to Bayo" and Taskiem gets the payment ready. You check it on the screen, then you confirm it with your PIN or passkey, or with your fingerprint on the phone.

**Speaking never sends money.** It only fills in the payment. Nothing leaves your wallet until you confirm it yourself.

You can also say airtime, data, electricity and TV to buy.

## When to use it

- You want to pay someone and typing is slow.
- Someone is reading an account number to you.
- Your rider needs airtime now.
- You sent a voice note to Taskiem on WhatsApp and it answered with a payment.
- Taskiem heard the wrong name, amount or number, and you want to put it right.

## Words you will see

- **Heard**: the words Taskiem heard, shown on the payment.
- **Ready to pay** or "Ready to buy": filled in, but not sent. No money has left.
- **Change**: correct the payment before you pay.
- **Which account?**: the name you said has more than one bank account.
- **Which bank?**, **How much airtime?**, **A digit is missing**, **Check the number**: the one thing Taskiem still needs from you.
- **Not now**: close it without paying.
- **This payment ran out**: you said it more than 1 hour ago.
- **Prepare it again**: get the same payment ready once more.
- **Questions** (web) or **To sort** (phone): where a payment waits if you closed it.

## Where to find it

- **Web:** press **Say it** at the bottom of the menu. On a small screen it is the microphone at the top. A payment you closed is under **Voice**, the small tray beside **Say it**, in **Questions**.
- **Phone:** hold the round microphone in the middle of the bar at the bottom, or tap it, then **Talk**. A payment you closed is in the same menu, under **To sort**.
- **Chat:** send a voice note to Taskiem on WhatsApp or Telegram.

Every payment you said is also in **Pay people** on the web, and in **Your payments** on the phone, with those you typed.

## Who can use it

**An owner** can say any payment: a saved person, or a new account number.

**Staff** can say a payment only if an owner gave them a role that may pay people. They pay the business's saved accounts. A payment over their limit, or a first payment to an account, waits for an owner. See What staff may pay (`paying/what-staff-may-pay`).

An admin, a shift manager, a cashier and other ready-made roles cannot pay. If they say "send 5k to Bayo" or "buy 500 MTN airtime", Taskiem answers "Your role here can't make payments or buy airtime and bills" and names the owner to ask. Nothing is made ready.

Your business needs a Taskiem wallet with money in it, or another payments account. Airtime, data, electricity and TV need the wallet. The wallet, voice, WhatsApp and Telegram may not be on yet for every business. If voice is off, there is no microphone.

## How to

### Say a payment and pay it

Money that has been sent cannot be called back in Taskiem. Read the name and the amount on the screen, not only what you remember saying.

**On the web**

1. Press **Say it**. When you see **Listening**, say who and how much: "send 5k to Bayo".
2. Stop talking, or press **Done**. A box opens, such as **Send to Bayo Rice Mills**. Nothing is paid yet.
3. Check the amount, the name the bank has for the account, the bank, and the last digits. Under **Heard** are the words Taskiem heard.
4. Read any warning in colour.
5. Press **Pay** and the amount, then use your passkey. If you close the passkey question, you can type your PIN.

**On the phone**

1. Hold the round microphone, say "send 5k to Bayo", and let go.
2. A sheet opens, such as **Send to Bayo Rice Mills**. Nothing is paid yet.
3. Check the amount, the name, the bank and the last digits. Read any warning.
4. Type your PIN. **The payment goes when you type the last digit.** You can also tap **Use passkey**, or use your fingerprint if you turned that on.

**In chat**

1. Send Taskiem a voice note on WhatsApp or Telegram: "send 5k to Bayo".
2. It answers "Pay ₦5,000 to Bayo Rice Mills, Access Bank ••6788?" with a link, **Pay it in Taskiem**. Nothing is paid yet.
3. Read the warnings under it, such as "This is the first payment to this account." It also says until what time the payment waits.
4. Open the link and check the payment again.
5. Confirm it there with your passkey or PIN. Never send your PIN in a chat or say it aloud.

**What happens next:** the web says **Received** when the bank has it. If you started on WhatsApp or Telegram, a message there tells you how it ended. The person paid is not told. If your role has a limit, it may say **Sent for the owner's OK** instead.

**To undo it:** before you confirm, press **Not now** or close it. After you confirm, Taskiem cannot call the money back. Ask the person to return it.

### Know what to say

Say the name as you saved it, and the amount. All of these work:

| To do this | Say |
| --- | --- |
| Pay somebody you saved | "send 5k to Bayo", "give Bayo 5k", "send 15 hundred to Bayo", "transfer 5000 to Bayo's account", "pay Chidi 5k for delivery", "transfer five thousand naira to Chidi Okeke" |
| The same, in Pidgin | "abeg send 5k give Chidi", "make I send 3k give Mum" |
| Pay an account number | "send 45k to 0123456787 access for stock", "pay 5000 to 8012345678 opay" |
| Pay two people | "send 5k to Bayo and send 2k to Chidi". Say "send" for each one |
| Buy airtime | "buy 500 naira MTN airtime for 08031234567", "recharge 08031234567 with 500", "abeg load 200 airtel airtime for 08021234567" |
| Buy data | "buy 1GB data for 08031234567" |
| Buy light | "buy 5k Ikeja prepaid electricity for meter 45012345678" |
| Pay for TV | "subscribe DStv compact for 7027123456" |

**On the web**

1. Press **Say it** and say one of these.
2. To read out a long number, **hold** **Say it** while you talk. A pause does not end it then.

**On the phone**

1. Hold the round microphone and say one of these. Holding is best for a long number.

**In chat**

1. Say it in a voice note to Taskiem on WhatsApp or Telegram.

**What happens next:** Taskiem shows what it understood, or asks for what is missing. With two payments in one recording, no box opens by itself. Each one has its own line with **Pay**. A transfer and a purchase said together are two as well: "send 5k to Chidi and buy 500 MTN airtime for 08031234567". If Taskiem cannot tell them apart, it makes nothing ready and asks for them one at a time.

**To undo it:** nothing is paid, so just close it.

If you leave out the data plan, the electricity company, prepaid or postpaid, or the TV bouquet, Taskiem asks, such as **Which DStv bouquet?**. Press one from the list, which shows the prices. In chat you can also answer with its name, such as "compact". If you say "buy me 1k airtime" or "buy 1,000 MTN airtime for Mum", it asks which phone number. Nothing is bought or written down before you give it. Answer it from **Questions**, in chat just send the number, or say the number the first time.

Say amounts in naira. For dollars, pounds or euros, nothing is made ready. The same goes for a payment "tomorrow" or "on Friday": Taskiem does not pay on a later day.

### Choose which account, when a name has several

**On the web**

1. A box asks, such as **Which account for @mum?**. Each account shows its bank and last 4 digits.
2. Press the one you want. The payment opens for you to check.

**On the phone**

1. A sheet asks the same.
2. Tap the account. Or tap **Say which one** and say it.

**In chat**

1. Tap the account under Taskiem's question.

**What happens next:** the payment for that account is ready to check. Nothing is paid.

**To undo it:** close it, and say the payment again.

### Say or choose the bank

This is asked when you say an account number and no bank.

**On the web**

1. **Which bank?** shows the likeliest banks for that number. Press the right one.
2. If it is not there, press **Another bank** and choose it from the list.
3. Or press **Say the bank**, say it, and press **Done**.

**On the phone**

1. Tap a bank, **Another bank**, or **Say the bank**.

**In chat**

1. Tap the bank if it is one of the buttons.
2. If not, type or say the bank, such as "access bank", as your next message. If you wrote something else since, or more than 10 minutes passed, hold Taskiem's question, choose **Reply**, and answer there.

**What happens next:** Taskiem asks the bank whose account it is, and shows you the name.

**To undo it:** close it. Nothing is paid.

### Say how much

**On the web**

1. **How much airtime?** shows amounts from ₦100 to ₦2,000. Press one.
2. For a different one, press **Another amount**, type it and press **Continue**. Or press **Say the amount**.

If you say "pay Bayo" with no amount, no box opens. Press **Answer** on the line, then **Type it** or **Answer by voice**, and give the amount, such as "5k" or "5,000".

**On the phone**

1. Tap an amount, **Another amount** or **Say the amount**.

**In chat**

1. Two amounts show as buttons, and the others are written after "Or answer:". Type or say any amount as your next message, such as "five hundred naira".

**What happens next:** the purchase or payment is ready to check.

**To undo it:** close it. Nothing is paid.

### Put right a number that was heard wrong

Taskiem never guesses a missing digit. It shows what it heard and asks you.

**On the web**

1. The box says **A digit is missing** or **Check the number**, with the number it heard.
2. Correct it, and press **Check the number**. Or press **Say the number again**.

**On the phone**

1. Correct the number on the sheet and tap **Check the number**. Or tap **Say the number again**.

**In chat**

1. Send the whole number as your next message.

**What happens next:** the payment opens. For an account number you said, the web and the phone show **all 10 digits** in large figures. Compare them with the number you were given, one by one. If every digit was heard but one is wrong, the number may belong to somebody else, so read the name too.

**To undo it:** close it. Nothing is paid.

### Change the name or amount before you pay

**On the web**

1. Beside **Heard**, press **Change**. A form opens with what Taskiem heard.
2. Correct the person or the amount.
3. Press **Check and pay** and the amount, check it again, then press **Pay** and confirm with your passkey or PIN.

An airtime, data, electricity or TV purchase has no **Change** on the web. Press **Not now** and say it again.

**On the phone**

1. Beside **Heard**, tap **Change**.
2. Correct it and go on as usual. For airtime, data, electricity or TV, an empty form opens for you to fill.

**In chat**

You cannot change it by voice. Tap **Nothing to do** under the payment, then send a new voice note.

**What happens next:** when you pay the corrected one, the one you said is cancelled, so only one is paid.

**To undo it:** close the form before you pay.

### Come back to a payment you closed

It waits for **1 hour** from when you said it.

**On the web**

1. Press the tray beside **Say it** to open **Voice**. Look in **Questions**.
2. Open the payment and press **Pay**.
3. Press the button with **Pay** and the amount, and confirm with your passkey or PIN.

**On the phone**

1. Tap the round microphone, then **To sort**.
2. Tap **Pay** on the payment.

**In chat**

1. Open the link in Taskiem's answer again.

**What happens next:** the same check opens, and you confirm it.

**To undo it:** close it again, or cancel it.

### Prepare it again when it ran out

After 1 hour, a payment you said cannot be confirmed. Nothing was sent. The bell in Taskiem tells you once: "Your payment of ₦5,000 to Bayo Rice Mills ran out".

**On the web**

1. Open the message in the bell. Or, in the menu, under Money, choose **Pay people**.
2. Open the payment that says **Ran out**.
3. Press **Prepare it again**, then check it and pay.

**On the phone**

1. Open the message in the bell. Or open the **Chats** tab, then **Taskiem**, type `menu`, tap **Pay**, then **Your payments**.
2. Open the payment that says **Ran out** and tap **Prepare it again**.

**In chat**

Open the old link and press **Prepare it again** there, or send a new voice note.

**What happens next:** a new payment is made, with 1 hour of its own. The old one is cancelled.

**To undo it:** close it or cancel it.

### Cancel a payment you said

**On the web**

1. Open **Voice**, then **Questions**, and open the payment.
2. Press **Nothing to do**.

**On the phone**

1. Tap the round microphone, then **To sort**, and open the payment.
2. Tap **Nothing to do**.

**In chat**

1. Tap **Nothing to do** under the payment.

On the web, on the phone or in chat, you can also say "cancel that" by voice within 10 minutes, then tap **Yes, undo**.

**What happens next:** the payment is cancelled and nothing is paid. Your words stay on the Voice page. Under **What I did** it says "Let go, nothing was paid".

**To undo it:** say the payment again.

### Keep a new account by a name after you pay it

This is offered to an owner, after paying an account number that is not saved.

**On the web**

1. After paying, the box asks **Save this account?** and gives a name.
2. Change the name if you like, and press **Save**. Or press **Not now**.

**On the phone**

1. **Save this account?** opens after the payment. Tap **Save** or **Not now**.

**In chat**

It is not asked in chat. Save the account in Saved things.

**What happens next:** it says "Saved as @ada". Next time, say "send 2k to Ada".

**To undo it:** remove it in Saved things.

## Every setting

There is nothing to set for paying by voice. An owner sets the big figure that brings the warning "A big amount" in Voice settings, and what staff may pay under **Pay people**.

## Messages it sends

- **To the person paid:** nothing, when you pay by voice.
- **To you, in your chat with Taskiem:** a line for the payment, as for one you typed.
- **To you, on WhatsApp or Telegram:** how the payment ended, if you started it with a voice note there.
- **To an owner:** a request to approve, when a staff member's payment needs an OK.
- **When a payment runs out:** you are told once, in the bell. No message goes to WhatsApp or Telegram.

## If something goes wrong

### Warnings before you pay

| What it says | What to do |
| --- | --- |
| "First payment to this account." or "First payment to this account. Check the name and number." | Your business never paid it before. Compare the name and digits with what you were given. |
| "You paid Bayo Rice Mills ₦5,000 in the last day. Pay again only if you mean to." | It may be paid already. The button changes to **Pay ₦5,000 again** when you go on. |
| On the web, a warning that starts "Not the account you paid". On the phone, "The account changed since they were last paid." | Call the person on a number you know before you pay. |
| "Much more than you usually send. Check the amount." | A zero may have been added by mistake in hearing. Check the amount. |
| "A big amount. Check it was heard right." | The same. It shows until your business has made 5 payments in 90 days. |
| "This number looks like MTN. It is bought on Airtel, as chosen: check before you pay." | If the number did not move network, say it again with the right network. |

### It heard me wrong, or did nothing

| What you see | Why | What to do |
| --- | --- | --- |
| The wrong person or amount | It was heard or saved differently | Press **Change**, or **Not now** and say it again |
| "Who is Tunde? Send their account number and bank, like 0123456789 GTBank, or tap one of your saved accounts." | No saved account has that name | On the phone, tap **Say which one** and say the number and bank. On the web, type `0123456789 GTBank` in **Account number and bank** and press **Continue**, or press **Say it**. Or save the person first |
| "I didn't catch that one" | Nothing was heard | Speak closer, and say it again |
| "I couldn't read this one. Play it and tell me what you said?" | The recording was not put in words | Say it again, or type the payment |
| No box opened | You went to another page, were typing, or it took more than 30 seconds | Press **Pay** on the line at the bottom. On the phone it is above the bar |
| No microphone on the payment's page | It is hidden where a PIN is asked | Leave that page |
| "It sounds paid already, so nothing was sent: record it?" | You said "I don send 5k give Bayo" or "I sent 5k to Bayo" | Press **Yes** to write it down as money spent. No money moves |
| "I can only make payments in naira, so nothing was made ready." | You said dollars, pounds or euros | Say the amount in naira |
| "That sounds like two payments in one, so nothing was made ready." | You said something like "pay Bayo 5k and Mum 2k" | Say them one at a time, or with "send" for each |
| Said twice | Each time you say it, a new payment is made ready | Pay one. Cancel the other with **Nothing to do** |
| "I can't set a payment for later, so nothing was made ready." | You said a day, such as "tomorrow" or "on Friday" | Leave out the day to pay now, or say "remind me to send 5k to Bayo tomorrow" |
| "Sorry, I did not understand that." on WhatsApp, after you answered | Another message came after the question, or more than 10 minutes passed | Hold the question, choose **Reply**, and answer |
| "More than one thing waits for an answer, so I can't tell which you mean." | You said several things together | Hold the question you mean, choose **Reply**, and answer |
| "No, 2,400" did not change the amount | A payment is not changed by voice | Press **Change**, or cancel it and say the whole payment again |

### It was refused

| What it says | What to do |
| --- | --- |
| "That is 9 digits. Account numbers have 10." or "That is 10 digits. Phone numbers have 11." | Type or say the whole number |
| "Access Bank has no account with this number. One digit may be wrong." | Check the number and the bank with the person |
| "This is not an Access Bank number. One digit may be wrong." | The same |
| "that is not a bank Taskiem knows: choose it from the list" | Press **Another bank** |
| "tap one of the choices" | Your words fit none of them, or more than one. Choose from the list |
| "Not prepared: Your balance is ₦500,000: ₦400,000 short of ₦900,000. Add money first." | Add money to the wallet, then say it again |
| "MTN sells from ₦100. How much airtime?" | Choose ₦100 or more |
| "Not prepared: Staff pay the business's saved accounts: ask an owner to save this one first." | You are staff. An owner must save the account |
| "It waits for the owner's OK in Approvals: it is over the payer's limit." | Wait for an owner. Do not pay it again |
| "Not prepared: Connect a payments account first: people are paid from it." | An owner opens the wallet first |
| "Nothing was bought: airtime and data are paid from your Taskiem wallet, and it is not turned on." | An owner turns on Receive money with Taskiem in **Settings**, **Payments** |
| "Paying needs a passkey: add one under Account first." | Press **Go to Account** and add a passkey. You can then set a PIN there too |
| "This payment ran out: one you say waits 1 hour. Prepare it again to pay it." | Press **Prepare it again** |
| "This payment was prepared again already." | Look for the newer one in **Pay people** |
| "That payment was sent, or waits for an OK, so I can't call it back." | If it was sent, it is too late: ask the person to return it. If it waits for an OK, ask an owner to refuse it in **Approvals** |
| "That is not done by voice, to keep you safe." | Approve it on the **Approvals** page |

Refusals of a PIN, passkey or fingerprint are in Pay someone (`paying/pay-someone`).

### I bought airtime by voice and it was not sent

If your role may not pay, Taskiem says "Your role here can't make payments or buy airtime and bills", and nothing is bought. Ask an owner to buy it.

## What it does not do

- It does not send money because you spoke. "Yes, pay it" said aloud does nothing.
- It does not take your PIN by voice. If you say it, Taskiem leaves the number out of your words and deletes the recording. Somebody near you may have heard it, so change your PIN.
- It does not pay on a later day.
- It pays only in naira. If you say "5,000 dollars", nothing is made ready.
- It does not pay salaries. Use Payroll.
- It does not pay a rider for deliveries. Use the rider's page.
- It does not approve a payment that waits for an owner.

## Questions people ask

**Can somebody who sounds like me send my money?** No. A payment always needs your PIN, passkey or fingerprint. The voice only fills in the form.

**How long do I have to pay it?** 1 hour from when you said it. Then press **Prepare it again**.

**I said 5,000 and it heard 50,000. What do I do?** Press **Change** and correct the amount. Nothing has left your wallet.

**Can I say several payments together?** Two transfers in one recording work. Each one is confirmed on its own.

**Does Pidgin work?** "abeg send 5k give Chidi" works. Always read what is on the screen.

**Can my cashier say a payment?** Only if you gave them a role that may pay people.

**Is my recording kept?** Yes, like everything you say to Taskiem. See Your recordings (`voice/recordings`).

**Can I pay by voice from my own personal wallet?** **Say it** and the round microphone are only in a business. On your own side, use **Send** in **Wallet**.

## Related

- Talk to Taskiem (`voice/talk-to-taskiem`): the microphone, and what stops it.
- Your recordings (`voice/recordings`): what is kept, for how long, and who can play it.
- Pay someone (`paying/pay-someone`): PIN, passkey, fingerprint, receipts and failed payments.
- Airtime, data, electricity and TV (`paying/airtime-data-electricity-tv`): tokens, plans and refusals.
- What staff may pay (`paying/what-staff-may-pay`): letting staff pay, and limits.
- Saved things (`paying/saved-things`): saving people so you can say their names.
- Voice settings (`voice/voice-settings`): the big figure, and turning voice on.
