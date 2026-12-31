---
id: money/receive-money
title: Open a Taskiem wallet to be paid into
area: money
also_called: [receive money with Taskiem, open a wallet, turn on payments, get an account number, business account number, virtual account, my account number, BVN for wallet, KYC, collect transfers, connect Paystack, payments settings]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor, viewer]
who_can_change: [owner]
needs: [the Taskiem wallet turned on for customers]
on: [web, phone, chat]
sources: [web/src/pages/ReceiveMoney.tsx, web/src/pages/Wallet.tsx, web/src/pages/Money.tsx, web/src/pages/Start.tsx, web/src/pages/Connections.tsx, web/src/pages/Saved.tsx, web/src/App.tsx, web/src/lib/receiveMoney.ts, mobile/lib/chat/wallet_page.dart, mobile/lib/chat/saved_accounts.dart, mobile/lib/main.dart, api/receive_money.go, api/saved_check.go, api/chat_money_in_card.go, engine/access/access.go, engine/billing/service.go, engine/invoicing/issue.go, engine/schools/accounts.go, engine/lang/messages/en.json, connectors/iswallet/manifest.yaml]
verified: 498722b4b
---

# Open a Taskiem wallet to be paid into

## What it is

A Taskiem wallet gives your business a bank account number of its own. Customers pay into it by bank transfer from any bank. Taskiem sees each payment, so it can show it under Money and use it to mark invoices paid.

You do not need an account with a payment company such as Paystack. You give your business email and the director's BVN once. The money stays in the wallet until you spend it or withdraw it to your own bank.

## When to use it

- You want customers to pay by transfer, and you want Taskiem to see the money by itself.
- You send invoices and want them marked paid when the money comes.
- You have no account with a payment company, or do not want one.
- You want to pay people, airtime and bills from Taskiem.
- You already have a wallet and need its account number to give to someone.

## Words you will see

- **Receive money with Taskiem**: opening the wallet, on the web. The phone calls it **Open a Taskiem wallet**.
- **Your account number**: the wallet's own number. Anyone can pay into it at any time.
- **BVN**: Bank Verification Number, 11 digits. Your bank can tell you yours.
- **The partner bank**: the bank that holds the money and gives you the account number, such as Wema Bank.
- **Held**: how the partner bank keeps your money. **Held with others, counted as yours** goes with **Only my own money**. **In your own account** goes with **Other people's money too**.
- **Live** or **Practice**: **Live** is real money. **Practice** is for trying Taskiem out, with no real money.
- **To match**: money that came in and is not yet counted on an invoice or an order.

## Where to find it

- **Web:** in the menu, under Settings, choose **Payments**. Or, under Money, choose **Money**, then **Wallet**, then **Turn it on**. **Get started** also has **Turn it on** while you have no way to be paid.
- **Phone:** tap the **Wallet** tab, then **Open a wallet**.
- **Chat:** type `my account number` to see the number. You cannot open a wallet in chat.

## Who can use it

**To open the wallet:** only an owner.

**To see the account number and the balance:** an owner, an admin, a shift manager, an operator, a cashier, an auditor and a viewer. So your cashier can give the number to a customer.

**What others see:** before the wallet is open, staff see "Only an owner can turn this on." under Payments on the web. On the phone they see **No wallet yet** and "Ask an owner to open the business's Taskiem wallet or connect a payments account."

**To connect a payment company instead:** an owner or an admin, on the web.

The Taskiem wallet may not be on yet for every business. Your own personal wallet is a different thing, for you and not for the business. It is on the **You** side (`you/your-wallet`).

## How to

### Open the wallet

Have two things ready: your business email, and the BVN of a director of the business. Check your business's name in Taskiem first: it becomes the name on the account, up to 31 letters.

Opening the wallet cannot be undone in Taskiem. There is no button to close it.

**On the web**

1. In the menu, under Settings, choose **Payments**.
2. Under **Whose money will it hold?**, choose one:
   - **Only my own money**: for a shop, a trader or any business selling its own things.
   - **Other people's money too, such as school fees**: for a school, or anyone who keeps money for other people.

   You choose this once. To change it later you must ask a person at Taskiem: open **Help** in the web menu or in the app's Settings, or type `talk to a person` in your chat with Taskiem.
3. Type **Your business email**.
4. Type **The director's BVN**, 11 digits.
5. Press **Turn it on**.

**On the phone**

1. Tap the **Wallet** tab.
2. Tap **Open a wallet**.
3. Type **Your business email** and **The director's BVN**.
4. Tap **Open my wallet**.

The phone does not ask whose money the wallet will hold. A business is given **Only my own money**. A business with Schools turned on is given **Other people's money too**. If you want the other one, open the wallet on the web.

**In chat**

You cannot open a wallet in chat. Type `my account number` and Taskiem sends you a link to the page on the web.

**What happens next:** your account number shows at once, with its bank and name. The web says "You can receive money now: share your account number below." The phone says "Your Taskiem wallet is open".

Your invoices now use the wallet, unless they already use a payment company that works. A customer who opens an invoice, also one you sent before, can get an account number made for that invoice. If your invoices showed your own bank account before, customers no longer see it there. In a school, students' account numbers are also made on the wallet, unless the school already uses another company for them.

No message is sent to your customers or your staff.

**To undo it:** you cannot. You can stop giving out the number, and withdraw what is in the wallet. To be paid on invoices another way, change it in invoice settings.

### Give someone your account number

**On the web**

1. In the menu, under Settings, choose **Payments**. Or, under Money, choose **Money**. The number is in **Your account number**.
2. Press **Copy** and paste it where you want.

To send the bank and the name with it, choose **Money**, then **Wallet**, then **Add money**, then **Share**. A computer that cannot share copies all three instead and says "Your account details are copied."

**On the phone**

1. Tap the **Wallet** tab. The number is on the green card, with its bank and name.
2. Tap **Copy** for the number alone, or the share sign beside it to send the bank, the number and the name.

**In chat**

1. Type `my account number`. `account number` and `pay me` also work.
2. Taskiem answers with the account number, the bank and the account name. Copy it to your customer.

**What happens next:** the customer sends a transfer from any bank app. When it comes in, it shows under Transactions and waits in **To match**, because Taskiem does not know which invoice it is for. Staff who may match money also get a card about it in their chat with Taskiem. Their name shows only when the bank sends it. Ask them to write what it is for in the transfer's note.

For an invoice, send the invoice itself. The customer gets a number made for it, and the money is counted on it by itself.

**To undo it:** nothing to undo. Knowing the number lets a person pay in. It does not let them take money out.

### Ask for the account number again

Use this when the wallet is open but the number says **Not ready yet**. Your email and BVN are not asked again.

**On the web**

1. In the menu, under Settings, choose **Payments**. If the bank gave a reason, it shows under **Not ready yet**.
2. Press **Ask for the number again**. Only an owner sees the button.

**On the phone**

There is no button for this. The card says "Your account number is on its way." or gives the bank's reason. Do it on the web.

**In chat**

You cannot do this in chat. `my account number` answers "Your account number is not ready yet." with a link to the page.

**What happens next:** the number shows, or the reason why the bank did not give it.

**To undo it:** nothing to undo. Asking again never opens a second wallet.

### Use a payment company you already have instead

If you have an account with a company such as Paystack, Flutterwave or Moniepoint, you can be paid through it and need no Taskiem wallet. You can also have both.

**On the web**

1. In the menu, under Build, choose **Connections**. **Get started** may also offer **Connect**.
2. Press **New connection**.
3. Under **Service**, choose the company.
4. Type what it asks for. The page says where in that company's own website to find each thing.
5. Press **Check and save**.

**On the phone**

1. Tap the **Wallet** tab.
2. Tap **I have an account**. It says **Connect an account** when the Taskiem wallet is not on for you. Taskiem's website opens. Sign in there and follow the web steps.

**In chat**

You cannot do this in chat. Use the web.

**What happens next:** money that comes to that company shows in Taskiem.

**To undo it:** on **Connections**, press **Disconnect** beside it. Your account with that company stays.

## Every setting

### Whose money will it hold?

- **What it does:** tells the partner bank how to keep your money.
- **Choices:** **Only my own money**: it is kept with the partner bank's other money and counted as yours. **Other people's money too, such as school fees**: it is kept in an account of your own at the partner bank. Each payment shows in your balance at once, and the money itself reaches that account within minutes.
- **Starts as:** **Only my own money**. With Schools turned on, **Other people's money too**.
- **When you change it:** you can change it freely until you press **Turn it on**. After that you cannot. Ask a person at Taskiem under **Help**.
- **Who can change it:** an owner.
- **Where:** web only, in **Payments**, before the wallet is open. The phone does not ask and uses what it starts as. Afterwards the web shows the choice beside **Held**.

### Your business email

- **What it does:** the partner bank needs it to open the account.
- **Choices:** any email with an @ in it. Use one the business reads.
- **Starts as:** empty.
- **When you change it:** it is asked only once. No page changes it later.
- **Who can change it:** an owner.
- **Where:** web and phone, when you open the wallet.

### The director's BVN

- **What it does:** tells the partner bank who is behind the business.
- **Choices:** 11 digits, of a director of the business.
- **Starts as:** empty.
- **When you change it:** it is sent to the partner bank once. Taskiem does not keep it, and it is not asked again.
- **Who can change it:** an owner.
- **Where:** web and phone, when you open the wallet. Type it only on that form. Never send a BVN in a chat message.

## Messages it sends

- Opening the wallet sends no message to anyone.
- When a payment comes in and is not matched by itself, owners, admins, shift managers and operators get a card in their chat with Taskiem, on the web and in the app. A payment that matched by itself shows a card only from an amount you set in the Money settings, ₦50,000 to start with.
- The person who paid gets no message for paying into your account number. When the money is counted on an invoice, they get its receipt.

## If something goes wrong

### I can't find where to open the wallet

- You are not an owner. Ask one.
- "Receiving money with Taskiem is not available on this Taskiem yet.": the wallet is not on for you yet, and nothing you do on this page turns it on. Ask a person at Taskiem under **Help**, or connect a payment company.
- "The" and your plan's name "plan does not include receiving money with Taskiem": choose **See plans**.
- "You do not have access to this. An owner can give it to you, under Team.": your role cannot see the business's money. Ask an owner.

### The Turn it on button does not work

It stays off until the email has an @ and the BVN has 11 digits. On the phone you are told: "Give your business email and the director's 11-digit BVN."

### It was refused

| What it says | What to do |
| --- | --- |
| "only an owner turns on receiving money with Taskiem" | Ask an owner to do it. |
| "give the business's email" | Type a full email address. |
| "a BVN is 11 digits: the director's" | Check the BVN and type all 11 digits. |
| "iswallet did not create the wallet:" and a reason | iswallet is the company that runs the wallet. Read the reason, check the email and the BVN, and try again. |
| "iswallet did not answer whether it created the wallet; asking again is safe" | Press the button again. You will not get two wallets. |
| "iswallet did not answer with your account number; asking again is safe" | The wallet is open. Open **Payments** again and press **Ask for the number again**. |
| "receiving money with Taskiem is not set up on this Taskiem yet" or "receiving money with Taskiem is not available here" | The wallet is not on for you. Connect a payment company instead. |
| "iswallet answered without a wallet" or "without an account number", "asking again is safe" | Ask again. You will not get two wallets. |
| "turn on receiving money with Taskiem first" | The wallet is not open yet. An owner opens it. |
| "too many requests for your wallet just now; try again in a minute" | Wait a minute. |

### A customer paid, but I don't see it

1. Look in **Transactions** and in **To match**, not only on the invoice.
2. Ask the customer to check the account number and the name they paid. The name is your business's name.
3. A transfer can take a minute or two, and sometimes longer. Do not hand over goods until you see it in Taskiem.
4. If the customer was debited and it still does not show, they should ask their bank where the transfer is.

### Less money reached the wallet than the customer sent

The bank can keep a fee from a transfer. Open the payment under **Transactions** to see its **Fee**. The invoice still counts what the customer sent. For example, a customer sends ₦10,000 and the bank keeps ₦140: the payment shows ₦10,000 with a fee of ₦140, and ₦9,860 is in the wallet.

### Chat says "You cannot see money in" and the business's name

Your role cannot see the business's money, so Taskiem does not give you the number or the balance. Ask an owner.

## What it does not do

- It does not close or turn off a wallet once it is open.
- It does not give one business two wallets.
- It does not let you choose the bank or the number.
- It does not change the name on the account when you rename your business.
- It does not take cards. For cards, connect a payment company.
- It does not mark an invoice paid when the customer pays into your main number. Match that money yourself.
- It does not open a wallet in chat.

## Questions people ask

**Is it free to open?** Taskiem asks for no payment when you open it. The bank can keep a fee from money that comes in, and it charges for a transfer out.

**Is my BVN safe? Do you keep it?** It is sent once to the partner bank to open the account. Taskiem does not keep it.

**Can someone who has my account number take my money?** No. They can only pay in.

**Can my manager open the wallet for me?** Only if the manager is an owner in Taskiem. An admin or a shift manager cannot.

**I opened it on my phone and it never asked whose money it holds. What did I get?** Look on the web under Settings, **Payments**, beside **Held**. To change it, ask a person at Taskiem under **Help**.

**Can I use my own bank account number instead?** You can show it on invoices, but Taskiem cannot see the money come in there.

**Must I open a wallet to use Taskiem?** No.

**It says Practice. Can customers pay into it?** No. **Practice** has no real money. Do not give that number to a customer.

## Related

- Your Taskiem wallet (`money/your-wallet`): the balance, adding money and the statement.
- Withdraw to your bank (`money/withdraw`): taking money out, and who approves it.
- Fees (`money/fees`): checking what is taken from your payments.
- Transactions (`money/transactions`): every payment in and out.
- Match money to invoices (`invoices/match-money-to-invoices`): counting money that waits in To match.
- How customers pay an invoice (`invoices/how-customers-pay`): the number made for one invoice.
- Invoice settings (`invoices/invoice-settings`): what customers see when they pay.
