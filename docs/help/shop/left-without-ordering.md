---
id: shop/left-without-ordering
title: People who left without ordering
area: shop
also_called: [left without ordering, abandoned order, abandoned cart, abandoned basket, follow up, follow-ups, remind customers, people who did not finish, unfinished order, come back, see who left, release follow-ups]
for: [owner, staff, customer]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [storefront]
on: [web, phone, chat]
sources: [web/src/pages/StorefrontLeft.tsx, web/src/pages/StorefrontForms.tsx, web/src/pages/Forms.tsx, web/src/pages/ChatAlerts.tsx, web/src/lib/left.ts, web/src/App.tsx, mobile/lib/chat/left_page.dart, mobile/lib/chat/alerts.dart, api/chat_followups.go, api/storefront_followups.go, api/forms_followup_wa.go, api/whatsapp_storefront.go, engine/publicweb/back.go, engine/publicweb/followup_wa.go, engine/publicweb/keepsdb.go, engine/forms/followup.go, engine/forms/left.go, engine/lang/messages/en.json, engine/db/migrations/01060_form_followups.sql, engine/db/migrations/01090_form_left_review.sql, engine/db/migrations/01110_form_followups_wa_own.sql]
verified: 498722b4b
---

# People who left without ordering

## What it is

Some customers open your order form, type their phone number, and leave before they send the order. Taskiem can send each of them one message with a link to finish. This is called a follow-up. A page called **Left without ordering** shows how many left, how many got the message and how many came back and ordered.

Example: Tola types her number on Ada's Kitchen's order form, chooses delivery to Yaba, then closes the page. Thirty minutes later she gets a text with a link. She opens it, presses **Finish my order** and sends the order.

## When to use it

- You want to win back customers who started an order and did not send it.
- You want to know how many people leave your order form.
- You got the card "Follow-ups held" and want to know what to do.
- You do not want your customers to get these messages.
- You are a customer who got such a message and want to finish the order, or to stop the messages.

## Words you will see

- **Follow-up**: the one message a person gets after leaving your order form.
- **Left without ordering**: people who typed a phone number or email on the form and did not send it. Somebody who only looked at the page is not counted.
- **Came back**: they ordered after they left.
- **Wait before the message**: how long after they leave the message goes.
- **Held**: no messages go out until you say so, because many people left at once.
- **Release follow-ups**: let the messages go again.

## Where to find it

- **Web:** **Storefront** in the menu, go down to **Forms**, find **Orders**, and press **Left without ordering**. For another page of yours, choose **Fronts**, then the page, and find the same link on its order form. If you sell with a form you made under **Forms**, open that form and look under **Sell with it**.
- **Phone:** when somebody left your form today, a card in **Today** and in your chat with Taskiem says so, such as "1 person left your order form today". Tap **See who left**. There is no other way to the page in the app. The same card shows in your chat with Taskiem on the web.
- **Chat:** type `follow ups on` or `follow ups off`. The page itself does not open in chat.

Each order form has its own **Left without ordering** page and its own settings.

## Who can use it

An owner or an admin of the business. Other staff who open the page see "You do not have access to this. An owner can give it to you, under Team." In chat they see "Your role in Ada's Kitchen does not include this. Ask an owner or an admin." They do not get the cards.

Shop pages, texts, emails and WhatsApp messages may not be on yet for every business.

Only order forms have follow-ups. Forms for bookings, questions, quotes, call-backs, hire and classes do not.

## How to

### Turn follow-ups on

**On the web**

1. Choose **Storefront**, go down to **Forms** and find **Orders**.
2. Press **Left without ordering**.
3. Turn on **Follow up people who leave without ordering**. You see "Follow-ups are on".
4. If you like, choose another time under **Wait before the message**.

Where Taskiem gives you an order form's link or its code for your website, there is the same switch, called **Keep people who leave without ordering**. The link beside it, **Who left, and the wait** or **See who has not ordered**, opens the page.

**On the phone**

1. On the card that says people left your form today, tap **See who left**.
2. Under **Following up**, turn on **Follow up people who leave**.

If follow-ups are off, nobody is counted, so there is no card. Turn them on in chat or in your phone's browser the first time.

**In chat**

Type `follow ups on`. If you have more than one order form, add the name of the page, such as `follow ups on for Snacks`. Taskiem answers "Follow-ups are on for Order now." and says how long it waits.

**What happens next:** within about a minute, your order form tells customers, under their phone and email: "If you leave before you send this, we may send you one message about this order, by text or email, with a link to finish it. You can stop these messages from that link." You cannot change or remove these words. From then on, people who leave are counted and get one message each. The texts count in your plan's texts.

**To undo it:** turn the switch off, or type `follow ups off`. A message already sent cannot be taken back.

### See who left

**On the web**

1. Open **Left without ordering** from your order form.
2. Read the three figures for this week: **Left without ordering this week**, **Followed up** and **Came back**.
3. Below them is each person who typed a number or an email in the last 7 days and has not ordered, with the time and what became of it, such as "Followed up by text".

**On the phone**

1. Tap **See who left** on the card.
2. The figures are at the top. Each person is under **People who left**.

**In chat**

The list is not in chat. The card in your chat with Taskiem gives the day's numbers, such as "1 was followed up · Order now".

**What happens next:** a person shows in the list soon after they type. Until the wait has passed, the web says "Has not ordered yet: they may still be filling it in" and the phone says "Not ordered yet". They count in the figures once the wait has passed. You see only the end of the phone number, or only the part of the email after the @. You see what they chose and the area. On a page that sells one product, you see how many items. For a long list, you see the first three things and how many more.

**To undo it:** nothing changes when you look.

### Change how long Taskiem waits

**On the web**

1. Open **Left without ordering** from your order form.
2. Choose a time under **Wait before the message**. You see "Saved".

**On the phone**

1. Tap **See who left** on the card.
2. Tap **Wait before the message** and choose a time.

**In chat**

Not in chat.

**What happens next:** the new time counts for everybody who has not had a message yet, also those who left already.

**To undo it:** choose the old time again.

### Let messages go again when they are held

If far more people than usual leave your form at once, Taskiem holds the messages. They may not be real buyers, and each text counts in your plan. You get a card, "Follow-ups held on Order now".

**Look before you release.** Everybody who is waiting gets a message, and you cannot take it back.

**On the web**

1. Open **Left without ordering** from the card or from your order form.
2. Look at the list. Do they look like real buyers?
3. If they do, press **Release follow-ups**. You see "Follow-ups released".

**On the phone**

1. Tap **See who left** on the card.
2. Under **Follow-ups held**, tap **Release follow-ups**.

**In chat**

Not in chat. Use the **See who left** button on the card.

**What happens next:** those who are waiting get their message, except people who left too long ago. If you do nothing, nobody gets one, and after about a day it is too late for those people.

**To undo it:** you cannot hold them again yourself. To stop messages, turn follow-ups off.

### Stop follow-ups

**On the web**

1. Open **Left without ordering** from your order form.
2. Turn off **Follow up people who leave without ordering**. You see "Follow-ups are off".

**On the phone**

1. Tap **See who left** on the card.
2. Turn off **Follow up people who leave**.

**In chat**

Type `follow ups off`, or `follow ups off for Snacks` for one page's form.

**What happens next:** no more messages go out, not even to people who are waiting. Your form keeps nothing of people who leave, so they are no longer counted either. The words about it go from the form.

**To undo it:** turn it on again. People who left while it was off are not known.

### Finish an order you left, as a customer

**On the web**

1. Open the link in the message.
2. Press **Finish my order**. The order form opens.
3. Check what is in the order. What you chose is there, with how many. If you had picked a size or an extra, pick it again. Something the business no longer sells is left out.
4. Type your name, phone and address again, and send the order.

**On the phone**

Open the link in your phone's browser and do the same.

**In chat**

A WhatsApp message has the same link. The order is finished in the browser, not in the chat.

**What happens next:** your order goes to the business as any other order. The link works once and for 7 days. After that you see "This link has been used already or is more than 7 days old." You can still order from the business's page.

**To undo it:** if you have not sent the order, close the page. Nothing is ordered until you press **Send order**.

### Stop these messages, as a customer

**On the web**

1. Open the link in the message.
2. Press **Stop these messages**. You see "You will get no more messages like this from Ada's Kitchen."

**On the phone**

Open the link in your phone's browser and do the same.

**In chat**

If the message came on WhatsApp, reply `STOP` there.

**What happens next:** that business does not send you such a message again. Messages about orders you do send still come. The business is not sent a message about it, but its list says "they stopped your messages".

**To undo it:** there is no button to start them again.

## Every setting

### Follow up people who leave without ordering

- **What it does:** sends one message to each person who types a phone number or email on this order form and leaves.
- **Choices:** on or off.
- **Starts as:** off. On a **One product** page's order form it starts on.
- **When you change it:** it saves at once. Turning it off also ends a hold.
- **Who can change it:** an owner or an admin.
- **Where:** web: your order form, **Left without ordering**, or **Keep people who leave without ordering** beside the form's link. Phone: **See who left**, under **Following up**, where it is called **Follow up people who leave**. Chat: `follow ups on` or `follow ups off`.

### Wait before the message

- **What it does:** says how long after they leave the message goes.
- **Choices:** 10, 15, 20 or 30 minutes, or 1, 2, 4, 12 or 24 hours.
- **Starts as:** 30 minutes.
- **When you change it:** it saves at once and counts for everybody not yet messaged.
- **Who can change it:** an owner or an admin.
- **Where:** web: **Left without ordering**. Phone: **See who left**, under **Following up**. It shows only when follow-ups are on.

### Also follow up on WhatsApp from my number

- **What it does:** sends the follow-up on WhatsApp from your business's own number, and by text when WhatsApp cannot take it.
- **Choices:** on or off.
- **Starts as:** on, once it shows. It shows only when you have connected your own WhatsApp number and Meta, the owner of WhatsApp, has approved the message. Until then the page says "To follow up on WhatsApp too, connect your own WhatsApp number under Settings > WhatsApp number."
- **When you change it:** it counts for all your order forms, not only this one. If Meta approved the message as marketing, only customers who tick "Send that message on WhatsApp instead (reply STOP there to stop)" on your form get it on WhatsApp.
- **Who can change it:** an owner or an admin.
- **Where:** web: **Left without ordering**. Phone: **See who left**, under **Following up**.

## Messages it sends

| Who gets it | How | When | What it says |
| --- | --- | --- | --- |
| A person who typed a phone number and left | A text | Once, after the wait | "Ada's Kitchen: You started an order for Jollof rice (3 items) and did not finish. Finish it here:", then the link and "(you can stop these messages there)" |
| A person who typed only an email and left | An email, "Your order with Ada's Kitchen" | Once, after the wait | The same, and how to stop the messages |
| A person who typed a phone number, when WhatsApp follow-ups are on | WhatsApp, from your own number | Once, after the wait | The same order and link |
| A customer who replies STOP on WhatsApp | WhatsApp | At once | "You will get no more messages like this from Ada's Kitchen." |
| An owner or an admin | A card in **Today** in the app, and in your chat with Taskiem | On a day when somebody left | "3 people left your order form today", and how many were followed up |
| An owner or an admin | The same kind of card | When messages are held | "Many people left it at once, so no more messages go out until you release them." |

The cards are not sent as texts or emails.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "You do not have access to this. An owner can give it to you, under Team." | Ask an owner or an admin. |
| "Nobody has left this form without ordering in the last 7 days." | Check that follow-ups are on. If they are, nobody has left. |
| "Nobody is kept while this is off." | Turn on **Follow up people who leave without ordering**. People who left before that are not shown. |
| "Which order form: Order now? Say follow-ups on for and its name." | You have several order forms, or the name does not match. Type the name of the page after `for`. When two buttons say the same, Taskiem names their pages. |
| "Your page has no order form yet. Say turn on orders first." | You have no order form yet, so there is nobody to follow up. Type `turn on orders`, or set one up on the web under **Storefront**, **Forms**. Then type `follow ups on` again. |
| "Follow-ups are on already for Order now." | Nothing to do. |
| "Not followed up: they had a message today already, or the day's follow-ups were used" | Nothing to do. They are not messaged later. |
| "Not followed up: they stopped your messages" | The customer asked for this. You cannot change it. |
| "Not followed up: this month's follow-ups on your plan are used" | Wait for next month, or look at your plan. |
| "Not followed up: too long ago" | The messages were held for too long. Release them sooner next time. |
| "Not followed up: the message could not be sent" | Nothing to do. The number or email may be wrong. |
| "this form sells nothing, so it follows up no one" | The form you made under **Forms** does not sell anything. Sell something with it first. |
| A customer sees "The order form this link opens is no longer on Ada's Kitchen's page." | You turned the order form off. Turn it on again if you want them to finish. |

## What it does not do

- It does not show you the full phone number or email, so you cannot call the person.
- It does not send a second message about the same order.
- It does not let you write the message yourself.
- It does not count people who leave before they type a phone number or an email.
- It does not keep the customer's name, address or notes. It keeps how to reach them and what they chose.
- It does not keep a person in the list for longer than 7 days after the message.
- It does not send more than 50 follow-ups a day for one order form, or 100 a day for your business. Your plan may also have a limit for the month.
- It does not hold stock for the person.

## Questions people ask

**Does it cost me money?** Each text counts in your plan's texts. A WhatsApp message counts in your plan's WhatsApp messages.

**Can I send them a discount?** No. The message is the same for every business.

**A customer gave a phone number and an email. Which one is used?** The phone number.

**Will somebody who ordered still get the message?** No. When the order is sent within the wait, nothing goes out.

**Why does the list say only "Your order form, to Yaba"?** They typed their phone number before they chose any product.

**Is the customer told before?** Yes. The order form says it under their phone and email.

**Can I turn it on for one page and off for another?** Yes. Each order form has its own switch. Only the WhatsApp choice is for all of them.

## Related

- Order forms on your page (`shop/order-forms`): set up the form that customers leave.
- Ordering from a shop page (`shop/what-customers-see`): what a customer does from start to end.
- More pages (`shop/more-pages`): the other pages of your shop, such as a One product page.
- WhatsApp number (`settings/whatsapp-number`): connect your own number.
- Plans and limits (`settings/plans-and-limits`): the texts and messages in your plan.
