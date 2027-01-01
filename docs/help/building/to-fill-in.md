---
id: building/to-fill-in
title: To fill in
area: building
also_called: [form sent to me, somebody asked me to fill in a form, form request, answer a question, my forms, forms waiting for me, send my location, take a photo for work, sign on the screen, "Nothing to fill in", "Please fill it in here", "This request is no longer waiting for an answer", link in a text message]
for: [owner, staff, customer]
who_can_see: [owner, admin, shift_manager, cashier, operator, builder, approver, auditor, viewer]
who_can_change: []
needs: []
on: [web, phone, chat]
sources: [web/src/pages/FormFill.tsx, web/src/forms/FormView.tsx, web/src/forms/DeviceField.tsx, web/src/App.tsx, web/src/lib/navGroups.ts, mobile/lib/chat/form_request.dart, mobile/lib/chat/today_tab.dart, mobile/lib/chat/code_scanner.dart, mobile/lib/chat/signature_pad.dart, api/forms_chat.go, api/forms_chat_code.go, api/forms_starter.go, api/forms.go, engine/forms/service.go, engine/forms/delivery.go, engine/publicweb/hostedforms.go, engine/lang/messages/en.json, engine/alerts/people.go]
verified: bdc756d52
---

# To fill in

## What it is

Sometimes a job in Taskiem stops and asks a person for something: a number, a place, a photo, a signature. **To fill in** is where you find what is asked of you. When you answer, the job goes on.

Example: Ada's Kitchen will serve 200 plates at a hall in Yaba, a job of ₦600,000. Taskiem asks Sam, the shift manager: "Hall visit. Where is the hall? How big is it?" Sam opens it on his phone at the hall, taps **Use my location**, answers, and taps **Send**. The driver gets the place at once.

If you are a customer, you get the same kind of question by a link in a text message or an email.

## When to use it

- You got a message that starts "To fill in:".
- You see **To fill in** in the menu, or a question under **Needs you** on your phone.
- You are a customer, and a business sent you "Please fill it in here:" with a link.
- Your work needs your place, a photo, a code or a signature.

## Words you will see

- **Workflow**: a job Taskiem does by itself. It is the one that asks you.
- **Run**: one time the workflow does its job.
- **Role**: what you are in the business, such as Shift manager or Cashier.
- **Open until**: the last time you can answer.
- **Reference**: the number of your answer, such as F-QDEHWM7K.
- **Can't**, or **I can't answer this**: tell the business that you cannot give this one.

## Where to find it

- **Web:** **To fill in**, near the top of the menu. It is there only when something waits for you, with the number of questions. You also get it in the bell.
- **Phone:** the **Today** screen, under **Needs you**. The row says "To fill in".
- **Chat:** a message from Taskiem in WhatsApp or Telegram, if you linked it. Customers get a text message or an email.

## Who can use it

**Anyone on the staff** who is asked. Some questions go to one person. Others go to everybody with a role, such as every cashier. Owners see those for every role. A person with only the **Gate** role or only the **Sales person** role does not see **To fill in**: they have one page of their own. If nothing is asked of you, there is nothing to see.

**A customer** needs no Taskiem account to answer by the link.

Text messages, email, WhatsApp, Telegram and form pages may not be on yet for every business. Your staff can always answer on the web or in the app.

## How to

### Answer what is asked of you

**On the web**

1. Choose **To fill in** in the menu, and press the question. Or press it in the bell.
2. Read why it is asked, then answer. A star means you must answer.
3. Press **Send**.

**On the phone**

1. Open **Today**. Under **Needs you**, tap the row that says "To fill in".
2. Answer each question. "(optional)" means you may leave it.
3. Tap **Send**.

If a question has choices, you tap yours. A long list opens when you tap it. A date you pick from a calendar, and a time from a clock.

**In chat**

1. Read the message. It says what you can send there, such as your location or a photo.
2. Send it. Taskiem answers "Sent to" the business, and "Thank you."
3. For anything else, press the link in the message, and answer on the web.

**What happens next:** the job goes on with your answer. You see "Sent". If others were asked too, the question goes away for them: the first answer counts.

**To undo it:** you cannot take an answer back. Tell the person who runs the job.

### Send your location

Do it when you are standing at the place.

**On the web**

1. Press **Use my location**. Your browser asks if it may. Allow it.
2. You see "Location read, to within" some metres. Press **Read it again** if it is far off.
3. If there is **Type the address instead**, you can press it and type.

**On the phone**

1. Tap **Use my location**, and allow it.
2. You see "Read by your phone". Tap **Read it again** if you moved.

**In chat**

In WhatsApp or Telegram, press the attach button, choose **Location**, and send it to Taskiem.

**What happens next:** the place goes with your answer when you press **Send**. In chat it goes at once, or Taskiem asks for the next thing. Taskiem reads your place only when you press, not at other times.

**To undo it:** before you press **Send**, read it again, or press **I can't answer this** (**Can't** in the app). After it is sent, you cannot.

### Send a photo

**On the web**

1. Press **Choose File** under the question, and choose a photo. In a phone's browser the camera opens.
2. Press **Send**.

**On the phone**

1. Tap **Take a photo**. It must be a new one: you cannot choose an old photo.
2. Tap **Take it again** if it is not clear.

**In chat**

Send the photo to Taskiem in WhatsApp or Telegram, as you send any photo.

**What happens next:** the photo goes with your answer.

**To undo it:** take another one before you press **Send**.

### Give the code on a label

**On the web**

1. Type the code in the box. If your browser shows **Scan with the camera**, you can press that instead.
2. Press **Send**.

**On the phone**

1. Tap **Scan the code**, and hold the camera over it. You may be able to type it instead.
2. Tap **Scan it again** if it is the wrong one.

**In chat**

If Taskiem asks you for it, type the code as your next message, within 10 minutes. For some questions only a scan is allowed: answer those in the app.

**What happens next:** the code goes with your answer.

**To undo it:** scan or type it again before you press **Send**.

### Sign

**On the web**

1. Draw your signature in the box with your finger or mouse. Press **Clear** to begin again.
2. If it asks for **Name of who signed**, type it.
3. Press **Send**.

**On the phone**

1. Tap **Sign on the screen**. Give the phone to the customer if they must sign.
2. Tap **Sign again** to change it.

**In chat**

You cannot sign in chat: the question for the signature is left out. If it is needed, answer in the app.

**What happens next:** a picture of the signature goes with your answer.

**To undo it:** clear it or sign again before you press **Send**.

### Say that you cannot answer

Use this for a place, photo, code or signature that you cannot give.

**On the web**

Press **I can't answer this** under the question, then **Send**.

**On the phone**

Tap **Can't** beside the question, then **Send**.

**In chat**

You cannot do this in chat. Press the link in the message.

**What happens next:** the business sees that you could not give it. The job goes on.

**To undo it:** answer the question before you press **Send**.

### Answer when you have no network

**On the web**

This is not on the web. You need a connection to press **Send**.

**On the phone**

1. Open the question while you still have network.
2. At the place, answer it and tap **Send**. You see "Kept on your phone".

**In chat**

You cannot do this in chat. Your message waits in WhatsApp or Telegram until you have network.

**What happens next:** the answer goes by itself when you are online and open the app. Do not wait too long: if the time is over by then, it is refused, and the app tells you why.

**To undo it:** you cannot.

### Fill in a form for staff

Some forms are always open to staff, such as asking for leave. They are not under **To fill in**. Someone sends you the link.

**On the web**

1. Open the link and sign in.
2. Answer the questions and press **Send**. To send another, press **Fill it in again**.

**On the phone**

The app has no page for it. The link opens in your phone's browser. Sign in there.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Thank you. Your answers were sent." and a reference. The business sees that it came from you.

**To undo it:** you cannot take it back. Tell the person who gave you the form.

### If you are a customer: answer the link you got

**On the web**

1. Open the link in the message.
2. If it says it will send a 6-digit code, press **Send code**, type the code, and press **Continue**.
3. Answer the questions and press **Send**.

**On the phone**

The link opens in your phone's browser. The steps are the same.

**In chat**

You cannot answer by replying to the text message. Open the link.

**What happens next:** you see "Your answers have been sent to" the business, and a reference. The link works once.

**To undo it:** you cannot take it back. Write to the business and give the reference.

If you did not expect the message, do not answer. Ask the business on the number you already know. Never type a password or a card PIN on a form.

## Every setting

There is nothing to set here. The person who made the workflow chose who is asked, the questions, and how long it stays open: see "Ask in the middle" (`building/ask-in-the-middle`). Your location and camera are allowed in your phone's own settings.

## Messages it sends

- **To staff:** a notice in the bell, "To fill in:" and the title. The same in WhatsApp or Telegram, if you linked it, with what you can send there.
- **To staff who have not answered, if the business chose it:** a notice "Reminder, to fill in:" and the title.
- **To the person who started a job in chat:** the question, with buttons when there are up to 3 choices, or "Reply with one of:" and the words.
- **To a customer:** the business's name, the title, "Please fill it in here:" and the link. Sometimes the same again as a reminder.
- **When you send it in chat:** "Got it", what to send next, or "Sent to" the business. "Thank you."
- **To the others who were asked:** nothing. The question goes away.

## If something goes wrong

On the web and in the app:

| What you see | Why | What to do |
| --- | --- | --- |
| There is no **To fill in** in the menu | Nothing waits for you | Nothing |
| "This request is not for you, or it no longer exists." | It is for another role, or the job was removed | Ask the person who told you |
| "This request is no longer waiting for an answer." | Someone answered first, the time is up, or the job was cancelled | Nothing |
| "This question needs an answer.", or "Answer this, or press I can't answer this." | You missed one | Answer it |
| "Your browser was not allowed to read where you are, so you said you cannot answer this." | You did not allow it | Allow it in the browser's settings, and press the button again |
| "Your browser could not read where you are just now." | There is no signal for your place | Go outside or near a window, and try again |
| "Your phone would not say where it is" | Location is off, or not allowed for the app | Tap **Turn it on in Settings** if it is there, then **Try again** |
| "The camera was not allowed. Type the code instead." | You did not allow the camera | Type the code |
| "Please check the answer to" a question "it does not fit the question." | A letter is in a number, or a date is not written the right way | Correct that answer, and send again |
| "The form has changed. Open it again, and send your answers once more." | The questions were changed while you had it open | Open it again |
| "Files cannot be sent from the app yet" | You were asked for a file | Tell the person who asked. They must ask for it another way |
| "You’re offline. Try again when you’re back online." | There is no network | Try again later |
| "Your answer to" the question "was not taken:" and why | It was sent too late, or was not right | Look if the question is still there, and answer again |

In WhatsApp and Telegram:

| What you see | Why | What to do |
| --- | --- | --- |
| "That location did not come through. Send it again." or "The photo did not come through. Send it again." | It did not arrive | Send it again |
| "wants your phone's own reading" and **Send as it is** | The business wants your place or photo from the app | Open the link in the app, or press **Send as it is**: it is then marked as not checked |
| "has been answered already." | Someone answered first, or you did | Nothing |
| "That question is no longer waiting for an answer." or "That question is not waiting any more." | The time is up | Nothing |
| "That choice is no longer offered" | The choices changed | Choose again from the message |
| "Sorry, I did not understand that." | Your reply was not one of the words in the list | Reply with the exact words, or open the link |

For a customer who opens the link:

| What you see | Why | What to do |
| --- | --- | --- |
| "Thank you. This has been answered already." | You sent it | Nothing |
| "This request is no longer needed. You do not need to do anything." | The business cancelled it | Nothing |
| "This request has expired. If you still need to answer it, please contact" the business | The time is up | Write to the business |

## What it does not do

- It does not show what you answered before.
- It does not let you change an answer after you send it.
- It does not hold your approvals. Those are under **Approvals**.
- It does not hold your tasks. Those are under **Tasks**.

## Questions people ask

**Why does it want my location?** The reason is under the question, such as "So the driver finds it." If you do not want to give it, press **I can't answer this**.

**Does Taskiem follow me after that?** No. It reads your place once, when you press the button.

**Two of us got the same question. Who must answer?** One is enough. The first answer counts.

**Can I let another person answer for me?** Only somebody who was asked too, or an owner.

**How long do I have?** Look at "open until", at the bottom of the page on the web and at the top in the app.

**Does it cost me anything?** Taskiem takes no money for it. Your phone's data is used, as always.

**I got a link from a business I do not know. Must I answer?** No.

## Related

- Ask in the middle (`building/ask-in-the-middle`): how the business sets these questions.
- Who can fill in a form, and what they see after (`building/who-can-fill-in-a-form`): forms for staff, and codes.
- One-time form links (`building/one-time-form-links`): a link the business sends you by hand.
- Home and Today (`chat/home-and-today`): the rest of **Today**.
- Scan a code (`chat/scan-a-code`): scanning with your phone.
- Approvals (`building/approvals`): when you are asked for a yes or no.
- Give a task (`team/give-a-task`): work somebody gives you.
