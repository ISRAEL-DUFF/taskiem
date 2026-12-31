---
id: money/labels
title: Labels
area: money
also_called: [spending labels, expense categories, categories, tags, rename label, merge labels, join two labels, delete a label, diesel and fuel]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator]
who_can_change: [owner, admin, shift_manager, operator]
needs: [money]
on: [web, phone, chat]
sources: [web/src/pages/MoneyLabels.tsx, web/src/pages/Money.tsx, web/src/pages/TreatLine.tsx, web/src/pages/ChatExpenseCard.tsx, web/src/lib/treat.ts, mobile/lib/chat/labels_page.dart, mobile/lib/chat/money_page.dart, mobile/lib/chat/treat_line.dart, mobile/lib/chat/expense_card.dart, api/money_labels.go, api/chat_expense.go, engine/spend/labels.go, engine/moneyreport/spending.go, engine/access/access.go]
verified: 498722b4b
---

# Labels

## What it is

A label is your own name for something you spend money on, such as Diesel, Rent or Packaging. Taskiem uses labels to group your spending, so you can see what takes most of your money.

On the **Labels** page you see all your labels, change a name, and join two labels that mean the same.

## When to use it

- You have both "Fuel" and "Diesel", and want one.
- A label is spelt wrong.
- You want to see which labels you use most.

## Words you will see

- **Used 3 times**: how many expenses and bought items have this label.
- **Rename**: change the label's name.
- **Merge**: join one label into another. The other one stays.
- **Not labelled**: spending with no label.

## Where to find it

- **Web:** in the menu, under Money, choose **Money**, then **Labels** at the top, under **Set up**.
- **Phone:** tap the **Today** tab, tap the **Money in today** amount at the top, go down to **Settings** and tap **Labels**.
- **Chat:** there is no list of labels in chat. You can make one there by typing an expense.

## Who can use it

**To see the list, rename and merge:** an owner, an admin, a shift manager and an operator.

**To make a new label:** the same people, by using it for the first time. Anyone who can say how something you buy is treated, such as a cashier, can make one there too. A cashier cannot make one by typing an expense in chat, because a cashier cannot save expenses.

**What others see:** **Labels** is not on their Money page. If they open its link on the web, it says "Someone who manages money can rename and merge labels."

**Money and invoices** must be on. An owner turns it on on the web, in **Settings**, **What your business uses**.

## How to

### Make a new label

There is no button for this on the **Labels** page. A label is made the first time you use it.

**On the web**

1. When you record something you bought, find **Label** under "How should we treat it?".
2. Type the new name, or press one of the names under the box. A label can be up to 60 characters.
3. Save the purchase.

You can also type a new label under **Label** when you write down an expense in **Cash and expenses**, or for an expense in **Transactions**.

**On the phone**

1. When you record something you bought, tap **Label**.
2. Type the new name in **Type or pick a label**, and choose it.
3. Save the purchase.

**In chat**

1. In your chat with Taskiem, type what you spent, such as `I spent 3000 on packaging nylon`.
2. On the card, press **Change** to see the label. **(new)** beside it means Taskiem will make it. You can choose one of your own labels instead. Press **Done**.
3. Press **Save**.

**What happens next:** the label is in your list and is offered next time. If you type a name you already have, Taskiem uses that label. Capital letters make no difference. Nobody is told.

**To undo it:** a label cannot be deleted. Merge it into another label instead.

### Rename a label

**On the web**

1. Open **Money**, then **Labels**.
2. Press **Rename** beside the label.
3. Type the **New name**, up to 60 characters.
4. Press **Rename**.

**On the phone**

1. Open **Labels** and tap the label.
2. Tap **Rename**.
3. Type the **Name** and tap **Rename**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** **Spending by label** shows the new name at once, for old spending too. The payments themselves are not changed, so a payment in **Transactions** still shows the old name. Nobody is told.

**To undo it:** rename it back to the old name.

### Merge two labels

**This cannot be undone.** After you merge, Taskiem cannot separate the two again.

**On the web**

1. Open **Money**, then **Labels**.
2. Find the label you want to stop using. Press **Merge** beside it.
3. Under **Into**, choose the label to keep.
4. Press **Merge**.

**On the phone**

1. Open **Labels** and tap the label you want to stop using.
2. Tap **Merge into another label**.
3. Choose the label to keep.
4. Read the question and tap **Merge**.

**In chat**

You cannot do this in chat. Use the web or the phone.

**What happens next:** all the spending of the first label, old and new, shows under the label you kept. The first label leaves the list. If somebody types its name again, Taskiem uses the label you kept. The payments themselves are not changed. Nobody is told.

**To undo it:** it cannot be undone, on any screen.

## Every setting

### A label's name

- **What it does:** it is the name your spending is grouped under.
- **Choices:** any words, up to 60 characters. Two labels cannot have the same name.
- **Starts as:** the name you typed when you first used it. Taskiem makes one itself, called **Stock bought**, for things you add to stock without choosing a label.
- **When you change it:** old and new spending both show under the new name.
- **Who can change it:** an owner, an admin, a shift manager and an operator.
- **Where:** Money, **Labels**, **Rename**, on the web and the phone.

## Messages it sends

None.

## If something goes wrong

### There is no Labels on my Money page

Your role can see money but cannot manage it. Ask an owner, an admin, a shift manager or an operator to do it.

### There is no Merge button

You have only one label. You need two to merge.

### My label did not change the spending

Only spending with that label moves. Spending under **Not labelled** stays there. To give an expense a label, open it in **Transactions** and press **Give it a label**.

### It was refused

| What it says | What to do |
| --- | --- |
| "Give the label a name." or "say the label" | Type a name. |
| "A label is up to 60 characters." or "a label is at most 60 characters" | Make it shorter. |
| "Diesel is already a label: merge them instead." or "there is a label called Diesel already; merge the two instead" | You have that label. Close this, and use **Merge**. |
| "Petrol was merged into Fuel, and still stands for it when typed; choose another name" | Do as it says. Only the label it was merged into can take that name. |
| "Petrol is merged into another label; rename that one" | Somebody merged it. Open the page again. |
| "a label is not merged into itself" | Choose a different label to keep. |
| "the labels are being merged by someone else; try again" | Wait a moment and try again. |

## What it does not do

- It does not delete a label.
- It does not label money that came in.
- It does not set a limit on what you spend under a label.

## Questions people ask

**How do I move one expense to another label?** Open it in **Transactions** and press **Change its label**.

**How many labels should I have?** Taskiem has no rule. A few clear names are easier to read than many.

**Can my cashier rename a label?** No. A cashier can use labels, but only people who manage money can rename or merge them.

**Will merging change my money totals?** No. The amounts stay the same. Only the name they are grouped under changes.

**Can I see the payments under one label?** Not from this page. In **Transactions**, type the label's name in the search box. It finds payments that were saved with that word. If you renamed or merged the label, search with the old name too.

## Related

- Spending by label and profit (`money/spending`): what you spent under each label.
- Cash and expenses (`money/expenses`): typing an expense, and changing its label before you save it.
- How to treat something you buy (`stock/treat-what-you-buy`): choosing a label when you buy.
- Money (`money/money`): everything that came in and went out.
