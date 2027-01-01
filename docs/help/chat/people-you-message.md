---
id: chat/people-you-message
title: People you message
area: chat
also_called: [get updates, updates link, updates on WhatsApp, updates on Telegram, outsiders, people outside the business, STOP, START, unsubscribe, opt out, opt in, stop messages, contacts who take updates, message instead of SMS, staff who do not use Taskiem]
for: [owner, staff, customer]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: []
on: [web, chat]
sources: [web/src/pages/PeopleYouMessage.tsx, web/src/pages/Settings.tsx, api/reach.go, api/reach_test.go, api/whatsapp_chat.go, api/telegram.go, api/customer_chat.go, api/orders_link.go, engine/reach/reach.go, engine/publicweb/reach.go, engine/publicweb/templates/clean/reach.html, engine/publicweb/templates/clean/formdone.html, engine/invoicing/chat.go, engine/invoicing/receipts.go, engine/riders/riders.go, engine/stock/purchases.go, engine/whatsapp/templates.go, engine/chatlinks/settings.go, connectors/notify/teller.go, engine/lang/messages/en.json, engine/access/access.go, docs/updates.md]
verified: bdc756d52
---

# People you message

## What it is

Some people outside your business get messages from you: customers, suppliers, riders, and staff who do not use Taskiem. These messages often come as a text. With this page they can come on WhatsApp or Telegram instead.

Your business has one link for this. The person opens it once and picks the app they use. From then on, your updates come to them there. They do not need a Taskiem account.

The page also lists the people who did this, and lets you take one off.

## When to use it

- You want your invoices and receipts to reach a customer on WhatsApp too.
- Some of your staff do not use Taskiem, but a workflow sends them news, such as "Your leave is approved."
- You want to know who takes your updates, and who stopped.
- Your link went to people it should not have gone to, and you want a new one.
- You are a customer and want a business's updates, or want them to stop.

## Words you will see

- **Updates**: messages Taskiem sends for a business, such as an invoice or an answer to a request.
- **Your link**: the web address you share. It opens a page called "Get updates from" and your business's name.
- **Workflow**: steps your business set up in Taskiem that run by themselves, and can send messages.
- **STOP** and **START**: the words a person sends to stop your updates and to get them again.
- **Share my number**: a button Telegram shows, so the business knows the number is really theirs.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**. Go down to **People you message**.
- **Phone:** the phone app does not have this page. Open Taskiem in a web browser. If you have riders, the same link is on the phone in **Riders**, under **The link for riders**. A person who takes your updates opens your link in their own phone's browser.
- **Chat:** the business cannot do this in chat. The person who takes the updates sends `STOP` or `START` there.

## Who can use it

- **An owner and an admin** see the page, share the link, make a new link and remove people.
- **A builder, an operator, an approver, an auditor and a viewer** see the page, the link and the list. They do not see **New link** or **Remove**.
- **A shift manager and a cashier** do not see **People you message**.
- **Anyone who has the link** can ask for your updates.

WhatsApp and Telegram may not be on yet for every business. Until one is, the page says "Updates on WhatsApp and Telegram are not set up on this Taskiem yet." and shows no link. Your messages go as a text.

## How to

### Share your link

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**.
2. Go down to **People you message**, then **Your link**.
3. Press **Copy** and paste the link where you want it. Or press **Share on WhatsApp** and choose who gets it.

**In chat**

You cannot get the link from Taskiem in chat. Copy it on the web, then paste it in any chat.

**What happens next:** nobody gets anything until they open the link and pick an app. **Share on WhatsApp** opens WhatsApp with these words filled in: "Get our updates on WhatsApp or Telegram: tap" your link "and choose the app you use." You choose who to send it to. When a person finishes, their number is added to the list.

**To undo it:** make a new link. The old one stops working.

### See who takes your updates

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**.
2. Go down to **People you message**. The list is under your link.

Each line shows part of the phone number, such as +234•••••567, the app they use, and the day they started. If they stopped, it says "stopped" and the day.

**In chat**

You cannot see the list in chat.

**What happens next:** looking changes nothing, and nobody is told.

**To undo it:** there is nothing to undo.

### Make a new link

Do this if the link went to the wrong people. The old link stops working for everyone. It is also the link your riders and suppliers are sent, so anyone who has not used it yet needs the new one.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**.
2. Under **People you message**, press **New link**.
3. Taskiem asks "Make a new link? The old one stops working; people who already get your updates keep getting them." Press **OK**. To keep the old one, press **Cancel**.

**In chat**

You cannot make a new link in chat.

**What happens next:** you see "New link made" and the new link. Someone who opens the old one sees "Page not found". People who already take your updates still get them. Share the new link yourself, because Taskiem does not send it to anyone.

**To undo it:** you cannot. The old link does not come back.

### Remove someone

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**.
2. Under **People you message**, find the person. You see only the last three digits of the number.
3. Press **Remove**.
4. Taskiem asks "Stop messaging +234•••••567 on chat apps? Your messages go to them by text (SMS) instead." Press **OK**. To keep them, press **Cancel**.

**In chat**

You cannot remove someone in chat.

**What happens next:** you see "Removed" and the line goes. The person is not told. Your messages to them go as a text again.

**To undo it:** you cannot put them back yourself. Send them your link, and they pick the app again.

### If you are a customer: get a business's updates

You do not need a Taskiem account. You only need the business's link.

**On the web**

1. Open the link the business gave you, on the phone that has WhatsApp or Telegram.
2. The page says "Get updates from" and the business's name. Tap **Get updates on WhatsApp** or **Get updates on Telegram**.
3. The app opens. Go on with the steps below.

You may also see these two buttons after you send a form to a business.

**In chat**

On WhatsApp:

1. WhatsApp opens with a message already written, such as "Send me updates from Ada's Kitchen here." and a code. Do not change it.
2. Send it.
3. You get "You'll get updates from Ada's Kitchen here. Send STOP to stop them."

On Telegram:

1. Press **Start**.
2. Telegram asks for your number. Tap **Share my number**, so the business knows it is yours.
3. You get "You'll get updates from Ada's Kitchen here. Send STOP to stop them."

The code in that message is only for this. Never send a PIN, a password or a code you got by text to anybody, Taskiem included.

**What happens next:** the business's updates come to you there. Use the number the business has for you, or its updates cannot find you. If you came from a form and did not share your number on Telegram, you get news about that one request only.

**To undo it:** send `STOP` in the same chat.

### If you are a customer: stop a business's updates, or start them again

Careful: if you write to a business on its **own** WhatsApp number, `STOP` also deletes what you wrote to them from the business's chat. It does not come back.

**On the web**

You cannot do this on a web page. Do it in WhatsApp or Telegram.

**In chat**

1. Open the WhatsApp or Telegram chat where the updates come.
2. Send the one word `STOP`. `UNSUBSCRIBE` works too.
3. You get "You will no longer get updates from Ada's Kitchen here. Send START to get them again."
4. To get them again, send the one word `START`. You get "You'll get updates from Ada's Kitchen here again. Send STOP to stop them."

**What happens next:** `STOP` stops one business: the one that wrote to you last in that chat. If more than one writes to you there, read the name in the answer. If it stopped the wrong one, send `START` to bring it back, wait for the other business to write to you, then send `STOP`. To stop them all, send `STOP` again until it says you are not getting updates from anyone. The business may still send you a text or an email, such as an invoice.

**To undo it:** send `START`. It brings back the business you stopped last.

### If you are a customer: see your orders from the chat

**On the web**

You need the link the business sent you. This is explained in All customer orders (`orders/all-customer-orders`).

**In chat**

1. In the WhatsApp or Telegram chat where the updates come, send `my orders`.
2. Open the link that comes back.

**What happens next:** you get a link for each business that sends you updates and has this page on, at most three. The link is only for you. Do not pass it on.

**To undo it:** there is nothing to undo.

## Every setting

People you message has no settings of its own. Whether your updates end with your chat link is a setting in Customer chats settings (`orders/customer-chats`).

## Messages it sends

### What comes to people who take your updates

| What | How it comes |
| --- | --- |
| An invoice you send them | On the app they chose, as well as by text or email |
| A receipt for what they paid | On the app they chose |
| A message one of your workflows sends them | On the app they chose, instead of a text |
| An order to a supplier, or a delivery to a rider | On the app they chose |

News about an order from your shop page still comes by text or email. It does not come through this link. What customers are told (`orders/what-customers-are-told`) lists it.

On WhatsApp, when the person has not written in the last 24 hours, a workflow's message looks like this: "[Ada's Kitchen] Update on your leave request: Your leave is approved." It may have a button, **Reply in Taskiem**, that opens your chat link. In the last 24 hours, and on Telegram, it can end with "Reply in the Taskiem app:" and the link.

If a workflow's message cannot reach them on the app, because they stopped it or blocked it, it goes as a text.

### What the person is told

| When | The words |
| --- | --- |
| They join | "You'll get updates from Ada's Kitchen here. Send STOP to stop them." |
| They send `STOP` | "You will no longer get updates from Ada's Kitchen here. Send START to get them again." |
| They send `START` | "You'll get updates from Ada's Kitchen here again. Send STOP to stop them." |
| They write anything else | "To chat with Ada's Kitchen, open" your chat link, at most once a day. After that, or if you do not take chats: "This chat sends you updates from Ada's Kitchen. Send STOP to stop the latest one." |

A rider gets other words when they join: "You're set up as a rider for Ada's Kitchen. Their deliveries will come here." Taskiem does not tell you when someone joins or stops. Look at the list.

## If something goes wrong

| What you see | What to do |
| --- | --- |
| "Updates on WhatsApp and Telegram are not set up on this Taskiem yet." | It is Taskiem that turns this on, and you have nothing to set. Until then there is no link, and your messages go as a text. |
| The page says "Updates on WhatsApp and Telegram are not available right now." | The business cannot use them yet. Ask the business to text you. |
| "Page not found" when a person opens your link | You made a new link. Send them the new one. |
| "This link has expired or was used already. Open the business's link again to get a new one." | Open the business's link again and tap the button again. The message works once, and for 7 days. |
| "Please share your own number, with the Share my number button below." | Tap **Share my number** on Telegram. Do not send another person's contact. |
| "Sorry, Ada's Kitchen cannot send updates to this number here." | The number is not one the business can use here. This happens with numbers from some other countries, on WhatsApp and on Telegram. Nothing was saved. Ask them to reach you another way. |
| "Too many links were asked for from this connection. Please wait a few minutes." | Wait a few minutes and tap the button again. |
| "You are not getting updates from anyone here." | No business sends you updates in this chat. If a text is what troubles you, tell the business. |
| They joined, but your message still came as a text | They used another number. Check that the number you have is the one they joined with. |
| I cannot find **People you message** | Your role does not have it. Ask an owner or an admin. |
| I see the list, but no **Remove** | Only an owner or an admin can remove someone. |

## What it does not do

- You cannot write a message to these people from this page, or one message to all of them.
- You cannot add a person yourself. They must open the link.
- It does not show names or full numbers.
- You cannot start updates again for a person who sent `STOP`. Only they can.
- `STOP` does not stop texts or emails.
- It is not a chat. A person cannot talk to you by answering an update, unless you have your own WhatsApp number.
- It shows the latest 500 people.

## Questions people ask

**Must my customers have a Taskiem account?** No. They need only WhatsApp or Telegram.

**Do I share the link again for each message?** No. Each person uses it once.

**Will people lose my updates if I make a new link?** No. Only people who have not joined yet need the new one.

**Can a person use both WhatsApp and Telegram?** Yes. Updates go to the one they joined last.

**A customer sent STOP. Will they still get my invoice?** Yes, by text or email, if you have their number or email.

**I am a customer. How do I stop only one of two businesses?** Send `STOP` just after that business has written to you. The answer names the business it stopped. If it is the wrong one, send `START` at once to bring it back, and wait until the other one writes.

**Who sees that a customer joined?** Owners, admins and others who can open this page. They see part of the number only.

**Can I do this on the phone app?** No. Use a web browser. Only the link for riders, which is the same link, is on the phone.

## Related

- Customer chats settings (`orders/customer-chats`): your chat link, and whether updates end with it.
- Chatting with customers (`orders/chatting-with-customers`): customers who write to you, and STOP on your own number.
- What customers are told (`orders/what-customers-are-told`): every message about an order.
- Sending an invoice (`invoices/send-an-invoice`): how an invoice reaches a customer.
- Riders (`desk/riders`): the link for riders.
- Suppliers (`stock/suppliers`): orders to a supplier on WhatsApp or Telegram.
- Steps that use a service (`building/service-steps`): make a workflow message a person.
