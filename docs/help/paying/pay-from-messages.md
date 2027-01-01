---
id: paying/pay-from-messages
title: Pay from messages
area: paying
also_called: [pay an account in a chat, pay this account, somebody sent me an account number, account details in a message, add to the list, my list to pay, pay my list, pay from a photo, forward account to Taskiem, dem send me account number, save account from chat]
for: [owner, staff]
who_can_see: [owner]
who_can_change: [owner]
needs: [a Taskiem wallet that is open, a passkey or a PIN]
on: [web, phone, chat]
sources: [web/src/pages/PayChip.tsx, web/src/pages/PayCollect.tsx, web/src/pages/PaySheet.tsx, web/src/pages/SaveAsSheet.tsx, web/src/pages/ChatAccountCard.tsx, web/src/pages/Conversation.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/GroupChat.tsx, web/src/pages/PersonChats.tsx, web/src/lib/paycollect.ts, web/src/lib/paymessage.ts, web/src/lib/chataccount.ts, mobile/lib/chat/pay_chip.dart, mobile/lib/chat/pay_collect.dart, mobile/lib/chat/pay_many.dart, mobile/lib/chat/pay_save.dart, mobile/lib/chat/account_card.dart, mobile/lib/chat/save_as.dart, mobile/lib/chat/photo_text.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/conversation.dart, api/pay_collect.go, api/payments_read.go, api/payments_forward.go, api/payments_pasted.go, api/pay_ask.go, api/chat_account_card.go, api/payments_chat_list.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Pay from messages

## What it is

Somebody sends you an account number in a chat. Taskiem reads the number, the bank, the name and the amount. You pay from there, without typing the number again.

If several people send you their accounts, you can collect them on one list. Then you pay them all together.

The money leaves your business's Taskiem wallet.

## When to use it

- A supplier sends "0123456789 GTBank Chidi Okafor, 45k for the tomatoes".
- Somebody sends a photo of their account details.
- Different people send you accounts during the week, and you pay on Friday.
- Somebody sent you an account on WhatsApp, and you want Taskiem to pay it.

## Words you will see

- **Pay this account**: pay the account in that message.
- **Pay @name**: the same, for an account you already saved.
- **Add to the list**: keep that person on your list to pay later.
- **On your list**: that message is already on your list.
- **Pay these**: open your list to pay.
- **Your list to pay** (web): the people you collected.
- **Waiting to be sent**: you checked the list, but have not confirmed it.
- **Account, read from your message**: the card you get when you send Taskiem only account details.

## Where to find it

- **Web:** in the menu, choose **Chat** and open a chat with a linked business or a customer. The buttons are under the message with the account number. Your list opens with **Pay these** at the bottom of the chat, or in **Pay people**, **Pay several people**, **From your list**.
- **Phone:** open the chat. A slip shows under the message. Your list opens with **Pay these** above the message box, or in **Wallet**, **Send**, **Several people**, **From your list**.
- **Chat:** send the account details to Taskiem.

In a group, or a chat with a person, there are no buttons under a message in words. There you can only pay an account on a photo, from the photo's menu.

## Who can use it

Only an owner can pay at first. An owner can let a role pay people (`paying/what-staff-may-pay`).

Staff who may pay can pay only accounts your business has saved. For another account, the web shows **Ask an owner to save this account**.

Other staff see the message, but no buttons to pay.

An owner and an admin can save an account for the business.

Your list is your own. Another owner or staff member does not see it. It is the same list on the web and on your phone.

You confirm one payment with your passkey, or your PIN for small amounts. A whole list needs a passkey. Never give your PIN, a password or a code to anybody, Taskiem included.

The Taskiem wallet, WhatsApp, Telegram and reading photos with AI may not be on yet for every business.

## How to

### Pay the account in a message

An account number in a message can be from anybody. If it is new or it changed, call the person on a number you know before you pay. Money sent cannot be called back.

**On the web**

1. Open the chat and find the message.
2. Press **Pay this account**, or **Pay @name**, under it.
3. Check the account number, the bank and **How much?**. Choose the bank if it is empty.
4. Under **What is it for?**, choose if you like.
5. Press **Check and pay**.
6. Read **The bank's name for this account**. If it is not the name in the message, Taskiem says so: "The message says Hauwa Bello; the bank says ADA OBI STORES." Stop and ask if you are not sure.
7. Press **Pay** and confirm.

**On the phone**

1. Open the chat. The slip under the message shows the name, the bank and the amount.
2. Tap **Pay this account**, or **Pay @name**.
3. Check the account, the bank and the amount, and go on.
4. Read the bank's name, then pay and confirm.

**In chat**

Send Taskiem the details with the amount, such as `0123456789 GTBank Hauwa Bello 45k` or `pay 0123456789 GTBank 45k for stock`. It answers with the bank's name. Open **Check and pay** to confirm.

**What happens next:** the message shows "Paid ₦45,000 on 30 Dec" with **Pay again**. If staff paid over their limit, it waits for an owner's OK. The person who sent the message is told nothing by Taskiem, unless they are a rider or a staff member of yours. After you pay, you can press **Send them the receipt** or **Put it in the chat**.

**To undo it:** before you confirm, close it. After it is paid, you cannot. Ask the person to send the money back.

### Pay an account on a photo

**On the web**

1. Open the photo's menu in the chat (**More**).
2. Choose **Pay this account**. Wait while the photo is read.
3. Check every digit against the photo, then pay as usual.

**On the phone**

1. Hold the photo and choose **Pay this account** from its menu.
2. Check every digit against the photo, then pay.

**In chat**

You cannot do this in your chat with Taskiem. Type the number instead.

**What happens next:** the payment opens with what was read. If it is an account you saved, it opens with its `@` name. Nothing is paid until you confirm.

**To undo it:** close it before you confirm.

If your device cannot read the photo, Taskiem's AI may read it, unless an owner turned that off in **Settings**.

### Collect people on a list

Nothing is paid in these steps.

**On the web**

1. Under each message, press **Add to the list**. For a photo, choose it in the photo's menu.
2. If the message does not name the bank, Taskiem asks "Which bank is it with?" Choose a bank, or type it and press **Add to the list**.
3. Go to other chats and add more people. A bar at the bottom shows how many, such as "3 to pay · ₦65,000".

**On the phone**

1. On the slip under the message, tap **Add to the list**. For a photo, choose it in the photo's menu.
2. Choose the bank if it asks.
3. Add more people from other chats. The bar above the message box counts them.

**In chat**

You cannot add to this list by typing.

**What happens next:** the message shows **On your list** on the web. The people stay on your list until you pay them or take them off. Nobody is told.

**To undo it:** take the person off the list.

### Pay the people on your list

**On the web**

1. Press **Pay these** at the bottom of a chat. **Your list to pay** opens.
2. Fill **How much** for anybody without an amount. The bar says "1 needs an amount".
3. Check **What for** for each person. It is filled when the message says it. If it is empty and you do not choose, it is **Other**.
4. Press **Check the list**. Taskiem checks each account with its bank.
5. Read each name the bank gave.
6. Press **Pay 3 people ₦68,000 with your passkey**, with your own figures.

**On the phone**

1. Tap **Pay these** above the message box.
2. Fill the amounts, and choose what each is for. **What it is for, for everyone** sets it once.
3. Tap **Check**, and read each name.
4. Tap **Pay 3 people**, with your own number, and use your passkey.

**In chat**

Type `pay my list`. Taskiem answers with how many people, the total and a link. Open the link to check and pay. You cannot pay by typing.

**What happens next:** each person is paid, and your list is empty again. Each message shows the day it was paid. Anybody whose payment failed comes back to your list.

**To undo it:** before you confirm, press **Cancel the list** on the web, or **Cancel it** on the phone. The people go back on your list. After it is paid, you cannot.

### Change or clear your list

**On the web**

1. Open **Your list to pay**.
2. Change **How much** or **What for**. It is kept as you go.
3. Press **Remove** to take one person off.
4. Press **Clear the list** to take everybody off. It asks "Clear the list? 3 people come off it, and nobody is paid."

**On the phone**

1. Tap **Pay these**.
2. Change the amount or what it is for, or tap the cross beside a person.
3. To take everybody off, open the menu on the bar above the message box and choose **Clear the list**. **Keep it** leaves the list as it is.

**In chat**

You cannot do this by typing.

**What happens next:** the people come off the list. Nobody is paid or told.

**To undo it:** go back to each message and press **Add to the list** again.

### Send Taskiem only the account details

**On the web**

1. Open your chat with Taskiem.
2. Send only the number and the bank, with the name if you have it: `0912345678 GTBank Sade Bello`.
3. A card shows the name the bank gave.
4. Press **Pay**, or answer with the amount, such as `5k for stock`. To keep the account, press **Save as** and its name.

**On the phone**

Do the same in your chat with Taskiem. The card has **Pay** and **Save as**.

**In chat**

On WhatsApp, Telegram or Slack, Taskiem answers in words: "That is Sade Bello's account (GTBank ••5678). To pay, send how much, like 5k. To keep it in Saved, send save sade."

**What happens next:** nothing is paid until you check it and confirm. If you saved it, the card says **Saved** and how to pay it by name.

**To undo it:** send `cancel`, or do nothing. A saved account can be removed in **Saved**.

### Forward an account somebody sent you (chat apps)

**On the web**

You cannot do this on the web. Copy the details into your chat with Taskiem.

**On the phone**

It is done in WhatsApp, Telegram or Slack, not in the Taskiem app.

**In chat**

1. On WhatsApp, Telegram or Slack, forward the message with the account details to Taskiem.
2. Or reply `pay` to a message with account details in your chat with Taskiem.
3. Taskiem asks "Pay Chidi Okafor (GTBank ••6789) how much?" Answer with the amount, such as `45k for stock`.
4. Open the link and confirm.

**What happens next:** Taskiem shows the bank's name before you confirm. On WhatsApp and Slack, a reply of `pay` works for one week after the message. After that, send the details again.

**To undo it:** send `cancel` before you confirm.

### Save the account in a message

**On the web**

1. Press **Save as…** under the message. For a photo, choose **Save the account** in its menu.
2. Fill **Name to call them by**, such as `kemi`, and **Title**, such as "Kemi, tailor".
3. Press **Save account**.

**On the phone**

Tap **Save as…** on the slip, fill the same boxes and tap **Save account**.

**In chat**

Type `save chidi: GTBank 0123456789`, check it and press **Save**.

**What happens next:** Taskiem says "Saved as @kemi" and the bank's name for the account. The message now shows **Pay @kemi**. Staff who may pay can now pay it.

**To undo it:** remove it in **Saved** (`paying/saved-things`).

## Every setting

### How much

- **What it does:** what that person on your list gets.
- **Choices:** ₦1 or more, such as `45,000` or `45k`.
- **Starts as:** the amount in the message, or empty.
- **When you change it:** only that person's amount changes.
- **Who can change it:** you, on your own list.
- **Where:** **Your list to pay** on the web; **Pay these** on the phone.

### What for

- **What it does:** says what kind of cost the payment is, for your money reports.
- **Choices:** a bill, wages, a delivery, a refund, stock bought, other.
- **Starts as:** what the message says, such as "for delivery". If it says nothing, nothing is chosen, and it is **Other** unless you choose.
- **When you change it:** the payment is counted under that kind.
- **Who can change it:** you, on your own list.
- **Where:** **Your list to pay** on the web; **Pay these** on the phone.

### Name this list (optional)

- **What it does:** helps you find the list later.
- **Choices:** your own words, up to 80 letters.
- **Starts as:** empty. The list is then called "From messages".
- **When you change it:** only the name changes.
- **Who can change it:** you, before you press **Check the list**.
- **Where:** web only.

## Messages it sends

Nobody is told when you add them to your list or take them off.

When you pay a rider or a staff member of yours, Taskiem tells them, except for wages or a refund. It sends nothing to anybody else. To tell them yourself, press **Send them the receipt** after paying.

Your own chat with Taskiem gets a line for each payment, or one for a list.

## If something goes wrong

### I can't see Pay this account

- You may not pay people. Ask an owner.
- The message has no account number with 10 digits. A phone number has 11.
- On the web, it is your own message. The buttons show only under messages you received.
- It is a group, or a chat with a person. Copy the details into your chat with Taskiem.
- Your business has no Taskiem wallet yet.

### Add to the list does nothing, or the list is empty

If the bar says **Waiting to be sent**, you already checked the list. Open it, then pay or cancel it. People you cancel come back to your list.

### It was refused

| What it says | What to do |
| --- | --- |
| "Ask an owner to save this account: then you can pay it." | An owner saves the account. Then you pay it by name. |
| "Staff pay the business's saved accounts only: ask an owner to save this one first." | The same, in chat. |
| "Say how much for 1 person first." | Fill **How much** for the person marked. |
| "Some of your list waits on a list not sent yet: pay it or cancel it first." | Open the list that waits, and pay or cancel it. |
| "The list has 100 people already: pay it first." | Pay the list, then add more people. |
| "Your list is empty: add someone to pay." | Add people from messages first. |
| "That message is on your list already." | Nothing to do. |
| "No account number in that photo. Type it in." | Type the number in **Pay someone**. |
| "The account number was hard to read. Check every digit against the photo." | Compare every digit before you pay. |
| "Paying is not set up for this business yet." | An owner turns on **Receive money with Taskiem**. |
| "Too many messages read just now: wait a minute." | Wait, then try again. |

### You paid the same person today

Taskiem warns you when the same amount went to them in the last day. On a list, that person is refused and not paid. If you mean to pay again, press **Pay again** under the message and confirm it alone.

## What it does not do

- It does not pay by itself when somebody sends an account.
- It does not know if the person who wrote is who they say they are. Only the bank's name is checked.
- It does not show its buttons under messages in groups or chats with people.
- It does not share your list with other staff.

## Questions people ask

**The bank's name is different from the message. Is it safe?** Do not pay until you ask. Call the person on a number you know.

**Can I collect people from many chats?** Yes. It is one list, from any chat.

**Where are the people I paid?** In **Lists paid before**, on **Pay people** on the web, below the payments.

**Does the person see that I added them?** No.

**Can I pay a list with my PIN?** No. A list needs a passkey. One payment alone can use your PIN for small amounts.

## Related

- Pay someone (`paying/pay-someone`): paying one person step by step.
- Pay several people (`paying/pay-several-people`): held out people, and what each state means.
- What staff may pay (`paying/what-staff-may-pay`): letting staff pay, and limits.
- Saved things (`paying/saved-things`): changing or removing a saved account.
- Your Taskiem wallet (`money/your-wallet`): the balance.
