---
id: voice/customers-voice-notes
title: Customers' voice notes
area: voice
also_called: [customer voice note, play customer voice, customer sent audio, WhatsApp voice note from customer, order by voice note, answer their own questions at once, auto answer customers, customer dey ask wetin e owe, is my order ready, DELETE, delete my voice note, how long voice notes are kept, An order in their words, Make the order, A promise to pay in their words, parent voice note]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier]
who_can_change: [owner, admin]
needs: [orders, voice turned on]
on: [web, phone, chat]
sources: [api/voice_customers.go, api/voice_commands.go, api/customer_chat.go, api/customer_door.go, api/order_drafts.go, api/order_drafts_places.go, engine/voice/voice.go, engine/lang/messages/en.json, engine/db/migrations/01280_customer_voice.sql, web/src/pages/CustomerVoice.tsx, web/src/pages/CustomerChat.tsx, web/src/pages/PersonChats.tsx, web/src/pages/Voice.tsx, web/src/lib/customervoice.ts, mobile/lib/voice/voice_customers.dart, mobile/lib/chat/customer.dart, mobile/lib/chat/my_chat.dart]
verified: 983da2648
---

# Customers' voice notes

## What it is

Your customers can send you voice notes. Taskiem puts them in the customer's chat with you, writes down the words, and keeps the sound for a time so you can play it.

Some questions Taskiem answers for you at once: "Is my order ready?" and "wetin I owe?". It answers only from that customer's own orders and invoices. Everything else waits for you: an order, a complaint, "cancel it", "I have paid" or "I want my money back".

Example: Tayo sends Ada's Kitchen a voice note on WhatsApp: "I want 2 jollof rice, I will pick it up". Ada sees the words, and under them a card, **An order in their words**, "2 × Jollof rice · ₦7,000". She presses **Make the order**. Tayo gets his order number and how to pay.

**Nothing a customer says becomes an order by itself.** One of your people must press first. There is one exception: when you already sent the customer an order to confirm, their "yes" confirms it.

## When to use it

- Your customers prefer talking to typing.
- You cannot listen to a voice note where you are, and want to read it.
- You are tired of answering "where is my order?" all day.
- A customer asks you to delete a recording of their voice.
- You are a customer, and want to know what happens to your voice note.

## Words you will see

- **Voice note**: what the customer recorded. The words are under it, in quotation marks.
- **kept to 30 Jan**: the last day the sound can be played.
- **Answered at once**: Taskiem answered this one from the customer's own records. A few words of the answer are beside it. The whole answer is the next message.
- **An order in their words**: a card with the order Taskiem read in the voice note.
- **A promise to pay, in their words**: the same kind of card, for a parent at your school who says when they will pay.
- **Your own number**: a WhatsApp number that belongs to your business and is connected to Taskiem.
- **Voice minutes**: how much talk Taskiem can put in words for your business in a month.

## Where to find it

- **A customer's voice note, on the web:** choose **Chat**, then the customer, under **Customers**.
- **A customer's voice note, on the phone:** tap **Chats**, then the customer, under **Customers**.
- **The settings, on the web:** press the small tray beside **Say it**, then **Voice settings**. When voice is off, that tray is not there. Then, or any time, open **Settings**, then **Secrets & settings**, and press **Voice**. Go down to **Customers' voice notes**.
- **The settings, on the phone:** tap the round microphone in the bottom bar, then **Settings**, then **Customers' voice notes**. When there is no microphone, tap **Chats**, the three dots, **Settings**, then **Talking to Taskiem** under **Voice**.
- **Chat with Taskiem:** type `open voice settings` and open the link it sends. You cannot play a customer's voice note there.
- **If you are a customer:** your own chat with the business, on WhatsApp or in the Taskiem app.

## Who can use it

| What | Who |
| --- | --- |
| Read the words, play, make the order, delete the recording | An owner, an admin, a shift manager and a cashier. Also a role of your own that looks after orders or your shop |
| Change how long they are kept, and whether questions are answered at once | An owner and an admin. Also a role of your own that manages members |
| Record a parent's promise to pay | The owner. An admin does not have it, unless you give them a role that decides payment plans |
| Send a voice note, and delete your own | The customer |

Other staff see the settings but cannot move them. The page says "Those who manage the business change these." A sales person who works only the order desk does not see customers' chats.

Voice notes are taken in two places: on **your own WhatsApp number**, and in the **Taskiem app**. They are not taken on Telegram.

Voice and WhatsApp may not be on yet for every business. When voice is off for your business, a customer's voice note is not put in words. On WhatsApp you then see "Sent a voice note. Voice is off, so it can't be played here.", and the customer is asked to type it. In the Taskiem app you can still play it.

## How to

### Read and play a customer's voice note

**On the web**

1. In the menu, choose **Chat**, then the customer.
2. Read the words under the voice note.
3. To hear it, press the play button. Press it again to pause.

**On the phone**

1. Tap **Chats**, then the customer.
2. Read the words under the voice note.
3. To hear it, tap the play button.

**In chat**

You cannot play it by typing to Taskiem. Open the customer's own chat.

**What happens next:** nothing is sent to the customer because you played it. Listen to the sound when an amount or an address matters: the words can be wrong.

**To undo it:** there is nothing to undo.

### Make the order a customer said

The card shows for a voice note on your own WhatsApp number. In the Taskiem app there is no card: read the words and press **Start an order**.

A plain order reads best, such as "I want 2 jollof rice, I will pick it up" or "I want 2 jollof rice and 1 parfait, deliver to 12 Herbert Macaulay Way Yaba". Looser words may not give a card.

**On the web**

1. Under the voice note, read the card **An order in their words**: the items, the area and the total.
2. Play the voice note if you are not sure.
3. Press **Make the order**, then **Make it** in the box.
4. If the customer will pick it up and you have two or more shops for pickup, choose one under **Pick up from**. Then press **Make the order** again.

**On the phone**

1. Under the voice note, read the card **An order in their words**.
2. Tap **Make the order**.
3. If it asks **Pick up from**, choose the shop.

**In chat**

You cannot do this by typing to Taskiem. A customer on WhatsApp only sends the voice note.

**What happens next:** the card says the order is made, with its number. The customer gets a message with the order number, the items, the total and how to pay.

**To undo it:** open the order and cancel it.

### Change the order before you make it

Use this when something is wrong, or the card says "A line waits on a question". That means an item is out of stock, not clear, or something is missing. **Make the order** does not show until it is settled.

**On the web**

1. On the card, press **Change it**. The order opens above the box where you reply.
2. Add, remove or change items. Check how they get it and how they pay.
3. Press **Confirm**.

**On the phone**

1. On the card, tap **Change it**. The order opens above the box where you reply.
2. Put it right, then confirm it there.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the customer hears nothing while you change it. They get the message with the order number when you confirm.

**To undo it:** before you confirm, press **Drop**. After that, open the order and cancel it.

### Let a customer say yes to an order you sent

You can send a customer their order to check first. See Taking an order in a chat (`orders/taking-an-order-in-a-chat`). They can answer with a voice note.

**On the web**

There is nothing to press. When the customer says yes, the order is confirmed.

**On the phone**

There is nothing to press. When the customer says yes, the order is confirmed.

**In chat**

The customer sends a voice note such as "yes go ahead".

**What happens next:** the customer gets the order number, the total and how to pay. If they say more than yes, such as "yes but make it 5", nothing is confirmed: it waits for you. "No" waits for you too.

**To undo it:** open the order and cancel it.

### Record a parent's promise to pay

This is for schools. A parent says, for example, "I go pay half for Ebube on Friday, the rest next week". The card **A promise to pay, in their words** shows the amounts and the days. It shows for a voice note or a typed message, on your own WhatsApp number and in the Taskiem app.

**On the web**

1. Check the student, the amounts and the days on the card.
2. Press **Record the promise**. To ask the parent something first, press **Reply**.

**On the phone**

1. Check the card.
2. Tap **Record the promise**, or **Reply**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** the card says "Recorded as a payment plan". The plan is approved, and the family is told. Until you press, nothing is recorded and the parent is told nothing.

**To undo it:** it cannot be undone from the chat.

### Delete the recording of a customer's voice note

Do this when a customer asks you to.

**On the web**

1. In the customer's chat, press the arrow on the voice note, then **Delete the recording**.
2. A box asks "Delete the recording?" Press **Delete recording**.

**On the phone**

1. In the customer's chat, press and hold the voice note, then tap **Delete the recording**.
2. Tap **Delete recording**. To stop, tap **Keep it**.

**In chat**

You cannot do this by typing to Taskiem.

**What happens next:** nobody can play it again. The words stay in the chat. The line under it says "not kept". The customer is not sent a message.

**To undo it:** it cannot be undone.

### For customers: ask about your order or what you owe

These steps are for the person who buys.

**On the web**

1. Sign in to Taskiem, go to your own side, **You**, and open your chat with the business.
2. Press the microphone, **Record a voice note**. Say your question, press **Done**, then **Send**.

**On the phone**

1. Open your chat with the business in the Taskiem app.
2. Record a voice note with the microphone beside the box, and send it.

**In chat**

Send a voice note to the business's own WhatsApp number, as you do to anybody. Some that work:

| Say | You get |
| --- | --- |
| "Is my order ready?" or "where is my order" | Your last order, where it is, the total and what you paid |
| "abeg my food dey come?" | The same, in Pidgin |
| "how much do I owe you?" or "wetin I owe?" | Your invoices with something left to pay, and your orders that are not paid yet |
| "send me my invoice" | The same, with a link to pay |
| "How much I still owe for Ebube?", to your child's school | What is left to pay for that child, and when |

You can type the same words.

On WhatsApp you can ask and order in one voice note: "is my order ready? I want 2 jollof rice". You get the answer, and the business sees the order.

If you want to cancel, complain, ask for your money back, or say that you have paid, say so. A person at the business reads it and answers you. Keep a voice note under 1 minute.

**What happens next:** if Taskiem can answer from your own records, the answer comes at once. If not, your voice note goes to the business and somebody there answers you. In the Taskiem app you see "Sent to Ada's Kitchen: they answer this one themselves." On WhatsApp you are told nothing until they answer.

**To undo it:** you can delete the recording. See "For customers: delete your voice note" on this page.

### For customers: delete your voice note

**On the web**

1. Open your chat with the business, on your own side, **You**.
2. Press the arrow on your voice note, then **Delete the recording**.
3. Press **Delete recording**.

**On the phone**

1. Open your chat with the business.
2. Press and hold your voice note, then tap **Delete the recording**.
3. Tap **Delete recording**. To stop, tap **Keep it**.

**In chat**

On WhatsApp, type `DELETE` to the business. Your latest voice note there goes. To delete the one before it, type `DELETE` again.

**What happens next:** neither you nor the business can play it in Taskiem again. The words you said stay as a message. On WhatsApp you are told: "Deleted: your voice note of 3:04 pm, 7 Dec is gone. Its words stay as a message." The business sees "recording deleted by the customer". What is on your own WhatsApp stays there until you delete it yourself.

**To undo it:** it cannot be undone.

## Every setting

These are in **Voice settings**, under **Customers' voice notes**.

### Keep customers' voice notes for

- **What it does:** decides how long the sound of a customer's voice note can be played. After that the sound is deleted. The words stay.
- **Choices:** 30 days, 90 days or a year.
- **Starts as:** 30 days.
- **When you change it:** if you make it shorter, the voice notes you already have go sooner too. If you make it longer, those you have keep the time their customer was told. Each customer is told the new time with their next voice note, which is kept that long.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Customers' voice notes**, **Keep customers' voice notes for**; phone, **Customers' voice notes**, **Kept to play back**.

### Answer their own questions at once

- **What it does:** answers "is my order ready?", "where is my delivery?" and "what do I owe?" for you, spoken or typed. It uses only that customer's own records.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** off, every question waits for you. Orders and promises are still read. While voice is off for the business, the questions customers **type** are still answered as long as this is on. You can turn it off then too.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Customers' voice notes**, **Answer their own questions at once**; phone, **Customers' voice notes**, **Their own questions**.

### Pick up from

- **What it does:** says which of your shops the customer collects this order from.
- **Choices:** each of your shops that customers can pick up from.
- **Starts as:** nothing chosen. It shows only when the order is for pickup and you have two or more such shops.
- **When you change it:** the customer's message names that shop and its address.
- **Who can change it:** an owner, an admin, a shift manager or a cashier.
- **Where:** web, on the card, after **Make the order**; phone, **Pick up from**, after **Make the order**.

## Messages it sends

| To | Where | When | What it says |
| --- | --- | --- | --- |
| The customer | Their chat with you, on WhatsApp or in the app | Once, with their first voice note, and again if you make the time longer | "Voice notes you send are kept 30 days so Ada's Kitchen can play them back." It has your business's name and your number of days |
| The customer | The same chat | They ask about their order, and answering at once is on | "Your order AD-XPYJQ7 with Ada's Kitchen: at your door." Then the area, the rider's first name, the total, what is paid, and a link to follow it |
| The customer | The same chat | They ask what they owe | "You owe Ada's Kitchen ₦45,000." Then each invoice, what is left on it, and a link to pay |
| The customer | The same chat | They ask what they owe, and have an order not paid yet but no unpaid invoice | "You have no unpaid invoice with Ada's Kitchen." Then "Order AD-XPYJQ7: ₦10,500 not paid yet." |
| The customer | The same chat | They ask what they owe, and all is paid | "You owe Ada's Kitchen nothing now." |
| The customer | WhatsApp | They send a voice note while voice is off for you | "Ada's Kitchen can't play voice notes here. Please type your message." At most once an hour |
| The customer | The same chat | Their voice note is over a minute long | "That voice note is over a minute long, so it was not put in words. Ada's Kitchen can play it. For a quicker answer, say it again in shorter parts, or type it." At most once an hour |
| A parent | The same chat | They ask about another family's child | "I can answer about Ebube. For anything else, ask the school." |
| The customer | The same chat | You press **Make the order** | The order number, the items, the total and how to pay |
| The family | A message from the school | You press **Record the promise** | That the payment plan is approved, with a link |
| The customer | WhatsApp | They type `DELETE` | "Deleted: your voice note of 3:04 pm, 7 Dec is gone. Its words stay as a message." |

An answer in Pidgin comes when the question was in Pidgin.

Nothing is sent to a customer when you play a voice note, delete its recording, or change these settings.

## If something goes wrong

| What you see | What it means | What to do |
| --- | --- | --- |
| "Voice note · kept to 30 Jan · not put in words: this month's voice minutes are used up" | The month's minutes are finished | Play it and answer. To see the month's minutes, type `voice minutes` to Taskiem |
| "not put in words: it is over a minute long, so play it" | Only voice notes up to 1 minute are put in words. The customer was asked to say it in shorter parts or type it | Play it and answer |
| "it could not be put in words, so play it" | The customer said something, but the speech company did not answer that time | Play it and answer. Taskiem does not try it again |
| "nothing was heard in it" | No words came out. It may be silence or noise | Play it. If you cannot hear it either, ask the customer to send it again |
| "Sent a voice note. Voice is off, so it can't be played here." | It came on WhatsApp while voice was off for your business. The sound is not in Taskiem | The customer was asked to type it. To take voice notes, an owner or an admin turns on **Use your voice** in Voice settings |
| Only "Voice note", with nothing to play and no words | Very many voice notes were coming in on WhatsApp. The sound is not in Taskiem | Ask the customer to send it again or type it |
| "It could not be played." | The sound did not open | Check your internet and press play again. If the words are there, read them |
| "not kept" | The time is over, or somebody on your side deleted it | Read the words. The sound cannot come back |
| "recording deleted by the customer" | The customer deleted it | Read the words |
| "A line waits on a question: change it before it is made." On the phone, "change it first" | Something in the order is not settled | Press **Change it** |
| "The order was changed since you saw it. Look at it again, then make it." | Somebody changed it while you were looking | Read the card again, then press **Make the order** |
| No card under a voice note that is clearly an order | It came in the Taskiem app, it was longer than 1 minute, or the words were not plain enough | Press **Start an order** and write it down |
| "This promise is recorded already." | Someone recorded it before you | Nothing more to do |
| "This customer is no longer a guardian of the school's." | Their number is no longer on a student | Check the student's guardian first |
| A customer wants to cancel, complains, or says they have paid, and got no answer | Taskiem leaves these to you, so it does not answer them | Read it and answer the customer yourself. Nothing is cancelled or recorded until you do it |
| "Answered at once" under words that were not a question | The words sounded like a question about an order or a bill | Read it and answer the customer yourself |
| A customer asked what they owe and got no answer | They have an order that is finished with no payment written down, so Taskiem does not guess | Answer them yourself, and record the payment if you got it |

**If you are a customer and nobody answers:** somebody there has not read it yet. If you were asked to type your message, your voice note was not heard: type it.

**If you typed `DELETE` and got no answer:** no voice note of yours is kept there. The business sees the word as a message.

## What it does not do

- It does not make, change or cancel an order by itself, except for the "yes" to an order you sent.
- It does not take money. A customer pays from the link, and saying "I have paid you" records nothing: it waits for you to check.
- It does not recognise a voice. It knows the customer by their number or their Taskiem account.
- It does not tell one customer about another. "is my sister Bola order ready?" goes to you.
- When a customer asks where their order is, it answers about the latest one only. It leaves out orders older than 60 days, and those cancelled, declined or refunded.
- It does not put a voice note longer than 1 minute in words.
- It does not take customers' voice notes on Telegram, or on Taskiem's shared WhatsApp number.
- It does not record a voice note from you to a customer.

## Questions people ask

**Is the customer's voice sent anywhere?** Yes. To get the words, the recording goes to a speech company outside Taskiem. Some words go with it so they are written right: the names of your products and services, and that customer's own last order numbers. For a parent, their children's first names. No other customer's details are sent with it.

**Who can play it?** Your people who can open customers' chats. In the Taskiem app, the customer can play their own.

**How long is it kept?** 30 days, unless you chose 90 days or a year. Then the sound is deleted and the words stay in the chat.

**What if the customer sends STOP on WhatsApp?** What they wrote and said to your number is deleted from the chat, and the sounds with it. Orders already confirmed stay.

**Does it count in my plan?** Yes. Each voice note put in words counts in your month's voice minutes, together with what your own people say.

**Can I stop the answers but keep the voice notes?** Yes. Turn off **Answer their own questions at once**.

**Can I refuse voice notes from customers?** There is no switch only for that. Turning off **Use your voice** stops voice for the whole business, and then a voice note on WhatsApp cannot be played.

**I am a customer. Can the business hear me after I delete it?** Not in Taskiem. They can still read the words.

**The words are wrong. Can I correct them?** No. Play the voice note, and use **Change it** to put the order right.

## Related

- Chatting with customers (`orders/chatting-with-customers`): reading, answering and blocking customers.
- Taking an order in a chat (`orders/taking-an-order-in-a-chat`): the order slip, sending it to confirm, and the customer's yes.
- Your business's own WhatsApp number (`settings/whatsapp-number`): connecting the number customers write to.
- Customer chats settings (`orders/customer-chats`): your chat link, and answers when you are closed.
- Voice settings (`voice/voice-settings`): turning voice on, and the month's minutes.
- Your recordings (`voice/recordings`): what you and your staff say, and how long it is kept.
- When a customer asks you to erase their details (`settings/privacy-of-customers`): more than one recording.
- Plans and limits (`settings/plans-and-limits`): the voice minutes in your plan.
- Riders by voice (`voice/riders-by-voice`): what riders say, and what the customer is told.
