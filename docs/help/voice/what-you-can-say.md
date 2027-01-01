---
id: voice/what-you-can-say
title: What you can say
area: voice
also_called: [voice commands, what can I say, words to say, examples, say a sale, say stock, say expenses, who owes me by voice, invoice by voice, order by voice, undo that, same for, no it was 3, open a page by voice, ask by voice, school fees by voice]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, cashier, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin, shift_manager, cashier, builder, operator]
needs: []
on: [web, phone, chat]
sources: [api/voice_commands.go, api/voice_v2.go, api/voice_ask.go, api/voice_everyday.go, api/voice_named.go, api/voice_follow.go, api/voice_held.go, api/voice_undo.go, api/voice_tongues.go, api/voice_chat.go, api/chat_school_words.go, api/chat_office_find.go, engine/access/access.go, web/src/pages/Voice.tsx, web/src/lib/voice.ts, web/src/voice.tsx, mobile/lib/voice/voice_command.dart, mobile/lib/voice/voice_school.dart, mobile/lib/school/school_tab.dart, mobile/lib/voice/voice_mic.dart]
verified: 7906bc8cd
---

# What you can say

## What it is

This page is a list of sentences that work when you speak to Taskiem. Use them as patterns, and put your own things, names and amounts in.

You do not need special words. Say what happened, how many, and how much. Pidgin works for many of them: "I don sell 2 jollof rice 7,000 cash".

What happens next is one of four things:

| What you see | What it means |
| --- | --- |
| **Recorded** | It is in your books now |
| A question | Taskiem is not sure, or the thing is big. Nothing is recorded until you answer |
| **Send** and **Don't send** | It is ready. It goes only when you press **Send** |
| An answer | You asked something. Nothing was recorded |

## When to use it

- You have started to use voice and want to know what works.
- Taskiem kept your words as a note, and you wanted a sale or an expense.
- You want to correct the last thing you said without opening it.
- You want a figure or a page without looking for it in the menu.

## Words you will see

- "in cash", "by transfer", "on the terminal", "on credit": how the customer paid. If you say nothing, Taskiem takes a sale as cash.
- "Waiting for the transfer: it is matched when it comes.": you said the customer paid by transfer. Taskiem looks for the money when it arrives.
- "Kept under Wednesday 30 December": the sale was put on the day you said, not today.
- **Someone new**: the name you said is not one of your customers yet.
- "Not recorded: it has not happened": you said a plan, such as "I will sell…". It is kept as a note.
- **Continue in chat**: go on with this question by typing in the Taskiem chat. You see it only when the chat can go on with it.

## Where to find it

- **Web:** press **Say it** at the bottom of the menu at the side.
- **Phone:** hold the round microphone in the middle of the bar at the bottom, or tap it and choose **Talk**.
- **Chat:** send a voice note to Taskiem on WhatsApp or Telegram. You can type the same sentences.

## Who can use it

Everyone who has the microphone can speak. What gets recorded depends on your role:

| What you say | Who can |
| --- | --- |
| Sales and stock | Owner, admin, shift manager, cashier, builder |
| Money in, money out, spending, debts, invoices | Owner, admin, shift manager, operator |
| Accept, move or cancel an order, give it to a rider | Owner, admin, shift manager, cashier |
| School payments and fee reminders | Owner, admin, operator |
| Prices, products, staff, closing the shop | Owner, admin |
| Questions | Whoever may see that page. An approver cannot see the day's sales |
| Notes and reminders to yourself | Everyone |

If your role does not allow it, nothing is recorded, and Taskiem says so at once, such as "Your role here can't record sales: ask Ada. Nothing was recorded."

Voice may not be on yet for every business. See Talk to Taskiem (`voice/talk-to-taskiem`).

## How to

### Record a sale

| Say | What comes of it |
| --- | --- |
| "sold 3 jollof rice, 10,500" | 3 plates, ₦10,500, in cash |
| "sold 2 jollof rice" | Taskiem uses the price in your products |
| "sold 2 plates of jollof rice for 7,000 transfer" | The same, by transfer |
| "sold 2 parfait and 1 jollof rice for 8,500 POS" | Two things in one sale, on the terminal |
| "I don sell 2 jollof rice 7,000 cash" | A sale in cash |
| "sold 2 jollof rice on credit to Femi" | A sale, and Femi owes it |
| "sold 4 meat pie yesterday for 4,000" | A sale kept under yesterday |

**On the web**

1. Press **Say it** and say one of these.
2. Read the line at the bottom of the page.

**On the phone**

1. Hold the microphone and say it.
2. Let go, and read the line over the bar.

**In chat**

1. Send it as a voice note. The reply says what was recorded.

**What happens next:** the sale is in the day's figures. Stock goes down only for a thing that is in your products. If you sell something you keep in stock but not in your products, the answer says "Your stock of Fanta was not lowered" and what to say to take it off, such as "used 2 Fanta". If the item has no price there and you say none, Taskiem asks "How much were the 3 bottles of Fanta?" If you sell on credit to a name Taskiem does not know, it asks who that is.

**To undo it:** press **Undo** on the line, or say "undo that" within 10 minutes. The stock goes back.

### Add, count or take off stock

| Say | What comes of it |
| --- | --- |
| "received 20 bottles of Coke" | Adds 20 at once |
| "2 bottles of Coke spoil" | Takes 2 off at once |
| "lost 1 bottle of Coke" | Takes 1 off at once |
| "used 2 bottles of Coke" | Takes 2 off at once |
| "remove 2 bottles of Coke" | Shows the change, then asks. Say "spoil", "lost" or "used" to give the reason |
| "add 10 bottles of Coke" | Asks "Shall I do it?" first |
| "count Coke 30" | Shows 66 → 30, then asks. Use it after you count the shelf |
| "counted 30 bottles of Coke" | Sets Coke to 30 at once |
| "Coke remain 30 bottles" | Shows 66 → 30, then asks |
| "received 3 bags of onions from Mama Risi at 30,000" | Asks you to check, then adds 3 bags at ₦30,000 each |
| "received 3 bags of onions for 90,000" | The same: 90,000 is what all 3 cost |

**On the web**

1. Press **Say it** and say it.
2. If it asks, press **Answer** or **Check**, then **Yes**.

**On the phone**

1. Hold the microphone and say it.
2. If it asks, tap **Check**, then **Yes**.

**In chat**

1. Send it as a voice note. If it asks, tap **Yes**.

**What happens next:** the count changes. Goods you say came from a supplier go into your stock, but what you owe the supplier may not be written down. Check it under Suppliers (`stock/suppliers`). If you add, count or take off in a size Taskiem does not know, such as a carton of something you count in bottles, it asks how many are in one. Nothing changes until you say it again.

**To undo it:** press **Undo** on the line. It works until the item is counted again.

### Record money in and money out

| Say | What comes of it |
| --- | --- |
| "spent 5,000 on diesel" | ₦5,000 out, Diesel |
| "I bought fuel for 5,000" | ₦5,000 out, Fuel |
| "bought diesel 8,000" | ₦8,000 out, Diesel |
| "cash in 20,000" | ₦20,000 in, cash |
| "took 10,000 out of the till" | ₦10,000 out, cash |

Say "spent" first when you can. It is the clearest. If Taskiem asks about a supplier you did not name, do not press **Yes**: press **Just keep it**, and say it again with "spent" first.

**On the web**

1. Press **Say it** and say it.
2. Read the line at the bottom.

**On the phone**

1. Hold the microphone and say it.
2. Read the line over the bar.

**In chat**

1. Send it as a voice note.

**What happens next:** it is recorded at once. No money moves: this only writes down what you already spent or took. To pay somebody, see Pay by voice (`voice/pay-by-voice`).

**To undo it:** press **Undo** on the line, or say "undo that".

### Write down who owes you, and who paid

| Say | What comes of it |
| --- | --- |
| "Femi owes me 3,000" | A debt for Femi |
| "Femi paid me 1,000 cash" | Takes ₦1,000 off what Femi owes, oldest debt first |
| "Femi don pay 1,000 transfer" | Asks which of your accounts it went into |
| "how much is Femi owing me" | What Femi owes, each debt and the day it is due |
| "who owes me" | The total, and how many people |

**Before you say somebody paid:** the customer can get a receipt by SMS at once. Say the name clearly.

**On the web**

1. Press **Say it** and say it.
2. If the name is new, press **Answer**, then **Someone new**.
3. The first time, Taskiem can ask "How long do you give customers to pay what they owe?" Choose one, such as **7 days**.

**On the phone**

1. Hold the microphone and say it.
2. If it asks, tap **Answer** and choose.

**In chat**

1. Send it as a voice note, and tap an answer if it asks.

**What happens next:** the debt or the payment is recorded, and you see what the customer owes now. What you owe other people is not kept this way: "I owe Femi 2,000" becomes a note.

**To undo it:** press **Undo** on the line. If a receipt went to the customer, they get another SMS that says it was voided.

### Prepare an invoice, a balance or reminders

These wait for you. Nothing goes until you press **Send**.

| Say | What it prepares |
| --- | --- |
| "send Femi an invoice for 18,500" | An invoice to Femi |
| "invoice Femi 2 cakes at 5,000 and delivery 1,500" | An invoice of ₦11,500 |
| "send Femi what they owe" | A message with Femi's balance and a link to pay |
| "remind everyone who owes me" | Reminders to all your debtors |

**On the web**

1. Press **Say it** and say it.
2. Press **Check**, read what will go, then **Send** or **Don't send**.

**On the phone**

1. Hold the microphone and say it.
2. Tap **Check**, read it, then **Send** or **Don't send**.

**In chat**

1. Send it as a voice note.
2. Read the reply and tap **Send** or **Don't send**.

**What happens next:** if the customer is new, Taskiem first asks for a phone number or email. The rest is in Messages waiting to be sent (`voice/messages-to-send`).

**To undo it:** before **Send**, press **Don't send**. After it, a message cannot be called back.

### Work on an order

You can name an order by the customer's first name. If two orders fit, Taskiem asks which.

| Say | What comes of it |
| --- | --- |
| "how many orders came in today" | The number, and each order |
| "where is Kemi's order" | How far it is, and what is in it |
| "accept Ngozi's order" | Asks first. The customer is told |
| "Segun's order is ready" | Waits for **Send**. The customer gets a text message |
| "Segun has collected his order" | Waits for **Send**. This completes the order |
| "cancel Tolu's order" | Asks first. The customer is told |
| "give Ngozi's order to Musa" | Asks first, then offers it to that rider. Accept the order before you say it |

**On the web**

1. Press **Say it** and say it.
2. Press **Check** and read which order it is and who will be told.
3. Press **Yes** or **Send**.

**On the phone**

1. Hold the microphone and say it.
2. Tap **Check**, read it, then tap **Yes** or **Send**.

**In chat**

1. Send it as a voice note, then tap **Yes** or **Send**.

**What happens next:** the order changes. A refund can be asked for in the same way, and also waits for **Send**, but only for an order that was paid through Taskiem. Bookings can be named by the person's name too. An order on the E-commerce desk is not changed from here: Taskiem says who has it.

**To undo it:** before **Yes** or **Send**, choose **Just keep it** or **Don't send**. After that, there is no undo by voice. See Moving an order on (`orders/moving-an-order-on`).

### Record a school payment or remind families

For businesses that use **Schools**.

| Say | What comes of it |
| --- | --- |
| "Tunde Bello paid 40,000 cash for school fees" | Recorded, with a receipt number and what is left |
| "Ebube paid 100,000 transfer" | The same, by transfer |
| "who owes in JSS 1" | The total, and who owes the most |
| "Ebube's balance" | What one child owes, and how late |
| "today's collections" | The fees that came in today, cash and transfer |
| "remind Kemi Bello" | One reminder, waits for **Send** |
| "remind JSS 1" | A reminder to each family that owes in the class, waits for **Send** |

**On the web**

1. Press **Say it** and say it.
2. For reminders, press **Check**, read the message, then **Send**. If you leave them, they are on the **Voice** page under **Questions**.

**On the phone**

1. Hold the microphone and say it.
2. For reminders, tap **Check**, read the message, then **Send**. If you leave them, they are on the **School** tab under **Needs you**, and open as **Reminders not sent**.

**In chat**

1. Send it as a voice note. For reminders, tap **Send**.

**What happens next:** a payment is recorded at once. If your school asks for a second person to approve cash, it waits for them.

**To undo it:** a school payment that is recorded has no **Undo** here. One that still waits for approval can be taken back. Check the child's name and the amount before you speak.

### Ask a question or open a page

| Say | What you get |
| --- | --- |
| "how much did I make today" | Today's sales, against the same day last week |
| "how did we do this week" | Seven days of sales |
| "how much did we spend today" | What went out, by kind |
| "what sells most" | The five best sellers this week |
| "how many Coke do I have" | What is left in stock |
| "how much is jollof rice" | Its price, and how many are left |
| "who are my riders", "who is free among my riders" | Your riders, and who is free |
| "what is low in stock" | What is running out |
| "what did you record last" | The last thing Taskiem wrote down for you |
| "what bookings do I have today" | Today's bookings |
| "what did I say about the fridge" | Your notes about it |
| "open voice settings", "open payroll" | A button that opens the page. In chat, a link |

**On the web**

1. Press **Say it** and ask.
2. The answer is in the line at the bottom. Press **See it** for the whole answer, and a button to the page it came from.

**On the phone**

1. Hold the microphone and ask.
2. Tap **See** for the whole answer.
3. If you ask for a page the phone does not have, it says the page "is not in the phone app yet" and to open Taskiem in a browser.

**In chat**

1. Ask in a voice note. The answer is the reply.

**What happens next:** you only see an answer. Nothing is recorded. If you may not see something, Taskiem says so, for example "You can't see today's sales here: ask Ada".

**To undo it:** there is nothing to undo.

### Correct or undo the last thing you said

This works for your own words, up to 10 minutes back.

| Say | What it does |
| --- | --- |
| "undo that", "cancel that sale", "abeg cancel am" | Shows the last thing recorded and asks before it undoes it |
| "undo the sale of parfait" | Finds that one among the last things |
| "no, it was 3" | Changes how many. Asks if the total changes too |
| "it was 6,000, not 7,000" | Changes the amount |
| "it was transfer" | Changes how it was paid |
| "same for parfait" | The same sale again, for another thing in your products |
| "what did I just record" | Reads back your last few |

**On the web**

1. Press **Say it** and say it.
2. Press **Check**. Read the old and the new.
3. Press **Yes, undo** or **Yes, change it**.

**On the phone**

1. Hold the microphone and say it.
2. Tap **Check**, then **Yes, undo** or **Yes, change it**.

**In chat**

1. Send it as a voice note, then tap the button that starts with **Yes**.

**What happens next:** the old record is undone and the new one takes its place. You see both: "Recorded S-YNDSC3: 3 plates Jollof rice, ₦7,000 in cash. Before: 2 plates Jollof rice, ₦7,000 in cash."

**To undo it:** say "undo that" again for the new one. After 10 minutes, open it on the **Voice** page and press **Undo**.

## Every setting

There are no settings on this page. Three things that decide whether it records at once or asks you are in Voice settings (`voice/voice-settings`): **Record at once**, the big amount that always waits, and your languages.

Until you choose a big amount yourself, it is ₦100,000. After 30 sales in 90 days it becomes 10 times your usual sale.

## Messages it sends

Saying "Femi paid me 1,000 cash" can send the customer a receipt at once. If you undo it, they are told that the receipt was voided.

Accepting, moving or cancelling an order tells the customer, after you press **Yes** or **Send**. Invoices, balances and reminders go only after **Send**. Offering an order to a rider sends the rider a message, after **Yes**.

Nothing else on this page sends a message.

## If something goes wrong

| What you see | What it means | What to do |
| --- | --- | --- |
| **Kept as a note** | Taskiem did not hear a sale, money or stock in it | If it should be recorded, open it, press **Change the words** and put it like a sentence on this page |
| "How much were the 3 bottles of Fanta?" | You said no price, and it has none in your products | Say or type the total, such as 1,500 |
| "I did not follow “…”" | One word was not understood | Read the rest of the question. Press **Yes** only if it is right |
| "₦200,000 for generator: is that right?" | A big amount is checked before it is recorded | Press **Yes**, or the smaller amount if it heard wrong |
| "Who is Femi? They're not in your customers yet." | The name is new, or was heard wrong | Press **Someone new**, or the right name if it is offered |
| "Which one?" | Two things have that name | Tap the right one |
| "Accept order … first" | You gave a rider an order you have not accepted | Accept the order, then say it again |
| "Your stock of … was not lowered" | You sold something you keep in stock, but it is not in your products. The sale is recorded | Say the words it shows, such as "used 2 Fanta" |
| "How many bottles is 1 carton?" | You count it in bottles, and Taskiem does not know the size of a carton | Say it again in bottles, or send the size in the words it shows, then say it again |
| "Which order do you mean?" | Two customers with that first name have orders | Tap the right one. If two orders look the same, each also shows its amount and when it came |
| "I can't find an open order for Funke. Is it one of these?" | No open order has that name, or it was heard wrong | Tap the order if it is there. If not, look for it on the Orders page |
| "Add this product?" and you meant a sale | Taskiem took your sale for a new product | Do not press **Yes**. Say it again and begin with "sold" |
| "zobo is not in your products yet, so it has no price." | "same for" needs a price it knows | Say the whole sale with the amount |
| "Your role here can't …: ask" the owner | Your role does not allow it. Nothing was recorded | Ask a shift manager or the owner |
| "Order … was not changed. It is on the Desk with …" | Someone on the desk has this order | Answer it on the desk |
| "… can't be marked paid now: it is accepted." | You cannot say this order was paid here | Open the order and do it there |
| "I did not get all of that in Yoruba. Say it another way, or in English" | A word was not known | Say it again in simpler words, or in English |

**It put two things into one.** Undo it, and say each in a recording of its own. It helps to begin a note with the word "note", and to say the note last.

## What it does not do

- It does not pay a person because you said so. You confirm every payment yourself.
- It does not keep what you owe other people from words such as "I owe Femi 2,000".
- It does not record a plan. "I will sell 2 jollof rice for 7,000 cash tomorrow" is kept as a note.
- It does not reach back more than 10 minutes with "undo that".
- It does not record what you say in Yoruba, Hausa or Igbo at once. It always shows what it took and waits for your **Yes**.
- It cannot tell you who visited your shop page.

## Questions people ask

**Must I say "naira"?** No. "10,500" is enough.

**Must I say cash or transfer?** No. A sale with nothing said is taken as cash. Say "transfer", "POS" or "on credit" if it was not.

**Can I say yesterday's sale?** Yes. "sold 4 meat pie yesterday for 4,000" goes under yesterday.

**I said a name and it wrote another person.** Undo it, then say the full name. Taskiem tells you when it took a name for one that sounds like it.

**Can I add a product, a task or a reminder by voice?** Yes. "add product Meat pie 1,500", "tell Tunde to clean the freezer" and "remind me to buy diesel tomorrow" each ask "Shall I do it?" first.

**Can I invite staff by voice?** An owner or an admin can. "add Kemi as a cashier, her number is 08035550001" asks before it sends the invitation.

**Can I clock in by voice?** Yes. See Clock in and out (`team/clock-in-and-out`).

**Can my rider use these?** Riders have their own words. See Riders by voice (`voice/riders-by-voice`).

**Must I use exactly these words?** No. If Taskiem is not sure, it asks you or keeps your words as a note.

## Related

- Talk to Taskiem (`voice/talk-to-taskiem`): how to begin, and what to do when the microphone does not work.
- Questions and answers by voice (`voice/questions-and-answers`): answering, changing the words, and undoing.
- Messages waiting to be sent (`voice/messages-to-send`): what waits for **Send**.
- Pay by voice (`voice/pay-by-voice`): paying people, suppliers and bills.
- Notes by voice (`voice/voice-notes`): keeping and finding notes.
- Voice languages (`voice/voice-languages`): Pidgin, Yoruba, Hausa and Igbo.
- Voice settings (`voice/voice-settings`): recording at once, and the big amount.
- Words that work in the chat (`chat/words-that-work`): the same, typed.
- Recording sales (`stock/recording-sales`): sales by hand.
- Debtors (who owes you) (`invoices/who-owes-you`): the full list of debts.
