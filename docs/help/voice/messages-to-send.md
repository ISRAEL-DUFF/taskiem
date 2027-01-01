---
id: voice/messages-to-send
title: Messages waiting to be sent
area: voice
also_called: [send, don't send, send the messages, send all, message to check, held messages, invoice not sent, made not sent, reminder not sent, run, don't run, change first, waiting for send, send invoice by voice, voice reminders]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, operator, cashier, auditor]
who_can_change: [owner, admin, shift_manager, operator, cashier]
needs: []
on: [web, phone, chat]
sources: [api/voice_held.go, api/voice_commands.go, api/voice_chat.go, api/voice_v2.go, api/automation_words.go, api/chat_office_find.go, api/chat_school_words.go, engine/access/access.go, web/src/pages/Voice.tsx, web/src/lib/voice.ts, mobile/lib/voice/voice_list.dart, mobile/lib/voice/voice_command.dart, mobile/lib/voice/voice_school.dart]
verified: 7906bc8cd
---

# Messages waiting to be sent

## What it is

When you ask Taskiem by voice to send an invoice, a balance or a reminder, it prepares it and stops. You read it, then press **Send** or **Don't send**.

This gives you time to see a wrong name or amount before your customer does.

## When to use it

- You said "send Femi an invoice for 18,500" and want it to go.
- You prepared several messages while you worked, and want to send them together.
- You asked by voice for a reminder and changed your mind.

## Words you will see

- **Message to check**: a message is ready and waits for you.
- "made, not sent": the invoice is already in your invoices. Only its sending waits.
- **Will be made when you send**: nothing is made yet. It all happens when you press **Send**.
- **Held**: the word beside it in the list under **Everything**.
- **Run to check**: an automation you asked for waits for **Run**.

## Where to find it

- **Web:** press **Voice**, beside **Say it** in the menu at the side. They are at the top of **Questions**.
- **Phone:** tap the microphone, then **To sort**. They are under **Send or pay**. School reminders are also on the **School** tab, under **Needs you**.
- **Chat:** **Send** and **Don't send** are under the reply to your voice note.

## Who can use it

| Message | Who can send it |
| --- | --- |
| Invoices, balances and debt reminders | Owner, admin, shift manager, operator |
| School fee reminders | Owner, admin, operator |
| An order that is ready or collected | Owner, admin, shift manager, cashier |
| Running an automation | Owner, admin, builder, operator |

You see and send the ones you said. An owner or an admin can also send, change or stop what others said. An auditor can only look at them.

If the person who asked for an invoice may no longer send invoices, nobody can send it from here. Send it from the invoice's own page. If the invoice is not made yet, say it yourself.

Voice may not be on yet for every business. If it is not, you do not see the microphone.

## How to

### Send one message

Once it is sent, a message cannot be called back. An SMS also counts in your plan. Read the name and the amount first.

**On the web**

1. Open **Voice**, and press the message under **Questions**.
2. Read who gets it and how much it says. For an invoice, **See what it recorded** opens the whole invoice.
3. Press **Send**.
4. Read the line under **What I did**.

**On the phone**

1. Open **Voice**, on **Questions**.
2. Tap the message to read it, or tap **Send** under it.
3. Tap **Send**, and read what it says after.

**In chat**

1. Read the question, such as "Send Tolu the invoice for ₦3,000?"
2. Tap **Send**.

**What happens next:** the customer gets the invoice, the balance or the reminder. You see, for example, "Invoice INV-0014 sent to Tolu". If it says "Nothing went to" your customer, the message did not go. It still waits under **Questions**, so you can press **Send** again later.

**To undo it:** a message that is sent cannot be undone. If the invoice was wrong, see Changing or cancelling an invoice (`invoices/change-or-cancel-an-invoice`).

### Stop a message

**On the web**

1. Open the message under **Voice**, **Questions**.
2. Press **Don't send**.

**On the phone**

1. Tap **Don't send** under the message, or open it and tap **Don't send**.

**In chat**

1. Tap **Don't send**. The reply is "Not sent. It is kept in Taskiem."

**What happens next:** nobody is told. An invoice stays with your invoices as a draft, so you can still send it from there. For a balance or a reminder, nothing is made.

**To undo it:** you cannot press **Send** on it again. Send the draft invoice from its own page, or say the reminder again. If you do not want the draft invoice either, open the voice note and press **Undo this invoice**.

### Change it before it goes

**On the web**

1. Open the message.
2. Press **Change first**. On a school reminder it is **Change what I heard**: it changes the words you said, not the message.
3. Put your words right, such as "send Femi an invoice for 19,000".
4. Press **Read it**.
5. Read the new message, and press **Send**.

**On the phone**

1. Open the message.
2. Tap **Change first**. On a school reminder it is **Change what I heard**: it changes the words you said, not the message.
3. Put your words right, and tap **Read it**.
4. Read it again, and tap **Send**.

**In chat**

This is on the web and in the phone app. In chat, tap **Don't send** and say it again.

**What happens next:** Taskiem reads the new words and prepares the message again. If an invoice was already made, the old one is cancelled and a new one is made with a new number.

**To undo it:** press **Change first** again, or **Don't send**.

You change what you said, not the wording of the message. To write your own words on an invoice, open the invoice itself.

### Send several together

**On the web**

1. Open **Voice**, on **Questions**.
2. Press **Send the messages**. You see it when two or more wait.
3. Every message is checked. Uncheck the ones to leave for later.
4. Press the button that says **Send** and the number, such as **Send 2**.

**On the phone**

1. Open **Voice**, on **Questions**.
2. Tap **Send the messages**.
3. Tap a message to uncheck it.
4. Tap **Send** and the number.

**In chat**

This is on the web and in the phone app. In chat, tap **Send** under each reply.

**What happens next:** each checked message goes at once. The ones you left still wait. If one could not go, Taskiem says how many were sent, how many were not, and why. For an owner or an admin this list also has the messages other staff asked for, so read each one.

**To undo it:** messages that are sent cannot be called back.

### Run an automation you asked for

Say "run" and its name, such as "run Salary reminders". It does not start until you press **Run**. What it does depends on how it was made, so be sure you know before you run it.

**On the web**

1. Open it under **Voice**, **Questions**. The page says **Run to check**.
2. Press **Run**, or **Don't run**.

**On the phone**

1. Open **Run to check**.
2. Tap **Run**, or **Don't run**.

**In chat**

1. Tap the button under the reply to start it, or the other one to leave it.

**What happens next:** you see "Started Salary reminders. I will tell you when it finishes." It is never started by **Send the messages**. To ask later, say "did Salary reminders run". An automation that is not published yet cannot run: Taskiem tells you so and starts nothing.

**To undo it:** pressing **Don't run** starts nothing. After **Run**, what it already did cannot be undone from here.

## Every setting

There are no settings on this page. An invoice or a reminder said by voice always waits for **Send**. Turning on **Record at once** in Voice settings does not change that.

## Messages it sends

| Who gets it | What it says |
| --- | --- |
| A customer, after **Send** on an invoice | "Ada's Kitchen: Invoice INV-0014 from Ada's Kitchen: ₦6,500. See it and pay:" and a link |
| Each customer who owes, after **Send** on a reminder to everyone | "Ada's Kitchen: you owe ₦68,500 in all (INV-0002 ₦68,500). See them and pay:" and a link |
| A child's guardian, after **Send** on a school reminder | How much is left on the child's fees, the day it was due, and a link to the fees page |
| A customer whose order is ready | That the order is ready |

You can get a bell on the web in the evening if messages still wait. See Voice settings (`voice/voice-settings`).

## If something goes wrong

| What you see | What it means | What to do |
| --- | --- | --- |
| "Nothing went to Femi just now: too many messages to them this hour, or past your plan's SMS allowance. Try again later." | The message did not go. It still waits for you | Wait an hour and press **Send** again. If it still does not go, look at Plans and limits (`settings/plans-and-limits`) |
| "Nothing went: Taskiem has no phone number or email for Tolu. Add one, then Send." | There is nowhere to send it | Add the number or email to the customer, then press **Send** |
| "What is Tolu's phone number or email? The invoice goes there." | The customer is new, or has no contact | Type the number or email. Then the message waits for **Send** |
| "the invoice can't be sent as it is now; open it" | The invoice was changed, cancelled or sent in another place | Open the invoice and look |
| "who said it may no longer send invoices" | The person's role changed after they asked | Send it from the invoice's page |
| "your role can't send invoices: ask the owner" | Your own role may not send this now | Ask the owner or an admin |
| "it was sent already" | It was already sent | Do nothing. It does not go twice |
| "That one is already sorted. Open Voice in Taskiem to see it." | You tapped an old button in chat | Open **Voice** to see what was chosen |
| "Nothing went: messages to customers are not set up. Open the invoice and share its link." | The invoice is made, but no message went | Open the invoice and share its link yourself |
| "A run waits for its own Run tap." | An automation cannot go with the messages | Open it and press **Run** |
| "… needs inputs that cannot be entered here yet. Start it in Taskiem." | The automation needs details that voice cannot give | Start it on the web |
| "You cannot start runs in" your business | Your role may not run automations | Ask the owner or an admin |
| "Nobody owes in …, so there's no one to remind." | No family in that class owes, or the name was not known | Say the class or the child's name again |

**Who will get it, in chat?** For a reminder to everyone, the reply says how many people and how much they owe in all, then asks. It does not list their names.

## What it does not do

- It does not send by itself, however long you leave it.
- It does not call a message back.
- It does not let you choose a time for sending.
- It does not send more than 100 messages with one press of **Send the messages**.
- It does not pay anybody. A payment is not in this list to send: you open it and confirm it. See Pay by voice (`voice/pay-by-voice`).
- It does not hold a receipt. If you say "Femi paid me 1,000 cash", the receipt can go at once.

## Questions people ask

**I said it in the morning. Can I send it in the evening?** Yes. It waits for you.

**If I choose Don't send, is the invoice lost?** No. It is a draft with your invoices.

**Does the customer know about an invoice that waits?** No, not until you press **Send**.

**Can my cashier send an invoice by voice?** No. A cashier may not make invoices.

**Will pressing Send two times send it two times?** No.

**Who does "remind everyone who owes me" go to?** Everyone Taskiem has as owing you, and has a contact for. The message shows how many and how much. If you send it again soon, the same people can get it again.

**Can I remind one family only?** Yes. Schools can say "remind Kemi Bello" or "remind the Ezes".

**Can I see what was sent?** Open **Voice**, then **Everything**. It says **Sent** or **Not sent**. Open one to read what happened.

## Related

- What you can say (`voice/what-you-can-say`): the words that prepare these messages.
- Questions and answers by voice (`voice/questions-and-answers`): the rest of the **Voice** page.
- Talk to Taskiem (`voice/talk-to-taskiem`): how to speak.
- Pay by voice (`voice/pay-by-voice`): payments that wait.
- Send an invoice (`invoices/send-an-invoice`): invoices by hand.
- Debtors (who owes you) (`invoices/who-owes-you`): debts, and reminders from the list.
