---
id: you/order-together
title: Order together
area: you
also_called: [order together, group order, shared basket, office lunch, order for everybody, order food with friends, split an order, share delivery fee, basket, one order for many people, I'll pay all, each pays their share, take it over, hand on, "Only the person holding the basket can do this.", "This basket is closed", "Close the basket first"]
for: [customer, person, owner, staff]
who_can_see: [everyone]
who_can_change: [everyone]
needs: []
on: [web, phone]
sources: [web/src/pages/Basket.tsx, web/src/lib/baskets.ts, web/src/pages/PeopleChat.tsx, web/src/pages/YouOrders.tsx, mobile/lib/chat/basket.dart, mobile/lib/chat/people_cards.dart, mobile/lib/chat/people_chat.dart, mobile/lib/chat/group_chat.dart, mobile/lib/chat/checkout_look.dart, api/people_baskets.go, api/people_baskets_place.go, api/people_baskets_live.go, api/customer_door_tools.go, engine/storefront/shares.go, engine/storefront/orders.go]
verified: bdc756d52
---

# Order together

## What it is

Several people order from one business, in one order. You start a basket in a chat with a friend or in a group. Each person adds what they want. One person then places the order.

It is on **You**, your own side of Taskiem, not in a business.

## When to use it

- The office wants lunch from one kitchen.
- You and a friend want to pay one delivery fee, not two.
- One person will pay, and the others will pay that person back.

## Words you will see

- **Basket**: what everybody has chosen so far. Nothing is ordered while it is only a basket.
- **The one who holds the basket**: the only person who can close it and place the order. At first, it is whoever started it.
- **Close the basket**: stop everybody from changing it, before you place it.
- **I'll pay all**: the one who places the order pays for everybody.
- **Each pays their share**: everybody pays the business for their own items and an equal part of the delivery.
- **Your share**: a card that asks a friend to pay you back.

## Where to find it

- **Web:** on **You**, press **Chats** and open the person or group. Press the button with four small squares, **Share a card**, then **Choose a business** beside **Order together**.
- **Phone:** on **You**, tap **Chats** and open the person or group. Tap the button with four small squares, to the left of **Message**. Under **Together**, tap **Order together**.
- **Chat:** no. You cannot do it by writing to Taskiem.

A basket that is there already is a card in the chat. Press **Open basket** on it.

If you are in a business, go to **You** first. On the web, press the business's name at the top of the menu, then **You**. On the phone, tap **Chats**, the three dots, **Switch to You or a business**, then **You**.

## Who can use it

Anybody with a Taskiem account. With one friend, you must already be chatting: one of you accepted the other's message. In a group, you must be allowed to write there.

You can choose only a business you already have a chat with. The others do not need a chat with it. The business must take orders in Taskiem and be open for orders.

The one who places the order needs a phone number on their account.

| What | Who |
| --- | --- |
| Add, change or take out your own items | Everybody in the chat or group, while the basket is open |
| Close, reopen, choose pickup or delivery, hand on, cancel, place | Only the one who holds the basket |
| Take out somebody else's item | Only the one who holds the basket |
| Take the basket over | Anybody, once the one who held it has left |
| Pay for the whole order, or pay somebody else's share | Only the one who placed it |

## How to

### Start a basket

**On the web**

1. In the chat, press **Share a card**.
2. Beside **Order together**, press **Choose a business**.
3. Beside the business, press **Order together**.

**On the phone**

1. In the chat, tap the button with four small squares.
2. Tap **Order together**, then the business.

**What happens next:** a card goes into the chat: "Order together from Mama Ngozi Kitchen". Everybody there can open it. You hold the basket. The business is not told.

**To undo it:** open the basket and press **Cancel the basket**.

### Add, change or take out your items

**On the web**

1. On the card, press **Open basket**.
2. Press **Add my items**, or **Change my items** if you have some.
3. Use the plus and minus signs. To take an item out, bring it down to 0.
4. Press **Put my 2 in the basket**. The number is how many you chose. If you had items and bring all of them to 0, the button says **Take my items out**.

**On the phone**

1. On the card, tap **Open basket**.
2. Tap **Add my items**, or **Change my items**.
3. Use the plus and minus signs. An item marked "Choices: in their shop" cannot go in a basket. Order it on its own from the shop.
4. Tap **Put my 2 in the basket**.

**What happens next:** everybody sees your name, your items and the new total at once. Nothing is ordered yet and you pay nothing.

**To undo it:** press **Change my items** again, while the basket is open.

### Take out somebody else's item

Only the one who holds the basket can do this.

**On the web**

1. Open the basket.
2. Beside the item, press **Take out**.
3. Read the question, such as "Take out 1 × Chapman?", and press **Take it out**.

**On the phone**

1. Open the basket.
2. Under the person's name, tap **Take out** and the item's name.
3. Read the question and tap **Take it out**.

**What happens next:** the total goes down for everybody. The person gets a notification that you took it out, if their notifications are on.

**To undo it:** the person adds the item again.

### Choose pickup or delivery

Only the one who holds the basket can do this. If the business offers only one of the two, there is nothing to choose.

**On the web**

1. Open the basket. Under **How you get it**, press **Pickup** or **Delivery**.
2. For delivery, choose the **Delivery area**. The fee is beside each one.
3. For pickup from a business with more than one shop, choose the shop under **Pick up from**.

**On the phone**

1. Open the basket. Under **Pick-up or delivery**, tap **Pickup** or **Delivery**.
2. For delivery, choose the area.
3. For pickup from a business with more than one shop, choose the shop under **Pick up from**.

**What happens next:** the delivery fee joins the total. It is shared equally between the people who have items.

**To undo it:** choose again, any time before you place the order.

### Close the basket, or open it again

Close it before you place the order, so that nobody changes it while you do.

**On the web**

1. Open the basket and press **Close the basket**.
2. To let people change it again, press **Reopen**.

**On the phone**

1. Open the basket and tap **Close the basket**.
2. To let people change it again, tap **Reopen**.

**What happens next:** the card says "Closed for placing". Nobody can add or change their items. Closing orders nothing.

**To undo it:** press **Reopen**.

### Hand the basket to somebody else, or take it over

**On the web**

1. Open the basket. Under **Hand the basket to**, choose the person and press **Hand on**. Then press **Hand it on**.
2. If the one who held it has left, everybody sees **Take it over**. Press it to hold the basket yourself.

**On the phone**

1. Open the basket. Under **Hand the basket to**, tap the person, then **Hand it on**.
2. If the one who held it has left, tap **Take it over**.

**What happens next:** that person can now close it and place the order. You cannot any more. They get no notification, so tell them in the chat.

**To undo it:** ask them to hand it back.

### Cancel the basket

A cancelled basket cannot be opened again. Everybody's items in it are gone.

**On the web**

1. Open the basket and press **Cancel the basket**, then **Cancel basket**. **Keep it** changes nothing.

**On the phone**

1. Open the basket and tap **Cancel the basket**, then **Cancel basket**.

**What happens next:** the card says "Cancelled". The business is not told, because nothing was ordered.

**To undo it:** you cannot. Start a new basket.

### Place the order, and choose who pays

This sends a real order to the business, in your name. The business sees your name and phone number, and a note with each person's name and what they chose. You cannot change the basket or who pays after this.

**On the web**

1. Close the basket, then press **Place the order**.
2. Under **Who pays**, choose **I'll pay all** or **Each pays their share**. If the business cannot take each person's share in Taskiem now, you can choose only the first one, and a line says so.
3. For delivery, check the address. Your main saved address is there already: press **Change** for another saved one, or **Another address** to type one. With none saved, type the **Address**. **Landmark** and **A note for the business** are optional.
4. Check the total, then press **Place the order** with the amount.

**On the phone**

1. Close the basket, then tap **Place the order**.
2. Under **Who pays**, choose **I'll pay all** or **Each pays their share**.
3. For delivery, check the address. Your main saved address is there already. Tap it to choose another one, or to type one.
4. Check the total, then tap **Place the order**.

**What happens next:** the business gets one order from you. Your chat with it has the order too. The card in your friends' chat follows it: "Sent to the business", "Accepted by the business", "Waiting for payment", "On its way" and so on. No money has moved yet.

**To undo it:** ask the business to cancel it, in your chat with them.

### Pay your share, or pay for everybody

Often you pay only after the business accepts the order. Before that, there is no button to pay. When each pays, all the shares must be paid within 24 hours after the business accepts, or the order can lapse. If the business takes payment before it accepts, the 24 hours start when you place the order. Taskiem says this before you place the order. After the business accepts, the basket shows the time, such as "Pay your shares by 09:30 tomorrow.", and each person who owes gets a notification, if their notifications are on. There is no second reminder.

**On the web**

1. Open the basket.
2. If each pays, press **Pay my share**. If you pay all, press **Pay for the order**.
3. To pay for somebody who has not paid, press **Pay**, their name and **share**. Only the one who placed the order has this.
4. Press the link that comes, such as **Open the pay page for my share**. Pay on that page.

**On the phone**

1. Open the basket.
2. Tap **Pay my share** or **Pay for the order**. The pay page opens.
3. To pay for somebody who has not paid, tap **Pay**, their name and **share**, under their items.

**What happens next:** the money goes to the business, not to your friend and not to Taskiem. The basket then says **Paid** beside your items. A share in a basket is paid on the pay page. **Pay from my wallet** is not there for it.

**To undo it:** you cannot take a payment back yourself. Ask the business.

### Ask each person to pay you back

You can do this when you placed the order with **I'll pay all**, even before you have paid the business. Taskiem only sends the cards. It does not take the money from anybody.

**On the web**

1. Open the basket and press **Send each their share**.
2. If you never saved your bank account, type the **Bank**, **Account number** and **Name on the account**. Check them well: this is where your friends send the money.
3. Press **Send each their share** again.

**On the phone**

1. Open the basket and tap **Send each their share**.
2. If you never saved your bank account, type the bank, the 10-digit number and the name.
3. Tap **Send each their share**.

**What happens next:** each person gets a **Your share** card with their amount and your account. The basket says "share card sent" beside them. They pay with their bank app, or from their Taskiem wallet if the card offers it. See Your share, asking a friend to pay you back (`people/your-share`).

**To undo it:** delete the card for everyone within 24 hours.

## Every setting

There is nothing to set up. You cannot set a time for a basket to close. If your bank account is saved in **Settings** on **You**, the share cards use it. See Your bank account (`you/your-bank-account`).

## Messages it sends

- **When you start a basket:** the card is a message in the chat, so the others get the usual notification for that chat.
- **When you send share cards:** the same.
- **When the one who holds the basket takes your item out:** you get a notification.
- **When the business accepts and each pays their share:** each person who owes gets a notification with the amount and the time to pay by.
- **While people add items, or when the basket is closed, handed on, cancelled or placed:** no notification. People see it when they open the chat.
- **When the business declines or sends the order:** only the one who placed it is told, in their chat with the business. The others see it on the card.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Order together once you are chatting: after they accept your message, or you accept theirs." | One of you has not accepted the other's first message. | Accept it, or wait until they do. |
| The business is not in the list | You have no chat with it. | Open it in **Discover** and press **Chat**, or use its link. Then start the basket. |
| "They do not take orders in the app right now. Ask them in a chat with them." | The business closed its orders. | Ask it in your chat. |
| "Only the person holding the basket can do this. Ask them, or ask them to hand it to you." | Somebody else holds the basket. | Ask them. |
| "This basket is closed: ask the person holding it to reopen it." | It is about to be placed. | Ask them to press **Reopen**. |
| "Only 3 of Moi moi left, with what the others want." | The others already chose some of the last ones. | Choose fewer. |
| "Before it can be placed", or a line such as "Choose one of the areas they deliver to." | Something is missing, sold out or no longer sold. | Do what the line says. Take out what is sold out. |
| "Write the address to deliver to." | The address is empty. | Type it. |
| "Prices or delivery changed since you looked: check the basket and place it again." | The business changed a price or a fee. Nothing was ordered. | Look at the new total, then place it again. |
| "Add your phone number first: the business needs it for your order." | Your account has no phone number. | Add it under **Settings** on **You**, or hand the basket to somebody who has one. |
| "… can't take each person's share in the app, so you pay for everyone." | The business has not connected card payments in Taskiem, or they stopped working. | Choose **I'll pay all**, then send each their share. |
| "You pay once the business accepts the order." | It has not answered yet. | Wait. The card changes when it accepts. |
| "Something went wrong on our side." when you press **Pay my share** | It can be that the business's card payments stopped working after you placed the order. No money left you. | The one who placed the order asks the business to cancel it. Then start again with **I'll pay all**. If the business says that its card payments work, try once more. If it fails again, open **Settings** on **You**, go to **Help**, and ask a person at Taskiem. |
| "Each pays their own share of this order: pay from the basket in your chat or group." | You pressed **Pay** in **Orders** for an order where each pays. | Open the basket in the chat and press **Pay my share**. |
| "This order can't be paid in the app. They will tell you how to pay." | The business has no payment in Taskiem. | Pay as the business tells you in your chat with it. |
| "Paid after the order closed", and the business sends it back | Your share came after the order had lapsed or been cancelled. | Your money is with the business, and it must send it back. The one who placed the order writes to it. If it does not send it back, ask a person at Taskiem: **Settings** on **You**, then **Help**. Nobody can promise that the money will come back. |
| "Not paid in time: the order lapsed" | Not all the shares were paid in time. | What was paid is for the business to send back. Start a new basket. |
| "The price changed: the placer confirms it with the business" | The business set a new price. | The one who placed it answers in their chat with the business. |
| "This basket's order is being placed." | Somebody is placing it now. | Wait a moment and look again. |
| No network when you pressed **Place the order** | You cannot tell if it went. | Do not start a new basket. Open this one again. If it shows an order number, the order went. |

### How many

| Limit | How many |
| --- | --- |
| Different items one person can add | 20 |
| Different items in the whole basket, each person's counted apart | 50 |
| Of one item | 1 to 99 |
| Letters in the note for the business | 500 |
| Smallest share you can pay or send | ₦1 |

## What it does not do

- It does not order from two businesses at once.
- It does not move money between friends.
- It does not hold an item for you. Somebody else can buy the last one before you place the order.
- It does not close by itself, or at a set time. It stays open until the one who holds it closes, places or cancels it.
- It does not remind anybody to add items. It tells people once that it is time to pay, and not again.
- The business never sees your chat or your group. It does see everybody's name and items.
- A basket card cannot be forwarded to another chat.

## Questions people ask

**How is the delivery shared?** Equally between the people who have items. With ₦1,000 delivery and two people, each has ₦500. If it does not divide exactly, the one who placed the order has the last kobo.

**One person does not want to pay. What now?** The one who placed the order can pay that share. Between friends, Taskiem cannot make anybody pay.

**I left the group. What about my items?** They are taken out when the basket is closed or placed, if you are no longer there.

**Can I add something after the order was placed?** No. Ask the business in the chat, or make a new order.

**Do the others need a wallet?** No.

## Related

- Order in a chat (`you/order-in-a-chat`): order alone.
- Your share, asking a friend to pay you back (`people/your-share`): the cards that ask for money back.
- Pay from my wallet (`you/pay-from-my-wallet`): pay an order or a share card from your Taskiem wallet.
- Your orders (`you/your-orders`): follow an order you placed.
- Chat in a group (`people/chat-in-a-group`): the chat the basket lives in.
