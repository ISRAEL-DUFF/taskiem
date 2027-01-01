---
id: desk/paying-riders
title: Paying riders
area: desk
also_called: [pay my riders, rider salary, delivery fees, dispatch pay, pay delivery man, weekly pay for riders, Friday pay for riders, confirm a delivery, confirm and pay the fee, rider bank account, rider payout, rider not paid, mark not paid, I paid the rider cash]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront, a Taskiem wallet to pay to a bank, a passkey or an authenticator app]
on: [web, phone, chat]
sources: [web/src/pages/Dispatch.tsx, web/src/lib/dispatch.ts, web/src/pages/StorefrontRiders.tsx, web/src/pages/StorefrontOrders.tsx, web/src/pages/ChatPageOrderCard.tsx, web/src/pages/Approvals.tsx, web/src/pages/Workflows.tsx, mobile/lib/chat/riders_page.dart, mobile/lib/chat/storefront_orders_page.dart, mobile/lib/chat/page_order_card.dart, api/dispatch_confirm.go, api/dispatch.go, api/server.go, engine/dispatch/payouts.go, engine/dispatch/confirm.go, engine/dispatch/paid_directly.go, engine/dispatch/door.go, engine/access/access.go]
verified: bdc756d52
---

# Paying riders

## What it is

Taskiem counts the fee for each delivery a rider makes. You see what each rider is due, and pay it from your Taskiem wallet to their bank account, or say you paid it in cash.

If a rider still holds cash from your customers, Taskiem takes it off what you pay them.

Example: Musa made 3 deliveries at ₦1,000 each. He holds ₦2,000 of your cash. He is due ₦1,000, and his ₦2,000 is cleared.

## When to use it

- You want to see what you owe your riders.
- A rider finished a delivery and you want to pay the fee.
- You want riders paid every week.
- You gave a rider their fee in cash.

## Words you will see

- **Due to riders now**: all the fees not yet paid, less cash the riders hold.
- **Fee**: what you pay a rider for one delivery. You set it on the rider, on the **Riders** page.
- **Cash riders owe**: money customers paid at the door that the rider has not given you.
- **Being paid**: the payment waits for approval, or is on its way to the bank.
- **Paid**: done. If it says ₦0, the fee was taken from the cash the rider held.
- **Not paid** or **Not approved**: the money did not go. The deliveries are due again.
- **Confirm**: say that a delivery was done well, and pay its fee.

## Where to find it

- **Web:** in the menu, choose **Storefront**, then **Riders**, then **Pay riders**. For one delivery, choose **Orders**, open the order, and go to **Delivery**.
- **Phone:** in your chat with Taskiem, tap **Deliveries** in the morning summary, then **Pay riders**. For one delivery, tap the **Orders** tab, then the order.
- **Chat:** type `confirm` and the order number. The rest is on the web and the phone app.

## Who can use it

- **Owners and admins** see **Pay riders**, add bank accounts and set up weekly pay.
- **Only an owner** can approve a payout. **Pay** and **Pay all riders** are for the owner, and for staff the owner allowed to pay.
- **Shift managers and cashiers** see "You do not have access to this. An owner can give it to you, under Team." They have no **Confirm, pay the fee** or **Paid in cash** on an order.
- **Riders** cannot see this page. They ask you.

Riders belong to the **Online shop** part. The Taskiem wallet may not be on yet for every business. Without it, use **Paid in cash**.

## How to

### See what each rider is due

**On the web**

1. Open **Storefront**, **Riders**, then **Pay riders**.
2. Read **Due to riders now** at the top, and each rider under **Due to each rider**. Under a name you see the number of deliveries, the fees, the cash taken off, and the bank.

**On the phone**

1. Open **Pay riders**. The total is at the top, then each rider.

**In chat**

You cannot see this in chat. Use the web or the phone app.

**What happens next:** nothing changes.

**To undo it:** there is nothing to undo.

### Add or change a rider's bank account

A rider shows here only when a fee is due or they hold your cash. A new rider with no delivery is not there yet.

**On the web**

1. Open **Pay riders**. Under **Due to each rider**, press **Add bank account** or **Change bank account**.
2. Choose the **Bank** and type the **Account number**. **Saved** fills it from your saved accounts.
3. Press **Save**.
4. Confirm it is you, with your passkey or authenticator code. Never give a code, PIN or password to anybody, Taskiem included.

**On the phone**

1. Open **Pay riders** and tap the rider under **Due to each rider**.
2. Choose the bank, type the account number, and save.
3. Confirm it is you.

**In chat**

You cannot do this in chat. Use the web or the phone app.

**What happens next:** the bank and the last 4 digits show beside the rider. You see the bank's name for the account before the first payment. Check it. The rider is not told.

**To undo it:** change it again.

### Set up weekly pay

You need this once. **Pay riders now** and **Confirm, pay the fee** also need it.

**On the web**

1. Open **Pay riders** and press **Set up weekly pay**.
2. Choose the **Day** and the **Time (Lagos)**.
3. Press **Save**.

To change it later, press **Change the weekly pay**. The page says which day and time are saved.

**On the phone**

1. Open **Pay riders** and tap **Set up weekly pay**, or **Weekly pay** if it is set up.
2. Choose the **Day** and type the **Time, Lagos**, such as `17:00`.
3. Tap **Save**.

**In chat**

You cannot do this in chat. Use the web or the phone app.

**What happens next:** each week at that time, Taskiem adds up the fees, takes off the cash riders hold, checks the bank names, and asks the owner to approve. The request names each rider, what they get, the cash taken off, and who is not paid. Nothing is paid before the owner approves. A rider with no bank account is left out, and their fees stay due.

**To undo it:** this page has no switch to stop it. If you do not want to pay one week, press **Reject** in **Approvals**.

### Pay all riders now, after you approve

This pays real money. Look at the names and amounts before you approve.

**On the web**

1. Open **Pay riders** and press **Pay riders now**. It asks "Pay your riders ₦2,000 now? You approve it first in Approvals or in chat."
2. Go to **Approvals** and find **Pay riders**. Look at each name and amount.
3. Press **Approve**, then **Confirm**.

**On the phone**

1. Open **Pay riders**, tap **Pay riders now**, then **Pay them**.
2. Approve it in your chat with Taskiem.

**In chat**

You cannot start it in chat. You can approve it there when Taskiem asks.

**What happens next:** the money goes from your Taskiem wallet to each rider's bank. Until then it says **Being paid**. Each rider is told in their chat: "Your delivery fees are paid: ₦2,000 went to your bank account." If you took off cash they held, it says how much. A rider on no chat app is not told, so tell them yourself. A payout waits 2 days for approval.

**To undo it:** before you approve, press **Reject** in **Approvals**. The fees are due again. After the money goes, it cannot be called back.

### Pay one rider, or every rider, without weekly pay

You pay at once, with your passkey or PIN. This does not need weekly pay.

**On the web**

1. Open **Pay riders** and press **Pay** beside the rider. The amount they are due is filled in.
2. Press **Check and pay ₦1,000**. Look at the bank's name for the account.
3. Press **Pay ₦1,000** and confirm it is you.

For everybody on one list, press **Pay all riders**.

**On the phone**

1. Open **Riders** and tap **Pay Musa** under the rider's name.
2. Check the name and amount, then pay.

For everybody on one list, tap **Pay all riders** on **Riders**.

**In chat**

You cannot do this from the rider list in chat. Use the web or the phone app.

**What happens next:** the fees stop showing as due, oldest first. If you pay less than the fees, the rest stays due. The rider is told in their chat: "Ada's Kitchen paid you ₦1,000 for a delivery on 31 Dec 2026, to your account ending 6780."

**To undo it:** a payment that went cannot be called back.

### Confirm one delivery and pay its fee

The order must be delivered first, and weekly pay must be set up.

**On the web**

1. Open the order from **Orders** and go to **Delivery**.
2. Press **Confirm, pay the fee**. It does not ask again.
3. Approve it in **Approvals**.

**On the phone**

1. Open the order from the **Orders** tab.
2. Tap **Confirm, pay the fee**, then approve it in your chat with Taskiem.

On the order's card in the Taskiem chat, tap **Pay Musa's fee, ₦1,000**, then **Send it to their account**.

**In chat**

1. Type `confirm TK-A1B2C3`.

**What happens next:** the fee goes to the rider's bank after the owner approves. If the rider holds enough of your cash, nothing goes to the bank: the fee is taken off that cash at once. You read "Confirmed: the fee is taken off the cash they owe you", and the order says so too.

**To undo it:** before you approve, press **Reject** in **Approvals**. A fee taken from cash cannot be put back.

### Say you paid the fee in cash

It asks you once first. Be sure you gave the rider the money.

**On the web**

1. Open the order and go to **Delivery**.
2. Press **Paid in cash**.

**On the phone**

1. Open the order and tap **Paid in cash**, then **Yes, paid in cash**.

**In chat**

1. Type `confirm TK-A1B2C3 cash`.

**What happens next:** the whole fee is marked paid and goes into your money log as money out. Cash the rider holds stays as it is. No money leaves your wallet, and the rider is not told.

**To undo it:** you cannot.

### Mark a payment as not paid

Do this only when your bank shows that the money did not go. If it did go, the rider is paid twice.

**On the web**

1. Open **Pay riders** and press **Recent payments to riders**.
2. Beside a payment that says **Being paid**, press **Mark not paid**, and confirm.

**On the phone**

1. Open **Pay riders**. Under **Recent payouts**, tap a payment still being paid.
2. Tap **Mark not paid**. **Keep it** changes nothing.

**In chat**

You cannot do this in chat. Use the web or the phone app.

**What happens next:** the deliveries are due again and go in the next payment. The rider is not told.

**To undo it:** you cannot. If the money did go, do not pay those deliveries again.

## Every setting

### Day

- **What it does:** the day of the week when Taskiem adds up the fees and asks you to approve.
- **Choices:** Sunday to Saturday.
- **Starts as:** Friday.
- **When you change it:** the next pay is on the new day.
- **Who can change it:** owners and admins.
- **Where:** web and phone app, **Pay riders**, **Set up weekly pay** or **Change the weekly pay**.

### Time (Lagos)

- **What it does:** the time on that day.
- **Choices:** any time of day, such as 17:00.
- **Starts as:** 17:00.
- **When you change it:** it counts from the next pay.
- **Who can change it:** owners and admins.
- **Where:** beside **Day**.

### A rider's bank account

- **What it does:** where the rider's fees are paid.
- **Choices:** a bank from the list, and a 10-digit account number.
- **Starts as:** empty.
- **When you change it:** the next payment goes to the new account.
- **Who can change it:** owners and admins, with a passkey or authenticator code.
- **Where:** web and phone app, **Pay riders**, under **Due to each rider**.

## Messages it sends

| Who gets it | When | What it says | Where |
|---|---|---|---|
| Owners | Weekly pay or **Pay riders now** is ready | Asks to approve the riders' payout, with names and amounts | **Approvals**, and the chat |
| The rider | You paid with **Pay** or **Pay all riders** | That you paid them, how much, and the last 4 digits of the account | Their WhatsApp or Telegram |

**Paid in cash** sends the rider no message, and nor does a fee taken wholly from the cash they hold. A rider with a business linked with yours on Taskiem sees it on the delivery.

## If something goes wrong

| What you see | Why | What to do |
|---|---|---|
| **Pay riders now** cannot be pressed | Weekly pay is not set up, or nothing is due. | Press **Set up weekly pay** first. |
| "set up paying riders first (Riders > Pay), or mark the fee paid in cash" | You confirmed a delivery before weekly pay was set up. | Set up weekly pay, or press **Paid in cash**. |
| "Musa Bello has no bank account yet: add it under Riders, or mark the fee paid in cash" | No bank account is kept for the rider. | Add it on **Pay riders**. |
| "choose the payments account riders are paid from, or turn on receiving money with Taskiem" | Your business has no wallet open to pay from. | An owner opens the Taskiem wallet, or use **Paid in cash**. |
| "your riders are already being paid: approve or decline that payout first, in Approvals or in chat" | A payout is still waiting. | Go to **Approvals**, and approve or reject it. |
| "TK-A1B2C3 is not delivered yet" | The rider has not said **Delivered**. | Wait, or mark it delivered for the rider on the order. |
| "TK-A1B2C3's fee is paid already" | It was paid, or taken from cash. | Nothing to do. |
| "TK-A1B2C3's fee is being paid already" | A payment for it is on its way. | Look in **Approvals**, or wait. |
| "this payout may still be paid. If it waits in Approvals, press Reject there and it is stopped; if it was approved, wait for it to finish" | You pressed **Mark not paid** too early. | Do what it says. |
| "this was paid from Payments and may yet go through; look at it under Payments" | You paid it with **Pay**. | Look at the payment in **Pay people**. |
| "An account number is 10 digits." | A digit is missing. | Type all 10. |
| A rider is due ₦0 but made deliveries | The cash they hold is more than their fees. | Record the cash when they bring it. |

## What it does not do

- It does not pay a rider before the owner approves or confirms.
- It does not pay a bonus or a salary. Use Pay someone for that.
- It does not change the fee of a delivery already made when you change the rider's fee.
- It does not pay a rider without an account number. Give cash instead, and press **Paid in cash**.

## Questions people ask

**Why is my rider due less than their fees?**
They hold cash from your customers. Taskiem takes it off.

**Can I pay a rider who has no bank account?**
Yes. Pay cash, then press **Paid in cash** on each order.

**What if a payment fails?**
It says **Not paid**, and the deliveries are due again. Check the account number, then pay again.

**Does the rider know when I pay?**
Only when you use **Pay** or **Pay all riders**. In other cases, tell them.

**Must I confirm every delivery?**
No. Weekly pay counts every delivery with a fee not yet paid. Confirm only when you want to pay one now.

**Which day did I choose for weekly pay?**
On the web, choose **Build**, then **Workflows**. **Pay riders** shows the day and time. The phone app shows it in **Weekly pay**.

**Can my cashier pay riders?**
No. A cashier cannot open **Pay riders**.

## Related

- Riders (`desk/riders`): set what a rider earns for each delivery.
- Cash with riders (`desk/cash-with-riders`): record the money they bring back.
- Pay several people (`paying/pay-several-people`): pay all your riders on one list.
- Pay someone (`paying/pay-someone`): pay anything that is not a delivery fee.
- Your Taskiem wallet (`money/your-wallet`): where the money comes from.
- For riders (`desk/for-riders`): what riders see and do.
