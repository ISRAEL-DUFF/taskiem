---
id: desk/blocked-numbers
title: Blocked numbers
area: desk
also_called: [block a customer, block a buyer, blacklist, blocked list, ban a number, stop fake orders, unserious buyers, time wasters, held order, let it through, unblock a number, take off the list, same order twice, duplicate order, repeat buyer]
for: [owner, staff]
who_can_see: [owner, admin, desk manager]
who_can_change: [owner, admin, desk manager]
needs: [ecommerce, an order form on the desk]
on: [web]
sources: [web/src/pages/Desk.tsx, web/src/lib/desk.ts, mobile/lib/app/sales_desk.dart, api/desk.go, api/desk_work.go, engine/desk/desk.go, engine/access/access.go]
verified: bdc756d52
---

# Blocked numbers

## What it is

Some buyers order and never take the goods. You can put their phone number on your blocked list. After that, a new order from that number is not given to a sales person. It is **Held** until a manager looks at it and lets it through.

This page also explains the marks the desk puts on some orders, such as "The same order again".

## When to use it

- A person has ordered many times and never collected.
- A number sends orders that are not real.
- An order says **Held**, and you want to know why.
- An order has a mark about an earlier order.

## Words you will see

- **Blocked numbers**: your list, below the orders on the Desk.
- **Held**: orders from a number on the list, waiting for a manager.
- **Let it through**: give the held order to a sales person, as usual.
- **Take off the list**: stop blocking a number.
- **Manager**: on this page, an owner, an admin or a desk manager.

### The marks on an order

A sales person sees these on the web, in the app and on the order's card in chat.

| What the order says | What it means | What to do |
| --- | --- | --- |
| "Held: this number is on your blocked list" | The buyer's number is blocked. | A manager lets it through, or leaves it. |
| "This number is on your blocked list. A manager let this order through." | It was held first. | Call as usual. |
| "The same order again: see AD-TYH47G. Confirming one closes the other." | The same number has already ordered the same goods, and that order is still waiting for an answer. | Ask the buyer which one they want, and confirm that one. The other is closed. If they want both, a manager says so first. |
| "Much like AD-TYH47G. A manager said they are two orders." | The buyer wants both orders. | Call as usual. Confirming one does not close the other. |
| "2 orders from this number were not taken before" | Earlier orders from this number did not end well. | Call as usual, and be sure they are ready to take it. |

Only a blocked number is held. An order with any other mark goes to a sales person as usual. The buyer does not see any mark.

If the buyer really wants both orders, a manager says so before either is confirmed. See "Keep two orders that look the same" below.

## Where to find it

- **Web, the list:** in the menu, under **E-commerce**, choose **Desk**. Go down to **Blocked numbers**.
- **Web, held orders:** on **Desk**, press **Held**.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** it is not in chat.

## Who can use it

**An owner, an admin or a desk manager** sees the list and **Held**, blocks numbers and lets orders through.

**A sales person** cannot block a number, and has no **Held** button. They see the marks on their own orders. If a buyer should be blocked, they tell a manager.

**Everybody else** has no Desk in the menu, or an empty one. E-commerce must be on. Public order forms may not be on yet for every business.

## How to

### Block a buyer from their order

**On the web**

1. Choose **Desk**, press **All**, and open the order.
2. Press **Block this number**. It blocks at once, with no second question.

**What happens next:** you read "This number is on your blocked list now." New orders from that number are held. The order you are on, and others already on the desk, are not changed: answer or cancel them yourself. The buyer is not told.

**To undo it:** go down to **Blocked numbers** and press **Take off the list** beside "Blocked from order" and that order's number.

### Block a number by typing it

**On the web**

1. Choose **Desk** and go down to **Blocked numbers**.
2. Under **Block a number**, type the phone number, such as 0803 555 2201. Type + and the country code for a number from outside Nigeria.
3. Under **A note to know it by (optional)**, write something you will know it by, such as "Mrs Eze, refused three times". It can be up to 200 letters.
4. Press **Block**.

Check the number before you press. The list never shows it again. It shows your note, "Blocked by its number" and the time, so without a note you cannot tell whose it was.

**What happens next:** you read "Blocked". New orders from that number are held. The buyer is not told.

**To undo it:** press **Take off the list** beside "Blocked by its number" with the time you blocked it.

### Look at a held order and let it through

The bell tells managers when an order is held. It says "Order AD-TYH47G is held".

**On the web**

1. Choose **Desk**, then press **Held**.
2. Open the order. You see the buyer, their number and what they want. You can call them first.
3. To take the order, press **Let it through**. To refuse it, leave it.

**What happens next:** you read "Let through. It is given to a sales person shortly." The sales person sees "This number is on your blocked list. A manager let this order through." The number stays on the list, so the next order is held too.

If you leave it for three days, the order ends by itself and the buyer is told "Your order is cancelled", like any order nobody answered.

**To undo it:** you cannot hold an order again. Open it and press **Cancelled** if you do not want it.

### Keep two orders that look the same

Do this before either order is confirmed. Confirming one closes the other.

**On the web**

1. As a manager, choose **Desk** and open the order that says "The same order again".
2. Press **They are two orders**.

**What happens next:** you read "Kept as two orders. Confirming one no longer closes the other." The sales person sees "Much like AD-TYH47G. A manager said they are two orders." The buyer is not told.

**To undo it:** you cannot. If the buyer wants only one after all, press **Cancelled** on the other.

### Take a number off the list

**On the web**

1. Choose **Desk** and go down to **Blocked numbers**.
2. Press **Take off the list** beside the entry. It goes at once, with no second question.

**What happens next:** you read "Taken off the list". New orders from that number go to sales people as usual. An order already held stays held. Press **Let it through** on it.

**To undo it:** block the number again.

## Every setting

There is nothing to set up. Your list starts empty, and Taskiem never puts a number on it by itself.

## Messages it sends

None about blocking. The buyer is not told that they are blocked or held, and the form looks the same to them. Managers are told in the bell when an order is held.

When a held order ends after three days, the buyer is told "Your order is cancelled", with the order's number. When the other of two same orders closes, they are told "Your order AD-CMLF96 is the same as your order AD-TYH47G, so we kept AD-TYH47G and closed this one. Nothing is wrong with AD-TYH47G."

## If something goes wrong

| What it says | What to do |
| --- | --- |
| "that is not a phone number" | Check the digits. A Nigerian number has 11 digits, such as 0803 555 2201. |
| "this order has no phone number to block" | The order came with no number. There is nothing to block. |
| "numbers cannot be blocked on this server yet" | Blocking is not ready on your Taskiem yet. There is nothing to do on this page. |

**Can I give a held order to one sales person?** Yes. Open it and choose the person under **Give it to**. That lets it through too.

**"This number was on the list already."** It is blocked, and nothing new is added. A note you wrote this time is not kept. To add one, take the entry off and block the number again.

**I don't know which entry is which.** Entries from an order show its number, so you can open that order. Entries you typed show your note, if you wrote one, and the time. If you are not sure, take off the one you think it is, then block again any number you still want blocked.

**I blocked a buyer and their order still came through.** The order was on the desk before you blocked the number. Or it came from a form that is not on the desk, so it went to **Orders**.

**I can't see Blocked numbers.** E-commerce is off, you are on the phone app, or your role does not manage the desk.

## What it does not do

- It does not stop the person from ordering. It holds the order.
- It does not block a name, an address or an email. Only a phone number.
- It does not block the number for other businesses. The list is yours alone.
- It does not work on orders that are not on the desk.
- It does not stop messages or calls from the person.
- It does not let you change a note. Take the entry off and block the number again.

## Questions people ask

**Will the buyer know I blocked them?** Taskiem does not tell them.

**A blocked buyer called and says they are serious now. What do I do?** Let their order through, or take the number off the list.

**Can I see the phone numbers on my list?** No. The list keeps no number.

**Can my sales person block a number?** No. Only an owner, an admin or a desk manager can.

**Can a blocked buyer pay first?** Nothing about paying changes. Their order is held just the same.

**How many numbers can I block?** There is no limit on the page, but the list shows the newest 500.

## Related

- The order desk (`desk/order-desk`): how orders are shared out.
- Answering an order after you call (`desk/answering-orders`): **Not a real order**, and other reasons.
- When a delivery fails (`desk/failed-deliveries`): when a buyer refuses the goods.
- Order forms on the desk (`desk/order-forms`): asking buyers to pay a little before the order is sent.
