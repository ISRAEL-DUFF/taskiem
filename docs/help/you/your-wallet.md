---
id: you/your-wallet
title: Your own Taskiem wallet
area: you
also_called: [personal wallet, my wallet, open a wallet, create wallet, my account number, how much do I have, wallet balance, add money, fund my wallet, top up, wallet statement, BVN, hide my balance, transaction history, wallet on hold, "Open your Taskiem wallet first.", "A BVN is 11 digits", "Your account number is on its way"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [a Taskiem account with a phone number]
on: [web, phone, chat]
sources: [web/src/pages/Wallet.tsx, web/src/pages/You.tsx, web/src/pages/Movements.tsx, web/src/pages/Transactions.tsx, web/src/lib/transactions.ts, web/src/lib/youMoney.ts, mobile/lib/chat/you_wallet.dart, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/saved_accounts.dart, mobile/lib/chat/transactions_page.dart, mobile/lib/app/you_money.dart, mobile/lib/screens/you.dart, mobile/lib/screens/you_account.dart, api/you_wallet.go, api/you_chat.go, api/you_money_push.go, api/money_space.go, api/money_statement.go, api/money_reports.go, api/personal.go, engine/lang/messages/en.json]
verified: 081b02417
---

# Your own Taskiem wallet

## What it is

Your own wallet on Taskiem, with a bank account number in your name. Anybody can send money to it from any bank. From it you can send money, buy airtime, data, light and TV, and withdraw to your bank.

It is on **You**, your own side of Taskiem. It is not a business's wallet, and no business you work in can see it. An owner's business has its own wallet, on Your Taskiem wallet (`money/your-wallet`).

## When to use it

- You want an account number to be paid into.
- You want to send money or buy airtime from Taskiem.
- You want to know how much you have, or what came in and went out.
- Somebody asks you for a statement.

## Words you will see

- **Your balance** (web) or **Available balance** (phone): what you can spend now.
- **BVN**: your Bank Verification Number, 11 digits. Dial *565*0# to see yours.
- **Add money**: the account number to transfer to.
- **Latest movements** (web) or **Recent transactions** (phone): the last eight.
- **Its limits** or **Wallet limits**: the most your wallet can move.
- **On hold**: Taskiem has stopped money going out of your wallet.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Then press **Wallet** in the menu. On a small screen it is in the row at the top.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Then tap **Wallet** at the bottom.
- **Chat:** on **You**, open **Chats**, then **Taskiem**. Type `balance` or `my account number`.

## Who can use it

Anybody with a Taskiem account, for themselves. You need no business and no role. To open a wallet you need a phone number and a name on your account, an email and your own BVN.

Wallets may not be on yet for everybody. If so, the web says "Taskiem wallets are not available here yet." and the phone says "Taskiem cannot open wallets here yet."

The chat words work in your Taskiem chat on **You** only, not on WhatsApp or Telegram.

## How to

### Open your wallet

**On the web**

1. On **You**, press **Wallet**.
2. Type **Your email**, such as tolu@example.com, and **Your BVN**.
3. Press **Open my wallet**.

**On the phone**

1. On **You**, tap **Wallet**, then **Open my wallet**.
2. Type **Your email** and **Your BVN**.
3. Tap **Open my wallet**.

**In chat**

You cannot open it in chat. Never type your BVN in a chat.

**What happens next:** your email and BVN go to the bank once, to open the account in your name. Taskiem does not keep the BVN. Then your balance and account number show. The bank can write to you at that email. If the number has not come yet, see "Finish opening your wallet" on this page.

**To undo it:** there is no button that closes only the wallet. Deleting your account closes it (`you/delete-your-account`).

### Finish opening your wallet

Do this when your wallet is open but the bank has not given its account number yet.

**On the web**

1. On **You**, press **Wallet**. It says "Your account number is not ready yet".
2. Press **Finish**.

**On the phone**

1. On **You**, tap **Wallet**. It says "Your account number is on its way".
2. Tap **Finish**.

**In chat**

You cannot do this in chat.

**What happens next:** the bank is asked again. Your email and BVN are not asked again. Until the number comes, nobody can pay into the wallet and you cannot send or withdraw. Taskiem does not say how long the bank takes. If **Finish** still brings no number, on **You**, open **Settings**, then **Help**, then **Ask a person at Taskiem**.

**To undo it:** nothing to undo.

### See your balance

**On the web**

1. On **You**, press **Wallet**. The balance is at the top.

**On the phone**

1. On **You**, tap **Wallet**. Pull the page down to read it again.

**In chat**

1. Type `balance`. Taskiem answers, for example: "Your Taskiem wallet holds ₦45,300 now."

**What happens next:** nothing changes, and nobody is told.

**To undo it:** nothing to undo.

### Hide your balance

**On the web**

You cannot hide it on the web.

**On the phone**

1. On **You**, tap **Wallet**.
2. Tap the eye beside **Available balance**.

**In chat**

You cannot hide it in chat. It shows only when you ask for it.

**What happens next:** the amount is covered on this phone. It stays covered after you close the app and open it again.

**To undo it:** tap the eye again.

### Add money, or give someone your account number

**On the web**

1. On **You**, press **Wallet**, then **Add money**.
2. Press **Copy the number**, or **Share** to give the bank, the number and your name together.
3. In a bank app, send the money to that number. Check that the name is yours.

**On the phone**

1. On **You**, tap **Wallet**, then **Add money**.
2. Tap **Copy**, or **Share details**.
3. In a bank app, send the money to that number. Check that the name is yours.

**In chat**

1. Type `add money`, or `my account number`. Taskiem answers with the number, the bank and your name.

**What happens next:** the money shows in your wallet when the bank delivers it. The phone says a minute or two. You get a notification. If it takes longer, see "Somebody sent money and it is not in my wallet" on this page.

**To undo it:** a transfer cannot be called back. To take the money out, withdraw it to your bank (`you/withdraw`).

### See what came in and went out

**On the web**

1. On **You**, press **Wallet**. Look under **Latest movements**.
2. Press **See all** for the rest. Choose the days, search, or show only **Money in** or **Money out**.
3. Press a line, such as **GTBank ••6789** for a withdrawal, to see when it was, its fee and its reference. For money that came in, press **Show who paid** to see the whole name and account number.

**On the phone**

1. On **You**, tap **Wallet**. Look under **Recent transactions**.
2. Tap **See all** for the rest. Search, or tap **Filter** to choose days and more.
3. Tap a line to open it. **Show** beside **From** gives the whole name and account number. **Share receipt** here sends it as words, with no link. For a receipt with a link, open the payment itself: see Send money (`you/send-money`).

**In chat**

Chat does not list them. Type `balance` for the total.

**What happens next:** nothing changes. The sender is not told that you looked.

**To undo it:** nothing to undo.

### Get a statement

The statement has your name, bank and account number, every movement between two days, and the total in, out and fees. It does not show an opening or closing balance. The PDF says who money came in from, where the bank said, and where each payment went. The CSV does not.

**On the web**

1. On **You**, press **Wallet** and go down to **Statement**.
2. Choose **From** and **To**, at most 400 days.
3. Press **PDF statement** or **CSV spreadsheet**.

**On the phone**

1. On **You**, tap **Wallet**, then **Statement** under **Your wallet**.
2. Choose the **Period**. For days of your own, tap **See all** beside **Recent transactions**, choose them in **Filter**, then tap the download sign at the top.
3. Choose **PDF statement** or **CSV spreadsheet**.
4. Tap **Share the statement** or **Share the CSV**, and choose where to send it.

**In chat**

You cannot get a statement in chat.

**What happens next:** you have the file. Taskiem sends it to nobody.

**To undo it:** nothing to undo. Delete the file if you do not need it.

## Every setting

There is one choice on this page. Your own daily limit is on Your daily limit (`you/daily-limit`), and the notification is on Notifications (`you/your-notifications`).

### Hide the balance

- **What it does:** covers the amount on the phone's **Wallet**.
- **Choices:** shown or hidden.
- **Starts as:** shown.
- **When you change it:** it changes at once, on this phone, and stays so until you tap the eye again.
- **Who can change it:** you.
- **Where:** phone only, the eye beside **Available balance**.

## Messages it sends

When money comes in, you get a notification called **Money in**, such as "₦20,000 came in from Chidi Okeke". If the bank gave no name, it says "came in to your wallet". Tapping it opens **Wallet**.

It goes to phones and browsers where you allowed Taskiem's notifications. There is no SMS. You can turn it off with **Money coming in** in **Settings** on **You**.

The person who sent the money is told nothing by Taskiem.

## If something goes wrong

### Your wallet will not open

| What it says | What to do |
| --- | --- |
| "Add your phone number first: a wallet needs a phone that is yours." | On **You**, open **Settings** and add your phone. |
| "Your account has no name yet, and your wallet is opened in it. Ask Taskiem in Help, under Settings, to add it." | Your account has no name. You cannot add one yourself. On **You**, open **Settings**, then **Help**, then **Ask a person at Taskiem**, and give your full name as on your BVN. Never send the BVN itself. |
| "Type your email, such as tolu@example.com.", "Give your email, like ada@example.com." or "Give your email and your 11-digit BVN." | Type the whole email, with the @, and the BVN. |
| "Your BVN is 11 digits." or "A BVN is 11 digits: dial *565*0# to see yours." | Dial *565*0# and type all 11 digits. |
| "The bank did not open your wallet: the name on your BVN is not the name on your Taskiem account. ..." | Use your own BVN. You cannot change your name yourself. If it is wrong, on **You**, open **Settings**, then **Help**, then **Ask a person at Taskiem**, and give your full name as on your BVN. Never send the BVN itself. |
| "The bank did not open your wallet: it could not check that BVN. Look at it again (dial *565*0# to see yours)." | Check the digits and try again. |
| "The bank did not open your wallet: it did not take that email. Check it and try again." | Correct the email, or use another one. |
| "The bank did not open your wallet: it did not take your phone number. Check it in Settings on You and try again." | Your number is on **You**, in **Settings**. **Change number** is there. |
| "The bank did not open your wallet. Check your email and BVN and try again; if it happens again, write to Taskiem's support." | Do as it says. |
| "The bank did not answer whether it opened your wallet; asking again is safe." or "The bank did not answer with your account number just now; asking again is safe." | Wait a minute and press the button again. You will not get two wallets. |
| "Too many tries to open your wallet: try again in an hour, or tomorrow." | You can try 5 times an hour and 10 times a day. |
| "Your Taskiem wallet is open already." | Open **Wallet** again. It is there. |

If Taskiem asks you to prove it's you, you are on a new phone or browser. See Proving it's you on a new device (`settings/proving-its-you`).

### The balance does not show

The web says "The bank did not say what your wallet holds just now. Try again in a minute." The phone says **Not read**. Your money is still there. Only the reading failed.

### Somebody sent money and it is not in my wallet

1. Check the account number they used against yours.
2. Look at **See all**, not only the balance. You may have spent since.
3. If it is not there, ask them for the transfer's receipt and to ask their bank. Taskiem shows only what the bank has told it.
4. If the bank says it was delivered, on **You**, open **Settings**, then **Help**, then **Ask a person at Taskiem**.

### My wallet is on hold, or closed

**On hold:** the web says "Your wallet is on hold: nothing can be sent, withdrawn or bought from it for now. Money can still come in. Write to Taskiem's support to know why." You see the balance, but not the movements or the statement.

**Closed:** the web says "Your wallet is closed: nothing can be sent, withdrawn or bought from it. Write to Taskiem's support about the money in it."

The chat says the same when you type `balance`. You cannot change either yourself. Write to a person at Taskiem: on **You**, open **Settings**, go to **Help**, then **Ask a person at Taskiem**.

### Payments out are paused

- "Taskiem has paused payments out for everyone for now. Money still comes in, and nothing in the wallet is lost." Wait and try later.
- "Taskiem has paused payments out of this wallet. Money still comes in. Write to Taskiem's support to know why." Write to them.

The phone says **Payments out are paused**.

### Other words

| What it says | What to do |
| --- | --- |
| "Open your Taskiem wallet first." | You have no wallet yet. Open it. |
| "Your wallet's account number is not ready yet: open Wallet, on You, and press Finish." | Open **Wallet** and press **Finish**. |
| "a period is at most 400 days" | Choose days closer together, or take two statements. |

## What it does not do

- It does not take a BVN that is not yours.
- It does not show the balance of your bank account.
- It does not take money from a card. Add money by bank transfer.
- It does not let you choose the account number.
- It does not say anything about interest: this page does not know of any on the money in your wallet.
- It does not let you raise the wallet's own limits: there is no button for it, and this page does not know whether Taskiem can raise them for you. A new wallet moves up to ₦50,000 a payment and ₦50,000 a day. **Its limits** shows yours.

## Questions people ask

**Do I need a business to have a wallet?** No. It is your own.

**Can my employer see my wallet?** No. It is on **You**, and no business sees it.

**Is my money lost when the wallet is on hold?** The page shows your balance and says money can still come in. Taskiem's support tells you why it is held.

**Does the ₦50,000 a day count money coming in?** No. It counts what leaves: sending, bills and withdrawals. For payments to another Taskiem wallet, see Send money (`you/send-money`).

**Is it the same wallet as my shop's?** No. Each has its own account number and its own money.

## Related

- Send money from your wallet (`you/send-money`): to a person, a bank account or a bill.
- Withdraw to your bank (`you/withdraw`): taking money out.
- Your bank account (`you/your-bank-account`): where withdrawals go.
- Your daily limit (`you/daily-limit`): a limit you set yourself.
- Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): what confirms a payment.
- Talk to a person at Taskiem (`you/talk-to-a-person`): when you are stuck.
- Your Taskiem wallet (`money/your-wallet`): a business's wallet.
