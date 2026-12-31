---
id: shop/ratings
title: Ratings
area: shop
also_called: [reviews, stars, feedback, customer comments, testimonials, bad review, remove a review, fake review, rate your order, rate your booking]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin, shift_manager, cashier]
needs: [orders]
on: [web, phone]
sources: [api/ratings.go, api/server.go, api/auth.go, engine/discover/ratings.go, engine/db/migrations/01495_ratings.sql, mobile/lib/chat/ratings_page.dart, mobile/lib/chat/rating.dart, mobile/lib/chat/my_chat.dart, mobile/lib/chat/market.dart, mobile/lib/screens/signed_in.dart, web/src/pages/OrderCard.tsx, web/src/pages/PersonChats.tsx, web/src/lib/orderCard.ts]
verified: 983da2648
---

# Ratings

## What it is

People who ordered or booked with you in Taskiem can give stars, from 1 to 5, and write a few words. **Ratings** shows you what they said. You cannot change or hide a rating, but you can report one that breaks the rules.

## When to use it

- You want to know if customers are happy.
- You want to see which item gets low stars.
- Someone wrote insults, or a rating that is not about your business.

## Words you will see

- **Your service**: the average of the stars people gave your business.
- **Stars only, no name**: this person gave stars and no words. Taskiem does not tell you who it is.
- **Report**: ask Taskiem to look at a rating.
- **Hidden while Taskiem looks at it**: you reported it, and nobody else sees it for now.
- **Taskiem kept it**: Taskiem looked, and it shows again.
- **Removed by Taskiem**: Taskiem took it away.

## Where to find it

- **Phone:** open **Settings**. Under **Customers**, tap **Ratings**.
- **Web:** there is no page for the business. Use the app. Customers can rate an order on the web.
- **Chat:** you cannot ask Taskiem for your ratings by typing.

## Who can use it

An owner, an admin, a shift manager and a cashier can read and report ratings. Other staff do not see **Customers** in Settings.

The **Orders** part must be on for people to order from you. An owner turns it on in **Settings**, under **What your business uses**, on the web.

Customers can rate only when they have a Taskiem account and the order or booking is theirs in it. Someone who ordered on your page without an account cannot give a rating here. The Taskiem app's Discover, where others see your stars, may not be on yet for every business.

## How to

### Read your ratings

**On the web**

There is no page for this. Use the app.

**On the phone**

1. Open **Settings** and tap **Ratings**.
2. At the top, see your average and how many ratings you have.
3. Under **Newest first**, read each one. You see the stars for your business, the words, and the stars for each item.

**What happens next:** the list shows your newest 100. It never says which order a rating is about. You get no message when a new one comes, so look here from time to time.

**To undo it:** nothing is changed.

### Report a rating

Report only what breaks the rules. A rating you simply do not agree with is likely to stay. Once you report it, you cannot take the report back.

**On the web**

You cannot do this on the web. Use the app.

**On the phone**

1. Open **Settings** and tap **Ratings**.
2. Tap **Report** under the rating.
3. Choose why: **Abusive or hateful words**, **Not about this order**, **Personal details in it**, **Spam or fake** or **Something else**.

**What happens next:** you see "Reported. Hidden while Taskiem looks at it". Nobody else sees it now, and it does not count in your average. A person at Taskiem looks at it. Then it is kept and shows again, or it is removed for good. You are told which.

**To undo it:** you cannot. You can report the same words and stars only once. If the customer changes the rating later, you can report it again. Taskiem gives no time for how long the look takes.

### If you are a customer: rate an order or a booking

You need the Taskiem app, or Taskiem on the web, signed in to your own account.

**On the phone**

1. Open your chat with the business.
2. A day after your order arrives, a card asks "How was your order?". Tap a star. For an order that was delivered or collected, you need not wait for that card: tap **Rate your order** on the order's card.
3. Give stars to each item, and to the business. You can leave some empty.
4. Write a few words if you like, up to 500 letters.
5. Tap **Send**.

**On the web**

1. Go to your own side, **You**, and open your chat with the business.
2. On the order's card, press **Rate your order**.
3. Choose the stars, write your words and press **Send**.

For a booking, press **Rate your booking** on the card "How was your booking?", which comes a day after. An order gets the same card.

**What happens next:** you see "Thanks. Your rating is sent". If you wrote words, the business sees them with your first name and the first letter of your surname, such as Chidi O. If you gave stars only, no name shows, not even to the business.

**To undo it:** in the app, tap **Change** on the card that says "You rated it". On the web, press **Change your rating** on it. You can change it for 30 days. You cannot delete it.

## Every setting

There is nothing to set up. Taskiem asks customers by itself, once for each order or booking, a day after it is delivered, collected or takes place. You cannot turn it off.

## Messages it sends

| Message | Who gets it | When |
| --- | --- | --- |
| "How was your order?" or "How was your booking?" | The customer, as a card in their chat with you | A day after, once only |
| "A rating you reported stays" | You | Taskiem kept it |
| "A rating you reported was removed" | You | Taskiem removed it |

If the customer has blocked you, the card is not sent.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "No ratings yet" | Nobody has rated you. Or your customers order on your page without a Taskiem account. | Invite customers to chat with you in the Taskiem app and to order there. |
| "Ratings didn't load" | The network failed. | Try again. |
| "Taskiem looked at this rating and kept it." | You reported it before. | You cannot report it again unless the customer changes it. |
| "Taskiem removed this rating already." | It is gone. | Nothing to do. |

If you are a customer:

| What you see | Why | What to do |
| --- | --- | --- |
| "You can rate this order once it has been delivered." | The business has not marked it delivered or collected. | Wait, or ask the business. |
| "You can rate this booking once it has taken place." | Its time has not come. | Wait. |
| "Orders can be rated for 30 days after they arrive." | More than 30 days have passed. | It cannot be rated now. |
| "A rating can be changed for 30 days." | You gave it more than 30 days ago. | It stays as it is. |
| "Give at least one star." | You chose no stars. | Tap a star first. |
| "Your words can be at most 500 characters." | You wrote too much. | Make it shorter. |
| "Taskiem removed this rating, so it cannot be changed." | It broke the rules. | You cannot rate that order again. |

## What it does not do

- It does not let you answer a rating. Write to customers in their own chat.
- It does not show which order a rating is about, or who gave stars without words.
- It does not take ratings for hires, spaces, tickets, classes or quotes.
- It does not show ratings on your shop page on the web.
- It does not include how customers rate a delivery. That is about the rider, and comes from a link in the delivery message. See Ordering from a shop page (`shop/what-customers-see`).

## Questions people ask

**Can I delete a bad review?**
No. You can only report one that breaks the rules.

**Who else sees my stars?**
People who look for you in Discover in the Taskiem app. Your average shows there once you have 3 ratings, and an item's average once the item has 3. An item's page also shows its 5 newest ratings that have words.

**Can someone who never bought from me rate me?**
No. Only a person with a finished order, or a booking that took place, can rate it, and only once for each.

**Why did my average go down when I see no new rating?**
A customer can change a rating for 30 days. The list shows changed ones as newest.

**Can I ask customers to rate me?**
Yes, ask them yourself. Taskiem sends its own card only once and has no button to send it again.

## Related

- Bookings (`shop/bookings`): to say if a customer came.
- Ordering from a shop page (`shop/what-customers-see`): the customer's side of an order.
- Checks by Taskiem (`shop/checks-by-taskiem`): how Taskiem looks at pages and reports.
- Be found in Discover (`shop/discover`): where others see your stars.
