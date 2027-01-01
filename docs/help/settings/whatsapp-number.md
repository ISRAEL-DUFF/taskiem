---
id: settings/whatsapp-number
title: Your business's own WhatsApp number
area: settings
also_called: [business WhatsApp number, WhatsApp Business number, own number, WhatsApp API, connect WhatsApp Business, customers WhatsApp us, our name as the sender, Meta app, Phone number id, WABA id, access token, App secret, Verify token, message templates, WhatsApp templates, "Waiting for Meta", customer menu on WhatsApp, "connect your own WhatsApp number first"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/WhatsAppNumber.tsx, web/src/lib/whatsappTemplates.ts, web/src/pages/Settings.tsx, api/whatsapp_numbers.go, api/whatsapp_templates.go, api/whatsapp_chat.go, api/whatsapp_public.go, api/customer_chat.go, engine/whatsapp/own.go, engine/whatsapp/registry.go, engine/whatsapp/templates.go, engine/whatsapp/outbox.go, engine/access/access.go, docs/whatsapp.md]
verified: 5f690ee3e
---

# Your business's own WhatsApp number

## What it is

Most businesses do not need this page. Taskiem has its own WhatsApp number, and it works from the start. Messages to your people come from it, with your business's name in brackets.

You can connect a number of your own instead. Then messages show your number as the sender, and customers can write to your business on WhatsApp. What they write comes into **Chats** in Taskiem.

It takes about half an hour, a computer, and a phone number that is not already on the WhatsApp app. You do part of the work on the website of Meta, the company that owns WhatsApp. If the words on this page are new to you, ask somebody who has done it before to sit with you.

## When to use it

- You want customers to write to your business on WhatsApp and answer them in Taskiem.
- You want your own number, not Taskiem's, to show on messages.
- You have a number connected and want to see if Meta accepted your messages.

## Words you will see

- **Meta**: the company that owns WhatsApp and Facebook.
- **Meta app**: a record you make on Meta's website, which lets Taskiem use your number.
- **Phone number id** and **WhatsApp Business Account id**: two long numbers that Meta gives you. The first is not your phone number.
- **System user access token**: a long password that Meta makes, so Taskiem can send from your number.
- **App secret**: another password from Meta. It proves that a message really came from Meta.
- **Verify token**: any long word you choose, typed the same in Taskiem and at Meta.
- **Template**: a message whose words Meta has read and accepted before it is sent.
- **24-hour window**: the day after a person writes to you. In it you can send any words. After it, WhatsApp takes only a template.
- **Shared number**: Taskiem's own WhatsApp number.

## Where to find it

- **Web:** in the menu, choose **Settings**, then **Secrets & settings**. Go down to **WhatsApp number**.
- **Phone:** it is not in the phone app.
- **Chat:** it is not in chat.

## Who can use it

- **An owner** can do everything here.
- **An admin** can see it, check and submit templates, and disconnect. Only an owner can connect a number that is on your own Meta app, which is the usual way.
- **Other staff** do not see it.

WhatsApp may not be on yet for every business. If it is not on, connecting is refused.

## How to

### Connect your number

Read this before you press **Connect**. From that moment, messages from this business to your staff and customers go from your number. Your staff have not written to that number yet, so WhatsApp takes only templates for them, and Meta has accepted none so far. Until it does, messages fall back to SMS, email or the web where there is another way. So submit the templates at once, and ask your staff to write `hi` to the new number.

**On the web**

1. In the menu, choose **Settings**, then **Secrets & settings**, and go down to **WhatsApp number**.
2. Open **How to use your own WhatsApp number**. It has the steps to do at Meta. Follow them until you have the values.
3. Copy the **Phone number id** and the **WhatsApp Business Account id** into their boxes.
4. Copy the token into **System user access token**.
5. Leave **The number is on our own Meta app** ticked. Copy the **App secret**.
6. In **Verify token**, type any long word of 16 characters or more. Keep it for step 8.
7. Press **Connect**. Taskiem asks if you are sure, because all messages change to this number from now. Press OK.
8. The page now shows two web addresses, one for the "webhook callback" and one for "WhatsApp Flows". Paste them at Meta, under WhatsApp, then Configuration, with your verify token. If an address does not start with `https`, ask Taskiem for the first part.
9. Go down to **Templates** and submit each one.

Never send the token or the App secret to anybody in a chat. Whoever has them can send as your business.

**On the phone**

You cannot do this in the phone app. Use the web on a computer.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Connected:" and your number. Customers' messages come into **Chats** only after step 8 is done. Until one has come, the page says "No message has come from WhatsApp to this number yet." Write to the number from another phone, then open the page again: it says when the last message came. Meta also checks your business name; until it accepts the name, people see only the number.

**To undo it:** press **Disconnect**.

### Submit your templates to Meta

There are 26. Submit them all together, or one by one.

**On the web**

1. Open **Settings**, **Secrets & settings**, and go down to **WhatsApp number**, then **Templates**.
2. Press **Submit all** and the number of them. Each changes to "Waiting for Meta". For only one, press **Submit** beside it.
3. Later, press **Check now** to see what Meta answered.

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** Meta reads the words and answers. The answer comes to the page by itself. The line above the table counts them, such as "3 of 26 templates approved".

**To undo it:** you cannot take a template back in Taskiem. Do that in WhatsApp Manager, on Meta's website.

### Answer customers who write to your number

**On the web**

Choose **Chat** in the menu, then the customer's chat, and write.

**On the phone**

Tap the **Chats** tab, then the customer's chat, and write.

**In chat**

Answer in Taskiem, not in WhatsApp. The number is not on a WhatsApp app any more.

**What happens next:** the customer gets your answer from your number. If they last wrote more than 24 hours ago, it goes as the template `taskiem_customer_reply`, once Meta has accepted it.

**To undo it:** a message that was sent cannot be called back here.

### Disconnect your number

After this, customers who write to the number do not reach Taskiem. Tell them where to write first.

**On the web**

1. Open **Settings**, **Secrets & settings**, and go down to **WhatsApp number**.
2. Press **Disconnect**, and say yes to "Disconnect this number? Messages go from the shared number again."

**On the phone**

You cannot do this in the phone app.

**In chat**

You cannot do this in chat.

**What happens next:** you see "Disconnected". Messages to your people come from Taskiem's number again. Taskiem deletes the token and the secrets you typed. Your number stays yours at Meta. Nobody is told.

**To undo it:** connect it again. You must type every value again.

## Every setting

### Phone number id, WhatsApp Business Account id and System user access token

- **What it does:** tells Taskiem which number to use, and lets it send from it.
- **Choices:** the three values from Meta. The first two are digits only.
- **Starts as:** empty.
- **When you change it:** Taskiem asks Meta at once if the token works for that number. To change them later, disconnect and connect again.
- **Who can change it:** an owner. An admin can disconnect.
- **Where:** web, **Settings**, **Secrets & settings**, **WhatsApp number**.

### The number is on our own Meta app

- **What it does:** says whose Meta app the number is on.
- **Choices:** ticked or not. Leave it ticked, unless Taskiem told you that your number is on Taskiem's app.
- **Starts as:** ticked.
- **When you change it:** without the tick, **App secret** and **Verify token** go away.
- **Who can change it:** an owner.
- **Where:** web, **Settings**, **Secrets & settings**, **WhatsApp number**.

### App secret and Verify token

- **What it does:** proves to Taskiem that a message really comes from Meta.
- **Choices:** the App secret is from Meta. The verify token is a word you choose. Each has at least 16 characters.
- **Starts as:** empty.
- **When you change it:** use the same verify token at Meta, or customers' messages do not arrive.
- **Who can change it:** an owner.
- **Where:** web, **Settings**, **Secrets & settings**, **WhatsApp number**.

### Your menu for customers

- **What it does:** a customer who writes `menu` to your number sees the tools you made for customers, and can use them there.
- **Choices:** none here. A tool is on the menu when you publish it for customers, and off when you stop.
- **Starts as:** empty. With no tools for customers, `menu` gets no answer.
- **When you change it:** the menu changes the next time a customer writes `menu`.
- **Who can change it:** whoever publishes the tool.
- **Where:** the tool itself. This page only explains it, once a number is connected.

## Messages it sends

Connecting, submitting and disconnecting send no message to anybody. The **Audit log** keeps when a number was connected and disconnected.

These are the templates, and what each is for:

| Template | What it is for |
| --- | --- |
| `taskiem_otp` | The 6-digit code to link a number or sign in |
| `taskiem_customer_reply` | Your answer to a customer, after 24 hours |
| `taskiem_update`, `taskiem_update_chat` | News to a customer who asked for it |
| `taskiem_invoice`, `taskiem_balance`, `taskiem_receipt` | An invoice, what a customer owes, a receipt |
| `taskiem_account_number` | A customer's or student's own account number |
| `taskiem_plan_decision` | The answer to somebody who asked to pay in parts |
| `taskiem_finish_order` | One reminder to a buyer who left your order form half filled |
| `taskiem_delivery_offer` | An order offered to a rider |
| `taskiem_link_message` | A message from a linked business |
| `taskiem_invite`, `taskiem_staff_task` | An invitation to your team, a task for your staff |
| `taskiem_match_question` | "Which invoice is this money for?", to your staff |
| `taskiem_daily_summary` | The day's money, to an owner |
| `taskiem_approval_request`, `taskiem_approval_waiting`, `taskiem_stepup_link` | Requests to approve |
| `taskiem_run_completed`, `taskiem_run_failed`, `taskiem_needs_reconciliation`, `taskiem_alert` | News about your automations |
| `taskiem_fee_reminder`, `taskiem_family_link`, `taskiem_daily_close` | In a school: fees, the family's page, the day's close |

Templates count against your plan. **Plan limits**, lower on the same page, shows how many went out this month.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "the Phone number id is only digits: …" | You typed the phone number, or letters. | Copy the Phone number ID from Meta. |
| "the WhatsApp Business Account id is only digits: …" | The second box is wrong. | Copy the WhatsApp Business Account ID from the same page at Meta. |
| "a number on your own Meta app needs its App secret, …" | One of the two is short or empty. | Copy the whole App secret. Choose a longer word for the verify token. |
| "Meta did not accept the access token for that Phone number id. …" | The token is wrong or old, or is for another number. | Make a new token at Meta and choose **Never** for when it expires. |
| "only an owner can connect a number on your own Meta app" | You are an admin. | Ask an owner. |
| "that number is connected to another business" | Another business on Taskiem uses it. | Disconnect it there first. |
| "that is Taskiem's own shared number: use a number of your business" | You typed the details of Taskiem's number. | Use the details of your own. |
| "The number is connected, but WhatsApp forms do not open from it yet. …" | The number is connected, but Meta did not take one part. | Disconnect and connect again. |
| **Rejected** beside a template | Meta did not accept it. The reason is under it. | Look at it in WhatsApp Manager. |
| "Meta did not list the account's templates" | The token was made without one of its two permissions. | Make a new token with both, disconnect, and connect again. |
| "with other words than ours" | The template at Meta was changed. | Put Taskiem's words back in WhatsApp Manager. |
| Customers write and nothing comes to **Chats**, or the page says "No message has come from WhatsApp to this number yet." | The web address or the verify token at Meta is wrong. | Do step 8 again, under WhatsApp, then Configuration. |

## What it does not do

- It does not work with a number that is still on the WhatsApp or WhatsApp Business app.
- It does not bring old WhatsApp chats into Taskiem.
- You cannot have two numbers for one business.
- There is no button to send a failed message again. Taskiem tries again by itself for some messages.
- You cannot change the words of a template here.
- It does not buy you a phone number or pay Meta.

## Questions people ask

**Do I need this for my staff to use WhatsApp?**
No. They link their own numbers under **Account** and write to Taskiem's number.

**Can I use the number I sell with now?**
Only if you take it off the WhatsApp app first. Then you answer in Taskiem, not in WhatsApp. Many businesses use a new number.

**Can staff still work with Taskiem on WhatsApp?**
Yes. They can write to your number, for this business. Some work, such as inviting people and changing roles, is not done there. They do it on the web.

**A customer wrote `menu` and got no answer. Why?**
You have no tool for customers yet. Publish one, and `menu` shows it. Until then, answer them under **Chat**.

**How long does Meta take?**
Taskiem cannot say. Press **Check now** to ask.

## Related

- Link your WhatsApp (`settings/link-whatsapp`): your own number, to work with Taskiem.
- Chatting with customers (`orders/chatting-with-customers`): answering people who write to your number.
- Customer chats (`orders/customer-chats`): showing **Chat on WhatsApp** on your chat link.
- People you message (`chat/people-you-message`): news to people who tapped your link.
- Plans and limits (`settings/plans-and-limits`): how many templates you may send.
