---
id: people/your-share
title: Your share, asking a friend to pay you back
area: people
also_called: [split a bill, share a bill, pay me back, ask for money from a friend, contribution, owe me, split payment, share card, mark as paid, not paid yet, copy account number, "Your share", "Taskiem moves no money"]
for: [customer, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/PeopleChat.tsx, web/src/pages/People.tsx, web/src/lib/people.ts, web/src/lib/walletPay.ts, mobile/lib/chat/people_cards.dart, mobile/lib/chat/people_chat.dart, mobile/lib/chat/saved_fill.dart, api/people_cards.go, api/people_messages.go, api/you_pays.go]
verified: 7906bc8cd
---

# Your share, asking a friend to pay you back

## What it is

You paid for something together with a friend: a cake, a taxi, tickets. **Your share** is a card you send in the chat. It says how much the friend should pay you, what it is for, and your bank account.

The card only asks. Taskiem does not take the money from your friend by itself, and it does not see what a bank app sends. When your friend has paid by a bank app, one of you marks the card.

## When to use it

- You paid the whole bill and want one person's part back.
- You want your friend to have your account number and the right amount in one place.
- A friend sent you a card like this and you want to pay.

To ask a customer for money, use an invoice or an order's pay link in your business, not this.

## Words you will see

- **Your share**: the card. The amount on it is what the person who gets it should pay.
- **What for** (**What it is for** on the phone): what the money is about.
- **Pay to**: the bank account the money should go to.
- **Copy number**: copies the account number, to paste in a bank app.
- **Mark as paid** and **Not paid yet**: change what the card says. They move no money.

## Where to find it

- **Web:** on **You**, press **Chats** and open the person or the group. Press the button with four small squares, **Share a card**, then **Make one** beside **Your share**.
- **Phone:** on **You**, tap **Chats** and open the person or the group. Tap the button with four small squares, then **Your share**, at the end of the list.

If you are in a business, go to **You** first: press the business's name at the top of the menu on the web, or **Chats**, the three dots and **Switch to You or a business** on the phone.

## Who can use it

Anybody with a Taskiem account, in a chat with a person or in a group. No role is needed. In a chat with one person, both of you can mark the card. In a group, any member can.

## How to

### Ask a friend for their share

Check the account number before you send. Taskiem does not check it, and money your friend sends to a wrong account is hard to get back.

**On the web**

1. In the chat, press **Share a card**. Beside **Your share**, press **Make one**.
2. Type the **Amount (₦)**, such as 3000, and **What for**, such as "the cake for Bisi".
3. Look at **Pay to**. If you saved an account, it is there. To use a different one, press **Another account**.
4. If you saved none, type the **Bank**, **Account number** and **Account name**.
5. Press **Send to**, with the person's name.

**On the phone**

1. In the chat, tap the button with four small squares, then **Your share**.
2. Type **Their share** and **What it is for**.
3. Look at **Paid to your saved account**. To use a different one, tap **Use another account**.
4. If you saved none, type the **Bank**, **Account number** and **Name on the account**.
5. Tap **Send**.

**What happens next:** the card shows in the chat: "Your share: ₦3,000 for the cake for Bisi", with your account. The person sees your bank, account number and account name.

**To undo it:** you cannot change a card. Delete it for everyone within 24 hours, and send a new one.

### Pay a share somebody asked you for

Be sure first. If you did not expect it, or the account has a name you do not know, call the person on a number you already have. Money you send by your bank cannot be called back.

**On the web**

1. On the card, read the amount, what it is for and the name on the account.
2. Press **Copy number**, open your bank app, and send the money there.
3. Come back and press **Mark as paid**.

**On the phone**

1. On the card, read the amount, what it is for and the name on the account.
2. Tap **Copy number**, open your bank app, and send the money there.
3. Come back and tap **Mark as paid**.

If you have a Taskiem wallet, the card may also show **Pay from my wallet**. That one moves the money, and marks the card by itself. The page Pay from my wallet explains it.

**What happens next:** both of you see **Paid** on the card. Pressing **Mark as paid** sends no message, so tell your friend in the chat.

**To undo it:** press **Not paid yet**. That changes only the card. It does not bring money back.

### Mark a share as paid, or not paid yet

Look in your own bank first. Unless your friend paid with **Pay from my wallet**, the card says **Paid** because somebody pressed it, not because Taskiem saw the money.

**On the web**

1. Open the chat and find the card.
2. Press **Mark as paid**, or **Not paid yet** if the money did not come.

**On the phone**

1. Open the chat and find the card.
2. Tap **Mark as paid**, or **Not paid yet**.

**What happens next:** the card changes for both of you. It says who marked it, such as "Marked paid by you" or "Marked paid by Bayo". In a group it gives no name: it says "Marked paid by you" to the one who pressed it, and "Marked paid by someone else" to everybody else. Nobody gets a notification.

**To undo it:** press the other button on the same card.

## Every setting

There are no settings on the card itself.

### The account your friends pay to

- **What it does:** fills in **Pay to** for you each time.
- **Choices:** one bank account of your own.
- **Starts as:** empty.
- **When you change it:** new cards use the new account. Cards you sent before keep the old one.
- **Who can change it:** you alone.
- **Where:** web, on **You**, **Settings**, **Your bank account**. Phone, **Settings** on **You**, **Your bank account**. See Your bank account (`you/your-bank-account`).

## Messages it sends

The card is a message like any other, so the person gets the usual notification for that chat, unless they muted it. Marking a card paid or not paid sends no notification. Taskiem sends no reminders about a share.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "At least ₦1", or on the phone "Write how much their share is, at least ₦1." | The amount is empty or too small. | Type how much they owe you. |
| "Write what it is for." on the phone | The box is empty. | Say what the money is for. |
| **Send to** cannot be pressed on the web | Something is missing. | Fill in the amount, what it is for, and all three account boxes. |
| "Ten digits", or "Write the bank, the 10-digit account number and the name on the account." | The account is not complete. | Type all ten digits, the bank and the name. |
| The card says **Paid**, but no money came | Either of you can press **Mark as paid**. Taskiem does not check. | See on the card who marked it. Look in your bank. Press **Not paid yet**, and ask your friend for the bank's receipt. |
| You sent the wrong amount or account | A card cannot be edited. | Delete it for everyone within 24 hours and send a new one. Tell your friend not to use the old one. |
| You sent money to the wrong account | The bank moved it, not Taskiem. | Call your bank at once. Taskiem cannot bring it back. |
| "Be careful with requests to send money to an account…" under a card | You have not added this person to your contacts. | Call them before you pay. |

### How long and how many

| Limit | How many |
| --- | --- |
| The smallest share | ₦1 |
| Letters in **What for** | 120 |
| Time to delete a card for everyone | 24 hours |

## What it does not do

- It does not take money from your friend, and cannot force them to pay.
- It does not check the account, or that the money came.
- It does not add up a bill and share it between people. You type each person's part yourself.
- It does not remind your friend.
- It does not take part of the money: mark it as paid only when all of it came.
- It cannot be forwarded to another chat.
- It does not go into your business's records.

## Questions people ask

**Where does the money go?** When your friend pays by bank app, it goes to the account on the card. If your friend uses **Pay from my wallet**, see that page.

**Can I ask five friends at once?** Send a card to each one in their own chat, with their own amount.

**My friend refuses to pay. Can Taskiem help?** Taskiem cannot collect it for you. It is between the two of you.

**Can I send it to a customer?** Better not. A customer's payment to your business needs an invoice or an order, so that it is in your records.

**Somebody I do not know sent me a share. What do I do?** Do not pay. Block and report them.

## Related

- Pay from my wallet (`you/pay-from-my-wallet`): pay a share without your bank app.
- Your bank account (`you/your-bank-account`): save the account your friends pay to.
- Send money (`you/send-money`): send money to somebody without a card.
- Order together (`you/order-together`): share an order before you pay for it.
- Chat with a person (`people/chat-with-a-person`): delete a card, and the warnings you may see.
- Block and report (`people/block-and-report`): when somebody asks for money you do not owe.
