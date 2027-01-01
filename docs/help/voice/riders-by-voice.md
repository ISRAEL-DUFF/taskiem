---
id: voice/riders-by-voice
title: Riders by voice
area: voice
also_called: [rider voice note, say delivered, say picked up, "I don pick am", "I don reach", "I dey come", delivery by voice, tell the business by voice, Wrong one, WRONG, reply WRONG, Which one did you deliver, needs a photo, Take the photo, customer not home by voice, cash short, collected cash by voice, said by voice, dispatch rider talking]
for: [staff, owner]
who_can_see: [rider, owner, admin, shift_manager, cashier]
who_can_change: [rider, owner, admin, shift_manager, cashier]
needs: [storefront, voice turned on]
on: [web, phone, chat]
sources: [api/voice_riders.go, api/voice_riders_buttons.go, api/voice_commands.go, api/link_deliveries.go, engine/dispatch/said.go, engine/dispatch/dispatch.go, engine/dispatch/door.go, engine/dispatch/linked.go, engine/lang/messages/en.json, web/src/lib/ridervoice.ts, web/src/pages/RiderDeliveries.tsx, web/src/pages/Voice.tsx, web/src/pages/Dispatch.tsx, web/src/voice.tsx, mobile/lib/voice/voice_riders.dart, mobile/lib/voice/voice_news.dart, mobile/lib/voice/voice_command.dart, mobile/lib/chat/deliveries_tab.dart, mobile/lib/chat/order_view.dart, mobile/lib/main.dart]
verified: bdc756d52
---

# Riders by voice

## What it is

You carry orders for a business. Instead of tapping **Picked up** or **Delivered**, you say it.

Example: Musa rides for Ada's Kitchen. At the shop he sends a voice note, "I don pick am". Taskiem answers "AD-TYBNM5 picked up · Bola told". Bola gets a message that her order is on its way.

**What you say goes through at once, as a tap does.** The customer is told straight away. It has no undo. If you said the wrong thing, you can only tell the business.

## When to use it

- You are on the road and typing is hard.
- You are at the door with goods in your hands.
- You have more than one delivery and want to say which.
- The customer is not home, or gave you cash.
- Taskiem marked the wrong step.

## Words you will see

- **Step**: what happened to a delivery, such as picked up or delivered.
- **Told**: who got a message because of what you said.
- **Wrong one?** (web and phone) or `WRONG` (chat): tell the business that the step was wrong.
- **Delivered needs a photo**: the business wants a photo before the delivery counts.
- **Short**: the cash you got is less than what is due.
- **Said**: on a delivery, the words you said and who was told.
- **Said by voice**: what the business sees beside a step you spoke.
- **Neither**: in a question about which delivery, none of these.

## Where to find it

- **Chat:** the WhatsApp or Telegram chat where your deliveries come. Send a voice note there. This is all most riders need.
- **Web, if you have a business on Taskiem:** choose **Orders**, then **All linked orders**. The link always has that name. If you have deliveries, the page it opens has **Deliveries** at the top. Press **Say it** at the bottom of the menu.
- **Phone app, if you have a business on Taskiem:** hold the round microphone in the middle of the bar. Your deliveries are in the **Deliveries** tab.

## Who can use it

- **Any rider a business added**, once they have tapped the link in their SMS. You need no account and no app.
- **A rider with a business on Taskiem**, on the web and the phone too, for businesses linked with yours. Your owner, admins, shift managers and cashiers can say steps. Anybody else is told "You can't move deliveries here: ask the owner". The owner can do the step, or give you one of those roles.

Voice may not be on yet for every business. In chat, it depends on the business you ride for. If it switched voice off, you are told "Ada's Kitchen does not take voice notes, so nothing was changed", and **no step is taken**. Tap the button or type the step. On the web and the phone, no microphone shows when voice is off in your own business.

WhatsApp and Telegram may not be on yet for every business either.

## How to

### Say what happened

Say what has happened already. Use a few words. If you say "I have not picked it up" or "not at the door yet", nothing is changed and nobody is told.

| What happened | Say | Who is told |
| --- | --- | --- |
| You take an offer | "accept", "I'll take it", "I'll take the Yaba one" | The business |
| You do not want an offer | "I can't take it" | The business. It can go to another rider |
| You are going to collect the goods | "I dey come", "on my way" | The business |
| You have the goods | "picked up", "I don pick am" | The customer, with your name and number |
| You are at the door | "I'm outside", "I don reach" | The customer. If they still owe, they get the account number to pay into |
| You handed it over, and it was paid before | "delivered", "handed over", "I don deliver am" | The customer |
| You handed it over and took cash | "delivered, collected 10,500" | The customer. The cash is recorded |
| Nobody is there | "customer not home", "no one is answering", "customer is not picking the phone" | The customer and the business |

**On the web**

1. Open **Deliveries**, or one delivery's own page.
2. Press **Say it**, say the step, and press **Done**.

On one delivery's own page, what you say is for that delivery only.

**On the phone**

1. Hold the round microphone.
2. Say the step and let go.

**In chat**

1. Record a voice note in the chat where your deliveries come, and send it.

**What happens next:** Taskiem answers with the delivery's number, the step and who was told: "AD-NUA3Y2 at the door · Halima told". Read it every time. If the message could not go, it says "Halima was not told". Then tell the customer yourself, or ask the business to.

**To undo it:** you cannot. The message has gone. Use **Wrong one?**, or reply `WRONG` in chat.

### Say which delivery

If you have only one delivery at that step, you do not need to say which. If you have more, say one of these with the step:

- **The area:** "I don pick the Yaba one".
- **The customer's name:** "I don pick Tola's own".
- **The number:** "picked up AD-TYBNM5". The last part alone works too: "delivered NGS5TA".

To take one offer of many, say "accept the Yaba one" or "I'll take AD-NUA3Y2". To refuse one, say "I can't take the Yaba one".

**On the web**

1. If Taskiem asks, such as **Which one did you pick up?**, press the right delivery on the **Deliveries** page.
2. If it is none of them, press **Neither**.

**On the phone**

1. Tap the right delivery in the **Deliveries** tab, or **Neither**.

**In chat**

1. On WhatsApp, tap the delivery's number.
2. On Telegram there is no button. Say or type the step again with the number, as the message shows, such as `picked up TK-A1B2C3`.

**What happens next:** the step is taken for the one you chose. Until you answer, nothing is recorded and nobody is told.

**To undo it:** **Neither** records nothing. After you choose, it is a step like any other and has no undo.

### Say you collected cash

Count the money first. When you say cash, you are saying the order is delivered and paid.

**On the web**

1. Say "delivered, collected 10,500".
2. If it is not the amount due, Taskiem asks, such as "₦10,000 cash for AD-T7HDWF? ₦10,500 is due". Press the amount due with **all of it**, or the amount you said with **short**, or **Type it**.

If you say only "delivered", it asks "How much cash did you collect?".

**On the phone**

1. Say "delivered, collected 10,500".
2. If it asks, tap the right answer, or **Type it**.

**In chat**

1. Send a voice note: "delivered, collected 10,500", or "collected 10,500 from Bola".
2. If it asks, tap **all of it** or **short**. For any other amount, say or type it with the number, as the message shows, such as "AD-T7HDWF collected 9,000".

If you say only "delivered" and the order is not paid, it asks "How much cash did you collect for AD-TYBNM5?". Tap **all of it**, or send the cash you got in a new voice note.

**What happens next:** with the full amount you see "delivered, ₦10,500 cash recorded". The business counts it as cash you owe them until you hand it over.

**To undo it:** you cannot. If you got no cash, use **Wrong one?** or `WRONG`, and call the business at once.

### Say the cash was short

**On the web**

1. Say "delivered, collected 10,000 short", with what you really got.

**On the phone**

1. Say the same.

**In chat**

1. Say the same, or tap the amount with **short** when Taskiem asks.

**What happens next:** "₦10,000 collected, ₦10,500 is due · Ada's Kitchen told, nothing recorded". The delivery stays with you. **Call the business** and let them record the cash.

Until they do, the photo and **Cash received** are refused, so the full amount is never written down for you. If you say only "delivered", it asks again how much cash you collected, and nothing is recorded. Once the business has recorded the cash, take the photo, or say "delivered". If you now have all of it, say so with the amount: "delivered, collected 10,500".

**To undo it:** nothing was recorded. If you did not get less, press **Wrong one?**, or reply `WRONG` in chat, and the business is told.

### Take the photo the business asks for

Some businesses want a photo of the goods at the door. The delivery shows "A photo when you deliver" on the phone.

**On the web**

1. Say "delivered". You see **Delivered needs a photo**. It is **not** delivered yet.
2. Press **Take the photo**. A box opens with **Take the photo** and **Not yet**. Press **Take the photo** again.
3. If the box says how much cash this records, check that you really have all of it.

**On the phone**

1. Say "delivered". The line says it needs a photo.
2. Tap **Take the photo**. If the customer pays cash, it first asks if you took all of it.
3. Take the photo.

**In chat**

1. Say "delivered". Here it counts at once.
2. Taskiem asks for a photo. Take it and send it in the same chat.

**What happens next:** the delivery is finished and the business keeps the photo.

**To undo it:** in the box, before you take the photo, press **Not yet** and nothing is recorded. After the photo there is no undo.

### Tell the business a step was wrong

**On the web**

1. Press **Wrong one?** on the line that shows after you speak. Later, open the delivery and look under **Said**, or open what you said on the **Voice** page.
2. Press **Tell** and the business's name.

**On the phone**

1. Tap **Wrong one?** on the line, or on the delivery under **Said**.
2. Tap **Tell** and the business's name.

**In chat**

1. Type `WRONG` and send it. A voice note that says "wrong" does not work.

**What happens next:** "Ada's Kitchen was told". The business gets an alert with the delivery and the step, and puts it right. Nothing changes by itself, and the customer keeps the message they got. For something urgent, call the business as well.

**To undo it:** you cannot take it back. Call the business.

In chat, `WRONG` is for the last step you said in the last 30 minutes. Send it again and it goes to the step before that one. On the web and the phone you have 24 hours, and you choose the step.

### See what your rider said

This is for the business that gave the delivery.

**On the web**

1. Open **Orders**, then the order.
2. Under **Delivery**, read **The rider said**: the words, the time and who was told.

**On the phone**

1. Open the order and look at its delivery.

**In chat**

You get an alert only when something needs you: the customer is not home, the cash is short, or a step was wrong.

**What happens next:** if a step was wrong, call the rider, tell the customer yourself, and correct the order. You see your rider's words, but you cannot play their recording.

**To undo it:** a rider's step does not go back by itself.

## Every setting

There is nothing for a rider to set. The business chooses if it wants a photo, with **Ask riders for a photo at the door**. That is in Giving orders to riders (`desk/giving-orders-to-riders`). The business also turns voice on or off in Voice settings.

## Messages it sends

| Who gets it | When | What it says |
| --- | --- | --- |
| The customer | You said picked up | "Your order AD-NUA3Y2 is on its way with" your name and number |
| The customer | You said you are at the door | You are at the door. If they still owe, the account number to pay into |
| The customer | You said they are not home | "is at your door" and "could not reach you", with your number |
| The customer | You said delivered | It is delivered, and a link to rate it |
| The business | You said they are not home | An alert that you are at the door and can't reach the customer |
| The business | You said the cash was short | An alert with what you said and what is due |
| The business | You said a step was wrong | An alert such as "Musa says AD-TYBNM5's "at the door" was wrong" |

If you say "customer not home" many times, the message goes at most once in 10 minutes. In between, you see that they "were told a few minutes ago" and "No new message was sent."

## If something goes wrong

| What you see or hear | Why | What to do |
| --- | --- | --- |
| "Nothing was changed, and nobody was told: say the step once it is done." | You said it has not happened yet, or that you can't do it | Say the step when it is done. If you can't do it, call the business |
| "You said the cash for AD-T7HDWF was short" | You tapped **Cash received** or sent the photo after you said it was short | Call the business to record the cash. If you have it all now, say the amount |
| "I didn't catch a step in that. Say picked up, on my way, at the door, delivered or customer not home." | It heard no step | Say one of those, in few words |
| "Kept as a note" (web and phone) | It was not read as a step. Nobody was told | Say it again in the words above, or tap the step |
| "Not now: AD-TYBNM5 is not yours to pick up" | You have not accepted it yet, or it was taken back | Say "accept" first, or call the business |
| "Not now: the offer for AD-8XT9GF has passed" | You answered late | Call the business |
| "you took AD-8XT9GF already: call the business, and they give it to someone else" | On the web and phone, you said "I can't take it" after you accepted | Call the business |
| "Halima was not told: the message could not go." | The step is recorded, but the customer has no message about it | Tell the customer yourself, or ask the business to |
| "Nothing was marked for AD-8XT9GF yet." | You said you could not deliver. That is not done by voice, because the business needs the reason | Tap **Could not deliver** and choose why |
| "You have no offer to answer", "You have no delivery to pick up", "You have no delivery on its way" or "You have no delivery at the door" | Nothing you have fits that step | In chat, type `my deliveries` to see what is next |
| "is no longer open with you: nothing was changed" | It is finished or was taken back | Open **Deliveries** and see what is still with you |
| "is not paid yet: take the payment first" | The customer has not paid | Wait for the transfer, or say the cash: "delivered, collected 10,500" |
| "is paid already: there is no cash to collect" | The customer paid before | Take no cash. Say "delivered" |
| "was done already: nothing new was sent" | The step was taken before | Nothing |
| "were told a few minutes ago. No new message was sent." | You said "customer not home" twice within about 10 minutes | Call the customer yourself. The delivery stays at the door |
| "Already on its way" and a time | You said on my way after you picked it up | Nothing. The customer knows |
| "You have sent several voice notes just now. Please type your message." | In chat you may send about 20, then one every 10 seconds. **That step was not taken** | Tap the button or type the step |
| "That voice note could not be read: this month's voice is used up. Please type your step." | The business has no voice time left this month | Tap the button or type the step |
| "I could not hear any words in that voice note. Please type your message." | It was silent or too noisy | Say it again closer, or type it |
| "I could not understand that voice note. Please type your message." | It could not be put in words | Tap the button or type the step |
| "Nothing you said by voice in the last 30 minutes is left to put right." | You sent `WRONG` too late, or the step was tapped, not said | Call the business |
| An old question stays on the **Deliveries** page | You did not answer it, and a delivery it asks about is still at that step | Press **Neither** |

If your phone has no network, a voice note on WhatsApp waits in WhatsApp. On the web and the phone app, what you said waits and goes when the network is back.

## What it does not do

- It does not take back a step.
- It does not record that you **could not deliver**, or why. If you say it, Taskiem asks you to tap **Could not deliver** and choose why.
- It does not give a delivery back on the web or the phone after you accepted it. In chat, "I can't take it" does this before you pick up.
- It does not record cash that is short.
- It does not set you free, busy or off. Type `on`, `busy` or `off`.
- The business does not hear your recording. It reads your words.

## Questions people ask

**I said delivered by mistake. What do I do?** Reply `WRONG` in chat within 30 minutes, or press **Wrong one?** on the web or phone. Then call the business. The customer was told already.

**Can I speak Pidgin?** Yes. "I don pick am", "I dey come", "I don reach" and "I don deliver am" all work.

**Do I need the app?** No. A voice note on WhatsApp or Telegram is enough.

**Does the customer hear my voice?** No. They get a written message.

**Is my recording kept?** In chat, Taskiem reads your voice note and does not keep the recording. The business keeps your words on the delivery. On the web and the phone, the recording is kept in your own business, like everything you say there.

**Whose voice time does it use?** In chat, that of the business you ride for. On the web and phone, that of your own business.

**It asks for a photo. Is it delivered?** On the web and phone, not until you take it. In chat, it is delivered already, and the photo is the proof.

## Related

- For riders (`desk/for-riders`): the same steps with buttons, money at the door, and being free or busy.
- Riders (`desk/riders`): for the business, adding riders.
- Giving orders to riders (`desk/giving-orders-to-riders`): for the business, offering deliveries and asking for photos.
- Talk to Taskiem (`voice/talk-to-taskiem`): the microphone on the web and the phone.
- Voice settings (`voice/voice-settings`): turning voice on or off.
- Your recordings (`voice/recordings`): what is kept, and for how long.
- Orders from linked businesses (`linked/orders-from-linked-businesses`): the page your deliveries are on.
