---
id: you/pay-from-my-wallet
title: Pay from my wallet
area: you
also_called: [pay from my wallet, pay from wallet, pay an order, pay an invoice, pay my share, pay a business, pay my order from my balance, pay order, pay a friend's share, "Look again", "The amount changed", "Paid already", "Being paid now", "Pay on their pay page", "Pay it another way"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [your own Taskiem wallet, a PIN or a passkey]
on: [web, phone, chat]
sources: [web/src/pages/WalletPay.tsx, web/src/lib/walletPay.ts, web/src/pages/PaySheet.tsx, web/src/lib/payments.ts, web/src/lib/invoicebank.ts, web/src/pages/PayByTransfer.tsx, web/src/pages/YouOrders.tsx, web/src/pages/PeopleChat.tsx, web/src/pages/GroupChat.tsx, mobile/lib/chat/pay_from_wallet.dart, mobile/lib/chat/pay_sheet.dart, mobile/lib/chat/your_orders.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/door.dart, mobile/lib/chat/cards.dart, mobile/lib/chat/people_cards.dart, api/you_pays.go, api/you_pay.go, api/customer_door_tools.go, engine/lang/intents/en.json, engine/lang/messages/en.json]
verified: 081b02417
---

# Pay from my wallet

## What it is

**Pay from my wallet** is a button beside something you owe: your order, an invoice a business sent you, or a **Your share** card from a friend. It pays exactly that amount from your own Taskiem wallet. The order, invoice or card then changes to paid by itself.

It uses your own wallet, on **You**. It never uses the money of a business you own or work in.

## When to use it

- A business accepted your order and you want to pay without opening your bank app.
- You want the order marked paid without sending anybody a screenshot.
- A friend asked for your share of something.

To send money to a person or an account number, with no order or card, use Send money.

## Words you will see

- **Check and pay** (web) or **Confirm** (phone): the last page before the money moves.
- **Taskiem wallet · arrives at once, no fee**: the money goes to the other side's Taskiem wallet.
- **Fee** or **With the fee**: the money goes to a bank account, and this is what it costs.
- **Look again**: read the order or invoice again, because something changed.
- **Sending**: the money is on its way.
- **Sent, waiting for the bank**: the bank has not said yet if it arrived.

## Where to find it

| What you pay | Web | Phone |
| --- | --- | --- |
| An order | **You**, **Orders**, beside the order. Or on the order in your chat with the business | **You**, **Orders**, on the order. Or on the order in your chat with the business, where it can be called **Pay from wallet** |
| An invoice | The invoice in your chat with the business | The same |
| A friend's share | The **Your share** card in your chat with the friend, or in the group | The same |

**Chat:** for an order or a friend's share, you can type it to Taskiem, in the chat called **Taskiem** on **You**. Not for an invoice.

If you are in a business, go to **You** first. On the web, press the business's name at the top of the menu, then **You**. On the phone, tap **Chats**, the three dots, **Switch to You or a business**, then **You**.

## Who can use it

Anybody who opened their own Taskiem wallet and set a PIN or a passkey. The wallet may not be on for everybody yet. If you have none, the button is not there. You can still pay the other ways: the business's pay page, or your bank app.

The button is also missing when nothing is due now. Often you pay an order only after the business accepts it.

## How to

### Pay an order

**On the web**

1. On **You**, press **Orders**. Under the order, press **Pay from my wallet**.
2. Read **Check and pay**: the name, the amount and the fee, if there is one. Nothing has moved yet.
3. Press **Pay** with the amount.
4. Use your passkey, or type **Your PIN** and press **Pay with my PIN**. This sends the money.
5. The title says **Sending** until the money arrives, then **Paid from your wallet**. Press **Done**.

**On the phone**

1. On **You**, tap **Orders**. On the order, tap **Pay from my wallet**.
2. Read the name, the amount and the fee, if there is one. Nothing has moved yet.
3. Tap **Pay** with the amount. Confirm with your fingerprint, your PIN or your passkey. This sends the money.
4. Tap **Done**.

**In chat**

1. On **You**, open **Chats**, then **Taskiem**.
2. Type `pay order` and the order's number, such as `pay order 7KQ2`. The end of the number is enough.
3. Taskiem answers "Ready to pay". Nothing has moved yet. Press **Check and pay**.
4. Press **Pay** with the amount and confirm.

**What happens next:** the business gets the money and the order says paid. A receipt comes in your chat with the business. The payment is in your wallet's **Transactions**.

**To undo it:** before you confirm, press **Cancel**. After, you cannot take the money back yourself. Ask the business to send it back.

### Pay an invoice

**On the web**

1. On **You**, press **Chats** and open the business.
2. On the invoice, press **Pay from my wallet**.
3. Check the name and the amount, press **Pay** with the amount, and confirm with your PIN or passkey.

**On the phone**

1. On **You**, tap **Chats** and open the business.
2. On the invoice, tap **Pay from my wallet**.
3. Check the name and the amount, tap **Pay** with the amount, and confirm.

**In chat**

You cannot pay an invoice by typing. Use the button on the invoice.

**What happens next:** the invoice turns to paid, and a receipt comes in the chat. If the business has no Taskiem wallet, the money can go to its own bank account. You then read "A bank transfer: the invoice is marked paid and you get a receipt as soon as it goes through."

**To undo it:** before you confirm, press **Cancel**. After, ask the business to send it back.

### Pay your share to a friend

Pay only somebody you know. If you did not expect the card, call the person first.

**On the web**

1. On **You**, press **Chats** and open the friend or the group.
2. On the **Your share** card, press **Pay from my wallet**.
3. Check the name and the amount, press **Pay** with the amount, and confirm with your PIN or passkey.

**On the phone**

1. On **You**, tap **Chats** and open the friend or the group.
2. On the card, tap **Pay from my wallet**.
3. Check the name and the amount, tap **Pay** with the amount, and confirm.

**In chat**

1. On **You**, open **Chats**, then **Taskiem**.
2. Type `pay my share to @kemi`, with your friend's name. Only `pay my share` takes the newest card that waits for you.
3. Press **Check and pay**, then **Pay** with the amount, and confirm.

**What happens next:** the money goes to your friend's Taskiem wallet. If your friend has none, it goes to the bank account your friend saved in Taskiem, and not to one typed on the card. The card says paid, and "Paid ₦1,500 from my Taskiem wallet." goes into the chat from you.

**To undo it:** before you confirm, press **Cancel**. After, ask your friend to send it back. **Not paid yet** on the card changes only the card. It brings no money back.

### Try again after a payment that failed

**On the web**

1. Press **See the payment**, or open it from **Wallet**, **Transactions**.
2. Read why it failed.
3. Press **Try again**. Check it and confirm again.

**On the phone**

1. On the payment, tap **Try again**.
2. Check it and confirm again.

**In chat**

Type `pay order` with the number, or `pay my share`, again.

**What happens next:** Taskiem reads what is due now and prepares a new payment. The failed one took nothing, or its money came back to your balance.

**To undo it:** press **Cancel** before you confirm.

## Every setting

There is nothing to set up here. Your PIN is on the page Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`), and the most you may send in a day on Your daily limit (`you/daily-limit`).

## Messages it sends

- **An order or an invoice:** the business sees it paid, with the receipt. You get the receipt in your chat with it.
- **A share:** your friend gets the message "Paid ₦1,500 from my Taskiem wallet."
- **If the bank sends a share back:** the card goes back to not paid. A message from you says "The ₦1,500 I paid from my Taskiem wallet was sent back by the bank: this share is not paid yet."
- **You:** the payment is written in your chat with **Taskiem** on **You**.

## If something goes wrong

### Where is my money?

| What the payment says | Where the money is | What to do |
| --- | --- | --- |
| **To confirm** or **Not sent yet** | In your wallet. Nothing was sent. | Confirm it, or cancel it. One you asked for by voice runs out after an hour. |
| **Sending** | On its way. | Wait. The page changes by itself. |
| **Sent, waiting for the bank** | The bank has not said yet if it arrived. Taskiem keeps asking. | Do not pay again. Open the payment later. It becomes **Paid**, or fails and the money comes back to your balance. |
| **Paid** or **Received** | With the business or your friend. | Nothing. |
| **Not paid** | In your wallet. Money that was taken comes back to your balance. | Read why, then press **Try again**. |
| **Came back** | The bank sent it back. It is in your balance again. | Pay again, or pay another way. |

### The order still says "To pay" after I paid

The order changes to paid by itself when the payment is **Paid**. Open the order again after a minute. If it still says **To pay**, open **Wallet**, then **Transactions**. If the payment there is **Paid**, do not pay the order again, also not on the pay page. Write to the business in your chat, with the receipt. If you try the wallet again, Taskiem refuses: "A payment of this from a Taskiem wallet went through: it shows as paid once they count it."

### No network when I pressed Pay

The payment can still have gone. On the web you read "We could not hear back. It may have gone: look at the payment before you try again." Press **Look at the payment**. If it was not sent, press **Try again**. It is the same payment, so it is not sent twice. On the phone you read "It may have gone. Taskiem is asked again; it is never sent twice." Wait for the answer. If you closed the page, look in **Wallet**, **Transactions** before you pay again.

### What it says when it will not pay

| What you see | Why | What to do |
| --- | --- | --- |
| No **Pay from my wallet** | You have no wallet, or nothing is due now, or it is being paid already. | Open your wallet, or wait until the business accepts. |
| "Open your Taskiem wallet first: Wallet, on You." | You typed it in chat with no wallet. | Open your wallet. |
| "Set a PIN first: you confirm with it." | You have no PIN and no passkey. | Press **Set a PIN**. It opens **Settings** on **You**. Set your PIN there, then pay again. |
| "That PIN is not right. 4 tries left." | Wrong PIN. | Try again. After five wrong tries it locks for 15 minutes. |
| "Not enough in your wallet" | Your balance is less than the amount. | Add money, then try again. |
| "Over your PIN's limit" | The payment is too big for a PIN. | Use your passkey. |
| "Over your wallet's limit" | The wallet itself moves no more than that. See Your wallet (`you/your-wallet`). | Pay another way. |
| "Over your daily limit" or "Over your own limit" | You reached a limit for today. | Pay tomorrow, or see Your daily limit (`you/daily-limit`). |
| "The amount changed", and "It is ₦2,500 now: look again before you pay." | You had just pressed **Pay from my wallet**. The business changed it before that, or part was paid. Nothing was sent. | Press **Pay** with the new amount, if you agree. Or go back. |
| "It is ₦5,000 now, not ₦7,000: nothing was sent. Start again to pay it." | You were already on the last page. It changed while you were confirming. | Web: press **Look again**. Phone: go back and open it again. |
| "Where it is paid changed since you looked: nothing was sent. Start again to pay it." | The business or friend changed their account. | Start again and check the name. |
| "The account number for this has expired: start again to pay it." | You waited too long. | Start again. |
| "This is paid already: nothing is due on it." | Somebody paid it. | Nothing. |
| "A payment of this from a Taskiem wallet is on its way, or waiting for the bank to check it. Wait for it to end before you pay." | You or somebody else is paying it. | Wait. |
| "You pay once they accept your order. They will tell you in the chat." | The business has not accepted. | Wait. |
| "This order waits for you to confirm a new price. Ask them in the chat." | The business gave a new price. | Answer it in the chat first. |
| "They take payment for this outside the app. Ask them how to pay." | The business does not take payment in Taskiem. | Ask in the chat. |
| "They have no Taskiem wallet or account number to pay into from your wallet. Pay on their pay page instead." | The business cannot be paid from a wallet. | Press **Pay** and use the pay page. |
| "Each pays their own share of this order: pay from the basket in your chat or group." | It is an order made together. | Open the basket and press **Pay my share**. See Order together (`you/order-together`). |
| "This order was invoiced as INV-0007: pay the invoice instead." | The business made an invoice of it. | Pay the invoice in the chat. |
| "This invoice is in USD: your wallet pays naira only. Pay on the invoice's page." | It is not in naira. | Use the invoice's own page. |
| "This invoice was cancelled: nothing is due on it." | The business cancelled it while you had it open. The invoice in the chat then has no **Pay** button. | Do not pay. |
| "This share is for someone else in the group." | The card names another person. | Pay your own card. |
| "They have no Taskiem wallet or bank account to be paid into from yours. Pay them from your bank app with the account on the card." | Your friend saved neither. | Use your bank app, then press **Mark as paid**. |
| "Their bank account was changed lately: pay them another way, or try again after …" | Your friend changed it less than a day ago. | Call your friend, or wait. |
| "They can't be paid from your wallet right now. Pay them another way." | Taskiem does not say why. | Ask your friend, or use your bank app. |
| "None of your orders is 9999." or "More than one of your orders ends with …" | The number you typed is wrong or too short. | Type the whole number. |
| "This order was made with your number before it was on your account, so it cannot be paid here." | It is an old order. | Write to the business. |

## What it does not do

- It does not pay a part. It pays exactly what is due now.
- It does not pay your share inside a basket made with **Order together**. That is paid on the pay page. A **Your share** card can be paid.
- It does not take money back after you confirm.
- It does not pay in any money but naira.
- It does not pay by itself. You confirm every payment.
- It does not use a business's wallet, even if you own the business.

## Questions people ask

**What does it cost?** Nothing when the other side has a Taskiem wallet: the page says "no fee". To a bank account, there is the bank's fee, on top of the amount. This page does not know how much it is. If the last page shows a fee, that is the fee. If it says "The fee shows after paying", nobody can tell you before: open the payment in **Transactions** afterwards to see it.

**Can I be charged twice for the same order?** Not from a Taskiem wallet: the second one is refused. But if you also pay on the pay page or by your bank, the business has both. Look at your wallet first.

**Can I pay for a friend's order?** No. You see only your own orders. Ask your friend to send you a **Your share** card.

**Is the name on the page the right one?** It is the name the bank has for that account. A business can have a registered name that is not its shop's name. If it surprises you, press **Cancel** and ask.

## Related

- Your wallet (`you/your-wallet`): open it and add money.
- Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): set a PIN, or a PIN you forgot.
- Your daily limit (`you/daily-limit`): the most that may leave in a day.
- Send money (`you/send-money`): pay a person or an account number.
- Your orders (`you/your-orders`): see what you owe.
- Your share, asking a friend to pay you back (`people/your-share`): the card itself.
- Order together (`you/order-together`): one order for several people.
