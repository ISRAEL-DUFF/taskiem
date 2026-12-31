---
id: you/your-bank-account
title: Your bank account, for withdrawals and friends
area: you
also_called: [add my bank account, change my bank account, account to withdraw to, payout account, link my bank, remove my bank, where my money goes, "Your bank account changed", "Withdrawals reach it from tomorrow", "This account is in another name", "Named by the bank", "Not checked by the bank"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: [a Taskiem account]
on: [web, phone]
sources: [web/src/pages/People.tsx, web/src/pages/Wallet.tsx, web/src/pages/You.tsx, web/src/pages/SavedFill.tsx, web/src/pages/PeopleChat.tsx, mobile/lib/chat/people_cards.dart, mobile/lib/chat/you_wallet.dart, mobile/lib/screens/you.dart, api/people_cards.go, api/you_wallet.go]
verified: 081b02417
---

# Your bank account, for withdrawals and friends

## What it is

Your bank account is the one account of yours that Taskiem keeps on **You**, your own side of Taskiem. It is used for two things:

- Withdrawals from your own wallet go there, and nowhere else.
- When you ask a friend to pay you back with a **Your share** card, the card shows it.

It is not the account number of your Taskiem wallet, and it is not the account a business withdraws to.

## When to use it

- You want to withdraw for the first time.
- You changed your bank.
- You want friends to pay you back without asking for your number each time.

## Words you will see

- **Named by the bank**: the bank said whose account it is. Withdrawals can go there.
- **Not checked by the bank**: you typed the name yourself. It is for share cards only.
- **Withdrawals reach it from tomorrow** (phone): you changed the account, and there is a wait of 24 hours.

## Where to find it

- **Web:** if you are in a business, press its name at the top of the menu and choose **You**. Then press **Settings** and, under **Your wallet**, press **Open** beside **Your bank account**. You can also press **Add** or **Change** on **Wallet**.
- **Phone:** if you are in a business, tap **Chats**, the three dots, **Switch to You or a business**, then **You**. Then tap the three dots, **Settings**, **Your bank account**. It is also on **Wallet**, under **Your wallet**.
- **Chat:** no. You cannot see or change it by typing.

## Who can use it

Anybody with a Taskiem account, for themselves. You can save it before you open a wallet. No business you work in sees it. A friend sees it only on a **Your share** card you send.

The bank names the account only where Taskiem can ask the banks. If it cannot, you type the name yourself, and withdrawals cannot go there.

## How to

### Add your bank account

**On the web**

1. Open **Your bank account**.
2. Choose your **Bank** and type the **Account number**, ten digits.
3. Press **Check with the bank and save**.
4. Read the name that shows. It must be yours.

**On the phone**

1. Open **Your bank account**.
2. Tap **Bank** and choose yours. Type the **Account number**.
3. Tap **Save**.
4. Read the name under the number. It must be yours.

**In chat**

You cannot add it in chat.

**What happens next:** your first account works at once, with no PIN and no wait. No money moves. Nobody is told.

**To undo it:** change it or remove it.

### Change your bank account

Check the new number well. After a change, you cannot withdraw for 24 hours.

**On the web**

1. Open **Your bank account**.
2. Choose the **Bank** and type the new **Account number**.
3. Press **Check with the bank and save**.
4. Type **Your PIN** and press **Confirm with my PIN**, or use your passkey if you have one.

**On the phone**

1. Open **Your bank account**.
2. Choose the **Bank** and type the new **Account number**.
3. Tap **Save**, then type your PIN or tap **Use passkey**.

**In chat**

You cannot change it in chat.

**What happens next:** the new account is saved. Withdrawals reach it 24 hours later. **Withdraw** shows the time. You get a notification that it changed. Cards you already sent to friends keep the old account.

**To undo it:** change it back. That is a new change, with 24 hours again.

### Remove your bank account

After this, the next account you add also waits 24 hours before a withdrawal.

**On the web**

1. Open **Your bank account** and press **Remove**.
2. In **Remove your bank account?**, press **Remove**.
3. Confirm with **Your PIN** or your passkey.

**On the phone**

1. Open **Your bank account** and tap **Remove it**. The app does not ask if you are sure.
2. Confirm with your PIN or passkey.

**In chat**

You cannot remove it in chat.

**What happens next:** you cannot withdraw until you add one. The money in your wallet stays there. Cards you already sent keep the account they show. You get a notification. An account that the bank never checked is removed with no PIN and no notification.

**To undo it:** add it again.

### Fill it from an account you saved

**On the web**

1. Open **Your bank account** and press **Saved**.
2. Choose the account.
3. If Taskiem asks for your passkey, use it. It shows the number.
4. Press **Check with the bank and save**.

Without a passkey it says "Add a passkey to use a saved account here." It fills the bank only, and you type the number.

**On the phone**

There is no **Saved** button where the bank names the account. Type the number.

**In chat**

You cannot do this in chat.

**What happens next:** nothing is saved until you press the save button.

**To undo it:** choose or type another account before you save.

### Add it when the bank cannot be asked

**On the web**

1. Open **Your bank account**. If there is no list of banks, type the **Bank**, **Account number** and **Account name**.
2. Press **Save**.

**On the phone**

1. Open **Your bank account**. If there is no list of banks, type the **Bank**, **Account number** and **Name on the account**.
2. Tap **Save**.

**In chat**

You cannot do this in chat.

**What happens next:** it shows on your share cards. Taskiem does not check it. You cannot withdraw to it until you choose your bank again and the bank names it.

**To undo it:** change it or remove it.

## Every setting

### Your bank account

- **What it does:** says where withdrawals from your own wallet go, and which account your share cards show.
- **Choices:** one account at any bank in the list. With a wallet, it must be in your name.
- **Starts as:** none.
- **When you change it:** it is saved at once. Withdrawals wait 24 hours.
- **Who can change it:** you, with your PIN or a passkey once the bank has named one.
- **Where:** web and phone, **You**, **Settings**, **Your bank account**.

## Messages it sends

When a checked account is changed or removed, you get a notification called **Your bank account**. It says which bank and the last four digits, and "If you did not change it, change your PIN and write to Taskiem's support." You cannot turn it off.

It goes only to phones and browsers where you allowed Taskiem's notifications. There is no SMS or email. The bank and your friends are told nothing.

## If something goes wrong

### Somebody changed it, and it was not me

1. On **You**, open **Settings** and change your PIN.
2. Put your own account back. For 24 hours no withdrawal goes to a changed account.
3. Write to a person at Taskiem: **Settings**, **Help**, **Ask a person at Taskiem**.
4. If you are in a business, sign out everywhere too. See App lock and phones (`settings/app-lock-and-phones`). **You** has no way to do it: tell the person at Taskiem.

### What you may be told

| What it says | What to do |
| --- | --- |
| The save button is grey, or "Choose your bank and write the 10-digit account number." | Choose the bank and type all ten digits. |
| "The bank found no such account: check the bank and the number." | One of the two is wrong. |
| "This account is in another name: withdrawals go only to an account in your name." | Use your own account. To pay somebody else, use **Send**. If it is yours and the name on Taskiem is not right, write to a person at Taskiem. You cannot change your name yourself. |
| "The bank gave no name for that account: check the bank and the number." | Check both, or use another account. |
| "The bank did not answer just now. Try again in a minute." or "The list of banks did not come just now. Try again in a minute." | Wait a minute. |
| "Too many bank accounts looked up today: try again tomorrow." | At most 30 accounts are checked in a day. |
| "Set a PIN, or add a passkey under Account, first: the change to your bank account needs one." | Set a PIN under **Settings** on **You**. If you have one, it is locked: wait 15 minutes. |
| "That PIN is not right. 4 tries left." | Try again. After five wrong tries it locks for 15 minutes. |
| "Type the bank's name and the name on the account." or "Write the bank, the 10-digit account number and the name on the account." | Fill in all of them. |

## What it does not do

- It keeps one account, not two.
- It does not let you see that bank account's balance.
- It does not take money from the bank account.
- It does not change the account of a business you own. See Withdraw to your bank (`money/withdraw`).
- It does not change the account your employer pays your salary to.

## Questions people ask

**Why must I wait 24 hours?** It keeps your money safe if someone else changed the account. Nobody can make it shorter.

**Can I use my wife's account?** Not with a wallet. It must be in your name.

**Is the money in my wallet safe while I wait?** The change moves no money. What is in the wallet stays there, and you can still send it.

**Does saving my bank account cost money?** The page shows no charge and moves no money.

**I have two banks. Can I save both?** Only one here. Change it when you need the other, but each change starts the 24 hours again.

## Related

- Withdraw to your bank (`you/withdraw`): sending money there.
- Your share, asking a friend to pay you back (`people/your-share`): the cards that show it.
- Your PIN and fingerprint (`you/paying-with-pin-and-fingerprint`): setting or changing your PIN.
- Saved things (`paying/saved-things`): accounts you keep by name.
