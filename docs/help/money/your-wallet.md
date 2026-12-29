---
id: money/your-wallet
title: Your Taskiem wallet
area: money
also_called: [wallet balance, business wallet, how much is in my wallet, account balance, add money, fund my wallet, top up wallet, my account number, wallet statement, bank statement from Taskiem, hide balance, ledger balance]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner]
needs: [a Taskiem wallet that is open]
on: [web, phone, chat]
sources: [engine/matching/recognise.go, web/src/pages/Wallet.tsx, web/src/pages/Transactions.tsx, web/src/pages/Payments.tsx, web/src/pages/BillBuy.tsx, web/src/lib/transactions.ts, web/src/lib/money.ts, web/src/lib/receiveMoney.ts, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/transactions_page.dart, mobile/lib/main.dart, api/receive_money.go, api/money_statement.go, api/money_reports.go, engine/access/access.go, engine/lang/messages/en.json]
verified: 56015c99e
---

# Your Taskiem wallet

## What it is

Your business's Taskiem wallet holds the money customers paid into its account number. This page shows what is in it, how to add money, and how to get a statement. It is also where you start when you want to send money, buy airtime, pay a bill or withdraw.

It is the business's money. Your own personal wallet is separate, on the **You** side (`you/your-wallet`).

## When to use it

- You want to know how much is in the wallet now.
- You want to put money in, so that you can pay people or bills from it.
- A customer asks for your account number.
- You want to see what came in and went out.
- Somebody asks for a statement.

## Words you will see

- **Balance** or **Available balance**: what you can spend or withdraw now.
- **Ledger**: everything in the wallet, with money that is still on its way in or out. The phone shows it only when it is not the same as what is available.
- **Updated**: the time the phone last read the balance.
- **Account number**, **Bank**, **Name**: what someone needs to pay into the wallet.
- **Add money**: the account number to transfer to.
- **Latest movements** (web) or **Recent transactions** (phone): the last eight.
- **Practice**: on the web, a wallet for trying Taskiem out, with no real money in it. A real one says **Live**.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Wallet** at the top.
- **Phone:** tap the **Wallet** tab.
- **Chat:** type `balance` for what it holds, `my account number` for the number, or `open wallet` for a link to the page.

## Who can use it

**To see the balance, the account number, the movements and the statement:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. So a cashier can see how much the business has in its wallet.

**To send money or buy from it:** an owner, and anyone in a role an owner has allowed to pay people. On the phone **Send** and **Bills** are grey for everyone else. On the web the buttons show, but the page then says "requires money.pay" and nothing can be paid.

**To withdraw:** see Withdraw to your bank (`money/withdraw`).

The wallet must be open first. Only an owner opens it. If it is not open, the web says **No Taskiem wallet yet** and the phone says **Open a Taskiem wallet** to an owner and **No wallet yet** to others. The Taskiem wallet may not be on yet for every business.

## How to

### See how much is in the wallet

**On the web**

1. In the menu, under Money, choose **Money**, then **Wallet**.
2. The balance is at the top.

**On the phone**

1. Tap the **Wallet** tab. The balance is on the green card.
2. Pull the page down to read it again.

**In chat**

1. Type `balance`. `wallet balance` and `my wallet` also work.
2. Taskiem answers, for example: "Your Taskiem wallet holds ₦125,340.50 now."

**What happens next:** nothing changes. Nobody is told you looked.

**To undo it:** nothing to undo.

### Hide the balance on your phone

Use this when people can see your screen.

**On the web**

There is no way to hide it on the web.

**On the phone**

1. Tap the **Wallet** tab.
2. Tap the eye beside **Available balance**.

**In chat**

You cannot hide it in chat. The balance shows only when someone types `balance`.

**What happens next:** the amount is covered on this phone, and stays covered when you open the app again. Other phones, the web and other staff still see it.

**To undo it:** tap the eye again.

### Add money

You add money by sending a transfer to the wallet's own account number, from any bank.

**On the web**

1. In the menu, under Money, choose **Money**, then **Wallet**.
2. Press **Add money**.
3. Press **Copy the number**. **Share** sends or copies the name, the bank and the number together.
4. In your bank app, send the money to that number. Check that the name is your business's name.

**On the phone**

1. Tap the **Wallet** tab, then **Add money**.
2. Tap **Copy**, or **Share details** to send the bank, the number and the name to someone.
3. In your bank app, send the money to that number. Check that the name is your business's name.

**In chat**

1. Type `my account number`.
2. Send a transfer to the number Taskiem gives you.

**What happens next:** the money shows in the wallet when the bank delivers it, usually in a minute or two. The bank can keep a fee from it. When it comes from the account you withdraw to, and the bank sends that account's number, Taskiem marks it by itself as from your own account. Otherwise it waits in **To match** and counts as income. Mark it **Not for an invoice**, then **Owner's money** or **From our own account**, so your figures stay right.

**To undo it:** a transfer cannot be called back in Taskiem. Withdraw the money to your bank instead.

### Send money, or buy airtime and pay bills

Money that has been sent cannot be called back in Taskiem.

**On the web**

1. In the menu, under Money, choose **Money**, then **Wallet**.
2. To pay people, press **Send**. The **Pay people** page opens, with **Pay someone** (a person you saved), **Pay an account number** and **Pay several people**.
3. To buy, press **Airtime and bills**, then choose **Airtime**, **Data**, **Electricity** or **TV**.

**On the phone**

1. Tap the **Wallet** tab.
2. To pay people, tap **Send**. Then choose **Bank account**, **Saved person** or **Several people**. If only one of these is open to you, it opens at once.
3. To buy airtime, data, electricity or TV, tap **Bills**.

**In chat**

1. To pay someone you saved, type for example `send 45k to @chidi`. The name after @ must be a saved one.
2. To buy, type for example `buy 1000 mtn airtime for 08031234567`. Taskiem shows **Ready to buy** with **Check and pay**.

**What happens next:** you check the payment and confirm it is you before any money leaves. The steps after this are on Pay someone (`paying/pay-someone`), Pay several people (`paying/pay-several-people`) and Airtime, data, electricity and TV (`paying/airtime-data-electricity-tv`).

**To undo it:** you can leave before you confirm, and nothing is paid. After that, ask the person to send the money back.

### See what came in and went out

**On the web**

1. In the menu, under Money, choose **Money**, then **Wallet**.
2. Look under **Latest movements**. This list has all the business's money, cash sales and bank statements too, not only the wallet's.
3. To see only the wallet, press **See all**. Under **Where**, choose **Taskiem wallet**.
4. Press a line to see its fee, its reference and what it paid for.

**On the phone**

1. Tap the **Wallet** tab. **Recent transactions** shows the wallet's own money only.
2. Tap **See all** for the rest, or tap a line to open it.

**In chat**

Chat does not list the wallet's movements. Type `balance` for the total.

**What happens next:** nothing changes. A line can say **Pending** until the bank confirms it.

**To undo it:** nothing to undo.

### Get a statement of the wallet

A statement lists the money that moved between two days, with the total in, the total out and the fees. It does not show the balance at the start or the end, or who paid you.

**On the web**

The **Statement** box on the **Wallet** page has all the business's money in it, cash sales too. For the wallet alone:

1. In the menu, under Money, choose **Transactions**.
2. Choose the period: **This month**, **Last month** or **Choose dates**.
3. Under **Where**, choose **Taskiem wallet**.
4. At the bottom, under **Download**, press **PDF statement** to send or print it, or **CSV spreadsheet** for a spreadsheet.

For all the business's money, open **Wallet**, choose **From** and **To** under **Statement**, and press **PDF statement** or **CSV spreadsheet**.

**On the phone**

1. Tap the **Wallet** tab.
2. Under **Your wallet**, tap **Statement**. It is for the Taskiem wallet only.
3. Choose the **Period**: **Today**, **This week**, **This month** or **Last month**. For other days, tap **See all** beside **Recent transactions**, choose the dates there, and export from that page.
4. Choose **PDF statement** or **CSV spreadsheet**.
5. Tap **Share the statement** or **Share the CSV**, and choose where to send it.

**In chat**

You cannot get a statement in chat. Use the web or the phone.

**What happens next:** the web saves the file on your computer. The phone opens its share sheet. Taskiem sends it to nobody.

**To undo it:** nothing to undo. Delete the file if you do not need it.

## Every setting

There is one choice on this page. The others are on Withdraw to your bank (`money/withdraw`).

### Hide the balance

- **What it does:** covers the amount on the phone's **Wallet** page.
- **Choices:** shown or hidden.
- **Starts as:** shown.
- **When you change it:** it changes at once, on this phone only, for every business you open on it.
- **Who can change it:** anyone who can see the balance.
- **Where:** phone only, the eye beside **Available balance**.

## Messages it sends

This page sends no message. When money comes into the wallet and is not matched by itself, owners, admins, shift managers and operators get a card in their chat with Taskiem. If you get Taskiem's message with the day's money, it also says what the wallet holds. That message is turned on or off in Money settings (`money/money-settings`).

## If something goes wrong

### The balance does not show

- **Web:** "Not available just now." The wallet company did not answer. Open the page again in a few minutes.
- **Phone:** **Not read**, with "The balance could not be read just now. Pull down to try again."
- **Chat:** "We could not get your balance just now. Please try again in a few minutes."

Your money is still there. Only the reading failed.

### The balance is less than the money I received

- The bank kept a fee. Open the payment under **Transactions** to see it.
- The money came another way: cash, a POS terminal, or straight to your bank account. Only money paid into the wallet's own numbers is in the wallet.
- It was sent to your bank automatically. Look at **Automatic transfers** on the phone, or **Send money to your bank automatically** under **Payments** on the web.
- Somebody paid a person or a bill, or withdrew. Look under **Transactions** at **Money out**.

### What you may be told

| What it says | What to do |
| --- | --- |
| "requires money.pay" | You may not pay people. Ask an owner. |
| "Sending money is not set up for you. Ask an owner." | The same, on the phone. |
| "requires invoice.read" | You may not see the business's money. Ask an owner. |
| "Your account number is on its way." or **Not ready yet** | The bank has not given the number. An owner asks again on the web, under Settings, **Payments**. |
| "A period is at most 400 days." | Choose days closer together, or take two statements. |
| "more than 2000 transactions for one statement; choose a shorter period or download the CSV" | A PDF holds 2,000. Choose fewer days, or the CSV. |
| "I can't see the balance of your bank account. Once you receive money with Taskiem, I can tell you that balance" | The business has no wallet yet. Taskiem cannot read your own bank's balance. |
| "You cannot record money in" and the business's name | You may not see the business's money. Ask an owner. |

## What it does not do

- It does not show the balance of your own bank account, your cash, or an account with a payment company.
- It does not pay interest and does not lend.
- It does not let you take cash out. Withdraw to your bank first.
- Its statement is Taskiem's list of transactions. It is not a letter from a bank, and it has no opening or closing balance.
- It cannot hide the balance from a cashier.
- On the web it cannot hide the balance from your screen.

## Questions people ask

**Can my cashier see my wallet balance?** Yes. A cashier can see it on the web, on the phone and in chat. They cannot withdraw it, and cannot send it unless an owner has let their role pay people.

**Why does my web statement show cash sales?** The **Statement** box on the web's **Wallet** page covers all the business's money. For the wallet alone use **Transactions**, with **Taskiem wallet** under **Where**, or use the phone.

**How do I put money into my wallet from my GTBank?** Send a transfer from your GTBank app to the wallet's account number. Press **Add money** to see it.

**Can I add money with my card?** No. Only by bank transfer.

**Is there a limit on what the wallet can hold?** Taskiem does not show one. If a transfer into it fails, ask your bank why.

**What is the difference between Available and Ledger?** Available is what you can use now. Ledger also has money that is not finished moving.

**Can I use this balance to pay my personal bills?** It is the business's money. To use it yourself, withdraw it to your bank, after an owner approves.

## Related

- Open a Taskiem wallet to be paid into (`money/receive-money`): opening it, and the account number.
- Withdraw to your bank (`money/withdraw`): taking money out, and automatic transfers.
- Transactions (`money/transactions`): every payment in and out, searching, and downloads.
- Money that is not for an invoice (`money/money-not-for-an-invoice`): marking your own money.
- Pay someone (`paying/pay-someone`): sending money.
- What staff may pay (`paying/what-staff-may-pay`): letting staff pay, and their limits.
